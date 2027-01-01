# A state's blocks, run from IKEMEN GO's compiled form: StateBytecode.run and StateBlock.Run (bytecode.go 15558-15571,
# 4575-4732), for CNS states, whose blocks have no loop and no else (the frontend compiles CNS files only). A port of
# IKEMEN GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Exp = preload("res://vibugen_runtime/vm/exp.gd")
const Controllers = preload("res://vibugen_runtime/vm/controllers.gd")
const Coverage = preload("res://vibugen_runtime/vm/coverage.gd")

const MAX_INT32 := 2147483647


# StateBytecode.run (bytecode.go 15558-15571), with the state's persistence counters (ctrlsps). A negative state's
# counters belong to the player's compiled state (sys.cgi[pn].states): IKEMEN GO compiles a character once per player
# slot, and the state map hands out copies of one StateBytecode that share one slice, so a player and its helpers
# share them and another player does not. That is read, not run: ops has persistent 1 only. The current state's are the
# entity's (c.ss.sb's copy), which a change of state empties (state_runner.state_change_1): make([]int32, n) is n
# zeros, and run_state grows the array with zeros to the state's count.
static func run_state(e: Entity, _owner: CharData, state: Dictionary) -> bool:
	Exp.old_pow = state["old_pow"] # sys.workingState = sb
	Exp.pool = state["pool"]
	var ps: Array
	if state["no"] < 0:
		ps = state["counters"].get_or_add(e.player_no, [])
	else:
		ps = e.persist_counters
	if ps.size() < state["counter_count"]:
		var n := ps.size()
		ps.resize(state["counter_count"])
		for k in range(n, ps.size()):
			ps[k] = 0
	var changed := run_block(state["block"], e, ps)
	if not Exp.stack.is_empty():
		Unported.reached("StateBytecode.run: the stack is not empty after state %d" % state["no"])
		Exp.stack.clear()
	return changed


# StateBlock.Run (bytecode.go 4575-4732): the block's index kept as the current one (for a change of state it makes);
# for a MUGEN character (stWgi: the state owner's in a state's own code, the entity's own in a negative state), the
# block skipped in the hit pause in which a change of state began from a block of its index.
static func run_block(b: Dictionary, c: Entity, ps: Array) -> bool:
	var pi: int = b["persistent_index"]
	c.current_sctrl_index = pi
	if c.hit_state_change_idx >= 0 and pi == c.hit_state_change_idx and c.hit_pause() and \
			c.st_wgi().mugen_character():
		return false
	if c.hit_pause() and b["ignorehitpause"] < -1:
		return false
	if pi >= 0:
		if ps[pi] != MAX_INT32:
			ps[pi] -= 1
		if ps[pi] > 0:
			return false
	var trigger: PackedByteArray = b["trigger"]
	if Coverage.on and b["unit"] != "": # a test's coverage page: the controller whose trigger is evaluated here
		Coverage.file = b["file"]
		Coverage.evaluated[b["unit"]] = true
	if trigger.size() > 0 and not Exp.eval_b(trigger, c):
		return false
	if Coverage.on and b["unit"] != "" and b["children"].is_empty(): # Null, which has nothing to run
		Coverage.ran.get_or_add(b["unit"], c.world.match_time)
	for sc in b["children"]:
		if sc.has("children"): # a StateBlock
			if run_block(sc, c, ps):
				return true
		else:
			if not b["ctrls_ignorehitpause"] and c.hit_pause():
				continue
			if Coverage.on:
				Coverage.ran.get_or_add(b["unit"], c.world.match_time)
			if Controllers.run_controller(sc, c):
				return true
	if pi >= 0:
		ps[pi] = b["persistent"]
	return false
