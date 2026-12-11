// An indexed sprite's pass added to what is drawn (Add, SrcAlpha, One: Blend.PASS_ADD): the sprite shader of
// palette_palfx.gdshaderinc with that blend. Written for vibugen.
shader_type canvas_item;
render_mode blend_add, unshaded;

#include "res://vibugen_runtime/rendering/palette_palfx.gdshaderinc"
