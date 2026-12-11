# The world: it owns the tick (plan 7.1) and the entities it runs. Written for vibugen; tick, action, char_update and
# update_run_order are ports of IKEMEN GO's System.action, CharList.action, CharList.update and
# CharList.updateRunOrder, as far as step 3 runs them (docs/port-map.md), under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
class_name VibugenWorld
extends Node

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

var players: Array[Entity] = [] # IKEMEN GO's sys.chars[i][0], in player order
var helpers := {} # IKEMEN GO's sys.chars[i][1:], each player's helpers by player number; no controller adds one yet
var projectiles := {} # IKEMEN GO's sys.projs[i], each player's projectiles by player number; none is added yet
var run_order: Array[Entity] = [] # CharList.runOrder
var round_state := 0 # set by whoever runs the round: the round state's own steps are not ported yet
var enemy_near_changed := false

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
# per-frame update (charUpdate), then the next frame's tick (globalTick, 3180-3191), as tickNextFrame holds at normal
# speed. The rest of the tick is not ported yet: the round state's own steps, pauses, palette effects, collision
# (globalCollision, before globalTick), the camera, screen bounds and explods (docs/tick-spec.md section 2). A halted
# world runs none, and a tick that reaches a branch not ported ends at the next check: the rest of that entity's turn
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


# CharList.action (char.go 13376-13392). Whether the world halted in it.
func action() -> bool:
	update_run_order()
	command_update()
	if check_halt():
		return true
	# actionPrepare: not ported yet; no entity is held by a pause.
	for e in run_order:
		if e.pause_bool:
			Unported.acting = e
			Unported.reached("actionPrepare: a pause")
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
		if e.helper_index == 0 and (e.ctrl or round_state > 2) and e.state_no in [0, 11, 20, 52]:
			Unported.reached("commandUpdate: the automatic turn")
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
# tick in the run order. The stage's tick, projectiles' ticks and the match time are not ported yet.
func global_tick() -> void:
	for e in run_order:
		Unported.acting = e
		e.tick()
	Unported.acting = null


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
