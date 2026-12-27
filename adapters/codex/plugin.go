package codex

import (
	"embed"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:plugin
var pluginFiles embed.FS

// WritePluginBundle exports an installable Codex marketplace with one AAF plugin.
// It never edits Codex's user hooks, notify, or trust settings.
func WritePluginBundle(outDir, aafBinPath string) ([]string, error) {
	var written []string
	err := fs.WalkDir(pluginFiles, "plugin", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel("plugin", path)
		if err != nil {
			return err
		}
		dst := filepath.Join(outDir, "aaf-codex", rel)
		raw, err := pluginFiles.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return err
		}
		written = append(written, dst)
		return nil
	})
	if err != nil {
		return written, err
	}
	settings, err := json.MarshalIndent(map[string]string{"aafBinary": aafBinPath}, "", "  ")
	if err != nil {
		return written, err
	}
	marketplace := []byte(`{
  "name": "agent-avatar-framework",
  "interface": { "displayName": "Agent Avatar Framework" },
  "plugins": [{
    "name": "aaf-codex",
    "source": { "source": "local", "path": "./aaf-codex" },
    "policy": { "installation": "AVAILABLE", "authentication": "ON_INSTALL" },
    "category": "Developer Tools"
  }]
}
`)
	for _, file := range []struct {
		path string
		data []byte
	}{
		{filepath.Join(outDir, "aaf-codex", "settings.json"), append(settings, '\n')},
		{filepath.Join(outDir, ".agents", "plugins", "marketplace.json"), marketplace},
	} {
		if err := os.MkdirAll(filepath.Dir(file.path), 0o755); err != nil {
			return written, err
		}
		if err := os.WriteFile(file.path, file.data, 0o644); err != nil {
			return written, err
		}
		written = append(written, file.path)
	}
	return written, nil
}
