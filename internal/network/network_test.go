package network

import "testing"

func TestParseTargetIPs(t *testing.T) {
	ips, err := ParseTargetIPs("192.168.1.0/29")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 6 || ips[0] != "192.168.1.1" || ips[5] != "192.168.1.6" {
		t.Fatalf("unexpected /29 expansion: %v", ips)
	}

	rangeIPs, err := ParseTargetIPs("10.0.0.10-12")
	if err != nil {
		t.Fatalf("unexpected range error: %v", err)
	}
	if len(rangeIPs) != 3 || rangeIPs[0] != "10.0.0.10" || rangeIPs[2] != "10.0.0.12" {
		t.Fatalf("unexpected range expansion: %v", rangeIPs)
	}

	single, err := ParseTargetIPs("10.0.0.5")
	if err != nil || len(single) != 1 || single[0] != "10.0.0.5" {
		t.Fatalf("unexpected single IP result: %v %v", single, err)
	}

	if _, err := ParseTargetIPs("10.0.0.0/16"); err == nil {
		t.Fatalf("expected /16 to exceed MaxScanHosts guard")
	}

	// Regression: uint32 overflow at 255.255.255.255 must not loop infinitely.
	maxCIDR, err := ParseTargetIPs("255.255.255.254/31")
	if err != nil || len(maxCIDR) != 2 || maxCIDR[1] != "255.255.255.255" {
		t.Fatalf("unexpected max /31 result: %v %v", maxCIDR, err)
	}
	maxRange, err := ParseTargetIPs("255.255.255.254-255.255.255.255")
	if err != nil || len(maxRange) != 2 || maxRange[1] != "255.255.255.255" {
		t.Fatalf("unexpected max range result: %v %v", maxRange, err)
	}
}

func TestParseARPOutput(t *testing.T) {
	sample := `
Interface: 192.168.1.10 --- 0x5
  Internet Address      Physical Address      Type
  192.168.1.1           00-11-32-aa-bb-cc     dynamic
? (192.168.1.25) at b8:27:eb:1:2:3 on en0 ifscope [ethernet]
`
	m := ParseARPOutput(sample)
	if m["192.168.1.1"] != "00:11:32:AA:BB:CC" {
		t.Fatalf("expected Synology MAC, got %q", m["192.168.1.1"])
	}
	if m["192.168.1.25"] != "B8:27:EB:01:02:03" {
		t.Fatalf("expected padded macOS MAC, got %q", m["192.168.1.25"])
	}
}
