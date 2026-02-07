package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jurabek/kvmd/internal/service"
)

type mockVMService struct {
	listVMs func(ctx context.Context) ([]service.VMSummary, error)
}

func (m *mockVMService) ListVMs(ctx context.Context) ([]service.VMSummary, error) {
	return m.listVMs(ctx)
}

func TestListVMs_success(t *testing.T) {
	t.Parallel()
	mock := &mockVMService{
		listVMs: func(ctx context.Context) ([]service.VMSummary, error) {
			return []service.VMSummary{
				{
					Name:     "test-vm",
					UUID:     "01020304-0506-0708-090a-0b0c0d0e0f10",
					State:    service.VMStateRunning,
					CPUCount: 2,
					RAMBytes: 2147483648,
					VNCPort:  5900,
				},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var vms []service.VMSummary
	if err := json.NewDecoder(rec.Body).Decode(&vms); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(vms) != 1 {
		t.Fatalf("expected 1 vm, got %d", len(vms))
	}
	if vms[0].Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vms[0].Name)
	}
	if vms[0].State != service.VMStateRunning {
		t.Errorf("expected state running, got %q", vms[0].State)
	}
}

func TestListVMs_empty(t *testing.T) {
	t.Parallel()
	mock := &mockVMService{
		listVMs: func(ctx context.Context) ([]service.VMSummary, error) {
			return []service.VMSummary{}, nil
		},
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var vms []service.VMSummary
	if err := json.NewDecoder(rec.Body).Decode(&vms); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(vms) != 0 {
		t.Errorf("expected 0 vms, got %d", len(vms))
	}
}

func TestListVMs_serviceError(t *testing.T) {
	t.Parallel()
	mock := &mockVMService{
		listVMs: func(ctx context.Context) ([]service.VMSummary, error) {
			return nil, errors.New("libvirt down")
		},
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
