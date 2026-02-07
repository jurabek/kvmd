package service

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type VMState string

const (
	VMStateRunning VMState = "running"
	VMStateStopped VMState = "stopped"
	VMStatePaused  VMState = "paused"
	VMStateShutoff VMState = "shutoff"
)

type VMSummary struct {
	Name     string  `json:"name"`
	UUID     string  `json:"uuid"`
	State    VMState `json:"state"`
	CPUCount uint16  `json:"cpu_count"`
	RAMBytes uint64  `json:"ram_bytes"`
	VNCPort  int     `json:"vnc_port"`
}

type DiskInfo struct {
	Device string `json:"device"`
	Path   string `json:"path"`
	Format string `json:"format"`
	Bus    string `json:"bus"`
}

type NICInfo struct {
	MAC     string `json:"mac"`
	Network string `json:"network"`
	Model   string `json:"model"`
}

type VMDetail struct {
	Name        string     `json:"name"`
	UUID        string     `json:"uuid"`
	State       VMState    `json:"state"`
	CPUCount    uint16     `json:"cpu_count"`
	RAMBytes    uint64     `json:"ram_bytes"`
	VNCPort     int        `json:"vnc_port"`
	Disks       []DiskInfo `json:"disks"`
	NICs        []NICInfo  `json:"nics"`
	IPs         []string   `json:"ips"`
	BootMode    string     `json:"boot_mode"`
	DisplayType string     `json:"display_type"`
}

type vmDomainProvider interface {
	ConnectListAllDomains(needResults int32, flags golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	DomainGetInfo(dom golibvirt.Domain) (state uint8, maxMem uint64, memory uint64, nrVirtCPU uint16, cpuTime uint64, err error)
	DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error)
	DomainLookupByUUID(UUID golibvirt.UUID) (golibvirt.Domain, error)
	DomainInterfaceAddresses(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error)
}

type VMService struct {
	lv vmDomainProvider
}

func NewVMService(lv vmDomainProvider) *VMService {
	return &VMService{lv: lv}
}

func (s *VMService) ListVMs(ctx context.Context) ([]VMSummary, error) {
	domains, _, err := s.lv.ConnectListAllDomains(-1, 0)
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}

	vms := make([]VMSummary, 0, len(domains))
	for _, dom := range domains {
		state, _, memory, nrVirtCPU, _, err := s.lv.DomainGetInfo(dom)
		if err != nil {
			return nil, fmt.Errorf("get domain info %s: %w", dom.Name, err)
		}

		vncPort := -1
		xmlDesc, err := s.lv.DomainGetXMLDesc(dom, 0)
		if err == nil {
			vncPort = parseVNCPort(xmlDesc)
		}

		vms = append(vms, VMSummary{
			Name:     dom.Name,
			UUID:     uuidToString(dom.UUID),
			State:    domainStateToVMState(golibvirt.DomainState(state)),
			CPUCount: nrVirtCPU,
			RAMBytes: memory * 1024, // KiB to bytes
			VNCPort:  vncPort,
		})
	}
	return vms, nil
}

var ErrVMNotFound = errors.New("vm not found")

func (s *VMService) GetVM(ctx context.Context, id string) (*VMDetail, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return nil, ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return nil, ErrVMNotFound
	}

	state, _, memory, nrVirtCPU, _, err := s.lv.DomainGetInfo(dom)
	if err != nil {
		return nil, fmt.Errorf("get domain info: %w", err)
	}

	xmlDesc, err := s.lv.DomainGetXMLDesc(dom, 0)
	if err != nil {
		return nil, fmt.Errorf("get domain xml: %w", err)
	}

	detail := parseVMDetail(xmlDesc)

	var ips []string
	ifaces, err := s.lv.DomainInterfaceAddresses(dom, uint32(golibvirt.DomainInterfaceAddressesSrcLease), 0)
	if err == nil {
		for _, iface := range ifaces {
			for _, addr := range iface.Addrs {
				ips = append(ips, addr.Addr)
			}
		}
	}

	return &VMDetail{
		Name:        dom.Name,
		UUID:        uuidToString(dom.UUID),
		State:       domainStateToVMState(golibvirt.DomainState(state)),
		CPUCount:    nrVirtCPU,
		RAMBytes:    memory * 1024,
		VNCPort:     detail.vncPort,
		Disks:       detail.disks,
		NICs:        detail.nics,
		IPs:         ips,
		BootMode:    detail.bootMode,
		DisplayType: detail.displayType,
	}, nil
}

func parseUUID(s string) (golibvirt.UUID, error) {
	var uuid golibvirt.UUID
	hex := ""
	for _, c := range s {
		if c != '-' {
			hex += string(c)
		}
	}
	if len(hex) != 32 {
		return uuid, fmt.Errorf("invalid uuid: %s", s)
	}
	for i := 0; i < 16; i++ {
		var b uint8
		_, err := fmt.Sscanf(hex[i*2:i*2+2], "%02x", &b)
		if err != nil {
			return uuid, fmt.Errorf("invalid uuid hex: %w", err)
		}
		uuid[i] = b
	}
	return uuid, nil
}

type vmDetailParsed struct {
	vncPort     int
	disks       []DiskInfo
	nics        []NICInfo
	bootMode    string
	displayType string
}

type fullDomainXML struct {
	OS      domainOSXML      `xml:"os"`
	Devices domainDevicesXML `xml:"devices"`
}

type domainOSXML struct {
	Loader *domainLoaderXML `xml:"loader"`
}

type domainLoaderXML struct {
	Type string `xml:"type,attr"`
}

type domainDevicesXML struct {
	Disks    []domainDiskXML    `xml:"disk"`
	Graphics []graphicsXML      `xml:"graphics"`
	NICs     []domainNICXML     `xml:"interface"`
}

type domainDiskXML struct {
	Device string            `xml:"device,attr"`
	Source domainDiskSource  `xml:"source"`
	Driver domainDiskDriver  `xml:"driver"`
	Target domainDiskTarget  `xml:"target"`
}

type domainDiskSource struct {
	File string `xml:"file,attr"`
}

type domainDiskDriver struct {
	Type string `xml:"type,attr"`
}

type domainDiskTarget struct {
	Bus string `xml:"bus,attr"`
}

type domainNICXML struct {
	MAC    domainNICMAC    `xml:"mac"`
	Source domainNICSource `xml:"source"`
	Model  domainNICModel  `xml:"model"`
}

type domainNICMAC struct {
	Address string `xml:"address,attr"`
}

type domainNICSource struct {
	Network string `xml:"network,attr"`
	Bridge  string `xml:"bridge,attr"`
}

type domainNICModel struct {
	Type string `xml:"type,attr"`
}

func parseVMDetail(xmlDesc string) vmDetailParsed {
	var d fullDomainXML
	result := vmDetailParsed{
		vncPort:     -1,
		bootMode:    "bios",
		displayType: "none",
	}

	if err := xml.Unmarshal([]byte(xmlDesc), &d); err != nil {
		return result
	}

	if d.OS.Loader != nil && d.OS.Loader.Type == "pflash" {
		result.bootMode = "uefi"
	}

	for _, g := range d.Devices.Graphics {
		result.displayType = g.Type
		if g.Type == "vnc" {
			result.vncPort = g.Port
			break
		}
	}

	for _, disk := range d.Devices.Disks {
		result.disks = append(result.disks, DiskInfo{
			Device: disk.Device,
			Path:   disk.Source.File,
			Format: disk.Driver.Type,
			Bus:    disk.Target.Bus,
		})
	}

	for _, nic := range d.Devices.NICs {
		network := nic.Source.Network
		if network == "" {
			network = nic.Source.Bridge
		}
		result.nics = append(result.nics, NICInfo{
			MAC:     nic.MAC.Address,
			Network: network,
			Model:   nic.Model.Type,
		})
	}

	if result.disks == nil {
		result.disks = []DiskInfo{}
	}
	if result.nics == nil {
		result.nics = []NICInfo{}
	}

	return result
}

func domainStateToVMState(state golibvirt.DomainState) VMState {
	switch state {
	case golibvirt.DomainRunning:
		return VMStateRunning
	case golibvirt.DomainPaused:
		return VMStatePaused
	case golibvirt.DomainShutoff:
		return VMStateShutoff
	default:
		return VMStateStopped
	}
}

func uuidToString(uuid golibvirt.UUID) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uint32(uuid[0])<<24|uint32(uuid[1])<<16|uint32(uuid[2])<<8|uint32(uuid[3]),
		uint16(uuid[4])<<8|uint16(uuid[5]),
		uint16(uuid[6])<<8|uint16(uuid[7]),
		uint16(uuid[8])<<8|uint16(uuid[9]),
		uint64(uuid[10])<<40|uint64(uuid[11])<<32|uint64(uuid[12])<<24|uint64(uuid[13])<<16|uint64(uuid[14])<<8|uint64(uuid[15]),
	)
}

type domainXML struct {
	Devices struct {
		Graphics []graphicsXML `xml:"graphics"`
	} `xml:"devices"`
}

type graphicsXML struct {
	Type string `xml:"type,attr"`
	Port int    `xml:"port,attr"`
}

func parseVNCPort(xmlDesc string) int {
	var d domainXML
	if err := xml.Unmarshal([]byte(xmlDesc), &d); err != nil {
		return -1
	}
	for _, g := range d.Devices.Graphics {
		if g.Type == "vnc" {
			return g.Port
		}
	}
	return -1
}
