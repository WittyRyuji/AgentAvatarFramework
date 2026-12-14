// Package stub provides non-Windows build stubs for AAF platform ports so core packages
// and cross-platform CI remain cleanly buildable on macOS and Linux.
package stub

import (
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

type MediaPlayer struct{}

func (MediaPlayer) PlayClip(string, string, bool, float64, bool, bool, func()) bool { return true }
func (MediaPlayer) ShowImage(string, string, bool) bool                             { return true }
func (MediaPlayer) IsClipPlaying(string) bool                                       { return false }
func (MediaPlayer) SetMixDuration(time.Duration)                                    {}
func (MediaPlayer) SetPaused(bool)                                                  {}

type AudioPlayer struct{}

func (AudioPlayer) PlayCue(string, string, int) {}
func (AudioPlayer) Stop()                       {}

type HostNavigator struct{}

func (HostNavigator) Jump(*schema.JumpAction, string) {}
