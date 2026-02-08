package handler

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/jurabek/kvmd/internal/eventbus"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type eventHub interface {
	RegisterClient(conn *websocket.Conn, id string) *eventbus.Client
}

// uidGenerator is an interface for generating unique IDs
type uidGenerator interface {
	New() string
}

// WebSocketHandler handles WebSocket connections for real-time events
type WebSocketHandler struct {
	hub  eventHub
	uids uidGenerator
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(hub eventHub, uids uidGenerator) *WebSocketHandler {
	return &WebSocketHandler{
		hub:  hub,
		uids: uids,
	}
}

// ServeHTTP handles WebSocket upgrade and connection lifecycle
func (h *WebSocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", slog.String("error", err.Error()))
		return
	}

	clientID := h.uids.New()
	client := h.hub.RegisterClient(conn, clientID)

	slog.Info("websocket connection established", slog.String("client_id", clientID))

	// Start read and write pumps
	go client.WritePump()
	go client.ReadPump()
}
