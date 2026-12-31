# The arena's main scene, written for vibugen: two Bolas in the runtime's world (vibugen_runtime/core/world.gd) on
# the stage of Bola's golden image, player 1 on the keyboard through the real command buffer, player 2 standing still or
# guarding (the G key), through its own command buffer.
# The world is set up as the harness's world_at_start sets it up (runtimes/godot/harness/trace_lib.gd) and runs a frame
# 60 times a second (World.frame): a tick each, but for a KO's slow motion, where a tick takes up to four and the players
# are drawn on their way through it (inter_pos). When a match is over, the next begins.
# The drawing is view.gd's, the bars display.gd's. Where the world halts (a branch the runtime has not ported, or a state this build left out), the
# reason is shown and printed, and after two seconds both players start again.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const Display = preload("res://arena/display.gd")
const View = preload("res://arena/view.gd")
const Sounds = preload("res://arena/sounds.gd")

const CHAR_NAME := "bola"
const HOLD_AFTER_HALT := 120 # ticks the halt's reason stays on screen before the restart
const NOTE_TICKS := 150
const DEMO_SEED := 1220211399 # a seed whose intro does not stop (smoke/smoke.gd uses it too)
const INTRO_PICK_TICKS := 2 # a halt this early is the intro's random pick
# CommandList.input_update's bits: U 1, D 2, L 4, R 8, then the buttons a, b, c, x, y, z from bit 4
const BUTTON_KEYS := [KEY_Z, KEY_X, KEY_C, KEY_A, KEY_S, KEY_D] # a, b, c, x, y, z
enum Guard { NONE, STANDING, CROUCHING }
const GUARD_NAMES := ["stands still", "guards standing", "guards crouching"]

## Set by a test before the scene enters the tree: called with the tick's number from the fight's start, gives
## player 1's held bits instead of the keyboard.
var script_input: Callable
## The same for player 2, in place of the guard.
var script_input_2: Callable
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
var _notes := {}
var _stage_data := {}
var _halt_text := ""
var _halt_wait := 0
var _note_text := ""
var _note_wait := 0
var _overlay := false
var _keys_down := {} # the arena's own keys (F1, G) held on the last frame
var _last_state := [-1, -1]
var _display: Display
var _name := ""
var _view: View # the stage and all that is on it
var _sounds: Sounds
var _top: Node2D
var _font: Font


func _ready() -> void:
	RenderingServer.set_default_clear_color(Color.BLACK)
	_font = ThemeDB.fallback_font
	_data = _char_data()
	_notes = JSON.parse_string(FileAccess.get_file_as_string("res://arena/notes.json"))
	_stage_data = JSON.parse_string(FileAccess.get_file_as_string("res://arena/stage.json"))
	_view = View.new(CHAR_NAME)
	add_child(_view)
	_sounds = Sounds.new()
	add_child(_sounds)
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
	world.common_anims = _view.sparks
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
	_view.begin(world)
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
	if fighting and script_input_2.is_valid():
		world.players[1].input_held = script_input_2.call(fight_ticks)
	else:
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


func _show() -> void:
	_view.show_world()
	_display.show_world()
	_top.queue_redraw()


func _draw_top() -> void:
	_top.draw_rect(Rect2(0, 0, 160, 720), Color.BLACK) # the 4:3 stage's sides: sprites past them are not shown
	_top.draw_rect(Rect2(1120, 0, 160, 720), Color.BLACK)
	# the lines stand on the screen's last rows, the keys' the last, under the players' feet and clear of the display
	var lines := PackedStringArray()
	if _overlay:
		for e in world.players:
			lines.append("P%d state %d  anim %d  pos %.1f, %.1f  vel %.2f, %.2f  ctrl %s  life %d  %s%s" % [e.player_no + 1,
				e.state_no, e.anim_no, e.pos.x, e.pos.y, e.vel.x, e.vel.y, str(e.ctrl), e.life, e.state_type, e.move_type])
		lines.append("round state %d  tick %d  camera %.1f, %.1f" % [world.round_state(), world.ticks, world.camera.pos[0], world.camera.pos[1]])
		for e in world.players:
			_draw_boxes(e)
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
func _draw_boxes(e: Entity) -> void:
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
			var a := _view.on_screen(x + e.facing * v[0], y + v[1])
			var c := _view.on_screen(x + e.facing * v[2], y + v[3])
			var r := Rect2(a, Vector2.ZERO).expand(c)
			_top.draw_rect(r, Color(pair[2], 0.2))
			_top.draw_rect(r, pair[2], false, 1.0)
	var o := _view.on_screen(e.inter_pos.x, e.inter_pos.y)
	_top.draw_line(o - Vector2(6, 0), o + Vector2(6, 0), Color.YELLOW)
	_top.draw_line(o - Vector2(0, 6), o + Vector2(0, 6), Color.YELLOW)
