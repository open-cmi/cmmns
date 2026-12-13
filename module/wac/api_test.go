package wac

import (
	"net"
	"testing"
)

func TestIPMatchesRule(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		rule string
		want bool
	}{
		{name: "exact ipv4 match", ip: "192.168.1.10", rule: "192.168.1.10", want: true},
		{name: "exact ipv4 mismatch", ip: "192.168.1.11", rule: "192.168.1.10", want: false},
		{name: "ipv4 cidr match", ip: "10.20.30.40", rule: "10.20.0.0/16", want: true},
		{name: "ipv4 cidr mismatch", ip: "10.21.30.40", rule: "10.20.0.0/16", want: false},
		{name: "ipv4 mapped ipv6 match", ip: "::ffff:192.168.1.10", rule: "192.168.1.10", want: true},
		{name: "exact ipv6 match", ip: "2001:db8::1", rule: "2001:db8::1", want: true},
		{name: "ipv6 cidr match", ip: "2001:db8::42", rule: "2001:db8::/32", want: true},
		{name: "empty rule", ip: "192.168.1.10", rule: "   ", want: false},
		{name: "invalid rule", ip: "192.168.1.10", rule: "not-an-ip", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ip := net.ParseIP(tc.ip)
			if got := ipMatchesRule(ip, tc.rule); got != tc.want {
				t.Fatalf("ipMatchesRule(%q, %q) = %v, want %v", tc.ip, tc.rule, got, tc.want)
			}
		})
	}
}

func TestIPMatchesAny(t *testing.T) {
	rules := []string{"192.168.1.10", "10.0.0.0/8", "2001:db8::/32"}
	if !ipMatchesAny("10.1.2.3", rules) {
		t.Fatal("expected 10.1.2.3 to match rules")
	}
	if ipMatchesAny("172.16.0.1", rules) {
		t.Fatal("expected 172.16.0.1 not to match rules")
	}
	if ipMatchesAny("", rules) {
		t.Fatal("expected empty clientIP not to match")
	}
	if ipMatchesAny("invalid-ip", rules) {
		t.Fatal("expected invalid clientIP not to match")
	}
}
