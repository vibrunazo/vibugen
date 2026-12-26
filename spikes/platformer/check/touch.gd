# Plays the level with fingers on its touch controls and says what each did. Through the kit's scratch runner:
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch check/touch.gd --project spikes/platformer --config <kit config> --strict -- --touch
extends SceneTree

const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const LP := 1 << 7
const MP := 1 << 8
const STICK := Vector2(200, 560)

var _level
var _failed := 0


func _initialize() -> void:
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.alone = true
	_level.still = true
	root.add_child(_level)
	_play.call_deferred()


func _play() -> void:
	while _level.world == null:
		await physics_frame
	var touch = _level._touch
	var hero = _level.hero
	await _wait(5)
	_is("nobody touches: no keys", touch.keys(), 0)

	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(70, 0))
	await _wait(20)
	_is("stick right: he walks right", hero.state_no == 20 and hero.pos.x > 20, true)
	_drag(0, STICK + Vector2(5, 0) - Vector2(70, 0))
	await _wait(30)
	_is("stick left: he turns and walks left", hero.facing < 0 and hero.vel.x > 0, true)
	_drag(0, STICK + Vector2(-60, 60))
	_is("stick down and left", touch.keys(), CommandList.HELD_L | CommandList.HELD_D)
	_drag(0, STICK + Vector2(-60, -500))
	_is("stick up: no jump", touch.keys() & CommandList.HELD_U, 0)
	_finger(0, false, STICK)
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(300, 0))
	_drag(0, STICK + Vector2(260, 0))
	_is("40 back from the far right, the stick has come along: still right", touch.keys(), CommandList.HELD_R)
	_drag(0, STICK + Vector2(150, 0))
	_is("150 back: left, though the thumb is right of where it began", touch.keys(), CommandList.HELD_L)
	_finger(0, false, STICK)
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(15, 0))
	_is("a thumb that only rests on it: nothing", touch.keys(), 0)
	_finger(0, false, STICK)
	await _wait(30)
	_is("let go: he stands", [hero.state_no, touch.keys()], [0, 0])

	var jump := _middle(touch, "Jump")
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(70, 0))
	_finger(1, true, jump)
	await _wait(12)
	_is("stick right and jump: he flies to the right", hero.state_type == "A" and hero.vel.x * hero.facing > 0, true)
	_finger(1, false, jump)
	_finger(0, false, STICK)
	await _wait(80)
	_is("and lands", hero.state_type, "S")

	var at := _middle(touch, "LP")
	_finger(0, true, at)
	_finger(0, false, at)
	await _wait(2)
	_is("a tap shorter than a tick: he strikes", hero.move_type, "A")
	await _wait(60)
	_finger(0, true, (at + _middle(touch, "MP")) / 2.0)
	_is("a finger between two punches: both", touch.keys(), LP | MP)
	_drag(0, _middle(touch, "MP"))
	touch.keys()
	_is("slid onto one: that one", touch.keys(), MP)
	_finger(0, false, at)
	_is("let go", touch.keys(), 0)
	_finger(0, true, Vector2(root.get_visible_rect().size.x * 0.6, 200))
	_is("a finger on nothing", touch.keys(), 0)
	_finger(0, false, at)

	_tap(touch, "Lock facing: off")
	await _wait(3)
	_is("facing locked", _level.environment.keep_facing, true)
	_finger(1, true, jump)
	await _wait(3)
	_finger(1, false, jump)
	_finger(0, true, STICK)
	_drag(0, STICK - Vector2(70, 0) * hero.facing)
	await _wait(12)
	var side: float = hero.facing
	_finger(1, true, at)
	await _wait(3)
	_is("locked, he strikes in the air with the stick behind him: he keeps his side", [hero.state_no, hero.facing], [600, side])
	_finger(1, false, at)
	_finger(0, false, STICK)
	await _wait(80)
	_tap(touch, "Lock facing: on")
	await _wait(3)
	_is("and free", _level.environment.keep_facing, false)
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(70, 0))
	_tap(touch, "II", 1)
	var tick: int = _level.world.ticks
	await _wait(5)
	_is("paused: the world stands still and nothing is held", [_level.world.ticks, touch.keys(), touch._shade.visible], [tick, 0, true])
	_finger(0, false, STICK)
	_tap(touch, "Go on")
	await _wait(5)
	_is("on again", _level.world.ticks, tick + 5)
	_tap(touch, "II")
	var before = _level.world
	_tap(touch, "Start again")
	await _wait(5)
	_is("started again", _level.world != before and _level.world.ticks < 7 and not paused, true)
	touch._back()
	touch._back() # Android reports one press twice
	_is("the back button pauses", paused, true)
	await _wait(3) # a second press would have ended the run by here, and without its last line
	print("touch: %d failed" % _failed)
	quit(1 if _failed > 0 else 0)


func _is(what: String, got: Variant, wanted: Variant) -> void:
	var good: bool = got == wanted
	_failed += int(not good)
	print("%s  %s%s" % ["ok  " if good else "FAIL", what, "" if good else ": %s, not %s" % [got, wanted]])


func _wait(ticks: int) -> void:
	for i in ticks:
		await physics_frame


func _middle(touch, label: String) -> Vector2:
	for b in touch._play + touch._menu:
		if b.label == label:
			return b.get_global_rect().get_center()
	return Vector2.INF


func _tap(touch, label: String, finger := 0) -> void:
	var at := _middle(touch, label)
	_finger(finger, true, at)
	_finger(finger, false, at)


func _finger(index: int, down: bool, at: Vector2) -> void:
	var e := InputEventScreenTouch.new()
	e.index = index
	e.pressed = down
	e.position = at
	root.push_input(e, true)


func _drag(index: int, at: Vector2) -> void:
	var e := InputEventScreenDrag.new()
	e.index = index
	e.position = at
	root.push_input(e, true)
