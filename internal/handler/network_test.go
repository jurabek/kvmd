package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jurabek/kvmd/internal/service"
)

type mockNetworkService struct {
	listNetworks        func(ctx context.Context) ([]service.NetworkInfo, error)
	createNATNetwork    func(ctx context.Context, req service.CreateNATNetworkRequest) (*service.NetworkInfo, error)
	createBridgeNetwork func(ctx context.Context, req service.CreateBridgeNetworkRequest) (*service.NetworkInfo, error)
	deleteNetwork       func(ctx context.Context, name string) error
	getDHCPLeases       func(ctx context.Context, name string) ([]service.DHCPLease, error)
}

func (m *mockNetworkService) ListNetworks(ctx context.Context) ([]service.NetworkInfo, error) {
	return m.listNetworks(ctx)
}

func (m *mockNetworkService) CreateNATNetwork(ctx context.Context, req service.CreateNATNetworkRequest) (*service.NetworkInfo, error) {
	return m.createNATNetwork(ctx, req)
}

func (m *mockNetworkService) CreateBridgeNetwork(ctx context.Context, req service.CreateBridgeNetworkRequest) (*service.NetworkInfo, error) {
	return m.createBridgeNetwork(ctx, req)
}

func (m *mockNetworkService) DeleteNetwork(ctx context.Context, name string) error {
	return m.deleteNetwork(ctx, name)
}

func (m *mockNetworkService) GetDHCPLeases(ctx context.Context, name string) ([]service.DHCPLease, error) {
	return m.getDHCPLeases(ctx, name)
}

func TestListNetworks_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		listNetworks: func(ctx context.Context) ([]service.NetworkInfo, error) {
			return []service.NetworkInfo{
				{Name: "default", Type: "nat", Subnet: "192.168.122.0/24", Active: true},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/networks", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var nets []service.NetworkInfo
	if err := json.NewDecoder(rec.Body).Decode(&nets); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(nets) != 1 {
		t.Fatalf("expected 1 network, got %d", len(nets))
	}
	if nets[0].Name != "default" {
		t.Errorf("expected default, got %q", nets[0].Name)
	}
}

func TestListNetworks_handler_error(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		listNetworks: func(ctx context.Context) ([]service.NetworkInfo, error) {
			return nil, errors.New("connection error")
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/networks", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestCreateNATNetwork_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		createNATNetwork: func(ctx context.Context, req service.CreateNATNetworkRequest) (*service.NetworkInfo, error) {
			return &service.NetworkInfo{
				Name:      req.Name,
				Type:      "nat",
				Subnet:    req.Subnet,
				DHCPStart: req.DHCPStart,
				DHCPEnd:   req.DHCPEnd,
				Active:    true,
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`{"type":"nat","name":"test-net","subnet":"10.0.0.0/24","dhcp_start":"10.0.0.10","dhcp_end":"10.0.0.254"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var net service.NetworkInfo
	if err := json.NewDecoder(rec.Body).Decode(&net); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if net.Name != "test-net" {
		t.Errorf("expected test-net, got %q", net.Name)
	}
}

func TestCreateNATNetwork_handler_conflict(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		createNATNetwork: func(ctx context.Context, req service.CreateNATNetworkRequest) (*service.NetworkInfo, error) {
			return nil, service.ErrNetworkExists
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`{"type":"nat","name":"existing","subnet":"10.0.0.0/24","dhcp_start":"10.0.0.10","dhcp_end":"10.0.0.254"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestCreateBridgeNetwork_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		createBridgeNetwork: func(ctx context.Context, req service.CreateBridgeNetworkRequest) (*service.NetworkInfo, error) {
			return &service.NetworkInfo{
				Name:   req.Name,
				Type:   "bridge",
				Active: true,
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`{"type":"bridge","name":"br-net","bridge":"br0"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestCreateNetwork_handler_invalidType(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`{"type":"unknown","name":"test"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateNetwork_handler_validationFailed(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`{"type":"nat","name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateNetwork_handler_invalidBody(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	body := bytes.NewBufferString(`not json`)
	req := httptest.NewRequest(http.MethodPost, "/api/networks", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeleteNetwork_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		deleteNetwork: func(ctx context.Context, name string) error {
			return nil
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/networks/default", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestDeleteNetwork_handler_notFound(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		deleteNetwork: func(ctx context.Context, name string) error {
			return service.ErrNetworkNotFound
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/networks/missing", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteNetwork_handler_inUse(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		deleteNetwork: func(ctx context.Context, name string) error {
			return service.ErrNetworkInUse
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/networks/default", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestGetDHCPLeases_handler_success(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		getDHCPLeases: func(ctx context.Context, name string) ([]service.DHCPLease, error) {
			return []service.DHCPLease{
				{IP: "192.168.122.100", MAC: "aa:bb:cc:dd:ee:ff", Hostname: "myhost"},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/networks/default/leases", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var leases []service.DHCPLease
	if err := json.NewDecoder(rec.Body).Decode(&leases); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(leases) != 1 {
		t.Fatalf("expected 1 lease, got %d", len(leases))
	}
	if leases[0].IP != "192.168.122.100" {
		t.Errorf("expected IP 192.168.122.100, got %q", leases[0].IP)
	}
}

func TestGetDHCPLeases_handler_notFound(t *testing.T) {
	t.Parallel()
	mock := &mockNetworkService{
		getDHCPLeases: func(ctx context.Context, name string) ([]service.DHCPLease, error) {
			return nil, service.ErrNetworkNotFound
		},
	}

	mux := http.NewServeMux()
	AddNetworkRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/networks/missing/leases", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
