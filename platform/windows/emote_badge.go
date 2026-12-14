//go:build windows

package windows

import (
	"math"
)

func sdSegment(px, py, ax, ay, bx, by float32) float32 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	denom := bax*bax + bay*bay
	if denom < 1e-6 {
		return float32(math.Hypot(float64(pax), float64(pay)))
	}
	h := (pax*bax + pay*bay) / denom
	if h < 0 {
		h = 0
	} else if h > 1 {
		h = 1
	}
	dx := pax - bax*h
	dy := pay - bay*h
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func sdTaperedCapsule(px, py, ax, ay, rA, bx, by, rB float32) float32 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	denom := bax*bax + bay*bay
	var h float32
	if denom >= 1e-6 {
		h = (pax*bax + pay*bay) / denom
		if h < 0 {
			h = 0
		} else if h > 1 {
			h = 1
		}
	}
	dx := pax - bax*h
	dy := pay - bay*h
	r := rA + (rB-rA)*h
	return float32(math.Sqrt(float64(dx*dx+dy*dy))) - r
}

func sdStar4(px, py, cx, cy, r float32) float32 {
	if r <= 0.5 {
		return 1e4
	}
	x := float32(math.Abs(float64(px-cx))) / r
	y := float32(math.Abs(float64(py-cy))) / r
	v := float32(math.Pow(float64(x), 0.62) + math.Pow(float64(y), 0.62))
	return (v - 1.0) * r * 0.48
}

func sdAnimeGlyph(kind string, u, v float32) float32 {
	switch kind {
	case "asking":
		d := sdSegment(u, v, -0.34, -0.26, -0.26, -0.52) - 0.145
		d = minF32(d, sdSegment(u, v, -0.26, -0.52, 0.04, -0.60)-0.15)
		d = minF32(d, sdSegment(u, v, 0.04, -0.60, 0.34, -0.44)-0.155)
		d = minF32(d, sdSegment(u, v, 0.34, -0.44, 0.30, -0.14)-0.15)
		d = minF32(d, sdSegment(u, v, 0.30, -0.14, 0.02, 0.04)-0.145)
		d = minF32(d, sdSegment(u, v, 0.02, 0.04, 0.00, 0.22)-0.14)
		dot := float32(math.Hypot(float64(u-0.01), float64(v-0.56))) - 0.165
		return minF32(d, dot)
	case "error":
		bar := sdTaperedCapsule(u, v, 0.0, -0.52, 0.185, 0.0, 0.16, 0.115)
		dot := float32(math.Hypot(float64(u), float64(v-0.55))) - 0.165
		return minF32(bar, dot)
	default:
		leg1 := sdTaperedCapsule(u, v, -0.44, 0.04, 0.145, -0.10, 0.40, 0.165)
		leg2 := sdTaperedCapsule(u, v, -0.10, 0.40, 0.165, 0.48, -0.38, 0.15)
		return minF32(leg1, leg2)
	}
}

func minF32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerpU8(a, b uint8, t float32) float32 {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return (float32(a) + (float32(b)-float32(a))*t) / 255.0
}

type animeEmotePalette struct {
	topRGB    [3]uint8
	botRGB    [3]uint8
	glowRGB   [3]uint8
	inkRGB    [3]uint8
	sparkRGB  [3]uint8
	shadowRGB [3]uint8
}

func paletteForEmote(state string) animeEmotePalette {
	switch state {
	case "asking":
		return animeEmotePalette{
			topRGB:    [3]uint8{186, 158, 255},
			botRGB:    [3]uint8{124, 92, 246},
			glowRGB:   [3]uint8{180, 148, 255},
			inkRGB:    [3]uint8{52, 34, 108},
			sparkRGB:  [3]uint8{255, 242, 182},
			shadowRGB: [3]uint8{76, 46, 168},
		}
	case "error":
		return animeEmotePalette{
			topRGB:    [3]uint8{255, 146, 174},
			botRGB:    [3]uint8{240, 68, 114},
			glowRGB:   [3]uint8{255, 112, 148},
			inkRGB:    [3]uint8{112, 24, 54},
			sparkRGB:  [3]uint8{255, 232, 176},
			shadowRGB: [3]uint8{176, 28, 72},
		}
	default:
		return animeEmotePalette{
			topRGB:    [3]uint8{128, 244, 206},
			botRGB:    [3]uint8{38, 198, 164},
			glowRGB:   [3]uint8{102, 238, 196},
			inkRGB:    [3]uint8{20, 82, 76},
			sparkRGB:  [3]uint8{255, 246, 196},
			shadowRGB: [3]uint8{18, 132, 110},
		}
	}
}

func drawAnimeOverheadEmote(
	dst []byte, winW, winH int,
	cx, cy, sc float32,
	state string, count int, timeSec float32,
	hovered bool, tailOnRight bool,
) UIHitRect {
	px := func(v float32) float32 { return v * sc }
	pal := paletteForEmote(state)

	var bobY, tiltRad, scaleX, scaleY float32
	scaleX, scaleY = 1.0, 1.0
	switch state {
	case "asking":
		s := float32(math.Sin(float64(timeSec) * 3.4))
		bobY = -float32(math.Abs(float64(s))) * px(3.4)
		tiltRad = 0.14 + s*0.12
		scaleX = 1.0 + 0.035*float32(math.Cos(float64(timeSec)*3.4))
		scaleY = 1.0 - 0.03*float32(math.Cos(float64(timeSec)*3.4))
	case "error":
		phase := float32(math.Mod(float64(timeSec), 1.85))
		var hop float32
		if phase < 0.28 {
			hop = float32(math.Sin(float64(phase/0.28) * math.Pi))
		} else if phase >= 0.34 && phase < 0.58 {
			hop = float32(math.Sin(float64((phase-0.34)/0.24)*math.Pi)) * 0.72
		}
		bobY = -hop * px(5.0)
		tiltRad = float32(math.Sin(float64(timeSec)*8.5)) * 0.06 * hop
		scaleY = 1.0 + 0.09*hop
		scaleX = 1.0 - 0.06*hop
	default:
		bobY = float32(math.Sin(float64(timeSec)*3.2)) * px(3.0)
		tiltRad = float32(math.Sin(float64(timeSec)*2.1)) * 0.055
		pulse := float32(math.Sin(float64(timeSec)*3.2 - 0.7))
		scaleX = 1.0 + 0.035*pulse
		scaleY = 1.0 + 0.035*pulse
	}
	if hovered {
		scaleX *= 1.09
		scaleY *= 1.09
	}

	acx := cx
	acy := cy + bobY
	hw := px(17.5) * scaleX
	hh := px(16.0) * scaleY
	cornerR := px(11.5) * minF32(scaleX, scaleY)
	whiteRim := px(2.3)
	inkRim := px(1.25)
	glowSpread := px(5.5)

	cosT := float32(math.Cos(float64(-tiltRad)))
	sinT := float32(math.Sin(float64(-tiltRad)))

	tailSign := float32(-1.0)
	if tailOnRight {
		tailSign = 1.0
	}
	tAx, tAy := tailSign*hw*0.42, hh*0.72
	tBx, tBy := tailSign*hw*0.86, hh*1.24

	pad := int(math.Ceil(float64(hw + glowSpread + px(14))))
	x0 := max(0, int(acx)-pad)
	y0 := max(0, int(acy)-pad)
	x1 := min(winW, int(acx)+pad)
	y1 := min(winH, int(acy)+pad)

	sp1Phase := float32(0.45 + 0.55*math.Abs(math.Sin(float64(timeSec)*3.6)))
	sp2Phase := float32(0.35 + 0.65*math.Abs(math.Sin(float64(timeSec)*3.6+1.7)))
	sp1X, sp1Y := acx+hw+px(4.5), acy-hh-px(1.5)
	sp2X, sp2Y := acx-hw-px(3.5), acy-hh*0.35
	sp1R := px(5.6) * sp1Phase
	sp2R := px(4.0) * sp2Phase
	if tailOnRight {
		sp1X = acx - hw - px(4.5)
		sp2X = acx + hw + px(3.5)
	}

	errRayAlpha := float32(0)
	if state == "error" {
		errRayAlpha = float32(0.55 + 0.45*math.Sin(float64(timeSec)*7.5))
	}
	glyphScale := minF32(hw, hh) * 0.62

	for y := y0; y < y1; y++ {
		py := float32(y) + 0.5
		rowOff := y * winW * 4
		for x := x0; x < x1; x++ {
			pxF := float32(x) + 0.5
			dx := pxF - acx
			dy := py - acy
			lx := dx*cosT - dy*sinT
			ly := dx*sinT + dy*cosT

			dBox := sdRoundBox(lx, ly, 0, 0, hw, hh, cornerR)
			dTail := sdTaperedCapsule(lx, ly, tAx, tAy, px(4.6), tBx, tBy, px(1.2))
			dShape := minF32(dBox, dTail)
			off := rowOff + x*4

			dOuter := dShape - whiteRim - inkRim
			if dOuter > 0 && dOuter < glowSpread {
				gt := 1.0 - dOuter/glowSpread
				ga := gt * gt * 0.34
				if hovered {
					ga *= 1.4
				}
				blendPremulOver(dst, off, float32(pal.glowRGB[0])/255.0, float32(pal.glowRGB[1])/255.0, float32(pal.glowRGB[2])/255.0, ga)
			}
			if dOuter < 1.0 {
				if covOuter := clampF32(0.5-dOuter, 0, 1); covOuter > 0.002 {
					blendPremulOver(dst, off, float32(pal.inkRGB[0])/255.0, float32(pal.inkRGB[1])/255.0, float32(pal.inkRGB[2])/255.0, covOuter*0.92)
				}
			}
			dWhite := dShape - whiteRim
			if dWhite < 1.0 {
				if covW := clampF32(0.5-dWhite, 0, 1); covW > 0.002 {
					blendPremulOver(dst, off, 1.0, 0.992, 0.975, covW)
				}
			}
			if dShape < 1.0 {
				if covFill := clampF32(0.5-dShape, 0, 1); covFill > 0.002 {
					gradT := (ly + hh) / (2 * hh)
					blendPremulOver(dst, off, lerpU8(pal.topRGB[0], pal.botRGB[0], gradT), lerpU8(pal.topRGB[1], pal.botRGB[1], gradT), lerpU8(pal.topRGB[2], pal.botRGB[2], gradT), covFill)

					hlDx := (lx + hw*0.18) / (hw * 0.62)
					hlDy := (ly + hh*0.54) / (hh * 0.28)
					if hlD2 := hlDx*hlDx + hlDy*hlDy; hlD2 < 1.0 {
						blendPremulOver(dst, off, 1.0, 1.0, 1.0, (1.0-hlD2)*0.34*covFill)
					}

					u := lx / glyphScale
					v := ly / glyphScale
					dGlyphSh := sdAnimeGlyph(state, u-0.06, v-0.09) * glyphScale
					if dGlyphSh < 1.0 {
						blendPremulOver(dst, off, float32(pal.shadowRGB[0])/255.0, float32(pal.shadowRGB[1])/255.0, float32(pal.shadowRGB[2])/255.0, clampF32(0.5-dGlyphSh, 0, 1)*0.42*covFill)
					}
					dGlyph := sdAnimeGlyph(state, u, v) * glyphScale
					if dGlyph < 1.0 {
						blendPremulOver(dst, off, 1.0, 0.996, 0.99, clampF32(0.5-dGlyph, 0, 1)*covFill)
					}
				}
			}

			if dS1 := sdStar4(pxF, py, sp1X, sp1Y, sp1R); dS1 < 1.0 {
				blendPremulOver(dst, off, float32(pal.sparkRGB[0])/255.0, float32(pal.sparkRGB[1])/255.0, float32(pal.sparkRGB[2])/255.0, clampF32(0.5-dS1, 0, 1)*(0.72+0.28*sp1Phase))
			}
			if dS2 := sdStar4(pxF, py, sp2X, sp2Y, sp2R); dS2 < 1.0 {
				blendPremulOver(dst, off, 1.0, 0.98, 0.92, clampF32(0.5-dS2, 0, 1)*(0.65+0.35*sp2Phase))
			}
			if errRayAlpha > 0.05 {
				r1 := sdSegment(pxF, py, acx+hw*0.95, acy-hh*0.95, acx+hw*1.32, acy-hh*1.28) - px(1.3)
				r2 := sdSegment(pxF, py, acx+hw*1.12, acy-hh*0.42, acx+hw*1.52, acy-hh*0.58) - px(1.15)
				if dRay := minF32(r1, r2); dRay < 1.0 {
					blendPremulOver(dst, off, float32(pal.sparkRGB[0])/255.0, float32(pal.sparkRGB[1])/255.0, float32(pal.sparkRGB[2])/255.0, clampF32(0.5-dRay, 0, 1)*errRayAlpha)
				}
			}
		}
	}

	if count > 1 {
		drawAnimeCountSticker(dst, winW, winH, acx+hw*0.86, acy+hh*0.78, sc, count)
	}

	hitPad := px(5)
	return UIHitRect{
		ID:     "badge_toggle",
		Kind:   "badge_toggle",
		Action: "toggle_inbox",
		X:      int(acx - hw - hitPad),
		Y:      int(acy - hh - hitPad),
		W:      int((hw + hitPad) * 2),
		H:      int((hh + hitPad) * 2),
	}
}

func sdAnimeDigit(ch byte, u, v float32) float32 {
	const r = float32(0.185)
	switch ch {
	case '2':
		d := sdSegment(u, v, -0.36, -0.36, -0.18, -0.58) - r
		d = minF32(d, sdSegment(u, v, -0.18, -0.58, 0.18, -0.58)-r)
		d = minF32(d, sdSegment(u, v, 0.18, -0.58, 0.38, -0.34)-r)
		d = minF32(d, sdSegment(u, v, 0.38, -0.34, 0.24, -0.04)-r)
		d = minF32(d, sdSegment(u, v, 0.24, -0.04, -0.38, 0.56)-r)
		return minF32(d, sdSegment(u, v, -0.38, 0.56, 0.40, 0.56)-r)
	case '3':
		d := sdSegment(u, v, -0.34, -0.44, -0.10, -0.58) - r
		d = minF32(d, sdSegment(u, v, -0.10, -0.58, 0.22, -0.56)-r)
		d = minF32(d, sdSegment(u, v, 0.22, -0.56, 0.36, -0.32)-r)
		d = minF32(d, sdSegment(u, v, 0.36, -0.32, 0.04, -0.04)-r)
		d = minF32(d, sdSegment(u, v, -0.06, -0.04, 0.14, -0.02)-r)
		d = minF32(d, sdSegment(u, v, 0.14, -0.02, 0.38, 0.24)-r)
		d = minF32(d, sdSegment(u, v, 0.38, 0.24, 0.20, 0.56)-r)
		d = minF32(d, sdSegment(u, v, 0.20, 0.56, -0.18, 0.58)-r)
		return minF32(d, sdSegment(u, v, -0.18, 0.58, -0.36, 0.44)-r)
	case '4':
		d := sdSegment(u, v, 0.18, -0.58, -0.40, 0.16) - r
		d = minF32(d, sdSegment(u, v, -0.40, 0.16, 0.42, 0.16)-r)
		return minF32(d, sdSegment(u, v, 0.20, -0.58, 0.20, 0.58)-r)
	case '5':
		d := sdSegment(u, v, 0.34, -0.56, -0.30, -0.56) - r
		d = minF32(d, sdSegment(u, v, -0.30, -0.56, -0.32, -0.06)-r)
		d = minF32(d, sdSegment(u, v, -0.32, -0.06, 0.14, -0.08)-r)
		d = minF32(d, sdSegment(u, v, 0.14, -0.08, 0.38, 0.16)-r)
		d = minF32(d, sdSegment(u, v, 0.38, 0.16, 0.24, 0.52)-r)
		d = minF32(d, sdSegment(u, v, 0.24, 0.52, -0.14, 0.58)-r)
		return minF32(d, sdSegment(u, v, -0.14, 0.58, -0.36, 0.44)-r)
	case '6':
		d := sdSegment(u, v, 0.26, -0.56, -0.12, -0.52) - r
		d = minF32(d, sdSegment(u, v, -0.12, -0.52, -0.38, -0.10)-r)
		d = minF32(d, sdSegment(u, v, -0.38, -0.10, -0.36, 0.32)-r)
		d = minF32(d, sdSegment(u, v, -0.36, 0.32, -0.04, 0.58)-r)
		d = minF32(d, sdSegment(u, v, -0.04, 0.58, 0.32, 0.42)-r)
		d = minF32(d, sdSegment(u, v, 0.32, 0.42, 0.34, 0.08)-r)
		d = minF32(d, sdSegment(u, v, 0.34, 0.08, 0.04, -0.08)-r)
		return minF32(d, sdSegment(u, v, 0.04, -0.08, -0.34, 0.06)-r)
	case '7':
		d := sdSegment(u, v, -0.36, -0.56, 0.38, -0.56) - r
		return minF32(d, sdSegment(u, v, 0.38, -0.56, -0.10, 0.58)-r)
	case '8':
		top := float32(math.Abs(math.Hypot(float64(u), float64(v+0.28))-0.29)) - r*0.88
		bot := float32(math.Abs(math.Hypot(float64(u), float64(v-0.27))-0.32)) - r*0.88
		return minF32(top, bot)
	case '9':
		return sdAnimeDigit('6', -u, -v)
	case '+':
		h := sdSegment(u, v, -0.36, 0.0, 0.36, 0.0) - r*0.92
		vt := sdSegment(u, v, 0.0, -0.36, 0.0, 0.36) - r*0.92
		return minF32(h, vt)
	default:
		return 1e4
	}
}

func drawAnimeCountSticker(dst []byte, winW, winH int, cx, cy, sc float32, count int) {
	px := func(v float32) float32 { return v * sc }
	isPlus := count > 9
	hw, hh := px(8.8), px(8.8)
	if isPlus {
		hw = px(12.2)
	}
	whiteRim, inkRim := px(1.9), px(1.1)

	pad := int(math.Ceil(float64(hw + whiteRim + inkRim + 3)))
	x0, y0 := max(0, int(cx)-pad), max(0, int(cy)-pad)
	x1, y1 := min(winW, int(cx)+pad), min(winH, int(cy)+pad)

	digitCh := byte('0' + count)
	if isPlus {
		digitCh = '9'
	}
	gScale := hh * 0.64

	for y := y0; y < y1; y++ {
		py := float32(y) + 0.5
		rowOff := y * winW * 4
		for x := x0; x < x1; x++ {
			lx, ly := float32(x)+0.5-cx, py-cy
			d := sdRoundBox(lx, ly, 0, 0, hw, hh, hh)
			dOuter := d - whiteRim - inkRim
			if dOuter > 1.2 {
				continue
			}
			off := rowOff + x*4
			if dOuter < 1.0 {
				blendPremulOver(dst, off, 96.0/255.0, 44.0/255.0, 24.0/255.0, clampF32(0.5-dOuter, 0, 1)*0.92)
			}
			if dWhite := d - whiteRim; dWhite < 1.0 {
				blendPremulOver(dst, off, 1.0, 0.992, 0.975, clampF32(0.5-dWhite, 0, 1))
			}
			if d < 1.0 {
				cov := clampF32(0.5-d, 0, 1)
				gt := (ly + hh) / (2 * hh)
				blendPremulOver(dst, off, lerpU8(255, 245, gt), lerpU8(236, 158, gt), lerpU8(148, 36, gt), cov)
				hlDx := (lx + hw*0.14) / (hw * 0.66)
				hlDy := (ly + hh*0.50) / (hh * 0.30)
				if hlD2 := hlDx*hlDx + hlDy*hlDy; hlD2 < 1.0 {
					blendPremulOver(dst, off, 1.0, 1.0, 1.0, (1.0-hlD2)*0.42*cov)
				}
				var dG float32
				if !isPlus {
					dG = sdAnimeDigit(digitCh, lx/gScale, ly/gScale) * gScale
				} else {
					d1 := sdAnimeDigit('9', (lx+px(3.2))/(gScale*0.86), ly/(gScale*0.86)) * (gScale * 0.86)
					d2 := sdAnimeDigit('+', (lx-px(4.2))/(gScale*0.76), ly/(gScale*0.76)) * (gScale * 0.76)
					dG = minF32(d1, d2)
				}
				if dG < 1.0 {
					blendPremulOver(dst, off, 78.0/255.0, 32.0/255.0, 16.0/255.0, clampF32(0.5-dG, 0, 1)*cov)
				}
			}
		}
	}
}

func drawMiniAnimeEmote(dst []byte, winW, winH int, cx, cy, r float32, state string) {
	pal := paletteForEmote(state)
	pad := int(math.Ceil(float64(r + 3)))
	x0, y0 := max(0, int(cx)-pad), max(0, int(cy)-pad)
	x1, y1 := min(winW, int(cx)+pad), min(winH, int(cy)+pad)
	gScale := r * 0.62

	for y := y0; y < y1; y++ {
		py := float32(y) + 0.5
		rowOff := y * winW * 4
		for x := x0; x < x1; x++ {
			dx, dy := float32(x)+0.5-cx, py-cy
			d := float32(math.Sqrt(float64(dx*dx+dy*dy))) - r
			if d > 1.8 {
				continue
			}
			off := rowOff + x*4
			if dRim := d - 1.2; dRim < 1.0 {
				blendPremulOver(dst, off, 1.0, 0.99, 0.97, clampF32(0.5-dRim, 0, 1)*0.92)
			}
			if d < 1.0 {
				cov := clampF32(0.5-d, 0, 1)
				gradT := (dy + r) / (2 * r)
				blendPremulOver(dst, off, lerpU8(pal.topRGB[0], pal.botRGB[0], gradT), lerpU8(pal.topRGB[1], pal.botRGB[1], gradT), lerpU8(pal.topRGB[2], pal.botRGB[2], gradT), cov)
				if dG := sdAnimeGlyph(state, dx/gScale, dy/gScale) * gScale; dG < 1.0 {
					blendPremulOver(dst, off, 1.0, 0.996, 0.99, clampF32(0.5-dG, 0, 1)*cov)
				}
			}
		}
	}
}
