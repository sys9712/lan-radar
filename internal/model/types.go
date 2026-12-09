package model

import "time"

// NetworkInterface represents a local IPv4 network interface and its subnet.
type NetworkInterface struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	CIDR      string `json:"cidr"`
	Subnet    string `json:"subnet"`
	MAC       string `json:"mac"`
	IsDefault bool   `json:"isDefault"`
}

// PortInfo describes an open TCP port and its detected service/banner.
type PortInfo struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Service  string `json:"service"`
	Banner   string `json:"banner"`
	Risk     string `json:"risk"` // "normal" | "sensitive"
	LastSeen int64  `json:"lastSeen"`
}

// LatencySample records a point-in-time RTT and packet loss measurement.
type LatencySample struct {
	Timestamp int64   `json:"timestamp"`
	RTTMs     float64 `json:"rttMs"`
	LossPct   float64 `json:"lossPct"`
}

// Host represents a tracked LAN device keyed primarily by MAC address (fallback to IP).
type Host struct {
	ID             string          `json:"id"`
	IP             string          `json:"ip"`
	MAC            string          `json:"mac"`
	Hostname       string          `json:"hostname"`
	Vendor         string          `json:"vendor"`
	CustomName     string          `json:"customName"`
	Note           string          `json:"note"`
	Online         bool            `json:"online"`
	RTTMs          float64         `json:"rttMs"`
	MinRTTMs       float64         `json:"minRttMs"`
	MaxRTTMs       float64         `json:"maxRttMs"`
	LossPct        float64         `json:"lossPct"`
	LatencyHistory []LatencySample `json:"latencyHistory"`
	Ports          []PortInfo      `json:"ports"`
	FirstSeen      int64           `json:"firstSeen"`
	LastSeen       int64           `json:"lastSeen"`
}

// AlertType enumerates network change events.
type AlertType string

const (
	AlertNewDevice   AlertType = "NEW_DEVICE"
	AlertIPChanged   AlertType = "IP_CHANGED"
	AlertHostOffline AlertType = "HOST_OFFLINE"
	AlertHostOnline  AlertType = "HOST_ONLINE"
	AlertPortOpened  AlertType = "PORT_OPENED"
	AlertPortClosed  AlertType = "PORT_CLOSED"
)

// AlertEvent represents a persisted network state change notification.
type AlertEvent struct {
	ID        string    `json:"id"`
	Type      AlertType `json:"type"`
	HostID    string    `json:"hostId"`
	IP        string    `json:"ip"`
	MAC       string    `json:"mac"`
	Hostname  string    `json:"hostname"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Details   string    `json:"details"`
	Timestamp int64     `json:"timestamp"`
	Read      bool      `json:"read"`
}

// ScanConfig holds user-configurable scan and alerting settings.
type ScanConfig struct {
	CIDR             string `json:"cidr"`
	PortPreset       string `json:"portPreset"` // "top25" | "top100" | "custom"
	CustomPorts      string `json:"customPorts"`
	Concurrency      int    `json:"concurrency"`
	TimeoutMs        int    `json:"timeoutMs"`
	AutoIntervalMin  int    `json:"autoIntervalMin"` // 0 = disabled
	EnableOSNotify   bool   `json:"enableOsNotify"`
	NotifyNewDevice  bool   `json:"notifyNewDevice"`
	NotifyOffline    bool   `json:"notifyOffline"`
	NotifyPortChange bool   `json:"notifyPortChange"`
	NotifyIPChange   bool   `json:"notifyIpChange"`
}

// DefaultScanConfig returns sensible defaults for a /24 LAN.
func DefaultScanConfig() ScanConfig {
	return ScanConfig{
		CIDR:             "",
		PortPreset:       "top25",
		CustomPorts:      "22,80,443,445,3389,8080",
		Concurrency:      64,
		TimeoutMs:        800,
		AutoIntervalMin:  0,
		EnableOSNotify:   true,
		NotifyNewDevice:  true,
		NotifyOffline:    true,
		NotifyPortChange: true,
		NotifyIPChange:   true,
	}
}

// ScanProgress is emitted in real time to the frontend during a scan.
type ScanProgress struct {
	Scanning    bool    `json:"scanning"`
	Phase       string  `json:"phase"` // "idle" | "discovering" | "ports" | "finalizing"
	Current     int     `json:"current"`
	Total       int     `json:"total"`
	Percent     float64 `json:"percent"`
	Message     string  `json:"message"`
	OnlineFound int     `json:"onlineFound"`
}

// DashboardSummary aggregates high-level LAN telemetry for KPI cards.
type DashboardSummary struct {
	OnlineHosts    int     `json:"onlineHosts"`
	TotalHosts     int     `json:"totalHosts"`
	AvgRTTMs       float64 `json:"avgRttMs"`
	TotalOpenPorts int     `json:"totalOpenPorts"`
	UnreadAlerts   int     `json:"unreadAlerts"`
	LastScanAt     int64   `json:"lastScanAt"`
	NextScanAt     int64   `json:"nextScanAt"`
}

// DisplayName returns the best human-readable label for a host.
func (h Host) DisplayName() string {
	if h.CustomName != "" {
		return h.CustomName
	}
	if h.Hostname != "" {
		return h.Hostname
	}
	return h.IP
}

// NowUnixMs returns current UTC time in Unix milliseconds.
func NowUnixMs() int64 {
	return time.Now().UnixMilli()
}
