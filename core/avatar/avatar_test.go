package avatar

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func writeMinimalPackDir(t *testing.T, dir string, extraTOML string) {
	t.Helper()
	imgDir := filepath.Join(dir, "assets", "images")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Tiny 1x1 PNG header bytes (file existence verified by validator).
	if err := os.WriteFile(filepath.Join(imgDir, "base.png"), []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := `
schema_version = "1.0"

[meta]
id = "community.minimal"
name = "Minimal Sprite"
version = "0.1.0"

[renderer]
type = "static_image"

[states.idle]
fallback_image = "assets/images/base.png"

[states.working]
fallback_image = "assets/images/base.png"

[states.asking]
fallback_image = "assets/images/base.png"

[states.error]
fallback_image = "assets/images/base.png"
` + extraTOML
	if err := os.WriteFile(filepath.Join(dir, "avatar.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMinimal4BackbonePackZeroOptionalFeatures(t *testing.T) {
	dir := t.TempDir()
	// Zero dialogues.toml, zero audio, zero hitboxes, zero behaviors, zero done animation!
	writeMinimalPackDir(t, dir, `
[states.celebrating]
fallback_image = "assets/images/base.png"
`)
	p, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("expected minimal 4-state backbone pack to validate cleanly, got: %v", err)
	}
	if p.HasAudio {
		t.Fatal("expected HasAudio=false for zero-audio pack")
	}
	if len(p.Config.Hitboxes) != 0 {
		t.Fatalf("expected 0 hitboxes, got %d", len(p.Config.Hitboxes))
	}
	// Optional "done" degrades smoothly to idle when absent.
	gotSt, _ := p.ResolveState(schema.StateDone, schema.StateIdle)
	if gotSt != schema.StateIdle {
		t.Fatalf("expected missing optional done state to resolve to idle, got %q", gotSt)
	}
	// Declared custom state resolves directly!
	gotCustom, _ := p.ResolveState(schema.State("celebrating"), schema.StateIdle)
	if gotCustom != schema.State("celebrating") {
		t.Fatalf("expected custom state celebrating to resolve directly, got %q", gotCustom)
	}
	// Undeclared custom state degrades cleanly to fallback backbone state!
	gotFallback, _ := p.ResolveState(schema.State("sleeping"), schema.StateWorking)
	if gotFallback != schema.StateWorking {
		t.Fatalf("expected undeclared custom state to fall back to working, got %q", gotFallback)
	}
}

func TestMissingBackboneStateRejected(t *testing.T) {
	dir := t.TempDir()
	imgDir := filepath.Join(dir, "assets", "images")
	_ = os.MkdirAll(imgDir, 0o755)
	_ = os.WriteFile(filepath.Join(imgDir, "base.png"), []byte("png"), 0o644)
	// Missing required "asking" backbone state!
	badTOML := `
[meta]
id = "bad.pack"
name = "Bad"
version = "0.1.0"
[states.idle]
fallback_image = "assets/images/base.png"
[states.working]
fallback_image = "assets/images/base.png"
[states.error]
fallback_image = "assets/images/base.png"
`
	_ = os.WriteFile(filepath.Join(dir, "avatar.toml"), []byte(badTOML), 0o644)
	_, err := LoadDir(dir)
	if err == nil || !strings.Contains(err.Error(), `"asking"`) {
		t.Fatalf("expected validation error mentioning missing backbone state asking, got: %v", err)
	}
}

func TestExtractPackAndZipSlipBlocked(t *testing.T) {
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "src")
	writeMinimalPackDir(t, srcDir, "")

	// Build a valid .aafpack ZIP.
	goodZip := filepath.Join(tmp, "minimal.aafpack")
	zf, err := os.Create(goodZip)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	for _, rel := range []string{"avatar.toml", "assets/images/base.png"} {
		w, err := zw.Create(rel)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(filepath.Join(srcDir, filepath.FromSlash(rel)))
		_, _ = w.Write(raw)
	}
	_ = zw.Close()
	_ = zf.Close()

	store := NewStore(filepath.Join(tmp, "cache"))
	p, err := store.InstallArchive(goodZip)
	if err != nil {
		t.Fatalf("InstallArchive failed: %v", err)
	}
	if store.Active() == nil || store.Active().Config.Meta.ID != "community.minimal" {
		t.Fatalf("expected installed pack to become active, got %+v", p)
	}

	// Build a malicious zip-slip .aafpack and ensure it is rejected.
	badZip := filepath.Join(tmp, "evil.aafpack")
	bf, _ := os.Create(badZip)
	bw := zip.NewWriter(bf)
	w1, _ := bw.Create("avatar.toml")
	rawToml, _ := os.ReadFile(filepath.Join(srcDir, "avatar.toml"))
	_, _ = w1.Write(rawToml)
	w2, _ := bw.Create("../../escape.txt")
	_, _ = w2.Write([]byte("pwned"))
	_ = bw.Close()
	_ = bf.Close()

	if _, err := ExtractPack(badZip, filepath.Join(tmp, "cache2")); err == nil {
		t.Fatal("expected zip-slip archive to be rejected")
	}
}

func TestExampleMinimalAvatarPackValidates(t *testing.T) {
	p, err := LoadDir(filepath.Join("..", "..", "examples", "minimal-avatar"))
	if err != nil {
		t.Fatalf("examples/minimal-avatar failed validation: %v", err)
	}
	if p.Config.Meta.ID != "example.minimal" || p.HasAudio || len(p.Config.Hitboxes) != 0 {
		t.Fatalf("unexpected minimal example metadata: %+v", p.Summary())
	}
}

func TestLocaleDialoguesAndAlphaSequenceValidation(t *testing.T) {
	tmp := t.TempDir()
	seqDir := filepath.Join(tmp, "assets", "seq", "idle")
	if err := os.MkdirAll(seqDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Minimal 1x1 transparent PNG frame
	png1x1 := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	_ = os.WriteFile(filepath.Join(seqDir, "0001.png"), png1x1, 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "avatar.toml"), []byte(`
schema_version = "1.0"
[meta]
id = "seq.test"
name = "Seq"
version = "1.0.0"
[renderer]
type = "alpha_sequence"
[states.idle]
loop = "assets/seq/idle"
[states.working]
fallback_image = "assets/seq/idle/0001.png"
[states.asking]
fallback_image = "assets/seq/idle/0001.png"
[states.error]
fallback_image = "assets/seq/idle/0001.png"
`), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "dialogues.toml"), []byte("lang = \"zh-CN\"\n[[states.done]]\ntext = \"默认完成\"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "dialogues.en.toml"), []byte("lang = \"en\"\n[[states.done]]\ntext = \"All done!\"\n"), 0o644)

	p, err := LoadDir(tmp)
	if err != nil {
		t.Fatalf("LoadDir failed for alpha_sequence + locale dialogues: %v", err)
	}
	if got := p.DialoguesForLocale("en-US").States["done"][0].Text; got != "All done!" {
		t.Fatalf("expected en-US fallback to dialogues.en.toml, got %q", got)
	}
	if got := p.DialoguesForLocale("fr-FR").States["done"][0].Text; got != "默认完成" {
		t.Fatalf("expected fr-FR fallback to dialogues.toml, got %q", got)
	}
}
