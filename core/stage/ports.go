package stage

import (
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// MediaPlayer is the Layer 3 platform contract for streaming video & static-image playback.
type MediaPlayer interface {
	PlayClip(key, absPath string, loop bool, speed float64, flipX, chromaKey bool, onEnd func()) bool
	ShowImage(key, absPath string, chromaKey bool) bool
	IsClipPlaying(key string) bool
	SetMixDuration(d time.Duration)
	SetPaused(paused bool)
}

// LoopWindowMediaPlayer is an optional MediaPlayer extension supporting custom [startMS, endMS] loop points.
type LoopWindowMediaPlayer interface {
	SetClipLoopWindow(key string, startMS, endMS int)
}

// AudioPlayer is the Layer 3 platform contract for async non-blocking audio cues.
type AudioPlayer interface {
	PlayCue(mainAbsPath, subAbsPath string, volume int)
	Stop()
}

// HostNavigator is the Layer 3 platform contract implementing the 4-tier schema.JumpAction.
type HostNavigator interface {
	Jump(action *schema.JumpAction, fallbackTitle string)
}

// BubbleState captures the active speech/notification bubble rendered above the avatar.
type BubbleState struct {
	Visible   bool     `json:"visible"`
	Mode      string   `json:"mode"` // chat | done | asking | error | notice
	Title     string   `json:"title,omitempty"`
	Body      string   `json:"body,omitempty"`
	Sub       string   `json:"sub,omitempty"`
	Options   []string `json:"options,omitempty"`
	ExpiresAt int64    `json:"expiresAt"` // Unix ms; 0 means sticky until dismissed
}
