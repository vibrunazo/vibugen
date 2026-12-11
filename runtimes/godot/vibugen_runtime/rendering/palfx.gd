# A sprite's palette effects as the sprite shader takes them: IKEMEN GO's PalFX.getFinalPalFx (image.go 177-207),
# with getSynFx (95-123), which stacks the screen's AllPalFX on a character's, and synthesize (351-408), ported for
# vibugen under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). An instance holds the
# part of IKEMEN GO's PalFX these read: its current effect (the e* fields), whether it is on, and of its definition
# (PalFXDef) what clear() resets and synthesize reads. Its update over time (PalFX.step: the duration, the sine cycles,
# the interpolation) and the controllers that set it are not ported yet.
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")

const TT_SUB := 2

# of PalFXDef: as newPalFX's zero value leaves them, until clear() sets newPalFXDef's
var add := PackedInt32Array([0, 0, 0])
var mul := PackedInt32Array([0, 0, 0])
var color := 0.0
var hue := 0.0
var invertall := false
var invertblend := 0
# of PalFX
var allow_neg := false
var enable := false
var ignore_all_palfx := false
var e_allow_neg := false
var e_invertall := false
var e_invertblend := 0
var e_add := PackedInt32Array([0, 0, 0])
var e_mul := PackedInt32Array([0, 0, 0])
var e_color := 0.0
var e_hue := 0.0


func copy():
	var c = get_script().new()
	c.add = add.duplicate()
	c.mul = mul.duplicate()
	c.color = color
	c.hue = hue
	c.invertall = invertall
	c.invertblend = invertblend
	c.allow_neg = allow_neg
	c.enable = enable
	c.ignore_all_palfx = ignore_all_palfx
	c.e_allow_neg = e_allow_neg
	c.e_invertall = e_invertall
	c.e_invertblend = e_invertblend
	c.e_add = e_add.duplicate()
	c.e_mul = e_mul.duplicate()
	c.e_color = e_color
	c.e_hue = e_hue
	return c


# clear: the definition back to newPalFXDef's, negative colour math off (clearWithNeg(false)).
func clear() -> void:
	add = PackedInt32Array([0, 0, 0])
	mul = PackedInt32Array([256, 256, 256])
	color = 1.0
	hue = 0.0
	invertall = false
	invertblend = 0
	allow_neg = false


# getSynFx: the effect a draw takes, a character's PalFX (null for none) with the screen's AllPalFX stacked on it. For a
# subtracting draw under AllPalFX, a character's PalFX that is off is cleared and turned on, as IKEMEN GO does.
static func get_syn_fx(pf, all, mode: int, alpha: Array):
	if pf != null and pf.ignore_all_palfx:
		return pf
	if pf == null or not pf.enable:
		if mode == TT_SUB and all.enable:
			if pf == null:
				pf = load("res://vibugen_runtime/rendering/palfx.gd").new()
			pf.clear()
			pf.enable = true
			pf.e_mul = pf.mul.duplicate()
			pf.e_add = pf.add.duplicate()
			pf.e_color = pf.color
			pf.e_hue = pf.hue
		else:
			return all
	if not all.enable:
		return pf
	var synth = pf.copy()
	synth.synthesize(all, mode, alpha)
	return synth


# synthesize: pfx (the AllPalFX) stacked on this one.
func synthesize(pfx, mode: int, alpha: Array) -> void:
	for i in 3:
		var a: int = pfx.e_add[i]
		if mode == TT_SUB:
			e_add[i] = clampi(Support.i32(e_add[i] - absi(a)), 0, 255)
			e_mul[i] = clampi(Support.i32(e_mul[i] - a), 0, 255)
		else:
			e_add[i] = Support.i32(e_add[i] + a)
	for i in 3:
		e_mul[i] = Support.i32(e_mul[i] * pfx.e_mul[i]) / 256
	e_hue = Support.f32(e_hue + pfx.e_hue)
	e_color = Support.f32(e_color * pfx.e_color)
	e_invertall = e_invertall != pfx.e_invertall
	if pfx.invertall:
		# a character's blend inverted
		if pfx.invertblend == 1:
			if (alpha[0] != 0 or alpha[1] != 0) and invertblend > -3:
				e_invertall = invertall
			match invertblend:
				0:
					e_invertblend = 1
				1:
					e_invertblend = 0
				-2:
					if e_invertall:
						e_invertall = false
						e_invertblend = -2
					else:
						e_invertblend = 3
				2:
					e_invertall = invertall
					e_invertblend = -1
				-1:
					e_invertall = invertall
					e_invertblend = 2
		# a background's blend inverted
		if invertblend == -3:
			if e_invertall:
				e_invertblend = 3
			else:
				e_invertall = false
				e_invertblend = -3


# getFinalPalFx: the shader's PalFX for a draw: {neg, gray, add, mult, hue, invblend}, the floats float32.
static func get_final(pf, all, mode: int, alpha: Array) -> Dictionary:
	var p = get_syn_fx(pf, all, mode, alpha)
	if not p.enable:
		return {"neg": false, "gray": 0.0, "add": [0.0, 0.0, 0.0], "mult": [1.0, 1.0, 1.0], "hue": 0.0, "invblend": 0}
	var use_neg: bool = mode == TT_SUB and p.e_allow_neg
	var add_out := [0.0, 0.0, 0.0]
	var mult_out := [0.0, 0.0, 0.0]
	for i in 3:
		add_out[i] = Support.f32(Support.f32(float(p.e_add[i])) / 255.0)
		if use_neg:
			mult_out[i] = Support.f32(Support.f32(float(Support.i32(p.e_mul[(i + 1) % 3] + p.e_mul[(i + 2) % 3]))) / 512.0)
		else:
			mult_out[i] = Support.f32(Support.f32(float(p.e_mul[i])) / 256.0)
	return {"neg": p.e_invertall, "gray": Support.f32(1.0 - p.e_color), "add": add_out, "mult": mult_out,
		"hue": p.e_hue, "invblend": p.e_invertblend}
