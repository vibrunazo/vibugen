# Runs an entity's turn: its negative states, a waiting change of state, its current state, then its position. A port
# of IKEMEN GO's Char.actionRun, Char.changeState, Char.changeStateEx, Char.stateChange1, Char.stateChange2 and
# StateBytecode.init, as far as step 3 runs them (docs/port-map.md), under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). A branch not ported stops the run, by name.

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

const MAX_LOOP := 2500 # bytecode.go 15
static var change_state_nest := 0 # sys.changeStateNest


# Runs one of the entity's own negative states, if its character has it (c.gi().states[no]).
static func _run_negative(e: Entity, no: int) -> void:
	var entry: Array = e.char_data.states.get(no, [])
	if not entry.is_empty():
		entry[entry.size() - 1].call(e, e.char_data)


# Runs the current state (c.ss.sb.run): whether a ChangeState stopped it. A state the registry lacks is a common state,
# which comes with vibugen's own common states.
static func _run_current(e: Entity) -> bool:
	var entry: Array = e.state_owner.states.get(e.state_no, [])
	if entry.size() != 5:
		Unported.reached("state %d, which is not generated (a common state)" % e.state_no)
		return false
	return entry[4].call(e, e.state_owner)


# Char.actionRun (char.go 11922-12192). Not ported yet: the guard flag and the hard-coded keys, which need commands;
# state 5110's and 140's own transitions; landing in physics A; the animation's step; the get-hit values; the screen
# and depth bounds. A tick that would reach one stops the run.
static func action_run(e: Entity) -> void:
	if e.minus != 3 or e.disabled:
		return
	e.minus = -4
	_run_negative(e, -4)
	if not e.pause_bool:
		e.minus = -3
		if e.state_owner == e.char_data and e.player_type:
			_run_negative(e, -3)
		e.minus = -2
		if e.player_type:
			_run_negative(e, -2)
		e.minus = -1
		if e.state_owner == e.char_data and e.key_ctrl:
			_run_negative(e, -1)
		state_change_2(e)
		e.minus = 0
		_run_current(e)
	if e.ctrl:
		Unported.reached("actionRun: the guard flag and the hard-coded keys, which need commands")
	e.minus = -4
	_run_negative(e, -10)
	e.minus = 0
	if not e.pause_bool and e.changing_state:
		state_change_2(e)
		_run_current(e)
	if not e.pause_bool:
		if not e.hit_pause():
			if e.state_no == 5110 or e.state_no == 140:
				Unported.reached("actionRun: state %d's own transitions" % e.state_no)
			e.pos_update()
			if e.physics == "A":
				Unported.reached("actionRun: landing in physics A")
			e.set_facing(e.p1_facing)
			e.p1_facing = 0.0
			e.state_time += 1
			if e.move_contact_time > 0:
				e.move_contact_time += 1
	e.minus = 1


# Char.changeState (char.go 6758-6760) and Char.changeStateEx (char.go 6727-6756), with no anim and no ctrl given:
# ChangeState's other parameters are refused by the backend until they are ported.
static func change_state(e: Entity, no: int) -> void:
	if e.minus <= 0 and e.ctrl and e.world.round_state <= 2 and (e.state_type == "S" or e.state_type == "C"):
		Unported.reached("changeStateEx: the automatic turn")
	if state_change_1(e, no) and change_state_nest == 0 and e.minus == 0:
		while e.changing_state and change_state_nest < MAX_LOOP:
			state_change_2(e)
			change_state_nest += 1
			if not _run_current(e):
				break
		change_state_nest = 0


# Char.stateChange1 (char.go 6561-6676): the new state number, time 0, and the change waits for stateChange2. Not
# ported yet: a state owner of another localcoord, a change during a hit pause, a state the owner does not have.
static func state_change_1(e: Entity, no: int) -> bool:
	if change_state_nest >= MAX_LOOP:
		Unported.reached("stateChange1: a state machine stuck in a loop")
		return false
	e.prev_state_no = e.state_no
	e.state_no = maxi(0, no)
	e.state_time = 0
	e.persist_counters = [] # make([]int32, n): the interpreter grows it with zeros
	if 320.0 / e.state_owner.localcoord.x != e.local_scale:
		Unported.reached("stateChange1: a state owner of another localcoord")
	if e.hit_pause():
		Unported.reached("stateChange1: a change of state during a hit pause")
	if not e.state_owner.states.has(e.state_no):
		Unported.reached("stateChange1: state %d, which the state owner does not have" % e.state_no)
		return false
	e.changing_state = true
	return true


# Char.stateChange2 (char.go 6704-6725) and StateBytecode.init (bytecode.go 15527-15556): the state's type, move type
# and physics, then its Statedef. No explod and no sound exists in step 3 for the change to stop.
static func state_change_2(e: Entity) -> bool:
	if e.changing_state and not e.hit_pause():
		var entry: Array = e.state_owner.states[e.state_no]
		if entry[0] != "U":
			e.state_type = entry[0]
		if entry[1] != "U":
			e.move_type = entry[1]
		if entry[2] != "U":
			e.physics = entry[2]
		if e.move_type != "A":
			e.juggle = 0
		entry[3].call(e)
		e.changing_state = false
		return true
	return false
