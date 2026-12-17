package toolbox

import (
	"bufio"
	"context"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sys9712/lan-radar/internal/network"
	"github.com/sys9712/lan-radar/internal/oui"
)

// InterfaceDetail describes a local network interface with IPv4/IPv6, MAC, MTU, and VLAN tag.
type InterfaceDetail struct {
	Name     string   `json:"name"`
	Up       bool     `json:"up"`
	Loopback bool     `json:"loopback"`
	MTU      int      `json:"mtu"`
	MAC      string   `json:"mac"`
	IPv4     []string `json:"ipv4"`
	IPv6     []string `json:"ipv6"`
	Flags    string   `json:"flags"`
	VLANID   int      `json:"vlanId"`
}

// RouteEntry represents one row of the OS routing table.
type RouteEntry struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      string `json:"metric"`
	Raw         string `json:"raw"`
}

// ARPEntry represents one IP->MAC mapping from the OS ARP cache with OUI vendor.
type ARPEntry struct {
	IP     string `json:"ip"`
	MAC    string `json:"mac"`
	Vendor string `json:"vendor"`
}

// ListeningPort represents a local listening TCP or UDP port.
type ListeningPort struct {
	Protocol  string `json:"protocol"`
	LocalAddr string `json:"localAddr"`
	Port      int    `json:"port"`
	Process   string `json:"process"`
}

// GetLocalInterfacesDetail lists all local interfaces with full telemetry.
func GetLocalInterfacesDetail() []InterfaceDetail {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []InterfaceDetail{}
	}
	vlanMap := make(map[string]int)
	for _, v := range DetectLocalVLANs() {
		vlanMap[v.Name] = v.VLANID
	}

	out := make([]InterfaceDetail, 0, len(ifaces))
	for _, iface := range ifaces {
		var v4, v6 []string
		if addrs, err := iface.Addrs(); err == nil {
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				if ipNet.IP.To4() != nil {
					v4 = append(v4, ipNet.String())
				} else {
					v6 = append(v6, ipNet.String())
				}
			}
		}
		if v4 == nil {
			v4 = []string{}
		}
		if v6 == nil {
			v6 = []string{}
		}
		out = append(out, InterfaceDetail{
			Name:     iface.Name,
			Up:       iface.Flags&net.FlagUp != 0,
			Loopback: iface.Flags&net.FlagLoopback != 0,
			MTU:      iface.MTU,
			MAC:      oui.NormalizeMAC(iface.HardwareAddr.String()),
			IPv4:     v4,
			IPv6:     v6,
			Flags:    iface.Flags.String(),
			VLANID:   vlanMap[iface.Name],
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Up != out[j].Up {
			return out[i].Up
		}
		if out[i].Loopback != out[j].Loopback {
			return !out[i].Loopback
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// GetARPTableEntries reads the OS ARP cache and enriches OUI vendor names.
func GetARPTableEntries() []ARPEntry {
	raw := network.ReadARPTable()
	entries := make([]ARPEntry, 0, len(raw))
	for ip, mac := range raw {
		entries = append(entries, ARPEntry{
			IP:     ip,
			MAC:    mac,
			Vendor: oui.Lookup(mac),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return network.CompareIP(entries[i].IP, entries[j].IP) < 0
	})
	return entries
}

// GetRoutingTable retrieves and parses the OS IPv4 routing table.
func GetRoutingTable(ctx context.Context) ([]RouteEntry, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(cmdCtx, "route", "print", "-4")
	case "darwin":
		cmd = exec.CommandContext(cmdCtx, "netstat", "-rn", "-f", "inet")
	default:
		if path, err := exec.LookPath("ip"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-4", "route", "show")
		} else {
			cmd = exec.CommandContext(cmdCtx, "route", "-n")
		}
	}

	out, err := cmd.CombinedOutput()
	entries := ParseRoutingTable(string(out), runtime.GOOS)
	if len(entries) == 0 && err != nil {
		return []RouteEntry{}, err
	}
	return entries, nil
}

// ParseRoutingTable parses Linux `ip route`, macOS `netstat -rn`, and Windows `route print` outputs.
func ParseRoutingTable(output, goos string) []RouteEntry {
	entries := make([]RouteEntry, 0)
	sc := bufio.NewScanner(strings.NewReader(output))

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		if goos == "linux" && !strings.HasPrefix(line, "Kernel") && !strings.HasPrefix(line, "Destination") {
			fields := strings.Fields(line)
			// Handle `route -n` fallback: Destination Gateway Genmask Flags Metric Ref Use Iface
			if len(fields) >= 8 && net.ParseIP(fields[0]) != nil && net.ParseIP(fields[1]) != nil && net.ParseIP(fields[2]) != nil {
				dest := fields[0] + " / " + fields[2]
				if fields[0] == "0.0.0.0" && fields[2] == "0.0.0.0" {
					dest = "default"
				}
				gw := fields[1]
				if gw == "0.0.0.0" {
					gw = "直連 (On-link)"
				}
				entries = append(entries, RouteEntry{
					Destination: dest,
					Gateway:     gw,
					Interface:   fields[7],
					Metric:      fields[4],
					Raw:         line,
				})
				continue
			}
			if len(fields) >= 3 && (fields[0] == "default" || strings.Contains(fields[0], ".") || strings.Contains(fields[0], "/")) {
				r := RouteEntry{Destination: fields[0], Raw: line}
				for i := 1; i < len(fields)-1; i++ {
					switch fields[i] {
					case "via":
						r.Gateway = fields[i+1]
					case "dev":
						r.Interface = fields[i+1]
					case "metric":
						r.Metric = fields[i+1]
					}
				}
				if r.Gateway == "" {
					r.Gateway = "直連 (On-link)"
				}
				entries = append(entries, r)
				continue
			}
		}

		if goos == "darwin" {
			fields := strings.Fields(line)
			if len(fields) >= 4 && (fields[0] == "default" || (fields[0][0] >= '0' && fields[0][0] <= '9')) {
				entries = append(entries, RouteEntry{
					Destination: fields[0],
					Gateway:     fields[1],
					Interface:   fields[3],
					Raw:         line,
				})
			}
			continue
		}

		if goos == "windows" {
			fields := strings.Fields(line)
			if len(fields) >= 5 && net.ParseIP(fields[0]) != nil && net.ParseIP(fields[1]) != nil {
				entries = append(entries, RouteEntry{
					Destination: fields[0] + " / " + fields[1],
					Gateway:     fields[2],
					Interface:   fields[3],
					Metric:      fields[4],
					Raw:         line,
				})
			}
		}
	}
	return entries
}

// GetLocalListeningPorts lists local listening TCP/UDP ports on the current machine.
func GetLocalListeningPorts(ctx context.Context) ([]ListeningPort, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(cmdCtx, "netstat", "-ano")
	case "darwin":
		cmd = exec.CommandContext(cmdCtx, "netstat", "-anv")
	default:
		if path, err := exec.LookPath("ss"); err == nil {
			cmd = exec.CommandContext(cmdCtx, path, "-tulnp")
		} else {
			cmd = exec.CommandContext(cmdCtx, "netstat", "-tulnp")
		}
	}

	out, err := cmd.CombinedOutput()
	ports := ParseListeningPorts(string(out))
	if len(ports) == 0 && err != nil {
		return []ListeningPort{}, err
	}
	return ports, nil
}

var (
	ssProcRegex   = regexp.MustCompile(`users:\(\("([^"]+)"`)
	addrPortRe    = regexp.MustCompile(`^(.+):(\d+)$`)
	macAddrPortRe = regexp.MustCompile(`^(\*|\d{1,3}(?:\.\d{1,3}){3}|[0-9a-fA-F:]+(?:%[^.\s]+)?)\.(\d+)$`)
)

// ParseListeningPorts parses `ss -tulnp` and `netstat` outputs into ListeningPort entries.
func ParseListeningPorts(output string) []ListeningPort {
	seen := make(map[string]bool)
	ports := make([]ListeningPort, 0)

	sc := bufio.NewScanner(strings.NewReader(output))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if !strings.HasPrefix(lower, "tcp") && !strings.HasPrefix(lower, "udp") {
			continue
		}
		// Keep LISTEN / UNCONN rows (or UDP rows)
		if strings.HasPrefix(lower, "tcp") && !strings.Contains(lower, "listen") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		proto := strings.ToUpper(fields[0])
		if strings.HasPrefix(proto, "TCP") {
			proto = "TCP"
		} else if strings.HasPrefix(proto, "UDP") {
			proto = "UDP"
		}

		var localAddr string
		var portNum int
		for _, f := range fields[1:] {
			m := addrPortRe.FindStringSubmatch(f)
			if len(m) != 3 {
				m = macAddrPortRe.FindStringSubmatch(f)
			}
			if len(m) == 3 {
				if p, err := strconv.Atoi(m[2]); err == nil && p > 0 && p <= 65535 {
					localAddr = m[1]
					portNum = p
					break
				}
			}
		}
		if portNum == 0 {
			continue
		}

		proc := ""
		if pm := ssProcRegex.FindStringSubmatch(line); len(pm) >= 2 {
			proc = pm[1]
		} else if last := fields[len(fields)-1]; strings.Contains(last, "/") || isNumeric(last) {
			if isNumeric(last) {
				proc = "PID " + last
			} else {
				proc = last
			}
		}

		key := proto + "|" + localAddr + "|" + strconv.Itoa(portNum)
		if seen[key] {
			continue
		}
		seen[key] = true
		ports = append(ports, ListeningPort{
			Protocol:  proto,
			LocalAddr: localAddr,
			Port:      portNum,
			Process:   proc,
		})
	}

	sort.Slice(ports, func(i, j int) bool {
		if ports[i].Port != ports[j].Port {
			return ports[i].Port < ports[j].Port
		}
		return ports[i].Protocol < ports[j].Protocol
	})
	return ports
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
