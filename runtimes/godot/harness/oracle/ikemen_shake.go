// Copied verbatim from IKEMEN GO v1.0.0, src/system.go, at the lines named before the part, under IKEMEN GO's MIT licence
// (LICENCE-IKEMEN-GO.txt, beside this file): the screen's shake as a hit sets it. The runtime ports it
// (vibugen_runtime/core/env_shake.gd); the hit cases of own_cases.go run it.

package main

import "math"

// system.go 6670-6708: EnvShake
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
