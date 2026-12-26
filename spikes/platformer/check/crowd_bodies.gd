# What plain bodies in the world cost: the hero alone, then with 1, 5, 10 and 20 boxes that walk to and fro about him. A whole tick of the level, timed over
# 41 turns of 60 ticks, the median; of it the part before and after the world's own tick; and Godot's own move of the bodies beside it. Then 10 and
# 20 again, each with the hero's commands to match its keys against, as an enemy that plays has them: a stand-in has none. Through the
# kit's scratch runner, with nothing else running.
extends SceneTree

const COUNTS := [0, 1, 5, 10, 20, 10, 20]
const WITH_COMMANDS := 5 # from this one of COUNTS on
const TURNS := 41
const TICKS := 60
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")

var _level
var _count := 0


func _initialize() -> void:
	_next()


func _next() -> void:
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = true
	var enemies: Node = _level.get_node("Enemies")
	for body in enemies.get_children():
		enemies.remove_child(body)
		body.free()
	for i: int in COUNTS[_count]:
		var body: Node2D = load("res://level/bodies/box.tscn").instantiate()
		body.position = Vector2(-240 + 25 * i, -97.5)
		enemies.add_child(body)
	_level.script_input = func(t: int) -> int: return 8 if t % 80 < 40 else 4
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	var lists := 0
	for s in _level.stand_ins:
		if _count >= WITH_COMMANDS:
			s.entity.commands = CommandList.new(InputBuffer.new())
			s.entity.add_others_commands(_level.hero)
		lists += int(s.entity.commands != null)
	var ticks := []
	var about := []
	var moves := []
	var thrown := 0
	for turn in TURNS:
		var start := Time.get_ticks_usec()
		for i in TICKS:
			_level._tick()
			thrown += int(_level.hero.state_no == 800)
		ticks.append(float(Time.get_ticks_usec() - start) / TICKS)
		start = Time.get_ticks_usec()
		for i in TICKS:
			for s in _level.stand_ins:
				s.before(_level.environment)
				s.after(_level.environment)
		about.append(float(Time.get_ticks_usec() - start) / TICKS)
		start = Time.get_ticks_usec()
		for s in _level.stand_ins:
			if s.victim.body.is_physics_processing():
				s.victim.body._physics_process(1 / 60.0)
		moves.append(float(Time.get_ticks_usec() - start))
	for all: Array in [ticks, about, moves]:
		all.sort()
	print("CROWD %d boxes, %d with commands: a tick %.0f us, of it before and after %.0f; Godot's own move %.0f; halted %s, %d ticks of a throw" % [COUNTS[_count], lists, ticks[TURNS / 2],
		about[TURNS / 2], moves[TURNS / 2], _level.halts, thrown])
	_level.free()
	_count += 1
	if _count == COUNTS.size():
		quit(0)
	else:
		_next()
	return false
