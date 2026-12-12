package monitor

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/network"
)

const MaxLatencyHistory = 40

// ComputeDiff merges newly scanned online hosts with previously known hosts (keyed by MAC, fallback IP),
// updates latency history, preserves custom metadata, and produces change alerts.
// When the same MAC is observed on multiple IPs simultaneously in a single scan (e.g. IP alias,
// dual static+DHCP, or ARP proxy), records are split and keyed as "MAC|IP" so they do not overwrite
// each other or emit false IP_CHANGED alerts.
func ComputeDiff(prevHosts map[string]model.Host, scanned []model.Host, cfg model.ScanConfig, now time.Time) ([]model.Host, []model.AlertEvent) {
	nowMs := now.UnixMilli()
	var events []model.AlertEvent
	nextMap := make(map[string]model.Host, len(prevHosts)+len(scanned))

	// Detect MACs that appear with multiple distinct IPs in this scan or are already split as "MAC|IP".
	scannedIPsByMAC := make(map[string]map[string]struct{}, len(scanned))
	for _, sc := range scanned {
		if sc.MAC != "" && sc.IP != "" {
			if scannedIPsByMAC[sc.MAC] == nil {
				scannedIPsByMAC[sc.MAC] = make(map[string]struct{})
			}
			scannedIPsByMAC[sc.MAC][sc.IP] = struct{}{}
		}
	}
	multiIPMACs := make(map[string]bool)
	for mac, ips := range scannedIPsByMAC {
		if len(ips) > 1 {
			multiIPMACs[mac] = true
		}
	}

	// Build secondary index by IP for matching when a host previously had no MAC (ip:...) and now has a MAC.
	prevByIP := make(map[string]string, len(prevHosts))
	for id, h := range prevHosts {
		nextMap[id] = h
		if h.IP != "" {
			prevByIP[h.IP] = id
		}
		if h.MAC != "" && strings.HasPrefix(id, h.MAC+"|") {
			multiIPMACs[h.MAC] = true
		}
	}

	seenIDs := make(map[string]bool, len(scanned))

	for _, sc := range scanned {
		var id string
		if sc.MAC != "" {
			if multiIPMACs[sc.MAC] && sc.IP != "" {
				id = sc.MAC + "|" + sc.IP
			} else {
				id = sc.MAC
			}
		} else if sc.IP != "" {
			id = "ip:" + sc.IP
		} else {
			id = sc.ID
		}
		sc.ID = id

		prev, existed := nextMap[id]
		if !existed {
			// If this MAC was just split into "MAC|IP", migrate the previous single-MAC record whose IP matches.
			if sc.MAC != "" && multiIPMACs[sc.MAC] {
				if legacy, ok := nextMap[sc.MAC]; ok && legacy.IP == sc.IP {
					prev = legacy
					delete(nextMap, sc.MAC)
					existed = true
				}
			}
		}
		if !existed {
			// Check if we previously tracked this device under "ip:<ip>" before MAC was known.
			if oldID, ok := prevByIP[sc.IP]; ok && strings.HasPrefix(oldID, "ip:") && sc.MAC != "" {
				prev = nextMap[oldID]
				delete(nextMap, oldID)
				existed = true
			}
		}

		seenIDs[id] = true

		sample := model.LatencySample{
			Timestamp: nowMs,
			RTTMs:     sc.RTTMs,
			LossPct:   sc.LossPct,
		}

		if !existed {
			sc.FirstSeen = nowMs
			sc.LastSeen = nowMs
			sc.Online = true
			sc.ChecksTotal = 1
			sc.ChecksOnline = 1
			sc.LatencyHistory = []model.LatencySample{sample}
			nextMap[id] = sc

			if cfg.NotifyNewDevice && len(prevHosts) > 0 {
				events = append(events, newAlert(
					model.AlertNewDevice,
					sc,
					"偵測到新裝置接入",
					fmt.Sprintf("%s (%s) 加入內網", sc.DisplayName(), sc.IP),
					formatDeviceDetails(sc),
					nowMs,
				))
			}
			continue
		}

		// Preserve user metadata and history.
		merged := prev
		oldIP := prev.IP
		wasOnline := prev.Online
		oldPorts := prev.Ports

		merged.ID = id
		merged.IP = sc.IP
		if sc.MAC != "" {
			merged.MAC = sc.MAC
		}
		if sc.Hostname != "" {
			merged.Hostname = sc.Hostname
		}
		if sc.Vendor != "" {
			merged.Vendor = sc.Vendor
		}
		if sc.DeviceType != "" {
			merged.DeviceType = sc.DeviceType
		}
		if sc.DiscoveryInfo != "" {
			merged.DiscoveryInfo = sc.DiscoveryInfo
		}
		merged.Online = true
		merged.ChecksTotal = prev.ChecksTotal + 1
		merged.ChecksOnline = prev.ChecksOnline + 1
		merged.RTTMs = sc.RTTMs
		merged.MinRTTMs = sc.MinRTTMs
		merged.MaxRTTMs = sc.MaxRTTMs
		merged.LossPct = sc.LossPct
		merged.LastSeen = nowMs
		if merged.FirstSeen == 0 {
			merged.FirstSeen = nowMs
		}
		merged.Ports = sc.Ports
		merged.LatencyHistory = appendLatencySample(prev.LatencyHistory, sample)
		nextMap[id] = merged

		// Detect DHCP IP change for known MAC.
		if oldIP != "" && oldIP != merged.IP && cfg.NotifyIPChange {
			events = append(events, newAlert(
				model.AlertIPChanged,
				merged,
				"裝置 IP 位址變更",
				fmt.Sprintf("%s 的 IP 從 %s 變更為 %s", merged.DisplayName(), oldIP, merged.IP),
				fmt.Sprintf("MAC: %s | 舊 IP: %s → 新 IP: %s", merged.MAC, oldIP, merged.IP),
				nowMs,
			))
		}

		// Detect host coming back online.
		shouldNotifyOnlineOffline := cfg.NotifyOffline && (!cfg.OfflinePinnedOnly || merged.Pinned)
		if !wasOnline && shouldNotifyOnlineOffline {
			events = append(events, newAlert(
				model.AlertHostOnline,
				merged,
				"主機重新上線",
				fmt.Sprintf("%s (%s) 已恢復連線", merged.DisplayName(), merged.IP),
				fmt.Sprintf("延遲 %.1f ms", merged.RTTMs),
				nowMs,
			))
		}

		// Detect open/closed port changes (only when host was previously online).
		if wasOnline && cfg.NotifyPortChange {
			opened, closed := diffPorts(oldPorts, merged.Ports)
			if len(opened) > 0 {
				events = append(events, newAlert(
					model.AlertPortOpened,
					merged,
					"偵測到新增開放 Port",
					fmt.Sprintf("%s (%s) 新開放埠：%s", merged.DisplayName(), merged.IP, formatPortList(opened)),
					formatPortDetails(opened),
					nowMs,
				))
			}
			if len(closed) > 0 {
				events = append(events, newAlert(
					model.AlertPortClosed,
					merged,
					"偵測到 Port 關閉",
					fmt.Sprintf("%s (%s) 關閉埠：%s", merged.DisplayName(), merged.IP, formatPortList(closed)),
					formatPortDetails(closed),
					nowMs,
				))
			}
		}
	}

	// Mark previously online hosts not seen in this scan as offline, and increment check counts.
	for id, h := range nextMap {
		if seenIDs[id] {
			continue
		}
		wasOnline := h.Online
		h.ChecksTotal++
		if wasOnline {
			h.Online = false
			h.LossPct = 100
			h.LatencyHistory = appendLatencySample(h.LatencyHistory, model.LatencySample{
				Timestamp: nowMs,
				RTTMs:     0,
				LossPct:   100,
			})
			if cfg.NotifyOffline && (!cfg.OfflinePinnedOnly || h.Pinned) {
				events = append(events, newAlert(
					model.AlertHostOffline,
					h,
					"主機離線",
					fmt.Sprintf("%s (%s) 無法回應，已標記為離線", h.DisplayName(), h.IP),
					fmt.Sprintf("MAC: %s | 最後在線: %s", h.MAC, time.UnixMilli(h.LastSeen).Format("15:04:05")),
					nowMs,
				))
			}
		}
		nextMap[id] = h
	}

	mergedList := make([]model.Host, 0, len(nextMap))
	for _, h := range nextMap {
		if h.Ports == nil {
			h.Ports = []model.PortInfo{}
		}
		if h.LatencyHistory == nil {
			h.LatencyHistory = []model.LatencySample{}
		}
		mergedList = append(mergedList, h)
	}

	sort.Slice(mergedList, func(i, j int) bool {
		if mergedList[i].Pinned != mergedList[j].Pinned {
			return mergedList[i].Pinned
		}
		if mergedList[i].Online != mergedList[j].Online {
			return mergedList[i].Online
		}
		return network.CompareIP(mergedList[i].IP, mergedList[j].IP) < 0
	})

	return mergedList, events
}

func appendLatencySample(history []model.LatencySample, s model.LatencySample) []model.LatencySample {
	out := make([]model.LatencySample, 0, len(history)+1)
	out = append(out, history...)
	out = append(out, s)
	if len(out) > MaxLatencyHistory {
		out = out[len(out)-MaxLatencyHistory:]
	}
	return out
}

func diffPorts(oldPorts, newPorts []model.PortInfo) (opened []model.PortInfo, closed []model.PortInfo) {
	oldMap := make(map[int]model.PortInfo, len(oldPorts))
	for _, p := range oldPorts {
		oldMap[p.Port] = p
	}
	newMap := make(map[int]model.PortInfo, len(newPorts))
	for _, p := range newPorts {
		newMap[p.Port] = p
		if _, ok := oldMap[p.Port]; !ok {
			opened = append(opened, p)
		}
	}
	for _, p := range oldPorts {
		if _, ok := newMap[p.Port]; !ok {
			closed = append(closed, p)
		}
	}
	sort.Slice(opened, func(i, j int) bool { return opened[i].Port < opened[j].Port })
	sort.Slice(closed, func(i, j int) bool { return closed[i].Port < closed[j].Port })
	return opened, closed
}

func formatPortList(ports []model.PortInfo) string {
	parts := make([]string, 0, len(ports))
	for _, p := range ports {
		if p.Service != "" {
			parts = append(parts, fmt.Sprintf("%d/%s", p.Port, p.Service))
		} else {
			parts = append(parts, strconv.Itoa(p.Port))
		}
	}
	return strings.Join(parts, ", ")
}

func formatPortDetails(ports []model.PortInfo) string {
	parts := make([]string, 0, len(ports))
	for _, p := range ports {
		item := fmt.Sprintf("%d (%s)", p.Port, p.Service)
		if p.Banner != "" {
			item += " — " + p.Banner
		}
		parts = append(parts, item)
	}
	return strings.Join(parts, " | ")
}

func formatDeviceDetails(h model.Host) string {
	var parts []string
	if h.MAC != "" {
		parts = append(parts, "MAC: "+h.MAC)
	}
	if h.Vendor != "" {
		parts = append(parts, "廠商: "+h.Vendor)
	}
	if len(h.Ports) > 0 {
		parts = append(parts, "開放 Port: "+formatPortList(h.Ports))
	}
	return strings.Join(parts, " | ")
}

var alertSeq int64

func newAlert(t model.AlertType, h model.Host, title, msg, details string, nowMs int64) model.AlertEvent {
	alertSeq++
	return model.AlertEvent{
		ID:        fmt.Sprintf("%d-%d-%s", nowMs, alertSeq, string(t)),
		Type:      t,
		HostID:    h.ID,
		IP:        h.IP,
		MAC:       h.MAC,
		Hostname:  h.DisplayName(),
		Title:     title,
		Message:   msg,
		Details:   details,
		Timestamp: nowMs,
		Read:      false,
	}
}
