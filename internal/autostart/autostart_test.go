package autostart

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatLinuxDesktopEntry(t *testing.T) {
	out := FormatLinuxDesktopEntry(`/opt/my "app"/lan-radar$1%2`)
	for _, want := range []string{
		"[Desktop Entry]",
		"Type=Application",
		"Version=1.0",
		"Name=LAN Radar",
		`Exec="/opt/my \"app\"/lan-radar\$1%%2"`,
		"Icon=lan-radar",
		"Terminal=false",
		"X-GNOME-Autostart-enabled=true",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("desktop entry missing %q:\n%s", want, out)
		}
	}
}

func TestFormatMacLaunchAgentPlist(t *testing.T) {
	exe := `/Applications/LAN & Radar <v6>.app/Contents/MacOS/lan-radar`
	out := FormatMacLaunchAgentPlist(exe)
	if !strings.Contains(out, "<string>com.lanradar.app</string>") || !strings.Contains(out, "<true/>") {
		t.Fatalf("plist missing expected fields:\n%s", out)
	}
	var parsed struct {
		Dict struct {
			Strings []string `xml:"string"`
			Array   struct {
				Strings []string `xml:"string"`
			} `xml:"array"`
		} `xml:"dict"`
	}
	if err := xml.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("plist is invalid XML: %v\n%s", err, out)
	}
	if len(parsed.Dict.Array.Strings) != 1 || parsed.Dict.Array.Strings[0] != exe {
		t.Fatalf("plist ProgramArguments mismatch: got %q want %q", parsed.Dict.Array.Strings, exe)
	}
}

func TestFormatWindowsRunValue(t *testing.T) {
	got := FormatWindowsRunValue(`C:\Program Files\LAN Radar\lan-radar.exe`)
	want := `"C:\Program Files\LAN Radar\lan-radar.exe"`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAutostartFileLifecycle(t *testing.T) {
	dir := t.TempDir()

	// Linux .desktop lifecycle
	if err := setLinuxDesktopFile(dir, "/usr/bin/lan-radar", true); err != nil {
		t.Fatalf("enable linux failed: %v", err)
	}
	linuxPath := filepath.Join(dir, LinuxDesktopFile)
	if data, err := os.ReadFile(linuxPath); err != nil || !strings.Contains(string(data), `Exec="/usr/bin/lan-radar"`) {
		t.Fatalf("linux file unexpected: err=%v data=%q", err, string(data))
	}
	if err := setLinuxDesktopFile(dir, "", false); err != nil {
		t.Fatalf("disable linux failed: %v", err)
	}
	if _, err := os.Stat(linuxPath); !os.IsNotExist(err) {
		t.Fatalf("expected linux file removed, got err=%v", err)
	}
	// Idempotent disable
	if err := setLinuxDesktopFile(dir, "", false); err != nil {
		t.Fatalf("idempotent disable linux failed: %v", err)
	}

	// macOS plist lifecycle
	if err := setMacPlistFile(dir, "/Applications/LAN Radar.app/Contents/MacOS/lan-radar", true); err != nil {
		t.Fatalf("enable mac failed: %v", err)
	}
	macPath := filepath.Join(dir, MacPlistFile)
	if data, err := os.ReadFile(macPath); err != nil || !strings.Contains(string(data), "com.lanradar.app") {
		t.Fatalf("mac file unexpected: err=%v data=%q", err, string(data))
	}
	if err := setMacPlistFile(dir, "", false); err != nil {
		t.Fatalf("disable mac failed: %v", err)
	}
	if _, err := os.Stat(macPath); !os.IsNotExist(err) {
		t.Fatalf("expected mac file removed, got err=%v", err)
	}
	if err := setMacPlistFile(dir, "", false); err != nil {
		t.Fatalf("idempotent disable mac failed: %v", err)
	}
}
