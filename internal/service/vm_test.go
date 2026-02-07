package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockVMLibvirt struct {
	listDomains func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	domainInfo  func(golibvirt.Domain) (uint8, uint64, uint64, uint16, uint64, error)
	domainXML   func(golibvirt.Domain, golibvirt.DomainXMLFlags) (string, error)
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

func testUUID() golibvirt.UUID {
	return golibvirt.UUID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
}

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
