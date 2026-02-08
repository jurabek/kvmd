package eventbus

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHub_Publish(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Create a mock client connection using a channel
	received := make(chan []byte, 1)
	mockClient := &Client{
		conn: nil,
		send: received,
		hub:  hub,
		id:   "test-client",
	}

	// Register client
	hub.clients[mockClient] = true

	// Publish an event
	testData := map[string]any{"id": "vm-123", "name": "test-vm"}
	hub.Publish("vm.created", testData)

	// Verify event was received
	select {
	case msg := <-received:
		var event Event
		if err := json.Unmarshal(msg, &event); err != nil {
			t.Fatalf("failed to unmarshal event: %v", err)
		}
		if event.Type != EventVMCreated {
			t.Errorf("expected type %s, got %s", EventVMCreated, event.Type)
		}
		if event.Data["id"] != "vm-123" {
			t.Errorf("expected id vm-123, got %v", event.Data["id"])
		}
		if event.Data["name"] != "test-vm" {
			t.Errorf("expected name test-vm, got %v", event.Data["name"])
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("no event received within timeout")
	}
}

func TestHub_ClientCount(t *testing.T) {
	hub := NewHub()

	if hub.ClientCount() != 0 {
		t.Errorf("expected 0 clients, got %d", hub.ClientCount())
	}

	mockClient := &Client{
		conn: nil,
		send: make(chan []byte, 1),
		hub:  hub,
		id:   "test-client",
	}

	hub.clients[mockClient] = true

	if hub.ClientCount() != 1 {
		t.Errorf("expected 1 client, got %d", hub.ClientCount())
	}
}

func TestHub_PublishToMultipleClients(t *testing.T) {
	hub := NewHub()

	received1 := make(chan []byte, 1)
	received2 := make(chan []byte, 1)

	client1 := &Client{
		conn: nil,
		send: received1,
		hub:  hub,
		id:   "client-1",
	}

	client2 := &Client{
		conn: nil,
		send: received2,
		hub:  hub,
		id:   "client-2",
	}

	hub.clients[client1] = true
	hub.clients[client2] = true

	testData := map[string]any{"id": "vm-456"}
	hub.Publish("vm.state_changed", testData)

	// Both clients should receive the event
	select {
	case <-received1:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("client 1 did not receive event")
	}

	select {
	case <-received2:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("client 2 did not receive event")
	}
}

func TestHub_PublishWithNoClients(t *testing.T) {
	hub := NewHub()

	// Should not panic when publishing with no clients
	hub.Publish("vm.created", map[string]any{"id": "test"})
}

func TestEvent_Marshal(t *testing.T) {
	event := Event{
		Type: EventVMCreated,
		Data: map[string]any{
			"id":   "vm-123",
			"name": "test-vm",
		},
	}

	msg, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("failed to marshal event: %v", err)
	}

	var unmarshaled Event
	if err := json.Unmarshal(msg, &unmarshaled); err != nil {
		t.Fatalf("failed to unmarshal event: %v", err)
	}

	if unmarshaled.Type != EventVMCreated {
		t.Errorf("expected type %s, got %s", EventVMCreated, unmarshaled.Type)
	}

	if unmarshaled.Data["id"] != "vm-123" {
		t.Errorf("expected id vm-123, got %v", unmarshaled.Data["id"])
	}
}

func TestEventType_String(t *testing.T) {
	tests := []struct {
		name string
		et   EventType
		want string
	}{
		{"vm created", EventVMCreated, "vm.created"},
		{"vm deleted", EventVMDeleted, "vm.deleted"},
		{"vm state changed", EventVMStateChanged, "vm.state_changed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.et); got != tt.want {
				t.Errorf("EventType.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
