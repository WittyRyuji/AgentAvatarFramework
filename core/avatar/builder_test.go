package avatar

import (
	"path/filepath"
	"testing"
)

func TestScaffoldSaveBuildAndExtractRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	draftDir := filepath.Join(tmp, "draft")

	pack, err := ScaffoldDraft(draftDir, "star-spirit", "Star Spirit", "WittyRyuji")
	if err != nil {
		t.Fatalf("ScaffoldDraft failed: %v", err)
	}
	if pack.Config.Meta.ID != "star-spirit" || pack.Config.Anchors.WindowTopLedge != 0.399 {
		t.Fatalf("unexpected scaffold pack config: %+v", pack.Config.Meta)
	}

	// Mutate config (add hitbox + custom anchor) and save back to disk.
	cfg, dlg, rep, err := LoadDraftDir(draftDir)
	if err != nil {
		t.Fatalf("LoadDraftDir failed: %v", err)
	}
	if !rep.Valid || rep.BackboneReady != 4 {
		t.Fatalf("expected valid 4/4 draft, got %+v", rep)
	}
	cfg.Anchors.TaskbarOffset = 0.932
	cfg.Hitboxes = append(cfg.Hitboxes, HitboxConfig{
		ID:    "headpat",
		Shape: "rect",
		UV:    []float64{0.3, 0.15, 0.7, 0.35},
	})
	if err := SaveDir(draftDir, cfg, dlg); err != nil {
		t.Fatalf("SaveDir failed: %v", err)
	}

	// Build .aafpack ZIP archive.
	outZip := filepath.Join(tmp, "dist", "star-spirit-1.0.0.aafpack")
	built, sizeBytes, err := BuildPack(draftDir, outZip)
	if err != nil {
		t.Fatalf("BuildPack failed: %v", err)
	}
	if sizeBytes <= 0 || built.Config.Meta.ID != "star-spirit" {
		t.Fatalf("unexpected BuildPack result: size=%d id=%s", sizeBytes, built.Config.Meta.ID)
	}

	// Extract into fresh cache and verify round-trip fidelity.
	cacheRoot := filepath.Join(tmp, "cache")
	extracted, err := ExtractPack(outZip, cacheRoot)
	if err != nil {
		t.Fatalf("ExtractPack failed: %v", err)
	}
	if extracted.Config.Anchors.TaskbarOffset != 0.932 {
		t.Fatalf("expected taskbar_offset=0.932 after round-trip, got %.3f", extracted.Config.Anchors.TaskbarOffset)
	}
	if len(extracted.Config.Hitboxes) != 1 || extracted.Config.Hitboxes[0].ID != "headpat" {
		t.Fatalf("expected hitbox round-trip, got %+v", extracted.Config.Hitboxes)
	}

	// Verify ClipRef loop_start_ms / loop_end_ms round-trip via inline TOML.
	var cr ClipRef
	if err := cr.UnmarshalTOML(map[string]any{
		"src":           "assets/video/walk.mp4",
		"speed":         1.45,
		"loop_start_ms": int64(80),
		"loop_end_ms":   int64(3667),
	}); err != nil {
		t.Fatalf("ClipRef UnmarshalTOML failed: %v", err)
	}
	if cr.Speed != 1.45 || cr.LoopStartMS != 80 || cr.LoopEndMS != 3667 {
		t.Fatalf("unexpected ClipRef loop window: %+v", cr)
	}
}

func TestValidateDraftReportsMissingBackbone(t *testing.T) {
	tmp := t.TempDir()
	cfg := AvatarConfig{
		SchemaVersion: CurrentSchemaVersion,
		Meta:          MetaConfig{ID: "broken", Name: "Broken", Version: "0.1.0"},
		States: map[string]StateSlot{
			"idle": {FallbackImage: "assets/anchors/missing.png"},
		},
	}
	rep := ValidateDraft(tmp, cfg, DialoguesConfig{})
	if rep.Valid {
		t.Fatalf("expected invalid draft report")
	}
	if rep.BackboneReady != 1 || len(rep.Errors) < 4 {
		t.Fatalf("expected 1/4 backbone + missing asset error, got %+v", rep)
	}
}
