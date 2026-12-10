package wan

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sys9712/lan-radar/internal/scanner"
)

// Heartbeat represents the lightweight background WAN status check.
type Heartbeat struct {
	Online    bool    `json:"online"`
	Target    string  `json:"target"`
	RTTMs     float64 `json:"rttMs"`
	CheckedAt int64   `json:"checkedAt"`
}

// PublicIPInfo holds external IP and ISP metadata.
type PublicIPInfo struct {
	IP        string `json:"ip"`
	ISP       string `json:"isp"`
	Country   string `json:"country"`
	City      string `json:"city"`
	ASN       string `json:"asn"`
	CheckedAt int64  `json:"checkedAt"`
}

// HealthStep describes one step in the 3-second Quick Health Check.
type HealthStep struct {
	Name   string  `json:"name"`
	Target string  `json:"target"`
	OK     bool    `json:"ok"`
	RTTMs  float64 `json:"rttMs"`
	Detail string  `json:"detail"`
}

// HealthCheckResult aggregates all 5 stages with a plain-language diagnosis.
type HealthCheckResult struct {
	Status    string       `json:"status"` // "healthy" | "degraded" | "offline"
	Summary   string       `json:"summary"`
	Steps     []HealthStep `json:"steps"`
	CheckedAt int64        `json:"checkedAt"`
}

// PingSample is one streamed measurement for a target in multi-target WAN ping.
type PingSample struct {
	Target    string  `json:"target"`
	Seq       int     `json:"seq"`
	Alive     bool    `json:"alive"`
	RTTMs     float64 `json:"rttMs"`
	Timestamp int64   `json:"timestamp"`
}

// TracerouteHop represents one hop with optional reverse DNS hostname.
type TracerouteHop struct {
	Hop      int     `json:"hop"`
	IP       string  `json:"ip"`
	Hostname string  `json:"hostname"`
	RTTMs    float64 `json:"rttMs"`
	Timeout  bool    `json:"timeout"`
}

// DNSResult holds queried DNS records and resolution timing.
type DNSResult struct {
	Domain     string   `json:"domain"`
	RecordType string   `json:"recordType"`
	Server     string   `json:"server"`
	ElapsedMs  float64  `json:"elapsedMs"`
	Records    []string `json:"records"`
	Error      string   `json:"error,omitempty"`
}

// ProbeResult holds TCP, HTTP, and TLS probe diagnostics for an external endpoint.
type ProbeResult struct {
	Target       string  `json:"target"`
	Port         int     `json:"port"`
	Scheme       string  `json:"scheme"`
	Reachable    bool    `json:"reachable"`
	TCPMs        float64 `json:"tcpMs"`
	HTTPStatus   int     `json:"httpStatus,omitempty"`
	TTFBMs       float64 `json:"ttfbMs,omitempty"`
	HTTPTitle    string  `json:"httpTitle,omitempty"`
	TLSCN        string  `json:"tlsCn,omitempty"`
	TLSExpiresAt int64   `json:"tlsExpiresAt,omitempty"`
	TLSExpiring  bool    `json:"tlsExpiring,omitempty"`
	Error        string  `json:"error,omitempty"`
}

// CheckHeartbeat performs a lightweight WAN check against 1.1.1.1 (ICMP ping with TCP:443 fallback).
func CheckHeartbeat(ctx context.Context) Heartbeat {
	target := "1.1.1.1"
	now := time.Now().UnixMilli()

	pr := scanner.PingHost(ctx, target, 1, 1200*time.Millisecond)
	if pr.Alive {
		return Heartbeat{
			Online:    true,
			Target:    target,
			RTTMs:     pr.AvgMs,
			CheckedAt: now,
		}
	}

	// Fallback TCP dial to 1.1.1.1:443 in case ICMP is blocked outbound.
	start := time.Now()
	d := net.Dialer{Timeout: 1200 * time.Millisecond}
	conn, err := d.DialContext(ctx, "tcp", "1.1.1.1:443")
	if err == nil {
		_ = conn.Close()
		rtt := round2(float64(time.Since(start).Microseconds()) / 1000.0)
		return Heartbeat{
			Online:    true,
			Target:    target,
			RTTMs:     rtt,
			CheckedAt: now,
		}
	}

	return Heartbeat{
		Online:    false,
		Target:    target,
		RTTMs:     0,
		CheckedAt: now,
	}
}

// GetPublicIPInfo queries public IP, ISP, and location from ipwho.is.
func GetPublicIPInfo(ctx context.Context) (PublicIPInfo, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://ipwho.is/", nil)
	if err != nil {
		return PublicIPInfo{}, err
	}
	req.Header.Set("User-Agent", "LANRadar/4.0")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return PublicIPInfo{}, fmt.Errorf("無法取得公網 IP 資訊: %w", err)
	}
	defer resp.Body.Close()

	var payload struct {
		Success    bool   `json:"success"`
		IP         string `json:"ip"`
		Country    string `json:"country"`
		City       string `json:"city"`
		Connection struct {
			ASN int    `json:"asn"`
			ISP string `json:"isp"`
			Org string `json:"org"`
		} `json:"connection"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16384)).Decode(&payload); err != nil {
		return PublicIPInfo{}, err
	}
	if !payload.Success || payload.IP == "" {
		return PublicIPInfo{}, fmt.Errorf("公網 IP 服務回傳異常")
	}
	isp := payload.Connection.ISP
	if isp == "" {
		isp = payload.Connection.Org
	}
	asn := ""
	if payload.Connection.ASN > 0 {
		asn = fmt.Sprintf("AS%d", payload.Connection.ASN)
	}
	return PublicIPInfo{
		IP:        payload.IP,
		ISP:       isp,
		Country:   payload.Country,
		City:      payload.City,
		ASN:       asn,
		CheckedAt: time.Now().UnixMilli(),
	}, nil
}

// RunHealthCheck executes a parallel 5-stage diagnostic (Gateway -> ISP -> Global -> DNS -> HTTPS).
func RunHealthCheck(ctx context.Context, gatewayIP string) HealthCheckResult {
	steps := make([]HealthStep, 5)
	var wg sync.WaitGroup

	// Step 0: Local Gateway
	wg.Add(1)
	go func() {
		defer wg.Done()
		gw := strings.TrimSpace(gatewayIP)
		if gw == "" {
			steps[0] = HealthStep{Name: "內網閘道器", Target: "未偵測", OK: true, Detail: "略過（未指定閘道）"}
			return
		}
		pr := scanner.PingHost(ctx, gw, 2, 800*time.Millisecond)
		if pr.Alive {
			steps[0] = HealthStep{Name: "內網閘道器", Target: gw, OK: true, RTTMs: pr.AvgMs, Detail: fmt.Sprintf("連線正常 (%.1f ms)", pr.AvgMs)}
		} else {
			steps[0] = HealthStep{Name: "內網閘道器", Target: gw, OK: false, Detail: "無法回應 Ping"}
		}
	}()

	// Step 1: Taiwan ISP Benchmark (HiNet 168.95.1.1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		pr := scanner.PingHost(ctx, "168.95.1.1", 2, 1200*time.Millisecond)
		if pr.Alive {
			steps[1] = HealthStep{Name: "ISP 骨幹基準", Target: "168.95.1.1", OK: true, RTTMs: pr.AvgMs, Detail: fmt.Sprintf("回應 %.1f ms", pr.AvgMs)}
		} else {
			steps[1] = HealthStep{Name: "ISP 骨幹基準", Target: "168.95.1.1", OK: false, Detail: "逾時無回應"}
		}
	}()

	// Step 2: Global Benchmark (Cloudflare 1.1.1.1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		hb := CheckHeartbeat(ctx)
		if hb.Online {
			steps[2] = HealthStep{Name: "國際節點基準", Target: "1.1.1.1", OK: true, RTTMs: hb.RTTMs, Detail: fmt.Sprintf("回應 %.1f ms", hb.RTTMs)}
		} else {
			steps[2] = HealthStep{Name: "國際節點基準", Target: "1.1.1.1", OK: false, Detail: "無法連線"}
		}
	}()

	// Step 3: DNS Resolution
	wg.Add(1)
	go func() {
		defer wg.Done()
		dnsRes := LookupDNS(ctx, "google.com", "A", "")
		if dnsRes.Error == "" && len(dnsRes.Records) > 0 {
			steps[3] = HealthStep{
				Name:   "DNS 網域解析",
				Target: "google.com",
				OK:     true,
				RTTMs:  dnsRes.ElapsedMs,
				Detail: fmt.Sprintf("解析成功 (%s, %.1f ms)", dnsRes.Records[0], dnsRes.ElapsedMs),
			}
		} else {
			steps[3] = HealthStep{Name: "DNS 網域解析", Target: "google.com", OK: false, Detail: "DNS 解析失敗"}
		}
	}()

	// Step 4: HTTPS Connectivity
	wg.Add(1)
	go func() {
		defer wg.Done()
		pr := ProbeEndpoint(ctx, "https://www.google.com", 443)
		if pr.Reachable && pr.HTTPStatus > 0 {
			steps[4] = HealthStep{
				Name:   "HTTPS 外網連線",
				Target: "www.google.com:443",
				OK:     true,
				RTTMs:  pr.TTFBMs,
				Detail: fmt.Sprintf("HTTP %d (TTFB %.0f ms)", pr.HTTPStatus, pr.TTFBMs),
			}
		} else {
			steps[4] = HealthStep{Name: "HTTPS 外網連線", Target: "www.google.com:443", OK: false, Detail: "HTTPS 連線失敗"}
		}
	}()

	wg.Wait()
	status, summary := EvaluateHealthStatus(steps)
	return HealthCheckResult{
		Status:    status,
		Summary:   summary,
		Steps:     steps,
		CheckedAt: time.Now().UnixMilli(),
	}
}

// EvaluateHealthStatus produces a concise Traditional Chinese root-cause diagnosis from the 5 health steps.
func EvaluateHealthStatus(steps []HealthStep) (status, summary string) {
	if len(steps) < 5 {
		return "degraded", "健檢資料不完整"
	}
	gwOK := steps[0].OK
	ispOK := steps[1].OK
	globalOK := steps[2].OK
	dnsOK := steps[3].OK
	httpsOK := steps[4].OK

	if !gwOK && !ispOK && !globalOK {
		return "offline", "內網閘道器與外網皆無法回應 — 請檢查本機網卡、Wi-Fi 連線或路由器電源。"
	}
	if gwOK && !ispOK && !globalOK {
		return "offline", "內網閘道正常，但所有外網節點逾時 — 疑似 ISP 斷線、數據機異常或路由器撥號中斷。"
	}
	if (ispOK || globalOK) && !dnsOK {
		return "degraded", "外網 IP 可通，但 DNS 網域解析失敗 — 建議將系統 DNS 改為 1.1.1.1 或 8.8.8.8。"
	}
	if dnsOK && !httpsOK {
		return "degraded", "外網 IP 與 DNS 正常，但 HTTPS 連線受阻 — 疑似防火牆、代理伺服器 (Proxy) 或憑證攔截。"
	}
	if !ispOK || !globalOK {
		return "degraded", "外網可連線，但部分基準節點逾時或高延遲 — 國際或 ISP 路由可能有抖動。"
	}
	if steps[2].RTTMs >= 120 || steps[0].RTTMs >= 30 {
		return "degraded", "內網與外網皆可連線，但延遲偏高 — 建議使用多目標 Ping 檢查是否為區網壅塞或 ISP 尖峰。"
	}
	return "healthy", "內網閘道、ISP、國際節點、DNS 與 HTTPS 連線皆運作正常。"
}

// RunExternalTraceroute traces up to 30 hops to a domain or IPv4 target and enriches reverse DNS.
func RunExternalTraceroute(ctx context.Context, target string) ([]TracerouteHop, error) {
	t := strings.TrimSpace(target)
	if t == "" {
		return nil, fmt.Errorf("請輸入目標網域或 IP 位址")
	}

	resolvedIP := t
	if net.ParseIP(t) == nil {
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", t)
		if err != nil || len(ips) == 0 {
			return nil, fmt.Errorf("無法解析目標網域 %q: %v", t, err)
		}
		resolvedIP = ips[0].String()
	}

	cmdCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(cmdCtx, "tracert", "-d", "-h", "30", "-w", "900", resolvedIP)
	case "darwin":
		cmd = exec.CommandContext(cmdCtx, "traceroute", "-n", "-m", "30", "-w", "1", "-q", "1", resolvedIP)
	default:
		if path, err := exec.LookPath("traceroute"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-n", "-m", "30", "-w", "1", "-q", "1", resolvedIP)
		} else if path, err := exec.LookPath("tracepath"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-n", "-m", "30", resolvedIP)
		} else {
			return nil, fmt.Errorf("系統未安裝 traceroute 或 tracepath")
		}
	}

	out, err := cmd.CombinedOutput()
	rawHops := scanner.ParseTracerouteOutput(string(out))
	if len(rawHops) == 0 && err != nil {
		return nil, fmt.Errorf("Traceroute 執行失敗: %w", err)
	}

	hops := make([]TracerouteHop, len(rawHops))
	var wg sync.WaitGroup
	for i, rh := range rawHops {
		hops[i] = TracerouteHop{
			Hop:     rh.Hop,
			IP:      rh.IP,
			RTTMs:   rh.RTTMs,
			Timeout: rh.Timeout,
		}
		if !rh.Timeout && rh.IP != "" {
			wg.Add(1)
			go func(idx int, hopIP string) {
				defer wg.Done()
				rdnsCtx, cancel := context.WithTimeout(ctx, 450*time.Millisecond)
				defer cancel()
				if names, err := net.DefaultResolver.LookupAddr(rdnsCtx, hopIP); err == nil && len(names) > 0 {
					hops[idx].Hostname = strings.TrimSuffix(names[0], ".")
				}
			}(i, rh.IP)
		}
	}
	wg.Wait()
	return hops, nil
}

// LookupDNS queries DNS records (A, AAAA, CNAME, MX, NS, TXT) using the system resolver or a specified DNS server.
func LookupDNS(ctx context.Context, domain, recordType, dnsServer string) DNSResult {
	d := strings.TrimSpace(domain)
	d = strings.TrimPrefix(strings.TrimPrefix(d, "https://"), "http://")
	if slash := strings.Index(d, "/"); slash > 0 {
		d = d[:slash]
	}
	rt := strings.ToUpper(strings.TrimSpace(recordType))
	if rt == "" {
		rt = "A"
	}
	srv := strings.TrimSpace(dnsServer)
	displaySrv := srv
	if displaySrv == "" {
		displaySrv = "系統預設 DNS"
	}

	if d == "" {
		return DNSResult{Domain: d, RecordType: rt, Server: displaySrv, Error: "請輸入要查詢的網域名稱"}
	}

	resolver := net.DefaultResolver
	if srv != "" {
		addr := srv
		if !strings.Contains(addr, ":") {
			addr += ":53"
		}
		resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				dialer := net.Dialer{Timeout: 3 * time.Second}
				return dialer.DialContext(ctx, "udp", addr)
			},
		}
	}

	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	start := time.Now()
	var records []string
	var err error

	switch rt {
	case "A":
		var ips []net.IP
		ips, err = resolver.LookupIP(qCtx, "ip4", d)
		for _, ip := range ips {
			records = append(records, ip.String())
		}
	case "AAAA":
		var ips []net.IP
		ips, err = resolver.LookupIP(qCtx, "ip6", d)
		for _, ip := range ips {
			records = append(records, ip.String())
		}
	case "CNAME":
		var cname string
		cname, err = resolver.LookupCNAME(qCtx, d)
		if err == nil && cname != "" {
			records = append(records, strings.TrimSuffix(cname, "."))
		}
	case "MX":
		var mxs []*net.MX
		mxs, err = resolver.LookupMX(qCtx, d)
		for _, mx := range mxs {
			records = append(records, fmt.Sprintf("%d %s", mx.Pref, strings.TrimSuffix(mx.Host, ".")))
		}
	case "NS":
		var nss []*net.NS
		nss, err = resolver.LookupNS(qCtx, d)
		for _, ns := range nss {
			records = append(records, strings.TrimSuffix(ns.Host, "."))
		}
	case "TXT":
		records, err = resolver.LookupTXT(qCtx, d)
	default:
		err = fmt.Errorf("不支援的紀錄類型: %s", rt)
	}

	elapsed := round2(float64(time.Since(start).Microseconds()) / 1000.0)
	res := DNSResult{
		Domain:     d,
		RecordType: rt,
		Server:     displaySrv,
		ElapsedMs:  elapsed,
		Records:    records,
	}
	if res.Records == nil {
		res.Records = []string{}
	}
	if err != nil {
		res.Error = err.Error()
	}
	return res
}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// ProbeEndpoint tests TCP handshake latency, HTTP status/TTFB/title, and TLS certificate metadata.
func ProbeEndpoint(ctx context.Context, rawTarget string, port int) ProbeResult {
	t := strings.TrimSpace(rawTarget)
	if t == "" {
		return ProbeResult{Error: "請輸入目標主機、IP 或網址"}
	}

	scheme := "tcp"
	host := t
	path := "/"

	if strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
		if u, err := url.Parse(t); err == nil && u.Hostname() != "" {
			scheme = u.Scheme
			host = u.Hostname()
			if u.RequestURI() != "" {
				path = u.RequestURI()
			}
			if u.Port() != "" {
				if p, err := strconv.Atoi(u.Port()); err == nil {
					port = p
				}
			} else if scheme == "https" {
				port = 443
			} else {
				port = 80
			}
		}
	} else if strings.Contains(t, ":") {
		if h, pStr, err := net.SplitHostPort(t); err == nil {
			host = h
			if p, err := strconv.Atoi(pStr); err == nil {
				port = p
			}
		}
	}

	if port <= 0 {
		port = 443
	}
	if scheme == "tcp" {
		if port == 443 || port == 8443 {
			scheme = "https"
		} else if port == 80 || port == 8080 {
			scheme = "http"
		}
	}

	res := ProbeResult{
		Target: host,
		Port:   port,
		Scheme: scheme,
	}

	// 1. Measure raw TCP handshake
	dialer := net.Dialer{Timeout: 4 * time.Second}
	tcpStart := time.Now()
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		res.Error = fmt.Sprintf("TCP 連線失敗: %v", err)
		return res
	}
	res.TCPMs = round2(float64(time.Since(tcpStart).Microseconds()) / 1000.0)
	res.Reachable = true
	_ = conn.Close()

	// 2. If HTTP/HTTPS, measure TTFB, status, <title>, and TLS certificate
	if scheme == "http" || scheme == "https" {
		reqURL := fmt.Sprintf("%s://%s:%d%s", scheme, host, port, path)
		if (scheme == "http" && port == 80) || (scheme == "https" && port == 443) {
			reqURL = fmt.Sprintf("%s://%s%s", scheme, host, path)
		}

		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		client := &http.Client{
			Transport: tr,
			Timeout:   6 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		}

		httpStart := time.Now()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err == nil {
			req.Header.Set("User-Agent", "LANRadar/4.0")
			resp, err := client.Do(req)
			if err != nil {
				res.Error = fmt.Sprintf("HTTP/TLS 請求失敗: %v", err)
			} else {
				defer resp.Body.Close()
				res.TTFBMs = round2(float64(time.Since(httpStart).Microseconds()) / 1000.0)
				res.HTTPStatus = resp.StatusCode

				if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
					leaf := resp.TLS.PeerCertificates[0]
					cn := leaf.Subject.CommonName
					if cn == "" && len(leaf.DNSNames) > 0 {
						cn = leaf.DNSNames[0]
					}
					res.TLSCN = cn
					res.TLSExpiresAt = leaf.NotAfter.UnixMilli()
					res.TLSExpiring = time.Until(leaf.NotAfter) < 30*24*time.Hour
				}

				bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 16384))
				if m := titleRe.FindStringSubmatch(string(bodyBytes)); len(m) >= 2 {
					title := strings.Join(strings.Fields(m[1]), " ")
					if len(title) > 72 {
						title = title[:72] + "..."
					}
					res.HTTPTitle = title
				}
			}
		}
	}

	return res
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
