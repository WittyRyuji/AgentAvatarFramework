//go:build windows

package main

import (
	"math"
	"testing"

	win "github.com/WittyRyuji/AgentAvatarFramework/platform/windows"
)

func TestComputeWindowTopPlacementMultiMonitor(t *testing.T) {
	const (
		physW = 240
		physH = 430
	)

	// 1. Primary monitor with plenty of headroom -> full scale 1.0, ledge aligned to fgRC.Top.
	wa1 := win.Rect{Left: 0, Top: 0, Right: 3072, Bottom: 1680}
	fg1 := win.Rect{Left: 400, Top: 320, Right: 1800, Bottom: 1200}
	x1, y1, sc1 := computeWindowTopPlacement(fg1, wa1, physW, physH, 0.62, 1.0, defaultAnchors(), 0)
	if math.Abs(sc1-1.0) > 1e-6 {
		t.Fatalf("expected full scale 1.0 with 320px headroom, got %.3f", sc1)
	}
	wantY1 := int(fg1.Top) - int(math.Round(float64(physH)*0.399))
	if y1 != wantY1 {
		t.Fatalf("expected y=%d, got %d", wantY1, y1)
	}
	if x1+physW/2 < int(fg1.Left) || x1+physW/2 > int(fg1.Right) {
		t.Fatalf("expected centerX inside window [%d,%d], got %d", fg1.Left, fg1.Right, x1+physW/2)
	}

	// 2. Maximized / tight-headroom window (Top == wa.Top) -> clamped cleanly to min scale 0.42.
	fgMax := win.Rect{Left: 0, Top: 0, Right: 3072, Bottom: 1680}
	_, _, scMax := computeWindowTopPlacement(fgMax, wa1, physW, physH, 0.5, 1.0, defaultAnchors(), 0)
	if math.Abs(scMax-0.42) > 1e-6 {
		t.Fatalf("expected clamped min scale 0.42 when headroom=0, got %.3f", scMax)
	}

	// 3. Secondary vertical monitor with negative Top Y (-1092).
	wa2 := win.Rect{Left: 3072, Top: -1092, Right: 4800, Bottom: 1980}
	fg2 := win.Rect{Left: 3200, Top: -600, Right: 4600, Bottom: 800}
	x2, y2, sc2 := computeWindowTopPlacement(fg2, wa2, physW, physH, 0.62, 1.0, defaultAnchors(), 0)
	if math.Abs(sc2-1.0) > 1e-6 {
		t.Fatalf("expected full scale 1.0 on secondary monitor (492px headroom), got %.3f", sc2)
	}
	wantY2 := int(fg2.Top) - int(math.Round(float64(physH)*0.399))
	if y2 != wantY2 {
		t.Fatalf("expected y2=%d on negative-Y monitor, got %d", wantY2, y2)
	}
	if x2+physW/2 < int(fg2.Left) || x2+physW/2 > int(fg2.Right) {
		t.Fatalf("expected secondary monitor centerX inside [%d,%d], got %d", fg2.Left, fg2.Right, x2+physW/2)
	}
}

func TestComputeSidePeekPlacementMirroredAndSeamClip(t *testing.T) {
	const (
		physW = 300
		dpi   = 1.5
	)
	bounds := win.Rect{Left: 0, Top: 0, Right: 2560, Bottom: 1440}
	work := win.Rect{Left: 0, Top: 0, Right: 2560, Bottom: 1380}
	anc := defaultAnchors()
	anc.SideInset = 0.05
	anc.SideOffsetPx = 4 // pack default

	// Base without user offset
	xr0, _, _, clipR0 := computeSidePeekPlacement("peek_right", bounds, work, true, true, physW, dpi, anc, 0)
	xl0, _, clipL0, _ := computeSidePeekPlacement("peek_left", bounds, work, true, true, physW, dpi, anc, 0)

	// Add user offset +10 logical px (= +15 physical px at 150% DPI):
	// right must move +15px (deeper right into edge), left must mirror -15px (deeper left into edge).
	xr1, _, _, clipR1 := computeSidePeekPlacement("peek_right", bounds, work, true, true, physW, dpi, anc, 10)
	xl1, _, clipL1, _ := computeSidePeekPlacement("peek_left", bounds, work, true, true, physW, dpi, anc, 10)

	if xr1-xr0 != 15 {
		t.Fatalf("expected peek_right +15px shift, got %d (xr0=%d xr1=%d)", xr1-xr0, xr0, xr1)
	}
	if xl1-xl0 != -15 {
		t.Fatalf("expected peek_left mirrored -15px shift, got %d (xl0=%d xl1=%d)", xl1-xl0, xl0, xl1)
	}
	if clipR1-clipR0 != 15 || clipL1-clipL0 != 15 {
		t.Fatalf("expected symmetric seam clip growth of 15px, got dR=%d dL=%d", clipR1-clipR0, clipL1-clipL0)
	}

	// Negative offset pulls inward symmetrically.
	xrNeg, _, _, _ := computeSidePeekPlacement("peek_right", bounds, work, false, false, physW, 1.0, defaultAnchors(), -8)
	xrZero, _, _, _ := computeSidePeekPlacement("peek_right", bounds, work, false, false, physW, 1.0, defaultAnchors(), 0)
	xlNeg, _, _, _ := computeSidePeekPlacement("peek_left", bounds, work, false, false, physW, 1.0, defaultAnchors(), -8)
	xlZero, _, _, _ := computeSidePeekPlacement("peek_left", bounds, work, false, false, physW, 1.0, defaultAnchors(), 0)
	if xrNeg-xrZero != -8 || xlNeg-xlZero != 8 {
		t.Fatalf("expected mirrored inward pull (-8/+8), got right=%d left=%d", xrNeg-xrZero, xlNeg-xlZero)
	}
}

func TestComputeTaskbarAndWindowTopOffsets(t *testing.T) {
	wa := win.Rect{Left: 0, Top: 0, Right: 2560, Bottom: 1380}
	fg := win.Rect{Left: 300, Top: 320, Right: 1700, Bottom: 1100}
	anc := defaultAnchors()
	anc.WindowTopOffsetPx = 2
	anc.TaskbarOffsetPx = -3

	_, topBase, _ := computeWindowTopPlacement(fg, wa, 300, 430, 0.5, 1.25, defaultAnchors(), 0)
	_, topShifted, _ := computeWindowTopPlacement(fg, wa, 300, 430, 0.5, 1.25, anc, 6) // total +8 * 1.25 = +10px
	if topShifted-topBase != 10 {
		t.Fatalf("expected window_top +10px shift, got %d", topShifted-topBase)
	}

	barBase := computeTaskbarPeekY(wa, 430, 1.5, defaultAnchors(), 0)
	barShifted := computeTaskbarPeekY(wa, 430, 1.5, anc, -5) // total -8 * 1.5 = -12px
	if barShifted-barBase != -12 {
		t.Fatalf("expected taskbar -12px shift, got %d", barShifted-barBase)
	}
}

func TestWindowTopMenuFitsVisibleAvatarArea(t *testing.T) {
	for _, wa := range []win.Rect{
		{Left: 0, Top: 0, Right: 1920, Bottom: 1040},
		{Left: -1920, Top: -1080, Right: 0, Bottom: -40},
	} {
		const w, h = 190, 340
		x, y, sc := computeWindowTopPlacement(wa, wa, w, h, 0.62, 1, defaultAnchors(), 0)
		insets := windowTopSafeInsets(x, y, w, h, wa)
		hits := win.RenderUIOverlay(make([]byte, w*h*4), win.UIOverlayInput{
			WinW: w, WinH: h, DPIScale: 1, Behavior: "peek_window_top", CurScale: sc, SafeInsets: insets,
			Menu: win.ContextMenuState{Open: true, AnchorX: w / 2, AnchorY: h / 2,
				Caps: win.MenuCapabilities{HasStroll: true, HasPeekSide: true, HasPeekTop: true, HasPeekBottom: true, PackCount: 2}},
		})
		foundQuit := false
		for _, hit := range hits {
			if hit.ID == "m_quit" {
				foundQuit = true
				if hit.Y < int(math.Ceil(insets.Top*h)) || hit.Y+hit.H > h {
					t.Fatalf("monitor %+v: exit action cropped: %+v; viewport=%dx%d insets=%+v", wa, hit, w, h, insets)
				}
			}
		}
		if !foundQuit {
			t.Fatal("exit action missing")
		}
	}
}
