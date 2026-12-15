// Package stage implements the platform-independent AAF avatar stage controller:
// data-driven AnimGraph transitions, TOML hitbox evaluation (rect + polygon),
// non-repeating dialogue/audio scheduling, roam_idle home preservation, and runtime config.toml persistence.
package stage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// RuntimeConfig persists user preferences in %LOCALAPPDATA%\AAF\config.toml.
type RuntimeConfig struct {
	ActivePackID  string `toml:"active_pack_id"`
	HasHome       bool   `toml:"has_home"`
	HomeX         int    `toml:"home_x"`
	HomeY         int    `toml:"home_y"`
	Width         int    `toml:"width"`
	Height        int    `toml:"height"`
	AudioVolume   int    `toml:"audio_volume"` // 0..100
	StrollEnabled bool   `toml:"stroll_enabled"`
	Pinned        bool   `toml:"pinned"`
	IdleFrequency string `toml:"idle_frequency"` // quiet | relaxed | normal | lively
	SelfName      string `toml:"self_name"`
	UserName      string `toml:"user_name"`
	Language      string `toml:"language"`
	DebugNoAuth           bool              `toml:"debug_no_auth"`
	PowerSaverFPS         bool              `toml:"power_saver_fps"`
	PeekSideOffsetPx      int               `toml:"peek_side_offset_px"`       // Mirrored px (+ tucks deeper into edge: right +px / left -px; - pulls inward)
	PeekWindowTopOffsetPx int               `toml:"peek_window_top_offset_px"` // Vertical px (+ moves down onto window top, - moves up)
	PeekTaskbarOffsetPx   int               `toml:"peek_taskbar_offset_px"`    // Vertical px (+ moves down onto taskbar, - moves up)
	PackSizes             map[string][2]int `toml:"pack_sizes,omitempty"`      // Per-pack memorized [width, height] logical size
}

// DefaultRuntimeConfig returns sane out-of-the-box defaults.
func DefaultRuntimeConfig() RuntimeConfig {
	return RuntimeConfig{
		Width:         240,
		Height:        430,
		AudioVolume:   85,
		StrollEnabled: true,
		Pinned:        true,
		IdleFrequency: "relaxed",
		SelfName:      "",
		UserName:      "",
		DebugNoAuth:   false,
		PowerSaverFPS: false,
	}
}

// DefaultConfigPath resolves %LOCALAPPDATA%\AAF\config.toml (or OS config dir fallback).
func DefaultConfigPath() string {
	if base := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); base != "" {
		return filepath.Join(base, "AAF", "config.toml")
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "AAF", "config.toml")
	}
	return filepath.Join(".", ".aaf", "config.toml")
}

// DefaultPacksDir resolves %LOCALAPPDATA%\AAF\packs.
func DefaultPacksDir() string {
	return filepath.Join(filepath.Dir(DefaultConfigPath()), "packs")
}

// LoadRuntimeConfig reads config.toml if present, returning defaults otherwise.
func LoadRuntimeConfig(path string) RuntimeConfig {
	cfg := DefaultRuntimeConfig()
	if strings.TrimSpace(path) == "" {
		return cfg
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	var loaded RuntimeConfig
	if _, err := toml.Decode(string(raw), &loaded); err != nil {
		return cfg
	}
	if loaded.Width >= 120 && loaded.Width <= 960 && loaded.Height >= 180 && loaded.Height <= 1080 {
		cfg.Width, cfg.Height = loaded.Width, loaded.Height
	}
	if len(loaded.PackSizes) > 0 {
		cfg.PackSizes = make(map[string][2]int, len(loaded.PackSizes))
		for id, sz := range loaded.PackSizes {
			k := strings.TrimSpace(id)
			if k != "" && sz[0] >= 120 && sz[0] <= 960 && sz[1] >= 180 && sz[1] <= 1080 {
				cfg.PackSizes[k] = sz
			}
		}
	}
	cfg.ActivePackID = strings.TrimSpace(loaded.ActivePackID)
	cfg.HasHome = loaded.HasHome
	cfg.HomeX = loaded.HomeX
	cfg.HomeY = loaded.HomeY
	cfg.AudioVolume = clampInt(loaded.AudioVolume, 0, 100)
	cfg.StrollEnabled = loaded.StrollEnabled
	cfg.Pinned = loaded.Pinned
	if isValidIdleFrequency(loaded.IdleFrequency) {
		cfg.IdleFrequency = loaded.IdleFrequency
	}
	cfg.SelfName = strings.TrimSpace(loaded.SelfName)
	cfg.UserName = strings.TrimSpace(loaded.UserName)
	cfg.Language = strings.TrimSpace(loaded.Language)
	cfg.DebugNoAuth = loaded.DebugNoAuth
	cfg.PowerSaverFPS = loaded.PowerSaverFPS
	cfg.PeekSideOffsetPx = ClampPeekOffsetPx(loaded.PeekSideOffsetPx)
	cfg.PeekWindowTopOffsetPx = ClampPeekOffsetPx(loaded.PeekWindowTopOffsetPx)
	cfg.PeekTaskbarOffsetPx = ClampPeekOffsetPx(loaded.PeekTaskbarOffsetPx)
	return cfg
}

// ClampPeekOffsetPx bounds user-configured pixel fine-tuning offsets to a safe range.
func ClampPeekOffsetPx(v int) int {
	return clampInt(v, -200, 200)
}

// SaveRuntimeConfig writes config.toml atomically with owner-only permissions.
func SaveRuntimeConfig(path string, cfg RuntimeConfig) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func isValidIdleFrequency(f string) bool {
	switch f {
	case "quiet", "relaxed", "normal", "lively":
		return true
	}
	return false
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
