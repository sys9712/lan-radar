# LAN Radar — 跨平台內網網路掃描與狀態監控工具

**LAN Radar** 是一款採用 **Wails v3 (Go + React/TypeScript)** 打造的跨平台桌面 GUI 應用程式（支援 Windows / macOS / Linux），內建純 Go 非同步掃描引擎，**無需安裝 Nmap、無需管理員權限、Windows 免裝 Npcap**，開箱即可全面掌握內網主機狀態。

## 核心功能

- **自動網段偵測與主機探索**：自動偵測本機活躍網卡與 CIDR，透過系統 Ping + TCP 複合探測（突破阻擋 ICMP 的防火牆）、UDP ARP 強制喚醒、mDNS (Bonjour) / SSDP (UPnP) 與 NetBIOS 探索，取得 IP、MAC 位址、主機名稱、協定資訊與內建 OUI 網卡廠商。
- **設備種類自動推斷**：綜合閘道特徵、OUI 廠商、開放 Port、Banner 與 mDNS/SSDP 資訊，自動識別路由器、NAS、伺服器/VM、Windows、Mac、手機/平板、印表機、攝影機與 IoT 設備，並支援手動覆寫與類型篩選。
- **兩段式 Port 掃描與服務識別**：全網掃描自動對在線主機掃描 Top 25 常用 Port，抓取 HTTP 網頁 `<title>` 與 HTTPS TLS 憑證 CN / 到期日；點擊主機詳情可一鍵進行單機深度掃描（Top 100 或自訂區間），並可於「Port 與服務總覽」依埠號反查全內網服務。
- **網路地圖視覺化**：提供 **254 格 IP 網段佔用矩陣**（一眼看穿 `.1–.254` 空閒/佔用/高延遲/陌生設備）與 **互動式星狀拓撲圖** 一鍵切換。
- **網管快捷操作與診斷**：支援一鍵開啟 Web 管理頁、**Wake-on-LAN (WoL) 遠端開機**、單機 **每秒即時連續 Ping 診斷**，以及一鍵複製 SSH / RDP / SMB 連線指令。
- **系統列常駐與浮動監控小視窗**：支援原生系統列圖示（左鍵切換主視窗顯示，右鍵快速掃描／查看狀態／開啟浮動監控／結束程式），以及可置頂並記住位置的精簡浮動監控小視窗。
- **可信任白名單與變動告警**：以 MAC 為主鍵追蹤裝置與自訂備註，支援一鍵信任白名單與陌生設備高亮警示；定時自動掃描可偵測 `NEW_DEVICE`、`IP_CHANGED`、`HOST_OFFLINE`、`HOST_ONLINE`、`PORT_OPENED`、`PORT_CLOSED` 並透過程式內與 OS 原生桌面通知提醒。
- **報表匯出**：一鍵匯出 CSV / JSON 內網資產與狀態報表。

## Linux 安裝與執行期依賴

Wails v3 預設使用 **GTK4 + WebKitGTK 6.0**，部分發行版（例如 Linux Mint 27）預設未預裝 `libwebkitgtk-6.0-4`。

- **使用 `.deb` 安裝（建議）**：CI 建置產物（`lan-radar-linux-amd64`）內含自動偵測並宣告依賴的 `.deb` 套件，安裝時會自動補齊所需函式庫並註冊桌面捷徑與圖示：
  ```bash
  sudo apt update
  sudo apt install ./lan-radar_*_amd64.deb
  ```
- **直接執行免安裝執行檔**：若啟動時出現 `error while loading shared libraries: libwebkitgtk-6.0.so.4` 或 `libjavascriptcoregtk-6.0.so.1 => not found`，請先手動安裝執行期依賴：
  ```bash
  sudo apt update
  sudo apt install -y libwebkitgtk-6.0-4 libjavascriptcoregtk-6.0-1 libgtk-4-1 libsoup-3.0-0
  chmod +x ./lan-radar
  ./lan-radar
  ```

## 本機開發與建置

### 前置需求
- Go 1.26+
- Node.js 22+
- Wails v3 CLI：`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`
- Linux 需額外安裝：`sudo apt-get install libgtk-4-dev libwebkitgtk-6.0-dev pkg-config`

### 產生綁定與建置
```bash
# 重新產生前端 TypeScript bindings
wails3 generate bindings -ts -d frontend/bindings

# 建置前端
cd frontend && npm ci && npm run build && cd ..

# 建置正式執行檔（Linux / macOS）
go build -tags production -ldflags="-w -s" -o build/bin/lan-radar .

# Windows
go build -tags production -ldflags="-w -s -H windowsgui" -o build/bin/lan-radar.exe .
```

### 執行測試
```bash
go test -race -v ./...
cd frontend && npm test && npm run build
```
