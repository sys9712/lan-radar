# LAN Radar — 跨平台內網網路掃描與狀態監控工具

**LAN Radar** 是一款採用 **Wails v2 (Go + React/TypeScript)** 打造的跨平台桌面 GUI 應用程式（支援 Windows / macOS / Linux），內建純 Go 非同步掃描引擎，**無需安裝 Nmap、無需管理員權限、Windows 免裝 Npcap**，開箱即可全面掌握內網主機狀態。

## 核心功能

- **自動網段偵測與主機探索**：自動偵測本機活躍網卡與 CIDR，透過系統 Ping + TCP 複合探測（突破阻擋 ICMP 的防火牆）與跨平台 ARP 表解析，取得 IP、MAC 位址、主機名稱（Reverse DNS + NetBIOS）與內建 OUI 網卡廠商。
- **兩段式 Port 掃描與服務識別**：全網掃描自動對在線主機掃描 Top 25 常用 Port 並進行輕量 Banner 識別；點擊主機詳情可一鍵對單機進行深度掃描（Top 100 或自訂 Port 區間），並於「Port 與服務總覽」依埠號反查全內網服務。
- **網路健康監控**：量測每台主機的平均 / 最小 / 最大 Ping 延遲 (ms) 與封包遺失率 (%)，並保留歷史取樣繪製即時延遲折線圖 (Sparkline)。
- **MAC 主鍵追蹤與變動告警**：以 MAC 為主鍵（無 MAC 時退回 IP），支援 DHCP 換 IP 保留裝置別名與備註；定時自動掃描可即時偵測 `NEW_DEVICE`、`IP_CHANGED`、`HOST_OFFLINE`、`HOST_ONLINE`、`PORT_OPENED`、`PORT_CLOSED`，並透過程式內告警與 OS 原生桌面通知提醒。
- **報表匯出**：一鍵匯出 CSV / JSON 內網資產與狀態報表。

## 本機開發與建置

### 前置需求
- Go 1.24+
- Node.js 22+
- Wails CLI：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Linux 需額外安裝：`sudo apt-get install libgtk-3-dev libwebkit2gtk-4.1-dev pkg-config`

### 啟動開發模式
```bash
wails dev
```

### 建置執行檔
```bash
# Windows / macOS
wails build

# Ubuntu 24.04 (WebKit2GTK 4.1)
wails build -tags webkit2_41
```

### 執行測試
```bash
go test -v ./internal/...
cd frontend && npm run build
```
