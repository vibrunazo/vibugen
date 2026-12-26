# What Bola does with nobody near (README.md, "No enemy near"): every button, pair and motion from standing, crouching, running and the air, with P2 not
# there at all, and with one who stands idle 30,000 away. Prints each that comes out otherwise. Through the kit's scratch runner.
extends SceneTree

const U := 1
const D := 2
const L := 4
const R := 8
const NAMES := ["a", "b", "c", "x", "y", "z"]
const FAR := Vector2(30000, 0)
const STANCES := {"standing": [], "crouching": [[D, 12]], "running": [[R, 2], [0, 2], [R, 12]], "in the air": [[U, 4], [0, 14]]}
const MOTIONS := {"down, forward": [[D, 3], [D | R, 3], [R, 2]], "down, back": [[D, 3], [D | L, 3], [L, 2]], "forward, down, forward": [[R, 3], [D, 3], [D | R, 2]],
	"back to forward": [[L, 3], [D | L, 2], [D, 2], [D | R, 2], [R, 2]], "forward to back": [[R, 3], [D | R, 2], [D, 2], [D | L, 2], [L, 2]]}
const WATCH := 45

var _level
var _plays := [] # each: its name, and the keys by tick
var _wrong := 0
var _seen := [{}, {}] # by who is there: the states entered in each play


func _initialize() -> void:
	var buttons := {}
	for i in 6:
		buttons[NAMES[i]] = 1 << (4 + i)
		for j in range(i + 1, 6):
			buttons[NAMES[i] + "+" + NAMES[j]] = 1 << (4 + i) | 1 << (4 + j)
	for b: String in buttons:
		for s: String in STANCES:
			_play(s + ", " + b, STANCES[s], D if s == "crouching" else 0, buttons[b])
		for m: String in MOTIONS:
			_play(m + ", " + b, MOTIONS[m], MOTIONS[m][-1][0], buttons[b])
	var floor_there := StaticBody2D.new()
	floor_there.position = FAR * 3.0 + Vector2(0, 30)
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = Vector2(3000, 60)
	floor_there.add_child(shape)
	root.add_child(floor_there)
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.still = true
	_level.start_other = FAR
	root.add_child(_level)


func _play(named: String, before: Array, held: int, buttons: int) -> void:
	var keys := [0, 0]
	for k: Array in before:
		for i in k[1]:
			keys.append(k[0])
	for i in 3:
		keys.append(held | buttons)
	_plays.append([named, keys])


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	for there in 2:
		_level.alone = there == 0
		_level.environment.reach = Vector2(1e6, 1e6)
		for play: Array in _plays:
			_level._new_world()
			_level.environment.keep_facing = true
			_level.hero.power = 3000
			_level.halts.clear()
			if (_level.hero.p2() != null) != (there == 1):
				_wrong += 1
			var tick := [0]
			_level.script_input = func(_t: int) -> int: return play[1][tick[0]] if tick[0] < play[1].size() else 0
			var states := PackedInt32Array()
			while tick[0] < play[1].size() + WATCH and _level.halts.is_empty():
				_level._tick()
				tick[0] += 1
				if states.is_empty() or states[-1] != _level.hero.state_no:
					states.append(_level.hero.state_no)
			_level._halt_wait = 0
			_seen[there][play[0]] = states
	var differ := 0
	for play: Array in _plays:
		var a: PackedInt32Array = _seen[0][play[0]]
		var b: PackedInt32Array = _seen[1][play[0]]
		if a != b:
			differ += 1
			print("%-28s nobody: %-34s far away: %s" % [play[0], a, b])
	var reached := {}
	for states: PackedInt32Array in _seen[1].values():
		for s in states:
			reached[s] = true
	print("ABSENT %d plays, %d come out otherwise; %d states entered; P2 not as set up %d times" % [_plays.size(), differ, reached.size(), _wrong])
	quit(int(_wrong > 0))
	return false
