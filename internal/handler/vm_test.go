package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jurabek/kvmd/internal/service"
)

type mockVMService struct {
	listVMs  func(ctx context.Context) ([]service.VMSummary, error)
	getVM    func(ctx context.Context, id string) (*service.VMDetail, error)
	createVM func(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error)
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

func (m *mockVMService) CreateVM(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error) {
	if m.createVM != nil {
		return m.createVM(ctx, req)
	}
	return nil, errors.New("not implemented")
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

func TestCreateVM_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.createVM = func(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error) {
		return &service.VMDetail{
			Name:        req.Name,
			UUID:        "01020304-0506-0708-090a-0b0c0d0e0f10",
			State:       service.VMStateShutoff,
			CPUCount:    uint16(req.CPU),
			RAMBytes:    req.RAM,
			VNCPort:     -1,
			Disks:       []service.DiskInfo{{Device: "disk", Path: "/var/lib/kvmd/images/test-vm.qcow2", Format: "qcow2", Bus: "virtio"}},
			NICs:        []service.NICInfo{{MAC: "52:54:00:aa:bb:cc", Network: "default", Model: "virtio"}},
			IPs:         nil,
			BootMode:    "bios",
			DisplayType: "vnc",
		}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := `{"name":"test-vm","cpu":2,"ram":2147483648,"disk_size":21474836480,"network":"default","boot_mode":"bios"}`
	req := httptest.NewRequest(http.MethodPost, "/api/vms", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var vm service.VMDetail
	if err := json.NewDecoder(rec.Body).Decode(&vm); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if vm.Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vm.Name)
	}
}

func TestCreateVM_invalidBody(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/vms", strings.NewReader("not json"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateVM_validationError(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := `{"name":"","cpu":0,"ram":0,"disk_size":0,"network":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/vms", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var resp map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["error"] != "validation failed" {
		t.Errorf("expected error 'validation failed', got %v", resp["error"])
	}
	fields, ok := resp["fields"].(map[string]any)
	if !ok {
		t.Fatal("expected fields in response")
	}
	if len(fields) == 0 {
		t.Error("expected validation fields")
	}
}

func TestCreateVM_serviceError(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.createVM = func(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error) {
		return nil, errors.New("libvirt error")
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := `{"name":"test-vm","cpu":2,"ram":2147483648,"disk_size":21474836480,"network":"default"}`
	req := httptest.NewRequest(http.MethodPost, "/api/vms", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
