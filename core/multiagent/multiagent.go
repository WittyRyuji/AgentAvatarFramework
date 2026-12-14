// Package multiagent computes platform-independent visual presence for concurrent AI agents
// surrounding the main avatar. Its default style ("fairy_glow") renders petite, eye-friendly
// breathing starlight wisps with non-repeating multi-harmonic vertical wander, tapered trails,
// pseudo-3D depth sorting, and whisper-subtle outer rim lighting on the main avatar.
package multiagent

import (
	"hash/fnv"
	"math"
	"strconv"
	"strings"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// RGB represents an 8-bit sRGB color.
type RGB struct {
	R, G, B uint8
}

// Point2D represents one historical trail coordinate in normalized avatar-box coordinates.
type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Config tunes multi-agent fairy-glow behavior (populated from avatar.toml [multiagent]).
type Config struct {
	Style            string
	MaxWisps         int
	MinBreathSec     float64
	MaxBreathSec     float64
	RimLightStrength float64 // default 0.14 (whisper-subtle hairline rim kiss)
	TrailLength      int
	Colors           map[schema.State]RGB
}

// DefaultConfig returns the art-directed default fairy-glow palette and bounds.
func DefaultConfig() Config {
	return Config{
		Style:            "fairy_glow",
		MaxWisps:         8,
		MinBreathSec:     4.5,
		MaxBreathSec:     6.5,
		RimLightStrength: 0.14,
		TrailLength:      10,
		Colors: map[schema.State]RGB{
			schema.StateWorking: {138, 232, 255}, // ice starlight cyan
			schema.StateDone:    {140, 245, 203}, // celadon mint
			schema.StateAsking:  {216, 186, 255}, // moonlit iris lavender
			schema.StateError:   {255, 156, 178}, // soft sakura coral
		},
	}
}

// WispFrame is the evaluated per-frame render state of one orbiting fairy wisp.
type WispFrame struct {
	SessionKey  string             `json:"sessionKey"`
	SourceLabel string             `json:"sourceLabel"`
	Title       string             `json:"title"`
	State       schema.State       `json:"state"`
	Color       RGB                `json:"color"`
	X           float64            `json:"x"`     // normalized offset relative to avatar center (-1..+1)
	Y           float64            `json:"y"`     // normalized offset relative to avatar center (-1..+1)
	Depth       float64            `json:"depth"` // -1 (behind avatar) .. +1 (in front of avatar)
	Scale       float64            `json:"scale"` // breathing size scale (~0.55..1.35)
	Luminance   float64            `json:"luminance"`
	Trail       []Point2D          `json:"trail,omitempty"`
	JumpAction  *schema.JumpAction `json:"jumpAction,omitempty"`
}

// RimLight describes one subtle directional rim-light kiss cast onto the main avatar's outer silhouette.
type RimLight struct {
	DirX     float64 `json:"dirX"`     // unit vector from avatar center toward light source
	DirY     float64 `json:"dirY"`
	Strength float64 `json:"strength"` // clamped <= Config.RimLightStrength (gentle, never floods face/body)
	Color    RGB     `json:"color"`
}

// SceneFrame is the complete per-frame output consumed by any platform renderer (Win32, Metal, Canvas).
type SceneFrame struct {
	BackWisps  []WispFrame `json:"backWisps,omitempty"`  // render behind main avatar (Depth < 0)
	FrontWisps []WispFrame `json:"frontWisps,omitempty"` // render in front of main avatar (Depth >= 0)
	RimLights  []RimLight  `json:"rimLights,omitempty"`
}

type wispTrack struct {
	phase  float64
	speed  float64
	tilt   float64
	rx     float64
	ry     float64
	period float64
	trail  []Point2D
}

// Engine maintains smooth continuous motion tracks & trails across frames for active sessions.
type Engine struct {
	cfg    Config
	tracks map[string]*wispTrack
}

// NewEngine creates a multi-agent visual physics engine.
func NewEngine(cfg Config) *Engine {
	def := DefaultConfig()
	if cfg.Style == "" {
		cfg.Style = def.Style
	}
	if cfg.MaxWisps <= 0 {
		cfg.MaxWisps = def.MaxWisps
	}
	if cfg.MinBreathSec <= 0 {
		cfg.MinBreathSec = def.MinBreathSec
	}
	if cfg.MaxBreathSec < cfg.MinBreathSec {
		cfg.MaxBreathSec = cfg.MinBreathSec + 1.8
	}
	if cfg.TrailLength <= 0 {
		cfg.TrailLength = def.TrailLength
	}
	if cfg.RimLightStrength < 0 {
		cfg.RimLightStrength = 0
	}
	if cfg.RimLightStrength > 0.35 {
		cfg.RimLightStrength = 0.35
	}
	if len(cfg.Colors) == 0 {
		cfg.Colors = def.Colors
	}
	return &Engine{
		cfg:    cfg,
		tracks: make(map[string]*wispTrack),
	}
}

// Step advances wisp orbits at wall-clock timeSec (seconds) for the given active/unread sessions
// and splits them cleanly into BackWisps, FrontWisps, and whisper-subtle RimLights.
func (e *Engine) Step(sessions []schema.SessionSnapshot, timeSec float64) SceneFrame {
	if strings.EqualFold(e.cfg.Style, "none") || len(sessions) == 0 {
		e.tracks = make(map[string]*wispTrack)
		return SceneFrame{}
	}

	limit := len(sessions)
	if limit > e.cfg.MaxWisps {
		limit = e.cfg.MaxWisps
	}

	seen := make(map[string]bool, limit)
	var out SceneFrame

	for i := 0; i < limit; i++ {
		s := sessions[i]
		seen[s.Key] = true
		tr := e.ensureTrack(s.Key, i)

		// Non-repeating multi-harmonic wander: gentle orbital pace variation + radial drift +
		// 3 incommensurate low-frequency vertical waves (0.29Hz, 0.63Hz, 1.09Hz).
		ang := tr.phase + timeSec*tr.speed + 0.22*math.Sin(timeSec*0.37+tr.phase*1.7)
		radDrift := 1.0 + 0.11*math.Sin(timeSec*0.31+tr.phase*2.3) + 0.06*math.Cos(timeSec*0.67+tr.phase*0.9)
		lx := math.Cos(ang) * tr.rx * radDrift
		ly := math.Sin(ang) * tr.ry * radDrift
		cosT, sinT := math.Cos(tr.tilt), math.Sin(tr.tilt)

		yWander := 0.22*math.Sin(timeSec*0.29+tr.phase*1.31) +
			0.12*math.Sin(timeSec*0.63+tr.phase*2.73) +
			0.055*math.Cos(timeSec*1.09+tr.phase*0.57)

		x := lx*cosT - ly*sinT
		y := lx*sinT + ly*cosT + yWander
		depth := math.Sin(ang)

		// Tranquil eye-friendly slow breathing in both size (0.76..1.24) and luminance (0.64..1.00).
		breath := 0.5 + 0.5*math.Sin((2*math.Pi*timeSec)/tr.period+tr.phase)
		gentle := 0.5 + 0.5*math.Sin(timeSec*2.2+tr.phase*2.9)
		pulse := 0.76 + 0.38*breath + 0.10*gentle
		lum := 0.64 + 0.28*breath + 0.08*gentle
		depthScale := 0.74 + 0.34*((depth+1)*0.5)

		tr.trail = append([]Point2D{{X: x, Y: y}}, tr.trail...)
		if len(tr.trail) > e.cfg.TrailLength {
			tr.trail = tr.trail[:e.cfg.TrailLength]
		}

		visState := s.State
		if s.Unread && s.UnreadState != "" {
			visState = s.UnreadState
		}
		col := e.colorForState(visState)

		wf := WispFrame{
			SessionKey:  s.Key,
			SourceLabel: s.SourceLabel,
			Title:       s.Title,
			State:       visState,
			Color:       col,
			X:           x,
			Y:           y,
			Depth:       depth,
			Scale:       depthScale * pulse,
			Luminance:   lum,
			Trail:       append([]Point2D(nil), tr.trail...),
			JumpAction:  s.JumpAction,
		}
		if depth < 0 {
			out.BackWisps = append(out.BackWisps, wf)
		} else {
			out.FrontWisps = append(out.FrontWisps, wf)
		}

		if e.cfg.RimLightStrength > 0 {
			dist := math.Hypot(x, y)
			if dist > 0.01 && dist < 1.15 {
				prox := math.Max(0, 1.0-dist/1.15)
				arc := 0.65 + 0.35*((depth+1)*0.5)
				strength := e.cfg.RimLightStrength * (0.45 + 0.55*prox) * arc * lum
				if strength >= 0.02 {
					out.RimLights = append(out.RimLights, RimLight{
						DirX:     x / dist,
						DirY:     y / dist,
						Strength: math.Min(e.cfg.RimLightStrength, strength),
						Color:    col,
					})
				}
			}
		}
	}

	for k := range e.tracks {
		if !seen[k] {
			delete(e.tracks, k)
		}
	}
	return out
}

func (e *Engine) ensureTrack(key string, slotIdx int) *wispTrack {
	if tr, ok := e.tracks[key]; ok {
		return tr
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	seed := float64(h.Sum32()%10000) / 10000.0
	tr := &wispTrack{
		phase:  float64(slotIdx)*2.3999632 + 0.45*seed,
		speed:  0.28 + 0.16*seed,
		tilt:   -0.26 + 0.52*seed,
		rx:     0.72 + 0.14*math.Mod(seed*3.7, 1.0),
		ry:     0.22 + 0.12*math.Mod(seed*5.3, 1.0),
		period: e.cfg.MinBreathSec + (e.cfg.MaxBreathSec-e.cfg.MinBreathSec)*seed,
	}
	e.tracks[key] = tr
	return tr
}

func (e *Engine) colorForState(st schema.State) RGB {
	if c, ok := e.cfg.Colors[st]; ok {
		return c
	}
	return RGB{138, 232, 255}
}

// ParseHexColor parses "#RRGGBB" into RGB for loading colors from avatar.toml.
func ParseHexColor(raw string) (RGB, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(s) != 6 {
		return RGB{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}, true
}
