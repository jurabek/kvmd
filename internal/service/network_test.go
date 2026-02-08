package service

import (
	"context"
	"errors"
	"testing"

	golibvirt "github.com/digitalocean/go-libvirt"
)

type mockNetworkProvider struct {
	connectListAllNetworks func(int32, golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error)
	connectListAllDomains  func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	domainGetXMLDesc       func(golibvirt.Domain, golibvirt.DomainXMLFlags) (string, error)
	networkGetXMLDesc      func(golibvirt.Network, uint32) (string, error)
	networkIsActive        func(golibvirt.Network) (int32, error)
	networkLookupByName    func(string) (golibvirt.Network, error)
	networkDefineXML       func(string) (golibvirt.Network, error)
	networkCreate          func(golibvirt.Network) error
	networkDestroy         func(golibvirt.Network) error
	networkUndefine        func(golibvirt.Network) error
	networkGetDhcpLeases   func(golibvirt.Network, golibvirt.OptString, int32, uint32) ([]golibvirt.NetworkDhcpLease, uint32, error)
}

func (m *mockNetworkProvider) ConnectListAllNetworks(n int32, f golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error) {
	return m.connectListAllNetworks(n, f)
}

func (m *mockNetworkProvider) ConnectListAllDomains(n int32, f golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
	return m.connectListAllDomains(n, f)
}

func (m *mockNetworkProvider) DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error) {
	return m.domainGetXMLDesc(dom, flags)
}

func (m *mockNetworkProvider) NetworkGetXMLDesc(net golibvirt.Network, flags uint32) (string, error) {
	return m.networkGetXMLDesc(net, flags)
}

func (m *mockNetworkProvider) NetworkIsActive(net golibvirt.Network) (int32, error) {
	return m.networkIsActive(net)
}

func (m *mockNetworkProvider) NetworkLookupByName(name string) (golibvirt.Network, error) {
	return m.networkLookupByName(name)
}

func (m *mockNetworkProvider) NetworkDefineXML(xml string) (golibvirt.Network, error) {
	return m.networkDefineXML(xml)
}

func (m *mockNetworkProvider) NetworkCreate(net golibvirt.Network) error {
	return m.networkCreate(net)
}

func (m *mockNetworkProvider) NetworkDestroy(net golibvirt.Network) error {
	return m.networkDestroy(net)
}

func (m *mockNetworkProvider) NetworkUndefine(net golibvirt.Network) error {
	return m.networkUndefine(net)
}

func (m *mockNetworkProvider) NetworkGetDhcpLeases(net golibvirt.Network, mac golibvirt.OptString, needResults int32, flags uint32) ([]golibvirt.NetworkDhcpLease, uint32, error) {
	return m.networkGetDhcpLeases(net, mac, needResults, flags)
}

const testNATNetworkXML = `<network>
  <name>default</name>
  <forward mode="nat"/>
  <ip address="192.168.122.0" prefix="24">
    <dhcp>
      <range start="192.168.122.2" end="192.168.122.254"/>
    </dhcp>
  </ip>
</network>`

const testBridgeNetworkXML = `<network>
  <name>br0</name>
  <forward mode="bridge"/>
  <bridge name="br0"/>
</network>`

func newMockNetworkProvider() *mockNetworkProvider {
	return &mockNetworkProvider{
		connectListAllNetworks: func(int32, golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error) {
			return []golibvirt.Network{{Name: "default"}}, 1, nil
		},
		connectListAllDomains: func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
			return []golibvirt.Domain{}, 0, nil
		},
		domainGetXMLDesc: func(golibvirt.Domain, golibvirt.DomainXMLFlags) (string, error) {
			return "<domain/>", nil
		},
		networkGetXMLDesc: func(golibvirt.Network, uint32) (string, error) {
			return testNATNetworkXML, nil
		},
		networkIsActive: func(golibvirt.Network) (int32, error) {
			return 1, nil
		},
		networkLookupByName: func(string) (golibvirt.Network, error) {
			return golibvirt.Network{}, errors.New("not found")
		},
		networkDefineXML: func(xml string) (golibvirt.Network, error) {
			return golibvirt.Network{Name: "new-net"}, nil
		},
		networkCreate: func(golibvirt.Network) error {
			return nil
		},
		networkDestroy: func(golibvirt.Network) error {
			return nil
		},
		networkUndefine: func(golibvirt.Network) error {
			return nil
		},
		networkGetDhcpLeases: func(golibvirt.Network, golibvirt.OptString, int32, uint32) ([]golibvirt.NetworkDhcpLease, uint32, error) {
			return []golibvirt.NetworkDhcpLease{}, 0, nil
		},
	}
}

func TestListNetworks_success(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	svc := NewNetworkService(mock)

	nets, err := svc.ListNetworks(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nets) != 1 {
		t.Fatalf("expected 1 network, got %d", len(nets))
	}
	if nets[0].Name != "default" {
		t.Errorf("expected name default, got %q", nets[0].Name)
	}
	if nets[0].Type != "nat" {
		t.Errorf("expected type nat, got %q", nets[0].Type)
	}
	if nets[0].Subnet != "192.168.122.0/24" {
		t.Errorf("expected subnet 192.168.122.0/24, got %q", nets[0].Subnet)
	}
	if nets[0].DHCPStart != "192.168.122.2" {
		t.Errorf("expected dhcp_start 192.168.122.2, got %q", nets[0].DHCPStart)
	}
	if !nets[0].Active {
		t.Error("expected network to be active")
	}
}

func TestListNetworks_empty(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.connectListAllNetworks = func(int32, golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error) {
		return []golibvirt.Network{}, 0, nil
	}
	svc := NewNetworkService(mock)

	nets, err := svc.ListNetworks(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nets) != 0 {
		t.Errorf("expected 0 networks, got %d", len(nets))
	}
}

func TestListNetworks_listError(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.connectListAllNetworks = func(int32, golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error) {
		return nil, 0, errors.New("connection error")
	}
	svc := NewNetworkService(mock)

	_, err := svc.ListNetworks(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateNATNetwork_success(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	svc := NewNetworkService(mock)

	req := CreateNATNetworkRequest{
		Name:      "test-net",
		Subnet:    "10.0.0.0/24",
		DHCPStart: "10.0.0.10",
		DHCPEnd:   "10.0.0.254",
	}
	net, err := svc.CreateNATNetwork(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if net.Name != "test-net" {
		t.Errorf("expected name test-net, got %q", net.Name)
	}
	if net.Type != "nat" {
		t.Errorf("expected type nat, got %q", net.Type)
	}
	if !net.Active {
		t.Error("expected network to be active")
	}
}

func TestCreateNATNetwork_exists(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.networkLookupByName = func(string) (golibvirt.Network, error) {
		return golibvirt.Network{Name: "existing"}, nil
	}
	svc := NewNetworkService(mock)

	req := CreateNATNetworkRequest{
		Name:      "existing",
		Subnet:    "10.0.0.0/24",
		DHCPStart: "10.0.0.10",
		DHCPEnd:   "10.0.0.254",
	}
	_, err := svc.CreateNATNetwork(context.Background(), req)
	if !errors.Is(err, ErrNetworkExists) {
		t.Fatalf("expected ErrNetworkExists, got %v", err)
	}
}

func TestCreateBridgeNetwork_success(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	svc := NewNetworkService(mock)

	req := CreateBridgeNetworkRequest{
		Name:   "br-net",
		Bridge: "br0",
	}
	net, err := svc.CreateBridgeNetwork(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if net.Name != "br-net" {
		t.Errorf("expected name br-net, got %q", net.Name)
	}
	if net.Type != "bridge" {
		t.Errorf("expected type bridge, got %q", net.Type)
	}
}

func TestCreateBridgeNetwork_exists(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.networkLookupByName = func(string) (golibvirt.Network, error) {
		return golibvirt.Network{Name: "existing"}, nil
	}
	svc := NewNetworkService(mock)

	req := CreateBridgeNetworkRequest{
		Name:   "existing",
		Bridge: "br0",
	}
	_, err := svc.CreateBridgeNetwork(context.Background(), req)
	if !errors.Is(err, ErrNetworkExists) {
		t.Fatalf("expected ErrNetworkExists, got %v", err)
	}
}

func TestDeleteNetwork_success(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.networkLookupByName = func(string) (golibvirt.Network, error) {
		return golibvirt.Network{Name: "default"}, nil
	}
	svc := NewNetworkService(mock)

	err := svc.DeleteNetwork(context.Background(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteNetwork_notFound(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	svc := NewNetworkService(mock)

	err := svc.DeleteNetwork(context.Background(), "missing")
	if !errors.Is(err, ErrNetworkNotFound) {
		t.Fatalf("expected ErrNetworkNotFound, got %v", err)
	}
}

func TestDeleteNetwork_inUse(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.networkLookupByName = func(string) (golibvirt.Network, error) {
		return golibvirt.Network{Name: "default"}, nil
	}
	mock.connectListAllDomains = func(int32, golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error) {
		return []golibvirt.Domain{{Name: "vm1"}}, 1, nil
	}
	mock.domainGetXMLDesc = func(golibvirt.Domain, golibvirt.DomainXMLFlags) (string, error) {
		return `<domain><devices><interface><source network='default'/></interface></devices></domain>`, nil
	}
	svc := NewNetworkService(mock)

	err := svc.DeleteNetwork(context.Background(), "default")
	if !errors.Is(err, ErrNetworkInUse) {
		t.Fatalf("expected ErrNetworkInUse, got %v", err)
	}
}

func TestGetDHCPLeases_success(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	mock.networkLookupByName = func(string) (golibvirt.Network, error) {
		return golibvirt.Network{Name: "default"}, nil
	}
	mock.networkGetDhcpLeases = func(golibvirt.Network, golibvirt.OptString, int32, uint32) ([]golibvirt.NetworkDhcpLease, uint32, error) {
		return []golibvirt.NetworkDhcpLease{
			{
				Ipaddr:     "192.168.122.100",
				Expirytime: 1700000000,
				Mac:        golibvirt.OptString{"aa:bb:cc:dd:ee:ff"},
				Hostname:   golibvirt.OptString{"myhost"},
			},
		}, 1, nil
	}
	svc := NewNetworkService(mock)

	leases, err := svc.GetDHCPLeases(context.Background(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(leases) != 1 {
		t.Fatalf("expected 1 lease, got %d", len(leases))
	}
	if leases[0].IP != "192.168.122.100" {
		t.Errorf("expected IP 192.168.122.100, got %q", leases[0].IP)
	}
	if leases[0].MAC != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected MAC aa:bb:cc:dd:ee:ff, got %q", leases[0].MAC)
	}
	if leases[0].Hostname != "myhost" {
		t.Errorf("expected hostname myhost, got %q", leases[0].Hostname)
	}
}

func TestGetDHCPLeases_notFound(t *testing.T) {
	t.Parallel()
	mock := newMockNetworkProvider()
	svc := NewNetworkService(mock)

	_, err := svc.GetDHCPLeases(context.Background(), "missing")
	if !errors.Is(err, ErrNetworkNotFound) {
		t.Fatalf("expected ErrNetworkNotFound, got %v", err)
	}
}

func TestParseNetworkXML_bridge(t *testing.T) {
	t.Parallel()
	info := parseNetworkXML("br0", testBridgeNetworkXML, true)
	if info.Type != "bridge" {
		t.Errorf("expected type bridge, got %q", info.Type)
	}
	if info.Subnet != "" {
		t.Errorf("expected empty subnet, got %q", info.Subnet)
	}
}
