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
