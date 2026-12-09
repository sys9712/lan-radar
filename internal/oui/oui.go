package oui

import (
	"strconv"
	"strings"
)

// NormalizeMAC converts a MAC address into canonical uppercase colon-separated form (AA:BB:CC:DD:EE:FF).
func NormalizeMAC(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	cleaned = strings.ReplaceAll(cleaned, "-", ":")
	parts := strings.Split(cleaned, ":")
	if len(parts) != 6 {
		return ""
	}
	var out [6]string
	for i, p := range parts {
		if len(p) == 1 {
			p = "0" + p
		}
		if len(p) != 2 {
			return ""
		}
		if _, err := strconv.ParseUint(p, 16, 8); err != nil {
			return ""
		}
		out[i] = strings.ToUpper(p)
	}
	mac := strings.Join(out[:], ":")
	if mac == "00:00:00:00:00:00" || mac == "FF:FF:FF:FF:FF:FF" {
		return ""
	}
	return mac
}

// Lookup returns the hardware vendor name for a given MAC address.
func Lookup(mac string) string {
	norm := NormalizeMAC(mac)
	if norm == "" {
		return ""
	}
	prefix := strings.ReplaceAll(norm[:8], ":", "")
	if vendor, ok := vendorTable[prefix]; ok {
		return vendor
	}
	// Check IEEE locally administered address bit (second least-significant bit of first octet).
	firstByte, err := strconv.ParseUint(prefix[:2], 16, 8)
	if err == nil && (firstByte&0x02) != 0 {
		return "Private / Randomized MAC"
	}
	return "Unknown Vendor"
}

// vendorTable contains curated common OUI prefixes (first 3 octets, uppercase hex).
var vendorTable = map[string]string{
	// Virtualization & Cloud
	"000569": "VMware",
	"000C29": "VMware",
	"001C14": "VMware",
	"005056": "VMware",
	"080027": "Oracle VirtualBox",
	"0A0027": "Oracle VirtualBox",
	"525400": "QEMU / KVM",
	"00155D": "Microsoft Hyper-V",
	"001C42": "Parallels",
	"0242AC": "Docker Container",
	"BC2411": "Proxmox Server Solutions",

	// Apple
	"000393": "Apple",
	"000A95": "Apple",
	"0017F2": "Apple",
	"001CB3": "Apple",
	"001EC2": "Apple",
	"0023DF": "Apple",
	"002500": "Apple",
	"0026BB": "Apple",
	"040CCE": "Apple",
	"10DDB1": "Apple",
	"14109F": "Apple",
	"18AF61": "Apple",
	"28CFE9": "Apple",
	"34159E": "Apple",
	"3C0754": "Apple",
	"406C8F": "Apple",
	"48D705": "Apple",
	"5855CA": "Apple",
	"600308": "Apple",
	"68A86D": "Apple",
	"70DE62": "Apple",
	"7831C1": "Apple",
	"80E650": "Apple",
	"8863DF": "Apple",
	"907240": "Apple",
	"9801A7": "Apple",
	"A45E60": "Apple",
	"A8667F": "Apple",
	"ACBC32": "Apple",
	"B8E856": "Apple",
	"BC52B7": "Apple",
	"C82A14": "Apple",
	"D023DB": "Apple",
	"DC2B2A": "Apple",
	"E0ACCB": "Apple",
	"F01898": "Apple",
	"F45C89": "Apple",
	"FC253F": "Apple",

	// Intel
	"0002B3": "Intel",
	"000E0C": "Intel",
	"001302": "Intel",
	"001517": "Intel",
	"001B21": "Intel",
	"001E64": "Intel",
	"00216A": "Intel",
	"0024D7": "Intel",
	"002710": "Intel",
	"183DA2": "Intel",
	"247703": "Intel",
	"3413E8": "Intel",
	"3C970E": "Intel",
	"40A3CC": "Intel",
	"4851B7": "Intel",
	"5C514F": "Intel",
	"6805CA": "Intel",
	"7C7A91": "Intel",
	"8086F2": "Intel",
	"8C8D28": "Intel",
	"94659C": "Intel",
	"A0369F": "Intel",
	"A4C494": "Intel",
	"B4B676": "Intel",
	"C85B76": "Intel",
	"D43D7E": "Intel",
	"E4B318": "Intel",
	"F48C50": "Intel",

	// Realtek & Motherboard NICs
	"00E04C": "Realtek",
	"52544C": "Realtek",
	"0013D4": "ASUSTek",
	"04D4C4": "ASUSTek",
	"08606E": "ASUSTek",
	"10BF48": "ASUSTek",
	"1C872C": "ASUSTek",
	"2CFDA1": "ASUSTek",
	"3085A9": "ASUSTek",
	"38D547": "ASUSTek",
	"40B076": "ASUSTek",
	"50465D": "ASUSTek",
	"6045CB": "ASUSTek",
	"708BCD": "ASUSTek",
	"74D02B": "ASUSTek",
	"9C5C8E": "ASUSTek",
	"AC9E17": "ASUSTek",
	"B06EBF": "ASUSTek",
	"D850E6": "ASUSTek",
	"F07959": "ASUSTek",
	"001FD0": "Gigabyte",
	"1C1B0D": "Gigabyte",
	"408D5C": "Gigabyte",
	"74D435": "Gigabyte",
	"902B34": "Gigabyte",
	"B42E99": "Gigabyte",
	"E0D55E": "Gigabyte",
	"001D92": "MSI",
	"2CF05D": "MSI",
	"4C72B9": "MSI",
	"D8CB8A": "MSI",
	"7085C2": "ASRock",
	"A8A159": "ASRock",
	"BC5FF4": "ASRock",

	// Dell, HP, Lenovo
	"001422": "Dell",
	"00219B": "Dell",
	"14FEB5": "Dell",
	"180373": "Dell",
	"24B6FD": "Dell",
	"3417EB": "Dell",
	"549F35": "Dell",
	"74867A": "Dell",
	"90B11C": "Dell",
	"B083FE": "Dell",
	"D4BED9": "Dell",
	"F8B156": "Dell",
	"0017A4": "HP",
	"00215A": "HP",
	"10604B": "HP",
	"2C4138": "HP",
	"3C4A92": "HP",
	"6C3BE5": "HP",
	"9457A5": "HP",
	"A0D3C1": "HP",
	"D89D67": "HP",
	"001E37": "Lenovo",
	"0021CC": "Lenovo",
	"28D244": "Lenovo",
	"507B9D": "Lenovo",
	"54EE75": "Lenovo",
	"60D9C7": "Lenovo",
	"98FA9B": "Lenovo",
	"C85B75": "Lenovo",

	// NAS & Storage
	"001132": "Synology",
	"9009D0": "Synology",
	"00089B": "QNAP",
	"245EBE": "QNAP",
	"0090A9": "Western Digital",
	"0014EE": "Western Digital",
	"10BF49": "Asustor",

	// Networking Equipment
	"000F66": "Cisco / Linksys",
	"001A2F": "Cisco",
	"0026CB": "Cisco",
	"C471FE": "Cisco",
	"00156D": "Ubiquiti",
	"0418D6": "Ubiquiti",
	"18E829": "Ubiquiti",
	"24A43C": "Ubiquiti",
	"44D9E7": "Ubiquiti",
	"687251": "Ubiquiti",
	"7483C2": "Ubiquiti",
	"788A20": "Ubiquiti",
	"802AA8": "Ubiquiti",
	"B4FBE4": "Ubiquiti",
	"DC9FDB": "Ubiquiti",
	"E063DA": "Ubiquiti",
	"F09FC2": "Ubiquiti",
	"FCECDA": "Ubiquiti",
	"14CC20": "TP-Link",
	"18A6F7": "TP-Link",
	"30B5C2": "TP-Link",
	"50C7BF": "TP-Link",
	"60E327": "TP-Link",
	"74DA38": "Edimax",
	"8416F9": "TP-Link",
	"98DAC4": "TP-Link",
	"A0F3C1": "TP-Link",
	"B04E26": "TP-Link",
	"C025E9": "TP-Link",
	"D807B6": "TP-Link",
	"E8DE27": "TP-Link",
	"F4F26D": "TP-Link",
	"000C42": "MikroTik",
	"2CC81B": "MikroTik",
	"488F5A": "MikroTik",
	"4C5E0C": "MikroTik",
	"64D154": "MikroTik",
	"6C3B6B": "MikroTik",
	"744D28": "MikroTik",
	"B869F4": "MikroTik",
	"C4AD34": "MikroTik",
	"CC2DE0": "MikroTik",
	"D4CA6D": "MikroTik",
	"E48D8C": "MikroTik",
	"00095B": "Netgear",
	"00146C": "Netgear",
	"204E7F": "Netgear",
	"28C68E": "Netgear",
	"4494FC": "Netgear",
	"6CB0CE": "Netgear",
	"A021B7": "Netgear",
	"C03F0E": "Netgear",
	"E0469A": "Netgear",
	"001B11": "D-Link",
	"14D64D": "D-Link",
	"28107B": "D-Link",
	"78542E": "D-Link",
	"B8A386": "D-Link",
	"C8BE19": "D-Link",
	"001E10": "Huawei",
	"04F938": "Huawei",
	"20F3A3": "Huawei",
	"4846FB": "Huawei",
	"70723C": "Huawei",
	"88E3AB": "Huawei",
	"C8D15E": "Huawei",

	// SBC, IoT, Mobile, Printers
	"B827EB": "Raspberry Pi",
	"DCA632": "Raspberry Pi",
	"E45F01": "Raspberry Pi",
	"28CDC1": "Raspberry Pi",
	"2CCF67": "Raspberry Pi",
	"D83ADD": "Raspberry Pi",
	"18FE34": "Espressif (ESP)",
	"240AC4": "Espressif (ESP)",
	"30AEA4": "Espressif (ESP)",
	"3C71BF": "Espressif (ESP)",
	"5CCF7F": "Espressif (ESP)",
	"84CCA8": "Espressif (ESP)",
	"A4CF12": "Espressif (ESP)",
	"B4E62D": "Espressif (ESP)",
	"C82B96": "Espressif (ESP)",
	"DC4F22": "Espressif (ESP)",
	"ECFABC": "Espressif (ESP)",
	"001788": "Philips Hue",
	"3C5AB4": "Google",
	"546009": "Google",
	"94EB2C": "Google",
	"F4F5D8": "Google",
	"00166C": "Samsung",
	"00214C": "Samsung",
	"183A2D": "Samsung",
	"3423BA": "Samsung",
	"5001BB": "Samsung",
	"78471D": "Samsung",
	"94350A": "Samsung",
	"C44202": "Samsung",
	"E4121D": "Samsung",
	"28E31F": "Xiaomi",
	"34CE00": "Xiaomi",
	"50642B": "Xiaomi",
	"640980": "Xiaomi",
	"7811DC": "Xiaomi",
	"8CBEBE": "Xiaomi",
	"F8A45F": "Xiaomi",
	"000048": "Epson",
	"0026AB": "Epson",
	"001B63": "Canon",
	"001E8F": "Canon",
	"001BA9": "Brother",
	"30055C": "Brother",
	"00044B": "NVIDIA",
	"48B02D": "NVIDIA",
	"000D3A": "Microsoft",
	"281878": "Microsoft",
	"7C1E52": "Microsoft",
	"001E52": "Sony",
	"0024BE": "Sony",
	"98B6E9": "Nintendo",
	"40F407": "Nintendo",
	"B4A382": "Hikvision",
	"C056E3": "Hikvision",
	"3CEF8C": "Dahua",
	"0019CB": "ZyXEL",
	"5C6A80": "ZyXEL",
	"001DAA": "DrayTek",
	"00507F": "DrayTek",
	"C83A35": "Tenda",
	"002590": "Supermicro",
	"0CC47A": "Supermicro",
	"AC1F6B": "Supermicro",
	"001B8C": "Aruba / HPE",
	"24DEC6": "Aruba / HPE",
	"F0D5BF": "Amazon",
	"40B4CD": "Amazon",
	"74C246": "Amazon",
	"000E58": "Sonos",
	"5CAAFD": "Sonos",
	"B8E937": "Sonos",
	"00E091": "LG Electronics",
	"C4366C": "LG Electronics",
	"B83E59": "Roku",
	"D83134": "Roku",
}
