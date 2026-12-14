//go:build windows

package windows

import (
	"encoding/binary"
	"math"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	modWinmm            = syscall.NewLazyDLL("winmm.dll")
	procPlaySoundW      = modWinmm.NewProc("PlaySoundW")
	procTimeBeginPeriod = modWinmm.NewProc("timeBeginPeriod")
	procTimeEndPeriod   = modWinmm.NewProc("timeEndPeriod")
)

const (
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
)

// EnableHighResTimer raises Windows timer resolution to 1ms for silky frame pacing.
func EnableHighResTimer() func() {
	procTimeBeginPeriod.Call(1)
	return func() {
		procTimeEndPeriod.Call(1)
	}
}

// AudioPlayer implements stage.AudioPlayer via native winmm PlaySoundW with perceptual 16-bit PCM scaling.
type AudioPlayer struct {
	mu        sync.Mutex
	activeBuf []byte
	cancelCh  chan struct{}
}

// NewAudioPlayer constructs a stateless zero-dependency Windows WAV player.
func NewAudioPlayer() *AudioPlayer {
	return &AudioPlayer{}
}

func (a *AudioPlayer) Stop() {
	a.mu.Lock()
	if a.cancelCh != nil {
		close(a.cancelCh)
		a.cancelCh = nil
	}
	procPlaySoundW.Call(0, 0, 0)
	a.activeBuf = nil
	a.mu.Unlock()
}

// PlayCue plays an optional main WAV file followed optionally by a softer sub/easter-egg WAV file.
func (a *AudioPlayer) PlayCue(mainAbsPath, subAbsPath string, volume int) {
	gain := volumeToGain(volume)
	if gain <= 0.001 {
		a.Stop()
		return
	}
	type step struct {
		path  string
		gain  float64
		delay time.Duration
	}
	var steps []step
	if p := strings.TrimSpace(mainAbsPath); p != "" {
		steps = append(steps, step{path: p, gain: gain})
	}
	if p := strings.TrimSpace(subAbsPath); p != "" {
		steps = append(steps, step{path: p, gain: gain * 0.62, delay: 220 * time.Millisecond})
	}
	if len(steps) == 0 {
		return
	}
	go func() {
		a.mu.Lock()
		if a.cancelCh != nil {
			close(a.cancelCh)
		}
		ch := make(chan struct{})
		a.cancelCh = ch
		procPlaySoundW.Call(0, 0, 0)
		a.activeBuf = nil
		a.mu.Unlock()

		for _, st := range steps {
			if st.delay > 0 {
				select {
				case <-ch:
					return
				case <-time.After(st.delay):
				}
			}
			raw, err := os.ReadFile(st.path)
			if err != nil || len(raw) < 44 {
				continue
			}
			scaled, dur := scaleWAV16(raw, st.gain)
			a.mu.Lock()
			select {
			case <-ch:
				a.mu.Unlock()
				return
			default:
			}
			a.activeBuf = scaled
			procPlaySoundW.Call(uintptr(unsafe.Pointer(&a.activeBuf[0])), 0, sndMemory|sndAsync|sndNoDefault)
			a.mu.Unlock()

			if dur <= 0 {
				dur = 1200 * time.Millisecond
			}
			select {
			case <-ch:
				return
			case <-time.After(dur):
			}
		}
	}()
}

func volumeToGain(volume int) float64 {
	if volume <= 0 {
		return 0
	}
	if volume >= 100 {
		return 1.0
	}
	return math.Pow(float64(volume)/100.0, 1.35)
}

func scaleWAV16(raw []byte, gain float64) ([]byte, time.Duration) {
	if len(raw) < 44 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return raw, 0
	}
	buf := append([]byte(nil), raw...)
	if gain < 0 {
		gain = 0
	}
	if gain > 1.0 {
		gain = 1.0
	}
	var audioFormat, bitsPerSamp uint16
	var byteRate uint32
	var dataOff, dataSize int
	pos := 12
	for pos+8 <= len(buf) {
		id := string(buf[pos : pos+4])
		sz := int(binary.LittleEndian.Uint32(buf[pos+4 : pos+8]))
		body := pos + 8
		if body+sz > len(buf) {
			sz = len(buf) - body
		}
		if id == "fmt " && sz >= 16 {
			audioFormat = binary.LittleEndian.Uint16(buf[body : body+2])
			byteRate = binary.LittleEndian.Uint32(buf[body+8 : body+12])
			bitsPerSamp = binary.LittleEndian.Uint16(buf[body+14 : body+16])
		} else if id == "data" {
			dataOff = body
			dataSize = sz
		}
		pos = body + sz
		if sz%2 == 1 {
			pos++
		}
	}
	var dur time.Duration
	if byteRate > 0 && dataSize > 0 {
		dur = time.Duration(float64(dataSize) / float64(byteRate) * float64(time.Second))
	}
	if audioFormat == 1 && bitsPerSamp == 16 && dataOff > 0 && dataSize >= 2 && math.Abs(gain-1.0) > 0.01 {
		end := dataOff + dataSize
		if end > len(buf) {
			end = len(buf)
		}
		for i := dataOff; i+1 < end; i += 2 {
			s := int16(binary.LittleEndian.Uint16(buf[i : i+2]))
			v := int32(math.Round(float64(s) * gain))
			if v > 32767 {
				v = 32767
			} else if v < -32768 {
				v = -32768
			}
			binary.LittleEndian.PutUint16(buf[i:i+2], uint16(int16(v)))
		}
	}
	return buf, dur
}
