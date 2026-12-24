// Copied verbatim from IKEMEN GO v1.0.0, src/image.go, at the lines named before each part, under IKEMEN GO's MIT
// licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports getFinalPalFx with getSynFx and synthesize
// (vibugen_runtime/rendering/palfx.gd); the oracle links them as they are.

package main

import "math"

// image.go 27-46: PalFXDef
type PalFXDef struct {
	time        int32
	color       float32
	add         [3]int32
	mul         [3]int32
	sinadd      [3]int32
	sinmul      [3]int32
	sincolor    int32
	sinhue      int32
	cycletime   [4]int32
	invertall   bool
	invertblend int32
	hue         float32
	interpolate bool
	iadd        [6]int32
	imul        [6]int32
	icolor      [2]float32
	ihue        [2]float32
	itime       int32
}

// image.go 48-55: newPalFXDef
func newPalFXDef() *PalFXDef {
	return &PalFXDef{
		color:  1,
		icolor: [...]float32{1, 1},
		mul:    [...]int32{256, 256, 256},
		imul:   [...]int32{256, 256, 256, 256, 256, 256},
	}
}

// image.go 57-77: PalFX
type PalFX struct {
	PalFXDef
	remap          []int
	allowNeg       bool // Can use negative color math
	sintime        [4]int32
	enable         bool
	ignoreAllPalFX bool // TODO: Probably expose this as a parameter
	eAllowNeg      bool
	eInvertall     bool
	eInvertblend   int32
	eAdd           [3]int32
	eMul           [3]int32
	eColor         float32
	eHue           float32
	eInterpolate   bool
	eiAdd          [3]int32
	eiMul          [3]int32
	eiColor        float32
	eiHue          float32
	eiTime         int32
}

// image.go 79-81: newPalFX
func newPalFX() *PalFX {
	return &PalFX{}
}

// image.go 83-89: PalFX.clearWithNeg
func (pf *PalFX) clearWithNeg(neg bool) {
	pf.PalFXDef = *newPalFXDef()
	pf.allowNeg = neg
	for i := 0; i < len(pf.sintime); i++ {
		pf.sintime[i] = 0
	}
}

// image.go 91-93: PalFX.clear
func (pf *PalFX) clear() {
	pf.clearWithNeg(false)
}

// image.go 95-123: PalFX.getSynFx
func (pf *PalFX) getSynFx(blendMode TransType, alpha [2]int32) *PalFX {
	if pf != nil && pf.ignoreAllPalFX {
		return pf
	}

	if pf == nil || !pf.enable {
		if blendMode == TT_sub && sys.allPalFX.enable {
			if pf == nil {
				pf = newPalFX()
			}
			pf.clear()
			pf.enable = true
			pf.eMul = pf.mul
			pf.eAdd = pf.add
			pf.eColor = pf.color
			pf.eHue = pf.hue
		} else {
			return sys.allPalFX
		}
	}

	if !sys.allPalFX.enable {
		return pf
	}

	synth := *pf
	synth.synthesize(sys.allPalFX, blendMode, alpha)
	return &synth
}

// image.go 177-207: PalFX.getFinalPalFx
func (pf *PalFX) getFinalPalFx(blendMode TransType, alpha [2]int32) (state ShaderPalFX) {
	p := pf.getSynFx(blendMode, alpha)

	if !p.enable {
		state.neg = false
		state.gray = 0
		state.add = [3]float32{0, 0, 0}
		state.mult = [3]float32{1, 1, 1}
		state.hue = 0
		state.invblend = 0
		return
	}

	state.neg = p.eInvertall
	state.gray = 1 - p.eColor
	state.invblend = p.eInvertblend
	state.hue = p.eHue

	// Determine if we use negative color math based on blendMode
	useNeg := blendMode == TT_sub && p.eAllowNeg

	for i, v := range p.eAdd {
		state.add[i] = float32(v) / 255
		if useNeg {
			state.mult[i] = float32(p.eMul[(i+1)%3]+p.eMul[(i+2)%3]) / 512
		} else {
			state.mult[i] = float32(p.eMul[i]) / 256
		}
	}
	return
}

// image.go 351-408: PalFX.synthesize
func (pf *PalFX) synthesize(pfx *PalFX, blendMode TransType, alpha [2]int32) {
	if blendMode == TT_sub {
		for i, a := range pfx.eAdd {
			pf.eAdd[i] = Clamp(pf.eAdd[i]-Abs(a), 0, 255)
			pf.eMul[i] = Clamp(pf.eMul[i]-a, 0, 255)
		}
	} else {
		for i, a := range pfx.eAdd {
			pf.eAdd[i] += a
		}
	}
	for i, m := range pfx.eMul {
		pf.eMul[i] = pf.eMul[i] * m / 256
	}

	pf.eHue += pfx.eHue
	pf.eColor *= pfx.eColor
	pf.eInvertall = pf.eInvertall != pfx.eInvertall

	if pfx.invertall {
		// Char blend inverse
		if pfx.invertblend == 1 {
			if alpha != [2]int32{0, 0} && pf.invertblend > -3 {
				pf.eInvertall = pf.invertall
			}
			switch {
			case pf.invertblend == 0:
				pf.eInvertblend = 1
			case pf.invertblend == 1:
				pf.eInvertblend = 0
			case pf.invertblend == -2:
				if pf.eInvertall {
					pf.eInvertall = false
					pf.eInvertblend = -2
				} else {
					pf.eInvertblend = 3
				}
			case pf.invertblend == 2:
				pf.eInvertall = pf.invertall
				pf.eInvertblend = -1
			case pf.invertblend == -1:
				pf.eInvertall = pf.invertall
				pf.eInvertblend = 2
			}
		}

		// Bg blend inverse
		if pf.invertblend == -3 {
			if pf.eInvertall {
				pf.eInvertblend = 3
			} else {
				pf.eInvertall = false
				pf.eInvertblend = -3
			}
		}
	}

}

// image.go 209-349: PalFX.sinAdd, sinMul, sinColor, sinHueshift, interpolationUpdate, refresh, tickTimers and step
func (pf *PalFX) sinAdd(color *[3]int32) {
	if pf.cycletime[0] > 1 {
		st := 2 * math.Pi * float64(pf.sintime[0])
		if pf.cycletime[0] == 2 {
			st += math.Pi / 2
		}
		sin := math.Sin(st / float64(pf.cycletime[0]))
		for i := range *color {
			(*color)[i] += int32(sin * float64(pf.sinadd[i]))
		}
	}
}

func (pf *PalFX) sinMul(color *[3]int32) {
	if pf.cycletime[1] > 1 {
		st := 2 * math.Pi * float64(pf.sintime[1])
		if pf.cycletime[1] == 2 {
			st += math.Pi / 2
		}
		sin := math.Sin(st / float64(pf.cycletime[1]))
		for i := range *color {
			(*color)[i] += int32(sin * float64(pf.sinmul[i]))
		}
	}
}

func (pf *PalFX) sinColor(color *float32) {
	if pf.cycletime[2] > 1 {
		st := 2 * math.Pi * float64(pf.sintime[2])
		if pf.cycletime[2] == 2 {
			st += math.Pi / 2.0
		}
		sin := math.Sin(st / float64(pf.cycletime[2]))

		(*color) += float32(sin * (float64(pf.sincolor) / 256.0))

	}
}

func (pf *PalFX) sinHueshift(color *float32) {
	if pf.cycletime[3] > 1 {
		st := 2 * math.Pi * float64(pf.sintime[3])
		if pf.cycletime[3] == 2 {
			st += math.Pi / 2.0
		}
		sin := math.Sin(st / float64(pf.cycletime[3]))

		(*color) += float32(sin * (float64(pf.sinhue) / 512.0))

	}
}

func (pf *PalFX) interpolationUpdate() {
	if pf.eiTime < pf.itime {
		pf.eiTime++
	}
	t := float32(pf.eiTime) / float32(pf.itime)
	for i := 0; i < 3; i++ {
		pf.eiMul[i] = int32(Lerp(float32(pf.imul[i+3]), float32(pf.imul[i]), t))
		pf.eMul[i] = int32(float32(pf.eiMul[i]) * float32(pf.mul[i]) / 256)
		pf.eiAdd[i] = int32(Lerp(float32(pf.iadd[i+3]), float32(pf.iadd[i]), t))
		pf.eAdd[i] = pf.eiAdd[i] + pf.add[i]
	}
	pf.eiColor = Lerp(pf.icolor[1], pf.icolor[0], t)
	pf.eColor = pf.eiColor * pf.color
	pf.eiHue = Lerp(pf.ihue[1], pf.ihue[0], t)
	pf.eHue = pf.eiHue + pf.hue
}

// Updates the effective values. Does not step timers
// Explods need this separation because they appear at tickFrame() but their PalFX only updates at tickNextFrame()
func (pf *PalFX) refresh() {
	pf.enable = pf.time != 0
	if !pf.enable {
		return
	}

	pf.eInterpolate = pf.interpolate

	if pf.eInterpolate {
		// Calculate interpolated values
		t := float32(0)
		if pf.itime > 0 {
			t = float32(pf.eiTime) / float32(pf.itime)
		}
		for i := 0; i < 3; i++ {
			pf.eiMul[i] = int32(Lerp(float32(pf.imul[i+3]), float32(pf.imul[i]), t))
			pf.eMul[i] = int32(float32(pf.eiMul[i]) * float32(pf.mul[i]) / 256)
			pf.eiAdd[i] = int32(Lerp(float32(pf.iadd[i+3]), float32(pf.iadd[i]), t))
			pf.eAdd[i] = pf.eiAdd[i] + pf.add[i]
		}
		pf.eiColor = Lerp(pf.icolor[1], pf.icolor[0], t)
		pf.eColor = pf.eiColor * pf.color
		pf.eiHue = Lerp(pf.ihue[1], pf.ihue[0], t)
		pf.eHue = pf.eiHue + pf.hue
	} else {
		// Static values
		pf.eMul = pf.mul
		pf.eAdd = pf.add
		pf.eColor = pf.color
		pf.eHue = pf.hue
	}

	pf.eAllowNeg = pf.allowNeg
	pf.eInvertall = pf.invertall
	if pf.invertblend <= -2 && pf.eInvertall {
		pf.eInvertblend = 3
	} else {
		pf.eInvertblend = pf.invertblend
	}

	// Sin effects
	pf.sinAdd(&pf.eAdd)
	pf.sinMul(&pf.eMul)
	pf.sinColor(&pf.eColor)
	pf.sinHueshift(&pf.eHue)
}

// Only responsible for stepping the timers
func (pf *PalFX) tickTimers() {
	if !pf.enable || !sys.tickFrame() {
		return
	}
	for i := 0; i < 4; i++ {
		if pf.cycletime[i] > 0 {
			pf.sintime[i] = (pf.sintime[i] + 1) % pf.cycletime[i]
		}
	}
	if pf.eInterpolate && pf.eiTime < pf.itime {
		pf.eiTime++
	}
	if pf.time > 0 {
		pf.time--
	}
}

// The main PalFX update call
func (pf *PalFX) step() {
	pf.refresh()
	pf.tickTimers()
}

// common.go 132-135: Lerp
func Lerp(x, y, a float32) float32 {
	//return float32(x + (y - x) * Clamp(a, 0, 1))
	return float32((1-a)*x + a*y)
}
