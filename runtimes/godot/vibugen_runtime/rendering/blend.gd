# How a sprite is laid over what is already drawn: IKEMEN GO's Animation.alphaToBlend (anim.go 831-871) and
# renderWithBlending (render.go 770-939), for an indexed sprite (whose source factor is SrcAlpha) with no PalFX, ported
# for vibugen under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). A draw becomes one
# or two passes, each a blend IKEMEN GO sets on OpenGL and the alpha it gives the sprite shader; the draw gives each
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


# renderWithBlending: the passes of a draw, each [pass, alpha]. None of them for a draw that shows nothing.
static func passes(mode: int, sa: int, da: int) -> Array:
	var src := clampf(Support.f32(float(sa) / 255.0), 0.0, 1.0)
	var dst := clampf(Support.f32(float(da) / 255.0), 0.0, 1.0)
	if mode == TT_NONE:
		dst = 0.0
	var out := []
	if mode == TT_SUB:
		if src == 0.0 and dst == 1.0:
			return out
		if src == 1.0 and dst == 1.0:
			out.append([PASS_SUB, 1.0])
			return out
		if dst < 1.0:
			out.append([PASS_DIM, Support.f32(1.0 - dst)])
		if src > 0.0:
			out.append([PASS_SUB, src])
		return out
	if mode == TT_SUBADD:
		Unported.written("trans.subadd", "SubAdd blending (render.go 830-889)")
		return out
	if src == 0.0 and dst == 1.0:
		return out
	if src == 1.0 and dst == 0.0:
		out.append([PASS_MIX, 1.0])
		return out
	if src == 1.0 and dst == 1.0:
		out.append([PASS_ADD, 1.0])
		return out
	if dst < 1.0:
		out.append([PASS_DIM, Support.f32(1.0 - dst)])
	if src > 0.0:
		out.append([PASS_ADD, src])
	return out


# The material that draws one pass of an indexed sprite: the pass's shader, the character's palette bank, the row of
# the palette the draw takes, and the pass's alpha. PalFX stays neutral: getFinalPalFx is not ported yet.
static func material_for(p: Array, palette_bank: Texture2D, row: int) -> ShaderMaterial:
	var m := ShaderMaterial.new()
	m.shader = SHADER_OF[p[0]]
	m.set_shader_parameter("palette_bank", palette_bank)
	m.set_shader_parameter("palette_row", row)
	m.set_shader_parameter("alpha", p[1])
	m.set_shader_parameter("dim", p[0] == PASS_DIM)
	return m
