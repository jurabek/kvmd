package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type hostInfoGetter interface {
	GetHostInfo(ctx context.Context) (*service.HostInfo, error)
}

type pciLister interface {
	ListIOMMUGroups() ([]service.IOMMUGroup, error)
	ListPCIDevices() ([]service.PCIDevice, error)
}

type HostHandler struct {
	svc hostInfoGetter
	pci pciLister
}

func AddHostRoute(mux *http.ServeMux, svc hostInfoGetter, pci pciLister) {
	h := &HostHandler{svc: svc, pci: pci}
	mux.HandleFunc("GET /api/host", h.getHost)
	mux.HandleFunc("GET /api/host/iommu", h.getIOMMU)
	mux.HandleFunc("GET /api/host/pci", h.getPCI)
}

func (h *HostHandler) getHost(w http.ResponseWriter, r *http.Request) {
	info, err := h.svc.GetHostInfo(r.Context())
	if err != nil {
		slog.Error("get host info failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(info); err != nil {
		slog.Error("encode host info failed", slog.String("error", err.Error()))
	}
}

func (h *HostHandler) getIOMMU(w http.ResponseWriter, r *http.Request) {
	groups, err := h.pci.ListIOMMUGroups()
	if err != nil {
		slog.Error("list iommu groups failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(groups); err != nil {
		slog.Error("encode iommu groups failed", slog.String("error", err.Error()))
	}
}

func (h *HostHandler) getPCI(w http.ResponseWriter, r *http.Request) {
	devices, err := h.pci.ListPCIDevices()
	if err != nil {
		slog.Error("list pci devices failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(devices); err != nil {
		slog.Error("encode pci devices failed", slog.String("error", err.Error()))
	}
}
