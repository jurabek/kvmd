package proxy

import (
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ProxyWebSocketToTCP upgrades the HTTP connection to WebSocket and proxies
// binary frames to the given TCP target address.
func ProxyWebSocketToTCP(w http.ResponseWriter, r *http.Request, targetAddr string) error {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return fmt.Errorf("websocket upgrade: %w", err)
	}
	defer ws.Close()

	conn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		return fmt.Errorf("dial tcp %s: %w", targetAddr, err)
	}
	defer conn.Close()

	errc := make(chan error, 2)

	go func() {
		errc <- copyWSToTCP(ws, conn)
	}()

	go func() {
		errc <- copyTCPToWS(conn, ws)
	}()

	<-errc
	return nil
}

func copyWSToTCP(ws *websocket.Conn, conn net.Conn) error {
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			return err
		}
		if _, err := conn.Write(msg); err != nil {
			return err
		}
	}
}

func copyTCPToWS(conn net.Conn, ws *websocket.Conn) error {
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			if werr := ws.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
				return werr
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
