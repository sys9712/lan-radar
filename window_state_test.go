package main

import (
	"testing"

	"github.com/sys9712/lan-radar/internal/model"
)

func TestValidateWindowState(t *testing.T) {
	single := []screenBounds{{Width: 1920, Height: 1080}}

	// Valid restore on single monitor
	w, h, usePos, x, y, max := validateWindowState(
		model.WindowState{Width: 1400, Height: 900, X: 100, Y: 80, HasPos: true, Maximised: false},
		single,
	)
	if w != 1400 || h != 900 || !usePos || x != 100 || y != 80 || max {
		t.Fatalf("unexpected valid restore: w=%d h=%d usePos=%v x=%d y=%d max=%v", w, h, usePos, x, y, max)
	}

	// Off-screen position (e.g. unplugged 2nd monitor)
	_, _, usePos, _, _, _ = validateWindowState(
		model.WindowState{Width: 1280, Height: 820, X: 2200, Y: 100, HasPos: true},
		single,
	)
	if usePos {
		t.Fatalf("expected off-screen single-monitor position to be rejected")
	}

	// Windows minimized -32000 coordinate rejected
	_, _, usePos, _, _, _ = validateWindowState(
		model.WindowState{Width: 1280, Height: 820, X: -32000, Y: -32000, HasPos: true},
		single,
	)
	if usePos {
		t.Fatalf("expected -32000 minimized position to be rejected")
	}

	// Undersized clamped to minimum 1024x680
	w, h, _, _, _, _ = validateWindowState(
		model.WindowState{Width: 500, Height: 300, HasPos: false},
		single,
	)
	if w != 1024 || h != 680 {
		t.Fatalf("expected clamp to 1024x680, got %dx%d", w, h)
	}

	// Oversized clamped to screen bounds
	w, h, _, _, _, max = validateWindowState(
		model.WindowState{Width: 3000, Height: 2000, HasPos: false, Maximised: true},
		single,
	)
	if w != 1920 || h != 1080 || !max {
		t.Fatalf("expected clamp to 1920x1080 with maximised=true, got %dx%d max=%v", w, h, max)
	}

	// Corrupt huge size falls back to defaults, then clamped if needed
	w, h, _, _, _, _ = validateWindowState(
		model.WindowState{Width: 20000, Height: -5},
		single,
	)
	if w != 1280 || h != 820 {
		t.Fatalf("expected corrupt size fallback 1280x820, got %dx%d", w, h)
	}

	// Multi-monitor allows negative/extended coordinates within combined bounds
	dual := []screenBounds{{Width: 1920, Height: 1080}, {Width: 1920, Height: 1080}}
	_, _, usePos, x, y, _ = validateWindowState(
		model.WindowState{Width: 1280, Height: 820, X: 2100, Y: 50, HasPos: true},
		dual,
	)
	if !usePos || x != 2100 || y != 50 {
		t.Fatalf("expected dual-monitor position accepted, got usePos=%v (%d,%d)", usePos, x, y)
	}
}

func TestValidateMiniWindowPosition(t *testing.T) {
	single := []screenBounds{{Width: 1920, Height: 1080}}

	ok, x, y := validateMiniWindowPosition(model.MiniWindowState{X: 1560, Y: 40, HasPos: true}, single)
	if !ok || x != 1560 || y != 40 {
		t.Fatalf("expected valid mini pos, got ok=%v (%d,%d)", ok, x, y)
	}

	ok, _, _ = validateMiniWindowPosition(model.MiniWindowState{X: 2200, Y: 40, HasPos: true}, single)
	if ok {
		t.Fatalf("expected off-screen mini pos rejected")
	}

	ok, _, _ = validateMiniWindowPosition(model.MiniWindowState{X: -32000, Y: -32000, HasPos: true}, single)
	if ok {
		t.Fatalf("expected minimized mini pos rejected")
	}
}
