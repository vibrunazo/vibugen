# Controllers run from IKEMEN GO's compiled form: StateControllerBase.run, getRedirectedChar, Char.cnsVarSet and the
# Run of varSet, velSet, changeState and stateDef (bytecode.go 4818-4874, 4891-4942, 5196-5222, 5858-5878, 9626-9656;
# char.go cnsVarSet), as far as the backend's plain form covers them; anything else stops the run. A port of IKEMEN
# GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Value = preload("res://vibugen_runtime/core/value.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const StateDef = preload("res://vibugen_runtime/controllers/state_def.gd")
const Exp = preload("res://vibugen_runtime/vm/exp.gd")
const Op = preload("res://vibugen_runtime/vm/opcodes.gd")


# A packed parameter list, as StateControllerBase.run walks it (bytecode.go 4818-4839): id, count, then each value's
# 32-bit length and bytes. Read once, into [[id, [bytes, ...]], ...].
static func parse_params(b: PackedByteArray) -> Array:
	var out := []
	var i := 0
	while i < b.size():
		var id := b[i]
		var n := b[i + 1]
		i += 2
		var vals := []
		for m in n:
			var l := b.decode_s32(i)
			i += 4
			vals.append(b.slice(i, i + l))
			i += l
		out.append([id, vals])
	return out


# getRedirectedChar (bytecode.go 4858-4874): a redirectid is not ported yet
static func _redirected(c: Entity, params: Array, redirect_id: int, name: String) -> Entity:
	for p in params:
		if p[0] == redirect_id:
			Unported.reached("%s's redirectid" % name)
			return null
	return c


static func run_controller(ctrl: Dictionary, c: Entity) -> bool:
	match ctrl["type"]:
		"varSet":
			return _var_set(ctrl["params"], c)
		"velSet":
			return _vel_set(ctrl["params"], c)
		"posSet":
			return _pos_set(ctrl["params"], c)
		"changeState":
			return _change_state(ctrl["params"], c)
		"changeAnim":
			return _change_anim(ctrl["params"], c)
		_:
			Unported.reached("the controller %s" % ctrl["type"])
	return false


# varSet.Run (bytecode.go 9626-9656) and Char.cnsVarSet (char.go): the parameters in stored order, varType before
# value, so value is read as a float for fvar and sysfvar
static func _var_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.varSet_redirectid, "VarSet")
	if crun == null:
		return false
	var index := 0
	var value := Value.BV.new() # unset: IKEMEN GO's zero BytecodeValue
	var sc_type := 0
	var var_type := 0
	for p in params:
		match p[0]:
			Op.varSet_index:
				index = Exp.eval_i(p[1][0], c)
			Op.varSet_value:
				if var_type == 1 or var_type == 3:
					value = Value.BV.new(Value.VT_FLOAT, Exp.eval_f(p[1][0], c))
				else:
					value = Value.BV.new(Value.VT_INT, float(Exp.eval_i(p[1][0], c)))
			Op.varSet_sctrltype:
				sc_type = Exp.eval_i(p[1][0], c)
			Op.varSet_varType:
				var_type = Exp.eval_i(p[1][0], c)
	# cnsVarSet: types 2 to 5 set a parent's or a root's variable
	if sc_type >= 2:
		Unported.reached("VarSet of a parent's or a root's variable")
		return false
	if var_type < 0 or var_type > 3:
		return false # cnsVarSet stores nothing
	var which: String = ["vars", "fvars", "sysvars", "sysfvars"][var_type]
	Exp.var_set(crun, index, which, value, sc_type == 1)
	return false


# velSet.Run (bytecode.go 5858-5878)
static func _vel_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.posSet_redirectid, "VelSet")
	if crun == null:
		return false
	var redirscale := Support.f32(c.local_scale / crun.local_scale)
	for p in params:
		match p[0]:
			Op.posSet_x:
				crun.vel.x = Support.f32(Exp.eval_f(p[1][0], c) * redirscale)
			Op.posSet_y:
				crun.vel.y = Support.f32(Exp.eval_f(p[1][0], c) * redirscale)
			Op.posSet_z:
				crun.vel.z = Support.f32(Exp.eval_f(p[1][0], c) * redirscale)
	return false


# posSet.Run (bytecode.go 5786-5816): y from the ground (no ground level, no platform: 0) and z, each with the old
# position too (setPosY, setPosZ with all). x is the camera's position plus the value, and the camera is not ported
# yet (step 6): it stops the run.
static func _pos_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.posSet_redirectid, "PosSet")
	if crun == null:
		return false
	var redirscale := Support.f32(c.local_scale / crun.local_scale)
	for p in params:
		match p[0]:
			Op.posSet_x:
				Unported.reached("PosSet's x, from the camera's position (the camera is not ported yet)")
			Op.posSet_y:
				crun.set_pos_y(Support.f32(Exp.eval_f(p[1][0], c) * redirscale), true)
			Op.posSet_z:
				crun.set_pos_z(Support.f32(Exp.eval_f(p[1][0], c) * redirscale), true)
	return false


# changeState.Run (bytecode.go 5196-5222): ChangeState's ctrl and readplayerid are not ported yet, nor an anim from
# a common file
static func _change_state(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.changeState_redirectid, "ChangeState")
	if crun == null:
		return false
	var stop := crun.id == c.id
	var v := -1
	var a := -1
	for p in params:
		match p[0]:
			Op.changeState_value:
				v = Exp.eval_i(p[1][0], c)
			Op.changeState_anim:
				a = Exp.eval_i(p[1][1], c)
				if p[1][0].get_string_from_utf8() != "":
					Unported.reached("ChangeState's anim from a common file")
			Op.changeState_continue:
				stop = not Exp.eval_b(p[1][0], c)
			_:
				Unported.reached("ChangeState's parameter %d" % p[0])
	StateRunner.change_state(crun, v, a)
	return stop


# changeAnim.Run (bytecode.go 5480-5524): elem comes before value, which changes the animation and then, if elem was
# given, sets the element. Not ported: elemtime (IKEMEN GO's only, outside the scope), animplayerno, spriteplayerno,
# readplayerid, and an anim from a common file.
static func _change_anim(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.changeAnim_redirectid, "ChangeAnim")
	if crun == null:
		return false
	var elem := 0
	var setelem := false
	for p in params:
		match p[0]:
			Op.changeAnim_elem:
				elem = Exp.eval_i(p[1][0], c)
				setelem = true
			Op.changeAnim_value:
				if p[1][0].get_string_from_utf8() != "":
					Unported.reached("ChangeAnim's anim from a common file")
				crun.change_anim(Exp.eval_i(p[1][1], c))
				if setelem:
					crun.set_anim_elem(elem)
			_:
				Unported.reached("ChangeAnim's parameter %d" % p[0])
	return false


# stateDef.Run (bytecode.go 4891-4942), from StateBytecode.init, which sets sys.workingState first: the Statedef's
# parameters, in stored order
static func enter(e: Entity, params: Array, old_pow: bool) -> void:
	Exp.old_pow = old_pow
	for p in params:
		match p[0]:
			Op.stateDef_hitcountpersist:
				if not Exp.eval_b(p[1][0], e):
					StateDef.clear_hit_count(e)
			Op.stateDef_movehitpersist:
				if not Exp.eval_b(p[1][0], e):
					StateDef.clear_move_hit(e)
			Op.stateDef_hitdefpersist:
				if not Exp.eval_b(p[1][0], e):
					StateDef.reset_hit_def(e)
			Op.stateDef_juggle:
				e.juggle = Exp.eval_i(p[1][0], e)
			Op.stateDef_velset:
				e.vel.x = Exp.eval_f(p[1][0], e)
				if p[1].size() > 1:
					e.vel.y = Exp.eval_f(p[1][1], e)
					if p[1].size() > 2:
						e.vel.z = Exp.eval_f(p[1][2], e)
			Op.stateDef_anim:
				var ffx: String = p[1][0].get_string_from_utf8()
				var anim_no := Exp.eval_i(p[1][1], e)
				if anim_no != -1:
					if ffx != "":
						Unported.reached("a Statedef's anim from a common file")
					StateDef.change_anim(e, anim_no)
			Op.stateDef_ctrl:
				StateDef.set_ctrl(e, Exp.eval_b(p[1][0], e))
			_:
				Unported.reached("the Statedef parameter %d" % p[0])
