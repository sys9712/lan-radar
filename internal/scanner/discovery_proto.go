package scanner

import (
	"bufio"
	"context"
	"net"
	"strings"
	"sync"
	"time"
)

// ProtoDiscovery holds friendly metadata discovered via SSDP (UPnP) or mDNS (Bonjour).
type ProtoDiscovery struct {
	Hostname string
	Info     string
}

// DiscoverMDNSAndSSDP broadcasts lightweight SSDP M-SEARCH and mDNS queries on the LAN
// for a bounded duration (e.g. 900ms) to enrich friendly device names and models.
func DiscoverMDNSAndSSDP(ctx context.Context, duration time.Duration) map[string]ProtoDiscovery {
	if duration <= 0 {
		duration = 900 * time.Millisecond
	}
	res := make(map[string]ProtoDiscovery)
	var mu sync.Mutex
	var wg sync.WaitGroup

	merge := func(ip, hostname, info string) {
		if ip == "" {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		cur := res[ip]
		if cur.Hostname == "" && hostname != "" {
			cur.Hostname = hostname
		}
		if info != "" {
			if cur.Info == "" {
				cur.Info = info
			} else if !strings.Contains(cur.Info, info) && len(cur.Info) < 120 {
				cur.Info += " · " + info
			}
		}
		res[ip] = cur
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		discoverSSDP(ctx, duration, merge)
	}()
	go func() {
		defer wg.Done()
		discoverMDNS(ctx, duration, merge)
	}()

	wg.Wait()
	return res
}

func discoverSSDP(ctx context.Context, duration time.Duration, onFound func(ip, hostname, info string)) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return
	}
	defer conn.Close()

	mcastAddr := &net.UDPAddr{IP: net.ParseIP("239.255.255.250"), Port: 1900}
	req := "M-SEARCH * HTTP/1.1\r\n" +
		"HOST: 239.255.255.250:1900\r\n" +
		"MAN: \"ssdp:discover\"\r\n" +
		"MX: 1\r\n" +
		"ST: ssdp:all\r\n\r\n"

	_, _ = conn.WriteToUDP([]byte(req), mcastAddr)

	deadline := time.Now().Add(duration)
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 2048)

	for {
		if ctx.Err() != nil || time.Now().After(deadline) {
			return
		}
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		server, st := parseSSDPResponse(string(buf[:n]))
		info := server
		if info == "" {
			info = st
		}
		if info != "" {
			onFound(addr.IP.String(), "", "UPnP: "+info)
		}
	}
}

func parseSSDPResponse(raw string) (server, st string) {
	sc := bufio.NewScanner(strings.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "server:") {
			server = strings.TrimSpace(line[len("server:"):])
		} else if strings.HasPrefix(lower, "st:") {
			st = strings.TrimSpace(line[len("st:"):])
		}
	}
	if len(server) > 64 {
		server = server[:64]
	}
	return server, st
}

func discoverMDNS(ctx context.Context, duration time.Duration, onFound func(ip, hostname, info string)) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return
	}
	defer conn.Close()

	mcastAddr := &net.UDPAddr{IP: net.ParseIP("224.0.0.251"), Port: 5353}

	// Send DNS-SD PTR query for "_services._dns-sd._udp.local"
	query := buildMDNSQuery("_services._dns-sd._udp.local")
	_, _ = conn.WriteToUDP(query, mcastAddr)

	deadline := time.Now().Add(duration)
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 4096)

	for {
		if ctx.Err() != nil || time.Now().After(deadline) {
			return
		}
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		names := extractMDNSStrings(buf[:n])
		if len(names) == 0 {
			continue
		}
		var hostCandidate string
		var svcTags []string
		for _, nm := range names {
			lower := strings.ToLower(nm)
			if strings.HasSuffix(lower, ".local") && !strings.HasPrefix(lower, "_") {
				if hostCandidate == "" {
					hostCandidate = nm
				}
			} else if strings.HasPrefix(lower, "_") && (strings.Contains(lower, "._tcp") || strings.Contains(lower, "._udp")) {
				svcTags = append(svcTags, nm)
			}
		}
		info := ""
		if len(svcTags) > 0 {
			if len(svcTags) > 3 {
				svcTags = svcTags[:3]
			}
			info = "mDNS: " + strings.Join(svcTags, ", ")
		}
		onFound(addr.IP.String(), hostCandidate, info)
	}
}

func buildMDNSQuery(name string) []byte {
	pkt := []byte{
		0x00, 0x00, // ID
		0x00, 0x00, // Flags
		0x00, 0x01, // Questions: 1
		0x00, 0x00, // Answer RRs
		0x00, 0x00, // Authority RRs
		0x00, 0x00, // Additional RRs
	}
	for _, label := range strings.Split(name, ".") {
		if label == "" {
			continue
		}
		pkt = append(pkt, byte(len(label)))
		pkt = append(pkt, []byte(label)...)
	}
	pkt = append(pkt, 0x00)       // Root label
	pkt = append(pkt, 0x00, 0x0C) // Type PTR
	pkt = append(pkt, 0x00, 0x01) // Class IN
	return pkt
}

// extractMDNSStrings scans DNS labels in an mDNS packet for readable .local hostnames and service tags.
func extractMDNSStrings(pkt []byte) []string {
	if len(pkt) < 12 {
		return nil
	}
	seen := make(map[string]bool)
	var out []string

	// Simple safe scan of printable label chains starting after 12-byte DNS header.
	for i := 12; i < len(pkt)-2; i++ {
		name, nextIdx := readDNSName(pkt, i, 0)
		if name != "" && nextIdx > i {
			lower := strings.ToLower(name)
			if strings.HasSuffix(lower, ".local") && len(name) > 7 && len(name) < 96 && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

func readDNSName(pkt []byte, offset, depth int) (string, int) {
	if depth > 6 || offset >= len(pkt) {
		return "", offset
	}
	var labels []string
	cur := offset
	for cur < len(pkt) {
		l := int(pkt[cur])
		if l == 0 {
			cur++
			break
		}
		if (l & 0xC0) == 0xC0 {
			if cur+1 >= len(pkt) {
				return "", cur
			}
			ptr := ((l & 0x3F) << 8) | int(pkt[cur+1])
			rest, _ := readDNSName(pkt, ptr, depth+1)
			if rest != "" {
				labels = append(labels, rest)
			}
			cur += 2
			break
		}
		if l > 63 || cur+1+l > len(pkt) {
			return "", offset
		}
		seg := pkt[cur+1 : cur+1+l]
		for _, b := range seg {
			if b < 32 || b > 126 {
				return "", offset
			}
		}
		labels = append(labels, string(seg))
		cur += 1 + l
	}
	if len(labels) < 2 {
		return "", offset
	}
	return strings.Join(labels, "."), cur
}
