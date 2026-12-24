package model

import "time"

// DeviceType categorizes a discovered LAN host.
type DeviceType string

const (
	DeviceRouter  DeviceType = "router"
	DeviceNAS     DeviceType = "nas"
	DeviceServer  DeviceType = "server"
	DeviceWindows DeviceType = "windows"
	DeviceMac     DeviceType = "mac"
	DeviceMobile  DeviceType = "mobile"
	DevicePrinter DeviceType = "printer"
	DeviceCamera  DeviceType = "camera"
	DeviceIoT     DeviceType = "iot"
	DeviceUnknown DeviceType = "unknown"
)

// NetworkInterface represents a local IPv4 network interface and its subnet.
type NetworkInterface struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	CIDR      string `json:"cidr"`
	Subnet    string `json:"subnet"`
	MAC       string `json:"mac"`
	IsDefault bool   `json:"isDefault"`
}

// PortInfo describes an open TCP port and its detected service/banner/HTTP/TLS metadata.
type PortInfo struct {
	Port         int    `json:"port"`
	Protocol     string `json:"protocol"`
	Service      string `json:"service"`
	Banner       string `json:"banner"`
	HTTPTitle    string `json:"httpTitle,omitempty"`
	TLSCN        string `json:"tlsCn,omitempty"`
	TLSExpiresAt int64  `json:"tlsExpiresAt,omitempty"`
	TLSExpiring  bool   `json:"tlsExpiring,omitempty"`
	Risk         string `json:"risk"` // "normal" | "sensitive"
	LastSeen     int64  `json:"lastSeen"`
}

// LatencySample records a point-in-time RTT and packet loss measurement.
type LatencySample struct {
	Timestamp int64   `json:"timestamp"`
	RTTMs     float64 `json:"rttMs"`
	LossPct   float64 `json:"lossPct"`
}

// LivePingSample is streamed once per second during single-host live ping diagnostics.
type LivePingSample struct {
	HostID    string  `json:"hostId"`
	IP        string  `json:"ip"`
	Seq       int     `json:"seq"`
	Alive     bool    `json:"alive"`
	RTTMs     float64 `json:"rttMs"`
	Timestamp int64   `json:"timestamp"`
}

// TracerouteHop represents one hop along the network path to a host.
type TracerouteHop struct {
	Hop     int     `json:"hop"`
	IP      string  `json:"ip"`
	RTTMs   float64 `json:"rttMs"`
	Timeout bool    `json:"timeout"`
}

// VLANProfile represents a user-managed VLAN / subnet definition.
type VLANProfile struct {
	ID      string `json:"id"`
	VLANID  int    `json:"vlanId"`
	Name    string `json:"name"`
	CIDR    string `json:"cidr"`
	Gateway string `json:"gateway"`
	Color   string `json:"color"`
	Note    string `json:"note"`
}

// Host represents a tracked LAN device keyed primarily by MAC address (fallback to IP).
type Host struct {
	ID               string          `json:"id"`
	IP               string          `json:"ip"`
	MAC              string          `json:"mac"`
	Hostname         string          `json:"hostname"`
	Vendor           string          `json:"vendor"`
	DeviceType       DeviceType      `json:"deviceType"`
	CustomDeviceType DeviceType      `json:"customDeviceType"`
	Trusted          bool            `json:"trusted"`
	Pinned           bool            `json:"pinned"`
	ChecksTotal      int             `json:"checksTotal"`
	ChecksOnline     int             `json:"checksOnline"`
	DiscoveryInfo    string          `json:"discoveryInfo"`
	CustomName       string          `json:"customName"`
	Note             string          `json:"note"`
	Online           bool            `json:"online"`
	RTTMs            float64         `json:"rttMs"`
	MinRTTMs         float64         `json:"minRttMs"`
	MaxRTTMs         float64         `json:"maxRttMs"`
	LossPct          float64         `json:"lossPct"`
	LatencyHistory   []LatencySample `json:"latencyHistory"`
	Ports            []PortInfo      `json:"ports"`
	FirstSeen        int64           `json:"firstSeen"`
	LastSeen         int64           `json:"lastSeen"`
}

// EffectiveDeviceType returns CustomDeviceType if set by user, otherwise auto-inferred DeviceType.
func (h Host) EffectiveDeviceType() DeviceType {
	if h.CustomDeviceType != "" {
		return h.CustomDeviceType
	}
	if h.DeviceType != "" {
		return h.DeviceType
	}
	return DeviceUnknown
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
	CIDR              string `json:"cidr"`
	PortPreset        string `json:"portPreset"` // "top25" | "top100" | "custom"
	CustomPorts       string `json:"customPorts"`
	Concurrency       int    `json:"concurrency"`
	TimeoutMs         int    `json:"timeoutMs"`
	AutoIntervalMin   int    `json:"autoIntervalMin"` // 0 = disabled
	ScanOnStartup     bool   `json:"scanOnStartup"`
	CloseToBackground bool   `json:"closeToBackground"`
	LaunchAtLogin     bool   `json:"launchAtLogin"`
	EnableOSNotify    bool   `json:"enableOsNotify"`
	NotifyNewDevice   bool   `json:"notifyNewDevice"`
	NotifyOffline     bool   `json:"notifyOffline"`
	OfflinePinnedOnly bool   `json:"offlinePinnedOnly"`
	NotifyPortChange  bool   `json:"notifyPortChange"`
	NotifyIPChange    bool   `json:"notifyIpChange"`
	WebhookURL        string `json:"webhookUrl"`
}

// WindowState persists the desktop window size, position, and maximised flag.
type WindowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
	HasPos    bool `json:"hasPos"`
	Maximised bool `json:"maximised"`
}

// MiniWindowState persists the floating mini-monitor window position and always-on-top flag.
type MiniWindowState struct {
	X           int  `json:"x"`
	Y           int  `json:"y"`
	HasPos      bool `json:"hasPos"`
	AlwaysOnTop bool `json:"alwaysOnTop"`
}

// DefaultScanConfig returns sensible defaults for a /24 LAN.
func DefaultScanConfig() ScanConfig {
	return ScanConfig{
		CIDR:              "",
		PortPreset:        "top25",
		CustomPorts:       "22,80,443,445,3389,8080",
		Concurrency:       64,
		TimeoutMs:         800,
		AutoIntervalMin:   0,
		ScanOnStartup:     true,
		CloseToBackground: true,
		LaunchAtLogin:     false,
		EnableOSNotify:    true,
		NotifyNewDevice:   true,
		NotifyOffline:     true,
		OfflinePinnedOnly: false,
		NotifyPortChange:  true,
		NotifyIPChange:    true,
		WebhookURL:        "",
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
	UntrustedHosts int     `json:"untrustedHosts"`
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
