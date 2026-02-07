package libvirt

import (
	"testing"
)

func TestNewClient_defaultSocket(t *testing.T) {
	t.Parallel()
	c := NewClient("")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	if c.dialer == nil {
		t.Fatal("expected non-nil dialer")
	}
	if c.lv == nil {
		t.Fatal("expected non-nil libvirt instance")
	}
	if c.IsConnected() {
		t.Fatal("expected not connected before Connect()")
	}
}

func TestNewClient_customSocket(t *testing.T) {
	t.Parallel()
	c := NewClient("/custom/path/libvirt-sock")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestClose_notConnected(t *testing.T) {
	t.Parallel()
	c := NewClient("")
	if err := c.Close(); err != nil {
		t.Fatalf("Close on unconnected client should not error: %v", err)
	}
}
