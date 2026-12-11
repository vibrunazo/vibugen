// The sprite shader of IKEMEN GO v1.0.0 (src/shaders/sprite.frag.glsl 41-131), for an indexed sprite, ported for vibugen
// under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime): the palette lookup, then PalFX
// in IKEMEN GO's order (hue, invertall, colour, add, mul with the pass's alpha) and the tint. Each blend a pass needs
// is a shader of its own (palette_palfx_mix, _add, _sub), which includes this. Not ported, as no character's sprite
// draw reaches them: the flat colour (isFlat, FillRect's), the trapezoid (isTrapez, a shear), the mask of -1 (a stage
// background's), and true-colour sprites (isRgba), which the baker does not bake yet.

// The character's palettes, one a row, 256 texels wide (the baker's palette_bank.png).
uniform sampler2D palette_bank : filter_nearest, repeat_disable;
// The palette's row, as the draw picks it (its remaps applied).
uniform int palette_row = 0;
// The pass's alpha (renderWithBlending's).
uniform float alpha = 1.0;
// PalFX as the shader takes it (getFinalPalFx's ShaderPalFX); neutral by default.
uniform vec3 add = vec3(0.0);
uniform vec3 mult = vec3(1.0);
uniform float gray = 0.0;
uniform float hue = 0.0;
uniform bool neg = false;
uniform vec4 tint = vec4(0.0);
// The first pass of AddAlpha, Add1 and Sub with alpha (Zero, OneMinusSrcAlpha): the colour 0 drawn with
// palette_palfx_mix's blend darkens what is drawn by the alpha, as IKEMEN GO's pass does.
uniform bool dim = false;

vec3 rgb2hsv(vec3 c) {
	vec4 K = vec4(0.0, -1.0 / 3.0, 2.0 / 3.0, -1.0);
	vec4 p = mix(vec4(c.bg, K.wz), vec4(c.gb, K.xy), step(c.b, c.g));
	vec4 q = mix(vec4(p.xyw, c.r), vec4(c.r, p.yzx), step(p.x, c.r));
	float d = q.x - min(q.w, q.y);
	float e = 1.0e-10;
	return vec3(abs(q.z + (q.w - q.y) / (6.0 * d + e)), d / (q.x + e), q.x);
}

vec3 hsv2rgb(vec3 c) {
	vec4 K = vec4(1.0, 2.0 / 3.0, 1.0 / 3.0, 3.0);
	vec3 p = abs(fract(c.xxx + K.xyz) * 6.0 - K.www);
	return c.z * mix(K.xxx, clamp(p - K.xxx, 0.0, 1.0), c.y);
}

vec3 hue_shift(vec3 color, float dhue) {
	vec3 colorhsv = rgb2hsv(color);
	colorhsv.x = mod(colorhsv.x + dhue, 1.0);
	return hsv2rgb(colorhsv);
}

void fragment() {
	// the index, the atlas's texel under the fragment (IKEMEN GO samples its own texture nearest, the same texel),
	// then its palette entry: IKEMEN GO samples the 256-wide palette at index / 255 * 0.9966, which lands on entry
	// index for every index from 0 to 255 (computed), so the entry is fetched directly
	ivec2 size = textureSize(TEXTURE, 0);
	float index = texelFetch(TEXTURE, ivec2(floor(UV * vec2(size))), 0).r;
	vec4 c = texelFetch(palette_bank, ivec2(int(round(index * 255.0)), palette_row), 0);
	if (hue != 0.0) {
		c.rgb = hue_shift(c.rgb, hue);
	}
	if (neg) {
		c.rgb = vec3(1.0) - c.rgb;
	}
	c.rgb = mix(vec3((c.r + c.g + c.b) / 3.0), c.rgb, 1.0 - gray);
	c.rgb += add;
	c *= vec4(mult, alpha);
	c.rgb = mix(c.rgb, tint.rgb * c.a, tint.a);
	if (dim) {
		c.rgb = vec3(0.0);
	}
	COLOR = c;
}
