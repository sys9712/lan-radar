package scanner

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/network"
	"github.com/sys9712/lan-radar/internal/oui"
)

// ProgressFunc receives live scan progress updates.
type ProgressFunc func(progress model.ScanProgress)

// HostFoundFunc receives each host immediately as it is discovered during Phase 1.
type HostFoundFunc func(host model.Host)

// Engine orchestrates two-stage asynchronous LAN discovery and port scanning.
type Engine struct{}

// NewEngine creates a new LAN scanner engine.
func NewEngine() *Engine {
	return &Engine{}
}

// ScanSubnet executes Phase 1 (host discovery + latency + ARP/MAC + hostname)
// followed by Phase 2 (concurrent port scan + banner grabbing on discovered online hosts).
func (e *Engine) ScanSubnet(ctx context.Context, cfg model.ScanConfig, onProgress ProgressFunc, onHostFound HostFoundFunc) ([]model.Host, error) {
	ips, err := network.ParseTargetIPs(cfg.CIDR)
	if err != nil {
		return nil, err
	}

	ports, err := ResolvePorts(cfg.PortPreset, cfg.CustomPorts)
	if err != nil {
		return nil, err
	}

	concurrency := cfg.Concurrency
	if concurrency <= 0 {
		concurrency = 64
	}
	if concurrency > 128 {
		concurrency = 128
	}

	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 800 * time.Millisecond
	}

	emit := func(p model.ScanProgress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	// Build local NIC map so the scanning machine itself always has MAC/IP populated.
	localMACByIP := make(map[string]string)
	if ifaces, err := network.ListInterfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.MAC != "" {
				localMACByIP[iface.IP] = iface.MAC
			}
		}
	}

	// Phase 1: Host Discovery (0% -> 60%) + concurrent mDNS/SSDP discovery
	totalIPs := len(ips)
	emit(model.ScanProgress{
		Scanning: true,
		Phase:    "discovering",
		Current:  0,
		Total:    totalIPs,
		Percent:  0,
		Message:  fmt.Sprintf("正在探索網段 %s (%d 個 IP)...", cfg.CIDR, totalIPs),
	})

	protoCh := make(chan map[string]ProtoDiscovery, 1)
	go func() {
		protoCh <- DiscoverMDNSAndSSDP(ctx, 1100*time.Millisecond)
	}()

	jobs := make(chan string, totalIPs)
	for _, ip := range ips {
		jobs <- ip
	}
	close(jobs)

	var (
		doneCount   int64
		onlineCount int64
		mu          sync.Mutex
		discovered  []model.Host
		wg          sync.WaitGroup
	)

	workers := concurrency
	if workers > totalIPs {
		workers = totalIPs
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if ctx.Err() != nil {
					return
				}
				pr := PingHost(ctx, ip, 2, timeout)
				if !pr.Alive {
					if tcpAlive, rtt := TCPProbeAlive(ctx, ip, 350*time.Millisecond); tcpAlive {
						pr = PingResult{
							Alive:   true,
							AvgMs:   rtt,
							MinMs:   rtt,
							MaxMs:   rtt,
							LossPct: 0,
						}
					}
				}

				if pr.Alive {
					atomic.AddInt64(&onlineCount, 1)
					hostname := ResolveHostname(ctx, ip)
					now := model.NowUnixMs()

					found := model.Host{
						ID:         "ip:" + ip,
						IP:         ip,
						Hostname:   hostname,
						DeviceType: model.DeviceUnknown,
						Online:     true,
						RTTMs:      pr.AvgMs,
						MinRTTMs:   pr.MinMs,
						MaxRTTMs:   pr.MaxMs,
						LossPct:    pr.LossPct,
						Ports:      []model.PortInfo{},
						LastSeen:   now,
					}
					if mac := localMACByIP[ip]; mac != "" {
						found.MAC = mac
						found.ID = mac
						found.Vendor = oui.Lookup(mac)
					}

					mu.Lock()
					discovered = append(discovered, found)
					mu.Unlock()

					if onHostFound != nil {
						onHostFound(found)
					}
				}

				done := int(atomic.AddInt64(&doneCount, 1))
				if done%4 == 0 || done == totalIPs {
					pct := float64(done) / float64(totalIPs) * 60.0
					emit(model.ScanProgress{
						Scanning:    true,
						Phase:       "discovering",
						Current:     done,
						Total:       totalIPs,
						Percent:     round2(pct),
						Message:     fmt.Sprintf("主機探索中 %d / %d（已發現 %d 台在線）", done, totalIPs, atomic.LoadInt64(&onlineCount)),
						OnlineFound: int(atomic.LoadInt64(&onlineCount)),
					})
				}
			}
		}()
	}
	wg.Wait()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	protoMap := <-protoCh

	// Force OS kernel ARP resolution via UDP wake before reading ARP table.
	onlineIPs := make([]string, 0, len(discovered))
	for _, h := range discovered {
		onlineIPs = append(onlineIPs, h.IP)
	}
	network.WakeARP(onlineIPs)
	time.Sleep(120 * time.Millisecond)

	// Read OS ARP table to populate MAC addresses, OUI vendors, and mDNS/SSDP metadata.
	arpTable := network.ReadARPTable()
	for i := range discovered {
		ip := discovered[i].IP
		mac := arpTable[ip]
		if mac == "" {
			mac = localMACByIP[ip]
		}
		discovered[i].MAC = mac
		if mac != "" {
			discovered[i].ID = mac
			discovered[i].Vendor = oui.Lookup(mac)
		} else {
			discovered[i].ID = "ip:" + ip
		}
		if pd, ok := protoMap[ip]; ok {
			if discovered[i].Hostname == "" && pd.Hostname != "" {
				discovered[i].Hostname = pd.Hostname
			}
			discovered[i].DiscoveryInfo = pd.Info
		}
	}

	// Phase 2: Concurrent Port Scan on discovered online hosts (60% -> 98%)
	onlineTotal := len(discovered)
	if onlineTotal > 0 && len(ports) > 0 {
		emit(model.ScanProgress{
			Scanning:    true,
			Phase:       "ports",
			Current:     0,
			Total:       onlineTotal,
			Percent:     60,
			Message:     fmt.Sprintf("正在掃描 %d 台在線主機的 %d 個常用 Port...", onlineTotal, len(ports)),
			OnlineFound: onlineTotal,
		})

		hostJobs := make(chan int, onlineTotal)
		for i := range discovered {
			hostJobs <- i
		}
		close(hostJobs)

		hostWorkers := 8
		if onlineTotal < hostWorkers {
			hostWorkers = onlineTotal
		}
		perHostPortConcurrency := 24

		var portsDone int64
		var pwg sync.WaitGroup
		for w := 0; w < hostWorkers; w++ {
			pwg.Add(1)
			go func() {
				defer pwg.Done()
				for idx := range hostJobs {
					if ctx.Err() != nil {
						return
					}
					openPorts := ScanHostPorts(ctx, discovered[idx].IP, ports, perHostPortConcurrency, timeout)
					discovered[idx].Ports = openPorts

					done := int(atomic.AddInt64(&portsDone, 1))
					pct := 60.0 + (float64(done)/float64(onlineTotal))*38.0
					emit(model.ScanProgress{
						Scanning:    true,
						Phase:       "ports",
						Current:     done,
						Total:       onlineTotal,
						Percent:     round2(pct),
						Message:     fmt.Sprintf("Port 掃描進度 %d / %d 台主機", done, onlineTotal),
						OnlineFound: onlineTotal,
					})
				}
			}()
		}
		pwg.Wait()
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Classify each discovered device using IP, vendor, ports, banners, and mDNS/SSDP metadata.
	for i := range discovered {
		discovered[i].DeviceType = ClassifyDevice(discovered[i])
	}

	sort.Slice(discovered, func(i, j int) bool {
		return network.CompareIP(discovered[i].IP, discovered[j].IP) < 0
	})

	emit(model.ScanProgress{
		Scanning:    false,
		Phase:       "idle",
		Current:     onlineTotal,
		Total:       onlineTotal,
		Percent:     100,
		Message:     fmt.Sprintf("掃描完成，發現 %d 台在線主機", onlineTotal),
		OnlineFound: onlineTotal,
	})

	return discovered, nil
}

// DeepScanHost runs an on-demand port + latency scan on a single IP (e.g. Top 100 or custom range).
func (e *Engine) DeepScanHost(ctx context.Context, ip, preset, customPorts string, timeoutMs int) (PingResult, []model.PortInfo, error) {
	ports, err := ResolvePorts(preset, customPorts)
	if err != nil {
		return PingResult{}, nil, err
	}
	timeout := time.Duration(timeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 800 * time.Millisecond
	}
	pr := PingHost(ctx, ip, 3, timeout)
	if !pr.Alive {
		if tcpAlive, rtt := TCPProbeAlive(ctx, ip, 400*time.Millisecond); tcpAlive {
			pr = PingResult{Alive: true, AvgMs: rtt, MinMs: rtt, MaxMs: rtt, LossPct: 0}
		}
	}
	openPorts := ScanHostPorts(ctx, ip, ports, 48, timeout)
	return pr, openPorts, nil
}
