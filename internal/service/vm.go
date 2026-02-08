package service

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"

	golibvirt "github.com/digitalocean/go-libvirt"
	lvxml "github.com/jurabek/kvmd/internal/libvirt"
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

type CreateVMRequest struct {
	Name     string `json:"name"`
	CPU      int    `json:"cpu"`
	RAM      uint64 `json:"ram"`
	DiskSize uint64 `json:"disk_size"`
	ISO      string `json:"iso"`
	Network  string `json:"network"`
	BootMode string `json:"boot_mode"`
}

func (r CreateVMRequest) Valid() map[string]string {
	problems := make(map[string]string)
	if r.Name == "" {
		problems["name"] = "name is required"
	}
	if r.CPU < 1 {
		problems["cpu"] = "cpu must be at least 1"
	}
	if r.RAM < 512*1024*1024 {
		problems["ram"] = "ram must be at least 512MB"
	}
	if r.DiskSize < 1*1024*1024*1024 {
		problems["disk_size"] = "disk_size must be at least 1GB"
	}
	if r.Network == "" {
		problems["network"] = "network is required"
	}
	if r.BootMode != "" && r.BootMode != "bios" && r.BootMode != "uefi" {
		problems["boot_mode"] = "boot_mode must be bios or uefi"
	}
	return problems
}

type vmDomainProvider interface {
	ConnectListAllDomains(needResults int32, flags golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	DomainGetInfo(dom golibvirt.Domain) (state uint8, maxMem uint64, memory uint64, nrVirtCPU uint16, cpuTime uint64, err error)
	DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error)
	DomainLookupByUUID(UUID golibvirt.UUID) (golibvirt.Domain, error)
	DomainInterfaceAddresses(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error)
	DomainDefineXML(XML string) (golibvirt.Domain, error)
	DomainCreate(Dom golibvirt.Domain) error
	DomainShutdown(Dom golibvirt.Domain) error
	DomainDestroy(Dom golibvirt.Domain) error
	DomainReboot(Dom golibvirt.Domain, Flags golibvirt.DomainRebootFlagValues) error
	DomainSuspend(Dom golibvirt.Domain) error
	DomainResume(Dom golibvirt.Domain) error
	DomainUndefineFlags(Dom golibvirt.Domain, Flags golibvirt.DomainUndefineFlagsValues) error
	StoragePoolLookupByName(Name string) (golibvirt.StoragePool, error)
	StorageVolCreateXML(Pool golibvirt.StoragePool, XML string, Flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error)
	StorageVolLookupByPath(Path string) (golibvirt.StorageVol, error)
	StorageVolDelete(Vol golibvirt.StorageVol, Flags golibvirt.StorageVolDeleteFlags) error
	DomainListAllSnapshots(Dom golibvirt.Domain, NeedResults int32, Flags uint32) ([]golibvirt.DomainSnapshot, int32, error)
	DomainSnapshotGetXMLDesc(Snap golibvirt.DomainSnapshot, Flags uint32) (string, error)
	DomainSnapshotCreateXML(Dom golibvirt.Domain, XMLDesc string, Flags uint32) (golibvirt.DomainSnapshot, error)
	DomainSnapshotLookupByName(Dom golibvirt.Domain, Name string, Flags uint32) (golibvirt.DomainSnapshot, error)
	DomainRevertToSnapshot(Snap golibvirt.DomainSnapshot, Flags uint32) error
	DomainSnapshotDelete(Snap golibvirt.DomainSnapshot, Flags golibvirt.DomainSnapshotDeleteFlags) error
}

type eventPublisher interface {
	Publish(eventType string, data map[string]any)
}

// eventType represents the type of event
type eventType string

const (
	eventVMStateChanged eventType = "vm.state_changed"
	eventVMCreated      eventType = "vm.created"
	eventVMDeleted      eventType = "vm.deleted"
)

type VMService struct {
	lv  vmDomainProvider
	pub eventPublisher
}

func NewVMService(lv vmDomainProvider) *VMService {
	return &VMService{lv: lv}
}

func NewVMServiceWithEvents(lv vmDomainProvider, pub eventPublisher) *VMService {
	return &VMService{lv: lv, pub: pub}
}

func (s *VMService) publishEvent(eventType string, data map[string]any) {
	if s.pub != nil {
		s.pub.Publish(eventType, data)
	}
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

var (
	ErrVMNotFound        = errors.New("vm not found")
	ErrSnapshotNotFound  = errors.New("snapshot not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid state transition")
)

func (s *VMService) CreateVM(ctx context.Context, req CreateVMRequest) (*VMDetail, error) {
	problems := req.Valid()
	if len(problems) > 0 {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, problems)
	}

	bootMode := req.BootMode
	if bootMode == "" {
		bootMode = "bios"
	}

	pool, err := s.lv.StoragePoolLookupByName("default")
	if err != nil {
		return nil, fmt.Errorf("lookup storage pool: %w", err)
	}

	diskPath := fmt.Sprintf("/var/lib/kvmd/images/%s.qcow2", req.Name)
	volXML := fmt.Sprintf(`<volume>
  <name>%s.qcow2</name>
  <capacity unit="bytes">%d</capacity>
  <target>
    <format type="qcow2"/>
  </target>
</volume>`, req.Name, req.DiskSize)

	_, err = s.lv.StorageVolCreateXML(pool, volXML, 0)
	if err != nil {
		return nil, fmt.Errorf("create storage volume: %w", err)
	}

	domainXML, err := lvxml.GenerateDomainXML(lvxml.VMSpec{
		Name:     req.Name,
		CPU:      req.CPU,
		RAMBytes: req.RAM,
		DiskPath: diskPath,
		ISOPath:  req.ISO,
		Network:  req.Network,
		BootMode: bootMode,
	})
	if err != nil {
		return nil, fmt.Errorf("generate domain xml: %w", err)
	}

	dom, err := s.lv.DomainDefineXML(domainXML)
	if err != nil {
		return nil, fmt.Errorf("define domain: %w", err)
	}

	vmDetail, err := s.GetVM(ctx, uuidToString(dom.UUID))
	if err != nil {
		return nil, err
	}

	s.publishEvent("vm.created", map[string]any{
		"id":   vmDetail.UUID,
		"name": vmDetail.Name,
	})

	return vmDetail, nil
}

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

func (s *VMService) lookupDomainWithState(id string) (golibvirt.Domain, golibvirt.DomainState, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return golibvirt.Domain{}, 0, ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return golibvirt.Domain{}, 0, ErrVMNotFound
	}

	state, _, _, _, _, err := s.lv.DomainGetInfo(dom)
	if err != nil {
		return golibvirt.Domain{}, 0, fmt.Errorf("get domain info: %w", err)
	}

	return dom, golibvirt.DomainState(state), nil
}

func (s *VMService) StartVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state == golibvirt.DomainRunning {
		return fmt.Errorf("%w: vm is already running", ErrInvalidTransition)
	}
	if state == golibvirt.DomainPaused {
		return fmt.Errorf("%w: vm is paused, use resume instead", ErrInvalidTransition)
	}

	oldState := domainStateToVMState(state)
	if err := s.lv.DomainCreate(dom); err != nil {
		return fmt.Errorf("start domain: %w", err)
	}

	s.publishEvent("vm.state_changed", map[string]any{
		"id":        id,
		"old_state": oldState,
		"new_state": VMStateRunning,
	})

	return nil
}

func (s *VMService) StopVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state != golibvirt.DomainRunning {
		return fmt.Errorf("%w: vm is not running", ErrInvalidTransition)
	}

	if err := s.lv.DomainShutdown(dom); err != nil {
		return fmt.Errorf("shutdown domain: %w", err)
	}

	s.publishEvent("vm.state_changed", map[string]any{
		"id":        id,
		"old_state": VMStateRunning,
		"new_state": VMStateShutoff,
	})

	return nil
}

func (s *VMService) ForceStopVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state != golibvirt.DomainRunning && state != golibvirt.DomainPaused {
		return fmt.Errorf("%w: vm is not running or paused", ErrInvalidTransition)
	}

	oldState := domainStateToVMState(state)
	if err := s.lv.DomainDestroy(dom); err != nil {
		return fmt.Errorf("destroy domain: %w", err)
	}

	s.publishEvent("vm.state_changed", map[string]any{
		"id":        id,
		"old_state": oldState,
		"new_state": VMStateShutoff,
	})

	return nil
}

func (s *VMService) PauseVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state != golibvirt.DomainRunning {
		return fmt.Errorf("%w: vm is not running", ErrInvalidTransition)
	}

	if err := s.lv.DomainSuspend(dom); err != nil {
		return fmt.Errorf("suspend domain: %w", err)
	}

	s.publishEvent("vm.state_changed", map[string]any{
		"id":        id,
		"old_state": VMStateRunning,
		"new_state": VMStatePaused,
	})

	return nil
}

func (s *VMService) ResumeVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state != golibvirt.DomainPaused {
		return fmt.Errorf("%w: vm is not paused", ErrInvalidTransition)
	}

	if err := s.lv.DomainResume(dom); err != nil {
		return fmt.Errorf("resume domain: %w", err)
	}

	s.publishEvent("vm.state_changed", map[string]any{
		"id":        id,
		"old_state": VMStatePaused,
		"new_state": VMStateRunning,
	})

	return nil
}

func (s *VMService) RebootVM(ctx context.Context, id string) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	if state != golibvirt.DomainRunning {
		return fmt.Errorf("%w: vm is not running", ErrInvalidTransition)
	}

	if err := s.lv.DomainReboot(dom, 0); err != nil {
		return fmt.Errorf("reboot domain: %w", err)
	}

	return nil
}

func (s *VMService) DeleteVM(ctx context.Context, id string, deleteDisks bool) error {
	dom, state, err := s.lookupDomainWithState(id)
	if err != nil {
		return err
	}

	// Force stop if running or paused
	if state == golibvirt.DomainRunning || state == golibvirt.DomainPaused {
		if err := s.lv.DomainDestroy(dom); err != nil {
			return fmt.Errorf("force stop domain: %w", err)
		}
	}

	// Get disk paths before undefining if we need to delete them
	var diskPaths []string
	if deleteDisks {
		xmlDesc, err := s.lv.DomainGetXMLDesc(dom, 0)
		if err == nil {
			detail := parseVMDetail(xmlDesc)
			for _, disk := range detail.disks {
				if disk.Path != "" && disk.Device == "disk" {
					diskPaths = append(diskPaths, disk.Path)
				}
			}
		}
	}

	if err := s.lv.DomainUndefineFlags(dom, 0); err != nil {
		return fmt.Errorf("undefine domain: %w", err)
	}

	if deleteDisks {
		for _, path := range diskPaths {
			vol, err := s.lv.StorageVolLookupByPath(path)
			if err != nil {
				continue // volume may not be managed by libvirt
			}
			if err := s.lv.StorageVolDelete(vol, 0); err != nil {
				return fmt.Errorf("delete volume %s: %w", path, err)
			}
		}
	}

	s.publishEvent("vm.deleted", map[string]any{
		"id": id,
	})

	return nil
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
	Disks    []domainDiskXML `xml:"disk"`
	Graphics []graphicsXML   `xml:"graphics"`
	NICs     []domainNICXML  `xml:"interface"`
}

type domainDiskXML struct {
	Device string           `xml:"device,attr"`
	Source domainDiskSource `xml:"source"`
	Driver domainDiskDriver `xml:"driver"`
	Target domainDiskTarget `xml:"target"`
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

type Snapshot struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	State       string `json:"state"`
	CreatedAt   int64  `json:"created_at"`
}

type CreateSnapshotRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *VMService) ListSnapshots(ctx context.Context, id string) ([]Snapshot, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return nil, ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return nil, ErrVMNotFound
	}

	snaps, _, err := s.lv.DomainListAllSnapshots(dom, -1, 0)
	if err != nil {
		return nil, fmt.Errorf("list snapshots: %w", err)
	}

	result := make([]Snapshot, 0, len(snaps))
	for _, snap := range snaps {
		xmlDesc, err := s.lv.DomainSnapshotGetXMLDesc(snap, 0)
		if err != nil {
			return nil, fmt.Errorf("get snapshot xml %s: %w", snap.Name, err)
		}
		parsed := parseSnapshotXML(xmlDesc)
		result = append(result, Snapshot{
			Name:        snap.Name,
			Description: parsed.description,
			State:       parsed.state,
			CreatedAt:   parsed.createdAt,
		})
	}
	return result, nil
}

func (s *VMService) CreateSnapshot(ctx context.Context, id string, req CreateSnapshotRequest) (*Snapshot, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return nil, ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return nil, ErrVMNotFound
	}

	snapXML := fmt.Sprintf(`<domainsnapshot><name>%s</name><description>%s</description></domainsnapshot>`,
		req.Name, req.Description)

	snap, err := s.lv.DomainSnapshotCreateXML(dom, snapXML, 0)
	if err != nil {
		return nil, fmt.Errorf("create snapshot: %w", err)
	}

	xmlDesc, err := s.lv.DomainSnapshotGetXMLDesc(snap, 0)
	if err != nil {
		return nil, fmt.Errorf("get snapshot xml: %w", err)
	}
	parsed := parseSnapshotXML(xmlDesc)

	return &Snapshot{
		Name:        snap.Name,
		Description: parsed.description,
		State:       parsed.state,
		CreatedAt:   parsed.createdAt,
	}, nil
}

type snapshotParsed struct {
	description string
	state       string
	createdAt   int64
}

type snapshotXML struct {
	Description  string `xml:"description"`
	State        string `xml:"state"`
	CreationTime int64  `xml:"creationTime"`
}

func (s *VMService) RevertSnapshot(ctx context.Context, id string, name string) error {
	uuid, err := parseUUID(id)
	if err != nil {
		return ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return ErrVMNotFound
	}

	snap, err := s.lv.DomainSnapshotLookupByName(dom, name, 0)
	if err != nil {
		return ErrSnapshotNotFound
	}

	if err := s.lv.DomainRevertToSnapshot(snap, 0); err != nil {
		return fmt.Errorf("revert to snapshot: %w", err)
	}
	return nil
}

func (s *VMService) DeleteSnapshot(ctx context.Context, id string, name string) error {
	uuid, err := parseUUID(id)
	if err != nil {
		return ErrVMNotFound
	}

	dom, err := s.lv.DomainLookupByUUID(uuid)
	if err != nil {
		return ErrVMNotFound
	}

	snap, err := s.lv.DomainSnapshotLookupByName(dom, name, 0)
	if err != nil {
		return ErrSnapshotNotFound
	}

	if err := s.lv.DomainSnapshotDelete(snap, 0); err != nil {
		return fmt.Errorf("delete snapshot: %w", err)
	}
	return nil
}

func parseSnapshotXML(xmlDesc string) snapshotParsed {
	var s snapshotXML
	if err := xml.Unmarshal([]byte(xmlDesc), &s); err != nil {
		return snapshotParsed{}
	}
	return snapshotParsed{
		description: s.Description,
		state:       s.State,
		createdAt:   s.CreationTime,
	}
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
