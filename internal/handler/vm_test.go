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
	getVM   func(ctx context.Context, id string) (*service.VMDetail, error)
}

func (m *mockVMService) ListVMs(ctx context.Context) ([]service.VMSummary, error) {
	return m.listVMs(ctx)
}

func (m *mockVMService) GetVM(ctx context.Context, id string) (*service.VMDetail, error) {
	if m.getVM != nil {
		return m.getVM(ctx, id)
	}
	return nil, service.ErrVMNotFound
}

func newHandlerMock() *mockVMService {
	return &mockVMService{
		listVMs: func(ctx context.Context) ([]service.VMSummary, error) {
			return []service.VMSummary{}, nil
		},
	}
}

func TestListVMs_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.listVMs = func(ctx context.Context) ([]service.VMSummary, error) {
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
	mock := newHandlerMock()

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
	mock := newHandlerMock()
	mock.listVMs = func(ctx context.Context) ([]service.VMSummary, error) {
		return nil, errors.New("libvirt down")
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

func TestGetVM_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return &service.VMDetail{
			Name:        "test-vm",
			UUID:        "01020304-0506-0708-090a-0b0c0d0e0f10",
			State:       service.VMStateRunning,
			CPUCount:    2,
			RAMBytes:    2147483648,
			VNCPort:     5900,
			Disks:       []service.DiskInfo{{Device: "disk", Path: "/test.qcow2", Format: "qcow2", Bus: "virtio"}},
			NICs:        []service.NICInfo{{MAC: "52:54:00:aa:bb:cc", Network: "default", Model: "virtio"}},
			IPs:         []string{"192.168.122.100"},
			BootMode:    "uefi",
			DisplayType: "vnc",
		}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/01020304-0506-0708-090a-0b0c0d0e0f10", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var vm service.VMDetail
	if err := json.NewDecoder(rec.Body).Decode(&vm); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if vm.Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vm.Name)
	}
	if vm.BootMode != "uefi" {
		t.Errorf("expected boot_mode uefi, got %q", vm.BootMode)
	}
	if len(vm.Disks) != 1 {
		t.Errorf("expected 1 disk, got %d", len(vm.Disks))
	}
	if len(vm.NICs) != 1 {
		t.Errorf("expected 1 nic, got %d", len(vm.NICs))
	}
}

func TestGetVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return nil, service.ErrVMNotFound
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/nonexistent-uuid", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestGetVM_internalError(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return nil, errors.New("libvirt connection lost")
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/01020304-0506-0708-090a-0b0c0d0e0f10", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
