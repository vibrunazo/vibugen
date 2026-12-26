# Bola's own computer player (his var(55), which his var(56) turns on) in the level with nobody near: with nobody there at all, with one who stands idle
# 30,000 away and counts, and with one 200 away. Prints how many of 1,800 ticks he spends in which states. Through the kit's scratch runner.
extends SceneTree

const TICKS := 1800
const WHO := {"nobody": Vector2.INF, "one 30,000 away": Vector2(30000, 0), "one 200 away": Vector2(200, 0)}

var _level


func _initialize() -> void:
	var floor_there := StaticBody2D.new()
	floor_there.position = Vector2(90000, 30)
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = Vector2(3000, 60)
	floor_there.add_child(shape)
	root.add_child(floor_there)
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.still = true
	_level.start_other = Vector2(200, 0)
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	_level.environment.reach = Vector2(1e6, 1e6)
	_level.script_input = func(_t: int) -> int: return 0
	_level.environment.by_key.clear()
	for who: String in WHO:
		_level.alone = WHO[who] == Vector2.INF
		_level.start_other = WHO[who]
		_level._new_world()
		_level.halts.clear()
		_level.hero.vars[56] = 1
		var spent := {}
		var on := 0
		var far := 0.0
		var ran := 0
		while ran < TICKS and _level.halts.is_empty():
			_level._tick()
			ran += 1
			on += int(_level.hero.vars.get(55, 0) != 0)
			far = maxf(far, absf(_level.hero.pos.x))
			spent[_level.hero.state_no] = spent.get(_level.hero.state_no, 0) + 1
		_level._halt_wait = 0
		var states := spent.keys()
		states.sort_custom(func(a: int, b: int) -> bool: return spent[a] > spent[b])
		print("ITSELF %s: %d ticks, %d with it on, %d states, up to %.0f from the start; %s%s" % [who, ran, on, states.size(), far,
			", ".join(states.slice(0, 12).map(func(s: int) -> String: return "%d: %d" % [s, spent[s]])), " HALTED " + _level.halts[0] if not _level.halts.is_empty() else ""])
	quit(0)
	return false
