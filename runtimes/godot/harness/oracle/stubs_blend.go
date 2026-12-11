package main

// What the copied blend code (ikemen_blend.go) reaches outside itself, written for vibugen: the fields of IKEMEN GO's
// Animation that alphaToBlend reads, each set by a blend case, and the renderer's uniform setter, which only SubAdd's
// passes call and the runtime does not port (a stop by name).

// Animation: the fields alphaToBlend reads (anim.go 214-262), each a blend case's.
type Animation struct {
	transType                  TransType
	curtrans                   TransType
	srcAlpha, dstAlpha         int16
	interpolate_blend_srcalpha float32
	interpolate_blend_dstalpha float32
}

type blendGfx struct{}

// SetUniformF: renderWithBlending sets the gray uniform between SubAdd's passes; a SubAdd case's result is a stop.
func (blendGfx) SetUniformF(string, ...float32) {}

var gfx blendGfx
