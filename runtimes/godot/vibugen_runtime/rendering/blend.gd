# How a sprite is laid over what is already drawn: IKEMEN GO's Animation.alphaToBlend (anim.go 831-871) and
# renderWithBlending (render.go 770-939), for an indexed sprite (whose source factor is SrcAlpha), ported
# for vibugen under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). A draw becomes one
# or two passes, each a blend IKEMEN GO sets on OpenGL, and the alpha and the palette effect it gives the sprite shader; the draw gives each
# pass the material that blends that way (rendering/palette_palfx_*.gdshader).
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

# IKEMEN GO's TransType
const TT_NONE := 0
const TT_ADD := 1
const TT_SUB := 2
const TT_SUBADD := 3
const TT_DEFAULT := 4

# A pass's blend, as IKEMEN GO's renderer sets it: the equation, the source factor and the destination factor
const PASS_MIX := 0 # add, SrcAlpha, OneMinusSrcAlpha: drawn over
const PASS_ADD := 1 # add, SrcAlpha, One
const PASS_SUB := 2 # reverse subtract, SrcAlpha, One: taken from what is drawn
const PASS_DIM := 3 # add, Zero, OneMinusSrcAlpha: what is drawn darkened by the sprite's alpha

# A draw's palette effect as the shader takes it when there is none (PalFx.get_final)
const NO_EFFECT := {"neg": false, "gray": 0.0, "add": [0.0, 0.0, 0.0], "mult": [1.0, 1.0, 1.0], "hue": 0.0, "invblend": 0}

# The shader of each pass: the sprite shader (palette_palfx.gdshaderinc) with that pass's blend; the darkening pass is
# the mix with its colour 0, which leaves what is drawn times one less the alpha, as IKEMEN GO's (Zero,
# OneMinusSrcAlpha) does.
const SHADER_OF := {
	PASS_MIX: preload("res://vibugen_runtime/rendering/palette_palfx_mix.gdshader"),
	PASS_DIM: preload("res://vibugen_runtime/rendering/palette_palfx_mix.gdshader"),
	PASS_ADD: preload("res://vibugen_runtime/rendering/palette_palfx_add.gdshader"),
	PASS_SUB: preload("res://vibugen_runtime/rendering/palette_palfx_sub.gdshader"),
}


# alphaToBlend: a draw's mode and its source and destination alphas (0 to 256) as the renderer takes them: [mode, src,
# dst], the alphas 0 to 255. A draw of TT_DEFAULT takes its frame's mode and the frame's alphas as interpolated (the
# caller gives the draw's own, a sprite's or a Trans controller's, and the frame's); a default left is none at 255, 0.
# src + dst = 256 becomes dst = 255 - src, and src is scaled by the system's brightness.
static func alpha_to_blend(mode: int, cur: int, sa: int, da: int, isa: float, ida: float, brightness: float) -> Array:
	if mode == TT_DEFAULT:
		mode = cur
		sa = Support.i32_of(isa)
		da = Support.i32_of(ida)
	if mode == TT_DEFAULT:
		mode = TT_NONE
		sa = 255
		da = 0
	if sa + da == 256:
		da = 255 - sa
	sa = Support.i32_of(Support.f32(float(sa) * brightness))
	return [mode, clampi(sa, 0, 255), clampi(da, 0, 255)]


# renderWithBlending: the passes of a draw, each [pass, alpha, effect]. None of them for a draw that shows nothing. An effect that
# inverts the colours may also turn adding into subtracting, and back (its invblend: AllPalFX and BGPalFX's -3 and the character's own).
static func passes(mode: int, sa: int, da: int, effect := NO_EFFECT) -> Array:
	var src := clampf(Support.f32(float(sa) / 255.0), 0.0, 1.0)
	var dst := clampf(Support.f32(float(da) / 255.0), 0.0, 1.0)
	if mode == TT_NONE:
		dst = 0.0
	var invblend: int = effect["invblend"]
	var add := PASS_SUB if invblend >= 1 else PASS_ADD
	var sub := PASS_ADD if invblend >= 1 else PASS_SUB
	var out := []
	if mode == TT_SUB:
		if src == 0.0 and dst == 1.0:
			return out
		if src == 1.0 and dst == 1.0:
			out.append([sub, 1.0, _inverted(effect) if invblend >= 1 else effect])
			return out
		if dst < 1.0:
			out.append([PASS_DIM, Support.f32(1.0 - dst), effect])
		if src > 0.0:
			out.append([sub, src, _inverted(effect) if invblend >= 1 else effect])
		return out
	if mode == TT_SUBADD:
		Unported.written("trans.subadd", "SubAdd blending (render.go 830-889)")
		return out
	if src == 0.0 and dst == 1.0:
		return out
	if src == 1.0 and dst == 0.0:
		out.append([PASS_MIX, 1.0, effect])
		return out
	if src == 1.0 and dst == 1.0:
		out.append([add, 1.0, _inverted(effect) if invblend >= 1 else effect])
		return out
	if dst < 1.0:
		out.append([PASS_DIM, Support.f32(1.0 - dst), effect])
	if src > 0.0:
		var turned := invblend >= 1 and dst == 1.0
		if turned and invblend >= 2:
			effect = _inverted(effect)
		if (invblend <= -1 or invblend >= 2) and src < 1.0:
			var both := Support.f32(src + dst)
			var sum := Support.f32(Support.f32(absf(effect["add"][0]) + absf(effect["add"][1])) + absf(effect["add"][2]))
			var more := Support.f32(maxf(Support.f32(255.0 * Support.f32(sum - both)), 512.0) / 128.0)
			effect = effect.duplicate(true)
			for i in 3:
				effect["mult"][i] = Support.f32(effect["mult"][i] * src)
			src = Support.f32(both * Support.f32(pow(more, 3.0)))
		out.append([PASS_SUB if turned else PASS_ADD, src, effect])
	return out


# The effect with its add the other way round (invertAColor), and for invblend 3 without its inverting (disableNeg): the subtracting
# inverts already
static func _inverted(effect: Dictionary) -> Dictionary:
	var out := effect.duplicate(true)
	for i in 3:
		out["add"][i] = -out["add"][i]
	if out["invblend"] == 3:
		out["neg"] = false
	return out


# The material that draws one pass of an indexed sprite: the pass's shader, the character's palette bank, the row of
# the palette the draw takes, the pass's alpha and its palette effect.
static func material_for(p: Array, palette_bank: Texture2D, row: int) -> ShaderMaterial:
	var m := ShaderMaterial.new()
	set_material(m, p, palette_bank, row)
	return m


# The same into a material there is: for whoever keeps one a sprite, as an effect may change on every tick.
static func set_material(m: ShaderMaterial, p: Array, palette_bank: Texture2D, row: int) -> void:
	if m.shader != SHADER_OF[p[0]]:
		m.shader = SHADER_OF[p[0]]
	m.set_shader_parameter("palette_bank", palette_bank)
	m.set_shader_parameter("palette_row", row)
	m.set_shader_parameter("alpha", p[1])
	m.set_shader_parameter("dim", p[0] == PASS_DIM)
	var effect: Dictionary = p[2]
	m.set_shader_parameter("add", Vector3(effect["add"][0], effect["add"][1], effect["add"][2]))
	m.set_shader_parameter("mult", Vector3(effect["mult"][0], effect["mult"][1], effect["mult"][2]))
	m.set_shader_parameter("gray", effect["gray"])
	m.set_shader_parameter("hue", effect["hue"])
	m.set_shader_parameter("neg", effect["neg"])
