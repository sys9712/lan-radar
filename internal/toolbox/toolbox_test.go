package toolbox

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sys9712/lan-radar/internal/model"
	"github.com/sys9712/lan-radar/internal/wan"
)

func TestCalculateAndSplitSubnet(t *testing.T) {
	info, err := CalculateSubnet("10.20.1.55/22")
	if err != nil {
		t.Fatalf("CalculateSubnet failed: %v", err)
	}
	if info.Network != "10.20.0.0" || info.Broadcast != "10.20.3.255" || info.UsableHosts != 1022 {
		t.Fatalf("unexpected /22 calculation: %+v", info)
	}
	if info.SubnetMask != "255.255.252.0" || info.WildcardMask != "0.0.3.255" || !info.IsPrivate {
		t.Fatalf("unexpected mask/wildcard: %+v", info)
	}

	subs, err := SplitSubnet("10.20.0.0/22", 24)
	if err != nil {
		t.Fatalf("SplitSubnet failed: %v", err)
	}
	if len(subs) != 4 || subs[0].CIDR != "10.20.0.0/24" || subs[3].CIDR != "10.20.3.0/24" {
		t.Fatalf("unexpected split result: %+v", subs)
	}
}

func TestParseRoutingTableAndListeningPorts(t *testing.T) {
	linuxRoutes := `default via 192.168.1.1 dev eth0 proto dhcp metric 100
192.168.1.0/24 dev eth0 proto kernel scope link src 192.168.1.50 metric 100`
	routes := ParseRoutingTable(linuxRoutes, "linux")
	if len(routes) != 2 || routes[0].Gateway != "192.168.1.1" || routes[0].Interface != "eth0" {
		t.Fatalf("unexpected linux routes: %+v", routes)
	}

	ssOut := `Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process
tcp   LISTEN 0      128    0.0.0.0:22         0.0.0.0:*         users:(("sshd",pid=101,fd=3))
tcp   LISTEN 0      4096   127.0.0.1:8080     0.0.0.0:*         users:(("node",pid=555,fd=12))
udp   UNCONN 0      0      0.0.0.0:5353       0.0.0.0:*         users:(("avahi",pid=202,fd=4))`
	ports := ParseListeningPorts(ssOut)
	if len(ports) != 3 || ports[0].Port != 22 || ports[0].Process != "sshd" || ports[2].Port != 8080 {
		t.Fatalf("unexpected listening ports: %+v", ports)
	}

	// macOS netstat -anv dot notation
	macOut := `Active Internet connections (including servers)
Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)
tcp4       0      0  *.8080                 *.*                    LISTEN
tcp4       0      0  127.0.0.1.5432         *.*                    LISTEN`
	macPorts := ParseListeningPorts(macOut)
	if len(macPorts) != 2 || macPorts[0].Port != 5432 || macPorts[0].LocalAddr != "127.0.0.1" || macPorts[1].Port != 8080 || macPorts[1].LocalAddr != "*" {
		t.Fatalf("unexpected macOS listening ports: %+v", macPorts)
	}

	// Linux route -n fallback
	routeNOut := `Kernel IP routing table
Destination     Gateway         Genmask         Flags Metric Ref    Use Iface
0.0.0.0         192.168.1.1     0.0.0.0         UG    100    0        0 eth0
192.168.1.0     0.0.0.0         255.255.255.0   U     100    0        0 eth0`
	rnRoutes := ParseRoutingTable(routeNOut, "linux")
	if len(rnRoutes) != 2 || rnRoutes[0].Destination != "default" || rnRoutes[0].Gateway != "192.168.1.1" || rnRoutes[0].Interface != "eth0" || rnRoutes[1].Gateway != "直連 (On-link)" {
		t.Fatalf("unexpected linux route -n parse: %+v", rnRoutes)
	}
}

func TestDownloadSpeedTestMockAndReport(t *testing.T) {
	payload := bytes.Repeat([]byte("A"), 256*1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	res := RunDownloadSpeedTestURL(context.Background(), srv.URL)
	if res.Error != "" || res.Bytes != int64(len(payload)) || res.Mbps <= 0 {
		t.Fatalf("unexpected speed test result: %+v", res)
	}

	md := GenerateDiagnosticReport(
		context.Background(),
		[]model.Host{{IP: "192.168.1.10", Online: true, RTTMs: 1.5, Trusted: true}},
		nil,
		[]model.VLANProfile{{VLANID: 10, Name: "Office", CIDR: "192.168.10.0/24", Gateway: "192.168.10.1"}},
		wan.Heartbeat{Online: true, Target: "1.1.1.1", RTTMs: 9.2, CheckedAt: 1700000000000},
	)
	if !strings.Contains(md, "LAN Radar 網路排障診斷報告") || !strings.Contains(md, "192.168.10.0/24") {
		t.Fatalf("unexpected diagnostic report: %s", md)
	}
}
