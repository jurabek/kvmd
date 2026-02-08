package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockVMLibvirt struct {
	listDomains          func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	domainInfo           func(golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error)
	domainXML            func(golibvirt.Domain, golibvirt.DomainXMLFlags) (string, error)
	domainLookup         func(golibvirt.UUID) (golibvirt.Domain, error)
	domainIfAddrs        func(golibvirt.Domain, uint32, uint32) ([]golibvirt.DomainInterface, error)
	domainDefine         func(string) (golibvirt.Domain, error)
	domainCreate         func(golibvirt.Domain) error
	domainShutdown       func(golibvirt.Domain) error
	domainDestroy        func(golibvirt.Domain) error
	domainReboot         func(golibvirt.Domain, golibvirt.DomainRebootFlagValues) error
	domainSuspend        func(golibvirt.Domain) error
	domainResume         func(golibvirt.Domain) error
	domainUndefineFlags  func(golibvirt.Domain, golibvirt.DomainUndefineFlagsValues) error
	poolLookup           func(string) (golibvirt.StoragePool, error)
	volCreate            func(golibvirt.StoragePool, string, golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error)
	volLookupByPath      func(string) (golibvirt.StorageVol, error)
	volDelete            func(golibvirt.StorageVol, golibvirt.StorageVolDeleteFlags) error
	listAllSnapshots     func(golibvirt.Domain, int32, uint32) ([]golibvirt.DomainSnapshot, int32, error)
	snapshotGetXML       func(golibvirt.DomainSnapshot, uint32) (string, error)
	snapshotCreateXML    func(golibvirt.Domain, string, uint32) (golibvirt.DomainSnapshot, error)
	snapshotLookupByName func(golibvirt.Domain, string, uint32) (golibvirt.DomainSnapshot, error)
	revertToSnapshot     func(golibvirt.DomainSnapshot, uint32) error
	snapshotDelete       func(golibvirt.DomainSnapshot, golibvirt.DomainSnapshotDeleteFlags) error
}

func (m *mockVMLibvirt) ConnectListAllDomains(n int32, f golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
	return m.listDomains(n, f)
}

func (m *mockVMLibvirt) DomainGetInfo(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
	return m.domainInfo(dom)
}

func (m *mockVMLibvirt) DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
	return m.domainXML(dom, flags)
}

func (m *mockVMLibvirt) DomainLookupByUUID(uuid golibvirt.UUID) (golibvirt.Domain, error) {
	if m.domainLookup != nil {
		return m.domainLookup(uuid)
	}
	return golibvirt.Domain{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainInterfaceAddresses(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error) {
	if m.domainIfAddrs != nil {
		return m.domainIfAddrs(dom, source, flags)
	}
	return nil, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainDefineXML(xmlStr string) (golibvirt.Domain, error) {
	if m.domainDefine != nil {
		return m.domainDefine(xmlStr)
	}
	return golibvirt.Domain{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) StoragePoolLookupByName(name string) (golibvirt.StoragePool, error) {
	if m.poolLookup != nil {
		return m.poolLookup(name)
	}
	return golibvirt.StoragePool{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) StorageVolCreateXML(pool golibvirt.StoragePool, xmlStr string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
	if m.volCreate != nil {
		return m.volCreate(pool, xmlStr, flags)
	}
	return golibvirt.StorageVol{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainCreate(dom golibvirt.Domain) error {
	if m.domainCreate != nil {
		return m.domainCreate(dom)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainShutdown(dom golibvirt.Domain) error {
	if m.domainShutdown != nil {
		return m.domainShutdown(dom)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainDestroy(dom golibvirt.Domain) error {
	if m.domainDestroy != nil {
		return m.domainDestroy(dom)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainReboot(dom golibvirt.Domain, flags golibvirt.DomainRebootFlagValues) error {
	if m.domainReboot != nil {
		return m.domainReboot(dom, flags)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainSuspend(dom golibvirt.Domain) error {
	if m.domainSuspend != nil {
		return m.domainSuspend(dom)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainResume(dom golibvirt.Domain) error {
	if m.domainResume != nil {
		return m.domainResume(dom)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainUndefineFlags(dom golibvirt.Domain, flags golibvirt.DomainUndefineFlagsValues) error {
	if m.domainUndefineFlags != nil {
		return m.domainUndefineFlags(dom, flags)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) StorageVolLookupByPath(path string) (golibvirt.StorageVol, error) {
	if m.volLookupByPath != nil {
		return m.volLookupByPath(path)
	}
	return golibvirt.StorageVol{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) StorageVolDelete(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
	if m.volDelete != nil {
		return m.volDelete(vol, flags)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainListAllSnapshots(dom golibvirt.Domain, needResults int32, flags uint32) ([]golibvirt.DomainSnapshot, int32, error) {
	if m.listAllSnapshots != nil {
		return m.listAllSnapshots(dom, needResults, flags)
	}
	return nil, 0, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainSnapshotGetXMLDesc(snap golibvirt.DomainSnapshot, flags uint32) (string, error) {
	if m.snapshotGetXML != nil {
		return m.snapshotGetXML(snap, flags)
	}
	return "", errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainSnapshotCreateXML(dom golibvirt.Domain, xmlDesc string, flags uint32) (golibvirt.DomainSnapshot, error) {
	if m.snapshotCreateXML != nil {
		return m.snapshotCreateXML(dom, xmlDesc, flags)
	}
	return golibvirt.DomainSnapshot{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainSnapshotLookupByName(dom golibvirt.Domain, name string, flags uint32) (golibvirt.DomainSnapshot, error) {
	if m.snapshotLookupByName != nil {
		return m.snapshotLookupByName(dom, name, flags)
	}
	return golibvirt.DomainSnapshot{}, errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainRevertToSnapshot(snap golibvirt.DomainSnapshot, flags uint32) error {
	if m.revertToSnapshot != nil {
		return m.revertToSnapshot(snap, flags)
	}
	return errors.New("not implemented")
}

func (m *mockVMLibvirt) DomainSnapshotDelete(snap golibvirt.DomainSnapshot, flags golibvirt.DomainSnapshotDeleteFlags) error {
	if m.snapshotDelete != nil {
		return m.snapshotDelete(snap, flags)
	}
	return errors.New("not implemented")
}

func testUUID() golibvirt.UUID {
	return golibvirt.UUID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
}

const testDomainXML = `<domain>
  <os><loader type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os>
  <devices>
    <disk type="file" device="disk">
      <driver type="qcow2"/>
      <source file="/var/lib/kvmd/images/test.qcow2"/>
      <target bus="virtio"/>
    </disk>
    <interface type="network">
      <mac address="52:54:00:aa:bb:cc"/>
      <source network="default"/>
      <model type="virtio"/>
    </interface>
    <graphics type="vnc" port="5900"/>
  </devices>
</domain>`

func newVMDefaultMock() *mockVMLibvirt {
	return &mockVMLibvirt{
		listDomains: func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
			return []golibvirt.Domain{
				{Name: "test-vm", UUID: testUUID(), ID: 1},
			}, 1, nil
		},
		domainInfo: func(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
			return uint8(golibvirt.DomainRunning), 2097152, 2097152, 2, 1000000, nil
		},
		domainXML: func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
			return `<domain><devices><graphics type="vnc" port="5900"/></devices></domain>`, nil
		},
	}
}

func TestListVMs_success(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(vms) != 1 {
		t.Fatalf("expected 1 vm, got %d", len(vms))
	}

	vm := vms[0]
	if vm.Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vm.Name)
	}
	if vm.UUID != "01020304-0506-0708-090a-0b0c0d0e0f10" {
		t.Errorf("expected uuid 01020304-0506-0708-090a-0b0c0d0e0f10, got %q", vm.UUID)
	}
	if vm.State != VMStateRunning {
		t.Errorf("expected state running, got %q", vm.State)
	}
	if vm.CPUCount != 2 {
		t.Errorf("expected 2 cpus, got %d", vm.CPUCount)
	}
	if vm.RAMBytes != 2097152*1024 {
		t.Errorf("expected ram %d, got %d", 2097152*1024, vm.RAMBytes)
	}
	if vm.VNCPort != 5900 {
		t.Errorf("expected vnc port 5900, got %d", vm.VNCPort)
	}
}

func TestListVMs_empty(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.listDomains = func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
		return []golibvirt.Domain{}, 0, nil
	}
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vms) != 0 {
		t.Errorf("expected 0 vms, got %d", len(vms))
	}
}

func TestListVMs_listError(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.listDomains = func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
		return nil, 0, errors.New("connection refused")
	}
	svc := NewVMService(mock)

	_, err := svc.ListVMs(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListVMs_domainInfoError(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainInfo = func(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
		return 0, 0, 0, 0, 0, errors.New("domain not found")
	}
	svc := NewVMService(mock)

	_, err := svc.ListVMs(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListVMs_xmlError(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return "", errors.New("xml failed")
	}
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vms[0].VNCPort != -1 {
		t.Errorf("expected vnc port -1 on xml error, got %d", vms[0].VNCPort)
	}
}

func TestListVMs_pausedState(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainInfo = func(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
		return uint8(golibvirt.DomainPaused), 2097152, 2097152, 2, 0, nil
	}
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vms[0].State != VMStatePaused {
		t.Errorf("expected state paused, got %q", vms[0].State)
	}
}

func TestListVMs_shutoffState(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainInfo = func(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
		return uint8(golibvirt.DomainShutoff), 2097152, 2097152, 2, 0, nil
	}
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vms[0].State != VMStateShutoff {
		t.Errorf("expected state shutoff, got %q", vms[0].State)
	}
}

func TestListVMs_noVNCGraphics(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return `<domain><devices><graphics type="spice" port="5901"/></devices></domain>`, nil
	}
	svc := NewVMService(mock)

	vms, err := svc.ListVMs(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vms[0].VNCPort != -1 {
		t.Errorf("expected vnc port -1 for spice, got %d", vms[0].VNCPort)
	}
}

func TestDomainStateToVMState(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		state golibvirt.DomainState
		want  VMState
	}{
		{name: "running", state: golibvirt.DomainRunning, want: VMStateRunning},
		{name: "paused", state: golibvirt.DomainPaused, want: VMStatePaused},
		{name: "shutoff", state: golibvirt.DomainShutoff, want: VMStateShutoff},
		{name: "shutdown", state: golibvirt.DomainShutdown, want: VMStateStopped},
		{name: "crashed", state: golibvirt.DomainCrashed, want: VMStateStopped},
		{name: "blocked", state: golibvirt.DomainBlocked, want: VMStateStopped},
		{name: "nostate", state: golibvirt.DomainNostate, want: VMStateStopped},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := domainStateToVMState(tt.state)
			if got != tt.want {
				t.Errorf("domainStateToVMState(%d) = %q, want %q", tt.state, got, tt.want)
			}
		})
	}
}

func TestUUIDToString(t *testing.T) {
	t.Parallel()
	uuid := testUUID()
	got := uuidToString(uuid)
	want := "01020304-0506-0708-090a-0b0c0d0e0f10"
	if got != want {
		t.Errorf("uuidToString() = %q, want %q", got, want)
	}
}

func TestParseVNCPort(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		xml  string
		want int
	}{
		{
			name: "vnc with port",
			xml:  `<domain><devices><graphics type="vnc" port="5900"/></devices></domain>`,
			want: 5900,
		},
		{
			name: "no graphics",
			xml:  `<domain><devices></devices></domain>`,
			want: -1,
		},
		{
			name: "spice only",
			xml:  `<domain><devices><graphics type="spice" port="5901"/></devices></domain>`,
			want: -1,
		},
		{
			name: "invalid xml",
			xml:  `not xml`,
			want: -1,
		},
		{
			name: "autoport",
			xml:  `<domain><devices><graphics type="vnc" port="-1"/></devices></domain>`,
			want: -1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := parseVNCPort(tt.xml)
			if got != tt.want {
				t.Errorf("parseVNCPort() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGetVM_success(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: 1}, nil
	}
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return testDomainXML, nil
	}
	mock.domainIfAddrs = func(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error) {
		return []golibvirt.DomainInterface{
			{
				Name:   "vnet0",
				Hwaddr: golibvirt.OptString{"52:54:00:aa:bb:cc"},
				Addrs: []golibvirt.DomainIPAddr{
					{Addr: "192.168.122.100", Prefix: 24},
				},
			},
		}, nil
	}
	svc := NewVMService(mock)

	vm, err := svc.GetVM(context.Background(), "01020304-0506-0708-090a-0b0c0d0e0f10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if vm.Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vm.Name)
	}
	if vm.State != VMStateRunning {
		t.Errorf("expected state running, got %q", vm.State)
	}
	if vm.BootMode != "uefi" {
		t.Errorf("expected boot_mode uefi, got %q", vm.BootMode)
	}
	if vm.DisplayType != "vnc" {
		t.Errorf("expected display_type vnc, got %q", vm.DisplayType)
	}
	if vm.VNCPort != 5900 {
		t.Errorf("expected vnc port 5900, got %d", vm.VNCPort)
	}
	if len(vm.Disks) != 1 {
		t.Fatalf("expected 1 disk, got %d", len(vm.Disks))
	}
	if vm.Disks[0].Path != "/var/lib/kvmd/images/test.qcow2" {
		t.Errorf("expected disk path, got %q", vm.Disks[0].Path)
	}
	if vm.Disks[0].Format != "qcow2" {
		t.Errorf("expected format qcow2, got %q", vm.Disks[0].Format)
	}
	if vm.Disks[0].Bus != "virtio" {
		t.Errorf("expected bus virtio, got %q", vm.Disks[0].Bus)
	}
	if len(vm.NICs) != 1 {
		t.Fatalf("expected 1 nic, got %d", len(vm.NICs))
	}
	if vm.NICs[0].MAC != "52:54:00:aa:bb:cc" {
		t.Errorf("expected mac, got %q", vm.NICs[0].MAC)
	}
	if vm.NICs[0].Network != "default" {
		t.Errorf("expected network default, got %q", vm.NICs[0].Network)
	}
	if vm.NICs[0].Model != "virtio" {
		t.Errorf("expected model virtio, got %q", vm.NICs[0].Model)
	}
	if len(vm.IPs) != 1 || vm.IPs[0] != "192.168.122.100" {
		t.Errorf("expected ip 192.168.122.100, got %v", vm.IPs)
	}
}

func TestGetVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("domain not found")
	}
	svc := NewVMService(mock)

	_, err := svc.GetVM(context.Background(), "01020304-0506-0708-090a-0b0c0d0e0f10")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestGetVM_invalidUUID(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	svc := NewVMService(mock)

	_, err := svc.GetVM(context.Background(), "not-a-uuid")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestGetVM_noIPs(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: 1}, nil
	}
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return testDomainXML, nil
	}
	mock.domainIfAddrs = func(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error) {
		return nil, errors.New("agent not running")
	}
	svc := NewVMService(mock)

	vm, err := svc.GetVM(context.Background(), "01020304-0506-0708-090a-0b0c0d0e0f10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vm.IPs != nil {
		t.Errorf("expected nil ips, got %v", vm.IPs)
	}
}

func TestGetVM_biosBootMode(t *testing.T) {
	t.Parallel()
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: 1}, nil
	}
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return `<domain><os></os><devices><graphics type="vnc" port="5900"/></devices></domain>`, nil
	}
	svc := NewVMService(mock)

	vm, err := svc.GetVM(context.Background(), "01020304-0506-0708-090a-0b0c0d0e0f10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vm.BootMode != "bios" {
		t.Errorf("expected boot_mode bios, got %q", vm.BootMode)
	}
}

func TestParseVMDetail(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		xml         string
		bootMode    string
		displayType string
		diskCount   int
		nicCount    int
	}{
		{
			name:        "full domain",
			xml:         testDomainXML,
			bootMode:    "uefi",
			displayType: "vnc",
			diskCount:   1,
			nicCount:    1,
		},
		{
			name:        "bios no devices",
			xml:         `<domain><os></os><devices></devices></domain>`,
			bootMode:    "bios",
			displayType: "none",
			diskCount:   0,
			nicCount:    0,
		},
		{
			name:        "spice display",
			xml:         `<domain><devices><graphics type="spice" port="5901"/></devices></domain>`,
			bootMode:    "bios",
			displayType: "spice",
			diskCount:   0,
			nicCount:    0,
		},
		{
			name:        "invalid xml",
			xml:         "not xml",
			bootMode:    "bios",
			displayType: "none",
			diskCount:   0,
			nicCount:    0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := parseVMDetail(tt.xml)
			if result.bootMode != tt.bootMode {
				t.Errorf("bootMode = %q, want %q", result.bootMode, tt.bootMode)
			}
			if result.displayType != tt.displayType {
				t.Errorf("displayType = %q, want %q", result.displayType, tt.displayType)
			}
			if len(result.disks) != tt.diskCount {
				t.Errorf("disk count = %d, want %d", len(result.disks), tt.diskCount)
			}
			if len(result.nics) != tt.nicCount {
				t.Errorf("nic count = %d, want %d", len(result.nics), tt.nicCount)
			}
		})
	}
}

func TestParseUUID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid", input: "01020304-0506-0708-090a-0b0c0d0e0f10", wantErr: false},
		{name: "too short", input: "0102", wantErr: true},
		{name: "invalid hex", input: "zzzzzzzz-zzzz-zzzz-zzzz-zzzzzzzzzzzz", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseUUID(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseUUID(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func newCreateMock() *mockVMLibvirt {
	mock := newVMDefaultMock()
	mock.poolLookup = func(name string) (golibvirt.StoragePool, error) {
		return golibvirt.StoragePool{Name: "default"}, nil
	}
	mock.volCreate = func(pool golibvirt.StoragePool, xmlStr string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
		return golibvirt.StorageVol{Pool: "default", Name: "test-vm.qcow2"}, nil
	}
	mock.domainDefine = func(xmlStr string) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: -1}, nil
	}
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: -1}, nil
	}
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return testDomainXML, nil
	}
	mock.domainIfAddrs = func(dom golibvirt.Domain, source uint32, flags uint32) ([]golibvirt.DomainInterface, error) {
		return nil, errors.New("no agent")
	}
	return mock
}

func validCreateReq() CreateVMRequest {
	return CreateVMRequest{
		Name:     "test-vm",
		CPU:      2,
		RAM:      2 * 1024 * 1024 * 1024,
		DiskSize: 20 * 1024 * 1024 * 1024,
		Network:  "default",
		BootMode: "bios",
	}
}

func TestCreateVM_success(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	svc := NewVMService(mock)

	vm, err := svc.CreateVM(context.Background(), validCreateReq())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vm.Name != "test-vm" {
		t.Errorf("expected name test-vm, got %q", vm.Name)
	}
}

func TestCreateVM_withISO(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	var definedXML string
	mock.domainDefine = func(xmlStr string) (golibvirt.Domain, error) {
		definedXML = xmlStr
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: -1}, nil
	}
	svc := NewVMService(mock)

	req := validCreateReq()
	req.ISO = "/var/lib/kvmd/isos/ubuntu.iso"
	_, err := svc.CreateVM(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if definedXML == "" {
		t.Fatal("domain XML was not passed to define")
	}
}

func TestCreateVM_validationErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		req  CreateVMRequest
	}{
		{name: "empty name", req: CreateVMRequest{CPU: 1, RAM: 1024 * 1024 * 1024, DiskSize: 1024 * 1024 * 1024, Network: "default"}},
		{name: "zero cpu", req: CreateVMRequest{Name: "vm", CPU: 0, RAM: 1024 * 1024 * 1024, DiskSize: 1024 * 1024 * 1024, Network: "default"}},
		{name: "low ram", req: CreateVMRequest{Name: "vm", CPU: 1, RAM: 100, DiskSize: 1024 * 1024 * 1024, Network: "default"}},
		{name: "low disk", req: CreateVMRequest{Name: "vm", CPU: 1, RAM: 1024 * 1024 * 1024, DiskSize: 100, Network: "default"}},
		{name: "no network", req: CreateVMRequest{Name: "vm", CPU: 1, RAM: 1024 * 1024 * 1024, DiskSize: 1024 * 1024 * 1024}},
		{name: "bad boot mode", req: CreateVMRequest{Name: "vm", CPU: 1, RAM: 1024 * 1024 * 1024, DiskSize: 1024 * 1024 * 1024, Network: "default", BootMode: "invalid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mock := newCreateMock()
			svc := NewVMService(mock)
			_, err := svc.CreateVM(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestCreateVM_poolLookupError(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	mock.poolLookup = func(name string) (golibvirt.StoragePool, error) {
		return golibvirt.StoragePool{}, errors.New("pool not found")
	}
	svc := NewVMService(mock)

	_, err := svc.CreateVM(context.Background(), validCreateReq())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateVM_volCreateError(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	mock.volCreate = func(pool golibvirt.StoragePool, xmlStr string, flags golibvirt.StorageVolCreateFlags) (golibvirt.StorageVol, error) {
		return golibvirt.StorageVol{}, errors.New("vol create failed")
	}
	svc := NewVMService(mock)

	_, err := svc.CreateVM(context.Background(), validCreateReq())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateVM_defineError(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	mock.domainDefine = func(xmlStr string) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("define failed")
	}
	svc := NewVMService(mock)

	_, err := svc.CreateVM(context.Background(), validCreateReq())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateVM_defaultBootMode(t *testing.T) {
	t.Parallel()
	mock := newCreateMock()
	svc := NewVMService(mock)

	req := validCreateReq()
	req.BootMode = ""
	vm, err := svc.CreateVM(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vm == nil {
		t.Fatal("expected non-nil vm")
	}
}

func TestCreateVMRequest_Valid(t *testing.T) {
	t.Parallel()
	req := validCreateReq()
	problems := req.Valid()
	if len(problems) != 0 {
		t.Errorf("expected no problems, got %v", problems)
	}
}

func newPowerMock(state golibvirt.DomainState) *mockVMLibvirt {
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: 1}, nil
	}
	mock.domainInfo = func(dom golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error) {
		return uint8(state), 2097152, 2097152, 2, 1000000, nil
	}
	mock.domainCreate = func(dom golibvirt.Domain) error { return nil }
	mock.domainShutdown = func(dom golibvirt.Domain) error { return nil }
	mock.domainDestroy = func(dom golibvirt.Domain) error { return nil }
	mock.domainReboot = func(dom golibvirt.Domain, flags golibvirt.DomainRebootFlagValues) error { return nil }
	mock.domainSuspend = func(dom golibvirt.Domain) error { return nil }
	mock.domainResume = func(dom golibvirt.Domain) error { return nil }
	return mock
}

const testVMID = "01020304-0506-0708-090a-0b0c0d0e0f10"

func TestStartVM_success(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStartVM_alreadyRunning(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestStartVM_paused(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestStartVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestStartVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	mock.domainCreate = func(dom golibvirt.Domain) error {
		return errors.New("libvirt error")
	}
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestStopVM_success(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.StopVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStopVM_notRunning(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.StopVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestStopVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.StopVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestStopVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainShutdown = func(dom golibvirt.Domain) error {
		return errors.New("shutdown failed")
	}
	svc := NewVMService(mock)

	err := svc.StopVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestForceStopVM_running(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.ForceStopVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestForceStopVM_paused(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	svc := NewVMService(mock)

	err := svc.ForceStopVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestForceStopVM_shutoff(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.ForceStopVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestForceStopVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.ForceStopVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestForceStopVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainDestroy = func(dom golibvirt.Domain) error {
		return errors.New("destroy failed")
	}
	svc := NewVMService(mock)

	err := svc.ForceStopVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRebootVM_success(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.RebootVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRebootVM_notRunning(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.RebootVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestRebootVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.RebootVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestRebootVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainReboot = func(dom golibvirt.Domain, flags golibvirt.DomainRebootFlagValues) error {
		return errors.New("reboot failed")
	}
	svc := NewVMService(mock)

	err := svc.RebootVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestStartVM_invalidUUID(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.StartVM(context.Background(), "not-a-uuid")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestPauseVM_success(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.PauseVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPauseVM_notRunning(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.PauseVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestPauseVM_alreadyPaused(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	svc := NewVMService(mock)

	err := svc.PauseVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestPauseVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.PauseVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestPauseVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	mock.domainSuspend = func(dom golibvirt.Domain) error {
		return errors.New("suspend failed")
	}
	svc := NewVMService(mock)

	err := svc.PauseVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResumeVM_success(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	svc := NewVMService(mock)

	err := svc.ResumeVM(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResumeVM_notPaused(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainRunning)
	svc := NewVMService(mock)

	err := svc.ResumeVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestResumeVM_shutoff(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.ResumeVM(context.Background(), testVMID)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestResumeVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.ResumeVM(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestResumeVM_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newPowerMock(golibvirt.DomainPaused)
	mock.domainResume = func(dom golibvirt.Domain) error {
		return errors.New("resume failed")
	}
	svc := NewVMService(mock)

	err := svc.ResumeVM(context.Background(), testVMID)
	if err == nil {
		t.Fatal("expected error")
	}
}

func newDeleteMock(state golibvirt.DomainState) *mockVMLibvirt {
	mock := newPowerMock(state)
	mock.domainXML = func(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
		return testDomainXML, nil
	}
	mock.domainUndefineFlags = func(dom golibvirt.Domain, flags golibvirt.DomainUndefineFlagsValues) error {
		return nil
	}
	mock.volLookupByPath = func(path string) (golibvirt.StorageVol, error) {
		return golibvirt.StorageVol{Pool: "default", Name: "test.qcow2", Key: path}, nil
	}
	mock.volDelete = func(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
		return nil
	}
	return mock
}

func TestDeleteVM_shutoff(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteVM_running_forceStops(t *testing.T) {
	t.Parallel()
	destroyed := false
	mock := newDeleteMock(golibvirt.DomainRunning)
	mock.domainDestroy = func(dom golibvirt.Domain) error {
		destroyed = true
		return nil
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !destroyed {
		t.Error("expected domain to be force-stopped")
	}
}

func TestDeleteVM_paused_forceStops(t *testing.T) {
	t.Parallel()
	destroyed := false
	mock := newDeleteMock(golibvirt.DomainPaused)
	mock.domainDestroy = func(dom golibvirt.Domain) error {
		destroyed = true
		return nil
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !destroyed {
		t.Error("expected domain to be force-stopped")
	}
}

func TestDeleteVM_withDisks(t *testing.T) {
	t.Parallel()
	deletedPaths := []string{}
	mock := newDeleteMock(golibvirt.DomainShutoff)
	mock.volDelete = func(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
		deletedPaths = append(deletedPaths, vol.Key)
		return nil
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deletedPaths) != 1 {
		t.Fatalf("expected 1 deleted volume, got %d", len(deletedPaths))
	}
	if deletedPaths[0] != "/var/lib/kvmd/images/test.qcow2" {
		t.Errorf("expected path /var/lib/kvmd/images/test.qcow2, got %q", deletedPaths[0])
	}
}

func TestDeleteVM_notFound(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestDeleteVM_invalidUUID(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), "not-a-uuid", false)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestDeleteVM_destroyError(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainRunning)
	mock.domainDestroy = func(dom golibvirt.Domain) error {
		return errors.New("destroy failed")
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteVM_undefineError(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	mock.domainUndefineFlags = func(dom golibvirt.Domain, flags golibvirt.DomainUndefineFlagsValues) error {
		return errors.New("undefine failed")
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, false)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteVM_volDeleteError(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	mock.volDelete = func(vol golibvirt.StorageVol, flags golibvirt.StorageVolDeleteFlags) error {
		return errors.New("vol delete failed")
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, true)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteVM_volLookupNotFound_skips(t *testing.T) {
	t.Parallel()
	mock := newDeleteMock(golibvirt.DomainShutoff)
	mock.volLookupByPath = func(path string) (golibvirt.StorageVol, error) {
		return golibvirt.StorageVol{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.DeleteVM(context.Background(), testVMID, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

const testSnapshotXML = `<domainsnapshot>
  <name>snap1</name>
  <description>test snapshot</description>
  <state>shutoff</state>
  <creationTime>1700000000</creationTime>
</domainsnapshot>`

func newSnapshotMock() *mockVMLibvirt {
	mock := newVMDefaultMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{Name: "test-vm", UUID: testUUID(), ID: 1}, nil
	}
	mock.listAllSnapshots = func(dom golibvirt.Domain, n int32, flags uint32) ([]golibvirt.DomainSnapshot, int32, error) {
		return []golibvirt.DomainSnapshot{{Name: "snap1", Dom: dom}}, 1, nil
	}
	mock.snapshotGetXML = func(snap golibvirt.DomainSnapshot, flags uint32) (string, error) {
		return testSnapshotXML, nil
	}
	mock.snapshotCreateXML = func(dom golibvirt.Domain, xmlDesc string, flags uint32) (golibvirt.DomainSnapshot, error) {
		return golibvirt.DomainSnapshot{Name: "snap1", Dom: dom}, nil
	}
	mock.snapshotLookupByName = func(dom golibvirt.Domain, name string, flags uint32) (golibvirt.DomainSnapshot, error) {
		return golibvirt.DomainSnapshot{Name: name, Dom: dom}, nil
	}
	mock.revertToSnapshot = func(snap golibvirt.DomainSnapshot, flags uint32) error {
		return nil
	}
	mock.snapshotDelete = func(snap golibvirt.DomainSnapshot, flags golibvirt.DomainSnapshotDeleteFlags) error {
		return nil
	}
	return mock
}

func TestListSnapshots_success(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	svc := NewVMService(mock)

	snaps, err := svc.ListSnapshots(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snaps))
	}
	if snaps[0].Name != "snap1" {
		t.Errorf("expected name snap1, got %q", snaps[0].Name)
	}
	if snaps[0].State != "shutoff" {
		t.Errorf("expected state shutoff, got %q", snaps[0].State)
	}
	if snaps[0].CreatedAt != 1700000000 {
		t.Errorf("expected createdAt 1700000000, got %d", snaps[0].CreatedAt)
	}
}

func TestListSnapshots_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	_, err := svc.ListSnapshots(context.Background(), testVMID)
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestListSnapshots_invalidUUID(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	svc := NewVMService(mock)

	_, err := svc.ListSnapshots(context.Background(), "not-a-uuid")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestListSnapshots_empty(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.listAllSnapshots = func(dom golibvirt.Domain, n int32, flags uint32) ([]golibvirt.DomainSnapshot, int32, error) {
		return []golibvirt.DomainSnapshot{}, 0, nil
	}
	svc := NewVMService(mock)

	snaps, err := svc.ListSnapshots(context.Background(), testVMID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(snaps) != 0 {
		t.Errorf("expected 0 snapshots, got %d", len(snaps))
	}
}

func TestCreateSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	svc := NewVMService(mock)

	snap, err := svc.CreateSnapshot(context.Background(), testVMID, CreateSnapshotRequest{
		Name:        "snap1",
		Description: "test snapshot",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap.Name != "snap1" {
		t.Errorf("expected name snap1, got %q", snap.Name)
	}
	if snap.State != "shutoff" {
		t.Errorf("expected state shutoff, got %q", snap.State)
	}
}

func TestCreateSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	_, err := svc.CreateSnapshot(context.Background(), testVMID, CreateSnapshotRequest{Name: "snap1"})
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestCreateSnapshot_libvirtError(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.snapshotCreateXML = func(dom golibvirt.Domain, xmlDesc string, flags uint32) (golibvirt.DomainSnapshot, error) {
		return golibvirt.DomainSnapshot{}, errors.New("snapshot failed")
	}
	svc := NewVMService(mock)

	_, err := svc.CreateSnapshot(context.Background(), testVMID, CreateSnapshotRequest{Name: "snap1"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRevertSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	svc := NewVMService(mock)

	err := svc.RevertSnapshot(context.Background(), testVMID, "snap1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRevertSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.RevertSnapshot(context.Background(), testVMID, "snap1")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestRevertSnapshot_snapshotNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.snapshotLookupByName = func(dom golibvirt.Domain, name string, flags uint32) (golibvirt.DomainSnapshot, error) {
		return golibvirt.DomainSnapshot{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.RevertSnapshot(context.Background(), testVMID, "snap1")
	if !errors.Is(err, ErrSnapshotNotFound) {
		t.Errorf("expected ErrSnapshotNotFound, got %v", err)
	}
}

func TestDeleteSnapshot_success(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	svc := NewVMService(mock)

	err := svc.DeleteSnapshot(context.Background(), testVMID, "snap1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteSnapshot_vmNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.domainLookup = func(uuid golibvirt.UUID) (golibvirt.Domain, error) {
		return golibvirt.Domain{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.DeleteSnapshot(context.Background(), testVMID, "snap1")
	if !errors.Is(err, ErrVMNotFound) {
		t.Errorf("expected ErrVMNotFound, got %v", err)
	}
}

func TestDeleteSnapshot_snapshotNotFound(t *testing.T) {
	t.Parallel()
	mock := newSnapshotMock()
	mock.snapshotLookupByName = func(dom golibvirt.Domain, name string, flags uint32) (golibvirt.DomainSnapshot, error) {
		return golibvirt.DomainSnapshot{}, errors.New("not found")
	}
	svc := NewVMService(mock)

	err := svc.DeleteSnapshot(context.Background(), testVMID, "snap1")
	if !errors.Is(err, ErrSnapshotNotFound) {
		t.Errorf("expected ErrSnapshotNotFound, got %v", err)
	}
}
