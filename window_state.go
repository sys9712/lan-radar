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

	validPos := false
	switch len(screens) {
	case 0:
		validPos = ws.X >= 0 && ws.X <= 3840 && ws.Y >= 0 && ws.Y <= 2160
	case 1:
		validPos = ws.X >= -50 && ws.X <= screens[0].Width-100 &&
			ws.Y >= -50 && ws.Y <= screens[0].Height-100
	default:
		var sumW, sumH int
		for _, s := range screens {
			sumW += s.Width
			sumH += s.Height
		}
		validPos = ws.X >= -sumW && ws.X <= sumW-100 &&
			ws.Y >= -sumH && ws.Y <= sumH-100
	}
	if !validPos {
		return width, height, false, 0, 0, maximised
	}
	return width, height, true, ws.X, ws.Y, maximised
}

// validateMiniWindowPosition sanitizes the floating mini-monitor window position.
func validateMiniWindowPosition(ms model.MiniWindowState, screens []screenBounds) (usePos bool, x, y int) {
	if !ms.HasPos || ms.X <= minimizedCoordGuard || ms.Y <= minimizedCoordGuard {
		return false, 0, 0
	}
	validPos := false
	switch len(screens) {
	case 0:
		validPos = ms.X >= 0 && ms.X <= 3840 && ms.Y >= 0 && ms.Y <= 2160
	case 1:
		validPos = ms.X >= -40 && ms.X <= screens[0].Width-80 &&
			ms.Y >= -40 && ms.Y <= screens[0].Height-80
	default:
		var sumW, sumH int
		for _, s := range screens {
			sumW += s.Width
			sumH += s.Height
		}
		validPos = ms.X >= -sumW && ms.X <= sumW-80 &&
			ms.Y >= -sumH && ms.Y <= sumH-80
	}
	if !validPos {
		return false, 0, 0
	}
	return true, ms.X, ms.Y
}
