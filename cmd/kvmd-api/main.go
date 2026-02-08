package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jurabek/kvmd/internal/eventbus"
	"github.com/jurabek/kvmd/internal/handler"
	"github.com/jurabek/kvmd/internal/libvirt"
	"github.com/jurabek/kvmd/internal/service"
	"github.com/jurabek/kvmd/internal/static"
	"github.com/jurabek/kvmd/internal/uid"
)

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
	spaHandler := handler.NewStaticHandler(static.FS)
	mux.Handle("GET /", spaHandler)
	mux.Handle("GET /assets/", spaHandler)
	mux.Handle("GET /index.html", spaHandler)

	addr := ":8080"
	slog.Info("starting kvmd-api server", slog.String("addr", addr))

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
