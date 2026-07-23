package field

import (
	"fmt"
	"net"
)

// ipField reports the machine's primary non-loopback IPv4 address.
type ipField struct{}

func init() { Register("ip", func() Field { return ipField{} }) }

func (ipField) Key() string { return "ip" }

func (ipField) DefaultFormat() string { return "{icon} {value}" }

func (ipField) Vars(_ Context) (map[string]string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	ip := primaryIP(addrs)
	if ip == "" {
		return nil, fmt.Errorf("no non-loopback IPv4 address found")
	}
	return map[string]string{"value": ip}, nil
}

// primaryIP returns the first non-loopback IPv4 address from addrs, or "" if
// none qualify. On hosts with VPN or container interfaces the "first" may not
// be the real LAN NIC; an ip-type selector is left for a later iteration.
func primaryIP(addrs []net.Addr) string {
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		if v4 := ipnet.IP.To4(); v4 != nil {
			return v4.String()
		}
	}
	return ""
}
