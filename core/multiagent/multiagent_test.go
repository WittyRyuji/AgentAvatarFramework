package multiagent

import (
	"math"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestFairyGlowNonRepeatingWanderDepthSplitAndSubtleRimLight(t *testing.T) {
	cfg := DefaultConfig()
	eng := NewEngine(cfg)

	sessions := []schema.SessionSnapshot{
		{Key: "antigravity:s1", SourceLabel: "AG", Title: "Build", State: schema.StateWorking},
		{Key: "wittywork:s2", SourceLabel: "Witty", Title: "Ask", State: schema.StateAsking, Unread: true, UnreadState: schema.StateAsking},
		{Key: "codex:s3", SourceLabel: "Codex", Title: "Fix", State: schema.StateDone, Unread: true, UnreadState: schema.StateDone},
	}

	var sawFront, sawBack bool
	minY, maxY := 10.0, -10.0
	for step := 0; step < 60; step++ {
		ts := float64(step) * 0.45
		frame := eng.Step(sessions, ts)
		total := len(frame.BackWisps) + len(frame.FrontWisps)
		if total != 3 {
			t.Fatalf("step %d: expected 3 wisps, got %d", step, total)
		}
		if len(frame.BackWisps) > 0 {
			sawBack = true
		}
		if len(frame.FrontWisps) > 0 {
			sawFront = true
		}
		for _, w := range append(frame.BackWisps, frame.FrontWisps...) {
			if w.SessionKey == "antigravity:s1" {
				if w.Y < minY {
					minY = w.Y
				}
				if w.Y > maxY {
					maxY = w.Y
				}
			}
			if w.Scale < 0.45 || w.Scale > 1.55 {
				t.Fatalf("unexpected wisp breathing scale: %.3f", w.Scale)
			}
			if len(w.Trail) > cfg.TrailLength {
				t.Fatalf("trail exceeded cap %d: got %d", cfg.TrailLength, len(w.Trail))
			}
		}
		for _, rl := range frame.RimLights {
			if rl.Strength > cfg.RimLightStrength+1e-6 {
				t.Fatalf("rim light exceeded subtle cap %.2f: got %.3f", cfg.RimLightStrength, rl.Strength)
			}
			norm := math.Hypot(rl.DirX, rl.DirY)
			if math.Abs(norm-1.0) > 1e-4 {
				t.Fatalf("rim light direction not normalized: %.4f", norm)
			}
		}
	}
	if !sawBack || !sawFront {
		t.Fatalf("expected wisps to orbit both behind and in front of avatar (back=%v front=%v)", sawBack, sawFront)
	}
	if maxY-minY < 0.35 {
		t.Fatalf("expected organic multi-harmonic vertical wander range >= 0.35, got %.3f (%.3f..%.3f)", maxY-minY, minY, maxY)
	}
}
