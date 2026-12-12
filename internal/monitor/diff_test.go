package monitor

import (
	"testing"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
)

func TestComputeDiffAllAlertTypes(t *testing.T) {
	cfg := model.DefaultScanConfig()
	now := time.Unix(1700000000, 0)

	prev := map[string]model.Host{
		"00:11:32:AA:BB:CC": {
			ID:         "00:11:32:AA:BB:CC",
			IP:         "192.168.1.10",
			MAC:        "00:11:32:AA:BB:CC",
			CustomName: "Office NAS",
			Note:       "Rack 1",
			Online:     true,
			Ports: []model.PortInfo{
				{Port: 22, Service: "SSH"},
				{Port: 80, Service: "HTTP"},
			},
		},
		"AA:BB:CC:11:22:33": {
			ID:     "AA:BB:CC:11:22:33",
			IP:     "192.168.1.20",
			MAC:    "AA:BB:CC:11:22:33",
			Online: true,
		},
	}

	// Scan result:
	// 1. NAS changed DHCP IP to .11, closed port 80, opened port 443.
	// 2. AA:BB:CC:11:22:33 is missing -> goes offline.
	// 3. New device DD:EE:FF:44:55:66 joined at .99.
	scanned := []model.Host{
		{
			ID:     "00:11:32:AA:BB:CC",
			IP:     "192.168.1.11",
			MAC:    "00:11:32:AA:BB:CC",
			Online: true,
			RTTMs:  1.5,
			Ports: []model.PortInfo{
				{Port: 22, Service: "SSH"},
				{Port: 443, Service: "HTTPS"},
			},
		},
		{
			ID:     "DD:EE:FF:44:55:66",
			IP:     "192.168.1.99",
			MAC:    "DD:EE:FF:44:55:66",
			Online: true,
			RTTMs:  3.2,
		},
	}

	merged, alerts := ComputeDiff(prev, scanned, cfg, now)
	if len(merged) != 3 {
		t.Fatalf("expected 3 merged hosts, got %d", len(merged))
	}

	// Verify metadata preservation on MAC-keyed IP change.
	var nas model.Host
	for _, h := range merged {
		if h.ID == "00:11:32:AA:BB:CC" {
			nas = h
		}
	}
	if nas.CustomName != "Office NAS" || nas.Note != "Rack 1" || nas.IP != "192.168.1.11" {
		t.Fatalf("expected NAS custom metadata preserved with new IP, got %+v", nas)
	}

	seenTypes := make(map[model.AlertType]bool)
	for _, a := range alerts {
		seenTypes[a.Type] = true
	}
	for _, expected := range []model.AlertType{
		model.AlertNewDevice,
		model.AlertIPChanged,
		model.AlertHostOffline,
		model.AlertPortOpened,
		model.AlertPortClosed,
	} {
		if !seenTypes[expected] {
			t.Fatalf("missing expected alert type %s in %+v", expected, alerts)
		}
	}
}

func TestComputeDiffSameMACMultipleIPs(t *testing.T) {
	cfg := model.DefaultScanConfig()
	now := time.Unix(1700000000, 0)
	mac := "B8:27:EB:F2:46:00"

	// Previously tracked as a single MAC record at .26 with custom metadata.
	prev := map[string]model.Host{
		mac: {
			ID:         mac,
			IP:         "192.168.0.26",
			MAC:        mac,
			CustomName: "RPI",
			Note:       "Main Pi",
			Pinned:     true,
			Online:     true,
		},
	}

	// Scan detects both .26 and .206 online simultaneously with the same MAC.
	scanned := []model.Host{
		{
			ID:     mac,
			IP:     "192.168.0.26",
			MAC:    mac,
			Online: true,
			RTTMs:  1.2,
		},
		{
			ID:     mac,
			IP:     "192.168.0.206",
			MAC:    mac,
			Online: true,
			RTTMs:  1.4,
		},
	}

	merged, alerts := ComputeDiff(prev, scanned, cfg, now)
	if len(merged) != 2 {
		t.Fatalf("expected 2 split hosts, got %d: %+v", len(merged), merged)
	}

	byID := make(map[string]model.Host, len(merged))
	for _, h := range merged {
		byID[h.ID] = h
	}

	h26, ok26 := byID[mac+"|192.168.0.26"]
	h206, ok206 := byID[mac+"|192.168.0.206"]
	if !ok26 || !ok206 {
		t.Fatalf("expected split IDs %s|192.168.0.26 and %s|192.168.0.206, got %+v", mac, mac, byID)
	}
	if h26.CustomName != "RPI" || h26.Note != "Main Pi" || !h26.Pinned {
		t.Fatalf("expected metadata migrated to .26, got %+v", h26)
	}
	if !h26.Online || !h206.Online {
		t.Fatalf("expected both split hosts online, got .26=%v .206=%v", h26.Online, h206.Online)
	}

	for _, a := range alerts {
		if a.Type == model.AlertIPChanged {
			t.Fatalf("unexpected AlertIPChanged when same MAC has two simultaneous IPs: %+v", a)
		}
	}

	// Next scan: .206 goes offline, only .26 responds. Should stay split without creating duplicates.
	nextScanned := []model.Host{
		{
			ID:     mac,
			IP:     "192.168.0.26",
			MAC:    mac,
			Online: true,
			RTTMs:  1.1,
		},
	}
	merged2, alerts2 := ComputeDiff(byID, nextScanned, cfg, now.Add(time.Minute))
	if len(merged2) != 2 {
		t.Fatalf("expected 2 split hosts to remain, got %d: %+v", len(merged2), merged2)
	}
	byID2 := make(map[string]model.Host, len(merged2))
	for _, h := range merged2 {
		byID2[h.ID] = h
	}
	if !byID2[mac+"|192.168.0.26"].Online {
		t.Fatalf("expected .26 to remain online")
	}
	if byID2[mac+"|192.168.0.206"].Online {
		t.Fatalf("expected .206 to be marked offline")
	}
	for _, a := range alerts2 {
		if a.Type == model.AlertIPChanged {
			t.Fatalf("unexpected AlertIPChanged on follow-up scan: %+v", a)
		}
	}
}

