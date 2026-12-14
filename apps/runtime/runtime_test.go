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
	x1, y1, sc1 := computeWindowTopPlacement(fg1, wa1, physW, physH, 0.62, defaultAnchors())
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
	_, _, scMax := computeWindowTopPlacement(fgMax, wa1, physW, physH, 0.5, defaultAnchors())
	if math.Abs(scMax-0.42) > 1e-6 {
		t.Fatalf("expected clamped min scale 0.42 when headroom=0, got %.3f", scMax)
	}

	// 3. Secondary vertical monitor with negative Top Y (-1092).
	wa2 := win.Rect{Left: 3072, Top: -1092, Right: 4800, Bottom: 1980}
	fg2 := win.Rect{Left: 3200, Top: -600, Right: 4600, Bottom: 800}
	x2, y2, sc2 := computeWindowTopPlacement(fg2, wa2, physW, physH, 0.62, defaultAnchors())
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
