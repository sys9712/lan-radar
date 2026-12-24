package store

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/sys9712/lan-radar/internal/model"
	_ "modernc.org/sqlite"
)

// Store manages persistent SQLite storage for hosts, alerts, and configuration.
type Store struct {
	mu sync.Mutex
	db *sql.DB
}

// DefaultDBPath returns the OS-appropriate user config directory path for lan-radar.db.
func DefaultDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	appDir := filepath.Join(dir, "lan-radar")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "lan-radar.db"), nil
}

// Open opens or initializes the SQLite database at dbPath.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS hosts (
	id TEXT PRIMARY KEY,
	ip TEXT NOT NULL,
	mac TEXT NOT NULL DEFAULT '',
	hostname TEXT NOT NULL DEFAULT '',
	vendor TEXT NOT NULL DEFAULT '',
	device_type TEXT NOT NULL DEFAULT 'unknown',
	custom_device_type TEXT NOT NULL DEFAULT '',
	trusted INTEGER NOT NULL DEFAULT 0,
	discovery_info TEXT NOT NULL DEFAULT '',
	custom_name TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	online INTEGER NOT NULL DEFAULT 0,
	rtt_ms REAL NOT NULL DEFAULT 0,
	min_rtt_ms REAL NOT NULL DEFAULT 0,
	max_rtt_ms REAL NOT NULL DEFAULT 0,
	loss_pct REAL NOT NULL DEFAULT 0,
	latency_json TEXT NOT NULL DEFAULT '[]',
	ports_json TEXT NOT NULL DEFAULT '[]',
	first_seen INTEGER NOT NULL DEFAULT 0,
	last_seen INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS alerts (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL,
	host_id TEXT NOT NULL,
	ip TEXT NOT NULL,
	mac TEXT NOT NULL DEFAULT '',
	hostname TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	message TEXT NOT NULL,
	details TEXT NOT NULL DEFAULT '',
	timestamp INTEGER NOT NULL,
	is_read INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_alerts_ts ON alerts(timestamp DESC);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS vlans (
	id TEXT PRIMARY KEY,
	vlan_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	cidr TEXT NOT NULL,
	gateway TEXT NOT NULL DEFAULT '',
	color TEXT NOT NULL DEFAULT '#3b82f6',
	note TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}

	// Backward-compatible migrations for v1/v2 databases.
	alterStatements := []string{
		`ALTER TABLE hosts ADD COLUMN device_type TEXT NOT NULL DEFAULT 'unknown'`,
		`ALTER TABLE hosts ADD COLUMN custom_device_type TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE hosts ADD COLUMN trusted INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE hosts ADD COLUMN discovery_info TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE hosts ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE hosts ADD COLUMN checks_total INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE hosts ADD COLUMN checks_online INTEGER NOT NULL DEFAULT 0`,
	}
	for _, stmt := range alterStatements {
		_, _ = s.db.Exec(stmt)
	}
	return nil
}

// LoadHosts retrieves all known hosts from SQLite.
func (s *Store) LoadHosts() ([]model.Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.Query(`
		SELECT id, ip, mac, hostname, vendor, device_type, custom_device_type, trusted,
		       pinned, checks_total, checks_online, discovery_info,
		       custom_name, note, online,
		       rtt_ms, min_rtt_ms, max_rtt_ms, loss_pct,
		       latency_json, ports_json, first_seen, last_seen
		FROM hosts
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []model.Host
	for rows.Next() {
		var (
			h           model.Host
			devType     string
			customDev   string
			trustedInt  int
			pinnedInt   int
			onlineInt   int
			latencyJSON string
			portsJSON   string
		)
		if err := rows.Scan(
			&h.ID, &h.IP, &h.MAC, &h.Hostname, &h.Vendor, &devType, &customDev, &trustedInt,
			&pinnedInt, &h.ChecksTotal, &h.ChecksOnline, &h.DiscoveryInfo,
			&h.CustomName, &h.Note, &onlineInt,
			&h.RTTMs, &h.MinRTTMs, &h.MaxRTTMs, &h.LossPct,
			&latencyJSON, &portsJSON, &h.FirstSeen, &h.LastSeen,
		); err != nil {
			return nil, err
		}
		h.DeviceType = model.DeviceType(devType)
		h.CustomDeviceType = model.DeviceType(customDev)
		h.Trusted = trustedInt == 1
		h.Pinned = pinnedInt == 1
		h.Online = onlineInt == 1
		_ = json.Unmarshal([]byte(latencyJSON), &h.LatencyHistory)
		_ = json.Unmarshal([]byte(portsJSON), &h.Ports)
		if h.LatencyHistory == nil {
			h.LatencyHistory = []model.LatencySample{}
		}
		if h.Ports == nil {
			h.Ports = []model.PortInfo{}
		}
		hosts = append(hosts, h)
	}
	return hosts, rows.Err()
}

// SaveHosts upserts all hosts in a single transaction.
func (s *Store) SaveHosts(hosts []model.Host) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT INTO hosts (
			id, ip, mac, hostname, vendor, device_type, custom_device_type, trusted,
			pinned, checks_total, checks_online, discovery_info,
			custom_name, note, online,
			rtt_ms, min_rtt_ms, max_rtt_ms, loss_pct,
			latency_json, ports_json, first_seen, last_seen
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			ip = excluded.ip,
			mac = excluded.mac,
			hostname = excluded.hostname,
			vendor = excluded.vendor,
			device_type = excluded.device_type,
			custom_device_type = excluded.custom_device_type,
			trusted = excluded.trusted,
			pinned = excluded.pinned,
			checks_total = excluded.checks_total,
			checks_online = excluded.checks_online,
			discovery_info = excluded.discovery_info,
			custom_name = excluded.custom_name,
			note = excluded.note,
			online = excluded.online,
			rtt_ms = excluded.rtt_ms,
			min_rtt_ms = excluded.min_rtt_ms,
			max_rtt_ms = excluded.max_rtt_ms,
			loss_pct = excluded.loss_pct,
			latency_json = excluded.latency_json,
			ports_json = excluded.ports_json,
			first_seen = excluded.first_seen,
			last_seen = excluded.last_seen
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, h := range hosts {
		latBytes, _ := json.Marshal(h.LatencyHistory)
		portBytes, _ := json.Marshal(h.Ports)
		onlineInt := 0
		if h.Online {
			onlineInt = 1
		}
		trustedInt := 0
		if h.Trusted {
			trustedInt = 1
		}
		pinnedInt := 0
		if h.Pinned {
			pinnedInt = 1
		}
		devType := string(h.DeviceType)
		if devType == "" {
			devType = string(model.DeviceUnknown)
		}
		if _, err := stmt.Exec(
			h.ID, h.IP, h.MAC, h.Hostname, h.Vendor, devType, string(h.CustomDeviceType), trustedInt,
			pinnedInt, h.ChecksTotal, h.ChecksOnline, h.DiscoveryInfo,
			h.CustomName, h.Note, onlineInt,
			h.RTTMs, h.MinRTTMs, h.MaxRTTMs, h.LossPct,
			string(latBytes), string(portBytes), h.FirstSeen, h.LastSeen,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpdateHostMeta updates user-editable metadata (alias, note, custom device type, trusted, pinned).
func (s *Store) UpdateHostMeta(hostID, customName, note, customDeviceType string, trusted, pinned bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	trustedInt := 0
	if trusted {
		trustedInt = 1
	}
	pinnedInt := 0
	if pinned {
		pinnedInt = 1
	}
	_, err := s.db.Exec(
		`UPDATE hosts SET custom_name = ?, note = ?, custom_device_type = ?, trusted = ?, pinned = ? WHERE id = ?`,
		strings.TrimSpace(customName),
		strings.TrimSpace(note),
		strings.TrimSpace(customDeviceType),
		trustedInt,
		pinnedInt,
		hostID,
	)
	return err
}

// TrustAllHosts marks every currently tracked host as trusted.
func (s *Store) TrustAllHosts() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE hosts SET trusted = 1`)
	return err
}

// ClearOfflineHosts removes all offline hosts that are not pinned.
func (s *Store) ClearOfflineHosts() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`DELETE FROM hosts WHERE online = 0 AND pinned = 0`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// DeleteHost removes a host record from SQLite.
func (s *Store) DeleteHost(hostID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM hosts WHERE id = ?`, hostID)
	return err
}

// SaveAlerts inserts newly generated alert events.
func (s *Store) SaveAlerts(alerts []model.AlertEvent) error {
	if len(alerts) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO alerts (id, type, host_id, ip, mac, hostname, title, message, details, timestamp, is_read)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, a := range alerts {
		readInt := 0
		if a.Read {
			readInt = 1
		}
		if _, err := stmt.Exec(
			a.ID, string(a.Type), a.HostID, a.IP, a.MAC, a.Hostname,
			a.Title, a.Message, a.Details, a.Timestamp, readInt,
		); err != nil {
			return err
		}
	}
	_, _ = tx.Exec(`DELETE FROM alerts WHERE id NOT IN (SELECT id FROM alerts ORDER BY timestamp DESC LIMIT 500)`)
	return tx.Commit()
}

// ListAlerts returns alerts ordered newest-first.
func (s *Store) ListAlerts(limit int) ([]model.AlertEvent, error) {
	if limit <= 0 {
		limit = 200
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.Query(`
		SELECT id, type, host_id, ip, mac, hostname, title, message, details, timestamp, is_read
		FROM alerts ORDER BY timestamp DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts := make([]model.AlertEvent, 0)
	for rows.Next() {
		var (
			a       model.AlertEvent
			typeStr string
			readInt int
		)
		if err := rows.Scan(
			&a.ID, &typeStr, &a.HostID, &a.IP, &a.MAC, &a.Hostname,
			&a.Title, &a.Message, &a.Details, &a.Timestamp, &readInt,
		); err != nil {
			return nil, err
		}
		a.Type = model.AlertType(typeStr)
		a.Read = readInt == 1
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

// CountUnreadAlerts returns the total count of unread alerts in SQLite.
func (s *Store) CountUnreadAlerts() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM alerts WHERE is_read = 0`).Scan(&count)
	return count, err
}

// MarkAlertRead marks a single alert as read.
func (s *Store) MarkAlertRead(alertID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE alerts SET is_read = 1 WHERE id = ?`, alertID)
	return err
}

// MarkAllAlertsRead marks all alerts as read.
func (s *Store) MarkAllAlertsRead() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE alerts SET is_read = 1`)
	return err
}

// ClearAlerts removes all stored alert events.
func (s *Store) ClearAlerts() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM alerts`)
	return err
}

// LoadConfig loads persisted ScanConfig or returns defaults.
func (s *Store) LoadConfig() (model.ScanConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := model.DefaultScanConfig()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'scan_config'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return model.DefaultScanConfig(), nil
	}
	return cfg, nil
}

// SaveConfig persists ScanConfig.
func (s *Store) SaveConfig(cfg model.ScanConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings (key, value) VALUES ('scan_config', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, string(raw))
	return err
}

// LoadWindowState loads persisted window geometry from settings.
// Returns (zero, false, nil) if unset or corrupt.
func (s *Store) LoadWindowState() (model.WindowState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'window_state'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return model.WindowState{}, false, nil
	}
	if err != nil {
		return model.WindowState{}, false, err
	}
	var ws model.WindowState
	if err := json.Unmarshal([]byte(raw), &ws); err != nil {
		return model.WindowState{}, false, nil
	}
	return ws, true, nil
}

// SaveWindowState persists window geometry separately from scan_config.
func (s *Store) SaveWindowState(ws model.WindowState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := json.Marshal(ws)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings (key, value) VALUES ('window_state', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, string(raw))
	return err
}

// LoadMiniWindowState loads persisted floating mini-monitor state from settings.
func (s *Store) LoadMiniWindowState() (model.MiniWindowState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'mini_window_state'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return model.MiniWindowState{}, false, nil
	}
	if err != nil {
		return model.MiniWindowState{}, false, err
	}
	var ms model.MiniWindowState
	if err := json.Unmarshal([]byte(raw), &ms); err != nil {
		return model.MiniWindowState{}, false, nil
	}
	return ms, true, nil
}

// SaveMiniWindowState persists floating mini-monitor position and always-on-top flag.
func (s *Store) SaveMiniWindowState(ms model.MiniWindowState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := json.Marshal(ms)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings (key, value) VALUES ('mini_window_state', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, string(raw))
	return err
}

// ExportCSV formats hosts into a UTF-8 CSV report.
func ExportCSV(hosts []model.Host) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{"Status", "Trusted", "DeviceType", "IP", "Hostname", "CustomName", "MAC", "Vendor", "RTT(ms)", "Loss(%)", "OpenPorts", "DiscoveryInfo", "Note"}
	if err := w.Write(header); err != nil {
		return "", err
	}
	for _, h := range hosts {
		status := "Offline"
		if h.Online {
			status = "Online"
		}
		trusted := "Unknown"
		if h.Trusted {
			trusted = "Trusted"
		}
		portParts := make([]string, 0, len(h.Ports))
		for _, p := range h.Ports {
			portParts = append(portParts, fmt.Sprintf("%d/%s", p.Port, p.Service))
		}
		row := []string{
			status,
			trusted,
			string(h.EffectiveDeviceType()),
			h.IP,
			h.Hostname,
			h.CustomName,
			h.MAC,
			h.Vendor,
			strconv.FormatFloat(h.RTTMs, 'f', 2, 64),
			strconv.FormatFloat(h.LossPct, 'f', 1, 64),
			strings.Join(portParts, "; "),
			h.DiscoveryInfo,
			h.Note,
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}

// ExportJSON formats hosts into pretty-printed JSON.
func ExportJSON(hosts []model.Host) (string, error) {
	b, err := json.MarshalIndent(hosts, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// LoadVLANs returns all saved VLAN profiles ordered by VLAN ID.
func (s *Store) LoadVLANs() ([]model.VLANProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rows, err := s.db.Query(`SELECT id, vlan_id, name, cidr, gateway, color, note FROM vlans ORDER BY vlan_id ASC, name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.VLANProfile, 0)
	for rows.Next() {
		var v model.VLANProfile
		if err := rows.Scan(&v.ID, &v.VLANID, &v.Name, &v.CIDR, &v.Gateway, &v.Color, &v.Note); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

// SaveVLAN upserts a VLAN profile.
func (s *Store) SaveVLAN(v model.VLANProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`
		INSERT INTO vlans (id, vlan_id, name, cidr, gateway, color, note)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			vlan_id = excluded.vlan_id,
			name = excluded.name,
			cidr = excluded.cidr,
			gateway = excluded.gateway,
			color = excluded.color,
			note = excluded.note
	`, v.ID, v.VLANID, v.Name, v.CIDR, v.Gateway, v.Color, v.Note)
	return err
}

// DeleteVLAN removes a VLAN profile by ID.
func (s *Store) DeleteVLAN(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM vlans WHERE id = ?`, id)
	return err
}
