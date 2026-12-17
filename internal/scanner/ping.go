package scanner

import (
	"context"
	"math"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PingResult holds aggregated latency and packet loss telemetry for one host.
type PingResult struct {
	Alive   bool
	AvgMs   float64
	MinMs   float64
	MaxMs   float64
	LossPct float64
}

var (
	// Matches "time=1.23 ms", "time<1ms", "時間=1ms", "時間<1ms", "time=0.456ms"
	rttRegex = regexp.MustCompile(`(?i)(?:time|時間|时间|temps|zeit)\s*([=<])\s*([0-9]+(?:\.[0-9]+)?)\s*m?s`)
	// Matches "0% packet loss", "0% loss", "(0% 遺失)", "(0% 丢失)"
	lossRegex = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)%\s*(?:packet\s+loss|loss|遺失|丢失|perte|verlust)`)
)

// PingHost runs the zero-privilege OS ping utility with `count` probes and parses RTT + loss.
func PingHost(ctx context.Context, ip string, count int, timeout time.Duration) PingResult {
	ip = strings.TrimSpace(ip)
	if ip == "" || strings.HasPrefix(ip, "-") || strings.ContainsAny(ip, " \t\r\n") {
		return PingResult{Alive: false, LossPct: 100}
	}
	if count <= 0 {
		count = 2
	}
	if timeout <= 0 {
		timeout = 700 * time.Millisecond
	}

	timeoutMs := int(timeout.Milliseconds())
	if timeoutMs < 200 {
		timeoutMs = 200
	}
	timeoutSec := int(math.Ceil(timeout.Seconds()))
	if timeoutSec < 1 {
		timeoutSec = 1
	}

	var args []string
	switch runtime.GOOS {
	case "windows":
		args = []string{"-n", strconv.Itoa(count), "-w", strconv.Itoa(timeoutMs), ip}
	case "darwin":
		// macOS: -c count, -W waittime in ms, -i 0.2 interval
		args = []string{"-c", strconv.Itoa(count), "-W", strconv.Itoa(timeoutMs), "-i", "0.2", ip}
	default:
		// Linux iputils-ping: -c count, -W timeout in seconds, -i 0.2 interval
		args = []string{"-c", strconv.Itoa(count), "-W", strconv.Itoa(timeoutSec), "-i", "0.2", ip}
	}

	cmdTimeout := time.Duration(count)*timeout + 1500*time.Millisecond
	cmdCtx, cancel := context.WithTimeout(ctx, cmdTimeout)
	defer cancel()

	out, _ := exec.CommandContext(cmdCtx, "ping", args...).CombinedOutput()
	return ParsePingOutput(string(out), count)
}

// ParsePingOutput extracts RTT stats and packet loss from cross-platform ping output.
func ParsePingOutput(output string, expectedCount int) PingResult {
	matches := rttRegex.FindAllStringSubmatch(output, -1)
	if len(matches) == 0 {
		return PingResult{Alive: false, LossPct: 100}
	}

	var sum, minVal, maxVal float64
	minVal = math.MaxFloat64
	for _, m := range matches {
		val, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			continue
		}
		if m[1] == "<" && val == 1 {
			val = 0.5
		}
		sum += val
		if val < minVal {
			minVal = val
		}
		if val > maxVal {
			maxVal = val
		}
	}
	received := len(matches)
	avg := sum / float64(received)

	lossPct := 0.0
	if lm := lossRegex.FindStringSubmatch(output); len(lm) >= 2 {
		if parsed, err := strconv.ParseFloat(lm[1], 64); err == nil {
			lossPct = parsed
		}
	} else if expectedCount > 0 && received < expectedCount {
		lossPct = float64(expectedCount-received) / float64(expectedCount) * 100
	}

	return PingResult{
		Alive:   true,
		AvgMs:   round2(avg),
		MinMs:   round2(minVal),
		MaxMs:   round2(maxVal),
		LossPct: round2(lossPct),
	}
}

// fallbackProbePorts are checked via TCP connect when ICMP Ping is blocked by host firewalls.
var fallbackProbePorts = []int{80, 443, 445, 22, 3389, 5353}

// TCPProbeAlive attempts fast concurrent TCP connects to detect firewalled hosts that drop ICMP.
func TCPProbeAlive(ctx context.Context, ip string, timeout time.Duration) (bool, float64) {
	if timeout <= 0 {
		timeout = 350 * time.Millisecond
	}
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var (
		once    sync.Once
		alive   bool
		bestRTT float64
		wg      sync.WaitGroup
	)
	dialer := &net.Dialer{Timeout: timeout}

	for _, port := range fallbackProbePorts {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			start := time.Now()
			conn, err := dialer.DialContext(probeCtx, "tcp", net.JoinHostPort(ip, strconv.Itoa(p)))
			elapsed := float64(time.Since(start).Microseconds()) / 1000.0
			if err == nil {
				_ = conn.Close()
				once.Do(func() {
					alive = true
					bestRTT = round2(elapsed)
					cancel()
				})
				return
			}
			// A TCP RST ("connection refused") also proves the host is alive!
			if strings.Contains(strings.ToLower(err.Error()), "refused") {
				once.Do(func() {
					alive = true
					bestRTT = round2(elapsed)
					cancel()
				})
			}
		}(port)
	}
	wg.Wait()
	return alive, bestRTT
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
