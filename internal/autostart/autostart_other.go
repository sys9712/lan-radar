//go:build !linux && !darwin && !windows

package autostart

import "errors"

func setEnabled(_ string, _ bool) error {
	return errors.New("此作業系統尚未支援開機自動啟動")
}

func isEnabled() (bool, error) {
	return false, nil
}
