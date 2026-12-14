// Package eventflow orchestrates cross-ADE multi-session state transitions,
// strict priority arbitration (Error > Asking > Working > Done > Idle),
// orthogonal unread badge persistence, subagent rollup, TTL zombie reaping, and SSE fan-out.
package eventflow

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// Options configures debounce, settle, and watchdog durations (all have sensible production defaults).
type Options struct {
	DoneDebounce   time.Duration
	DoneSettle     time.Duration
	DefaultTTL     time.Duration
	ReapInterval   time.Duration
	HistoryLimit   int
	MaxSessions    int
	MaxUnreadItems int
}

func defaultOptions() Options {
	return Options{
		DoneDebounce:   1500 * time.Millisecond,
		DoneSettle:     4800 * time.Millisecond,
		DefaultTTL:     30 * time.Minute,
		ReapInterval:   10 * time.Second,
		HistoryLimit:   40,
		MaxSessions:    32,
		MaxUnreadItems: 10,
	}
}

type sessionRecord struct {
	key             string
	adapterID       string
	sourceLabel     string
	sessionID       string
	parentSessionID string
	isSubagent      bool
	title           string
	state           schema.State
	fallbackState   schema.State
	unread          bool
	unreadState     schema.State
	detail          string
	question        string
	options         []string
	jumpAction      *schema.JumpAction
	ttl             time.Duration
	updatedAt       time.Time
}

// Engine is the thread-safe cross-ADE eventflow broker.
type Engine struct {
	mu           sync.RWMutex
	opts         Options
	current      schema.FlowEvent
	history      []schema.FlowEvent
	sessions     map[string]*sessionRecord
	pendingDone  map[string]*time.Timer
	doneTimer    *time.Timer
	subs         map[chan schema.FlowEvent]struct{}
	stopCh       chan struct{}
	stopOnce     sync.Once
	nowFn        func() time.Time
}

// New creates a running Engine with a background TTL zombie-reaping loop.
func New(opts Options) *Engine {
	def := defaultOptions()
	if opts.DoneDebounce < 0 {
		opts.DoneDebounce = 0
	} else if opts.DoneDebounce == 0 {
		opts.DoneDebounce = def.DoneDebounce
	}
	if opts.DoneSettle < 0 {
		opts.DoneSettle = 0
	} else if opts.DoneSettle == 0 {
		opts.DoneSettle = def.DoneSettle
	}
	if opts.DefaultTTL <= 0 {
		opts.DefaultTTL = def.DefaultTTL
	}
	if opts.ReapInterval <= 0 {
		opts.ReapInterval = def.ReapInterval
	}
	if opts.HistoryLimit <= 0 {
		opts.HistoryLimit = def.HistoryLimit
	}
	if opts.MaxSessions <= 0 {
		opts.MaxSessions = def.MaxSessions
	}
	if opts.MaxUnreadItems <= 0 {
		opts.MaxUnreadItems = def.MaxUnreadItems
	}

	now := time.Now()
	initEv := schema.FlowEvent{
		Seq:       1,
		State:     schema.StateIdle,
		Reason:    "startup",
		Detail:    "待机中",
		Timestamp: now.UnixMilli(),
	}
	e := &Engine{
		opts:        opts,
		current:     initEv,
		history:     []schema.FlowEvent{initEv},
		sessions:    make(map[string]*sessionRecord),
		pendingDone: make(map[string]*time.Timer),
		subs:        make(map[chan schema.FlowEvent]struct{}),
		stopCh:      make(chan struct{}),
		nowFn:       time.Now,
	}
	go e.reapLoop()
	return e
}

// Close stops timers and background goroutines cleanly.
func (e *Engine) Close() {
	e.stopOnce.Do(func() {
		close(e.stopCh)
		e.mu.Lock()
		if e.doneTimer != nil {
			e.doneTimer.Stop()
			e.doneTimer = nil
		}
		for k, t := range e.pendingDone {
			t.Stop()
			delete(e.pendingDone, k)
		}
		e.mu.Unlock()
	})
}

// Current returns the latest aggregate FlowEvent snapshot.
func (e *Engine) Current() schema.FlowEvent {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.current
}

// History returns a shallow copy of recent FlowEvents.
func (e *Engine) History() []schema.FlowEvent {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]schema.FlowEvent, len(e.history))
	copy(out, e.history)
	return out
}

// Subscribe registers a non-blocking SSE event channel and returns an unsubscribe callback.
func (e *Engine) Subscribe() (<-chan schema.FlowEvent, func()) {
	ch := make(chan schema.FlowEvent, 16)
	e.mu.Lock()
	e.subs[ch] = struct{}{}
	e.mu.Unlock()
	return ch, func() {
		e.mu.Lock()
		if _, ok := e.subs[ch]; ok {
			delete(e.subs, ch)
			close(ch)
		}
		e.mu.Unlock()
	}
}

// Ingest processes one canonical schema.Event and returns the resulting FlowEvent.
func (e *Engine) Ingest(ev schema.Event) schema.FlowEvent {
	st := schema.NormalizeState(string(ev.State))
	if st == "" {
		st = schema.StateIdle
	}
	fb := schema.NormalizeState(string(ev.FallbackState))
	key := ev.SessionKey()
	isSub := strings.TrimSpace(ev.ParentSessionID) != "" && strings.TrimSpace(ev.ParentSessionID) != strings.TrimSpace(ev.SessionID)
	now := e.nowFn()

	e.mu.Lock()
	rec := e.ensureSessionLocked(key, ev, isSub, now)
	rec.updatedAt = now
	if ev.TTLSec > 0 {
		rec.ttl = time.Duration(ev.TTLSec) * time.Second
	}
	if t := strings.TrimSpace(ev.Title); t != "" {
		rec.title = truncateRunes(t, 36)
	}
	if ev.JumpAction != nil {
		cp := *ev.JumpAction
		rec.jumpAction = &cp
	}
	if ev.Detail != "" {
		rec.detail = truncateRunes(ev.Detail, 96)
	}

	// Subagent lifecycle: active subagents show as orbiting wisps, but their completion/error
	// NEVER creates standalone unread badges or prematurely finishes the parent conversation.
	if isSub {
		if st == schema.StateDone || st == schema.StateIdle || st == schema.StateError {
			delete(e.sessions, key)
		} else {
			rec.state = st
			rec.fallbackState = fb
		}
		out := e.publishLocked("subagent_update", key, now)
		subs := e.copySubsLocked()
		e.mu.Unlock()
		broadcast(subs, out)
		return out
	}

	// Top-level session state transitions.
	switch st {
	case schema.StateWorking:
		e.cancelPendingDoneLocked(key)
		rec.state = schema.StateWorking
		rec.fallbackState = ""
		rec.question = ""
		rec.options = nil
		// Starting a fresh top-level turn clears only THIS session's prior unread badge.
		if ev.Reason == "" || ev.Reason == "thinking" || ev.Reason == "turn_start" {
			rec.unread = false
			rec.unreadState = ""
		}

	case schema.StateAsking:
		e.cancelPendingDoneLocked(key)
		rec.state = schema.StateAsking
		rec.fallbackState = ""
		rec.unread = true
		rec.unreadState = schema.StateAsking
		rec.question = truncateRunes(ev.Question, 120)
		rec.options = append([]string(nil), ev.Options...)

	case schema.StateError:
		e.cancelPendingDoneLocked(key)
		rec.state = schema.StateError
		rec.fallbackState = ""
		rec.unread = true
		rec.unreadState = schema.StateError

	case schema.StateIdle:
		e.cancelPendingDoneLocked(key)
		rec.state = schema.StateIdle
		rec.fallbackState = ""
		if ev.Reason == "user_canceled" {
			rec.unread = false
			rec.unreadState = ""
		}

	case schema.StateDone:
		e.cancelPendingDoneLocked(key)
		debounce := e.opts.DoneDebounce
		if debounce > 0 && ev.Reason != "immediate" {
			rec.state = schema.StateWorking
			e.pendingDone[key] = time.AfterFunc(debounce, func() {
				e.commitDone(key, ev.Reason, ev.Detail)
			})
			cur := e.current
			e.mu.Unlock()
			return cur
		}
		rec.state = schema.StateDone
		rec.unread = true
		if unreadPriority(schema.StateDone) >= unreadPriority(rec.unreadState) {
			rec.unreadState = schema.StateDone
		}

	default:
		// Custom state: store directly along with backbone fallback.
		e.cancelPendingDoneLocked(key)
		rec.state = st
		rec.fallbackState = fb
	}

	reason := ev.Reason
	if reason == "" {
		reason = "event_" + string(st)
	}
	out := e.publishLocked(reason, key, now)
	subs := e.copySubsLocked()
	e.mu.Unlock()
	broadcast(subs, out)
	return out
}

func (e *Engine) commitDone(key, reason, detail string) {
	now := e.nowFn()
	e.mu.Lock()
	if _, pending := e.pendingDone[key]; !pending {
		e.mu.Unlock()
		return
	}
	delete(e.pendingDone, key)
	rec, ok := e.sessions[key]
	if !ok {
		e.mu.Unlock()
		return
	}
	rec.state = schema.StateDone
	rec.unread = true
	if unreadPriority(schema.StateDone) >= unreadPriority(rec.unreadState) {
		rec.unreadState = schema.StateDone
	}
	if detail != "" {
		rec.detail = truncateRunes(detail, 96)
	}
	rec.updatedAt = now
	if reason == "" {
		reason = "turn_complete"
	}
	out := e.publishLocked(reason, key, now)
	subs := e.copySubsLocked()
	e.mu.Unlock()
	broadcast(subs, out)
}

// MarkRead clears unread status for one session key (or all sessions when sessionKey is empty).
func (e *Engine) MarkRead(sessionKey string) schema.FlowEvent {
	key := strings.TrimSpace(sessionKey)
	now := e.nowFn()
	e.mu.Lock()
	if key == "" {
		for _, rec := range e.sessions {
			rec.unread = false
			rec.unreadState = ""
			if rec.state == schema.StateDone || rec.state == schema.StateAsking || rec.state == schema.StateError {
				rec.state = schema.StateIdle
			}
		}
	} else if rec, ok := e.sessions[key]; ok {
		rec.unread = false
		rec.unreadState = ""
		if rec.state == schema.StateDone || rec.state == schema.StateAsking || rec.state == schema.StateError {
			rec.state = schema.StateIdle
		}
	}
	out := e.publishLocked("session_read", key, now)
	subs := e.copySubsLocked()
	e.mu.Unlock()
	broadcast(subs, out)
	return out
}

// ReapExpired expires zombie working/subagent sessions whose TTL elapsed without heartbeats.
func (e *Engine) ReapExpired() int {
	now := e.nowFn()
	e.mu.Lock()
	reaped := 0
	for k, rec := range e.sessions {
		ttl := rec.ttl
		if ttl <= 0 {
			ttl = e.opts.DefaultTTL
		}
		if now.Sub(rec.updatedAt) < ttl {
			continue
		}
		if rec.isSubagent {
			delete(e.sessions, k)
			reaped++
		} else if rec.state == schema.StateWorking {
			rec.state = schema.StateIdle
			rec.detail = "会话超时自动回待机"
			rec.updatedAt = now
			reaped++
		}
	}
	if reaped == 0 {
		e.mu.Unlock()
		return 0
	}
	out := e.publishLocked("ttl_reaped", "", now)
	subs := e.copySubsLocked()
	e.mu.Unlock()
	broadcast(subs, out)
	return reaped
}

func (e *Engine) reapLoop() {
	tk := time.NewTicker(e.opts.ReapInterval)
	defer tk.Stop()
	for {
		select {
		case <-e.stopCh:
			return
		case <-tk.C:
			e.ReapExpired()
		}
	}
}

func (e *Engine) publishLocked(reason, triggerKey string, now time.Time) schema.FlowEvent {
	if e.doneTimer != nil {
		e.doneTimer.Stop()
		e.doneTimer = nil
	}

	aggState, aggFallback, aggDetail, aggQ, aggOpts, activeCount := e.computeAggregateLocked()
	ev := schema.FlowEvent{
		Seq:            e.current.Seq + 1,
		State:          aggState,
		FallbackState:  aggFallback,
		Reason:         reason,
		Detail:         aggDetail,
		Question:       aggQ,
		Options:        aggOpts,
		TriggerKey:     triggerKey,
		ActiveCount:    activeCount,
		Unread:         e.unreadSnapshotLocked(),
		ActiveSessions: e.activeSnapshotLocked(),
		Timestamp:      now.UnixMilli(),
	}
	e.current = ev
	e.history = append(e.history, ev)
	if len(e.history) > e.opts.HistoryLimit {
		e.history = e.history[len(e.history)-e.opts.HistoryLimit:]
	}

	if aggState == schema.StateDone && e.opts.DoneSettle > 0 {
		seqAtDone := ev.Seq
		e.doneTimer = time.AfterFunc(e.opts.DoneSettle, func() {
			e.settleDone(seqAtDone)
		})
	}
	return ev
}

func (e *Engine) settleDone(expectedSeq uint64) {
	now := e.nowFn()
	e.mu.Lock()
	if e.current.Seq != expectedSeq || e.current.State != schema.StateDone {
		e.mu.Unlock()
		return
	}
	for _, rec := range e.sessions {
		if rec.state == schema.StateDone {
			rec.state = schema.StateIdle
		}
	}
	out := e.publishLocked("done_settled", "", now)
	subs := e.copySubsLocked()
	e.mu.Unlock()
	broadcast(subs, out)
}

// computeAggregateLocked enforces strict multi-session priority:
// Error (!) > Asking (?) > Working > Custom > Done (✓) > Idle.
func (e *Engine) computeAggregateLocked() (schema.State, schema.State, string, string, []string, int) {
	var topErr, topAsk, topWork, topCustom, topDone *sessionRecord
	activeCount := 0
	for _, rec := range e.sessions {
		if !rec.isSubagent {
			badgeSt := rec.unreadState
			if rec.unread && badgeSt == schema.StateError && (topErr == nil || rec.updatedAt.After(topErr.updatedAt)) {
				topErr = rec
			}
			if rec.unread && badgeSt == schema.StateAsking && (topAsk == nil || rec.updatedAt.After(topAsk.updatedAt)) {
				topAsk = rec
			}
		}
		if rec.state == schema.StateWorking {
			activeCount++
			if !rec.isSubagent && (topWork == nil || rec.updatedAt.After(topWork.updatedAt)) {
				topWork = rec
			}
		}
		if !rec.isSubagent && rec.state == schema.StateDone && (topDone == nil || rec.updatedAt.After(topDone.updatedAt)) {
			topDone = rec
		}
		if !rec.isSubagent && !rec.state.IsBackbone() && rec.state != schema.StateDone {
			if topCustom == nil || rec.updatedAt.After(topCustom.updatedAt) {
				topCustom = rec
			}
		}
	}

	switch {
	case topErr != nil:
		return schema.StateError, "", topErr.detail, "", nil, activeCount
	case topAsk != nil:
		return schema.StateAsking, "", topAsk.detail, topAsk.question, append([]string(nil), topAsk.options...), activeCount
	case topWork != nil:
		return schema.StateWorking, "", topWork.detail, "", nil, activeCount
	case topCustom != nil:
		return topCustom.state, topCustom.fallbackState, topCustom.detail, "", nil, activeCount
	case topDone != nil:
		return schema.StateDone, "", topDone.detail, "", nil, activeCount
	default:
		return schema.StateIdle, "", "待机中", "", nil, activeCount
	}
}

func (e *Engine) ensureSessionLocked(key string, ev schema.Event, isSub bool, now time.Time) *sessionRecord {
	if rec, ok := e.sessions[key]; ok {
		return rec
	}
	label := strings.TrimSpace(ev.SourceLabel)
	if label == "" {
		label = strings.TrimSpace(ev.AdapterID)
	}
	title := strings.TrimSpace(ev.Title)
	if title == "" {
		title = "新会话"
	}
	rec := &sessionRecord{
		key:             key,
		adapterID:       strings.ToLower(strings.TrimSpace(ev.AdapterID)),
		sourceLabel:     label,
		sessionID:       strings.TrimSpace(ev.SessionID),
		parentSessionID: strings.TrimSpace(ev.ParentSessionID),
		isSubagent:      isSub,
		title:           truncateRunes(title, 36),
		state:           schema.StateIdle,
		ttl:             e.opts.DefaultTTL,
		updatedAt:       now,
	}
	e.sessions[key] = rec
	if len(e.sessions) > e.opts.MaxSessions {
		var oldestKey string
		var oldestAt time.Time
		for k, v := range e.sessions {
			if k == key || v.unread || v.state == schema.StateWorking {
				continue
			}
			if oldestKey == "" || v.updatedAt.Before(oldestAt) {
				oldestKey = k
				oldestAt = v.updatedAt
			}
		}
		if oldestKey != "" {
			delete(e.sessions, oldestKey)
		}
	}
	return rec
}

func (e *Engine) cancelPendingDoneLocked(key string) {
	if t, ok := e.pendingDone[key]; ok {
		t.Stop()
		delete(e.pendingDone, key)
	}
}

func (e *Engine) unreadSnapshotLocked() []schema.SessionSnapshot {
	var out []schema.SessionSnapshot
	for _, rec := range e.sessions {
		if rec.isSubagent || !rec.unread || rec.unreadState == "" {
			continue
		}
		out = append(out, toSnapshot(rec))
	}
	sort.Slice(out, func(i, j int) bool {
		pi, pj := unreadPriority(out[i].UnreadState), unreadPriority(out[j].UnreadState)
		if pi != pj {
			return pi > pj
		}
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	if len(out) > e.opts.MaxUnreadItems {
		out = out[:e.opts.MaxUnreadItems]
	}
	return out
}

func (e *Engine) activeSnapshotLocked() []schema.SessionSnapshot {
	var out []schema.SessionSnapshot
	for _, rec := range e.sessions {
		if rec.state == schema.StateWorking || rec.unread {
			out = append(out, toSnapshot(rec))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	return out
}

func toSnapshot(rec *sessionRecord) schema.SessionSnapshot {
	var ja *schema.JumpAction
	if rec.jumpAction != nil {
		cp := *rec.jumpAction
		ja = &cp
	}
	return schema.SessionSnapshot{
		Key:             rec.key,
		AdapterID:       rec.adapterID,
		SourceLabel:     rec.sourceLabel,
		SessionID:       rec.sessionID,
		ParentSessionID: rec.parentSessionID,
		IsSubagent:      rec.isSubagent,
		Title:           rec.title,
		State:           rec.state,
		FallbackState:   rec.fallbackState,
		Unread:          rec.unread,
		UnreadState:     rec.unreadState,
		Detail:          rec.detail,
		Question:        rec.question,
		Options:         append([]string(nil), rec.options...),
		JumpAction:      ja,
		UpdatedAt:       rec.updatedAt.UnixMilli(),
	}
}

func unreadPriority(st schema.State) int {
	switch st {
	case schema.StateError:
		return 3
	case schema.StateAsking:
		return 2
	case schema.StateDone:
		return 1
	default:
		return 0
	}
}

func (e *Engine) copySubsLocked() []chan schema.FlowEvent {
	out := make([]chan schema.FlowEvent, 0, len(e.subs))
	for ch := range e.subs {
		out = append(out, ch)
	}
	return out
}

func broadcast(subs []chan schema.FlowEvent, ev schema.FlowEvent) {
	for _, ch := range subs {
		select {
		case ch <- ev:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- ev:
			default:
			}
		}
	}
}

func truncateRunes(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	return string(rs[:max-1]) + "…"
}
