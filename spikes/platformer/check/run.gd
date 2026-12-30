# Plays one of the scenes below in the level with its keys scripted by the world's tick, and writes a line for each tick, every
# float as its 32 bits: the state, the place, the speed and the ground (README.md says what each must show). Through the kit's scratch runner:
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch check/run.gd --project spikes/platformer --config <kit config> --strict \
#     -- <scene> <out> [rate=60]
extends SceneTree

const R := 8
const L := 4
const U := 1
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const D := 2
const B := 1 << 5
const Y := 1 << 8
const X := 1 << 7 # the buttons begin at bit 4: a b c x y z

# each: where the hero begins, how many ticks, and the keys as [from, to, keys] by the tick from the start
const SCENES := {
	"walk_off": {"at": Vector2(290, -121), "ticks": 120, "keys": [[5, 60, R]]}, # off the upper ledge, 120 2/3 down
	"walk_down": {"at": Vector2(310, -121), "ticks": 120, "keys": [[5, 60, L]]}, # to the left, onto the lower ledge, 60 1/3 down
	"jump": {"at": Vector2(0, 0), "ticks": 90, "keys": [[5, 8, U]]}, # and back to the same floor
	"jump_ledge": {"at": Vector2(170, -61), "ticks": 90, "keys": [[5, 8, U]]}, # the same on a floor in thirds
	"jump_up": {"at": Vector2(60, 0), "ticks": 110, "keys": [[5, 8, U], [5, 60, R]]}, # onto the lower ledge
	"wall": {"at": Vector2(60, 0), "ticks": 70, "keys": [[5, 60, R]]}, # against the lower ledge's side
	"leap": {"at": Vector2(60, 0), "ticks": 30, "keys": [], "do": {10: "leap"}}, # moved 100 along at once, by no speed of his, into the ledge's side
	"leap_thin": {"at": Vector2(0, 0), "ticks": 30, "keys": [], "do": {10: "leap"}, "bodies": [Rect2(40, -100, 4, 100)]}, # into a wall 4 thick
	"leap_gap": {"at": Vector2(-25, -31), "ticks": 30, "keys": [], "do": {10: "leap"}, "bodies": [Rect2(-60, -30, 60, 30), Rect2(40, -30, 60, 30)]}, # onto a block as high
	"corner": {"at": Vector2(60, 0), "ticks": 70, "keys": [], "do": {5: "corner"}}, # falling past the ledge's corner, his axis 4.5 beside it
	"attack_fall": {"at": Vector2(310, -121), "ticks": 90, "keys": [[5, 9, D], [6, 8, D | B]]}, # the slide kick over the upper ledge's edge
	"attack_land": {"at": Vector2(-25, -31), "ticks": 60, "keys": [[5, 9, D], [6, 8, D | B]], "bodies": [Rect2(-60, -30, 60, 30)]}, # over an edge 30 high
	"attack_after": {"at": Vector2(-25, -31), "ticks": 80, "keys": [[5, 9, D], [6, 8, D | B]], "bodies": [Rect2(-60, -30, 60, 30)], "do": {65: "float"}},
	"attack_ends": {"at": Vector2(332, -121), "ticks": 90, "keys": [], "do": {5: "strike"}}, # an attack whose animation ends in the air
	"attack_next": {"at": Vector2(310, -121), "ticks": 90, "keys": [[5, 9, D], [6, 8, D | B]], "do": {22: "next"}}, # another begins in the air
	"attack_hit": {"at": Vector2(310, -121), "ticks": 120, "keys": [[5, 9, D], [6, 8, D | B]], "do": {22: "hurt"}}, # he is hit in it
	"attack_held": {"at": Vector2(310, -121), "other": Vector2(250, -121), "ticks": 150, "keys": [[5, 9, D], [6, 8, D | B]], "do": {22: "seize"}}, # he is seized in it, in the air
	"bound_hit": {"at": Vector2(0, 0), "other": Vector2(60, 0), "ticks": 90, "keys": [], "do": {5: "bind"}}, # hit, and held up by a bind
	"bound_edge": {"at": Vector2(175, -61), "other": Vector2(130, -61), "ticks": 120, "keys": [], "do": {5: "bind_over"}}, # hit, and bound over nothing, no higher than the ledge
	"air_left": {"at": Vector2(0, 0), "other": Vector2(60, 0), "ticks": 40, "keys": [[5, 8, U], [12, 40, L], [20, 22, X | L]]}, # strikes away from the other one
	"air_none": {"at": Vector2(0, 0), "other": Vector2(-60, 0), "ticks": 40, "keys": [[5, 8, U], [20, 22, X]]}, # with the other one behind him
	"hit_fall": {"at": Vector2(168, -61), "other": Vector2(105, -61), "ticks": 90, "keys": [[10, 12, Y]], "do": {1: "left"}}, # hit off the lower ledge
	"lying_fall": {"at": Vector2(326, -121), "ticks": 120, "keys": [], "do": {5: "lie"}}, # knocked down, sliding off the upper one
	"land_fall": {"at": Vector2(300, -121), "ticks": 90, "keys": [], "do": {5: "land"}}, # landing at the upper ledge's edge, and sliding over it
	"passed_edge": {"at": Vector2(60, 0), "ticks": 90, "keys": [], "do": {5: "drop"}}, # knocked down through the lower ledge's top and out over its edge
	"passed_again": {"at": Vector2(425, 0), "ticks": 220, "keys": [], "do": {5: "sink_here", 16: "thrown_up"}}, # hit again while below the floor, up past the platform
	"just_under": {"at": Vector2(425, 0), "ticks": 60, "keys": [], "do": {5: "just_under"}}, # rises to 0.4 under the platform's top, and falls
	"two_tops": {"at": Vector2(425, 0), "ticks": 40, "keys": [], "do": {5: "fast"}, "bodies": [Rect2(400, -58, 50, 4)]}, # past a top he was under and one he was over, in one tick
	"next_block": {"at": Vector2(-20, 0), "ticks": 60, "keys": [], "do": {5: "sink"}, "bodies": [Rect2(0, -20, 50, 20), Rect2(50, -20, 40, 20)]},
	"mover_under": {"at": Vector2(536, -1), "ticks": 60, "keys": [], "do": {10: "over"}}, # the lift comes up under one just over it
	"dead": {"at": Vector2(0, 0), "other": Vector2(60, 0), "ticks": 60, "keys": [], "do": {10: "kill"}},
	"comes_again": {"at": Vector2(0, 0), "other": Vector2(60, 0), "ticks": 400, "keys": [], "do": {10: "kill"}}, # he goes, and the level lets another in
	"far": {"at": Vector2(370, 0), "other": Vector2(700, -21), "ticks": 40, "keys": [[5, 40, R]]}, # P2 only once he is within 320
	"above_later": {"at": Vector2(536, -1), "other": Vector2(485, -1), "ticks": 200, "keys": [], "mover": true}, # the lift takes him 50 over the other
	"above": {"at": Vector2(60, 0), "other": Vector2(170, -61), "ticks": 10, "keys": []}, # 60 up: no P2
	"pit": {"at": Vector2(470, 0), "ticks": 140, "keys": [[5, 60, R]]},
	"slope": {"at": Vector2(-100, 0), "ticks": 160, "keys": [[5, 110, L]]}, # up the slope and onto the plateau
	"slope_down": {"at": Vector2(-320, -67), "ticks": 160, "keys": [[5, 110, R]]},
	"through": {"at": Vector2(425, 0), "ticks": 100, "keys": [[5, 8, U]]}, # up through the platform and onto it
	"mover_side": {"at": Vector2(-95, -51), "ticks": 500, "keys": []}, # carried there and back
	"mover_lift": {"at": Vector2(536, -1), "ticks": 500, "keys": []},
	"mover_jump": {"at": Vector2(536, -1), "ticks": 120, "keys": [[5, 8, U]]}, # off the lift and onto it again, 20 or so higher
	"mover_hit": {"at": Vector2(-131, -51), "other": Vector2(-70, -51), "ticks": 90, "keys": [[10, 12, X]]},
	"mover_super": {"at": Vector2(-95, -51), "ticks": 120, "keys": [], "do": {10: "super"}},
	"ceiling": {"at": Vector2(716, -20), "ticks": 90, "keys": [[5, 8, U]]},
}

var _level
var _out: FileAccess
var _last := 0
var _do := {} # by tick, what is done to him after it


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var scene: Dictionary = SCENES[args[0]]
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.alone = not scene.has("other")
	_level.still = not (args[0].begins_with("mover") or scene.has("mover"))
	if scene.has("other"):
		_level.start_other = scene["other"]
	_do = scene.get("do", {})
	_level.ready.connect(_blocks.bind(scene.get("bodies", [])))
	_level.start = scene["at"]
	for o in args.slice(2):
		match o.get_slice("=", 0):
			"rate":
				Engine.physics_ticks_per_second = int(o.get_slice("=", 1))
			"mover": # moved by Godot's frames, not by the world's ticks
				_level.environment.movers_by_frame = true
	Engine.max_physics_steps_per_frame = 8
	_last = scene["ticks"]
	_out = FileAccess.open(args[1], FileAccess.WRITE)
	_level.script_input = func(t: int) -> int:
		var held := 0
		for k: Array in scene["keys"]:
			if t >= k[0] and t < k[1]:
				held |= k[2]
		return held
	_level.after_tick = _write
	root.add_child(_level)


func _write() -> void:
	for e in _level.world.players:
		_out.store_line(line(_level, _level.world.ticks, e))
	var hero = _level.hero
	match _do.get(_level.world.ticks, ""):
		"leap":
			hero.set_pos_x(hero.pos.x + 100, true) # as PosAdd and PosSet do, the old place with it
		"super":
			hero.set_super_pause_time(30, 0, false, 1.0) # what his supers ask for: none of them runs yet
		"left":
			hero.set_facing(-1.0)
		"kill":
			_level.world.players[1].life = 0
		"corner":
			_level.environment.put(hero, Vector2(88, -62))
			_enter(hero, 50, Vector3(2.5, 0.5, 0))
		"land":
			_level.environment.put(hero, Vector2(318, -125))
			hero.set_pos_y(-125, true)
			_enter(hero, 50, Vector3(4, 2, 0))
		"drop":
			_level.environment.put(hero, Vector2(114, -70))
			hero.ghv.yaccel = 0.35
			_enter(hero, 5050, Vector3(-3, 2, 0))
		"sink_here":
			_level.environment.put(hero, Vector2(425, -30))
			hero.ghv.yaccel = 0.35
			_enter(hero, 5050, Vector3(0, 2, 0))
		"thrown_up":
			_enter(hero, 5050, Vector3(0, -10, 0))
		"just_under":
			_level.environment.put(hero, Vector2(425, -66)) # which stands him on the platform
			hero.set_pos_y(-66, true)
			hero.ground_y = 0.0
			_enter(hero, 50, Vector3(0, -0.25, 0))
		"fast":
			_level.environment.put(hero, Vector2(425, -66.2)) # which stands him on the platform
			hero.set_pos_y(-66.2, true)
			hero.ground_y = 0.0
			_enter(hero, 50, Vector3(0, 10, 0))
		"sink":
			_level.environment.put(hero, Vector2(10, -60))
			hero.ghv.yaccel = 0.35
			_enter(hero, 5050, Vector3(3, 2, 0))
		"over":
			var at := Vector2(536, hero.ground_y - 0.2)
			_level.environment.put(hero, at)
			hero.set_pos_y(at.y, true)
			_enter(hero, 50, Vector3.ZERO)
		"strike":
			_enter(hero, 430, Vector3(2, 0, 0))
		"next": # as a cancel does: the state alone changes
			StateRunner.change_state(hero, 430, -1, 0, hero.char_data)
			StateRunner.state_change_2(hero)
		"seize": # as Bola's throw does: the other one's state 820, of the ground, which asks who hit him last
			hero.ghv.hitid = _level.world.players[1].id
			StateRunner.change_state(hero, 820, -1, 0, _level.world.players[1].char_data)
			StateRunner.state_change_2(hero)
			hero.vel = Vector3.ZERO
		"bind", "bind_over": # as a hit and a TargetBind of the other one's do, with his own states
			hero.ghv.hittime = 20
			_enter(hero, 5001, Vector3.ZERO)
			hero.ghv.targeted_by = [[_level.world.players[1].id, 0]]
			_level.world.players[1].targets.append(hero.id)
			_level.environment.by_key.append(1) # he does not turn to the one he holds
			hero.set_bind_to(_level.world.players[1])
			hero.set_bind_time(60)
			hero.bind_pos = Vector3(40, -20, NAN) if _do[_level.world.ticks] == "bind" else Vector3(-65, 0, NAN) # clear of him: they would push each other
		"hurt":
			hero.ghv.yaccel = 0.35
			_enter(hero, 5050, Vector3(-2, -3, 0))
		"float": # a crouching attack that lifts him itself, as PosAdd does; one that stands Bola's own states would take into 50
			_enter(hero, 430, Vector3.ZERO)
			hero.set_pos_y(-20, true)
		"lie":
			hero.ghv.yaccel = 0.35
			_enter(hero, 5110, Vector3(4, 0, 0))
	if _level.world.ticks >= _last:
		_out.close()
		quit(0)


static func _enter(e, state: int, vel: Vector3) -> void:
	StateRunner.change_state(e, state, -1, int(state == 50), e.char_data) # one knocked down has no control
	StateRunner.state_change_2(e)
	e.vel = vel


# More solid bodies in the level, before its first tick. In one call: Godot connects a function to a signal once, whatever is bound to it
func _blocks(all: Array) -> void:
	for r: Rect2 in all:
		_block(r)


func _block(r: Rect2) -> void:
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = r.size * 3.0
	var body := StaticBody2D.new()
	body.position = r.get_center() * 3.0
	body.add_child(shape)
	_level.add_child(body)


## A trace's line: the tick, the state, the place, the speed and the ground, every float as its 32 bits
static func line(level, tick: int, e = null) -> String:
	if e == null:
		e = level.hero
	var mover := ""
	if not level.alone:
		var p2 = level.hero.p2()
		mover = " p2=%d" % [p2.player_no if p2 != null else -1]
	if not level.environment.movers.is_empty(): # both movers' places, and who is held
		var side: Vector2 = level.environment.movers[0].position / 3.0
		var lift: Vector2 = level.environment.movers[1].position / 3.0
		mover += " side=%s lift=%s hitpause=%d super=%d time=%d" % [_bits(side.x), _bits(lift.y), int(e.hit_pause()),
			level.world.super_time, e.state_time]
	return "%d state=%d %s%s anim=%d x=%s y=%s vx=%s vy=%s ground=%s posy=%s facing=%d ctrl=%d player=%d%s" % [tick, e.state_no,
		e.state_type, e.move_type, e.anim_no, _bits(e.pos.x), _bits(e.pos.y), _bits(e.vel.x), _bits(e.vel.y), _bits(e.ground_y),
		_bits(e.pos.y - e.ground_y), int(e.facing), int(e.ctrl), e.player_no, mover]


static func _bits(v: float) -> String:
	return "%08x" % PackedFloat32Array([v]).to_byte_array().decode_u32(0)
