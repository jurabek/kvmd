package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/service"
)

type networkService interface {
	ListNetworks(ctx context.Context) ([]service.NetworkInfo, error)
	CreateNATNetwork(ctx context.Context, req service.CreateNATNetworkRequest) (*service.NetworkInfo, error)
	CreateBridgeNetwork(ctx context.Context, req service.CreateBridgeNetworkRequest) (*service.NetworkInfo, error)
	DeleteNetwork(ctx context.Context, name string) error
	GetDHCPLeases(ctx context.Context, name string) ([]service.DHCPLease, error)
}

type NetworkHandler struct {
	svc networkService
}

func AddNetworkRoute(mux *http.ServeMux, svc networkService) {
	h := &NetworkHandler{svc: svc}
	mux.HandleFunc("GET /api/networks", h.listNetworks)
	mux.HandleFunc("POST /api/networks", h.createNetwork)
	mux.HandleFunc("DELETE /api/networks/{name}", h.deleteNetwork)
	mux.HandleFunc("GET /api/networks/{name}/leases", h.getDHCPLeases)
}

func (h *NetworkHandler) listNetworks(w http.ResponseWriter, r *http.Request) {
	nets, err := h.svc.ListNetworks(r.Context())
	if err != nil {
		slog.Error("list networks failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(nets); err != nil {
		slog.Error("encode networks failed", slog.String("error", err.Error()))
	}
}

type createNetworkRequest struct {
	Type string `json:"type"`
	// NAT fields
	Name      string `json:"name"`
	Subnet    string `json:"subnet"`
	DHCPStart string `json:"dhcp_start"`
	DHCPEnd   string `json:"dhcp_end"`
	// bridge fields
	Bridge string `json:"bridge"`
}

func (h *NetworkHandler) createNetwork(w http.ResponseWriter, r *http.Request) {
	var req createNetworkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	switch req.Type {
	case "nat", "":
		natReq := service.CreateNATNetworkRequest{
			Name:      req.Name,
			Subnet:    req.Subnet,
			DHCPStart: req.DHCPStart,
			DHCPEnd:   req.DHCPEnd,
		}
		problems := natReq.Valid()
		if len(problems) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]any{"error": "validation failed", "fields": problems}); err != nil {
				slog.Error("encode validation error failed", slog.String("error", err.Error()))
			}
			return
		}
		net, err := h.svc.CreateNATNetwork(r.Context(), natReq)
		if err != nil {
			if errors.Is(err, service.ErrNetworkExists) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "network already exists"}); encErr != nil {
					slog.Error("encode error failed", slog.String("error", encErr.Error()))
				}
				return
			}
			slog.Error("create nat network failed", slog.String("error", err.Error()))
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(net); err != nil {
			slog.Error("encode created network failed", slog.String("error", err.Error()))
		}
	case "bridge":
		bridgeReq := service.CreateBridgeNetworkRequest{
			Name:   req.Name,
			Bridge: req.Bridge,
		}
		problems := bridgeReq.Valid()
		if len(problems) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]any{"error": "validation failed", "fields": problems}); err != nil {
				slog.Error("encode validation error failed", slog.String("error", err.Error()))
			}
			return
		}
		net, err := h.svc.CreateBridgeNetwork(r.Context(), bridgeReq)
		if err != nil {
			if errors.Is(err, service.ErrNetworkExists) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "network already exists"}); encErr != nil {
					slog.Error("encode error failed", slog.String("error", encErr.Error()))
				}
				return
			}
			slog.Error("create bridge network failed", slog.String("error", err.Error()))
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(net); err != nil {
			slog.Error("encode created network failed", slog.String("error", err.Error()))
		}
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]string{"error": "type must be nat or bridge"}); err != nil {
			slog.Error("encode error failed", slog.String("error", err.Error()))
		}
	}
}

func (h *NetworkHandler) deleteNetwork(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := h.svc.DeleteNetwork(r.Context(), name); err != nil {
		switch {
		case errors.Is(err, service.ErrNetworkNotFound):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "network not found"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
		case errors.Is(err, service.ErrNetworkInUse):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "network in use by VMs"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
		default:
			slog.Error("delete network failed", slog.String("error", err.Error()))
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *NetworkHandler) getDHCPLeases(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	leases, err := h.svc.GetDHCPLeases(r.Context(), name)
	if err != nil {
		if errors.Is(err, service.ErrNetworkNotFound) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "network not found"}); encErr != nil {
				slog.Error("encode error failed", slog.String("error", encErr.Error()))
			}
			return
		}
		slog.Error("get dhcp leases failed", slog.String("error", err.Error()))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(leases); err != nil {
		slog.Error("encode leases failed", slog.String("error", err.Error()))
	}
}
