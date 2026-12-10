package toolbox

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

// SubnetInfo holds calculated CIDR / IPv4 subnet parameters.
type SubnetInfo struct {
	CIDR         string `json:"cidr"`
	InputIP      string `json:"inputIp"`
	Network      string `json:"network"`
	Broadcast    string `json:"broadcast"`
	FirstUsable  string `json:"firstUsable"`
	LastUsable   string `json:"lastUsable"`
	SubnetMask   string `json:"subnetMask"`
	WildcardMask string `json:"wildcardMask"`
	Prefix       int    `json:"prefix"`
	TotalIPs     uint64 `json:"totalIps"`
	UsableHosts  uint64 `json:"usableHosts"`
	Class        string `json:"class"`
	IsPrivate    bool   `json:"isPrivate"`
}

// CalculateSubnet computes detailed IPv4 subnet parameters from CIDR notation.
func CalculateSubnet(raw string) (SubnetInfo, error) {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "/") {
		s += "/24"
	}
	ip, ipNet, err := net.ParseCIDR(s)
	if err != nil {
		return SubnetInfo{}, fmt.Errorf("無效的 CIDR 格式 %q: %w", raw, err)
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return SubnetInfo{}, fmt.Errorf("目前子網計算機僅支援 IPv4: %q", raw)
	}
	prefix, bits := ipNet.Mask.Size()
	if bits != 32 {
		return SubnetInfo{}, fmt.Errorf("無效的 IPv4 遮罩: %q", raw)
	}

	netNum := binary.BigEndian.Uint32(ipNet.IP.To4())
	maskNum := binary.BigEndian.Uint32(ipNet.Mask)
	wildNum := ^maskNum
	bcastNum := netNum | wildNum

	total := uint64(1) << uint(32-prefix)
	var usable uint64
	firstNum := netNum + 1
	lastNum := bcastNum - 1

	switch prefix {
	case 32:
		usable = 1
		firstNum = netNum
		lastNum = netNum
	case 31:
		usable = 2
		firstNum = netNum
		lastNum = bcastNum
	default:
		usable = total - 2
	}

	return SubnetInfo{
		CIDR:         fmt.Sprintf("%s/%d", uint32ToIP(netNum), prefix),
		InputIP:      ip4.String(),
		Network:      uint32ToIP(netNum),
		Broadcast:    uint32ToIP(bcastNum),
		FirstUsable:  uint32ToIP(firstNum),
		LastUsable:   uint32ToIP(lastNum),
		SubnetMask:   uint32ToIP(maskNum),
		WildcardMask: uint32ToIP(wildNum),
		Prefix:       prefix,
		TotalIPs:     total,
		UsableHosts:  usable,
		Class:        ipClass(ip4),
		IsPrivate:    ip4.IsPrivate(),
	}, nil
}

// SplitSubnet splits a CIDR into smaller equal subnets of newPrefix (max 64 subnets returned).
func SplitSubnet(raw string, newPrefix int) ([]SubnetInfo, error) {
	base, err := CalculateSubnet(raw)
	if err != nil {
		return nil, err
	}
	if newPrefix <= base.Prefix || newPrefix > 30 {
		return nil, fmt.Errorf("目標遮罩 /%d 必須大於原始 /%d 且不超過 /30", newPrefix, base.Prefix)
	}
	shift := newPrefix - base.Prefix
	if shift > 6 {
		return nil, fmt.Errorf("單次最多切割為 64 個子網（目前將產生 %d 個）", 1<<shift)
	}

	count := 1 << shift
	step := uint32(1) << uint(32-newPrefix)
	start := binary.BigEndian.Uint32(net.ParseIP(base.Network).To4())

	out := make([]SubnetInfo, 0, count)
	for i := 0; i < count; i++ {
		cidr := fmt.Sprintf("%s/%d", uint32ToIP(start+uint32(i)*step), newPrefix)
		info, err := CalculateSubnet(cidr)
		if err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, nil
}

func uint32ToIP(n uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, n)
	return net.IP(b).String()
}

func ipClass(ip4 net.IP) string {
	first := ip4[0]
	switch {
	case first < 128:
		return "Class A"
	case first < 192:
		return "Class B"
	case first < 224:
		return "Class C"
	case first < 240:
		return "Class D (Multicast)"
	default:
		return "Class E (Reserved)"
	}
}
