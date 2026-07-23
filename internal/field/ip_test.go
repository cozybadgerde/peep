package field

import (
	"net"
	"testing"
)

func TestPrimaryIP(t *testing.T) {
	// ipnet builds a *net.IPNet the way net.InterfaceAddrs returns them.
	ipnet := func(ip string) net.Addr { return &net.IPNet{IP: net.ParseIP(ip)} }

	cases := []struct {
		name  string
		addrs []net.Addr
		want  string
	}{
		{"none", nil, ""},
		{"loopback only", []net.Addr{ipnet("127.0.0.1"), ipnet("::1")}, ""},
		{"ipv6 skipped", []net.Addr{ipnet("fe80::1")}, ""},
		{"picks ipv4", []net.Addr{ipnet("192.168.1.20")}, "192.168.1.20"},
		{"skips loopback then picks", []net.Addr{ipnet("127.0.0.1"), ipnet("10.0.0.5")}, "10.0.0.5"},
		{"ipv6 before ipv4", []net.Addr{ipnet("fe80::1"), ipnet("192.168.0.2")}, "192.168.0.2"},
		{"first of several", []net.Addr{ipnet("10.0.0.5"), ipnet("192.168.1.20")}, "10.0.0.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := primaryIP(tc.addrs); got != tc.want {
				t.Errorf("primaryIP() = %q, want %q", got, tc.want)
			}
		})
	}
}
