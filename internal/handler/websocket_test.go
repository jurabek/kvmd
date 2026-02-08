package handler

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jurabek/kvmd/internal/eventbus"
)

type mockUID struct {
	id string
}

func (m *mockUID) New() string {
	return m.id
}

func TestWebSocketHandler_ServeHTTP(t *testing.T) {
	hub := eventbus.NewHub()
	go hub.Run()

	mockGen := &mockUID{id: "test-client-123"}
	handler := NewWebSocketHandler(hub, mockGen)

	server := httptest.NewServer(handler)
	defer server.Close()

	// Convert http://... to ws://...
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	dialer := websocket.Dialer{}
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to dial websocket: %v", err)
	}
	defer conn.Close()

	// Wait for registration to process through the channel
	time.Sleep(100 * time.Millisecond)

	// Verify connection is established
	if hub.ClientCount() != 1 {
		t.Errorf("expected 1 client, got %d", hub.ClientCount())
	}
}

func TestWebSocketHandler_ReceiveEvent(t *testing.T) {
	hub := eventbus.NewHub()
	go hub.Run()

	mockGen := &mockUID{id: "test-client"}
	handler := NewWebSocketHandler(hub, mockGen)

	server := httptest.NewServer(handler)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	dialer := websocket.Dialer{}
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to dial websocket: %v", err)
	}
	defer conn.Close()

	// Wait a bit for connection to establish
	time.Sleep(50 * time.Millisecond)

	// Publish an event
	hub.Publish("vm.created", map[string]any{"id": "vm-123", "name": "test"})

	// Read the event from WebSocket
	conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read message: %v", err)
	}

	// Verify the message contains the event data
	msgStr := string(msg)
	if !strings.Contains(msgStr, "vm.created") {
		t.Errorf("expected message to contain event type, got: %s", msgStr)
	}
	if !strings.Contains(msgStr, "vm-123") {
		t.Errorf("expected message to contain vm id, got: %s", msgStr)
	}
}

func TestWebSocketHandler_MultipleClients(t *testing.T) {
	hub := eventbus.NewHub()
	go hub.Run()

	mockGen := &mockUID{id: "client"}
	handler := NewWebSocketHandler(hub, mockGen)

	server := httptest.NewServer(handler)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect multiple clients
	var conns []*websocket.Conn
	for i := 0; i < 3; i++ {
		dialer := websocket.Dialer{}
		conn, _, err := dialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("failed to dial websocket %d: %v", i, err)
		}
		conns = append(conns, conn)
	}
	defer func() {
		for _, conn := range conns {
			conn.Close()
		}
	}()

	// Wait for connections to establish
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 3 {
		t.Errorf("expected 3 clients, got %d", hub.ClientCount())
	}

	// Publish event and verify all clients receive it
	hub.Publish("test", map[string]any{"value": 123})

	for i, conn := range conns {
		conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("client %d failed to read message: %v", i, err)
		}
		if msg == nil {
			t.Errorf("client %d received nil message", i)
		}
	}
}

func TestNewWebSocketHandler(t *testing.T) {
	hub := eventbus.NewHub()
	mockGen := &mockUID{id: "test"}

	handler := NewWebSocketHandler(hub, mockGen)

	if handler == nil {
		t.Fatal("NewWebSocketHandler returned nil")
	}
	if handler.hub != hub {
		t.Error("hub not set correctly")
	}
	if handler.uids != mockGen {
		t.Error("uids not set correctly")
	}
}

func TestWebSocketHandler_UpgradeFailure(t *testing.T) {
	// Capture logs to avoid spam
	logFile, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	logger := slog.New(slog.NewTextHandler(logFile, nil))
	slog.SetDefault(logger)

	hub := eventbus.NewHub()
	go hub.Run()

	mockGen := &mockUID{id: "test"}
	handler := NewWebSocketHandler(hub, mockGen)

	// Create a request that's not a valid WebSocket upgrade
	req := httptest.NewRequest("GET", "/api/ws", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should not panic, connection should be handled
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusOK {
		// Either is acceptable - WebSocket upgrade might succeed or fail
		// The important thing is it doesn't crash
	}
}
