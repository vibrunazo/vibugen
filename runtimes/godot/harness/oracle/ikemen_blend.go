// Copied verbatim from IKEMEN GO v1.0.0, src/image.go, render.go, common.go and anim.go, at the lines named before
// each part, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports the two
// functions (vibugen_runtime/rendering/blend.gd); the oracle links them as they are.

package main

// image.go 17-25: TransType
type TransType int32

const (
	TT_none TransType = iota
	TT_add
	TT_sub
	TT_subadd
	TT_default
)

// render.go 146-163: the blend constants
// Blend constants
type BlendFunc int

const (
	BlendOne = BlendFunc(iota)
	BlendZero
	BlendSrcAlpha
	BlendOneMinusSrcAlpha
	BlendDstColor
	BlendOneMinusDstColor
)

type BlendEquation int

const (
	BlendAdd = BlendEquation(iota)
	BlendReverseSubtract
)

// render.go 1216-1223: ShaderPalFX
type ShaderPalFX struct {
	neg      bool
	add      [3]float32
	mult     [3]float32
	gray     float32
	hue      float32
	invblend int32
}

// common.go 86-94: Clamp
func Clamp[T int | int32 | int64 | float32 | float64](val, low, high T) T {
	if val < low {
		return low
	}
	if val > high {
		return high
	}
	return val
}

// anim.go 831-871: Animation.alphaToBlend
func (a *Animation) alphaToBlend() (blendMode TransType, blendAlpha [2]int32) {
	var sa, da int32

	blendMode = a.transType

	if blendMode == TT_default {
		blendMode = a.curtrans
		sa = int32(a.interpolate_blend_srcalpha)
		da = int32(a.interpolate_blend_dstalpha)
	} else {
		sa = int32(a.srcAlpha)
		da = int32(a.dstAlpha)
	}

	// Fallback: Make sure blend mode is not default
	if blendMode == TT_default {
		blendMode = TT_none
		sa = 255
		da = 0
	}

	// Mugen's alpha range is 0-256, but Ikemen's renderer uses a more conventional 0-255
	// Adjust "src + dst = 256" to be the same as if 255
	// https://github.com/ikemen-engine/Ikemen-GO/issues/3125
	if sa+da == 256 {
		da = 255 - sa
	}

	// Apply system brightness
	sa = int32(float32(sa) * sys.brightness)

	// Clamp values just in case
	// Apparently Mugen doesn't clamp here. Or at least not the source
	// But implementing that would require changes all over the code. And no use cases have been found
	sa = Clamp(sa, 0, 255)
	da = Clamp(da, 0, 255)

	blendAlpha = [2]int32{sa, da}

	return
}

// render.go 770-940: renderWithBlending
func renderWithBlending(
	render func(eq BlendEquation, src, dst BlendFunc, a float32),
	blendMode TransType, blendAlpha [2]int32, correctAlpha bool,
	spfx *ShaderPalFX, isrgba bool) {

	blendSourceFactor := BlendSrcAlpha
	if !correctAlpha {
		blendSourceFactor = BlendOne
	}

	Blend := BlendAdd
	BlendInv := BlendReverseSubtract
	if spfx.invblend >= 1 {
		Blend = BlendReverseSubtract
		BlendInv = BlendAdd
	}

	// Convert alpha to the float the renderer uses
	src := float32(blendAlpha[0]) / 255.0
	dst := float32(blendAlpha[1]) / 255.0

	// Ensure proper source and destination
	src = Clamp(src, 0, 1)
	dst = Clamp(dst, 0, 1)

	// Force None destination to 0 just in case
	if blendMode == TT_none {
		dst = 0
	}

	// Helpers for invertblend
	// Invert PalFX add
	invertAColor := func() {
		spfx.add[0], spfx.add[1], spfx.add[2] = -spfx.add[0], -spfx.add[1], -spfx.add[2]
	}
	// Disable the "neg" uniform, which the shader uses to invert colors
	// We sometimes use this because subtractive transparency already inverts colors on its own, so it'd be a double negation
	disableNeg := func() {
		spfx.neg = false
	}

	// Proceed with the render calls
	switch {
	// Sub
	case blendMode == TT_sub:
		switch {
		case src == 0 && dst == 1:
			// Fully transparent. Skip render
		case src == 1 && dst == 1:
			// Fast path for full subtraction
			if spfx.invblend >= 1 {
				invertAColor()
			}
			if spfx.invblend == 3 {
				disableNeg()
			}
			render(BlendInv, blendSourceFactor, BlendOne, 1)
		default:
			// Full alpha range
			if dst < 1 {
				render(BlendAdd, BlendZero, BlendOneMinusSrcAlpha, 1-dst)
			}
			if src > 0 {
				if spfx.invblend >= 1 {
					invertAColor()
				}
				if spfx.invblend == 3 {
					disableNeg()
				}
				render(BlendInv, blendSourceFactor, BlendOne, src)
			}
		}
	// SubAdd
	case blendMode == TT_subadd:
		// Save original state for later restoration
		origState := *spfx

		// Helper to set PalFX parameters to grayscale for the first pass
		makeFxGrayscale := func() {
			avgAdd := (origState.add[0] + origState.add[1] + origState.add[2]) / 3
			spfx.add = [3]float32{avgAdd, avgAdd, avgAdd}
			avgMult := (origState.mult[0] + origState.mult[1] + origState.mult[2]) / 3
			spfx.mult = [3]float32{avgMult, avgMult, avgMult}
		}
		if spfx.neg {
			// With invertall we invert the passes. Add then sub
			// This is kind of like "invblend = 3"
			// But adding "invertblend" support here would force people to have to use it to get the expected results
			// We avoid "neg" entirely because it turns black edges into white auras. But maybe allowing that would be more consistent?
			disableNeg() // spfx.neg = false
			//invertAColor()

			// Pass 1: additive with gray PalFX
			if dst > 0 {
				makeFxGrayscale()
				// Set gray uniform manually because render() doesn't set it (and doesn't need to most of the time)
				gfx.SetUniformF("gray", 1.0)
				render(BlendAdd, blendSourceFactor, BlendOne, dst)
			}
			// Pass 2: subtractive with original PalFX
			if src > 0 {
				*spfx = origState
				disableNeg() // Disable neg again because of the restore
				gfx.SetUniformF("gray", spfx.gray)
				render(BlendReverseSubtract, blendSourceFactor, BlendOne, src)
			}
		} else {
			// Normal behavior
			// Pass 1: subtractive with gray PalFX
			if dst > 0 {
				makeFxGrayscale()
				gfx.SetUniformF("gray", 1.0)
				render(BlendReverseSubtract, blendSourceFactor, BlendOne, dst)
			}
			// Pass 2: additive with original PalFX
			if src > 0 {
				*spfx = origState
				gfx.SetUniformF("gray", spfx.gray)
				render(BlendAdd, blendSourceFactor, BlendOne, src)
			}
		}
	// Add, None or Default
	// None takes this path because SuperPause darkens sprites through their source alpha
	// Default should normally not reach here, so this is only a fallback
	default:
		switch {
		case src == 0 && dst == 1:
			// Fully transparent. Just don't render
		case src == 1 && dst == 0:
			// Fast path for fully opaque
			render(BlendAdd, blendSourceFactor, BlendOneMinusSrcAlpha, 1)
		case src == 1 && dst == 1:
			// Fast path for full Add
			if spfx.invblend >= 1 {
				invertAColor()
			}
			if spfx.invblend == 3 {
				disableNeg()
			}
			render(Blend, blendSourceFactor, BlendOne, 1)
		default:
			// AddAlpha (includes Add1)
			if dst < 1 {
				render(Blend, BlendZero, BlendOneMinusSrcAlpha, 1-dst)
			}
			if src > 0 {
				if spfx.invblend >= 1 && dst == 1 {
					Blend = BlendReverseSubtract
					if spfx.invblend >= 2 { // Not 1 here. TODO: Explain why in comment
						invertAColor()
					}
					if spfx.invblend == 3 {
						disableNeg()
					}
				} else {
					Blend = BlendAdd
				}
				if !isrgba && (spfx.invblend <= -1 || spfx.invblend >= 2) && src < 1 {
					// Sum of add components
					gc := Abs(spfx.add[0]) + Abs(spfx.add[1]) + Abs(spfx.add[2])
					v3, ml, al := Max(255*(gc-(src+dst)), 512)/128, src, src+dst
					rM, gM, bM := spfx.mult[0]*ml, spfx.mult[1]*ml, spfx.mult[2]*ml
					spfx.mult[0], spfx.mult[1], spfx.mult[2] = rM, gM, bM
					render(Blend, blendSourceFactor, BlendOne, al*Pow(v3, 3))
				} else {
					render(Blend, blendSourceFactor, BlendOne, src)
				}
			}
		}
	}
}
