package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockStorageLibvirt struct {
	listAllPools    func(int32, golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error)
	getPoolInfo     func(golibvirt.StoragePool) (uint8, uint64, uint64, uint64, error)
	lookupPool      func(string) (golibvirt.StoragePool, error)
	definePool      func(string, uint32) (golibvirt.StoragePool, error)
	createPool      func(golibvirt.StoragePool, golibvirt.StoragePoolCreateFlags) error
	buildPool       func(golibvirt.StoragePool, golibvirt.StoragePoolBuildFlags) error
	listAllVols     func(golibvirt.StoragePool, int32, uint32) ([]golibvirt.StorageVol, uint32, error)
	getVolInfo      func(golibvirt.StorageVol) (int8, uint64, uint64, error)
	getVolXMLDesc   func(golibvirt.StorageVol, uint32) (string, error)
	createVol       func(golibvirt.StoragePool, string, golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error)
	deleteVol       func(golibvirt.StorageVol, golibvirt.StorageVolDeleteFlags) error
	lookupVolByName func(golibvirt.StoragePool, string) (golibvirt.StorageVol, error)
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

func (m *mockStorageLibvirt) StoragePoolListAllVolumes(pool golibvirt.StoragePool, n int32, f uint32) ([]golibvirt.StorageVol, uint32, error) {
	return m.listAllVols(pool, n, f)
}

func (m *mockStorageLibvirt) StorageVolGetInfo(vol golibvirt.StorageVol) (int8, uint64, uint64, error) {
	return m.getVolInfo(vol)
}

func (m *mockStorageLibvirt) StorageVolGetXMLDesc(vol golibvirt.StorageVol, flags uint32) (string, error) {
	return m.getVolXMLDesc(vol, flags)
}

func (m *mockStorageLibvirt) StorageVolCreateXML(pool golibvirt.StoragePool, xml string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
	return m.createVol(pool, xml, flags)
}

func (m *mockStorageLibvirt) StorageVolDelete(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
	return m.deleteVol(vol, flags)
}

func (m *mockStorageLibvirt) StorageVolLookupByName(pool golibvirt.StoragePool, name string) (golibvirt.StorageVol, error) {
	return m.lookupVolByName(pool, name)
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
		listAllVols: func(pool golibvirt.StoragePool, n int32, f uint32) ([]golibvirt.StorageVol, uint32, error) {
			return []golibvirt.StorageVol{{Name: "test.qcow2"}}, 1, nil
		},
		getVolInfo: func(vol golibvirt.StorageVol) (int8, uint64, uint64, error) {
			return 0, 10737418240, 1073741824, nil
		},
		getVolXMLDesc: func(vol golibvirt.StorageVol, flags uint32) (string, error) {
			return `<volume><target><format type="qcow2"/></target></volume>`, nil
		},
		createVol: func(pool golibvirt.StoragePool, xml string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
			return golibvirt.StorageVol{Name: "new.qcow2"}, nil
		},
		deleteVol: func(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
			return nil
		},
		lookupVolByName: func(pool golibvirt.StoragePool, name string) (golibvirt.StorageVol, error) {
			if name == "test.qcow2" {
				return golibvirt.StorageVol{Name: "test.qcow2"}, nil
			}
			return golibvirt.StorageVol{}, errors.New("vol not found")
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

func TestListVolumes_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	vols, err := svc.ListVolumes(context.Background(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vols) != 1 {
		t.Fatalf("expected 1 volume, got %d", len(vols))
	}
	if vols[0].Name != "test.qcow2" {
		t.Errorf("expected volume name test.qcow2, got %q", vols[0].Name)
	}
	if vols[0].Size != 10737418240 {
		t.Errorf("expected size 10737418240, got %d", vols[0].Size)
	}
	if vols[0].Allocation != 1073741824 {
		t.Errorf("expected allocation 1073741824, got %d", vols[0].Allocation)
	}
	if vols[0].Format != "qcow2" {
		t.Errorf("expected format qcow2, got %q", vols[0].Format)
	}
}

func TestListVolumes_poolNotFound(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	_, err := svc.ListVolumes(context.Background(), "nonexistent")
	if !errors.Is(err, ErrPoolNotFound) {
		t.Fatalf("expected ErrPoolNotFound, got %v", err)
	}
}

func TestListVolumes_empty(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.listAllVols = func(pool golibvirt.StoragePool, n int32, f uint32) ([]golibvirt.StorageVol, uint32, error) {
		return []golibvirt.StorageVol{}, 0, nil
	}
	svc := NewStorageService(mock)

	vols, err := svc.ListVolumes(context.Background(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vols) != 0 {
		t.Errorf("expected 0 volumes, got %d", len(vols))
	}
}

func TestListVolumes_listError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.listAllVols = func(pool golibvirt.StoragePool, n int32, f uint32) ([]golibvirt.StorageVol, uint32, error) {
		return nil, 0, errors.New("list failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.ListVolumes(context.Background(), "default")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListVolumes_getInfoError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.getVolInfo = func(vol golibvirt.StorageVol) (int8, uint64, uint64, error) {
		return 0, 0, 0, errors.New("info failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.ListVolumes(context.Background(), "default")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateVolume_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	vol, err := svc.CreateVolume(context.Background(), CreateVolumeRequest{
		Name: "new.qcow2",
		Size: 10737418240,
		Pool: "default",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vol.Name != "new.qcow2" {
		t.Errorf("expected volume name new.qcow2, got %q", vol.Name)
	}
	if vol.Format != "qcow2" {
		t.Errorf("expected format qcow2, got %q", vol.Format)
	}
}

func TestCreateVolume_poolNotFound(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	_, err := svc.CreateVolume(context.Background(), CreateVolumeRequest{
		Name: "new.qcow2",
		Size: 10737418240,
		Pool: "nonexistent",
	})
	if !errors.Is(err, ErrPoolNotFound) {
		t.Fatalf("expected ErrPoolNotFound, got %v", err)
	}
}

func TestCreateVolume_createError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.createVol = func(pool golibvirt.StoragePool, xml string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
		return golibvirt.StorageVol{}, errors.New("create failed")
	}
	svc := NewStorageService(mock)

	_, err := svc.CreateVolume(context.Background(), CreateVolumeRequest{
		Name: "new.qcow2",
		Size: 10737418240,
		Pool: "default",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteVolume_success(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	err := svc.DeleteVolume(context.Background(), "default", "test.qcow2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteVolume_poolNotFound(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	err := svc.DeleteVolume(context.Background(), "nonexistent", "test.qcow2")
	if !errors.Is(err, ErrPoolNotFound) {
		t.Fatalf("expected ErrPoolNotFound, got %v", err)
	}
}

func TestDeleteVolume_volumeNotFound(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	svc := NewStorageService(mock)

	err := svc.DeleteVolume(context.Background(), "default", "nonexistent.qcow2")
	if !errors.Is(err, ErrVolumeNotFound) {
		t.Fatalf("expected ErrVolumeNotFound, got %v", err)
	}
}

func TestDeleteVolume_deleteError(t *testing.T) {
	t.Parallel()
	mock := newDefaultStorageMock()
	mock.deleteVol = func(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
		return errors.New("delete failed")
	}
	svc := NewStorageService(mock)

	err := svc.DeleteVolume(context.Background(), "default", "test.qcow2")
	if err == nil {
		t.Fatal("expected error")
	}
}
