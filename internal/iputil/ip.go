package iputil

import (
	"net/netip"
	"strings"
)

// Status describes whether an address can be safely queried through an external API.
type Status int

const (
	Invalid Status = iota
	Private
	Public
)

// Classify validates IPv4 and IPv6 input with net/netip.
// Private and loopback addresses are intentionally not sent to an external service.
func Classify(raw string) (netip.Addr, Status) {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return netip.Addr{}, Invalid
	}

	if addr.IsPrivate() || addr.IsLoopback() {
		return addr, Private
	}

	return addr, Public
}
