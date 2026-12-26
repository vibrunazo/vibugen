# Plays one of the scenes below in the level with its keys scripted by the world's tick, and writes a line for each tick, every
# float as its 32 bits: the state, the place, the speed and the ground (README.md says what each must show). Through the kit's scratch runner:
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch check/run.gd --project spikes/platformer --config <kit config> --strict \
#     -- <scene> <out> [rate=60] [rule=below|held] [ledge=stop|fall]
extends SceneTree

const R := 8
const L := 4
const U := 1
const X := 1 << 7 # the buttons begin at bit 4: a b c x y z

# each: where the hero begins, how many ticks, and the keys as [from, to, keys] by the tick from the start
const SCENES := {
	"walk_off": {"at": Vector2(290, -121), "ticks": 120, "keys": [[5, 60, R]]}, # off the upper ledge, 120 2/3 down
	"walk_down": {"at": Vector2(310, -121), "ticks": 120, "keys": [[5, 60, L]]}, # to the left, onto the lower ledge, 60 1/3 down
	"jump": {"at": Vector2(0, 0), "ticks": 90, "keys": [[5, 8, U]]}, # and back to the same floor
	"jump_ledge": {"at": Vector2(170, -61), "ticks": 90, "keys": [[5, 8, U]]}, # the same on a floor in thirds
	"jump_up": {"at": Vector2(60, 0), "ticks": 110, "keys": [[5, 8, U], [5, 60, R]]}, # onto the lower ledge
	"wall": {"at": Vector2(60, 0), "ticks": 70, "keys": [[5, 60, R]]}, # against the lower ledge's side
	"leap": {"at": Vector2(60, 0), "ticks": 30, "keys": [], "leap": 10}, # moved 100 along at once, by no speed of his, into the ledge's side
	"pit": {"at": Vector2(470, 0), "ticks": 140, "keys": [[5, 60, R]]},
	"slope": {"at": Vector2(-100, 0), "ticks": 160, "keys": [[5, 110, L]]}, # up the slope and onto the plateau
	"slope_down": {"at": Vector2(-320, -67), "ticks": 160, "keys": [[5, 110, R]]},
	"through": {"at": Vector2(425, 0), "ticks": 100, "keys": [[5, 8, U]]}, # up through the platform and onto it
	"mover_side": {"at": Vector2(-95, -51), "ticks": 500, "keys": []}, # carried there and back
	"mover_lift": {"at": Vector2(536, -1), "ticks": 500, "keys": []},
	"mover_jump": {"at": Vector2(536, -1), "ticks": 120, "keys": [[5, 8, U]]}, # off the lift and onto it again, 20 or so higher
	"mover_hit": {"at": Vector2(-131, -51), "other": Vector2(-70, -51), "ticks": 90, "keys": [[10, 12, X]]},
	"mover_super": {"at": Vector2(-95, -51), "ticks": 120, "keys": [], "super": 10},
	"ceiling": {"at": Vector2(716, -20), "ticks": 90, "keys": [[5, 8, U]]},
}

var _level
var _out: FileAccess
var _last := 0
var _super_at := -1
var _leap_at := -1


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var scene: Dictionary = SCENES[args[0]]
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = not scene.has("other")
	_level.still = not args[0].begins_with("mover")
	if scene.has("other"):
		_level.start_other = scene["other"]
	_super_at = scene.get("super", -1)
	_leap_at = scene.get("leap", -1)
	_level.start = scene["at"]
	for o in args.slice(2):
		match o.get_slice("=", 0):
			"rate":
				Engine.physics_ticks_per_second = int(o.get_slice("=", 1))
			"rule":
				_level.environment.rule = ["below", "held"].find(o.get_slice("=", 1))
			"mover": # moved by Godot's frames, not by the world's ticks
				_level.environment.movers_by_frame = true
			"ledge":
				_level.environment.ledge = ["stop", "fall"].find(o.get_slice("=", 1))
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
	if _level.world.ticks == _leap_at:
		_level.hero.set_pos_x(_level.hero.pos.x + 100, true) # as PosAdd and PosSet do, the old place with it
	if _level.world.ticks == _super_at:
		_level.hero.set_super_pause_time(30, 0, false, 1.0) # what his supers ask for: none of them runs yet
	if _level.world.ticks >= _last:
		_out.close()
		quit(0)


## A trace's line: the tick, the state, the place, the speed and the ground, every float as its 32 bits
static func line(level, tick: int, e = null) -> String:
	if e == null:
		e = level.hero
	var mover := ""
	if not level.environment.movers.is_empty(): # both movers' places, and who is held
		var side: Vector2 = level.environment.movers[0].position / 3.0
		var lift: Vector2 = level.environment.movers[1].position / 3.0
		mover = " player=%d side=%s lift=%s hitpause=%d super=%d time=%d" % [e.player_no, _bits(side.x), _bits(lift.y), int(e.hit_pause()),
			level.world.super_time, e.state_time]
	return "%d state=%d %s%s anim=%d x=%s y=%s vx=%s vy=%s ground=%s posy=%s facing=%d ctrl=%d%s" % [tick, e.state_no,
		e.state_type, e.move_type, e.anim_no, _bits(e.pos.x), _bits(e.pos.y), _bits(e.vel.x), _bits(e.vel.y), _bits(e.ground_y),
		_bits(e.pos.y - e.ground_y), int(e.facing), int(e.ctrl), mover]


static func _bits(v: float) -> String:
	return "%08x" % PackedFloat32Array([v]).to_byte_array().decode_u32(0)
