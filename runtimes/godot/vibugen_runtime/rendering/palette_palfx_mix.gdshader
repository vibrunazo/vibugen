// An indexed sprite's pass over what is drawn (Add, SrcAlpha, OneMinusSrcAlpha: Blend.PASS_MIX), and with dim the darkening first pass (Blend.PASS_DIM): the sprite shader of
// palette_palfx.gdshaderinc with that blend. Written for vibugen.
shader_type canvas_item;
render_mode blend_mix, unshaded;

#include "res://vibugen_runtime/rendering/palette_palfx.gdshaderinc"
