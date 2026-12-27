//go:build windows

package windows

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
)

var (
	modGdiplus                 = syscall.NewLazyDLL("gdiplus.dll")
	procGdiplusStartup         = modGdiplus.NewProc("GdiplusStartup")
	procGdipCreateBitmapScan0  = modGdiplus.NewProc("GdipCreateBitmapFromScan0")
	procGdipGetImgGraphicsCtx  = modGdiplus.NewProc("GdipGetImageGraphicsContext")
	procGdipDisposeImage       = modGdiplus.NewProc("GdipDisposeImage")
	procGdipDeleteGraphics     = modGdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetTextHint        = modGdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipSetCompositingMode = modGdiplus.NewProc("GdipSetCompositingMode")
	procGdipCreateFontLogfontW = modGdiplus.NewProc("GdipCreateFontFromLogfontW")
	procGdipDeleteFont         = modGdiplus.NewProc("GdipDeleteFont")
	procGdipCreateSolidFill    = modGdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush        = modGdiplus.NewProc("GdipDeleteBrush")
	procGdipCreateStringFormat = modGdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat = modGdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStrFmtAlign     = modGdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStrFmtLineAlign = modGdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipMeasureString      = modGdiplus.NewProc("GdipMeasureString")
	procGdipDrawString         = modGdiplus.NewProc("GdipDrawString")
)

const (
	pixelFormat32bppPARGB     = 0x000E200B
	textHintAntiAliasGridFit  = 3
	compositingModeSourceOver = 0
	stringAlignNear           = 0
	stringAlignCenter         = 1
	fwNormal                  = 400
	fwSemiBold                = 600
	defaultCharset            = 1
	outTTPrecis               = 4
	clipDefaultPrecis         = 0
	antialiasedQuality        = 4
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type rectF struct {
	X, Y, W, H float32
}

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

var (
	gdipInitOnce sync.Once
	gdipToken    uintptr
	gdipInitErr  error
)

func ensureGdiplus() error {
	gdipInitOnce.Do(func() {
		in := gdiplusStartupInput{GdiplusVersion: 1}
		st, _, _ := procGdiplusStartup.Call(uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&in)), 0)
		if st != 0 {
			gdipInitErr = fmt.Errorf("GdiplusStartup status=%d", st)
		}
	})
	return gdipInitErr
}

func argb(a, r, g, b uint8) uint32 {
	return uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

type rgba8 struct {
	R, G, B, A uint8
}

// SafeInsets describes fraction-of-window screen clipping insets when peeking off-edge.
type SafeInsets struct {
	Left, Right, Top, Bottom float64
}

// UIHitRect defines an interactive clickable/hoverable rectangle on the layered window.
type UIHitRect struct {
	ID     string
	Kind   string
	Action string
	Value  string
	X, Y   int
	W, H   int
}

// Contains reports whether pixel (px, py) lies within r.
func (r UIHitRect) Contains(px, py int) bool {
	return px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H
}

// MenuCapabilities controls which optional pack features appear in the right-click menu.
type MenuCapabilities struct {
	HasStroll     bool
	HasPeekSide   bool
	HasPeekTop    bool
	HasPeekBottom bool
	PackCount     int
	ActivePack    string
}

// ContextMenuState describes the custom starlit-violet right-click menu.
type ContextMenuState struct {
	Open          bool
	AnchorX       int
	AnchorY       int
	AudioVolume   int // 0..100
	StrollEnabled bool
	Pinned        bool
	Caps          MenuCapabilities
}

// UIOverlayInput bundles all state needed to draw speech bubbles, overhead status badges,
// multi-ADE session inbox popovers, and custom context menus onto the BGRA DIBSection.
type UIOverlayInput struct {
	WinW        int
	WinH        int
	DPIScale    float64
	SafeInsets  SafeInsets
	Behavior    string
	State       schema.State
	CurScale    float64
	Bubble      stage.BubbleState
	Menu        ContextMenuState
	Unread      []schema.SessionSnapshot
	InboxOpen   bool
	TimeSec     float32
	HoverID     string
	Hovered     bool
	Resizing    bool
	HeadTopFrac float32 // Optional auto-detected opaque head-top Y fraction in [0..1]
}

// DetectCharacterHeadTopFrac scans the rendered premultiplied BGRA character layer top-down
// inside the head column band to find the character's actual opaque head-top Y fraction.
// Requiring a contiguous solid run (alpha >= 200) ignores soft multi-agent fairy-glow wisps.
func DetectCharacterHeadTopFrac(buf []byte, w, h int, behavior string) (float32, bool) {
	if w <= 16 || h <= 16 || len(buf) < w*h*4 {
		return 0, false
	}
	x0Frac, x1Frac := 0.34, 0.66
	switch behavior {
	case "peek_right":
		x0Frac, x1Frac = 0.52, 0.94
	case "peek_left":
		x0Frac, x1Frac = 0.06, 0.48
	}
	x0 := max(0, int(math.Round(float64(w)*x0Frac)))
	x1 := min(w-1, int(math.Round(float64(w)*x1Frac)))
	y0 := max(4, int(math.Round(float64(h)*0.08)))
	y1 := min(h-1, int(math.Round(float64(h)*0.86)))
	minRun := max(4, w/45)

	for y := y0; y <= y1; y += 2 {
		rowOff := y * w * 4
		run := 0
		for x := x0; x <= x1; x++ {
			if buf[rowOff+x*4+3] >= 200 {
				run++
				if run >= minRun {
					return float32(y) / float32(h), true
				}
			} else {
				run = 0
			}
		}
	}
	return 0, false
}

// detectCharacterHeadRightFrac finds the rightmost opaque pixel of the character's head/horns
// in the upper head band so peek_window_top bubbles can shift right cleanly without covering her face.
func detectCharacterHeadRightFrac(buf []byte, w, h int, headTopFrac float32) float32 {
	if w <= 16 || h <= 16 || len(buf) < w*h*4 {
		return 0.62
	}
	y0 := max(0, int(math.Round(float64(headTopFrac*float32(h)))))
	y1 := min(h-1, int(math.Round(float64((headTopFrac+0.15)*float32(h)))))
	maxX := int(math.Round(float64(w) * 0.56))
	limitX := min(w-1, int(math.Round(float64(w)*0.74)))
	for y := y0; y <= y1; y += 2 {
		rowOff := y * w * 4
		for x := limitX; x > maxX; x-- {
			if buf[rowOff+x*4+3] >= 180 {
				maxX = x
				break
			}
		}
	}
	return clampF32(float32(maxX)/float32(w), 0.56, 0.72)
}

func blendPremulOver(dst []byte, off int, sr, sg, sb, sa float32) {
	if sa <= 0.002 {
		return
	}
	if sa > 1 {
		sa = 1
	}
	inv := 1.0 - sa
	const inv255 = float32(1.0 / 255.0)
	db := float32(dst[off]) * inv255
	dg := float32(dst[off+1]) * inv255
	dr := float32(dst[off+2]) * inv255
	da := float32(dst[off+3]) * inv255

	ob := sb*sa + db*inv
	og := sg*sa + dg*inv
	or := sr*sa + dr*inv
	oa := sa + da*inv
	if oa > 1 {
		oa = 1
	}
	if or > oa {
		or = oa
	}
	if og > oa {
		og = oa
	}
	if ob > oa {
		ob = oa
	}
	dst[off] = uint8(ob*255.0 + 0.5)
	dst[off+1] = uint8(og*255.0 + 0.5)
	dst[off+2] = uint8(or*255.0 + 0.5)
	dst[off+3] = uint8(oa*255.0 + 0.5)
}

func sdRoundBox(px, py, cx, cy, hw, hh, r float32) float32 {
	qx := float32(math.Abs(float64(px-cx))) - hw + r
	qy := float32(math.Abs(float64(py-cy))) - hh + r
	mx, my := maxF32(qx, 0), maxF32(qy, 0)
	inner := minF32(maxF32(qx, qy), 0)
	return float32(math.Sqrt(float64(mx*mx+my*my))) + inner - r
}

func sdDiamond(px, py, cx, cy, hd float32) float32 {
	ax := float32(math.Abs(float64(px - cx)))
	ay := float32(math.Abs(float64(py - cy)))
	return (ax + ay - hd) * 0.70710678
}

func drawRoundCardSDF(
	dst []byte, winW, winH int,
	x, y, w, h, radius float32,
	fill, border rgba8,
	hasArrow bool, arrowX float32, arrowTop bool, arrowHalfDiag float32,
) {
	cx, cy := x+w*0.5, y+h*0.5
	hw, hh := w*0.5, h*0.5
	if radius > hw {
		radius = hw
	}
	if radius > hh {
		radius = hh
	}
	arrowCY := y + h
	if arrowTop {
		arrowCY = y
	}
	pad := int(math.Ceil(float64(arrowHalfDiag + 4)))
	x0 := max(0, int(math.Floor(float64(x)))-pad)
	y0 := max(0, int(math.Floor(float64(y)))-pad)
	x1 := min(winW, int(math.Ceil(float64(x+w)))+pad)
	y1 := min(winH, int(math.Ceil(float64(y+h)))+pad)

	const inv255 = float32(1.0 / 255.0)
	fR, fG, fB, fA := float32(fill.R)*inv255, float32(fill.G)*inv255, float32(fill.B)*inv255, float32(fill.A)*inv255
	bR, bG, bB, bA := float32(border.R)*inv255, float32(border.G)*inv255, float32(border.B)*inv255, float32(border.A)*inv255

	shapeSD := func(px, py float32) float32 {
		d := sdRoundBox(px, py, cx, cy, hw, hh, radius)
		if hasArrow {
			if da := sdDiamond(px, py, arrowX, arrowCY, arrowHalfDiag); da < d {
				d = da
			}
		}
		return d
	}

	for py := y0; py < y1; py++ {
		fpy := float32(py) + 0.5
		rowOff := py * winW * 4
		for px := x0; px < x1; px++ {
			fpx := float32(px) + 0.5
			d := shapeSD(fpx, fpy)
			if d >= 0.85 {
				continue
			}
			cov := 1.0 - smoothstep32(-0.6, 0.65, d)
			if cov <= 0.002 {
				continue
			}
			off := rowOff + px*4
			vNorm := clampF32((fpy-y)/maxF32(1.0, h), 0, 1)
			sheen := (1.0 - vNorm) * 0.032
			r, g, b := minF32(1, fR+sheen), minF32(1, fG+sheen), minF32(1, fB+sheen*1.4)
			blendPremulOver(dst, off, r, g, b, fA*cov)

			if bA > 0 && d > -1.55 && d < 0.15 {
				bCov := smoothstep32(-1.55, -0.75, d) * (1.0 - smoothstep32(-0.35, 0.15, d)) * cov
				if bCov > 0.002 {
					blendPremulOver(dst, off, bR, bG, bB, bA*bCov)
				}
			}
		}
	}
}

func drawHLine(dst []byte, winW, winH int, x0, x1, y int, col rgba8) {
	if y < 0 || y >= winH {
		return
	}
	x0 = max(0, x0)
	x1 = min(winW, x1)
	const inv255 = float32(1.0 / 255.0)
	r, g, b, a := float32(col.R)*inv255, float32(col.G)*inv255, float32(col.B)*inv255, float32(col.A)*inv255
	rowOff := y * winW * 4
	for x := x0; x < x1; x++ {
		blendPremulOver(dst, rowOff+x*4, r, g, b, a)
	}
}

type gdipSurface struct {
	bmp      uintptr
	gfx      uintptr
	screenDC uintptr
}

func openGdipSurface(buf []byte, w, h int) (*gdipSurface, error) {
	if err := ensureGdiplus(); err != nil {
		return nil, err
	}
	if len(buf) < w*h*4 || w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid surface %dx%d", w, h)
	}
	var bmp uintptr
	st, _, _ := procGdipCreateBitmapScan0.Call(uintptr(w), uintptr(h), uintptr(w*4), uintptr(pixelFormat32bppPARGB), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bmp)))
	if st != 0 || bmp == 0 {
		return nil, fmt.Errorf("GdipCreateBitmapFromScan0 status=%d", st)
	}
	var gfx uintptr
	st, _, _ = procGdipGetImgGraphicsCtx.Call(bmp, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		procGdipDisposeImage.Call(bmp)
		return nil, fmt.Errorf("GdipGetImageGraphicsContext status=%d", st)
	}
	procGdipSetTextHint.Call(gfx, textHintAntiAliasGridFit)
	procGdipSetCompositingMode.Call(gfx, compositingModeSourceOver)
	hdc, _, _ := procGetDC.Call(0)
	return &gdipSurface{bmp: bmp, gfx: gfx, screenDC: hdc}, nil
}

func (s *gdipSurface) close() {
	if s.screenDC != 0 {
		procReleaseDC.Call(0, s.screenDC)
		s.screenDC = 0
	}
	if s.gfx != 0 {
		procGdipDeleteGraphics.Call(s.gfx)
		s.gfx = 0
	}
	if s.bmp != 0 {
		procGdipDisposeImage.Call(s.bmp)
		s.bmp = 0
	}
}

func (s *gdipSurface) createFont(pxHeight int32, weight int32, italic bool) uintptr {
	var lf logFontW
	lf.Height = -pxHeight
	lf.Weight = weight
	if italic {
		lf.Italic = 1
	}
	lf.CharSet = defaultCharset
	lf.OutPrecision = outTTPrecis
	lf.ClipPrecision = clipDefaultPrecis
	lf.Quality = antialiasedQuality
	face, _ := syscall.UTF16FromString("Microsoft YaHei UI")
	copy(lf.FaceName[:], face)
	var font uintptr
	procGdipCreateFontLogfontW.Call(s.screenDC, uintptr(unsafe.Pointer(&lf)), uintptr(unsafe.Pointer(&font)))
	return font
}

func (s *gdipSurface) measureText(text string, font uintptr, maxW float32, hAlign int32) (float32, float32) {
	if text == "" || font == 0 {
		return 0, 0
	}
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return 0, 0
	}
	var fmtPtr uintptr
	procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtPtr)))
	if fmtPtr != 0 {
		procGdipSetStrFmtAlign.Call(fmtPtr, uintptr(hAlign))
		defer procGdipDeleteStringFormat.Call(fmtPtr)
	}
	layout := rectF{X: 0, Y: 0, W: maxW, H: 1000}
	var bound rectF
	procGdipMeasureString.Call(s.gfx, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), font, uintptr(unsafe.Pointer(&layout)), fmtPtr, uintptr(unsafe.Pointer(&bound)), 0, 0)
	return bound.W, bound.H
}

func (s *gdipSurface) drawText(text string, font uintptr, color uint32, box rectF, hAlign, vAlign int32) {
	if text == "" || font == 0 {
		return
	}
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return
	}
	var brush uintptr
	procGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer procGdipDeleteBrush.Call(brush)

	var fmtPtr uintptr
	procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&fmtPtr)))
	if fmtPtr != 0 {
		procGdipSetStrFmtAlign.Call(fmtPtr, uintptr(hAlign))
		procGdipSetStrFmtLineAlign.Call(fmtPtr, uintptr(vAlign))
		defer procGdipDeleteStringFormat.Call(fmtPtr)
	}
	procGdipDrawString.Call(s.gfx, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), font, uintptr(unsafe.Pointer(&box)), fmtPtr, brush)
}

// RenderUIOverlay renders the anime overhead summary badge, multi-ADE session inbox popover,
// glassmorphic speech bubble, and data-driven right-click menu directly into dst.
func RenderUIOverlay(dst []byte, in UIOverlayInput) []UIHitRect {
	if !in.Bubble.Visible && !in.Menu.Open && len(in.Unread) == 0 {
		return nil
	}
	surf, err := openGdipSurface(dst, in.WinW, in.WinH)
	if err != nil {
		return nil
	}
	defer surf.close()

	sc := float32(in.DPIScale)
	if sc < 0.85 {
		sc = 1.0
	}
	px := func(v float32) float32 { return v * sc }
	pxI := func(v float32) int { return int(math.Round(float64(v * sc))) }

	var hits []UIHitRect

	// 1. Overhead Anime Emote Badge + Multi-ADE Session Inbox Popover
	if len(in.Unread) > 0 && !in.Menu.Open {
		W, H := float32(in.WinW), float32(in.WinH)
		sL := float32(math.Ceil(in.SafeInsets.Left*float64(W))) + px(6)
		sR := float32(math.Ceil(in.SafeInsets.Right*float64(W))) + px(6)
		sT := float32(math.Ceil(in.SafeInsets.Top*float64(H))) + px(6)
		sB := float32(math.Ceil(in.SafeInsets.Bottom*float64(H))) + px(6)

		topState := string(in.Unread[0].UnreadState)
		if topState == "" {
			topState = string(in.Unread[0].State)
		}

		anchorXFrac, headTopFrac, offsetX := float32(0.50), float32(0.164), px(54)
		switch in.Behavior {
		case "peek_window_top":
			cs := float32(math.Max(0.42, math.Min(1.0, in.CurScale)))
			headTopFrac = 0.404 - 0.288*cs
			offsetX = px(48) * cs
		case "peek_bottom":
			headTopFrac = 0.627
		case "peek_right":
			anchorXFrac, headTopFrac = 0.69, 0.261
		case "peek_left":
			anchorXFrac, headTopFrac = 0.31, 0.261
		default:
			if in.State == schema.StateWorking {
				headTopFrac = 0.179
			}
		}
		if in.HeadTopFrac > 0.08 && in.HeadTopFrac < 0.85 {
			headTopFrac = in.HeadTopFrac
		}

		tailOnRight := in.Behavior == "peek_right"
		emoteMargin := px(24)
		cx := anchorXFrac*W + offsetX
		if tailOnRight {
			cx = anchorXFrac*W - px(58)
		}
		cy := headTopFrac*H - px(12)
		if in.Bubble.Visible {
			cy = headTopFrac*H + px(14)
		}
		cx = clampF32(cx, sL+emoteMargin, W-sR-emoteMargin)
		cy = clampF32(cy, sT+emoteMargin, H-sB-emoteMargin)

		hits = append(hits, drawAnimeOverheadEmote(dst, in.WinW, in.WinH, cx, cy, sc, topState, len(in.Unread), in.TimeSec, in.HoverID == "badge_toggle", tailOnRight))

		if in.InboxOpen {
			fHead := surf.createFont(int32(pxI(11.5)), fwSemiBold, false)
			fAct := surf.createFont(int32(pxI(10.0)), fwSemiBold, false)
			fRowT := surf.createFont(int32(pxI(11.0)), fwSemiBold, false)
			fRowD := surf.createFont(int32(pxI(9.8)), fwNormal, false)
			fTag := surf.createFont(int32(pxI(8.8)), fwSemiBold, false)
			defer procGdipDeleteFont.Call(fHead)
			defer procGdipDeleteFont.Call(fAct)
			defer procGdipDeleteFont.Call(fRowT)
			defer procGdipDeleteFont.Call(fRowD)
			defer procGdipDeleteFont.Call(fTag)

			maxRows := min(4, len(in.Unread))
			availW := W - sL - sR
			pw := px(208)
			if pw > availW && availW >= px(144) {
				pw = availW
			}
			pad, headH, rowH, rowGap := px(8), px(22), px(38), px(4)
			ph := pad*2 + headH + px(5) + float32(maxRows)*rowH + float32(max(0, maxRows-1))*rowGap

			pxX := clampF32(anchorXFrac*W-pw*0.5, sL, maxF32(sL, W-sR-pw))
			pxY := headTopFrac*H - ph - px(8)
			if pxY < sT {
				pxY = maxF32(sT, minF32(H-sB-ph, headTopFrac*H+px(38)))
			}

			drawRoundCardSDF(dst, in.WinW, in.WinH, pxX, pxY, pw, ph, px(12), rgba8{22, 20, 38, 252}, rgba8{196, 184, 255, 134}, false, 0, false, 0)

			innerX, innerW, curY := pxX+pad, pw-pad*2, pxY+pad
			surf.drawText(fmt.Sprintf("待查看会话 (%d)", len(in.Unread)), fHead, argb(255, 245, 242, 255), rectF{X: innerX + px(2), Y: curY, W: innerW - px(58), H: headH}, stringAlignNear, stringAlignCenter)

			clrW, clrH := px(52), px(18)
			clrX, clrY := innerX+innerW-clrW, curY+(headH-clrH)*0.5
			clrFill := rgba8{255, 255, 255, 28}
			if in.HoverID == "inbox_clear_all" {
				clrFill = rgba8{139, 124, 246, 150}
			}
			drawRoundCardSDF(dst, in.WinW, in.WinH, clrX, clrY, clrW, clrH, clrH*0.5, clrFill, rgba8{205, 196, 255, 82}, false, 0, false, 0)
			surf.drawText("全部已读", fAct, argb(245, 244, 240, 255), rectF{X: clrX, Y: clrY - px(0.5), W: clrW, H: clrH}, stringAlignCenter, stringAlignCenter)
			hits = append(hits, UIHitRect{ID: "inbox_clear_all", Kind: "inbox_clear_all", Action: "inbox_clear_all", X: int(clrX), Y: int(clrY), W: int(clrW), H: int(clrH)})

			curY += headH + px(5)
			for i := 0; i < maxRows; i++ {
				item := in.Unread[i]
				rowID := fmt.Sprintf("inbox_row_%d", i)
				rFill, rBorder := rgba8{255, 255, 255, 18}, rgba8{205, 196, 255, 50}
				if in.HoverID == rowID {
					rFill, rBorder = rgba8{139, 124, 246, 108}, rgba8{224, 214, 255, 178}
				}
				drawRoundCardSDF(dst, in.WinW, in.WinH, innerX, curY, innerW, rowH, px(8), rFill, rBorder, false, 0, false, 0)

				itemSt := string(item.UnreadState)
				if itemSt == "" {
					itemSt = string(item.State)
				}
				miniR := px(9.5)
				miniCX, miniCY := innerX+px(6)+miniR, curY+rowH*0.5
				drawMiniAnimeEmote(dst, in.WinW, in.WinH, miniCX, miniCY, miniR, itemSt)

				textX := miniCX + miniR + px(7)
				textW := innerW - (textX - innerX) - px(6)

				// Optional multi-ADE SourceLabel pill on top-right of each inbox row (e.g. AG / Witty / Codex).
				tagW := float32(0)
				if lbl := strings.TrimSpace(item.SourceLabel); lbl != "" {
					tw, _ := surf.measureText(lbl, fTag, px(54), stringAlignCenter)
					tagW = minF32(px(56), maxF32(px(24), tw+px(8)))
					tagH := px(13)
					tagX := innerX + innerW - px(5) - tagW
					tagY := curY + px(4)
					drawRoundCardSDF(dst, in.WinW, in.WinH, tagX, tagY, tagW, tagH, tagH*0.5, rgba8{139, 124, 246, 92}, rgba8{205, 196, 255, 95}, false, 0, false, 0)
					surf.drawText(lbl, fTag, argb(245, 236, 232, 255), rectF{X: tagX, Y: tagY - px(0.5), W: tagW, H: tagH}, stringAlignCenter, stringAlignCenter)
					tagW += px(4)
				}

				title := item.Title
				if title == "" {
					title = "新对话"
				}
				sub := item.Detail
				if itemSt == "asking" && item.Question != "" {
					sub = item.Question
				}
				if sub == "" {
					switch itemSt {
					case "asking":
						sub = "等待确认 · 点击前往"
					case "error":
						sub = "遇到异常 · 点击前往"
					default:
						sub = "已完成 · 点击前往"
					}
				}
				surf.drawText(title, fRowT, argb(255, 248, 246, 255), rectF{X: textX, Y: curY + px(3), W: maxF32(px(40), textW-tagW), H: px(15)}, stringAlignNear, stringAlignNear)
				surf.drawText(sub, fRowD, argb(200, 196, 190, 232), rectF{X: textX, Y: curY + px(19), W: textW, H: px(14)}, stringAlignNear, stringAlignNear)

				hits = append(hits, UIHitRect{ID: rowID, Kind: "inbox_open", Action: "inbox_open", Value: item.Key, X: int(innerX), Y: int(curY), W: int(innerW), H: int(rowH)})
				curY += rowH + rowGap
			}
		}
	}

	// 2. Speech Bubble
	if in.Bubble.Visible && !in.InboxOpen {
		fTitle := surf.createFont(int32(pxI(12.5)), fwSemiBold, false)
		fBody := surf.createFont(int32(pxI(12.0)), fwNormal, false)
		fSub := surf.createFont(int32(pxI(10.5)), fwNormal, true)
		fOpt := surf.createFont(int32(pxI(11.5)), fwNormal, false)
		defer procGdipDeleteFont.Call(fTitle)
		defer procGdipDeleteFont.Call(fBody)
		defer procGdipDeleteFont.Call(fSub)
		defer procGdipDeleteFont.Call(fOpt)

		W, H := float32(in.WinW), float32(in.WinH)
		sL := float32(math.Ceil(in.SafeInsets.Left*float64(W))) + px(8)
		sR := float32(math.Ceil(in.SafeInsets.Right*float64(W))) + px(8)
		sT := float32(math.Ceil(in.SafeInsets.Top*float64(H))) + px(6)
		sB := float32(math.Ceil(in.SafeInsets.Bottom*float64(H))) + px(8)

		availW := maxF32(px(116), W-sL-sR)
		padX, padY := px(11), px(8)
		isChat := in.Bubble.Mode == "chat"
		optPadX, optPadY, optGap := px(8), px(5), px(4)

		measureLayout := func(maxBubbleW float32) (bw, bh, wrapW, titleH, bodyH, subH float32, optHeights []float32) {
			innerMaxW := maxF32(px(72), maxBubbleW-padX*2)
			var titleW, subW float32
			if !isChat && in.Bubble.Title != "" {
				titleW, titleH = surf.measureText(in.Bubble.Title, fTitle, innerMaxW-px(18), stringAlignNear)
				titleW += px(20)
			}
			bodyW, _ := surf.measureText(in.Bubble.Body, fBody, innerMaxW, stringAlignNear)
			if in.Bubble.Sub != "" {
				subW, _ = surf.measureText(in.Bubble.Sub, fSub, innerMaxW, stringAlignNear)
			}
			contentW := maxF32(bodyW, maxF32(titleW, subW))
			optHeights = make([]float32, len(in.Bubble.Options))
			var totalOptH float32
			for i, opt := range in.Bubble.Options {
				ow, oh := surf.measureText(opt, fOpt, innerMaxW-optPadX*2, stringAlignNear)
				contentW = maxF32(contentW, ow+optPadX*2)
				ohFull := maxF32(px(24), oh+optPadY*2)
				optHeights[i] = ohFull
				totalOptH += ohFull
				if i > 0 {
					totalOptH += optGap
				}
			}
			bw = clampF32(contentW+padX*2+px(4), px(84), maxBubbleW)
			wrapW = bw - padX*2
			_, bodyH = surf.measureText(in.Bubble.Body, fBody, wrapW, stringAlignNear)
			if in.Bubble.Sub != "" {
				_, subH = surf.measureText(in.Bubble.Sub, fSub, wrapW, stringAlignNear)
			}
			bh = padY*2 + bodyH
			if !isChat && in.Bubble.Title != "" {
				bh += titleH + px(4)
			}
			if in.Bubble.Sub != "" {
				bh += subH + px(3)
			}
			if len(in.Bubble.Options) > 0 {
				bh += px(6) + totalOptH
			}
			return
		}

		bw, bh, wrapW, titleH, bodyH, subH, optHeights := measureLayout(availW)

		anchorXFrac, headTopFrac, bodyBotFrac := float32(0.50), float32(0.164), float32(0.459)
		switch in.Behavior {
		case "peek_window_top":
			cs := float32(math.Max(0.35, math.Min(1.0, in.CurScale)))
			headTopFrac = 0.404 - 0.288*cs
			bodyBotFrac = 0.08 + 0.92*(0.352+0.062*cs)
		case "peek_bottom":
			headTopFrac = 0.627
		case "peek_right":
			anchorXFrac, headTopFrac = 0.69, 0.261
		case "peek_left":
			anchorXFrac, headTopFrac = 0.31, 0.261
		default:
			if in.State == schema.StateWorking {
				headTopFrac = 0.179
			}
		}
		if in.HeadTopFrac > 0.08 && in.HeadTopFrac < 0.85 {
			headTopFrac = in.HeadTopFrac
		}

		anchorPxX := anchorXFrac * W
		left := clampF32(float32(math.Round(float64(anchorPxX-bw*0.5))), sL, maxF32(sL, W-sR-bw))
		var top float32
		hasArrow := true
		arrowTop := false
		idealTop := float32(math.Round(float64(headTopFrac*H - bh - px(10))))
		if idealTop >= sT {
			top = idealTop
		} else if in.Behavior == "peek_window_top" {
			// Top space is insufficient during window-top perching: shift right to avoid covering the character!
			headRightX := detectCharacterHeadRightFrac(dst, in.WinW, in.WinH, headTopFrac) * W
			rightStart := headRightX + px(6)
			availRight := (W - sR) - rightStart
			if availRight >= px(92) {
				bw, bh, wrapW, titleH, bodyH, subH, optHeights = measureLayout(availRight)
				left = clampF32(rightStart, sL, maxF32(sL, W-sR-bw))
				top = clampF32(headTopFrac*H-px(2), sT, maxF32(sT, bodyBotFrac*H-bh))
				hasArrow = false
			} else if sT+bh <= headTopFrac*H+px(26) {
				left = maxF32(sL, W-sR-bw)
				top = sT
			} else {
				arrowTop = true
				left = maxF32(sL, W-sR-bw)
				top = minF32(H-sB-bh, float32(math.Round(float64(bodyBotFrac*H+px(10)))))
			}
		} else if sT+bh <= headTopFrac*H+px(32) {
			top = sT
		} else {
			arrowTop = true
			top = minF32(H-sB-bh, float32(math.Round(float64(bodyBotFrac*H+px(10)))))
		}
		top = maxF32(sT, top)
		arrowX := clampF32(anchorPxX, left+px(18), left+bw-px(18))

		fill, border := rgba8{24, 22, 42, 244}, rgba8{204, 194, 255, 122}
		switch in.Bubble.Mode {
		case "error":
			fill, border = rgba8{42, 24, 24, 246}, rgba8{251, 146, 60, 168}
		case "done":
			border = rgba8{110, 231, 183, 158}
		}

		drawRoundCardSDF(dst, in.WinW, in.WinH, left, top, bw, bh, px(14), fill, border, hasArrow, arrowX, arrowTop, px(7.2))

		curY := top + padY
		if !isChat && in.Bubble.Title != "" {
			surf.drawText(in.Bubble.Title, fTitle, argb(255, 255, 255, 255), rectF{X: left + padX, Y: curY, W: wrapW - px(18), H: titleH + px(4)}, stringAlignNear, stringAlignNear)
			closeSize := px(18)
			closeX := left + bw - padX - closeSize + px(2)
			closeCol := argb(175, 230, 225, 255)
			if in.HoverID == "bubble_close" {
				closeCol = argb(255, 255, 255, 255)
			}
			surf.drawText("×", fTitle, closeCol, rectF{X: closeX, Y: curY - px(1), W: closeSize, H: closeSize}, stringAlignCenter, stringAlignCenter)
			hits = append(hits, UIHitRect{ID: "bubble_close", Kind: "bubble_close", Action: "bubble_close", X: int(closeX), Y: int(curY - px(2)), W: int(closeSize + px(2)), H: int(closeSize + px(2))})
			curY += titleH + px(4)
		}

		surf.drawText(in.Bubble.Body, fBody, argb(242, 246, 244, 255), rectF{X: left + padX, Y: curY, W: wrapW + px(2), H: bodyH + px(4)}, stringAlignNear, stringAlignNear)
		curY += bodyH
		if in.Bubble.Sub != "" {
			curY += px(3)
			surf.drawText(in.Bubble.Sub, fSub, argb(214, 196, 181, 253), rectF{X: left + padX, Y: curY, W: wrapW + px(2), H: subH + px(3)}, stringAlignNear, stringAlignNear)
			curY += subH
		}
		if len(in.Bubble.Options) > 0 {
			curY += px(6)
			for i, opt := range in.Bubble.Options {
				oh := optHeights[i]
				optID := fmt.Sprintf("bubble_opt_%d", i)
				optFill, optBorder := rgba8{139, 124, 246, 66}, rgba8{196, 181, 253, 96}
				if in.HoverID == optID {
					optFill, optBorder = rgba8{139, 124, 246, 132}, rgba8{224, 214, 255, 192}
				}
				drawRoundCardSDF(dst, in.WinW, in.WinH, left+padX, curY, wrapW, oh, px(8), optFill, optBorder, false, 0, false, 0)
				surf.drawText(opt, fOpt, argb(255, 248, 246, 255), rectF{X: left + padX + optPadX, Y: curY, W: wrapW - optPadX*2, H: oh}, stringAlignNear, stringAlignCenter)
				hits = append(hits, UIHitRect{ID: optID, Kind: "bubble_opt", Action: "copy_option", Value: opt, X: int(left + padX), Y: int(curY), W: int(wrapW), H: int(oh)})
				curY += oh + optGap
			}
		}
	}

	// 3. Data-driven Starlit-Violet Right-Click Menu
	if in.Menu.Open {
		W, H := float32(in.WinW), float32(in.WinH)
		sL := float32(math.Ceil(in.SafeInsets.Left*float64(W))) + px(6)
		sR := float32(math.Ceil(in.SafeInsets.Right*float64(W))) + px(6)
		sT := float32(math.Ceil(in.SafeInsets.Top*float64(H))) + px(6)
		sB := float32(math.Ceil(in.SafeInsets.Bottom*float64(H))) + px(6)

		availW, availH := W-sL-sR, H-sT-sB
		if availW <= 0 || availH <= 0 {
			return hits
		}

		type rowBtn struct{ id, label, kind, val string }
		var behBtns []rowBtn
		if in.Menu.Caps.HasStroll {
			behBtns = append(behBtns, rowBtn{"b_stroll", "遛弯", "menu_beh", "stroll"})
		}
		if in.Menu.Caps.HasPeekSide {
			behBtns = append(behBtns, rowBtn{"b_side", "趴屏边", "menu_beh", "peek_side"})
		}
		if in.Menu.Caps.HasPeekTop {
			behBtns = append(behBtns, rowBtn{"b_top", "趴窗顶", "menu_beh", "peek_window_top"})
		}
		if in.Menu.Caps.HasPeekBottom {
			behBtns = append(behBtns, rowBtn{"b_bot", "趴任务栏", "menu_beh", "peek_bottom"})
		}
		var behRows [][]rowBtn
		if len(behBtns) > 0 {
			behBtns = append(behBtns, rowBtn{"b_home", "回工位", "menu_beh", "home"})
			for i := 0; i < len(behBtns); i += 3 {
				end := min(len(behBtns), i+3)
				behRows = append(behRows, behBtns[i:end])
			}
		}

		hasAutoToggle := in.Menu.Caps.HasStroll || in.Menu.Caps.HasPeekSide || in.Menu.Caps.HasPeekTop || in.Menu.Caps.HasPeekBottom
		hasPackSwitch := in.Menu.Caps.PackCount > 1

		toggleCount := 1 // pin
		if hasAutoToggle {
			toggleCount++
		}
		plainCount := 3 // settings + hide + quit
		if hasPackSwitch {
			plainCount++
		}
		sepCount := 1
		if len(behRows) > 0 {
			sepCount++
		}
		totalItems := toggleCount + plainCount
		totalRows := len(behRows) + 1 // size row
		const basePad, baseVolumeH, baseItemH, baseRowH, baseSepH, baseGap = 7, 42, 25, 24, 9, 2.5
		baseHeight := float32(basePad*2+baseVolumeH) + float32(totalItems)*baseItemH + float32(totalRows)*baseRowH + float32(sepCount)*baseSepH + float32(totalItems+totalRows+1)*baseGap
		// Fit the entire menu inside the visible part of the avatar window.
		// Clamping only its origin can push settings/hide/quit below the window.
		// Fonts, spacing, controls and hit targets share the same fitted scale.
		menuScale := minF32(sc, minF32(availH/baseHeight, availW/132))
		px := func(v float32) float32 { return v * menuScale }
		pxI := func(v float32) int { return max(1, int(math.Round(float64(px(v))))) }
		mw, mh := minF32(px(164), availW), px(baseHeight)
		pad, volBlockH, itemH, rowH, sepH, gap := px(basePad), px(baseVolumeH), px(baseItemH), px(baseRowH), px(baseSepH), px(baseGap)
		fItem := surf.createFont(int32(pxI(11.5)), fwNormal, false)
		fTag := surf.createFont(int32(pxI(10.0)), fwSemiBold, false)
		fBtn := surf.createFont(int32(pxI(10.5)), fwNormal, false)
		defer procGdipDeleteFont.Call(fItem)
		defer procGdipDeleteFont.Call(fTag)
		defer procGdipDeleteFont.Call(fBtn)

		mx := clampF32(float32(in.Menu.AnchorX), sL, maxF32(sL, W-sR-mw))
		my := clampF32(float32(in.Menu.AnchorY), sT, maxF32(sT, H-sB-mh))

		drawRoundCardSDF(dst, in.WinW, in.WinH, mx, my, mw, mh, px(12), rgba8{22, 20, 38, 251}, rgba8{196, 184, 255, 118}, false, 0, false, 0)

		innerX, innerW, curY := mx+pad, mw-pad*2, my+pad

		// Volume header & draggable 0..100% slider
		vol := max(0, min(100, in.Menu.AudioVolume))
		volHeadH := px(21)
		if in.HoverID == "m_audio" {
			drawRoundCardSDF(dst, in.WinW, in.WinH, innerX, curY, innerW, volHeadH, px(6), rgba8{139, 124, 246, 86}, rgba8{}, false, 0, false, 0)
		}
		surf.drawText("语音音量", fItem, argb(255, 243, 240, 255), rectF{X: innerX + px(7), Y: curY, W: innerW - px(48), H: volHeadH}, stringAlignNear, stringAlignCenter)

		valPillW, valPillH := px(36), px(15)
		valPillX, valPillY := innerX+innerW-valPillW-px(6), curY+(volHeadH-valPillH)*0.5
		valFill, valTxtCol, valTxt := rgba8{255, 255, 255, 36}, argb(200, 235, 232, 255), "静音"
		if vol > 0 {
			valFill, valTxtCol, valTxt = rgba8{124, 106, 246, 224}, argb(255, 255, 255, 255), fmt.Sprintf("%d%%", vol)
		}
		drawRoundCardSDF(dst, in.WinW, in.WinH, valPillX, valPillY, valPillW, valPillH, valPillH*0.5, valFill, rgba8{}, false, 0, false, 0)
		surf.drawText(valTxt, fTag, valTxtCol, rectF{X: valPillX, Y: valPillY - px(0.5), W: valPillW, H: valPillH}, stringAlignCenter, stringAlignCenter)
		hits = append(hits, UIHitRect{ID: "m_audio", Kind: "menu_act", Action: "toggle_audio", X: int(innerX), Y: int(curY), W: int(innerW), H: int(volHeadH)})

		trackPadX := px(9)
		trackX, trackW, trackH := innerX+trackPadX, innerW-trackPadX*2, px(5)
		sliderAreaY, sliderAreaH := curY+volHeadH+px(2), volBlockH-volHeadH-px(2)
		trackY := sliderAreaY + (sliderAreaH-trackH)*0.5
		drawRoundCardSDF(dst, in.WinW, in.WinH, trackX, trackY, trackW, trackH, trackH*0.5, rgba8{255, 255, 255, 44}, rgba8{}, false, 0, false, 0)
		volFrac := float32(vol) / 100.0
		if fillW := trackW * volFrac; fillW >= px(4) {
			drawRoundCardSDF(dst, in.WinW, in.WinH, trackX, trackY, fillW, trackH, trackH*0.5, rgba8{124, 106, 246, 242}, rgba8{}, false, 0, false, 0)
		}
		knobD := px(12)
		if in.HoverID == "m_vol_slider" {
			knobD = px(13.5)
		}
		knobBorder := rgba8{124, 106, 246, 240}
		if vol == 0 {
			knobBorder = rgba8{160, 154, 188, 220}
		}
		drawRoundCardSDF(dst, in.WinW, in.WinH, trackX+trackW*volFrac-knobD*0.5, trackY+trackH*0.5-knobD*0.5, knobD, knobD, knobD*0.5, rgba8{248, 246, 255, 255}, knobBorder, false, 0, false, 0)
		hits = append(hits, UIHitRect{ID: "m_vol_slider", Kind: "menu_vol_slider", Action: "set_volume", X: int(trackX), Y: int(sliderAreaY - px(2)), W: int(trackW), H: int(sliderAreaH + px(4))})
		curY += volBlockH + gap

		drawToggleItem := func(id, label, act string, on bool) {
			if in.HoverID == id {
				drawRoundCardSDF(dst, in.WinW, in.WinH, innerX, curY, innerW, itemH, px(7), rgba8{139, 124, 246, 98}, rgba8{}, false, 0, false, 0)
			}
			surf.drawText(label, fItem, argb(255, 243, 240, 255), rectF{X: innerX + px(7), Y: curY, W: innerW - px(42), H: itemH}, stringAlignNear, stringAlignCenter)
			pillW, pillH := px(26), px(16)
			pillX, pillY := innerX+innerW-pillW-px(6), curY+(itemH-pillH)*0.5
			pillFill, pillCol, pillTxt := rgba8{255, 255, 255, 36}, argb(200, 235, 232, 255), "关"
			if on {
				pillFill, pillCol, pillTxt = rgba8{124, 106, 246, 224}, argb(255, 255, 255, 255), "开"
			}
			drawRoundCardSDF(dst, in.WinW, in.WinH, pillX, pillY, pillW, pillH, pillH*0.5, pillFill, rgba8{}, false, 0, false, 0)
			surf.drawText(pillTxt, fTag, pillCol, rectF{X: pillX, Y: pillY - px(0.5), W: pillW, H: pillH}, stringAlignCenter, stringAlignCenter)
			hits = append(hits, UIHitRect{ID: id, Kind: "menu_act", Action: act, X: int(innerX), Y: int(curY), W: int(innerW), H: int(itemH)})
			curY += itemH + gap
		}

		drawPlainItem := func(id, label, act string) {
			if in.HoverID == id {
				drawRoundCardSDF(dst, in.WinW, in.WinH, innerX, curY, innerW, itemH, px(7), rgba8{139, 124, 246, 98}, rgba8{}, false, 0, false, 0)
			}
			surf.drawText(label, fItem, argb(255, 243, 240, 255), rectF{X: innerX + px(7), Y: curY, W: innerW - px(14), H: itemH}, stringAlignNear, stringAlignCenter)
			hits = append(hits, UIHitRect{ID: id, Kind: "menu_act", Action: act, X: int(innerX), Y: int(curY), W: int(innerW), H: int(itemH)})
			curY += itemH + gap
		}

		drawBtnRow := func(btns []rowBtn) {
			btnGap := px(4)
			bw := (innerW - px(4) - btnGap*float32(len(btns)-1)) / float32(len(btns))
			bx := innerX + px(2)
			for _, b := range btns {
				bFill, bBorder := rgba8{255, 255, 255, 28}, rgba8{205, 196, 255, 62}
				if in.HoverID == b.id {
					bFill, bBorder = rgba8{139, 124, 246, 148}, rgba8{224, 214, 255, 160}
				}
				drawRoundCardSDF(dst, in.WinW, in.WinH, bx, curY, bw, rowH, px(6), bFill, bBorder, false, 0, false, 0)
				surf.drawText(b.label, fBtn, argb(255, 243, 240, 255), rectF{X: bx, Y: curY, W: bw, H: rowH}, stringAlignCenter, stringAlignCenter)
				hits = append(hits, UIHitRect{ID: b.id, Kind: b.kind, Action: b.kind, Value: b.val, X: int(bx), Y: int(curY), W: int(bw), H: int(rowH)})
				bx += bw + btnGap
			}
			curY += rowH + gap
		}

		if hasAutoToggle {
			drawToggleItem("m_stroll", "遛弯 / 趴边", "toggle_stroll", in.Menu.StrollEnabled)
		}
		drawToggleItem("m_pin", "始终置顶", "toggle_pin", in.Menu.Pinned)

		if len(behRows) > 0 {
			drawHLine(dst, in.WinW, in.WinH, int(innerX+px(5)), int(innerX+innerW-px(5)), int(curY+sepH*0.5), rgba8{255, 255, 255, 32})
			curY += sepH
			for _, r := range behRows {
				drawBtnRow(r)
			}
		}

		drawHLine(dst, in.WinW, in.WinH, int(innerX+px(5)), int(innerX+innerW-px(5)), int(curY+sepH*0.5), rgba8{255, 255, 255, 32})
		curY += sepH
		drawBtnRow([]rowBtn{{"s_s", "小", "menu_size", "s"}, {"s_m", "中", "menu_size", "m"}, {"s_l", "大", "menu_size", "l"}})

		if hasPackSwitch {
			drawPlainItem("m_next_pack", "切换形象包 ↻", "cycle_pack")
		}
		drawPlainItem("m_settings", "设置…", "open_settings")
		drawPlainItem("m_hide", "收到托盘", "hide")
		drawPlainItem("m_quit", "退出 AAF", "quit")
	}

	// Subtle corner drag-resize handle when hovered/resizing in standing mode.
	if (in.Hovered || in.Resizing) && !in.Menu.Open && !in.InboxOpen && stage.IsStandingFullBody(in.Behavior) {
		gSz := px(20)
		gx := float32(in.WinW) - gSz - px(6)
		gy := float32(in.WinH) - gSz - px(6)
		if gx > px(8) && gy > px(8) {
			activeGrip := in.Resizing || in.HoverID == "resize_grip"
			fill := rgba8{28, 25, 42, 130}
			border := rgba8{216, 206, 255, 115}
			strokeCol := rgba8{235, 228, 255, 175}
			if activeGrip {
				fill = rgba8{124, 106, 246, 185}
				border = rgba8{238, 232, 255, 220}
				strokeCol = rgba8{255, 255, 255, 240}
			}
			drawRoundCardSDF(dst, in.WinW, in.WinH, gx, gy, gSz, gSz, px(6), fill, border, false, 0, false, 0)
			// Draw two crisp diagonal grip ticks inside the corner handle
			for k := 0; k < 2; k++ {
				off := float32(k) * px(4.5)
				steps := int(px(6))
				if steps < 4 {
					steps = 4
				}
				for s := 0; s <= steps; s++ {
					t := float32(s) / float32(steps)
					pxX := int(gx + gSz - px(5) - off - t*px(5.5))
					pxY := int(gy + gSz - px(5) - (1.0-t)*px(5.5) - off)
					if pxX >= 0 && pxX < in.WinW && pxY >= 0 && pxY < in.WinH {
						blendPremulOver(dst, (pxY*in.WinW+pxX)*4, float32(strokeCol.R)/255, float32(strokeCol.G)/255, float32(strokeCol.B)/255, float32(strokeCol.A)/255)
					}
				}
			}
			hits = append(hits, UIHitRect{
				ID:   "resize_grip",
				Kind: "resize_grip",
				X:    int(gx - px(3)),
				Y:    int(gy - px(3)),
				W:    int(gSz + px(6)),
				H:    int(gSz + px(6)),
			})
		}
	}

	return hits
}
