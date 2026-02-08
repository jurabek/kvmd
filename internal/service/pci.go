package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type PCIDevice struct {
	Address string `json:"address"`
	Vendor  string `json:"vendor"`
	Device  string `json:"device"`
	Class   string `json:"class"`
	Driver  string `json:"driver"`
}

type IOMMUGroup struct {
	ID      string      `json:"id"`
	Devices []PCIDevice `json:"devices"`
}

type pciFS interface {
	ReadDir(path string) ([]os.DirEntry, error)
	ReadFile(path string) ([]byte, error)
	Readlink(path string) (string, error)
}

type osPCIFS struct{}

func (o *osPCIFS) ReadDir(path string) ([]os.DirEntry, error) {
	return os.ReadDir(path)
}

func (o *osPCIFS) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (o *osPCIFS) Readlink(path string) (string, error) {
	return os.Readlink(path)
}

type PCIService struct {
	iommuGroupsPath string
	pciDevicesPath  string
	fs              pciFS
}

func NewPCIService(iommuGroupsPath, pciDevicesPath string) *PCIService {
	return &PCIService{
		iommuGroupsPath: iommuGroupsPath,
		pciDevicesPath:  pciDevicesPath,
		fs:              &osPCIFS{},
	}
}

func newPCIServiceWithFS(iommuGroupsPath, pciDevicesPath string, fs pciFS) *PCIService {
	return &PCIService{
		iommuGroupsPath: iommuGroupsPath,
		pciDevicesPath:  pciDevicesPath,
		fs:              fs,
	}
}

func (s *PCIService) ListIOMMUGroups() ([]IOMMUGroup, error) {
	entries, err := s.fs.ReadDir(s.iommuGroupsPath)
	if err != nil {
		return nil, fmt.Errorf("read iommu groups: %w", err)
	}

	groups := make([]IOMMUGroup, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		devicesPath := filepath.Join(s.iommuGroupsPath, entry.Name(), "devices")
		devEntries, err := s.fs.ReadDir(devicesPath)
		if err != nil {
			continue
		}

		devices := make([]PCIDevice, 0, len(devEntries))
		for _, dev := range devEntries {
			pciDev := s.readPCIDevice(dev.Name())
			devices = append(devices, pciDev)
		}

		groups = append(groups, IOMMUGroup{
			ID:      entry.Name(),
			Devices: devices,
		})
	}
	return groups, nil
}

func (s *PCIService) ListPCIDevices() ([]PCIDevice, error) {
	entries, err := s.fs.ReadDir(s.pciDevicesPath)
	if err != nil {
		return nil, fmt.Errorf("read pci devices: %w", err)
	}

	devices := make([]PCIDevice, 0, len(entries))
	for _, entry := range entries {
		dev := s.readPCIDevice(entry.Name())
		devices = append(devices, dev)
	}
	return devices, nil
}

func (s *PCIService) readPCIDevice(address string) PCIDevice {
	devPath := filepath.Join(s.pciDevicesPath, address)
	return PCIDevice{
		Address: address,
		Vendor:  s.readTrimmed(filepath.Join(devPath, "vendor")),
		Device:  s.readTrimmed(filepath.Join(devPath, "device")),
		Class:   s.readTrimmed(filepath.Join(devPath, "class")),
		Driver:  s.readDriver(devPath),
	}
}

func (s *PCIService) readTrimmed(path string) string {
	data, err := s.fs.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (s *PCIService) readDriver(devPath string) string {
	driverLink := filepath.Join(devPath, "driver")
	target, err := s.fs.Readlink(driverLink)
	if err != nil {
		return ""
	}
	return filepath.Base(target)
}
