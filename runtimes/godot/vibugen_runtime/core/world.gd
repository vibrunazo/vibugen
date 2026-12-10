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
var run_order: Array[Entity] = [] # CharList.runOrder
var round_state := 0 # set by whoever runs the round: the round state's own steps are not ported yet
var enemy_near_changed := false


func add_player(e: Entity) -> void:
	e.world = self
	players.append(e)
	run_order.append(e)


# One tick of System.action (system.go 2794), the steps step 3 runs: every entity's actions (CharList.action), then
# the per-frame update (charUpdate). The rest of the tick is not ported yet: the round state's own steps, pauses,
# palette effects, collision, the camera, screen bounds and explods (docs/tick-spec.md section 2).
func tick() -> void:
	action()
	char_update()


# CharList.action (char.go 13376-13392)
func action() -> void:
	update_run_order()
	# commandUpdate: not ported yet (the command matcher, step 5).
	# actionPrepare: not ported yet; no entity is held by a pause.
	for e in run_order:
		if e.pause_bool:
			Unported.stop("actionPrepare: a pause")
	var i := 0
	while i < run_order.size(): # by index: an entity added during the turns takes its turn too
		StateRunner.action_run(run_order[i])
		i += 1
	# actionFinish: not ported yet; its KO check acts at life 0.
	for e in run_order:
		if e.life <= 0:
			Unported.stop("actionFinish: the KO check")


# The part of CharList.update (char.go 13409) and Char.update (char.go 12314-12474) that the next tick reads: on each
# tick frame the old position takes the new one and the entity may act again (minus 3). Binding, hit offsets, targets
# and the KO echo, which update also handles, do not arise in step 3.
func char_update() -> void:
	for e in players:
		e.old_pos = e.pos
		e.minus = 3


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
