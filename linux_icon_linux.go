//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// ensureLinuxDesktopEntry installs the 256x256 icon and .desktop file into ~/.local/share/
// so Wayland (GNOME/KDE) and Linux launchers properly display the custom app icon.
func ensureLinuxDesktopEntry(iconPNG []byte) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return
	}
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}

	iconDir := filepath.Join(home, ".local", "share", "icons", "hicolor", "256x256", "apps")
	iconPath := filepath.Join(iconDir, "lan-radar.png")
	if err := os.MkdirAll(iconDir, 0o755); err == nil {
		_ = os.WriteFile(iconPath, iconPNG, 0o644)
	}

	appDir := filepath.Join(home, ".local", "share", "applications")
	desktopPath := filepath.Join(appDir, "lan-radar.desktop")
	if err := os.MkdirAll(appDir, 0o755); err == nil {
		content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=LAN Radar
Comment=Cross-platform LAN network scanner and network toolbox
Exec="%s"
Icon=%s
Terminal=false
Categories=Network;Utility;
StartupWMClass=lan-radar
`, exePath, iconPath)
		_ = os.WriteFile(desktopPath, []byte(content), 0o644)
	}
}
