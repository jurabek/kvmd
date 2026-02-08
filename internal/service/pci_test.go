package service

import (
	"os"
	"testing"
)

type mockPCIFS struct {
	readDir  func(string) ([]os.DirEntry, error)
	readFile func(string) ([]byte, error)
	readlink func(string) (string, error)
}

func (m *mockPCIFS) ReadDir(path string) ([]os.DirEntry, error) {
	if m.readDir != nil {
		return m.readDir(path)
	}
	return nil, os.ErrNotExist
}

func (m *mockPCIFS) ReadFile(path string) ([]byte, error) {
	if m.readFile != nil {
		return m.readFile(path)
	}
	return nil, os.ErrNotExist
}

func (m *mockPCIFS) Readlink(path string) (string, error) {
	if m.readlink != nil {
		return m.readlink(path)
	}
	return "", os.ErrNotExist
}

type fakeDirEntry struct {
	name  string
	isDir bool
}

func (f fakeDirEntry) Name() string               { return f.name }
func (f fakeDirEntry) IsDir() bool                { return f.isDir }
func (f fakeDirEntry) Type() os.FileMode          { return 0 }
func (f fakeDirEntry) Info() (os.FileInfo, error) { return nil, nil }

func TestListIOMMUGroups_success(t *testing.T) {
	t.Parallel()
	fs := &mockPCIFS{
		readDir: func(path string) ([]os.DirEntry, error) {
			if path == "/sys/kernel/iommu_groups" {
				return []os.DirEntry{
					fakeDirEntry{name: "1", isDir: true},
				}, nil
			}
			if path == "/sys/kernel/iommu_groups/1/devices" {
				return []os.DirEntry{
					fakeDirEntry{name: "0000:00:01.0", isDir: false},
				}, nil
			}
			return nil, os.ErrNotExist
		},
		readFile: func(path string) ([]byte, error) {
			switch path {
			case "/sys/bus/pci/devices/0000:00:01.0/vendor":
				return []byte("0x8086\n"), nil
			case "/sys/bus/pci/devices/0000:00:01.0/device":
				return []byte("0x1234\n"), nil
			case "/sys/bus/pci/devices/0000:00:01.0/class":
				return []byte("0x030200\n"), nil
			}
			return nil, os.ErrNotExist
		},
		readlink: func(path string) (string, error) {
			return "../../../../bus/pci/drivers/i915", nil
		},
	}
	svc := newPCIServiceWithFS("/sys/kernel/iommu_groups", "/sys/bus/pci/devices", fs)

	groups, err := svc.ListIOMMUGroups()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if groups[0].ID != "1" {
		t.Errorf("expected group ID 1, got %q", groups[0].ID)
	}
	if len(groups[0].Devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(groups[0].Devices))
	}
	if groups[0].Devices[0].Address != "0000:00:01.0" {
		t.Errorf("expected address 0000:00:01.0, got %q", groups[0].Devices[0].Address)
	}
	if groups[0].Devices[0].Vendor != "0x8086" {
		t.Errorf("expected vendor 0x8086, got %q", groups[0].Devices[0].Vendor)
	}
	if groups[0].Devices[0].Driver != "i915" {
		t.Errorf("expected driver i915, got %q", groups[0].Devices[0].Driver)
	}
}

func TestListIOMMUGroups_readDirError(t *testing.T) {
	t.Parallel()
	fs := &mockPCIFS{}
	svc := newPCIServiceWithFS("/sys/kernel/iommu_groups", "/sys/bus/pci/devices", fs)

	_, err := svc.ListIOMMUGroups()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListPCIDevices_success(t *testing.T) {
	t.Parallel()
	fs := &mockPCIFS{
		readDir: func(path string) ([]os.DirEntry, error) {
			return []os.DirEntry{
				fakeDirEntry{name: "0000:00:02.0", isDir: false},
			}, nil
		},
		readFile: func(path string) ([]byte, error) {
			switch path {
			case "/sys/bus/pci/devices/0000:00:02.0/vendor":
				return []byte("0x10de\n"), nil
			case "/sys/bus/pci/devices/0000:00:02.0/device":
				return []byte("0x2204\n"), nil
			case "/sys/bus/pci/devices/0000:00:02.0/class":
				return []byte("0x030200\n"), nil
			}
			return nil, os.ErrNotExist
		},
		readlink: func(path string) (string, error) {
			return "", os.ErrNotExist
		},
	}
	svc := newPCIServiceWithFS("/sys/kernel/iommu_groups", "/sys/bus/pci/devices", fs)

	devices, err := svc.ListPCIDevices()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
	if devices[0].Address != "0000:00:02.0" {
		t.Errorf("expected address 0000:00:02.0, got %q", devices[0].Address)
	}
	if devices[0].Vendor != "0x10de" {
		t.Errorf("expected vendor 0x10de, got %q", devices[0].Vendor)
	}
	if devices[0].Driver != "" {
		t.Errorf("expected empty driver, got %q", devices[0].Driver)
	}
}

func TestListPCIDevices_readDirError(t *testing.T) {
	t.Parallel()
	fs := &mockPCIFS{}
	svc := newPCIServiceWithFS("/sys/kernel/iommu_groups", "/sys/bus/pci/devices", fs)

	_, err := svc.ListPCIDevices()
	if err == nil {
		t.Fatal("expected error")
	}
}
