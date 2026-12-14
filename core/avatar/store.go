package avatar

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// Store manages installed .aafpack directories under a cache root and supports zero-restart
// hot-swapping as well as live Studio draft previewing.
type Store struct {
	mu       sync.RWMutex
	rootDir  string
	packs    map[string]*Pack // keyed by meta.id
	activeID string
	preview  *Pack
}

// NewStore creates a Pack Store scanning rootDir (<root>/<id>/<version>/avatar.toml or <root>/<name>/avatar.toml).
func NewStore(rootDir string) *Store {
	s := &Store{
		rootDir: rootDir,
		packs:   make(map[string]*Pack),
	}
	_ = s.Scan()
	return s
}

// Scan discovers and validates all unpacked avatar packs beneath rootDir.
func (s *Store) Scan() error {
	if s.rootDir == "" {
		return nil
	}
	if _, err := os.Stat(s.rootDir); err != nil {
		return nil
	}
	found := make(map[string]*Pack)
	_ = filepath.WalkDir(s.rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "avatar.toml" {
			return nil
		}
		packDir := filepath.Dir(path)
		p, loadErr := LoadDir(packDir)
		if loadErr == nil {
			found[p.Config.Meta.ID] = p
		}
		return nil
	})
	s.mu.Lock()
	s.packs = found
	if s.activeID != "" {
		if _, ok := s.packs[s.activeID]; !ok {
			s.activeID = ""
		}
	}
	if s.activeID == "" {
		for id := range s.packs {
			s.activeID = id
			break
		}
	}
	s.mu.Unlock()
	return nil
}

// InstallArchive unpacks an .aafpack archive into the store and registers it immediately.
func (s *Store) InstallArchive(archivePath string) (*Pack, error) {
	p, err := ExtractPack(archivePath, s.rootDir)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.packs[p.Config.Meta.ID] = p
	if s.activeID == "" {
		s.activeID = p.Config.Meta.ID
	}
	s.mu.Unlock()
	return p, nil
}

// RegisterDir validates and registers an existing unpacked pack directory.
func (s *Store) RegisterDir(dir string) (*Pack, error) {
	p, err := LoadDir(dir)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.packs[p.Config.Meta.ID] = p
	if s.activeID == "" {
		s.activeID = p.Config.Meta.ID
	}
	s.mu.Unlock()
	return p, nil
}

// List returns sorted summaries of all registered avatar packs.
func (s *Store) List() []PackSummary {
	s.mu.RLock()
	out := make([]PackSummary, 0, len(s.packs))
	for _, p := range s.packs {
		out = append(out, p.Summary())
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Active returns the currently active pack (or preview pack if Studio preview is mounted).
func (s *Store) Active() *Pack {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.preview != nil {
		return s.preview
	}
	return s.packs[s.activeID]
}

// Activate hot-switches the active avatar pack by meta.id and clears any Studio preview override.
func (s *Store) Activate(id string) (*Pack, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.packs[id]
	if !ok {
		return nil, fmt.Errorf("avatar pack %q not installed", id)
	}
	s.activeID = id
	s.preview = nil
	return p, nil
}

// PreviewDir validates and mounts an unpacked Studio draft directory without mutating installed packs.
func (s *Store) PreviewDir(draftDir string) (*Pack, error) {
	p, err := LoadDir(draftDir)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.preview = p
	s.mu.Unlock()
	return p, nil
}

// ClearPreview restores the regular active pack after Studio preview finishes.
func (s *Store) ClearPreview() {
	s.mu.Lock()
	s.preview = nil
	s.mu.Unlock()
}
