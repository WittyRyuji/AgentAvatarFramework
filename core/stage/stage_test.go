package stage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

type fakeMedia struct {
	lastKey  string
	lastPath string
	lastImg  bool
}

func (f *fakeMedia) PlayClip(key, absPath string, _ bool, _ float64, _, _ bool, _ func()) bool {
	f.lastKey, f.lastPath, f.lastImg = key, absPath, false
	return true
}
func (f *fakeMedia) ShowImage(key, absPath string, _ bool) bool {
	f.lastKey, f.lastPath, f.lastImg = key, absPath, true
	return true
}
func (f *fakeMedia) IsClipPlaying(key string) bool { return f.lastKey == key }
func (f *fakeMedia) SetMixDuration(time.Duration)  {}
func (f *fakeMedia) SetPaused(bool)                {}

type fakeAudio struct {
	plays int
}

func (f *fakeAudio) PlayCue(_, _ string, _ int) { f.plays++ }
func (f *fakeAudio) Stop()                      {}

func TestStageDataDrivenHitboxesZeroAudioAndConfigPersistence(t *testing.T) {
	tmp := t.TempDir()
	packDir := filepath.Join(tmp, "pack")
	_ = os.MkdirAll(filepath.Join(packDir, "assets", "images"), 0o755)
	_ = os.WriteFile(filepath.Join(packDir, "assets", "images", "a.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(packDir, "avatar.toml"), []byte(`
[meta]
id = "test.flexible"
name = "Flex"
version = "1.0.0"
default_names = { self = "Nova", user = "Captain" }

[renderer]
type = "static_image"

[states.idle]
fallback_image = "assets/images/a.png"
[states.working]
fallback_image = "assets/images/a.png"
[states.asking]
fallback_image = "assets/images/a.png"
[states.error]
fallback_image = "assets/images/a.png"

[[hitboxes]]
id = "head_rect"
shape = "rect"
uv = [0.2, 0.1, 0.8, 0.3]

[[hitboxes]]
id = "star_poly"
shape = "polygon"
points = [[0.4, 0.5], [0.6, 0.5], [0.5, 0.7]]
`), 0o644)
	_ = os.WriteFile(filepath.Join(packDir, "dialogues.toml"), []byte(`
[[touch.head_rect]]
text = "%Self%收到，%User%！"
`), 0o644)

	p, err := avatar.LoadDir(packDir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}

	cfgPath := filepath.Join(tmp, "config.toml")
	med := &fakeMedia{}
	aud := &fakeAudio{}
	st := New(StageOptions{
		Pack:       p,
		Config:     DefaultRuntimeConfig(),
		ConfigPath: cfgPath,
		Media:      med,
		Audio:      aud,
	})

	// 1. Rect & Polygon hitboxes work purely from avatar.toml.
	zone, ok := st.HandlePoke(0.5, 0.2)
	if !ok || zone != "head_rect" {
		t.Fatalf("expected head_rect hit, got (%q, %v)", zone, ok)
	}
	b := st.Bubble(time.Now())
	if !b.Visible || b.Body != "Nova收到，Captain！" {
		t.Fatalf("unexpected formatted bubble: %+v", b)
	}
	if aud.plays != 0 {
		t.Fatalf("expected 0 audio plays for zero-audio pack, got %d", aud.plays)
	}
	if hb, ok := st.HitTestUV(0.5, 0.58); !ok || hb.ID != "star_poly" {
		t.Fatalf("expected polygon hitbox star_poly hit, got (%+v, %v)", hb, ok)
	}

	// 2. RememberWorkstation persists to config.toml and roam_idle does NOT overwrite it.
	st.RememberWorkstation(333, 444)
	st.SetBehavior("roam_idle")
	loaded := LoadRuntimeConfig(cfgPath)
	if !loaded.HasHome || loaded.HomeX != 333 || loaded.HomeY != 444 {
		t.Fatalf("config.toml roundtrip failed: %+v", loaded)
	}

	// 3. FlowEvent with Working while in roam_idle triggers returnHome and updates multiagent wisps.
	returnedHome := false
	st.onReturnHome = func() { returnedHome = true; st.SetBehavior("home") }
	st.ApplyFlowEvent(schema.FlowEvent{
		Seq:   2,
		State: schema.StateWorking,
		ActiveSessions: []schema.SessionSnapshot{
			{Key: "codex:1", SourceLabel: "Codex", Title: "Build", State: schema.StateWorking},
		},
	})
	if !returnedHome {
		t.Fatal("expected working event during roam_idle to trigger onReturnHome")
	}
	scene := st.StepMultiAgent(1.5)
	if len(scene.BackWisps)+len(scene.FrontWisps) != 1 {
		t.Fatalf("expected 1 orbiting fairy wisp, got %+v", scene)
	}

	// 4. Peek pixel fine-tuning offsets & per-pack sizes persist cleanly and clamp out-of-range values.
	st.UpdateConfig(func(c *RuntimeConfig) {
		c.PeekSideOffsetPx = 12
		c.PeekWindowTopOffsetPx = 8
		c.PeekTaskbarOffsetPx = -6
		c.Width = 340
		c.Height = 608
		c.PackSizes = map[string][2]int{
			"gpt-chan":      {340, 608},
			"iris-official": {240, 430},
		}
	})
	loadedOff := LoadRuntimeConfig(cfgPath)
	if loadedOff.PeekSideOffsetPx != 12 || loadedOff.PeekWindowTopOffsetPx != 8 || loadedOff.PeekTaskbarOffsetPx != -6 {
		t.Fatalf("peek offset config roundtrip failed: %+v", loadedOff)
	}
	if loadedOff.Width != 340 || loadedOff.Height != 608 || loadedOff.PackSizes["gpt-chan"] != [2]int{340, 608} || loadedOff.PackSizes["iris-official"] != [2]int{240, 430} {
		t.Fatalf("per-pack size config roundtrip failed: %+v", loadedOff)
	}
	if ClampPeekOffsetPx(999) != 200 || ClampPeekOffsetPx(-999) != -200 {
		t.Fatalf("ClampPeekOffsetPx bounds broken")
	}

	// 5. Peek random chatter & click-to-chatter while hanging on screen edge.
	p.Dialogues.Peek = map[string][]avatar.DialogueEntry{
		"side": {{Text: "偷偷挂在屏边摸会儿鱼~"}},
	}
	st.ApplyFlowEvent(schema.FlowEvent{Seq: 3, State: schema.StateIdle})
	st.HideBubble()
	st.SetBehavior("peek_right")
	if !st.MaybeTriggerPeekThought(time.Now().Add(10 * time.Second)) {
		t.Fatal("expected MaybeTriggerPeekThought to fire after initial peek delay")
	}
	if b := st.Bubble(time.Now()); !b.Visible || b.Body != "偷偷挂在屏边摸会儿鱼~" {
		t.Fatalf("unexpected peek bubble: %+v", b)
	}
	st.HideBubble()
	if z, ok := st.HandlePoke(0.5, 0.5); !ok || z != "peek" {
		t.Fatalf("expected clicking while peeking to trigger peek chatter, got (%q, %v)", z, ok)
	}
}

func TestWorkingPokeBubbleSurvivesToolTraffic(t *testing.T) {
	p := &avatar.Pack{
		Config:    avatar.AvatarConfig{Hitboxes: []avatar.HitboxConfig{{ID: "head", Shape: "rect", UV: []float64{0, 0, 1, 1}}}},
		Dialogues: avatar.DialoguesConfig{Touch: map[string][]avatar.DialogueEntry{"head": {{Text: "正在工作，龙角也可以摸一下"}}}},
	}
	st := New(StageOptions{Pack: p, Config: DefaultRuntimeConfig()})
	st.ApplyFlowEvent(schema.FlowEvent{Seq: 1, State: schema.StateWorking, Reason: "UserPromptSubmit"})
	if zone, ok := st.HandlePoke(0.5, 0.5); !ok || zone != "head" {
		t.Fatalf("working-state click did not trigger: %s %v", zone, ok)
	}
	clickedAt := time.Now()
	b := st.Bubble(clickedAt)
	if !b.Visible || b.Body != "正在工作，龙角也可以摸一下" {
		t.Fatalf("missing touch bubble: %+v", b)
	}
	// Reproduce many tool updates arriving during the first second after a click.
	for i := 0; i < 20; i++ {
		reason := []string{"PreToolUse", "PostToolUse", "session_read", "subagent_update"}[i%4]
		st.ApplyFlowEvent(schema.FlowEvent{Seq: uint64(i + 2), State: schema.StateWorking, Reason: reason})
		after := st.Bubble(clickedAt.Add(time.Duration(i*50) * time.Millisecond))
		if !after.Visible || after.Body != b.Body || after.ExpiresAt != b.ExpiresAt {
			t.Fatalf("%s cleared or reset the click bubble: %+v", reason, after)
		}
	}
	if !st.Bubble(time.UnixMilli(b.ExpiresAt-1)).Visible || st.Bubble(time.UnixMilli(b.ExpiresAt)).Visible {
		t.Fatal("normal bubble expiry changed")
	}
	st.ApplyFlowEvent(schema.FlowEvent{Seq: 22, State: schema.StateIdle})
	if st.Bubble(time.Now()).Visible {
		t.Fatal("a real state transition should still clear obsolete chat")
	}
	st.showDialogueFromPool("state:asking", nil, "asking", "等待授权", 0)
	if b := st.Bubble(time.Now().Add(time.Hour)); !b.Visible || b.ExpiresAt != 0 {
		t.Fatalf("asking prompt must remain sticky: %+v", b)
	}
}
