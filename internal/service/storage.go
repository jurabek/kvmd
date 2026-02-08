package service

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"

	golibvirt "github.com/digitalocean/go-libvirt"
)

var (
	ErrPoolNotFound   = errors.New("storage pool not found")
	ErrPoolExists     = errors.New("storage pool already exists")
	ErrVolumeNotFound = errors.New("storage volume not found")
)

type StorageVolume struct {
	Name       string `json:"name"`
	Size       uint64 `json:"size_bytes"`
	Allocation uint64 `json:"allocation_bytes"`
	Format     string `json:"format"`
}

type CreateVolumeRequest struct {
	Name string `json:"name"`
	Size uint64 `json:"size"`
	Pool string `json:"pool"`
}

func (r CreateVolumeRequest) Valid() map[string]string {
	problems := make(map[string]string)
	if r.Name == "" {
		problems["name"] = "name is required"
	}
	if r.Size < 1*1024*1024 {
		problems["size"] = "size must be at least 1MB"
	}
	if r.Pool == "" {
		problems["pool"] = "pool is required"
	}
	return problems
}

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
	StoragePoolListAllVolumes(Pool golibvirt.StoragePool, NeedResults int32, Flags uint32) ([]golibvirt.StorageVol, uint32, error)
	StorageVolGetInfo(Vol golibvirt.StorageVol) (Type int8, Capacity uint64, Allocation uint64, err error)
	StorageVolGetXMLDesc(Vol golibvirt.StorageVol, Flags uint32) (string, error)
	StorageVolCreateXML(Pool golibvirt.StoragePool, XML string, Flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error)
	StorageVolDelete(Vol golibvirt.StorageVol, Flags golibvirt.StorageVolDeleteFlags) error
	StorageVolLookupByName(Pool golibvirt.StoragePool, Name string) (golibvirt.StorageVol, error)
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

func (s *StorageService) ListVolumes(ctx context.Context, poolName string) ([]StorageVolume, error) {
	pool, err := s.lv.StoragePoolLookupByName(poolName)
	if err != nil {
		return nil, ErrPoolNotFound
	}

	vols, _, err := s.lv.StoragePoolListAllVolumes(pool, -1, 0)
	if err != nil {
		return nil, fmt.Errorf("list volumes: %w", err)
	}

	result := make([]StorageVolume, 0, len(vols))
	for _, vol := range vols {
		_, capacity, allocation, err := s.lv.StorageVolGetInfo(vol)
		if err != nil {
			return nil, fmt.Errorf("get volume info %s: %w", vol.Name, err)
		}

		format := parseVolFormat(s.lv, vol)

		result = append(result, StorageVolume{
			Name:       vol.Name,
			Size:       capacity,
			Allocation: allocation,
			Format:     format,
		})
	}
	return result, nil
}

func (s *StorageService) CreateVolume(ctx context.Context, req CreateVolumeRequest) (*StorageVolume, error) {
	pool, err := s.lv.StoragePoolLookupByName(req.Pool)
	if err != nil {
		return nil, ErrPoolNotFound
	}

	volXML := fmt.Sprintf(`<volume>
  <name>%s</name>
  <capacity unit="bytes">%d</capacity>
  <target>
    <format type="qcow2"/>
  </target>
</volume>`, req.Name, req.Size)

	vol, err := s.lv.StorageVolCreateXML(pool, volXML, 0)
	if err != nil {
		return nil, fmt.Errorf("create volume: %w", err)
	}

	_, capacity, allocation, err := s.lv.StorageVolGetInfo(vol)
	if err != nil {
		return nil, fmt.Errorf("get volume info: %w", err)
	}

	return &StorageVolume{
		Name:       req.Name,
		Size:       capacity,
		Allocation: allocation,
		Format:     "qcow2",
	}, nil
}

func (s *StorageService) DeleteVolume(ctx context.Context, poolName, volName string) error {
	pool, err := s.lv.StoragePoolLookupByName(poolName)
	if err != nil {
		return ErrPoolNotFound
	}

	vol, err := s.lv.StorageVolLookupByName(pool, volName)
	if err != nil {
		return ErrVolumeNotFound
	}

	if err := s.lv.StorageVolDelete(vol, 0); err != nil {
		return fmt.Errorf("delete volume: %w", err)
	}
	return nil
}

type volXMLDescProvider interface {
	StorageVolGetXMLDesc(Vol golibvirt.StorageVol, Flags uint32) (string, error)
}

func parseVolFormat(lv volXMLDescProvider, vol golibvirt.StorageVol) string {
	xmlDesc, err := lv.StorageVolGetXMLDesc(vol, 0)
	if err != nil {
		return "unknown"
	}

	type volTargetXML struct {
		Format struct {
			Type string `xml:"type,attr"`
		} `xml:"format"`
	}
	type volXML struct {
		Target volTargetXML `xml:"target"`
	}

	var v volXML
	if err := xml.Unmarshal([]byte(xmlDesc), &v); err != nil {
		return "unknown"
	}
	if v.Target.Format.Type == "" {
		return "raw"
	}
	return v.Target.Format.Type
}
