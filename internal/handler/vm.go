package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/proxy"
	"github.com/jurabek/kvmd/internal/service"
)

type vmService interface {
	ListVMs(ctx context.Context) ([]service.VMSummary, error)
	GetVM(ctx context.Context, id string) (*service.VMDetail, error)
	CreateVM(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error)
	StartVM(ctx context.Context, id string) error
	StopVM(ctx context.Context, id string) error
	ForceStopVM(ctx context.Context, id string) error
	RebootVM(ctx context.Context, id string) error
	PauseVM(ctx context.Context, id string) error
	ResumeVM(ctx context.Context, id string) error
	DeleteVM(ctx context.Context, id string, deleteDisks bool) error
	ListSnapshots(ctx context.Context, id string) ([]service.Snapshot, error)
	CreateSnapshot(ctx context.Context, id string, req service.CreateSnapshotRequest) (*service.Snapshot, error)
	RevertSnapshot(ctx context.Context, id string, name string) error
	DeleteSnapshot(ctx context.Context, id string, name string) error
}

type VMHandler struct {
	svc vmService
}

func AddVMRoute(mux *http.ServeMux, svc vmService) {
	h := &VMHandler{svc: svc}
	mux.HandleFunc("GET /api/vms", h.listVMs)
	mux.HandleFunc("POST /api/vms", h.createVM)
	mux.HandleFunc("GET /api/vms/{id}", h.getVM)
	mux.HandleFunc("POST /api/vms/{id}/start", h.startVM)
	mux.HandleFunc("POST /api/vms/{id}/stop", h.stopVM)
	mux.HandleFunc("POST /api/vms/{id}/force-stop", h.forceStopVM)
	mux.HandleFunc("POST /api/vms/{id}/reboot", h.rebootVM)
	mux.HandleFunc("POST /api/vms/{id}/pause", h.pauseVM)
	mux.HandleFunc("POST /api/vms/{id}/resume", h.resumeVM)
	mux.HandleFunc("DELETE /api/vms/{id}", h.deleteVM)
	mux.HandleFunc("GET /api/vms/{id}/snapshots", h.listSnapshots)
	mux.HandleFunc("POST /api/vms/{id}/snapshots", h.createSnapshot)
	mux.HandleFunc("POST /api/vms/{id}/snapshots/{name}/revert", h.revertSnapshot)
	mux.HandleFunc("DELETE /api/vms/{id}/snapshots/{name}", h.deleteSnapshot)
	mux.HandleFunc("GET /api/vms/{id}/console", h.console)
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

func (h *VMHandler) handlePowerAction(w http.ResponseWriter, r *http.Request, action string, fn func(context.Context, string) error) {
	id := r.PathValue("id")

	err := fn(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrInvalidTransition) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": err.Error()}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
			return
		}
		slog.Error(action+" vm failed", slog.String("error", err.Error()), slog.String("id", id))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("encode response failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) startVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "start", h.svc.StartVM)
}

func (h *VMHandler) stopVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "stop", h.svc.StopVM)
}

func (h *VMHandler) forceStopVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "force-stop", h.svc.ForceStopVM)
}

func (h *VMHandler) rebootVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "reboot", h.svc.RebootVM)
}

func (h *VMHandler) pauseVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "pause", h.svc.PauseVM)
}

func (h *VMHandler) resumeVM(w http.ResponseWriter, r *http.Request) {
	h.handlePowerAction(w, r, "resume", h.svc.ResumeVM)
}

func (h *VMHandler) deleteVM(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	deleteDisks := r.URL.Query().Get("delete_disks") == "true"

	err := h.svc.DeleteVM(r.Context(), id, deleteDisks)
	if err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("delete vm failed", slog.String("error", err.Error()), slog.String("id", id))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("encode response failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) listSnapshots(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	snaps, err := h.svc.ListSnapshots(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("list snapshots failed", slog.String("error", err.Error()), slog.String("id", id))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(snaps); err != nil {
		slog.Error("encode snapshots failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) createSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req service.CreateSnapshotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	snap, err := h.svc.CreateSnapshot(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("create snapshot failed", slog.String("error", err.Error()), slog.String("id", id))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(snap); err != nil {
		slog.Error("encode snapshot failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) revertSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	name := r.PathValue("name")

	if err := h.svc.RevertSnapshot(r.Context(), id, name); err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrSnapshotNotFound) {
			http.Error(w, `{"error":"snapshot not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("revert snapshot failed", slog.String("error", err.Error()), slog.String("id", id), slog.String("name", name))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("encode response failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) deleteSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	name := r.PathValue("name")

	if err := h.svc.DeleteSnapshot(r.Context(), id, name); err != nil {
		if errors.Is(err, service.ErrVMNotFound) {
			http.Error(w, `{"error":"vm not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrSnapshotNotFound) {
			http.Error(w, `{"error":"snapshot not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("delete snapshot failed", slog.String("error", err.Error()), slog.String("id", id), slog.String("name", name))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("encode response failed", slog.String("error", err.Error()))
	}
}

func (h *VMHandler) console(w http.ResponseWriter, r *http.Request) {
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

	if vm.VNCPort <= 0 {
		http.Error(w, `{"error":"vnc not available"}`, http.StatusServiceUnavailable)
		return
	}

	target := fmt.Sprintf("127.0.0.1:%d", vm.VNCPort)
	if err := proxy.ProxyWebSocketToTCP(w, r, target); err != nil {
		slog.Error("websocket proxy failed", slog.String("error", err.Error()), slog.String("id", id))
	}
}
