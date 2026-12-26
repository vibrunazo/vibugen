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
	"pit": {"at": Vector2(470, 0), "ticks": 140, "keys": [[5, 60, R]]},
	"slope": {"at": Vector2(-100, 0), "ticks": 160, "keys": [[5, 110, L]]}, # up the slope and onto the plateau
	"slope_down": {"at": Vector2(-320, -67), "ticks": 160, "keys": [[5, 110, R]]},
	"through": {"at": Vector2(425, 0), "ticks": 100, "keys": [[5, 8, U]]}, # up through the platform and onto it
	"ceiling": {"at": Vector2(716, -20), "ticks": 90, "keys": [[5, 8, U]]},
}

var _level
var _out: FileAccess
var _last := 0


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var scene: Dictionary = SCENES[args[0]]
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = true
	_level.start = scene["at"]
	for o in args.slice(2):
		match o.get_slice("=", 0):
			"rate":
				Engine.physics_ticks_per_second = int(o.get_slice("=", 1))
			"rule":
				_level.environment.rule = ["below", "held"].find(o.get_slice("=", 1))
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
	_out.store_line(line(_level, _level.world.ticks))
	if _level.world.ticks >= _last:
		_out.close()
		quit(0)


## A trace's line: the tick, the state, the place, the speed and the ground, every float as its 32 bits
static func line(level, tick: int) -> String:
	var e = level.hero
	return "%d state=%d %s%s anim=%d x=%s y=%s vx=%s vy=%s ground=%s posy=%s facing=%d ctrl=%d" % [tick, e.state_no,
		e.state_type, e.move_type, e.anim_no, _bits(e.pos.x), _bits(e.pos.y), _bits(e.vel.x), _bits(e.vel.y), _bits(e.ground_y),
		_bits(e.pos.y - e.ground_y), int(e.facing), int(e.ctrl)]


static func _bits(v: float) -> String:
	return "%08x" % PackedFloat32Array([v]).to_byte_array().decode_u32(0)
