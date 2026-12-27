package stage

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/multiagent"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// Stage coordinates the active .aafpack, AnimGraph transitions, TOML hitboxes, dialogues/audio,
// multi-agent fairy-glow physics, and memorized workstation home preservation — 100% OS-agnostic.
type Stage struct {
	mu          sync.RWMutex
	pack        *avatar.Pack
	cfg         RuntimeConfig
	cfgPath     string
	media       MediaPlayer
	audio       AudioPlayer
	nav         HostNavigator
	multiEngine *multiagent.Engine

	serverState    schema.State
	serverFallback schema.State
	displayState   schema.State
	currentPose    schema.State
	behavior       string // home | roam_idle | stroll | stroll_stop | peek_right | peek_left | peek_bottom | peek_window_top
	behaviorFlipX  bool
	lastSeq        uint64
	unread         []schema.SessionSnapshot
	activeSessions []schema.SessionSnapshot

	bubble            BubbleState
	rng               *rand.Rand
	lastPoolIdx       map[string]int
	pokeTimestamps    []time.Time
	inTouchReaction   bool
	onPostTouchAct    func(action string, delay time.Duration)
	onReturnHome      func()
	onVisualDirty     func()
	workingStartedAt  time.Time
	nextThoughtAt     time.Time
	nextPeekChatterAt time.Time
}

// StageOptions wires platform ports and initial pack/config into a new Stage.
type StageOptions struct {
	Pack           *avatar.Pack
	Config         RuntimeConfig
	ConfigPath     string
	Media          MediaPlayer
	Audio          AudioPlayer
	Navigator      HostNavigator
	OnPostTouchAct func(action string, delay time.Duration)
	OnReturnHome   func()
	OnVisualDirty  func()
}

// New creates a data-driven Stage initialized with opts.Pack.
func New(opts StageOptions) *Stage {
	s := &Stage{
		cfg:            opts.Config,
		cfgPath:        opts.ConfigPath,
		media:          opts.Media,
		audio:          opts.Audio,
		nav:            opts.Navigator,
		serverState:    schema.StateIdle,
		displayState:   schema.StateIdle,
		currentPose:    schema.StateIdle,
		behavior:       "home",
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
		lastPoolIdx:    make(map[string]int),
		onPostTouchAct: opts.OnPostTouchAct,
		onReturnHome:   opts.OnReturnHome,
		onVisualDirty:  opts.OnVisualDirty,
	}
	s.ApplyPack(opts.Pack)
	return s
}

// ApplyPack hot-swaps the active .aafpack at runtime without restarting aaf-runtime.
func (s *Stage) ApplyPack(p *avatar.Pack) {
	s.mu.Lock()
	s.pack = p
	s.inTouchReaction = false
	s.multiEngine = multiagent.NewEngine(buildMultiAgentConfig(p))
	var savePath string
	var cfgCopy RuntimeConfig
	if p != nil && s.cfg.ActivePackID != p.Config.Meta.ID {
		s.cfg.ActivePackID = p.Config.Meta.ID
		savePath = s.cfgPath
		cfgCopy = s.cfg
	}
	s.mu.Unlock()
	if savePath != "" {
		_ = SaveRuntimeConfig(savePath, cfgCopy)
	}
	s.ApplyAnimGraph()
	s.notifyDirty()
}

// Pack returns the active avatar pack.
func (s *Stage) Pack() *avatar.Pack {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pack
}

// Config returns a copy of current RuntimeConfig.
func (s *Stage) Config() RuntimeConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// UpdateConfig mutates and persists config.toml safely.
func (s *Stage) UpdateConfig(fn func(*RuntimeConfig)) {
	s.mu.Lock()
	fn(&s.cfg)
	cfgCopy := s.cfg
	path := s.cfgPath
	s.mu.Unlock()
	_ = SaveRuntimeConfig(path, cfgCopy)
	s.notifyDirty()
}

// Behavior returns the active behavior name ("home", "roam_idle", "stroll", "peek_*").
func (s *Stage) Behavior() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.behavior
}

// SetBehavior transitions behavior without overwriting memorized workstation coordinates.
func (s *Stage) SetBehavior(beh string) {
	s.SetBehaviorWithFlip(beh, false)
}

// SetBehaviorWithFlip transitions behavior with explicit horizontal facing (e.g. stroll right vs left).
func (s *Stage) SetBehaviorWithFlip(beh string, flipX bool) {
	s.mu.Lock()
	s.behavior = beh
	s.behaviorFlipX = flipX
	s.inTouchReaction = false
	if strings.HasPrefix(beh, "peek_") {
		s.nextPeekChatterAt = time.Now().Add(time.Duration(3+s.rng.Intn(4)) * time.Second)
	} else {
		s.nextPeekChatterAt = time.Time{}
	}
	if beh == "home" && s.serverState != "" && s.serverState != schema.StateDone {
		s.displayState = s.serverState
	}
	s.mu.Unlock()
	s.ApplyAnimGraph()
	s.notifyDirty()
}

// IsStandingFullBody reports whether the avatar is standing upright (home or roam_idle).
func IsStandingFullBody(beh string) bool {
	return beh == "home" || beh == "roam_idle"
}

// RememberWorkstation persists (x, y) ONLY when the user explicitly drags the avatar.
func (s *Stage) RememberWorkstation(x, y int) {
	s.UpdateConfig(func(c *RuntimeConfig) {
		c.HasHome = true
		c.HomeX = x
		c.HomeY = y
	})
	s.mu.Lock()
	s.behavior = "home"
	s.mu.Unlock()
}

// DisplayState returns the current active display state.
func (s *Stage) DisplayState() schema.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.displayState
}

// Bubble returns the active BubbleState (automatically clearing expired bubbles).
func (s *Stage) Bubble(now time.Time) BubbleState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bubble.Visible && s.bubble.ExpiresAt > 0 && now.UnixMilli() >= s.bubble.ExpiresAt {
		s.bubble = BubbleState{}
	}
	return s.bubble
}

// HideBubble clears any visible speech bubble immediately.
func (s *Stage) HideBubble() {
	s.mu.Lock()
	s.bubble = BubbleState{}
	s.mu.Unlock()
	s.notifyDirty()
}

// UnreadSessions returns a copy of current unread top-level sessions.
func (s *Stage) UnreadSessions() []schema.SessionSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]schema.SessionSnapshot(nil), s.unread...)
}

// StepMultiAgent evaluates the per-frame fairy-glow scene for all active/unread sessions.
func (s *Stage) StepMultiAgent(timeSec float64) multiagent.SceneFrame {
	s.mu.Lock()
	eng := s.multiEngine
	sessions := append([]schema.SessionSnapshot(nil), s.activeSessions...)
	s.mu.Unlock()
	if eng == nil {
		return multiagent.SceneFrame{}
	}
	return eng.Step(sessions, timeSec)
}

// ApplyFlowEvent consumes a FlowEvent from core/eventflow, updates state, plays data-driven
// dialogue/audio, returns home from roam_idle/peek if work arrives, and refreshes AnimGraph.
func (s *Stage) ApplyFlowEvent(ev schema.FlowEvent) {
	now := time.Now()
	s.mu.Lock()
	if ev.Seq > 0 && ev.Seq <= s.lastSeq {
		s.mu.Unlock()
		return
	}
	if ev.Seq > 0 {
		s.lastSeq = ev.Seq
	}
	prevSt := s.displayState
	st := schema.NormalizeState(string(ev.State))
	if st == "" {
		st = schema.StateIdle
	}
	s.serverState = st
	s.serverFallback = ev.FallbackState
	s.displayState = st
	s.unread = append([]schema.SessionSnapshot(nil), ev.Unread...)
	s.activeSessions = append([]schema.SessionSnapshot(nil), ev.ActiveSessions...)
	if st == schema.StateWorking {
		if s.workingStartedAt.IsZero() {
			s.workingStartedAt = now
			s.nextThoughtAt = now.Add(time.Duration(14+s.rng.Intn(11)) * time.Second)
		}
	} else {
		s.workingStartedAt = time.Time{}
		s.nextThoughtAt = time.Time{}
	}
	beh := s.behavior
	onRet := s.onReturnHome
	s.mu.Unlock()

	// Quiet unread-list sync (read or subagent wisp update): avoid replaying audio/bubbles unless state changed.
	if ev.Reason == "session_read" || ev.Reason == "subagent_update" {
		if st != prevSt {
			if st == schema.StateIdle || st == schema.StateWorking {
				s.HideBubble()
			}
			s.ApplyAnimGraph()
		}
		s.notifyDirty()
		return
	}

	if st != schema.StateIdle && beh != "home" {
		if onRet != nil {
			onRet()
		} else {
			s.SetBehavior("home")
		}
	}

	// Repeated tool/idle updates must not dismiss a touch or thought bubble.
	// Real state changes and actionable notifications still take precedence.
	if st != prevSt || (st != schema.StateIdle && st != schema.StateWorking) {
		s.triggerStateFeedback(ev)
	}
	if beh == "home" || st == schema.StateIdle || onRet == nil {
		s.ApplyAnimGraph()
	}
	s.notifyDirty()
}

// ApplyAnimGraph drives MediaPlayer strictly from avatar.toml's resolved StateSlot (zero hardcoding).
func (s *Stage) ApplyAnimGraph() {
	s.mu.RLock()
	p := s.pack
	media := s.media
	wantSt := s.displayState
	fallbackSt := s.serverFallback
	pose := s.currentPose
	beh := s.behavior
	flipX := s.behaviorFlipX
	s.mu.RUnlock()
	if p == nil || media == nil {
		return
	}

	chroma := strings.EqualFold(p.Config.Renderer.Type, "chroma_video")
	media.SetMixDuration(240 * time.Millisecond)

	// Handle optional idle behaviors (stroll / peek) only when idle and configured in avatar.toml.
	if wantSt == schema.StateIdle && beh != "home" && beh != "roam_idle" {
		if s.applyBehaviorClip(p, media, beh, flipX, chroma) {
			return
		}
	}

	resolvedSt, slot := p.ResolveState(wantSt, fallbackSt)
	playPrimary := func() bool {
		if slot.Loop != nil && !slot.Loop.IsEmpty() {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(slot.Loop.Src))
			return s.playClipRef("state:"+string(resolvedSt)+":loop", abs, true, slot.Loop, false, chroma, nil)
		}
		if slot.Once != nil && !slot.Once.IsEmpty() {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(slot.Once.Src))
			return media.PlayClip("state:"+string(resolvedSt)+":once", abs, false, slot.Once.EffectiveSpeed(), false, chroma, func() {
				settle := schema.NormalizeState(slot.SettleTo)
				if settle == "" {
					settle = schema.StateIdle
				}
				s.mu.Lock()
				s.currentPose = settle
				if s.serverState == resolvedSt {
					s.serverState = settle
				}
				s.displayState = s.serverState
				s.mu.Unlock()
				s.ApplyAnimGraph()
			})
		}
		if len(slot.Variants) > 0 {
			c := slot.Variants[0]
			abs := filepath.Join(p.RootDir, filepath.FromSlash(c.Src))
			return media.PlayClip("state:"+string(resolvedSt)+":v0", abs, true, c.EffectiveSpeed(), false, chroma, nil)
		}
		if strings.TrimSpace(slot.FallbackImage) != "" {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(slot.FallbackImage))
			return media.ShowImage("state:"+string(resolvedSt)+":img", abs, chroma)
		}
		return false
	}

	// Optional enter_from_idle transition (completely skipped if pack didn't author one!).
	if pose == schema.StateIdle && resolvedSt != schema.StateIdle && slot.EnterFromIdle != nil && !slot.EnterFromIdle.IsEmpty() {
		enterKey := "state:" + string(resolvedSt) + ":enter"
		if media.IsClipPlaying(enterKey) {
			return
		}
		abs := filepath.Join(p.RootDir, filepath.FromSlash(slot.EnterFromIdle.Src))
		if media.PlayClip(enterKey, abs, false, slot.EnterFromIdle.EffectiveSpeed(), false, chroma, func() {
			s.mu.Lock()
			s.currentPose = resolvedSt
			stillMatch := s.displayState == wantSt
			s.mu.Unlock()
			if stillMatch {
				playPrimary()
			} else {
				s.ApplyAnimGraph()
			}
		}) {
			s.mu.Lock()
			s.currentPose = resolvedSt
			s.mu.Unlock()
			return
		}
	}

	s.mu.Lock()
	s.currentPose = resolvedSt
	s.mu.Unlock()
	playPrimary()
}

func (s *Stage) playClipRef(key, abs string, loop bool, ref *avatar.ClipRef, flipX, chroma bool, onEnd func()) bool {
	if !s.media.PlayClip(key, abs, loop, ref.EffectiveSpeed(), flipX, chroma, onEnd) {
		return false
	}
	if ref != nil && (ref.LoopStartMS > 0 || ref.LoopEndMS > 0) {
		if lwp, ok := s.media.(LoopWindowMediaPlayer); ok {
			lwp.SetClipLoopWindow(key, ref.LoopStartMS, ref.LoopEndMS)
		}
	}
	return true
}

func (s *Stage) applyBehaviorClip(p *avatar.Pack, media MediaPlayer, beh string, flipX bool, chroma bool) bool {
	switch beh {
	case "stroll":
		if st := p.Config.Behaviors.Stroll; st != nil && (st.Enabled == nil || *st.Enabled) && st.Walk != nil && !st.Walk.IsEmpty() {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(st.Walk.Src))
			key := "beh:stroll:L"
			if flipX {
				key = "beh:stroll:R"
			}
			return s.playClipRef(key, abs, true, st.Walk, flipX, chroma, nil)
		}
	case "stroll_stop":
		if st := p.Config.Behaviors.Stroll; st != nil && (st.Enabled == nil || *st.Enabled) && st.Stop != nil && !st.Stop.IsEmpty() {
			media.SetMixDuration(70 * time.Millisecond)
			abs := filepath.Join(p.RootDir, filepath.FromSlash(st.Stop.Src))
			key := "beh:stroll_stop:L"
			if flipX {
				key = "beh:stroll_stop:R"
			}
			return s.playClipRef(key, abs, false, st.Stop, flipX, chroma, func() {
				s.SetBehavior("roam_idle")
			})
		}
	case "peek_right", "peek_left":
		if pk := p.Config.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) && len(pk.SideMoods) > 0 {
			m := pk.SideMoods[s.rng.Intn(len(pk.SideMoods))]
			abs := filepath.Join(p.RootDir, filepath.FromSlash(m.Src))
			return s.playClipRef("beh:"+beh, abs, true, &m, beh == "peek_left", chroma, nil)
		}
	case "peek_window_top":
		if pk := p.Config.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) && pk.WindowTop != nil && !pk.WindowTop.IsEmpty() {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(pk.WindowTop.Src))
			return s.playClipRef("beh:peek_window_top", abs, true, pk.WindowTop, false, chroma, nil)
		}
	case "peek_bottom":
		if pk := p.Config.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) && pk.Bottom != nil && !pk.Bottom.IsEmpty() {
			abs := filepath.Join(p.RootDir, filepath.FromSlash(pk.Bottom.Src))
			return s.playClipRef("beh:peek_bottom", abs, true, pk.Bottom, false, chroma, nil)
		}
	}
	return false
}

// HitTestUV evaluates normalized (u, v) in [0..1] against the active pack's [[hitboxes]] in order.
// Returns (nil, false) cleanly when a pack declares 0 hitboxes.
func (s *Stage) HitTestUV(u, v float64) (*avatar.HitboxConfig, bool) {
	s.mu.RLock()
	p := s.pack
	s.mu.RUnlock()
	if p == nil || len(p.Config.Hitboxes) == 0 {
		return nil, false
	}
	for i := range p.Config.Hitboxes {
		hb := &p.Config.Hitboxes[i]
		if hitMatches(hb, u, v) {
			cp := *hb
			return &cp, true
		}
	}
	return nil, false
}

func hitMatches(hb *avatar.HitboxConfig, u, v float64) bool {
	switch strings.ToLower(strings.TrimSpace(hb.Shape)) {
	case "", "rect":
		if len(hb.UV) != 4 {
			return false
		}
		return u >= hb.UV[0] && u <= hb.UV[2] && v >= hb.UV[1] && v <= hb.UV[3]
	case "polygon":
		if len(hb.Points) < 3 {
			return false
		}
		inside := false
		j := len(hb.Points) - 1
		for i := 0; i < len(hb.Points); i++ {
			if len(hb.Points[i]) < 2 || len(hb.Points[j]) < 2 {
				j = i
				continue
			}
			xi, yi := hb.Points[i][0], hb.Points[i][1]
			xj, yj := hb.Points[j][0], hb.Points[j][1]
			if ((yi > v) != (yj > v)) && (u < (xj-xi)*(v-yi)/(yj-yi)+xi) {
				inside = !inside
			}
			j = i
		}
		return inside
	}
	return false
}

// HandlePoke evaluates a user click at normalized UV coordinates, plays the matching hitbox
// reaction clip, shows a non-repeating dialogue bubble, and checks optional overpoke thresholds.
func (s *Stage) HandlePoke(u, v float64) (zoneID string, triggered bool) {
	s.mu.RLock()
	curBeh := s.behavior
	curSt := s.displayState
	s.mu.RUnlock()
	if strings.HasPrefix(curBeh, "peek_") && curSt == schema.StateIdle {
		if s.triggerPeekChatterLocked(time.Now(), true) {
			return "peek", true
		}
		return "", false
	}

	hb, ok := s.HitTestUV(u, v)
	if !ok {
		return "", false
	}

	now := time.Now()
	s.mu.Lock()
	p := s.pack
	beh := s.behavior
	st := s.displayState
	media := s.media
	postCb := s.onPostTouchAct
	overpoked := false
	if p != nil && p.Config.Interaction.OverpokeThreshold > 0 && hb.PostAction == "" {
		winSec := p.Config.Interaction.OverpokeWindowSec
		if winSec <= 0 {
			winSec = 60
		}
		s.pokeTimestamps = append(s.pokeTimestamps, now)
		kept := s.pokeTimestamps[:0]
		for _, ts := range s.pokeTimestamps {
			if now.Sub(ts) <= time.Duration(winSec)*time.Second {
				kept = append(kept, ts)
			}
		}
		s.pokeTimestamps = kept
		if len(s.pokeTimestamps) >= p.Config.Interaction.OverpokeThreshold {
			s.pokeTimestamps = nil
			overpoked = true
		}
	}
	s.mu.Unlock()

	if overpoked && p != nil {
		s.mu.RLock()
		dlg := s.resolveDialoguesLocked(p)
		s.mu.RUnlock()
		s.showDialogueFromPool("touch:overpoked", dlg.Touch["overpoked"], "chat", "", 4800*time.Millisecond)
		if postCb != nil && p.Config.Interaction.OverpokeAction != "" {
			postCb(p.Config.Interaction.OverpokeAction, 2200*time.Millisecond)
		}
		return "overpoked", true
	}

	if p != nil {
		if st == schema.StateIdle && IsStandingFullBody(beh) && hb.Clip != nil && !hb.Clip.IsEmpty() && media != nil {
			chroma := strings.EqualFold(p.Config.Renderer.Type, "chroma_video")
			abs := filepath.Join(p.RootDir, filepath.FromSlash(hb.Clip.Src))
			s.mu.Lock()
			s.inTouchReaction = true
			s.mu.Unlock()
			media.SetMixDuration(180 * time.Millisecond)
			if hb.PostAction != "" {
				media.PlayClip("touch:"+hb.ID, abs, false, hb.Clip.EffectiveSpeed(), false, chroma, nil)
				if postCb != nil {
					delay := time.Duration(hb.PostDelayMS) * time.Millisecond
					if delay <= 0 {
						delay = 3500 * time.Millisecond
					}
					postCb(hb.PostAction, delay)
				}
			} else {
				media.PlayClip("touch:"+hb.ID, abs, false, hb.Clip.EffectiveSpeed(), false, chroma, func() {
					s.mu.Lock()
					s.inTouchReaction = false
					s.mu.Unlock()
					s.ApplyAnimGraph()
				})
			}
		}
		s.mu.RLock()
		dlg := s.resolveDialoguesLocked(p)
		s.mu.RUnlock()
		s.showDialogueFromPool("touch:"+hb.ID, dlg.Touch[hb.ID], "chat", "", 4600*time.Millisecond)
	}
	return hb.ID, true
}

// MaybeTriggerWorkingThought pops an occasional lightweight bubble during long Working tasks
// if the active pack provided [[working_thoughts]] in dialogues.toml.
func (s *Stage) MaybeTriggerWorkingThought(now time.Time) bool {
	s.mu.Lock()
	p := s.pack
	dlg := s.resolveDialoguesLocked(p)
	eligible := p != nil && len(dlg.WorkingThoughts) > 0 &&
		s.displayState == schema.StateWorking &&
		s.behavior == "home" &&
		!s.bubble.Visible &&
		!s.workingStartedAt.IsZero() &&
		!s.nextThoughtAt.IsZero() &&
		now.After(s.nextThoughtAt)
	if !eligible {
		s.mu.Unlock()
		return false
	}
	s.nextThoughtAt = now.Add(time.Duration(24+s.rng.Intn(19)) * time.Second)
	thoughts := dlg.WorkingThoughts
	s.mu.Unlock()

	s.showDialogueFromPool("working_thoughts", thoughts, "chat", "", 3800*time.Millisecond)
	return true
}

func peekPoolKeyForBehavior(beh string) string {
	switch beh {
	case "peek_right", "peek_left":
		return "side"
	case "peek_window_top":
		return "window_top"
	case "peek_bottom":
		return "bottom"
	default:
		return ""
	}
}

func (s *Stage) peekChatterIntervalLocked() time.Duration {
	switch s.cfg.IdleFrequency {
	case "quiet":
		return time.Duration(85+s.rng.Intn(55)) * time.Second
	case "normal":
		return time.Duration(22+s.rng.Intn(18)) * time.Second
	case "lively":
		return time.Duration(12+s.rng.Intn(12)) * time.Second
	default: // relaxed
		return time.Duration(38+s.rng.Intn(30)) * time.Second
	}
}

func (s *Stage) selectPeekDialoguePoolLocked(dlg avatar.DialoguesConfig, beh string) (string, []avatar.DialogueEntry) {
	key := peekPoolKeyForBehavior(beh)
	if key != "" && len(dlg.Peek[key]) > 0 {
		return "peek:" + key, dlg.Peek[key]
	}
	if len(dlg.Peek["any"]) > 0 {
		return "peek:any", dlg.Peek["any"]
	}
	if len(dlg.Peek["side"]) > 0 {
		return "peek:side", dlg.Peek["side"]
	}
	if len(dlg.WorkingThoughts) > 0 {
		return "working_thoughts", dlg.WorkingThoughts
	}
	return "", nil
}

func (s *Stage) triggerPeekChatterLocked(now time.Time, force bool) bool {
	s.mu.Lock()
	p := s.pack
	beh := s.behavior
	st := s.displayState
	if p == nil || st != schema.StateIdle || !strings.HasPrefix(beh, "peek_") {
		s.mu.Unlock()
		return false
	}
	if !force {
		if s.bubble.Visible {
			s.mu.Unlock()
			return false
		}
		if s.nextPeekChatterAt.IsZero() {
			s.nextPeekChatterAt = now.Add(time.Duration(3+s.rng.Intn(4)) * time.Second)
			s.mu.Unlock()
			return false
		}
		if now.Before(s.nextPeekChatterAt) {
			s.mu.Unlock()
			return false
		}
	}
	dlg := s.resolveDialoguesLocked(p)
	poolName, pool := s.selectPeekDialoguePoolLocked(dlg, beh)
	if len(pool) == 0 {
		s.mu.Unlock()
		return false
	}
	s.nextPeekChatterAt = now.Add(s.peekChatterIntervalLocked())
	s.mu.Unlock()

	s.showDialogueFromPool(poolName, pool, "chat", "", 4800*time.Millisecond)
	return true
}

// MaybeTriggerPeekThought pops occasional random chatter lines while the avatar is hanging on
// a screen edge, window top, or taskbar, paced cleanly by RuntimeConfig.IdleFrequency.
func (s *Stage) MaybeTriggerPeekThought(now time.Time) bool {
	return s.triggerPeekChatterLocked(now, false)
}

// JumpToSession delegates host navigation cleanly to the platform HostNavigator.
func (s *Stage) JumpToSession(sess schema.SessionSnapshot) {
	s.mu.RLock()
	nav := s.nav
	s.mu.RUnlock()
	if nav != nil {
		nav.Jump(sess.JumpAction, sess.Title)
	}
}

func (s *Stage) resolveDialoguesLocked(p *avatar.Pack) avatar.DialoguesConfig {
	if p == nil {
		return avatar.DialoguesConfig{}
	}
	lang := strings.TrimSpace(s.cfg.Language)
	if lang == "" {
		for _, env := range []string{"AAF_LANG", "LC_ALL", "LANG"} {
			if v := strings.TrimSpace(os.Getenv(env)); v != "" {
				lang = v
				break
			}
		}
	}
	return p.DialoguesForLocale(lang)
}

func (s *Stage) triggerStateFeedback(ev schema.FlowEvent) {
	s.mu.RLock()
	p := s.pack
	dlg := s.resolveDialoguesLocked(p)
	s.mu.RUnlock()

	st := schema.NormalizeState(string(ev.State))
	switch st {
	case schema.StateDone:
		s.showDialogueFromPool("state:done", dlg.States["done"], "done", ev.Detail, 5600*time.Millisecond)
	case schema.StateAsking:
		body := ev.Question
		if body == "" {
			body = ev.Detail
		}
		s.showDialogueFromPoolWithOptions("state:asking", dlg.States["asking"], "asking", body, ev.Options, 0)
	case schema.StateError:
		s.showDialogueFromPool("state:error", dlg.States["error"], "error", ev.Detail, 9000*time.Millisecond)
	default:
		s.HideBubble()
	}
}

func (s *Stage) showDialogueFromPool(poolKey string, entries []avatar.DialogueEntry, mode, fallbackBody string, dur time.Duration) {
	s.showDialogueFromPoolWithOptions(poolKey, entries, mode, fallbackBody, nil, dur)
}

func (s *Stage) showDialogueFromPoolWithOptions(poolKey string, entries []avatar.DialogueEntry, mode, fallbackBody string, options []string, dur time.Duration) {
	s.mu.Lock()
	p := s.pack
	vol := s.cfg.AudioVolume
	audio := s.audio

	var picked avatar.DialogueEntry
	hasPicked := false
	if len(entries) > 0 {
		idx := s.rng.Intn(len(entries))
		if prev, ok := s.lastPoolIdx[poolKey]; ok && len(entries) > 1 && idx == prev {
			idx = (idx + 1 + s.rng.Intn(len(entries)-1)) % len(entries)
		}
		s.lastPoolIdx[poolKey] = idx
		picked = entries[idx]
		hasPicked = true
	}

	dlg := s.resolveDialoguesLocked(p)
	subProb := 0.10
	if p != nil && dlg.SubProbability > 0 {
		subProb = dlg.SubProbability
	}
	playSub := hasPicked && (picked.Sub != "" || picked.SubAudio != "") && s.rng.Float64() < subProb

	title := ""
	body := fallbackBody
	sub := ""
	if hasPicked {
		if mode == "chat" {
			body = s.formatTextLocked(picked.Text)
		} else {
			title = s.formatTextLocked(picked.Text)
		}
		if playSub {
			sub = s.formatTextLocked(picked.Sub)
		}
	} else if mode != "chat" && body == "" {
		s.mu.Unlock()
		return
	}

	var exp int64
	if dur > 0 {
		exp = time.Now().Add(dur).UnixMilli()
	}
	s.bubble = BubbleState{
		Visible:   true,
		Mode:      mode,
		Title:     title,
		Body:      body,
		Sub:       sub,
		Options:   append([]string(nil), options...),
		ExpiresAt: exp,
	}

	var mainAudioPath, subAudioPath string
	if p != nil && audio != nil && vol > 0 && hasPicked {
		if strings.TrimSpace(picked.Audio) != "" {
			mainAudioPath = filepath.Join(p.RootDir, filepath.FromSlash(picked.Audio))
		}
		if playSub && strings.TrimSpace(picked.SubAudio) != "" {
			subAudioPath = filepath.Join(p.RootDir, filepath.FromSlash(picked.SubAudio))
		}
	}
	s.mu.Unlock()

	if audio != nil && (mainAudioPath != "" || subAudioPath != "") {
		audio.PlayCue(mainAudioPath, subAudioPath, vol)
	}
	s.notifyDirty()
}

func (s *Stage) formatTextLocked(tpl string) string {
	if tpl == "" {
		return ""
	}
	selfName := s.cfg.SelfName
	userName := s.cfg.UserName
	if s.pack != nil {
		if selfName == "" {
			selfName = s.pack.Config.Meta.DefaultNames["self"]
		}
		if userName == "" {
			userName = s.pack.Config.Meta.DefaultNames["user"]
		}
	}
	if selfName == "" {
		selfName = "我"
	}
	if userName == "" {
		userName = "User"
	}
	out := strings.ReplaceAll(tpl, "%Self%", selfName)
	return strings.ReplaceAll(out, "%User%", userName)
}

func (s *Stage) notifyDirty() {
	s.mu.RLock()
	fn := s.onVisualDirty
	s.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func buildMultiAgentConfig(p *avatar.Pack) multiagent.Config {
	cfg := multiagent.DefaultConfig()
	if p == nil {
		return cfg
	}
	ma := p.Config.MultiAgent
	if ma.Style != "" {
		cfg.Style = ma.Style
	}
	if ma.MaxWisps > 0 {
		cfg.MaxWisps = ma.MaxWisps
	}
	if ma.TrailLength > 0 {
		cfg.TrailLength = ma.TrailLength
	}
	if ma.RimLightStrength != nil {
		cfg.RimLightStrength = *ma.RimLightStrength
	}
	if len(ma.BreathPeriodSec) == 2 && ma.BreathPeriodSec[0] > 0 && ma.BreathPeriodSec[1] >= ma.BreathPeriodSec[0] {
		cfg.MinBreathSec = ma.BreathPeriodSec[0]
		cfg.MaxBreathSec = ma.BreathPeriodSec[1]
	}
	if len(ma.Colors) > 0 {
		cols := make(map[schema.State]multiagent.RGB, len(cfg.Colors))
		for k, v := range cfg.Colors {
			cols[k] = v
		}
		for stName, hex := range ma.Colors {
			if rgb, ok := multiagent.ParseHexColor(hex); ok {
				cols[schema.NormalizeState(stName)] = rgb
			}
		}
		cfg.Colors = cols
	}
	return cfg
}
