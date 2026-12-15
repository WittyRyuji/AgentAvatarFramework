//go:build windows

package windows

import (
	"math"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modUser32                  = syscall.NewLazyDLL("user32.dll")
	modKernel32                = syscall.NewLazyDLL("kernel32.dll")
	modShell32                 = syscall.NewLazyDLL("shell32.dll")
	modDwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	modGdi32                   = syscall.NewLazyDLL("gdi32.dll")
	procGetModuleHandleW       = modKernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId     = modKernel32.NewProc("GetCurrentThreadId")
	procOpenProcess            = modKernel32.NewProc("OpenProcess")
	procCloseHandle            = modKernel32.NewProc("CloseHandle")
	procCreateMutexW           = modKernel32.NewProc("CreateMutexW")
	procQueryFullProcImgNameW  = modKernel32.NewProc("QueryFullProcessImageNameW")
	procGlobalAlloc            = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock             = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock           = modKernel32.NewProc("GlobalUnlock")
	procGlobalSize             = modKernel32.NewProc("GlobalSize")
	procSetProcessDpiAwareCtx  = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procGetDpiForSystem        = modUser32.NewProc("GetDpiForSystem")
	procRegisterClassExW       = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW        = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow          = modUser32.NewProc("DestroyWindow")
	procFindWindowW            = modUser32.NewProc("FindWindowW")
	procDefWindowProcW         = modUser32.NewProc("DefWindowProcW")
	procShowWindow             = modUser32.NewProc("ShowWindow")
	procSetForegroundWindow    = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop       = modUser32.NewProc("BringWindowToTop")
	procAttachThreadInput      = modUser32.NewProc("AttachThreadInput")
	procAllowSetForegroundWin  = modUser32.NewProc("AllowSetForegroundWindow")
	procGetForegroundWindow    = modUser32.NewProc("GetForegroundWindow")
	procIsWindowVisible        = modUser32.NewProc("IsWindowVisible")
	procIsWindow               = modUser32.NewProc("IsWindow")
	procIsIconic               = modUser32.NewProc("IsIconic")
	procEnumWindows            = modUser32.NewProc("EnumWindows")
	procGetWindowThreadPID     = modUser32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW          = modUser32.NewProc("GetClassNameW")
	procGetWindowTextW         = modUser32.NewProc("GetWindowTextW")
	procGetWindowTextLenW      = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowLongW         = modUser32.NewProc("GetWindowLongW")
	procGetWindowLongPtrW      = modUser32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW      = modUser32.NewProc("SetWindowLongPtrW")
	procGetWindowRect          = modUser32.NewProc("GetWindowRect")
	procGetCursorPos           = modUser32.NewProc("GetCursorPos")
	procGetAsyncKeyState       = modUser32.NewProc("GetAsyncKeyState")
	procSystemParametersInf    = modUser32.NewProc("SystemParametersInfoW")
	procMonitorFromWindow      = modUser32.NewProc("MonitorFromWindow")
	procMonitorFromPoint       = modUser32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW        = modUser32.NewProc("GetMonitorInfoW")
	procEnumDisplayMonitors    = modUser32.NewProc("EnumDisplayMonitors")
	procSetWindowPos           = modUser32.NewProc("SetWindowPos")
	procSendInput              = modUser32.NewProc("SendInput")
	procGetMessageW            = modUser32.NewProc("GetMessageW")
	procTranslateMessage       = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW       = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage        = modUser32.NewProc("PostQuitMessage")
	procPostMessageW           = modUser32.NewProc("PostMessageW")
	procUpdateLayeredWindow    = modUser32.NewProc("UpdateLayeredWindow")
	procPrintWindow            = modUser32.NewProc("PrintWindow")
	procLoadCursorW            = modUser32.NewProc("LoadCursorW")
	procSetCursor              = modUser32.NewProc("SetCursor")
	procSetCapture             = modUser32.NewProc("SetCapture")
	procReleaseCapture         = modUser32.NewProc("ReleaseCapture")
	procTrackMouseEvent        = modUser32.NewProc("TrackMouseEvent")
	procCreatePopupMenu        = modUser32.NewProc("CreatePopupMenu")
	procDestroyMenu            = modUser32.NewProc("DestroyMenu")
	procAppendMenuW            = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenuEx       = modUser32.NewProc("TrackPopupMenuEx")
	procCreateIconIndirect     = modUser32.NewProc("CreateIconIndirect")
	procDestroyIcon            = modUser32.NewProc("DestroyIcon")
	procOpenClipboard          = modUser32.NewProc("OpenClipboard")
	procEmptyClipboard         = modUser32.NewProc("EmptyClipboard")
	procGetClipboardData       = modUser32.NewProc("GetClipboardData")
	procSetClipboardData       = modUser32.NewProc("SetClipboardData")
	procCloseClipboard         = modUser32.NewProc("CloseClipboard")
	procEnumClipboardFormats   = modUser32.NewProc("EnumClipboardFormats")
	procGetClipboardFormatName = modUser32.NewProc("GetClipboardFormatNameW")
	procGetDC                  = modUser32.NewProc("GetDC")
	procReleaseDC              = modUser32.NewProc("ReleaseDC")
	procShellNotifyIconW       = modShell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW          = modShell32.NewProc("ShellExecuteW")
	procDwmGetWindowAttr       = modDwmapi.NewProc("DwmGetWindowAttribute")
	procDwmSetWindowAttr       = modDwmapi.NewProc("DwmSetWindowAttribute")
	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")
	procCreateDIBSection       = modGdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = modGdi32.NewProc("CreateBitmap")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
)

const (
	spiGetWorkArea           = 0x0030
	vkLButton                = 0x01
	wsPopup                  = 0x80000000
	wsExLayered              = 0x00080000
	wsExTopmost              = 0x00000008
	wsExTransparent          = 0x00000020
	wsExToolWindow           = 0x00000080
	wsExNoActivate           = 0x08000000
	swHide                   = 0
	swShow                   = 5
	swShowNA                 = 8
	hwndTopmost              = ^uintptr(0)
	hwndNoTopmost            = ^uintptr(1)
	swpNoSize                = 0x0001
	swpNoMove                = 0x0002
	swpNoZOrder              = 0x0004
	swpNoActivate            = 0x0010
	swpShowWindow            = 0x0040
	gwlExStyle               = -20
	dwmwaExtendedFrameBounds = 9
	dwmwaCloaked             = 14
	ulwAlpha                 = 0x00000002
	acSrcOver                = 0x00
	acSrcAlpha               = 0x01
	biRGB                    = 0
	dibRGBColors             = 0
	idcArrow                 = 32512
	idcSizeNWSE              = 32642
	idcHand                  = 32649
	wmDestroy                = 0x0002
	wmSetCursor              = 0x0020
	wmMouseMove              = 0x0200
	wmLButtonDown            = 0x0201
	wmLButtonUp              = 0x0202
	wmRButtonUp              = 0x0205
	wmMouseWheel             = 0x020A
	mkControl                = 0x0008
	wmCaptureChanged         = 0x0215
	wmMouseLeave             = 0x02A3
	wmAppRun                 = 0x8001
	wmAppTray                = 0x8002
	wmAppPresent             = 0x8003
	wmAppQuit                = 0x8004
	wmAppShow                = 0x8005
	tmeLeave                 = 0x00000002
	nimAdd                   = 0x00000000
	nimDelete                = 0x00000002
	nifMessage               = 0x00000001
	nifIcon                  = 0x00000002
	nifTip                   = 0x00000004
	mfString                 = 0x00000000
	mfChecked                = 0x00000008
	mfPopup                  = 0x00000010
	mfSeparator              = 0x00000800
	tpmRightButton           = 0x0002
	tpmBottomAlign           = 0x0020
	tpmReturnCmd             = 0x0100
	gmemMoveable             = 0x0002
	cfUnicodeText            = 13
	errAlreadyExists         = 183
)

// Rect represents a screen rectangle in physical pixels.
type Rect struct {
	Left, Top, Right, Bottom int32
}

// MonitorInfo describes one physical display's full bounds and taskbar-excluded work area.
type MonitorInfo struct {
	Bounds  Rect
	Work    Rect
	Primary bool
}

type winMonitorInfo struct {
	CbSize    uint32
	RcMonitor Rect
	RcWork    Rect
	DwFlags   uint32
}

type winPoint struct {
	X, Y int32
}

type winSize struct {
	CX, CY int32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type notifyIconDataW struct {
	CbSize           uint32
	Hwnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
}

type trackMouseEventStruct struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

func mustUTF16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func clampByteInt(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// EnablePerMonitorDPIv2 enables Per-Monitor DPI v2 awareness and returns the primary DPI scale.
func EnablePerMonitorDPIv2() float64 {
	const dpiAwarePMv2 = ^uintptr(3)
	procSetProcessDpiAwareCtx.Call(dpiAwarePMv2)
	dpi, _, _ := procGetDpiForSystem.Call()
	if dpi < 96 || dpi > 480 {
		return 1.0
	}
	return float64(dpi) / 96.0
}

// AcquireSingleInstance acquires a named Windows mutex. If already held, returns (nil, false).
func AcquireSingleInstance(mutexName string) (func(), bool) {
	if strings.TrimSpace(mutexName) == "" {
		mutexName = `Local\AAFRuntimeSingleInstance`
	}
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mustUTF16Ptr(mutexName))))
	if h == 0 {
		return func() {}, true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == errAlreadyExists {
		procCloseHandle.Call(h)
		return nil, false
	}
	return func() {
		procCloseHandle.Call(h)
	}, true
}

// NotifyExistingWindow wakes an already-running AAF runtime window if present.
func NotifyExistingWindow() bool {
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(petWndClsName)), 0)
	if hwnd == 0 {
		return false
	}
	procPostMessageW.Call(hwnd, wmAppShow, 0, 0)
	return true
}

// GetWorkArea returns the primary desktop work area (excluding taskbar) in physical pixels.
func GetWorkArea() Rect {
	var wa Rect
	r, _, _ := procSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if r == 0 {
		return Rect{Left: 0, Top: 0, Right: 1920, Bottom: 1040}
	}
	return wa
}

func monitorInfoFromHandle(hMon uintptr) (MonitorInfo, bool) {
	if hMon == 0 {
		return MonitorInfo{}, false
	}
	var mi winMonitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	if r == 0 {
		return MonitorInfo{}, false
	}
	return MonitorInfo{
		Bounds:  mi.RcMonitor,
		Work:    mi.RcWork,
		Primary: (mi.DwFlags & 1) != 0,
	}, true
}

// GetMonitorForWindow returns the monitor (bounds + work area) currently hosting hwnd.
func GetMonitorForWindow(hwnd uintptr) MonitorInfo {
	const monitorDefaultToNearest = 2
	if hwnd != 0 {
		hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
		if mi, ok := monitorInfoFromHandle(hMon); ok {
			return mi
		}
	}
	wa := GetWorkArea()
	return MonitorInfo{Bounds: wa, Work: wa, Primary: true}
}

// GetWorkAreaForPoint returns the monitor work area nearest to physical screen coordinate (x, y).
func GetWorkAreaForPoint(x, y int32) Rect {
	const monitorDefaultToNearest = 2
	// POINT packed into a single 64-bit register on amd64: low 32 bits = X, high 32 bits = Y.
	packed := uintptr(uint32(x)) | (uintptr(uint32(y)) << 32)
	hMon, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
	if mi, ok := monitorInfoFromHandle(hMon); ok {
		return mi.Work
	}
	return GetWorkArea()
}

// GetAllMonitors enumerates all active monitors on the virtual desktop.
func GetAllMonitors() []MonitorInfo {
	var out []MonitorInfo
	cb := syscall.NewCallback(func(hMon uintptr, _ uintptr, _ uintptr, _ uintptr) uintptr {
		if mi, ok := monitorInfoFromHandle(hMon); ok {
			out = append(out, mi)
		}
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, cb, 0)
	if len(out) == 0 {
		wa := GetWorkArea()
		out = append(out, MonitorInfo{Bounds: wa, Work: wa, Primary: true})
	}
	return out
}

// HasAdjacentMonitor reports whether cur has another monitor touching its "left" or "right" edge
// (an internal multi-monitor seam rather than a physical outer screen bezel).
func HasAdjacentMonitor(cur MonitorInfo, all []MonitorInfo, side string) bool {
	for _, m := range all {
		if m.Bounds == cur.Bounds {
			continue
		}
		// Vertical overlap check.
		if m.Bounds.Bottom <= cur.Bounds.Top || m.Bounds.Top >= cur.Bounds.Bottom {
			continue
		}
		switch side {
		case "right":
			if m.Bounds.Left >= cur.Bounds.Right-8 && m.Bounds.Left <= cur.Bounds.Right+8 {
				return true
			}
		case "left":
			if m.Bounds.Right >= cur.Bounds.Left-8 && m.Bounds.Right <= cur.Bounds.Left+8 {
				return true
			}
		}
	}
	return false
}

// GetCursorPos returns the current screen cursor position in physical pixels.
func GetCursorPos() (int32, int32, bool) {
	var pt winPoint
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y, r != 0
}

// IsLeftMouseDown reports whether the primary mouse button is currently held.
func IsLeftMouseDown() bool {
	r, _, _ := procGetAsyncKeyState.Call(vkLButton)
	return (r & 0x8000) != 0
}

func getWindowRect(hwnd uintptr) (Rect, bool) {
	var rc Rect
	if hwnd == 0 {
		return rc, false
	}
	r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	return rc, r != 0
}

// GetWindowRect returns the raw window rectangle in physical screen coordinates.
func GetWindowRect(hwnd uintptr) (Rect, bool) {
	return getWindowRect(hwnd)
}

func getVisibleWindowRect(hwnd uintptr) (Rect, bool) {
	var rc Rect
	if hwnd == 0 {
		return rc, false
	}
	hr, _, _ := procDwmGetWindowAttr.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&rc)), unsafe.Sizeof(rc))
	if hr == 0 && rc.Right > rc.Left && rc.Bottom > rc.Top {
		return rc, true
	}
	return getWindowRect(hwnd)
}

// GetVisibleWindowRect returns DWM extended frame bounds (excluding invisible Win10/11 shadow margins).
func GetVisibleWindowRect(hwnd uintptr) (Rect, bool) {
	return getVisibleWindowRect(hwnd)
}

func isWindowCloaked(hwnd uintptr) bool {
	var cloaked uint32
	hr, _, _ := procDwmGetWindowAttr.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
	return hr == 0 && cloaked != 0
}

func getWindowPID(hwnd uintptr) uint32 {
	var pid uint32
	if hwnd == 0 {
		return 0
	}
	procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func processImageNameForPID(pid uint32) string {
	const processQueryLimitedInfo = 0x1000
	h, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer procCloseHandle.Call(h)
	var buf [512]uint16
	sz := uint32(len(buf))
	ok, _, _ := procQueryFullProcImgNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&sz)))
	if ok == 0 || sz == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:sz])
}

func windowTitleW(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

// MoveWindowPhysical moves hwnd to physical coordinates (x, y) without altering size or Z-order.
func MoveWindowPhysical(hwnd uintptr, x, y int32) {
	if hwnd == 0 {
		return
	}
	procSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
}

func isIgnoredDesktopClass(cls string) bool {
	switch cls {
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "Progman", "WorkerW",
		"Windows.UI.Core.CoreWindow", "DV2ControlHost", "MsgrIMEWindowClass",
		"SysShadow", "NotifyIconOverflowWindow", "TopLevelWindowForOverflowXamlIsland":
		return true
	}
	return false
}

// IsWindowAliveAndVisible reports whether hwnd is valid, visible, unminimized, and not DWM-cloaked.
func IsWindowAliveAndVisible(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	w, _, _ := procIsWindow.Call(hwnd)
	if w == 0 {
		return false
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	ico, _, _ := procIsIconic.Call(hwnd)
	return vis != 0 && ico == 0 && !isWindowCloaked(hwnd)
}

// GetPerchableTopWindow finds the frontmost visible desktop window suitable for window-top perching.
func GetPerchableTopWindow(selfHwnd uintptr, petPhysW, petPhysH int) (uintptr, Rect, bool) {
	selfPID := getWindowPID(selfHwnd)
	minWinW := petPhysW + 40

	var foundHwnd uintptr
	var found Rect
	foundOK := false

	checkCandidate := func(hwnd uintptr) bool {
		if hwnd == 0 || hwnd == selfHwnd {
			return false
		}
		if selfPID != 0 && getWindowPID(hwnd) == selfPID {
			return false
		}
		if !IsWindowAliveAndVisible(hwnd) {
			return false
		}
		exIdx := int32(gwlExStyle)
		exStyle, _, _ := procGetWindowLongW.Call(hwnd, uintptr(exIdx))
		if (exStyle & wsExToolWindow) != 0 {
			return false
		}
		titleLen, _, _ := procGetWindowTextLenW.Call(hwnd)
		if titleLen == 0 {
			return false
		}
		buf := make([]uint16, 64)
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 && isIgnoredDesktopClass(syscall.UTF16ToString(buf[:n])) {
			return false
		}
		rc, ok := getVisibleWindowRect(hwnd)
		if !ok {
			return false
		}
		winW := int(rc.Right - rc.Left)
		winH := int(rc.Bottom - rc.Top)
		if winW < minWinW || winH < 180 {
			return false
		}
		// Check overlap against the candidate window's own monitor work area (supports multi-monitor!).
		mwa := GetMonitorForWindow(hwnd).Work
		if rc.Right <= mwa.Left+80 || rc.Left >= mwa.Right-80 {
			return false
		}
		foundHwnd = hwnd
		found = rc
		foundOK = true
		return true
	}

	fg, _, _ := procGetForegroundWindow.Call()
	if checkCandidate(fg) {
		return foundHwnd, found, true
	}
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if checkCandidate(hwnd) {
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return foundHwnd, found, foundOK
}

// SetClipboardText writes text to the Windows Unicode clipboard.
func SetClipboardText(text string) {
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) == 0 {
		return
	}
	r, _, _ := procOpenClipboard.Call(0)
	if r == 0 {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	byteLen := uintptr(len(u16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return
	}
	dst := unsafe.Slice((*uint16)(ptrFromUintptr(ptr)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)
	procSetClipboardData.Call(cfUnicodeText, hMem)
}
