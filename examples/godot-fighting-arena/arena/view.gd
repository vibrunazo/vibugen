# The fight as it is drawn, written for vibugen: the stage, which is one plain colour and the line of its ground, and on it the
# characters, their afterimages and the explods, each a sprite or two (its blend's passes), in the order the runtime gives
# (rendering/draw_order.gd). The bars and the texts are display.gd's and arena.gd's, in front of all this.
#
# A character's pictures go through the runtime's sprite shader, so its palette, its blends and its palette effects are IKEMEN GO's. The
# common actions' are the arena's own (sparks.gd), in true colours, of which a palette effect changes only the brightness (its mul). The
# plain colour and the ground's line stand for the pictures a stage would have, so BGPalFX and AllPalFX show on them and a SuperPause
# darkens them, which in IKEMEN GO is so of a stage's pictures and not of its plain colour; the shake moves the line, as it would those.
# An EnvColor's colour takes the place of both, and nothing changes it.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Blend = preload("res://vibugen_runtime/rendering/blend.gd")
const DrawOrder = preload("res://vibugen_runtime/rendering/draw_order.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")
const Sparks = preload("res://arena/sparks.gd")

const FILL := Color8(40, 72, 56) # the stage's bgclearcolor
const GROUND_COLOR := Color(1, 1, 1, 0.25)
const FIELD := Rect2(160, 0, 960, 720) # the 4:3 stage in the window
const PIXELS := 3.0 # to a unit of the 320x240 screen
const GROUND := 600.0 # the window's row of the stage's ground, the camera at rest
const KIND_INDEXED := 0
const TRANS := {"none": Blend.TT_NONE, "add": Blend.TT_ADD, "sub": Blend.TT_SUB, "default": Blend.TT_DEFAULT}

## What this frame draws, from the back: each a DrawOrder.Item and its sprites.
var drawn: Array = []
var sparks := Sparks.new() # the common actions' and their pictures
var sprite_index := {} # by group << 16 | number, the sprite's place in the set's arrays

var _world: World
var _fill := ColorRect.new() # the stage's plain colour
var _ground := ColorRect.new() # and its ground's line
var _pictures := Node2D.new() # whose children are the sprites, reused
var _sprite_set: Resource
var _frames: PackedInt32Array # each element's sprite, offset, flips and blend
var _stride := 9
var _remap := {} # by player number, each palette's row
var _origin := Vector2.ZERO # the window's place of the stage's 0, 0
var _scale := PIXELS
var _used := 0 # sprites taken on this frame
var _blends := {"add": CanvasItemMaterial.new(), "sub": CanvasItemMaterial.new()} # the common actions' pictures'


func _init(char_name: String) -> void:
	_sprite_set = load("res://chars/%s/data/sprites.tres" % char_name)
	for i in _sprite_set.groups.size():
		sprite_index[_sprite_set.groups[i] << 16 | _sprite_set.numbers[i]] = i
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://chars/%s/data/frames.json" % char_name))
	_stride = int(data["stride"])
	_frames = PackedInt32Array(data["frames"])
	_fill.position = FIELD.position
	_fill.size = FIELD.size
	_ground.size = Vector2(FIELD.size.x, 1)
	for node: Node in [_fill, _ground, _pictures]:
		add_child(node)
	_blends["add"].blend_mode = CanvasItemMaterial.BLEND_MODE_ADD
	_blends["sub"].blend_mode = CanvasItemMaterial.BLEND_MODE_SUB


## A new match's world, its characters' palettes chosen.
func begin(world: World) -> void:
	_world = world
	_remap.clear()


## Draws the world as it is now.
func show_world() -> void:
	if _remap.size() > _world.players.size(): # somebody has left the match (World.leave)
		_remap.clear()
	var cam = _world.camera
	_scale = PIXELS
	if cam.base_scale() > 0 and cam.scale > 0:
		_scale *= cam.scale / cam.base_scale()
	_origin = Vector2(FIELD.get_center().x, GROUND) - _scale * Vector2(cam.pos[0], cam.pos[1]) - PIXELS * _world.env_shake.offset
	drawn.clear()
	_used = 0
	for item in DrawOrder.of(_world):
		if item.covered():
			continue
		var first := _used
		_draw_item(item)
		drawn.append([item, _pictures.get_children().slice(first, _used)])
	for i in range(_used, _pictures.get_child_count()):
		_pictures.get_child(i).visible = false
	var covered: bool = _world.env_color.time != 0
	_fill.color = _world.env_color.color() if covered else stage_color(FILL)
	_ground.color = stage_color(GROUND_COLOR)
	show_stage(not covered)
	_ground.position = Vector2(FIELD.position.x, on_screen(0, 0).y - 0.5)


## Shows or hides the stage's pictures, of which there is the ground's line.
func show_stage(on: bool) -> void:
	_ground.visible = on


## Where a place on the stage is in the window.
func on_screen(x: float, y: float) -> Vector2:
	return _origin + _scale * Vector2(x, y)


## The sprites of a character's own picture, or of an explod's or a projectile's; none when it is not drawn.
func sprites_of(what: Object) -> Array:
	for pair: Array in drawn:
		var item: DrawOrder.Item = pair[0]
		var whose: Object = item.explod if item.explod != null else item.projectile if item.projectile != null else item.entity
		if item.image == null and what == whose:
			return pair[1]
	return []


## The colour the stage is drawn in: its own through the palette effects, the stage's and everybody's, and that darkened.
func stage_color(color: Color, stages: PalFx = _world.bg_palfx, light := _light()) -> Color:
	var effect := PalFx.get_final(stages, _world.all_palfx, Blend.TT_NONE, [255, 0])
	var c := color
	if effect["hue"] != 0.0:
		c.h = fposmod(c.h + effect["hue"], 1.0)
	var rgb := Vector3(c.r, c.g, c.b)
	if effect["neg"]:
		rgb = Vector3.ONE - rgb
	rgb = rgb.lerp(Vector3.ONE * (rgb.x + rgb.y + rgb.z) / 3.0, effect["gray"])
	for i in 3:
		rgb[i] = clampf((rgb[i] + effect["add"][i]) * effect["mult"][i], 0.0, 1.0) * light
	return Color(rgb.x, rgb.y, rgb.z, color.a)


# An action shown by ChangeAnim2 is the thrower's, with the sprites of the one thrown: both players are Bola here, so one list of elements
# and one set of sprites serve. A game of two characters takes the elements from e.anim_char()'s and the sprites from its own.
func _draw_item(item: DrawOrder.Item) -> void:
	var e := item.entity
	if item.explod != null or item.projectile != null: # which are drawn alike, but that a projectile is blended as its action says
		var x: Object = item.explod if item.explod != null else item.projectile
		var size: Vector2 = x.draw_scale() * x.action_scale()
		if x.anim_ffx == "" or x.anim_ffx == "s":
			_draw_element(item, x.cur_frame, x.draw_pos(), size)
		else:
			_draw_picture(item, sparks.pictures[x.cur_frame], x.draw_pos(), size)
	elif item.image != null:
		_draw_element(item, item.image.element, item.image.place, item.image.size)
	else:
		_draw_element(item, e.cur_frame, e.draw_pos(), e.draw_scale())


# A character's sprite: its axis at a place, in units of the 320-wide screen, and its size, below 0 for mirrored (Animation.Draw,
# anim.go 916-1010). It turns about its axis: the element's own offset moves it, and is not turned.
func _draw_element(item: DrawOrder.Item, element: int, place: Vector2, size: Vector2) -> void:
	if element < 0 or (element + 1) * _stride > _frames.size():
		return
	var f := _frames.slice(element * _stride, (element + 1) * _stride) # group, number, x, y, flips, blend, its alphas
	var i: int = sprite_index.get(f[0] << 16 | f[1], -1)
	if i < 0 or _sprite_set.kinds[i] != KIND_INDEXED:
		return
	if f[4] == 1:
		size.x = -size.x
	if f[5] == 1:
		size.y = -size.y
	var rect := Rect2(_sprite_set.rects[4 * i], _sprite_set.rects[4 * i + 1], _sprite_set.rects[4 * i + 2], _sprite_set.rects[4 * i + 3])
	var alpha := item.alpha()
	var b: Array = Blend.alpha_to_blend(TRANS[item.trans()], f[6], alpha.x, alpha.y, float(f[7]), float(f[8]), _brightness(item))
	var effect := PalFx.get_final(item.palfx(), _world.all_palfx, b[0], [b[1], b[2]])
	for p: Array in Blend.passes(b[0], b[1], b[2], effect):
		var s := _next_sprite()
		s.texture = _sprite_set.atlases[_sprite_set.atlas_of[i]]
		s.region_enabled = true
		s.region_rect = rect
		s.offset = -Vector2(_sprite_set.axes[2 * i], _sprite_set.axes[2 * i + 1])
		s.texture_filter = CanvasItem.TEXTURE_FILTER_NEAREST
		s.modulate = Color.WHITE
		var m: ShaderMaterial = s.get_meta("shader")
		Blend.set_material(m, p, _sprite_set.palette_bank, _rows_of(item.entity)[_sprite_set.palettes[i]])
		s.material = m
		_put(s, item, place + size * Vector2(f[2], f[3]), size)


# A common action's picture (sparks.gd's)
func _draw_picture(item: DrawOrder.Item, picture: Dictionary, place: Vector2, size: Vector2) -> void:
	var trans := item.trans()
	var mult: Array = PalFx.get_final(item.palfx(), _world.all_palfx, Blend.TT_ADD, [255, 255])["mult"]
	var bright := _brightness(item)
	var s := _next_sprite()
	s.texture = picture["texture"]
	s.region_enabled = false
	s.offset = -picture["axis"]
	s.texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR # they are drawn at 3/4 of their size
	s.modulate = Color(minf(mult[0], 1.0) * bright, minf(mult[1], 1.0) * bright, minf(mult[2], 1.0) * bright,
		1.0 if trans == "default" else clampf(item.alpha().x / 255.0, 0.0, 1.0))
	s.material = _blends.get(("add" if picture["add"] else "none") if trans == "default" else trans)
	_put(s, item, place, size / sparks.pixels_per_unit)


# Puts a sprite's axis on a place of the stage, or for an explod of the screen, on one of that: 0, 0 is the middle of its top (DrawList.draw,
# anim.go 1421-1429). The shake and the camera move only the first.
func _put(s: Sprite2D, item: DrawOrder.Item, place: Vector2, size: Vector2) -> void:
	s.rotation_degrees = -item.angle()
	if item.explod != null and item.explod.space == "screen":
		s.position = Vector2(FIELD.get_center().x, 0) + PIXELS * place
		s.scale = PIXELS * size
	else:
		s.position = on_screen(place.x, place.y)
		s.scale = _scale * size


# How bright the stage is drawn (system.go 3635-3641): in a SuperPause with darken, half.
func _light() -> float:
	return _world.super_brightness if _world.super_time > 0 else 1.0


# How bright a thing on it is: the same, but for what is the SuperPause's maker's.
func _brightness(item: DrawOrder.Item) -> float:
	return 1.0 if item.undarkened() else _light()


func _next_sprite() -> Sprite2D:
	if _used == _pictures.get_child_count():
		var s := Sprite2D.new()
		s.centered = false
		s.set_meta("shader", ShaderMaterial.new())
		_pictures.add_child(s)
	_used += 1
	var next: Sprite2D = _pictures.get_child(_used - 1)
	next.visible = true
	return next


# Each palette's row for a player given pal_no at the round's start (Char.remapPal from 1,1 to 1,pal_no), as probe
# 32's prediction takes it: the world does not run RemapPal yet, so the scene does.
func _rows_of(e: Entity) -> Array:
	if not _remap.has(e.player_no):
		_remap[e.player_no] = _remap_for(e.pal_no)
	return _remap[e.player_no]


func _remap_for(pal_no: int) -> Array:
	var ss = _sprite_set
	var remap := []
	for r in ss.palette_lengths.size():
		remap.append(r)
	var src := -1
	var dst := -1
	for k in range(0, ss.palette_table.size(), 3):
		if ss.palette_table[k] == 1 and ss.palette_table[k + 1] == 1:
			src = ss.palette_table[k + 2]
		if ss.palette_table[k] == 1 and ss.palette_table[k + 1] == pal_no:
			dst = ss.palette_table[k + 2]
	if src < 0 or dst < 0:
		return remap
	remap[src] = dst
	for key in ss.duplicates:
		if int(key) == src:
			for d in ss.duplicates[key]:
				remap[int(d)] = dst
	if ss.sff_version == 1:
		for gn in [0, 9000 << 16]:
			if sprite_index.has(gn):
				remap[ss.palettes[sprite_index[gn]]] = dst
	return remap
