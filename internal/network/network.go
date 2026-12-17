package network

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/oui"
)

const MaxScanHosts = 1024

// ListInterfaces returns active, non-loopback IPv4 network interfaces with their CIDRs.
func ListInterfaces() ([]model.NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	defaultIP := detectOutboundIP()
	var results []model.NetworkInterface

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			ones, bits := ipNet.Mask.Size()
			if bits != 32 || ones < 8 {
				continue
			}
			// Clamp very large subnets (/16 etc.) to /24 around local IP as the default scan CIDR
			scanOnes := ones
			scanMask := ipNet.Mask
			if scanOnes < 22 {
				scanOnes = 24
				scanMask = net.CIDRMask(24, 32)
			}
			networkIP := ip4.Mask(scanMask)
			cidr := fmt.Sprintf("%s/%d", networkIP.String(), scanOnes)

			results = append(results, model.NetworkInterface{
				Name:      iface.Name,
				IP:        ip4.String(),
				CIDR:      cidr,
				Subnet:    ipNet.String(),
				MAC:       oui.NormalizeMAC(iface.HardwareAddr.String()),
				IsDefault: ip4.String() == defaultIP,
			})
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].IsDefault != results[j].IsDefault {
			return results[i].IsDefault
		}
		return results[i].Name < results[j].Name
	})

	return results, nil
}

func detectOutboundIP() string {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return ""
	}
	return localAddr.IP.String()
}

// ParseTargetIPs expands a CIDR (192.168.1.0/24), IP range (192.168.1.1-192.168.1.50 or 192.168.1.1-50),
// or single IP into a slice of IPv4 strings.
func ParseTargetIPs(target string) ([]string, error) {
	t := strings.TrimSpace(target)
	if t == "" {
		return nil, fmt.Errorf("target CIDR or IP range cannot be empty")
	}

	// Case 1: CIDR notation
	if strings.Contains(t, "/") {
		ip, ipNet, err := net.ParseCIDR(t)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", t, err)
		}
		ip4 := ip.To4()
		if ip4 == nil {
			return nil, fmt.Errorf("only IPv4 CIDR is supported: %q", t)
		}
		ones, bits := ipNet.Mask.Size()
		if bits != 32 {
			return nil, fmt.Errorf("invalid IPv4 mask in %q", t)
		}
		if ones == 32 {
			return []string{ip4.String()}, nil
		}
		hostCount := (uint64(1) << uint(32-ones)) - 2
		if ones == 31 {
			hostCount = 2
		}
		if hostCount > MaxScanHosts {
			return nil, fmt.Errorf("subnet %q has %d hosts (max supported per scan is %d; use /22 or smaller)", t, hostCount, MaxScanHosts)
		}
		start := uint64(binary.BigEndian.Uint32(ipNet.IP.To4()))
		ips := make([]string, 0, int(hostCount))
		first := start + 1
		last := start + (uint64(1) << uint(32-ones)) - 2
		if ones == 31 {
			first = start
			last = start + 1
		}
		for curr := first; curr <= last; curr++ {
			b := make([]byte, 4)
			binary.BigEndian.PutUint32(b, uint32(curr))
			ips = append(ips, net.IP(b).String())
		}
		return ips, nil
	}

	// Case 2: Range notation (192.168.1.1-192.168.1.50 or 192.168.1.1-50)
	if strings.Contains(t, "-") {
		parts := strings.SplitN(t, "-", 2)
		startIP := net.ParseIP(strings.TrimSpace(parts[0])).To4()
		if startIP == nil {
			return nil, fmt.Errorf("invalid start IP in range %q", t)
		}
		right := strings.TrimSpace(parts[1])
		var endIP net.IP
		if strings.Contains(right, ".") {
			endIP = net.ParseIP(right).To4()
		} else {
			lastOctet, err := strconv.Atoi(right)
			if err == nil && lastOctet >= 0 && lastOctet <= 255 {
				endIP = net.IPv4(startIP[0], startIP[1], startIP[2], byte(lastOctet)).To4()
			}
		}
		if endIP == nil {
			return nil, fmt.Errorf("invalid end IP in range %q", t)
		}
		startNum := uint64(binary.BigEndian.Uint32(startIP))
		endNum := uint64(binary.BigEndian.Uint32(endIP))
		if endNum < startNum {
			return nil, fmt.Errorf("end IP must be >= start IP in %q", t)
		}
		count := endNum - startNum + 1
		if count > MaxScanHosts {
			return nil, fmt.Errorf("range %q contains %d IPs (max %d)", t, count, MaxScanHosts)
		}
		ips := make([]string, 0, int(count))
		for curr := startNum; curr <= endNum; curr++ {
			b := make([]byte, 4)
			binary.BigEndian.PutUint32(b, uint32(curr))
			ips = append(ips, net.IP(b).String())
		}
		return ips, nil
	}

	// Case 3: Single IP
	ip4 := net.ParseIP(t).To4()
	if ip4 == nil {
		return nil, fmt.Errorf("invalid IPv4 address %q", t)
	}
	return []string{ip4.String()}, nil
}

// ReadARPTable returns a map of IPv4 -> normalized MAC from the OS ARP cache.
func ReadARPTable() map[string]string {
	result := make(map[string]string)

	// On Linux, /proc/net/arp is fast and requires no subprocess.
	if runtime.GOOS == "linux" {
		if m, err := readLinuxProcARP(); err == nil && len(m) > 0 {
			return m
		}
	}

	// Cross-platform fallback: parse `arp -a` output.
	out, err := exec.Command("arp", "-a").CombinedOutput()
	if err != nil {
		return result
	}
	return ParseARPOutput(string(out))
}

func readLinuxProcARP() (map[string]string, error) {
	f, err := os.Open("/proc/net/arp")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	res := make(map[string]string)
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		ip := fields[0]
		mac := oui.NormalizeMAC(fields[3])
		if net.ParseIP(ip) != nil && mac != "" {
			res[ip] = mac
		}
	}
	return res, scanner.Err()
}

var (
	arpIPRegex  = regexp.MustCompile(`(\d{1,3}(?:\.\d{1,3}){3})`)
	arpMACRegex = regexp.MustCompile(`(?i)([0-9a-f]{1,2}[:-]){5}[0-9a-f]{1,2}`)
)

// ParseARPOutput parses `arp -a` output from Windows, macOS, or Linux.
func ParseARPOutput(output string) map[string]string {
	res := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		ip := arpIPRegex.FindString(line)
		macRaw := arpMACRegex.FindString(line)
		if ip == "" || macRaw == "" {
			continue
		}
		if net.ParseIP(ip).To4() == nil {
			continue
		}
		if mac := oui.NormalizeMAC(macRaw); mac != "" {
			res[ip] = mac
		}
	}
	return res
}

// CompareIP compares two IPv4 strings numerically for table sorting.
func CompareIP(a, b string) int {
	ipa := net.ParseIP(a).To4()
	ipb := net.ParseIP(b).To4()
	if ipa == nil || ipb == nil {
		return strings.Compare(a, b)
	}
	na := binary.BigEndian.Uint32(ipa)
	nb := binary.BigEndian.Uint32(ipb)
	if na < nb {
		return -1
	}
	if na > nb {
		return 1
	}
	return 0
}

// WakeARP sends lightweight UDP datagrams to discovered IPs to trigger OS kernel ARP resolution
// so the ARP cache is freshly populated before calling ReadARPTable.
func WakeARP(ips []string) {
	if len(ips) == 0 {
		return
	}
	done := make(chan struct{}, len(ips))
	for _, ip := range ips {
		go func(targetIP string) {
			defer func() { done <- struct{}{} }()
			conn, err := net.Dial("udp4", net.JoinHostPort(targetIP, "9"))
			if err == nil {
				_, _ = conn.Write([]byte{0})
				_ = conn.Close()
			}
		}(ip)
	}
	for range ips {
		<-done
	}
}
