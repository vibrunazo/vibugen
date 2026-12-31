# The level under random keys, for what no scene thought of: every tick is held against what must be true of anyone in the level,
# and each kind of break is counted, its first times printed with the keys' seed. Through the kit's scratch runner:
#   ... scratch check/random.gd ... -- <seed> <ticks> [alone] [edges] [bodies] [dying] [poor]
# He has full power, as the level gives it; poor: only what his attacks bring him.
# edges: every second or so he is put just before a ledge's edge and an attack is pressed, half the time out of a crouch
# bodies: with the level's plain enemies, each healed before it would die, and he is put beside one of them every few seconds
# dying: they have little life and he is put beside one more often, an attack pressed half the time, so they die, leave the world and others of their kind come in
extends SceneTree

const TWO := [0x30, 0x180, 0x120, 0x90] # a+b, x+y, b+y and a+x at once, which the supers, the recovery and the teleport ask for
const PLACED := [815, 816, 819, 1200, 1700] # Bola's states that put him somewhere at once: the middle of the screen, where the one he threw is, behind that middle, up to 200 along with 1200, and from side to side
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
var _edges := false
var _bodies := false
var _dying := false
var _world = null # the one the next three are of
var _here := {} # by id: who is in it
var _last_id := -1
var _all := 0 # who is in it and who is still to come: always as many
var _gone := 0
var _came := 0
var _held_by := {} # by the body's name: how often it was taken
var _next: Array[int] = [] # keys to hold first, a tick each
var _over := {} # by state: how often an attack went over a ledge and on
var _carried := false
var _stops := 0


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	_rng.seed = int(args[0])
	_limit = int(args[1])
	_level = load("res://level/level.tscn").instantiate()
	_bodies = "bodies" in args
	_dying = "dying" in args
	_level.empty = not _bodies
	_level.full_power = not "poor" in args
	_level.alone = "alone" in args
	_edges = "edges" in args
	_level.script_input = _keys
	_level.after_tick = _check
	Engine.physics_ticks_per_second = 60
	root.add_child(_level)


func _process(_delta: float) -> bool: # as many ticks as fit, not one a frame
	if _level.world != null:
		for i in 200:
			if _ticks < _limit:
				var on: Array = _level.stand_ins.filter(func(s) -> bool: return s.is_there() and s.victim.body.is_physics_processing())
				_level._tick()
				for s in _level.stand_ins: # Godot moves them once a frame, and this is many ticks; one switched on in a frame begins with the next
					if s in on and s.victim.body.is_physics_processing():
						s.victim.body._physics_process(1 / 60.0)
	return false


func _keys(_t: int) -> int:
	if _level.halts.size() != _stops: # the level has begun again: whoever plays has let go by then
		_stops = _level.halts.size()
		_held = 0
		_until = _ticks + 20
		_next.clear()
	if not _next.is_empty():
		return _next.pop_front()
	if _ticks >= _until:
		_until = _ticks + _rng.randi_range(1, 40)
		_held = KEYS[_rng.randi() % KEYS.size()]
		if _rng.randf() < 0.4:
			_held |= 1 << (4 + _rng.randi() % 6) if _rng.randf() < 0.7 else TWO[_rng.randi() % TWO.size()]
	return _held


func _check() -> void:
	_ticks += 1
	var hero = _level.hero
	var place = _level.environment._places.get(hero.id)
	if place != null and place.carried and not _carried:
		_over[hero.state_no] = _over.get(hero.state_no, 0) + 1
	_carried = place != null and place.carried
	if _edges and _ticks % 70 == 0 and hero.state_no in [0, 20]:
		var edge: Vector2 = [Vector2(1000 / 3.0, 1), Vector2(700 / 3.0, -1), Vector2(500, 1)][_rng.randi() % 3] # the upper ledge's two, the pit's
		_level.environment.put(hero, Vector2(edge.x - edge.y * _rng.randf_range(0.5, 25), 0 if edge.x == 500 else -121))
		hero.set_facing(edge.y)
		_before.erase(hero)
		var button := 1 << (4 + _rng.randi() % 6)
		_next.assign([2, 2, 2, 2 | button, 2 | button] if _rng.randf() < 0.5 else [button, button])
	_who_is_here()
	if _bodies and _ticks % (90 if _dying else 300) == 0 and hero.state_no in [0, 20] and not _level.stand_ins.is_empty():
		var s = _level.stand_ins[_rng.randi() % _level.stand_ins.size()]
		var beside := Vector2(s.entity.pos.x - _rng.randf_range(-60, 60), s.entity.pos.y - 1)
		if not _in_wall(beside, 2) and not _in_wall(beside, 25) and not is_nan(_level.environment._floor(beside.x, beside.y - 8, beside.y + 8)):
			_level.environment.put(hero, beside)
			_before.erase(hero)
			if _dying and _rng.randf() < 0.5:
				hero.set_facing(signf(s.entity.pos.x - beside.x))
				var button := 1 << (4 + _rng.randi() % 6)
				_next.assign([button, button])
	for s in _level.stand_ins:
		var named: String = s.victim.body.name
		if s.taken and not _before.get(named, false):
			_held_by[named] = _held_by.get(named, 0) + 1
		_before[named] = s.taken
		if _dying and s.victim.body.health > 40:
			s.victim.body.health = 40
			s.entity.life = 40
		if not _dying and s.victim.body.health < 100:
			s.victim.body.health = 200
			s.entity.life = 200
		var by_itself: bool = s.victim.body.is_physics_processing()
		if s.taken and by_itself or not s.taken and not by_itself and not _level.environment.holds: # in a pause it stands still
			_broke("its body is moved by %s" % ["both" if by_itself else "neither"], s.entity, named)
		if s.victim.body.position.distance_to((_level.environment._place_of(s.entity)) * 3.0 - s._axis) > 3.0 * s.half_width + 9:
			_broke("its body is %s from it" % (s.victim.body.position / 3.0), s.entity, named)
	for e in _level.world.players:
		if _level.environment.stand_ins.has(e.id) and not _level.environment.stand_ins[e.id].taken:
			_before.erase(e)
			continue # it goes by its body
		var who: String = "you" if e == _level.hero else "other" if e == _level.world.players[1] else "body"
		var above: float = e.ground_y - e.pos.y
		if e == _level.hero:
			_states[e.state_no] = _states.get(e.state_no, 0) + 1
		if e.state_type != "A" and above != 0 and e.state_type != "L" and e.state_owner == e.char_data: # one who lies bounces, state 5101; one held stands where he is held
			_broke("not in the air and not on the ground", e, who)
		if e.state_no == 50 and e.vel.y > 0 and above < 0:
			_broke("falls below its ground", e, who)
		var was = _before.get(e)
		if was != null and absf(e.pos.x - was[0].x) > 60 and e.pos.y < _level.environment.bottom and not (e.state_no == 0 and e.pos.y == e.ground_y) and not e.state_no in PLACED and not was[1] in PLACED:
			_broke("jumps %d along" % int(absf(e.pos.x - was[0].x)), e, who)
		for up in [2.0, 25.0]: # over the floor it falls to: a hit fall goes 25 under it before it lands
			if _in_wall(Vector2(e.pos.x, minf(e.pos.y, e.ground_y)), up):
				_broke("its axis is in a wall, %d up" % int(up), e, who)
		if not _dying and e != _level.hero and e.state_owner == e.char_data and e.life < 1400 and e.life_max > 600: # the second Bola, before a quake's 1,312 with three electrons
			e.life_max = 3000
			e.life = 3000
		if not e.alive() and (e == _level.hero or not _dying and not _level.environment.stand_ins.has(e.id)): # a quake takes more than a body has
			_broke("dead", e, who)
		_before[e] = [Vector2(e.pos.x, e.pos.y), e.state_no]
	if _ticks >= _limit:
		print("RANDOM %d ticks, %d states of yours, halts %s, attacks over a ledge %s, bodies taken %s, %d gone, %d come, breaks %s" % [_ticks, _states.size(), _level.halts, _over, _held_by, _gone, _came, _seen])
		quit(0)


# Who left and who came since the last tick, and that nothing is kept of one who is not here
func _who_is_here() -> void:
	var world = _level.world
	var now := {}
	for e in world.players:
		if now.has(e.id):
			_broke("two of one id", e, "id")
		now[e.id] = e
	if world != _world: # the level began again after a stop
		_world = world
		_here = now
		_last_id = now.keys().max()
		_all = now.size()
	for id in now:
		if not _here.has(id):
			_came += 1
			if id <= _last_id:
				_broke("an id used before", now[id], "id")
			_last_id = maxi(_last_id, id)
	for id in _here:
		if not now.has(id):
			_gone += 1
			_before.erase(_here[id])
	_here = now
	if now.size() + _level._to_come.size() != _all:
		_broke("%d here and %d to come, of %d" % [now.size(), _level._to_come.size(), _all], _level.hero, "count")
	for kept: Dictionary in [_level.environment._places, _level.environment.stand_ins]:
		for id in kept:
			if not now.has(id):
				_broke("a place is kept of id %d, who is gone" % id, _level.hero, "kept")
	var bodies: int = _level.get_node("Enemies").get_children().filter(func(b): return not b.is_queued_for_deletion()).size() if _bodies else 0
	if _bodies and bodies != _level.stand_ins.size():
		_broke("%d bodies and %d stand-ins" % [bodies, _level.stand_ins.size()], _level.hero, "count")


func _in_wall(feet: Vector2, up: float) -> bool:
	var q := PhysicsPointQueryParameters2D.new()
	q.collision_mask = 1
	q.position = (feet - Vector2(0, up)) * 3.0
	return not _level.environment.space.intersect_point(q, 1).is_empty()


func _broke(what: String, e, who: String) -> void:
	_seen[what] = _seen.get(what, 0) + 1
	if _seen[what] <= 2:
		print("tick %d %s: %s; state %d from %s, %.2f, %.3f, ground %.3f, speed %.2f, %.2f" % [_ticks, who, what, e.state_no, _before.get(e, []),
			e.pos.x, e.pos.y, e.ground_y, e.vel.x, e.vel.y])
