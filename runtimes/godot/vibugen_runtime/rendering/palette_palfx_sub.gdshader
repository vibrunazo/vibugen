// An indexed sprite's pass taken from what is drawn (ReverseSubtract, SrcAlpha, One: Blend.PASS_SUB): the sprite shader of
// palette_palfx.gdshaderinc with that blend. Written for vibugen.
shader_type canvas_item;
render_mode blend_sub, unshaded;

#include "res://vibugen_runtime/rendering/palette_palfx.gdshaderinc"
