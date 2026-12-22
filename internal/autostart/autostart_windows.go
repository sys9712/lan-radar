//go:build windows

package autostart

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"
)

func setEnabled(exePath string, enabled bool) error {
	if !enabled {
		k, err := registry.OpenKey(registry.CURRENT_USER, WinRegKeyPath, registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer k.Close()
		err = k.DeleteValue(WinRegValueName)
		if errors.Is(err, registry.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, WinRegKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(WinRegValueName, FormatWindowsRunValue(exePath))
}

func isEnabled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, WinRegKeyPath, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()
	val, _, err := k.GetStringValue(WinRegValueName)
	if errors.Is(err, registry.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return val != "", nil
}
