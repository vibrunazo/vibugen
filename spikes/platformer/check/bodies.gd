# Plain Godot bodies in the level, hit, pushed and thrown by Bola: each scene is played and held against what README.md expects of it ("Plain
# bodies"). Units are the characters', 3 of Godot's pixels each. Through the kit's scratch runner:
#   check/bodies.gd <scene>     prints "BODIES <scene>: as expected", or what is not
extends SceneTree

const Victim = preload("res://level/bodies/victim.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const U := 1
const D := 2
const L := 4
const R := 8
const A := 16
const X := 128
const SLIDE := 11.9247 # 3 a tick, slowed to .85 of it, from the fifth tick also to .6, and none below 1 (README.md)
const HALF := {"box": 11.0, "ball": 20.0, "turned": 19.799, "flag": 16.0}
const SCENES := {
	"kick_box": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]},
	"kick_ball": {"kind": "ball", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]},
	"kick_turned": {"kind": "turned", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]},
	"punch_box": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 60, "keys": [[10, 12, X]]},
	"punch_ball": {"kind": "ball", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 60, "keys": [[10, 12, X]]},
	"kick_wall": {"kind": "box", "at": Vector2(24, 0), "body": Vector2(84, 0), "ticks": 80, "keys": [[10, 12, A]]},
	"kick_ledge": {"kind": "box", "at": Vector2(266, -362 / 3.0), "body": Vector2(326, -362 / 3.0), "ticks": 160, "keys": [[10, 12, A]]},
	"kick_slope": {"kind": "box", "at": Vector2(-260, -152 / 3.0), "body": Vector2(-200, -31.1), "ticks": 80, "keys": [[10, 12, A]]},
	"kick_air": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, -30), "ticks": 100, "keys": [[5, 7, A]]}, # it falls as he kicks
	"kick_air_edge": {"kind": "box", "at": Vector2(219, -182 / 3.0), "body": Vector2(162, -182 / 3.0 - 30), "ticks": 160, "keys": [[1, 3, L], [5, 7, A]]}, # to the left, and slides over an edge
	"walks_in": {"kind": "box", "speed": 60.0, "at": Vector2(45, 0), "body": Vector2(-20, 0), "ticks": 120, "keys": []},
	"throw_box": {"kind": "box", "at": Vector2(-70, 0), "body": Vector2(0, 0), "ticks": 140, "keys": [[5, 25, R]]},
	"throw_ball": {"kind": "ball", "at": Vector2(-70, 0), "body": Vector2(0, 0), "ticks": 140, "keys": [[5, 25, R]]},
	"throw_blows": {"kind": "box", "at": Vector2(-130, 0), "body": Vector2(-60, 0), "ticks": 400, "keys": [[5, 25, R]], "mash": X},
	"throw_corner": {"kind": "box", "at": Vector2(268, -362 / 3.0), "body": Vector2(338, -121.5), "ticks": 140, "keys": [[5, 25, R]]}, # it lands there first, its middle over nothing
	"throw_bound": {"kind": "box", "at": Vector2(-70, 0), "body": Vector2(0, 0), "ticks": 200, "keys": [[5, 25, R]]}, # and bound to him, for longer than he holds it
	"own_loss": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]}, # it loses 50 by its own game first
	"throw_slope": {"kind": "box", "at": Vector2(-140, -7 / 3.0), "body": Vector2(-200, -31.1), "ticks": 100, "keys": [[5, 60, L]]},
	"kill": {"kind": "box", "health": 15, "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 560, "keys": [[10, 12, A], [70, 76, R], [100, 102, A]]},
	"freed": {"kind": "box", "at": Vector2(-70, 0), "body": Vector2(0, 0), "ticks": 100, "keys": [[5, 25, R]]}, # by the game, in his hold
	"pit": {"kind": "box", "at": Vector2(430, 0), "body": Vector2(491, 0), "ticks": 200, "keys": [[10, 12, A]]},
	"waits_super": {"kind": "box", "at": Vector2(-150, 0), "body": Vector2(0, -50), "ticks": 90, "keys": [], "pause": 8, "super": true, "movers": true}, # it falls as the pause begins
	"waits_pause": {"kind": "box", "speed": 60.0, "at": Vector2(-150, 0), "body": Vector2(0, 0), "more": [["ball", Vector2(120, -181 / 3.0)]], "ticks": 90, "keys": [], "pause": 20, "movers": true},
	"waits_fast": {"kind": "box", "speed": 60.0, "at": Vector2(-150, 0), "body": Vector2(0, 0), "ticks": 90, "keys": [], "pause": 20, "movers": true, "rate": 120},
	"waits_one": {"kind": "box", "speed": 60.0, "at": Vector2(-150, 0), "body": Vector2(0, 0), "ticks": 60, "keys": [], "pause": 20, "for": 1, "movers": true},
	"waits_held": {"kind": "box", "at": Vector2(-70, 0), "body": Vector2(0, 0), "ticks": 150, "keys": [[5, 25, R]], "pause": 40, "for": 10}, # throw_box, with a pause in the hold
	"goes_on": {"kind": "box", "speed": 60.0, "at": Vector2(-60, 0), "body": Vector2(0, 0), "more": [["box", Vector2(60, 0)]], "ticks": 60, "keys": [[10, 12, A]]},
	"life_back": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]}, # 5 given back by a state while it is hit
	"life_over": {"kind": "box", "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 80, "keys": [[10, 12, A]]}, # its own game gives it more than it began with
	"throw_flag": {"kind": "flag", "at": Vector2(70, 0), "body": Vector2(0, 0), "ticks": 140, "keys": [[5, 25, L]]}, # wider on one side, and he is behind it
	"air_slope": {"kind": "box", "at": Vector2(-260, -152 / 3.0), "body": Vector2(-200, -61.1), "ticks": 100, "keys": [[5, 7, A]]},
	"push_wall": {"kind": "box", "at": Vector2(58, 0), "body": Vector2(84, 0), "ticks": 40, "keys": []},
	"begins_again": {"kind": "box", "health": 10, "at": Vector2(-60, 0), "body": Vector2(0, 0), "ticks": 560, "keys": [[10, 12, A]]}, # twice: with one to come, and with one there
	"p2": {"kind": "box", "at": Vector2(60, 0), "body": Vector2(120, -181 / 3.0), "more": [["ball", Vector2(-60, 0)]], "ticks": 60, "keys": []},
}

# The level's own, and what Bola finds in his turn: a body that moves itself is of its state's type by then, S on a floor and A in the air.
# In that turn he calls the scene's pause, as a controller of his would. And one the world moves does not move itself as well
class Watched extends "res://level/level_environment.gd":
	var wrong := []
	var scene := {}

	func step_round(world) -> void:
		super(world)
		for s in stand_ins.values():
			if s.taken and s.victim.body.is_physics_processing():
				wrong.append([s.entity.state_no, "moves itself as well"])

	func moved(e) -> void:
		super(e)
		if e.player_no == 0 and e.world.ticks == scene.get("pause", -1):
			if scene.get("super", false):
				e.set_super_pause_time(scene.get("for", 30), 0, false, 1.0)
			else:
				e.set_pause_time(scene.get("for", 30), 0)
		for s in stand_ins.values() if e.player_no == 0 else []:
			if not s.taken and s.entity.state_type != {0: "S", 50: "A"}.get(s.entity.state_no):
				wrong.append([s.entity.state_no, s.entity.state_type])


var _level
var _named := ""
var _rows := [] # one a tick
var _wrong := PackedStringArray()
var _hurts := []
var _taken := 0
var _let_go := 0
var _bound := 0 # the tick it was bound on
var _first_body: WeakRef # and its stand-in's id
var _first_id := 0
var _again := [] # the rows at which the level began again


func _initialize() -> void:
	_named = OS.get_cmdline_user_args()[0]
	var scene: Dictionary = SCENES[_named]
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = true
	_level.environment = Watched.new()
	_level.environment.scene = SCENES[_named]
	_level.still = not scene.get("movers", false)
	var enemies: Node = _level.get_node("Enemies")
	for body in enemies.get_children():
		enemies.remove_child(body)
		body.free()
	for one: Array in [[scene["kind"], scene["body"]]] + scene.get("more", []):
		enemies.add_child(_body(one[0], one[1], scene.get("speed", 0.0)))
	_level.start = scene["at"]
	_level.script_input = func(t: int) -> int:
		var held := 0
		for k: Array in scene["keys"]:
			if t >= k[0] and t < k[1]:
				held |= k[2]
		if scene.has("mash") and _level.hero.state_no in [810, 811] and t % 6 < 2:
			held |= scene["mash"]
		return held
	_level.after_tick = _after
	Engine.physics_ticks_per_second = scene.get("rate", 60)
	root.add_child(_level)


func _body(kind: String, feet: Vector2, speed: float) -> Node2D:
	var body: Node2D = load("res://level/bodies/%s.tscn" % ("box" if kind == "flag" else kind)).instantiate()
	body.position = feet * 3.0 - Vector2(0, {"box": 97.5, "ball": 60.0, "turned": 59.397, "flag": 97.5}[kind])
	if kind == "flag": # a box with something 10 wide on its right side, up from its middle
		var shape := CollisionShape2D.new()
		shape.name = "Flag"
		shape.shape = RectangleShape2D.new()
		shape.shape.size = Vector2(30, 60)
		shape.position = Vector2(48, -60)
		body.add_child(shape)
		body.position.x -= 15
	body.speed = speed
	return body


func _after() -> void:
	if _named == "begins_again" and _again.size() < 2 and _level.stand_ins.is_empty() != (_again.size() == 1) and (_again.is_empty() or _rows.size() == _again[0] + 10):
		_again.append(_rows.size())
		_level.script_input = func(_t: int) -> int: return 0
		_level._new_world()
	var hero = _level.hero
	if _level.stand_ins.is_empty(): # it is gone, and no other is there yet
		_rows.append({"there": false, "id": 0, "hero": hero.state_no, "p2": -1 if hero.p2() == null else hero.p2().player_no, "health": 0, "state": -1})
		_finish()
		return
	var s = _level.stand_ins[0]
	if _rows.is_empty():
		_first_body = weakref(s.victim.body)
		_first_id = s.entity.id
		if SCENES[_named].has("health"): # of this one, not of its kind
			s.victim.body.health = SCENES[_named]["health"]
		var victim: Victim = s.victim
		victim.hurt.connect(func(by: int) -> void: _hurts.append(by))
		victim.taken.connect(func() -> void: _taken += 1)
		victim.let_go.connect(func() -> void: _let_go += 1)
	if _named == "own_loss" and _level.world.ticks == 5:
		s.victim.body.health -= 50
	if _named == "life_over" and _level.world.ticks == 5:
		s.victim.body.health = 300
	if _named == "life_back" and _hurts == [10] and _rows[-1]["health"] == 200: # the damage has just been taken
		s.entity.life_add(5, true, true)
	if _named == "waits_pause" and _level.world.ticks == 5: # its own game holds the other one
		_level.stand_ins[1].victim.body.set_physics_process(false)
	if _named == "throw_bound" and _bound == 0 and s.entity.state_no == 820: # as a TargetBind of his does
		_bound = _rows.size()
		s.entity.set_bind_to(hero)
		s.entity.set_bind_time(100)
		s.entity.bind_pos = Vector3(50, -20, NAN)
	if _named == "freed" and _rows.size() > 0 and _rows[-1]["state"] == 820 and _rows[-1]["held"] == 10:
		s.victim.body.queue_free()
	var p2 = hero.p2()
	_rows.append({"there": true, "id": s.entity.id, "held": 0 if s.entity.state_no != 820 else _rows[-1].get("held", 0) + 1, "hero": hero.state_no, "hero_x": hero.pos.x, "state": s.entity.state_no, "type": s.entity.state_type,
		"own": s.entity.state_owner == s.entity.char_data, "taken": s.taken, "feet": (s.victim.body.global_position + s._axis) / 3.0,
		"at": Vector2(s.entity.pos.x, s.entity.pos.y), "facing": s.entity.facing, "boxes": _boxes(s), "mover": _mover(), "time": s.entity.state_time, "hitpause": hero.hit_pause(),
		"others": _level.stand_ins.slice(1).map(func(o) -> float: return o.victim.body.position.x / 3.0), "health": s.victim.get_health(), "p2": p2.player_no if p2 != null else -1})
	_finish()


# What the level moves: its first mover's place
func _mover() -> Vector2:
	return Vector2.ZERO if _level.environment.movers.is_empty() else _level.environment.movers[0].position / 3.0


# The boxes its stand-in is hit in, in the level, while its actions are its own
func _boxes(s) -> Array:
	var e = s.entity
	if e.state_owner != e.char_data:
		return []
	var scale: Array = e.clsn_scale()
	return e.clsn(2).map(func(b: Array) -> Rect2:
		var a: float = e.pos.x * e.local_scale + e.facing * b[0] * scale[0]
		var z: float = e.pos.x * e.local_scale + e.facing * b[2] * scale[0]
		return Rect2(minf(a, z), (e.pos.y * e.local_scale) + b[1] * scale[1], absf(z - a), (b[3] - b[1]) * scale[1]))


func _finish() -> void:
	if _rows.size() == SCENES[_named]["ticks"] or not _level.halts.is_empty():
		if not _level.halts.is_empty():
			_wrong.append("halted: %s" % _level.halts[0])
		call(&"_" + _named)
		if _level.environment.wrong.size() > 0:
			_wrong.append("one in state and type %s" % [_level.environment.wrong[0]])
		if "rows" in OS.get_cmdline_user_args():
			for r: Dictionary in _rows:
				print(r)
		print("BODIES %s: %s" % [_named, "as expected" if _wrong.is_empty() else "WRONG " + "; ".join(_wrong)])
		quit(int(not _wrong.is_empty()))


func _is(what: String, got, want, by := 0.0) -> void:
	if (absf(got - want) > by) if want is float else got != want:
		_wrong.append("%s is %s, not %s" % [what, got, want])


func _first(of: Callable) -> int:
	for i in _rows.size():
		if of.call(_rows[i]):
			return i
	return -1


# Where it is at the end, standing and moving itself again, and how often it was hurt, taken and let go
func _ends(feet: Vector2, health: int, hurts: Array, times: int) -> void:
	var last: Dictionary = _rows[-1]
	_is("the end's x", last["feet"].x, feet.x, 0.05)
	_is("the end's y", last["feet"].y, feet.y, 0.05)
	_is("the end's health", last["health"], health)
	_is("the hurts", _hurts, hurts)
	_is("taken", _taken, times)
	_is("let go", _let_go, times)
	_is("the end's state", last["state"], 0)


func _kicked(end: Vector2) -> void:
	_ends(end, 190, [10], 1)
	var from := _first(func(r: Dictionary) -> bool: return r["taken"])
	var to := _rows.rfind_custom(func(r: Dictionary) -> bool: return r["taken"])
	print("  taken on ticks %d to %d; path %s" % [from, to, _rows.slice(from, to + 2).map(func(r: Dictionary) -> String: return "%.2f" % r["feet"].x)])
	if to - from < 19 or to - from > 24:
		_wrong.append("taken for %d ticks, not 5 of the pause and 15 or so of the hit" % (to - from + 1))


func _kick_box() -> void:
	_kicked(Vector2(SLIDE, 0))


func _kick_ball() -> void:
	_kicked(Vector2(SLIDE, 0))


func _kick_turned() -> void:
	_kicked(Vector2(SLIDE, 0))


func _punch_box() -> void:
	_kicked(Vector2(SLIDE, 0))


func _punch_ball() -> void: # over it
	_ends(Vector2(0, 0), 200, [], 0)
	_is("the punch", _first(func(r: Dictionary) -> bool: return r["hero"] == 200) > 0, true)


func _kick_wall() -> void: # the ledge's side is at 100
	_kicked(Vector2(100 - HALF["box"], 0))


func _kick_ledge() -> void: # the ledge ends at 1000 / 3; it falls as one hit in the air and lands
	_ends(Vector2(_rows[-1]["feet"].x, 0), 190, [10], 1)
	_is("over the edge", _rows[-1]["feet"].x > 1000 / 3.0, true)
	_is("in the air as one hit", _first(func(r: Dictionary) -> bool: return r["state"] == 5040) > 0, true)


func _kick_slope() -> void: # down the slope, .4 a unit
	var last: Vector2 = _rows[-1]["feet"]
	_ends(Vector2(-200 + SLIDE, last.y), 190, [10], 1)
	for r: Dictionary in _rows:
		var slope: float = r["feet"].x * 0.4 + 160 / 3.0
		if r["taken"] and (absf(r["at"].y - slope) > 0.05 or absf(r["feet"].y - (slope - 0.4 * HALF["box"])) > 0.05):
			_wrong.append("its stand-in is at %s and it at %s, with the slope at %.2f" % [r["at"], r["feet"], slope])
			break


func _kick_air() -> void: # -3, -2 in the air, then its own fall
	var at := _first(func(r: Dictionary) -> bool: return r["taken"])
	_is("hit in the air", at > 0 and _rows[at]["type"] == "A", true)
	_is("the hurts", _hurts, [10])
	_is("the end's y", _rows[-1]["feet"].y, 0.0, 0.05)
	_is("the end's state", _rows[-1]["state"], 0)
	_is("further back", _rows[-1]["feet"].x > 3 * 12, true)


func _kick_air_edge() -> void: # it lands 2 before the edge at 100 and slides over it, no hit any more: let go with the speed it has there
	var at := _first(func(r: Dictionary) -> bool: return r["feet"].x < 100.0)
	var free := _rows.find_custom(func(r: Dictionary) -> bool: return not r["taken"], maxi(at, 0))
	_is("over the edge, then let go", at > 0 and free >= at and free <= at + 1, true)
	_ends(Vector2(102 - 2.55 - 2.1675, -181 / 3.0), 190, [10], 1) # one step of its own, and a corner has the floor again


func _walks_in() -> void: # 1 / 3 a tick by itself, half of that with him in the way, and he goes the other half
	var met := _first(func(r: Dictionary) -> bool: return r["hero_x"] > 45.0)
	_is("met", met > 0, true)
	if met > 0:
		_is("its steps", (_rows[met + 40]["feet"].x - _rows[met]["feet"].x) / 40, 1 / 6.0, 0.005)
		_is("his steps", (_rows[met + 40]["hero_x"] - _rows[met]["hero_x"]) / 40, 1 / 6.0, 0.005)
	_is("taken", _taken, 0)
	_is("the health", _rows[-1]["health"], 200)


# Bola runs out of his walk in the five ticks to the hold (800), 7.371 in all, from 5 before it or nearer, and pushes it half of what is over
func _held(feet: Vector2, half: float, gap := 5.0, into := 0) -> void:
	feet.x += (7.3712 - gap) / 2
	_ends(feet, 200, [], 1)
	var from := _first(func(r: Dictionary) -> bool: return not r["own"])
	var to := _rows.rfind_custom(func(r: Dictionary) -> bool: return not r["own"])
	_is("in his state", from > 0 and _rows[from]["state"] == 820, true)
	if from > 0:
		_is("what he holds it from", _rows[from]["feet"].x - _rows[from]["hero_x"], 30 + half, 0.05)
		_is("it is let go into", _rows[to + 1]["state"], into)
		_is("the ticks held", to - from + 1, 51 + SCENES[_named].get("for", 0))
		_is("his hold", _rows[from]["hero"], 810)
		_is("he is back", _rows[-1]["hero"], 0)


func _throw_box() -> void:
	_held(Vector2(0, 0), HALF["box"])


func _waits_held() -> void:
	_held(Vector2(0, 0), HALF["box"])


func _throw_ball() -> void:
	_held(Vector2(0, 0), HALF["ball"], 4.0)


func _throw_blows() -> void:
	_is("the hurts", _hurts, [15, 15, 15, 15, 15])
	_is("the health", _rows[-1]["health"], 125)
	_is("flung", _first(func(r: Dictionary) -> bool: return r["state"] == 821) > 0, true)
	_is("on its back", _first(func(r: Dictionary) -> bool: return r["state"] == 5110) > 0, true)
	_is("the end's state", _rows[-1]["state"], 0)
	_is("the end's y", _rows[-1]["feet"].y, 0.0, 0.05)
	_is("at least 10 ticks of 5 away", _rows[-1]["feet"].x > -60 + 50, true)
	_is("let go", _let_go, _taken)


func _throw_corner() -> void:
	_held(Vector2(338, -362 / 3.0), HALF["box"], 5.0, 50)


func _throw_bound() -> void:
	_is("the health", _rows[-1]["health"], 200)
	_is("taken", _taken, 1)
	_is("let go", _let_go, 1)
	var at := _rows.slice(_bound + 1).filter(func(r: Dictionary) -> bool: return r["feet"].is_equal_approx(Vector2(r["hero_x"] + 50, -20))).size()
	if at < 50 or at > 52:
		_wrong.append("%d ticks at the bind's place" % at)
	_is("let go into", _first(func(r: Dictionary) -> bool: return r["state"] == 50 and r["feet"].y < -10) > _bound, true)
	_is("the end's y", _rows[-1]["feet"].y, 0.0, 0.05)
	_is("the end's state", _rows[-1]["state"], 0)


func _own_loss() -> void:
	_ends(Vector2(SLIDE, 0), 140, [10], 1)


func _throw_slope() -> void: # P2Dist Y is never 0 between two on a slope
	_is("a throw", _first(func(r: Dictionary) -> bool: return r["hero"] == 800), -1)
	_is("taken", _taken, 0)
	_is("pushed up it", _rows[-1]["feet"].x < -210, true)
	_is("the health", _rows[-1]["health"], 200)


# On which ticks it goes, by its place after each: Godot moves it after the level's tick, so it is seen in the next row
func _steps(from: int, to: int) -> Array:
	return range(from, to).map(func(i: int) -> Vector2: return _rows[i + 1]["feet"] - _rows[i]["feet"])


# It goes on every tick the level's own mover goes on, and on no other: 30 ticks are the pause's, or the scene's own number. early: what it may go on the last of them
func _waits(from: int, to: int, early := 0.0) -> Array:
	var steps := _steps(from, to)
	var held := 0
	for i in steps.size():
		var stands: bool = _rows[from + i]["mover"] == _rows[from + i - 1]["mover"]
		held += int(stands)
		if stands and held == 30 and early > 0:
			_is("on the pause's last tick", absf(steps[i].x), early, 0.001)
			steps[i] = Vector2.ZERO
		if (steps[i] == Vector2.ZERO) != stands:
			_wrong.append("on tick %d it goes %s and the mover %s" % [from + i, steps[i], _rows[from + i]["mover"] - _rows[from + i - 1]["mover"]])
			break
		if stands and _rows[from + i]["time"] != _rows[from + i - 1]["time"]:
			_wrong.append("on tick %d its stand-in's state goes on" % (from + i))
			break
	_is("held for", held, SCENES[_named].get("for", 30))
	return steps.filter(func(v: Vector2) -> bool: return v != Vector2.ZERO)


func _waits_super() -> void: # 40 pixels a second more each tick: 2 / 9 a tick more, through the pause
	var lands := _first(func(r: Dictionary) -> bool: return r["feet"].y > -0.05)
	_is("it lands", lands > 40, true)
	var steps := _waits(2, lands - 1)
	for i in steps.size() - 1:
		if absf(steps[i + 1].y - steps[i].y - 2 / 9.0) > 0.001:
			_wrong.append("its fall goes from %.3f to %.3f a tick" % [steps[i].y, steps[i + 1].y])
			break
	_is("taken", _taken, 0)


func _waits_pause() -> void: # 1 / 3 a tick, to and fro within 40
	for v: Vector2 in _waits(5, _rows.size() - 1):
		if absf(absf(v.x) - 1 / 3.0) > 0.001 or v.y != 0:
			_wrong.append("its step is %s" % v)
			break
	_is("the other one, which its game holds", _level.stand_ins[1].victim.body.is_physics_processing(), false)


func _waits_one() -> void: # a pause of one tick
	_waits(5, _rows.size() - 1)


func _waits_fast() -> void: # two of Godot's frames a tick, and let go after the first: one step of 1 / 6 early
	for v: Vector2 in _waits(5, _rows.size() - 1, 1 / 6.0):
		if absf(absf(v.x) - 1 / 3.0) > 0.001 or v.y != 0:
			_wrong.append("its step is %s" % v)
			break


func _goes_on() -> void:
	var paused := 0
	for i in range(1, _rows.size() - 1):
		if _rows[i]["hitpause"]:
			paused += 1
			_is("the other one's step on tick %d" % i, absf(_rows[i + 1]["others"][0] - _rows[i]["others"][0]), 1 / 3.0, 0.001)
	_is("his hit pause", paused >= 5, true)
	_is("the hurts", _hurts, [10])


func _life_back() -> void:
	_ends(Vector2(SLIDE, 0), 195, [10], 1)


func _life_over() -> void:
	_ends(Vector2(SLIDE, 0), 290, [10], 1)


func _throw_flag() -> void: # its body does not turn over, so its boxes stay as they are, whichever way its stand-in faces
	var held := _first(func(r: Dictionary) -> bool: return not r["own"])
	_is("in his state", held > 0 and _rows[held]["state"] == 820, true)
	for r: Dictionary in _rows.slice(0, held):
		if r["facing"] != -1.0:
			_wrong.append("it turns to him before he holds it")
			break
	_is("he holds it facing him", _rows[-1]["facing"], 1.0)
	var seen := {"post": 0, "flag": 0}
	for r: Dictionary in _rows:
		for b: Rect2 in r["boxes"]: # the post's, 22 wide from 16 left of its middle, and the flag's, 10 wide from 6 right of it
			var of: String = "post" if absf(b.size.x - 22) < 0.05 else "flag"
			seen[of] += 1
			if absf(b.position.x - r["at"].x - {"post": -16, "flag": 6}[of]) > 0.05 or absf(b.size.x - {"post": 22, "flag": 10}[of]) > 0.05:
				_wrong.append("a box from %.2f, %.2f wide, with its middle at %.2f and facing %d" % [b.position.x, b.size.x, r["at"].x, r["facing"]])
				return
	_is("boxes seen", seen["post"] > 100 and seen["flag"] > 50, true)
	_is("the hurts", _hurts, [])


func _air_slope() -> void: # hit in the air, it falls to the slope: its body is where its stand-in is, however near its corner is to the floor
	var near := 0
	for r: Dictionary in _rows:
		if r["taken"] and r["type"] == "A":
			near += int(r["at"].y > (r["at"].x - HALF["box"]) * 0.4 + 160 / 3.0)
			if r["feet"].distance_to(r["at"]) > 0.01:
				_wrong.append("its stand-in is at %s and it at %s, in the air" % [r["at"], r["feet"]])
				break
	_is("a corner under the floor as it falls", near > 0, true)
	_is("the hurts", _hurts, [10])
	_is("the end's state", _rows[-1]["state"], 0)


func _push_wall() -> void: # he is 15 into it and pushes it half of that, and the wall is 5 away
	for r: Dictionary in _rows:
		if r["feet"].x > 89.05:
			_wrong.append("it is %.2f into the wall" % (r["feet"].x - 89))
			break
	_ends(Vector2(89, 0), 200, [], 0)


func _begins_again() -> void:
	_is("it began again twice", _again.size(), 2)
	var bodies: Array = _level.get_node("Enemies").get_children().filter(func(b: Node) -> bool: return not b.is_queued_for_deletion())
	_is("the bodies", bodies.size(), 1)
	_is("the stand-ins", _level.stand_ins.size(), 1)
	_is("who is to come", _level._to_come.size(), 0)
	_is("the players", _level.world.players.size(), 2)
	_is("its health", _rows[-1]["health"], 200)
	_is("nobody has come since", _rows.slice(_again[1]).all(func(r: Dictionary) -> bool: return r["there"] and r["id"] == _rows[-1]["id"]), true)


func _p2() -> void: # the one on the ledge is nearer along, 60 up; the other is on his floor
	for r: Dictionary in _rows:
		if r["p2"] != 3:
			_wrong.append("P2 is player %d, not the ball, 3" % r["p2"])
			break


func _kill() -> void:
	var dead := _first(func(r: Dictionary) -> bool: return r["health"] == 0)
	var lies := _first(func(r: Dictionary) -> bool: return r["state"] == 5150)
	var gone := _first(func(r: Dictionary) -> bool: return not r["there"])
	var next := _first(func(r: Dictionary) -> bool: return r["there"] and r["id"] != _first_id)
	_is("dead, then lying, then gone, then another", 0 < dead and dead < lies and lies < gone and gone < next, true)
	_is("the hurts", _hurts, [10, 5])
	_is("the least health", _rows.map(func(r: Dictionary) -> int: return r["health"]).min(), 0)
	_is("it lay for", gone - lies, 60) # its time is 1 at the end of the first, and has to be over 60
	_is("the first is freed", _first_body.get_ref(), null)
	_is("nobody is P2 meanwhile", _rows.slice(gone, next).all(func(r: Dictionary) -> bool: return r["p2"] == -1), true)
	_is("another comes after", next - gone, 181) # 180 ticks have nobody, after the one it went on
	if next > 0:
		var last: Dictionary = _rows[-1]
		_is("its id", last["id"], _first_id + 1)
		_is("its number", last["p2"], 3)
		_is("its health", last["health"], 200)
		_is("its place", last["feet"].x, 0.0, 0.05)
		_is("its state", last["state"], 0)


func _freed() -> void:
	var gone := _first(func(r: Dictionary) -> bool: return not r["there"])
	_is("it was held", gone > 0 and _rows[gone - 1]["state"] == 820, true)
	_is("it is freed", _first_body.get_ref(), null)
	_is("he lets go", _first(func(r: Dictionary) -> bool: return not r["there"] and r["hero"] == 801) >= gone, true)
	_is("and stands", _rows[mini(gone + 20, _rows.size() - 1)]["hero"], 0)


func _pit() -> void:
	var gone := _first(func(r: Dictionary) -> bool: return not r["there"])
	_is("it fell out", gone > 0 and _rows[gone - 1]["at"].y > 280.0, true)
	_is("it is freed", _first_body.get_ref(), null)
	_is("the hurts", _hurts, [10])
