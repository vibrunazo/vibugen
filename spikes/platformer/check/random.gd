# The level under random keys, for what no scene thought of: every tick is held against what must be true of anyone in the level,
# and each kind of break is counted, its first times printed with the keys' seed. Through the kit's scratch runner:
#   ... scratch check/random.gd ... -- <seed> <ticks> [rule=held] [ledge=fall] [alone]
extends SceneTree

const KEYS := [0, 0, 1, 2, 4, 4, 4, 8, 8, 8, 8, 5, 9, 6, 10]

var _level
var _rng := RandomNumberGenerator.new()
var _ticks := 0
var _limit := 0
var _held := 0
var _until := 0
var _before := {} # by entity: its last tick's place, state and life
var _seen := {} # by kind of break: how often
var _states := {}


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	_rng.seed = int(args[0])
	_limit = int(args[1])
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = "alone" in args
	_level.environment.rule = int("rule=held" in args)
	_level.environment.ledge = int("ledge=fall" in args)
	_level.script_input = _keys
	_level.after_tick = _check
	Engine.physics_ticks_per_second = 60
	root.add_child(_level)


func _process(_delta: float) -> bool: # as many ticks as fit, not one a frame
	if _level.world != null:
		for i in 200:
			if _ticks < _limit:
				_level._tick()
	return false


func _keys(_t: int) -> int:
	if _ticks >= _until:
		_until = _ticks + _rng.randi_range(1, 40)
		_held = KEYS[_rng.randi() % KEYS.size()]
		if _rng.randf() < 0.4:
			_held |= 1 << (4 + _rng.randi() % 6)
	return _held


func _check() -> void:
	_ticks += 1
	for e in _level.world.players:
		var who := "you" if e == _level.hero else "other"
		var above: float = e.ground_y - e.pos.y
		if e == _level.hero:
			_states[e.state_no] = _states.get(e.state_no, 0) + 1
		if e.state_type != "A" and above != 0 and e.state_type != "L": # one who lies bounces, state 5101
			_broke("not in the air and not on the ground", e, who)
		if e.state_no == 50 and e.vel.y > 0 and above < 0:
			_broke("falls below its ground", e, who)
		var was = _before.get(e)
		if was != null and absf(e.pos.x - was[0].x) > 60 and e.pos.y < _level.environment.bottom and not (e.state_no == 0 and e.pos.y == e.ground_y):
			_broke("jumps %d along" % int(absf(e.pos.x - was[0].x)), e, who)
		var q := PhysicsPointQueryParameters2D.new()
		q.collision_mask = 1
		for up in [2.0, 25.0]: # over the floor it falls to: a hit fall goes 25 under it before it lands
			q.position = Vector2(e.pos.x, minf(e.pos.y, e.ground_y) - up) * 3.0
			if not _level.environment.space.intersect_point(q, 1).is_empty():
				_broke("its axis is in a wall, %d up" % int(up), e, who)
		if not e.alive():
			_broke("dead", e, who)
		_before[e] = [Vector2(e.pos.x, e.pos.y), e.state_no]
	if _ticks >= _limit:
		print("RANDOM %d ticks, %d states of yours, halts %s, breaks %s" % [_ticks, _states.size(), _level.halts, _seen])
		quit(0)


func _broke(what: String, e, who: String) -> void:
	_seen[what] = _seen.get(what, 0) + 1
	if _seen[what] <= 2:
		print("tick %d %s: %s; state %d from %s, %.2f, %.3f, ground %.3f, speed %.2f, %.2f" % [_ticks, who, what, e.state_no, _before.get(e, []),
			e.pos.x, e.pos.y, e.ground_y, e.vel.x, e.vel.y])
