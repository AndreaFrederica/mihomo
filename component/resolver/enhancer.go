package resolver

import "net/netip"

var DefaultHostMapper Enhancer

type Enhancer interface {
	FakeIPEnabled() bool
	MappingEnabled() bool
	IsFakeIP(netip.Addr) bool
	IsFakeBroadcastIP(netip.Addr) bool
	IsExistFakeIP(netip.Addr) bool
	FindHostByIP(netip.Addr) (string, bool)
	FlushFakeIP() error
	InsertHostByIP(netip.Addr, string)
	StoreFakePoolState()
}

// FakeIPAllocator is implemented by DNS enhancers that own a Fake-IP pool.
// It lets an authorized local DNS front-end ask Mihomo for the canonical
// domain-to-Fake-IP mapping, so Mihomo can later map the client's connection
// back to the same host.
type FakeIPAllocator interface {
	AllocateFakeIP(host string) (ipv4 netip.Addr, ipv6 netip.Addr, skipped bool)
}

func FakeIPEnabled() bool {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.FakeIPEnabled()
	}

	return false
}

func MappingEnabled() bool {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.MappingEnabled()
	}

	return false
}

func IsFakeIP(ip netip.Addr) bool {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.IsFakeIP(ip)
	}

	return false
}

func IsFakeBroadcastIP(ip netip.Addr) bool {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.IsFakeBroadcastIP(ip)
	}

	return false
}

func IsExistFakeIP(ip netip.Addr) bool {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.IsExistFakeIP(ip)
	}

	return false
}

func InsertHostByIP(ip netip.Addr, host string) {
	if mapper := DefaultHostMapper; mapper != nil {
		mapper.InsertHostByIP(ip, host)
	}
}

func FindHostByIP(ip netip.Addr) (string, bool) {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.FindHostByIP(ip)
	}

	return "", false
}

func FlushFakeIP() error {
	if mapper := DefaultHostMapper; mapper != nil {
		return mapper.FlushFakeIP()
	}
	return nil
}

func StoreFakePoolState() {
	if mapper := DefaultHostMapper; mapper != nil {
		mapper.StoreFakePoolState()
	}
}

// AllocateFakeIP returns the stable Fake-IP mapping for host from the active
// DNS enhancer. skipped is true for domains excluded by fake-ip-filter.
func AllocateFakeIP(host string) (ipv4 netip.Addr, ipv6 netip.Addr, skipped bool, enabled bool) {
	if mapper := DefaultHostMapper; mapper != nil {
		if allocator, ok := mapper.(FakeIPAllocator); ok {
			ipv4, ipv6, skipped = allocator.AllocateFakeIP(host)
			return ipv4, ipv6, skipped, true
		}
	}
	return netip.Addr{}, netip.Addr{}, false, false
}
