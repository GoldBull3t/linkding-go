package scraper

import (
	"net"
	"testing"
)

func TestIsBlockedIP(t *testing.T) {
	cases := []struct {
		ip      string
		blocked bool
	}{
		{"127.0.0.1", true},
		{"10.0.0.1", true},
		{"172.16.0.1", true},
		{"192.168.1.1", true},
		{"169.254.169.254", true},
		{"::1", true},
		{"8.8.8.8", false},
		{"1.1.1.1", false},
	}

	for _, tc := range cases {
		ip := net.ParseIP(tc.ip)
		if got := isBlockedIP(ip); got != tc.blocked {
			t.Errorf("isBlockedIP(%s) = %v, want %v", tc.ip, got, tc.blocked)
		}
	}
}

func TestScrapeMetadataBlocksLoopback(t *testing.T) {
	meta := ScrapeMetadata("http://127.0.0.1:9090/health")
	if meta.Title != "" || meta.Description != "" {
		t.Fatalf("expected empty metadata for blocked loopback URL, got %+v", meta)
	}
}
