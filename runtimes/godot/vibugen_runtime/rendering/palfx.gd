# A palette effect (PalFX): what a controller asked for, what it comes to on this tick, and what the sprite shader takes. A port of
# IKEMEN GO's PalFX (image.go 27-93, 95-123, 177-220, 278-408), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of
# vibugen_runtime). A character has one, an explod with a palette of its own another, and the world two: all_palfx, over everything, and
# bg_palfx, over the stage. Whoever draws asks get_final. Left out, for they are IKEMEN GO's own parameters: sinmul, sincolor, sinhue,
# hue and an Explod's interpolation.
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")

const TT_SUB := 2

# what was asked for (PalFXDef): as newPalFX's zero value leaves them, until clear() sets newPalFXDef's
var time := 0 # ticks left; below 0: until another takes its place
var sinadd := Vector3i.ZERO # added on top as a sine wave
var sin_period := 0 # of so many ticks (cycletime[0])
var add := Vector3i.ZERO
var mul := Vector3i.ZERO
var color := 0.0
var hue := 0.0
var invertall := false
var invertblend := 0
# the rest, and the effect of this tick (the e_ fields)
var sin_time := 0
var allow_neg := false
var enable := false
var ignore_all_palfx := false
var e_allow_neg := false
var e_invertall := false
var e_invertblend := 0
var e_add := Vector3i.ZERO
var e_mul := Vector3i.ZERO
var e_color := 0.0
var e_hue := 0.0


func copy():
	var c = get_script().new()
	c.add = add
	c.mul = mul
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
	c.e_add = e_add
	c.e_mul = e_mul
	c.e_color = e_color
	c.e_hue = e_hue
	return c


# clearWithNeg: what was asked for back to newPalFXDef's; neg, whether a subtracted sprite's colours are worked out as MUGEN does, which
# a character's own effect has and the world's two have not
func clear(neg := false) -> void:
	time = 0
	sinadd = Vector3i.ZERO
	sin_period = 0
	sin_time = 0
	add = Vector3i.ZERO
	mul = Vector3i(256, 256, 256)
	color = 1.0
	hue = 0.0
	invertall = false
	invertblend = 0
	allow_neg = neg


# The start of a PalFX, PalFX.Run (bytecode.go 6029-6039), or of the effect a HitDef gives (hitDef.Run, 7972-7977): owner is the state's
# owner (st_wgi). A MUGEN 1.1 character's inverted colours invert its blend too.
func begin(owner) -> void:
	clear(true)
	invertblend = default_blend(owner)


# BGPalFX's start (bgPalFX.Run, bytecode.go 6072-6099): the stage's effect inverts blends in a way of its own
func begin_stage() -> void:
	clear()
	invertblend = -3


static func default_blend(owner) -> int:
	var eleven: bool = owner.mugen_version[0] == 1 and owner.mugen_version[1] == 1
	return -2 if eleven and owner.ikemen_version[0] == 0 and owner.ikemen_version[1] == 0 else 0


# sinadd's fourth value, after the three (palFX.runSub, bytecode.go 5964-5976): below 0, the wave begins the other way
func set_sin_period(ticks: int) -> void:
	sin_period = Support.i32(absi(ticks))
	if ticks < 0:
		sinadd = -sinadd


# color (5952-5953): 256 is the sprite's own colours, 0 grey
func set_color(x: float) -> void:
	color = Support.f32(x / 256.0)


# A HitDef's effect given to the one hit (hitResultCheck, char.go 11673-11676)
func take(from) -> void:
	clear(true)
	time = from.time
	color = from.color
	add = from.add
	mul = from.mul
	sinadd = from.sinadd
	sin_period = from.sin_period
	invertall = from.invertall
	invertblend = from.invertblend


# PalFX.step, refresh and tickTimers (image.go 278-349), once a tick: what the effect is on this tick, then a tick less
func step() -> void:
	refresh()
	if not enable:
		return
	if sin_period > 0:
		sin_time = (sin_time + 1) % sin_period
	if time > 0:
		time -= 1


func refresh() -> void:
	enable = time != 0
	if not enable:
		return
	e_mul = mul
	e_add = add
	e_color = color
	e_hue = hue
	e_allow_neg = allow_neg
	e_invertall = invertall
	e_invertblend = 3 if invertblend <= -2 and invertall else invertblend
	if sin_period > 1: # sinAdd (209-220)
		var angle := TAU * sin_time
		if sin_period == 2:
			angle += PI / 2.0
		var wave := sin(angle / sin_period)
		for i in 3:
			e_add[i] += int(wave * sinadd[i])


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
			pf.e_mul = pf.mul
			pf.e_add = pf.add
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
