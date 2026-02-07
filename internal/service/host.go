package service

import (
	"context"
	"fmt"
	"strings"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type StoragePoolUsage struct {
	Name       string `json:"name"`
	State      uint8  `json:"state"`
	Capacity   uint64 `json:"capacity_bytes"`
	Allocation uint64 `json:"allocation_bytes"`
	Available  uint64 `json:"available_bytes"`
}

type HostInfo struct {
	CPUModel     string             `json:"cpu_model"`
	CPUCores     int32              `json:"cpu_cores"`
	TotalRAM     uint64             `json:"total_ram_bytes"`
	FreeRAM      uint64             `json:"free_ram_bytes"`
	LibvirtVer   string             `json:"libvirt_version"`
	QEMUVer      string             `json:"qemu_version"`
	KVMAvailable bool               `json:"kvm_available"`
	StoragePools []StoragePoolUsage `json:"storage_pools"`
}

type hostInfoProvider interface {
	NodeGetInfo() (model [32]int8, memory uint64, cpus int32, mhz int32, nodes int32, sockets int32, cores int32, threads int32, err error)
	NodeGetFreeMemory() (freeMem uint64, err error)
	ConnectGetLibVersion() (libVer uint64, err error)
	ConnectGetVersion() (hvVer uint64, err error)
	ConnectGetCapabilities() (capabilities string, err error)
	ConnectListStoragePools(maxnames int32) (names []string, err error)
	StoragePoolLookupByName(name string) (pool golibvirt.StoragePool, err error)
	StoragePoolGetInfo(pool golibvirt.StoragePool) (state uint8, capacity uint64, allocation uint64, available uint64, err error)
}

type HostService struct {
	lv hostInfoProvider
}

func NewHostService(lv hostInfoProvider) *HostService {
	return &HostService{lv: lv}
}

func (s *HostService) GetHostInfo(ctx context.Context) (*HostInfo, error) {
	modelArr, memory, cpus, _, _, _, _, _, err := s.lv.NodeGetInfo()
	if err != nil {
		return nil, fmt.Errorf("get node info: %w", err)
	}

	freeMem, err := s.lv.NodeGetFreeMemory()
	if err != nil {
		return nil, fmt.Errorf("get free memory: %w", err)
	}

	libVer, err := s.lv.ConnectGetLibVersion()
	if err != nil {
		return nil, fmt.Errorf("get lib version: %w", err)
	}

	hvVer, err := s.lv.ConnectGetVersion()
	if err != nil {
		return nil, fmt.Errorf("get hv version: %w", err)
	}

	caps, err := s.lv.ConnectGetCapabilities()
	if err != nil {
		return nil, fmt.Errorf("get capabilities: %w", err)
	}

	kvmAvailable := strings.Contains(caps, "kvm")

	pools, err := s.getStoragePools()
	if err != nil {
		return nil, fmt.Errorf("get storage pools: %w", err)
	}

	return &HostInfo{
		CPUModel:     int8ArrayToString(modelArr),
		CPUCores:     cpus,
		TotalRAM:     memory * 1024, // KB to bytes
		FreeRAM:      freeMem,
		LibvirtVer:   formatVersion(libVer),
		QEMUVer:      formatVersion(hvVer),
		KVMAvailable: kvmAvailable,
		StoragePools: pools,
	}, nil
}

func (s *HostService) getStoragePools() ([]StoragePoolUsage, error) {
	names, err := s.lv.ConnectListStoragePools(32)
	if err != nil {
		return nil, fmt.Errorf("list storage pools: %w", err)
	}

	pools := make([]StoragePoolUsage, 0, len(names))
	for _, name := range names {
		pool, err := s.lv.StoragePoolLookupByName(name)
		if err != nil {
			return nil, fmt.Errorf("lookup pool %s: %w", name, err)
		}

		state, capacity, allocation, available, err := s.lv.StoragePoolGetInfo(pool)
		if err != nil {
			return nil, fmt.Errorf("get pool info %s: %w", name, err)
		}

		pools = append(pools, StoragePoolUsage{
			Name:       name,
			State:      state,
			Capacity:   capacity,
			Allocation: allocation,
			Available:  available,
		})
	}
	return pools, nil
}

func int8ArrayToString(arr [32]int8) string {
	b := make([]byte, 0, 32)
	for _, v := range arr {
		if v == 0 {
			break
		}
		b = append(b, byte(v))
	}
	return string(b)
}

func formatVersion(v uint64) string {
	major := v / 1000000
	minor := (v % 1000000) / 1000
	micro := v % 1000
	return fmt.Sprintf("%d.%d.%d", major, minor, micro)
}
