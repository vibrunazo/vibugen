# IKEMEN GO's bytecode interpreter: BytecodeExp.run, run_st and run_const, and the stack they share (bytecode.go
# 1186-1253, 1336-1344, 1894-2971, 4427-4441), for the opcodes step 4 ports; any other opcode stops the run by name.
# A port of IKEMEN GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Each
# value is a Value (core/value.gd): IKEMEN GO's BytecodeValue and its operators, already checked against IKEMEN GO's.

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Value = preload("res://vibugen_runtime/core/value.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const Op = preload("res://vibugen_runtime/vm/opcodes.gd")
const Coverage = preload("res://vibugen_runtime/vm/coverage.gd")

# sys.bcStack: one stack for every expression, nested runs included
static var stack: Array = []
# sys.workingState's owner takes pow's old bit order (BytecodeExp.pow's oldVersion)
static var old_pow := false
# sys.workingState's string pool, its player's (BytecodeExp.ReadPoolStringAt), which the names and texts are read from
static var pool := PackedStringArray()
## For PosSet, which empties both first: the last one whose Pos x was read through a redirect, and the first whose Pos y was (Entity.pos_set_y_by)
static var other_x: Entity = null
static var other_y: Entity = null


# BytecodeStack.Push, PushI, PushF and PushB (bytecode.go 1192-1219)
static func push(v: Value.BV) -> void:
	stack.append(v)


static func push_i(i: int) -> void:
	stack.append(Value.BV.new(Value.VT_INT, float(i)))


static func push_b(b: bool) -> void:
	var v := Value.BV.new(Value.VT_BOOL, 0.0)
	v.set_b(b)
	stack.append(v)


# BytecodeFloat: a NaN float is undefined
static func push_f(f: float) -> void:
	var v := Value.BV.new(Value.VT_FLOAT, f)
	if is_nan(f):
		v.set_undefined()
	stack.append(v)


static func undefined() -> Value.BV:
	var v := Value.BV.new()
	v.set_undefined()
	return v


static func pop() -> Value.BV:
	return stack.pop_back()


static func top() -> Value.BV:
	return stack[stack.size() - 1]


# *top = v: the top's slot takes v's tag and number
static func set_top(v: Value.BV) -> void:
	var t := top()
	t.vtype = v.vtype
	t.value = v.value


# BytecodeExp.JumpToNext (bytecode.go 1342-1344): past the 32-bit length at i and what it covers
static func _jump_to_next(be: PackedByteArray, i: int) -> int:
	return i + be.decode_s32(i) + 4


# BytecodeExp.evalI, evalF and evalB (bytecode.go 4427-4441)
static func eval_i(be: PackedByteArray, c: Entity) -> int:
	return run(be, c).to_i()


static func eval_f(be: PackedByteArray, c: Entity) -> float:
	return run(be, c).to_f()


static func eval_b(be: PackedByteArray, c: Entity) -> bool:
	return run(be, c).to_b()


# BytecodeExp.run (bytecode.go 1894-2396). Go's loop is "for i := 1; i <= len(be); i++", the opcode be[i-1]. Every
# case ends in "c = oc", so a redirect applies to the next opcode only (rdreset, a no-op, uses it up: oracle probe 11);
# a redirect that holds skips that line with Go's continue, which still runs the loop's i++, as its i += 5 does here.
static func run(be: PackedByteArray, c: Entity) -> Value.BV:
	var oc := c
	var n := be.size()
	var i := 1
	while i <= n:
		var opc := be[i - 1]
		if Coverage.on:
			Coverage.opcode(be, i)
		match opc:
			Op.OC_jz8, Op.OC_jnz8:
				if top().to_b() == (opc == Op.OC_jz8):
					i += 1
				elif be[i] == 0:
					i = n
				else:
					i += be[i] + 1
			Op.OC_jmp8:
				if be[i] == 0:
					i = n
				else:
					i += be[i] + 1
			Op.OC_jsf8: # bytecode.go 1899-1908: an undefined top skips what follows, and stays the result
				if not top().is_undefined():
					i += 1
				elif be[i] == 0:
					i = n
				else:
					i += be[i] + 1
			Op.OC_jz, Op.OC_jnz:
				if top().to_b() == (opc == Op.OC_jz):
					i += 4
				else:
					i = _jump_to_next(be, i)
			Op.OC_jmp:
				i = _jump_to_next(be, i)
			Op.OC_enemy:
				c = Redirect.enemy(c, pop().to_i())
				if c != null:
					i += 5 # past the block's length, into the block
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_p2: # bytecode.go 2006-2011: Char.p2
				c = c.p2()
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_enemynear: # bytecode.go 1985-1990: Char.enemyNearTrigger, enemyNear without the P2 list
				c = c.world.enemy_near(c, pop().to_i(), false)
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_helper, Op.OC_target: # bytecode.go 1953-1970: the index on top, the id under it
				var idx := pop().to_i()
				var asked := pop().to_i()
				c = c.helper_trigger(asked, idx) if opc == Op.OC_helper else c.target_trigger(asked, idx)
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_parent, Op.OC_root: # bytecode.go 1939-1952
				c = c.parent() if opc == Op.OC_parent else c.root()
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_partner: # bytecode.go 1971-1977: Char.partner
				c = c.partner(pop().to_i())
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_playerid: # bytecode.go 1992-1998: Char.playerIDTrigger
				c = c.world.player_by_id(pop().to_i())
				if c != null:
					i += 5
					continue
				else:
					push(undefined())
					i = _jump_to_next(be, i)
			Op.OC_rdreset:
				pass
			Op.OC_run:
				var l := be.decode_s32(i)
				push(run(be.slice(i + 4, i + 4 + l), c))
				i = _jump_to_next(be, i)
			Op.OC_nordrun: # bytecode.go 2033-2037: run from oc, without the redirect, which stays on for what follows
				var l := be.decode_s32(i)
				push(run(be.slice(i + 4, i + 4 + l), oc))
				i = _jump_to_next(be, i) + 1 # Go's continue still runs the loop's i++, which this skips
				continue
			Op.OC_int8:
				push_i(be.decode_s8(i))
				i += 1
			Op.OC_int:
				push_i(be.decode_s32(i))
				i += 4
			Op.OC_float:
				push_f(be.decode_float(i))
				i += 4
			Op.OC_neg:
				Value.neg(top())
			Op.OC_not:
				Value.bit_not(top())
			Op.OC_blnot:
				Value.blnot(top())
			Op.OC_pow:
				var v2 := pop()
				Value.pow_(top(), v2, old_pow)
			Op.OC_mul:
				var v2 := pop()
				Value.mul(top(), v2)
			Op.OC_div:
				var v2 := pop()
				Value.div(top(), v2)
			Op.OC_mod:
				var v2 := pop()
				Value.mod(top(), v2)
			Op.OC_add:
				var v2 := pop()
				Value.add(top(), v2)
			Op.OC_sub:
				var v2 := pop()
				Value.sub(top(), v2)
			Op.OC_gt:
				var v2 := pop()
				Value.gt(top(), v2)
			Op.OC_ge:
				var v2 := pop()
				Value.ge(top(), v2)
			Op.OC_lt:
				var v2 := pop()
				Value.lt(top(), v2)
			Op.OC_le:
				var v2 := pop()
				Value.le(top(), v2)
			Op.OC_range_ii:
				var v3 := pop()
				var v2 := pop()
				Value.range_check(top(), v2, v3, Value.OC_RANGE_II)
			Op.OC_range_ie:
				var v3 := pop()
				var v2 := pop()
				Value.range_check(top(), v2, v3, Value.OC_RANGE_IE)
			Op.OC_range_ei:
				var v3 := pop()
				var v2 := pop()
				Value.range_check(top(), v2, v3, Value.OC_RANGE_EI)
			Op.OC_range_ee:
				var v3 := pop()
				var v2 := pop()
				Value.range_check(top(), v2, v3, Value.OC_RANGE_EE)
			Op.OC_eq:
				var v2 := pop()
				Value.eq(top(), v2)
			Op.OC_ne:
				var v2 := pop()
				Value.ne(top(), v2)
			Op.OC_and:
				var v2 := pop()
				Value.bit_and(top(), v2)
			Op.OC_xor:
				var v2 := pop()
				Value.bit_xor(top(), v2)
			Op.OC_or:
				var v2 := pop()
				Value.bit_or(top(), v2)
			Op.OC_bland:
				var v2 := pop()
				Value.bland(top(), v2)
			Op.OC_blxor:
				var v2 := pop()
				Value.blxor(top(), v2)
			Op.OC_blor:
				var v2 := pop()
				Value.blor(top(), v2)
			Op.OC_abs:
				Value.abs_(top())
			Op.OC_exp:
				Value.exp_(top())
			Op.OC_ln:
				Value.ln(top())
			Op.OC_log:
				var v2 := pop()
				Value.log_(top(), v2)
			Op.OC_cos:
				Value.cos_(top())
			Op.OC_sin:
				Value.sin_(top())
			Op.OC_tan:
				Value.tan_(top())
			Op.OC_acos:
				Value.acos_(top())
			Op.OC_asin:
				Value.asin_(top())
			Op.OC_atan:
				Value.atan_(top())
			Op.OC_floor:
				Value.floor_(top())
			Op.OC_ceil:
				Value.ceil_(top())
			Op.OC_ifelse:
				var v3 := pop()
				var v2 := pop()
				set_top(v2 if top().to_b() else v3)
			Op.OC_pop:
				pop()
			Op.OC_dup:
				push(top().copy())
			Op.OC_swap:
				var a := pop()
				var b := pop()
				push(a)
				push(b)
			Op.OC_lifemax:
				push_i(oc.life_max)
			Op.OC_life:
				push_i(c.life)
			Op.OC_roundstate:
				push_i(c.world.round_state())
			Op.OC_stateno:
				push_i(c.state_no)
			Op.OC_time: # bytecode.go 2359-2360
				push_i(c.state_time)
			Op.OC_anim: # bytecode.go 2168-2169
				push_i(c.anim_no)
			Op.OC_animtime: # bytecode.go 2176-2177
				push_i(c.anim_time())
			Op.OC_animelemno: # bytecode.go 2170-2171: the time by ToI
				var at := top().to_i()
				set_top(Value.BV.new(Value.VT_INT, float(c.anim_elem_no(at))) if c.anim_elem_no_defined(at) else undefined())
			Op.OC_animelemtime: # bytecode.go 2172-2173: the element by ToI
				var elem := top().to_i()
				set_top(Value.BV.new(Value.VT_INT, float(c.anim_elem_time(elem))) if c.anim_elem_time_defined(elem)
						else undefined())
			Op.OC_animexist: # bytecode.go 2174-2175: undefined kept
				if not top().is_undefined():
					set_top(Value.BV.new(Value.VT_BOOL, float(c.anim_exist(top().to_i()))))
			Op.OC_selfanimexist: # bytecode.go 2343-2344: undefined kept
				if not top().is_undefined():
					set_top(Value.BV.new(Value.VT_BOOL, float(c.self_anim_exist(top().to_i()))))
			Op.OC_ishelper: # bytecode.go 2266-2269: the index, then the id, each by ToI
				var index := pop().to_i()
				var id := pop().to_i()
				push_b(c.is_helper(id, index))
			Op.OC_numhelper, Op.OC_numtarget, Op.OC_numprojid, Op.OC_numexplod: # bytecode.go 2286-2300: *Top(), undefined kept
				if not top().is_undefined():
					var asked := top().to_i()
					var count: int
					match opc:
						Op.OC_numhelper:
							count = c.num_helper(asked)
						Op.OC_numtarget:
							count = c.num_target(asked)
						Op.OC_numexplod:
							count = c.num_explod(asked)
						_:
							count = c.num_proj_id(asked)
					set_top(Value.BV.new(Value.VT_INT, float(count)))
			Op.OC_projcanceltime, Op.OC_projcontacttime, Op.OC_projguardedtime, Op.OC_projhittime: # bytecode.go 2319-2326: undefined kept
				if not top().is_undefined():
					var of := top().to_i()
					var time: int
					match opc:
						Op.OC_projcanceltime:
							time = c.proj_cancel_time(of)
						Op.OC_projcontacttime:
							time = c.proj_contact_time_of(of)
						Op.OC_projguardedtime:
							time = c.proj_guarded_time(of)
						_:
							time = c.proj_hit_time(of)
					set_top(Value.BV.new(Value.VT_INT, float(time)))
			Op.OC_command:
				# OC_command (bytecode.go 2194-2213): Char.command, asked by oc
				push_b(c.command(pool[be.decode_s32(i)], oc))
				i += 4
			Op.OC_teamside:
				push_i(c.team_side) # IKEMEN GO's teamside + 1, which team_side already is
			Op.OC_vel_x:
				push_f(Support.f32(c.vel.x * Support.f32(c.local_scale / oc.local_scale)))
			Op.OC_vel_y: # bytecode.go 2367-2368
				push_f(Support.f32(c.vel.y * Support.f32(c.local_scale / oc.local_scale)))
			Op.OC_pos_x: # bytecode.go 2307-2308: x relative to the camera
				if c != oc:
					other_x = c
				push_f(c.pos_x_of(oc))
			Op.OC_frontedgedist: # bytecode.go 2180-2183, 2220-2223: times the local scale over oc's, made an int32
				push_i(c.edge_trigger(c.front_edge_dist(), oc))
			Op.OC_backedgedist:
				push_i(c.edge_trigger(c.back_edge_dist(), oc))
			Op.OC_frontedgebodydist:
				push_i(c.edge_trigger(c.front_edge_body_dist(), oc))
			Op.OC_backedgebodydist:
				push_i(c.edge_trigger(c.back_edge_body_dist(), oc))
			Op.OC_screenpos_x: # bytecode.go 2337-2340: over oc's local scale
				push_f(c.screen_pos_x_of(oc))
			Op.OC_screenpos_y:
				push_f(c.screen_pos_y_of(oc))
			Op.OC_camerapos_x: # bytecode.go 2186-2187
				push_f(oc.camera_pos_x())
			Op.OC_gamewidth: # bytecode.go 2234-2241
				push_f(c.game_width())
			Op.OC_pos_y: # bytecode.go 2309-2310: from the ground it stands on
				if c != oc and other_y == null:
					other_y = c
				push_f(Support.f32(Support.f32(c.pos.y - c.ground_y) * Support.f32(c.local_scale / oc.local_scale)))
			Op.OC_alive: # bytecode.go 2166-2167
				push_b(c.alive())
			Op.OC_inguarddist: # bytecode.go 2264-2265
				push_b(c.in_guard_dist)
			Op.OC_movecontact: # bytecode.go 2276-2281
				push_i(c.move_contact())
			Op.OC_moveguarded:
				push_i(c.move_guarded())
			Op.OC_movehit:
				push_i(c.move_hit())
			Op.OC_movereversed:
				push_i(c.move_reversed())
			Op.OC_hitcount: # bytecode.go 2242-2243, 2363-2364, 2251-2252, 2249-2254
				push_i(c.hit_count)
			Op.OC_uniqhitcount:
				push_i(c.unique_hit_count)
			Op.OC_hitpausetime:
				push_i(c.hit_pause_time)
			Op.OC_hitover:
				push_b(c.ghv.hittime < 0)
			Op.OC_hitfall: # bytecode.go 2247-2248
				push_b(c.ghv.fallflag)
			Op.OC_hitvel_x: # bytecode.go 2255-2260
				push_f(Support.f32(c.ghv.xvel * c.facing * Support.f32(c.local_scale / oc.local_scale)))
			Op.OC_hitvel_y:
				push_f(Support.f32(c.ghv.yvel * Support.f32(c.local_scale / oc.local_scale)))
			Op.OC_playeridexist: # bytecode.go 2315-2316: *Top(), undefined kept
				if not top().is_undefined():
					push_b(c.player_id_exist(pop().to_i()))
			Op.OC_canrecover: # bytecode.go 2192-2193
				push_b(c.can_recover())
			Op.OC_hitshakeover:
				push_b(c.ghv.hitshaketime <= 0)
			Op.OC_random: # bytecode.go 2327-2328: Rand(0, 999), the world's generator
				push_i(c.world.rand(0, 999))
			Op.OC_numenemy: # bytecode.go 2287-2288
				push_i(c.num_enemy())
			Op.OC_ailevel: # bytecode.go 2160-2165
				push_i(c.ai_level())
			Op.OC_powermax: # bytecode.go 2313-2314
				push_i(c.power_max())
			Op.OC_teammode: # bytecode.go 2350-2356
				push_b(c.team_mode() == be[i])
				i += 1
			Op.OC_numpartner: # bytecode.go 2293-2296
				push_i(c.num_partner())
			Op.OC_palno: # bytecode.go 2303-2304: gi().palno, the player's palette
				push_i(c.pal_no)
			Op.OC_numproj:
				push_i(c.num_proj())
			Op.OC_ctrl: # bytecode.go 2214-2215
				push_b(c.ctrl_trigger())
			Op.OC_prevstateno: # bytecode.go 2317-2318
				push_i(c.prev_state_no)
			Op.OC_power: # bytecode.go 2311-2312
				push_i(c.get_power())
			Op.OC_facing: # bytecode.go 2216-2217
				push_i(int(c.facing))
			Op.OC_id: # bytecode.go 2262-2263
				push_i(c.id)
			Op.OC_gametime: # bytecode.go 2232-2233: the match time, the prematch time 0
				push_i(c.world.match_time)
			Op.OC_statetype: # bytecode.go 2347-2349: the state type against the operand's (ST_S 1, ST_C 2, ST_A 4, ST_L 8)
				push_b(c.state_type == {1: "S", 2: "C", 4: "A", 8: "L"}.get(be[i], ""))
				i += 1
			Op.OC_movetype: # bytecode.go 2284-2286: the operand shifted by 15 (MT_I 1, MT_H 2, MT_A 4)
				push_b(c.move_type == {1: "I", 2: "H", 4: "A"}.get(be[i], ""))
				i += 1
			Op.OC_hitdefattr: # bytecode.go 2244-2246
				push_b(c.hit_def_attr(be.decode_s32(i)))
				i += 4
			Op.OC_var:
				set_top(var_get(c, top().to_i(), "vars"))
			Op.OC_sysvar:
				set_top(var_get(c, top().to_i(), "sysvars"))
			Op.OC_fvar:
				set_top(var_get(c, top().to_i(), "fvars"))
			Op.OC_sysfvar:
				set_top(var_get(c, top().to_i(), "sysfvars"))
			Op.OC_st_:
				i = _run_st(be, c, i)
			Op.OC_const_:
				i = _run_const(be, c, oc, i)
			Op.OC_ex_:
				i = _run_ex(be, c, oc, i)
			_:
				Unported.reached("the opcode %d in BytecodeExp.run" % opc)
				return undefined()
		c = oc
		i += 1
	return pop()


# Char.varGet, fvarGet, sysVarGet and sysFvarGet (char.go 8010-8060): a negative index is undefined, an unset one 0
static func var_get(c: Entity, i: int, which: String) -> Value.BV:
	if i < 0:
		return undefined()
	var m: Dictionary = c.get(which)
	if which == "fvars" or which == "sysfvars":
		var f := Value.BV.new(Value.VT_FLOAT, m.get(i, 0.0))
		if is_nan(f.value):
			f.set_undefined() # BytecodeFloat of a stored NaN
		return f
	return Value.BV.new(Value.VT_INT, float(m.get(i, 0)))


# Char.varSet, varAdd and their kin (char.go 8104-8200): a negative index stores nothing and gives undefined; an int
# stores its int32, a float its float32, and the value stored is what they give back. An add to an unset variable
# stores the value itself, not 0 plus it (which would turn -0.0 into 0.0).
static func var_set(c: Entity, i: int, which: String, v: Value.BV, add: bool) -> Value.BV:
	if i < 0:
		return undefined()
	var m: Dictionary = c.get(which)
	if which == "fvars" or which == "sysfvars":
		var f := v.to_f()
		if add and m.has(i):
			f = Support.f32(m[i] + f)
		m[i] = f
		var out := Value.BV.new(Value.VT_FLOAT, f)
		if is_nan(f):
			out.set_undefined()
		return out
	var n := v.to_i()
	if add and m.has(i):
		n = Support.i32(m[i] + n)
	m[i] = n
	return Value.BV.new(Value.VT_INT, float(n))


# BytecodeExp.run_st (bytecode.go 2398-2439): the opcode after OC_st_ names the store. Each pops the value, reads the
# index from the top, and leaves what the store gives back in its place.
static func _run_st(be: PackedByteArray, c: Entity, i: int) -> int:
	i += 1
	var opc := be[i - 1]
	var which := ""
	match opc:
		Op.OC_st_var:
			which = "vars"
		Op.OC_st_fvar:
			which = "fvars"
		Op.OC_st_sysvar:
			which = "sysvars"
		Op.OC_st_sysfvar:
			which = "sysfvars"
		_: # the four add stores too: IKEMEN GO's compiler never emits them (bytecode.go 491)
			Unported.reached("the opcode %d in BytecodeExp.run_st" % opc)
			return i
	var val := pop()
	var vno := top().to_i()
	set_top(var_set(c, vno, which, val, false))
	return i


# BytecodeExp.run_const (bytecode.go 2441-2971): the opcode after OC_CONST_ names the constant; data.life,
# data.fall.defence_mul, and the velocities and movement constants a character reaches so far
static func _run_const(be: PackedByteArray, c: Entity, oc: Entity, i: int) -> int:
	i += 1
	var opc := be[i - 1]
	match opc:
		Op.OC_const_data_life:
			push_i(c.constants["data.life"])
		Op.OC_const_data_power: # bytecode.go 2447-2448
			push_i(c.constants["data.power"])
		Op.OC_const_data_liedown_time: # bytecode.go 2461-2462
			push_i(c.constants["data.liedown.time"])
		Op.OC_const_data_fall_defence_mul: # 1.0 / data.fall.defence_mul, which the constant already holds
			push_f(c.constants["data.fall.defence_mul"])
		Op.OC_const_velocity_walk_fwd_x:
			push_f(_velocity(c, oc, "velocity.walk.fwd.x"))
		Op.OC_const_velocity_walk_back_x:
			push_f(_velocity(c, oc, "velocity.walk.back.x"))
		Op.OC_const_velocity_run_fwd_x:
			push_f(_velocity(c, oc, "velocity.run.fwd.x"))
		Op.OC_const_velocity_run_fwd_y:
			push_f(_velocity(c, oc, "velocity.run.fwd.y"))
		Op.OC_const_velocity_runjump_back_x:
			push_f(_velocity(c, oc, "velocity.runjump.back.x"))
		Op.OC_const_movement_airjump_height: # bytecode.go 2679-2680: scaled as a velocity is
			push_f(_velocity(c, oc, "movement.airjump.height"))
		Op.OC_const_velocity_run_back_x:
			push_f(_velocity(c, oc, "velocity.run.back.x"))
		Op.OC_const_velocity_run_back_y:
			push_f(_velocity(c, oc, "velocity.run.back.y"))
		Op.OC_const_velocity_runjump_fwd_x:
			push_f(_velocity(c, oc, "velocity.runjump.fwd.x"))
		Op.OC_const_velocity_jump_neu_x:
			push_f(_velocity(c, oc, "velocity.jump.neu.x"))
		Op.OC_const_velocity_jump_fwd_x:
			push_f(_velocity(c, oc, "velocity.jump.fwd.x"))
		Op.OC_const_velocity_jump_back_x:
			push_f(_velocity(c, oc, "velocity.jump.back.x"))
		Op.OC_const_velocity_jump_y:
			push_f(_velocity(c, oc, "velocity.jump.y"))
		Op.OC_const_velocity_airjump_neu_x: # bytecode.go 2573-2592
			push_f(_velocity(c, oc, "velocity.airjump.neu.x"))
		Op.OC_const_velocity_airjump_fwd_x:
			push_f(_velocity(c, oc, "velocity.airjump.fwd.x"))
		Op.OC_const_velocity_airjump_back_x:
			push_f(_velocity(c, oc, "velocity.airjump.back.x"))
		Op.OC_const_velocity_airjump_y:
			push_f(_velocity(c, oc, "velocity.airjump.y"))
		Op.OC_const_movement_yaccel: # bytecode.go 2681-2682: scaled as a velocity is
			push_f(_velocity(c, oc, "movement.yaccel"))
		Op.OC_const_movement_stand_friction_threshold: # bytecode.go 2687-2690: scaled as a velocity is
			push_f(_velocity(c, oc, "movement.stand.friction.threshold"))
		Op.OC_const_movement_crouch_friction_threshold:
			push_f(_velocity(c, oc, "movement.crouch.friction.threshold"))
		# the falls' constants (bytecode.go 2547-2566, 2691-2717): scaled as a velocity is
		Op.OC_const_movement_air_gethit_groundlevel:
			push_f(_velocity(c, oc, "movement.air.gethit.groundlevel"))
		Op.OC_const_movement_air_gethit_groundrecover_ground_threshold:
			push_f(_velocity(c, oc, "movement.air.gethit.groundrecover.ground.threshold"))
		Op.OC_const_movement_air_gethit_groundrecover_groundlevel:
			push_f(_velocity(c, oc, "movement.air.gethit.groundrecover.groundlevel"))
		Op.OC_const_movement_air_gethit_airrecover_threshold:
			push_f(_velocity(c, oc, "movement.air.gethit.airrecover.threshold"))
		Op.OC_const_movement_air_gethit_airrecover_yaccel:
			push_f(_velocity(c, oc, "movement.air.gethit.airrecover.yaccel"))
		Op.OC_const_movement_air_gethit_trip_groundlevel:
			push_f(_velocity(c, oc, "movement.air.gethit.trip.groundlevel"))
		Op.OC_const_movement_down_bounce_offset_x:
			push_f(_velocity(c, oc, "movement.down.bounce.offset.x"))
		Op.OC_const_movement_down_bounce_offset_y:
			push_f(_velocity(c, oc, "movement.down.bounce.offset.y"))
		Op.OC_const_movement_down_bounce_yaccel:
			push_f(_velocity(c, oc, "movement.down.bounce.yaccel"))
		Op.OC_const_movement_down_bounce_groundlevel:
			push_f(_velocity(c, oc, "movement.down.bounce.groundlevel"))
		Op.OC_const_movement_down_friction_threshold:
			push_f(_velocity(c, oc, "movement.down.friction.threshold"))
		Op.OC_const_velocity_air_gethit_airrecover_add_x:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.add.x"))
		Op.OC_const_velocity_air_gethit_airrecover_add_y:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.add.y"))
		Op.OC_const_velocity_air_gethit_airrecover_back:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.back"))
		Op.OC_const_velocity_air_gethit_airrecover_down:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.down"))
		Op.OC_const_velocity_air_gethit_airrecover_fwd:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.fwd"))
		Op.OC_const_velocity_air_gethit_airrecover_up:
			push_f(_velocity(c, oc, "velocity.air.gethit.airrecover.up"))
		Op.OC_const_velocity_air_gethit_groundrecover_x:
			push_f(_velocity(c, oc, "velocity.air.gethit.groundrecover.x"))
		Op.OC_const_velocity_air_gethit_groundrecover_y:
			push_f(_velocity(c, oc, "velocity.air.gethit.groundrecover.y"))
		Op.OC_const_velocity_air_gethit_airrecover_mul_x: # bytecode.go 2557-2560: not scaled
			push_f(c.constants["velocity.air.gethit.airrecover.mul.x"])
		Op.OC_const_velocity_air_gethit_airrecover_mul_y: # bytecode.go 2557-2560: not scaled
			push_f(c.constants["velocity.air.gethit.airrecover.mul.y"])
		Op.OC_const_size_xscale: # bytecode.go 2481-2482
			push_f(c.constants["size.xscale"])
		Op.OC_const_size_yscale: # bytecode.go 2483-2484
			push_f(c.constants["size.yscale"])
		Op.OC_const_size_attack_dist_width_front: # bytecode.go 2495-2496
			push_f(_size(c, oc, "size.attack.dist"))
		Op.OC_const_size_ground_front: # bytecode.go 2487-2488: the stand box's front
			push_f(_size(c, oc, "size.ground.front"))
		Op.OC_const_size_height: # bytecode.go 2493-2494: minus the stand box's top, size.height
			push_f(_size(c, oc, "size.height"))
		Op.OC_const_size_ground_back: # bytecode.go 2485-2492, 2523-2532: the other sizes
			push_f(_size(c, oc, "size.ground.back"))
		Op.OC_const_size_air_back:
			push_f(_size(c, oc, "size.air.back"))
		Op.OC_const_size_air_front:
			push_f(_size(c, oc, "size.air.front"))
		Op.OC_const_size_head_pos_x:
			push_f(_size(c, oc, "size.head.pos.x"))
		Op.OC_const_size_head_pos_y:
			push_f(_size(c, oc, "size.head.pos.y"))
		Op.OC_const_size_mid_pos_x:
			push_f(_size(c, oc, "size.mid.pos.x"))
		Op.OC_const_size_mid_pos_y:
			push_f(_size(c, oc, "size.mid.pos.y"))
		Op.OC_const_size_shadowoffset:
			push_f(_size(c, oc, "size.shadowoffset"))
		Op.OC_const_size_proj_doscale: # bytecode.go 2521-2522: not scaled
			push_i(c.constants["size.proj.doscale"])
		Op.OC_const_name, Op.OC_const_p2name, Op.OC_const_p3name, Op.OC_const_p4name: # bytecode.go 2724-2741: whose (c.p2() records the P2
			# found), then the lowercased name against the text, false with nobody
			var whose = c
			match opc:
				Op.OC_const_p2name:
					whose = c.p2()
				Op.OC_const_p3name:
					whose = c.partner(0)
				Op.OC_const_p4name:
					whose = c.world.enemy_near(c, 1, true)
			var name: String = pool[be.decode_s32(i)]
			i += 4
			push_b(whose != null and whose.char_data.name_low == name)
		Op.OC_const_authorname: # bytecode.go 2718-2720: its own lowercased author against the text, as P2Name's
			var author: String = pool[be.decode_s32(i)]
			i += 4
			push_b(c.char_data.author_low == author)
		_:
			Unported.reached("the opcode %d in BytecodeExp.run_const" % opc)
			push(undefined())
	return i


# BytecodeExp.run_ex (bytecode.go 2973-): the opcode after OC_EX_ names the trigger; the distances to somebody, undefined
# with nobody, RoundNo, RoundsExisted and const240p
static func _run_ex(be: PackedByteArray, c: Entity, oc: Entity, i: int) -> int:
	i += 1
	var opc := be[i - 1]
	match opc:
		Op.OC_ex_p2dist_x, Op.OC_ex_p2dist_y, Op.OC_ex_p2bodydist_x, Op.OC_ex_p2bodydist_y:
			var p = c.p2()
			if p == null:
				push(undefined())
			elif opc == Op.OC_ex_p2dist_x:
				push_f(c.rd_dist_x(p, oc))
			elif opc == Op.OC_ex_p2dist_y:
				push_f(c.rd_dist_y(p, oc))
			elif opc == Op.OC_ex_p2bodydist_x:
				push_f(c.p2_body_dist_x(p, oc))
			else:
				push_f(c.p2_body_dist_y(p, oc))
		Op.OC_ex_parentdist_x, Op.OC_ex_parentdist_y, Op.OC_ex_rootdist_x, Op.OC_ex_rootdist_y: # bytecode.go 2989-2998
			var whom = c.parent() if opc == Op.OC_ex_parentdist_x or opc == Op.OC_ex_parentdist_y else c.root()
			if whom == null:
				push(undefined())
			elif opc == Op.OC_ex_parentdist_x or opc == Op.OC_ex_rootdist_x:
				push_f(c.rd_dist_x(whom, oc))
			else:
				push_f(c.rd_dist_y(whom, oc))
		Op.OC_ex_win: # bytecode.go 3001-3026: the round's end, against the entity's side
			push_b(c.win())
		Op.OC_ex_winko:
			push_b(c.win_ko())
		Op.OC_ex_wintime:
			push_b(c.win_time())
		Op.OC_ex_winperfect:
			push_b(c.win_perfect())
		Op.OC_ex_lose:
			push_b(c.lose())
		Op.OC_ex_loseko:
			push_b(c.lose_ko())
		Op.OC_ex_losetime:
			push_b(c.lose_time())
		Op.OC_ex_drawgame:
			push_b(c.drawgame())
		Op.OC_ex_matchover:
			push_b(c.world.match_over())
		Op.OC_ex_matchno: # sys.matchNo: 1, the match being the first
			push_i(c.world.match_no)
		Op.OC_ex_roundno: # bytecode.go 3027-3028: sys.roundNo
			push_i(c.world.round_no)
		Op.OC_ex_roundsexisted: # bytecode.go 3029-3030: Char.roundsExisted
			push_i(c.rounds_existed())
		Op.OC_ex_ishometeam: # bytecode.go 3031-3032
			push_b(c.team_side == c.world.home_side)
		Op.OC_ex_const240p: # bytecode.go 3035-3036 and Char.constp (char.go 5418-5420): the state owner's localcoord width
			# over 320 times the value's ToF, in float32
			set_top(Value.BV.new(Value.VT_FLOAT, c.const240p(top().to_f())))
		Op.OC_ex_const720p: # bytecode.go 3039-3040
			set_top(Value.BV.new(Value.VT_FLOAT, c.const720p(top().to_f())))
		Op.OC_ex_gethitvar_animtype: # bytecode.go 3044-3117: the get-hit values
			push_i(c.ghv.animtype)
		Op.OC_ex_gethitvar_groundtype:
			push_i(c.ghv.groundtype)
		Op.OC_ex_gethitvar_airtype:
			push_i(c.ghv.airtype)
		Op.OC_ex_gethitvar_type:
			push_i(c.ghv.hit_type)
		Op.OC_ex_gethitvar_damage:
			push_i(c.ghv.damage)
		Op.OC_ex_gethitvar_hitcount:
			push_i(c.ghv.hitcount)
		Op.OC_ex_gethitvar_fallcount:
			push_i(c.ghv.fallcount)
		Op.OC_ex_gethitvar_hitshaketime:
			push_i(c.ghv.hitshaketime)
		Op.OC_ex_gethitvar_hittime:
			push_i(c.ghv.hittime)
		Op.OC_ex_gethitvar_slidetime:
			push_i(c.ghv.slidetime)
		Op.OC_ex_gethitvar_ctrltime:
			push_i(c.ghv.ctrltime)
		Op.OC_ex_gethitvar_chainid:
			push_i(c.ghv.chain_id())
		Op.OC_ex_gethitvar_fall:
			push_b(c.ghv.fallflag)
		Op.OC_ex_gethitvar_guarded:
			push_b(c.ghv.guarded)
		Op.OC_ex_gethitvar_xvel:
			push_f(Support.f32(c.ghv.xvel * Support.f32(c.local_scale / oc.local_scale)))
		Op.OC_ex_gethitvar_yvel:
			push_f(Support.f32(c.ghv.yvel * Support.f32(c.local_scale / oc.local_scale)))
		Op.OC_ex_mugenversion_major: # bytecode.go 3464-3469: the entity's own character's, not the state owner's
			push_i(c.char_data.mugen_version[0])
		Op.OC_ex_mugenversion_minor:
			push_i(c.char_data.mugen_version[1])
		Op.OC_ex_gethitvar_yaccel: # bytecode.go 3102-3103
			push_f(Support.f32(c.ghv.yaccel * Support.f32(c.local_scale / oc.local_scale)))
		Op.OC_ex_gethitvar_fall_yvel: # bytecode.go 3126-3127
			push_f(Support.f32(c.ghv.fall_yvelocity * Support.f32(c.local_scale / oc.local_scale)))
		Op.OC_ex_gethitvar_fall_recover: # bytecode.go 3134-3141
			push_b(c.ghv.fall_recover)
		Op.OC_ex_gethitvar_isbound: # bytecode.go 3114-3115
			push_b(c.is_target_bound())
		Op.OC_ex_gethitvar_fall_time:
			push_i(c.fall_time)
		Op.OC_ex_gethitvar_fall_recovertime:
			push_i(c.ghv.fall_recovertime)
		Op.OC_ex_gethitvar_fall_damage:
			push_i(c.ghv.fall_damage)
		Op.OC_ex_gethitvar_fall_kill:
			push_b(c.ghv.fall_kill)
		Op.OC_ex_gethitvar_fall_envshake_time: # bytecode.go 3142-3151
			push_i(c.ghv.fall_envshake_time)
		Op.OC_ex_gethitvar_fall_envshake_freq:
			push_f(c.ghv.fall_envshake_freq)
		Op.OC_ex_gethitvar_fall_envshake_phase:
			push_f(c.ghv.fall_envshake_phase)
		Op.OC_ex_gethitvar_fall_envshake_ampl:
			push_i(c.fall_shake_ampl(oc))
		Op.OC_ex_gethitvar_down_recover: # bytecode.go 3226-3227, 3086-3087
			push_b(c.ghv.down_recover)
		Op.OC_ex_gethitvar_down_recovertime:
			push_i(c.ghv.down_recovertime)
		Op.OC_ex_gethitvar_xveladd:
			push_f(Support.f32(c.ghv.xveladd * Support.f32(c.local_scale / oc.local_scale)))
		Op.OC_ex_gethitvar_yveladd:
			push_f(Support.f32(c.ghv.yveladd * Support.f32(c.local_scale / oc.local_scale)))
		_:
			Unported.reached("the opcode %d in BytecodeExp.run_ex" % opc)
			push(undefined())
	return i


# A velocity constant (bytecode.go 2603-2680): gi().velocity's field times (320 / c.localcoord) / oc.localscl: c's own
# value and its own localcoord's scale, whoever's state it is in, over oc's scale, each step rounded to float32
static func _velocity(c: Entity, oc: Entity, key: String) -> float:
	return Support.f32(c.char_data.constants[key] * Support.f32(c.char_data.local_scale / oc.local_scale))


# A size constant (bytecode.go 2485-2532), scaled as a velocity constant is: c's own size, which a helper may have been given
static func _size(c: Entity, oc: Entity, key: String) -> float:
	return Support.f32(c.size_of(key) * Support.f32(c.char_data.local_scale / oc.local_scale))
