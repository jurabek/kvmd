package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type vmLister interface {
	ListVMs(ctx context.Context) ([]service.VMSummary, error)
}

type VMHandler struct {
	svc vmLister
}

func AddVMRoute(mux *http.ServeMux, svc vmLister) {
	h := &VMHandler{svc: svc}
	mux.HandleFunc("GET /api/vms", h.listVMs)
}

func (h *VMHandler) listVMs(w http.ResponseWriter, r *http.Request) {
	vms, err := h.svc.ListVMs(r.Context())
	if err != nil {
		slog.Error("list vms failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(vms); err != nil {
		slog.Error("encode vms failed", slog.String("error", err.Error()))
	}
}
