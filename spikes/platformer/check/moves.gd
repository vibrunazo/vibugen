# Bola's three moves with a projectile in the level, what full power puts within reach, and his moves with a helper, played by fingers on its touch
# controls and held against what README.md expects of them ("Projectiles", "Full power", "Helpers"). Units are the characters', 3 of Godot's pixels each. Through the kit's scratch runner:
#   check/moves.gd -- --touch <scene> <width>x<height> <trace>     prints "MOVES <scene>: as expected", or what is not
extends SceneTree

const STICK := Vector2(200, 560)
const HERO := "hero"
const BOLA := "bola"
const LEDGE := -181 / 3.0 # the lower ledge's height
const FAR := -20.0 # the far floor's
const PLATEAU := -200 / 3.0 # and the plateau's, at the left
const AFTER := {"beam": 47, "quake": 35, "stamp": 5, "flash": 0} # how long each move's projectiles are there when they meet nobody
const IDS := {"beam": 7000, "quake": 7010, "stamp": 7016, "flash": 1210}
const MASK := 1212 # the states of his helpers: Flash's mask on somebody's head,
const FIGURE := 8000 # what stands over him in Bola Atomica,
const ELECTRON := 7100 # and an electron
const CHAIN := [3020, 3022] # Demi's five, and the last of them once it has hit
const CROSSED := 3.0 # what 819 goes forward in its first tick, and
const FELL := 1.0 # up
# at: where he begins, bola: the second one, box and ball: plain bodies; left: he turns there first. hits: what each loses, hit by hit
# move: when the scene's name does not begin with it. power: with the level's full power, what he has left all through the last of the states he
# goes through; the scenes without it have the level's rule off and the power IKEMEN GO's fights had
const SCENES := {
	"beam_box": {"at": Vector2(-60, 0), "box": Vector2(20, 0), "hits": {"box": [47, 4]}},
	"beam_bola": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [47, 4]}},
	"beam_wall": {"at": Vector2(60, 0), "bola": Vector2(190, LEDGE), "hits": {"bola": [47, 4]}},
	"beam_over": {"at": Vector2(150, LEDGE), "box": Vector2(40, 0), "left": true, "hits": {}},
	"quake_box": {"at": Vector2(-60, 0), "box": Vector2(20, 0), "hits": {"box": [70]}},
	"quake_bola": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [70]}},
	"quake_far": {"at": Vector2(650, FAR), "hits": {}},
	"stamp_box": {"at": Vector2(-60, 0), "box": Vector2(20, 0), "hits": {"box": [40, 7]}},
	"stamp_bola": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [40, 7]}},
	"stamp_three": {"at": Vector2(30, 0), "ball": Vector2(-70, 0), "bola": Vector2(-25, 0), "box": Vector2(80, 0), "hits": {"ball": [40, 7], "bola": [40, 7], "box": [40, 7]}},
	"stamp_far": {"at": Vector2(650, FAR), "hits": {}},
	"stamp_left": {"at": Vector2(30, 0), "box": Vector2(-60, 0), "left": true, "hits": {"box": [40, 7]}},
	"stamp_ledge": {"at": Vector2(150, LEDGE), "bola": Vector2(205, LEDGE), "box": Vector2(60, 0), "ball": Vector2(-20, 0), "hits": {"bola": [40, 7], "box": [40, 7]}},
	"stamp_under": {"at": Vector2(60, 0), "bola": Vector2(190, LEDGE), "ball": Vector2(-20, 0), "hits": {"ball": [40, 7]}},
	"stamp_mover": {"at": Vector2(-100, -50), "hits": {}, "rides": "Side"},
	"stamp_lift": {"at": Vector2(536, -1), "hits": {}, "rides": "Lift"},
	"stamp_edge": {"at": Vector2(-128.95, -50), "hits": {}, "slips": [1600, 52]}, # the platform's edge goes from under him as he lands on it
	"full_quake": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [210]}, "move": "quake", "power": 0, "states": [3010]},
	"full_box": {"at": Vector2(-60, 0), "box": Vector2(20, 0), "hits": {"box": [200]}, "move": "quake", "power": 0, "states": [3010]},
	"full_beam": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [47, 4]}, "move": "beam", "power": 1000, "states": [3000]},
	"hold_xy": {"at": Vector2(-70, 0), "box": Vector2(0, 0), "hits": {"box": [20, 27]}, "power": 2000, "states": [814, 816, 819], "back": LEDGE, "lands": [120, 135, LEDGE]},
	"hold_ab": {"at": Vector2(-70, 0), "box": Vector2(0, 0), "hits": {"box": [50, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 10]}, "power": 2000, "states": [815, 819]},
	"hold_down": {"at": Vector2(-320, PLATEAU), "box": Vector2(-385, PLATEAU), "left": true, "hits": {"box": [20, 60, 40]}, "power": 1000, "states": [814, 816, 817, 819], "then": "down", "back": PLATEAU},
	"hold_ledge": {"at": Vector2(-70, 0), "box": Vector2(0, 0), "hits": {"box": [20, 60, 40]}, "power": 1000, "states": [814, 816, 817, 819], "then": "down", "back": LEDGE, "lands": [120, 135, LEDGE]},
	"hold_plateau": {"at": Vector2(95, 0), "box": Vector2(35, 0), "left": true, "hits": {"box": [20, 27]}, "power": 2000, "states": [814, 816, 819], "back": PLATEAU},
	# from the plateau over both ledges: down with y as the box is behind the high one, whose other side stops him on the way back
	"hold_wall": {"at": Vector2(-380, PLATEAU), "box": Vector2(-310, PLATEAU), "hits": {"box": [20, 10, 28]}, "power": 2000, "states": [814, 816, 819], "then": "low", "past": 345.0, "back": 0.0, "back_x": 1030 / 3.0, "lands": [383.4, 466, PLATEAU]}, # onto the platform there
	"hold_over": {"at": Vector2(-380, PLATEAU), "box": Vector2(-310, PLATEAU), "hits": {"box": [20, 27]}, "power": 2000, "states": [814, 816, 819], "pit": true}, # over the pit, which has no lift in a scene that is still, and 822 lets the box go there
	"hold_pit": {"at": Vector2(-380, PLATEAU), "box": Vector2(-310, PLATEAU), "hits": {"box": [20, 60]}, "power": 1000, "states": [814, 816, 817, 819], "then": "down", "past": 486.0, "pit": true}, # and struck down into it
	"heal": {"at": Vector2(-60, 0), "hits": {"hero": [-12]}, "power": 2900, "states": [1500]},
	"double_slope": {"at": Vector2(-60, 0), "hits": {}, "power": 3000, "states": [1700]},
	"double_edge": {"at": Vector2(480, 0), "hits": {}, "power": 3000, "states": [1700, 50], "ends": Vector2(480, 0)}, # as things are: into the pit
	"double_wall": {"at": Vector2(85, 0), "hits": {}, "power": 3000, "states": [1700], "ends": Vector2(-4.76, 0)}, # and away from the wall
	"stop": {"at": Vector2(-60, 0), "hits": {}, "power": 3000, "states": []},
	# near: whom the chain goes to; top: how high the one it hits gets, when something is over him; falls: the height he comes down on; apart: how far along they may push each other then
	"demi_bola": {"at": Vector2(-60, 0), "bola": Vector2(-10, 0), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola"},
	"demi_far": {"at": Vector2(-120, 0), "bola": Vector2(80, 0), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola"},
	"demi_box": {"at": Vector2(30, 0), "box": Vector2(-60, 0), "left": true, "hits": {"box": [100]}, "power": 1000, "states": [3020], "near": "box"},
	"demi_three": {"at": Vector2(0, 0), "bola": Vector2(80, 0), "ball": Vector2(45, 0), "box": Vector2(-60, 0), "hits": {"bola": [500], "ball": [100]}, "power": 1000, "states": [3020], "near": "ball"},
	"demi_ledge": {"at": Vector2(30, 0), "bola": Vector2(110, LEDGE), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola"},
	"demi_ceiling": {"at": Vector2(650, FAR), "bola": Vector2(715, FAR), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola", "top": -50.0},
	"demi_platform": {"at": Vector2(365, 0), "bola": Vector2(425, 0), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola", "falls": -200 / 3.0},
	"demi_floors": {"at": Vector2(355, 0), "bola": Vector2(418, 0), "box": Vector2(440, PLATEAU), "hits": {"bola": [500], "box": [100]}, "power": 1000, "states": [3020], "near": "bola", "falls": PLATEAU, "apart": 40.0},
	"demi_pit": {"at": Vector2(380, 0), "bola": Vector2(430, 0), "hits": {"bola": [500]}, "power": 1000, "states": [3020], "near": "bola", "then": "pit"},
	"demi_alone": {"at": Vector2(-60, 0), "hits": {}, "power": 1000, "states": [3020]},
	# wears: who has the mask; then: what comes after the flash
	"flash_bola": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {"bola": [10]}, "wears": "bola"},
	"flash_three": {"at": Vector2(0, 0), "bola": Vector2(80, 0), "ball": Vector2(45, 0), "box": Vector2(-60, 0), "hits": {"bola": [10], "ball": [10], "box": [10]}, "wears": "ball", "then": "over"},
	"flash_high": {"at": Vector2(380, 0), "bola": Vector2(320, 2 * LEDGE), "box": Vector2(40, 0), "hits": {"bola": [10], "box": [10]}, "wears": "bola"},
	"flash_again": {"at": Vector2(-60, 0), "bola": Vector2(40, 0), "hits": {}, "wears": "bola", "then": "again"},
	"flash_box": {"at": Vector2(-60, 0), "box": Vector2(20, 0), "hits": {"box": [10]}, "wears": "box"},
	"flash_dies": {"at": Vector2(-60, 0), "bola": Vector2(-15, 0), "hits": {"bola": [10, 1]}, "wears": "bola", "then": "kick"},
	"flash_pit": {"at": Vector2(380, 0), "bola": Vector2(430, 0), "box": Vector2(470, 0), "hits": {"bola": [10], "box": [10]}, "wears": "bola", "then": "pit"},
	# levels: how often he takes one; to: where 1200 puts him on its 12th tick; ends: and where he is in the end
	"atomica": {"at": Vector2(-60, 0), "hits": {}, "levels": 3},
	"atomica_ledge": {"at": Vector2(150, LEDGE), "left": true, "hits": {}, "levels": 1, "then": "walk"},
	"teleport_flat": {"at": Vector2(-120, 0), "hits": {}, "levels": 1, "stick": Vector2(70, 0), "to": Vector2(60, 0), "goes": [1200, 52], "ends": Vector2(60, 0)},
	"teleport_wall": {"at": Vector2(0, 0), "hits": {}, "levels": 1, "stick": Vector2(70, 0), "to": Vector2(90, 0), "goes": [1200, 52], "ends": Vector2(90, 0)},
	"teleport_up": {"at": Vector2(-120, 0), "hits": {}, "levels": 1, "stick": Vector2(70, 0), "jump": true, "to": Vector2(60, -90), "goes": [1200, 50], "ends": Vector2(60, 0)},
	"teleport_ledge": {"at": Vector2(30, 0), "hits": {}, "levels": 1, "stick": Vector2(70, 0), "jump": true, "to": Vector2(90, -90), "goes": [1200, 50], "ends": Vector2(90, 0)},
	"teleport_off": {"at": Vector2(150, LEDGE), "left": true, "hits": {}, "levels": 1, "stick": Vector2(-50, 50), "to": Vector2(-36, LEDGE), "goes": [50, 50], "ends": Vector2(-36, 0)},
	"teleport_pit": {"at": Vector2(380, 0), "hits": {}, "levels": 1, "stick": Vector2(70, 0), "to": Vector2(560, 0), "goes": [50, 50], "ends": Vector2(380, 0)},
}
const SIZES := {"box": 97.5, "ball": 60.0} # from a body's place to its feet, in pixels

var _level
var _scene: Dictionary
var _move := ""
var _wrong := PackedStringArray()
var _trace: FileAccess
var _named := {} # each one of the scene, by name
var _life := {}
var _losses := {} # by name: [tick, how much]
var _shots := [] # each projectile on each tick: [tick, id]
var _camera := 0.0 # its middle, as the tick that runs finds it
var _before := Vector2.ZERO # and where it finds him
var _ground := 0.0
var _box_was := Vector2.INF # where the box was as the last tick ended
var _world # the one the scene is played in: a stop by name begins another
var _rides := NAN # where on the platform over the start he landed with the stamp
var _made := {} # by a projectile's id: its height when it was first seen
var _slipped := 0.0 # how high over the floor he was after landing with the stamp
var _went := [] # tick by tick: his state, his power, and whether he has control as it ends
var _ended: Array[Vector2] = [] # and where he is
var _helpers := {} # by the state of his helpers: on which ticks there were how many
var _chain := {} # Demi's, by id: the first and the last tick of each, where it is made, and the first tick after its hit
var _paths := {} # by name: where each one was on each tick, and in which state
var _pictures := {} # and which animation he had
var _moved := [INF, 0.0] # the last tick before the one who rises is put over the pit, and where along
var _wore := -1 # the last tick on which the one who has the mask was in the level
var _wearer_was := INF # where he was along, a tick before
var _farther := false # somebody else was nearer to him than that one


func _initialize() -> void:
	var args := OS.get_cmdline_user_args() # --touch, scene, window, trace
	var name: String = args[1]
	_scene = SCENES[name]
	_move = _scene.get("move", name.get_slice("_", 0))
	_trace = FileAccess.open(args[3], FileAccess.WRITE)
	_level = load("res://level/level.tscn").instantiate()
	_level.alone = not _scene.has(BOLA)
	_level.start_other = _scene.get(BOLA, Vector2.ZERO)
	_level.still = not (_scene.has("rides") or _scene.has("slips"))
	_level.full_power = _scene.has("power") or _scene.has("levels")
	_level.start = _scene["at"]
	var enemies: Node = _level.get_node("Enemies")
	for body in enemies.get_children():
		enemies.remove_child(body)
		body.free()
	for kind: String in SIZES:
		if _scene.has(kind):
			var body: Node2D = load("res://level/bodies/%s.tscn" % kind).instantiate()
			body.position = _scene[kind] * 3.0 - Vector2(0, SIZES[kind])
			body.speed = 0.0
			body.set_meta("kind", kind)
			enemies.add_child(body)
	_level.after_tick = _after
	root.add_child(_level)
	_play.call_deferred(name)


func _play(name: String) -> void:
	while _level.world == null:
		await physics_frame
	var touch = _level._touch
	var hero = _level.hero
	_world = _level.world
	_named[HERO] = hero
	for s in _level.stand_ins:
		_named[s.victim.body.get_meta("kind")] = s.entity
	for e in _level.world.players:
		if not e in _named.values():
			_named[BOLA] = e
	_is("how many there are", _named.size(), 1 + int(_scene.has("bola")) + int(_scene.has("box")) + int(_scene.has("ball")))
	for who: String in _named:
		_life[who] = _named[who].life
		_losses[who] = []
	_shape(OS.get_cmdline_user_args()[2])
	await _wait(5)
	if _scene.get("left", false):
		_finger(0, true, STICK)
		_drag(0, STICK - Vector2(70, 0))
		await _wait(3)
		_finger(0, false, STICK)
		await _wait(12)
	if _scene.has("power"):
		_is("his power before he does anything", hero.power, 3000)
	else:
		hero.power = 1000 if _move == "quake" else 3000
	if _move == "hold":
		await _hold(name, touch, hero)
	elif _move == "heal":
		hero.life = 500
		_life[HERO] = 500
		await _press(_between(touch, "MP", "MK"))
	elif _move == "double":
		await _press(_between(touch, "LP", "MP"))
	elif _move == "stop":
		await _stop(name, touch)
		return
	elif _move == "demi":
		await _demi(touch, hero)
		_check()
		_check_chain()
		_end(name)
		return
	elif _move == "flash":
		await _flash(touch, hero)
		if _scene.get("then", "") == "again":
			await _again(touch)
		else:
			_check()
			_check_mask()
		_end(name)
		return
	elif _scene.has("levels"):
		for i in _scene["levels"]:
			await _press(_between(touch, "LK", "MK"))
			await _wait(120)
		await _after_levels(touch, hero)
		_check()
		_check_levels()
		_end(name)
		return
	elif _move == "stamp":
		_finger(1, true, _middle(touch, "Jump"))
		await _wait(3)
		_finger(1, false, Vector2.ZERO)
		await _wait(15)
		_finger(0, true, STICK)
		_drag(0, STICK + Vector2(0, 70))
		_finger(1, true, _middle(touch, "MK"))
	else:
		_finger(0, true, STICK)
		_drag(0, STICK + Vector2(70 * hero.facing, 0))
		_finger(1, true, _between(touch, "LP", "MP") if _move == "beam" else _between(touch, "LK", "MK"))
	if IDS.has(_move):
		await _wait(3)
		_is("his state", hero.state_no, {"beam": 3000, "quake": 3010, "stamp": 1600}[_move])
		_finger(0, false, STICK)
		_finger(1, false, Vector2.ZERO)
	await _wait(450 if _move == "hold" else 200)
	if name == "hold_wall": # and he walks there
		var from: float = hero.pos.x
		_finger(0, true, STICK)
		_drag(0, STICK - Vector2(70, 0))
		await _wait(20)
		_is("he walks left from the wall's other side", hero.pos.x < from - 20.0, true)
	_check()
	_end(name)


func _end(name: String) -> void:
	print("MOVES %s: %s" % [name, "as expected" if _wrong.is_empty() else "WRONG " + "; ".join(_wrong.slice(0, 8))])
	quit(int(not _wrong.is_empty()))


# One finger between two buttons presses both, for three ticks
func _press(at: Vector2) -> void:
	_finger(1, true, at)
	await _wait(3)
	_finger(1, false, Vector2.ZERO)


# He walks into the box and holds it; 20 ticks later one of the hold's supers, and in 816 down and x+y
func _hold(name: String, touch, hero) -> void:
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(70 * hero.facing, 0))
	await _until(hero, 810)
	_finger(0, false, STICK)
	await _wait(20)
	await _press(_between(touch, "LK", "MK") if name == "hold_ab" else _between(touch, "LP", "MP"))
	if _scene.has("then"):
		await _until(hero, 816)
		await _wait(5) # there are 19 ticks of it where the box lands on the lower ledge, and 34 in a fight
		while _named["box"].pos.x < _scene.get("past", -INF):
			await physics_frame
		_finger(0, true, STICK)
		_drag(0, STICK + Vector2(0, 70))
		await _press(_between(touch, "LP", "MP") if _scene["then"] == "down" else _middle(touch, "MP"))
		_finger(0, false, STICK)


# Back and x+y with the facing locked, and what the scene has after it; the mask is there for 360 ticks
func _flash(touch, hero) -> void:
	if _scene.get("then", "") == "kick":
		_named[BOLA].life = 11
		_life[BOLA] = 11
	_finger(2, true, _middle(touch, "Lock facing: off"))
	await _wait(2)
	_is("facing locked", _level.environment.keep_facing, true)
	_finger(0, true, STICK)
	_drag(0, STICK - Vector2(70 * hero.facing, 0))
	await _press(_between(touch, "LP", "MP"))
	_is("his state", hero.state_no, 1210)
	for finger in [0, 2]:
		_finger(finger, false, Vector2.ZERO)
	await _wait(60)
	_is("he has control again", hero.ctrl, true)
	match _scene.get("then", ""):
		"over":
			_finger(0, true, STICK)
			_drag(0, STICK + Vector2(70 * hero.facing, 0))
			_finger(1, true, _middle(touch, "Jump"))
			await _wait(90)
			_finger(1, false, Vector2.ZERO)
			_finger(0, false, STICK)
		"kick":
			await _press(_middle(touch, "LK"))
		"pit":
			_level.environment.put(_named[BOLA], Vector2(540, -20))
		"again":
			return
	await _wait(360)


# The level begins again while the mask is on: nothing knows of it any more, for the new world gives the same ids again
func _again(touch) -> void:
	var kept: Dictionary = _level.environment._stands_by
	_is("whose the mask is", kept.values(), [_named[BOLA].id])
	touch.restart.emit()
	await _wait(5)
	_is("it has begun again", _level.world != _world, true)
	_is("nobody has a helper", _level.world.helpers.values().all(func(of: Array) -> bool: return of.is_empty()), true)
	_is("who stands by whom", kept.size(), 0)


# With level 1 at least: 1200 with the stick held from its second tick to its tenth, or he walks and jumps
func _after_levels(touch, hero) -> void:
	if _scene.has("stick"):
		_finger(1, true, _between(touch, "LP", "LK"))
		await _wait(1)
		_finger(0, true, STICK)
		_drag(0, STICK + _scene["stick"])
		if _scene.has("jump"): # which is up: the stick has none
			_finger(2, true, _middle(touch, "Jump"))
		await _wait(10)
		for finger in [0, 1, 2]:
			_finger(finger, false, Vector2.ZERO)
		await _wait(200)
	elif _scene.get("then", "") == "walk":
		_finger(0, true, STICK)
		_drag(0, STICK + Vector2(70 * hero.facing, 0))
		await _wait(60)
		_finger(1, true, _middle(touch, "Jump"))
		await _wait(60)
		for finger in [0, 1]:
			_finger(finger, false, Vector2.ZERO)
		await _wait(30)
		_is("he has walked off the ledge", hero.pos.x < 90.0 and hero.pos.y == 0.0, true)


# Down and a+b, until the one it hits stands again
func _demi(touch, hero) -> void:
	_finger(0, true, STICK)
	_drag(0, STICK + Vector2(0, 70))
	await _press(_between(touch, "LK", "MK"))
	_finger(0, false, Vector2.ZERO)
	_is("his state", hero.state_no, 3020)
	if _scene.get("then", "") == "pit":
		await _until(_named[BOLA], 3021)
		await _wait(20)
		_moved = [_level.world.ticks, 540.0]
		_level.environment.put(_named[BOLA], Vector2(_moved[1], _named[BOLA].pos.y))
	await _wait(360)


# Something no move is ready for, as this file has it reached: the level stops by name, says so to a player, and begins again two seconds later with full power
func _stop(name: String, _touch) -> void:
	_level.world.Unported.reached("nothing, by moves.gd")
	await _wait(2)
	var why: String = "" if _level.halts.is_empty() else _level.halts[0]
	_is("the stop has its name (%s)" % why, why.contains("nothing, by moves.gd"), true)
	_is("what a player is told", _level._halt_line, "This move is not ready yet. Starting again.")
	_is("it stands still", _level.world == _world, true)
	await _wait(125)
	_is("it has begun again", _level.world != _world and _level.halts.size() == 1, true)
	_is("his power", _level.hero.power, 3000)
	_end(name)


func _until(hero, state: int) -> void:
	for i in 120:
		if hero.state_no == state:
			return
		await physics_frame
	_wrong.append("he never came to state %d, but is in %d" % [state, hero.state_no])


func _between(touch, one: String, other: String) -> Vector2:
	return (_middle(touch, one) + _middle(touch, other)) / 2.0


# A window of that shape, as the level fills it (Window.CONTENT_SCALE_ASPECT_EXPAND): 1280x720 of it and more on two sides. Without a display the
# window has no size of its own to change, so the picture is given the size it would have
func _shape(window: String) -> void:
	var size := Vector2(float(window.get_slice("x", 0)), float(window.get_slice("x", 1)))
	size = (size / minf(size.x / 1280.0, size.y / 720.0)).round()
	root.content_scale_aspect = Window.CONTENT_SCALE_ASPECT_IGNORE
	root.content_scale_size = Vector2i(size)
	_is("what the window shows", root.get_visible_rect().size, size)
	_is("where the level's middle is", _level._view.position + Vector2(640, 360), size / 2.0)
	print("  a window of %s shows %s" % [window, size])


# After every tick of the world: what everyone lost, each projectile and its picture, and the trace
func _after() -> void:
	var world = _level.world
	var hero = _level.hero
	if world != _world:
		return
	for who: String in _named.keys():
		var e = _named[who]
		if not e in world.players: # defeated, and gone
			_named.erase(who)
			continue
		if e.life != _life[who]:
			_losses[who].append([world.ticks, _life[who] - e.life])
			_life[who] = e.life
		_paths.get_or_add(who, {})[world.ticks] = [Vector2(e.pos.x, e.pos.y), e.state_no]
		_pictures.get_or_add(who, {})[world.ticks] = e.anim_no
		_trace.store_line("%d %s %d %s%s %s %s %d" % [world.ticks, who, e.state_no, e.state_type, e.move_type, e.pos.x, e.pos.y, e.life])
	for p in world.projectiles:
		_shots.append([world.ticks, p.id])
		_trace.store_line("%d projectile %d %s %s %s" % [world.ticks, p.id, p.pos.x, p.pos.y, p.facing])
		_is("its facing", p.facing, hero.facing)
		if p.id == 7000:
			_seen.call_deferred(p, world.ticks)
			_is("the beam's place", Vector2(p.pos.x, p.pos.y), _before + Vector2(30 * hero.facing, 2), 0.01)
		else:
			if not _made.has(p.id): # it stays there, whatever moves away under it
				_made[p.id] = p.pos.y
				_is("where it is made", p.pos.y, -50.0 if _scene.has("slips") else hero.ground_y, 0.5 if _scene.has("rides") else 0.0)
			_is("its height", p.pos.y, _made[p.id])
			if _shots.size() == 1:
				_is("its place from the camera's middle", p.pos.x - _camera, -160.0 * hero.facing, 0.01)
	for h in world.helpers[hero.player_no]:
		if h.destroyed: # between two ticks, with the one who had it
			continue
		_helper(h, hero)
		if h.state_no in CHAIN:
			var one: Array = _chain.get_or_add(h.id, [world.ticks, 0, Vector2(h.pos.x, h.pos.y), 0])
			one[1] = world.ticks
			if h.state_no == CHAIN[1] and one[3] == 0:
				one[3] = world.ticks
			_is("a link's ground, tick %d" % world.ticks, h.ground_y, hero.ground_y)
		_trace.store_line("%d helper %d %d %s %s" % [world.ticks, h.helper_id, h.state_no, h.pos.x, h.pos.y])
	if _named.has(_scene.get("wears", "")):
		var wearer = _named[_scene["wears"]]
		_wore = world.ticks
		if world.ticks in _helpers.get(MASK, {}):
			for e in _named.values():
				_farther = _farther or e != hero and absf(e.pos.x - hero.pos.x) < absf(wearer.pos.x - hero.pos.x)
	if hero.state_no == 819 and _went[-1][0] != 819:
		var back := Vector2(_camera - (200 - CROSSED) * hero.facing, _scene.get("back", _ground) - 110 - FELL)
		back.x = _scene.get("back_x", back.x)
		if _scene.has("pit"): # over ground, wherever that is
			_is("over ground as he comes back (%s)" % hero.pos.y, hero.pos.y < 0.0, true)
			back.y = hero.pos.y
		_is("where he comes back", Vector2(hero.pos.x, hero.pos.y), back, 0.5)
	if hero.state_no in [816, 817] and _box_was != Vector2.INF and not _level.environment.holds: # his turn is before the box's
		_is("where he is in state %d, tick %d" % [hero.state_no, world.ticks], Vector2(hero.pos.x, hero.pos.y), _box_was, 0.001)
	_box_was = Vector2(_named["box"].pos.x, _named["box"].pos.y) if _named.has("box") else Vector2.INF
	var wall := PhysicsPointQueryParameters2D.new()
	wall.collision_mask = 1
	wall.position = (Vector2(hero.pos.x, minf(hero.pos.y, hero.ground_y)) * hero.local_scale - Vector2(0, 2)) * 3.0
	_is("out of the walls in state %d" % hero.state_no, _level.environment.space.intersect_point(wall, 1).is_empty(), true)
	if _scene.has("rides"):
		var body: Vector2 = _level.get_node("Bodies/" + _scene["rides"]).position / 3.0
		var on: float = hero.pos.x - body.x
		if is_nan(_rides) and hero.state_no == 1600 and hero.anim_no == 1647:
			_rides = on
		if not is_nan(_rides):
			_is("where he is on it, tick %d" % world.ticks, on, _rides, 0.02)
			_is("his height, tick %d" % world.ticks, hero.pos.y, body.y - 3.0, 0.01)
	if _scene.has("slips"):
		if hero.state_no == 1600 and hero.anim_no == 1647:
			_slipped = maxf(_slipped, hero.ground_y - hero.pos.y)
		if hero.state_no == 0 and _slipped > 0.0:
			_is("his height in state 0, tick %d" % world.ticks, hero.pos.y, 0.0)
	_went.append([hero.state_no, hero.power, hero.ctrl])
	_ended.append(Vector2(hero.pos.x, hero.pos.y))
	_camera = world.camera.pos[0]
	_before = Vector2(hero.pos.x, hero.pos.y)
	_ground = hero.ground_y


# Where one of his helpers is on this tick
func _helper(h, hero) -> void:
	var on: Dictionary = _helpers.get_or_add(h.state_no, {})
	on[_level.world.ticks] = on.get(_level.world.ticks, 0) + 1
	var by = hero
	var want: Vector2
	match h.state_no:
		ELECTRON:
			want = Vector2(hero.facing * h.vars.get(21, 0), h.vars.get(22, 0))
			if _began_again(hero): # it follows with the next tick
				return
		FIGURE:
			want = Vector2(0, -40)
		MASK:
			by = _named.get(_scene.get("wears", ""), hero)
			want = Vector2(5 * by.facing, 10 - (2 * SIZES[_scene["wears"]] / 3.0 if SIZES.has(_scene["wears"]) else 70.0)) # their heads: Bola's constant, or a body's top
			if h.pos.x - want.x == _wearer_was: # he was pushed after its turn, and it follows with the next tick
				want.x += _wearer_was - by.pos.x
			_wearer_was = by.pos.x
		_:
			return
	_is("where helper %d is, tick %d" % [h.state_no, _level.world.ticks], Vector2(h.pos.x, h.pos.y), Vector2(by.pos.x, by.pos.y) + want, 0.01)
	_is("its ground, tick %d" % _level.world.ticks, h.ground_y, by.ground_y)


# Out of the level, he stands again where he began, after his helpers' turns
func _began_again(hero) -> bool:
	return not _ended.is_empty() and _ended[-1].y > 100.0 and hero.pos.y == hero.ground_y


# The first tick of each time he comes into the state
func _begins(state: int) -> Array:
	var first: int = _level.world.ticks - _went.size() + 1
	return range(_went.size()).filter(func(i: int) -> bool: return _went[i][0] == state and (i == 0 or _went[i - 1][0] != state)).map(func(i: int) -> int: return first + i)


# The mask: from 17 ticks after the flash begins, for 360, or to the last tick of the one who wears it
func _check_mask() -> void:
	var from: int = _begins(1210)[0] + 17
	var to := from + 360
	if _scene.get("then", "") in ["kick", "pit"]:
		to = _wore + 1
		_is("he has left the level with the mask on (tick %d of %d)" % [to, from + 360], to > from + 60 and to < from + 360, true)
	var on: Dictionary = _helpers.get(MASK, {})
	_is("the ticks of the mask", on.keys(), range(from, to))
	_is("one mask", on.values().all(func(n: int) -> bool: return n == 1), true)
	if _scene.get("then", "") == "over":
		_is("somebody else has been nearer to him", _farther, true)


# Demi: its five helpers, each made by the one before, and the way of whom the last one hits (oracle/probes/p83-bola-demi.md)
func _check_chain() -> void:
	var t: int = _begins(3020)[0]
	var hero_at: Vector2 = _paths[HERO][t][0]
	var way := 1.0 if hero_at.x < _paths.get(_scene.get("near", ""), {t: [Vector2.INF]})[t][0].x else -1.0
	var hit := t + 92
	var at := hero_at + Vector2(50 * way, -30)
	_is("how many links", _chain.size(), 5)
	for i in _chain.size():
		var one: Array = _chain.values()[i]
		_is("the ticks of link %d" % i, one.slice(0, 2), [t + 42 + 10 * i, t + 91 + 10 * i])
		_is("where link %d is made" % i, one[2], at, 0.01)
		_is("when link %d has hit" % i, one[3], hit + 1 if i == 4 and not _scene["hits"].is_empty() else 0)
		if _scene.has("near"):
			var to: Vector2 = _paths[_scene["near"]][t][0] - at
			var size := 0.2 * (i + 1)
			at += Vector2(way * floorf(minf(50.0, int(to.x * way) * size * size + 1e-5)), floorf(minf(50.0, int(to.y) * size + 1e-5)))
	for who: String in _scene["hits"]:
		var path: Dictionary = _paths[who]
		var from: Vector2 = path[hit - 1][0]
		for n in range(1, 101):
			_is("where %s is %d ticks after the hit" % [who, n], path[hit + n], [Vector2(from.x if hit + n <= _moved[0] else _moved[1], maxf(from.y - 0.8 * n, _scene.get("top", -INF))), 3021])
			_is("the picture of %s %d ticks after it" % [who, n], _pictures[who][hit + n], 3023)
		_is("when %s loses it" % who, _losses[who].map(func(l: Array) -> int: return l[0]), [hit + 101])
		_is("%s is out of his states" % who, path[hit + 101][1] == 3021, false)
		if _scene.get("then", "") == "pit":
			_is("%s has fallen out of the level" % who, not _named.has(who) and path[path.keys()[-1]][0].y > 20.0, true)
			continue
		_is("where %s ends" % who, path[path.keys()[-1]][0], Vector2(from.x, _scene.get("falls", from.y)), _scene.get("apart", 0.5))
		if _scene.has("apart"):
			_is("the height %s ends at" % who, path[path.keys()[-1]][0].y, _scene["falls"], 0.01)


# Bola Atomica each time, the electrons it leaves, and 1200
func _check_levels() -> void:
	var first: int = _level.world.ticks - _went.size() + 1
	var begins := _begins(3200)
	_is("how often he takes a level", begins.size(), _scene["levels"])
	var figure := {}
	var electrons := {}
	for i in begins.size():
		var t: int = begins[i]
		for n in range(t + 1, t + 81):
			figure[n] = 1
		for n in range(t + 71, begins[i + 1] + 70 if i + 1 < begins.size() else _level.world.ticks + 1):
			electrons[n] = i + 1
		_is("what he has left at level %d" % i, _went[t - first][1], 2000 - 1000 * i)
		_is("when he has control again", range(t, t + 110).find_custom(func(n: int) -> bool: return _went[n - first][2]), 100)
	_is("the ticks of the 8000", _helpers.get(FIGURE, {}), figure)
	_is("the ticks of the electrons", _helpers.get(ELECTRON, {}), electrons)
	if _scene.has("to"):
		var t: int = _begins(1200)[0] - first
		_is("where it puts him", _ended[t + 11], _scene["to"], 0.02)
		_is("the states after it", [_went[t + 15][0], _went[t + 16][0]], _scene["goes"])
		_is("where he ends", _ended[-1], _scene["ends"], 0.02)


# The level draws after the tick: the beam's picture
func _seen(p, tick: int) -> void:
	var shown: Array = _level._view.sprites_of(p)
	_is("the beam's pictures on tick %d" % tick, shown.size(), 1)
	if shown.size() == 1:
		var s: Sprite2D = shown[0]
		_is("its size", s.scale, Vector2(3 * p.facing, 1) * _level._view._scale, 0.001)
		_is("its place on the screen", s.position, _level._view.on_screen(p.pos.x, p.pos.y), 0.01)
		var at := s.get_index()
		_is("behind him", at < _level._view.sprites_of(_level.hero)[0].get_index(), true)
		if _named.has(BOLA):
			_is("before the other", at > _level._view.sprites_of(_named[BOLA])[0].get_index(), true)


func _check() -> void:
	if not _level.halts.is_empty():
		_wrong.append("halted: %s" % _level.halts[0])
	_is("what he lost", _losses[HERO].map(func(l: Array) -> int: return l[1]), _scene["hits"].get(HERO, []))
	if _scene.has("power"):
		_check_power()
	if _scene.has("slips"):
		_is("the edge went from under him", _slipped > 40.0, true)
		var after := _went.map(func(w: Array) -> int: return w[0])
		after = after.slice(after.find(1600))
		_is("the states", after.filter(func(n: int) -> bool: return n in [50, 51, 1600, 52]).reduce(func(all: Array, n: int) -> Array: return all if not all.is_empty() and all[-1] == n else all + [n], []), _scene["slips"])
	if _scene.has("rides"):
		_is("he landed on it", is_nan(_rides), false)
		_is("he stands on it", _level.hero.state_no, 0)
	var first := {}
	for who: String in _losses:
		if who == HERO:
			continue
		var hits: Array = _scene["hits"].get(who, [])
		if _move == "beam" and not hits.is_empty():
			var one: int = hits[1]
			hits = []
			hits.resize(47)
			hits.fill(one)
			_is("the ticks %s is hit on" % who, _losses[who].map(func(l: Array) -> int: return l[0] - _losses[who][0][0]), range(47))
		_is("what %s lost" % who, _losses[who].map(func(l: Array) -> int: return l[1]), hits)
		if not _losses[who].is_empty():
			first[_losses[who][0][0]] = true
	_is("the ticks of the first hits", first.size(), mini(_losses.keys().filter(func(who: String) -> bool: return who != HERO and _scene["hits"].has(who)).size(), 1))
	if not IDS.has(_move):
		_is("how many projectiles", _shots.size(), 0)
		return
	_is("the kinds of projectile", _shots.all(func(s: Array) -> bool: return s[1] == IDS[_move]), true)
	_is("the projectile's ticks", _shots.size(), AFTER[_move] if _move == "beam" or _scene["hits"].is_empty() else 1)


# With full power: the states he goes through, what he has left in the last of them that costs any, and that it comes back with control and not before
func _check_power() -> void:
	var states := []
	for i in _went.size():
		var state: int = _went[i][0]
		if state in _scene["states"] and (states.is_empty() or states[-1] != state):
			states.append(state)
		if i > 0:
			_is("his power in state %d, tick %d" % [state, i], _went[i][1] > _went[i - 1][1] and not _went[i - 1][2], false)
			if _went[i - 1][2] and state in [0, 20]:
				_is("his power with control, tick %d" % i, _went[i][1], 3000)
	_is("the states", states, _scene["states"])
	_is("he has control at the end", _went[-1][2], true)
	if _scene.has("pit"):
		_is("he ends on ground, and not where he began (%s)" % _ended[-1], _ended[-1].y <= 0.0 and _ended[-1].distance_to(_scene["at"]) > 50.0, true)
	if _scene.has("ends"):
		_is("where he ends", Vector2(_level.hero.pos.x, _level.hero.pos.y), _scene["ends"], 0.02)
	var in_state := _went.map(func(w: Array) -> int: return w[0])
	_is("what he has left", _went[in_state.rfind(_scene["states"][-1])][1], _scene["power"])
	var back := in_state.find(819)
	if _scene.has("lands"):
		var landed := _ended[in_state.find(52, back)]
		_is("where he lands (%s)" % landed, landed.x >= _scene["lands"][0] and landed.x <= _scene["lands"][1] and absf(landed.y - _scene["lands"][2]) < 0.01, true)
	if back >= 0:
		_is("he has control again within 60 ticks", _went.slice(back, back + 61).any(func(w: Array) -> bool: return w[2]), true)


func _is(what: String, got: Variant, want: Variant, by := 0.0) -> void:
	var good: bool = got == want
	if want is Array and want.size() == 2 and want[0] is Vector2: # a place, near enough, and a state
		good = got[0].distance_to(want[0]) <= 0.01 and got[1] == want[1]
	elif by > 0.0:
		good = got.distance_to(want) <= by if want is Vector2 else absf(got - want) <= by
	if not good:
		_wrong.append("%s is %s, not %s" % [what, got, want])


func _wait(ticks: int) -> void:
	for i in ticks:
		await physics_frame


func _middle(touch, label: String) -> Vector2:
	for b in touch._play:
		if b.label == label:
			return b.get_global_rect().get_center()
	return Vector2.INF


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
