package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sys9712/lan-radar/internal/autostart"
	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/monitor"
	"github.com/sys9712/lan-radar/internal/network"
	"github.com/sys9712/lan-radar/internal/scanner"
	"github.com/sys9712/lan-radar/internal/store"
	"github.com/sys9712/lan-radar/internal/toolbox"
	"github.com/sys9712/lan-radar/internal/wan"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// App is the Wails v3 service controller bound to the React frontend.
type App struct {
	ctx             context.Context
	wailsApp        *application.App
	mainWin         *application.WebviewWindow
	miniWin         *application.WebviewWindow
	tray            *application.SystemTray
	trayStatusItem  *application.MenuItem
	mainRestoreOnce sync.Once
	miniRestoreOnce sync.Once
	miniAlwaysOnTop bool
	mu              sync.Mutex
	engine          *scanner.Engine
	store           *store.Store
	scheduler       *monitor.Scheduler
	config          model.ScanConfig
	hosts           map[string]model.Host
	lastScanAt      int64
	scanCancel      context.CancelFunc
	scanning        bool
	pingCancel      context.CancelFunc
	wanHeartbeat    wan.Heartbeat
	wanHbCancel     context.CancelFunc
	wanPingCancel   context.CancelFunc
	forceQuit       bool
}

// NewApp initializes the App controller.
func NewApp() *App {
	return &App{
		engine: scanner.NewEngine(),
		hosts:  make(map[string]model.Host),
	}
}

func (a *App) attachWindows(wailsApp *application.App, mainWin, miniWin *application.WebviewWindow) {
	a.wailsApp = wailsApp
	a.mainWin = mainWin
	a.miniWin = miniWin

	if mainWin != nil {
		mainWin.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
			a.mainRestoreOnce.Do(a.restoreWindowState)
		})
		mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			a.saveWindowState()
			a.mu.Lock()
			hide := a.config.CloseToBackground && !a.forceQuit
			a.mu.Unlock()
			if hide {
				mainWin.Hide()
				e.Cancel()
			}
		})
	}

	if miniWin != nil {
		miniWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			a.saveMiniWindowState()
			a.mu.Lock()
			fq := a.forceQuit
			a.mu.Unlock()
			if !fq {
				miniWin.Hide()
				e.Cancel()
			}
		})
	}
}

func (a *App) attachTray(tray *application.SystemTray, statusItem *application.MenuItem) {
	a.tray = tray
	a.trayStatusItem = statusItem
	a.updateTrayStatus()
}

// ServiceStartup is called by Wails v3 when the application starts.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()

	var dbErr error
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		dbErr = err
	} else {
		st, openErr := store.Open(dbPath)
		if openErr != nil {
			dbErr = openErr
		} else {
			a.store = st
			cfg := model.DefaultScanConfig()
			if loaded, err := st.LoadConfig(); err == nil {
				cfg = loaded
			}
			a.mu.Lock()
			a.config = cfg
			if list, err := st.LoadHosts(); err == nil {
				for _, h := range list {
					a.hosts[h.ID] = h
				}
			}
			a.mu.Unlock()
			if ms, found, err := st.LoadMiniWindowState(); err == nil && found {
				a.mu.Lock()
				a.miniAlwaysOnTop = ms.AlwaysOnTop
				a.mu.Unlock()
				if a.miniWin != nil && ms.AlwaysOnTop {
					a.miniWin.SetAlwaysOnTop(true)
				}
			}
		}
	}

	if a.store == nil {
		a.mu.Lock()
		a.config = model.DefaultScanConfig()
		a.mu.Unlock()
		if dbErr != nil {
			fmt.Fprintf(os.Stderr, "lan-radar: failed to open SQLite store: %v\n", dbErr)
			go func(msg string) {
				time.Sleep(1500 * time.Millisecond)
				a.emitEvent("scan:error", "無法開啟本機資料庫（變更將不會永久保存）："+msg)
			}(dbErr.Error())
		}
	}

	// Sync UI switch with actual OS autostart state if readable.
	if enabled, err := autostart.IsEnabled(); err == nil {
		a.mu.Lock()
		a.config.LaunchAtLogin = enabled
		a.mu.Unlock()
	}

	// Auto-populate default CIDR from local active interface if unset.
	a.mu.Lock()
	cidrEmpty := a.config.CIDR == ""
	a.mu.Unlock()
	if cidrEmpty {
		defaultCIDR := "192.168.1.0/24"
		if ifaces, err := network.ListInterfaces(); err == nil && len(ifaces) > 0 {
			defaultCIDR = ifaces[0].CIDR
		}
		a.mu.Lock()
		a.config.CIDR = defaultCIDR
		a.mu.Unlock()
	}

	a.updateTrayStatus()

	a.scheduler = monitor.NewScheduler(func() {
		cfg := a.GetConfig()
		_ = a.StartScan(cfg.CIDR, cfg.PortPreset, cfg.CustomPorts)
	})
	if a.config.AutoIntervalMin > 0 {
		a.scheduler.SetInterval(a.config.AutoIntervalMin)
	}

	// Start 30-second lightweight WAN heartbeat for the Sidebar status pill.
	hbCtx, hbCancel := context.WithCancel(context.Background())
	a.wanHbCancel = hbCancel
	go func() {
		check := func() {
			hb := wan.CheckHeartbeat(hbCtx)
			if hbCtx.Err() != nil {
				return
			}
			a.mu.Lock()
			a.wanHeartbeat = hb
			a.mu.Unlock()
			a.emitEvent("wan:heartbeat", hb)
			a.updateTrayStatus()
		}
		check()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				check()
			}
		}
	}()
	return nil
}

func (a *App) collectScreenBounds() []screenBounds {
	var screens []screenBounds
	if a.wailsApp == nil {
		return screens
	}
	for _, s := range a.wailsApp.Screen.GetAll() {
		if s == nil {
			continue
		}
		w, h := s.Size.Width, s.Size.Height
		if w <= 0 || h <= 0 {
			w, h = s.Bounds.Width, s.Bounds.Height
		}
		if w > 0 && h > 0 {
			screens = append(screens, screenBounds{Width: w, Height: h})
		}
	}
	return screens
}

func (a *App) restoreWindowState() {
	if a.mainWin == nil || a.store == nil {
		return
	}
	ws, found, err := a.store.LoadWindowState()
	if err != nil || !found {
		return
	}
	w, h, usePos, x, y, maximised := validateWindowState(ws, a.collectScreenBounds())
	a.mainWin.SetSize(w, h)
	if usePos {
		a.mainWin.SetPosition(x, y)
	} else {
		a.mainWin.Center()
	}
	if maximised {
		a.mainWin.Maximise()
	}
}

func (a *App) saveWindowState() {
	if a.mainWin == nil || a.store == nil || a.mainWin.IsMinimised() {
		return
	}
	if a.mainWin.IsMaximised() {
		ws, found, err := a.store.LoadWindowState()
		if err != nil || !found {
			ws = model.WindowState{Width: defaultWindowWidth, Height: defaultWindowHeight}
		}
		ws.Maximised = true
		_ = a.store.SaveWindowState(ws)
		return
	}
	w, h := a.mainWin.Size()
	x, y := a.mainWin.Position()
	if w >= 600 && h >= 400 && x > minimizedCoordGuard && y > minimizedCoordGuard {
		_ = a.store.SaveWindowState(model.WindowState{
			Width:     w,
			Height:    h,
			X:         x,
			Y:         y,
			HasPos:    true,
			Maximised: false,
		})
	}
}

func (a *App) restoreMiniWindowState() {
	if a.miniWin == nil || a.store == nil {
		return
	}
	ms, found, err := a.store.LoadMiniWindowState()
	if err != nil || !found {
		return
	}
	usePos, x, y := validateMiniWindowPosition(ms, a.collectScreenBounds())
	if usePos {
		a.miniWin.SetPosition(x, y)
	} else {
		a.miniWin.Center()
	}
	a.miniWin.SetAlwaysOnTop(ms.AlwaysOnTop)
}

func (a *App) saveMiniWindowState() {
	if a.miniWin == nil || a.store == nil {
		return
	}
	x, y := a.miniWin.Position()
	a.mu.Lock()
	onTop := a.miniAlwaysOnTop
	a.mu.Unlock()
	if x > minimizedCoordGuard && y > minimizedCoordGuard {
		_ = a.store.SaveMiniWindowState(model.MiniWindowState{
			X:           x,
			Y:           y,
			HasPos:      true,
			AlwaysOnTop: onTop,
		})
	} else {
		ms, _, _ := a.store.LoadMiniWindowState()
		ms.AlwaysOnTop = onTop
		_ = a.store.SaveMiniWindowState(ms)
	}
}

func (a *App) updateTrayStatus() {
	if a.tray == nil && a.trayStatusItem == nil {
		return
	}
	a.mu.Lock()
	onlineCount := 0
	totalCount := len(a.hosts)
	for _, h := range a.hosts {
		if h.Online {
			onlineCount++
		}
	}
	hb := a.wanHeartbeat
	a.mu.Unlock()

	wanText := "檢查中"
	if hb.CheckedAt > 0 {
		if hb.Online {
			wanText = fmt.Sprintf("正常 %.0fms", hb.RTTMs)
		} else {
			wanText = "中斷"
		}
	}
	summary := fmt.Sprintf("外網：%s · 裝置：%d/%d", wanText, onlineCount, totalCount)
	if a.trayStatusItem != nil {
		a.trayStatusItem.SetLabel(summary)
	}
	if a.tray != nil {
		a.tray.SetTooltip("LAN Radar — " + summary)
	}
}

// ShowMainWindow reveals and focuses the main application window.
func (a *App) ShowMainWindow() {
	if a.mainWin == nil {
		return
	}
	a.mainWin.UnMinimise()
	a.mainWin.Show()
	a.mainWin.Focus()
}

// ToggleMainWindow toggles the main window between visible and hidden in the system tray.
func (a *App) ToggleMainWindow() {
	if a.mainWin == nil {
		return
	}
	if a.mainWin.IsVisible() && !a.mainWin.IsMinimised() {
		a.saveWindowState()
		a.mainWin.Hide()
		return
	}
	a.ShowMainWindow()
}

// ShowMiniWindow reveals and focuses the floating mini-monitor window.
func (a *App) ShowMiniWindow() {
	if a.miniWin == nil {
		return
	}
	a.miniRestoreOnce.Do(a.restoreMiniWindowState)
	a.miniWin.Show()
	a.miniWin.Focus()
}

// HideMiniWindow persists state and hides the floating mini-monitor window.
func (a *App) HideMiniWindow() {
	if a.miniWin == nil {
		return
	}
	a.saveMiniWindowState()
	a.miniWin.Hide()
}

// ToggleMiniWindow toggles visibility of the floating mini-monitor window.
func (a *App) ToggleMiniWindow() {
	if a.miniWin == nil {
		return
	}
	if a.miniWin.IsVisible() {
		a.HideMiniWindow()
		return
	}
	a.ShowMiniWindow()
}

// GetMiniAlwaysOnTop returns whether the floating mini-monitor stays above other windows.
func (a *App) GetMiniAlwaysOnTop() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.miniAlwaysOnTop
}

// SetMiniAlwaysOnTop updates and persists the always-on-top setting for the mini-monitor.
func (a *App) SetMiniAlwaysOnTop(onTop bool) bool {
	a.mu.Lock()
	a.miniAlwaysOnTop = onTop
	a.mu.Unlock()
	if a.miniWin != nil {
		a.miniWin.SetAlwaysOnTop(onTop)
	}
	a.saveMiniWindowState()
	a.emitEvent("mini:always_on_top", onTop)
	return onTop
}

// QuitApp bypasses CloseToBackground and exits the application cleanly.
func (a *App) QuitApp() {
	a.mu.Lock()
	a.forceQuit = true
	a.mu.Unlock()
	a.saveWindowState()
	a.saveMiniWindowState()
	if a.wailsApp != nil {
		a.wailsApp.Quit()
	}
}

// ServiceShutdown cleans up active scans, live pings, WAN heartbeat, scheduler, and SQLite.
func (a *App) ServiceShutdown() error {
	a.StopScan()
	a.StopLivePing()
	a.StopWANPing()
	if a.wanHbCancel != nil {
		a.wanHbCancel()
	}
	if a.scheduler != nil {
		a.scheduler.Stop()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
	return nil
}

func (a *App) emitEvent(name string, data interface{}) {
	if a.wailsApp != nil {
		a.wailsApp.Event.Emit(name, data)
	}
}

func (a *App) opCtx() context.Context {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		return ctx
	}
	return context.Background()
}

// GetInterfaces returns active local IPv4 network interfaces.
func (a *App) GetInterfaces() ([]model.NetworkInterface, error) {
	return network.ListInterfaces()
}

// GetHosts returns all tracked hosts sorted by online status then IP.
func (a *App) GetHosts() []model.Host {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sortedHostsLocked()
}

func (a *App) sortedHostsLocked() []model.Host {
	list := make([]model.Host, 0, len(a.hosts))
	for _, h := range a.hosts {
		if h.Ports == nil {
			h.Ports = []model.PortInfo{}
		}
		if h.LatencyHistory == nil {
			h.LatencyHistory = []model.LatencySample{}
		}
		if h.DeviceType == "" {
			h.DeviceType = model.DeviceUnknown
		}
		list = append(list, h)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Pinned != list[j].Pinned {
			return list[i].Pinned
		}
		if list[i].Online != list[j].Online {
			return list[i].Online
		}
		return network.CompareIP(list[i].IP, list[j].IP) < 0
	})
	return list
}

// GetSummary returns aggregated LAN KPI metrics.
func (a *App) GetSummary() model.DashboardSummary {
	a.mu.Lock()
	defer a.mu.Unlock()

	var (
		onlineCount    int
		untrustedCount int
		rttSum         float64
		rttSamples     int
		openPorts      int
	)
	for _, h := range a.hosts {
		if !h.Trusted {
			untrustedCount++
		}
		if h.Online {
			onlineCount++
			if h.RTTMs > 0 {
				rttSum += h.RTTMs
				rttSamples++
			}
			openPorts += len(h.Ports)
		}
	}
	avgRTT := 0.0
	if rttSamples > 0 {
		avgRTT = math.Round((rttSum/float64(rttSamples))*100) / 100
	}

	unread := 0
	if a.store != nil {
		if count, err := a.store.CountUnreadAlerts(); err == nil {
			unread = count
		}
	}

	nextScan := int64(0)
	if a.scheduler != nil {
		nextScan = a.scheduler.NextScanAt()
	}

	return model.DashboardSummary{
		OnlineHosts:    onlineCount,
		TotalHosts:     len(a.hosts),
		UntrustedHosts: untrustedCount,
		AvgRTTMs:       avgRTT,
		TotalOpenPorts: openPorts,
		UnreadAlerts:   unread,
		LastScanAt:     a.lastScanAt,
		NextScanAt:     nextScan,
	}
}

// GetConfig returns the current scan and notification settings.
func (a *App) GetConfig() model.ScanConfig {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.config
}

// SaveConfig validates, persists, and applies updated scan/scheduler settings.
func (a *App) SaveConfig(cfg model.ScanConfig) (model.ScanConfig, error) {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 64
	}
	if cfg.Concurrency > 128 {
		cfg.Concurrency = 128
	}
	if cfg.TimeoutMs < 200 {
		cfg.TimeoutMs = 200
	}
	if cfg.TimeoutMs > 5000 {
		cfg.TimeoutMs = 5000
	}
	if cfg.PortPreset == "" {
		cfg.PortPreset = "top25"
	}

	a.mu.Lock()
	prevLaunch := a.config.LaunchAtLogin
	a.mu.Unlock()

	if cfg.LaunchAtLogin != prevLaunch {
		if err := autostart.SetEnabled(cfg.LaunchAtLogin); err != nil {
			return a.GetConfig(), fmt.Errorf("設定開機自動啟動失敗：%w", err)
		}
	}

	a.mu.Lock()
	a.config = cfg
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.SaveConfig(cfg); err != nil {
			return cfg, err
		}
	}
	if a.scheduler != nil {
		a.scheduler.SetInterval(cfg.AutoIntervalMin)
	}
	a.emitEvent("summary:updated", a.GetSummary())
	return cfg, nil
}

// StartScan begins an asynchronous two-stage LAN scan and streams progress via Wails events.
func (a *App) StartScan(cidr, portPreset, customPorts string) error {
	a.mu.Lock()
	if a.scanning {
		a.mu.Unlock()
		return fmt.Errorf("掃描正在進行中")
	}

	cfg := a.config
	if strings.TrimSpace(cidr) != "" {
		cfg.CIDR = strings.TrimSpace(cidr)
	}
	if strings.TrimSpace(portPreset) != "" {
		cfg.PortPreset = strings.TrimSpace(portPreset)
	}
	if strings.TrimSpace(customPorts) != "" {
		cfg.CustomPorts = strings.TrimSpace(customPorts)
	}

	if _, err := network.ParseTargetIPs(cfg.CIDR); err != nil {
		a.mu.Unlock()
		return err
	}
	if _, err := scanner.ResolvePorts(cfg.PortPreset, cfg.CustomPorts); err != nil {
		a.mu.Unlock()
		return err
	}

	a.config = cfg
	if a.store != nil {
		_ = a.store.SaveConfig(cfg)
	}

	scanCtx, cancel := context.WithCancel(context.Background())
	a.scanCancel = cancel
	a.scanning = true
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			a.scanning = false
			a.scanCancel = nil
			a.mu.Unlock()
		}()

		scanned, err := a.engine.ScanSubnet(
			scanCtx,
			cfg,
			func(p model.ScanProgress) {
				a.emitEvent("scan:progress", p)
			},
			func(found model.Host) {
				a.emitEvent("scan:host_found", found)
			},
		)
		if err != nil {
			a.emitEvent("scan:progress", model.ScanProgress{
				Scanning: false,
				Phase:    "idle",
				Message:  "掃描已中止",
			})
			if scanCtx.Err() == nil {
				a.emitEvent("scan:error", err.Error())
			}
			return
		}

		now := time.Now()
		a.mu.Lock()
		prevIDs := make(map[string]struct{}, len(a.hosts))
		for id := range a.hosts {
			prevIDs[id] = struct{}{}
		}
		merged, alerts := monitor.ComputeDiff(a.hosts, scanned, cfg, now)
		nextMap := make(map[string]model.Host, len(merged))
		for _, h := range merged {
			nextMap[h.ID] = h
		}
		var removedIDs []string
		for id := range prevIDs {
			if _, exists := nextMap[id]; !exists {
				removedIDs = append(removedIDs, id)
			}
		}
		a.hosts = nextMap
		a.lastScanAt = now.UnixMilli()
		a.mu.Unlock()

		if a.store != nil {
			var saveErr error
			for _, id := range removedIDs {
				if err := a.store.DeleteHost(id); err != nil && saveErr == nil {
					saveErr = err
				}
			}
			if err := a.store.SaveHosts(merged); err != nil && saveErr == nil {
				saveErr = err
			}
			if err := a.store.SaveAlerts(alerts); err != nil && saveErr == nil {
				saveErr = err
			}
			if saveErr != nil {
				a.emitEvent("scan:error", "儲存掃描結果失敗："+saveErr.Error())
			}
		}

		a.emitEvent("hosts:updated", merged)
		a.emitEvent("summary:updated", a.GetSummary())
		a.updateTrayStatus()

		if len(alerts) > 0 {
			a.emitEvent("alerts:new", alerts)
			if cfg.EnableOSNotify {
				if len(alerts) == 1 {
					monitor.NotifyDesktop("LAN Radar — "+alerts[0].Title, alerts[0].Message)
				} else {
					monitor.NotifyDesktop(
						fmt.Sprintf("LAN Radar — 偵測到 %d 項網路異動", len(alerts)),
						alerts[0].Message,
					)
				}
			}
			if strings.TrimSpace(cfg.WebhookURL) != "" {
				go func(url string, evs []model.AlertEvent) {
					if len(evs) == 1 {
						_ = monitor.SendWebhook(url, evs[0].Title, evs[0].Message, evs[0].Details)
					} else {
						lines := make([]string, 0, len(evs))
						for _, e := range evs {
							lines = append(lines, "• "+e.Message)
						}
						_ = monitor.SendWebhook(
							url,
							fmt.Sprintf("偵測到 %d 項內網異動", len(evs)),
							strings.Join(lines, "\n"),
							"",
						)
					}
				}(cfg.WebhookURL, alerts)
			}
		}
	}()

	return nil
}

// StopScan cancels an in-progress subnet scan.
func (a *App) StopScan() {
	a.mu.Lock()
	cancel := a.scanCancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// DeepScanHost runs an on-demand port and latency scan on a single host (e.g. Top 100 or custom).
func (a *App) DeepScanHost(hostID, preset, customPorts string) (model.Host, error) {
	a.mu.Lock()
	h, ok := a.hosts[hostID]
	timeoutMs := a.config.TimeoutMs
	a.mu.Unlock()
	if !ok {
		return model.Host{}, fmt.Errorf("找不到主機 %s", hostID)
	}

	pr, ports, err := a.engine.DeepScanHost(a.opCtx(), h.IP, preset, customPorts, timeoutMs)
	if err != nil {
		return model.Host{}, err
	}

	nowMs := model.NowUnixMs()
	a.mu.Lock()
	cur, ok := a.hosts[hostID]
	if !ok {
		a.mu.Unlock()
		return model.Host{}, fmt.Errorf("主機 %s 已被移除", hostID)
	}
	cur.Online = pr.Alive
	if pr.Alive {
		cur.RTTMs = pr.AvgMs
		cur.MinRTTMs = pr.MinMs
		cur.MaxRTTMs = pr.MaxMs
		cur.LossPct = pr.LossPct
		cur.LastSeen = nowMs
	} else {
		cur.LossPct = 100
	}
	cur.Ports = ports
	if cur.Ports == nil {
		cur.Ports = []model.PortInfo{}
	}
	cur.DeviceType = scanner.ClassifyDevice(cur)
	cur.LatencyHistory = append(cur.LatencyHistory, model.LatencySample{
		Timestamp: nowMs,
		RTTMs:     cur.RTTMs,
		LossPct:   cur.LossPct,
	})
	if len(cur.LatencyHistory) > monitor.MaxLatencyHistory {
		cur.LatencyHistory = cur.LatencyHistory[len(cur.LatencyHistory)-monitor.MaxLatencyHistory:]
	}
	a.hosts[hostID] = cur
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.SaveHosts([]model.Host{cur}); err != nil {
			return cur, err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	a.emitEvent("summary:updated", a.GetSummary())
	a.updateTrayStatus()
	return cur, nil
}

// UpdateHostMeta saves custom alias, note, custom device type, trusted, and pinned status for a host.
func (a *App) UpdateHostMeta(hostID, customName, note, customDeviceType string, trusted, pinned bool) (model.Host, error) {
	a.mu.Lock()
	h, ok := a.hosts[hostID]
	if !ok {
		a.mu.Unlock()
		return model.Host{}, fmt.Errorf("找不到主機 %s", hostID)
	}
	h.CustomName = strings.TrimSpace(customName)
	h.Note = strings.TrimSpace(note)
	h.CustomDeviceType = model.DeviceType(strings.TrimSpace(customDeviceType))
	h.Trusted = trusted
	h.Pinned = pinned
	a.hosts[hostID] = h
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.UpdateHostMeta(hostID, h.CustomName, h.Note, string(h.CustomDeviceType), h.Trusted, h.Pinned); err != nil {
			return h, err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	a.emitEvent("summary:updated", a.GetSummary())
	return h, nil
}

// ToggleHostPin toggles a host's pinned watchlist status.
func (a *App) ToggleHostPin(hostID string) (model.Host, error) {
	a.mu.Lock()
	h, ok := a.hosts[hostID]
	if !ok {
		a.mu.Unlock()
		return model.Host{}, fmt.Errorf("找不到主機 %s", hostID)
	}
	prev := h
	h.Pinned = !h.Pinned
	a.hosts[hostID] = h
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.UpdateHostMeta(hostID, h.CustomName, h.Note, string(h.CustomDeviceType), h.Trusted, h.Pinned); err != nil {
			a.mu.Lock()
			a.hosts[hostID] = prev
			a.mu.Unlock()
			return prev, err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	return h, nil
}

// ClearOfflineHosts removes all offline hosts that are not pinned.
func (a *App) ClearOfflineHosts() (int, error) {
	a.mu.Lock()
	removed := 0
	for id, h := range a.hosts {
		if !h.Online && !h.Pinned {
			delete(a.hosts, id)
			removed++
		}
	}
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if _, err := a.store.ClearOfflineHosts(); err != nil {
			return removed, err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	a.emitEvent("summary:updated", a.GetSummary())
	a.updateTrayStatus()
	return removed, nil
}

// RunTraceroute runs a cross-platform traceroute to the specified host.
func (a *App) RunTraceroute(hostID string) ([]model.TracerouteHop, error) {
	a.mu.Lock()
	h, ok := a.hosts[hostID]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("找不到主機 %s", hostID)
	}
	return scanner.RunTraceroute(a.opCtx(), h.IP)
}

// TestWebhook sends a test alert message to the configured webhook URL.
func (a *App) TestWebhook(webhookURL string) error {
	return monitor.SendWebhook(
		webhookURL,
		"Webhook 連線測試成功",
		"您的 LAN Radar 外部告警推播已設定完成。",
		"此為測試訊息",
	)
}

// TrustAllHosts marks every currently tracked host as trusted.
func (a *App) TrustAllHosts() error {
	a.mu.Lock()
	for id, h := range a.hosts {
		h.Trusted = true
		a.hosts[id] = h
	}
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.TrustAllHosts(); err != nil {
			return err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	a.emitEvent("summary:updated", a.GetSummary())
	return nil
}

// SendWakeOnLAN broadcasts a WoL Magic Packet to wake a host by its MAC address.
func (a *App) SendWakeOnLAN(hostID string) error {
	a.mu.Lock()
	h, ok := a.hosts[hostID]
	a.mu.Unlock()
	if !ok {
		return fmt.Errorf("找不到主機 %s", hostID)
	}
	if h.MAC == "" {
		return fmt.Errorf("此主機沒有 MAC 位址，無法發送 Wake-on-LAN")
	}
	return network.SendWakeOnLAN(h.MAC)
}

// OpenWebURL opens an HTTP or HTTPS URL in the user's default system browser.
func (a *App) OpenWebURL(rawURL string) error {
	u := strings.TrimSpace(rawURL)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return fmt.Errorf("僅允許開啟 http:// 或 https:// 網址")
	}
	if a.wailsApp != nil {
		return a.wailsApp.Browser.OpenURL(u)
	}
	return nil
}

// StartLivePing begins a 1-second continuous ping diagnostic stream for hostID.
func (a *App) StartLivePing(hostID string) error {
	a.StopLivePing()

	a.mu.Lock()
	h, ok := a.hosts[hostID]
	if !ok {
		a.mu.Unlock()
		return fmt.Errorf("找不到主機 %s", hostID)
	}
	ip := h.IP
	pingCtx, cancel := context.WithCancel(context.Background())
	a.pingCancel = cancel
	a.mu.Unlock()

	go func() {
		seq := 0
		sendOne := func() {
			seq++
			pr := scanner.PingHost(pingCtx, ip, 1, 900*time.Millisecond)
			if pingCtx.Err() != nil {
				return
			}
			a.emitEvent("ping:sample", model.LivePingSample{
				HostID:    hostID,
				IP:        ip,
				Seq:       seq,
				Alive:     pr.Alive,
				RTTMs:     pr.AvgMs,
				Timestamp: model.NowUnixMs(),
			})
		}
		sendOne()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-pingCtx.Done():
				return
			case <-ticker.C:
				sendOne()
			}
		}
	}()

	return nil
}

// StopLivePing stops any active continuous ping diagnostic stream.
func (a *App) StopLivePing() {
	a.mu.Lock()
	cancel := a.pingCancel
	a.pingCancel = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// DeleteHost removes a host from the known devices list.
func (a *App) DeleteHost(hostID string) error {
	a.mu.Lock()
	delete(a.hosts, hostID)
	allHosts := a.sortedHostsLocked()
	a.mu.Unlock()

	if a.store != nil {
		if err := a.store.DeleteHost(hostID); err != nil {
			return err
		}
	}
	a.emitEvent("hosts:updated", allHosts)
	a.emitEvent("summary:updated", a.GetSummary())
	a.updateTrayStatus()
	return nil
}

// GetAlerts returns recent alert events ordered newest-first.
func (a *App) GetAlerts() []model.AlertEvent {
	if a.store == nil {
		return []model.AlertEvent{}
	}
	list, err := a.store.ListAlerts(200)
	if err != nil {
		return []model.AlertEvent{}
	}
	return list
}

// MarkAlertRead marks a single alert as read.
func (a *App) MarkAlertRead(alertID string) error {
	if a.store == nil {
		return nil
	}
	err := a.store.MarkAlertRead(alertID)
	a.emitEvent("summary:updated", a.GetSummary())
	return err
}

// MarkAllAlertsRead marks all alerts as read.
func (a *App) MarkAllAlertsRead() error {
	if a.store == nil {
		return nil
	}
	err := a.store.MarkAllAlertsRead()
	a.emitEvent("summary:updated", a.GetSummary())
	return err
}

// ClearAlerts deletes all stored alert history.
func (a *App) ClearAlerts() error {
	if a.store == nil {
		return nil
	}
	err := a.store.ClearAlerts()
	a.emitEvent("summary:updated", a.GetSummary())
	return err
}

// ExportReport generates a CSV or JSON report string.
func (a *App) ExportReport(format string) (string, error) {
	hosts := a.GetHosts()
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return store.ExportCSV(hosts)
	case "json":
		return store.ExportJSON(hosts)
	default:
		return "", fmt.Errorf("unsupported export format %q", format)
	}
}

// SaveReportToFile opens a native OS Save dialog and writes the CSV or JSON report.
func (a *App) SaveReportToFile(format string) (string, error) {
	content, err := a.ExportReport(format)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(strings.TrimSpace(format))
	defaultName := fmt.Sprintf("lan-radar-%s.%s", time.Now().Format("20060102-150405"), ext)
	if a.wailsApp == nil {
		return "", fmt.Errorf("視窗尚未就緒")
	}
	dlg := a.wailsApp.Dialog.SaveFile().
		SetFilename(defaultName).
		SetMessage("匯出內網掃描報表")
	if a.mainWin != nil {
		dlg.AttachToWindow(a.mainWin)
	}
	path, err := dlg.PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// GetWANHeartbeat returns the latest cached WAN heartbeat status.
func (a *App) GetWANHeartbeat() wan.Heartbeat {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.wanHeartbeat
}

// RefreshWANHeartbeat immediately runs a WAN heartbeat check and emits wan:heartbeat.
func (a *App) RefreshWANHeartbeat() wan.Heartbeat {
	hb := wan.CheckHeartbeat(a.opCtx())
	a.mu.Lock()
	a.wanHeartbeat = hb
	a.mu.Unlock()
	a.emitEvent("wan:heartbeat", hb)
	a.updateTrayStatus()
	return hb
}

// GetWANInfo fetches public IP, ISP, and geographic location info.
func (a *App) GetWANInfo() (wan.PublicIPInfo, error) {
	return wan.GetPublicIPInfo(a.opCtx())
}

// detectGatewayIP picks the most likely local LAN gateway IP from discovered hosts or CIDR.
func (a *App) detectGatewayIP() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, h := range a.hosts {
		if h.Online && h.EffectiveDeviceType() == model.DeviceRouter {
			return h.IP
		}
	}
	for _, h := range a.hosts {
		if h.Online && (strings.HasSuffix(h.IP, ".1") || strings.HasSuffix(h.IP, ".254")) {
			return h.IP
		}
	}
	cidr := a.config.CIDR
	if ipPart := strings.Split(cidr, "/")[0]; ipPart != "" {
		parts := strings.Split(ipPart, ".")
		if len(parts) == 4 {
			return fmt.Sprintf("%s.%s.%s.1", parts[0], parts[1], parts[2])
		}
	}
	return ""
}

// RunWANHealthCheck runs a parallel 5-stage WAN & LAN gateway diagnostic and returns root-cause diagnosis.
func (a *App) RunWANHealthCheck() wan.HealthCheckResult {
	gw := a.detectGatewayIP()
	return wan.RunHealthCheck(a.opCtx(), gw)
}

// StartWANPing streams 1-second concurrent ping results for up to 5 targets via wan:ping_batch.
func (a *App) StartWANPing(targets []string) error {
	a.StopWANPing()

	cleaned := make([]string, 0, len(targets))
	seen := make(map[string]bool)
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		cleaned = append(cleaned, t)
		if len(cleaned) >= 5 {
			break
		}
	}
	if len(cleaned) == 0 {
		return fmt.Errorf("請至少指定一個目標 IP 或網域")
	}

	pingCtx, cancel := context.WithCancel(a.opCtx())
	a.mu.Lock()
	a.wanPingCancel = cancel
	a.mu.Unlock()

	go func() {
		seq := 0
		runRound := func() {
			seq++
			batch := make([]wan.PingSample, len(cleaned))
			var wg sync.WaitGroup
			for i, target := range cleaned {
				wg.Add(1)
				go func(idx int, tgt string) {
					defer wg.Done()
					pr := scanner.PingHost(pingCtx, tgt, 1, 950*time.Millisecond)
					batch[idx] = wan.PingSample{
						Target:    tgt,
						Seq:       seq,
						Alive:     pr.Alive,
						RTTMs:     pr.AvgMs,
						Timestamp: model.NowUnixMs(),
					}
				}(i, target)
			}
			wg.Wait()
			if pingCtx.Err() != nil {
				return
			}
			a.emitEvent("wan:ping_batch", batch)
		}

		runRound()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-pingCtx.Done():
				return
			case <-ticker.C:
				runRound()
			}
		}
	}()

	return nil
}

// StopWANPing stops any active external multi-target ping stream.
func (a *App) StopWANPing() {
	a.mu.Lock()
	cancel := a.wanPingCancel
	a.wanPingCancel = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// RunWANTraceroute runs up to 30-hop traceroute with Reverse DNS against an external domain or IP.
func (a *App) RunWANTraceroute(target string) ([]wan.TracerouteHop, error) {
	return wan.RunExternalTraceroute(a.opCtx(), target)
}

// RunWANDNSLookup queries DNS records using the system resolver or specified DNS server.
func (a *App) RunWANDNSLookup(domain, recordType, server string) wan.DNSResult {
	return wan.LookupDNS(a.opCtx(), domain, recordType, server)
}

// RunWANEndpointProbe checks TCP handshake, HTTP status/TTFB/title, and TLS certificate metadata.
func (a *App) RunWANEndpointProbe(target string, port int) wan.ProbeResult {
	return wan.ProbeEndpoint(a.opCtx(), target, port)
}

// GetVLANs returns all user-configured VLAN profiles.
func (a *App) GetVLANs() []model.VLANProfile {
	if a.store == nil {
		return []model.VLANProfile{}
	}
	list, err := a.store.LoadVLANs()
	if err != nil {
		return []model.VLANProfile{}
	}
	return list
}

// SaveVLAN validates and persists a VLAN profile.
func (a *App) SaveVLAN(v model.VLANProfile) (model.VLANProfile, error) {
	v.Name = strings.TrimSpace(v.Name)
	v.CIDR = strings.TrimSpace(v.CIDR)
	v.Gateway = strings.TrimSpace(v.Gateway)
	v.Note = strings.TrimSpace(v.Note)
	if v.Name == "" {
		return v, fmt.Errorf("請輸入 VLAN 名稱")
	}
	info, err := toolbox.CalculateSubnet(v.CIDR)
	if err != nil {
		return v, err
	}
	v.CIDR = info.CIDR
	if v.Gateway == "" {
		v.Gateway = info.FirstUsable
	}
	if v.Color == "" {
		v.Color = "#3b82f6"
	}
	if v.ID == "" {
		v.ID = fmt.Sprintf("vlan-%d-%d", v.VLANID, time.Now().UnixMilli())
	}
	if a.store != nil {
		if err := a.store.SaveVLAN(v); err != nil {
			return v, err
		}
	}
	a.emitEvent("vlans:updated", a.GetVLANs())
	return v, nil
}

// DeleteVLAN deletes a VLAN profile by ID.
func (a *App) DeleteVLAN(id string) error {
	if a.store != nil {
		if err := a.store.DeleteVLAN(id); err != nil {
			return err
		}
	}
	a.emitEvent("vlans:updated", a.GetVLANs())
	return nil
}

// DetectLocalVLANs inspects local OS 802.1Q VLAN interfaces.
func (a *App) DetectLocalVLANs() []toolbox.LocalVLANInterface {
	return toolbox.DetectLocalVLANs()
}

// TestVLANReachability tests connectivity and isolation against all configured VLAN profiles.
func (a *App) TestVLANReachability() []toolbox.VLANReachability {
	return toolbox.TestVLANReachability(a.opCtx(), a.GetVLANs())
}

// GetLocalInterfacesDetail lists all local interfaces with IPv4/IPv6, MAC, MTU, and VLAN ID.
func (a *App) GetLocalInterfacesDetail() []toolbox.InterfaceDetail {
	return toolbox.GetLocalInterfacesDetail()
}

// GetRoutingTable returns the parsed OS IPv4 routing table.
func (a *App) GetRoutingTable() ([]toolbox.RouteEntry, error) {
	return toolbox.GetRoutingTable(a.opCtx())
}

// GetARPTableEntries returns the parsed OS ARP cache enriched with OUI vendors.
func (a *App) GetARPTableEntries() []toolbox.ARPEntry {
	return toolbox.GetARPTableEntries()
}

// GetLocalListeningPorts lists local listening TCP/UDP ports and processes.
func (a *App) GetLocalListeningPorts() ([]toolbox.ListeningPort, error) {
	return toolbox.GetLocalListeningPorts(a.opCtx())
}

// CalculateSubnet calculates CIDR network, broadcast, mask, wildcard, and host count.
func (a *App) CalculateSubnet(cidr string) (toolbox.SubnetInfo, error) {
	return toolbox.CalculateSubnet(cidr)
}

// SplitSubnet divides a CIDR block into smaller subnets of newPrefix.
func (a *App) SplitSubnet(cidr string, newPrefix int) ([]toolbox.SubnetInfo, error) {
	return toolbox.SplitSubnet(cidr, newPrefix)
}

// ProbePathMTU runs binary-search DF-bit ping to determine optimal Path MTU.
func (a *App) ProbePathMTU(target string) toolbox.MTUResult {
	return toolbox.ProbePathMTU(a.opCtx(), target)
}

// RunSpeedTest measures external download speed in Mbps.
func (a *App) RunSpeedTest(sizeMB int) toolbox.SpeedTestResult {
	return toolbox.RunDownloadSpeedTest(a.opCtx(), sizeMB)
}

// GenerateDiagnosticReport builds a complete Markdown troubleshooting report.
func (a *App) GenerateDiagnosticReport() string {
	return toolbox.GenerateDiagnosticReport(
		a.opCtx(),
		a.GetHosts(),
		a.GetAlerts(),
		a.GetVLANs(),
		a.GetWANHeartbeat(),
	)
}

// SaveDiagnosticReportToFile opens a native save dialog and writes the Markdown diagnostic report.
func (a *App) SaveDiagnosticReportToFile() (string, error) {
	md := a.GenerateDiagnosticReport()
	defaultName := fmt.Sprintf("lan-radar-diagnostics-%s.md", time.Now().Format("20060102-150405"))
	if a.wailsApp == nil {
		return "", fmt.Errorf("視窗尚未就緒")
	}
	dlg := a.wailsApp.Dialog.SaveFile().
		SetFilename(defaultName).
		SetMessage("匯出完整網路排障診斷報告")
	if a.mainWin != nil {
		dlg.AttachToWindow(a.mainWin)
	}
	path, err := dlg.PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

