package service

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"

	golibvirt "github.com/digitalocean/go-libvirt"
)

var (
	ErrNetworkNotFound = errors.New("network not found")
	ErrNetworkExists   = errors.New("network already exists")
	ErrNetworkInUse    = errors.New("network in use by VMs")
)

type DHCPLease struct {
	Hostname string `json:"hostname,omitempty"`
	MAC      string `json:"mac,omitempty"`
	IP       string `json:"ip"`
	Expiry   int64  `json:"expiry"`
}

type NetworkInfo struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Subnet    string `json:"subnet,omitempty"`
	DHCPStart string `json:"dhcp_start,omitempty"`
	DHCPEnd   string `json:"dhcp_end,omitempty"`
	Active    bool   `json:"active"`
}

type CreateNATNetworkRequest struct {
	Name      string `json:"name"`
	Subnet    string `json:"subnet"`
	DHCPStart string `json:"dhcp_start"`
	DHCPEnd   string `json:"dhcp_end"`
}

func (r CreateNATNetworkRequest) Valid() map[string]string {
	problems := make(map[string]string)
	if r.Name == "" {
		problems["name"] = "name is required"
	}
	if r.Subnet == "" {
		problems["subnet"] = "subnet is required"
	}
	if r.DHCPStart == "" {
		problems["dhcp_start"] = "dhcp_start is required"
	}
	if r.DHCPEnd == "" {
		problems["dhcp_end"] = "dhcp_end is required"
	}
	return problems
}

type CreateBridgeNetworkRequest struct {
	Name   string `json:"name"`
	Bridge string `json:"bridge"`
}

func (r CreateBridgeNetworkRequest) Valid() map[string]string {
	problems := make(map[string]string)
	if r.Name == "" {
		problems["name"] = "name is required"
	}
	if r.Bridge == "" {
		problems["bridge"] = "bridge is required"
	}
	return problems
}

type networkProvider interface {
	ConnectListAllNetworks(needResults int32, flags golibvirt.ConnectListAllNetworksFlags) ([]golibvirt.Network, uint32, error)
	ConnectListAllDomains(needResults int32, flags golibvirt.ConnectListAllDomainsFlags) ([]golibvirt.Domain, uint32, error)
	DomainGetXMLDesc(dom golibvirt.Domain, flags golibvirt.DomainXMLFlags) (string, error)
	NetworkGetXMLDesc(net golibvirt.Network, flags uint32) (string, error)
	NetworkIsActive(net golibvirt.Network) (int32, error)
	NetworkLookupByName(name string) (golibvirt.Network, error)
	NetworkDefineXML(xml string) (golibvirt.Network, error)
	NetworkCreate(net golibvirt.Network) error
	NetworkDestroy(net golibvirt.Network) error
	NetworkUndefine(net golibvirt.Network) error
	NetworkGetDhcpLeases(net golibvirt.Network, mac golibvirt.OptString, needResults int32, flags uint32) ([]golibvirt.NetworkDhcpLease, uint32, error)
}

type NetworkService struct {
	lv networkProvider
}

func NewNetworkService(lv networkProvider) *NetworkService {
	return &NetworkService{lv: lv}
}

func (s *NetworkService) ListNetworks(ctx context.Context) ([]NetworkInfo, error) {
	nets, _, err := s.lv.ConnectListAllNetworks(-1, 0)
	if err != nil {
		return nil, fmt.Errorf("list networks: %w", err)
	}

	result := make([]NetworkInfo, 0, len(nets))
	for _, net := range nets {
		active, err := s.lv.NetworkIsActive(net)
		if err != nil {
			active = 0
		}

		xmlDesc, err := s.lv.NetworkGetXMLDesc(net, 0)
		if err != nil {
			result = append(result, NetworkInfo{
				Name:   net.Name,
				Active: active == 1,
			})
			continue
		}

		info := parseNetworkXML(net.Name, xmlDesc, active == 1)
		result = append(result, info)
	}
	return result, nil
}

func (s *NetworkService) CreateNATNetwork(ctx context.Context, req CreateNATNetworkRequest) (*NetworkInfo, error) {
	_, err := s.lv.NetworkLookupByName(req.Name)
	if err == nil {
		return nil, ErrNetworkExists
	}

	netXML := fmt.Sprintf(`<network>
  <name>%s</name>
  <forward mode="nat"/>
  <ip address="%s" prefix="24">
    <dhcp>
      <range start="%s" end="%s"/>
    </dhcp>
  </ip>
</network>`, req.Name, subnetToIP(req.Subnet), req.DHCPStart, req.DHCPEnd)

	net, err := s.lv.NetworkDefineXML(netXML)
	if err != nil {
		return nil, fmt.Errorf("define nat network: %w", err)
	}

	if err := s.lv.NetworkCreate(net); err != nil {
		return nil, fmt.Errorf("start nat network: %w", err)
	}

	return &NetworkInfo{
		Name:      req.Name,
		Type:      "nat",
		Subnet:    req.Subnet,
		DHCPStart: req.DHCPStart,
		DHCPEnd:   req.DHCPEnd,
		Active:    true,
	}, nil
}

func (s *NetworkService) CreateBridgeNetwork(ctx context.Context, req CreateBridgeNetworkRequest) (*NetworkInfo, error) {
	_, err := s.lv.NetworkLookupByName(req.Name)
	if err == nil {
		return nil, ErrNetworkExists
	}

	netXML := fmt.Sprintf(`<network>
  <name>%s</name>
  <forward mode="bridge"/>
  <bridge name="%s"/>
</network>`, req.Name, req.Bridge)

	net, err := s.lv.NetworkDefineXML(netXML)
	if err != nil {
		return nil, fmt.Errorf("define bridge network: %w", err)
	}

	if err := s.lv.NetworkCreate(net); err != nil {
		return nil, fmt.Errorf("start bridge network: %w", err)
	}

	return &NetworkInfo{
		Name:   req.Name,
		Type:   "bridge",
		Active: true,
	}, nil
}

func (s *NetworkService) DeleteNetwork(ctx context.Context, name string) error {
	net, err := s.lv.NetworkLookupByName(name)
	if err != nil {
		return ErrNetworkNotFound
	}

	if err := s.checkNetworkInUse(name); err != nil {
		return err
	}

	active, _ := s.lv.NetworkIsActive(net)
	if active == 1 {
		if err := s.lv.NetworkDestroy(net); err != nil {
			return fmt.Errorf("destroy network: %w", err)
		}
	}

	if err := s.lv.NetworkUndefine(net); err != nil {
		return fmt.Errorf("undefine network: %w", err)
	}

	return nil
}

func (s *NetworkService) GetDHCPLeases(ctx context.Context, name string) ([]DHCPLease, error) {
	net, err := s.lv.NetworkLookupByName(name)
	if err != nil {
		return nil, ErrNetworkNotFound
	}

	leases, _, err := s.lv.NetworkGetDhcpLeases(net, golibvirt.OptString{}, -1, 0)
	if err != nil {
		return nil, fmt.Errorf("get dhcp leases: %w", err)
	}

	result := make([]DHCPLease, 0, len(leases))
	for _, l := range leases {
		lease := DHCPLease{
			IP:     l.Ipaddr,
			Expiry: l.Expirytime,
		}
		if len(l.Mac) > 0 {
			lease.MAC = l.Mac[0]
		}
		if len(l.Hostname) > 0 {
			lease.Hostname = l.Hostname[0]
		}
		result = append(result, lease)
	}
	return result, nil
}

func (s *NetworkService) checkNetworkInUse(networkName string) error {
	domains, _, err := s.lv.ConnectListAllDomains(-1, 0)
	if err != nil {
		return fmt.Errorf("list domains: %w", err)
	}

	for _, dom := range domains {
		xmlDesc, err := s.lv.DomainGetXMLDesc(dom, 0)
		if err != nil {
			continue
		}
		if strings.Contains(xmlDesc, `source network='`+networkName+`'`) ||
			strings.Contains(xmlDesc, `source network="`+networkName+`"`) {
			return ErrNetworkInUse
		}
	}
	return nil
}

// subnetToIP extracts the network address from CIDR notation (e.g. "192.168.100.0/24" -> "192.168.100.0")
func subnetToIP(subnet string) string {
	for i, c := range subnet {
		if c == '/' {
			return subnet[:i]
		}
	}
	return subnet
}

type networkXML struct {
	Forward struct {
		Mode string `xml:"mode,attr"`
	} `xml:"forward"`
	IP struct {
		Address string `xml:"address,attr"`
		Prefix  string `xml:"prefix,attr"`
		Netmask string `xml:"netmask,attr"`
		DHCP    struct {
			Range struct {
				Start string `xml:"start,attr"`
				End   string `xml:"end,attr"`
			} `xml:"range"`
		} `xml:"dhcp"`
	} `xml:"ip"`
}

func parseNetworkXML(name, xmlDesc string, active bool) NetworkInfo {
	var n networkXML
	info := NetworkInfo{Name: name, Active: active}

	if err := xml.Unmarshal([]byte(xmlDesc), &n); err != nil {
		return info
	}

	switch n.Forward.Mode {
	case "nat":
		info.Type = "nat"
	case "bridge":
		info.Type = "bridge"
	default:
		info.Type = n.Forward.Mode
	}

	if n.IP.Address != "" {
		if n.IP.Prefix != "" {
			info.Subnet = n.IP.Address + "/" + n.IP.Prefix
		} else {
			info.Subnet = n.IP.Address
		}
	}

	if n.IP.DHCP.Range.Start != "" {
		info.DHCPStart = n.IP.DHCP.Range.Start
		info.DHCPEnd = n.IP.DHCP.Range.End
	}

	return info
}
