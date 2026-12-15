//go:build windows

package windows

import (
	"math"
	"runtime"
	"sync"

	"github.com/WittyRyuji/AgentAvatarFramework/core/multiagent"
)

// RenderParams carries per-frame animation & multi-agent fairy-glow compositing inputs.
type RenderParams struct {
	Scale          float32 // 0.35..1.0 (perching scale pivoted at (0.5, 0.352))
	ContentScale   float32 // optional Studio-authored zoom inside canvas (default 1.0)
	ContentOffsetX float32 // optional Studio-authored normalized X pan (-0.6..0.6)
	ContentOffsetY float32 // optional Studio-authored normalized Y pan (-0.6..0.6)
	Bounce         float32 // L2D touch squash-and-stretch impulse
	Warp           float32 // 0 = normal character, 1 = condensed starlight orb
	TimeSec        float32 // elapsed seconds for orb flare & fairy wisp shimmer
	MultiAgent     multiagent.SceneFrame
}

func smoothstep32(edge0, edge1, x float32) float32 {
	t := (x - edge0) / (edge1 - edge0)
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3.0 - 2.0*t)
}

// chromaKeyRGBA executes smooth YCbCr chroma-key + boundary-aware green-spill suppression,
// or preserves native PNG alpha when keyEnabled is false. Returns premultiplied (r, g, b, a).
func chromaKeyRGBA(r, g, b, srcA float32, keyEnabled bool) (float32, float32, float32, float32) {
	if !keyEnabled {
		if srcA <= 0.004 {
			return 0, 0, 0, 0
		}
		return r * srcA, g * srcA, b * srcA, srcA
	}
	maxRB := r
	if b > maxRB {
		maxRB = b
	}
	gDom := g - maxRB
	if gDom <= -0.04 {
		return r, g, b, 1.0
	}

	cb := -0.168736*r - 0.331264*g + 0.5*b
	cr := 0.5*r - 0.418688*g - 0.081312*b
	dcb := cb + 0.331264
	dcr := cr + 0.418688
	distSq := dcb*dcb + dcr*dcr
	if distSq >= 0.2116 {
		if g > maxRB {
			spill := g - maxRB
			g = maxRB + spill*0.05
			r += spill * 0.04
			if r > 1 {
				r = 1
			}
			b += spill * 0.06
			if b > 1 {
				b = 1
			}
		}
		return r, g, b, 1.0
	}

	dist := float32(math.Sqrt(float64(distSq)))
	aDist := smoothstep32(0.26, 0.46, dist)
	aDom := 1.0 - smoothstep32(0.05, 0.24, gDom)
	alpha := aDist
	if d := aDom * 0.94; d > alpha {
		alpha = d
	}
	if gDom > 0.10 && dist < 0.36 {
		sup := 1.0 - smoothstep32(0.10, 0.22, gDom)*(1.0-smoothstep32(0.24, 0.36, dist))
		alpha *= sup
	}
	if alpha < 0.92 {
		alpha = smoothstep32(0.08, 0.92, alpha)
	}
	if alpha <= 0.008 {
		return 0, 0, 0, 0
	}
	if alpha > 1 {
		alpha = 1
	}

	if alpha < 0.995 {
		// Over a #00FF00 green screen (R=0, G=1, B=0), observed R and B are already premultiplied
		// by coverage alpha (R_obs = alpha * R_fg, B_obs = alpha * B_fg), while G_obs = alpha * G_fg + (1 - alpha).
		// Recovering premultiplied foreground directly avoids double-premultiplying (alpha^2) dark/black halos!
		pr := r
		if pr > alpha {
			pr = alpha
		}
		pb := b
		if pb > alpha {
			pb = alpha
		}
		maxRBp := pr
		if pb > maxRBp {
			maxRBp = pb
		}
		pg := g - (1.0 - alpha)
		if pg < 0 {
			pg = 0
		}
		if pg > alpha {
			pg = alpha
		}
		if pg > maxRBp {
			spill := pg - maxRBp
			keep := float32(0.05)
			if alpha < 0.95 {
				keep = 0.0
			}
			pg = maxRBp + spill*keep
		}
		// Prevent pure-green residual noise with zero R/B from leaving faint dark alpha pixels.
		if maxRBp <= 0.004 && pg <= 0.004 && g > 0.25 && alpha < 0.35 {
			return 0, 0, 0, 0
		}
		return pr, pg, pb, alpha
	}

	if g > maxRB {
		spill := g - maxRB
		g = maxRB + spill*0.05
		r += spill * 0.04
		if r > 1 {
			r = 1
		}
		b += spill * 0.06
		if b > 1 {
			b = 1
		}
	}
	return r, g, b, 1.0
}

// sampleFrameRGBA bilinearly samples a VideoFrame (NV12 BT.601 limited-range or straight BGRA).
func sampleFrameRGBA(fr *VideoFrame, u, v float32) (float32, float32, float32, float32) {
	if fr.Width < 2 || fr.Height < 2 {
		if len(fr.Data) >= 4 && !fr.IsNV12 {
			const inv255 = float32(1.0 / 255.0)
			return float32(fr.Data[2]) * inv255, float32(fr.Data[1]) * inv255, float32(fr.Data[0]) * inv255, float32(fr.Data[3]) * inv255
		}
		return 0, 0, 0, 0
	}
	fw := float32(fr.Width - 1)
	fh := float32(fr.Height - 1)
	fx := u * fw
	fy := v * fh
	x0 := int(fx)
	y0 := int(fy)
	if x0 < 0 {
		x0 = 0
	} else if x0 >= fr.Width-1 {
		x0 = fr.Width - 2
	}
	if y0 < 0 {
		y0 = 0
	} else if y0 >= fr.Height-1 {
		y0 = fr.Height - 2
	}
	tx := fx - float32(x0)
	ty := fy - float32(y0)
	if tx < 0 {
		tx = 0
	} else if tx > 1 {
		tx = 1
	}
	if ty < 0 {
		ty = 0
	} else if ty > 1 {
		ty = 1
	}
	x1 := x0 + 1
	y1 := y0 + 1

	data := fr.Data
	stride := fr.Stride

	if fr.IsNV12 {
		row0 := y0 * stride
		row1 := y1 * stride
		y00 := float32(data[row0+x0])
		y10 := float32(data[row0+x1])
		y01 := float32(data[row1+x0])
		y11 := float32(data[row1+x1])
		yv := y00 + (y10-y00)*tx + ((y01+(y11-y01)*tx)-(y00+(y10-y00)*tx))*ty

		uvBase := stride * fr.Height
		ux := fx * 0.5
		uy := fy * 0.5
		ux0 := int(ux)
		uy0 := int(uy)
		halfW := fr.Width >> 1
		halfH := fr.Height >> 1
		if ux0 < 0 {
			ux0 = 0
		} else if ux0 >= halfW-1 {
			ux0 = halfW - 2
		}
		if uy0 < 0 {
			uy0 = 0
		} else if uy0 >= halfH-1 {
			uy0 = halfH - 2
		}
		utx := ux - float32(ux0)
		uty := uy - float32(uy0)
		if utx < 0 {
			utx = 0
		} else if utx > 1 {
			utx = 1
		}
		if uty < 0 {
			uty = 0
		} else if uty > 1 {
			uty = 1
		}
		ux1 := ux0 + 1
		uy1 := uy0 + 1

		uRow0 := uvBase + uy0*stride
		uRow1 := uvBase + uy1*stride
		i00 := uRow0 + (ux0 << 1)
		i10 := uRow0 + (ux1 << 1)
		i01 := uRow1 + (ux0 << 1)
		i11 := uRow1 + (ux1 << 1)

		uTop := float32(data[i00]) + (float32(data[i10])-float32(data[i00]))*utx
		uBot := float32(data[i01]) + (float32(data[i11])-float32(data[i01]))*utx
		uv := uTop + (uBot-uTop)*uty

		vTop := float32(data[i00+1]) + (float32(data[i10+1])-float32(data[i00+1]))*utx
		vBot := float32(data[i01+1]) + (float32(data[i11+1])-float32(data[i01+1]))*utx
		vv := vTop + (vBot-vTop)*uty

		yn := (yv - 16.0) * (1.0 / 219.0)
		cb := (uv - 128.0) * (1.0 / 224.0)
		cr := (vv - 128.0) * (1.0 / 224.0)
		r := yn + 1.402*cr
		g := yn - 0.344136*cb - 0.714136*cr
		b := yn + 1.772*cb
		if r < 0 {
			r = 0
		} else if r > 1 {
			r = 1
		}
		if g < 0 {
			g = 0
		} else if g > 1 {
			g = 1
		}
		if b < 0 {
			b = 0
		} else if b > 1 {
			b = 1
		}
		return r, g, b, 1.0
	}

	i00 := y0*stride + (x0 << 2)
	i10 := y0*stride + (x1 << 2)
	i01 := y1*stride + (x0 << 2)
	i11 := y1*stride + (x1 << 2)
	const inv255 = float32(1.0 / 255.0)
	b0 := float32(data[i00]) + (float32(data[i10])-float32(data[i00]))*tx
	b1 := float32(data[i01]) + (float32(data[i11])-float32(data[i01]))*tx
	g0 := float32(data[i00+1]) + (float32(data[i10+1])-float32(data[i00+1]))*tx
	g1 := float32(data[i01+1]) + (float32(data[i11+1])-float32(data[i01+1]))*tx
	r0 := float32(data[i00+2]) + (float32(data[i10+2])-float32(data[i00+2]))*tx
	r1 := float32(data[i01+2]) + (float32(data[i11+2])-float32(data[i01+2]))*tx
	a0 := float32(data[i00+3]) + (float32(data[i10+3])-float32(data[i00+3]))*tx
	a1 := float32(data[i01+3]) + (float32(data[i11+3])-float32(data[i01+3]))*tx
	return (r0 + (r1-r0)*ty) * inv255, (g0 + (g1-g0)*ty) * inv255, (b0 + (b1-b0)*ty) * inv255, (a0 + (a1-a0)*ty) * inv255
}

func sampleRGSS4(fr *VideoFrame, fuvX, v float32, keyEnabled bool, du, dv float32) (float32, float32, float32, float32) {
	ox1, oy1 := 0.175*du, 0.425*dv
	ox2, oy2 := -0.425*du, 0.175*dv

	sample1 := func(sx, sy float32) (float32, float32, float32, float32) {
		if sx < 0 || sx > 1 || sy < 0 || sy > 1 {
			return 0, 0, 0, 0
		}
		r, g, b, a := sampleFrameRGBA(fr, sx, sy)
		return chromaKeyRGBA(r, g, b, a, keyEnabled)
	}

	r1, g1, b1, a1 := sample1(fuvX+ox1, v+oy1)
	r2, g2, b2, a2 := sample1(fuvX-ox1, v-oy1)
	r3, g3, b3, a3 := sample1(fuvX+ox2, v+oy2)
	r4, g4, b4, a4 := sample1(fuvX-ox2, v-oy2)

	return (r1 + r2 + r3 + r4) * 0.25,
		(g1 + g2 + g3 + g4) * 0.25,
		(b1 + b2 + b3 + b4) * 0.25,
		(a1 + a2 + a3 + a4) * 0.25
}

func sampleKeyedSlot(fr *VideoFrame, u, v float32, keyEnabled, flipX bool, du, dv float32, forceSSAA bool) (float32, float32, float32, float32) {
	if fr == nil || len(fr.Data) == 0 {
		return 0, 0, 0, 0
	}
	fuvX := u
	if flipX {
		fuvX = 1.0 - u
	}
	if fuvX < -du || fuvX > 1.0+du || v < -dv || v > 1.0+dv {
		return 0, 0, 0, 0
	}
	if forceSSAA {
		return sampleRGSS4(fr, fuvX, v, keyEnabled, du, dv)
	}
	if fuvX >= 0 && fuvX <= 1 && v >= 0 && v <= 1 {
		rc, gc, bc, ac := sampleFrameRGBA(fr, fuvX, v)
		kr, kg, kb, ka := chromaKeyRGBA(rc, gc, bc, ac, keyEnabled)
		if ka >= 0.995 || (!keyEnabled && ka <= 0.005) {
			return kr, kg, kb, ka
		}
		return sampleRGSS4(fr, fuvX, v, keyEnabled, du, dv)
	}
	return sampleRGSS4(fr, fuvX, v, keyEnabled, du, dv)
}

func sampleBlended(snap RenderSnapshot, u, v, du, dv float32, forceSSAA bool) (float32, float32, float32, float32) {
	rA, gA, bA, aA := sampleKeyedSlot(snap.FrameA, u, v, snap.KeyA, snap.FlipA, du, dv, forceSSAA)
	if !snap.IsMixing || snap.Mix <= 0.001 || snap.FrameB == nil {
		return rA, gA, bA, aA
	}
	rB, gB, bB, aB := sampleKeyedSlot(snap.FrameB, u, v, snap.KeyB, snap.FlipB, du, dv, forceSSAA)
	m := snap.Mix
	inv := 1.0 - m
	return rA*inv + rB*m, gA*inv + gB*m, bA*inv + bB*m, aA*inv + aB*m
}

func renderNV12FastPath(dst []byte, winW, canvasTop, canvasH int, fr *VideoFrame, keyEnabled, flipX bool) {
	fw, fh, stride := fr.Width, fr.Height, fr.Stride
	halfW, halfH := fw>>1, fh>>1
	uvBase := stride * fh
	data := fr.Data

	type xMap struct {
		x0, x1  int
		tx, itx int
		ux0     int
		uNorm   float32
	}
	xLUT := make([]xMap, winW)
	invW := float32(1.0) / float32(winW)
	fwM1 := float32(fw - 1)
	for cx := 0; cx < winW; cx++ {
		u := (float32(cx) + 0.5) * invW
		if flipX {
			u = 1.0 - u
		}
		fx := u * fwM1
		x0 := int(fx)
		if x0 < 0 {
			x0 = 0
		} else if x0 >= fw-1 {
			x0 = fw - 2
		}
		tx := int((fx-float32(x0))*256.0 + 0.5)
		ux0 := x0 >> 1
		if ux0 >= halfW {
			ux0 = halfW - 1
		}
		xLUT[cx] = xMap{x0: x0, x1: x0 + 1, tx: tx, itx: 256 - tx, ux0: ux0 << 1, uNorm: u}
	}

	du := float32(1.0) / float32(winW)
	dv := float32(1.0) / float32(canvasH)
	invH := dv
	fhM1 := float32(fh - 1)

	isGreenUV := func(uvRow, uxOff int) bool {
		return data[uvRow+uxOff] <= 86 && data[uvRow+uxOff+1] <= 60
	}

	workers := runtime.NumCPU()
	if workers > 2 {
		workers = 2
	}
	if workers < 1 || canvasH < 64 {
		workers = 1
	}

	renderBand := func(yStart, yEnd int) {
		for cy := yStart; cy < yEnd; cy++ {
			v := (float32(cy) + 0.5) * invH
			fy := v * fhM1
			y0 := int(fy)
			if y0 < 0 {
				y0 = 0
			} else if y0 >= fh-1 {
				y0 = fh - 2
			}
			ty := int((fy-float32(y0))*256.0 + 0.5)
			ity := 256 - ty

			row0 := y0 * stride
			row1 := (y0 + 1) * stride
			uy0 := y0 >> 1
			if uy0 >= halfH {
				uy0 = halfH - 1
			}
			uvRow := uvBase + uy0*stride
			uvRowUp := uvRow
			if uy0 > 0 {
				uvRowUp = uvBase + (uy0-1)*stride
			}
			uvRowDn := uvRow
			if uy0+1 < halfH {
				uvRowDn = uvBase + (uy0+1)*stride
			}

			dstRow := (canvasTop + cy) * winW * 4

			for cx := 0; cx < winW; cx++ {
				xm := xLUT[cx]
				off := dstRow + (cx << 2)

				uByte := data[uvRow+xm.ux0]
				vByte := data[uvRow+xm.ux0+1]

				if keyEnabled && uByte <= 84 && vByte <= 58 {
					yCenter := data[row0+xm.x0]
					if yCenter >= 118 && yCenter <= 178 {
						uxL := xm.ux0
						if uxL >= 2 {
							uxL -= 2
						}
						uxR := xm.ux0
						if uxR+2 < halfW*2 {
							uxR += 2
						}
						if isGreenUV(uvRow, uxL) && isGreenUV(uvRow, uxR) && isGreenUV(uvRowUp, xm.ux0) && isGreenUV(uvRowDn, xm.ux0) {
							dst[off], dst[off+1], dst[off+2], dst[off+3] = 0, 0, 0, 0
							continue
						}
					}
					fr, fg, fb, fa := sampleRGSS4(fr, xm.uNorm, v, true, du, dv)
					writePremulBGRA(dst, off, fr, fg, fb, fa)
					continue
				}

				if keyEnabled {
					uxL := xm.ux0
					if uxL >= 2 {
						uxL -= 2
					}
					uxR := xm.ux0
					if uxR+2 < halfW*2 {
						uxR += 2
					}
					if (uByte <= 112 && vByte <= 96) || isGreenUV(uvRow, uxL) || isGreenUV(uvRow, uxR) || isGreenUV(uvRowUp, xm.ux0) || isGreenUV(uvRowDn, xm.ux0) {
						fr, fg, fb, fa := sampleRGSS4(fr, xm.uNorm, v, true, du, dv)
						writePremulBGRA(dst, off, fr, fg, fb, fa)
						continue
					}
				}

				yTop := int(data[row0+xm.x0])*xm.itx + int(data[row0+xm.x1])*xm.tx
				yBot := int(data[row1+xm.x0])*xm.itx + int(data[row1+xm.x1])*xm.tx
				yv := (yTop*ity + yBot*ty + 32768) >> 16

				c := yv - 16
				d := int(uByte) - 128
				e := int(vByte) - 128
				c298 := 298 * c
				rI := (c298 + 409*e + 128) >> 8
				gI := (c298 - 100*d - 208*e + 128) >> 8
				bI := (c298 + 516*d + 128) >> 8

				if keyEnabled {
					maxRB := rI
					if bI > maxRB {
						maxRB = bI
					}
					if gI > maxRB+10 {
						fr, fg, fb, fa := sampleRGSS4(fr, xm.uNorm, v, true, du, dv)
						writePremulBGRA(dst, off, fr, fg, fb, fa)
						continue
					}
				}

				dst[off] = clampByteInt(bI)
				dst[off+1] = clampByteInt(gI)
				dst[off+2] = clampByteInt(rI)
				dst[off+3] = 255
			}
		}
	}

	if workers == 1 {
		renderBand(0, canvasH)
		return
	}
	var wg sync.WaitGroup
	wg.Add(workers)
	band := (canvasH + workers - 1) / workers
	for i := 0; i < workers; i++ {
		y0 := i * band
		y1 := y0 + band
		if y1 > canvasH {
			y1 = canvasH
		}
		if y0 >= y1 {
			wg.Done()
			continue
		}
		go func(a, b int) {
			defer wg.Done()
			renderBand(a, b)
		}(y0, y1)
	}
	wg.Wait()
}

func writePremulBGRA(dst []byte, off int, fr, fg, fb, fa float32) {
	if fa <= 0.006 {
		dst[off], dst[off+1], dst[off+2], dst[off+3] = 0, 0, 0, 0
		return
	}
	if fa > 1 {
		fa = 1
	}
	if fr > fa {
		fr = fa
	}
	if fg > fa {
		fg = fa
	}
	if fb > fa {
		fb = fa
	}
	dst[off] = uint8(fb*255.0 + 0.5)
	dst[off+1] = uint8(fg*255.0 + 0.5)
	dst[off+2] = uint8(fr*255.0 + 0.5)
	dst[off+3] = uint8(fa*255.0 + 0.5)
}

// RenderCharacterLayer renders the main avatar (chroma-keyed video or alpha PNG), optional starlight warp,
// and full 3-layer multi-agent fairy-glow wisps (BackWisps -> Character + Hairline RimLight -> FrontWisps).
func RenderCharacterLayer(dst []byte, winW, winH int, snap RenderSnapshot, p RenderParams) {
	if len(dst) < winW*winH*4 || winW <= 0 || winH <= 0 {
		return
	}
	canvasTop := int(math.Round(float64(winH) * 0.08))
	if canvasTop < 0 {
		canvasTop = 0
	}
	if canvasTop > 0 {
		clear(dst[:canvasTop*winW*4])
	}
	canvasH := winH - canvasTop
	if canvasH <= 0 || snap.FrameA == nil {
		clear(dst)
		return
	}

	sc := p.Scale
	if sc < 0.35 {
		sc = 0.35
	} else if sc > 1.0 {
		sc = 1.0
	}
	hasScale := sc < 0.999
	hasBounce := p.Bounce > 0.0005 || p.Bounce < -0.0005
	hasWarp := p.Warp > 0.001

	cScale := p.ContentScale
	if cScale <= 0 {
		cScale = 1.0
	}
	hasContentXform := math.Abs(float64(cScale-1.0)) > 0.002 ||
		math.Abs(float64(p.ContentOffsetX)) > 0.001 ||
		math.Abs(float64(p.ContentOffsetY)) > 0.001
	srcAspect := float32(snap.FrameA.Width) / float32(max(1, snap.FrameA.Height))
	dstAspect := float32(winW) / float32(max(1, canvasH))
	hasCustomRatio := math.Abs(float64(dstAspect-srcAspect)) > 0.09

	if !hasScale && !hasBounce && !hasWarp && !hasContentXform && !hasCustomRatio && (!snap.IsMixing || snap.Mix <= 0.001 || snap.FrameB == nil) && snap.FrameA.IsNV12 {
		renderNV12FastPath(dst, winW, canvasTop, canvasH, snap.FrameA, snap.KeyA, snap.FlipA)
	} else {
		renderCharacterGeneral(dst, winW, canvasTop, canvasH, snap, p, sc, hasScale, hasBounce, hasWarp, cScale, hasContentXform || hasCustomRatio)
	}

	// Multi-agent fairy-glow presence: zero cost when 0 active wisps.
	if len(p.MultiAgent.RimLights) > 0 && !hasWarp {
		applyHairlineRimLights(dst, winW, winH, canvasTop, canvasH, p.MultiAgent.RimLights)
	}
	if len(p.MultiAgent.BackWisps) > 0 && !hasWarp {
		for _, w := range p.MultiAgent.BackWisps {
			drawFairyWisp(dst, winW, winH, canvasTop, canvasH, w, p.TimeSec, true)
		}
	}
	if len(p.MultiAgent.FrontWisps) > 0 && !hasWarp {
		for _, w := range p.MultiAgent.FrontWisps {
			drawFairyWisp(dst, winW, winH, canvasTop, canvasH, w, p.TimeSec, false)
		}
	}
}

func renderCharacterGeneral(dst []byte, winW, canvasTop, canvasH int, snap RenderSnapshot, p RenderParams, sc float32, hasScale, hasBounce, hasWarp bool, cScale float32, useFraming bool) {
	invSc := float32(1.0) / sc
	forceSSAA := sc < 0.92 || (useFraming && cScale < 0.92)
	aaBoost := float32(1.0)
	if forceSSAA {
		aaBoost = 1.18
	}

	// Optional WYSIWYG aspect-preserving contain + Studio pan/scale transform.
	var frameScaleX, frameScaleY, frameOffX, frameOffY float32 = 1.0, 1.0, 0.0, 0.0
	if useFraming && snap.FrameA != nil && snap.FrameA.Width > 0 && snap.FrameA.Height > 0 {
		srcAspect := float32(snap.FrameA.Width) / float32(snap.FrameA.Height)
		dstAspect := float32(winW) / float32(max(1, canvasH))
		fitW := float32(1.0)
		fitH := float32(1.0)
		if math.Abs(float64(dstAspect-srcAspect)) > 0.09 {
			if dstAspect > srcAspect {
				fitW = srcAspect / dstAspect
			} else {
				fitH = dstAspect / srcAspect
			}
		}
		frameScaleX = fitW * cScale
		frameScaleY = fitH * cScale
		frameOffX = p.ContentOffsetX
		frameOffY = p.ContentOffsetY
	}
	invFrameX := float32(1.0) / float32(math.Max(0.05, float64(frameScaleX)))
	invFrameY := float32(1.0) / float32(math.Max(0.05, float64(frameScaleY)))

	du := (aaBoost / float32(winW)) * invSc * invFrameX
	dv := (aaBoost / float32(canvasH)) * invSc * invFrameY

	var invSx, invSy, bounceOffY float32
	if hasBounce {
		invSx = 1.0 / (1.0 + p.Bounce*0.045)
		invSy = 1.0 / (1.0 - p.Bounce*0.045)
		bounceOffY = p.Bounce * 0.014
	}

	w := p.Warp
	if w < 0 {
		w = 0
	} else if w > 1 {
		w = 1
	}

	var (
		warpScale, spriteFade, tintAmt, orbAppear, pulse float32
		fcs, fsn, ringEnv, ringR, spR                    float32
		spX, spY, spBright                               [4]float32
	)
	if hasWarp {
		w2 := w * w
		warpScale = 1.0 + 6.5*w2
		spriteFade = 1.0 - smoothstep32(0.18, 0.86, w)
		tintAmt = smoothstep32(0.15, 0.78, w) * 0.85
		orbAppear = smoothstep32(0.08, 0.72, w)
		pulse = 0.92 + 0.08*float32(math.Sin(float64(p.TimeSec)*14.0))
		fa := float64(p.TimeSec)*2.4 + float64(w)*1.5
		fcs = float32(math.Cos(fa))
		fsn = float32(math.Sin(fa))
		ringEnv = float32(math.Sin(float64(w) * math.Pi))
		ringR = 0.22 + (0.035-0.22)*w
		spR = 0.16 + (0.055-0.16)*w
		for i := 0; i < 4; i++ {
			a := float64(p.TimeSec)*4.2 + float64(i)*1.5707963
			spX[i] = float32(math.Cos(a)) * spR
			spY[i] = float32(math.Sin(a)) * spR
			spBright[i] = 0.55 + 0.45*float32(math.Sin(float64(p.TimeSec)*12.0+float64(i)*2.1))
		}
	}

	workers := runtime.NumCPU()
	if workers > 3 {
		workers = 3
	}
	if workers < 1 || canvasH < 64 {
		workers = 1
	}
	invW := float32(1.0) / float32(winW)
	invH := float32(1.0) / float32(canvasH)

	renderBand := func(yStart, yEnd int) {
		for cy := yStart; cy < yEnd; cy++ {
			v := (float32(cy) + 0.5) * invH
			rowOff := (canvasTop + cy) * winW * 4
			for cx := 0; cx < winW; cx++ {
				u := (float32(cx) + 0.5) * invW
				bu, bv := u, v
				if hasScale {
					bu = 0.5 + (bu-0.5)*invSc
					bv = 0.347 + (bv-0.347)*invSc
				}
				if useFraming {
					bu = 0.5 + (bu-0.5-frameOffX)*invFrameX
					bv = 0.5 + (bv-0.5-frameOffY)*invFrameY
				}
				if hasBounce {
					bu = 0.5 + (bu-0.5)*invSx
					bv = 0.55 + (bv-0.55)*invSy + bounceOffY
				}
				var fr, fg, fb, fa float32
				if !hasWarp {
					fr, fg, fb, fa = sampleBlended(snap, bu, bv, du, dv, forceSSAA)
				} else {
					dx := bu - 0.5
					dy := bv - 0.52
					dLen := float32(math.Sqrt(float64(dx*dx + dy*dy)))
					if dLen > 1 {
						dLen = 1
					}
					ang := float64(w*w*2.6) * float64(1.0-dLen)
					cs, sn := float32(math.Cos(ang)), float32(math.Sin(ang))
					wu := 0.5 + (dx*cs-dy*sn)*warpScale
					wv := 0.52 + (dx*sn+dy*cs)*warpScale
					sr, sg, sb, sa := sampleBlended(snap, wu, wv, du*warpScale, dv*warpScale, false)
					invT := 1.0 - tintAmt
					sr = (sr*invT + 0.88*sa*tintAmt) * spriteFade
					sg = (sg*invT + 0.82*sa*tintAmt) * spriteFade
					sb = (sb*invT + 1.00*sa*tintAmt) * spriteFade
					sa *= spriteFade

					px := (u - 0.5) * 0.5625
					py := v - 0.52
					r2 := px*px + py*py
					r := float32(math.Sqrt(float64(r2)))
					core := float32(math.Exp(float64(-r2*1150.0))) * pulse
					halo := float32(math.Exp(float64(-r2*140.0))) * 0.82
					rpx := px*fcs - py*fsn
					rpy := px*fsn + py*fcs
					arpx, arpy := float32(math.Abs(float64(rpx))), float32(math.Abs(float64(rpy)))
					flare := (float32(math.Exp(float64(-arpx*110.0-arpy*14.0))) +
						float32(math.Exp(float64(-arpy*110.0-arpx*14.0)))) * 0.85 * pulse
					dr := (r - ringR) * 52.0
					ring := float32(math.Exp(float64(-dr*dr))) * ringEnv * 0.72
					var sparks float32
					for i := 0; i < 4; i++ {
						sdx, sdy := px-spX[i], py-spY[i]
						sparks += float32(math.Exp(float64(-(sdx*sdx+sdy*sdy)*2600.0))) * spBright[i]
					}
					orbR := (1.00*(core+sparks*0.9) + 0.66*halo + 0.80*flare + 0.74*ring) * orbAppear
					orbG := (0.98*(core+sparks*0.9) + 0.58*halo + 0.88*flare + 0.62*ring) * orbAppear
					orbB := (1.00*(core+sparks*0.9) + 1.00*halo + 1.00*flare + 1.00*ring) * orbAppear
					orbA := (core + halo*0.88 + flare*0.75 + ring*0.8 + sparks*0.85) * orbAppear
					if orbA > 1 {
						orbA = 1
					}
					fr, fg, fb = minF32(1, sr+orbR), minF32(1, sg+orbG), minF32(1, sb+orbB)
					fa = minF32(1, sa+orbA*(1.0-sa))
				}
				writePremulBGRA(dst, rowOff+(cx<<2), fr, fg, fb, fa)
			}
		}
	}

	if workers == 1 {
		renderBand(0, canvasH)
		return
	}
	var wg sync.WaitGroup
	wg.Add(workers)
	band := (canvasH + workers - 1) / workers
	for i := 0; i < workers; i++ {
		y0 := i * band
		y1 := min(canvasH, y0+band)
		if y0 >= y1 {
			wg.Done()
			continue
		}
		go func(a, b int) {
			defer wg.Done()
			renderBand(a, b)
		}(y0, y1)
	}
	wg.Wait()
}

// applyHairlineRimLights adds a whisper-subtle (<= 0.14) directional 2.4px hairline rim-light kiss
// strictly along the outer silhouette pixels facing each wisp — never flooding face or clothes.
func applyHairlineRimLights(dst []byte, winW, winH, canvasTop, canvasH int, rims []multiagent.RimLight) {
	if len(rims) == 0 {
		return
	}
	const inv255 = float32(1.0 / 255.0)
	// Read alpha at clamped coordinates (fast single-byte read from existing BGRA buffer).
	alphaAt := func(x, y int) float32 {
		if x < 0 || x >= winW || y < 0 || y >= winH {
			return 0
		}
		return float32(dst[(y*winW+x)*4+3]) * inv255
	}

	type rimPre struct {
		dx1, dy1 int
		dx2, dy2 int
		r, g, b  float32
		str      float32
	}
	pre := make([]rimPre, 0, len(rims))
	for _, rl := range rims {
		if rl.Strength <= 0.01 {
			continue
		}
		str := float32(rl.Strength)
		if str > 0.16 {
			str = 0.16
		}
		pre = append(pre, rimPre{
			dx1: int(math.Round(rl.DirX * 2.4)),
			dy1: int(math.Round(rl.DirY * 2.4)),
			dx2: int(math.Round(rl.DirX * 4.8)),
			dy2: int(math.Round(rl.DirY * 4.8)),
			r:   float32(rl.Color.R) * inv255,
			g:   float32(rl.Color.G) * inv255,
			b:   float32(rl.Color.B) * inv255,
			str: str,
		})
	}
	if len(pre) == 0 {
		return
	}

	yEnd := min(winH, canvasTop+canvasH)
	for y := canvasTop; y < yEnd; y++ {
		rowOff := y * winW * 4
		for x := 0; x < winW; x++ {
			off := rowOff + (x << 2)
			aByte := dst[off+3]
			if aByte < 28 {
				continue
			}
			a := float32(aByte) * inv255
			var addR, addG, addB float32
			for i := range pre {
				rp := &pre[i]
				// Only illuminate silhouette rim where outward alpha in light direction drops off.
				outA := alphaAt(x+rp.dx1, y+rp.dy1)*0.65 + alphaAt(x+rp.dx2, y+rp.dy2)*0.35
				edge := 1.0 - outA
				if edge <= 0.12 {
					continue
				}
				k := rp.str * edge * a
				addR += rp.r * k
				addG += rp.g * k
				addB += rp.b * k
			}
			if addR > 0 || addG > 0 || addB > 0 {
				// Soft screen-like lift clamped by premultiplied alpha so colors never clip harshly.
				b := float32(dst[off])*inv255 + addB*(1.0-float32(dst[off])*inv255*0.35)
				g := float32(dst[off+1])*inv255 + addG*(1.0-float32(dst[off+1])*inv255*0.35)
				r := float32(dst[off+2])*inv255 + addR*(1.0-float32(dst[off+2])*inv255*0.35)
				if r > a {
					r = a
				}
				if g > a {
					g = a
				}
				if b > a {
					b = a
				}
				dst[off] = uint8(b*255.0 + 0.5)
				dst[off+1] = uint8(g*255.0 + 0.5)
				dst[off+2] = uint8(r*255.0 + 0.5)
			}
		}
	}
}

// drawFairyWisp renders one petite, ethereal breathing fairy wisp with a continuous tapered gossamer trail
// and soft rotating 6-point fairy shimmer. When behindChar is true, composites under the character (DST_OVER).
func drawFairyWisp(dst []byte, winW, winH, canvasTop, canvasH int, w multiagent.WispFrame, timeSec float32, behindChar bool) {
	cxBase := float32(winW) * 0.5
	cyBase := float32(canvasTop) + float32(canvasH)*0.41
	rxPx := float32(winW) * 0.52
	ryPx := float32(canvasH) * 0.34
	edgePad := float32(winW) * 0.06

	toScreen := func(nx, ny float64) (float32, float32) {
		sx := clampF32(cxBase+float32(nx)*rxPx, edgePad, float32(winW)-edgePad)
		sy := clampF32(cyBase+float32(ny)*ryPx, float32(canvasTop)+edgePad, float32(winH)-edgePad)
		return sx, sy
	}

	const inv255 = float32(1.0 / 255.0)
	cr := float32(w.Color.R) * inv255
	cg := float32(w.Color.G) * inv255
	cb := float32(w.Color.B) * inv255
	lum := float32(w.Luminance)
	sc := float32(w.Scale)
	if sc < 0.45 {
		sc = 0.45
	}
	unit := float32(winW) / 240.0
	if unit < 0.75 {
		unit = 0.75
	}

	// 1. Continuous smooth tapered gossamer silk trail (NO bead dots, NO orbit guide lines).
	if len(w.Trail) >= 2 {
		nSeg := len(w.Trail) - 1
		for i := 0; i < nSeg; i++ {
			ax, ay := toScreen(w.Trail[i].X, w.Trail[i].Y)
			bx, by := toScreen(w.Trail[i+1].X, w.Trail[i+1].Y)
			tHead := 1.0 - float32(i)/float32(nSeg)
			tTail := 1.0 - float32(i+1)/float32(nSeg)
			radA := (3.6*tHead + 0.6) * sc * unit
			radB := (3.6*tTail + 0.6) * sc * unit
			maxR := radA + 2.0
			x0 := max(0, int(math.Floor(float64(minF32(ax, bx)-maxR))))
			y0 := max(0, int(math.Floor(float64(minF32(ay, by)-maxR))))
			x1 := min(winW, int(math.Ceil(float64(maxF32(ax, bx)+maxR)))+1)
			y1 := min(winH, int(math.Ceil(float64(maxF32(ay, by)+maxR)))+1)

			bax, bay := bx-ax, by-ay
			segLenSq := bax*bax + bay*bay
			if segLenSq < 0.25 {
				continue
			}
			for py := y0; py < y1; py++ {
				fy := float32(py) + 0.5
				rowOff := py * winW * 4
				for px := x0; px < x1; px++ {
					fx := float32(px) + 0.5
					h := ((fx-ax)*bax + (fy-ay)*bay) / segLenSq
					if h < 0 {
						h = 0
					} else if h > 1 {
						h = 1
					}
					dx := fx - (ax + bax*h)
					dy := fy - (ay + bay*h)
					rad := radA + (radB-radA)*h
					if rad < 0.4 {
						continue
					}
					d2 := (dx*dx + dy*dy) / (rad * rad)
					if d2 > 2.4 {
						continue
					}
					fade := (tHead + (tTail-tHead)*h)
					a := float32(math.Exp(float64(-d2*1.9))) * 0.28 * fade * fade * lum
					if a <= 0.004 {
						continue
					}
					pr := cr*0.75 + 0.25
					pg := cg*0.75 + 0.25
					pb := cb*0.75 + 0.25
					compositeWispPixel(dst, rowOff+(px<<2), pr, pg, pb, a, behindChar)
				}
			}
		}
	}

	// 2. Petite feathered fairy orb + gentle rotating 6-point fairy shimmer (NO stiff '+' crosshairs!).
	hx, hy := toScreen(w.X, w.Y)
	outerR := 12.5 * sc * unit
	midR := 5.4 * sc * unit
	coreR := 2.3 * sc * unit
	shimmerR := 9.2 * sc * unit
	rot := float64(timeSec)*0.28 + float64(w.X*2.1)

	pad := int(math.Ceil(float64(outerR * 1.45)))
	x0 := max(0, int(hx)-pad)
	y0 := max(0, int(hy)-pad)
	x1 := min(winW, int(hx)+pad+1)
	y1 := min(winH, int(hy)+pad+1)

	invOuter2 := 1.0 / (outerR * outerR * 0.55)
	invMid2 := 1.0 / (midR * midR * 0.65)
	invCore2 := 1.0 / (coreR * coreR * 0.80)
	invShim2 := 1.0 / (shimmerR * shimmerR * 0.65)

	for py := y0; py < y1; py++ {
		dy := float32(py) + 0.5 - hy
		rowOff := py * winW * 4
		for px := x0; px < x1; px++ {
			dx := float32(px) + 0.5 - hx
			r2 := dx*dx + dy*dy
			if r2 > outerR*outerR*2.1 {
				continue
			}
			outer := float32(math.Exp(float64(-r2*invOuter2))) * 0.34 * lum
			mid := float32(math.Exp(float64(-r2*invMid2))) * 0.52 * lum
			core := float32(math.Exp(float64(-r2*invCore2))) * 0.92 * lum

			// Soft 6-point fairy shimmer: smooth cos(3*theta) petals fading cleanly from center.
			var shimmer float32
			if r2 < shimmerR*shimmerR*1.6 && r2 > 0.25 {
				ang := math.Atan2(float64(dy), float64(dx)) + rot
				lobe := math.Abs(math.Cos(3.0 * ang))
				lobe4 := lobe * lobe * lobe * lobe
				lobe8 := lobe4 * lobe4
				shimmer = float32(lobe8) * float32(math.Exp(float64(-r2*invShim2))) * 0.40 * lum
			}

			totalA := outer + mid + core + shimmer
			if totalA <= 0.005 {
				continue
			}
			if totalA > 0.96 {
				totalA = 0.96
			}
			// Pearl-white core transitioning smoothly into saturated fairy-pastel outer aura.
			wCore := (core*0.95 + shimmer*0.55 + mid*0.28) / (totalA + 0.001)
			if wCore > 1 {
				wCore = 1
			}
			pr := cr*(1.0-wCore) + 1.0*wCore
			pg := cg*(1.0-wCore) + 0.99*wCore
			pb := cb*(1.0-wCore) + 1.0*wCore

			compositeWispPixel(dst, rowOff+(px<<2), pr, pg, pb, totalA, behindChar)
		}
	}
}

func compositeWispPixel(dst []byte, off int, sr, sg, sb, sa float32, behindChar bool) {
	const inv255 = float32(1.0 / 255.0)
	db := float32(dst[off]) * inv255
	dg := float32(dst[off+1]) * inv255
	dr := float32(dst[off+2]) * inv255
	da := float32(dst[off+3]) * inv255

	var ob, og, or, oa float32
	if behindChar {
		// Porter-Duff DST_OVER: places wisp seamlessly behind character (even through anti-aliased hair edges!).
		invD := 1.0 - da
		if invD <= 0.002 {
			return
		}
		ob = db + sb*sa*invD
		og = dg + sg*sa*invD
		or = dr + sr*sa*invD
		oa = da + sa*invD
	} else {
		// Luminous fairy SRC_OVER with subtle screen-like light addition so front wisps feel ethereal, not muddy.
		invS := 1.0 - sa*0.72
		ob = sb*sa + db*invS
		og = sg*sa + dg*invS
		or = sr*sa + dr*invS
		oa = sa + da*(1.0-sa)
	}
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

// ClipHorizontalOverhang zeros out [0..clipLeft) and [winW-clipRight..winW) columns in a premultiplied
// BGRA frame buffer so a side-peeking avatar anchored to an internal multi-monitor seam never bleeds
// pixels (or mouse hit-test area) onto the adjacent display.
func ClipHorizontalOverhang(dst []byte, winW, winH, clipLeft, clipRight int) {
	if winW <= 0 || winH <= 0 || len(dst) < winW*winH*4 {
		return
	}
	if clipLeft < 0 {
		clipLeft = 0
	}
	if clipLeft > winW {
		clipLeft = winW
	}
	if clipRight < 0 {
		clipRight = 0
	}
	if clipRight > winW {
		clipRight = winW
	}
	if clipLeft == 0 && clipRight == 0 {
		return
	}
	rStart := winW - clipRight
	for y := 0; y < winH; y++ {
		rowOff := y * winW * 4
		if clipLeft > 0 {
			clear(dst[rowOff : rowOff+clipLeft*4])
		}
		if clipRight > 0 && rStart < winW {
			clear(dst[rowOff+rStart*4 : rowOff+winW*4])
		}
	}
}

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
