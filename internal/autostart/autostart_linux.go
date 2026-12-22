//go:build linux

package autostart

import (
	"errors"
	"os"
	"path/filepath"
)

func linuxAutostartDir() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfgDir, "autostart"), nil
}

func setEnabled(exePath string, enabled bool) error {
	dir, err := linuxAutostartDir()
	if err != nil {
		return err
	}
	return setLinuxDesktopFile(dir, exePath, enabled)
}

func isEnabled() (bool, error) {
	dir, err := linuxAutostartDir()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(filepath.Join(dir, LinuxDesktopFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
