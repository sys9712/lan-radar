package toolbox

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/wan"
)

// GenerateDiagnosticReport compiles a clean Markdown troubleshooting bundle for tickets/escalation.
func GenerateDiagnosticReport(
	ctx context.Context,
	hosts []model.Host,
	alerts []model.AlertEvent,
	vlans []model.VLANProfile,
	wanHb wan.Heartbeat,
) string {
	var b strings.Builder
	now := time.Now().Format("2006-01-02 15:04:05 MST")

	b.WriteString("# LAN Radar 網路排障診斷報告\n\n")
	fmt.Fprintf(&b, "- **產出時間**：%s\n", now)
	fmt.Fprintf(&b, "- **作業系統**：%s / %s\n", runtime.GOOS, runtime.GOARCH)
	if wanHb.CheckedAt > 0 {
		status := "斷線"
		if wanHb.Online {
			status = fmt.Sprintf("正常 (%.1f ms @ %s)", wanHb.RTTMs, wanHb.Target)
		}
		fmt.Fprintf(&b, "- **外網狀態**：%s\n", status)
	}

	onlineCount := 0
	untrustedCount := 0
	for _, h := range hosts {
		if h.Online {
			onlineCount++
		}
		if !h.Trusted {
			untrustedCount++
		}
	}
	fmt.Fprintf(&b, "- **內網主機統計**：在線 %d / 總已知 %d 台（未信任陌生設備：%d 台）\n\n", onlineCount, len(hosts), untrustedCount)

	// 1. Local Interfaces
	b.WriteString("## 1. 本機網路介面\n\n")
	b.WriteString("| 網卡 | 狀態 | IPv4 | MAC | MTU | VLAN |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | ---: | ---: |\n")
	for _, iface := range GetLocalInterfacesDetail() {
		if iface.Loopback {
			continue
		}
		st := "DOWN"
		if iface.Up {
			st = "UP"
		}
		vlanStr := "—"
		if iface.VLANID > 0 {
			vlanStr = fmt.Sprintf("VLAN %d", iface.VLANID)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %s |\n",
			iface.Name, st, strings.Join(iface.IPv4, ", "), iface.MAC, iface.MTU, vlanStr)
	}
	b.WriteString("\n")

	// 2. VLAN Profiles
	if len(vlans) > 0 {
		b.WriteString("## 2. 已設定 VLAN 清單\n\n")
		b.WriteString("| VLAN ID | 名稱 | CIDR | 閘道 |\n")
		b.WriteString("| ---: | :--- | :--- | :--- |\n")
		for _, v := range vlans {
			fmt.Fprintf(&b, "| %d | %s | `%s` | `%s` |\n", v.VLANID, v.Name, v.CIDR, v.Gateway)
		}
		b.WriteString("\n")
	}

	// 3. Routing Table
	if routes, err := GetRoutingTable(ctx); err == nil && len(routes) > 0 {
		b.WriteString("## 3. 本機系統路由表（前 15 筆）\n\n")
		b.WriteString("| 目的地 | 閘道 | 網卡 | Metric |\n")
		b.WriteString("| :--- | :--- | :--- | :--- |\n")
		limit := len(routes)
		if limit > 15 {
			limit = 15
		}
		for _, r := range routes[:limit] {
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", r.Destination, r.Gateway, r.Interface, r.Metric)
		}
		b.WriteString("\n")
	}

	// 4. Online LAN Hosts Summary
	if len(hosts) > 0 {
		b.WriteString("## 4. 在線內網主機摘要\n\n")
		b.WriteString("| IP | 種類 | 名稱 | MAC | 廠商 | 延遲 | 開放 Port |\n")
		b.WriteString("| :--- | :--- | :--- | :--- | :--- | ---: | :--- |\n")
		for _, h := range hosts {
			if !h.Online {
				continue
			}
			var ps []string
			for _, p := range h.Ports {
				ps = append(ps, fmt.Sprintf("%d/%s", p.Port, p.Service))
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | `%s` | %s | %.1f ms | %s |\n",
				h.IP, h.EffectiveDeviceType(), h.DisplayName(), h.MAC, h.Vendor, h.RTTMs, strings.Join(ps, ", "))
		}
		b.WriteString("\n")
	}

	// 5. Recent Alerts
	if len(alerts) > 0 {
		b.WriteString("## 5. 近期異動告警（最新 10 筆）\n\n")
		limit := len(alerts)
		if limit > 10 {
			limit = 10
		}
		for _, a := range alerts[:limit] {
			ts := time.UnixMilli(a.Timestamp).Format("01/02 15:04:05")
			fmt.Fprintf(&b, "- `[%s]` **%s** — %s\n", ts, a.Title, a.Message)
		}
		b.WriteString("\n")
	}

	return b.String()
}
