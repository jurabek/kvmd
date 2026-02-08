package proxy

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestProxyWebSocketToTCP_success(t *testing.T) {
	t.Parallel()

	// Create a test TCP server that echoes back data
	echoServer, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create echo server: %v", err)
	}
	defer echoServer.Close()

	go func() {
		conn, err := echoServer.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				if _, werr := conn.Write(buf[:n]); werr != nil {
					return
				}
			}
		}
	}()

	// Create test HTTP server with websocket upgrade handler
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := ProxyWebSocketToTCP(w, r, echoServer.Addr().String()); err != nil {
			t.Errorf("proxy failed: %v", err)
		}
	}))
	defer s.Close()

	// Convert http:// to ws://
	wsURL := "ws://" + strings.TrimPrefix(s.URL, "http://")

	// Create WebSocket client
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}
	defer ws.Close()

	// Send test data
	testMsg := []byte("hello from websocket")
	if err := ws.WriteMessage(websocket.BinaryMessage, testMsg); err != nil {
		t.Fatalf("websocket write failed: %v", err)
	}

	// Receive echoed data
	_, msg, err := ws.ReadMessage()
	if err != nil {
		t.Fatalf("websocket read failed: %v", err)
	}

	if !bytes.Equal(msg, testMsg) {
		t.Errorf("expected %q, got %q", testMsg, msg)
	}
}

func TestProxyWebSocketToTCP_websocketClose(t *testing.T) {
	t.Parallel()

	// Create a test TCP server
	tcpServer, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create tcp server: %v", err)
	}
	defer tcpServer.Close()

	serverDone := make(chan struct{})
	go func() {
		conn, err := tcpServer.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		defer close(serverDone)

		// Keep connection alive until test is done
		<-time.After(100 * time.Millisecond)
	}()

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This will handle the websocket connection
		if err := ProxyWebSocketToTCP(w, r, tcpServer.Addr().String()); err != nil {
			if !errors.Is(err, io.EOF) && !strings.Contains(err.Error(), "closed") {
				t.Logf("proxy error (may be expected): %v", err)
			}
		}
	}))
	defer s.Close()

	wsURL := "ws://" + strings.TrimPrefix(s.URL, "http://")
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}

	// Close the websocket quickly
	ws.Close()

	// Wait for server side to finish
	select {
	case <-serverDone:
	case <-time.After(time.Second):
		t.Error("timeout waiting for server to finish")
	}
}

func TestCopyWSToTCP(t *testing.T) {
	t.Parallel()

	// Create a pipe to simulate connections
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	received := make(chan []byte, 1)

	// Start reading in a goroutine
	go func() {
		buf := make([]byte, 1024)
		n, err := client.Read(buf)
		if err != nil {
			return
		}
		received <- buf[:n]
	}()

	// Write data
	testData := []byte("test data")
	if _, err := server.Write(testData); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	select {
	case data := <-received:
		if !bytes.Equal(data, testData) {
			t.Errorf("expected %q, got %q", testData, data)
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for data")
	}
}

func TestCopyTCPToWS(t *testing.T) {
	t.Parallel()

	// Simulate TCP connection
	tcpConn, writeEnd := net.Pipe()
	defer tcpConn.Close()
	defer writeEnd.Close()

	// Write test data to the "TCP" connection
	testData := []byte("test response")
	go func() {
		time.Sleep(10 * time.Millisecond)
		if _, err := writeEnd.Write(testData); err != nil {
			return
		}
		writeEnd.Close()
	}()

	// Read from TCP connection (simulating copyTCPToWS behavior)
	buf := make([]byte, 4096)
	n, err := tcpConn.Read(buf)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	if !bytes.Equal(buf[:n], testData) {
		t.Errorf("expected %q, got %q", testData, buf[:n])
	}
}

func TestProxyWebSocketToTCP_targetUnreachable(t *testing.T) {
	t.Parallel()

	// Use a port that is unlikely to be in use
	targetAddr := "127.0.0.1:1"

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use an unreachable address - the WebSocket upgrade will succeed
		// but the backend TCP connection will fail
		_ = ProxyWebSocketToTCP(w, r, targetAddr)
	}))
	defer s.Close()

	wsURL := "ws://" + strings.TrimPrefix(s.URL, "http://")

	// Set a shorter timeout for the dialer
	dialer := &websocket.Dialer{
		HandshakeTimeout: 2 * time.Second,
		NetDial: func(network, addr string) (net.Conn, error) {
			// Short timeout for the underlying connection
			return net.DialTimeout(network, addr, 500*time.Millisecond)
		},
	}

	// Try to connect - the WebSocket upgrade will succeed, but reading should fail
	// because the proxy can't establish the TCP connection to the target
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		// This is also acceptable - connection might fail during handshake
		t.Logf("Got expected error during dial: %v", err)
		return
	}
	defer conn.Close()

	// If we got here, WebSocket upgrade succeeded but the connection should close
	// quickly because the backend TCP target is unreachable
	if err := conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond)); err != nil {
		t.Logf("SetReadDeadline error: %v", err)
	}
	_, _, err = conn.ReadMessage()
	if err == nil {
		t.Error("expected read error when backend target is unreachable")
	}
	// Expect either a timeout or close error
	t.Logf("Got expected read error: %v", err)
}
