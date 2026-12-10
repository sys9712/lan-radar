package toolbox

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/oui"
	"github.com/sys9712/lan-radar/internal/scanner"
)

// LocalVLANInterface describes a local OS-configured 802.1Q VLAN interface.
type LocalVLANInterface struct {
	Name   string   `json:"name"`
	VLANID int      `json:"vlanId"`
	Parent string   `json:"parent"`
	IPs    []string `json:"ips"`
	MAC    string   `json:"mac"`
	MTU    int      `json:"mtu"`
	Up     bool     `json:"up"`
}

// VLANReachability records the result of testing connectivity/isolation to a VLAN profile.
type VLANReachability struct {
	ProfileID string  `json:"profileId"`
	VLANID    int     `json:"vlanId"`
	Name      string  `json:"name"`
	CIDR      string  `json:"cidr"`
	Gateway   string  `json:"gateway"`
	Reachable bool    `json:"reachable"`
	RTTMs     float64 `json:"rttMs"`
	SameL2    bool    `json:"sameL2"`
	Status    string  `json:"status"` // "reachable" | "isolated" | "no_gateway"
	Note      string  `json:"note"`
}

var vlanNameRegex = regexp.MustCompile(`(?i)(?:^vlan(\d+)$|\.(\d+)$)`)

// DetectLocalVLANs inspects OS interfaces (and Linux /proc/net/vlan/config) for 802.1Q VLAN interfaces.
func DetectLocalVLANs() []LocalVLANInterface {
	procMap := make(map[string]struct {
		id     int
		parent string
	})
	if runtime.GOOS == "linux" {
		if f, err := os.Open("/proc/net/vlan/config"); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if !strings.Contains(line, "|") || strings.HasPrefix(line, "VLAN") || strings.HasPrefix(line, "Name") {
					continue
				}
				parts := strings.Split(line, "|")
				if len(parts) >= 3 {
					dev := strings.TrimSpace(parts[0])
					vid, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
					parent := strings.TrimSpace(parts[2])
					if dev != "" && vid > 0 {
						procMap[dev] = struct {
							id     int
							parent string
						}{id: vid, parent: parent}
					}
				}
			}
			_ = f.Close()
		}
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return []LocalVLANInterface{}
	}

	result := make([]LocalVLANInterface, 0)
	for _, iface := range ifaces {
		vid := 0
		parent := ""
		if pm, ok := procMap[iface.Name]; ok {
			vid = pm.id
			parent = pm.parent
		} else if m := vlanNameRegex.FindStringSubmatch(iface.Name); len(m) >= 3 {
			numStr := m[1]
			if numStr == "" {
				numStr = m[2]
			}
			vid, _ = strconv.Atoi(numStr)
			if dot := strings.LastIndex(iface.Name, "."); dot > 0 {
				parent = iface.Name[:dot]
			}
		}
		if vid <= 0 {
			continue
		}

		var ips []string
		if addrs, err := iface.Addrs(); err == nil {
			for _, a := range addrs {
				ips = append(ips, a.String())
			}
		}
		result = append(result, LocalVLANInterface{
			Name:   iface.Name,
			VLANID: vid,
			Parent: parent,
			IPs:    ips,
			MAC:    oui.NormalizeMAC(iface.HardwareAddr.String()),
			MTU:    iface.MTU,
			Up:     iface.Flags&net.FlagUp != 0,
		})
	}
	return result
}

// TestVLANReachability concurrently checks whether each VLAN profile's gateway is reachable or isolated.
func TestVLANReachability(ctx context.Context, profiles []model.VLANProfile) []VLANReachability {
	if len(profiles) == 0 {
		return []VLANReachability{}
	}

	// Collect local IPv4 subnets to identify SameL2 vs L3 routed VLANs.
	var localNets []*net.IPNet
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil {
						localNets = append(localNets, ipNet)
					}
				}
			}
		}
	}

	results := make([]VLANReachability, len(profiles))
	var wg sync.WaitGroup

	for i, p := range profiles {
		wg.Add(1)
		go func(idx int, prof model.VLANProfile) {
			defer wg.Done()
			gw := strings.TrimSpace(prof.Gateway)
			if gw == "" {
				if info, err := CalculateSubnet(prof.CIDR); err == nil {
					gw = info.FirstUsable
				}
			}
			gwIP := net.ParseIP(gw).To4()
			sameL2 := false
			if gwIP != nil {
				for _, ln := range localNets {
					if ln.Contains(gwIP) {
						sameL2 = true
						break
					}
				}
			}

			r := VLANReachability{
				ProfileID: prof.ID,
				VLANID:    prof.VLANID,
				Name:      prof.Name,
				CIDR:      prof.CIDR,
				Gateway:   gw,
				SameL2:    sameL2,
			}
			if gw == "" {
				r.Status = "no_gateway"
				r.Note = "未設定閘道 IP"
				results[idx] = r
				return
			}

			pr := scanner.PingHost(ctx, gw, 2, 900*time.Millisecond)
			if pr.Alive {
				r.Reachable = true
				r.RTTMs = pr.AvgMs
				r.Status = "reachable"
				if sameL2 {
					r.Note = fmt.Sprintf("同二層網段可達 (%.1f ms)", pr.AvgMs)
				} else {
					r.Note = fmt.Sprintf("跨 VLAN L3 路由可達 (%.1f ms)", pr.AvgMs)
				}
			} else if tcpAlive, rtt := scanner.TCPProbeAlive(ctx, gw, 450*time.Millisecond); tcpAlive {
				r.Reachable = true
				r.RTTMs = rtt
				r.Status = "reachable"
				r.Note = fmt.Sprintf("TCP 探測可達 (%.1f ms，ICMP 可能被擋)", rtt)
			} else {
				r.Reachable = false
				r.Status = "isolated"
				r.Note = "無法連通（已隔離 / 防火牆阻擋或無路由）"
			}
			results[idx] = r
		}(i, p)
	}

	wg.Wait()
	return results
}
