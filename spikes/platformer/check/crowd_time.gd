# What the level's answers cost: the hero and 20 more Bolas walking to and fro on the floor and the ledges, a whole tick timed with the level's
# surroundings and with the fight's (twin.gd), in turns of 120 ticks, the median of each, and of it the time inside the surroundings' own calls.
# Prints the rays asked for in a tick too. With "electrons": the hero and one more, each at level 3 with his three electrons.
# Through the kit's scratch runner, with nothing else running.
extends SceneTree

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Twin = preload("res://check/twin.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const LEVEL_UP := 48 # a+b, Bola Atomica
const TURNS := 41
const TICKS := 120

var _level
var _more := 20


# Passes each call on, and times it
class Timed extends "res://vibugen_runtime/core/fight_environment.gd":
	var of
	var spent := {}

	func _add(what: String, start: int) -> void:
		spent[what] = spent.get(what, 0) + Time.get_ticks_usec() * 1000 - start

	func step_round(world) -> void:
		var t := Time.get_ticks_usec() * 1000
		of.step_round(world)
		_add("step", t)

	func moved(e) -> void:
		var t := Time.get_ticks_usec() * 1000
		of.moved(e)
		_add("moved", t)

	func bound(e) -> void:
		var t := Time.get_ticks_usec() * 1000
		of.bound(e)
		_add("bound", t)

	func turn(e) -> void:
		var t := Time.get_ticks_usec() * 1000
		of.turn(e)
		_add("turn", t)

	func enemies(e, all: Array, for_p2: bool) -> Array:
		var t := Time.get_ticks_usec() * 1000
		var some: Array = of.enemies(e, all, for_p2)
		_add("enemies", t)
		return some


func _initialize() -> void:
	if "electrons" in OS.get_cmdline_user_args():
		_more = 1
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.alone = true
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	var world = _level.world
	for n in _more:
		var e := Entity.new()
		e.char_data = _level._data
		e.state_owner = e.char_data
		e.constants = e.char_data.constants
		e.player_no = 1 + 2 * n # an odd number is an enemy
		e.team_side = 2
		e.local_scale = Support.f32(320.0 / e.char_data.localcoord.x)
		e.minus = 3
		e.commands = CommandList.new(InputBuffer.new())
		e.commands.add_rows(e.char_data.commands)
		world.add_player(e)
		_level.environment.by_key.append(1 + 2 * n)
	world.asked_palettes.resize(2 * _more)
	world.asked_palettes.fill(1)
	world.start_match()
	world.intro = 0
	if _more == 1:
		_level_up(world)
	var flat := Twin.new()
	var times := [[], []]
	var timed := [Timed.new(), Timed.new()]
	timed[0].of = _level.environment
	timed[1].of = flat
	var rays := 0
	for turn in TURNS * 2:
		world.environment = timed[turn % 2] if turn >= TURNS else [_level.environment, flat][turn % 2] # the first half without the clock
		for e in world.players:
			StateRunner.change_state(e, 0, 0, 1, e.char_data)
			e.vel = Vector3.ZERO
			if turn % 2 == 0:
				_level.environment.put(e, Vector2(-120 + 21 * world.players.find(e), -1 if 21 * world.players.find(e) < 220 or 21 * world.players.find(e) > 353 else -61))
			else:
				e.ground_y = 0.0
				e.set_pos_x(-120 + 21 * world.players.find(e), true)
				e.set_pos_y(0, true)
		var before: int = _level.environment.asked
		var start := Time.get_ticks_usec()
		for i in TICKS:
			for e in world.players:
				e.input_held = 8 if (i + 13 * world.players.find(e)) % 80 < 40 else 4
			world.frame()
		if turn < TURNS:
			times[turn % 2].append(float(Time.get_ticks_usec() - start) / TICKS)
		if turn % 2 == 0:
			rays += _level.environment.asked - before
		world.sound_events.clear()
	for t: Array in times:
		t.sort()
	print("CROWD %d Bolas and %d helpers, halted '%s': a tick %.0f us in the level, %.0f in the fight's surroundings; %.1f rays a tick" % [_more + 1, world.run_order.size() - _more - 1, world.halt_reason,
		times[0][times[0].size() / 2], times[1][times[1].size() / 2], float(rays) / TURNS / TICKS])
	for i in 2:
		var parts := PackedStringArray()
		var sum := 0.0
		var turns := (range(TURNS, 2 * TURNS).filter(func(t: int) -> bool: return t % 2 == i)).size()
		for what: String in timed[i].spent:
			var us: float = timed[i].spent[what] / 1000.0 / turns / TICKS
			sum += us
			parts.append("%s %.0f" % [what, us])
		print("  inside the %s's calls: %.0f us a tick, %.1f a Bola (%s)" % [["level", "fight"][i], sum, sum / (_more + 1), ", ".join(parts)])
	quit(0)
	return false


# Three times a+b with all his power, for each
func _level_up(world) -> void:
	for e in world.players:
		StateRunner.change_state(e, 0, 0, 1, e.char_data)
		_level.environment.put(e, Vector2(-120 + 60 * world.players.find(e), 0))
	for level in 3:
		for e in world.players:
			e.power = 3000
		for i in 130:
			for e in world.players:
				e.input_held = LEVEL_UP if i < 3 else 0
			world.frame()
