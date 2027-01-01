# Who joins a running world and who leaves it (World.join, World.leave), held against README.md ("Who leaves and who comes"). Bola throws, hits and holds; a third and
# a fourth come and go. Through the kit's scratch runner, by check/come_and_go.sh, which also looks for the refusals' own errors.
extends SceneTree

const Twin = preload("res://check/twin.gd")
const World = preload("res://vibugen_runtime/core/world.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Projectile = preload("res://vibugen_runtime/core/projectile.gd")
const HitDef = preload("res://vibugen_runtime/core/hit_def.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const StandIn = preload("res://level/bodies/stand_in.gd")
const L := 4
const A := 16
const X := 128
const SCENES := ["joins", "numbers", "no_number", "leaves", "last_hit", "last_throw", "held", "falling", "bound", "helper_hit", "helper_holds", "helper_victim", "helper_shot", "both_sides", "effects", "bound_effect", "inside", "keys", "power", "enemy", "again", "over", "forgets"]

var _level
var _wrong := PackedStringArray()
var _all := true


# Calls into the world from the middle of a tick, as a signal's receiver would
class Calls extends "res://check/twin.gd":
	var what: Callable

	func moved(e) -> void:
		if e.player_no == 0 and what.is_valid():
			var call := what
			what = Callable()
			call.call()


func _initialize() -> void:
	_level = load("res://level/level.tscn").instantiate()
	_level.empty = true
	_level.still = true
	_level.start_other = Vector2(60, 0)
	root.add_child(_level)


func _physics_process(_delta: float) -> bool:
	if _level.world == null:
		return false
	_level.set_physics_process(false)
	for named: String in SCENES:
		_wrong.clear()
		_level.halts.clear()
		_level.environment = _level.environment.get_script().new()
		_level.environment.space = _level.get_world_2d().direct_space_state
		_level.start_other = Vector2(60, 0)
		_level.script_input = func(_t: int) -> int: return 0
		_level._new_world()
		call("_" + named)
		if not _level.halts.is_empty():
			_wrong.append("halted: " + _level.halts[0])
		_level._halt_wait = 0
		Unported.clear()
		print("GO %s: %s" % [named, "as expected" if _wrong.is_empty() else "WRONG " + "; ".join(_wrong)])
		_all = _all and _wrong.is_empty()
	quit(int(not _all))
	return false


func _is(what: String, got, want) -> void:
	if got != want:
		_wrong.append("%s is %s, not %s" % [what, got, want])


func _ticks(n: int) -> void:
	for i in n:
		_level._tick()


func _until(of: Callable, most := 200) -> int:
	for i in most:
		if of.call():
			return i
		_level._tick()
	_wrong.append("it never came in %d ticks" % most)
	return most


func _other():
	return _level.world.players[1]


# A third Bola, or a stand-in's character, put at a place once he is in
func _third(at: Vector2, side := 2):
	var e = _level._bola()
	_is("it joins", _level.world.join(e, side), true)
	StateRunner.change_state(e, 0, 0, 1, e.char_data)
	_level.environment.put(e, at)
	return e


func _joins() -> void:
	_ticks(20)
	var world: World = _level.world
	_is("P2 before", _level.hero.p2(), _other())
	var e = _level._bola()
	e.power = 700 # whatever he brings, he begins as one who begins a match
	e.life = 3
	e.vars[0] = 5
	e.sysvars[0] = 5
	e.targets.append(56)
	_is("it joins", world.join(e, 2), true)
	_is("his number", e.player_no, 3)
	_is("his character's number", e.char_data.player_no, 3)
	_is("his states' owner", e.state_owner, e.char_data)
	_is("his side", e.team_side, 2)
	_is("his id", e.id, _other().id + 1)
	_is("his life", [e.life, e.life_max], [1000, 1000])
	_is("his power", e.power, 0)
	_is("his palette", e.pal_no, 3) # the hero's 1, the other's 2, then the next one free
	_is("his first state", [e.state_no, e.anim_no], [5900, 0])
	_is("a variable", e.vars.get(0, 0), 0)
	_is("a system variable", e.sysvars.get(0, 0), 0)
	_is("his targets", e.targets.size(), 0)
	StateRunner.change_state(e, 0, 0, 1, e.char_data)
	_level.environment.put(e, Vector2(-45, 0))
	_level.world.environment = Twin.new() # the level drops the lists by itself on every tick; the world has to on its own
	_is("P2, the nearer now", _level.hero.p2(), _other()) # behind him counts 30 more
	_is("EnemyNear", world.enemy_near(_level.hero, 0, false), e)
	_level.world.environment = _level.environment
	_level.environment.put(e, Vector2(-150, 0))
	e.input_held = 8
	var from: float = e.pos.x
	_ticks(3)
	_is("he walks", e.pos.x > from, true)


func _numbers() -> void:
	var world: World = _level.world
	var a = _third(Vector2(120, 0))
	var b = _third(Vector2(-120, 0), 1)
	var c = _third(Vector2(180, 0))
	_is("the numbers", [a.player_no, b.player_no, c.player_no], [3, 2, 5])
	_is("the sides", [a.team_side, b.team_side, c.team_side], [2, 1, 2])
	_is("the ids", [a.id, b.id, c.id], [58, 59, 60])
	_ticks(3)
	_is("the last one leaves", world.leave(c), true)
	_is("the first enemy leaves", world.leave(_other()), true)
	var d = _third(Vector2(180, 0))
	_is("a number and an id nobody had", [d.player_no, d.id], [7, 61])
	_is("a side there is not", world.join(_level._bola(), 3), false)
	_is("one who is here already", [world.join(a, 2), a.player_no], [false, 3])
	_is("the players", world.players.size(), 4)
	_is("EnemyNear", world.enemy_near(_level.hero, 0, false), a)
	var f = _level._bola() # the stage has starts for eight: the ninth is at 0 as he comes, and nothing has moved him
	world.join(f, 2)
	_is("the ninth", [f.player_no, f.pos.x], [9, 0.0])
	_is("EnemyNear with him", world.enemy_near(_level.hero, 0, false), f)
	StateRunner.change_state(f, 0, 0, 1, f.char_data)
	_ticks(3)


func _no_number() -> void: # at a match's start whoever adds a player gives the number: it must fit the side
	for pair: Array in [[2, 2, true], [1, 1, true], [2, 0, false], [3, 2, false]]:
		var world := World.new()
		world.stage = _level.world.stage
		var e = _level._bola()
		e.player_no = pair[0]
		e.team_side = pair[1]
		world.add_player(e)
		_is("number %d of side %d is refused" % [pair[0], pair[1]], Unported.reason != "", pair[2])
		_is("and is in the world", world.players.size(), int(not pair[2]))
		Unported.clear()
		world.free()


func _leaves() -> void:
	var world: World = _level.world
	var third = _third(Vector2(130, 0))
	_level.script_input = func(t: int) -> int: return A if t in [10, 11] else 0
	_until(func() -> bool: return _level.hero.num_target(-1) == 1)
	var other = _other()
	other.input_held = 0
	_is("P2 before", _level.hero.p2(), other)
	world.add_projectile(Projectile.new(third))
	world.add_projectile(Projectile.new(other))
	_is("it leaves", world.leave(other), true)
	_is("NumTarget at once", _level.hero.num_target(-1), 0)
	_is("P2 at once", _level.hero.p2(), third)
	_is("the players", [world.players.size(), world.run_order.size()], [2, 2])
	_is("his number's lists", [world.helpers.has(1), world.projectiles_of(1), world.projectiles_of(third.player_no)], [false, 0, 1])
	world.remove_projectiles(third)
	_is("his character", world.char_data_of(1), null)
	_is("again", world.leave(other), false)
	var gone: WeakRef = weakref(other)
	other = null
	_ticks(2)
	_level._view.show_world() # what was drawn last holds on to whom it drew
	_is("he is freed", gone.get_ref(), null)
	var kept: RefCounted = third
	gone = weakref(third)
	world.leave(third)
	third = null
	_ticks(2)
	_level._view.show_world()
	_is("one still held on to is not", gone.get_ref(), kept)
	_ticks(60)
	_is("the hero", _level.hero.state_no, 0)


# The other one kicks him, or throws him, and leaves on the tick of the hit
func _he_attacks(keys: int, state: int) -> void:
	_level.environment.by_key.append(1)
	_level.environment.put(_other(), Vector2(60, 0))
	_other().input_held = keys
	_until(func() -> bool: return not _other().targets.is_empty() if state < 0 else _level.hero.state_no == state)


func _ends(ticks := 300) -> void:
	_until(func() -> bool: return _level.hero.state_no == 0 and _level.hero.ctrl, ticks)
	_is("his states", _level.hero.state_owner, _level.hero.char_data)
	_ticks(5)


func _last_hit() -> void:
	_he_attacks(A, -1)
	_is("not taken yet", _level.hero.life, 1000)
	_level.world.leave(_other())
	_ticks(1)
	_is("the hit", _level.hero.life, 990)
	_is("his state", _level.hero.state_no in [5000, 5001, 5010], true)
	_ends()


func _last_throw() -> void: # into the leaver's state 820, which waits for what its thrower does, for ever once he is gone
	_he_attacks(L, 820)
	var data = _other().char_data
	_level.world.leave(_other())
	_ticks(300)
	_is("his state", [_level.hero.state_no, _level.hero.state_owner == data], [820, true])
	_is("whose state it is", _level.world.char_data_of(1), data)


func _held() -> void: # the same, later in the hold
	_he_attacks(L, 820)
	_other().input_held = 0
	_ticks(20)
	_level.world.leave(_other())
	_ticks(300)
	_is("his state", _level.hero.state_no, 820)


func _falling() -> void: # flung by five blows, he leaves in the middle of the flight, and it goes on through his state and the hero's own
	_he_attacks(L, 820)
	for i in 400:
		if _level.hero.state_no == 821:
			break
		_other().input_held = X if i % 6 < 2 else 0
		_level._tick()
	_is("flung", _level.hero.state_no, 821)
	_ticks(3)
	var data: WeakRef = weakref(_other().char_data)
	_level.world.leave(_other())
	_ticks(2)
	_is("he goes on in it", [_level.hero.state_no, _level.hero.state_owner == data.get_ref()], [821, true])
	_until(func() -> bool: return _level.hero.state_no == 5110, 100)
	_ends()
	_level._view.show_world()
	_is("the leaver's character is freed then", data.get_ref(), null)


func _bound() -> void: # and held by a bind as well: into his own fall
	_he_attacks(L, 820)
	_other().input_held = 0
	_level.hero.set_bind_to(_other())
	_level.hero.set_bind_time(100)
	_level.hero.bind_pos = Vector3(40, -20, NAN)
	_ticks(5)
	_is("held up", _level.hero.pos.y, -20.0)
	var id: int = _other().id
	_level.world.leave(_other())
	_is("his bind", [_level.hero.bind_to_id, _level.hero.bind_time], [-1, 0])
	_is("who has him", _level.hero.ghv.id_match(id), false)
	_is("his state", [_level.hero.state_no, _level.hero.state_owner == _level.hero.char_data], [5050, true])
	_ends()


# The other one's Demi, up to the tick its last helper hits the hero
func _demi() -> VibugenEntity:
	_other().power = 3000
	StateRunner.change_state(_other(), 3020)
	_until(func() -> bool: return _level.hero.state_no == 3021)
	var by: VibugenEntity = null
	for h: VibugenEntity in _level.world.helpers[1]:
		if h.has_target(_level.hero.id):
			by = h
	_is("whose hit it is", [by != null, _other().targets.size(), _level.world.helpers[1].size()], [true, 0, 4]) # the first has had its 50 ticks
	return by


func _helper_hit() -> void: # he leaves on that tick, and his helpers with him: the hero goes on in his state to its end
	var id: int = _demi().id
	var data = _other().char_data
	_level.world.leave(_other())
	_is("who is left", _level.world.run_order, [_level.hero])
	_is("who has him", _level.hero.ghv.id_match(id), false)
	_ticks(100)
	_is("he has risen in it", [_level.hero.state_no, _level.hero.state_owner == data, roundf(_level.hero.pos.y), _level.hero.life], [3021, true, -80.0, 1000])
	_ticks(1)
	_is("and is out of it", [_level.hero.state_owner == _level.hero.char_data, _level.hero.life], [true, 500])
	_ends()


func _helper_holds() -> void: # held to that helper by a bind as well: into his own fall, as `bound`
	var by := _demi()
	_level.hero.set_bind_to(by)
	_level.hero.set_bind_time(100)
	_level.world.leave(_other())
	_is("his bind", [_level.hero.bind_to_id, _level.hero.bind_time], [-1, 0])
	_is("his state", [_level.hero.state_no, _level.hero.state_owner == _level.hero.char_data], [5050, true])
	_ends()


# Apart, for a function keeps what its own lambdas have taken in until it ends
func _until_he_rises(victim) -> void:
	_until(func() -> bool: return victim.state_no == 3021)


# The hero's own Demi: whom it hit leaves as the helper that did is still there, and another once all are gone
func _helper_victim() -> void:
	for later in [false, true]:
		var victim = _third(Vector2(-60, 0)) if later else _other()
		_level.environment.put(_level.hero, Vector2(-120, 0))
		_level.environment.put(victim, Vector2(-60, 0))
		_level.hero.power = 3000
		StateRunner.change_state(_level.hero, 3020)
		_until_he_rises(victim)
		var chain: Array = _level.world.helpers[0]
		var by: VibugenEntity = chain[-1]
		_is("whose hit it is", [by.has_target(victim.id), _level.hero.targets.size(), chain.size()], [true, 0, 4])
		if later:
			_ticks(60)
			_is("up there with no helper left", [victim.state_no, roundf(victim.pos.y), chain.size()], [3021, -48.0, 0])
		var gone: WeakRef = weakref(victim)
		_is("he leaves", _level.world.leave(victim), true)
		victim = null
		if not later:
			_is("whom it has now", by.targets.size(), 0)
			_ticks(39)
			_is("it stays its time", [chain.size(), by.state_no], [1, 3022])
			_ticks(1)
			_is("and goes", chain.size(), 0)
		by = null # it keeps the enemies it found
		_ticks(30)
		_level._view.show_world()
		_is("he is freed", gone.get_ref(), null)
		_is("the hero", [_level.hero.state_no, _level.hero.ctrl, _level.hero.targets.size(), _level.world.run_order.size()], [0, true, 0, 1])


# One of his helpers fires from ground higher than his: from there, and his own. It outlives the helper, and goes with him
func _helper_shot() -> void:
	var by := _demi()
	var at := by.pos.y - by.ground_y
	by.ground_y = -48.0
	by.pos.y = by.ground_y + at
	_is("it fires", by.proj_begin(), true)
	var shot: Projectile = by.projectile
	shot.set_anim("", by.anim_no)
	shot.offset = Vector3(0, -30, 0)
	shot.remove_time = 200
	by.proj_end()
	_is("whose it is", [shot.owner, shot.hitdef.playerid], [_other(), _other().id])
	_is("where", [shot.ground_y, shot.pos.y - by.pos.y], [-48.0, -30.0])
	_until(func() -> bool: return _level.world.helpers[1].is_empty())
	_is("with no helper left", _level.world.projectiles, [shot])
	_level.world.leave(_other())
	_is("he has left", _level.world.projectiles, [])


# Bola's 1600 is for both sides, and his like for his own alone: README.md, "Whom a blow hits that is not for the other side alone"
func _both_sides() -> void:
	var all := [_level.hero, _other(), _third(Vector2(-140, 0))]
	for i in 2:
		_stand(all)
		StateRunner.change_state(all[i], 1600)
		_until(func() -> bool: return all[i].anim_no == 1647)
		_ticks(2)
		_is("1600 by %d" % i, all.map(func(e) -> int: return e.life), [[1000, 960, 960], [960, 1000, 960]][i])
		_stand(all)
		_is("it fires", all[i].proj_begin(), true)
		var shot: Projectile = all[i].projectile
		shot.set_anim("", 7016)
		shot.remove_time = 5
		shot.hitdef.attr = HitDef.ST_C | HitDef.AT_SP
		shot.hitdef.hitflag = HitDef.HF_H | HitDef.HF_L
		shot.hitdef.hitdamage = 40
		shot.hitdef.affectteam = -1
		all[i].proj_end()
		_ticks(2)
		_is("one for his own side by %d" % i, all.map(func(e) -> int: return e.life), [[1000, 1000, 1000], [1000, 1000, 960]][i])


func _stand(all: Array) -> void:
	_ticks(200)
	for i in all.size():
		_level.environment.put(all[i], Vector2([-60, 0, -140][i], 0))
		all[i].life = 1000
	_is("they stand", all.map(func(e) -> int: return e.state_no), [0, 0, 0])


func _effects() -> void:
	_other().spawn_spark(2, "f", [0, -40], 1)
	_level.hero.spawn_spark(2, "f", [0, -40], 1)
	var before: int = _level.world.explod_draw_order().size()
	_level.world.leave(_other())
	_is("effects", [before, _level.world.explod_draw_order().size()], [2, 1])
	_ticks(100)
	_is("the hero's own ends", _level.world.explod_draw_order().size(), 0)


func _bound_effect() -> void: # the hero's own, on the one who leaves: it stays where it was and ends by its own time
	_level.hero.spawn_spark(2, "f", [0, -40], 1)
	var effect = _level.hero.explods[0]
	effect.bind_id = _other().id
	effect.bind_time = -1
	effect.velocity = Vector3.ZERO
	_level.environment.put(_other(), Vector2(90, 0))
	_ticks(3)
	var at: Vector3 = effect.pos
	_is("it is on him", at.x, 90.0)
	_level.world.leave(_other())
	_ticks(3)
	_is("it stays", [effect.pos, _level.hero.explods.size()], [at, 1])
	_ticks(100)
	_is("it ends", _level.hero.explods.size(), 0)


func _inside() -> void:
	var world: World = _level.world
	var calls := Calls.new()
	world.environment = calls
	var said := []
	var guest = _level._bola()
	calls.what = func() -> void: said.append_array([world.leave(_other()), world.join(guest, 2)])
	_ticks(2)
	_is("both are refused", said, [false, false])
	_is("the players", [world.players.size(), world.run_order.size(), guest.world], [2, 2, null])
	_is("the hero is his P2 still", _level.hero.p2(), _other())
	_is("and between frames", [world.join(guest, 2), guest.player_no, world.leave(guest)], [true, 3, true])
	_is("one who has been here does not come again", [world.join(guest, 2), guest.player_no, guest.world, world.players.size()], [false, 3, null, 2])
	_is("another does", [_third(Vector2(120, 0)).player_no, world.players.size()], [5, 3])


func _keys() -> void: # one with commands of his own: everybody reads his keys by them too, until he is gone
	var world: World = _level.world
	var e = _level._bola()
	e.char_data = e.char_data.for_player(-1)
	e.char_data.commands = e.char_data.commands.slice(0, 3)
	e.state_owner = e.char_data
	world.join(e, 2)
	StateRunner.change_state(e, 0, 0, 1, e.char_data)
	_is("the hero's list for him", _level.hero.others_commands.keys(), [3])
	_is("his for the two", e.others_commands.keys(), [0, 1])
	_ticks(2)
	world.leave(e)
	_is("and after", [_level.hero.others_commands.keys(), _other().others_commands.keys()], [[], []])
	_ticks(2)


func _power() -> void:
	var world: World = _level.world
	var third = _third(Vector2(130, 0))
	_is("the level's own rule", world.power_share, false)
	var other_world := World.new()
	_is("a world shares unless it is told not to", other_world.power_share, true)
	other_world.free()
	third.set_power(0)
	_other().power_add(100)
	third.power_add(300)
	_is("each his own", [_other().get_power(), third.get_power(), _other().power, third.power], [100, 300, 100, 300])
	world.power_share = true
	third.power_add(50)
	_is("the side's first holds it", [_other().get_power(), third.get_power(), third.power], [150, 150, 300])
	world.leave(_other())
	third.power_add(50)
	_is("without him it stops by name", Unported.reason.begins_with("powerOwner: no player in slot 1"), true)


func _enemy() -> void: # Enemy(0) asks the level, as EnemyNear does; the fight's answer is every one, in player order
	var third = _third(Vector2(130, 0))
	_other().life = 0
	_ticks(1)
	_is("in the level", [Redirect.enemy(_level.hero, 0), Redirect.enemy(_level.hero, 1)], [third, null])
	_level.world.environment = Twin.new()
	_is("in a fight", [Redirect.enemy(_level.hero, 0), Redirect.enemy(_level.hero, 1), Redirect.enemy(_level.hero, 2)], [_other(), third, null])


func _again() -> void: # two hundred come and go: nothing of them stays
	_ticks(30)
	var before := 0
	for i in 200:
		var e = _third(Vector2(120, 0))
		_ticks(3)
		_level.environment.forget(e) # what the level itself keeps of him is the level's to drop
		_level.world.leave(e)
		e = null
		if i == 9:
			before = int(Performance.get_monitor(Performance.OBJECT_COUNT))
	_is("more objects", int(Performance.get_monitor(Performance.OBJECT_COUNT)) - before, 0)
	_is("the last id", _level.world.last_id, 257)


func _over() -> void: # the level's own rule: each thing that keeps one who is dead, alone
	var e = _other()
	var hero = _level.hero
	e.life = 0
	_until(func() -> bool: return e.state_no == 5150)
	_ticks(59)
	_is("he has lain for 60 ticks", [e.state_time, _level._is_over(e)], [60, false])
	e.state_time = 61
	_is("for 61", _level._is_over(e), true)
	e.state_no = 5110
	_is("in another state", _level._is_over(e), false)
	e.state_no = 5150
	e.ko = false
	_is("alive", _level._is_over(e), false)
	e.ko = true
	e.spawn_spark(2, "f", [0, -40], 1)
	_is("with an effect", _level._is_over(e), false)
	e.explods.clear()
	_level.world.add_projectile(Projectile.new(e))
	_is("with a projectile", _level._is_over(e), false)
	_level.world.remove_projectiles(e)
	hero.bind_to_id = e.id
	_is("with one bound to him", _level._is_over(e), false)
	hero.bind_to_id = -1
	hero.state_owner = e.char_data
	_is("with one in his states", _level._is_over(e), false)
	hero.state_owner = hero.char_data
	_is("and without", _level._is_over(e), true)


func _forgets() -> void: # what the level and its drawing and sounds keep of one who goes
	_level._view.show_world()
	var kept := func() -> Array: return [_level.environment._places.size(), _level._view._remap.has(1), _level._sounds._places.has(1)]
	_other().life = 0
	_until(func() -> bool: return _level._sounds._places.has(1))
	_is("while he is there", kept.call(), [2, true, true])
	_until(func() -> bool: return _level.world.players.size() == 1, 300)
	_level._view.show_world()
	_ticks(170) # his cry has ended, and nobody else has come yet
	_is("once he is gone", kept.call(), [1, false, false])
	_until(func() -> bool: return _level.world.players.size() == 2)
	_is("the next one's place", [_other().player_no, _other().pos.x], [3, 60.0])
	_other().life = 0
	_until(func() -> bool: return _level._sounds._places.has(3))
	_level._go(_other()) # at once, in the middle of his cry: it is heard to its end
	_ticks(5)
	_is("his cry goes on", _level._sounds.sounding(3).size() > 0, true)
	_ticks(170)
	_is("and ends", _level._sounds._places.has(3), false)
	var players: int = _level._sounds.get_children().filter(func(n: Node) -> bool: return not n.is_queued_for_deletion()).size()
	_is("and its players are freed", players, _level._sounds._places.values().reduce(func(n: int, of: Array) -> int: return n + of.size(), 0))
	_until(func() -> bool: return _level.world.players.size() == 2)
	_level._new_world() # with one there who had come in: his id is one that nobody has when it begins
	_is("the level begins again", _level.environment._places.keys(), _level.world.players.map(func(e) -> int: return e.id))
	_level._view.show_world()
	_level._view.begin(_level.world)
	_is("a new match's palettes are made anew", _level._view._remap.size(), 0)
