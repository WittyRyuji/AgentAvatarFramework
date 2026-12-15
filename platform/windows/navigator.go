//go:build windows

package windows

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// Navigator implements stage.HostNavigator for all 4 vendor-neutral JumpAction strategies
// (http_callback, uri, window_focus with optional DWM crossfade palette switch, none).
type Navigator struct {
	uiFn     func(fn func())
	petHWND  func() uintptr
	isPinned func() bool
}

// NewNavigator wires UI-thread dispatch and pet HWND getters for Z-ordered freeze overlays.
func NewNavigator(runOnUI func(func()), petHWND func() uintptr, isPinned func() bool) *Navigator {
	return &Navigator{uiFn: runOnUI, petHWND: petHWND, isPinned: isPinned}
}

// Jump executes action cleanly without blocking the UI thread.
func (n *Navigator) Jump(action *schema.JumpAction, fallbackTitle string) {
	if action == nil || action.Type == "" || action.Type == schema.JumpNone {
		return
	}
	switch action.Type {
	case schema.JumpHTTPCallback:
		if !schema.IsLoopbackHTTPURL(action.URL) {
			return
		}
		var body []byte
		if action.Body != nil {
			body, _ = json.Marshal(action.Body)
		} else {
			body = []byte("{}")
		}
		client := &http.Client{Timeout: 800 * time.Millisecond}
		resp, err := client.Post(action.URL, "application/json", bytes.NewReader(body))
		if err == nil && resp != nil {
			_ = resp.Body.Close()
		}

	case schema.JumpURI:
		if len(action.Validate(nil)) == 0 {
			openExternalURI(action.URI)
		}

	case schema.JumpWindowFocus:
		n.focusWindow(action, fallbackTitle)
	}
}

func (n *Navigator) focusWindow(action *schema.JumpAction, fallbackTitle string) {
	wantExe := strings.ToLower(strings.TrimSpace(action.HostExe))
	wantTitle := strings.TrimSpace(action.WindowTitle)
	if wantTitle == "" {
		wantTitle = strings.TrimSpace(fallbackTitle)
	}
	cleanQuery := ""
	if action.Palette != nil {
		cleanQuery = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(action.Palette.Query), "…"))
	}

	var exactHWND, fallbackHWND uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		pid := getWindowPID(hwnd)
		if pid == 0 {
			return 1
		}
		if action.HostPID > 0 && int(pid) == action.HostPID {
			exactHWND = hwnd
			return 0
		}
		if wantExe != "" {
			img := strings.ToLower(processImageNameForPID(pid))
			if !strings.HasSuffix(img, `\`+wantExe) && img != wantExe {
				return 1
			}
		}
		wt := windowTitleW(hwnd)
		if wt == "" {
			return 1
		}
		if fallbackHWND == 0 {
			fallbackHWND = hwnd
		}
		if wantTitle != "" && WindowTitleMatchesConversation(wt, wantTitle) {
			exactHWND = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)

	target := exactHWND
	if target == 0 {
		target = fallbackHWND
	}
	if target == 0 {
		return
	}

	fgBefore, _, _ := procGetForegroundWindow.Call()
	wasFG := fgBefore == target
	if !bringWindowToForeground(target) {
		return
	}
	if exactHWND != 0 {
		return
	}
	// Tier 1 (Primary): Direct UI Automation hyperlink invocation when the host exposes a
	// matching accessibility link (e.g. TargetURLSuffix "/c/<sessionId>"). Zero keystrokes,
	// zero clipboard mutation, zero palette flicker (~35ms total).
	if action.TargetURLSuffix != "" && invokeHyperlinkUIA(target, action.TargetURLSuffix, wantTitle) {
		return
	}
	if action.Palette == nil || cleanQuery == "" {
		return
	}

	tStart := time.Now()
	if !wasFG {
		time.Sleep(25 * time.Millisecond)
	}

	var petHwnd uintptr
	if n.petHWND != nil {
		petHwnd = n.petHWND()
	}
	pinned := n.isPinned != nil && n.isPinned()
	closeFreeze := showWindowFreezeOverlay(n.uiFn, target, petHwnd, pinned, 1400*time.Millisecond)
	defer closeFreeze()

	modVK, keyVK := parseShortcutChord(action.Palette.Shortcut)
	if keyVK == 0 {
		modVK, keyVK = 0x11, 0x4B // default Ctrl+K
	}

	const (
		vkControl = 0x11
		vkKeyA    = 0x41
		vkKeyV    = 0x56
		vkReturn  = 0x0D
	)

	// Inject query atomically via clipboard snapshot/restore + Ctrl+A + Ctrl+V so residual
	// text is cleared, per-character debounce resets are avoided, and concurrent typing/IME
	// cannot interleave with the search string.
	clipSnap := snapshotClipboard()
	pastedViaClip := setClipboardTextRetry(cleanQuery)
	if pastedViaClip {
		defer restoreClipboardSnapshot(clipSnap)
	}

	matchTarget := wantTitle
	if matchTarget == "" {
		matchTarget = cleanQuery
	}

	trySwitch := func(afterPalette, afterPaste, pollMax time.Duration) bool {
		if fg, _, _ := procGetForegroundWindow.Call(); fg != target {
			return false
		}
		sendVirtualKeyChord(modVK, keyVK)

		time.Sleep(afterPalette)
		if fg, _, _ := procGetForegroundWindow.Call(); fg != target {
			return false
		}
		if pastedViaClip {
			sendVirtualKeyChord(vkControl, vkKeyA)
			time.Sleep(15 * time.Millisecond)
			if fg, _, _ := procGetForegroundWindow.Call(); fg != target {
				return false
			}
			sendVirtualKeyChord(vkControl, vkKeyV)
		} else {
			sendUnicodeText(cleanQuery)
		}

		// Electron/Antigravity Ctrl+K search uses a ~250-300ms filter debounce; wait >=330ms
		// so Enter never activates the default unfiltered MRU #0 item.
		time.Sleep(afterPaste)
		if fg, _, _ := procGetForegroundWindow.Call(); fg != target {
			return false
		}
		sendVirtualKeyChord(0, vkReturn)

		deadline := time.Now().Add(pollMax)
		for time.Now().Before(deadline) {
			time.Sleep(15 * time.Millisecond)
			if WindowTitleMatchesConversation(windowTitleW(target), matchTarget) {
				return true
			}
		}
		return WindowTitleMatchesConversation(windowTitleW(target), matchTarget)
	}

	afterPalette := 95 * time.Millisecond
	afterPaste := 330 * time.Millisecond
	if !wasFG {
		afterPalette = 115 * time.Millisecond
		afterPaste = 350 * time.Millisecond
	}

	switched := trySwitch(afterPalette, afterPaste, 240*time.Millisecond)
	if !switched {
		if fg, _, _ := procGetForegroundWindow.Call(); fg == target && !WindowTitleMatchesConversation(windowTitleW(target), matchTarget) {
			if pastedViaClip {
				_ = setClipboardTextRetry(cleanQuery)
			}
			switched = trySwitch(140*time.Millisecond, 420*time.Millisecond, 260*time.Millisecond)
		}
	}

	if switched {
		time.Sleep(20 * time.Millisecond)
	} else {
		rem := 900*time.Millisecond - time.Since(tStart)
		if rem > 55*time.Millisecond {
			rem = 55 * time.Millisecond
		}
		if rem < 25*time.Millisecond {
			rem = 25 * time.Millisecond
		}
		time.Sleep(rem)
	}
}

type savedClipboardItem struct {
	format uint32
	data   []byte
}

type clipboardSnapshot struct {
	ok    bool
	items []savedClipboardItem
}

func isSafeHGlobalClipboardFormat(format uint32) bool {
	const (
		cfText    = 1
		cfOEMText = 7
		cfDIB     = 8
		cfHDROP   = 15
		cfDIBV5   = 17
	)
	switch format {
	case cfText, cfOEMText, cfDIB, cfUnicodeText, cfHDROP, cfDIBV5:
		return true
	}
	if format < 0xC000 {
		return false
	}
	var nameBuf [128]uint16
	n, _, _ := procGetClipboardFormatName.Call(uintptr(format), uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(len(nameBuf)))
	if n == 0 {
		return false
	}
	switch strings.ToLower(syscall.UTF16ToString(nameBuf[:n])) {
	case "html format", "rich text format", "png", "text/html", "uniformresourcelocatorw":
		return true
	}
	return false
}

func openClipboardWithRetry() bool {
	for i := 0; i < 6; i++ {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			return true
		}
		time.Sleep(8 * time.Millisecond)
	}
	return false
}

func snapshotClipboard() clipboardSnapshot {
	if !openClipboardWithRetry() {
		return clipboardSnapshot{}
	}
	defer procCloseClipboard.Call()

	const maxTotalBytes = 32 * 1024 * 1024
	var total int
	var items []savedClipboardItem
	var fmtID uintptr
	for {
		fmtID, _, _ = procEnumClipboardFormats.Call(fmtID)
		if fmtID == 0 {
			break
		}
		f := uint32(fmtID)
		if !isSafeHGlobalClipboardFormat(f) {
			continue
		}
		h, _, _ := procGetClipboardData.Call(fmtID)
		if h == 0 {
			continue
		}
		sz, _, _ := procGlobalSize.Call(h)
		if sz == 0 || total+int(sz) > maxTotalBytes {
			continue
		}
		ptr, _, _ := procGlobalLock.Call(h)
		if ptr == 0 {
			continue
		}
		cp := make([]byte, int(sz))
		copy(cp, unsafe.Slice((*byte)(ptrFromUintptr(ptr)), int(sz)))
		procGlobalUnlock.Call(h)
		items = append(items, savedClipboardItem{format: f, data: cp})
		total += int(sz)
	}
	return clipboardSnapshot{ok: true, items: items}
}

func restoreClipboardSnapshot(snap clipboardSnapshot) {
	if !snap.ok {
		return
	}
	if !openClipboardWithRetry() {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	for _, it := range snap.items {
		if len(it.data) == 0 {
			continue
		}
		hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, uintptr(len(it.data)))
		if hMem == 0 {
			continue
		}
		ptr, _, _ := procGlobalLock.Call(hMem)
		if ptr == 0 {
			continue
		}
		copy(unsafe.Slice((*byte)(ptrFromUintptr(ptr)), len(it.data)), it.data)
		procGlobalUnlock.Call(hMem)
		procSetClipboardData.Call(uintptr(it.format), hMem)
	}
}

func setClipboardTextRetry(text string) bool {
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) == 0 {
		return false
	}
	if !openClipboardWithRetry() {
		return false
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	byteLen := uintptr(len(u16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return false
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return false
	}
	dst := unsafe.Slice((*uint16)(ptrFromUintptr(ptr)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)
	ret, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem)
	return ret != 0
}

// WindowTitleMatchesConversation matches both "<Conversation> - <Workspace>..." and
// truncated long window titles (e.g. "Code Localization And Err..." vs "Code Localization And Error…").
func WindowTitleMatchesConversation(winTitle, targetTitle string) bool {
	wt := strings.TrimSpace(strings.ToLower(winTitle))
	rawTarget := strings.TrimSpace(targetTitle)
	want := strings.TrimSpace(strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(rawTarget, "…"), "...")))
	if wt == "" || want == "" {
		return false
	}
	if wt == want {
		return true
	}
	if idx := strings.Index(wt, " - "); idx > 0 {
		convPart := strings.TrimSpace(wt[:idx])
		if convPart == want {
			return true
		}
		if (strings.HasSuffix(rawTarget, "…") || strings.HasSuffix(rawTarget, "...")) &&
			len([]rune(want)) >= 8 && strings.HasPrefix(convPart, want) {
			return true
		}
		if strings.HasSuffix(convPart, "...") || strings.HasSuffix(convPart, "…") {
			convStem := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(convPart, "..."), "…"))
			if len([]rune(convStem)) >= 8 && (strings.HasPrefix(want, convStem) || strings.HasPrefix(convStem, want)) {
				return true
			}
		}
		return false
	}
	if strings.HasSuffix(wt, "...") || strings.HasSuffix(wt, "…") {
		wtStem := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(wt, "..."), "…"))
		if len([]rune(wtStem)) >= 8 && (strings.HasPrefix(want, wtStem) || strings.HasPrefix(wtStem, want)) {
			return true
		}
	}
	return false
}

func parseShortcutChord(s string) (uint16, uint16) {
	parts := strings.Split(strings.ToUpper(strings.TrimSpace(s)), "+")
	var mod, key uint16
	for _, p := range parts {
		p = strings.TrimSpace(p)
		switch p {
		case "CTRL", "CONTROL":
			mod = 0x11
		case "ALT":
			mod = 0x12
		case "SHIFT":
			mod = 0x10
		default:
			if len(p) == 1 && p[0] >= 'A' && p[0] <= 'Z' {
				key = uint16(p[0])
			}
		}
	}
	return mod, key
}

// --- Win32 keyboard, foreground, and DWM crossfade freeze overlay ---

type winKeyboardInput struct {
	Type      uint32
	_pad0     uint32
	WVk       uint16
	WScan     uint16
	DwFlags   uint32
	Time      uint32
	_pad1     uint32
	ExtraInfo uintptr
	_pad2     uint64
}

func sendKeyInputs(inputs []winKeyboardInput) {
	if len(inputs) == 0 {
		return
	}
	procSendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
}

func sendVirtualKeyChord(modVK, keyVK uint16) {
	const (
		inputKeyboard = 1
		keyeventfUp   = 0x0002
	)
	var seq []winKeyboardInput
	if modVK != 0 {
		seq = append(seq, winKeyboardInput{Type: inputKeyboard, WVk: modVK})
	}
	seq = append(seq,
		winKeyboardInput{Type: inputKeyboard, WVk: keyVK},
		winKeyboardInput{Type: inputKeyboard, WVk: keyVK, DwFlags: keyeventfUp},
	)
	if modVK != 0 {
		seq = append(seq, winKeyboardInput{Type: inputKeyboard, WVk: modVK, DwFlags: keyeventfUp})
	}
	sendKeyInputs(seq)
}

func sendUnicodeText(text string) {
	const (
		inputKeyboard    = 1
		keyeventfKeyUp   = 0x0002
		keyeventfUnicode = 0x0004
	)
	units := utf16.Encode([]rune(text))
	if len(units) == 0 {
		return
	}
	seq := make([]winKeyboardInput, 0, len(units)*2)
	for _, u := range units {
		seq = append(seq,
			winKeyboardInput{Type: inputKeyboard, WScan: u, DwFlags: keyeventfUnicode},
			winKeyboardInput{Type: inputKeyboard, WScan: u, DwFlags: keyeventfUnicode | keyeventfKeyUp},
		)
	}
	sendKeyInputs(seq)
}

func bringWindowToForeground(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	ico, _, _ := procIsIconic.Call(hwnd)
	if ico != 0 {
		procShowWindow.Call(hwnd, 9) // SW_RESTORE
	} else {
		procShowWindow.Call(hwnd, 5) // SW_SHOW
	}
	fgHwnd, _, _ := procGetForegroundWindow.Call()
	if fgHwnd == hwnd {
		return true
	}
	curTid, _, _ := procGetCurrentThreadId.Call()
	var fgPid, targetPid uint32
	fgTid, _, _ := procGetWindowThreadPID.Call(fgHwnd, uintptr(unsafe.Pointer(&fgPid)))
	targetTid, _, _ := procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&targetPid)))

	if fgTid != 0 && fgTid != curTid {
		procAttachThreadInput.Call(curTid, fgTid, 1)
		defer procAttachThreadInput.Call(curTid, fgTid, 0)
	}
	if targetTid != 0 && targetTid != curTid && targetTid != fgTid {
		procAttachThreadInput.Call(curTid, targetTid, 1)
		defer procAttachThreadInput.Call(curTid, targetTid, 0)
	}
	procAllowSetForegroundWin.Call(uintptr(targetPid))
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)

	fgNow, _, _ := procGetForegroundWindow.Call()
	if fgNow != hwnd {
		sendVirtualKeyChord(0, 0x12) // brief Alt tap
		time.Sleep(20 * time.Millisecond)
		procBringWindowToTop.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
		fgNow, _, _ = procGetForegroundWindow.Call()
	}
	return fgNow == hwnd
}

func openExternalURI(uri string) {
	u := strings.TrimSpace(uri)
	if u == "" {
		return
	}
	verb, _ := syscall.UTF16PtrFromString("open")
	target, err := syscall.UTF16PtrFromString(u)
	if err != nil {
		return
	}
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
}

var (
	freezeClassOnce sync.Once
	freezeClassOK   bool
	freezeMu        sync.Mutex
	activeFreeze    func()
)

func showWindowFreezeOverlay(runOnUI func(func()), targetHwnd, petHwnd uintptr, petPinned bool, maxLife time.Duration) func() {
	noop := func() {}
	if runOnUI == nil || targetHwnd == 0 {
		return noop
	}
	freezeMu.Lock()
	prev := activeFreeze
	activeFreeze = nil
	freezeMu.Unlock()
	if prev != nil {
		prev()
	}

	winRC, okW := getWindowRect(targetHwnd)
	if !okW {
		return noop
	}
	visRC, okV := getVisibleWindowRect(targetHwnd)
	if !okV {
		visRC = winRC
	}
	winW, winH := winRC.Right-winRC.Left, winRC.Bottom-winRC.Top
	visW, visH := visRC.Right-visRC.Left, visRC.Bottom-visRC.Top
	if winW <= 0 || winH <= 0 || visW <= 0 || visH <= 0 {
		return noop
	}
	srcX, srcY := visRC.Left-winRC.Left, visRC.Top-winRC.Top
	if srcX < 0 {
		srcX = 0
	}
	if srcY < 0 {
		srcY = 0
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return noop
	}
	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	bmp, _, _ := procCreateCompatibleBitmap.Call(screenDC, uintptr(winW), uintptr(winH))
	procReleaseDC.Call(0, screenDC)
	if memDC == 0 || bmp == 0 {
		if bmp != 0 {
			procDeleteObject.Call(bmp)
		}
		if memDC != 0 {
			procDeleteDC.Call(memDC)
		}
		return noop
	}
	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	printed, _, _ := procPrintWindow.Call(targetHwnd, memDC, 0x00000002) // PW_RENDERFULLCONTENT
	if printed == 0 {
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(memDC)
		return noop
	}

	var overlayHwnd uintptr
	ready := make(chan struct{})
	runOnUI(func() {
		defer close(ready)
		defer func() {
			procSelectObject.Call(memDC, oldBmp)
			procDeleteObject.Call(bmp)
			procDeleteDC.Call(memDC)
		}()
		freezeClassOnce.Do(func() {
			hInst, _, _ := procGetModuleHandleW.Call(0)
			var wc wndClassExW
			wc.CbSize = uint32(unsafe.Sizeof(wc))
			wc.LpfnWndProc = procDefWindowProcW.Addr()
			wc.HInstance = hInst
			wc.LpszClassName = mustUTF16Ptr("AAFFreezeOverlayClass")
			atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
			freezeClassOK = atom != 0
		})
		if !freezeClassOK {
			return
		}
		hInst, _, _ := procGetModuleHandleW.Call(0)
		exStyle := uintptr(wsExLayered | wsExTransparent | wsExNoActivate | wsExToolWindow | wsExTopmost)
		hwnd, _, _ := procCreateWindowExW.Call(
			exStyle,
			uintptr(unsafe.Pointer(mustUTF16Ptr("AAFFreezeOverlayClass"))),
			0, wsPopup,
			uintptr(visRC.Left), uintptr(visRC.Top), uintptr(visW), uintptr(visH),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}
		var disableAnim int32 = 1
		procDwmSetWindowAttr.Call(hwnd, 3, uintptr(unsafe.Pointer(&disableAnim)), unsafe.Sizeof(disableAnim))

		sdc, _, _ := procGetDC.Call(0)
		dstPt := winPoint{X: visRC.Left, Y: visRC.Top}
		srcPt := winPoint{X: srcX, Y: srcY}
		sz := winSize{CX: visW, CY: visH}
		bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: 0}
		okU, _, _ := procUpdateLayeredWindow.Call(hwnd, sdc, uintptr(unsafe.Pointer(&dstPt)), uintptr(unsafe.Pointer(&sz)), memDC, uintptr(unsafe.Pointer(&srcPt)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
		procReleaseDC.Call(0, sdc)
		if okU == 0 {
			procDestroyWindow.Call(hwnd)
			return
		}
		after := hwndTopmost
		if petPinned && petHwnd != 0 {
			after = petHwnd
		}
		procSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
		overlayHwnd = hwnd
	})
	<-ready
	if overlayHwnd == 0 {
		return noop
	}

	var once sync.Once
	var watchdog *time.Timer
	destroyNow := func() {
		once.Do(func() {
			if watchdog != nil {
				watchdog.Stop()
			}
			freezeMu.Lock()
			activeFreeze = nil
			freezeMu.Unlock()
			runOnUI(func() { procDestroyWindow.Call(overlayHwnd) })
		})
	}
	fadeClose := func() {
		once.Do(func() {
			if watchdog != nil {
				watchdog.Stop()
			}
			freezeMu.Lock()
			activeFreeze = nil
			freezeMu.Unlock()
			for _, a := range [3]byte{192, 118, 48} {
				alpha := a
				done := make(chan struct{})
				runOnUI(func() {
					defer close(done)
					bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: alpha, AlphaFormat: 0}
					procUpdateLayeredWindow.Call(overlayHwnd, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
				})
				<-done
				time.Sleep(14 * time.Millisecond)
			}
			runOnUI(func() { procDestroyWindow.Call(overlayHwnd) })
		})
	}
	watchdog = time.AfterFunc(maxLife, destroyNow)
	freezeMu.Lock()
	activeFreeze = destroyNow
	freezeMu.Unlock()
	return fadeClose
}
