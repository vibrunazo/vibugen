# The platformer spike's scene, written for vibugen: Bola on the keyboard in a level of plain Godot bodies (level.tscn, Bodies: move
# them, add to them), plain enemies in it (Enemies), and a second Bola who stands on the lower ledge to be hit. The characters run in the runtime's own world,
# with the level's answers (level_environment.gd) in place of the fight's.
#
# The world runs 60 ticks a second at any physics rate, counted in whole numbers: two in a frame at 30, one in every second frame at 120.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Stage = preload("res://vibugen_runtime/core/stage.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const Sounds = preload("res://arena/sounds.gd")
const LevelEnvironment = preload("res://level/level_environment.gd")
const LevelView = preload("res://level/level_view.gd")
const TouchControls = preload("res://level/touch/touch_controls.gd")
const StandIn = preload("res://level/bodies/stand_in.gd")
const Victim = preload("res://level/bodies/victim.gd")

const CHAR_NAME := "bola"
const TICKS := 60 # the world's, a second
const BUTTON_KEYS := [KEY_Z, KEY_X, KEY_C, KEY_A, KEY_S, KEY_D] # a, b, c, x, y, z
const HOLD_AFTER_HALT := 120
const NOT_READY := {3020: "Demi"} # Bola's move whose helper hits, by state: it goes as the runtime gets that
const LIES := 60 # ticks one who is dead lies there
const AGAIN := 180 # and until another comes in
const RATES := [60, 30, 120]
const FAR := "47c35000" # 100,000, as the stage's numbers are written: no edge of the stage in the level

## Set by a test before the scene enters the tree: given the world's tick, the hero's held keys.
var script_input: Callable
## Set by a test: called after every tick of the world.
var after_tick: Callable
## Set by a test: no second Bola
var alone := false
## Set by a test: nothing in the level that moves
var still := false
## Set by a test: none of the scene's own plain enemies
var empty := false
## The hero has all his power again whenever he has control. Turned off by a test that measures what an attack costs or gives
var full_power := true
## Where the two begin, in the characters' units, 3 of Godot's pixels each
var start := Vector2.ZERO
var start_other := Vector2(190, -61)
var world: World
var environment := LevelEnvironment.new()
var hero: Entity
var halts: PackedStringArray = []

var stand_ins: Array[StandIn] = [] # of the plain enemies in the world

var _data: CharData
var _to_come := [] # each: on which tick, and which of _kinds, or null for the second Bola
var _kinds: Array[Node] = [] # the scene's own enemies, as they are at the start of each world
var _stage_data := {}
var _view: LevelView
var _sounds: Sounds
var _top: Node2D
var _font: Font
var _overlay := true
var _part := 0 # of a tick, in parts of the physics rate
var _keys_down := {}
var _touch: TouchControls # on a phone
var _halt_text := "" # why the level stopped, by name, and what a player is told
var _halt_line := ""
var _halt_wait := 0


func _ready() -> void:
	RenderingServer.set_default_clear_color(Color.BLACK)
	_font = ThemeDB.fallback_font
	_data = _char_data()
	_stage_data = JSON.parse_string(FileAccess.get_file_as_string("res://arena/stage.json"))
	_stage_data["leftbound"] = "c7c35000"
	_stage_data["rightbound"] = FAR
	for side: Array in [["boundleft", -100000], ["boundright", 100000], ["boundhigh", -100000], ["boundlow", 100000]]:
		_stage_data[side[0]] = side[1]
	for body in $Bodies.get_children():
		if body.has_meta("way"):
			if still:
				body.free()
			else:
				environment.movers.append(body)
	for body in $Enemies.get_children():
		$Enemies.remove_child(body)
		if empty:
			body.free()
		else:
			_kinds.append(body)
	_view = LevelView.new(CHAR_NAME, [$Bodies, $Enemies])
	add_child(_view)
	_sounds = Sounds.new()
	add_child(_sounds)
	_top = Node2D.new()
	add_child(_top)
	_top.draw.connect(_draw_top)
	environment.space = get_world_2d().direct_space_state
	if TouchControls.wanted():
		_overlay = false
		_touch = TouchControls.new()
		_touch.restart.connect(_new_world)
		add_child(_touch)
		get_window().content_scale_aspect = Window.CONTENT_SCALE_ASPECT_EXPAND
		get_window().size_changed.connect(_fill_screen)
		_fill_screen()
	_new_world.call_deferred() # the bodies are asked about once Godot has placed them


# On a phone the level fills the whole screen, whatever its shape, with the picture's own 1280 by 720 in the middle.
func _fill_screen() -> void:
	var screen := get_viewport_rect().size
	_view.position = ((screen - Vector2(1280, 720)) / 2.0).round()
	_top.position = _view.position
	_view.fill(Rect2(-_view.position, screen))


func _exit_tree() -> void:
	for body in _kinds:
		body.free()
	_kinds.clear()
	if world != null:
		world.free()
		world = null


func _char_data() -> CharData:
	var consts = load("res://chars/%s/constants.gd" % CHAR_NAME)
	var data := CharData.new(CHAR_NAME, load("res://chars/%s/states/index.gd" % CHAR_NAME).STATES, consts.VALUES, consts.LOCALCOORD)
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


func _new_world() -> void:
	if world != null:
		environment.begin()
		world.free()
	_sounds.stop_all()
	stand_ins.clear()
	_to_come.clear()
	for body in $Enemies.get_children():
		$Enemies.remove_child(body)
		body.queue_free()
	world = World.new()
	world.environment = environment
	world.power_share = false # an enemy is not fed by what hits another
	world.stage = Stage.from_data(_stage_data)
	world.common_anims = _view.sparks
	hero = _bola()
	hero.team_side = 1
	world.add_player(hero)
	world.randseed = 1
	world.asked_palettes = [1, 2]
	world.start_match()
	# no intro and no countdown: standing, with control, in the round's fight
	world.intro = 0
	_stand(hero, start, 1.0)
	if not alone:
		_come(null)
	for kind in _kinds:
		_come(kind)
	_view.begin(world)
	_halt_wait = 0
	_look_at_hero(true)
	_view.show_world()


func _bola() -> Entity:
	var e := Entity.new()
	e.char_data = _data
	e.state_owner = _data
	e.constants = _data.constants
	e.local_scale = Support.f32(320.0 / _data.localcoord.x)
	e.minus = 3
	e.commands = CommandList.new(InputBuffer.new())
	e.commands.add_rows(_data.commands)
	return e


func _stand(e: Entity, at: Vector2, facing: float) -> void:
	StateRunner.change_state(e, 0, 0, 1, e.char_data)
	e.vel = Vector3.ZERO
	environment.put(e, at)
	e.set_facing(facing)


# An enemy comes in: another of one of the scene's own plain ones, or with null the second Bola
func _come(kind: Node) -> void:
	if kind == null:
		var e := _bola()
		world.join(e, 2)
		_stand(e, start_other, -1.0)
		return
	var body := kind.duplicate()
	$Enemies.add_child(body)
	for node in body.get_children():
		if node is Victim:
			var s := StandIn.new(node, _data.localcoord)
			world.join(s.entity, 2)
			s.kind = kind
			s.entity.vel = Vector3.ZERO
			stand_ins.append(s)
			environment.stand_ins[s.entity.id] = s
			s.before(environment)


# Dead, and nothing of his is left to see: he has lain a while, his effects and projectiles have ended, and he holds nobody. Bola's hold lets go only by
# what its thrower does, so whoever is in the states of one who leaves may stay in them for ever
func _is_over(e: Entity) -> bool:
	return not e.alive() and e.state_no == 5150 and e.state_time > LIES and e.explods.is_empty() and world.projectiles_of(e.player_no) == 0 \
			and not world.players.any(func(o: Entity) -> bool: return o != e and (o.bind_to_id == e.id or o.state_owner == e.char_data))


# An enemy goes, and another of its kind comes in later
func _go(e: Entity) -> void:
	var s: StandIn = environment.stand_ins.get(e.id)
	if s != null:
		stand_ins.erase(s)
		if s.is_there():
			s.victim.defeated()
	_to_come.append([world.ticks + AGAIN, null if s == null else s.kind])
	environment.forget(e)
	world.leave(e)


func _physics_process(_delta: float) -> void:
	if world == null:
		return
	_own_keys()
	if environment.movers_by_frame:
		for i in TICKS / Engine.physics_ticks_per_second:
			environment.step_movers(world)
	_part += TICKS
	while _part >= Engine.physics_ticks_per_second:
		_part -= Engine.physics_ticks_per_second
		_tick()
	_view.show_world()
	_top.queue_redraw()


func _tick() -> void:
	if _halt_wait > 0:
		_halt_wait -= 1
		if _halt_wait == 0:
			_new_world()
		return
	hero.input_held = script_input.call(world.ticks) if script_input.is_valid() else _keyboard()
	for s: StandIn in stand_ins.duplicate():
		if s.is_there():
			s.before(environment)
		else: # the game itself has taken the body away
			_go(s.entity)
	for one: Array in _to_come.duplicate():
		if world.ticks >= one[0]:
			_to_come.erase(one)
			_come(one[1])
	if full_power and hero.ctrl: # never in the middle of a move, or one super would pay for the next
		hero.power_set(int(hero.constants["data.power"]))
	world.frame()
	if world.halt_reason != "":
		halts.append(world.halt_reason)
		_halt_text = "STOPPED BY NAME at tick %d: %s" % [world.halt_tick, world.halt_reason]
		var move := "This move"
		for e: Entity in [hero] + world.helpers[hero.player_no]: # whose move may be over as its helper hits
			move = NOT_READY.get(e.state_no, move)
		_halt_line = "%s is not ready yet. Starting again." % move
		print("level: " + _halt_text)
		_halt_wait = HOLD_AFTER_HALT
		return
	_sounds.play(world)
	world.sound_events.clear()
	for s in stand_ins:
		s.after(environment)
	for e: Entity in world.players.duplicate():
		var out := e.pos.y * e.local_scale >= environment.bottom
		if e != hero and (out or _is_over(e)):
			_go(e)
		elif out: # standing again where he began
			StateRunner.change_state(e, 0, 0, 1, e.char_data)
			environment.put(e, start)
	_look_at_hero(false)
	if after_tick.is_valid():
		after_tick.call()


# The camera: along with the hero; up and down with the ground it stands on, or with it when it leaves the middle of the screen
func _look_at_hero(at_once: bool) -> void:
	var cam = world.camera
	var x: float = hero.pos.x * hero.local_scale
	var y: float = clampf(cam.pos[1], hero.pos.y * hero.local_scale - 20.0, hero.pos.y * hero.local_scale + 100.0)
	if hero.state_type != "A":
		y = hero.ground_y * hero.local_scale
	var part := 1.0 if at_once else 0.12
	cam.update(cam.scale, roundf(lerpf(cam.pos[0], x, 1.0 if at_once else 0.25) * 4.0) / 4.0, lerpf(cam.pos[1], y, part))


func _keyboard() -> int:
	var bits := _touch.keys() if _touch != null else 0
	for pair: Array in [[KEY_UP, CommandList.HELD_U], [KEY_DOWN, CommandList.HELD_D], [KEY_LEFT, CommandList.HELD_L], [KEY_RIGHT, CommandList.HELD_R]]:
		if Input.is_physical_key_pressed(pair[0]):
			bits |= pair[1]
	for i in BUTTON_KEYS.size():
		if Input.is_physical_key_pressed(BUTTON_KEYS[i]):
			bits |= 1 << (CommandList.HELD_BUTTONS_SHIFT + i)
	return bits


func _own_keys() -> void:
	environment.keep_facing = Input.is_physical_key_pressed(KEY_SHIFT) or (_touch != null and _touch.keep_facing)
	if _pressed(KEY_F1):
		_overlay = not _overlay
	if _pressed(KEY_3):
		Engine.physics_ticks_per_second = RATES[(RATES.find(Engine.physics_ticks_per_second) + 1) % RATES.size()]
		_part = 0
	if _pressed(KEY_F5):
		_new_world()


func _pressed(key: Key) -> bool:
	var down := Input.is_physical_key_pressed(key)
	var before: bool = _keys_down.get(key, false)
	_keys_down[key] = down
	return down and not before


func _draw_top() -> void:
	if world == null:
		return
	if _touch != null:
		_draw_halt(60)
		return
	_top.draw_rect(Rect2(0, 0, 160, 720), Color.BLACK)
	_top.draw_rect(Rect2(1120, 0, 160, 720), Color.BLACK)
	var lines := PackedStringArray()
	if _overlay:
		for e in world.players:
			var y := e.pos.y - e.ground_y
			lines.append("%s  state %d %s%s  anim %d  Pos Y %.3f  ground %.3f  x %.1f  vel %.2f, %.2f  ctrl %s  life %d" % ["you  " if e == hero else "other",
				e.state_no, e.state_type, e.move_type, e.anim_no, y, e.ground_y, e.pos.x, e.vel.x, e.vel.y, "yes" if e.ctrl else "no", e.life])
		for e in world.players:
			var g := _view.on_screen(e.pos.x * e.local_scale, e.ground_y * e.local_scale)
			_top.draw_line(g - Vector2(30, 0), g + Vector2(30, 0), Color.YELLOW, 2.0) # what it measures its height from
	lines.append("3  physics: %d a second" % Engine.physics_ticks_per_second)
	lines.append("arrows move   Z X C kicks   A S D punches   Shift held: do not turn   F1 numbers   F5 start again")
	var y := 712.0 - 18.0 * (lines.size() - 1)
	_top.draw_rect(Rect2(160, y - 16, 960, 720), Color(0, 0, 0, 0.6))
	for l in lines:
		_top.draw_string(_font, Vector2(168, y), l, HORIZONTAL_ALIGNMENT_LEFT, -1, 14, Color.WHITE)
		y += 18
	_draw_halt(320)


# While the level stands still after a stop by name: what a player is told, and below it, small, why
func _draw_halt(y: float) -> void:
	if _halt_wait == 0:
		return
	_top.draw_rect(Rect2(160, y, 960, 110), Color(0, 0, 0, 0.75))
	_top.draw_string(_font, Vector2(176, y + 38), _halt_line, HORIZONTAL_ALIGNMENT_LEFT, 928, 28)
	_top.draw_multiline_string(_font, Vector2(176, y + 68), _halt_text, HORIZONTAL_ALIGNMENT_LEFT, 928, 16, 2, Color(1, 0.35, 0.3))
