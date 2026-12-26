# The level's own keyboard, which the scenes and the random keys go round: key events go in through Godot's Input, as a person's do.
# Prints what each did and quits 1 when one did not. Through the kit's scratch runner, as run.gd.
extends SceneTree

const STEPS := [ # frame, key, pressed
	[10, KEY_RIGHT, true], [30, KEY_RIGHT, false], [40, KEY_LEFT, true], [50, KEY_LEFT, false], [60, KEY_SHIFT, true], [62, KEY_RIGHT, true],
	[72, KEY_RIGHT, false], [74, KEY_SHIFT, false], [90, KEY_A, true], [93, KEY_A, false], [130, KEY_UP, true], [134, KEY_UP, false],
	[200, KEY_1, true], [202, KEY_1, false], [204, KEY_2, true], [206, KEY_2, false], [208, KEY_F1, true], [210, KEY_F1, false],
	[212, KEY_3, true], [214, KEY_3, false], [230, KEY_F5, true], [232, KEY_F5, false]]

var _level
var _frame := 0
var _saw := {}


func _initialize() -> void:
	_level = load("res://level/level.tscn").instantiate()
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	_frame += 1
	for s: Array in STEPS:
		if s[0] == _frame:
			var event := InputEventKey.new()
			event.physical_keycode = s[1]
			event.keycode = s[1]
			event.pressed = s[2]
			Input.parse_input_event(event)
			Input.flush_buffered_events()
	if _level.hero == null:
		return false
	var e = _level.hero
	match _frame:
		28: _saw["right walks right"] = e.state_no == 20 and e.pos.x > 20 and e.facing == 1.0
		48: _saw["left turns him and walks"] = e.state_no == 20 and e.facing == -1.0 and e.vel.x > 0
		70: _saw["Shift keeps him from turning"] = e.state_no == 20 and e.facing == -1.0 and e.vel.x < 0
		95: _saw["A punches"] = e.state_no == 200
		150: _saw["up jumps"] = e.state_no == 50 and e.pos.y < -30
		220:
			_saw["1 changes the height's rule"] = _level.environment.rule == 1
			_saw["2 changes the ledge's"] = _level.environment.ledge == 1
			_saw["3 changes the rate"] = Engine.physics_ticks_per_second == 30
			_saw["F1 hides the numbers"] = not _level._overlay
		234: _saw["F5 starts again"] = e.pos.x == 0 and _level.world.ticks < 12
	if _frame == 236:
		print("KEYS ", _saw)
		quit(1 if false in _saw.values() or _saw.size() != 10 else 0)
	return false
