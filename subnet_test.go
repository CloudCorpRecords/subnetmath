package main

import (
	"net/netip"
	"testing"
)

func mustPrefix(t *testing.T, s string) netip.Prefix {
	t.Helper()
	pp, err := ParsePrefix(s)
	if err != nil {
		t.Fatalf("ParsePrefix(%q): %v", s, err)
	}
	return pp
}

func TestInfoV4Slash24(t *testing.T) {
	info := InfoOf(mustPrefix(t, "192.168.1.37/24")) // host bits set: masked
	if info.CIDR != "192.168.1.0/24" {
		t.Errorf("cidr = %s", info.CIDR)
	}
	if info.Network != "192.168.1.0" || info.Last != "192.168.1.255" || info.Broadcast != "192.168.1.255" {
		t.Errorf("network/last/broadcast = %s/%s/%s", info.Network, info.Last, info.Broadcast)
	}
	if info.Netmask != "255.255.255.0" || info.Wildcard != "0.0.0.255" {
		t.Errorf("netmask/wildcard = %s/%s", info.Netmask, info.Wildcard)
	}
	if info.Count != "256" || info.PrefixLen != 24 || info.Version != 4 {
		t.Errorf("count/prefix/version = %s/%d/%d", info.Count, info.PrefixLen, info.Version)
	}
}

func TestInfoV4Slash31And32(t *testing.T) {
	info := InfoOf(mustPrefix(t, "10.0.0.0/31"))
	if info.Count != "2" || info.Last != "10.0.0.1" {
		t.Errorf("/31: count=%s last=%s", info.Count, info.Last)
	}
	info = InfoOf(mustPrefix(t, "10.0.0.5/32"))
	if info.Count != "1" || info.Network != "10.0.0.5" || info.Last != "10.0.0.5" {
		t.Errorf("/32: %+v", info)
	}
	if info.Netmask != "255.255.255.255" || info.Wildcard != "0.0.0.0" {
		t.Errorf("/32 mask: %s/%s", info.Netmask, info.Wildcard)
	}
}

func TestInfoV6(t *testing.T) {
	info := InfoOf(mustPrefix(t, "2001:db8::/126"))
	if info.Version != 6 || info.Network != "2001:db8::" || info.Last != "2001:db8::3" {
		t.Errorf("v6 /126: %+v", info)
	}
	if info.Count != "4" {
		t.Errorf("v6 /126 count = %s", info.Count)
	}
	if info.Broadcast != "" || info.Netmask != "" {
		t.Errorf("v6 must not carry broadcast/netmask: %+v", info)
	}
	big := InfoOf(mustPrefix(t, "2001:db8::/32"))
	if big.Count != "79228162514264337593543950336" { // 2^96
		t.Errorf("v6 /32 count = %s", big.Count)
	}
}

func TestContains(t *testing.T) {
	p := mustPrefix(t, "192.168.0.0/16")
	for ip, want := range map[string]bool{
		"192.168.1.1": true, "192.168.255.255": true,
		"192.169.0.1": false, "10.0.0.1": false,
	} {
		got, err := Contains(p, ip)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Contains(%s) = %v want %v", ip, got, want)
		}
	}
	if _, err := Contains(p, "2001:db8::1"); err == nil {
		t.Error("expected family mismatch error")
	}
	if _, err := Contains(p, "not-an-ip"); err == nil {
		t.Error("expected parse error")
	}
}

func TestOverlaps(t *testing.T) {
	a := mustPrefix(t, "10.0.0.0/8")
	b := mustPrefix(t, "10.1.0.0/16")
	c := mustPrefix(t, "172.16.0.0/12")
	if ok, _ := Overlaps(a, b); !ok {
		t.Error("10/8 should overlap 10.1/16")
	}
	if ok, _ := Overlaps(a, c); ok {
		t.Error("10/8 should not overlap 172.16/12")
	}
}

func TestSplit(t *testing.T) {
	subs, err := Split(mustPrefix(t, "192.168.1.0/24"), 26)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"192.168.1.0/26", "192.168.1.64/26", "192.168.1.128/26", "192.168.1.192/26"}
	if len(subs) != len(want) {
		t.Fatalf("got %d subnets want %d", len(subs), len(want))
	}
	for i := range want {
		if subs[i].String() != want[i] {
			t.Errorf("subnet %d = %s want %s", i, subs[i], want[i])
		}
	}
	v6, err := Split(mustPrefix(t, "2001:db8::/126"), 128)
	if err != nil {
		t.Fatal(err)
	}
	if len(v6) != 4 || v6[3].String() != "2001:db8::3/128" {
		t.Errorf("v6 split: %v", v6)
	}
	if _, err := Split(mustPrefix(t, "192.168.1.0/24"), 23); err == nil {
		t.Error("expected error splitting to a larger block")
	}
	if _, err := Split(mustPrefix(t, "10.0.0.0/8"), 32); err == nil {
		t.Error("expected error over the 65536 cap")
	}
}

func TestParseErrors(t *testing.T) {
	for _, s := range []string{"", "192.168.1.0", "192.168.1.0/33", "300.0.0.0/8", "abc/8"} {
		if _, err := ParsePrefix(s); err == nil {
			t.Errorf("ParsePrefix(%q): expected error", s)
		}
	}
}
