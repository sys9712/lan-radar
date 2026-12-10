package scanner

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
)

// RunTraceroute executes a zero-privilege cross-platform traceroute (max 15 hops) to ip.
func RunTraceroute(ctx context.Context, ip string) ([]model.TracerouteHop, error) {
	if net.ParseIP(strings.TrimSpace(ip)) == nil {
		return nil, fmt.Errorf("無效的 IP 位址: %q", ip)
	}

	cmdCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(cmdCtx, "tracert", "-d", "-h", "15", "-w", "800", ip)
	case "darwin":
		cmd = exec.CommandContext(cmdCtx, "traceroute", "-n", "-m", "15", "-w", "1", "-q", "1", ip)
	default:
		if path, err := exec.LookPath("traceroute"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-n", "-m", "15", "-w", "1", "-q", "1", ip)
		} else if path, err := exec.LookPath("tracepath"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-n", "-m", "15", ip)
		} else {
			return nil, fmt.Errorf("系統未安裝 traceroute 或 tracepath 工具")
		}
	}

	out, err := cmd.CombinedOutput()
	hops := ParseTracerouteOutput(string(out))
	if len(hops) == 0 && err != nil {
		return nil, fmt.Errorf("Traceroute 執行失敗: %w", err)
	}
	return hops, nil
}

var (
	hopLineRegex = regexp.MustCompile(`^\s*(\d+):?\s+(.+)$`)
	hopIPRegex   = regexp.MustCompile(`(\d{1,3}(?:\.\d{1,3}){3})`)
	hopRTTRegex  = regexp.MustCompile(`([<]?\s*[0-9]+(?:\.[0-9]+)?)\s*ms`)
)

// ParseTracerouteOutput parses Linux traceroute, tracepath, macOS traceroute, and Windows tracert outputs.
func ParseTracerouteOutput(output string) []model.TracerouteHop {
	var hops []model.TracerouteHop
	seen := make(map[int]bool)

	sc := bufio.NewScanner(strings.NewReader(output))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		m := hopLineRegex.FindStringSubmatch(line)
		if len(m) < 3 {
			continue
		}
		hopNum, err := strconv.Atoi(m[1])
		if err != nil || hopNum <= 0 || hopNum > 64 || seen[hopNum] {
			continue
		}
		rest := m[2]
		if strings.Contains(rest, "no reply") || (strings.Contains(rest, "*") && hopIPRegex.FindString(rest) == "") {
			seen[hopNum] = true
			hops = append(hops, model.TracerouteHop{
				Hop:     hopNum,
				Timeout: true,
			})
			continue
		}

		ip := hopIPRegex.FindString(rest)
		if ip == "" {
			continue
		}

		var rtt float64
		if rm := hopRTTRegex.FindStringSubmatch(rest); len(rm) >= 2 {
			valStr := strings.TrimSpace(strings.TrimPrefix(rm[1], "<"))
			if v, err := strconv.ParseFloat(valStr, 64); err == nil {
				if strings.HasPrefix(strings.TrimSpace(rm[1]), "<") && v == 1 {
					v = 0.5
				}
				rtt = round2(v)
			}
		}

		seen[hopNum] = true
		hops = append(hops, model.TracerouteHop{
			Hop:     hopNum,
			IP:      ip,
			RTTMs:   rtt,
			Timeout: false,
		})
	}
	return hops
}
