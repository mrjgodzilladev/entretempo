package httpserver

import (
	"net/http/httptest"
	"net/netip"
	"testing"

	"appointmenthub.local/app/internal/config"
)

func TestClientIPTrustedProxyPolicy(t *testing.T) {
	trusted := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.1.10/32"),
	}
	cases := []struct {
		name   string
		remote string
		xff    string
		want   string
	}{
		{"direct client", "203.0.113.7:1234", "", "203.0.113.7"},
		{"untrusted peer cannot spoof", "203.0.113.7:1234", "1.2.3.4", "203.0.113.7"},
		{"trusted proxy single hop", "10.0.0.5:1234", "198.51.100.9", "198.51.100.9"},
		{"trusted proxy chain", "10.0.0.5:1234", "198.51.100.9, 10.0.0.6", "198.51.100.9"},
		{"left entries are not trusted", "10.0.0.5:1234", "1.2.3.4, 198.51.100.9", "198.51.100.9"},
		{"malformed chain falls back to peer", "10.0.0.5:1234", "not-an-ip", "10.0.0.5"},
		{"all hops trusted", "10.0.0.5:1234", "10.0.0.7, 10.0.0.6", "10.0.0.7"},
		{"specific trusted address", "192.168.1.10:1234", "203.0.113.50", "203.0.113.50"},
		{"specific address outside", "192.168.1.11:1234", "203.0.113.50", "192.168.1.11"},
		{"no trusted configuration", "10.0.0.5:1234", "203.0.113.50", "10.0.0.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proxies := trusted
			if tc.name == "no trusted configuration" {
				proxies = nil
			}
			s := &Server{cfg: config.Config{TrustedProxies: proxies}}
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.remote
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := s.clientIP(r); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
