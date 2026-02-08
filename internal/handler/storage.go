package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type storageService interface {
	ListPools(ctx context.Context) ([]service.StoragePoolUsage, error)
	CreatePool(ctx context.Context, req service.CreatePoolRequest) (*service.StoragePoolUsage, error)
}

type StorageHandler struct {
	svc storageService
}

func AddStorageRoute(mux *http.ServeMux, svc storageService) {
	h := &StorageHandler{svc: svc}
	mux.HandleFunc("GET /api/storage/pools", h.listPools)
	mux.HandleFunc("POST /api/storage/pools", h.createPool)
}

func (h *StorageHandler) listPools(w http.ResponseWriter, r *http.Request) {
	pools, err := h.svc.ListPools(r.Context())
	if err != nil {
		slog.Error("list storage pools failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(pools); err != nil {
		slog.Error("encode storage pools failed", slog.String("error", err.Error()))
	}
}

func (h *StorageHandler) createPool(w http.ResponseWriter, r *http.Request) {
	var req service.CreatePoolRequest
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

	pool, err := h.svc.CreatePool(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrPoolExists) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "storage pool already exists"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
			return
		}
		slog.Error("create storage pool failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(pool); err != nil {
		slog.Error("encode created pool failed", slog.String("error", err.Error()))
	}
}
