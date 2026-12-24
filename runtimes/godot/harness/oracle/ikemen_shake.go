// Copied verbatim from IKEMEN GO v1.0.0, src/system.go, at the lines named before the part, under IKEMEN GO's MIT licence
// (LICENCE-IKEMEN-GO.txt, beside this file): the screen's shake as a hit sets it. The runtime ports it
// (vibugen_runtime/core/env_shake.gd); the hit cases of own_cases.go run it.

package main

import "math"

// system.go 6670-6756: EnvShake
type EnvShake struct {
	time      int32
	freq      float32
	ampl      float32
	phase     float32
	mul       float32
	dir       float32
	diradd    float32
	decay     float32
	curTime   int32
	curOffset [2]float32
}

func (es *EnvShake) clear() {
	*es = EnvShake{
		freq:  60,
		phase: float32(math.NaN()),
		ampl:  -4,
		mul:   1.0,
	}
}

func (es *EnvShake) restart() {
	if es.time <= 0 {
		es.clear() // Just in case
		return
	}
	es.curTime = es.time
}

func (es *EnvShake) setDefaultPhase() {
	if math.IsNaN(float64(es.phase)) {
		if es.freq >= 90.0 {
			es.phase = 90.0
		} else {
			es.phase = 0
		}
	}
}

func (es *EnvShake) update() {
	if es.curTime <= 0 {
		// Only run clear() if necessary
		if es.time > 0 {
			es.clear()
		}
		return
	}

	// Recompute offset once per frame and cache it
	elapsed := float32(es.time - es.curTime)
	currentPhase := es.phase + es.freq*elapsed
	currentDir := es.dir + es.diradd*elapsed

	var factor float64 = 1.0

	// Mul is applied once per cycle
	if es.mul != 0 && es.mul != 1 {
		cycles := math.Floor(float64(es.freq*elapsed) / 360.0)
		factor *= math.Pow(float64(es.mul), cycles)
	}

	// Apply decay
	t := float64(es.curTime) / float64(es.time)
	if es.decay != 0 && t > 0 {
		factor *= math.Pow(t, float64(es.decay))
	}

	ampl := float64(es.ampl) * factor
	if ampl == 0 {
		es.curOffset = [2]float32{0, 0}
	} else {
		phaseRad := float64(currentPhase) * math.Pi / 180.0
		dirRad := float64(currentDir) * math.Pi / 180.0
		offset := ampl * math.Sin(phaseRad)
		x := float32(offset * math.Sin(-dirRad))
		y := float32(offset * math.Cos(-dirRad))
		es.curOffset = [2]float32{x, y}
	}

	// Step timer only after computing the offset
	es.curTime--
}

func (es *EnvShake) getOffset() [2]float32 {
	return es.curOffset
}
