package scanner

import (
	"net"
	"strings"

	"github.com/sys9712/lan-radar/internal/model"
)

// ClassifyDevice infers a device category from IP, vendor, open ports, banners, hostname, and mDNS/SSDP metadata.
func ClassifyDevice(h model.Host) model.DeviceType {
	vendor := strings.ToLower(h.Vendor)
	hostname := strings.ToLower(h.Hostname)
	disc := strings.ToLower(h.DiscoveryInfo)

	portSet := make(map[int]bool, len(h.Ports))
	var banners strings.Builder
	for _, p := range h.Ports {
		portSet[p.Port] = true
		if p.Banner != "" {
			banners.WriteString(" ")
			banners.WriteString(strings.ToLower(p.Banner))
		}
		if p.HTTPTitle != "" {
			banners.WriteString(" ")
			banners.WriteString(strings.ToLower(p.HTTPTitle))
		}
		if p.TLSCN != "" {
			banners.WriteString(" ")
			banners.WriteString(strings.ToLower(p.TLSCN))
		}
	}
	bannerText := banners.String()

	// 1. NAS / Storage
	if containsAny(vendor, "synology", "qnap", "asustor", "western digital") ||
		containsAny(bannerText, "diskstation", "synology", "qnap", "truenas", "freenas", "unraid", "openmediavault") ||
		containsAny(hostname, "nas", "synology", "qnap", "truenas") ||
		portSet[5000] || portSet[5001] {
		return model.DeviceNAS
	}

	// 2. IP Camera / NVR
	if containsAny(vendor, "hikvision", "dahua") ||
		portSet[554] ||
		containsAny(bannerText, "ipcam", "hikvision", "dahua", "nvr", "webcam") ||
		containsAny(hostname, "cam", "nvr", "ipc") {
		return model.DeviceCamera
	}

	// 3. Printer
	if containsAny(vendor, "epson", "canon", "brother") ||
		portSet[631] || portSet[9100] || portSet[515] ||
		containsAny(disc, "_ipp._tcp", "_printer._tcp") ||
		containsAny(bannerText, "printer", "laserjet", "officejet", "deskjet", "cups") ||
		containsAny(hostname, "printer", "epson", "canon", "brother") {
		return model.DevicePrinter
	}

	// 4. Router / Gateway / Network Appliance
	lastOctet := ipv4LastOctet(h.IP)
	isNetworkVendor := containsAny(vendor, "ubiquiti", "mikrotik", "tp-link", "cisco", "netgear", "d-link", "zyxel", "draytek", "tenda", "aruba", "edimax")
	if isNetworkVendor ||
		containsAny(bannerText, "routeros", "openwrt", "pfsense", "opnsense", "unifi", "asuswrt", "merlin", "edgeos", "fritz!box", "gateway") ||
		containsAny(hostname, "router", "gateway", "mikrotik", "unifi", "openwrt", "pfsense") ||
		((lastOctet == 1 || lastOctet == 254) && (portSet[53] || portSet[80] || portSet[443])) {
		return model.DeviceRouter
	}

	// 5. Apple Mobile (iPhone / iPad) vs Mac
	if strings.Contains(vendor, "apple") || containsAny(disc, "_apple-mobdev", "_companion-link") {
		if portSet[62078] || containsAny(hostname, "iphone", "ipad") {
			return model.DeviceMobile
		}
		if containsAny(hostname, "macbook", "imac", "mac-mini", "macmini", "mac-studio", "macpro") ||
			portSet[548] || portSet[5900] || portSet[22] || containsAny(disc, "_smb._tcp", "_afpovertcp") {
			return model.DeviceMac
		}
		return model.DeviceMobile
	}
	if containsAny(hostname, "macbook", "imac", "mac-mini") {
		return model.DeviceMac
	}

	// 6. Server / Virtualization / Hypervisor / SBC
	if containsAny(vendor, "vmware", "virtualbox", "qemu", "proxmox", "docker", "hyper-v", "supermicro", "raspberry pi") ||
		portSet[8006] || portSet[2375] || portSet[2376] || portSet[6443] ||
		portSet[3306] || portSet[5432] || portSet[6379] || portSet[27017] || portSet[9090] ||
		containsAny(bannerText, "proxmox", "esxi", "portainer", "ubuntu", "debian", "centos", "alpine") {
		return model.DeviceServer
	}

	// 7. Windows PC / Server
	if portSet[3389] || portSet[135] || portSet[5985] || portSet[5986] ||
		(portSet[445] && !portSet[22]) ||
		containsAny(hostname, "desktop-", "laptop-", "win-", "workstation") {
		return model.DeviceWindows
	}

	// 8. IoT / Smart Home / Media Devices
	if containsAny(vendor, "espressif", "philips hue", "sonos", "roku", "amazon", "nintendo", "sony", "lg electronics") ||
		portSet[1883] || portSet[8123] ||
		containsAny(disc, "_googlecast", "_airplay", "_hap._tcp", "homeassistant") ||
		containsAny(bannerText, "home assistant", "tasmota", "esphome", "shelly") {
		return model.DeviceIoT
	}

	// 9. Mobile (Randomized MAC / Android / Phone hostnames)
	if strings.Contains(vendor, "private / randomized") ||
		containsAny(vendor, "samsung", "xiaomi", "huawei", "google") ||
		containsAny(hostname, "android", "pixel", "galaxy", "iphone", "ipad", "redmi", "oneplus") {
		if !portSet[22] && !portSet[80] && !portSet[443] && !portSet[445] {
			return model.DeviceMobile
		}
	}

	// Fallback: SSH-only Linux host -> Server
	if portSet[22] {
		return model.DeviceServer
	}

	return model.DeviceUnknown
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func ipv4LastOctet(ip string) int {
	ip4 := net.ParseIP(ip).To4()
	if ip4 == nil {
		return -1
	}
	return int(ip4[3])
}
