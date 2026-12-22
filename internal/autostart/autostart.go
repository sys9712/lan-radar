package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	AppName          = "LAN Radar"
	LinuxDesktopFile = "lan-radar.desktop"
	MacPlistFile     = "com.lanradar.app.plist"
	MacLabel         = "com.lanradar.app"
	WinRegKeyPath    = `Software\Microsoft\Windows\CurrentVersion\Run`
	WinRegValueName  = "LANRadar"
)

// FormatLinuxDesktopEntry renders a freedesktop.org autostart .desktop file.
func FormatLinuxDesktopEntry(exePath string) string {
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
		`%`, `%%`,
	).Replace(exePath)
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=%s
Comment=LAN network scanner and monitor
Exec="%s"
Icon=lan-radar
Terminal=false
X-GNOME-Autostart-enabled=true
`, AppName, escaped)
}

// FormatMacLaunchAgentPlist renders a macOS user LaunchAgent property list.
func FormatMacLaunchAgentPlist(exePath string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(exePath))
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<false/>
</dict>
</plist>
`, MacLabel, buf.String())
}

// FormatWindowsRunValue returns the quoted executable path for HKCU Run.
func FormatWindowsRunValue(exePath string) string {
	return fmt.Sprintf(`"%s"`, exePath)
}

func setLinuxDesktopFile(autostartDir, exePath string, enabled bool) error {
	path := filepath.Join(autostartDir, LinuxDesktopFile)
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(autostartDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(FormatLinuxDesktopEntry(exePath)), 0o644)
}

func setMacPlistFile(launchAgentsDir, exePath string, enabled bool) error {
	path := filepath.Join(launchAgentsDir, MacPlistFile)
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(launchAgentsDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(FormatMacLaunchAgentPlist(exePath)), 0o644)
}

// SetEnabled enables or disables launching the current executable at user login.
func SetEnabled(enabled bool) error {
	exePath := ""
	if enabled {
		p, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			p = resolved
		}
		exePath = p
	}
	return setEnabled(exePath, enabled)
}

// IsEnabled reports whether launch-at-login is currently configured for the user.
func IsEnabled() (bool, error) {
	return isEnabled()
}
