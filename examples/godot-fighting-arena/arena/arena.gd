# The arena's main scene, written for vibugen: two Bolas in the runtime's world (vibugen_runtime/core/world.gd) on
# the stage of Bola's golden image, player 1 on the keyboard through the real command buffer, player 2 standing still or
# guarding (the G key), through its own command buffer.
# The world is set up as the harness's world_at_start sets it up (runtimes/godot/harness/trace_lib.gd) and runs a frame
# 60 times a second (World.frame): a tick each, but for a KO's slow motion, where a tick takes up to four and the players
# are drawn on their way through it (inter_pos). When a match is over, the next begins.
# Drawing is this scene's own (plan D12: the match shell only has to work): each player's element sprite from
# the baked sprite set, placed as probe 32's prediction places it (oracle/probes/p32-predict.py), each pass with
# Blend.material_for. Where the world halts (a branch the runtime has not ported, or a state this build left out), the
# reason is shown and printed, and after two seconds both players start again.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const Blend = preload("res://vibugen_runtime/rendering/blend.gd")
const Display = preload("res://arena/display.gd")
const Sparks = preload("res://arena/sparks.gd")
const Sounds = preload("res://arena/sounds.gd")

const CHAR_NAME := "bola"
const HOLD_AFTER_HALT := 120 # ticks the halt's reason stays on screen before the restart
const NOTE_TICKS := 150
const DEMO_SEED := 1220211399 # a seed whose intro does not stop (smoke/smoke.gd uses it too)
const INTRO_PICK_TICKS := 2 # a halt this early is the intro's random pick
const FILL := Color8(40, 72, 56) # the stage's bgclearcolor
# CommandList.input_update's bits: U 1, D 2, L 4, R 8, then the buttons a, b, c, x, y, z from bit 4
const BUTTON_KEYS := [KEY_Z, KEY_X, KEY_C, KEY_A, KEY_S, KEY_D] # a, b, c, x, y, z
const KIND_INDEXED := 0
enum Guard { NONE, STANDING, CROUCHING }
const GUARD_NAMES := ["stands still", "guards standing", "guards crouching"]

## Set by a test before the scene enters the tree: called with the tick's number from the fight's start, gives
## player 1's held bits instead of the keyboard.
var script_input: Callable
## Set by a test before the scene enters the tree: the first world's generator seed (0: a random one).
var first_seed := 0
## Set by a test: the round's time in ticks (0: the world's own, 99 seconds).
var round_time := 0
## Matches played to their end since the scene started, for a test.
var matches_ended := 0
## Every halt's reason since the scene started but the intro's (intro_restarts), for a test.
var halts: PackedStringArray = []
## How many times the intro's pick stopped and the round started again at once.
var intro_restarts := 0
## How player 2 defends itself: the G key steps through the three.
var guard_mode := Guard.NONE
## The seed of the world running now.
var seed_now := 0
## The states each player entered, for a test.
var states_seen := [{}, {}]
var fight_ticks := 0 # ticks run since the fight began (round state 2), this world
var world: World

var _data: CharData
var _sprite_set: Resource
var _frames := PackedInt32Array()
var _stride := 9
var _sprite_index := {}
var _notes := {}
var _stage_data := {}
var _halt_text := ""
var _halt_wait := 0
var _note_text := ""
var _note_wait := 0
var _overlay := false
var _keys_down := {} # the arena's own keys (F1, G) held on the last frame
var _sprites: Array = [[], []] # each player's pass nodes
var _materials := {}
var _remap: Array = [[], []]
var _last_state := [-1, -1]
var _layers: Array = [] # each player's node, whose children are its pass nodes; _place_sprites orders the two
var _display: Display
var _name := ""
var _sparks: Sparks # the common sparks' actions and pictures
var _sounds: Sounds
var _spark_layer: Node2D # above both players; its children are the sparks' sprites, reused
var _add_material := CanvasItemMaterial.new()
var _top: Node2D
var _font: Font


func _ready() -> void:
	RenderingServer.set_default_clear_color(Color.BLACK)
	_font = ThemeDB.fallback_font
	_data = _char_data()
	_sprite_set = load("res://chars/%s/data/sprites.tres" % CHAR_NAME)
	for i in _sprite_set.groups.size():
		_sprite_index[_sprite_set.groups[i] << 16 | _sprite_set.numbers[i]] = i
	var fj: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://chars/%s/data/frames.json" % CHAR_NAME))
	_stride = int(fj["stride"])
	_frames = PackedInt32Array(fj["frames"])
	_notes = JSON.parse_string(FileAccess.get_file_as_string("res://arena/notes.json"))
	_stage_data = JSON.parse_string(FileAccess.get_file_as_string("res://arena/stage.json"))
	var players := Node2D.new()
	add_child(players)
	for n in 2:
		_layers.append(Node2D.new())
		players.add_child(_layers[n])
	_sparks = Sparks.new()
	_sounds = Sounds.new()
	add_child(_sounds)
	_spark_layer = Node2D.new()
	_spark_layer.texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR # their pictures are drawn at 3/4 of their size
	add_child(_spark_layer)
	_add_material.blend_mode = CanvasItemMaterial.BLEND_MODE_ADD
	_name = FileAccess.get_file_as_string("res://chars/%s/data/display_name.txt" % CHAR_NAME)
	_display = Display.new()
	add_child(_display)
	_top = Node2D.new()
	add_child(_top)
	_top.draw.connect(_draw_top)
	if "demo" in OS.get_cmdline_user_args(): # the screenshots' run (README.md): keys scripted, overlay on
		_overlay = true
		first_seed = DEMO_SEED
		script_input = _demo_keys
	_new_world()


func _exit_tree() -> void:
	if world != null:
		world.free()
		world = null


# The demo's keys from the fight's start: a light punch (x) and a light kick (a) from afar, then walk forward into P2,
# which is Bola's throw (forward held at body distance 5 or less, no button: bola.cmd's "Throw!"), a light punch and a
# strong one while he holds P2, which throws it down; then crouch, jump forward and a light punch.
func _demo_keys(t: int) -> int:
	if t >= 2 and t < 4:
		return 1 << (CommandList.HELD_BUTTONS_SHIFT + 3)
	if t >= 30 and t < 32:
		return 1 << CommandList.HELD_BUTTONS_SHIFT
	if t >= 55 and t < 95:
		return CommandList.HELD_R
	if t >= 130 and t < 132:
		return 1 << (CommandList.HELD_BUTTONS_SHIFT + 3)
	if t >= 150 and t < 152:
		return 1 << (CommandList.HELD_BUTTONS_SHIFT + 4)
	if t >= 260 and t < 290:
		return CommandList.HELD_D
	if t >= 310 and t < 315:
		return CommandList.HELD_U | CommandList.HELD_R
	if t >= 375 and t < 378:
		return 1 << (CommandList.HELD_BUTTONS_SHIFT + 3)
	return 0


func _char_data() -> CharData:
	var consts = load("res://chars/%s/constants.gd" % CHAR_NAME)
	var data := CharData.new(CHAR_NAME, load("res://chars/%s/states/index.gd" % CHAR_NAME).STATES, consts.VALUES,
		consts.LOCALCOORD)
	data.table = consts.TABLE
	data.mugen_version = consts.MUGEN_VERSION
	data.name_low = consts.NAME_LOW
	data.author_low = consts.AUTHOR_LOW
	data.palette_exists = consts.PALETTE_EXISTS
	data.left_out = consts.LEFT_OUT
	data.ikemen_version = consts.IKEMEN_VERSION
	data.anims = load("res://chars/%s/data/animations.tres" % CHAR_NAME)
	data.commands = load("res://chars/%s/data/commands.tres" % CHAR_NAME).commands
	return data


# A new world at the round's start: both players back at their starts.
func _new_world() -> void:
	if world != null:
		world.free()
	_sounds.stop_all()
	world = World.new() # its _init forgets the last world's halt (Unported.clear)
	world.stage = Stage.from_data(_stage_data)
	world.common_anims = _sparks
	for n in 2:
		var e := Entity.new()
		e.char_data = _data
		e.state_owner = _data
		e.constants = _data.constants
		e.player_no = n
		e.team_side = n % 2 + 1
		e.local_scale = Support.f32(320.0 / _data.localcoord.x)
		e.minus = 3
		e.commands = CommandList.new(InputBuffer.new())
		e.commands.add_rows(_data.commands)
		world.add_player(e)
	seed_now = first_seed if first_seed != 0 and halts.is_empty() and intro_restarts == 0 else randi_range(1, 0x7ffffffe)
	world.randseed = seed_now
	world.asked_palettes = [1, 2]
	if round_time > 0:
		world.max_round_time = round_time
	world.start_match()
	for e in world.players:
		_remap[e.player_no] = _remap_for(e.pal_no)
	_display.begin(world, [_name, _name])
	_last_state = [-1, -1]
	fight_ticks = 0
	_halt_text = ""
	if world.check_halt():
		_on_halt()
	_show()


func _physics_process(_delta: float) -> void:
	if _key_pressed(KEY_F1):
		_overlay = not _overlay
	if _key_pressed(KEY_G):
		guard_mode = (guard_mode + 1) % Guard.size() as Guard
	if Input.is_physical_key_pressed(KEY_F5) and _halt_wait == 0:
		_new_world()
	if _halt_wait > 0:
		_halt_wait -= 1
		if _halt_wait == 0:
			_new_world()
		_top.queue_redraw()
		return
	var fighting := world.round_state() == 2
	var held := 0
	if script_input.is_valid():
		held = script_input.call(fight_ticks) if fighting else 0
	elif world.round_state() >= 2: # after the KO too: the winner can still walk, and a button skips the win pose
		held = _keyboard()
	# no key in the intro: a button there would skip it, which the runtime does not port (World.intro_skip)
	world.players[0].input_held = held
	world.players[1].input_held = _guard_keys() if fighting else 0
	if world.frame() and fighting: # it began a tick
		fight_ticks += 1
	_sounds.play(world)
	world.sound_events.clear()
	if world.post_match:
		matches_ended += 1
		_new_world()
	elif world.halt_reason != "":
		_on_halt()
	else:
		_check_states()
	if _note_wait > 0:
		_note_wait -= 1
	_show()


func _keyboard() -> int:
	var bits := 0
	if Input.is_physical_key_pressed(KEY_UP):
		bits |= CommandList.HELD_U
	if Input.is_physical_key_pressed(KEY_DOWN):
		bits |= CommandList.HELD_D
	if Input.is_physical_key_pressed(KEY_LEFT):
		bits |= CommandList.HELD_L
	if Input.is_physical_key_pressed(KEY_RIGHT):
		bits |= CommandList.HELD_R
	for i in BUTTON_KEYS.size():
		if Input.is_physical_key_pressed(BUTTON_KEYS[i]):
			bits |= 1 << (CommandList.HELD_BUTTONS_SHIFT + i)
	return bits


# Player 2's keys while it guards: back only while player 1 attacks, or it would walk away; down all the time when it
# guards crouching.
func _guard_keys() -> int:
	if guard_mode == Guard.NONE:
		return 0
	var held := CommandList.HELD_D if guard_mode == Guard.CROUCHING else 0
	if world.players[0].move_type == "A":
		held |= CommandList.HELD_R if world.players[1].facing < 0 else CommandList.HELD_L
	return held


# Whether one of the arena's own keys went down on this frame.
func _key_pressed(key: Key) -> bool:
	var down := Input.is_physical_key_pressed(key)
	var before: bool = _keys_down.get(key, false)
	_keys_down[key] = down
	return down and not before


func _on_halt() -> void:
	if world.halt_tick <= INTRO_PICK_TICKS:
		intro_restarts += 1
		# the round's start picks an intro at random, and one of Bola's (192, a Helper) stops: start again at once
		# with another seed rather than every other round, and say so
		_note_text = "the intro stopped by name, started again: " + world.halt_reason
		_note_wait = NOTE_TICKS
		print("arena: seed %d, tick %d: %s" % [seed_now, world.halt_tick, _note_text])
		_new_world()
		return
	halts.append(world.halt_reason)
	_halt_text = "STOPPED BY NAME at tick %d: %s" % [world.halt_tick, world.halt_reason]
	print("arena: seed %d: %s" % [seed_now, _halt_text])
	_halt_wait = HOLD_AFTER_HALT


# A state entered that this build left something out of with no stop (arena/notes.json): said on screen for a while.
func _check_states() -> void:
	for e in world.players:
		if e.state_no == _last_state[e.player_no]:
			continue
		_last_state[e.player_no] = e.state_no
		states_seen[e.player_no][e.state_no] = true
		var key := str(e.state_no)
		if e.state_no >= 0 and _notes.has(key):
			var what: Array = _notes[key]
			var no_hit := what.any(func(n: String) -> bool: return n.contains("HitDef"))
			_note_text = "%sP%d state %d runs without: %s" % ["NO HIT (its HitDef is left out of this build). " if no_hit
				else "", e.player_no + 1, e.state_no, "; ".join(what)]
			_note_wait = NOTE_TICKS
			print("arena: " + _note_text)


# Each palette's row for a player given pal_no at the round's start (Char.remapPal from 1,1 to 1,pal_no), as probe
# 32's prediction takes it: the world does not run RemapPal yet, so the scene does.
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
			if _sprite_index.has(gn):
				remap[ss.palettes[_sprite_index[gn]]] = dst
	return remap


func _view() -> Array:
	var cam = world.camera
	var s := 1.0
	if cam.base_scale() > 0 and cam.scale > 0:
		s = cam.scale / cam.base_scale()
	return [float(cam.pos[0]), float(cam.pos[1]), 3.0 * s]


func _screen(x: float, y: float, view: Array) -> Vector2:
	return Vector2(640 + view[2] * (x - view[0]), 600 + view[2] * (y - view[1]))


func _show() -> void:
	_place_sprites()
	_display.show_world()
	_top.queue_redraw()


# Each player's picture, the lower sprite priority at the back (a thrower stands before the one it holds), and of two
# alike the one whose turn comes later (IKEMEN GO's DrawList.draw, anim.go 1370-1390, and CharList.cueDraw).
func _place_sprites() -> void:
	var view := _view()
	var order := range(world.run_order.size())
	order.sort_custom(func(a: int, b: int) -> bool:
		var by: int = world.run_order[a].spr_priority - world.run_order[b].spr_priority
		return by < 0 or by == 0 and a > b)
	for i in order.size():
		var node: Node2D = _layers[world.run_order[order[i]].player_no]
		node.get_parent().move_child(node, i)
	for e in world.players:
		var nodes: Array = _sprites[e.player_no]
		var used := _place_entity(e, nodes, view)
		for j in range(used, nodes.size()):
			nodes[j].visible = false
	_place_sparks(view)


# One sprite for each spark, the first at the back, on its place and mirrored about it when its attacker faces left.
func _place_sparks(view: Array) -> void:
	var sparks := world.explod_draw_order()
	while _spark_layer.get_child_count() < sparks.size():
		var n := Sprite2D.new()
		n.centered = false
		_spark_layer.add_child(n)
	for i in _spark_layer.get_child_count():
		var s: Sprite2D = _spark_layer.get_child(i)
		s.visible = i < sparks.size()
		if not s.visible:
			continue
		var picture := _sparks.picture(sparks[i])
		var k: float = view[2] / _sparks.pixels_per_unit
		s.texture = picture["texture"]
		s.offset = -picture["axis"]
		s.material = _add_material if picture["add"] else null
		s.scale = Vector2(k * sparks[i].true_facing(), k)
		s.position = _screen(sparks[i].inter_pos.x, sparks[i].inter_pos.y, view)


# Sets the pass nodes of an entity's current element; gives how many it used. An action shown by ChangeAnim2 is the
# thrower's, with the sprites of the one thrown: both players are Bola here, so one list of elements and one set of
# sprites serve. A game of two characters takes the elements from e.anim_char()'s and the sprites from its own.
func _place_entity(e: Entity, nodes: Array, view: Array) -> int:
	var f := e.cur_frame
	if f < 0 or (f + 1) * _stride > _frames.size():
		return 0
	var k := f * _stride
	var i: int = _sprite_index.get(_frames[k] << 16 | _frames[k + 1], -1)
	if i < 0 or _sprite_set.kinds[i] != KIND_INDEXED:
		return 0
	var xs := e.facing * (-1.0 if _frames[k + 4] == 1 else 1.0)
	var ys := -1.0 if _frames[k + 5] == 1 else 1.0
	# A character shaking from a hit, guarded or not, is drawn a unit back on each odd tick of its state (IKEMEN GO's
	# char.go 13010-13013). Only the picture moves.
	var shake := e.facing if e.ghv.hitshaketime > 0 and e.state_time & 1 else 0.0
	var axis := _screen(e.inter_pos.x + e.offset_x() - shake + xs * _frames[k + 2],
		e.inter_pos.y + e.offset_y() + ys * _frames[k + 3], view)
	var w := float(_sprite_set.rects[4 * i + 2])
	var h := float(_sprite_set.rects[4 * i + 3])
	var ax := float(_sprite_set.axes[2 * i])
	var ay := float(_sprite_set.axes[2 * i + 1])
	var at := Vector2(axis.x - view[2] * (ax if xs > 0 else w - ax), axis.y - view[2] * (ay if ys > 0 else h - ay))
	var trans := _frames[k + 6]
	var b: Array = Blend.alpha_to_blend(trans, trans, _frames[k + 7], _frames[k + 8], float(_frames[k + 7]),
		float(_frames[k + 8]), _brightness(e))
	var row: int = _remap[e.player_no][_sprite_set.palettes[i]]
	var used := 0
	for p: Array in Blend.passes(b[0], b[1], b[2]):
		if used == nodes.size():
			var n := Sprite2D.new()
			n.centered = false
			n.region_enabled = true
			_layers[e.player_no].add_child(n)
			nodes.append(n)
		var s: Sprite2D = nodes[used]
		used += 1
		s.visible = true
		s.texture = _sprite_set.atlases[_sprite_set.atlas_of[i]]
		s.region_rect = Rect2(_sprite_set.rects[4 * i], _sprite_set.rects[4 * i + 1], w, h)
		s.flip_h = xs < 0
		s.flip_v = ys < 0
		s.scale = Vector2(view[2], view[2])
		s.position = at
		s.material = _material(p, row)
	return used


# How bright a player is drawn (system.go 3635-3641): in a SuperPause with darken, half, but for the one who made it. IKEMEN GO
# darkens a stage's pictures too, but not its plain colour, which is all this one has.
func _brightness(e: Entity) -> float:
	return world.super_brightness if world.super_time > 0 and e.ignore_darken_time <= 0 else 1.0


func _material(p: Array, row: int) -> ShaderMaterial:
	var key := "%d/%d/%s" % [p[0], row, str(p[1])]
	if not _materials.has(key):
		_materials[key] = Blend.material_for(p, _sprite_set.palette_bank, row)
	return _materials[key]


func _draw() -> void:
	draw_rect(Rect2(160, 0, 960, 720), FILL)


func _draw_top() -> void:
	_top.draw_rect(Rect2(0, 0, 160, 720), Color.BLACK) # the 4:3 stage's sides: sprites past them are not shown
	_top.draw_rect(Rect2(1120, 0, 160, 720), Color.BLACK)
	var view := _view()
	var ground := _screen(0, 0, view).y
	_top.draw_line(Vector2(160, ground), Vector2(1120, ground), Color(1, 1, 1, 0.25), 1.0)
	# the lines stand on the screen's last rows, the keys' the last, under the players' feet and clear of the display
	var lines := PackedStringArray()
	if _overlay:
		for e in world.players:
			lines.append("P%d state %d  anim %d  pos %.1f, %.1f  vel %.2f, %.2f  ctrl %s  life %d  %s%s" % [e.player_no + 1,
				e.state_no, e.anim_no, e.pos.x, e.pos.y, e.vel.x, e.vel.y, str(e.ctrl), e.life, e.state_type, e.move_type])
		lines.append("round state %d  tick %d  camera %.1f, %.1f" % [world.round_state(), world.ticks, view[0], view[1]])
		for e in world.players:
			_draw_boxes(e, view)
	lines.append("G: player 2 " + GUARD_NAMES[guard_mode])
	lines.append("arrows move   Z X C kicks (a b c)   A S D punches (x y z)   F1 debug overlay   F5 restart")
	var y := 712.0 - 18.0 * (lines.size() - 1)
	if _note_wait > 0:
		_top.draw_string(_font, Vector2(168, y - 18), _note_text.left(150), HORIZONTAL_ALIGNMENT_LEFT, 944, 14,
			Color(1, 0.85, 0.3))
	for l in lines:
		_top.draw_string(_font, Vector2(168, y), l, HORIZONTAL_ALIGNMENT_LEFT, -1, 14, Color.WHITE)
		y += 18
	if _halt_text != "":
		_top.draw_rect(Rect2(160, 320, 960, 80), Color(0, 0, 0, 0.75))
		_top.draw_multiline_string(_font, Vector2(176, 348), _halt_text, HORIZONTAL_ALIGNMENT_LEFT, 928, 16, -1,
			Color(1, 0.35, 0.3))


# The element's Clsn1 (red) and Clsn2 (blue) boxes, as the hit check reads them from the animation set of the action's
# owner, and the place the entity stands (yellow), which the controller Offset does not move.
func _draw_boxes(e: Entity, view: Array) -> void:
	var an = e.anim_char().anims
	if e.cur_frame < 0 or an == null:
		return
	var x := e.inter_pos.x + e.offset_x()
	var y := e.inter_pos.y + e.offset_y()
	for pair in [[an.clsn2_first, an.clsn2, Color(0.3, 0.5, 1)], [an.clsn1_first, an.clsn1, Color(1, 0.25, 0.25)]]:
		var first: PackedInt32Array = pair[0]
		var bits: PackedInt32Array = pair[1]
		if e.cur_frame + 1 >= first.size():
			continue
		for b in range(first[e.cur_frame], first[e.cur_frame + 1]):
			var v := bits.slice(4 * b, 4 * b + 4).to_byte_array().to_float32_array()
			var a := _screen(x + e.facing * v[0], y + v[1], view)
			var c := _screen(x + e.facing * v[2], y + v[3], view)
			var r := Rect2(a, Vector2.ZERO).expand(c)
			_top.draw_rect(r, Color(pair[2], 0.2))
			_top.draw_rect(r, pair[2], false, 1.0)
	var o := _screen(e.inter_pos.x, e.inter_pos.y, view)
	_top.draw_line(o - Vector2(6, 0), o + Vector2(6, 0), Color.YELLOW)
	_top.draw_line(o - Vector2(0, 6), o + Vector2(0, 6), Color.YELLOW)
