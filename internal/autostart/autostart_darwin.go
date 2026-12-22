//go:build darwin

package autostart

import (
	"errors"
	"os"
	"path/filepath"
)

func macLaunchAgentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents"), nil
}

func setEnabled(exePath string, enabled bool) error {
	dir, err := macLaunchAgentsDir()
	if err != nil {
		return err
	}
	return setMacPlistFile(dir, exePath, enabled)
}

func isEnabled() (bool, error) {
	dir, err := macLaunchAgentsDir()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(filepath.Join(dir, MacPlistFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
