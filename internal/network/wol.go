package network

import (
	"encoding/hex"
	"fmt"
	"net"
	"strings"

	"github.com/sys9712/lan-radar/internal/oui"
)

// BuildMagicPacket constructs a standard 102-byte Wake-on-LAN Magic Packet (6x0xFF + 16xMAC).
func BuildMagicPacket(mac string) ([]byte, error) {
	norm := oui.NormalizeMAC(mac)
	if norm == "" {
		return nil, fmt.Errorf("無效的 MAC 位址: %q", mac)
	}
	macBytes, err := hex.DecodeString(strings.ReplaceAll(norm, ":", ""))
	if err != nil || len(macBytes) != 6 {
		return nil, fmt.Errorf("解析 MAC 位址失敗: %q", mac)
	}

	packet := make([]byte, 102)
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], macBytes)
	}
	return packet, nil
}

// SendWakeOnLAN broadcasts a WoL Magic Packet over UDP port 9 to global and local subnet broadcast addresses.
func SendWakeOnLAN(mac string) error {
	packet, err := BuildMagicPacket(mac)
	if err != nil {
		return err
	}

	targets := map[string]bool{
		"255.255.255.255:9": true,
	}

	if ifaces, err := net.Interfaces(); err == nil {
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
				if ip4 == nil || len(ipNet.Mask) != 4 {
					continue
				}
				bcast := make(net.IP, 4)
				for i := 0; i < 4; i++ {
					bcast[i] = ip4[i] | ^ipNet.Mask[i]
				}
				targets[fmt.Sprintf("%s:9", bcast.String())] = true
			}
		}
	}

	var sent int
	var lastErr error
	for target := range targets {
		conn, err := net.Dial("udp4", target)
		if err != nil {
			lastErr = err
			continue
		}
		if _, err := conn.Write(packet); err != nil {
			lastErr = err
		} else {
			sent++
		}
		_ = conn.Close()
	}

	if sent == 0 && lastErr != nil {
		return fmt.Errorf("發送 Wake-on-LAN 封包失敗: %w", lastErr)
	}
	return nil
}
