//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"math"
	mrand "math/rand"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/api"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
	win "github.com/WittyRyuji/AgentAvatarFramework/platform/windows"
)

const aafVersion = "0.2.0"

// runtimeController bridges core/{eventflow,avatar,stage} with platform/windows NativeWindow.
type runtimeController struct {
	mu sync.RWMutex

	store *avatar.Store
	flow  *eventflow.Engine
	stage *stage.Stage
	video *win.VideoEngine
	audio *win.AudioPlayer
	nav   *win.Navigator
	win   *win.NativeWindow

	width   int
	height  int
	visible bool
	ghost   bool

	// Window & interactive UI state
	menuOpen    bool
	menuX       int
	menuY       int
	inboxOpen   bool
	hoverID     string
	hitRects       []win.UIHitRect
	volDragging    bool
	lastNonZeroVol int

	// Pointer drag state
	ptrDown      bool
	ptrDragging  bool
	ptrStartX    int
	ptrStartY    int
	ptrStartCurX int32
	ptrStartCurY int32
	winStartX    int32
	winStartY    int32
	constrain    string // "" | "x" | "y"
	detached     bool

	// Motion / animation state
	startedAt     time.Time
	curScale      float64
	bounceAmp     float32
	bounceStartAt time.Time
	warpAmount    float32
	warpActive    bool
	safeInsets    win.SafeInsets
	seamClipLeft  int
	seamClipRight int
	perchHWND     uintptr
	perchRelX     float64

	strollCancel chan struct{}
	nextAutoAt   time.Time
	rng          *mrand.Rand
	dirtyCh      chan struct{}
	stopCh       chan struct{}
}

func newRuntimeController(store *avatar.Store, flow *eventflow.Engine, cfg stage.RuntimeConfig, cfgPath string) *runtimeController {
	c := &runtimeController{
		store:      store,
		flow:       flow,
		video:      win.NewVideoEngine(),
		audio:      win.NewAudioPlayer(),
		width:      cfg.Width,
		height:     cfg.Height,
		visible:    true,
		startedAt:  time.Now(),
		curScale:   1.0,
		rng:        mrand.New(mrand.NewSource(time.Now().UnixNano())),
		dirtyCh:    make(chan struct{}, 1),
		stopCh:     make(chan struct{}),
		nextAutoAt: time.Now().Add(90 * time.Second),
	}
	if c.width < 140 {
		c.width = 240
	}
	if c.height < 220 {
		c.height = 430
	}

	c.nav = win.NewNavigator(
		func(fn func()) {
			if c.win != nil {
				c.win.RunOnUI(fn)
			}
		},
		func() uintptr {
			if c.win != nil {
				return c.win.HWND()
			}
			return 0
		},
		func() bool {
			if c.stage != nil {
				return c.stage.Config().Pinned
			}
			return true
		},
	)

	c.stage = stage.New(stage.StageOptions{
		Pack:       store.Active(),
		Config:     cfg,
		ConfigPath: cfgPath,
		Media:      c.video,
		Audio:      c.audio,
		Navigator:  c.nav,
		OnPostTouchAct: func(action string, delay time.Duration) {
			go func() {
				select {
				case <-c.stopCh:
					return
				case <-time.After(delay):
				}
				switch action {
				case "peek_side", "peek_right", "peek_left", "peek_window_top", "peek_bottom", "stroll":
					c.startBehavior(action)
				case "home":
					c.returnHome(false)
				}
			}()
		},
		OnReturnHome: func() {
			go c.returnHome(false)
		},
		OnVisualDirty: func() {
			c.markDirty()
		},
	})
	return c
}

func (c *runtimeController) markDirty() {
	select {
	case c.dirtyCh <- struct{}{}:
	default:
	}
}

func (c *runtimeController) capabilities() win.MenuCapabilities {
	p := c.stage.Pack()
	packs := c.store.List()
	caps := win.MenuCapabilities{PackCount: len(packs)}
	if p == nil {
		return caps
	}
	caps.ActivePack = p.Config.Meta.ID
	if st := p.Config.Behaviors.Stroll; st != nil && (st.Enabled == nil || *st.Enabled) && st.Walk != nil && !st.Walk.IsEmpty() {
		caps.HasStroll = true
	}
	if pk := p.Config.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) {
		caps.HasPeekSide = len(pk.SideMoods) > 0
		caps.HasPeekTop = pk.WindowTop != nil && !pk.WindowTop.IsEmpty()
		caps.HasPeekBottom = pk.Bottom != nil && !pk.Bottom.IsEmpty()
	}
	return caps
}

func (c *runtimeController) homePositionForSize(physW, physH int) (int, int) {
	cfg := c.stage.Config()
	if cfg.HasHome {
		wa := win.GetWorkAreaForPoint(int32(cfg.HomeX), int32(cfg.HomeY))
		x := max(int(wa.Left), min(int(wa.Right)-physW, cfg.HomeX))
		y := max(int(wa.Top), min(int(wa.Bottom)-physH, cfg.HomeY))
		return x, y
	}
	wa := win.GetWorkArea()
	return int(wa.Right) - physW - 24, int(wa.Bottom) - physH - 12
}

func (c *runtimeController) startLoops() {
	// 1. Subscribe directly to embedded core/eventflow in-process!
	go func() {
		ch, unsub := c.flow.Subscribe()
		defer unsub()
		for {
			select {
			case <-c.stopCh:
				return
			case ev, ok := <-ch:
				if !ok {
					return
				}
				c.stage.ApplyFlowEvent(ev)
				c.markDirty()
			}
		}
	}()

	// 2. Adaptive render loop (24fps steady / 60fps during warp or bounce / 18fps power-saver).
	go c.renderLoop()

	// 3. Autonomous stroll / peek & long-task working thoughts scheduler.
	go c.autonomyLoop()
}

func (c *runtimeController) stop() {
	select {
	case <-c.stopCh:
	default:
		close(c.stopCh)
	}
	c.cancelStroll()
	c.audio.Stop()
	c.video.Close()
}

func (c *runtimeController) renderLoop() {
	var frameBuf []byte
	var lastW, lastH int
	nextFrameAt := time.Now()
	for {
		cfg := c.stage.Config()
		c.mu.RLock()
		vis := c.visible
		animating := c.warpActive || c.bounceAmp > 0.005 || c.menuOpen || c.inboxOpen || len(c.stage.UnreadSessions()) > 0
		c.mu.RUnlock()

		beh := c.stage.Behavior()
		interval := 41 * time.Millisecond // ~24 fps steady
		if c.warpActive || c.bounceAmp > 0.005 {
			interval = 16 * time.Millisecond // 60 fps silky motion
		} else if beh == "stroll" || beh == "stroll_stop" {
			interval = 22 * time.Millisecond // ~45 fps deadline pacing so 1.45x walk + rewind never drop frames
		} else if cfg.PowerSaverFPS && !animating {
			interval = 55 * time.Millisecond // ~18 fps power-saver
		}

		nextFrameAt = nextFrameAt.Add(interval)
		if wait := time.Until(nextFrameAt); wait > 0 {
			select {
			case <-c.stopCh:
				return
			case <-c.dirtyCh:
				nextFrameAt = time.Now()
			case <-time.After(wait):
			}
		} else {
			// Reset deadline if behind (e.g. system sleep or visibility resume).
			nextFrameAt = time.Now()
			select {
			case <-c.stopCh:
				return
			default:
			}
		}

		if !vis || c.win == nil || c.win.HWND() == 0 {
			continue
		}

		now := time.Now()
		_, cbs := c.video.Tick(now)
		for _, fn := range cbs {
			go fn()
		}

		c.mu.Lock()
		physW, physH := c.win.LogicalToPhysical(c.width, c.height)
		var bounce float32
		if c.bounceAmp > 0.005 {
			dt := float32(now.Sub(c.bounceStartAt).Seconds())
			bounce = c.bounceAmp * float32(math.Exp(float64(-dt*7.5))*math.Sin(float64(dt*22.0)))
			if dt > 0.65 {
				c.bounceAmp = 0
				bounce = 0
			}
		}
		sc := float32(c.curScale)
		warp := c.warpAmount
		timeSec := float32(now.Sub(c.startedAt).Seconds())
		safe := c.safeInsets
		clipL, clipR := c.seamClipLeft, c.seamClipRight
		menu := win.ContextMenuState{
			Open:          c.menuOpen,
			AnchorX:       c.menuX,
			AnchorY:       c.menuY,
			AudioVolume:   cfg.AudioVolume,
			StrollEnabled: cfg.StrollEnabled,
			Pinned:        cfg.Pinned,
			Caps:          c.capabilities(),
		}
		inboxOpen := c.inboxOpen
		hoverID := c.hoverID
		c.mu.Unlock()

		if physW != lastW || physH != lastH || len(frameBuf) != physW*physH*4 {
			frameBuf = make([]byte, physW*physH*4)
			lastW, lastH = physW, physH
		}

		maScene := c.stage.StepMultiAgent(float64(timeSec))
		c.video.WithFrames(now, func(snap win.RenderSnapshot) {
			win.RenderCharacterLayer(frameBuf, physW, physH, snap, win.RenderParams{
				Scale:      sc,
				Bounce:     bounce,
				Warp:       warp,
				TimeSec:    timeSec,
				MultiAgent: maScene,
			})
		})
		if clipL > 0 || clipR > 0 {
			win.ClipHorizontalOverhang(frameBuf, physW, physH, clipL, clipR)
		}

		hits := win.RenderUIOverlay(frameBuf, win.UIOverlayInput{
			WinW:       physW,
			WinH:       physH,
			DPIScale:   c.win.DPIScale(),
			SafeInsets: safe,
			Behavior:   c.stage.Behavior(),
			State:      c.stage.DisplayState(),
			CurScale:   float64(sc),
			Bubble:     c.stage.Bubble(now),
			Menu:       menu,
			Unread:     c.stage.UnreadSessions(),
			InboxOpen:  inboxOpen,
			TimeSec:    timeSec,
			HoverID:    hoverID,
		})

		c.mu.Lock()
		c.hitRects = hits
		c.mu.Unlock()

		c.win.SubmitFrame(frameBuf, physW, physH)
	}
}

func (c *runtimeController) autonomyLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case now := <-ticker.C:
			// Working micro-thoughts during long Working tasks.
			c.mu.RLock()
			uiBusy := c.menuOpen || c.inboxOpen || c.ptrDown
			vis := c.visible
			c.mu.RUnlock()
			if !vis || uiBusy {
				continue
			}
			c.stage.MaybeTriggerWorkingThought(now)

			// Autonomous stroll/peek ONLY when idle & pack defines optional behaviors.
			cfg := c.stage.Config()
			if !cfg.StrollEnabled || c.stage.DisplayState() != schema.StateIdle {
				continue
			}
			c.mu.Lock()
			due := now.After(c.nextAutoAt)
			if due {
				c.nextAutoAt = now.Add(time.Duration(240+c.rng.Intn(240)) * time.Second)
			}
			c.mu.Unlock()
			if !due {
				continue
			}
			caps := c.capabilities()
			var choices []string
			if caps.HasStroll {
				choices = append(choices, "stroll")
			}
			if caps.HasPeekSide {
				choices = append(choices, "peek_side")
			}
			if caps.HasPeekTop {
				choices = append(choices, "peek_window_top")
			}
			if caps.HasPeekBottom {
				choices = append(choices, "peek_bottom")
			}
			if len(choices) > 0 {
				pick := choices[c.rng.Intn(len(choices))]
				go c.startBehavior(pick)
			}
		}
	}
}

// --- Mouse & UI interaction handlers ---

func (c *runtimeController) hitTestUI(x, y int) (win.UIHitRect, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for i := len(c.hitRects) - 1; i >= 0; i-- {
		if c.hitRects[i].Contains(x, y) {
			return c.hitRects[i], true
		}
	}
	return win.UIHitRect{}, false
}

func (c *runtimeController) onMouseDown(x, y int) {
	if hr, ok := c.hitTestUI(x, y); ok && hr.Kind == "menu_vol_slider" {
		c.mu.Lock()
		c.volDragging = true
		c.mu.Unlock()
		c.applyVolumeAtX(hr, x)
		return
	}
	if _, ok := c.hitTestUI(x, y); ok {
		return
	}
	cx, cy, _ := win.GetCursorPos()
	rc, _ := win.GetWindowRect(c.win.HWND())
	beh := c.stage.Behavior()
	c.mu.Lock()
	c.ptrDown = true
	c.ptrDragging = false
	c.ptrStartX, c.ptrStartY = x, y
	c.ptrStartCurX, c.ptrStartCurY = cx, cy
	c.winStartX, c.winStartY = rc.Left, rc.Top
	c.detached = false
	c.constrain = ""
	if beh == "peek_bottom" || beh == "peek_window_top" {
		c.constrain = "x"
	} else if beh == "peek_right" || beh == "peek_left" {
		c.constrain = "y"
	}
	c.mu.Unlock()
}

func (c *runtimeController) onMouseMove(x, y int) {
	c.mu.RLock()
	volDrag := c.volDragging
	ptrDown := c.ptrDown
	c.mu.RUnlock()

	if volDrag {
		c.mu.RLock()
		var slider win.UIHitRect
		found := false
		for _, r := range c.hitRects {
			if r.Kind == "menu_vol_slider" {
				slider = r
				found = true
				break
			}
		}
		c.mu.RUnlock()
		if found {
			c.applyVolumeAtX(slider, x)
		}
		return
	}

	if ptrDown {
		cx, cy, _ := win.GetCursorPos()
		c.mu.Lock()
		dx := int(cx - c.ptrStartCurX)
		dy := int(cy - c.ptrStartCurY)
		if !c.ptrDragging && (dx*dx+dy*dy) >= 25 {
			c.ptrDragging = true
			c.menuOpen = false
			c.inboxOpen = false
		}
		dragging := c.ptrDragging
		constrain := c.constrain
		wx, wy := c.winStartX, c.winStartY
		detached := c.detached
		c.mu.Unlock()

		if dragging {
			if constrain == "x" && !detached {
				if math.Abs(float64(dy)) > 48 {
					c.detachToStanding()
					detached = true
				} else {
					dy = 0
				}
			} else if constrain == "y" && !detached {
				if math.Abs(float64(dx)) > 48 {
					c.detachToStanding()
					detached = true
				} else {
					dx = 0
				}
			}
			win.MoveWindowPhysical(c.win.HWND(), wx+int32(dx), wy+int32(dy))
		}
		return
	}

	newHover := ""
	if hr, ok := c.hitTestUI(x, y); ok {
		newHover = hr.ID
	}
	c.mu.Lock()
	changed := c.hoverID != newHover
	c.hoverID = newHover
	c.mu.Unlock()
	if changed {
		c.markDirty()
	}
}

func (c *runtimeController) onMouseUp(x, y int) {
	c.mu.Lock()
	if c.volDragging {
		c.volDragging = false
		c.mu.Unlock()
		return
	}
	wasDragging := c.ptrDragging
	c.ptrDown = false
	c.ptrDragging = false
	c.mu.Unlock()

	if wasDragging {
		if rc, ok := win.GetWindowRect(c.win.HWND()); ok {
			beh := c.stage.Behavior()
			if stage.IsStandingFullBody(beh) {
				c.stage.RememberWorkstation(int(rc.Left), int(rc.Top))
			} else if beh == "peek_window_top" {
				c.mu.Lock()
				hwnd := c.perchHWND
				c.mu.Unlock()
				if hwnd != 0 {
					if fgRC, ok := win.GetVisibleWindowRect(hwnd); ok {
						wa := win.GetMonitorForWindow(hwnd).Work
						visLeft := max(int(wa.Left), int(fgRC.Left))
						visRight := min(int(wa.Right), int(fgRC.Right))
						if visRight > visLeft {
							centerX := float64(rc.Left+rc.Right) * 0.5
							rel := (centerX - float64(visLeft)) / float64(visRight-visLeft)
							rel = math.Max(0.08, math.Min(0.92, rel))
							c.mu.Lock()
							c.perchRelX = rel
							c.mu.Unlock()
						}
					}
				}
			}
		}
		return
	}

	if hr, ok := c.hitTestUI(x, y); ok {
		c.handleUIClick(hr)
		return
	}

	c.mu.Lock()
	closedUI := c.menuOpen || c.inboxOpen
	c.menuOpen = false
	c.inboxOpen = false
	c.mu.Unlock()
	if closedUI {
		c.markDirty()
		return
	}

	// L2D Poke hit-test via normalized UV coordinates against avatar.toml [[hitboxes]].
	physW, physH := c.win.LogicalToPhysical(c.width, c.height)
	canvasTop := int(math.Round(float64(physH) * 0.08))
	canvasH := max(1, physH-canvasTop)
	u := float64(x) / float64(max(1, physW))
	v := float64(y-canvasTop) / float64(canvasH)
	if u >= 0 && u <= 1 && v >= 0 && v <= 1 {
		if _, ok := c.stage.HandlePoke(u, v); ok {
			c.mu.Lock()
			c.bounceAmp = 0.85
			c.bounceStartAt = time.Now()
			c.mu.Unlock()
			c.markDirty()
		}
	}
}

func (c *runtimeController) onCaptureLost() {
	c.mu.Lock()
	c.ptrDown = false
	c.ptrDragging = false
	c.volDragging = false
	c.mu.Unlock()
}

func (c *runtimeController) onMouseLeave() {
	c.mu.Lock()
	changed := c.hoverID != ""
	c.hoverID = ""
	c.mu.Unlock()
	if changed {
		c.markDirty()
	}
}

func (c *runtimeController) onRightClick(x, y int) {
	c.mu.Lock()
	c.inboxOpen = false
	c.menuOpen = !c.menuOpen
	c.menuX = x
	c.menuY = y
	c.mu.Unlock()
	c.markDirty()
}

func (c *runtimeController) applyVolumeAtX(hr win.UIHitRect, x int) {
	if hr.W <= 0 {
		return
	}
	frac := float64(x-hr.X) / float64(hr.W)
	vol := max(0, min(100, int(math.Round(frac*100.0))))
	c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) {
		cfg.AudioVolume = vol
	})
	if vol > 0 {
		c.mu.Lock()
		c.lastNonZeroVol = vol
		c.mu.Unlock()
	} else {
		c.audio.Stop()
	}
}

func (c *runtimeController) handleUIClick(hr win.UIHitRect) {
	switch hr.Action {
	case "toggle_inbox":
		c.mu.Lock()
		c.inboxOpen = !c.inboxOpen
		c.menuOpen = false
		c.mu.Unlock()
		c.markDirty()
	case "inbox_clear_all":
		c.flow.MarkRead("")
		c.mu.Lock()
		c.inboxOpen = false
		c.mu.Unlock()
		c.markDirty()
	case "inbox_open":
		var target *schema.SessionSnapshot
		for _, s := range c.stage.UnreadSessions() {
			if s.Key == hr.Value {
				cp := s
				target = &cp
				break
			}
		}
		c.flow.MarkRead(hr.Value)
		c.mu.Lock()
		c.inboxOpen = false
		c.mu.Unlock()
		c.markDirty()
		if target != nil {
			go c.stage.JumpToSession(*target)
		}
	case "bubble_close":
		c.stage.HideBubble()
	case "copy_option":
		win.SetClipboardText(hr.Value)
		c.stage.HideBubble()
	case "menu_beh":
		c.mu.Lock()
		c.menuOpen = false
		c.mu.Unlock()
		if hr.Value == "home" {
			go c.returnHome(false)
		} else {
			go c.startBehavior(hr.Value)
		}
	case "menu_size":
		c.mu.Lock()
		c.menuOpen = false
		c.mu.Unlock()
		c.executeAction("size", hr.Value)
	default:
		c.mu.Lock()
		c.menuOpen = false
		c.mu.Unlock()
		c.executeAction(hr.Action, hr.Value)
	}
}

func (c *runtimeController) executeAction(action, value string) {
	switch action {
	case "toggle_vis":
		c.mu.Lock()
		c.visible = !c.visible
		vis := c.visible
		c.mu.Unlock()
		c.video.SetPaused(!vis)
		c.win.SetVisible(vis)
	case "hide":
		c.mu.Lock()
		c.visible = false
		c.mu.Unlock()
		c.video.SetPaused(true)
		c.win.SetVisible(false)
	case "home":
		go c.returnHome(false)
	case "corner":
		go c.returnHome(true)
	case "toggle_audio":
		c.mu.Lock()
		restoreVol := c.lastNonZeroVol
		if restoreVol <= 0 {
			restoreVol = 80
		}
		c.mu.Unlock()
		c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) {
			if cfg.AudioVolume > 0 {
				c.mu.Lock()
				c.lastNonZeroVol = cfg.AudioVolume
				c.mu.Unlock()
				cfg.AudioVolume = 0
			} else {
				cfg.AudioVolume = restoreVol
			}
		})
		if c.stage.Config().AudioVolume == 0 {
			c.audio.Stop()
		}
	case "toggle_stroll":
		c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) { cfg.StrollEnabled = !cfg.StrollEnabled })
	case "toggle_pin":
		var pinned bool
		c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) {
			cfg.Pinned = !cfg.Pinned
			pinned = cfg.Pinned
		})
		c.win.SetAlwaysOnTop(pinned)
	case "toggle_ghost":
		c.mu.Lock()
		c.ghost = !c.ghost
		g := c.ghost
		c.mu.Unlock()
		c.win.SetGhostMode(g)
	case "size":
		lw, lh := 240, 430
		switch value {
		case "s":
			lw, lh = 190, 340
		case "l":
			lw, lh = 300, 535
		}
		c.mu.Lock()
		c.width, c.height = lw, lh
		c.mu.Unlock()
		c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) {
			cfg.Width = lw
			cfg.Height = lh
		})
		c.markDirty()
	case "behavior":
		go c.startBehavior(value)
	case "activate_pack":
		if p, err := c.store.Activate(value); err == nil {
			c.stage.ApplyPack(p)
			c.markDirty()
		}
	case "cycle_pack":
		packs := c.store.List()
		if len(packs) > 1 {
			curID := ""
			if p := c.stage.Pack(); p != nil {
				curID = p.Config.Meta.ID
			}
			nextIdx := 0
			for i, p := range packs {
				if p.ID == curID {
					nextIdx = (i + 1) % len(packs)
					break
				}
			}
			if p, err := c.store.Activate(packs[nextIdx].ID); err == nil {
				c.stage.ApplyPack(p)
			}
		}
	case "preview_state":
		c.flow.Ingest(schema.Event{
			AdapterID: "runtime-preview",
			SessionID: "preview",
			State:     schema.NormalizeState(value),
			Title:     "状态预览",
		})
	case "quit":
		c.win.Quit()
	}
}

// --- Behaviors, warp teleport & window-top perching ---

func (c *runtimeController) cancelStroll() {
	c.mu.Lock()
	if c.strollCancel != nil {
		close(c.strollCancel)
		c.strollCancel = nil
	}
	c.mu.Unlock()
}

func (c *runtimeController) detachToStanding() {
	c.cancelStroll()
	c.mu.Lock()
	c.detached = true
	c.constrain = ""
	c.curScale = 1.0
	c.safeInsets = win.SafeInsets{}
	c.seamClipLeft = 0
	c.seamClipRight = 0
	c.perchHWND = 0
	c.mu.Unlock()
	c.stage.SetBehavior("roam_idle")
}

func (c *runtimeController) warpTeleport(midFn func()) {
	c.mu.Lock()
	c.warpActive = true
	c.mu.Unlock()
	for _, w := range []float32{0.25, 0.55, 0.85, 1.0} {
		c.mu.Lock()
		c.warpAmount = w
		c.mu.Unlock()
		c.markDirty()
		time.Sleep(42 * time.Millisecond)
	}
	if midFn != nil {
		midFn()
	}
	for _, w := range []float32{0.85, 0.55, 0.25, 0.0} {
		c.mu.Lock()
		c.warpAmount = w
		c.mu.Unlock()
		c.markDirty()
		time.Sleep(42 * time.Millisecond)
	}
	c.mu.Lock()
	c.warpAmount = 0
	c.warpActive = false
	c.mu.Unlock()
	c.markDirty()
}

func (c *runtimeController) returnHome(resetCorner bool) {
	c.cancelStroll()
	if resetCorner {
		c.stage.UpdateConfig(func(cfg *stage.RuntimeConfig) { cfg.HasHome = false })
	}
	physW, physH := c.win.LogicalToPhysical(c.width, c.height)
	hx, hy := c.homePositionForSize(physW, physH)
	c.warpTeleport(func() {
		c.mu.Lock()
		c.curScale = 1.0
		c.safeInsets = win.SafeInsets{}
		c.seamClipLeft = 0
		c.seamClipRight = 0
		c.perchHWND = 0
		c.mu.Unlock()
		win.MoveWindowPhysical(c.win.HWND(), int32(hx), int32(hy))
		c.stage.SetBehavior("home")
	})
}

func defaultAnchors() avatar.AnchorsConfig {
	return avatar.AnchorsConfig{
		WindowTopLedge: 0.399,
		WindowTopHead:  0.285,
		TaskbarOffset:  0.936,
		SideInset:      0.070,
	}
}

func (c *runtimeController) effectiveAnchors() avatar.AnchorsConfig {
	a := defaultAnchors()
	if p := c.stage.Pack(); p != nil {
		pa := p.Config.Anchors
		if pa.WindowTopLedge > 0.05 && pa.WindowTopLedge < 0.95 {
			a.WindowTopLedge = pa.WindowTopLedge
		}
		if pa.WindowTopHead > 0.05 && pa.WindowTopHead < 0.90 {
			a.WindowTopHead = pa.WindowTopHead
		}
		if pa.TaskbarOffset > 0.20 && pa.TaskbarOffset <= 1.0 {
			a.TaskbarOffset = pa.TaskbarOffset
		}
		if pa.SideInset > 0.001 && pa.SideInset < 0.40 {
			a.SideInset = pa.SideInset
		}
	}
	return a
}

func computeWindowTopPlacement(fgRC, wa win.Rect, physW, physH int, relX float64, anchors avatar.AnchorsConfig) (int, int, float64) {
	winLedgeFrac := anchors.WindowTopLedge
	if winLedgeFrac <= 0.05 || winLedgeFrac >= 0.95 {
		winLedgeFrac = 0.399
	}
	winHeadFrac := anchors.WindowTopHead
	if winHeadFrac <= 0.05 || winHeadFrac >= 0.90 {
		winHeadFrac = 0.285
	}
	if relX < 0.08 {
		relX = 0.08
	} else if relX > 0.92 {
		relX = 0.92
	}
	headroom := float64(fgRC.Top - wa.Top)
	fullHeadH := winHeadFrac * float64(physH)
	scale := 1.0
	if fullHeadH > 1 {
		scale = headroom / fullHeadH
	}
	if scale < 0.42 {
		scale = 0.42
	} else if scale > 1.0 {
		scale = 1.0
	}
	visLeft := max(int(wa.Left), int(fgRC.Left))
	visRight := min(int(wa.Right), int(fgRC.Right))
	if visRight < visLeft {
		visLeft, visRight = int(fgRC.Left), int(fgRC.Right)
	}
	effHalfW := int(math.Round(float64(physW) * scale * 0.46))
	centerX := visLeft + int(math.Round(float64(visRight-visLeft)*relX))
	if visRight-visLeft > effHalfW*2 {
		centerX = max(visLeft+effHalfW, min(visRight-effHalfW, centerX))
	}
	targetX := centerX - physW/2
	targetY := int(fgRC.Top) - int(math.Round(float64(physH)*winLedgeFrac))
	minTop := int(wa.Top) - int(math.Round(float64(physH)*(winLedgeFrac-winHeadFrac*scale)))
	if targetY < minTop {
		targetY = minTop
	}
	return targetX, targetY, scale
}

func (c *runtimeController) startBehavior(beh string) {
	if c.stage.DisplayState() != schema.StateIdle {
		return
	}
	c.cancelStroll()
	caps := c.capabilities()
	curMon := win.GetMonitorForWindow(c.win.HWND())
	allMons := win.GetAllMonitors()
	wa := curMon.Work
	physW, physH := c.win.LogicalToPhysical(c.width, c.height)

	if beh == "peek_side" {
		// Always stay on Iris's active monitor and toggle cleanly between its left & right edges.
		curBeh := c.stage.Behavior()
		switch curBeh {
		case "peek_right":
			beh = "peek_left"
		case "peek_left":
			beh = "peek_right"
		default:
			curCenter := int(wa.Right)
			if rc, ok := win.GetWindowRect(c.win.HWND()); ok {
				curCenter = int(rc.Left+rc.Right) / 2
			}
			if curCenter < int(wa.Left+wa.Right)/2 {
				beh = "peek_left"
			} else {
				beh = "peek_right"
			}
		}
	}

	switch beh {
	case "stroll":
		if !caps.HasStroll {
			return
		}
		ch := make(chan struct{})
		c.mu.Lock()
		c.strollCancel = ch
		c.curScale = 1.0
		c.safeInsets = win.SafeInsets{}
		c.seamClipLeft = 0
		c.seamClipRight = 0
		c.mu.Unlock()
		rc, ok := win.GetWindowRect(c.win.HWND())
		if !ok {
			return
		}
		// Keep walk Y cleanly inside the current monitor's work area.
		walkY := max(int32(wa.Top), min(int32(wa.Bottom)-int32(physH), rc.Top))
		if walkY != rc.Top {
			win.MoveWindowPhysical(c.win.HWND(), rc.Left, walkY)
		}
		minX := int(wa.Left) + int(float64(wa.Right-wa.Left)*0.10)
		maxX := int(wa.Right) - physW - 24
		if maxX <= minX {
			return
		}
		startX := float64(rc.Left)
		targetX := minX
		for tries := 0; tries < 8; tries++ {
			cand := minX + c.rng.Intn(maxX-minX)
			targetX = cand
			d := math.Abs(float64(cand) - startX)
			if d >= float64(physW)*0.9 && d <= float64(physW)*2.2 {
				break
			}
		}
		dx := float64(targetX) - startX
		if math.Abs(dx) < 24 {
			return
		}
		movingRight := dx > 0
		c.stage.SetBehaviorWithFlip("stroll", movingRight)
		// Align stroll duration cleanly to an integer number of walk loop cycles so stroll -> stroll_stop
		// ALWAYS hands off at pose 0 (no mid-stride crossfade ghosting).
		cycleSec := 3.56 / 1.45
		if p := c.stage.Pack(); p != nil && p.Config.Behaviors.Stroll != nil && p.Config.Behaviors.Stroll.Walk != nil {
			w := p.Config.Behaviors.Stroll.Walk
			if w.LoopEndMS > w.LoopStartMS {
				cycleSec = float64(w.LoopEndMS-w.LoopStartMS) / 1000.0 / w.EffectiveSpeed()
			}
		}
		speedPxPerSec := math.Max(40.0, float64(physW)*0.255)
		rawDur := math.Abs(dx) / speedPxPerSec
		cycles := math.Max(1.0, math.Round(rawDur/cycleSec))
		duration := time.Duration(cycles * cycleSec * float64(time.Second))
		startedAt := time.Now()
		lastX := rc.Left
		stepTick := time.NewTicker(16 * time.Millisecond)
		defer stepTick.Stop()
		for {
			select {
			case <-c.stopCh:
				return
			case <-ch:
				return
			case now := <-stepTick.C:
				t := float64(now.Sub(startedAt)) / float64(duration)
				if t >= 1.0 {
					if lastX != int32(targetX) {
						win.MoveWindowPhysical(c.win.HWND(), int32(targetX), walkY)
					}
					c.stage.SetBehaviorWithFlip("stroll_stop", movingRight)
					return
				}
				// Smooth 12% ease-in / 12% ease-out horizontal walk curve.
				var u float64
				if t < 0.12 {
					k := t / 0.12
					u = 0.06 * k * k
				} else if t > 0.88 {
					k := (1.0 - t) / 0.12
					u = 1.0 - 0.06*k*k
				} else {
					u = 0.06 + (t-0.12)*(0.88/0.76)
				}
				nx := int32(math.Round(startX + dx*u))
				if nx != lastX {
					win.MoveWindowPhysical(c.win.HWND(), nx, walkY)
					lastX = nx
				}
			}
		}

	case "peek_right", "peek_left":
		if !caps.HasPeekSide {
			return
		}
		// Stay strictly on Iris's current monitor; if that side borders another display (an internal seam),
		// clip the overhanging pixel columns cleanly so zero pixels bleed across onto the adjacent screen.
		mwa := curMon.Work
		minY := int(mwa.Top) + 20
		maxY := max(minY, int(mwa.Bottom)-physH)
		y := minY
		if maxY > minY {
			y = minY + c.rng.Intn(maxY-minY)
		}
		var x int
		var insets win.SafeInsets
		var clipL, clipR int
		anchors := c.effectiveAnchors()
		sideInset := anchors.SideInset
		if beh == "peek_right" {
			x = int(mwa.Right) - int(math.Round(float64(physW)*(1.0-sideInset)))
			insets = win.SafeInsets{Right: sideInset}
			if win.HasAdjacentMonitor(curMon, allMons, "right") {
				if over := (x + physW) - int(curMon.Bounds.Right); over > 0 {
					clipR = over
				}
			}
		} else {
			x = int(mwa.Left) - int(math.Round(float64(physW)*sideInset))
			insets = win.SafeInsets{Left: sideInset}
			if win.HasAdjacentMonitor(curMon, allMons, "left") {
				if over := int(curMon.Bounds.Left) - x; over > 0 {
					clipL = over
				}
			}
		}
		c.warpTeleport(func() {
			c.mu.Lock()
			c.curScale = 1.0
			c.safeInsets = insets
			c.seamClipLeft = clipL
			c.seamClipRight = clipR
			c.mu.Unlock()
			win.MoveWindowPhysical(c.win.HWND(), int32(x), int32(y))
			c.stage.SetBehavior(beh)
		})

	case "peek_bottom":
		if !caps.HasPeekBottom {
			return
		}
		minX := int(wa.Left) + 40
		maxX := max(minX, int(wa.Right)-physW-40)
		x := minX
		if maxX > minX {
			x = minX + c.rng.Intn(maxX-minX)
		}
		anchors := c.effectiveAnchors()
		y := int(wa.Bottom) - int(math.Round(float64(physH)*anchors.TaskbarOffset))
		c.warpTeleport(func() {
			c.mu.Lock()
			c.curScale = 1.0
			c.safeInsets = win.SafeInsets{Bottom: math.Max(0, 1.0-anchors.TaskbarOffset)}
			c.seamClipLeft = 0
			c.seamClipRight = 0
			c.mu.Unlock()
			win.MoveWindowPhysical(c.win.HWND(), int32(x), int32(y))
			c.stage.SetBehavior("peek_bottom")
		})

	case "peek_window_top":
		if !caps.HasPeekTop {
			return
		}
		hwnd, rc, ok := win.GetPerchableTopWindow(c.win.HWND(), physW, physH)
		if !ok {
			return
		}
		targetWA := win.GetMonitorForWindow(hwnd).Work
		relX := 0.62
		x, y, sc := computeWindowTopPlacement(rc, targetWA, physW, physH, relX, c.effectiveAnchors())
		ch := make(chan struct{})
		c.warpTeleport(func() {
			c.mu.Lock()
			c.strollCancel = ch
			c.perchHWND = hwnd
			c.perchRelX = relX
			c.curScale = sc
			c.safeInsets = win.SafeInsets{}
			c.seamClipLeft = 0
			c.seamClipRight = 0
			c.mu.Unlock()
			win.MoveWindowPhysical(c.win.HWND(), int32(x), int32(y))
			c.stage.SetBehavior("peek_window_top")
		})
		go c.trackPerchWindow(hwnd, ch)
	}
}

func (c *runtimeController) trackPerchWindow(target uintptr, ch chan struct{}) {
	t := time.NewTicker(25 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ch:
			return
		case <-t.C:
			if !win.IsWindowAliveAndVisible(target) {
				go c.returnHome(false)
				return
			}
			rc, ok := win.GetVisibleWindowRect(target)
			if !ok {
				continue
			}
			c.mu.RLock()
			dragging := c.ptrDragging
			relX := c.perchRelX
			c.mu.RUnlock()
			if dragging {
				continue
			}
			physW, physH := c.win.LogicalToPhysical(c.width, c.height)
			targetWA := win.GetMonitorForWindow(target).Work
			x, y, sc := computeWindowTopPlacement(rc, targetWA, physW, physH, relX, c.effectiveAnchors())
			c.mu.Lock()
			c.curScale = sc
			c.mu.Unlock()
			win.MoveWindowPhysical(c.win.HWND(), int32(x), int32(y))
		}
	}
}

func randomTokenHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func defaultAAFDir() string {
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		return filepath.Join(base, "AAF")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".aaf")
}

func main() {
	baseDir := defaultAAFDir()
	packFlag := flag.String("pack", "", "Path to a .aafpack archive or unpacked pack directory to load")
	packsDir := flag.String("packs_dir", filepath.Join(baseDir, "packs"), "Directory containing installed .aafpack files")
	cacheDir := flag.String("cache_dir", filepath.Join(baseDir, "cache"), "Directory for extracted .aafpack cache")
	cfgPath := flag.String("config", filepath.Join(baseDir, "config.toml"), "Path to runtime config.toml")
	discPath := flag.String("discovery", filepath.Join(baseDir, "runtime.json"), "Path to write runtime.json discovery file")
	addr := flag.String("addr", "127.0.0.1:47921", "Loopback HTTP listen address (falls back to :0 if occupied)")
	debugNoAuth := flag.Bool("debug_no_auth", false, "Allow unauthenticated local HTTP requests for debugging")
	mutexName := flag.String("mutex", `Local\AAFRuntimeSingleInstance`, "Single-instance named mutex (empty to allow multiple)")
	flag.Parse()

	if *mutexName != "" {
		release, ok := win.AcquireSingleInstance(*mutexName)
		if !ok {
			win.NotifyExistingWindow()
			return
		}
		defer release()
	}

	dpiScale := win.EnablePerMonitorDPIv2()
	stopTimer := win.EnableHighResTimer()
	defer stopTimer()

	cfg := stage.LoadRuntimeConfig(*cfgPath)
	store := avatar.NewStore(*cacheDir)

	// Install any .aafpack archives placed in packs_dir.
	if entries, err := os.ReadDir(*packsDir); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() && strings.HasSuffix(strings.ToLower(ent.Name()), ".aafpack") {
				_, _ = store.InstallArchive(filepath.Join(*packsDir, ent.Name()))
			}
		}
	}

	if *packFlag != "" {
		info, err := os.Stat(*packFlag)
		if err != nil {
			log.Fatalf("stat pack %q: %v", *packFlag, err)
		}
		var loaded *avatar.Pack
		if info.IsDir() {
			loaded, err = store.RegisterDir(*packFlag)
		} else {
			loaded, err = store.InstallArchive(*packFlag)
		}
		if err != nil {
			log.Fatalf("load pack %q: %v", *packFlag, err)
		}
		_, _ = store.Activate(loaded.Config.Meta.ID)
	} else {
		if cfg.ActivePackID != "" {
			_, _ = store.Activate(cfg.ActivePackID)
		}
		if store.Active() == nil {
			if _, err := os.Stat(filepath.Join("examples", "minimal-avatar", "avatar.toml")); err == nil {
				if p, err := store.RegisterDir(filepath.Join("examples", "minimal-avatar")); err == nil {
					_, _ = store.Activate(p.Config.Meta.ID)
				}
			}
		}
	}

	flow := eventflow.New(eventflow.Options{})
	defer flow.Close()

	ctrl := newRuntimeController(store, flow, cfg, *cfgPath)

	token := randomTokenHex(16)
	router := api.NewServer(api.ServerConfig{
		Version:     aafVersion,
		Token:       token,
		DebugNoAuth: *debugNoAuth,
		Flow:        flow,
		Packs:       store,
		OnPackSwap: func(p *avatar.Pack) {
			ctrl.stage.ApplyPack(p)
			ctrl.markDirty()
		},
		OnPackInstall: func(archivePath string) error {
			if err := os.MkdirAll(*packsDir, 0o755); err != nil {
				return err
			}
			dst := filepath.Join(*packsDir, filepath.Base(archivePath))
			absSrc, _ := filepath.Abs(archivePath)
			absDst, _ := filepath.Abs(dst)
			if strings.EqualFold(absSrc, absDst) {
				return nil
			}
			raw, err := os.ReadFile(archivePath)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, raw, 0o644)
		},
	})

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen embedded AAF API server: %v", err)
		}
	}
	httpSrv := &http.Server{Handler: router.Handler()}
	go func() { _ = httpSrv.Serve(ln) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		_ = os.Remove(*discPath)
	}()

	listenAddr := ln.Addr().String()
	var activeRef *schema.ActivePackRef
	if p := store.Active(); p != nil {
		activeRef = &schema.ActivePackRef{ID: p.Config.Meta.ID, Name: p.Config.Meta.Name, Version: p.Config.Meta.Version}
	}
	disc := schema.RuntimeDiscovery{
		ProtocolVersion: schema.ProtocolVersion,
		Addr:            listenAddr,
		Token:           token,
		PID:             os.Getpid(),
		ActivePack:      activeRef,
	}
	if err := schema.WriteDiscovery(*discPath, disc); err != nil {
		log.Printf("warning: write discovery %s: %v", *discPath, err)
	}

	nw := win.NewNativeWindow(dpiScale, win.WindowCallbacks{
		InitialRect: func(s float64) (int, int, int, int) {
			pw := max(120, int(math.Round(float64(ctrl.width)*s)))
			ph := max(200, int(math.Round(float64(ctrl.height)*s)))
			hx, hy := ctrl.homePositionForSize(pw, ph)
			return hx, hy, pw, ph
		},
		InitialPinned: func() bool { return ctrl.stage.Config().Pinned },
		WindowTitle: func() string {
			if p := ctrl.stage.Pack(); p != nil && p.Config.Meta.Name != "" {
				return p.Config.Meta.Name + " · AAF"
			}
			return "Agent Avatar Framework"
		},
		TrayIconPNG: func() []byte {
			if p := ctrl.stage.Pack(); p != nil {
				if b, err := os.ReadFile(filepath.Join(p.RootDir, "preview.png")); err == nil {
					return b
				}
			}
			return nil
		},
		GetTrayState: func() win.TrayState {
			cCfg := ctrl.stage.Config()
			packs := store.List()
			ids, names := make([]string, 0, len(packs)), make([]string, 0, len(packs))
			for _, p := range packs {
				ids = append(ids, p.ID)
				names = append(names, p.Name)
			}
			activeID, tip := "", "Agent Avatar Framework"
			if p := ctrl.stage.Pack(); p != nil {
				activeID = p.Config.Meta.ID
				tip = p.Config.Meta.Name + " (AAF)"
			}
			ctrl.mu.RLock()
			ghost := ctrl.ghost
			ctrl.mu.RUnlock()
			return win.TrayState{
				Tooltip:      tip,
				AudioOn:      cCfg.AudioVolume > 0,
				StrollOn:     cCfg.StrollEnabled,
				GhostOn:      ghost,
				Pinned:       cCfg.Pinned,
				Caps:         ctrl.capabilities(),
				PackIDs:      ids,
				PackNames:    names,
				ActivePackID: activeID,
			}
		},
		OnMouseDown:   ctrl.onMouseDown,
		OnMouseMove:   ctrl.onMouseMove,
		OnMouseUp:     ctrl.onMouseUp,
		OnCaptureLost: ctrl.onCaptureLost,
		OnMouseLeave:  ctrl.onMouseLeave,
		OnRightClick:  ctrl.onRightClick,
		OnHoverCursor: func() bool {
			ctrl.mu.RLock()
			defer ctrl.mu.RUnlock()
			return ctrl.hoverID != ""
		},
		OnTrayLeftClick: func() { ctrl.executeAction("toggle_vis", "") },
		OnTrayAction:    ctrl.executeAction,
		OnShowRequest: func() {
			ctrl.mu.Lock()
			ctrl.visible = true
			ctrl.mu.Unlock()
			ctrl.video.SetPaused(false)
			ctrl.win.SetVisible(true)
			ctrl.markDirty()
		},
	})
	ctrl.win = nw

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		nw.Quit()
	}()

	log.Printf("aaf-runtime %s listening on http://%s (packs=%d)", aafVersion, listenAddr, len(store.List()))
	if err := nw.Run(func() {
		ctrl.stage.ApplyAnimGraph()
		ctrl.startLoops()
	}); err != nil {
		fmt.Fprintf(os.Stderr, "aaf-runtime window error: %v\n", err)
		os.Exit(1)
	}
	ctrl.stop()
}
