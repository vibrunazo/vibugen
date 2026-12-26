# Flies every flight of flights.json (flights.py writes it, with what each must do) in the level, or its flat twin, and writes a line for each tick
# (run.gd's). Through the kit's scratch runner:   ... check/flights.gd ... -- <below|held|twin|control> <out>
extends SceneTree

const Run = preload("res://check/run.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Twin = preload("res://check/twin.gd")
const GodotsWay = preload("res://check/control.gd")
const RECOVER := 1 << 7 | 1 << 8 # x + y
const AFTER := 12 # ticks past the landing

var _level
var _mode := ""
var _out: FileAccess
var _flights: Array
var _next := 0
var _left := 0
var _tick := 0
var _flight := {}


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	_mode = args[0]
	_out = FileAccess.open(args[1], FileAccess.WRITE)
	_flights = JSON.parse_string(FileAccess.get_file_as_string("res://check/flights.json"))
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = true
	_level.still = true
	_level.script_input = func(_t: int) -> int: return RECOVER if _flight.get("press", 0) > 0 and _tick == int(_flight["press"]) else 0
	if _mode == "control":
		_level.environment = GodotsWay.new()
		_level.add_child(_level.environment.body)
	_level.environment.rule = int(_mode == "held")
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false) # its ticks are played here; a node that becomes ready turns this on again by itself
	if _left == 0:
		if _next == _flights.size():
			_out.close()
			quit(0)
			return false
		_begin(_flights[_next])
		_next += 1
	_tick += 1
	_left -= 1
	_level._tick()
	if _mode == "twin" and _level.hero.vel.y > 0:
		_level.hero.ground_y = 0.0
	_out.store_line(Run.line(_level, _tick))
	return false


func _begin(f: Dictionary) -> void:
	_flight = f
	_tick = 0
	_left = int(f["moves"]) + AFTER
	_level._new_world()
	var e = _level.hero
	if _mode == "twin":
		_level.world.environment = Twin.new()
		e.set_pos_x(f["x"], true)
		e.set_pos_y(f["y"] - f["lands"], true)
		e.ground_y = e.pos.y if f["vy"] < 0 else 0.0 # the floor he leaves, until he falls
	else:
		_level.environment.put(e, Vector2(f["x"], f["y"]))
	if int(f["state"]) != 50:
		e.ghv.yaccel = 0.35
		e.ghv.fallflag = true
		e.ghv.fall_recover = true
		e.ghv.fall_recovertime = 0
	StateRunner.change_state(e, int(f["state"]), -1, 1 if int(f["state"]) == 50 else 0, e.char_data)
	StateRunner.state_change_2(e) # its type is A from here: one who still stands, off the ground, is put right on the first tick
	e.vel = Vector3(f["vx"], f["vy"], 0)
	_out.store_line("flight " + f["name"])
