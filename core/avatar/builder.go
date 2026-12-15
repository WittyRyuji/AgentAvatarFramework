package avatar

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

//go:embed iris_silhouette.png
var irisSilhouettePNG []byte

// ValidationItem describes a single structured validation error or warning for AAF Studio and CLI.
type ValidationItem struct {
	Field    string `json:"field"`
	Severity string `json:"severity"` // "error" | "warning"
	Message  string `json:"message"`
}

// ValidationReport summarizes pack completeness for live Studio badges and CLI diagnostics.
type ValidationReport struct {
	Valid         bool             `json:"valid"`
	BackboneReady int              `json:"backboneReady"`
	BackboneTotal int              `json:"backboneTotal"`
	Errors        []ValidationItem `json:"errors,omitempty"`
	Warnings      []ValidationItem `json:"warnings,omitempty"`
}

// LoadDraftDir parses avatar.toml and optional dialogues.toml even if the draft is incomplete,
// returning structured ValidationReport items instead of failing on missing backbone slots.
func LoadDraftDir(rootDir string) (AvatarConfig, DialoguesConfig, ValidationReport, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return AvatarConfig{}, DialoguesConfig{}, ValidationReport{}, fmt.Errorf("resolve draft dir: %w", err)
	}
	var cfg AvatarConfig
	cfgPath := filepath.Join(absRoot, "avatar.toml")
	if _, err := toml.DecodeFile(cfgPath, &cfg); err != nil {
		return AvatarConfig{}, DialoguesConfig{}, ValidationReport{}, fmt.Errorf("parse avatar.toml: %w", err)
	}
	applyDefaults(&cfg)
	if cfg.States == nil {
		cfg.States = make(map[string]StateSlot)
	}

	var dlg DialoguesConfig
	dlgPath := filepath.Join(absRoot, "dialogues.toml")
	if _, err := os.Stat(dlgPath); err == nil {
		if _, err := toml.DecodeFile(dlgPath, &dlg); err != nil {
			return AvatarConfig{}, DialoguesConfig{}, ValidationReport{}, fmt.Errorf("parse dialogues.toml: %w", err)
		}
	}
	report := ValidateDraft(absRoot, cfg, dlg)
	return cfg, dlg, report, nil
}

// ValidateDraft checks an in-progress avatar pack directory and returns structured errors/warnings.
func ValidateDraft(rootDir string, cfg AvatarConfig, dlg DialoguesConfig) ValidationReport {
	rep := ValidationReport{
		BackboneTotal: len(schema.BackboneStates),
	}
	addErr := func(field, msg string) {
		rep.Errors = append(rep.Errors, ValidationItem{Field: field, Severity: "error", Message: msg})
	}
	addWarn := func(field, msg string) {
		rep.Warnings = append(rep.Warnings, ValidationItem{Field: field, Severity: "warning", Message: msg})
	}

	if strings.TrimSpace(cfg.Meta.ID) == "" {
		addErr("meta.id", "meta.id 不能为空（建议小写字母、数字和连字符）")
	} else if sanitizeFolderToken(cfg.Meta.ID) == "" {
		addErr("meta.id", "meta.id 只能包含字母、数字、点号、下划线或连字符")
	}
	if strings.TrimSpace(cfg.Meta.Name) == "" {
		addErr("meta.name", "meta.name 不能为空")
	}
	if strings.TrimSpace(cfg.Meta.Version) == "" {
		addErr("meta.version", "meta.version 不能为空（例如 1.0.0）")
	}

	allowSeqDir := strings.EqualFold(cfg.Renderer.Type, "alpha_sequence")
	checkRel := func(field, rel string, allowDir bool) bool {
		rel = strings.TrimSpace(rel)
		if rel == "" {
			return true
		}
		if _, err := resolvePackAssetOptDir(rootDir, rel, allowDir); err != nil {
			addErr(field, err.Error())
			return false
		}
		return true
	}
	checkClip := func(field string, c *ClipRef) {
		if c != nil && !c.IsEmpty() {
			checkRel(field, c.Src, allowSeqDir)
		}
	}

	for _, req := range schema.BackboneStates {
		slot, ok := cfg.States[string(req)]
		if ok && slot.IsEnabled() && slot.HasMedia() {
			rep.BackboneReady++
		} else {
			addErr("states."+string(req), fmt.Sprintf("核心骨架态 %q 必须启用并配置至少一个视频或静图", req))
		}
	}

	for name, slot := range cfg.States {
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

	if st := cfg.Behaviors.Stroll; st != nil && (st.Enabled == nil || *st.Enabled) {
		checkClip("behaviors.stroll.walk", st.Walk)
		checkClip("behaviors.stroll.stop", st.Stop)
	}
	if pk := cfg.Behaviors.Peek; pk != nil && (pk.Enabled == nil || *pk.Enabled) {
		for i, m := range pk.SideMoods {
			checkClip(fmt.Sprintf("behaviors.peek.side_moods[%d]", i), &m)
		}
		checkClip("behaviors.peek.window_top", pk.WindowTop)
		checkClip("behaviors.peek.bottom", pk.Bottom)
	}

	seenHB := make(map[string]bool)
	for i, hb := range cfg.Hitboxes {
		prefix := fmt.Sprintf("hitboxes[%d]", i)
		id := strings.TrimSpace(hb.ID)
		if id == "" {
			addErr(prefix+".id", "热区 id 不能为空")
		} else if seenHB[id] {
			addWarn(prefix+".id", fmt.Sprintf("存在重复热区 id %q", id))
		} else {
			seenHB[id] = true
		}
		switch strings.ToLower(strings.TrimSpace(hb.Shape)) {
		case "", "rect":
			if len(hb.UV) != 4 {
				addErr(prefix+".uv", "矩形热区 uv 需要 4 个归一化坐标 [u0, v0, u1, v1]")
			} else if hb.UV[2] <= hb.UV[0] || hb.UV[3] <= hb.UV[1] {
				addWarn(prefix+".uv", "热区宽高应大于 0（u1 > u0 且 v1 > v0）")
			}
		case "polygon":
			if len(hb.Points) < 3 {
				addErr(prefix+".points", "多边形热区至少需要 3 个顶点")
			}
		default:
			addErr(prefix+".shape", fmt.Sprintf("不支持的热区形状 %q", hb.Shape))
		}
		checkClip(prefix+".clip", hb.Clip)
	}

	checkDialogueList := func(prefix string, list []DialogueEntry) {
		for i, d := range list {
			checkRel(fmt.Sprintf("%s[%d].audio", prefix, i), d.Audio, false)
			checkRel(fmt.Sprintf("%s[%d].sub_audio", prefix, i), d.SubAudio, false)
		}
	}
	for st, list := range dlg.States {
		checkDialogueList("dialogues.states."+st, list)
	}
	for zone, list := range dlg.Touch {
		checkDialogueList("dialogues.touch."+zone, list)
	}
	checkDialogueList("dialogues.working_thoughts", dlg.WorkingThoughts)

	if len(dlg.States) == 0 && len(dlg.Touch) == 0 && len(dlg.WorkingThoughts) == 0 {
		addWarn("dialogues", "尚未配置任何台词（纯静音角色包完全合法，可按需在台词面板补充）")
	}

	rep.Valid = len(rep.Errors) == 0
	return rep
}

// SaveDir atomically serializes AvatarConfig (avatar.toml) and optional DialoguesConfig (dialogues.toml)
// into dir using clean UTF-8 (no BOM).
func SaveDir(dir string, cfg AvatarConfig, dlg DialoguesConfig) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir pack dir: %w", err)
	}
	applyDefaults(&cfg)
	if cfg.SchemaVersion == "" {
		cfg.SchemaVersion = CurrentSchemaVersion
	}

	var cfgBuf bytes.Buffer
	if err := toml.NewEncoder(&cfgBuf).Encode(cfg); err != nil {
		return fmt.Errorf("encode avatar.toml: %w", err)
	}
	if err := atomicWriteFile(filepath.Join(dir, "avatar.toml"), cfgBuf.Bytes()); err != nil {
		return err
	}

	hasDialogues := dlg.Lang != "" || dlg.SubProbability > 0 || len(dlg.States) > 0 || len(dlg.Touch) > 0 || len(dlg.WorkingThoughts) > 0
	dlgPath := filepath.Join(dir, "dialogues.toml")
	if hasDialogues {
		var dlgBuf bytes.Buffer
		if err := toml.NewEncoder(&dlgBuf).Encode(dlg); err != nil {
			return fmt.Errorf("encode dialogues.toml: %w", err)
		}
		if err := atomicWriteFile(dlgPath, dlgBuf.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

// SaveLocaleDialogues atomically writes/updates optional dialogues.<lang>.toml override manifests
// and removes any stale dialogues.<lang>.toml no longer present in locales.
func SaveLocaleDialogues(dir string, locales map[string]DialoguesConfig) error {
	if locales == nil {
		return nil
	}
	want := make(map[string]DialoguesConfig, len(locales))
	for rawTag, d := range locales {
		tag := normalizeLocaleTag(rawTag)
		if tag == "" || strings.Contains(tag, "/") || strings.Contains(tag, `\`) || strings.Contains(tag, "..") {
			continue
		}
		if d.Lang == "" {
			d.Lang = tag
		}
		want[tag] = d
		var buf bytes.Buffer
		if err := toml.NewEncoder(&buf).Encode(d); err != nil {
			return fmt.Errorf("encode dialogues.%s.toml: %w", tag, err)
		}
		if err := atomicWriteFile(filepath.Join(dir, "dialogues."+tag+".toml"), buf.Bytes()); err != nil {
			return err
		}
	}
	ents, err := os.ReadDir(dir)
	if err == nil {
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			lower := strings.ToLower(e.Name())
			if strings.HasPrefix(lower, "dialogues.") && strings.HasSuffix(lower, ".toml") && lower != "dialogues.toml" {
				tag := normalizeLocaleTag(e.Name()[len("dialogues.") : len(e.Name())-len(".toml")])
				if _, keep := want[tag]; !keep {
					_ = os.Remove(filepath.Join(dir, e.Name()))
				}
			}
		}
	}
	return nil
}

// BuildPack strictly validates srcDir via LoadDir and packages it deterministically into a
// standard .aafpack ZIP archive at outZipPath, returning the validated Pack and archive byte size.
func BuildPack(srcDir, outZipPath string) (*Pack, int64, error) {
	pack, err := LoadDir(srcDir)
	if err != nil {
		return nil, 0, err
	}
	absSrc, err := filepath.Abs(srcDir)
	if err != nil {
		return nil, 0, err
	}
	if err := os.MkdirAll(filepath.Dir(outZipPath), 0o755); err != nil {
		return nil, 0, fmt.Errorf("create output dir: %w", err)
	}

	var files []string
	err = filepath.WalkDir(absSrc, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			// Skip hidden VCS/editor directories.
			if path != absSrc && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(absSrc, path)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if slash == "avatar.toml" || slash == "dialogues.toml" || slash == "preview.png" ||
			slash == "README.md" || strings.HasPrefix(slash, "assets/") ||
			(strings.HasPrefix(slash, "dialogues.") && strings.HasSuffix(slash, ".toml")) {
			files = append(files, slash)
		}
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("scan pack directory: %w", err)
	}
	sort.Strings(files)

	tmpZip := outZipPath + ".tmp"
	outFile, err := os.OpenFile(tmpZip, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, 0, fmt.Errorf("create archive: %w", err)
	}
	zw := zip.NewWriter(outFile)

	for _, rel := range files {
		full := filepath.Join(absSrc, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			_ = os.Remove(tmpZip)
			return nil, 0, err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			_ = os.Remove(tmpZip)
			return nil, 0, err
		}
		hdr.Name = rel
		ext := strings.ToLower(filepath.Ext(rel))
		switch ext {
		case ".mp4", ".webm", ".png", ".jpg", ".jpeg", ".webp", ".mp3", ".ogg":
			hdr.Method = zip.Store // already compressed; avoids wasting CPU and speeds up packaging
		default:
			hdr.Method = zip.Deflate
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			_ = os.Remove(tmpZip)
			return nil, 0, err
		}
		f, err := os.Open(full)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			_ = os.Remove(tmpZip)
			return nil, 0, err
		}
		_, copyErr := io.Copy(w, f)
		_ = f.Close()
		if copyErr != nil {
			_ = zw.Close()
			_ = outFile.Close()
			_ = os.Remove(tmpZip)
			return nil, 0, copyErr
		}
	}

	if err := zw.Close(); err != nil {
		_ = outFile.Close()
		_ = os.Remove(tmpZip)
		return nil, 0, err
	}
	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpZip)
		return nil, 0, err
	}
	if err := os.Rename(tmpZip, outZipPath); err != nil {
		_ = os.Remove(tmpZip)
		return nil, 0, err
	}
	st, err := os.Stat(outZipPath)
	if err != nil {
		return pack, 0, nil
	}
	return pack, st.Size(), nil
}

// ScaffoldDraft initializes a clean, immediately valid starter draft directory with 4 soft
// transparent PNG sprites for the 4 required backbone states (idle, working, asking, error).
func ScaffoldDraft(dir, id, name, author string) (*Pack, error) {
	safeID := sanitizeFolderToken(id)
	if safeID == "" {
		safeID = "my-avatar"
	}
	if strings.TrimSpace(name) == "" {
		name = safeID
	}
	if strings.TrimSpace(author) == "" {
		author = "Creator"
	}
	anchorsDir := filepath.Join(dir, "assets", "anchors")
	if err := os.MkdirAll(anchorsDir, 0o755); err != nil {
		return nil, err
	}
	_ = os.MkdirAll(filepath.Join(dir, "assets", "video"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "assets", "audio"), 0o755)

	sprites := []struct {
		state string
		file  string
		col   color.NRGBA
		eye   color.NRGBA
	}{
		{"idle", "idle.png", color.NRGBA{122, 128, 138, 225}, color.NRGBA{122, 128, 138, 225}},
		{"working", "working.png", color.NRGBA{114, 126, 140, 225}, color.NRGBA{114, 126, 140, 225}},
		{"asking", "asking.png", color.NRGBA{128, 128, 138, 225}, color.NRGBA{128, 128, 138, 225}},
		{"error", "error.png", color.NRGBA{138, 122, 128, 225}, color.NRGBA{138, 122, 128, 225}},
	}
	for _, sp := range sprites {
		if err := writeStarterAvatarPNG(filepath.Join(anchorsDir, sp.file), sp.col, sp.eye); err != nil {
			return nil, err
		}
	}
	_ = writeStarterAvatarPNG(filepath.Join(dir, "preview.png"), sprites[0].col, sprites[0].eye)

	rim := 0.14
	cfg := AvatarConfig{
		SchemaVersion: CurrentSchemaVersion,
		Meta: MetaConfig{
			ID:         safeID,
			Name:       name,
			Version:    "1.0.0",
			Author:     author,
			License:    "MIT",
			MinRuntime: "0.2.0",
			DefaultNames: map[string]string{
				"self": name,
				"user": "User",
			},
		},
		Canvas: CanvasConfig{
			Width:  240,
			Height: 430,
			Presets: map[string][]int{
				"s": {190, 340},
				"m": {240, 430},
				"l": {300, 535},
			},
		},
		Renderer: RendererConfig{
			Type:          "static_image",
			ChromaColor:   "#00FF00",
			Similarity:    0.36,
			Smoothness:    0.10,
			SpillSuppress: 0.95,
		},
		States: map[string]StateSlot{
			"idle":    {FallbackImage: "assets/anchors/idle.png"},
			"working": {FallbackImage: "assets/anchors/working.png"},
			"asking":  {FallbackImage: "assets/anchors/asking.png"},
			"error":   {FallbackImage: "assets/anchors/error.png"},
		},
		Anchors: AnchorsConfig{
			WindowTopLedge: 0.399,
			WindowTopHead:  0.285,
			TaskbarOffset:  0.936,
			SideInset:      0.070,
		},
		MultiAgent: MultiAgentConfig{
			Style:            "fairy_glow",
			MaxWisps:         8,
			BreathPeriodSec:  []float64{4.5, 6.5},
			RimLightStrength: &rim,
			TrailLength:      8,
			Colors: map[string]string{
				"working": "#8AE8FF",
				"done":    "#8CF5CB",
				"asking":  "#D8BAFF",
				"error":   "#FF9CB2",
			},
		},
	}
	dlg := DialoguesConfig{
		Lang:           "zh-CN",
		SubProbability: 0.10,
		States: map[string][]DialogueEntry{
			"done":   {{Text: "任务已完成，%User%可以查看结果啦。"}},
			"asking": {{Text: "这一步需要%User%确认一下。"}},
			"error":  {{Text: "遇到了一点异常，%Self%先停下来等你看看。"}},
		},
		WorkingThoughts: []DialogueEntry{
			{Text: "正在专注处理中……"},
		},
	}
	if err := SaveDir(dir, cfg, dlg); err != nil {
		return nil, err
	}
	return LoadDir(dir)
}

func writeStarterAvatarPNG(path string, bodyCol, _ color.NRGBA) error {
	srcImg, err := png.Decode(bytes.NewReader(irisSilhouettePNG))
	if err != nil {
		return err
	}
	b := srcImg.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := srcImg.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			// Flat silhouette without internal facial/clothing detail: preserve only clean alpha contour.
			alpha := uint8(uint32(a>>8) * uint32(bodyCol.A) / 255)
			if alpha == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{
				R: bodyCol.R,
				G: bodyCol.G,
				B: bodyCol.B,
				A: alpha,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return png.Encode(f, out)
}

func atomicWriteFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
