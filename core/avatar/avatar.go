// Package avatar implements the .aafpack v1 domain model, TOML parser (avatar.toml + optional
// dialogues.toml), 4-state immutable backbone validator, zip-slip-safe extractor, and pack store.
package avatar

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

const (
	CurrentSchemaVersion = "1.0"
	maxExtractFileBytes  = 256 << 20 // 256 MiB safety cap per file inside .aafpack
	maxExtractTotalBytes = 1 << 30   // 1 GiB safety cap per archive
)

// ClipRef represents a media reference in avatar.toml.
// Accepts either a bare string ("assets/video/idle.mp4") or an inline table ({ src = "...", speed = 1.45, loop_end_ms = 3667 }).
type ClipRef struct {
	Src         string  `toml:"src" json:"src"`
	Speed       float64 `toml:"speed" json:"speed"`
	LoopStartMS int     `toml:"loop_start_ms" json:"loopStartMs,omitempty"`
	LoopEndMS   int     `toml:"loop_end_ms" json:"loopEndMs,omitempty"`
}

// UnmarshalTOML allows ergonomic string-or-table TOML syntax for ClipRef.
func (c *ClipRef) UnmarshalTOML(v any) error {
	switch val := v.(type) {
	case string:
		c.Src = strings.TrimSpace(val)
		c.Speed = 1.0
		return nil
	case map[string]any:
		if s, ok := val["src"].(string); ok {
			c.Src = strings.TrimSpace(s)
		}
		c.Speed = 1.0
		switch sp := val["speed"].(type) {
		case float64:
			if sp > 0 {
				c.Speed = sp
			}
		case int64:
			if sp > 0 {
				c.Speed = float64(sp)
			}
		}
		if st, ok := parseIntAny(val["loop_start_ms"]); ok && st >= 0 {
			c.LoopStartMS = st
		}
		if en, ok := parseIntAny(val["loop_end_ms"]); ok && en > 0 {
			c.LoopEndMS = en
		}
		return nil
	default:
		return fmt.Errorf("clip reference must be a string path or {src, speed} table, got %T", v)
	}
}

func parseIntAny(v any) (int, bool) {
	switch n := v.(type) {
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

// EffectiveSpeed returns a positive playback multiplier defaulting to 1.0.
func (c ClipRef) EffectiveSpeed() float64 {
	if c.Speed <= 0 {
		return 1.0
	}
	return c.Speed
}

// IsEmpty reports whether no media path is configured.
func (c ClipRef) IsEmpty() bool {
	return strings.TrimSpace(c.Src) == ""
}

// MetaConfig describes avatar pack identity and defaults.
type MetaConfig struct {
	ID           string            `toml:"id" json:"id"`
	Name         string            `toml:"name" json:"name"`
	Version      string            `toml:"version" json:"version"`
	Author       string            `toml:"author" json:"author,omitempty"`
	License      string            `toml:"license" json:"license,omitempty"`
	MinRuntime   string            `toml:"min_runtime" json:"minRuntime,omitempty"`
	DefaultNames map[string]string `toml:"default_names" json:"defaultNames,omitempty"`
}

// CanvasConfig defines logical window dimensions, optional framing transform, and optional size presets.
type CanvasConfig struct {
	Width          int              `toml:"width" json:"width"`
	Height         int              `toml:"height" json:"height"`
	ContentScale   float64          `toml:"content_scale,omitempty" json:"contentScale,omitempty"`
	ContentOffsetX float64          `toml:"content_offset_x,omitempty" json:"contentOffsetX,omitempty"`
	ContentOffsetY float64          `toml:"content_offset_y,omitempty" json:"contentOffsetY,omitempty"`
	Presets        map[string][]int `toml:"presets" json:"presets,omitempty"`
}

// NormalizedFraming returns clamped (scale, offsetX, offsetY) framing parameters for WYSIWYG rendering.
func (c CanvasConfig) NormalizedFraming() (float64, float64, float64) {
	sc := c.ContentScale
	if sc <= 0 {
		sc = 1.0
	}
	if sc < 0.35 {
		sc = 0.35
	} else if sc > 2.5 {
		sc = 2.5
	}
	ox := c.ContentOffsetX
	if ox < -0.6 {
		ox = -0.6
	} else if ox > 0.6 {
		ox = 0.6
	}
	oy := c.ContentOffsetY
	if oy < -0.6 {
		oy = -0.6
	} else if oy > 0.6 {
		oy = 0.6
	}
	return sc, ox, oy
}

// PresetSize resolves S/M/L logical window dimensions while honoring the pack's authored aspect ratio.
func (c CanvasConfig) PresetSize(key string) (int, int) {
	key = strings.ToLower(strings.TrimSpace(key))
	if c.Presets != nil {
		if pair, ok := c.Presets[key]; ok && len(pair) >= 2 && pair[0] >= 120 && pair[1] >= 160 {
			return pair[0], pair[1]
		}
	}
	bw, bh := c.Width, c.Height
	if bw <= 0 {
		bw = 240
	}
	if bh <= 0 {
		bh = 430
	}
	mult := 1.0
	switch key {
	case "s":
		mult = 0.79
	case "l":
		mult = 1.25
	}
	w := int(float64(bw)*mult + 0.5)
	h := int(float64(bh)*mult + 0.5)
	if w < 140 {
		w = 140
	}
	if h < 180 {
		h = 180
	}
	return w, h
}

// RendererConfig selects the visual backend and optional chroma-key tuning.
type RendererConfig struct {
	Type          string  `toml:"type" json:"type"` // chroma_video | static_image | alpha_sequence | live2d
	ChromaColor   string  `toml:"chroma_color" json:"chromaColor,omitempty"`
	Similarity    float64 `toml:"similarity" json:"similarity,omitempty"`
	Smoothness    float64 `toml:"smoothness" json:"smoothness,omitempty"`
	SpillSuppress float64 `toml:"spill_suppress" json:"spillSuppress,omitempty"`
}

// StateSlot configures media for one avatar state (backbone, optional done, or custom).
// At least one of Loop, Once, or FallbackImage must be present for a required backbone state.
type StateSlot struct {
	Enabled       *bool     `toml:"enabled" json:"enabled,omitempty"`
	EnterFromIdle *ClipRef  `toml:"enter_from_idle" json:"enterFromIdle,omitempty"`
	ExitToIdle    *ClipRef  `toml:"exit_to_idle" json:"exitToIdle,omitempty"`
	Loop          *ClipRef  `toml:"loop" json:"loop,omitempty"`
	Once          *ClipRef  `toml:"once" json:"once,omitempty"`
	Variants      []ClipRef `toml:"variants" json:"variants,omitempty"`
	FallbackImage string    `toml:"fallback_image" json:"fallbackImage,omitempty"`
	SettleTo      string    `toml:"settle_to" json:"settleTo,omitempty"`
}

// IsEnabled reports whether this state slot is enabled (defaults to true).
func (s StateSlot) IsEnabled() bool {
	return s.Enabled == nil || *s.Enabled
}

// HasMedia reports whether at least one renderable asset is configured for this state.
func (s StateSlot) HasMedia() bool {
	if strings.TrimSpace(s.FallbackImage) != "" {
		return true
	}
	if s.Loop != nil && !s.Loop.IsEmpty() {
		return true
	}
	if s.Once != nil && !s.Once.IsEmpty() {
		return true
	}
	for _, v := range s.Variants {
		if !v.IsEmpty() {
			return true
		}
	}
	return false
}

// StrollBehavior configures optional horizontal desktop strolling.
type StrollBehavior struct {
	Enabled *bool    `toml:"enabled" json:"enabled,omitempty"`
	Walk    *ClipRef `toml:"walk" json:"walk,omitempty"`
	Stop    *ClipRef `toml:"stop" json:"stop,omitempty"`
}

// PeekBehavior configures optional edge/taskbar/window-top perching moods (any count >= 0).
type PeekBehavior struct {
	Enabled    *bool     `toml:"enabled" json:"enabled,omitempty"`
	SideMoods  []ClipRef `toml:"side_moods" json:"sideMoods,omitempty"`
	WindowTop  *ClipRef  `toml:"window_top" json:"windowTop,omitempty"`
	Bottom     *ClipRef  `toml:"bottom" json:"bottom,omitempty"`
}

// BehaviorsConfig groups all optional autonomous idle behaviors.
type BehaviorsConfig struct {
	Stroll *StrollBehavior `toml:"stroll" json:"stroll,omitempty"`
	Peek   *PeekBehavior   `toml:"peek" json:"peek,omitempty"`
}

// AnchorsConfig stores normalized alignment fractions and optional pixel fine-tuning offsets
// calibrated in AAF Studio.
// SideOffsetPx uses a single mirrored magnitude: positive tucks deeper toward the screen edge
// (+px on right edge, -px on left edge), negative pulls further inward into the screen.
// WindowTopOffsetPx and TaskbarOffsetPx use standard screen Y (+px moves down, -px moves up).
type AnchorsConfig struct {
	WindowTopLedge    float64 `toml:"window_top_ledge" json:"windowTopLedge,omitempty"`
	WindowTopHead     float64 `toml:"window_top_head" json:"windowTopHead,omitempty"`
	TaskbarOffset     float64 `toml:"taskbar_offset" json:"taskbarOffset,omitempty"`
	SideInset         float64 `toml:"side_inset" json:"sideInset,omitempty"`
	SideOffsetPx      int     `toml:"side_offset_px,omitempty" json:"sideOffsetPx,omitempty"`
	WindowTopOffsetPx int     `toml:"window_top_offset_px,omitempty" json:"windowTopOffsetPx,omitempty"`
	TaskbarOffsetPx   int     `toml:"taskbar_offset_px,omitempty" json:"taskbarOffsetPx,omitempty"`
}

// MultiAgentConfig configures optional orbiting fairy-glow presence around the main avatar.
type MultiAgentConfig struct {
	Style            string            `toml:"style" json:"style"` // fairy_glow | rune_halo | none
	MaxWisps         int               `toml:"max_wisps" json:"maxWisps"`
	BreathPeriodSec  []float64         `toml:"breath_period_sec" json:"breathPeriodSec,omitempty"`
	RimLightStrength *float64          `toml:"rim_light_strength" json:"rimLightStrength,omitempty"`
	TrailLength      int               `toml:"trail_length" json:"trailLength"`
	Colors           map[string]string `toml:"colors" json:"colors,omitempty"`
}

// InteractionConfig controls optional global poke thresholds.
type InteractionConfig struct {
	OverpokeWindowSec int    `toml:"overpoke_window_sec" json:"overpokeWindowSec,omitempty"`
	OverpokeThreshold int    `toml:"overpoke_threshold" json:"overpokeThreshold,omitempty"`
	OverpokeAction    string `toml:"overpoke_action" json:"overpokeAction,omitempty"`
}

// HitboxConfig defines one user-authored normalized UV touch zone (0..N allowed).
type HitboxConfig struct {
	ID          string      `toml:"id" json:"id"`
	Shape       string      `toml:"shape" json:"shape"` // rect | polygon
	UV          []float64   `toml:"uv" json:"uv,omitempty"`
	Points      [][]float64 `toml:"points" json:"points,omitempty"`
	Clip        *ClipRef    `toml:"clip" json:"clip,omitempty"`
	PostAction  string      `toml:"post_action" json:"postAction,omitempty"`
	PostDelayMS int         `toml:"post_delay_ms" json:"postDelayMs,omitempty"`
}

// AvatarConfig mirrors avatar.toml — the single required manifest inside an .aafpack.
type AvatarConfig struct {
	SchemaVersion string               `toml:"schema_version" json:"schemaVersion"`
	Meta          MetaConfig           `toml:"meta" json:"meta"`
	Canvas        CanvasConfig         `toml:"canvas" json:"canvas"`
	Renderer      RendererConfig       `toml:"renderer" json:"renderer"`
	States        map[string]StateSlot `toml:"states" json:"states"`
	Behaviors     BehaviorsConfig      `toml:"behaviors" json:"behaviors"`
	Anchors       AnchorsConfig        `toml:"anchors" json:"anchors"`
	MultiAgent    MultiAgentConfig     `toml:"multiagent" json:"multiagent"`
	Interaction   InteractionConfig    `toml:"interaction" json:"interaction"`
	Hitboxes      []HitboxConfig       `toml:"hitboxes" json:"hitboxes,omitempty"`
}

// DialogueEntry represents one optional text/audio/subtitle line (zero-audio packs fully valid).
type DialogueEntry struct {
	Text     string `toml:"text" json:"text"`
	Audio    string `toml:"audio" json:"audio,omitempty"`
	Sub      string `toml:"sub" json:"sub,omitempty"`
	SubAudio string `toml:"sub_audio" json:"subAudio,omitempty"`
}

// DialoguesConfig mirrors optional dialogues.toml (or dialogues.<lang>.toml).
type DialoguesConfig struct {
	Lang            string                     `toml:"lang" json:"lang,omitempty"`
	SubProbability  float64                    `toml:"sub_probability" json:"subProbability,omitempty"`
	States          map[string][]DialogueEntry `toml:"states" json:"states,omitempty"`
	Touch           map[string][]DialogueEntry `toml:"touch" json:"touch,omitempty"`
	Peek            map[string][]DialogueEntry `toml:"peek" json:"peek,omitempty"`
	WorkingThoughts []DialogueEntry            `toml:"working_thoughts" json:"workingThoughts,omitempty"`
}

// Pack is a validated, loaded .aafpack rooted on disk.
type Pack struct {
	RootDir         string                     `json:"rootDir"`
	Config          AvatarConfig               `json:"config"`
	Dialogues       DialoguesConfig            `json:"dialogues"`
	LocaleDialogues map[string]DialoguesConfig `json:"localeDialogues,omitempty"`
	HasAudio        bool                       `json:"hasAudio"`
}

// DialoguesForLocale resolves the best matching dialogue pack for a requested BCP-47 locale tag
// (exact match -> primary language tag -> default dialogues.toml), falling back gracefully when omitted.
func (p *Pack) DialoguesForLocale(locale string) DialoguesConfig {
	if p == nil {
		return DialoguesConfig{}
	}
	norm := normalizeLocaleTag(locale)
	if norm != "" && len(p.LocaleDialogues) > 0 {
		if d, ok := p.LocaleDialogues[norm]; ok {
			return d
		}
		if idx := strings.IndexByte(norm, '-'); idx > 0 {
			if d, ok := p.LocaleDialogues[norm[:idx]]; ok {
				return d
			}
		}
	}
	return p.Dialogues
}

func normalizeLocaleTag(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		s = s[:dot]
	}
	return strings.ReplaceAll(s, "_", "-")
}

// Summary returns compact metadata exposed by GET /v1/packs and runtime.json.
func (p *Pack) Summary() PackSummary {
	var customStates []string
	for name, slot := range p.Config.States {
		st := schema.NormalizeState(name)
		if !st.IsBackbone() && st != schema.StateDone && slot.IsEnabled() && slot.HasMedia() {
			customStates = append(customStates, string(st))
		}
	}
	return PackSummary{
		ID:           p.Config.Meta.ID,
		Name:         p.Config.Meta.Name,
		Version:      p.Config.Meta.Version,
		Author:       p.Config.Meta.Author,
		RendererType: p.Config.Renderer.Type,
		RootDir:      p.RootDir,
		HasAudio:     p.HasAudio,
		HitboxCount:  len(p.Config.Hitboxes),
		CustomStates: customStates,
	}
}

// PackSummary describes an installed avatar pack without dumping full TOML trees.
type PackSummary struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Author       string   `json:"author,omitempty"`
	RendererType string   `json:"rendererType"`
	RootDir      string   `json:"rootDir"`
	HasAudio     bool     `json:"hasAudio"`
	HitboxCount  int      `json:"hitboxCount"`
	CustomStates []string `json:"customStates,omitempty"`
}

// ResolveState resolves an incoming state (backbone, done, or custom) against this pack's
// declared slots, gracefully degrading unsupported custom states to fallbackState or idle.
func (p *Pack) ResolveState(want, fallback schema.State) (schema.State, StateSlot) {
	st := schema.NormalizeState(string(want))
	if slot, ok := p.Config.States[string(st)]; ok && slot.IsEnabled() && slot.HasMedia() {
		return st, slot
	}
	// Optional "done" degrades cleanly back to idle when not authored by the pack.
	if st == schema.StateDone {
		if idle, ok := p.Config.States[string(schema.StateIdle)]; ok {
			return schema.StateIdle, idle
		}
	}
	fb := schema.NormalizeState(string(fallback))
	if fb.IsBackbone() {
		if slot, ok := p.Config.States[string(fb)]; ok && slot.IsEnabled() && slot.HasMedia() {
			return fb, slot
		}
	}
	return schema.StateIdle, p.Config.States[string(schema.StateIdle)]
}

// LoadDir parses and strictly validates an unpacked .aafpack directory on disk.
func LoadDir(rootDir string) (*Pack, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve pack dir: %w", err)
	}
	cfgPath := filepath.Join(absRoot, "avatar.toml")
	var cfg AvatarConfig
	if _, err := toml.DecodeFile(cfgPath, &cfg); err != nil {
		return nil, fmt.Errorf("parse avatar.toml: %w", err)
	}
	applyDefaults(&cfg)

	var dlg DialoguesConfig
	dlgPath := filepath.Join(absRoot, "dialogues.toml")
	if _, err := os.Stat(dlgPath); err == nil {
		if _, err := toml.DecodeFile(dlgPath, &dlg); err != nil {
			return nil, fmt.Errorf("parse dialogues.toml: %w", err)
		}
	}
	localeDlgs, err := LoadLocaleDialogues(absRoot)
	if err != nil {
		return nil, err
	}

	p := &Pack{
		RootDir:         absRoot,
		Config:          cfg,
		Dialogues:       dlg,
		LocaleDialogues: localeDlgs,
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

// LoadLocaleDialogues scans optional dialogues.<tag>.toml overrides inside a pack directory.
func LoadLocaleDialogues(absRoot string) (map[string]DialoguesConfig, error) {
	entries, err := os.ReadDir(absRoot)
	if err != nil {
		return nil, nil
	}
	var out map[string]DialoguesConfig
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		lower := strings.ToLower(name)
		if !strings.HasPrefix(lower, "dialogues.") || !strings.HasSuffix(lower, ".toml") || lower == "dialogues.toml" {
			continue
		}
		tag := normalizeLocaleTag(name[len("dialogues.") : len(name)-len(".toml")])
		if tag == "" {
			continue
		}
		var d DialoguesConfig
		if _, err := toml.DecodeFile(filepath.Join(absRoot, name), &d); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		if d.Lang == "" {
			d.Lang = tag
		}
		if out == nil {
			out = make(map[string]DialoguesConfig)
		}
		out[tag] = d
	}
	return out, nil
}

func applyDefaults(cfg *AvatarConfig) {
	if cfg.SchemaVersion == "" {
		cfg.SchemaVersion = CurrentSchemaVersion
	}
	if cfg.Canvas.Width <= 0 {
		cfg.Canvas.Width = 240
	}
	if cfg.Canvas.Height <= 0 {
		cfg.Canvas.Height = 430
	}
	if cfg.Renderer.Type == "" {
		cfg.Renderer.Type = "chroma_video"
	}
	if cfg.MultiAgent.Style == "" {
		cfg.MultiAgent.Style = "fairy_glow"
	}
	if cfg.MultiAgent.MaxWisps <= 0 {
		cfg.MultiAgent.MaxWisps = 8
	}
	if cfg.MultiAgent.TrailLength <= 0 {
		cfg.MultiAgent.TrailLength = 6
	}
	if cfg.MultiAgent.RimLightStrength == nil {
		def := 0.14
		cfg.MultiAgent.RimLightStrength = &def
	}
	if len(cfg.MultiAgent.BreathPeriodSec) != 2 {
		cfg.MultiAgent.BreathPeriodSec = []float64{4.5, 6.5}
	}
}

// Validate enforces the 4-state immutable backbone (idle, working, asking, error) and verifies
// that all referenced relative asset files exist inside RootDir without path traversal.
// Behaviors, hitboxes, dialogues, audio, done animations, and custom states are 100% optional.
func (p *Pack) Validate() error {
	var errs []string
	if strings.TrimSpace(p.Config.Meta.ID) == "" {
		errs = append(errs, "meta.id is required")
	}
	if strings.TrimSpace(p.Config.Meta.Name) == "" {
		errs = append(errs, "meta.name is required")
	}
	if strings.TrimSpace(p.Config.Meta.Version) == "" {
		errs = append(errs, "meta.version is required")
	}

	// Enforce the 4 immutable backbone states: idle, working, asking, error.
	for _, req := range schema.BackboneStates {
		slot, ok := p.Config.States[string(req)]
		if !ok || !slot.IsEnabled() || !slot.HasMedia() {
			errs = append(errs, fmt.Sprintf("required backbone state %q must be enabled and provide at least one video or fallback_image", req))
		}
	}

	allowSeqDir := strings.EqualFold(p.Config.Renderer.Type, "alpha_sequence")
	checkRel := func(field, rel string, allowDir bool) {
		rel = strings.TrimSpace(rel)
		if rel == "" {
			return
		}
		if _, err := resolvePackAssetOptDir(p.RootDir, rel, allowDir); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", field, err))
		}
	}
	checkClip := func(field string, c *ClipRef) {
		if c != nil && !c.IsEmpty() {
			checkRel(field, c.Src, allowSeqDir)
		}
	}

	for name, slot := range p.Config.States {
		if !slot.IsEnabled() {
			continue
		}
		prefix := "states." + name
		checkClip(prefix+".enter_from_idle", slot.EnterFromIdle)
		checkClip(prefix+".exit_to_idle", slot.ExitToIdle)
		checkClip(prefix+".loop", slot.Loop)
		checkClip(prefix+".once", slot.Once)
		checkRel(prefix+".fallback_image", slot.FallbackImage, false)
		for i, v := range slot.Variants {
			checkClip(fmt.Sprintf("%s.variants[%d]", prefix, i), &v)
		}
	}

	if st := p.Config.Behaviors.Stroll; st != nil && (st.Enabled == nil || *st.Enabled) {
		checkClip("behaviors.stroll.walk", st.Walk)
		checkClip("behaviors.stroll.stop", st.Stop)
	}
	if pk := p.Config.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) {
		for i, m := range pk.SideMoods {
			checkClip(fmt.Sprintf("behaviors.peek.side_moods[%d]", i), &m)
		}
		checkClip("behaviors.peek.window_top", pk.WindowTop)
		checkClip("behaviors.peek.bottom", pk.Bottom)
	}

	for i, hb := range p.Config.Hitboxes {
		prefix := fmt.Sprintf("hitboxes[%d]", i)
		if strings.TrimSpace(hb.ID) == "" {
			errs = append(errs, prefix+".id is required")
		}
		switch strings.ToLower(strings.TrimSpace(hb.Shape)) {
		case "", "rect":
			if len(hb.UV) != 4 {
				errs = append(errs, prefix+".uv must have 4 normalized coordinates [u0,v0,u1,v1]")
			}
		case "polygon":
			if len(hb.Points) < 3 {
				errs = append(errs, prefix+".points must have at least 3 vertices")
			}
		default:
			errs = append(errs, fmt.Sprintf("%s.shape %q unsupported (use rect or polygon)", prefix, hb.Shape))
		}
		checkClip(prefix+".clip", hb.Clip)
	}

	hasAudio := false
	checkDialogueList := func(prefix string, list []DialogueEntry) {
		for i, d := range list {
			if strings.TrimSpace(d.Audio) != "" {
				hasAudio = true
				checkRel(fmt.Sprintf("%s[%d].audio", prefix, i), d.Audio, false)
			}
			if strings.TrimSpace(d.SubAudio) != "" {
				hasAudio = true
				checkRel(fmt.Sprintf("%s[%d].sub_audio", prefix, i), d.SubAudio, false)
			}
		}
	}
	checkDialogueConfig := func(prefix string, dc DialoguesConfig) {
		for st, list := range dc.States {
			checkDialogueList(prefix+".states."+st, list)
		}
		for zone, list := range dc.Touch {
			checkDialogueList(prefix+".touch."+zone, list)
		}
		for pos, list := range dc.Peek {
			checkDialogueList(prefix+".peek."+pos, list)
		}
		checkDialogueList(prefix+".working_thoughts", dc.WorkingThoughts)
	}
	checkDialogueConfig("dialogues", p.Dialogues)
	for lang, dc := range p.LocaleDialogues {
		checkDialogueConfig("dialogues."+lang, dc)
	}
	p.HasAudio = hasAudio

	if len(errs) > 0 {
		return fmt.Errorf("avatar pack validation failed:\n - %s", strings.Join(errs, "\n - "))
	}
	return nil
}

func resolvePackAsset(rootDir, rel string) (string, error) {
	return resolvePackAssetOptDir(rootDir, rel, false)
}

func resolvePackAssetOptDir(rootDir, rel string, allowSeqDir bool) (string, error) {
	cleaned := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(cleaned) || cleaned == "." || strings.HasPrefix(cleaned, "..") {
		return "", fmt.Errorf("asset path %q escapes pack root", rel)
	}
	full := filepath.Join(rootDir, cleaned)
	absRoot, err1 := filepath.Abs(rootDir)
	absFull, err2 := filepath.Abs(full)
	if err1 != nil || err2 != nil {
		return "", fmt.Errorf("invalid asset path %q", rel)
	}
	if !strings.HasPrefix(strings.ToLower(absFull), strings.ToLower(absRoot+string(os.PathSeparator))) {
		return "", fmt.Errorf("asset path %q escapes pack root", rel)
	}
	st, err := os.Stat(absFull)
	if err != nil {
		return "", fmt.Errorf("missing asset file %q", rel)
	}
	if st.IsDir() {
		if !allowSeqDir {
			return "", fmt.Errorf("missing asset file %q", rel)
		}
		if !hasSequenceFrames(absFull) {
			return "", fmt.Errorf("alpha_sequence directory %q contains no PNG/JPG frames", rel)
		}
	}
	return absFull, nil
}

func hasSequenceFrames(dir string) bool {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".png", ".jpg", ".jpeg", ".webp":
			return true
		}
	}
	return false
}

// ExtractPack safely unpacks an .aafpack ZIP archive into cacheRoot/<id>/<version>/ with
// zip-slip protection and byte limits, then validates and loads the unpacked directory.
func ExtractPack(archivePath, cacheRoot string) (*Pack, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, fmt.Errorf("open .aafpack: %w", err)
	}
	defer func() { _ = zr.Close() }()

	// First pass: locate and parse avatar.toml in-memory to determine <id>/<version>.
	var cfg AvatarConfig
	foundManifest := false
	for _, f := range zr.File {
		name := filepath.ToSlash(filepath.Clean(f.Name))
		if name == "avatar.toml" {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("read avatar.toml from archive: %w", err)
			}
			_, decErr := toml.NewDecoder(io.LimitReader(rc, 2<<20)).Decode(&cfg)
			_ = rc.Close()
			if decErr != nil {
				return nil, fmt.Errorf("decode avatar.toml in archive: %w", decErr)
			}
			foundManifest = true
			break
		}
	}
	if !foundManifest {
		return nil, fmt.Errorf(".aafpack archive is missing required avatar.toml at archive root")
	}
	safeID := sanitizeFolderToken(cfg.Meta.ID)
	safeVer := sanitizeFolderToken(cfg.Meta.Version)
	if safeID == "" || safeVer == "" {
		return nil, fmt.Errorf("avatar.toml must specify valid meta.id and meta.version")
	}

	destDir := filepath.Join(cacheRoot, safeID, safeVer)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, fmt.Errorf("create pack cache dir: %w", err)
	}
	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return nil, err
	}

	var totalWritten int64
	for _, f := range zr.File {
		rel := filepath.Clean(filepath.FromSlash(f.Name))
		if rel == "." || filepath.IsAbs(rel) || strings.HasPrefix(rel, "..") {
			return nil, fmt.Errorf("unsafe zip entry path %q", f.Name)
		}
		target := filepath.Join(absDest, rel)
		if !strings.HasPrefix(strings.ToLower(target), strings.ToLower(absDest+string(os.PathSeparator))) {
			return nil, fmt.Errorf("zip-slip blocked for entry %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return nil, err
		}
		n, copyErr := io.Copy(out, io.LimitReader(rc, maxExtractFileBytes+1))
		_ = rc.Close()
		_ = out.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		if n > maxExtractFileBytes {
			return nil, fmt.Errorf("archive entry %q exceeds per-file safety limit", f.Name)
		}
		totalWritten += n
		if totalWritten > maxExtractTotalBytes {
			return nil, fmt.Errorf(".aafpack total uncompressed size exceeds safety limit")
		}
	}

	return LoadDir(absDest)
}

func sanitizeFolderToken(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), ".")
	if strings.Contains(out, "..") {
		return ""
	}
	return out
}
