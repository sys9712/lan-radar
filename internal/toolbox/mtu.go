package toolbox

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// MTUStep records one binary-search probe attempt during Path MTU discovery.
type MTUStep struct {
	PayloadSize int  `json:"payloadSize"`
	MTUSize     int  `json:"mtuSize"`
	Success     bool `json:"success"`
}

// MTUResult holds the discovered optimal Path MTU and probe history.
type MTUResult struct {
	Target         string    `json:"target"`
	MaxPayload     int       `json:"maxPayload"`
	OptimalMTU     int       `json:"optimalMtu"`
	Steps          []MTUStep `json:"steps"`
	Recommendation string    `json:"recommendation"`
	Error          string    `json:"error,omitempty"`
}

// SpeedTestResult holds pure-Go external download speed measurement results.
type SpeedTestResult struct {
	URL       string  `json:"url"`
	Bytes     int64   `json:"bytes"`
	ElapsedMs float64 `json:"elapsedMs"`
	Mbps      float64 `json:"mbps"`
	TTFBMs    float64 `json:"ttfbMs"`
	Error     string  `json:"error,omitempty"`
}

// ProbePathMTU uses Don't-Fragment (DF) ping binary search to find the maximum non-fragmented MTU (576..1500).
func ProbePathMTU(ctx context.Context, target string) MTUResult {
	t := strings.TrimSpace(target)
	if t == "" {
		t = "1.1.1.1"
	}

	resolved := t
	if net.ParseIP(t) == nil {
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", t)
		if err != nil || len(ips) == 0 {
			return MTUResult{Target: t, Error: fmt.Sprintf("無法解析目標 %q", t)}
		}
		resolved = ips[0].String()
	}

	// Standard Ethernet MTU = 1500 => ICMP payload max = 1472 (1500 - 20 IP - 8 ICMP)
	const minPayload = 548
	const maxPayload = 1472

	var steps []MTUStep
	// Quick check: if 1472 succeeds immediately, optimal MTU is 1500.
	if pingDF(ctx, resolved, maxPayload) {
		steps = append(steps, MTUStep{PayloadSize: maxPayload, MTUSize: 1500, Success: true})
		return MTUResult{
			Target:         t,
			MaxPayload:     maxPayload,
			OptimalMTU:     1500,
			Steps:          steps,
			Recommendation: "標準乙太網路 MTU 1500 完全通暢，無封包分片問題。",
		}
	}
	steps = append(steps, MTUStep{PayloadSize: maxPayload, MTUSize: 1500, Success: false})

	if !pingDF(ctx, resolved, minPayload) {
		steps = append(steps, MTUStep{PayloadSize: minPayload, MTUSize: 576, Success: false})
		return MTUResult{
			Target: t,
			Steps:  steps,
			Error:  "目標無法回應最小 DF Ping（可能阻擋 ICMP 或網路不通）",
		}
	}
	steps = append(steps, MTUStep{PayloadSize: minPayload, MTUSize: 576, Success: true})

	low := minPayload
	high := maxPayload - 1
	best := minPayload

	for low <= high {
		mid := (low + high) / 2
		ok := pingDF(ctx, resolved, mid)
		steps = append(steps, MTUStep{PayloadSize: mid, MTUSize: mid + 28, Success: ok})
		if ok {
			best = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	optMTU := best + 28
	rec := fmt.Sprintf("建議將 VPN / PPPoE / 網卡 MTU 設為 %d（最大無分片 Payload = %d bytes）。", optMTU, best)
	if optMTU == 1492 {
		rec = "偵測到 PPPoE 標準 MTU 1492，運作正常。"
	}

	return MTUResult{
		Target:         t,
		MaxPayload:     best,
		OptimalMTU:     optMTU,
		Steps:          steps,
		Recommendation: rec,
	}
}

func pingDF(ctx context.Context, ip string, payloadSize int) bool {
	cmdCtx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
	defer cancel()

	var args []string
	switch runtime.GOOS {
	case "windows":
		args = []string{"-n", "1", "-f", "-l", strconv.Itoa(payloadSize), "-w", "1000", ip}
	case "darwin":
		args = []string{"-c", "1", "-D", "-s", strconv.Itoa(payloadSize), "-W", "1000", ip}
	default:
		args = []string{"-c", "1", "-M", "do", "-s", strconv.Itoa(payloadSize), "-W", "1", ip}
	}

	err := exec.CommandContext(cmdCtx, "ping", args...).Run()
	return err == nil
}

// RunDownloadSpeedTest measures external download throughput in Mbps using Cloudflare's public endpoint.
func RunDownloadSpeedTest(ctx context.Context, sizeMB int) SpeedTestResult {
	if sizeMB <= 0 {
		sizeMB = 10
	}
	if sizeMB > 50 {
		sizeMB = 50
	}
	bytesCount := sizeMB * 1000 * 1000
	url := fmt.Sprintf("https://speed.cloudflare.com/__down?bytes=%d", bytesCount)
	return RunDownloadSpeedTestURL(ctx, url)
}

// RunDownloadSpeedTestURL measures HTTP download speed against a specific URL.
func RunDownloadSpeedTestURL(ctx context.Context, targetURL string) SpeedTestResult {
	reqCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return SpeedTestResult{URL: targetURL, Error: err.Error()}
	}
	req.Header.Set("User-Agent", "LANRadar/5.0")

	client := &http.Client{Timeout: 25 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return SpeedTestResult{URL: targetURL, Error: fmt.Sprintf("測速連線失敗: %v", err)}
	}
	defer resp.Body.Close()

	ttfbMs := float64(time.Since(start).Microseconds()) / 1000.0
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SpeedTestResult{URL: targetURL, TTFBMs: round2(ttfbMs), Error: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}

	dlStart := time.Now()
	n, err := io.Copy(io.Discard, resp.Body)
	elapsedSec := time.Since(dlStart).Seconds()
	if err != nil && n == 0 {
		return SpeedTestResult{URL: targetURL, Error: fmt.Sprintf("下載中斷: %v", err)}
	}
	if elapsedSec <= 0 {
		elapsedSec = 0.001
	}

	mbps := (float64(n) * 8.0) / elapsedSec / 1_000_000.0
	return SpeedTestResult{
		URL:       targetURL,
		Bytes:     n,
		ElapsedMs: round2(elapsedSec * 1000.0),
		Mbps:      round2(mbps),
		TTFBMs:    round2(ttfbMs),
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
