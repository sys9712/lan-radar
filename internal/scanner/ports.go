package scanner

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
)

// Top25Ports are the default common LAN service ports scanned automatically on online hosts.
var Top25Ports = []int{
	21, 22, 23, 25, 53, 80, 110, 135, 139, 143,
	443, 445, 548, 631, 993, 995, 1433, 3306, 3389,
	5000, 5432, 5900, 6379, 8080, 8443,
}

// Top100Ports are used for deep single-host scans or thorough subnet scans.
var Top100Ports = []int{
	20, 21, 22, 23, 25, 53, 67, 68, 69, 80,
	81, 88, 110, 111, 123, 135, 137, 138, 139, 143,
	161, 179, 389, 443, 445, 465, 500, 514, 515, 548,
	554, 587, 631, 636, 873, 990, 993, 995, 1080, 1194,
	1433, 1521, 1723, 1883, 2049, 2181, 2375, 2376, 3000, 3128,
	3268, 3306, 3389, 3690, 4000, 4200, 4443, 4500, 5000, 5001,
	5060, 5173, 5353, 5432, 5672, 5900, 5901, 5985, 5986, 6000,
	6379, 6443, 7000, 7001, 7070, 7443, 8000, 8006, 8008, 8080,
	8081, 8088, 8096, 8123, 8200, 8443, 8888, 9000, 9090, 9100,
	9200, 9443, 10000, 11211, 25565, 27017, 32400, 49152, 51820, 62078,
}

// SensitivePorts are management or unencrypted ports highlighted with a subtle warning indicator.
var SensitivePorts = map[int]bool{
	21:    true, // FTP
	23:    true, // Telnet
	135:   true, // MS-RPC
	139:   true, // NetBIOS
	445:   true, // SMB
	2375:  true, // Unencrypted Docker API
	3389:  true, // RDP
	5900:  true, // VNC
	6379:  true, // Redis
	27017: true, // MongoDB
}

// ServiceNames maps well-known TCP ports to short human-readable service labels.
var ServiceNames = map[int]string{
	20:    "FTP-Data",
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	81:    "HTTP-Alt",
	88:    "Kerberos",
	110:   "POP3",
	111:   "RPCBind",
	135:   "MS-RPC",
	139:   "NetBIOS",
	143:   "IMAP",
	389:   "LDAP",
	443:   "HTTPS",
	445:   "SMB",
	465:   "SMTPS",
	514:   "Syslog",
	515:   "LPD",
	548:   "AFP",
	554:   "RTSP",
	587:   "Submission",
	631:   "IPP/CUPS",
	636:   "LDAPS",
	873:   "Rsync",
	993:   "IMAPS",
	995:   "POP3S",
	1080:  "SOCKS",
	1194:  "OpenVPN",
	1433:  "MSSQL",
	1521:  "Oracle",
	1883:  "MQTT",
	2049:  "NFS",
	2375:  "Docker",
	2376:  "Docker-TLS",
	3000:  "Dev-HTTP",
	3128:  "Squid",
	3306:  "MySQL",
	3389:  "RDP",
	5000:  "DSM/HTTP",
	5001:  "DSM-HTTPS",
	5173:  "Vite",
	5432:  "PostgreSQL",
	5672:  "RabbitMQ",
	5900:  "VNC",
	5985:  "WinRM",
	6379:  "Redis",
	6443:  "K8s-API",
	8000:  "HTTP-Alt",
	8006:  "Proxmox",
	8080:  "HTTP-Proxy",
	8096:  "Jellyfin",
	8123:  "HomeAssist",
	8443:  "HTTPS-Alt",
	8888:  "HTTP-Alt",
	9000:  "Portainer",
	9090:  "Prometheus",
	9100:  "Printer-RAW",
	9200:  "Elastic",
	11211: "Memcached",
	25565: "Minecraft",
	27017: "MongoDB",
	32400: "Plex",
	62078: "iOS-Sync",
}

// ResolvePorts returns the target port list based on preset ("top25", "top100", "custom").
func ResolvePorts(preset, customSpec string) ([]int, error) {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "", "top25":
		out := make([]int, len(Top25Ports))
		copy(out, Top25Ports)
		return out, nil
	case "top100":
		out := make([]int, len(Top100Ports))
		copy(out, Top100Ports)
		return out, nil
	case "custom":
		return ParsePortSpec(customSpec)
	default:
		return ParsePortSpec(preset)
	}
}

// ParsePortSpec parses comma-separated ports and ranges (e.g. "22,80,443,8000-8010").
func ParsePortSpec(spec string) ([]int, error) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return nil, fmt.Errorf("port specification cannot be empty")
	}
	seen := make(map[int]bool)
	var ports []int

	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil || start < 1 || end > 65535 || end < start {
				return nil, fmt.Errorf("invalid port range %q", part)
			}
			for p := start; p <= end; p++ {
				if !seen[p] {
					seen[p] = true
					ports = append(ports, p)
				}
			}
		} else {
			p, err := strconv.Atoi(part)
			if err != nil || p < 1 || p > 65535 {
				return nil, fmt.Errorf("invalid port %q", part)
			}
			if !seen[p] {
				seen[p] = true
				ports = append(ports, p)
			}
		}
	}
	if len(ports) == 0 {
		return nil, fmt.Errorf("no valid ports specified")
	}
	if len(ports) > 4096 {
		return nil, fmt.Errorf("too many ports (%d); maximum is 4096 per scan", len(ports))
	}
	sort.Ints(ports)
	return ports, nil
}

// ScanHostPorts concurrently checks TCP ports on ip and grabs lightweight service banners.
func ScanHostPorts(ctx context.Context, ip string, ports []int, concurrency int, timeout time.Duration) []model.PortInfo {
	if len(ports) == 0 {
		return nil
	}
	if concurrency <= 0 {
		concurrency = 32
	}
	if concurrency > len(ports) {
		concurrency = len(ports)
	}
	if timeout <= 0 {
		timeout = 600 * time.Millisecond
	}

	jobs := make(chan int, len(ports))
	for _, p := range ports {
		jobs <- p
	}
	close(jobs)

	var (
		mu      sync.Mutex
		results []model.PortInfo
		wg      sync.WaitGroup
	)

	dialer := &net.Dialer{Timeout: timeout}

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range jobs {
				if ctx.Err() != nil {
					return
				}
				addr := net.JoinHostPort(ip, strconv.Itoa(port))
				conn, err := dialer.DialContext(ctx, "tcp", addr)
				if err != nil {
					continue
				}
				banner := grabBanner(conn, ip, port, timeout)
				_ = conn.Close()

				svc := ServiceNames[port]
				if svc == "" {
					svc = inferServiceFromBanner(banner)
				}
				if svc == "" {
					svc = "TCP"
				}
				risk := "normal"
				if SensitivePorts[port] {
					risk = "sensitive"
				}

				mu.Lock()
				results = append(results, model.PortInfo{
					Port:     port,
					Protocol: "tcp",
					Service:  svc,
					Banner:   banner,
					Risk:     risk,
					LastSeen: model.NowUnixMs(),
				})
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	sort.Slice(results, func(i, j int) bool {
		return results[i].Port < results[j].Port
	})
	return results
}

func grabBanner(conn net.Conn, ip string, port int, timeout time.Duration) string {
	readTimeout := timeout
	if readTimeout > 450*time.Millisecond {
		readTimeout = 450 * time.Millisecond
	}
	_ = conn.SetDeadline(time.Now().Add(readTimeout))

	// For HTTP-like ports, send a minimal HEAD request to elicit Server / status line.
	switch port {
	case 80, 81, 3000, 5000, 5173, 8000, 8080, 8081, 8096, 8123, 8888, 9000, 9090:
		req := fmt.Sprintf("HEAD / HTTP/1.0\r\nHost: %s\r\nUser-Agent: LAN-Radar/1.0\r\n\r\n", ip)
		_, _ = conn.Write([]byte(req))
		reader := bufio.NewReader(conn)
		var statusLine, serverHdr string
		for i := 0; i < 12; i++ {
			line, err := reader.ReadString('\n')
			if err != nil {
				break
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if i == 0 && strings.HasPrefix(line, "HTTP/") {
				statusLine = line
			}
			if strings.HasPrefix(strings.ToLower(line), "server:") {
				serverHdr = strings.TrimSpace(line[len("server:"):])
			}
		}
		if serverHdr != "" {
			return sanitizeBanner(serverHdr)
		}
		if statusLine != "" {
			return sanitizeBanner(statusLine)
		}
		return ""
	}

	// Passive greeting read for SSH, FTP, SMTP, POP3, IMAP, VNC, MySQL, Redis, etc.
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return ""
	}
	return sanitizeBanner(string(buf[:n]))
}

func sanitizeBanner(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r == '\r' || r == '\n' {
			break
		}
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if len(out) > 80 {
		out = out[:80] + "..."
	}
	return out
}

func inferServiceFromBanner(banner string) string {
	upper := strings.ToUpper(banner)
	switch {
	case strings.HasPrefix(upper, "SSH-"):
		return "SSH"
	case strings.HasPrefix(upper, "HTTP/"):
		return "HTTP"
	case strings.HasPrefix(upper, "RFB "):
		return "VNC"
	case strings.Contains(upper, "FTP"):
		return "FTP"
	case strings.Contains(upper, "SMTP"):
		return "SMTP"
	case strings.Contains(upper, "REDIS"):
		return "Redis"
	default:
		return ""
	}
}
