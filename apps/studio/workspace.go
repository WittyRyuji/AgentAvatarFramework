package main

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
)

// Workspace manages AAF Studio draft project directories, installed packs discovery, and exports.
type Workspace struct {
	RootDir  string // e.g. %LOCALAPPDATA%\AAF\studio
	PacksDir string // e.g. %LOCALAPPDATA%\AAF\packs (installed .aafpack files)
	CacheDir string // e.g. %LOCALAPPDATA%\AAF\cache (unpacked installed packs)
}

// ProjectSummary lists one editable draft in the Studio project switcher.
type ProjectSummary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Dir           string `json:"dir"`
	RendererType  string `json:"rendererType"`
	Valid         bool   `json:"valid"`
	BackboneReady int    `json:"backboneReady"`
	BackboneTotal int    `json:"backboneTotal"`
	UpdatedAt     string `json:"updatedAt"`
}

// InstalledSource describes an installed .aafpack archive or unpacked pack available to clone/import.
type InstalledSource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Path    string `json:"path"`
	IsZip   bool   `json:"isZip"`
}

// AssetItem represents one media file or PNG sequence folder inside a draft project's assets/ directory.
type AssetItem struct {
	Path      string   `json:"path"`             // relative forward-slash path, e.g. assets/video/idle.mp4
	Name      string   `json:"name"`             // display name
	Kind      string   `json:"kind"`             // "video" | "image" | "audio" | "sequence"
	SizeBytes int64    `json:"sizeBytes"`        // total file size
	Frames    []string `json:"frames,omitempty"` // sorted relative frame paths for sequence assets
}

// ProjectDetail carries the full editable state of a Studio draft project.
type ProjectDetail struct {
	ID              string                            `json:"id"`
	Dir             string                            `json:"dir"`
	Config          avatar.AvatarConfig               `json:"config"`
	Dialogues       avatar.DialoguesConfig            `json:"dialogues"`
	LocaleDialogues map[string]avatar.DialoguesConfig `json:"localeDialogues,omitempty"`
	Assets          []AssetItem                       `json:"assets"`
	Validation      avatar.ValidationReport           `json:"validation"`
}

func (w *Workspace) projectsDir() string {
	return filepath.Join(w.RootDir, "projects")
}

func (w *Workspace) exportsDir() string {
	return filepath.Join(w.RootDir, "exports")
}

func (w *Workspace) projectDir(id string) (string, error) {
	safe := sanitizeToken(id)
	if safe == "" {
		return "", fmt.Errorf("invalid project id %q", id)
	}
	return filepath.Join(w.projectsDir(), safe), nil
}

// ListProjects returns all Studio drafts plus installed packs available to import.
func (w *Workspace) ListProjects() ([]ProjectSummary, []InstalledSource, error) {
	_ = os.MkdirAll(w.projectsDir(), 0o755)
	entries, err := os.ReadDir(w.projectsDir())
	if err != nil {
		return nil, nil, err
	}
	projects := make([]ProjectSummary, 0, len(entries))
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		dir := filepath.Join(w.projectsDir(), ent.Name())
		cfg, _, rep, err := avatar.LoadDraftDir(dir)
		if err != nil {
			continue
		}
		info, _ := os.Stat(filepath.Join(dir, "avatar.toml"))
		mod := ""
		if info != nil {
			mod = info.ModTime().Format(time.RFC3339)
		}
		projects = append(projects, ProjectSummary{
			ID:            ent.Name(),
			Name:          cfg.Meta.Name,
			Version:       cfg.Meta.Version,
			Dir:           dir,
			RendererType:  cfg.Renderer.Type,
			Valid:         rep.Valid,
			BackboneReady: rep.BackboneReady,
			BackboneTotal: rep.BackboneTotal,
			UpdatedAt:     mod,
		})
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].UpdatedAt > projects[j].UpdatedAt })

	var installed []InstalledSource
	seen := make(map[string]bool)
	if w.PacksDir != "" {
		if ents, err := os.ReadDir(w.PacksDir); err == nil {
			for _, e := range ents {
				if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".aafpack") {
					full := filepath.Join(w.PacksDir, e.Name())
					installed = append(installed, InstalledSource{
						ID:    strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
						Name:  e.Name(),
						Path:  full,
						IsZip: true,
					})
					seen[strings.ToLower(full)] = true
				}
			}
		}
	}
	if w.CacheDir != "" {
		st := avatar.NewStore(w.CacheDir)
		for _, p := range st.List() {
			if seen[strings.ToLower(p.RootDir)] {
				continue
			}
			installed = append(installed, InstalledSource{
				ID:      p.ID,
				Name:    p.Name,
				Version: p.Version,
				Path:    p.RootDir,
				IsZip:   false,
			})
		}
	}
	return projects, installed, nil
}

// CreateProject scaffolds a brand-new valid starter draft project.
func (w *Workspace) CreateProject(id, name, author string) (*ProjectDetail, error) {
	safe := sanitizeToken(id)
	if safe == "" {
		safe = fmt.Sprintf("avatar-%d", time.Now().Unix()%100000)
	}
	dir, err := w.projectDir(safe)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, "avatar.toml")); err == nil {
		return nil, fmt.Errorf("project %q already exists", safe)
	}
	if _, err := avatar.ScaffoldDraft(dir, safe, name, author); err != nil {
		return nil, err
	}
	return w.LoadProject(safe)
}

// ImportFromPath clones an .aafpack ZIP archive or unpacked pack directory into a new editable Studio draft.
func (w *Workspace) ImportFromPath(sourcePath, newID string) (*ProjectDetail, error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("source not found: %w", err)
	}
	var srcDir string
	if info.IsDir() {
		srcDir = sourcePath
	} else {
		tmp, err := os.MkdirTemp("", "aaf-studio-import-*")
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.RemoveAll(tmp) }()
		p, err := avatar.ExtractPack(sourcePath, tmp)
		if err != nil {
			return nil, fmt.Errorf("extract .aafpack: %w", err)
		}
		srcDir = p.RootDir
	}

	cfg, _, _, err := avatar.LoadDraftDir(srcDir)
	if err != nil {
		return nil, fmt.Errorf("load source pack: %w", err)
	}
	targetID := sanitizeToken(newID)
	if targetID == "" {
		targetID = sanitizeToken(cfg.Meta.ID)
	}
	if targetID == "" {
		targetID = fmt.Sprintf("imported-%d", time.Now().Unix()%100000)
	}
	// If already exists, suffix cleanly so we never clobber an active draft.
	baseID := targetID
	for i := 2; ; i++ {
		dir, _ := w.projectDir(targetID)
		if _, err := os.Stat(filepath.Join(dir, "avatar.toml")); err != nil {
			break
		}
		targetID = fmt.Sprintf("%s-%d", baseID, i)
	}

	dstDir, err := w.projectDir(targetID)
	if err != nil {
		return nil, err
	}
	if err := copyDirRecursive(srcDir, dstDir); err != nil {
		return nil, fmt.Errorf("copy draft files: %w", err)
	}
	// Ensure standard asset subdirectories exist for drag-and-drop uploads.
	_ = os.MkdirAll(filepath.Join(dstDir, "assets", "video"), 0o755)
	_ = os.MkdirAll(filepath.Join(dstDir, "assets", "anchors"), 0o755)
	_ = os.MkdirAll(filepath.Join(dstDir, "assets", "audio"), 0o755)

	return w.LoadProject(targetID)
}

// LoadProject loads config, dialogues, locale overrides, asset list, and live validation report for project id.
func (w *Workspace) LoadProject(id string) (*ProjectDetail, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return nil, err
	}
	cfg, dlg, rep, err := avatar.LoadDraftDir(dir)
	if err != nil {
		return nil, err
	}
	locDlgs, _ := avatar.LoadLocaleDialogues(dir)
	assets := scanProjectAssets(dir)
	return &ProjectDetail{
		ID:              sanitizeToken(id),
		Dir:             dir,
		Config:          cfg,
		Dialogues:       dlg,
		LocaleDialogues: locDlgs,
		Assets:          assets,
		Validation:      rep,
	}, nil
}

// SaveProject saves avatar.toml, dialogues.toml, and optional dialogues.<lang>.toml overrides.
func (w *Workspace) SaveProject(id string, cfg avatar.AvatarConfig, dlg avatar.DialoguesConfig, locales map[string]avatar.DialoguesConfig) (*ProjectDetail, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return nil, err
	}
	if err := avatar.SaveDir(dir, cfg, dlg); err != nil {
		return nil, err
	}
	if err := avatar.SaveLocaleDialogues(dir, locales); err != nil {
		return nil, err
	}
	return w.LoadProject(id)
}

// SaveAsset saves an uploaded media stream into assets/{video,anchors,audio}/<safeName>
// and returns the relative pack path (forward slashes) plus AssetItem metadata.
func (w *Workspace) SaveAsset(id, origFilename string, r io.Reader) (AssetItem, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return AssetItem{}, err
	}
	ext := strings.ToLower(filepath.Ext(origFilename))
	var sub, kind string
	switch ext {
	case ".mp4", ".webm", ".mov":
		sub, kind = "video", "video"
	case ".png", ".jpg", ".jpeg", ".webp":
		sub, kind = "anchors", "image"
	case ".wav", ".mp3", ".ogg":
		sub, kind = "audio", "audio"
	default:
		return AssetItem{}, fmt.Errorf("unsupported media extension %q (allowed: mp4, webm, png, jpg, webp, wav, mp3, ogg)", ext)
	}

	base := sanitizeFilename(strings.TrimSuffix(filepath.Base(origFilename), filepath.Ext(origFilename)))
	if base == "" {
		base = fmt.Sprintf("asset_%d", time.Now().Unix()%100000)
	}
	finalName := base + ext
	targetDir := filepath.Join(dir, "assets", sub)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return AssetItem{}, err
	}
	full := filepath.Join(targetDir, finalName)
	f, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return AssetItem{}, err
	}
	n, copyErr := io.Copy(f, io.LimitReader(r, 128<<20))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(full)
		return AssetItem{}, copyErr
	}
	if closeErr != nil {
		return AssetItem{}, closeErr
	}
	rel := filepath.ToSlash(filepath.Join("assets", sub, finalName))
	return AssetItem{
		Path:      rel,
		Name:      finalName,
		Kind:      kind,
		SizeBytes: n,
	}, nil
}

// SaveSequence stores uploaded PNG/JPG frames sequentially under assets/seq/<seqName>/.
func (w *Workspace) SaveSequence(id, seqName string, headers []*multipart.FileHeader) (AssetItem, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return AssetItem{}, err
	}
	safeSeq := sanitizeFilename(seqName)
	if safeSeq == "" {
		safeSeq = fmt.Sprintf("seq_%d", time.Now().Unix()%100000)
	}
	targetDir := filepath.Join(dir, "assets", "seq", safeSeq)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return AssetItem{}, err
	}
	var totalBytes int64
	var frames []string
	idx := 0
	for _, hdr := range headers {
		ext := strings.ToLower(filepath.Ext(hdr.Filename))
		if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
			continue
		}
		src, err := hdr.Open()
		if err != nil {
			return AssetItem{}, err
		}
		idx++
		fname := fmt.Sprintf("%04d_%s%s", idx, sanitizeFilename(strings.TrimSuffix(filepath.Base(hdr.Filename), ext)), ext)
		full := filepath.Join(targetDir, fname)
		dst, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = src.Close()
			return AssetItem{}, err
		}
		n, copyErr := io.Copy(dst, io.LimitReader(src, 32<<20))
		_ = src.Close()
		_ = dst.Close()
		if copyErr != nil {
			return AssetItem{}, copyErr
		}
		totalBytes += n
		frames = append(frames, filepath.ToSlash(filepath.Join("assets", "seq", safeSeq, fname)))
	}
	if len(frames) == 0 {
		_ = os.RemoveAll(targetDir)
		return AssetItem{}, fmt.Errorf("no valid PNG/JPG/WebP sequence frames uploaded")
	}
	sort.Strings(frames)
	return AssetItem{
		Path:      filepath.ToSlash(filepath.Join("assets", "seq", safeSeq)),
		Name:      fmt.Sprintf("%s (%d frames)", safeSeq, len(frames)),
		Kind:      "sequence",
		SizeBytes: totalBytes,
		Frames:    frames,
	}, nil
}

// ResolveFile safely resolves a relative file inside a project directory for HTTP serving.
func (w *Workspace) ResolveFile(id, rel string) (string, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return "", err
	}
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimPrefix(rel, "/")))
	if filepath.IsAbs(cleaned) || cleaned == "." || strings.HasPrefix(cleaned, "..") {
		return "", fmt.Errorf("invalid asset path")
	}
	absDir, _ := filepath.Abs(dir)
	absFull, _ := filepath.Abs(filepath.Join(absDir, cleaned))
	if !strings.HasPrefix(strings.ToLower(absFull), strings.ToLower(absDir+string(os.PathSeparator))) {
		return "", fmt.Errorf("path escapes project root")
	}
	st, err := os.Stat(absFull)
	if err != nil || st.IsDir() {
		return "", fmt.Errorf("file not found")
	}
	return absFull, nil
}

// DeleteAsset removes one uploaded media asset or alpha_sequence directory inside assets/.
func (w *Workspace) DeleteAsset(id, rel string) error {
	dir, err := w.projectDir(id)
	if err != nil {
		return err
	}
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimPrefix(rel, "/")))
	if filepath.IsAbs(cleaned) || cleaned == "." || strings.HasPrefix(cleaned, "..") {
		return fmt.Errorf("invalid asset path")
	}
	absDir, _ := filepath.Abs(dir)
	absFull, _ := filepath.Abs(filepath.Join(absDir, cleaned))
	assetsRoot, _ := filepath.Abs(filepath.Join(dir, "assets"))
	if !strings.HasPrefix(strings.ToLower(absFull), strings.ToLower(assetsRoot+string(os.PathSeparator))) {
		return fmt.Errorf("can only delete files inside assets/")
	}
	st, err := os.Stat(absFull)
	if err != nil {
		return fmt.Errorf("asset not found")
	}
	if st.IsDir() {
		if strings.HasPrefix(filepath.ToSlash(cleaned), "assets/seq/") {
			return os.RemoveAll(absFull)
		}
		return fmt.Errorf("cannot delete top-level asset folder")
	}
	return os.Remove(absFull)
}

// DeleteProject deletes a Studio draft workspace directory.
func (w *Workspace) DeleteProject(id string) error {
	dir, err := w.projectDir(id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "avatar.toml")); err != nil {
		return fmt.Errorf("project %q not found", id)
	}
	return os.RemoveAll(dir)
}

// ExportPack validates and builds a deterministic .aafpack archive into Studio's exports directory.
func (w *Workspace) ExportPack(id string) (*avatar.Pack, string, int64, error) {
	dir, err := w.projectDir(id)
	if err != nil {
		return nil, "", 0, err
	}
	cfg, _, _, err := avatar.LoadDraftDir(dir)
	if err != nil {
		return nil, "", 0, err
	}
	safeID := sanitizeToken(cfg.Meta.ID)
	if safeID == "" {
		safeID = sanitizeToken(id)
	}
	safeVer := sanitizeToken(cfg.Meta.Version)
	if safeVer == "" {
		safeVer = "1.0.0"
	}
	if err := os.MkdirAll(w.exportsDir(), 0o755); err != nil {
		return nil, "", 0, err
	}
	outName := fmt.Sprintf("%s-%s.aafpack", safeID, safeVer)
	outPath := filepath.Join(w.exportsDir(), outName)
	pack, sz, err := avatar.BuildPack(dir, outPath)
	if err != nil {
		return nil, "", 0, err
	}
	return pack, outPath, sz, nil
}

func scanProjectAssets(dir string) []AssetItem {
	var out []AssetItem
	seqRoot := filepath.Join(dir, "assets", "seq")
	if seqEnts, err := os.ReadDir(seqRoot); err == nil {
		for _, se := range seqEnts {
			if !se.IsDir() {
				continue
			}
			seqDir := filepath.Join(seqRoot, se.Name())
			framesEnts, err := os.ReadDir(seqDir)
			if err != nil {
				continue
			}
			var frames []string
			var totalSz int64
			for _, fe := range framesEnts {
				if fe.IsDir() {
					continue
				}
				ext := strings.ToLower(filepath.Ext(fe.Name()))
				if ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" {
					frames = append(frames, filepath.ToSlash(filepath.Join("assets", "seq", se.Name(), fe.Name())))
					if info, _ := fe.Info(); info != nil {
						totalSz += info.Size()
					}
				}
			}
			if len(frames) > 0 {
				sort.Strings(frames)
				out = append(out, AssetItem{
					Path:      filepath.ToSlash(filepath.Join("assets", "seq", se.Name())),
					Name:      fmt.Sprintf("%s (%d frames)", se.Name(), len(frames)),
					Kind:      "sequence",
					SizeBytes: totalSz,
					Frames:    frames,
				})
			}
		}
	}

	assetsRoot := filepath.Join(dir, "assets")
	_ = filepath.WalkDir(assetsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.EqualFold(path, seqRoot) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		var kind string
		switch ext {
		case ".mp4", ".webm", ".mov":
			kind = "video"
		case ".png", ".jpg", ".jpeg", ".webp":
			kind = "image"
		case ".wav", ".mp3", ".ogg":
			kind = "audio"
		default:
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil
		}
		info, _ := d.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		out = append(out, AssetItem{
			Path:      filepath.ToSlash(rel),
			Name:      d.Name(),
			Kind:      kind,
			SizeBytes: sz,
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Path < out[j].Path
	})
	return out
}

func copyDirRecursive(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

func sanitizeToken(raw string) string {
	s := strings.TrimSpace(raw)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), ".")
	if strings.Contains(out, "..") {
		return ""
	}
	return out
}

func sanitizeFilename(raw string) string {
	s := strings.TrimSpace(raw)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' {
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_")
}
