package scanner

import (
	"testing"

	"github.com/sys9712/lan-radar/internal/model"
)

func TestClassifyDevice(t *testing.T) {
	cases := []struct {
		name     string
		host     model.Host
		expected model.DeviceType
	}{
		{
			name:     "Synology NAS",
			host:     model.Host{IP: "192.168.1.10", Vendor: "Synology", Ports: []model.PortInfo{{Port: 5000}}},
			expected: model.DeviceNAS,
		},
		{
			name:     "Router by IP and DNS/HTTP",
			host:     model.Host{IP: "192.168.1.1", Ports: []model.PortInfo{{Port: 53}, {Port: 80}}},
			expected: model.DeviceRouter,
		},
		{
			name:     "Printer by IPP",
			host:     model.Host{IP: "192.168.1.40", Vendor: "Brother", Ports: []model.PortInfo{{Port: 631}}},
			expected: model.DevicePrinter,
		},
		{
			name:     "Windows PC by RDP",
			host:     model.Host{IP: "192.168.1.55", Ports: []model.PortInfo{{Port: 3389}, {Port: 445}}},
			expected: model.DeviceWindows,
		},
		{
			name:     "Proxmox Server",
			host:     model.Host{IP: "192.168.1.20", Ports: []model.PortInfo{{Port: 22}, {Port: 8006, HTTPTitle: "Proxmox Virtual Environment"}}},
			expected: model.DeviceServer,
		},
		{
			name:     "IP Camera by RTSP",
			host:     model.Host{IP: "192.168.1.88", Vendor: "Hikvision", Ports: []model.PortInfo{{Port: 554}}},
			expected: model.DeviceCamera,
		},
		{
			name:     "iPhone by iOS-Sync",
			host:     model.Host{IP: "192.168.1.102", Vendor: "Apple", Ports: []model.PortInfo{{Port: 62078}}},
			expected: model.DeviceMobile,
		},
		{
			name:     "IoT by Espressif",
			host:     model.Host{IP: "192.168.1.120", Vendor: "Espressif (ESP)"},
			expected: model.DeviceIoT,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyDevice(tc.host); got != tc.expected {
				t.Fatalf("expected %s, got %s", tc.expected, got)
			}
		})
	}
}

func TestExtractHTMLTitle(t *testing.T) {
	html := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n<html><head><title>  Synology DiskStation &amp; DSM  </title></head></html>"
	got := ExtractHTMLTitle(html)
	if got != "Synology DiskStation & DSM" {
		t.Fatalf("unexpected title: %q", got)
	}

	// Long Traditional Chinese title (>72 runes) must truncate without splitting multi-byte UTF-8 chars.
	longZH := "<title>" + "企業路由器管理介面後台監控系統狀態總覽頁" + "企業路由器管理介面後台監控系統狀態總覽頁" + "企業路由器管理介面後台監控系統狀態總覽頁" + "企業路由器管理介面後台監控系統狀態總覽頁" + "</title>"
	gotZH := ExtractHTMLTitle(longZH)
	if len([]rune(gotZH)) != 75 || gotZH[len(gotZH)-3:] != "..." {
		t.Fatalf("expected 72 runes + ellipsis, got %d runes: %q", len([]rune(gotZH)), gotZH)
	}
	for _, r := range gotZH {
		if r == '\uFFFD' {
			t.Fatalf("corrupted UTF-8 rune in truncated title: %q", gotZH)
		}
	}
}
