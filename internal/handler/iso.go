package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type isoService interface {
	ListISOs(ctx context.Context) ([]service.ISOInfo, error)
	UploadISO(ctx context.Context, filename string, r io.Reader) (*service.ISOInfo, error)
	DownloadISO(ctx context.Context, url, filename string) (*service.DownloadProgress, error)
	GetDownloadProgress(ctx context.Context, id string) (*service.DownloadProgress, error)
}

type ISOHandler struct {
	svc isoService
}

func AddISORoute(mux *http.ServeMux, svc isoService) {
	h := &ISOHandler{svc: svc}
	mux.HandleFunc("GET /api/storage/isos", h.listISOs)
	mux.HandleFunc("POST /api/storage/isos/upload", h.uploadISO)
	mux.HandleFunc("POST /api/storage/isos/download", h.downloadISO)
	mux.HandleFunc("GET /api/storage/isos/download/{id}", h.getDownloadProgress)
}

func (h *ISOHandler) listISOs(w http.ResponseWriter, r *http.Request) {
	isos, err := h.svc.ListISOs(r.Context())
	if err != nil {
		slog.Error("list isos failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(isos); err != nil {
		slog.Error("encode isos failed", slog.String("error", err.Error()))
	}
}

func (h *ISOHandler) uploadISO(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"file field is required"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	info, err := h.svc.UploadISO(r.Context(), header.Filename, file)
	if err != nil {
		if errors.Is(err, service.ErrInvalidISOExtension) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "file must have .iso extension"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
			return
		}
		slog.Error("upload iso failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(info); err != nil {
		slog.Error("encode uploaded iso failed", slog.String("error", err.Error()))
	}
}

type downloadISORequest struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
}

func (h *ISOHandler) downloadISO(w http.ResponseWriter, r *http.Request) {
	var req downloadISORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.URL == "" || req.Filename == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]string{"error": "url and filename are required"}); err != nil {
			slog.Error("encode error failed", slog.String("error", err.Error()))
		}
		return
	}

	progress, err := h.svc.DownloadISO(r.Context(), req.URL, req.Filename)
	if err != nil {
		if errors.Is(err, service.ErrInvalidISOExtension) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "filename must have .iso extension"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
			return
		}
		slog.Error("start iso download failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(progress); err != nil {
		slog.Error("encode download progress failed", slog.String("error", err.Error()))
	}
}

func (h *ISOHandler) getDownloadProgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"download id is required"}`, http.StatusBadRequest)
		return
	}

	progress, err := h.svc.GetDownloadProgress(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrDownloadNotFound) {
			http.Error(w, `{"error":"download not found"}`, http.StatusNotFound)
			return
		}
		slog.Error("get download progress failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(progress); err != nil {
		slog.Error("encode download progress failed", slog.String("error", err.Error()))
	}
}
