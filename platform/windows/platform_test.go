//go:build windows

package windows

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/multiagent"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
)

func TestWindowTitleMatchesConversation(t *testing.T) {
	cases := []struct {
		win, target string
		want        bool
	}{
		{"Gemini Iris - WittyWorkGo - Antigravity", "Gemini Iris", true},
		{"Code Localization And Err... - WittyWorkGo - Antigravity", "Code Localization And Error…", true},
		{"Code Localization And Err...", "Code Localization And Error Handling", true},
		{"Other Chat - WittyWorkGo - Antigravity", "Gemini Iris", false},
		{"", "Gemini Iris", false},
	}
	for _, tc := range cases {
		if got := WindowTitleMatchesConversation(tc.win, tc.target); got != tc.want {
			t.Errorf("WindowTitleMatchesConversation(%q, %q) = %v, want %v", tc.win, tc.target, got, tc.want)
		}
	}
}

func TestPerceptualVolumeAndOverlayRendering(t *testing.T) {
	if volumeToGain(0) != 0 || volumeToGain(100) != 1.0 {
		t.Fatalf("unexpected boundary gain values")
	}
	g50 := volumeToGain(50)
	if g50 <= 0.30 || g50 >= 0.45 {
		t.Fatalf("expected perceptual 50%% gain ~0.39, got %.3f", g50)
	}

	// Render a static alpha PNG + 4 fairy wisps + anime badge + multi-ADE inbox popover.
	const w, h = 240, 430
	dst := make([]byte, w*h*4)

	// Synthetic centered opaque circle avatar with transparent background.
	srcData := make([]byte, 120*200*4)
	for y := 0; y < 200; y++ {
		for x := 0; x < 120; x++ {
			dx := float64(x-60) / 36.0
			dy := float64(y-100) / 72.0
			if dx*dx+dy*dy <= 1.0 {
				off := (y*120 + x) * 4
				srcData[off] = 220   // B
				srcData[off+1] = 170 // G
				srcData[off+2] = 150 // R
				srcData[off+3] = 255 // A
			}
		}
	}
	snap := RenderSnapshot{
		FrameA: &VideoFrame{Width: 120, Height: 200, Stride: 120 * 4, IsNV12: false, Data: srcData},
		KeyA:   false,
	}

	eng := multiagent.NewEngine(multiagent.DefaultConfig())
	sessions := []schema.SessionSnapshot{
		{Key: "ag:c1", SourceLabel: "AG", Title: "AAF Phase 2", State: schema.StateWorking},
		{Key: "witty:c2", SourceLabel: "Witty", Title: "Localization Fix", State: schema.StateDone, Unread: true, UnreadState: schema.StateDone},
		{Key: "codex:c3", SourceLabel: "Codex", Title: "SQL Migration", State: schema.StateAsking, Unread: true, UnreadState: schema.StateAsking, Question: "是否允许执行 DROP？"},
		{Key: "claude:c4", SourceLabel: "Claude", Title: "Unit Tests", State: schema.StateError, Unread: true, UnreadState: schema.StateError, Detail: "Exit code 1"},
	}
	var scene multiagent.SceneFrame
	for i := 0; i < 8; i++ {
		scene = eng.Step(sessions, 1.0+float64(i)*0.22)
	}

	RenderCharacterLayer(dst, w, h, snap, RenderParams{
		Scale:      1.0,
		TimeSec:    2.54,
		MultiAgent: scene,
	})

	hits := RenderUIOverlay(dst, UIOverlayInput{
		WinW:      w,
		WinH:      h,
		DPIScale:  1.0,
		Behavior:  "home",
		State:     schema.StateWorking,
		CurScale:  1.0,
		Unread:    sessions[1:],
		InboxOpen: true,
		TimeSec:   2.54,
	})
	if len(hits) < 4 {
		t.Fatalf("expected badge + clear_all + inbox rows hits, got %d", len(hits))
	}

	// Verify non-zero rendered pixels in output BGRA buffer.
	nonZero := 0
	for i := 3; i < len(dst); i += 4 {
		if dst[i] > 0 {
			nonZero++
		}
	}
	if nonZero < 5000 {
		t.Fatalf("expected substantial rendered pixels, got %d", nonZero)
	}
}

func TestNativeCompositorVisualPreviewIfIrisAssetExists(t *testing.T) {
	idleMP4 := `D:\Development\GeminiIris\assets\video\green_idle_loop.mp4`
	if _, err := os.Stat(idleMP4); err != nil {
		t.Skip("local GeminiIris reference asset not present; skipping visual preview export")
	}
	rd, err := openMFVideoReader(idleMP4)
	if err != nil {
		t.Fatalf("openMFVideoReader: %v", err)
	}
	defer rd.Close()

	var frameBuf []byte
	for i := 0; i < 6; i++ {
		b, _, eof, err := rd.NextFrameInto(rd.buf)
		if err != nil || eof {
			t.Fatalf("NextFrameInto: err=%v eof=%v", err, eof)
		}
		frameBuf = b
	}
	fr := &VideoFrame{
		Width:  rd.width,
		Height: rd.height,
		Stride: rd.stride,
		IsNV12: rd.isNV12,
		Data:   append([]byte(nil), frameBuf...),
	}

	const w, h = 360, 645
	dst := make([]byte, w*h*4)

	eng := multiagent.NewEngine(multiagent.DefaultConfig())
	sessions := []schema.SessionSnapshot{
		{Key: "ag:c1", SourceLabel: "AG", Title: "AAF Native Runtime", State: schema.StateWorking},
		{Key: "witty:c2", SourceLabel: "Witty", Title: "PR Review", State: schema.StateDone, Unread: true, UnreadState: schema.StateDone},
		{Key: "codex:c3", SourceLabel: "Codex", Title: "Refactor Core", State: schema.StateAsking, Unread: true, UnreadState: schema.StateAsking, Question: "需要确认迁移方案"},
		{Key: "claude:c4", SourceLabel: "Claude", Title: "Build Pipeline", State: schema.StateError, Unread: true, UnreadState: schema.StateError},
	}
	var scene multiagent.SceneFrame
	for i := 0; i < 12; i++ {
		scene = eng.Step(sessions, 0.8+float64(i)*0.18)
	}

	RenderCharacterLayer(dst, w, h, RenderSnapshot{FrameA: fr, KeyA: true}, RenderParams{
		Scale:      1.0,
		TimeSec:    2.96,
		MultiAgent: scene,
	})
	RenderUIOverlay(dst, UIOverlayInput{
		WinW:     w,
		WinH:     h,
		DPIScale: 1.5,
		Behavior: "home",
		State:    schema.StateIdle,
		CurScale: 1.0,
		Unread:   sessions[1:],
		Bubble:   stage.BubbleState{},
		TimeSec:  2.96,
	})

	if outDir := os.Getenv("AAF_PREVIEW_OUT"); outDir != "" {
		// Composite onto a calm dark-indigo backdrop so fairy wisps, tapered trails & hairline rim-light are crystal clear.
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		bgR, bgG, bgB := float64(22), float64(24), float64(42)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				off := (y*w + x) * 4
				pb := float64(dst[off])
				pg := float64(dst[off+1])
				pr := float64(dst[off+2])
				pa := float64(dst[off+3]) / 255.0
				inv := 1.0 - pa
				img.SetNRGBA(x, y, color.NRGBA{
					R: clampByte(pr + bgR*inv),
					G: clampByte(pg + bgG*inv),
					B: clampByte(pb + bgB*inv),
					A: 255,
				})
			}
		}
		_ = os.MkdirAll(outDir, 0o755)
		outPath := filepath.Join(outDir, "aaf_phase2_native_preview.png")
		f, err := os.Create(outPath)
		if err != nil {
			t.Fatalf("create preview png: %v", err)
		}
		defer func() { _ = f.Close() }()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode preview png: %v", err)
		}
		t.Logf("wrote native preview to %s", outPath)
	}
}

func TestHasAdjacentMonitorDualScreen(t *testing.T) {
	// Real dual-monitor layout: primary landscape (left) + vertical portrait (right, negative top Y).
	disp1 := MonitorInfo{
		Bounds:  Rect{Left: 0, Top: 0, Right: 3072, Bottom: 1728},
		Work:    Rect{Left: 0, Top: 0, Right: 3072, Bottom: 1680},
		Primary: true,
	}
	disp2 := MonitorInfo{
		Bounds:  Rect{Left: 3072, Top: -1092, Right: 4800, Bottom: 1980},
		Work:    Rect{Left: 3072, Top: -1092, Right: 4800, Bottom: 1980},
		Primary: false,
	}
	all := []MonitorInfo{disp1, disp2}

	if !HasAdjacentMonitor(disp1, all, "right") {
		t.Fatalf("expected DISPLAY1 right edge to detect adjacent DISPLAY2 seam")
	}
	if HasAdjacentMonitor(disp1, all, "left") {
		t.Fatalf("expected DISPLAY1 left edge to be an outer bezel, not a seam")
	}
	if !HasAdjacentMonitor(disp2, all, "left") {
		t.Fatalf("expected DISPLAY2 left edge to detect adjacent DISPLAY1 seam")
	}
	if HasAdjacentMonitor(disp2, all, "right") {
		t.Fatalf("expected DISPLAY2 right edge to be an outer bezel, not a seam")
	}

	// Single monitor should report no seams on either side.
	single := []MonitorInfo{disp1}
	if HasAdjacentMonitor(disp1, single, "left") || HasAdjacentMonitor(disp1, single, "right") {
		t.Fatalf("single monitor must not report any adjacent seam")
	}
}

func TestClipHorizontalOverhangAndEdgeRecovery(t *testing.T) {
	// 1. Verify internal seam clipping zeroes overhanging columns while preserving interior pixels.
	const w, h = 20, 4
	buf := make([]byte, w*h*4)
	for i := range buf {
		buf[i] = 200
	}
	ClipHorizontalOverhang(buf, w, h, 3, 4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := (y*w + x) * 4
			clipped := x < 3 || x >= w-4
			if clipped && (buf[off] != 0 || buf[off+1] != 0 || buf[off+2] != 0 || buf[off+3] != 0) {
				t.Fatalf("expected pixel (%d,%d) to be zeroed by seam clip", x, y)
			}
			if !clipped && buf[off+3] != 200 {
				t.Fatalf("expected interior pixel (%d,%d) preserved, got alpha=%d", x, y, buf[off+3])
			}
		}
	}

	// 2. Verify bright white/pink pixel blended in the chroma transition band with #00FF00
	// does NOT get double-premultiplied into a dark grey/black halo.
	// ~65% white (1,1,1) + 35% pure green (0,1,0) -> observed (0.65, 1.0, 0.65).
	pr, pg, pb, pa := chromaKeyRGBA(0.65, 1.0, 0.65, 1.0, true)
	if pa <= 0.1 || pa >= 0.95 {
		t.Fatalf("expected partial edge alpha for transition white-on-green, got %.3f", pa)
	}
	// Straight R = pr / pa should stay bright (>= 0.90), never darkened by double-premul!
	if pr/pa < 0.90 || pb/pa < 0.90 {
		t.Fatalf("expected bright straight edge color (no black halo), got premul=(%.3f,%.3f,%.3f,a=%.3f)", pr, pg, pb, pa)
	}
	if pg > pr+0.05 {
		t.Fatalf("expected green spill suppressed on edge, got pg=%.3f vs pr=%.3f", pg, pr)
	}
}
