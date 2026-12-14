# The world: it owns the tick (plan 7.1) and the entities it runs. Written for vibugen; tick, action, char_update and
# update_run_order are ports of IKEMEN GO's System.action, CharList.action, CharList.update and
# CharList.updateRunOrder, as far as step 3 runs them (docs/port-map.md), under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
class_name VibugenWorld
extends Node

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")

var players: Array[Entity] = [] # IKEMEN GO's sys.chars[i][0], in player order
var helpers := {} # IKEMEN GO's sys.chars[i][1:], each player's helpers by player number; no controller adds one yet
var projectiles := {} # IKEMEN GO's sys.projs[i], each player's projectiles by player number; none is added yet
var run_order: Array[Entity] = [] # CharList.runOrder
var round_state := 0 # set by whoever runs the round: the round state's own steps are not ported yet
var enemy_near_changed := false # CharList.enemyNearChanged: a player moved, so every entity's enemy lists are stale
# sys.gameWidth: the game's width, 240 times the fight's aspect, which under the pin is the stage's 4:3 (vibugen's
# stage, localcoord 320, 240: getFightAspect, system.go 585-603); read, and run on probe 39's stand friction
var game_width := 320.0
var match_time := 0 # sys.matchTime: counted in globalTick; GameTime adds the prematch time, 0 under the pin and replays
# sys.tmode and sys.numSimul, by side: the team mode (TM_Single 0, TM_Simul 1, TM_Turns 2, TM_Tag 3) and how many
# players a simul or tag side has, 2 as IKEMEN GO's System starts (system.go 196). The pin runs single against
# single, which nothing in the world changes, and which reads no numSimul
var team_mode := [0, 0]
var num_simul := [2, 2]
# sys.randseed: the generator's state, which IKEMEN GO seeds from the clock or a replay's seed; whoever runs the world
# sets it (the trace runner, from the seed tick's G line)
var randseed := 0
const IMAX := 2147483647 # IKEMEN GO's IMax
# The sounds played since whoever runs the world last emptied the list, in order: each [entity id, prefix, group,
# number, channel, freqmul], what Char.playSound is given (PlaySndParams). The audio is not ported
var sound_events: Array = []

# Random (common.go 30-37): the next state of the generator (Park and Miller's, by Schrage's method), which is also
# the draw. Each product stays inside int32 for any state, as in Go; integer division truncates toward zero in both.
func random() -> int:
	var w := randseed / 127773
	randseed = Support.i32((randseed - w * 127773) * 16807 - w * 2836)
	if randseed <= 0:
		randseed = Support.i32(randseed + IMAX - (1 if randseed == 0 else 0))
	return randseed


# Rand (common.go 43-45): a draw from min to max, both in. A range whose size wraps to 0 divides by zero, which panics
# in Go: a branch not ported (no character reaches it with constant bounds).
func rand(lo: int, hi: int) -> int:
	var size := Support.i32(hi - lo + 1)
	if size == 0:
		Unported.reached("Rand(%d, %d): a range of 2^32 values" % [lo, hi])
		return lo
	return Support.i32(lo + random() / Support.i32(IMAX / size + 1))


# RandI (common.go 51-63): Rand with its bounds in either order, and through 64 bits where their distance passes
# IMax (Go's uint32(x - y) > uint32(IMax): the distance wrapped negative)
func rand_i(x: int, y: int) -> int:
	if y < x:
		if Support.i32(x - y) < 0:
			return Support.i32(y + random() * (x - y) / IMAX)
		return rand(y, x)
	if Support.i32(y - x) < 0:
		return Support.i32(x + random() * (y - x) / IMAX)
	return rand(x, y)


## Emitted once, on the tick the world halts: where the runtime reached a branch it has not ported (core/unported.gd),
## with why and the world's tick it came on. The world runs no tick after it; a game may show the reason.
signal halted(reason: String, at_tick: int)

var ticks := 0 # the ticks this world has begun, the one it halted on included
var halt_reason := "" # why the world halted, and which entity was acting if one was; "" while it runs
var halt_tick := -1 # the tick it halted on: 0 when the stop came before its first tick


# The halt is vibugen's own (docs/vibugen-vs-ikemen.md): IKEMEN GO has every branch. Unported.reason is the process's,
# so a new world starts with none, and one world at a time halts by it.
func _init() -> void:
	Unported.clear()


func add_player(e: Entity) -> void:
	e.world = self
	players.append(e)
	run_order.append(e)
	helpers[e.player_no] = []
	projectiles[e.player_no] = []


# One tick of System.action (system.go 2794), the steps ported: every entity's actions (CharList.action), the
# per-frame update (charUpdate), collision while nothing attacks (globalCollision), then the next frame's tick
# (globalTick, 3180-3191), as tickNextFrame holds at normal speed. The rest of the tick is not ported yet: the round
# state's own steps, pauses, palette effects, the camera, screen bounds, player push and explods (docs/tick-spec.md
# section 2); player push has no stop, so a run IKEMEN GO pushes goes on unpushed (step 6 ports it). A
# halted world runs none, and a tick that reaches a branch not ported ends at the next check: the rest of that entity's turn
# runs, the rest of the tick does not.
func tick() -> void:
	if halt_reason != "":
		return
	ticks += 1
	if check_halt(): # a stop between ticks: in a draw, or in the code that set the world up
		return
	if action():
		return
	char_update()
	if check_halt():
		return
	global_collision()
	if check_halt():
		return
	global_tick()
	check_halt()


# Halts the world if the runtime has reached a branch it has not ported since the world began: records why and the
# tick, and emits halted, once. Whether the world is halted. The tick calls it; so may whoever sets a world up.
func check_halt() -> bool:
	if halt_reason != "":
		return true
	if Unported.reason == "":
		return false
	halt_reason = Unported.reason
	if Unported.acting_text != "":
		halt_reason += " (%s)" % Unported.acting_text
	halt_tick = ticks
	halted.emit(halt_reason, halt_tick)
	return true


# System.globalCollision (system.go 2677-2685), as far as a build can reach it: no projectile exists (the build refuses
# Projectile), and hit detection (CharList.collisionDetection) has nothing to do while no entity attacks. An entity in
# move type A attacks even with no HitDef active: IKEMEN GO's hit detection then puts an enemy within its hitdef's guard
# distance in guard distance (inguarddist, char.go 13451-13486), which the hard-coded keys and the guard flag read.
# Neither is ported (1c), so an entity in move type A stops the run here, where IKEMEN GO would detect.
func global_collision() -> void:
	for e in run_order:
		if e.move_type == "A" and not e.standby and not e.disabled:
			Unported.acting = e
			Unported.reached("hit detection: an entity in move type A, which may put an enemy in guard distance (1c)")
			Unported.acting = null
			return


# CharList.action (char.go 13376-13392). Whether the world halted in it.
func action() -> bool:
	update_run_order()
	command_update()
	if check_halt():
		return true
	for e in run_order:
		Unported.acting = e
		if e.pause_bool:
			Unported.reached("actionPrepare: a pause")
		StateRunner.action_prepare(e)
	Unported.acting = null
	if check_halt():
		return true
	var i := 0
	while i < run_order.size(): # by index: an entity added during the turns takes its turn too
		Unported.acting = run_order[i]
		StateRunner.action_run(run_order[i])
		Unported.acting = null
		if check_halt():
			return true
		i += 1
	# actionFinish: not ported yet; its KO check acts at life 0.
	for e in run_order:
		if e.life <= 0:
			Unported.acting = e
			Unported.reached("actionFinish: the KO check")
	Unported.acting = null
	return check_halt()


# CharList.commandUpdate (char.go 13236-13319), for the players: the keys each holds this tick, read by its commands.
# Not ported: the AI (its input and its cheat), helpers' own commands, and what stops the run here: a pause, the
# automatic turn, the buffers' reset after the round (inputWait), and buffering through a hitpause.
func command_update() -> void:
	for e in players:
		if e.disabled:
			continue
		Unported.acting = e
		if e.pause_bool:
			Unported.reached("commandUpdate: a pause")
		# the automatic turn: in state 52 only on its animation's last tick, for a MUGEN character
		if e.helper_index == 0 and (e.ctrl or round_state > 2) and (e.state_no in [0, 11, 20] or e.state_no == 52 and
				(e.anim_time() == 0 or not e.state_owner.mugen_character())):
			e.auto_turn()
		e.update_fb_flip()
		if e.commands == null:
			continue
		e.commands.input_update(e.input_held, e.fb_flip)
		if round_state > 2:
			Unported.reached("commandUpdate: the buffers' reset after the round (inputWait)")
		if e.hit_pause() and e.char_data.table.get("input.pauseonhitpause", 0.0) != 0:
			Unported.reached("commandUpdate: command buffering in a hitpause")
		e.commands.step()
	Unported.acting = null


# The part of CharList.update (char.go 13409) and Char.update (char.go 12314-12474) that the next tick reads: on each
# tick frame the old position takes the new one and the entity may act again (minus 3). Binding, hit offsets, targets
# and the KO echo, which update also handles, do not arise in step 3.
func char_update() -> void:
	for e in players:
		e.old_pos = e.pos
		e.minus = 3


# System.globalTick (system.go 3180-3191), its part for the players: CharList.tick (char.go 14216-14220), each entity's
# tick in the run order. The stage's tick and projectiles' ticks are not ported yet; then the match time counts.
func global_tick() -> void:
	for e in run_order:
		Unported.acting = e
		e.tick()
	Unported.acting = null
	match_time += 1


# CharList.enemyNear (char.go 14247-14340): the n-th nearest enemy of c, or null. With p2list, the list P2 and its
# triggers read, where an enemy behind counts 30 farther; without, enemynear's. Each entity's list is kept until a
# player moves (enemy_near_changed). z is off (the stage's zmin equals its zmax), so its distance is not ported.
func enemy_near(c: Entity, n: int, p2list: bool) -> Entity:
	if n < 0:
		return null
	if enemy_near_changed:
		for e in run_order:
			e.enemy_near_clear()
		enemy_near_changed = false
	var cache: Array[int] = c.p2_enemy_list if p2list else c.enemy_near_list
	if n < cache.size():
		return player_by_id(cache[n])
	var pairs := []
	for e in candidates(c, p2list):
		var dist_x := Support.f32(c.dist_x(e, c) * c.facing)
		var dist := dist_x
		if p2list and dist_x < 0:
			dist = Support.f32(dist - 30.0)
		pairs.append([e.id, dist])
	pairs.sort_custom(func(a: Array, b: Array) -> bool:
		if absf(a[1]) != absf(b[1]):
			return absf(a[1]) < absf(b[1])
		return a[0] < b[0])
	cache.clear()
	for p in pairs:
		cache.append(p[0])
	if n >= cache.size():
		return null
	return player_by_id(cache[n])


# The one candidates function (the damage contract's question): the entities c may take as an enemy, from
# CharList.enemyNear's loop: player-type entities that are c's enemies, for P2 those not in standby nor KO'd and out
# (SCF_over_ko: not ported, round flow sets it, step 7), for enemynear the players
func candidates(c: Entity, p2list: bool) -> Array[Entity]:
	var out: Array[Entity] = []
	for e in run_order:
		if e.player_type and Redirect.is_enemy_of(c, e):
			if p2list and not e.standby or not p2list and e.helper_index == 0:
				out.append(e)
	return out


# System.playerID (system.go 1646-1664): the player or helper with that id, or null; null too for a disabled one (and
# for one being destroyed, which nothing does yet: no controller destroys a helper)
func player_by_id(id: int) -> Entity:
	if id < 0:
		return null
	for e in run_order:
		if e.id == id:
			return null if e.disabled else e
	return null


# CharList.updateRunOrder (char.go 13322-13374)
func update_run_order() -> void:
	run_order.sort_custom(func(a: Entity, b: Entity) -> bool:
		var pa := _run_priority(a)
		var pb := _run_priority(b)
		if pa != pb:
			return pa > pb
		return a.id < b.id)
	for e in run_order:
		e.run_first = false
		e.run_last = false


static func _run_priority(e: Entity) -> int:
	if e.run_first and not e.run_last:
		return 100
	if e.run_last and not e.run_first:
		return -100
	if e.move_type == "A":
		return 5
	if e.helper_index == 0:
		return 4 if e.move_type == "I" else 3
	return 2 if e.move_type == "I" else 1
