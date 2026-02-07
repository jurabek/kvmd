package libvirt

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	golibvirt "github.com/digitalocean/go-libvirt"
	"github.com/digitalocean/go-libvirt/socket/dialers"
)

const (
	defaultSocket       = "/var/run/libvirt/libvirt-sock"
	defaultDialTimeout  = 15 * time.Second
	reconnectBaseDelay  = 1 * time.Second
	reconnectMaxDelay   = 30 * time.Second
	reconnectMultiplier = 2
)

type Client struct {
	mu     sync.RWMutex
	lv     *golibvirt.Libvirt
	dialer *dialers.Local
	done   chan struct{}
}

func NewClient(socketPath string) *Client {
	if socketPath == "" {
		socketPath = defaultSocket
	}
	d := dialers.NewLocal(
		dialers.WithSocket(socketPath),
		dialers.WithLocalTimeout(defaultDialTimeout),
	)
	return &Client{
		dialer: d,
		lv:     golibvirt.NewWithDialer(d),
		done:   make(chan struct{}),
	}
}

func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.lv.ConnectToURI(golibvirt.QEMUSystem); err != nil {
		return fmt.Errorf("libvirt connect: %w", err)
	}

	slog.Info("libvirt connected")
	go c.watchDisconnect(ctx)
	return nil
}

func (c *Client) Close() error {
	close(c.done)

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.lv != nil && c.lv.IsConnected() {
		if err := c.lv.Disconnect(); err != nil {
			return fmt.Errorf("libvirt disconnect: %w", err)
		}
		slog.Info("libvirt disconnected")
	}
	return nil
}

func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lv != nil && c.lv.IsConnected()
}

func (c *Client) Libvirt() *golibvirt.Libvirt {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lv
}

func (c *Client) watchDisconnect(ctx context.Context) {
	select {
	case <-c.lv.Disconnected():
		slog.Warn("libvirt connection lost, attempting reconnect")
		c.reconnectLoop(ctx)
	case <-c.done:
		return
	case <-ctx.Done():
		return
	}
}

func (c *Client) reconnectLoop(ctx context.Context) {
	delay := reconnectBaseDelay

	for {
		select {
		case <-c.done:
			return
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}

		c.mu.Lock()
		c.lv = golibvirt.NewWithDialer(c.dialer)
		err := c.lv.ConnectToURI(golibvirt.QEMUSystem)
		c.mu.Unlock()

		if err == nil {
			slog.Info("libvirt reconnected")
			go c.watchDisconnect(ctx)
			return
		}

		slog.Warn("libvirt reconnect failed", slog.String("error", err.Error()), slog.Duration("next_retry", delay))

		delay *= reconnectMultiplier
		if delay > reconnectMaxDelay {
			delay = reconnectMaxDelay
		}
	}
}
