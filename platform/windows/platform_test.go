//go:build windows

package windows

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/multiagent"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
)

func TestContextMenuFitsSafeArea(t *testing.T) {
	for _, dpi := range []float64{1, 1.25, 1.5, 2} {
		for _, size := range [][2]int{{190, 340}, {240, 430}, {300, 535}} {
			for _, safe := range []SafeInsets{{}, {Top: 95.0 / 340}, {Left: 0.45}, {Right: 0.45}, {Bottom: 0.65}} {
				w, h := int(math.Round(float64(size[0])*dpi)), int(math.Round(float64(size[1])*dpi))
				hits := RenderUIOverlay(make([]byte, w*h*4), UIOverlayInput{
					WinW: w, WinH: h, DPIScale: dpi, SafeInsets: safe, Behavior: "peek_window_top", CurScale: 0.42,
					Menu: ContextMenuState{Open: true, AnchorX: w - 1, AnchorY: h - 1,
						Caps: MenuCapabilities{HasStroll: true, HasPeekSide: true, HasPeekTop: true, HasPeekBottom: true, PackCount: 2}},
				})
				found := map[string]bool{}
				for _, hit := range hits {
					found[hit.ID] = true
					if hit.W <= 0 || hit.H <= 0 || hit.X < int(math.Ceil(safe.Left*float64(w))) ||
						hit.Y < int(math.Ceil(safe.Top*float64(h))) ||
						hit.X+hit.W > w-int(math.Ceil(safe.Right*float64(w))) ||
						hit.Y+hit.H > h-int(math.Ceil(safe.Bottom*float64(h))) {
						t.Fatalf("dpi=%.2f size=%v safe=%+v: cropped or unusable control %+v", dpi, size, safe, hit)
					}
				}
				for _, id := range []string{"m_audio", "m_vol_slider", "m_stroll", "m_pin", "b_stroll", "b_side", "b_top", "b_bot", "b_home", "s_s", "s_m", "s_l", "m_next_pack", "m_settings", "m_hide", "m_quit"} {
					if !found[id] {
						t.Fatalf("menu action disappeared: %s", id)
					}
				}
			}
		}
	}
}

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

func TestAlphaSequencePlaybackInVideoEngine(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "seq")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Write 3 sequential transparent RGBA frames with changing Red channel (10, 80, 200).
	for i, rv := range []uint8{10, 80, 200} {
		im := image.NewNRGBA(image.Rect(0, 0, 4, 4))
		im.SetNRGBA(1, 1, color.NRGBA{rv, 40, 60, 180})
		f, err := os.Create(filepath.Join(dir, "000"+string(rune('1'+i))+".png"))
		if err != nil {
			t.Fatal(err)
		}
		_ = png.Encode(f, im)
		_ = f.Close()
	}

	eng := NewVideoEngine()
	defer eng.Close()
	if !eng.PlayClip("state:idle:loop", dir, true, 1.0, false, false, nil) {
		t.Fatal("expected alpha_sequence dir to play in VideoEngine")
	}
	var gotRed []byte
	eng.WithFrames(time.Now(), func(snap RenderSnapshot) {
		if snap.FrameA != nil && !snap.FrameA.IsNV12 {
			gotRed = append(gotRed, snap.FrameA.Data[(1*4+1)*4+2])
		}
	})
	eng.Tick(time.Now().Add(25 * time.Millisecond))
	eng.WithFrames(time.Now().Add(25*time.Millisecond), func(snap RenderSnapshot) {
		if snap.FrameA != nil {
			gotRed = append(gotRed, snap.FrameA.Data[(1*4+1)*4+2])
		}
	})
	eng.Tick(time.Now().Add(55 * time.Millisecond))
	eng.WithFrames(time.Now().Add(55*time.Millisecond), func(snap RenderSnapshot) {
		if snap.FrameA != nil {
			gotRed = append(gotRed, snap.FrameA.Data[(1*4+1)*4+2])
		}
	})
	if len(gotRed) != 3 || gotRed[0] != 10 || gotRed[1] < 78 || gotRed[1] > 82 || gotRed[2] < 198 {
		t.Fatalf("expected alpha_sequence frames [10 -> ~80 -> 200], got red=%v", gotRed)
	}
}

func TestSettingsWindowRender(t *testing.T) {
	snap := SettingsSnapshot{
		ActivePackID:             "gpt-chan",
		ActivePackName:           "GPT娘",
		Packs:                    []SettingsPackItem{{ID: "gpt-chan", Name: "GPT娘", Version: "1.0.0"}, {ID: "iris-official", Name: "Iris", Version: "1.0.0"}},
		Behavior:                 "peek_bottom",
		AudioVolume:              75,
		StrollEnabled:            true,
		Pinned:                   true,
		PowerSaverFPS:            false,
		IdleFrequency:            "relaxed",
		PeekSideOffsetPx:         6,
		PeekWindowTopOffsetPx:    5,
		PeekTaskbarOffsetPx:      -4,
		EffectiveSideOffsetPx:    6,
		EffectiveWindowTopOffPx:  5,
		EffectiveTaskbarOffsetPx: -4,
	}
	sw := NewSettingsWindow(1.5, SettingsCallbacks{
		GetState: func() SettingsSnapshot { return snap },
	})
	defer sw.destroyDIB()

	dumpDir := os.Getenv("AAF_DUMP_SETTINGS_PREVIEW")
	dumpPNG := func(name string) {
		if dumpDir == "" || len(sw.dibBits) == 0 {
			return
		}
		_ = os.MkdirAll(dumpDir, 0o755)
		img := image.NewNRGBA(image.Rect(0, 0, sw.dibW, sw.dibH))
		for y := 0; y < sw.dibH; y++ {
			for x := 0; x < sw.dibW; x++ {
				off := (y*sw.dibW + x) * 4
				b, g, r, a := sw.dibBits[off], sw.dibBits[off+1], sw.dibBits[off+2], sw.dibBits[off+3]
				if a > 0 && a < 255 {
					r = uint8(min(255, int(r)*255/int(a)))
					g = uint8(min(255, int(g)*255/int(a)))
					b = uint8(min(255, int(b)*255/int(a)))
				}
				img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
			}
		}
		f, err := os.Create(filepath.Join(dumpDir, name))
		if err == nil {
			_ = png.Encode(f, img)
			_ = f.Close()
		}
	}

	sw.activeTab = 0
	sw.render()
	if len(sw.hits) < 20 {
		t.Fatalf("expected >=20 interactive hits on Tab 0, got %d", len(sw.hits))
	}
	dumpPNG("native_settings_tab0.png")

	sw.activeTab = 1
	sw.render()
	if len(sw.hits) < 12 {
		t.Fatalf("expected >=12 interactive hits on Tab 1, got %d", len(sw.hits))
	}
	dumpPNG("native_settings_tab1.png")
}

func TestVideoEnginePlayClipSameKeyDifferentPath(t *testing.T) {
	mkSeq := func(name string, red uint8) string {
		dir := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: red, G: 20, B: 40, A: 255})
			}
		}
		f, err := os.Create(filepath.Join(dir, "frame_0001.png"))
		if err != nil {
			t.Fatalf("create frame: %v", err)
		}
		_ = png.Encode(f, img)
		_ = f.Close()
		return dir
	}

	packA := mkSeq("packA", 30)
	packB := mkSeq("packB", 220)

	eng := NewVideoEngine()
	defer eng.Close()

	if !eng.PlayClip("state:idle:loop", packA, true, 1.0, false, false, nil) {
		t.Fatal("PlayClip packA failed")
	}
	if !eng.PlayClip("state:idle:loop", packB, true, 1.0, false, false, nil) {
		t.Fatal("PlayClip packB with same clipKey failed")
	}
	// After mix window, active frame must be packB (R=220), NOT stuck on packA (R=30)!
	eng.Tick(time.Now().Add(400 * time.Millisecond))
	var gotRed uint8
	eng.WithFrames(time.Now().Add(400*time.Millisecond), func(snap RenderSnapshot) {
		if snap.FrameA != nil && len(snap.FrameA.Data) >= 4 {
			gotRed = snap.FrameA.Data[2]
		}
	})
	if gotRed < 200 {
		t.Fatalf("expected switched packB frame (R~220) after same-key PlayClip, got R=%d", gotRed)
	}
}

func TestDetectCharacterHeadTopFrac(t *testing.T) {
	const w, h = 240, 430
	buf := make([]byte, w*h*4)
	// Paint a solid character silhouette starting at y = 148 (~0.344 of height, matching GPT-chan's horns)
	// plus a tiny floating 2px fairy wisp at y = 50 that must be ignored.
	for x := 118; x < 120; x++ {
		buf[(50*w+x)*4+3] = 255
	}
	for y := 148; y < 380; y++ {
		for x := 100; x < 140; x++ {
			buf[(y*w+x)*4+3] = 255
		}
	}
	frac, ok := DetectCharacterHeadTopFrac(buf, w, h, "home")
	if !ok {
		t.Fatal("expected head top detection to succeed")
	}
	if frac < 0.33 || frac > 0.36 {
		t.Fatalf("expected detected headTopFrac ~0.344 (ignoring 2px wisp at 0.116), got %.3f", frac)
	}
}

func TestClipboardSnapshotRestoreRoundTrip(t *testing.T) {
	orig := snapshotClipboard()
	defer restoreClipboardSnapshot(orig)

	const marker = "AAFClipboardRoundTrip测试_98765"
	if !setClipboardTextRetry(marker) {
		t.Skip("clipboard unavailable in headless/locked test session")
	}
	snap := snapshotClipboard()
	if !snap.ok || len(snap.items) == 0 {
		t.Fatalf("expected non-empty clipboard snapshot, got %+v", snap)
	}
	if !setClipboardTextRetry("temporary-palette-query") {
		t.Fatal("failed to set temporary clipboard text")
	}
	restoreClipboardSnapshot(snap)

	after := snapshotClipboard()
	if !after.ok || len(after.items) == 0 {
		t.Fatalf("expected restored clipboard snapshot, got %+v", after)
	}
	var found bool
	for _, it := range after.items {
		if it.format == cfUnicodeText && len(it.data) >= 2 {
			u16 := make([]uint16, len(it.data)/2)
			for i := range u16 {
				u16[i] = uint16(it.data[2*i]) | uint16(it.data[2*i+1])<<8
			}
			for len(u16) > 0 && u16[len(u16)-1] == 0 {
				u16 = u16[:len(u16)-1]
			}
			runes := make([]rune, len(u16))
			for i, c := range u16 {
				runes[i] = rune(c)
			}
			if string(runes) == marker {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("restored clipboard did not contain marker %q", marker)
	}
}

func TestUIAHyperlinkMatchingHelpers(t *testing.T) {
	if !uiaURLMatchesSuffix("http://127.0.0.1:55729/c/c6fc379a-aa8f-4e77-89e4-951c35e84766", "/c/c6fc379a-aa8f-4e77-89e4-951c35e84766") {
		t.Fatal("expected exact UUID suffix match")
	}
	if uiaURLMatchesSuffix("http://127.0.0.1:55729/c/abc12345", "/c/abc123") {
		t.Fatal("must not prefix-match a different UUID")
	}
	if !uiaLinkNameMatchesTitle("MCP Iris Session Switching Bug", "MCP Iris Session Switching …") {
		t.Fatal("expected truncated title prefix match against full UIA link name")
	}
}
