package main

import "github.com/sys9712/lan-radar/internal/model"

const (
	defaultWindowWidth  = 1280
	defaultWindowHeight = 820
	minWindowWidth      = 1024
	minWindowHeight     = 680
	maxReasonableSize   = 10000
	minimizedCoordGuard = -10000
)

type screenBounds struct {
	Width  int
	Height int
}

func isPosOnScreens(x, y, negMargin, posMargin int, screens []screenBounds) bool {
	if len(screens) == 0 {
		return x >= 0 && x <= 3840 && y >= 0 && y <= 2160
	}
	if len(screens) == 1 {
		return x >= -negMargin && x <= screens[0].Width-posMargin &&
			y >= -negMargin && y <= screens[0].Height-posMargin
	}
	var sumW, sumH int
	for _, s := range screens {
		sumW += s.Width
		sumH += s.Height
	}
	return x >= -sumW && x <= sumW-posMargin &&
		y >= -sumH && y <= sumH-posMargin
}

// validateWindowState sanitizes persisted window geometry against current monitors.
// When usePos is false, the caller should center the window instead of restoring X/Y.
func validateWindowState(ws model.WindowState, screens []screenBounds) (width, height int, usePos bool, x, y int, maximised bool) {
	width = ws.Width
	height = ws.Height
	if width <= 0 || width > maxReasonableSize {
		width = defaultWindowWidth
	}
	if height <= 0 || height > maxReasonableSize {
		height = defaultWindowHeight
	}
	if width < minWindowWidth {
		width = minWindowWidth
	}
	if height < minWindowHeight {
		height = minWindowHeight
	}

	var maxW, maxH int
	for _, s := range screens {
		if s.Width > maxW {
			maxW = s.Width
		}
		if s.Height > maxH {
			maxH = s.Height
		}
	}
	if maxW >= minWindowWidth && width > maxW {
		width = maxW
	}
	if maxH >= minWindowHeight && height > maxH {
		height = maxH
	}

	maximised = ws.Maximised
	if !ws.HasPos || ws.X <= minimizedCoordGuard || ws.Y <= minimizedCoordGuard {
		return width, height, false, 0, 0, maximised
	}
	if !isPosOnScreens(ws.X, ws.Y, 50, 100, screens) {
		return width, height, false, 0, 0, maximised
	}
	return width, height, true, ws.X, ws.Y, maximised
}

// validateMiniWindowPosition sanitizes the floating mini-monitor window position.
func validateMiniWindowPosition(ms model.MiniWindowState, screens []screenBounds) (usePos bool, x, y int) {
	if !ms.HasPos || ms.X <= minimizedCoordGuard || ms.Y <= minimizedCoordGuard {
		return false, 0, 0
	}
	if !isPosOnScreens(ms.X, ms.Y, 40, 80, screens) {
		return false, 0, 0
	}
	return true, ms.X, ms.Y
}
