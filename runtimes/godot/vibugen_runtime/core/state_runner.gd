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
	if entry.size() < 5:
		Unported.reached("state %d, which is not generated (a common state)" % e.state_no)
		return false
	return entry[4].call(e, e.state_owner)


# Char.actionPrepare (char.go 11717-11920): whether a pause holds the entity this tick: a super pause while one runs, else a
# pause, unless it has a move time of that kind left; what one that is not held prepares; then what counts down in a
# pause too. That it was held a tick ago with a move time is kept for PauseTime, IKEMEN GO's own trigger, which only the trace reads
static func action_prepare(e: Entity) -> void:
	if e.minus != 3 or e.destroyed or e.disabled:
		return
	if e.fresh: # a helper on the tick it is made
		e.pause_bool = false
	elif e.world.super_time > 0:
		e.pause_bool = e.super_move_time == 0
	else:
		e.pause_bool = e.world.pause_time > 0 and e.pause_move_time == 0
	e.prev_super_move_time = e.super_move_time
	e.prev_pause_move_time = e.pause_move_time
	e.act_tmp = -2 if e.pause_bool else 0
	if not e.pause_bool:
		_prepare_turn(e)
	if e.ignore_darken_time > 0:
		e.ignore_darken_time -= 1
	if e.unhittable_time > 0:
		e.unhittable_time -= 1
	e.drop_targets()


# actionPrepare's part for one that no pause holds (char.go 11738-11902): the hard-coded keys, the air jumps' count, the
# per-tick flags, the HitBy and HitOverride timers, its move time, the offset and AssertSpecial's flags. Not ported: AssertSpecial's flags that
# switch keys off, other than nowalk (refused, so never set), the AI's keys, and the shader's timer.
static func _prepare_turn(e: Entity) -> void:
	if e.key_ctrl and e.commands != null:
		var b := e.commands.buffer
		if e.ctrl:
			if e.guard_flag and e.in_guard_dist and not e.in_guard_state() and e.state_type != "L" and b.b_buf > 0:
				change_state(e, 120)
			elif e.state_type == "S" and b.u_buf > 0 and not (e.world.intro < 0 and e.world.intro > -e.world.over_waittime):
				# no jump between the round's end and round state 4 (char.go 11747; AssertSpecial's postroundinput,
				# which would allow it, is not ported)
				if e.state_no != 40:
					change_state(e, 40)
			elif e.state_type == "A" and b.u_buf == 1 and \
					e.pos.y - e.ground_y <= -float(e.char_data.constants["movement.airjump.height"]) and \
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
			elif not e.no_walk and e.state_type == "S" and ((b.f_buf > 0) !=
					((not e.in_guard_dist or e.prev_no_stand_guard) and b.b_buf > 0)):
				if e.state_no != 20:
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
		for ho in e.hover: # the HitOverride timers (char.go 11811-11820)
			if ho[2] > 0:
				ho[2] -= 1
				if ho[2] == 0:
					ho.assign([0, -1, 0, false])
		# the move time of the pause that runs (char.go 11826-11833): it waits for the end of a hit pause
		if e.world.super_time > 0:
			if e.super_move_time > 0:
				e.super_move_time -= 1
		elif e.world.pause_time > 0 and e.pause_move_time > 0:
			e.pause_move_time -= 1
	e.prev_no_stand_guard = e.no_stand_guard # char.go 11843-11846, in hitpause too
	# The offset and AssertSpecial's flags (char.go 11847-11861), reset in hitpause too unless the working state's
	# character (its own in actionPrepare, stWgi with minus 3) is from before MUGEN 1.0
	if not e.char_data.before_mugen_1() or not e.hit_pause():
		e.offset = Vector2.ZERO
		e.no_walk = false
		e.no_auto_turn = false
		e.no_stand_guard = false
		e.no_crouch_guard = false
		e.no_air_guard = false
		e.unguardable = false
		e.no_juggle_check = false
		e.invisible = false
		e.angle_draw = false # and what AngleDraw and Trans gave the picture, but for its angle
		e.angle_draw_scale = Vector2.ONE
		e.trans = "default"
		e.alpha = Vector2i(255, 0)


# Char.actionRun (char.go 11922-12192). What is not ported is said where it would be.
static func action_run(e: Entity) -> void:
	if e.minus != 3 or e.destroyed or e.disabled:
		return
	e.minus = -4
	if not e.hit_pause():
		e.gethit_x_accel()
	_run_negative(e, -4)
	if not e.pause_bool:
		e.minus = -3
		if e.state_owner == e.char_data and (e.player_type or e.runs_minus_3):
			_run_negative(e, -3)
		e.minus = -2
		if e.player_type or e.runs_minus_2:
			_run_negative(e, -2)
		e.minus = -1
		if e.state_owner == e.char_data and e.key_ctrl:
			_run_negative(e, -1)
		state_change_2(e)
		e.minus = 0
		_run_current(e)
	# the guard flag (char.go 11960-11969): with control (or in state 52) and move type I, or guarding, back held, in a
	# state type that may guard and whose no-guard flag is not asserted. Not in guard distance alone: a player walking back
	# guards a hit that comes before the guard starts. AssertSpecial's autoguard is IKEMEN GO's own, refused
	e.guard_flag = false
	if ((e.ctrl or e.state_no == 52) and e.move_type == "I" or e.in_guard_state()) and e.commands != null and \
			e.commands.buffer.b_buf > 0 and (e.state_type == "S" and not e.no_stand_guard or
			e.state_type == "C" and not e.no_crouch_guard or e.state_type == "A" and not e.no_air_guard):
		e.guard_flag = true
	if not e.pause_bool and e.key_ctrl and e.commands != null and e.ctrl:
		if e.in_guard_dist and e.guard_flag and not e.in_guard_state() and e.commands.buffer.b_buf > 0:
			change_state(e, 120)
	e.minus = -4
	_run_negative(e, -10)
	if not e.hit_pause():
		e.slide_dust()
	e.minus = 0
	if not e.pause_bool and e.changing_state:
		state_change_2(e)
		_run_current(e)
	e.reset_size()
	if not e.pause_bool:
		if not e.hit_pause():
			# getting up (12020-12023): at least a tick in 5110, the down recovery time over, alive (AssertSpecial's
			# nogetupfromliedown is refused)
			if e.state_no == 5110 and e.state_time >= 1 and e.ghv.down_recovertime <= 0 and e.alive():
				change_state(e, 5120)
			# the guard's end (12024-12028): state 140 as old as its animation is long (an endless one is -1 long: at once),
			# to standing, crouching or falling
			while e.state_no == 140 and (e.anim == null or e.state_time >= e.anim.total_time):
				change_state(e, 11 if e.state_type == "C" else 51 if e.state_type == "A" else 0)
			e.pos_update()
			e.world.environment.moved(e)
			# the landing (char.go 12031-12036): falling at or past the ground
			if e.physics == "A" and e.vel.y > 0 and e.pos.y >= e.ground_y and e.state_no != 105:
				change_state(e, 52)
			e.set_facing(e.p1_facing)
			e.p1_facing = 0.0
			e.state_time += 1
			if e.move_contact_time > 0:
				e.move_contact_time += 1
		if not e.hit_pause(): # char.go 12051-12055: the frame collisions read (the ground level's reset not ported)
			e.update_cur_frame()
		# the get-hit values (char.go 12056-12152): the held damage taken in move type H (KeepState is refused, so not
		# kept); red life, dizzy points and guard points are IKEMEN GO's own, read by nothing a character may use, so
		# dropped; then, outside a hitpause, in move type H the shake time counts down (a guard's counts are reset; the
		# fall's time needs a fall), and out of it the values a hit left are cleared (Dizzy is IKEMEN GO's own, never
		# set); the hit time counts down once the shake is over; an IKEMEN GO character's juggle points go outside an
		# attack; the down recovery time counted in 5110. After it, in a hit pause too, the projectiles' contact time
		# (a helper that owns none would not count it) and the count for the dust
		if e.ghv.damage != 0:
			if e.move_type == "H":
				e.life_add(-float(e.ghv.damage), true, true)
			e.ghv.damage = 0
		e.ghv.redlife = 0
		e.ghv.dizzypoints = 0
		e.ghv.guardpoints = 0
		e.ghv.hitdamage = 0
		e.ghv.guarddamage = 0
		e.ghv.hitpower = 0
		e.ghv.guardpower = 0
		e.ghv.keepstate = false
		if not e.hit_pause():
			if e.move_type == "H":
				if e.ghv.guarded:
					e.received_hits = 0
				if e.ghv.hitshaketime > 0:
					e.ghv.hitshaketime -= 1
				if e.ghv.fallflag:
					e.fall_time += 1
			else:
				if e.hit_tmp > 0:
					e.hit_tmp = 0
				e.ghv.hitshaketime = 0
				e.super_defense_mul = 1.0
				e.fall_defense_mul = 1.0
				e.ghv.fallflag = false
				e.ghv.fallcount = 0
				e.ghv.hitid = e.ghv.hitid >> 31
				e.ghv.guardcount = 0
				e.received_hits = 0
				e.ghv.score = 0.0
				e.ghv.down_recovertime = int(e.char_data.constants["data.liedown.time"])
				e.ghv.fall_envshake_time = 0
			if e.ghv.hitshaketime <= 0 and e.ghv.hittime >= 0:
				e.ghv.hittime -= 1
			if e.ghv.down_recovertime > 0 and e.state_no == 5110: # char.go 12144-12146
				e.ghv.down_recovertime -= 1
			if e.move_type != "A" and not e.st_wgi().mugen_character():
				e.juggle = 0
		if e.proj_contact_time >= 0: # char.go 12155-12157
			e.proj_contact_time += 1
		e.dust_count += 1 # char.go 12158, in a hit pause too
	if e.ghv.power != 0: # char.go 12162-12169
		e.power_add(e.ghv.power)
		e.ghv.power = 0
	if e.mhv_power != 0:
		e.power_add(e.mhv_power)
		e.mhv_power = 0
	e.world.environment.bound(e) # xScreenBound, char.go 12170; zDepthBound does nothing with z off (the stage's topbound equals its botbound)
	if not e.pause_bool:
		place_held(e)
	e.act_tmp += int(e.act_tmp > -2 and not e.hit_pause()) - int(e.hit_pause()) # above -2: not Char.pause
	e.minus = 1


# The end of Char.actionRun outside a pause (char.go 12173-12187): those it holds, put where it now is, past the screen's edge too
static func place_held(e: Entity) -> void:
	for tid in e.targets:
		var t = e.world.player_by_id(tid)
		if t != null and t.bind_to_id == e.id:
			t.update_binding()


# Char.tick's part on what this tick's hits left (char.go 12537-12559): a HitDef or ReversalDef that made contact is spent, unless
# its hitonce is 0; the buffered targets join the HitDef's; MoveContact's time and the hit count
static func tick_contact(e: Entity) -> void:
	if e.hitdef_contact:
		if e.hitdef.hitonce != 0 or e.move_reversed() != 0:
			e.hitdef.update_state_type(e.state_type)
		e.hitdef_contact = false
	elif e.hitdef.ltypehit: # its projectile met somebody while it lay down (char.go 12542-12545)
		e.hitdef.take_state_type(e.state_type)
	if not e.hitdef_targets_buffer.is_empty():
		e.hitdef_targets.append_array(e.hitdef_targets_buffer)
		e.hitdef_targets_buffer.clear()
	if e.move_contact_time < 0:
		e.move_contact_time = 1
		if e.move_contact_type == Entity.MC_HIT:
			e.hit_count += e.hitdef.numhits
		elif e.move_contact_type == Entity.MC_GUARDED:
			e.guard_count += e.hitdef.numhits


# The bind's time in Char.tick (char.go 12497-12522), for one that is held: by a character that was hit this tick, it goes to its
# own state 5050, unless the bind has no end; otherwise the time counts down, and the bind itself goes at the end of the holder's
# next turn (update_binding). One a ReversalDef's owner still holds, though it has left that one's hit, is not target bound: its time
# counts by its own pause, and its bind goes at once
static func tick_bind(e: Entity) -> void:
	if not e.is_target_bound():
		if e.act_tmp > -2: # not Char.pause
			e.bind_time -= 1
			if e.bind_time == 0:
				e.reset_bind()
		return
	var bt = e.world.player_by_id(e.bind_to_id)
	if bt == null or bt.get_hit:
		change_state(e, 5050, -1, -1, e.char_data)
		e.gethit_bind_clear()
	elif bt.act_tmp > -2: # not Char.pause
		e.bind_time -= 1


# Char.tick (char.go 12477-12671): the animation's step (acttmp, from before the collision, lets the contact tick's
# animation step though the hit put the entity in hitpause); the HitDef's contact; the HitDef's targets taken from
# this tick's buffer; MoveContact's time and the hit count; a hit's change into a get-hit state; the hitpause's count
# down. Not ported: AssertSpecial's animatehitpause and animfreeze (refused). The get-hit change into 5080 (lying on the ground), 5070 (a trip), 5000, 5010 or 5020 (in the air), in the
# attacker's states for a HitDef whose p2getp1state is 1, and the down hit's offset; the fast recovery from lying down.
static func tick(e: Entity) -> void:
	if e.disabled:
		return
	if e.act_tmp > 0 or not e.pause_bool and not e.hit_pause():
		e.update_cur_frame()
		if e.anim != null:
			e.anim.action()
	if e.bind_time > 0:
		tick_bind(e)
	if e.fresh:
		e.take_commands()
	tick_contact(e)
	if e.get_hit and not e.ghv.keepstate:
		e.move_type = "H"
		e.hit_pause_time = 0
		var lying: bool = e.state_type == "L" and e.pos.y == e.ground_y
		var trip: bool = e.ghv.hit_type == 3 # HT_Trip
		if e.changing_state:
			# hit into a state by p2stateno: PrevStateNo reads as if the get-hit state had been between (12574-12589)
			e.prev_state_no = 5080 if lying else 5070 if trip else 5000 if e.state_type == "S" else \
					5010 if e.state_type == "C" else 5020
		elif e.ghv.guarded and e.ghv.damage < e.life:
			# a guarded hit (12590-12601), in the getter's own states whatever p2getp1state says. One that would take the last
			# life is no guarded hit (hitResultCheck); two on one tick may together, and go on to the states of a hit
			change_state(e, 150 if e.state_type == "S" else 152 if e.state_type == "C" else 154, -1, 0, e.char_data)
		else: # in the getter's own states, or the attacker's (12571-12573)
			var owner: CharData = e.char_data
			if e.ghv.p2getp1state and not e.ghv.guarded:
				owner = e.world.char_data_of(e.ghv.playerno)
			if lying:
				change_state(e, 5080, -1, 0, owner)
			elif trip:
				change_state(e, 5070, -1, 0, owner)
			else:
				if e.ghv.forcestand and e.state_type == "C":
					e.state_type = "S"
				elif e.ghv.forcecrouch and e.state_type == "S":
					e.state_type = "C"
				if e.state_type == "S" or e.state_type == "C" and e.ghv.damage >= e.life:
					change_state(e, 5000, -1, 0, owner)
				elif e.state_type == "C":
					change_state(e, 5010, -1, 0, owner)
				else:
					change_state(e, 5020, -1, 0, owner)
		# the down hit's offset, which posUpdate applies (12627-12630): the state type is still the old one, the change
		# waiting for stateChange2
		if e.state_type == "L" and e.pos.y == e.ground_y and e.ghv.yvel != 0:
			e.down_hit_offset = true
	# the state of the HitOverride slot that took the hit (12632-12638), after the get-hit change, and without one for a hit of
	# type None
	if e.hover_idx >= 0 and e.hover[e.hover_idx][1] >= 0:
		state_change_1(e, e.hover[e.hover_idx][1], e.char_data)
	if not e.pause_bool:
		if e.hit_pause_time > 0:
			e.hit_pause_time -= 1
			if e.hit_pause_time == 0 and e.hit_state_change_idx != -1: # char.go 12645-12654
				if e.char_data.mugen_character(): # stWgi in tick is the entity's own
					e.persist_counters.fill(0)
				e.hit_state_change_idx = -1
		# the fast recovery from lying down (12657-12669): a key pressed this tick shortens the down recovery time by a
		# draw (AssertSpecial's nofastrecoverfromliedown is refused); the menu button does not count
		if e.ghv.down_recover and e.ghv.down_recovertime > 0 and (e.ghv.fallcount > 0 or e.state_type == "L") and \
				e.commands != null and _a_key_pressed(e.commands.buffer):
			e.ghv.down_recovertime -= e.world.rand(1, (e.ghv.down_recovertime + 1) / 2)


# Whether any key but the menu button was first pressed this tick (its buffer at 1): the directions, a to w
static func _a_key_pressed(b) -> bool:
	if b.b_buf == 1 or b.d_buf == 1 or b.f_buf == 1 or b.u_buf == 1:
		return true
	for i in 9: # a b c x y z s d w, not m
		if b.button_buf[i] == 1:
			return true
	return false


# Char.changeState (char.go 6758-6760), Char.selfState (6762-6770) and Char.changeStateEx (6727-6756): anim -1
# changes no animation, ctrl below 0 leaves control as it is; owner is whose states the change goes into, null for
# the state owner's own (changeState's ss.sb.playerNo), the entity's own character for SelfState with no readplayerid.
# A MUGEN character with control, standing or crouching, turns to face P2 first (AssertSpecial's nofacep2 is not
# ported).
static func change_state(e: Entity, no: int, anim := -1, ctrl := -1, owner: CharData = null) -> void:
	if e.minus <= 0 and e.ctrl and e.world.round_state() <= 2 and e.st_wgi().mugen_character() and \
			(e.state_type == "S" or e.state_type == "C"):
		e.world.environment.turn(e)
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
# state owner's), and the change waits for stateChange2. The persistence counters (6630-6672): an IKEMEN GO character's
# are emptied; a MUGEN character's too, except in a hit pause, where the old state's are carried into the new one by
# index (cut or grown to the new state's controller count), corrected over its controllers (persistent_correction), and
# the index of the controller that changed state is kept (hit_state_change_idx) until the hit pause ends (tick). stWgi
# is the state owner's character in a state's own code (minus 0), the entity's own in a negative state's. A state owner of
# another localcoord changes the entity's units (change_scale). A state the owner does not have is not ported yet: it stops
# by name.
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
	if e.state_owner.local_scale != e.local_scale:
		e.change_scale(e.state_owner.local_scale)
	var carried = e.persist_counters.duplicate() if e.hit_pause() else null
	if not e.state_owner.states.has(e.state_no):
		Unported.reached("stateChange1: state %d, which the state owner does not have" % e.state_no)
		return false
	if not e.st_wgi().mugen_character():
		e.persist_counters = [] # make([]int32, n): the forms grow it with zeros
	elif carried != null:
		var entry: Array = e.state_owner.states[e.state_no]
		if entry.size() > 5: # the new state's controllers: carry, cut or grown to their count, and correct
			var table: Dictionary = entry[5]
			var n: int = table["count"]
			var k: int = carried.size()
			carried.resize(n)
			for i in range(k, n):
				carried[i] = 0
			persistent_correction(carried, table["persistent"])
		# every state of a MUGEN character numbered 0 or more has its table, the common states compiled beside it
		# included; one without (a state a test writes by hand) keeps what is carried as it is
		e.persist_counters = carried
		e.hit_state_change_idx = e.current_sctrl_index
	else:
		e.persist_counters = []
		e.hit_state_change_idx = -1
	e.changing_state = true
	return true


# Char.persistentChangeStateHitpauseCorrection (char.go 6677-6700), over the new state's controllers (all top-level in
# a CNS state), persistence by index where it is not 1: a carried counter above 1 under a persistent-0 controller locks
# it; a locked counter under any other is reset to its persistence.
static func persistent_correction(ps: Array, persistent: Dictionary) -> void:
	for i in ps.size():
		var p: int = persistent.get(i, 1)
		if p == MAX_INT32:
			if ps[i] > 1:
				ps[i] = MAX_INT32
		elif ps[i] == MAX_INT32:
			ps[i] = p


# Whether a MUGEN character's controller of index i is skipped (StateBlock.Run, bytecode.go 4576-4582): in the hit
# pause in which a change of state began from a controller of that index. Only a MUGEN character sets the index.
static func skipped(e: Entity, i: int) -> bool:
	return e.hit_state_change_idx >= 0 and e.hit_state_change_idx == i and e.hit_pause()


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
