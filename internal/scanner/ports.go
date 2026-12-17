package scanner

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"regexp"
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

// ScanHostPorts concurrently checks TCP ports on ip and grabs service banners, HTTP titles, and TLS certs.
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

				info := model.PortInfo{
					Port:     port,
					Protocol: "tcp",
					LastSeen: model.NowUnixMs(),
				}

				if isHTTPSPort(port) {
					_ = conn.Close()
					cn, expAt, expiring, title := probeTLSAndHTTP(ip, port, timeout)
					info.TLSCN = cn
					info.TLSExpiresAt = expAt
					info.TLSExpiring = expiring
					info.HTTPTitle = title
					if title != "" {
						info.Banner = title
					} else if cn != "" {
						info.Banner = "TLS CN=" + cn
					}
				} else if isHTTPPort(port) {
					banner, title := grabHTTPBannerAndTitle(conn, ip, timeout)
					_ = conn.Close()
					info.Banner = banner
					info.HTTPTitle = title
					if title != "" && banner == "" {
						info.Banner = title
					}
				} else {
					info.Banner = grabPassiveBanner(conn, timeout)
					_ = conn.Close()
				}

				svc := ServiceNames[port]
				if svc == "" {
					svc = inferServiceFromBanner(info.Banner)
				}
				if svc == "" {
					svc = "TCP"
				}
				info.Service = svc

				if SensitivePorts[port] {
					info.Risk = "sensitive"
				} else {
					info.Risk = "normal"
				}

				mu.Lock()
				results = append(results, info)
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

func isHTTPPort(port int) bool {
	switch port {
	case 80, 81, 3000, 5000, 5173, 8000, 8008, 8080, 8081, 8088, 8096, 8123, 8888, 9000, 9090:
		return true
	default:
		return false
	}
}

func isHTTPSPort(port int) bool {
	switch port {
	case 443, 4443, 5001, 6443, 7443, 8006, 8443, 9443:
		return true
	default:
		return false
	}
}

var htmlTitleRegex = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// ExtractHTMLTitle extracts and sanitizes the HTML <title> tag with UTF-8 safe truncation.
func ExtractHTMLTitle(body string) string {
	m := htmlTitleRegex.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	title := strings.Join(strings.Fields(m[1]), " ")
	title = strings.ReplaceAll(title, "&amp;", "&")
	title = strings.ReplaceAll(title, "&nbsp;", " ")
	return truncateRunes(sanitizeBanner(title), 72)
}

func grabHTTPBannerAndTitle(conn net.Conn, ip string, timeout time.Duration) (banner, title string) {
	readTimeout := timeout
	if readTimeout > 650*time.Millisecond {
		readTimeout = 650 * time.Millisecond
	}
	_ = conn.SetDeadline(time.Now().Add(readTimeout))

	req := fmt.Sprintf("GET / HTTP/1.0\r\nHost: %s\r\nUser-Agent: LAN-Radar/2.0\r\nConnection: close\r\n\r\n", ip)
	_, _ = conn.Write([]byte(req))

	raw, _ := io.ReadAll(io.LimitReader(conn, 8192))
	if len(raw) == 0 {
		return "", ""
	}
	text := string(raw)

	var statusLine, serverHdr string
	sc := bufio.NewScanner(strings.NewReader(text))
	for i := 0; i < 20 && sc.Scan(); i++ {
		line := strings.TrimSpace(sc.Text())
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

	title = ExtractHTMLTitle(text)
	if serverHdr != "" {
		banner = sanitizeBanner(serverHdr)
	} else if statusLine != "" {
		banner = sanitizeBanner(statusLine)
	}
	return banner, title
}

func probeTLSAndHTTP(ip string, port int, timeout time.Duration) (cn string, expiresAt int64, expiring bool, title string) {
	dialTimeout := timeout
	if dialTimeout > 750*time.Millisecond {
		dialTimeout = 750 * time.Millisecond
	}
	dialer := &net.Dialer{Timeout: dialTimeout}
	tlsConn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(ip, strconv.Itoa(port)), &tls.Config{
		InsecureSkipVerify: true, // Local LAN self-signed certs are common
	})
	if err != nil {
		return "", 0, false, ""
	}
	defer tlsConn.Close()

	state := tlsConn.ConnectionState()
	if len(state.PeerCertificates) > 0 {
		leaf := state.PeerCertificates[0]
		cn = sanitizeBanner(leaf.Subject.CommonName)
		if cn == "" && len(leaf.DNSNames) > 0 {
			cn = sanitizeBanner(leaf.DNSNames[0])
		}
		expiresAt = leaf.NotAfter.UnixMilli()
		expiring = time.Until(leaf.NotAfter) < 30*24*time.Hour
	}

	_, title = grabHTTPBannerAndTitle(tlsConn, ip, dialTimeout)
	return cn, expiresAt, expiring, title
}

func grabPassiveBanner(conn net.Conn, timeout time.Duration) string {
	readTimeout := timeout
	if readTimeout > 450*time.Millisecond {
		readTimeout = 450 * time.Millisecond
	}
	_ = conn.SetDeadline(time.Now().Add(readTimeout))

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
		if r >= 32 {
			b.WriteRune(r)
		}
	}
	return truncateRunes(strings.TrimSpace(b.String()), 84)
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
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
