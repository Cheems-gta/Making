package mobilebridge

import (
	"net/netip"
	"testing"
)

func TestVirtualDNSAddressClassification(t *testing.T) {
	for _, tc := range []struct {
		addr string
		want bool
	}{
		{"10.77.0.2:53", true},
		{"[::ffff:10.77.0.2]:53", true},
		{"[fd77:77::2]:53", true},
		{"10.77.0.2:443", false},
		{"192.0.2.1:53", false},
		{"[2001:db8::1]:53", false},
	} {
		if got := isVirtualDNS(netip.MustParseAddrPort(tc.addr)); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.addr, got, tc.want)
		}
	}
}

var virtualDNSBenchmarkSink bool

func BenchmarkVirtualDNSClassification(b *testing.B) {
	addresses := []netip.AddrPort{
		netip.MustParseAddrPort("10.77.0.2:53"),
		netip.MustParseAddrPort("[fd77:77::2]:53"),
		netip.MustParseAddrPort("192.0.2.1:53"),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		virtualDNSBenchmarkSink = isVirtualDNS(addresses[i%len(addresses)])
	}
}
