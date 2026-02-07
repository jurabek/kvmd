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

type mockHostService struct {
	getHostInfo func(ctx context.Context) (*service.HostInfo, error)
}

func (m *mockHostService) GetHostInfo(ctx context.Context) (*service.HostInfo, error) {
	return m.getHostInfo(ctx)
}

func TestGetHost_success(t *testing.T) {
	t.Parallel()
	mock := &mockHostService{
		getHostInfo: func(ctx context.Context) (*service.HostInfo, error) {
			return &service.HostInfo{
				CPUModel:     "x86_64",
				CPUCores:     8,
				TotalRAM:     17179869184,
				FreeRAM:      8589934592,
				LibvirtVer:   "10.3.0",
				QEMUVer:      "8.2.0",
				KVMAvailable: true,
				StoragePools: []service.StoragePoolUsage{
					{Name: "default", State: 2, Capacity: 107374182400, Allocation: 21474836480, Available: 85899345920},
				},
			}, nil
		},
	}

	mux := http.NewServeMux()
	AddHostRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/host", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var info service.HostInfo
	if err := json.NewDecoder(rec.Body).Decode(&info); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if info.CPUModel != "x86_64" {
		t.Errorf("expected cpu model x86_64, got %q", info.CPUModel)
	}
	if info.CPUCores != 8 {
		t.Errorf("expected 8 cores, got %d", info.CPUCores)
	}
	if !info.KVMAvailable {
		t.Error("expected kvm available")
	}
	if len(info.StoragePools) != 1 {
		t.Errorf("expected 1 pool, got %d", len(info.StoragePools))
	}
}

func TestGetHost_serviceError(t *testing.T) {
	t.Parallel()
	mock := &mockHostService{
		getHostInfo: func(ctx context.Context) (*service.HostInfo, error) {
			return nil, errors.New("libvirt down")
		},
	}

	mux := http.NewServeMux()
	AddHostRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/host", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
