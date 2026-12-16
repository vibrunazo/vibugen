# Runs an entity's turn: its negative states, a waiting change of state, its current state, then its position. A port
# of IKEMEN GO's Char.actionRun, Char.changeState, Char.changeStateEx, Char.stateChange1, Char.stateChange2 and
# StateBytecode.init, as far as step 3 runs them (docs/port-map.md), under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). A branch not ported stops the run, by name.

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

const MAX_LOOP := 2500 # bytecode.go 15
const MAX_INT32 := 2147483647
static var change_state_nest := 0 # sys.changeStateNest


# StateBlock.Run's persistence (bytecode.go 4602-4610, 4728-4730), for a block of the generated forms: its counter
# counts down first, unless it holds MaxInt32 (persistent 0, once each entry into the state), and the block may run once
# it is at 0 or less. The block's controller sets the counter to its persistence after it ran (the generated code).
# IKEMEN GO's counter is an int32 that would wrap after 2^31 runs of a block whose trigger stays false; this one does
# not.
static func persist(counters: Array, i: int) -> bool:
	if counters[i] != MAX_INT32:
		counters[i] -= 1
	return counters[i] <= 0


# The current state's persistence counters (c.ss.sb's ctrlsps), grown with zeros to n: a change of state empties them
# (state_change_1). A negative state needs none: IKEMEN GO's compiler reads persistent only in a state numbered 0 or
# more (compiler.go 6893), so every controller of a negative state has persistence 1.
static func counters(e: Entity, n: int) -> Array:
	var a := e.persist_counters
	var k := a.size()
	if k < n:
		a.resize(n)
		for i in range(k, n):
			a[i] = 0
	return a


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


# Char.actionPrepare (char.go 11717-11835), for an entity a pause does not hold (the world stops on a pause): the
# hard-coded keys, then the air jumps' count. Not ported: AssertSpecial's flags that switch keys off, other than
# nowalk (never set), the AI's keys, and the rest of actionPrepare (the per-tick flags, the HitBy, HitOverride and
# shader timers, the pause move times), which no ported controller sets yet.
static func action_prepare(e: Entity) -> void:
	if e.minus != 3 or e.disabled:
		return
	if e.key_ctrl and e.commands != null and e.helper_index == 0:
		var b := e.commands.buffer
		if e.ctrl:
			if e.guard_flag and e.in_guard_dist and not e.in_guard_state() and e.state_type != "L" and b.b_buf > 0:
				Unported.reached("actionPrepare: the guard start (state 120), which needs an attack in guard distance")
			elif e.state_type == "S" and b.u_buf > 0 and not (e.world.intro < 0 and e.world.intro > -e.world.over_waittime):
				# no jump between the round's end and round state 4 (char.go 11747; AssertSpecial's postroundinput,
				# which would allow it, is not ported)
				if e.state_no != 40:
					change_state(e, 40)
			elif e.state_type == "A" and b.u_buf == 1 and \
					e.pos.y <= -float(e.char_data.constants["movement.airjump.height"]) and \
					e.air_jump_count < int(e.char_data.constants["movement.airjump.num"]):
				if e.state_no != 45 or e.state_time > 0:
					e.air_jump_count += 1
					change_state(e, 45)
			elif e.state_type == "S" and b.d_buf > 0:
				if e.state_no != 10:
					if e.state_no != 100:
						e.vel.x = 0.0
					change_state(e, 10)
			elif e.state_type == "C" and b.d_buf <= 0:
				if e.state_no != 12:
					change_state(e, 12)
			elif not e.no_walk and e.state_type == "S" and ((b.f_buf > 0) != (not e.in_guard_dist and b.b_buf > 0)):
				if e.state_no != 20: # prevNoStandGuard is AssertSpecial's nostandguard, never set
					change_state(e, 20)
		if e.state_no == 20 and (b.b_buf > 0) == (b.f_buf > 0):
			change_state(e, 0)
	if e.state_type != "A":
		e.air_jump_count = 0
	# the special flags' reset (char.go 11787-11793), unless in hitpause: of those ported, PosFreeze's, Width's two, and
	# the bounds' and the camera's and the push's, which are set again: the stage bound, and for a player alive, or not in state
	# 5150, or with no partner, the screen bound and the camera's tracking in x and y; for a player alive or with no
	# partner in round states 1 to 3, the push (char.go 11794-11796); and the push's priority and team
	if not e.hit_pause():
		e.pos_freeze = false
		e.width_set = false
		e.width_edge_set = false
		e.stage_bound = true
		e.screen_bound = false
		e.move_camera_x = false
		e.move_camera_y = false
		e.player_push = false
		if e.player_type and (e.alive() or e.state_no != 5150 or e.num_partner() == 0):
			e.screen_bound = true
			e.move_camera_x = true
			e.move_camera_y = true
		if e.player_type and e.world.round_state() > 0 and e.world.round_state() < 4 and \
				(e.alive() or e.num_partner() == 0):
			e.player_push = true
		e.push_priority = 0 # char.go 11798-11800
		e.push_affect_team = 1
		for hb in e.hitby: # the HitBy timers (char.go 11801-11810)
			if hb[1] > 0:
				hb[1] -= 1
				if hb[1] == 0:
					hb.assign([0, 0, false, 0, 0, false])
	# AssertSpecial's flags (char.go 11847-11861), reset in hitpause too unless the working state's character (its own
	# in actionPrepare, stWgi with minus 3) is from before MUGEN 1.0
	if not e.char_data.before_mugen_1() or not e.hit_pause():
		e.no_walk = false
		e.no_auto_turn = false
	# the unhittable timer (char.go 11911-11914), in hitpause too; dropTargets after it has no target to drop until a
	# hit adds one, which stops the run first (target lists)
	if e.unhittable_time > 0:
		e.unhittable_time -= 1


# Char.actionRun (char.go 11922-12192). Not ported yet: state 5110's and 140's own transitions; the animation frame it
# commits for hit detection (updateCurFrame), which collisions read; the get-hit values; the screen and depth bounds. A
# tick that would reach one stops the run.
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
	# the guard flag (char.go 11959-11967): with control (or in state 52) and move type I, or guarding, back held, in a
	# state type that may guard (AssertSpecial's autoguard and no-guard flags are not ported: never set)
	e.guard_flag = false
	if ((e.ctrl or e.state_no == 52) and e.move_type == "I" or e.in_guard_state()) and e.commands != null and \
			e.commands.buffer.b_buf > 0 and e.state_type in ["S", "C", "A"]:
		e.guard_flag = true
	if not e.pause_bool and e.key_ctrl and e.commands != null and e.ctrl and e.helper_index == 0:
		if e.in_guard_dist and e.guard_flag and not e.in_guard_state() and e.commands.buffer.b_buf > 0:
			Unported.reached("actionRun: the guard start (state 120), which needs an attack in guard distance")
	e.minus = -4
	_run_negative(e, -10)
	e.minus = 0
	if not e.pause_bool and e.changing_state:
		state_change_2(e)
		_run_current(e)
	e.reset_size()
	if not e.pause_bool:
		if not e.hit_pause():
			if e.state_no == 5110 or e.state_no == 140:
				Unported.reached("actionRun: state %d's own transitions" % e.state_no)
			e.pos_update()
			# the landing (char.go 12031-12036): falling at or past the ground (no ground level, no platform: 0)
			if e.physics == "A" and e.vel.y > 0 and e.pos.y >= 0 and e.state_no != 105:
				change_state(e, 52)
			e.set_facing(e.p1_facing)
			e.p1_facing = 0.0
			e.state_time += 1
			if e.move_contact_time > 0:
				e.move_contact_time += 1
		if not e.hit_pause(): # char.go 12051-12055: the frame collisions read (the ground level's reset not ported)
			e.update_cur_frame()
		# the get-hit values' block (char.go 12056-12106): no damage is held until the hit's result; outside a hitpause,
		# in move type H the shake time counts down (the guarded counts and the fall time need a hit's result: not kept),
		# and out of it the entity is no longer being hit (hittmp back to 0)
		if not e.hit_pause():
			if e.move_type == "H":
				if e.ghv_hitshaketime > 0:
					e.ghv_hitshaketime -= 1
			elif e.hit_tmp > 0:
				e.hit_tmp = 0
	e.x_screen_bound() # char.go 12170; zDepthBound does nothing with z off (the stage's topbound equals its botbound)
	e.act_tmp = -2 * int(e.pause_bool) + int(not e.pause_bool and not e.hit_pause()) - int(e.hit_pause())
	e.minus = 1


# Char.changeState (char.go 6758-6760), Char.selfState (6762-6770) and Char.changeStateEx (6727-6756): anim -1
# changes no animation, ctrl below 0 leaves control as it is; owner is whose states the change goes into, null for
# the state owner's own (changeState's ss.sb.playerNo), the entity's own character for SelfState with no readplayerid.
# A MUGEN character with control, standing or crouching, turns to face P2 first (AssertSpecial's nofacep2 is not
# ported).
static func change_state(e: Entity, no: int, anim := -1, ctrl := -1, owner: CharData = null) -> void:
	if e.minus <= 0 and e.ctrl and e.world.round_state() <= 2 and e.state_owner.mugen_character() and \
			(e.state_type == "S" or e.state_type == "C"):
		e.auto_turn()
	if anim != -1:
		e.change_anim(anim)
	if ctrl >= 0:
		e.ctrl = ctrl != 0
	if state_change_1(e, no, owner) and change_state_nest == 0 and e.minus == 0:
		while e.changing_state and change_state_nest < MAX_LOOP:
			state_change_2(e)
			change_state_nest += 1
			if not _run_current(e):
				break
		change_state_nest = 0


# Char.stateChange1 (char.go 6561-6676): the new state number, time 0, the states of owner (sys.cgi[pn]; null: the
# state owner's), and the change waits for stateChange2. Not ported yet: a state owner of another localcoord, a change
# during a hit pause, a state the owner does not have.
static func state_change_1(e: Entity, no: int, owner: CharData = null) -> bool:
	if change_state_nest >= MAX_LOOP:
		Unported.reached("stateChange1: a state machine stuck in a loop")
		return false
	e.prev_state_no = e.state_no
	e.state_no = maxi(0, no)
	e.state_time = 0
	if owner != null:
		e.state_owner = owner
	if e.state_owner.left_out.has(e.state_no): # a comparison's build that left this state's units out (CharData)
		Unported.reached("state %d of %s, entered, whose build left out what it does not port: %s" % [e.state_no,
			e.state_owner.name, e.state_owner.left_out[e.state_no]])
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
