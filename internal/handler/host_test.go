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

type mockPCIService struct {
	listIOMMUGroups func() ([]service.IOMMUGroup, error)
	listPCIDevices  func() ([]service.PCIDevice, error)
}

func (m *mockPCIService) ListIOMMUGroups() ([]service.IOMMUGroup, error) {
	if m.listIOMMUGroups != nil {
		return m.listIOMMUGroups()
	}
	return []service.IOMMUGroup{}, nil
}

func (m *mockPCIService) ListPCIDevices() ([]service.PCIDevice, error) {
	if m.listPCIDevices != nil {
		return m.listPCIDevices()
	}
	return []service.PCIDevice{}, nil
}

func newMockPCI() *mockPCIService {
	return &mockPCIService{}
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
	AddHostRoute(mux, mock, newMockPCI())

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
	AddHostRoute(mux, mock, newMockPCI())

	req := httptest.NewRequest(http.MethodGet, "/api/host", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestGetIOMMU_success(t *testing.T) {
	t.Parallel()
	hostMock := &mockHostService{
		getHostInfo: func(ctx context.Context) (*service.HostInfo, error) { return &service.HostInfo{}, nil },
	}
	pciMock := newMockPCI()
	pciMock.listIOMMUGroups = func() ([]service.IOMMUGroup, error) {
		return []service.IOMMUGroup{
			{ID: "1", Devices: []service.PCIDevice{{Address: "0000:00:01.0", Vendor: "0x8086"}}},
		}, nil
	}

	mux := http.NewServeMux()
	AddHostRoute(mux, hostMock, pciMock)

	req := httptest.NewRequest(http.MethodGet, "/api/host/iommu", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var groups []service.IOMMUGroup
	if err := json.NewDecoder(rec.Body).Decode(&groups); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
}

func TestGetPCI_success(t *testing.T) {
	t.Parallel()
	hostMock := &mockHostService{
		getHostInfo: func(ctx context.Context) (*service.HostInfo, error) { return &service.HostInfo{}, nil },
	}
	pciMock := newMockPCI()
	pciMock.listPCIDevices = func() ([]service.PCIDevice, error) {
		return []service.PCIDevice{
			{Address: "0000:00:02.0", Vendor: "0x10de"},
		}, nil
	}

	mux := http.NewServeMux()
	AddHostRoute(mux, hostMock, pciMock)

	req := httptest.NewRequest(http.MethodGet, "/api/host/pci", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var devices []service.PCIDevice
	if err := json.NewDecoder(rec.Body).Decode(&devices); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
}
