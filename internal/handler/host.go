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

type HostHandler struct {
	svc hostInfoGetter
}

func AddHostRoute(mux *http.ServeMux, svc hostInfoGetter) {
	h := &HostHandler{svc: svc}
	mux.HandleFunc("GET /api/host", h.getHost)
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
