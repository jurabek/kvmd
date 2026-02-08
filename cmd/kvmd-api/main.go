package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/jurabek/kvmd/internal/eventbus"
	"github.com/jurabek/kvmd/internal/handler"
	"github.com/jurabek/kvmd/internal/libvirt"
	"github.com/jurabek/kvmd/internal/service"
	"github.com/jurabek/kvmd/internal/static"
	"github.com/jurabek/kvmd/internal/uid"
)

// spaHandler wraps the static handler to serve index.html for all non-API routes
type spaHandler struct {
	h http.Handler
}

func (s *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only handle GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Don't handle API routes
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// Serve the SPA (which handles fallback to index.html)
	s.h.ServeHTTP(w, r)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	lvClient := libvirt.NewClient("")
	if err := lvClient.Connect(ctx); err != nil {
		slog.Warn("libvirt connect failed, host endpoint will be unavailable", slog.String("error", err.Error()))
	}
	defer lvClient.Close()

	hub := eventbus.NewHub()
	go hub.Run()

	hostSvc := service.NewHostService(lvClient.Libvirt())
	vmSvc := service.NewVMServiceWithEvents(lvClient.Libvirt(), hub)
	storageSvc := service.NewStorageService(lvClient.Libvirt())
	isoSvc := service.NewISOServiceWithEvents("/var/lib/kvmd/isos", hub)
	networkSvc := service.NewNetworkService(lvClient.Libvirt())
	pciSvc := service.NewPCIService("/sys/kernel/iommu_groups", "/sys/bus/pci/devices")

	mux := http.NewServeMux()
	handler.AddHealthRoute(mux)
	handler.AddHostRoute(mux, hostSvc, pciSvc)
	handler.AddVMRoute(mux, vmSvc)
	handler.AddStorageRoute(mux, storageSvc)
	handler.AddISORoute(mux, isoSvc)
	handler.AddNetworkRoute(mux, networkSvc)
	handler.AddTemplatesRoute(mux)

	wsHandler := handler.NewWebSocketHandler(hub, uid.Generator{})
	mux.Handle("GET /api/ws", wsHandler)

	// Serve React SPA for all non-API routes
	// In Go 1.22+, use the /{path} pattern to catch all unmatched paths
	spaWrapper := &spaHandler{h: handler.NewStaticHandler(static.FS)}
	// Root route
	mux.Handle("GET /", spaWrapper)
	mux.Handle("GET /assets/{path}", spaWrapper)
	// Catch-all for SPA routes - must be registered AFTER API routes
	// The /{path} pattern matches any single-segment path
	mux.Handle("GET /{path}", spaWrapper)

	addr := ":8080"
	slog.Info("starting kvmd-api server", slog.String("addr", addr))

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
