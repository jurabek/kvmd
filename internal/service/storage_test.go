package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockStorageLibvirt struct {
	listAllPools func(int32, golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error)
	getPoolInfo  func(golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error)
	lookupPool   func(string) (golibvirt.StoragePool, error)
	definePool   func(string, uint32) (golibvirt.StoragePool, error)
	createPool   func(golibvirt.StoragePool, golibvirt.StoragePoolCreateFlags) error
	buildPool    func(golibvirt.StoragePool, golibvirt.StoragePoolBuildFlags) error
}

func (m *mockStorageLibvirt) ConnectListAllStoragePools(n int32, f golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error) {
	return m.listAllPools(n, f)
}

func (m *mockStorageLibvirt) StoragePoolGetInfo(pool golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error) {
	return m.getPoolInfo(pool)
}

func (m *mockStorageLibvirt) StoragePoolLookupByName(name string) (golibvirt.StoragePool, error) {
	return m.lookupPool(name)
}

func (m *mockStorageLibvirt) StoragePoolDefineXML(xml string, flags uint32) (golibvirt.StoragePool, error) {
	return m.definePool(xml, flags)
}

func (m *mockStorageLibvirt) StoragePoolCreate(pool golibvirt.StoragePool, flags golibvirt.StoragePoolCreateFlags) error {
	return m.createPool(pool, flags)
}

func (m *mockStorageLibvirt) StoragePoolBuild(pool golibvirt.StoragePool, flags golibvirt.StoragePoolBuildFlags) error {
	return m.buildPool(pool, flags)
}

func newDefaultStorageMock() *mockStorageLibvirt {
	return &mockStorageLibvirt{
		listAllPools: func(int32, golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error) {
			return []golibvirt.StoragePool{{Name: "default"}}, 1, nil
		},
		getPoolInfo: func(pool golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error) {
			return 2, 107374182400, 21474836480, 85899345920, nil
		},
		lookupPool: func(name string) (golibvirt.StoragePool, error) {
			if name == "default" {
				return golibvirt.StoragePool{Name: "default"}, nil
			}
			return golibvirt.StoragePool{}, errors.New("pool not found")
		},
		definePool: func(xml string, flags uint32) (golibvirt.StoragePool, error) {
			return golibvirt.StoragePool{Name: "new-pool"}, nil
		},
		createPool: func(pool golibvirt.StoragePool, flags golibvirt.StoragePoolCreateFlags) error {
			return nil
		},
		buildPool: func(pool golibvirt.StoragePool, flags golibvirt.StoragePoolBuildFlags) error {
			return nil
		},
	}
}

func TestListPools_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	pools, err := svc.ListPools(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(pools) != 1 {
		t.Fatalf("expected 1 pool, got %d", len(pools))
	}
	if pools[0].Name != "default" {
		t.Errorf("expected pool name default, got %q", pools[0].Name)
	}
	if pools[0].Capacity != 107374182400 {
		t.Errorf("expected capacity 107374182400, got %d", pools[0].Capacity)
	}
	if pools[0].Allocation != 21474836480 {
		t.Errorf("expected allocation 21474836480, got %d", pools[0].Allocation)
	}
	if pools[0].Available != 85899345920 {
		t.Errorf("expected available 85899345920, got %d", pools[0].Available)
	}
}

func TestListPools_empty(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.listAllPools = func(int32, golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error) {
		return []golibvirt.StoragePool{}, 0, nil
	}
	svc := NewStorageService(mock)

	pools, err := svc.ListPools(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pools) != 0 {
		t.Errorf("expected 0 pools, got %d", len(pools))
	}
}

func TestListPools_listError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.listAllPools = func(int32, golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error) {
		return nil, 0, errors.New("connection refused")
	}
	svc := NewStorageService(mock)

	_, err := svc.ListPools(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListPools_getInfoError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.getPoolInfo = func(pool golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error) {
		return 0, 0, 0, 0, errors.New("info failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.ListPools(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreatePool_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	pool, err := svc.CreatePool(context.Background(), CreatePoolRequest{
		Name: "new-pool",
		Path: "/var/lib/kvmd/new-pool",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pool.Name != "new-pool" {
		t.Errorf("expected pool name new-pool, got %q", pool.Name)
	}
	if pool.Capacity != 107374182400 {
		t.Errorf("expected capacity 107374182400, got %d", pool.Capacity)
	}
}

func TestCreatePool_alreadyExists(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	_, err := svc.CreatePool(context.Background(), CreatePoolRequest{
		Name: "default",
		Path: "/var/lib/kvmd/images",
	})
	if !errors.Is(err, ErrPoolExists) {
		t.Fatalf("expected ErrPoolExists, got %v", err)
	}
}

func TestCreatePool_defineError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.definePool = func(xml string, flags uint32) (golibvirt.StoragePool, error) {
		return golibvirt.StoragePool{}, errors.New("define failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.CreatePool(context.Background(), CreatePoolRequest{
		Name: "new-pool",
		Path: "/var/lib/kvmd/new-pool",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreatePool_buildError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.buildPool = func(pool golibvirt.StoragePool, flags golibvirt.StoragePoolBuildFlags) error {
		return errors.New("build failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.CreatePool(context.Background(), CreatePoolRequest{
		Name: "new-pool",
		Path: "/var/lib/kvmd/new-pool",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreatePool_startError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.createPool = func(pool golibvirt.StoragePool, flags golibvirt.StoragePoolCreateFlags) error {
		return errors.New("start failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.CreatePool(context.Background(), CreatePoolRequest{
		Name: "new-pool",
		Path: "/var/lib/kvmd/new-pool",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
