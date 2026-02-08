package service

import (
	"context"
	"errors"
	"fmt"

	golibvirt "github.com/digitalocean/go-libvirt"
)

var (
	ErrPoolNotFound    = errors.New("storage pool not found")
	ErrPoolExists      = errors.New("storage pool already exists")
)

type CreatePoolRequest struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func (r CreatePoolRequest) Valid() map[string]string {
	problems := make(map[string]string)
	if r.Name == "" {
		problems["name"] = "name is required"
	}
	if r.Path == "" {
		problems["path"] = "path is required"
	}
	return problems
}

type storagePoolProvider interface {
	ConnectListAllStoragePools(needResults int32, flags golibvirt.ConnectListAllStoragePoolsFlags) ([]golibvirt.StoragePool, uint32, error)
	StoragePoolGetInfo(pool golibvirt.StoragePool) (state uint8, capacity uint64, allocation uint64, available uint64, err error)
	StoragePoolLookupByName(name string) (golibvirt.StoragePool, error)
	StoragePoolDefineXML(xml string, flags uint32) (golibvirt.StoragePool, error)
	StoragePoolCreate(pool golibvirt.StoragePool, flags golibvirt.StoragePoolCreateFlags) error
	StoragePoolBuild(pool golibvirt.StoragePool, flags golibvirt.StoragePoolBuildFlags) error
}

type StorageService struct {
	lv storagePoolProvider
}

func NewStorageService(lv storagePoolProvider) *StorageService {
	return &StorageService{lv: lv}
}

func (s *StorageService) ListPools(ctx context.Context) ([]StoragePoolUsage, error) {
	pools, _, err := s.lv.ConnectListAllStoragePools(-1, 0)
	if err != nil {
		return nil, fmt.Errorf("list storage pools: %w", err)
	}

	result := make([]StoragePoolUsage, 0, len(pools))
	for _, pool := range pools {
		state, capacity, allocation, available, err := s.lv.StoragePoolGetInfo(pool)
		if err != nil {
			return nil, fmt.Errorf("get pool info %s: %w", pool.Name, err)
		}

		result = append(result, StoragePoolUsage{
			Name:       pool.Name,
			State:      state,
			Capacity:   capacity,
			Allocation: allocation,
			Available:  available,
		})
	}
	return result, nil
}

func (s *StorageService) CreatePool(ctx context.Context, req CreatePoolRequest) (*StoragePoolUsage, error) {
	// Check if pool already exists
	_, err := s.lv.StoragePoolLookupByName(req.Name)
	if err == nil {
		return nil, ErrPoolExists
	}

	poolXML := fmt.Sprintf(`<pool type="dir">
  <name>%s</name>
  <target>
    <path>%s</path>
  </target>
</pool>`, req.Name, req.Path)

	pool, err := s.lv.StoragePoolDefineXML(poolXML, 0)
	if err != nil {
		return nil, fmt.Errorf("define storage pool: %w", err)
	}

	if err := s.lv.StoragePoolBuild(pool, 0); err != nil {
		return nil, fmt.Errorf("build storage pool: %w", err)
	}

	if err := s.lv.StoragePoolCreate(pool, 0); err != nil {
		return nil, fmt.Errorf("start storage pool: %w", err)
	}

	state, capacity, allocation, available, err := s.lv.StoragePoolGetInfo(pool)
	if err != nil {
		return nil, fmt.Errorf("get pool info: %w", err)
	}

	return &StoragePoolUsage{
		Name:       req.Name,
		State:      state,
		Capacity:   capacity,
		Allocation: allocation,
		Available:  available,
	}, nil
}
