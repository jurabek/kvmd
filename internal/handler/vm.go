package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type vmService interface {
	ListVMs(ctx context.Context) ([]service.VMSummary, error)
	GetVM(ctx context.Context, id string) (*service.VMDetail, error)
	CreateVM(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error)
}

type VMHandler struct {
	svc vmService
}

func AddVMRoute(mux *http.ServeMux, svc vmService) {
	h := &VMHandler{svc: svc}
	mux.HandleFunc("GET /api/vms", h.listVMs)
	mux.HandleFunc("POST /api/vms", h.createVM)
	mux.HandleFunc("GET /api/vms/{id}", h.getVM)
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

func (h *VMHandler) getVM(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	vm, err := h.svc.GetVM(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("get vm failed", slog.String("error", err.Error()), slog.String("id", id))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(vm); err != nil {
		slog.Error("encode vm failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) createVM(w http.ResponseWriter, r *http.Request) {
	var req service.CreateVMRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	problems := req.Valid()
	if len(problems) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]any{"error": "validation failed", "fields": problems}); err != nil {
			slog.Error("encode validation error failed", slog.String("error", err.Error()))
		}
		return
	}

	vm, err := h.svc.CreateVM(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			http.Error(w, `{"error":"invalid input"}`, http.StatusBadRequest)
			return
		}
		slog.Error("create vm failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(vm); err != nil {
		slog.Error("encode created vm failed", slog.String("error", err.Error()))
	}
}
