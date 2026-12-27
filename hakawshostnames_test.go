package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHostnameForIP(t *testing.T) {
	tests := []struct {
		ip     string
		region string
		want   string
	}{
		{"35.180.0.1", "eu-west-3", "ec2-35-180-0-1.eu-west-3.compute.amazonaws.com"},
		{"54.1.2.3", "us-west-2", "ec2-54-1-2-3.us-west-2.compute.amazonaws.com"},
		{"3.80.0.1", "us-east-1", "ec2-3-80-0-1.compute-1.amazonaws.com"},
		{"104.255.56.0", "us-east-1", "ec2-104-255-56-0.compute-1.amazonaws.com"},
	}
	for _, tt := range tests {
		got := hostnameForIP(tt.ip, tt.region)
		if got != tt.want {
			t.Errorf("hostnameForIP(%q, %q) = %q, want %q", tt.ip, tt.region, got, tt.want)
		}
	}
}

func TestParseRegionsAndFilter(t *testing.T) {
	if got := parseRegions(""); len(got) != 0 {
		t.Fatalf("empty filter should mean all regions, got %#v", got)
	}
	if !regionAllowed("eu-west-1", parseRegions("")) {
		t.Fatal("empty filter should allow every region")
	}

	filter := parseRegions(" us-east-1, eu-west-1, ")
	if !regionAllowed("us-east-1", filter) || !regionAllowed("eu-west-1", filter) {
		t.Fatalf("expected listed regions to be allowed, got %#v", filter)
	}
	if regionAllowed("us-west-2", filter) {
		t.Fatal("unlisted region should be excluded")
	}
}

func TestWriteHostnamesRegionFilterAndFlush(t *testing.T) {
	prefixes := []interface{}{
		map[string]interface{}{"ip_prefix": "192.0.2.0/24", "region": "eu-west-3"},
		map[string]interface{}{"ip_prefix": "198.51.100.0/24", "region": "us-east-1"},
		map[string]interface{}{"ip_prefix": "203.0.113.0/24", "region": "us-west-2"},
	}

	var buf bytes.Buffer
	if err := writeHostnames(&buf, prefixes, parseRegions("us-east-1,eu-west-3")); err != nil {
		t.Fatalf("writeHostnames: %v", err)
	}

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	// /24 minus network and broadcast = 254 hosts per prefix, two prefixes kept
	if len(lines) != 508 {
		t.Fatalf("got %d lines, want 508 (flush should emit the full buffered output)", len(lines))
	}
	if buf.Len() <= 4096 {
		t.Fatalf("fixture produced %d bytes; need more than the 4096-byte bufio default to prove Flush", buf.Len())
	}

	if lines[0] != "ec2-192-0-2-1.eu-west-3.compute.amazonaws.com" {
		t.Errorf("first eu-west-3 hostname = %q", lines[0])
	}
	if lines[253] != "ec2-192-0-2-254.eu-west-3.compute.amazonaws.com" {
		t.Errorf("last eu-west-3 hostname = %q", lines[253])
	}
	if lines[254] != "ec2-198-51-100-1.compute-1.amazonaws.com" {
		t.Errorf("first us-east-1 hostname = %q", lines[254])
	}
	if lines[507] != "ec2-198-51-100-254.compute-1.amazonaws.com" {
		t.Errorf("last us-east-1 hostname = %q", lines[507])
	}

	for _, line := range lines {
		if strings.Contains(line, "us-west-2") {
			t.Fatalf("filtered output still contained us-west-2 hostname %q", line)
		}
		if strings.Contains(line, "us-east-1.compute.amazonaws.com") {
			t.Fatalf("us-east-1 hostname used the wrong format: %q", line)
		}
	}
}

func TestWriteHostnamesDefaultIncludesAllRegions(t *testing.T) {
	prefixes := []interface{}{
		map[string]interface{}{"ip_prefix": "192.0.2.8/32", "region": "eu-west-3"},
		map[string]interface{}{"ip_prefix": "198.51.100.8/32", "region": "us-east-1"},
	}

	var buf bytes.Buffer
	if err := writeHostnames(&buf, prefixes, parseRegions("")); err != nil {
		t.Fatalf("writeHostnames: %v", err)
	}

	want := "ec2-192-0-2-8.eu-west-3.compute.amazonaws.com\nec2-198-51-100-8.compute-1.amazonaws.com\n"
	if buf.String() != want {
		t.Fatalf("default output = %q, want %q", buf.String(), want)
	}
}
