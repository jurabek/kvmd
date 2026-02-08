package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jurabek/kvmd/internal/service"
)

type mockVMService struct {
	listVMs        func(ctx context.Context) ([]service.VMSummary, error)
	getVM          func(ctx context.Context, id string) (*service.VMDetail, error)
	createVM       func(ctx context.Context, req service.CreateVMRequest) (*service.VMDetail, error)
	startVM        func(ctx context.Context, id string) error
	stopVM         func(ctx context.Context, id string) error
	forceStopVM    func(ctx context.Context, id string) error
	rebootVM       func(ctx context.Context, id string) error
	pauseVM        func(ctx context.Context, id string) error
	resumeVM       func(ctx context.Context, id string) error
	deleteVM       func(ctx context.Context, id string, deleteDisks bool) error
	listSnapshots  func(ctx context.Context, id string) ([]service.Snapshot, error)
	createSnapshot func(ctx context.Context, id string, req service.CreateSnapshotRequest) (*service.Snapshot, error)
	revertSnapshot func(ctx context.Context, id string, name string) error
	deleteSnapshot func(ctx context.Context, id string, name string) error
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

func (m *mockVMService) StartVM(ctx context.Context, id string) error {
	if m.startVM != nil {
		return m.startVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) StopVM(ctx context.Context, id string) error {
	if m.stopVM != nil {
		return m.stopVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) ForceStopVM(ctx context.Context, id string) error {
	if m.forceStopVM != nil {
		return m.forceStopVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) RebootVM(ctx context.Context, id string) error {
	if m.rebootVM != nil {
		return m.rebootVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) PauseVM(ctx context.Context, id string) error {
	if m.pauseVM != nil {
		return m.pauseVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) ResumeVM(ctx context.Context, id string) error {
	if m.resumeVM != nil {
		return m.resumeVM(ctx, id)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) DeleteVM(ctx context.Context, id string, deleteDisks bool) error {
	if m.deleteVM != nil {
		return m.deleteVM(ctx, id, deleteDisks)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) ListSnapshots(ctx context.Context, id string) ([]service.Snapshot, error) {
	if m.listSnapshots != nil {
		return m.listSnapshots(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockVMService) CreateSnapshot(ctx context.Context, id string, req service.CreateSnapshotRequest) (*service.Snapshot, error) {
	if m.createSnapshot != nil {
		return m.createSnapshot(ctx, id, req)
	}
	return nil, errors.New("not implemented")
}

func (m *mockVMService) RevertSnapshot(ctx context.Context, id string, name string) error {
	if m.revertSnapshot != nil {
		return m.revertSnapshot(ctx, id, name)
	}
	return errors.New("not implemented")
}

func (m *mockVMService) DeleteSnapshot(ctx context.Context, id string, name string) error {
	if m.deleteSnapshot != nil {
		return m.deleteSnapshot(ctx, id, name)
	}
	return errors.New("not implemented")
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

func testPowerAction(t *testing.T, method, path string, mockFn func(*mockVMService), wantStatus int) {
	t.Helper()
	mock := newHandlerMock()
	mockFn(mock)

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Errorf("expected status %d, got %d", wantStatus, rec.Code)
	}
}

func TestStartVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/start", func(m *mockVMService) {
		m.startVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestStartVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/start", func(m *mockVMService) {
		m.startVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestStartVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/start", func(m *mockVMService) {
		m.startVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is already running", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestStartVM_handler_internalError(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/start", func(m *mockVMService) {
		m.startVM = func(ctx context.Context, id string) error { return errors.New("libvirt error") }
	}, http.StatusInternalServerError)
}

func TestStopVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/stop", func(m *mockVMService) {
		m.stopVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestStopVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/stop", func(m *mockVMService) {
		m.stopVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestStopVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/stop", func(m *mockVMService) {
		m.stopVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is not running", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestForceStopVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/force-stop", func(m *mockVMService) {
		m.forceStopVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestForceStopVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/force-stop", func(m *mockVMService) {
		m.forceStopVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestForceStopVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/force-stop", func(m *mockVMService) {
		m.forceStopVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is not running", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestRebootVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/reboot", func(m *mockVMService) {
		m.rebootVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestRebootVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/reboot", func(m *mockVMService) {
		m.rebootVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestRebootVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/reboot", func(m *mockVMService) {
		m.rebootVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is not running", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestStartVM_handler_responseBody(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.startVM = func(ctx context.Context, id string) error { return nil }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/start", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var resp map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %q", resp["status"])
	}
}

func TestPauseVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/pause", func(m *mockVMService) {
		m.pauseVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestPauseVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/pause", func(m *mockVMService) {
		m.pauseVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestPauseVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/pause", func(m *mockVMService) {
		m.pauseVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is not running", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestPauseVM_handler_internalError(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/pause", func(m *mockVMService) {
		m.pauseVM = func(ctx context.Context, id string) error { return errors.New("libvirt error") }
	}, http.StatusInternalServerError)
}

func TestResumeVM_handler_success(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/resume", func(m *mockVMService) {
		m.resumeVM = func(ctx context.Context, id string) error { return nil }
	}, http.StatusOK)
}

func TestResumeVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/resume", func(m *mockVMService) {
		m.resumeVM = func(ctx context.Context, id string) error { return service.ErrVMNotFound }
	}, http.StatusNotFound)
}

func TestResumeVM_handler_conflict(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/resume", func(m *mockVMService) {
		m.resumeVM = func(ctx context.Context, id string) error {
			return fmt.Errorf("%w: vm is not paused", service.ErrInvalidTransition)
		}
	}, http.StatusConflict)
}

func TestResumeVM_handler_internalError(t *testing.T) {
	t.Parallel()
	testPowerAction(t, http.MethodPost, "/api/vms/some-uuid/resume", func(m *mockVMService) {
		m.resumeVM = func(ctx context.Context, id string) error { return errors.New("libvirt error") }
	}, http.StatusInternalServerError)
}

func testDeleteVM(t *testing.T, path string, mockFn func(*mockVMService), wantStatus int) {
	t.Helper()
	mock := newHandlerMock()
	mockFn(mock)

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Errorf("expected status %d, got %d", wantStatus, rec.Code)
	}
}

func TestDeleteVM_handler_success(t *testing.T) {
	t.Parallel()
	testDeleteVM(t, "/api/vms/some-uuid", func(m *mockVMService) {
		m.deleteVM = func(ctx context.Context, id string, deleteDisks bool) error {
			if deleteDisks {
				t.Error("expected deleteDisks=false")
			}
			return nil
		}
	}, http.StatusOK)
}

func TestDeleteVM_handler_withDeleteDisks(t *testing.T) {
	t.Parallel()
	testDeleteVM(t, "/api/vms/some-uuid?delete_disks=true", func(m *mockVMService) {
		m.deleteVM = func(ctx context.Context, id string, deleteDisks bool) error {
			if !deleteDisks {
				t.Error("expected deleteDisks=true")
			}
			return nil
		}
	}, http.StatusOK)
}

func TestDeleteVM_handler_notFound(t *testing.T) {
	t.Parallel()
	testDeleteVM(t, "/api/vms/some-uuid", func(m *mockVMService) {
		m.deleteVM = func(ctx context.Context, id string, deleteDisks bool) error {
			return service.ErrVMNotFound
		}
	}, http.StatusNotFound)
}

func TestDeleteVM_handler_internalError(t *testing.T) {
	t.Parallel()
	testDeleteVM(t, "/api/vms/some-uuid", func(m *mockVMService) {
		m.deleteVM = func(ctx context.Context, id string, deleteDisks bool) error {
			return errors.New("libvirt error")
		}
	}, http.StatusInternalServerError)
}

func TestListSnapshots_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.listSnapshots = func(ctx context.Context, id string) ([]service.Snapshot, error) {
		return []service.Snapshot{
			{Name: "snap1", State: "shutoff", CreatedAt: 1700000000},
		}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/snapshots", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var snaps []service.Snapshot
	if err := json.NewDecoder(rec.Body).Decode(&snaps); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snaps))
	}
	if snaps[0].Name != "snap1" {
		t.Errorf("expected name snap1, got %q", snaps[0].Name)
	}
}

func TestListSnapshots_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.listSnapshots = func(ctx context.Context, id string) ([]service.Snapshot, error) {
		return nil, service.ErrVMNotFound
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/snapshots", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCreateSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.createSnapshot = func(ctx context.Context, id string, req service.CreateSnapshotRequest) (*service.Snapshot, error) {
		return &service.Snapshot{Name: req.Name, State: "shutoff"}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := strings.NewReader(`{"name":"snap1","description":"test"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var snap service.Snapshot
	if err := json.NewDecoder(rec.Body).Decode(&snap); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if snap.Name != "snap1" {
		t.Errorf("expected name snap1, got %q", snap.Name)
	}
}

func TestCreateSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.createSnapshot = func(ctx context.Context, id string, req service.CreateSnapshotRequest) (*service.Snapshot, error) {
		return nil, service.ErrVMNotFound
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := strings.NewReader(`{"name":"snap1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCreateSnapshot_invalidBody(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	body := strings.NewReader(`not json`)
	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeleteVM_handler_responseBody(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.deleteVM = func(ctx context.Context, id string, deleteDisks bool) error { return nil }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/vms/some-uuid", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var resp map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %q", resp["status"])
	}
}

func TestRevertSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.revertSnapshot = func(ctx context.Context, id string, name string) error { return nil }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots/snap1/revert", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestRevertSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.revertSnapshot = func(ctx context.Context, id string, name string) error { return service.ErrVMNotFound }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots/snap1/revert", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestRevertSnapshot_snapshotNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.revertSnapshot = func(ctx context.Context, id string, name string) error { return service.ErrSnapshotNotFound }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodPost, "/api/vms/some-uuid/snapshots/snap1/revert", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.deleteSnapshot = func(ctx context.Context, id string, name string) error { return nil }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/vms/some-uuid/snapshots/snap1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestDeleteSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.deleteSnapshot = func(ctx context.Context, id string, name string) error { return service.ErrVMNotFound }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/vms/some-uuid/snapshots/snap1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteSnapshot_snapshotNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.deleteSnapshot = func(ctx context.Context, id string, name string) error { return service.ErrSnapshotNotFound }

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodDelete, "/api/vms/some-uuid/snapshots/snap1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestConsole_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return nil, service.ErrVMNotFound
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/console", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestConsole_vncNotAvailable(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return &service.VMDetail{
			Name:    "test-vm",
			UUID:    "01020304-0506-0708-090a-0b0c0d0e0f10",
			State:   service.VMStateRunning,
			VNCPort: -1,
		}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/console", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "vnc not available") {
		t.Errorf("expected error message about vnc not available, got %q", body)
	}
}

func TestConsole_success(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return &service.VMDetail{
			Name:    "test-vm",
			UUID:    "01020304-0506-0708-090a-0b0c0d0e0f10",
			State:   service.VMStateRunning,
			VNCPort: 5900,
		}, nil
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/console", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	// The console endpoint should attempt to upgrade to WebSocket
	// In a test environment without actual WebSocket client, we expect
	// the response to either be a WebSocket upgrade or an error
	// We just verify the handler was called and VM was found
	if rec.Code != http.StatusSwitchingProtocols && rec.Code != http.StatusBadRequest {
		// StatusSwitchingProtocols would be successful WebSocket upgrade
		// BadRequest might happen if the request isn't a proper WebSocket handshake
		// Either is acceptable for a unit test
		t.Logf("got status %d (WebSocket upgrade or error expected)", rec.Code)
	}

	// Verify we didn't get a 404 (VM not found) or 503 (VNC not available)
	if rec.Code == http.StatusNotFound {
		t.Error("should not get 404 for existing VM")
	}
	if rec.Code == http.StatusServiceUnavailable {
		t.Error("should not get 503 when VNC port is set")
	}
}

func TestConsole_internalError(t *testing.T) {
	t.Parallel()
	mock := newHandlerMock()
	mock.getVM = func(ctx context.Context, id string) (*service.VMDetail, error) {
		return nil, errors.New("libvirt connection lost")
	}

	mux := http.NewServeMux()
	AddVMRoute(mux, mock)

	req := httptest.NewRequest(http.MethodGet, "/api/vms/some-uuid/console", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
