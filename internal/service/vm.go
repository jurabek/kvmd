package service

import (
	"context"
	"encoding/xml"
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

type vmDomainLister interface {
	ConnectListAllDomains(needResults int32, flags golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	DomainGetInfo(dom golibvirt.Domain) (state uint8, maxMem uint64, memory uint64, nrVirtCPU uint16, cpuTime uint64, err error)
	DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error)
}

type VMService struct {
	lv vmDomainLister
}

func NewVMService(lv vmDomainLister) *VMService {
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
