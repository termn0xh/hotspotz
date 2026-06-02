package hotspot

import (
	"fmt"
	"net"
	"strconv"
)

// subnetAddrs derives the gateway and DHCP range from a CIDR string.
// Convention: gateway = network base + 1, range = base+10 .. base+100.
// This keeps all derived addresses in the same /24-equivalent block regardless
// of the actual prefix length, which is intentional: the DHCP range is always
// small and predictable even on large subnets.
func subnetAddrs(cidr string) (gateway, rangeStart, rangeEnd, mask string, err error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", "", "", "", fmt.Errorf("parse cidr %q: %w", cidr, err)
	}
	_ = ip // we work from ipnet.IP (the network address)

	// Extract prefix length for use in ip addr add (e.g. "24").
	ones, _ := ipnet.Mask.Size()
	mask = strconv.Itoa(ones)

	// base is a mutable copy of the network address.
	base := make(net.IP, len(ipnet.IP))
	copy(base, ipnet.IP)

	gateway = addOffset(base, 1)
	rangeStart = addOffset(base, 10)
	rangeEnd = addOffset(base, 100)
	return gateway, rangeStart, rangeEnd, mask, nil
}

// addOffset returns a copy of ip with the last octet incremented by offset.
// Handles both 4-byte and 16-byte (IPv4-in-IPv6) representations.
func addOffset(ip net.IP, offset int) string {
	out := make(net.IP, len(ip))
	copy(out, ip)
	out[len(out)-1] += byte(offset)
	return out.String()
}
