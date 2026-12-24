package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sys9712/lan-radar/internal/model"
)

func TestStorePersistenceAndExport(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	defer st.Close()

	hosts := []model.Host{
		{
			ID:            "00:11:32:AA:BB:CC",
			IP:            "192.168.1.10",
			MAC:           "00:11:32:AA:BB:CC",
			Hostname:      "nas.local",
			Vendor:        "Synology",
			DeviceType:    model.DeviceNAS,
			DiscoveryInfo: "UPnP: Synology DiskStation",
			Online:        true,
			RTTMs:         1.25,
			Ports:         []model.PortInfo{{Port: 443, Protocol: "tcp", Service: "HTTPS"}},
		},
	}
	if err := st.SaveHosts(hosts); err != nil {
		t.Fatalf("SaveHosts failed: %v", err)
	}
	if err := st.UpdateHostMeta("00:11:32:AA:BB:CC", "Main NAS", "Backup Server", "nas", true, true); err != nil {
		t.Fatalf("UpdateHostMeta failed: %v", err)
	}

	loaded, err := st.LoadHosts()
	if err != nil || len(loaded) != 1 {
		t.Fatalf("LoadHosts failed: %v %+v", err, loaded)
	}
	if loaded[0].CustomName != "Main NAS" || loaded[0].Note != "Backup Server" || !loaded[0].Trusted || !loaded[0].Pinned || loaded[0].CustomDeviceType != model.DeviceNAS {
		t.Fatalf("metadata not persisted: %+v", loaded[0])
	}

	csvOut, err := ExportCSV(loaded)
	if err != nil || !strings.Contains(csvOut, "Main NAS") || !strings.Contains(csvOut, "Trusted") || !strings.Contains(csvOut, "nas") {
		t.Fatalf("ExportCSV unexpected: %v %s", err, csvOut)
	}

	alerts := []model.AlertEvent{
		{ID: "a1", Type: model.AlertNewDevice, HostID: "h1", IP: "192.168.1.10", Title: "t1", Message: "m1", Timestamp: 1000},
		{ID: "a2", Type: model.AlertHostOffline, HostID: "h1", IP: "192.168.1.10", Title: "t2", Message: "m2", Timestamp: 2000},
	}
	if err := st.SaveAlerts(alerts); err != nil {
		t.Fatalf("SaveAlerts failed: %v", err)
	}
	if n, err := st.CountUnreadAlerts(); err != nil || n != 2 {
		t.Fatalf("expected 2 unread alerts, got %d (%v)", n, err)
	}
	if err := st.MarkAlertRead("a1"); err != nil {
		t.Fatalf("MarkAlertRead failed: %v", err)
	}
	if n, err := st.CountUnreadAlerts(); err != nil || n != 1 {
		t.Fatalf("expected 1 unread alert, got %d (%v)", n, err)
	}
}

func TestWindowStateAndConfigDefaults(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	defer st.Close()

	if _, found, err := st.LoadWindowState(); err != nil || found {
		t.Fatalf("expected no initial window state, got found=%v err=%v", found, err)
	}
	want := model.WindowState{Width: 1400, Height: 900, X: 120, Y: 80, HasPos: true, Maximised: false}
	if err := st.SaveWindowState(want); err != nil {
		t.Fatalf("SaveWindowState failed: %v", err)
	}
	got, found, err := st.LoadWindowState()
	if err != nil || !found || got != want {
		t.Fatalf("LoadWindowState mismatch: got=%+v found=%v err=%v want=%+v", got, found, err, want)
	}

	// Simulate legacy saved config without scanOnStartup field.
	if _, err := st.db.Exec(`INSERT INTO settings (key, value) VALUES ('scan_config', '{"cidr":"10.0.0.0/24","concurrency":32}')`); err != nil {
		t.Fatalf("insert legacy config failed: %v", err)
	}
	cfg, err := st.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if !cfg.ScanOnStartup {
		t.Fatalf("expected legacy config to default ScanOnStartup=true, got false")
	}
	if cfg.CIDR != "10.0.0.0/24" || cfg.Concurrency != 32 {
		t.Fatalf("legacy config fields lost: %+v", cfg)
	}

	cfg.ScanOnStartup = false
	if err := st.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	cfg2, err := st.LoadConfig()
	if err != nil || cfg2.ScanOnStartup {
		t.Fatalf("expected ScanOnStartup=false to persist, got %+v err=%v", cfg2, err)
	}
	if !cfg.CloseToBackground {
		t.Fatalf("expected legacy config to default CloseToBackground=true")
	}

	if _, found, err := st.LoadMiniWindowState(); err != nil || found {
		t.Fatalf("expected no initial mini window state, got found=%v err=%v", found, err)
	}
	wantMini := model.MiniWindowState{X: 1500, Y: 40, HasPos: true, AlwaysOnTop: true}
	if err := st.SaveMiniWindowState(wantMini); err != nil {
		t.Fatalf("SaveMiniWindowState failed: %v", err)
	}
	gotMini, found, err := st.LoadMiniWindowState()
	if err != nil || !found || gotMini != wantMini {
		t.Fatalf("LoadMiniWindowState mismatch: got=%+v found=%v err=%v want=%+v", gotMini, found, err, wantMini)
	}
}
