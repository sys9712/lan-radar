package scanner

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParsePortSpec(t *testing.T) {
	ports, err := ParsePortSpec("80, 22, 8000-8002, 22")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []int{22, 80, 8000, 8001, 8002}
	if len(ports) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, ports)
	}
	for i := range expected {
		if ports[i] != expected[i] {
			t.Fatalf("expected %v, got %v", expected, ports)
		}
	}
}

func TestScanHostPortsWithMockServer(t *testing.T) {
	// Start a mock TCP listener that sends an SSH-like greeting banner.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	openPort, _ := strconv.Atoi(portStr)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = fmt.Fprintln(conn, "SSH-2.0-OpenSSH_9.6p1 LANRadarTest")
			_ = conn.Close()
		}
	}()

	// Pick a likely closed port alongside the open port.
	closedPort := openPort + 1
	if closedPort > 65534 {
		closedPort = openPort - 1
	}

	results := ScanHostPorts(context.Background(), "127.0.0.1", []int{openPort, closedPort}, 4, 500*time.Millisecond)
	if len(results) != 1 {
		t.Fatalf("expected 1 open port, got %d (%+v)", len(results), results)
	}
	if results[0].Port != openPort {
		t.Fatalf("expected port %d, got %d", openPort, results[0].Port)
	}
	if results[0].Service != "SSH" || !strings.Contains(results[0].Banner, "OpenSSH_9.6p1") {
		t.Fatalf("unexpected service/banner: %+v", results[0])
	}
}

func TestParsePingOutput(t *testing.T) {
	linuxOut := `PING 192.168.1.1 (192.168.1.1) 56(84) bytes of data.
64 bytes from 192.168.1.1: icmp_seq=1 ttl=64 time=1.20 ms
64 bytes from 192.168.1.1: icmp_seq=2 ttl=64 time=2.40 ms
2 packets transmitted, 2 received, 0% packet loss, time 201ms`
	res := ParsePingOutput(linuxOut, 2)
	if !res.Alive || res.AvgMs != 1.8 || res.MinMs != 1.2 || res.MaxMs != 2.4 || res.LossPct != 0 {
		t.Fatalf("unexpected linux ping parse: %+v", res)
	}

	winTwOut := `回覆自 192.168.1.1: 位元組=32 時間<1ms TTL=64
回覆自 192.168.1.1: 位元組=32 時間=2ms TTL=64
封包: 已傳送 = 2，已收到 = 2, 已遺失 = 0 (0% 遺失)`
	resWin := ParsePingOutput(winTwOut, 2)
	if !resWin.Alive || resWin.AvgMs != 1.25 || resWin.LossPct != 0 {
		t.Fatalf("unexpected windows zh-TW ping parse: %+v", resWin)
	}

	if r := PingHost(context.Background(), "-f", 1, 200*time.Millisecond); r.Alive {
		t.Fatalf("expected leading-dash target to be rejected")
	}
	if r := PingHost(context.Background(), "1.1.1.1 -s 65000", 1, 200*time.Millisecond); r.Alive {
		t.Fatalf("expected whitespace target to be rejected")
	}
}
