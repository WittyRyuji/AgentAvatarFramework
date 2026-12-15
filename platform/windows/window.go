//go:build windows

package windows

import (
	"bytes"
	"image"
	_ "image/png"
	"math"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// TrayState describes dynamic system-tray menu state driven by apps/runtime.
type TrayState struct {
	Tooltip       string
	AudioOn       bool
	StrollOn      bool
	GhostOn       bool
	Pinned        bool
	Caps          MenuCapabilities
	PackIDs       []string
	PackNames     []string
	ActivePackID  string
}

// WindowCallbacks decouples the Win32 layered window from application controller logic.
type WindowCallbacks struct {
	InitialRect     func(dpiScale float64) (x, y, physW, physH int)
	InitialPinned   func() bool
	WindowTitle     func() string
	TrayIconPNG     func() []byte
	GetTrayState    func() TrayState
	OnMouseDown     func(x, y int)
	OnMouseMove     func(x, y int)
	OnMouseUp       func(x, y int)
	OnMouseWheel    func(delta int, ctrlHeld bool)
	OnCaptureLost   func()
	OnMouseLeave    func()
	OnRightClick    func(x, y int)
	OnHoverCursor   func() bool
	OnCursorKind    func() string
	OnTrayLeftClick func()
	OnTrayAction    func(action, value string)
	OnShowRequest   func()
}

// NativeWindow owns the Win32 WS_EX_LAYERED transparent window, 32bpp PARGB DIBSection, and system tray icon.
type NativeWindow struct {
	cb            WindowCallbacks
	hwnd          uintptr
	hIcon         uintptr
	dpiScale      float64
	trackingLeave bool

	bufMu      sync.Mutex
	stagingW   int
	stagingH   int
	stagingBuf []byte

	memDC   uintptr
	dibBmp  uintptr
	oldBmp  uintptr
	dibBits []byte
	dibW    int
	dibH    int

	uiQueueMu sync.Mutex
	uiQueue   []func()
}

var (
	activeWinMu   sync.RWMutex
	activeWin     *NativeWindow
	petWndRegOnce sync.Once
	petWndClsName = mustUTF16Ptr("AAFRuntimeWindowClass")
)

// NewNativeWindow creates a new frameless transparent Windows host window.
func NewNativeWindow(dpiScale float64, cb WindowCallbacks) *NativeWindow {
	return &NativeWindow{cb: cb, dpiScale: dpiScale}
}

func (w *NativeWindow) HWND() uintptr { return w.hwnd }

func (w *NativeWindow) DPIScale() float64 { return w.dpiScale }

func (w *NativeWindow) LogicalToPhysical(lw, lh int) (int, int) {
	pw := max(120, int(math.Round(float64(lw)*w.dpiScale)))
	ph := max(200, int(math.Round(float64(lh)*w.dpiScale)))
	return pw, ph
}

func (w *NativeWindow) RunOnUI(fn func()) {
	if fn == nil || w.hwnd == 0 {
		return
	}
	w.uiQueueMu.Lock()
	w.uiQueue = append(w.uiQueue, fn)
	w.uiQueueMu.Unlock()
	procPostMessageW.Call(w.hwnd, wmAppRun, 0, 0)
}

func (w *NativeWindow) drainUIQueue() {
	for {
		w.uiQueueMu.Lock()
		if len(w.uiQueue) == 0 {
			w.uiQueueMu.Unlock()
			return
		}
		batch := w.uiQueue
		w.uiQueue = nil
		w.uiQueueMu.Unlock()
		for _, fn := range batch {
			fn()
		}
	}
}

// SubmitFrame copies a premultiplied BGRA frame into staging and schedules UpdateLayeredWindow on the UI thread.
func (w *NativeWindow) SubmitFrame(buf []byte, width, height int) {
	if w.hwnd == 0 || len(buf) < width*height*4 {
		return
	}
	w.bufMu.Lock()
	need := width * height * 4
	if len(w.stagingBuf) != need {
		w.stagingBuf = make([]byte, need)
	}
	copy(w.stagingBuf, buf[:need])
	w.stagingW = width
	w.stagingH = height
	w.bufMu.Unlock()
	procPostMessageW.Call(w.hwnd, wmAppPresent, 0, 0)
}

func (w *NativeWindow) ensureDIB(width, height int) bool {
	if w.memDC != 0 && w.dibBmp != 0 && w.dibW == width && w.dibH == height {
		return true
	}
	w.destroyDIB()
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
	w.memDC, w.dibBmp, w.oldBmp = memDC, bmp, oldBmp
	w.dibBits = unsafe.Slice((*byte)(bits), width*height*4)
	w.dibW, w.dibH = width, height
	return true
}

func (w *NativeWindow) destroyDIB() {
	if w.memDC != 0 {
		if w.oldBmp != 0 {
			procSelectObject.Call(w.memDC, w.oldBmp)
			w.oldBmp = 0
		}
		if w.dibBmp != 0 {
			procDeleteObject.Call(w.dibBmp)
			w.dibBmp = 0
		}
		procDeleteDC.Call(w.memDC)
		w.memDC = 0
	}
	w.dibBits = nil
	w.dibW, w.dibH = 0, 0
}

func (w *NativeWindow) presentStagingOnUI() {
	w.bufMu.Lock()
	sw, sh := w.stagingW, w.stagingH
	if sw <= 0 || sh <= 0 || len(w.stagingBuf) < sw*sh*4 {
		w.bufMu.Unlock()
		return
	}
	if !w.ensureDIB(sw, sh) {
		w.bufMu.Unlock()
		return
	}
	copy(w.dibBits, w.stagingBuf[:sw*sh*4])
	w.bufMu.Unlock()

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return
	}
	defer procReleaseDC.Call(0, screenDC)

	sz := winSize{CX: int32(sw), CY: int32(sh)}
	ptSrc := winPoint{X: 0, Y: 0}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	procUpdateLayeredWindow.Call(w.hwnd, screenDC, 0, uintptr(unsafe.Pointer(&sz)), w.memDC, uintptr(unsafe.Pointer(&ptSrc)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
}

func (w *NativeWindow) SetAlwaysOnTop(pinned bool) {
	w.RunOnUI(func() {
		after := hwndNoTopmost
		if pinned {
			after = hwndTopmost
		}
		procSetWindowPos.Call(w.hwnd, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	})
}

func (w *NativeWindow) SetGhostMode(ghost bool) {
	w.RunOnUI(func() {
		idx := int32(gwlExStyle)
		ex, _, _ := procGetWindowLongPtrW.Call(w.hwnd, uintptr(idx))
		if ghost {
			ex |= wsExTransparent
		} else {
			ex &^= wsExTransparent
		}
		procSetWindowLongPtrW.Call(w.hwnd, uintptr(idx), ex)
	})
}

func (w *NativeWindow) SetVisible(vis bool) {
	w.RunOnUI(func() {
		if vis {
			procShowWindow.Call(w.hwnd, swShowNA)
		} else {
			procShowWindow.Call(w.hwnd, swHide)
		}
	})
}

func (w *NativeWindow) Quit() {
	if w.hwnd != 0 {
		procPostMessageW.Call(w.hwnd, wmAppQuit, 0, 0)
	}
}

func createIconFromPNG(pngBytes []byte) uintptr {
	if len(pngBytes) == 0 {
		return createDefaultStarIcon()
	}
	img, _, err := image.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return createDefaultStarIcon()
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return createDefaultStarIcon()
	}
	// Downsample cleanly to 32x32 for crisp Windows tray icons.
	const tw, th = 32, 32
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)

	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = tw
	bi.BmiHeader.BiHeight = -th
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB

	var bits unsafe.Pointer
	hColor, _, _ := procCreateDIBSection.Call(screenDC, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(hColor)

	dst := unsafe.Slice((*byte)(bits), tw*th*4)
	for y := 0; y < th; y++ {
		sy := b.Min.Y + y*h/th
		for x := 0; x < tw; x++ {
			sx := b.Min.X + x*w/tw
			r, g, bl, a := img.At(sx, sy).RGBA()
			off := (y*tw + x) * 4
			dst[off], dst[off+1], dst[off+2], dst[off+3] = byte(bl>>8), byte(g>>8), byte(r>>8), byte(a>>8)
		}
	}
	hMask, _, _ := procCreateBitmap.Call(tw, th, 1, 1, 0)
	if hMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hMask)
	ii := iconInfo{FIcon: 1, HbmMask: hMask, HbmColor: hColor}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}

func createDefaultStarIcon() uintptr {
	const tw, th = 32, 32
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)
	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = tw
	bi.BmiHeader.BiHeight = -th
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB
	var bits unsafe.Pointer
	hColor, _, _ := procCreateDIBSection.Call(screenDC, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(hColor)
	dst := unsafe.Slice((*byte)(bits), tw*th*4)
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			d := sdStar4(float32(x)+0.5, float32(y)+0.5, 16, 16, 13)
			if d < 1.0 {
				a := clampF32(0.5-d, 0, 1)
				off := (y*tw + x) * 4
				dst[off] = uint8(255 * a)
				dst[off+1] = uint8(190 * a)
				dst[off+2] = uint8(170 * a)
				dst[off+3] = uint8(255 * a)
			}
		}
	}
	hMask, _, _ := procCreateBitmap.Call(tw, th, 1, 1, 0)
	if hMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hMask)
	ii := iconInfo{FIcon: 1, HbmMask: hMask, HbmColor: hColor}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}

func (w *NativeWindow) addTrayIcon() {
	var pngData []byte
	if w.cb.TrayIconPNG != nil {
		pngData = w.cb.TrayIconPNG()
	}
	w.hIcon = createIconFromPNG(pngData)
	tipText := "Agent Avatar Framework"
	if w.cb.GetTrayState != nil {
		if ts := w.cb.GetTrayState(); ts.Tooltip != "" {
			tipText = ts.Tooltip
		}
	}
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = w.hwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmAppTray
	nid.HIcon = w.hIcon
	tip, _ := syscall.UTF16FromString(tipText)
	copy(nid.SzTip[:], tip)
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func (w *NativeWindow) removeTrayIcon() {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = w.hwnd
	nid.UID = 1
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	if w.hIcon != 0 {
		procDestroyIcon.Call(w.hIcon)
		w.hIcon = 0
	}
}

func (w *NativeWindow) showTrayMenu() {
	if w.cb.GetTrayState == nil || w.cb.OnTrayAction == nil {
		return
	}
	ts := w.cb.GetTrayState()
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	addItem := func(m uintptr, flags uintptr, id uintptr, label string) {
		procAppendMenuW.Call(m, flags, id, uintptr(unsafe.Pointer(mustUTF16Ptr(label))))
	}
	addSep := func(m uintptr) { procAppendMenuW.Call(m, mfSeparator, 0, 0) }
	chk := func(on bool) uintptr {
		if on {
			return mfString | mfChecked
		}
		return mfString
	}

	const (
		cmdToggleVis = 1001
		cmdHome      = 1002
		cmdCorner    = 1003
		cmdAudio     = 1004
		cmdStroll    = 1005
		cmdGhost     = 1006
		cmdPin       = 1007
		cmdBehStroll = 1010
		cmdBehTop    = 1011
		cmdBehBot    = 1012
		cmdBehRight  = 1013
		cmdBehLeft   = 1014
		cmdSizeS     = 1020
		cmdSizeM     = 1021
		cmdSizeL     = 1022
		cmdStateIdle = 1030
		cmdStateWork = 1031
		cmdStateAsk  = 1032
		cmdStateDone = 1033
		cmdStateErr  = 1034
		cmdSettings  = 1090
		cmdPackBase  = 1200
		cmdQuit      = 1999
	)

	addItem(hMenu, mfString, cmdToggleVis, "显示 / 隐藏形象")
	addItem(hMenu, mfString, cmdHome, "回到记忆工位")
	addItem(hMenu, mfString, cmdCorner, "恢复默认右下角")
	addSep(hMenu)
	addItem(hMenu, chk(ts.AudioOn), cmdAudio, "语音提醒")
	if ts.Caps.HasStroll || ts.Caps.HasPeekSide || ts.Caps.HasPeekTop || ts.Caps.HasPeekBottom {
		addItem(hMenu, chk(ts.StrollOn), cmdStroll, "自主遛弯 / 趴边")
	}
	addItem(hMenu, chk(ts.GhostOn), cmdGhost, "完全鼠标穿透")
	addItem(hMenu, chk(ts.Pinned), cmdPin, "始终置顶")
	addSep(hMenu)

	if len(ts.PackIDs) > 0 {
		packSub, _, _ := procCreatePopupMenu.Call()
		for i, id := range ts.PackIDs {
			name := id
			if i < len(ts.PackNames) && ts.PackNames[i] != "" {
				name = ts.PackNames[i]
			}
			addItem(packSub, chk(id == ts.ActivePackID), uintptr(cmdPackBase+i), name)
		}
		addItem(hMenu, mfPopup, packSub, "切换形象包 (.aafpack)")
	}

	if ts.Caps.HasStroll || ts.Caps.HasPeekSide || ts.Caps.HasPeekTop || ts.Caps.HasPeekBottom {
		playSub, _, _ := procCreatePopupMenu.Call()
		if ts.Caps.HasStroll {
			addItem(playSub, mfString, cmdBehStroll, "沿桌面逛一逛")
		}
		if ts.Caps.HasPeekTop {
			addItem(playSub, mfString, cmdBehTop, "趴在活动窗口顶上")
		}
		if ts.Caps.HasPeekBottom {
			addItem(playSub, mfString, cmdBehBot, "趴在任务栏底边")
		}
		if ts.Caps.HasPeekSide {
			addItem(playSub, mfString, cmdBehRight, "去屏幕右边偷看")
			addItem(playSub, mfString, cmdBehLeft, "去屏幕左边偷看")
		}
		addItem(hMenu, mfPopup, playSub, "互动玩法")
	}

	sizeSub, _, _ := procCreatePopupMenu.Call()
	addItem(sizeSub, mfString, cmdSizeS, "小巧 (190×340)")
	addItem(sizeSub, mfString, cmdSizeM, "标准 (240×430)")
	addItem(sizeSub, mfString, cmdSizeL, "较大 (300×535)")
	addItem(hMenu, mfPopup, sizeSub, "体型大小")

	testSub, _, _ := procCreatePopupMenu.Call()
	addItem(testSub, mfString, cmdStateIdle, "待机 (idle)")
	addItem(testSub, mfString, cmdStateWork, "工作中 (working)")
	addItem(testSub, mfString, cmdStateAsk, "等待确认 (asking)")
	addItem(testSub, mfString, cmdStateDone, "已完成 (done)")
	addItem(testSub, mfString, cmdStateErr, "报错 (error)")
	addItem(hMenu, mfPopup, testSub, "状态预览")

	addSep(hMenu)
	addItem(hMenu, mfString, cmdSettings, "设置…")
	addItem(hMenu, mfString, cmdQuit, "退出 AAF")

	cx, cy, _ := GetCursorPos()
	procSetForegroundWindow.Call(w.hwnd)
	cmd, _, _ := procTrackPopupMenuEx.Call(hMenu, tpmRightButton|tpmReturnCmd|tpmBottomAlign, uintptr(cx), uintptr(cy), w.hwnd, 0)

	switch {
	case cmd == cmdToggleVis:
		w.cb.OnTrayAction("toggle_vis", "")
	case cmd == cmdHome:
		w.cb.OnTrayAction("home", "")
	case cmd == cmdCorner:
		w.cb.OnTrayAction("corner", "")
	case cmd == cmdAudio:
		w.cb.OnTrayAction("toggle_audio", "")
	case cmd == cmdStroll:
		w.cb.OnTrayAction("toggle_stroll", "")
	case cmd == cmdGhost:
		w.cb.OnTrayAction("toggle_ghost", "")
	case cmd == cmdPin:
		w.cb.OnTrayAction("toggle_pin", "")
	case cmd == cmdBehStroll:
		w.cb.OnTrayAction("behavior", "stroll")
	case cmd == cmdBehTop:
		w.cb.OnTrayAction("behavior", "peek_window_top")
	case cmd == cmdBehBot:
		w.cb.OnTrayAction("behavior", "peek_bottom")
	case cmd == cmdBehRight:
		w.cb.OnTrayAction("behavior", "peek_right")
	case cmd == cmdBehLeft:
		w.cb.OnTrayAction("behavior", "peek_left")
	case cmd == cmdSizeS:
		w.cb.OnTrayAction("size", "s")
	case cmd == cmdSizeM:
		w.cb.OnTrayAction("size", "m")
	case cmd == cmdSizeL:
		w.cb.OnTrayAction("size", "l")
	case cmd == cmdStateIdle:
		w.cb.OnTrayAction("preview_state", "idle")
	case cmd == cmdStateWork:
		w.cb.OnTrayAction("preview_state", "working")
	case cmd == cmdStateAsk:
		w.cb.OnTrayAction("preview_state", "asking")
	case cmd == cmdStateDone:
		w.cb.OnTrayAction("preview_state", "done")
	case cmd == cmdStateErr:
		w.cb.OnTrayAction("preview_state", "error")
	case cmd >= cmdPackBase && int(cmd-cmdPackBase) < len(ts.PackIDs):
		w.cb.OnTrayAction("activate_pack", ts.PackIDs[int(cmd-cmdPackBase)])
	case cmd == cmdSettings:
		w.cb.OnTrayAction("open_settings", "")
	case cmd == cmdQuit:
		w.cb.OnTrayAction("quit", "")
	}
}

// Run creates the Win32 layered window on a locked OS thread and executes the Windows message pump.
func (w *NativeWindow) Run(onReady func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	petWndRegOnce.Do(func() {
		hCur, _, _ := procLoadCursorW.Call(0, idcArrow)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   syscall.NewCallback(aafWndProc),
			HInstance:     hInst,
			HCursor:       hCur,
			LpszClassName: petWndClsName,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})

	activeWinMu.Lock()
	activeWin = w
	activeWinMu.Unlock()

	hx, hy, physW, physH := 100, 100, 240, 430
	if w.cb.InitialRect != nil {
		hx, hy, physW, physH = w.cb.InitialRect(w.dpiScale)
	}
	title := "AAF Runtime"
	if w.cb.WindowTitle != nil {
		if t := w.cb.WindowTitle(); t != "" {
			title = t
		}
	}

	exStyle := uintptr(wsExLayered | wsExToolWindow | wsExNoActivate)
	if w.cb.InitialPinned != nil && w.cb.InitialPinned() {
		exStyle |= wsExTopmost
	}
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(petWndClsName)),
		uintptr(unsafe.Pointer(mustUTF16Ptr(title))),
		wsPopup,
		uintptr(hx), uintptr(hy), uintptr(physW), uintptr(physH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return syscall.GetLastError()
	}
	w.hwnd = hwnd
	w.addTrayIcon()
	procShowWindow.Call(hwnd, swShowNA)

	if onReady != nil {
		onReady()
	}

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	w.removeTrayIcon()
	w.destroyDIB()
	return nil
}

func signedLoHi16(lp uintptr) (int, int) {
	return int(int16(lp & 0xFFFF)), int(int16((lp >> 16) & 0xFFFF))
}

func aafWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	activeWinMu.RLock()
	w := activeWin
	activeWinMu.RUnlock()

	if w != nil && (w.hwnd == 0 || hwnd == w.hwnd) {
		switch msg {
		case wmAppRun:
			w.drainUIQueue()
			return 0
		case wmAppPresent:
			w.presentStagingOnUI()
			return 0
		case wmAppQuit:
			procDestroyWindow.Call(hwnd)
			return 0
		case wmAppShow:
			if w.cb.OnShowRequest != nil {
				w.cb.OnShowRequest()
			}
			return 0
		case wmDestroy:
			procPostQuitMessage.Call(0)
			return 0
		case wmAppTray:
			if lParam == wmLButtonUp && w.cb.OnTrayLeftClick != nil {
				w.cb.OnTrayLeftClick()
			} else if lParam == wmRButtonUp {
				w.showTrayMenu()
			}
			return 0
		case wmLButtonDown:
			x, y := signedLoHi16(lParam)
			procSetCapture.Call(hwnd)
			if w.cb.OnMouseDown != nil {
				w.cb.OnMouseDown(x, y)
			}
			return 0
		case wmMouseMove:
			x, y := signedLoHi16(lParam)
			if !w.trackingLeave {
				tme := trackMouseEventStruct{CbSize: uint32(unsafe.Sizeof(trackMouseEventStruct{})), DwFlags: tmeLeave, HwndTrack: hwnd}
				procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
				w.trackingLeave = true
			}
			if w.cb.OnMouseMove != nil {
				w.cb.OnMouseMove(x, y)
			}
			return 0
		case wmLButtonUp:
			x, y := signedLoHi16(lParam)
			if w.cb.OnMouseUp != nil {
				w.cb.OnMouseUp(x, y)
			}
			procReleaseCapture.Call()
			return 0
		case wmCaptureChanged:
			if w.cb.OnCaptureLost != nil {
				w.cb.OnCaptureLost()
			}
			return 0
		case wmMouseLeave:
			w.trackingLeave = false
			if w.cb.OnMouseLeave != nil {
				w.cb.OnMouseLeave()
			}
			return 0
		case wmMouseWheel:
			delta := int(int16((wParam >> 16) & 0xFFFF))
			ctrlHeld := (wParam & mkControl) != 0
			if w.cb.OnMouseWheel != nil {
				w.cb.OnMouseWheel(delta, ctrlHeld)
			}
			return 0
		case wmRButtonUp:
			x, y := signedLoHi16(lParam)
			if w.cb.OnRightClick != nil {
				w.cb.OnRightClick(x, y)
			}
			return 0
		case wmSetCursor:
			kind := ""
			if w.cb.OnCursorKind != nil {
				kind = w.cb.OnCursorKind()
			} else if w.cb.OnHoverCursor != nil && w.cb.OnHoverCursor() {
				kind = "hand"
			}
			switch kind {
			case "nwse":
				h, _, _ := procLoadCursorW.Call(0, idcSizeNWSE)
				procSetCursor.Call(h)
			case "hand":
				h, _, _ := procLoadCursorW.Call(0, idcHand)
				procSetCursor.Call(h)
			default:
				h, _, _ := procLoadCursorW.Call(0, idcArrow)
				procSetCursor.Call(h)
			}
			return 1
		}
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
