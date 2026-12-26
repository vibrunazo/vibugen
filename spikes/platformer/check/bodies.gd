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
const HALF := {"box": 11.0, "ball": 20.0, "turned": 19.799}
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
	"kick_air_edge": {"kind": "box", "at": Vector2(211.5, -362 / 3.0), "body": Vector2(271.5, -362 / 3.0 - 30), "ticks": 160, "keys": [[5, 7, A]]}, # and slides over an edge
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
	"p2": {"kind": "box", "at": Vector2(60, 0), "body": Vector2(120, -181 / 3.0), "more": [["ball", Vector2(-60, 0)]], "ticks": 60, "keys": []},
}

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


func _initialize() -> void:
	_named = OS.get_cmdline_user_args()[0]
	var scene: Dictionary = SCENES[_named]
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = true
	_level.still = true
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
	root.add_child(_level)


func _body(kind: String, feet: Vector2, speed: float) -> Node2D:
	var body: Node2D = load("res://level/bodies/%s.tscn" % kind).instantiate()
	body.position = feet * 3.0 - Vector2(0, {"box": 97.5, "ball": 60.0, "turned": 59.397}[kind])
	body.speed = speed
	return body


func _after() -> void:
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
		"at": Vector2(s.entity.pos.x, s.entity.pos.y), "health": s.victim.get_health(), "p2": p2.player_no if p2 != null else -1})
	_finish()


func _finish() -> void:
	if _rows.size() == SCENES[_named]["ticks"] or not _level.halts.is_empty():
		if not _level.halts.is_empty():
			_wrong.append("halted: %s" % _level.halts[0])
		call(&"_" + _named)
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


func _kick_air_edge() -> void: # it lands 2 before the edge at 1000 / 3 and slides over it, no hit any more: its own fall, with the speed it has there
	var at := _first(func(r: Dictionary) -> bool: return r["feet"].x > 1000 / 3.0)
	var free := _rows.find_custom(func(r: Dictionary) -> bool: return not r["taken"], maxi(at, 0))
	_is("over the edge, then let go", at > 0 and free >= at and free <= at + 1, true)
	for i in range(free + 1, free + 11):
		_is("a step in the air", _rows[i]["feet"].x - _rows[i - 1]["feet"].x, 2.1675, 0.01)
	_is("the end's y", _rows[-1]["feet"].y, 0.0, 0.05)
	_is("the hurts", _hurts, [10])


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
		_is("the ticks held", to - from + 1, 51)
		_is("his hold", _rows[from]["hero"], 810)
		_is("he is back", _rows[-1]["hero"], 0)


func _throw_box() -> void:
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
