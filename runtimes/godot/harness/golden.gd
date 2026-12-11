# The Godot side of probes 32 and 33 (oracle/probes/p32-golden.md, p33-bola-golden.md), written for vibugen: the ticks
# of a golden scene, each drawn as the runtime draws a sprite, shown one after another so that one launch of the kit's
# capture takes them all. golden/shots.json (written by TestGoldenImage) gives "base" and "every", and "shots": for
# each, p32-predict.py's draws for its tick, with the character's sprite set and the stage's fill. Shot k is the one
# shown on the scene's frames base + every * k to base + every * (k + 1) - 1, the first before them and the last after
# them, so a file of one shot shows it on every frame. Each draw gives the sprite, its top-left on the 1280x720 screen,
# its flips, its palette row and its frame's transparency. Each draw is the baked sprite set's
# (chars/<name>/data/sprites.tres): its atlas rectangle, drawn at scale 3, in one sprite node a pass of
# rendering/blend.gd's, each with the material Blend.material_for gives it. The black screen and the stage's fill are
# drawn first. Placement is the harness's, from the prediction, which IKEMEN GO's shots confirm; the passes, the shaders
# and the baked textures are the runtime's and the baker's. Sprite nodes only: the kit's capture hides UI.
extends Node2D

const Blend := preload("res://vibugen_runtime/rendering/blend.gd")


var _shots: Array[Node2D] = []
var _base := 0
var _every := 1
var _frame := 0


func _ready() -> void:
	var file: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://golden/shots.json"))
	_base = int(file["base"])
	_every = int(file["every"])
	RenderingServer.set_default_clear_color(Color.BLACK)
	for spec: Dictionary in file["shots"]:
		var shot := Node2D.new()
		shot.visible = false
		_draw_shot(shot, spec)
		add_child(shot)
		_shots.append(shot)
	_show(0)


func _process(_delta: float) -> void:
	_frame += 1
	_show(clampi((_frame - _base) / _every, 0, _shots.size() - 1) if _frame >= _base else 0)


func _show(k: int) -> void:
	for i in _shots.size():
		_shots[i].visible = i == k


func _draw_shot(shot: Node2D, spec: Dictionary) -> void:
	var white := Image.create(1, 1, false, Image.FORMAT_RGBA8)
	white.set_pixel(0, 0, Color.WHITE)
	var fill := Sprite2D.new()
	fill.texture = ImageTexture.create_from_image(white)
	fill.centered = false
	fill.position = Vector2(160, 0)
	fill.scale = Vector2(960, 720)
	fill.modulate = Color8(int(spec["fill"][0]), int(spec["fill"][1]), int(spec["fill"][2]))
	shot.add_child(fill)
	var sprite_set: Resource = load(spec["set"])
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
			shot.add_child(s)


func _index(sprite_set: Resource, group: int, number: int) -> int:
	for i in sprite_set.groups.size():
		if sprite_set.groups[i] == group and sprite_set.numbers[i] == number:
			return i
	push_error("golden: no sprite %d,%d" % [group, number])
	return -1
