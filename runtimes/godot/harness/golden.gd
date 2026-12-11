# Probe 32's Godot side (oracle/probes/p32-golden.md), written for vibugen: one tick of vggold's golden scene, drawn as
# the runtime draws a sprite. golden/draws.json (p32-predict.py's draws for the tick) gives each draw in order: the
# sprite, its top-left on the 1280x720 screen, its flips, its palette row and its frame's transparency. Each draw is
# the baked sprite set's (chars/vggold/data/sprites.tres): its atlas rectangle, drawn at scale 3, in one sprite node a
# pass of rendering/blend.gd's, each with the material Blend.material_for gives it. The black screen and the stage's fill are
# drawn first. Placement is the harness's, from the prediction, which IKEMEN GO's shots confirm; the passes, the
# shaders and the baked textures are the runtime's and the baker's. Sprite nodes only: the kit's capture hides UI.
extends Node2D

const Blend := preload("res://vibugen_runtime/rendering/blend.gd")
const FILL := Color8(64, 96, 128)


func _ready() -> void:
	RenderingServer.set_default_clear_color(Color.BLACK)
	var white := Image.create(1, 1, false, Image.FORMAT_RGBA8)
	white.set_pixel(0, 0, Color.WHITE)
	var fill := Sprite2D.new()
	fill.texture = ImageTexture.create_from_image(white)
	fill.centered = false
	fill.position = Vector2(160, 0)
	fill.scale = Vector2(960, 720)
	fill.modulate = FILL
	add_child(fill)
	var spec: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://golden/draws.json"))
	var sprite_set: Resource = load("res://chars/vggold/data/sprites.tres")
	for d: Dictionary in spec["draws"]:
		var i := _index(sprite_set, int(d["group"]), int(d["number"]))
		var b: Array = Blend.alpha_to_blend(int(d["trans"]), int(d["trans"]), int(d["src"]), int(d["dst"]),
			float(d["src"]), float(d["dst"]), 1.0)
		for p: Array in Blend.passes(b[0], b[1], b[2]):
			var s := Sprite2D.new()
			s.texture = sprite_set.atlases[sprite_set.atlas_of[i]]
			s.region_enabled = true
			s.region_rect = Rect2(sprite_set.rects[4 * i], sprite_set.rects[4 * i + 1], sprite_set.rects[4 * i + 2],
				sprite_set.rects[4 * i + 3])
			s.centered = false
			s.flip_h = d["flip_h"]
			s.flip_v = d["flip_v"]
			s.scale = Vector2(3, 3)
			s.position = Vector2(int(d["x"]), int(d["y"]))
			s.material = Blend.material_for(p, sprite_set.palette_bank, int(d["row"]))
			add_child(s)


func _index(sprite_set: Resource, group: int, number: int) -> int:
	for i in sprite_set.groups.size():
		if sprite_set.groups[i] == group and sprite_set.numbers[i] == number:
			return i
	push_error("golden: no sprite %d,%d" % [group, number])
	return -1
