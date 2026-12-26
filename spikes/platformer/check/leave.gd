# What the runtime does as it is when a player is taken out of the world's lists by hand, or put in after the start (README.md, "Who
# leaves and who comes"). It has no way to do either. Prints a line for each question. Through the kit's scratch runner.
extends SceneTree

const Twin = preload("res://check/twin.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")

var _level
var _kept = []


func _initialize() -> void:
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.still = true
	_level.start_other = Vector2(40, 0)
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	_level.script_input = func(t: int) -> int: return 1 << 7 if t in [5, 6] else 0 # x, a punch that hits the other one
	# 1 and 2: P2, and the target
	_fresh(12)
	var hero = _level.hero
	_say("p2 before", hero.p2() == _level.world.players[1])
	_say("targets before", hero.num_target(-1))
	var gone := _take_out(false)
	_say("p2 after, in the level", hero.p2() == null)
	_ticks(60)
	_say("targets 60 ticks after", hero.num_target(-1))
	_say("freed", gone.get_ref() == null)
	# 3: a kept reference must show
	_fresh(12)
	gone = _take_out(true)
	_ticks(2)
	_say("freed, with one kept on purpose", gone.get_ref() == null)
	_kept.clear()
	# 4: effects
	_fresh(12)
	var hit = _level.world.players[1]
	hit.spawn_spark(2, "f", [0, -40], 1)
	_say("effects before", _level.world.explod_draw_order().size())
	hit = null
	_take_out(false)
	_say("effects after", _level.world.explod_draw_order().size())
	# 5: held in his state
	_fresh(3)
	hero = _level.hero
	var holder = _level.world.players[1]
	StateRunner.change_state(hero, 820, -1, 0, holder.char_data)
	StateRunner.state_change_2(hero)
	holder.targets.append(hero.id)
	hero.ghv.targeted_by = [[holder.id, 0]]
	hero.set_bind_to(holder)
	hero.set_bind_time(100)
	_ticks(5)
	_say("held", [hero.state_no, hero.bind_to_id == holder.id])
	holder = null
	_take_out(false)
	_ticks(2)
	_say("held, two ticks after", [hero.state_no, hero.bind_to_id])
	_say("the character of player 2", _level.world.char_data_of(1))
	# 6: in the fight's surroundings, nobody moving, with a third farther off
	_level.script_input = Callable()
	_fresh(1, true)
	_level.world.environment = Twin.new()
	_level.world.players[2].set_pos_x(120, true)
	_ticks(5)
	hero = _level.hero
	_say("p2 of three", hero.p2().player_no)
	_take_out(false)
	_say("p2 with the third there", hero.p2() == null)
	_level.world.enemy_near_changed = true
	_say("and once somebody moves", hero.p2().player_no)
	# 7: two who come after the start
	_fresh(5)
	for n in [2, 3]:
		_level.world.add_player(_bola(n))
	_say("ids", _level.world.players.map(func(e) -> int: return e.id))
	_say("life", _level.world.players.map(func(e) -> int: return e.life))
	_say("states", _level.world.players.map(func(e) -> int: return e.state_no))
	_ticks(3)
	_say("halted", _level.halts)
	quit(0)
	return false


func _fresh(ticks: int, third := false) -> void:
	_level._new_world()
	if third:
		_level.world.add_player(_bola(2))
		_level.world.start_match()
		_level.world.intro = 0
		for e in _level.world.players:
			StateRunner.change_state(e, 0, 0, 1, e.char_data)
			_level.environment.put(e, Vector2(40 * e.player_no, 0))
	_ticks(ticks)


func _bola(n: int):
	var e := Entity.new()
	e.char_data = _level._data
	e.state_owner = e.char_data
	e.constants = e.char_data.constants
	e.player_no = n
	e.team_side = 2
	e.local_scale = 1.0
	e.minus = 3
	e.commands = _level.CommandList.new(_level.InputBuffer.new())
	e.commands.add_rows(e.char_data.commands)
	return e


func _ticks(n: int) -> void:
	for i in n:
		_level._tick()
	_level._view.show_world() # it holds what it drew last


func _take_out(keep: bool) -> WeakRef:
	var world = _level.world
	var e = world.players[1]
	if keep:
		_kept.append(e)
	world.players.erase(e)
	world.run_order.erase(e)
	return weakref(e)


func _say(what: String, answer) -> void:
	print("LEAVE %s: %s" % [what, answer])
