package scanner

import (
	"context"
	"net"
	"strings"
	"time"
)

// ResolveHostname attempts Reverse DNS and NetBIOS Node Status (UDP 137) to identify hostnames.
func ResolveHostname(ctx context.Context, ip string) string {
	dnsCtx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()

	if names, err := net.DefaultResolver.LookupAddr(dnsCtx, ip); err == nil && len(names) > 0 {
		name := strings.TrimSuffix(strings.TrimSpace(names[0]), ".")
		if name != "" && name != ip {
			return name
		}
	}

	if nbName := queryNetBIOSName(ctx, ip, 300*time.Millisecond); nbName != "" {
		return nbName
	}

	return ""
}

// queryNetBIOSName sends a standard NetBIOS Node Status (NBSTAT) UDP packet to port 137.
func queryNetBIOSName(ctx context.Context, ip string, timeout time.Duration) string {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "udp", net.JoinHostPort(ip, "137"))
	if err != nil {
		return ""
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))

	// Standard NBSTAT wildcard query packet ("*")
	packet := []byte{
		0xAB, 0xCD, // Transaction ID
		0x00, 0x00, // Flags
		0x00, 0x01, // Questions: 1
		0x00, 0x00, // Answer RRs
		0x00, 0x00, // Authority RRs
		0x00, 0x00, // Additional RRs
		0x20, // Length 32
		0x43, 0x4B, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41,
		0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41,
		0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41,
		0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41, 0x41,
		0x00,       // End of name
		0x00, 0x21, // Type: NBSTAT
		0x00, 0x01, // Class: IN
	}

	if _, err := conn.Write(packet); err != nil {
		return ""
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil || n < 57 {
		return ""
	}

	numNames := int(buf[56])
	offset := 57
	for i := 0; i < numNames && offset+18 <= n; i++ {
		rawName := strings.TrimSpace(string(buf[offset : offset+15]))
		suffix := buf[offset+15]
		flags := uint16(buf[offset+16])<<8 | uint16(buf[offset+17])
		isGroup := (flags & 0x8000) != 0
		offset += 18

		// Suffix 0x00 + Unique name (not group) is the workstation/computer name.
		if suffix == 0x00 && !isGroup && rawName != "" {
			return rawName
		}
	}
	return ""
}
