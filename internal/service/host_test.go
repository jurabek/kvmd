package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockLibvirt struct {
	nodeInfo       func() ([32]int8, uint64, int32, int32, int32, int32, int32, int32, error)
	freeMemory     func() (uint64, error)
	libVersion     func() (uint64, error)
	hvVersion      func() (uint64, error)
	capabilities   func() (string, error)
	listPools      func(int32) ([]string, error)
	lookupPool     func(string) (golibvirt.StoragePool, error)
	getPoolInfo    func(golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error)
}

func (m *mockLibvirt) NodeGetInfo() ([32]int8, uint64, int32, int32, int32, int32, int32, int32, error) {
	return m.nodeInfo()
}

func (m *mockLibvirt) NodeGetFreeMemory() (uint64, error) {
	return m.freeMemory()
}

func (m *mockLibvirt) ConnectGetLibVersion() (uint64, error) {
	return m.libVersion()
}

func (m *mockLibvirt) ConnectGetVersion() (uint64, error) {
	return m.hvVersion()
}

func (m *mockLibvirt) ConnectGetCapabilities() (string, error) {
	return m.capabilities()
}

func (m *mockLibvirt) ConnectListStoragePools(maxnames int32) ([]string, error) {
	return m.listPools(maxnames)
}

func (m *mockLibvirt) StoragePoolLookupByName(name string) (golibvirt.StoragePool, error) {
	return m.lookupPool(name)
}

func (m *mockLibvirt) StoragePoolGetInfo(pool golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error) {
	return m.getPoolInfo(pool)
}

func newDefaultMock() *mockLibvirt {
	model := [32]int8{}
	for i, c := range []byte("x86_64") {
		model[i] = int8(c)
	}

	return &mockLibvirt{
		nodeInfo: func() ([32]int8, uint64, int32, int32, int32, int32, int32, int32, error) {
			return model, 16777216, 8, 3600, 1, 1, 4, 2, nil
		},
		freeMemory: func() (uint64, error) {
			return 8589934592, nil
		},
		libVersion: func() (uint64, error) {
			return 10003000, nil // 10.3.0
		},
		hvVersion: func() (uint64, error) {
			return 8002000, nil // 8.2.0
		},
		capabilities: func() (string, error) {
			return `<capabilities><host><cpu><arch>x86_64</arch></cpu></host><guest><arch name='x86_64'><domain type='kvm'/></arch></guest></capabilities>`, nil
		},
		listPools: func(int32) ([]string, error) {
			return []string{"default"}, nil
		},
		lookupPool: func(name string) (golibvirt.StoragePool, error) {
			return golibvirt.StoragePool{Name: name}, nil
		},
		getPoolInfo: func(pool golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error) {
			return 2, 107374182400, 21474836480, 85899345920, nil // running, 100GB, 20GB used, 80GB free
		},
	}
}

func TestGetHostInfo_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	svc := NewHostService(mock)

	info, err := svc.GetHostInfo(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info.CPUModel != "x86_64" {
		t.Errorf("expected cpu model x86_64, got %q", info.CPUModel)
	}
	if info.CPUCores != 8 {
		t.Errorf("expected 8 cores, got %d", info.CPUCores)
	}
	if info.TotalRAM != 16777216*1024 {
		t.Errorf("expected total ram %d, got %d", 16777216*1024, info.TotalRAM)
	}
	if info.FreeRAM != 8589934592 {
		t.Errorf("expected free ram 8589934592, got %d", info.FreeRAM)
	}
	if info.LibvirtVer != "10.3.0" {
		t.Errorf("expected libvirt version 10.3.0, got %q", info.LibvirtVer)
	}
	if info.QEMUVer != "8.2.0" {
		t.Errorf("expected qemu version 8.2.0, got %q", info.QEMUVer)
	}
	if !info.KVMAvailable {
		t.Error("expected kvm available")
	}
	if len(info.StoragePools) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(info.StoragePools))
	}
	pool := info.StoragePools[0]
	if pool.Name != "default" {
		t.Errorf("expected pool name default, got %q", pool.Name)
	}
	if pool.Capacity != 107374182400 {
		t.Errorf("expected capacity 107374182400, got %d", pool.Capacity)
	}
}

func TestGetHostInfo_noKVM(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	mock.capabilities = func() (string, error) {
		return `<capabilities><host><cpu><arch>x86_64</arch></cpu></host><guest><arch name='x86_64'><domain type='qemu'/></arch></guest></capabilities>`, nil
	}
	svc := NewHostService(mock)

	info, err := svc.GetHostInfo(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.KVMAvailable {
		t.Error("expected kvm not available")
	}
}

func TestGetHostInfo_noPools(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	mock.listPools = func(int32) ([]string, error) {
		return []string{}, nil
	}
	svc := NewHostService(mock)

	info, err := svc.GetHostInfo(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.StoragePools) != 0 {
		t.Errorf("expected 0 pools, got %d", len(info.StoragePools))
	}
}

func TestGetHostInfo_nodeInfoError(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	mock.nodeInfo = func() ([32]int8, uint64, int32, int32, int32, int32, int32, int32, error) {
		return [32]int8{}, 0, 0, 0, 0, 0, 0, 0, errors.New("connection refused")
	}
	svc := NewHostService(mock)

	_, err := svc.GetHostInfo(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetHostInfo_freeMemoryError(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	mock.freeMemory = func() (uint64, error) {
		return 0, errors.New("failed")
	}
	svc := NewHostService(mock)

	_, err := svc.GetHostInfo(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetHostInfo_poolLookupError(t *testing.T) {
	t.Parallel()
	mock := newDefaultMock()
	mock.lookupPool = func(name string) (golibvirt.StoragePool, error) {
		return golibvirt.StoragePool{}, errors.New("pool not found")
	}
	svc := NewHostService(mock)

	_, err := svc.GetHostInfo(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFormatVersion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		v    uint64
		want string
	}{
		{name: "10.3.0", v: 10003000, want: "10.3.0"},
		{name: "8.2.0", v: 8002000, want: "8.2.0"},
		{name: "0.0.0", v: 0, want: "0.0.0"},
		{name: "1.2.3", v: 1002003, want: "1.2.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := formatVersion(tt.v)
			if got != tt.want {
				t.Errorf("formatVersion(%d) = %q, want %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestInt8ArrayToString(t *testing.T) {
	t.Parallel()
	arr := [32]int8{}
	for i, c := range []byte("x86_64") {
		arr[i] = int8(c)
	}
	got := int8ArrayToString(arr)
	if got != "x86_64" {
		t.Errorf("expected x86_64, got %q", got)
	}
}
