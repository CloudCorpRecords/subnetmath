// Package main implements subnetmath: an IPv4/IPv6 CIDR calculator.
// Standard library only (net/netip, math/big).
package main

import (
	"fmt"
	"math/big"
	"net/netip"
	"strings"
)

// Info describes one CIDR block.
type Info struct {
	CIDR      string `json:"cidr"`
	Version   int    `json:"version"` // 4 or 6
	Network   string `json:"network"`
	Last      string `json:"last"`
	Broadcast string `json:"broadcast,omitempty"` // IPv4 only
	Netmask   string `json:"netmask,omitempty"`   // IPv4 only
	Wildcard  string `json:"wildcard,omitempty"`  // IPv4 only
	PrefixLen int    `json:"prefix_length"`
	Count     string `json:"address_count"` // decimal string; IPv6 counts exceed uint64
}

// ParsePrefix parses a CIDR string and normalizes it to its masked
// (network) form.
func ParsePrefix(s string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(s))
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("bad CIDR %q: %w", s, err)
	}
	return p.Masked(), nil
}

func bitLen(p netip.Prefix) int {
	if p.Addr().Is4() {
		return 32
	}
	return 128
}

// InfoOf computes the full description of a CIDR block.
func InfoOf(p netip.Prefix) Info {
	p = p.Masked()
	bits := bitLen(p)
	hostBits := uint(bits - p.Bits())
	count := new(big.Int).Lsh(big.NewInt(1), hostBits)
	info := Info{
		CIDR:      p.String(),
		Network:   p.Addr().String(),
		PrefixLen: p.Bits(),
		Count:     count.String(),
	}
	if p.Addr().Is4() {
		info.Version = 4
		last := lastAddr(p)
		info.Last = last.String()
		info.Broadcast = last.String()
		mask := netip.AddrFrom4(maskBytes(p.Bits(), false))
		info.Netmask = mask.String()
		wild := netip.AddrFrom4(maskBytes(p.Bits(), true))
		info.Wildcard = wild.String()
	} else {
		info.Version = 6
		info.Last = lastAddr(p).String()
	}
	return info
}

// lastAddr returns the highest address in the prefix.
func lastAddr(p netip.Prefix) netip.Addr {
	p = p.Masked()
	a := p.Addr()
	hostBits := bitLen(p) - p.Bits()
	if a.Is4() {
		b := a.As4()
		for i := 0; i < 4; i++ {
			remBits := hostBits - (3-i)*8
			switch {
			case remBits >= 8:
				b[i] = 0xff
			case remBits > 0:
				b[i] |= byte(0xff >> (8 - remBits))
			}
		}
		return netip.AddrFrom4(b)
	}
	b := a.As16()
	for i := 0; i < 16; i++ {
		remBits := hostBits - (15-i)*8
		switch {
		case remBits >= 8:
			b[i] = 0xff
		case remBits > 0:
			b[i] |= byte(0xff >> (8 - remBits))
		}
	}
	return netip.AddrFrom16(b)
}

func maskBytes(prefixLen int, invert bool) [4]byte {
	var b [4]byte
	for i := 0; i < 4; i++ {
		remBits := prefixLen - i*8
		switch {
		case remBits >= 8:
			b[i] = 0xff
		case remBits > 0:
			b[i] = byte(0xff << (8 - remBits))
		}
		if invert {
			b[i] = ^b[i]
		}
	}
	return b
}

// Contains reports whether ip is inside prefix p.
func Contains(p netip.Prefix, ip string) (bool, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false, fmt.Errorf("bad IP %q: %w", ip, err)
	}
	if addr.Is4() != p.Addr().Is4() {
		return false, fmt.Errorf("address family mismatch: %s vs %s", ip, p.String())
	}
	return p.Contains(addr), nil
}

// Overlaps reports whether two prefixes share any address.
func Overlaps(a, b netip.Prefix) (bool, error) {
	if a.Addr().Is4() != b.Addr().Is4() {
		return false, fmt.Errorf("address family mismatch: %s vs %s", a.String(), b.String())
	}
	return a.Overlaps(b), nil
}

// Split divides p into subnets of the given new prefix length and
// returns all of them. The count is capped at 65536 to keep output
// bounded; asking for more is an error, not a truncated list.
func Split(p netip.Prefix, newBits int) ([]netip.Prefix, error) {
	p = p.Masked()
	bits := bitLen(p)
	if newBits < p.Bits() || newBits > bits {
		return nil, fmt.Errorf("new prefix length %d out of range %d..%d for %s", newBits, p.Bits(), bits, p.String())
	}
	n := newBits - p.Bits()
	total := 1 << n
	if n > 16 {
		return nil, fmt.Errorf("splitting %s to /%d would produce %d subnets (cap 65536)", p.String(), newBits, int64(1)<<n)
	}
	out := make([]netip.Prefix, 0, total)
	base := addrToBig(p.Addr())
	step := new(big.Int).Lsh(big.NewInt(1), uint(bits-newBits))
	for i := 0; i < total; i++ {
		addrInt := new(big.Int).Add(base, new(big.Int).Mul(step, big.NewInt(int64(i))))
		out = append(out, netip.PrefixFrom(bigToAddr(addrInt, p.Addr().Is4()), newBits))
	}
	return out, nil
}

func addrToBig(a netip.Addr) *big.Int {
	if a.Is4() {
		b := a.As4()
		return new(big.Int).SetBytes(b[:])
	}
	b := a.As16()
	return new(big.Int).SetBytes(b[:])
}

func bigToAddr(v *big.Int, is4 bool) netip.Addr {
	if is4 {
		var b [4]byte
		v.FillBytes(b[:])
		return netip.AddrFrom4(b)
	}
	var b [16]byte
	v.FillBytes(b[:])
	return netip.AddrFrom16(b)
}
