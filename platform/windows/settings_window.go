//go:build windows

package windows

import (
	"fmt"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

const (
	wmKeyDown      = 0x0100
	wmClose        = 0x0010
	vkEscape       = 0x1B
	stringAlignFar = 2
)

// SettingsPackItem describes one installed avatar pack shown in the native Settings window.
type SettingsPackItem struct {
	ID      string
	Name    string
	Version string
}

// SettingsSnapshot is the live state rendered by SettingsWindow.
type SettingsSnapshot struct {
	ActivePackID             string
	ActivePackName           string
	Packs                    []SettingsPackItem
	Behavior                 string
	AudioVolume              int
	StrollEnabled            bool
	Pinned                   bool
	PowerSaverFPS            bool
	IdleFrequency            string
	PeekSideOffsetPx         int
	PeekWindowTopOffsetPx    int
	PeekTaskbarOffsetPx      int
	EffectiveSideOffsetPx    int
	EffectiveWindowTopOffPx  int
	EffectiveTaskbarOffsetPx int
}

// SettingsCallbacks connects native SettingsWindow actions back to the runtime controller.
type SettingsCallbacks struct {
	GetState        func() SettingsSnapshot
	SetPeekSide     func(px int)
	SetPeekTop      func(px int)
	SetPeekTaskbar  func(px int)
	ResetOffsets    func()
	TriggerBehavior func(beh string)
	SetVolume       func(vol int)
	SetFrequency    func(freq string)
	ToggleStroll    func()
	TogglePinned    func()
	TogglePowerFPS  func()
	ActivatePack    func(id string)
}

// SettingsWindow is a 100% pure-Go, frameless, zero-browser Win32 layered settings panel
// rendered with SDF rounded cards and GDI+ anti-aliased Microsoft YaHei UI typography.
type SettingsWindow struct {
	cb       SettingsCallbacks
	dpiScale float64

	hwnd   uintptr
	open   bool
	activeTab int // 0 = peek offsets, 1 = general

	memDC   uintptr
	dibBmp  uintptr
	oldBmp  uintptr
	dibBits []byte
	dibW    int
	dibH    int

	hits          []UIHitRect
	hoverID       string
	trackingLeave bool

	// Dragging either the frameless window header or a slider control
	draggingWin   bool
	dragStartCurX int32
	dragStartCurY int32
	dragStartWinX int32
	dragStartWinY int32

	activeSliderID   string
	activeSliderRect UIHitRect
}

var (
	settingsWinMu      sync.RWMutex
	activeSettingsWin  *SettingsWindow
	settingsWndRegOnce sync.Once
	settingsWndClsName = mustUTF16Ptr("AAFNativeSettingsWindowClass")
)

// NewSettingsWindow creates a reusable frameless native Settings panel bound to the main Win32 UI thread.
func NewSettingsWindow(dpiScale float64, cb SettingsCallbacks) *SettingsWindow {
	if dpiScale < 0.85 {
		dpiScale = 1.0
	}
	return &SettingsWindow{
		cb:       cb,
		dpiScale: dpiScale,
	}
}

func (s *SettingsWindow) logicalSize() (int, int) {
	return 408, 436
}

func (s *SettingsWindow) physicalSize() (int, int) {
	lw, lh := s.logicalSize()
	return int(math.Round(float64(lw) * s.dpiScale)), int(math.Round(float64(lh) * s.dpiScale))
}

// OpenOrFocus displays the native frameless Settings window on the UI thread (must be invoked via RunOnUI).
func (s *SettingsWindow) OpenOrFocus(anchorHWND uintptr) {
	if s.hwnd == 0 {
		s.createWindow(anchorHWND)
	}
	if s.hwnd == 0 {
		return
	}
	s.open = true
	s.render()
	procShowWindow.Call(s.hwnd, swShow)
	procBringWindowToTop.Call(s.hwnd)
	procSetForegroundWindow.Call(s.hwnd)
}

// Refresh repaints the Settings window immediately if visible (must be invoked via RunOnUI).
func (s *SettingsWindow) Refresh() {
	if s.hwnd == 0 || !s.open {
		return
	}
	s.render()
}

// Hide closes the Settings panel cleanly without destroying its handle (must be invoked via RunOnUI).
func (s *SettingsWindow) Hide() {
	if s.hwnd == 0 {
		return
	}
	s.open = false
	s.draggingWin = false
	s.activeSliderID = ""
	s.hoverID = ""
	procShowWindow.Call(s.hwnd, swHide)
}

// Destroy releases the Win32 handle and DIB resources on runtime shutdown (must be invoked via RunOnUI).
func (s *SettingsWindow) Destroy() {
	if s.hwnd != 0 {
		procDestroyWindow.Call(s.hwnd)
		s.hwnd = 0
	}
	s.destroyDIB()
}

func (s *SettingsWindow) createWindow(anchorHWND uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	settingsWndRegOnce.Do(func() {
		hCur, _, _ := procLoadCursorW.Call(0, idcArrow)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   syscall.NewCallback(settingsWndProc),
			HInstance:     hInst,
			HCursor:       hCur,
			LpszClassName: settingsWndClsName,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})

	settingsWinMu.Lock()
	activeSettingsWin = s
	settingsWinMu.Unlock()

	pw, ph := s.physicalSize()
	mon := GetMonitorForWindow(anchorHWND)
	wa := mon.Work
	// Position near the center of the active monitor, slightly biased away from the right corner.
	wx := int(wa.Left) + (int(wa.Right-wa.Left)-pw)/2
	wy := int(wa.Top) + (int(wa.Bottom-wa.Top)-ph)/2
	if anchorHWND != 0 {
		if rc, ok := GetWindowRect(anchorHWND); ok {
			candX := int(rc.Left) - pw - int(math.Round(18*s.dpiScale))
			if candX < int(wa.Left)+16 {
				candX = int(rc.Right) + int(math.Round(18*s.dpiScale))
			}
			if candX+pw <= int(wa.Right)-16 && candX >= int(wa.Left)+16 {
				wx = candX
			}
			candY := int(rc.Top) + (int(rc.Bottom-rc.Top)-ph)/2
			wy = max(int(wa.Top)+16, min(int(wa.Bottom)-ph-16, candY))
		}
	}

	exStyle := uintptr(wsExLayered | wsExTopmost | wsExToolWindow)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(settingsWndClsName)),
		uintptr(unsafe.Pointer(mustUTF16Ptr("AAF 设置"))),
		wsPopup,
		uintptr(wx), uintptr(wy), uintptr(pw), uintptr(ph),
		0, 0, hInst, 0,
	)
	s.hwnd = hwnd
}

func (s *SettingsWindow) ensureDIB(width, height int) bool {
	if s.memDC != 0 && s.dibBmp != 0 && s.dibW == width && s.dibH == height {
		return true
	}
	s.destroyDIB()
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return false
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return false
	}
	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = int32(width)
	bi.BmiHeader.BiHeight = -int32(height)
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB

	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		procDeleteDC.Call(memDC)
		return false
	}
	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	s.memDC, s.dibBmp, s.oldBmp = memDC, bmp, oldBmp
	s.dibBits = unsafe.Slice((*byte)(bits), width*height*4)
	s.dibW, s.dibH = width, height
	return true
}

func (s *SettingsWindow) destroyDIB() {
	if s.memDC != 0 {
		if s.oldBmp != 0 {
			procSelectObject.Call(s.memDC, s.oldBmp)
		}
		procDeleteDC.Call(s.memDC)
	}
	if s.dibBmp != 0 {
		procDeleteObject.Call(s.dibBmp)
	}
	s.memDC, s.dibBmp, s.oldBmp = 0, 0, 0
	s.dibBits = nil
	s.dibW, s.dibH = 0, 0
}

func (s *SettingsWindow) present() {
	if s.hwnd == 0 || s.memDC == 0 || s.dibW <= 0 || s.dibH <= 0 {
		return
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return
	}
	defer procReleaseDC.Call(0, screenDC)

	srcPt := winPoint{X: 0, Y: 0}
	sz := winSize{CX: int32(s.dibW), CY: int32(s.dibH)}
	blend := blendFunction{BlendOp: acSrcOver, BlendFlags: 0, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	procUpdateLayeredWindow.Call(
		s.hwnd,
		screenDC,
		0,
		uintptr(unsafe.Pointer(&sz)),
		s.memDC,
		uintptr(unsafe.Pointer(&srcPt)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
}

func (s *SettingsWindow) render() {
	pw, ph := s.physicalSize()
	if !s.ensureDIB(pw, ph) {
		return
	}
	clear(s.dibBits)

	var st SettingsSnapshot
	if s.cb.GetState != nil {
		st = s.cb.GetState()
	}

	surf, err := openGdipSurface(s.dibBits, pw, ph)
	if err != nil {
		return
	}
	defer surf.close()

	sc := float32(s.dpiScale)
	px := func(v float32) float32 { return v * sc }
	pxI := func(v float32) int { return int(math.Round(float64(v * sc))) }

	W, H := float32(pw), float32(ph)
	margin := px(6) // subtle transparent edge around frameless rounded card
	cardX, cardY := margin, margin
	cardW, cardH := W-margin*2, H-margin*2

	// Main frameless dark starlit-slate panel
	drawRoundCardSDF(
		s.dibBits, pw, ph,
		cardX, cardY, cardW, cardH, px(14),
		rgba8{15, 17, 26, 250},
		rgba8{176, 164, 255, 108},
		false, 0, false, 0,
	)

	fTitle := surf.createFont(int32(pxI(13.5)), fwSemiBold, false)
	fSec := surf.createFont(int32(pxI(12.0)), fwSemiBold, false)
	fBody := surf.createFont(int32(pxI(11.5)), fwNormal, false)
	fSub := surf.createFont(int32(pxI(10.0)), fwNormal, false)
	fTag := surf.createFont(int32(pxI(10.5)), fwSemiBold, false)
	defer procGdipDeleteFont.Call(fTitle)
	defer procGdipDeleteFont.Call(fSec)
	defer procGdipDeleteFont.Call(fBody)
	defer procGdipDeleteFont.Call(fSub)
	defer procGdipDeleteFont.Call(fTag)

	var hits []UIHitRect
	padX := px(15)
	innerX := cardX + padX
	innerW := cardW - padX*2
	curY := cardY + px(13)

	// --- Frameless Draggable Header ---
	headerH := px(28)
	// Brand emblem
	emSz := px(22)
	emY := curY + (headerH-emSz)*0.5
	drawRoundCardSDF(s.dibBits, pw, ph, innerX, emY, emSz, emSz, px(6), rgba8{124, 106, 246, 245}, rgba8{216, 206, 255, 110}, false, 0, false, 0)
	surf.drawText("✦", fTag, argb(255, 255, 255, 255), rectF{X: innerX, Y: emY - px(0.5), W: emSz, H: emSz}, stringAlignCenter, stringAlignCenter)

	titleX := innerX + emSz + px(8)
	surf.drawText("AAF 设置", fTitle, argb(255, 242, 244, 255), rectF{X: titleX, Y: curY, W: px(76), H: headerH}, stringAlignNear, stringAlignCenter)

	// Dynamic live active-pack pill (always tracks current pack!)
	packLabel := st.ActivePackName
	if packLabel == "" {
		packLabel = st.ActivePackID
	}
	if packLabel != "" {
		tw, _ := surf.measureText(packLabel, fTag, px(135), stringAlignNear)
		pillW := clampF32(tw+px(16), px(44), px(142))
		pillH := px(20)
		pillX := titleX + px(72)
		pillY := curY + (headerH-pillH)*0.5
		drawRoundCardSDF(s.dibBits, pw, ph, pillX, pillY, pillW, pillH, pillH*0.5, rgba8{139, 124, 246, 48}, rgba8{182, 168, 255, 96}, false, 0, false, 0)
		surf.drawText(packLabel, fTag, argb(255, 224, 214, 255), rectF{X: pillX, Y: pillY - px(0.5), W: pillW, H: pillH}, stringAlignCenter, stringAlignCenter)
	}

	// Custom close × button
	closeSz := px(24)
	closeX := innerX + innerW - closeSz
	closeY := curY + (headerH-closeSz)*0.5
	closeFill := rgba8{255, 255, 255, 16}
	closeTxtCol := argb(215, 220, 224, 240)
	if s.hoverID == "btn_close" {
		closeFill = rgba8{225, 82, 104, 185}
		closeTxtCol = argb(255, 255, 255, 255)
	}
	drawRoundCardSDF(s.dibBits, pw, ph, closeX, closeY, closeSz, closeSz, px(7), closeFill, rgba8{255, 255, 255, 32}, false, 0, false, 0)
	surf.drawText("×", fTitle, closeTxtCol, rectF{X: closeX, Y: closeY - px(1), W: closeSz, H: closeSz}, stringAlignCenter, stringAlignCenter)
	hits = append(hits, UIHitRect{ID: "btn_close", Kind: "close", X: int(closeX), Y: int(closeY), W: int(closeSz), H: int(closeSz)})
	// Remaining header area acts as drag handle
	hits = append(hits, UIHitRect{ID: "drag_header", Kind: "drag", X: int(cardX), Y: int(cardY), W: int(closeX - cardX - px(4)), H: int(headerH + px(16))})

	curY += headerH + px(10)

	// --- Segmented 2-Tab Bar ---
	tabH := px(30)
	drawRoundCardSDF(s.dibBits, pw, ph, innerX, curY, innerW, tabH, px(9), rgba8{22, 25, 38, 255}, rgba8{255, 255, 255, 20}, false, 0, false, 0)
	tabPad := px(3)
	halfTabW := (innerW - tabPad*3) * 0.5
	tabDefs := []struct {
		idx   int
		id    string
		label string
	}{
		{0, "tab_0", "贴边像素偏移"},
		{1, "tab_1", "常规与行为"},
	}
	for _, td := range tabDefs {
		tx := innerX + tabPad + float32(td.idx)*(halfTabW+tabPad)
		ty := curY + tabPad
		th := tabH - tabPad*2
		active := s.activeTab == td.idx
		if active {
			drawRoundCardSDF(s.dibBits, pw, ph, tx, ty, halfTabW, th, px(6.5), rgba8{124, 106, 246, 238}, rgba8{216, 206, 255, 96}, false, 0, false, 0)
			surf.drawText(td.label, fTag, argb(255, 255, 255, 255), rectF{X: tx, Y: ty - px(0.5), W: halfTabW, H: th}, stringAlignCenter, stringAlignCenter)
		} else {
			if s.hoverID == td.id {
				drawRoundCardSDF(s.dibBits, pw, ph, tx, ty, halfTabW, th, px(6.5), rgba8{255, 255, 255, 20}, rgba8{}, false, 0, false, 0)
			}
			surf.drawText(td.label, fBody, argb(215, 166, 174, 198), rectF{X: tx, Y: ty - px(0.5), W: halfTabW, H: th}, stringAlignCenter, stringAlignCenter)
		}
		hits = append(hits, UIHitRect{ID: td.id, Kind: "tab", Value: fmt.Sprintf("%d", td.idx), X: int(tx), Y: int(ty), W: int(halfTabW), H: int(th)})
	}
	curY += tabH + px(11)

	// Helper: render horizontal draggable slider
	drawSlider := func(id, action string, sx, sy, sw, sh float32, frac float32) {
		frac = clampF32(frac, 0, 1)
		trackH := px(4.5)
		trackY := sy + (sh-trackH)*0.5
		drawRoundCardSDF(s.dibBits, pw, ph, sx, trackY, sw, trackH, trackH*0.5, rgba8{255, 255, 255, 36}, rgba8{}, false, 0, false, 0)
		if fillW := sw * frac; fillW >= px(4) {
			drawRoundCardSDF(s.dibBits, pw, ph, sx, trackY, fillW, trackH, trackH*0.5, rgba8{124, 106, 246, 238}, rgba8{}, false, 0, false, 0)
		}
		knobD := px(13)
		if s.hoverID == id || s.activeSliderID == id {
			knobD = px(14.5)
		}
		kx := sx + sw*frac - knobD*0.5
		ky := trackY + trackH*0.5 - knobD*0.5
		drawRoundCardSDF(s.dibBits, pw, ph, kx, ky, knobD, knobD, knobD*0.5, rgba8{246, 244, 255, 255}, rgba8{124, 106, 246, 245}, false, 0, false, 0)
		hits = append(hits, UIHitRect{ID: id, Kind: "slider", Action: action, X: int(sx), Y: int(sy - px(2)), W: int(sw), H: int(sh + px(4))})
	}

	if s.activeTab == 0 {
		// ================= TAB 0: PEEK PIXEL OFFSETS =================
		bodyCardH := cardY + cardH - px(14) - curY
		drawRoundCardSDF(s.dibBits, pw, ph, innerX, curY, innerW, bodyCardH, px(11), rgba8{22, 25, 38, 252}, rgba8{255, 255, 255, 20}, false, 0, false, 0)

		cx := innerX + px(12)
		cw := innerW - px(24)
		y := curY + px(11)

		// Posture quick-test bar
		surf.drawText("快速贴边测试（实时原地微调）", fSub, argb(220, 162, 170, 196), rectF{X: cx, Y: y, W: cw, H: px(16)}, stringAlignNear, stringAlignCenter)
		y += px(20)

		behItems := []struct{ id, label, val string }{
			{"beh_l", "左屏边", "peek_left"},
			{"beh_r", "右屏边", "peek_right"},
			{"beh_t", "趴窗顶", "peek_window_top"},
			{"beh_b", "任务栏", "peek_bottom"},
			{"beh_h", "回工位", "home"},
		}
		bGap := px(5)
		bw := (cw - bGap*float32(len(behItems)-1)) / float32(len(behItems))
		bh := px(27)
		for i, bi := range behItems {
			bx := cx + float32(i)*(bw+bGap)
			active := st.Behavior == bi.val
			fill, border, tcol := rgba8{30, 34, 52, 255}, rgba8{255, 255, 255, 26}, argb(240, 224, 228, 244)
			if active {
				fill, border, tcol = rgba8{124, 106, 246, 95}, rgba8{166, 152, 255, 210}, argb(255, 246, 242, 255)
			} else if s.hoverID == bi.id {
				fill, border = rgba8{139, 124, 246, 62}, rgba8{182, 168, 255, 130}
			}
			drawRoundCardSDF(s.dibBits, pw, ph, bx, y, bw, bh, px(7), fill, border, false, 0, false, 0)
			surf.drawText(bi.label, fSub, tcol, rectF{X: bx, Y: y - px(0.5), W: bw, H: bh}, stringAlignCenter, stringAlignCenter)
			hits = append(hits, UIHitRect{ID: bi.id, Kind: "beh", Value: bi.val, X: int(bx), Y: int(y), W: int(bw), H: int(bh)})
		}
		y += bh + px(13)

		// 3 Pixel Offset Controls
		type offRow struct {
			key   string
			title string
			hint  string
			val   int
		}
		rows := []offRow{
			{"side", "趴屏边左右偏移", "单值自动镜像：右+ / 左-", st.PeekSideOffsetPx},
			{"top", "趴窗顶上下偏移", "+ 向下贴紧 · - 向上抬高", st.PeekWindowTopOffsetPx},
			{"bar", "趴任务栏上下偏移", "+ 向下贴紧 · - 向上抬高", st.PeekTaskbarOffsetPx},
		}

		for idx, rr := range rows {
			if idx > 0 {
				drawHLine(s.dibBits, pw, ph, int(cx), int(cx+cw), int(y-px(5)), rgba8{255, 255, 255, 16})
			}
			surf.drawText(rr.title, fBody, argb(255, 238, 240, 250), rectF{X: cx, Y: y, W: cw * 0.48, H: px(18)}, stringAlignNear, stringAlignCenter)
			surf.drawText(rr.hint, fSub, argb(215, 152, 160, 188), rectF{X: cx + cw*0.44, Y: y, W: cw * 0.56, H: px(18)}, stringAlignFar, stringAlignCenter)
			y += px(22)

			rowH := px(26)
			// Layout: [Slider ............] [-5] [-1] [ +5px ] [+1] [+5]
			btnW := px(25)
			valW := px(48)
			g := px(4)
			rightBlockW := btnW*4 + valW + g*4
			sliderW := cw - rightBlockW - px(8)

			// Wheel nudge hit zone across entire offset row
			hits = append(hits, UIHitRect{ID: "wheel_" + rr.key, Kind: "wheel_offset", Action: rr.key, X: int(cx), Y: int(y - px(20)), W: int(cw), H: int(rowH + px(24))})

			frac := float32(clampInt(rr.val, -80, 80)+80) / 160.0
			drawSlider("sl_"+rr.key, rr.key, cx, y, sliderW, rowH, frac)

			rx := cx + sliderW + px(8)
			drawNudge := func(id, lbl string, delta int) {
				fill, border := rgba8{30, 34, 52, 255}, rgba8{255, 255, 255, 28}
				if s.hoverID == id {
					fill, border = rgba8{139, 124, 246, 120}, rgba8{200, 188, 255, 165}
				}
				drawRoundCardSDF(s.dibBits, pw, ph, rx, y, btnW, rowH, px(6), fill, border, false, 0, false, 0)
				surf.drawText(lbl, fSub, argb(250, 238, 240, 252), rectF{X: rx, Y: y - px(0.5), W: btnW, H: rowH}, stringAlignCenter, stringAlignCenter)
				hits = append(hits, UIHitRect{ID: id, Kind: "nudge", Action: rr.key, Value: fmt.Sprintf("%d", delta), X: int(rx), Y: int(y), W: int(btnW), H: int(rowH)})
				rx += btnW + g
			}
			drawNudge("n_"+rr.key+"_m5", "-5", -5)
			drawNudge("n_"+rr.key+"_m1", "-1", -1)

			// Value readout pill
			valTxt := fmt.Sprintf("%+dpx", rr.val)
			if rr.val == 0 {
				valTxt = "0px"
			}
			drawRoundCardSDF(s.dibBits, pw, ph, rx, y, valW, rowH, px(6), rgba8{14, 17, 28, 255}, rgba8{139, 124, 246, 86}, false, 0, false, 0)
			surf.drawText(valTxt, fTag, argb(255, 224, 214, 255), rectF{X: rx, Y: y - px(0.5), W: valW, H: rowH}, stringAlignCenter, stringAlignCenter)
			rx += valW + g

			drawNudge("n_"+rr.key+"_p1", "+1", 1)
			drawNudge("n_"+rr.key+"_p5", "+5", 5)

			y += rowH + px(15)
		}

		// Summary bar + Reset button anchored neatly near bottom of card
		sumY := curY + bodyCardH - px(42)
		resetW := px(66)
		sumW := cw - resetW - px(7)
		sumH := px(30)
		drawRoundCardSDF(s.dibBits, pw, ph, cx, sumY, sumW, sumH, px(8), rgba8{139, 124, 246, 30}, rgba8{166, 152, 255, 76}, false, 0, false, 0)
		sumTxt := fmt.Sprintf("生效：右%+d/左%+d · 顶%+d · 栏%+d px", st.EffectiveSideOffsetPx, -st.EffectiveSideOffsetPx, st.EffectiveWindowTopOffPx, st.EffectiveTaskbarOffsetPx)
		surf.drawText(sumTxt, fSub, argb(245, 212, 200, 255), rectF{X: cx + px(8), Y: sumY - px(0.5), W: sumW - px(14), H: sumH}, stringAlignNear, stringAlignCenter)

		rFill, rBorder := rgba8{30, 34, 52, 255}, rgba8{255, 255, 255, 32}
		if s.hoverID == "btn_reset" {
			rFill, rBorder = rgba8{139, 124, 246, 125}, rgba8{204, 192, 255, 175}
		}
		rx := cx + sumW + px(7)
		drawRoundCardSDF(s.dibBits, pw, ph, rx, sumY, resetW, sumH, px(8), rFill, rBorder, false, 0, false, 0)
		surf.drawText("全部归零", fSub, argb(245, 236, 238, 252), rectF{X: rx, Y: sumY - px(0.5), W: resetW, H: sumH}, stringAlignCenter, stringAlignCenter)
		hits = append(hits, UIHitRect{ID: "btn_reset", Kind: "reset", X: int(rx), Y: int(sumY), W: int(resetW), H: int(sumH)})
	} else {
		// ================= TAB 1: GENERAL & BEHAVIOR =================
		bodyCardH := cardY + cardH - px(14) - curY
		drawRoundCardSDF(s.dibBits, pw, ph, innerX, curY, innerW, bodyCardH, px(11), rgba8{22, 25, 38, 252}, rgba8{255, 255, 255, 20}, false, 0, false, 0)

		cx := innerX + px(13)
		cw := innerW - px(26)
		y := curY + px(12)

		// 1. Active Pack Switcher Pills
		surf.drawText("当前形象包（点击即刻热切换）", fSub, argb(220, 162, 170, 196), rectF{X: cx, Y: y, W: cw, H: px(16)}, stringAlignNear, stringAlignCenter)
		y += px(20)

		maxShow := min(4, len(st.Packs))
		if maxShow == 0 {
			surf.drawText("未检测到已安装形象包", fBody, argb(180, 160, 168, 190), rectF{X: cx, Y: y, W: cw, H: px(26)}, stringAlignNear, stringAlignCenter)
			y += px(34)
		} else {
			cols := min(2, maxShow)
			pGap := px(6)
			pwBtn := (cw - pGap*float32(cols-1)) / float32(cols)
			phBtn := px(29)
			for i := 0; i < maxShow; i++ {
				pk := st.Packs[i]
				col := i % cols
				row := i / cols
				bx := cx + float32(col)*(pwBtn+pGap)
				by := y + float32(row)*(phBtn+pGap)
				pid := fmt.Sprintf("pack_%d", i)
				active := pk.ID == st.ActivePackID
				fill, border, tcol := rgba8{30, 34, 52, 255}, rgba8{255, 255, 255, 26}, argb(235, 224, 228, 244)
				if active {
					fill, border, tcol = rgba8{124, 106, 246, 98}, rgba8{172, 158, 255, 215}, argb(255, 250, 248, 255)
				} else if s.hoverID == pid {
					fill, border = rgba8{139, 124, 246, 56}, rgba8{182, 168, 255, 130}
				}
				drawRoundCardSDF(s.dibBits, pw, ph, bx, by, pwBtn, phBtn, px(7), fill, border, false, 0, false, 0)
				lbl := pk.Name
				if lbl == "" {
					lbl = pk.ID
				}
				if active {
					lbl = "● " + lbl
				}
				surf.drawText(lbl, fBody, tcol, rectF{X: bx + px(8), Y: by - px(0.5), W: pwBtn - px(16), H: phBtn}, stringAlignNear, stringAlignCenter)
				hits = append(hits, UIHitRect{ID: pid, Kind: "pack", Value: pk.ID, X: int(bx), Y: int(by), W: int(pwBtn), H: int(phBtn)})
			}
			rowCount := (maxShow + cols - 1) / cols
			y += float32(rowCount)*(phBtn+pGap) + px(8)
		}

		drawHLine(s.dibBits, pw, ph, int(cx), int(cx+cw), int(y-px(4)), rgba8{255, 255, 255, 16})
		y += px(4)

		// 2. Voice Volume Slider
		vol := clampInt(st.AudioVolume, 0, 100)
		surf.drawText("语音音量", fBody, argb(255, 238, 240, 250), rectF{X: cx, Y: y, W: cw * 0.5, H: px(18)}, stringAlignNear, stringAlignCenter)
		volTxt := fmt.Sprintf("%d%%", vol)
		if vol == 0 {
			volTxt = "静音"
		}
		surf.drawText(volTxt, fTag, argb(245, 214, 204, 255), rectF{X: cx + cw*0.5, Y: y, W: cw * 0.5, H: px(18)}, stringAlignFar, stringAlignCenter)
		y += px(22)
		drawSlider("sl_vol", "vol", cx, y, cw, px(22), float32(vol)/100.0)
		y += px(30)

		// 3. Idle Activity Frequency Segmented Bar
		surf.drawText("自主活跃频率", fSub, argb(220, 162, 170, 196), rectF{X: cx, Y: y, W: cw, H: px(16)}, stringAlignNear, stringAlignCenter)
		y += px(20)
		freqH := px(28)
		drawRoundCardSDF(s.dibBits, pw, ph, cx, y, cw, freqH, px(8), rgba8{14, 17, 28, 255}, rgba8{255, 255, 255, 20}, false, 0, false, 0)
		freqs := []struct{ id, label, val string }{
			{"fq_0", "安静", "quiet"},
			{"fq_1", "悠闲", "relaxed"},
			{"fq_2", "正常", "normal"},
			{"fq_3", "活泼", "lively"},
		}
		fp := px(3)
		fw := (cw - fp*5) / 4.0
		for i, fq := range freqs {
			fx := cx + fp + float32(i)*(fw+fp)
			fy := y + fp
			fh := freqH - fp*2
			active := st.IdleFrequency == fq.val
			if active {
				drawRoundCardSDF(s.dibBits, pw, ph, fx, fy, fw, fh, px(5.5), rgba8{124, 106, 246, 238}, rgba8{}, false, 0, false, 0)
				surf.drawText(fq.label, fSub, argb(255, 255, 255, 255), rectF{X: fx, Y: fy - px(0.5), W: fw, H: fh}, stringAlignCenter, stringAlignCenter)
			} else {
				if s.hoverID == fq.id {
					drawRoundCardSDF(s.dibBits, pw, ph, fx, fy, fw, fh, px(5.5), rgba8{255, 255, 255, 18}, rgba8{}, false, 0, false, 0)
				}
				surf.drawText(fq.label, fSub, argb(215, 166, 174, 198), rectF{X: fx, Y: fy - px(0.5), W: fw, H: fh}, stringAlignCenter, stringAlignCenter)
			}
			hits = append(hits, UIHitRect{ID: fq.id, Kind: "freq", Value: fq.val, X: int(fx), Y: int(fy), W: int(fw), H: int(fh)})
		}
		y += freqH + px(14)

		// 4. Native Toggle Switches
		drawToggle := func(id, title, sub, action string, on bool) {
			rowH := px(36)
			if s.hoverID == id {
				drawRoundCardSDF(s.dibBits, pw, ph, cx-px(6), y, cw+px(12), rowH, px(8), rgba8{139, 124, 246, 36}, rgba8{}, false, 0, false, 0)
			}
			surf.drawText(title, fBody, argb(255, 238, 240, 250), rectF{X: cx, Y: y + px(2), W: cw - px(48), H: px(17)}, stringAlignNear, stringAlignCenter)
			surf.drawText(sub, fSub, argb(200, 148, 156, 184), rectF{X: cx, Y: y + px(18), W: cw - px(48), H: px(15)}, stringAlignNear, stringAlignCenter)

			swW, swH := px(36), px(20)
			swX, swY := cx+cw-swW, y+(rowH-swH)*0.5
			trackFill := rgba8{255, 255, 255, 40}
			knobX := swX + px(2.5)
			if on {
				trackFill = rgba8{124, 106, 246, 240}
				knobX = swX + swW - px(17.5)
			}
			drawRoundCardSDF(s.dibBits, pw, ph, swX, swY, swW, swH, swH*0.5, trackFill, rgba8{}, false, 0, false, 0)
			drawRoundCardSDF(s.dibBits, pw, ph, knobX, swY+px(2.5), px(15), px(15), px(7.5), rgba8{252, 252, 255, 255}, rgba8{}, false, 0, false, 0)
			hits = append(hits, UIHitRect{ID: id, Kind: "toggle", Action: action, X: int(cx - px(6)), Y: int(y), W: int(cw + px(12)), H: int(rowH)})
			y += rowH + px(4)
		}

		drawToggle("tg_stroll", "自主遛弯 / 趴边", "空闲时随机走动或趴到窗口与屏边", "stroll", st.StrollEnabled)
		drawToggle("tg_pin", "始终置顶", "保持形象浮于普通应用窗口上方", "pin", st.Pinned)
		drawToggle("tg_fps", "省电帧率模式", "降低待机渲染刷新率以节省电量", "fps", st.PowerSaverFPS)
	}

	s.hits = hits
	s.present()
}

func (s *SettingsWindow) hitTest(x, y int) (UIHitRect, bool) {
	// Prioritize concrete controls over background wheel/drag zones.
	for i := len(s.hits) - 1; i >= 0; i-- {
		h := s.hits[i]
		if h.Kind == "wheel_offset" || h.Kind == "drag" {
			continue
		}
		if x >= h.X && x <= h.X+h.W && y >= h.Y && y <= h.Y+h.H {
			return h, true
		}
	}
	for i := len(s.hits) - 1; i >= 0; i-- {
		h := s.hits[i]
		if h.Kind == "drag" && x >= h.X && x <= h.X+h.W && y >= h.Y && y <= h.Y+h.H {
			return h, true
		}
	}
	return UIHitRect{}, false
}

func (s *SettingsWindow) wheelHit(x, y int) (UIHitRect, bool) {
	for i := len(s.hits) - 1; i >= 0; i-- {
		h := s.hits[i]
		if h.Kind == "wheel_offset" && x >= h.X && x <= h.X+h.W && y >= h.Y && y <= h.Y+h.H {
			return h, true
		}
	}
	return UIHitRect{}, false
}

func (s *SettingsWindow) applySliderAtX(action string, rect UIHitRect, x int) {
	if rect.W <= 0 {
		return
	}
	frac := clampF32(float32(x-rect.X)/float32(rect.W), 0, 1)
	switch action {
	case "side":
		if s.cb.SetPeekSide != nil {
			s.cb.SetPeekSide(int(math.Round(float64(frac*160.0 - 80.0))))
		}
	case "top":
		if s.cb.SetPeekTop != nil {
			s.cb.SetPeekTop(int(math.Round(float64(frac*160.0 - 80.0))))
		}
	case "bar":
		if s.cb.SetPeekTaskbar != nil {
			s.cb.SetPeekTaskbar(int(math.Round(float64(frac*160.0 - 80.0))))
		}
	case "vol":
		if s.cb.SetVolume != nil {
			s.cb.SetVolume(int(math.Round(float64(frac * 100.0))))
		}
	}
	s.render()
}

func (s *SettingsWindow) applyOffsetDelta(action string, delta int) {
	if s.cb.GetState == nil {
		return
	}
	st := s.cb.GetState()
	switch action {
	case "side":
		if s.cb.SetPeekSide != nil {
			s.cb.SetPeekSide(clampInt(st.PeekSideOffsetPx+delta, -200, 200))
		}
	case "top":
		if s.cb.SetPeekTop != nil {
			s.cb.SetPeekTop(clampInt(st.PeekWindowTopOffsetPx+delta, -200, 200))
		}
	case "bar":
		if s.cb.SetPeekTaskbar != nil {
			s.cb.SetPeekTaskbar(clampInt(st.PeekTaskbarOffsetPx+delta, -200, 200))
		}
	}
	s.render()
}

func (s *SettingsWindow) onMouseDown(x, y int) {
	hr, ok := s.hitTest(x, y)
	if !ok {
		return
	}
	switch hr.Kind {
	case "drag":
		if cx, cy, ok := GetCursorPos(); ok {
			if rc, ok := GetWindowRect(s.hwnd); ok {
				s.draggingWin = true
				s.dragStartCurX, s.dragStartCurY = cx, cy
				s.dragStartWinX, s.dragStartWinY = rc.Left, rc.Top
			}
		}
	case "slider":
		s.activeSliderID = hr.ID
		s.activeSliderRect = hr
		s.applySliderAtX(hr.Action, hr, x)
	case "close":
		s.Hide()
	case "tab":
		if hr.Value == "1" {
			s.activeTab = 1
		} else {
			s.activeTab = 0
		}
		s.render()
	case "beh":
		if s.cb.TriggerBehavior != nil {
			s.cb.TriggerBehavior(hr.Value)
		}
		s.render()
	case "nudge":
		var delta int
		_, _ = fmt.Sscanf(hr.Value, "%d", &delta)
		s.applyOffsetDelta(hr.Action, delta)
	case "reset":
		if s.cb.ResetOffsets != nil {
			s.cb.ResetOffsets()
		}
		s.render()
	case "pack":
		if s.cb.ActivatePack != nil {
			s.cb.ActivatePack(hr.Value)
		}
		s.render()
	case "freq":
		if s.cb.SetFrequency != nil {
			s.cb.SetFrequency(hr.Value)
		}
		s.render()
	case "toggle":
		switch hr.Action {
		case "stroll":
			if s.cb.ToggleStroll != nil {
				s.cb.ToggleStroll()
			}
		case "pin":
			if s.cb.TogglePinned != nil {
				s.cb.TogglePinned()
			}
		case "fps":
			if s.cb.TogglePowerFPS != nil {
				s.cb.TogglePowerFPS()
			}
		}
		s.render()
	}
}

func (s *SettingsWindow) onMouseMove(x, y int) {
	if s.draggingWin {
		if cx, cy, ok := GetCursorPos(); ok {
			nx := s.dragStartWinX + (cx - s.dragStartCurX)
			ny := s.dragStartWinY + (cy - s.dragStartCurY)
			MoveWindowPhysical(s.hwnd, nx, ny)
		}
		return
	}
	if s.activeSliderID != "" {
		s.applySliderAtX(s.activeSliderRect.Action, s.activeSliderRect, x)
		return
	}
	nextHover := ""
	if hr, ok := s.hitTest(x, y); ok && hr.Kind != "drag" {
		nextHover = hr.ID
	}
	if nextHover != s.hoverID {
		s.hoverID = nextHover
		s.render()
	}
}

func (s *SettingsWindow) onMouseUp() {
	s.draggingWin = false
	s.activeSliderID = ""
}

func (s *SettingsWindow) onMouseWheel(delta int) {
	if s.activeTab != 0 || delta == 0 {
		return
	}
	cx, cy, ok := GetCursorPos()
	if !ok {
		return
	}
	rc, ok := GetWindowRect(s.hwnd)
	if !ok {
		return
	}
	lx, ly := int(cx-rc.Left), int(cy-rc.Top)
	if hr, ok := s.wheelHit(lx, ly); ok {
		step := 1
		if delta < 0 {
			step = -1
		}
		s.applyOffsetDelta(hr.Action, step)
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func settingsWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	settingsWinMu.RLock()
	s := activeSettingsWin
	settingsWinMu.RUnlock()

	if s != nil && (s.hwnd == 0 || hwnd == s.hwnd) {
		switch msg {
		case wmClose:
			s.Hide()
			return 0
		case wmKeyDown:
			if wParam == vkEscape {
				s.Hide()
				return 0
			}
		case wmLButtonDown:
			x, y := signedLoHi16(lParam)
			procSetCapture.Call(hwnd)
			s.onMouseDown(x, y)
			return 0
		case wmMouseMove:
			x, y := signedLoHi16(lParam)
			if !s.trackingLeave {
				tme := trackMouseEventStruct{CbSize: uint32(unsafe.Sizeof(trackMouseEventStruct{})), DwFlags: tmeLeave, HwndTrack: hwnd}
				procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
				s.trackingLeave = true
			}
			s.onMouseMove(x, y)
			return 0
		case wmLButtonUp:
			s.onMouseUp()
			procReleaseCapture.Call()
			return 0
		case wmCaptureChanged:
			s.onMouseUp()
			return 0
		case wmMouseLeave:
			s.trackingLeave = false
			if s.hoverID != "" {
				s.hoverID = ""
				s.render()
			}
			return 0
		case wmMouseWheel:
			delta := int(int16((wParam >> 16) & 0xFFFF))
			s.onMouseWheel(delta)
			return 0
		case wmSetCursor:
			if s.hoverID != "" {
				h, _, _ := procLoadCursorW.Call(0, idcHand)
				procSetCursor.Call(h)
			} else {
				h, _, _ := procLoadCursorW.Call(0, idcArrow)
				procSetCursor.Call(h)
			}
			return 1
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
