# Controllers run from IKEMEN GO's compiled form: StateControllerBase.run, getRedirectedChar, Char.cnsVarSet and the
# Run of varSet, velSet, changeState and stateDef (bytecode.go 4818-4874, 4891-4942, 5196-5222, 5858-5878, 9626-9656;
# char.go cnsVarSet), as far as the backend's plain form covers them; anything else stops the run. A port of IKEMEN
# GO's code, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Explod = preload("res://vibugen_runtime/core/explod.gd")
const Value = preload("res://vibugen_runtime/core/value.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const StateDef = preload("res://vibugen_runtime/controllers/state_def.gd")
const Exp = preload("res://vibugen_runtime/vm/exp.gd")
const Op = preload("res://vibugen_runtime/vm/opcodes.gd")
const Coverage = preload("res://vibugen_runtime/vm/coverage.gd")

# AssertSpecialFlag's values of the two flags ported (char.go 49-109, an iota from 1)
const ASF_NOAUTOTURN := 4
const ASF_NOWALK := 256
const ASF_NOAIRGUARD := 2
const ASF_NOCROUCHGUARD := 8
const ASF_NOJUGGLECHECK := 16
const ASF_NOSTANDGUARD := 128
const ASF_UNGUARDABLE := 512
const ASF_INVISIBLE := 1
const ASF_NOSHADOW := 64
# GlobalSpecialFlag's values of those ported (char.go 119-139, an iota of bits from 1)
const GSF_GLOBALNOSHADOW := 2
const GSF_INTRO := 4
const GSF_NOBARDISPLAY := 8
const GSF_NOBG := 16
const GSF_NOFG := 32
const GSF_NOKOSLOW := 64
const GSF_NOKOSND := 128
const GSF_NOMUSIC := 256
const GSF_ROUNDNOTOVER := 512
const GSF_TIMERFREEZE := 1024
const POSTYPES := ["P1", "P2", "Front", "Back", "Left", "Right", "None"] # PosType's values (char.go 144-153), an Explod's, a Projectile's and a Helper's
# ModifyExplod's parameters that count for nothing in a MUGEN character's state without a postype before them, and those that set three numbers
const AFTER_POSTYPE := [Op.explod_space, Op.explod_facing, Op.explod_vfacing, Op.explod_pos, Op.explod_random, Op.explod_velocity, Op.explod_accel]
const EXPLOD_VECTORS := {Op.explod_pos: "relative", Op.explod_velocity: "velocity", Op.explod_accel: "accel", Op.explod_scale: "scale"}
const HELPER_SIZES := {Op.helper_size_xscale: "size.xscale", Op.helper_size_yscale: "size.yscale",
	Op.helper_size_ground_back: "size.ground.back", Op.helper_size_ground_front: "size.ground.front", Op.helper_size_air_back: "size.air.back",
	Op.helper_size_air_front: "size.air.front", Op.helper_size_height: "size.height", Op.helper_size_shadowoffset: "size.shadowoffset"}
const SPACES := ["", "stage", "screen"] # Space's (char.go 155-160)
const TRANS := ["none", "add", "sub", "subadd", "default"] # the kinds of transparency, in rendering/blend.gd's order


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
		"changeAnim2":
			return _change_anim(ctrl["params"], c, true)
		"targetDrop":
			var crun := _redirected(c, ctrl["params"], Op.targetDrop_redirectid, "TargetDrop")
			if crun != null:
				crun.td_begin() # targetDrop.Run (bytecode.go 10050-10071), then Char.targetDrop
				for p in ctrl["params"]:
					match p[0]:
						Op.targetDrop_excludeid:
							crun.td_exclude_id = Exp.eval_i(p[1][0], c)
						Op.targetDrop_keepone:
							crun.td_keep_one = Exp.eval_b(p[1][0], c)
				crun.target_drop()
		"targetBind", "targetState", "targetFacing", "targetLifeAdd", "targetPowerAdd", "targetVelSet":
			_target(ctrl["type"], ctrl["params"], c)
		"pause":
			_pause(ctrl["params"], c)
		"superPause":
			_super_pause(ctrl["params"], c)
		"hitAdd":
			var crun := _redirected(c, ctrl["params"], Op.hitAdd_redirectid, "HitAdd")
			if crun != null:
				for p in ctrl["params"]: # hitAdd.Run (bytecode.go 11608-11624): Char.hitAdd
					if p[0] == Op.hitAdd_value:
						crun.hit_add(Exp.eval_i(p[1][0], c))
		"explod":
			_explod(ctrl["params"], c)
		"modifyExplod":
			_modify_explod(ctrl["params"], c)
		"angleSet": # angleSet.Run (bytecode.go 10702-10733): 0 without a value
			var crun := _redirected(c, ctrl["params"], Op.angleSet_redirectid, "AngleSet")
			if crun != null:
				var v := 0.0
				for p in ctrl["params"]:
					if p[0] != Op.angleSet_value:
						Unported.reached("AngleSet's parameter %d" % p[0])
						return false
					v = Exp.eval_f(p[1][0], c)
				crun.angle = v
		"angleAdd": # angleAdd.Run (bytecode.go 10744-10764)
			var crun := _redirected(c, ctrl["params"], Op.angleAdd_redirectid, "AngleAdd")
			if crun != null:
				for p in ctrl["params"]:
					if p[0] != Op.angleAdd_value:
						Unported.reached("AngleAdd's parameter %d" % p[0])
						return false
					crun.angle = Support.f32(crun.angle + Exp.eval_f(p[1][0], c))
		"angleDraw": # angleDraw.Run (bytecode.go 10675-10699)
			var crun := _redirected(c, ctrl["params"], Op.angleDraw_redirectid, "AngleDraw")
			if crun != null:
				for p in ctrl["params"]:
					match p[0]:
						Op.angleDraw_value:
							crun.angle = Exp.eval_f(p[1][0], c)
						Op.angleDraw_scale:
							for i in p[1].size():
								crun.angle_draw_scale[i] *= Exp.eval_f(p[1][i], c)
						_:
							Unported.reached("AngleDraw's parameter %d" % p[0])
							return false
				crun.angle_draw = true
		"trans": # trans.Run (bytecode.go 10563-10608)
			var crun := _redirected(c, ctrl["params"], Op.trans_redirectid, "Trans")
			if crun != null:
				for p in ctrl["params"]:
					if p[0] == Op.trans_trans:
						crun.alpha.x = clampi(Exp.eval_i(p[1][0], c), 0, 255)
						crun.alpha.y = clampi(Exp.eval_i(p[1][1], c), 0, 255)
						crun.trans = TRANS[Exp.eval_i(p[1][2], c)]
		"envColor": # envColor.Run (bytecode.go 10809-10829)
			c.world.env_color.begin()
			for p in ctrl["params"]:
				match p[0]:
					Op.envColor_value:
						for i in 3:
							c.world.env_color.value[i] = Exp.eval_i(p[1][i], c)
					Op.envColor_time:
						c.world.env_color.time = Exp.eval_i(p[1][0], c)
					Op.envColor_under:
						c.world.env_color.under = Exp.eval_b(p[1][0], c)
		"gameMakeAnim":
			_game_make_anim(ctrl["params"], c)
		"bindToTarget":
			_bind_to_target(ctrl["params"], c)
		"stopSnd": # stopSnd.Run (bytecode.go 11302-11325)
			for p in ctrl["params"]:
				if p[0] != Op.stopSnd_channel:
					Unported.reached("StopSnd's parameter %d" % p[0])
					return false
				c.stop_sound(Exp.eval_i(p[1][0], c))
		"sndPan": # sndPan.Run (bytecode.go 11336-11366)
			c.snd_begin()
			for p in ctrl["params"]:
				match p[0]:
					Op.sndPan_channel:
						c.snd_channel = Exp.eval_i(p[1][0], c)
					Op.sndPan_pan:
						c.snd_pan = Exp.eval_f(p[1][0], c)
					Op.sndPan_abspan:
						c.snd_set_abs_pan(Exp.eval_f(p[1][0], c))
					_:
						Unported.reached("SndPan's parameter %d" % p[0])
						return false
			c.pan_sound()
		"attackDist":
			for p in ctrl["params"]:
				if p[0] != Op.attackDist_x:
					Unported.reached("AttackDist's parameter %d" % p[0])
					return false
				for i in p[1].size():
					c.attack_dist(i, Exp.eval_f(p[1][i], c))
		"moveHitReset":
			for p in ctrl["params"]:
				if p[0] == Op.moveHitReset_redirectid:
					Unported.reached("MoveHitReset's redirectid")
					return false
			c.move_hit_reset()
		"forceFeedback": # a gamepad's shake (bytecode.go 11761-11830) is not kept; what working out its values changes is changed
			for p in ctrl["params"]:
				if p[0] != Op.forceFeedback_waveform:
					for x: PackedByteArray in p[1]:
						Exp.run(x, c)
		"projectile":
			_projectile(ctrl["params"], c)
		"helper":
			_helper(ctrl["params"], c)
		"destroySelf": # destroySelf.Run (bytecode.go 5443-5464), its parameters IKEMEN GO's own
			for p in ctrl["params"]:
				Unported.reached("DestroySelf's parameter %d" % p[0])
				return false
			return c.destroy_self()
		"bindToParent", "bindToRoot":
			_bind_to(ctrl["type"], ctrl["params"], c)
		"attackMulSet":
			for p in ctrl["params"]: # attackMulSet.Run (bytecode.go 11022-11046)
				if p[0] != Op.attackMulSet_value:
					Unported.reached("AttackMulSet's parameter %d" % p[0])
					return false
				c.attack_mul.fill(Exp.eval_f(p[1][0], c))
		"displayToClipboard", "appendToClipboard": # the text is not kept; what working out its values changes is changed
			for p in ctrl["params"]:
				if p[0] == Op.displayToClipboard_params:
					for x: PackedByteArray in p[1]:
						Exp.run(x, c)
		"clearClipboard":
			pass
		"removeExplod":
			var crun := _redirected(c, ctrl["params"], Op.removeExplod_redirectid, "RemoveExplod")
			if crun != null:
				var asked := -1
				for p in ctrl["params"]: # removeExplod.Run (bytecode.go 11529-11548)
					if p[0] == Op.removeExplod_id:
						asked = Exp.eval_i(p[1][0], c)
					else:
						Unported.reached("RemoveExplod's parameter %d" % p[0])
				crun.remove_explods(asked)
		"makeDust":
			_make_dust(ctrl["params"], c)
		"palFX":
			_pal_fx(ctrl["params"], c)
		"allPalFX": # allPalFX.Run (bytecode.go 6054-6063)
			c.world.all_palfx.clear()
			for p in ctrl["params"]:
				_palfx_param(c.world.all_palfx, p, c)
		"bgPalFX": # bgPalFX.Run (bytecode.go 6072-6111)
			c.world.bg_palfx.begin_stage()
			for p in ctrl["params"]:
				_palfx_param(c.world.bg_palfx, p, c)
		"afterImage":
			_after_image(ctrl["params"], c)
		"afterImageTime": # afterImageTime.Run (bytecode.go 7422-7448)
			var crun := _redirected(c, ctrl["params"], Op.afterImageTime_redirectid, "AfterImageTime")
			if crun != null and crun.has_after_image():
				for p in ctrl["params"]:
					if p[0] == Op.afterImageTime_time:
						crun.after_image.set_time(Exp.eval_i(p[1][0], c))
		"envShake":
			_env_shake(ctrl["params"], c)
		"fallEnvShake":
			c.fall_env_shake()
		"selfState":
			return _change_state(ctrl["params"], c, true)
		"posAdd":
			return _pos_add(ctrl["params"], c)
		"velAdd", "velMul":
			return _vel_add_mul(ctrl["params"], c, ctrl["type"] == "velMul")
		"ctrlSet":
			var crun := _redirected(c, ctrl["params"], Op.ctrlSet_redirectid, "CtrlSet")
			if crun != null:
				for p in ctrl["params"]: # ctrlSet.Run (bytecode.go 5761-5775): Char.setCtrl
					if p[0] == Op.ctrlSet_value:
						crun.ctrl = Exp.eval_b(p[1][0], c)
		"turn":
			var crun := _redirected(c, ctrl["params"], Op.turn_redirectid, "Turn")
			if crun != null:
				for p in ctrl["params"]: # turn.Run (bytecode.go 9665-9678): setFacing(-facing)
					if p[0] == Op.turn_:
						crun.set_facing(-crun.facing)
		"gravity":
			var crun := _redirected(c, ctrl["params"], Op.gravity_redirectid, "Gravity")
			if crun != null:
				for p in ctrl["params"]: # gravity.Run (bytecode.go 11404-11417): Char.gravity
					if p[0] == Op.gravity_:
						crun.gravity()
		"powerAdd":
			var crun := _redirected(c, ctrl["params"], Op.powerAdd_redirectid, "PowerAdd")
			if crun != null:
				for p in ctrl["params"]: # powerAdd.Run (bytecode.go 10139-10152): Char.powerAdd
					if p[0] == Op.powerAdd_value:
						crun.power_add(Exp.eval_i(p[1][0], c))
		"hitVelSet":
			var crun := _redirected(c, ctrl["params"], Op.hitVelSet_redirectid, "HitVelSet")
			if crun != null:
				for p in ctrl["params"]: # hitVelSet.Run (bytecode.go 10188-10212)
					match p[0]:
						Op.hitVelSet_x:
							if Exp.eval_b(p[1][0], c):
								crun.vel.x = Support.f32(crun.ghv.xvel * crun.facing)
						Op.hitVelSet_y:
							if Exp.eval_b(p[1][0], c):
								crun.vel.y = crun.ghv.yvel
						Op.hitVelSet_z:
							if Exp.eval_b(p[1][0], c):
								crun.vel.z = crun.ghv.zvel
		"hitFallVel":
			var crun := _redirected(c, ctrl["params"], Op.hitFallVel_redirectid, "HitFallVel")
			if crun != null:
				crun.hit_fall_vel() # hitFallVel.Run (bytecode.go 11170-11184)
		"hitFallDamage":
			var crun := _redirected(c, ctrl["params"], Op.hitFallDamage_redirectid, "HitFallDamage")
			if crun != null:
				crun.hit_fall_damage() # hitFallDamage.Run (bytecode.go 11147-11161)
		"hitFallSet":
			var crun := _redirected(c, ctrl["params"], Op.hitFallSet_redirectid, "HitFallSet")
			if crun != null:
				# hitFallSet.Run (bytecode.go 11196-11221): the parameters in stored order, value stopping those after it
				# when nobody holds the entity as a target; then Char.hitFallSet
				crun.hfs_begin()
				for p in ctrl["params"]:
					match p[0]:
						Op.hitFallSet_value:
							crun.hfs_value(Exp.eval_i(p[1][0], c))
						Op.hitFallSet_xvel:
							if not crun.hfs_stopped:
								crun.hfs_velocity(0, Exp.eval_f(p[1][0], c))
						Op.hitFallSet_yvel:
							if not crun.hfs_stopped:
								crun.hfs_velocity(1, Exp.eval_f(p[1][0], c))
				crun.hfs_end()
		"defenceMulSet":
			var crun := _redirected(c, ctrl["params"], Op.defenceMulSet_redirectid, "DefenceMulSet")
			if crun != null:
				# defenceMulSet.Run (bytecode.go 11059-11097): value from 1; onhit and multype from the version of the
				# controller's own state owner (stWgi), which are IKEMEN GO's own parameters and refused
				var val := 1.0
				for p in ctrl["params"]:
					if p[0] == Op.defenceMulSet_value:
						val = Exp.eval_f(p[1][0], c)
				var mugen: bool = c.st_wgi().mugen_character()
				crun.custom_defense = Support.f32(1.0 / val) if mugen else Support.f32(val)
				crun.defense_mul_delay = mugen
		"lifeAdd":
			var crun := _redirected(c, ctrl["params"], Op.lifeAdd_redirectid, "LifeAdd")
			if crun != null:
				# lifeAdd.Run (bytecode.go 10082-10106): absolute and kill as read so far (false and true), then for each
				# value Char.lifeAdd, a heal by a MUGEN character made absolute (the controller's own state owner's
				# version). The kill get-hit variable it also sets is read by nothing ported
				var absolute := false
				var kill := true
				for p in ctrl["params"]:
					match p[0]:
						Op.lifeAdd_absolute:
							absolute = Exp.eval_b(p[1][0], c)
						Op.lifeAdd_kill:
							kill = Exp.eval_b(p[1][0], c)
						Op.lifeAdd_value:
							var v := Exp.eval_i(p[1][0], c)
							if v > 0 and c.st_wgi().mugen_character():
								absolute = true
							crun.life_add(float(v), kill, absolute)
		"lifeSet":
			var crun := _redirected(c, ctrl["params"], Op.lifeSet_redirectid, "LifeSet")
			if crun != null:
				for p in ctrl["params"]: # lifeSet.Run (bytecode.go 10116-10130): Char.lifeSet
					if p[0] == Op.lifeSet_value:
						crun.life_set(Exp.eval_i(p[1][0], c))
		"powerSet":
			var crun := _redirected(c, ctrl["params"], Op.powerSet_redirectid, "PowerSet")
			if crun != null:
				for p in ctrl["params"]: # powerSet.Run (bytecode.go 10162-10175): Char.powerSet
					if p[0] == Op.powerSet_value:
						crun.power_set(Exp.eval_i(p[1][0], c))
		"posFreeze":
			var crun := _redirected(c, ctrl["params"], Op.posFreeze_redirectid, "PosFreeze")
			if crun != null:
				for p in ctrl["params"]: # posFreeze.Run (bytecode.go 10271-10286): the flag when the value is true
					if p[0] == Op.posFreeze_value and Exp.eval_b(p[1][0], c):
						crun.pos_freeze = true
		"offset":
			return _offset(ctrl["params"], c)
		"stateTypeSet":
			return _state_type_set(ctrl["params"], c)
		"assertSpecial":
			return _assert_special(ctrl["params"], c)
		"varRandom":
			return _var_random(ctrl["params"], c)
		"varRangeSet":
			return _var_range_set(ctrl["params"], c)
		"playSnd":
			return _play_snd(ctrl["params"], c)
		"hitDef":
			return _hit_def(ctrl["params"], c, Op.hitDef_redirectid, "HitDef")
		"reversalDef":
			return _hit_def(ctrl["params"], c, Op.reversalDef_redirectid, "ReversalDef")
		"hitBy":
			return _hit_by(ctrl["params"], c, false)
		"notHitBy":
			return _hit_by(ctrl["params"], c, true)
		"hitOverride":
			return _hit_override(ctrl["params"], c)
		"screenBound":
			return _screen_bound(ctrl["params"], c)
		"width":
			return _width(ctrl["params"], c)
		"playerPush":
			var crun := _redirected(c, ctrl["params"], Op.playerPush_redirectid, "PlayerPush")
			if crun != null:
				for p in ctrl["params"]: # playerPush.Run (bytecode.go 10612-10634): value sets or clears the push
					if p[0] == Op.playerPush_value:
						crun.player_push = Exp.eval_b(p[1][0], c)
		"sprPriority":
			var crun := _redirected(c, ctrl["params"], Op.sprPriority_redirectid, "SprPriority")
			if crun != null: # sprPriority.Run (bytecode.go 9594-9614): 0 with no value; and layerNo 0, there are no layers yet
				var v := 0
				for p in ctrl["params"]:
					if p[0] == Op.sprPriority_value:
						v = Exp.eval_i(p[1][0], c)
					elif p[0] == Op.sprPriority_layerno:
						Unported.reached("SprPriority's layerno")
						return false
				crun.spr_priority = v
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
	# cnsVarSet: types 2 and 3 set and add a parent's variable; 4 and 5, a root's, are IKEMEN GO's own
	if sc_type > 3:
		Unported.reached("VarSet of a root's variable")
		return false
	if sc_type >= 2:
		crun = crun.parent()
		if crun == null:
			return false
	if var_type < 0 or var_type > 3:
		return false # cnsVarSet stores nothing
	var which: String = ["vars", "fvars", "sysvars", "sysfvars"][var_type]
	Exp.var_set(crun, index, which, value, sc_type % 2 == 1)
	return false


# varRandom.Run (bytecode.go 11373-11395): v, and range as max (from 0) or min and max, each in stored order; then
# the variable set to RandI(min, max), the world's generator
# width.Run (bytecode.go 9548-9585): edge, player or value, each one or two floats (the second 0 when left out), times
# redirscale, the local scales' ratio of c and the redirected entity
static func _width(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.width_redirectid, "Width")
	if crun == null:
		return false
	var redirscale := Support.f32(c.char_data.local_scale / crun.char_data.local_scale)
	for p in params:
		if p[0] != Op.width_edge and p[0] != Op.width_player and p[0] != Op.width_value:
			continue
		var v1 := Exp.eval_f(p[1][0], c)
		var v2 := 0.0
		if p[1].size() > 1:
			v2 = Exp.eval_f(p[1][1], c)
		v1 = Support.f32(v1 * redirscale)
		v2 = Support.f32(v2 * redirscale)
		if p[0] != Op.width_edge:
			crun.set_width(v1, v2)
		if p[0] != Op.width_player:
			crun.set_width_edge(v1, v2)
	return false


# varRangeSet.Run (bytecode.go 11233-11258): first and last, then value or fvalue, in stored order, each setting the
# range when it is read
static func _var_range_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.varRangeSet_redirectid, "VarRangeSet")
	if crun == null:
		return false
	crun.vrs_begin()
	for p in params:
		match p[0]:
			Op.varRangeSet_first:
				crun.vrs_first = Exp.eval_i(p[1][0], c)
			Op.varRangeSet_last:
				crun.vrs_last = Exp.eval_i(p[1][0], c)
			Op.varRangeSet_value:
				crun.var_range_set(crun.vars, Exp.eval_i(p[1][0], c))
			Op.varRangeSet_fvalue:
				crun.var_range_set(crun.fvars, Exp.eval_f(p[1][0], c))
	return false


static func _var_random(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.varRandom_redirectid, "VarRandom")
	if crun == null:
		return false
	crun.vr_begin()
	for p in params:
		match p[0]:
			Op.varRandom_v:
				crun.vr_v = Exp.eval_i(p[1][0], c)
			Op.varRandom_range:
				crun.vr_lo = 0
				crun.vr_hi = Exp.eval_i(p[1][0], c)
				if p[1].size() > 1:
					crun.vr_lo = crun.vr_hi
					crun.vr_hi = Exp.eval_i(p[1][1], c)
	crun.var_random()
	return false


# playSnd.Run (bytecode.go 5103-5190), as far as ported: value (its prefix, the string's bytes, then group and number),
# channel, lowpriority, loop, the two volumes, the two pans and freqmul, in stored order; then Char.playSound, recorded as the sound
# event. Any other parameter stops the run
static func _play_snd(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.playSnd_redirectid, "PlaySnd")
	if crun == null:
		return false
	crun.snd_begin()
	for p in params:
		match p[0]:
			Op.playSnd_value:
				crun.snd_ffx = (p[1][0] as PackedByteArray).get_string_from_utf8()
				crun.snd_group = Exp.eval_i(p[1][1], c)
				if p[1].size() > 2:
					crun.snd_number = Exp.eval_i(p[1][2], c)
			Op.playSnd_channel:
				crun.snd_set_channel(Exp.eval_i(p[1][0], c))
			Op.playSnd_volume:
				crun.snd_add_volume(Exp.eval_i(p[1][0], c))
			Op.playSnd_volumescale:
				crun.snd_set_volume(Exp.eval_i(p[1][0], c))
			Op.playSnd_freqmul:
				crun.snd_set_freqmul(Exp.eval_f(p[1][0], c))
			Op.playSnd_lowpriority:
				crun.snd_low_priority = Exp.eval_b(p[1][0], c)
			Op.playSnd_loop:
				crun.snd_loop = Exp.eval_b(p[1][0], c)
			Op.playSnd_pan:
				crun.snd_pan = Exp.eval_f(p[1][0], c)
			Op.playSnd_abspan:
				crun.snd_set_abs_pan(Exp.eval_f(p[1][0], c))
			_:
				Unported.reached("PlaySnd's parameter %d" % p[0])
				return false
	crun.play_sound()
	return false


# hitBy.Run and notHitBy.Run (bytecode.go 4999-5025), their runSub (4956-4997): slot, attr and time, then one set with
# the last slot read. playerno, playerid and stack are IKEMEN GO's own and stop the run by name.
static func _hit_by(params: Array, c: Entity, is_not: bool) -> bool:
	var crun := _redirected(c, params, Op.hitBy_redirectid, "HitBy")
	if crun == null:
		return false
	crun.hb_begin()
	for p in params:
		match p[0]:
			Op.hitBy_slot:
				crun.hb_slot = maxi(0, Exp.eval_i(p[1][0], c))
			Op.hitBy_attr:
				crun.hb_attr = Exp.eval_i(p[1][0], c)
			Op.hitBy_time:
				crun.hb_time = Exp.eval_i(p[1][0], c)
			_:
				Unported.reached("HitBy's parameter %d" % p[0])
				return false
	crun.hb_set(is_not)
	return false


# hitOverride.Run (bytecode.go 10350-10410); forceguard, keepstate, guardflag and guardflag.not are IKEMEN GO's own and stop
# the run by name.
static func _hit_override(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.hitOverride_redirectid, "HitOverride")
	if crun == null:
		return false
	crun.ho_begin()
	for p in params:
		match p[0]:
			Op.hitOverride_attr:
				crun.ho_attr = Exp.eval_i(p[1][0], c)
			Op.hitOverride_slot:
				crun.ho_slot = Exp.eval_i(p[1][0], c)
			Op.hitOverride_stateno:
				crun.ho_state = Exp.eval_i(p[1][0], c)
			Op.hitOverride_time:
				crun.ho_time = Exp.eval_i(p[1][0], c)
			Op.hitOverride_forceair:
				crun.ho_force_air = Exp.eval_b(p[1][0], c)
			_:
				Unported.reached("HitOverride's parameter %d" % p[0])
				return false
	crun.ho_set()
	return false


# hitDef.Run (bytecode.go 7966-8002) for the parameters step 1c.1 ports (the backend's hitDefParams): the reset, each
# parameter as runSub stores it (7577-7964), then finalizeParams; and reversalDef.Run (8011-8036), the same with reversal.attr. Any other
# parameter stops the run by name.
static func _hit_def(params: Array, c: Entity, redirect: int, what: String) -> bool:
	var crun := _redirected(c, params, redirect, what)
	if crun == null:
		return false
	crun.hd_begin()
	for p in params:
		_hit_def_param(crun.hitdef, p, c, crun, what)
	crun.hd_finish()
	return false


# hitDef.runSub (bytecode.go 7577-7964): one parameter into a HitDef, crun's own or its projectile's
static func _hit_def_param(hd: Entity.HitDef, p: Array, c: Entity, crun: Entity, what: String) -> void:
	var v: Array = p[1]
	match p[0]:
		Op.hitDef_attr:
			hd.attr = Exp.eval_i(v[0], c)
		Op.reversalDef_reversal_attr:
			hd.reversal_attr = Exp.eval_i(v[0], c)
		Op.hitDef_guardflag:
			hd.guardflag = Exp.eval_i(v[0], c)
		Op.hitDef_hitflag:
			hd.hitflag = Exp.eval_i(v[0], c)
		Op.hitDef_ground_type:
			hd.ground_type = Exp.eval_i(v[0], c)
		Op.hitDef_animtype:
			hd.animtype = Exp.eval_i(v[0], c)
		Op.hitDef_affectteam:
			hd.affectteam = Exp.eval_i(v[0], c)
		Op.hitDef_p1stateno: # bytecode.go 7662-7668: p2stateno makes p2getp1state 1, which a value of its own replaces
			hd.p1stateno = Exp.eval_i(v[0], c)
		Op.hitDef_p2stateno:
			hd.p2stateno = Exp.eval_i(v[0], c)
			hd.p2getp1state = true
		Op.hitDef_p2getp1state:
			hd.p2getp1state = Exp.eval_b(v[0], c)
		Op.hitDef_id:
			hd.id = maxi(0, Exp.eval_i(v[0], c))
		Op.hitDef_chainid:
			hd.chainid = Exp.eval_i(v[0], c)
		Op.hitDef_nochainid:
			for i in mini(8, v.size()):
				hd.nochainid[i] = Exp.eval_i(v[i], c)
		Op.hitDef_kill:
			hd.kill = Exp.eval_b(v[0], c)
		Op.hitDef_guard_kill:
			hd.guard_kill = Exp.eval_b(v[0], c)
		Op.hitDef_guard_pausetime:
			hd.guard_pausetime[0] = Exp.eval_i(v[0], c)
			if v.size() > 1:
				hd.guard_pausetime[1] = Exp.eval_i(v[1], c)
		Op.hitDef_guard_hittime:
			hd.guard_hittime = Exp.eval_i(v[0], c)
		Op.hitDef_guard_slidetime:
			hd.guard_slidetime = Exp.eval_i(v[0], c)
		Op.hitDef_guard_ctrltime:
			hd.guard_ctrltime = Exp.eval_i(v[0], c)
		Op.hitDef_airguard_ctrltime:
			hd.airguard_ctrltime = Exp.eval_i(v[0], c)
		Op.hitDef_guard_dist_x:
			hd.set_guard_dist(0, Exp.eval_f(v[0], c))
			hd.set_guard_dist(1, Exp.eval_f(v[1], c) if v.size() > 1 else 0.0)
		Op.hitDef_guard_cornerpush_veloff:
			hd.guard_cornerpush_veloff = Exp.eval_f(v[0], c)
		Op.hitDef_airguard_cornerpush_veloff:
			hd.airguard_cornerpush_veloff = Exp.eval_f(v[0], c)
		Op.hitDef_hitonce:
			hd.hitonce = int(Exp.eval_b(v[0], c))
		Op.hitDef_getpower:
			hd.hitgetpower = maxi(-2147483647, Exp.eval_i(v[0], c))
			if v.size() > 1:
				hd.guardgetpower = maxi(-2147483647, Exp.eval_i(v[1], c))
		Op.hitDef_damage:
			hd.hitdamage = Exp.eval_i(v[0], c)
			if v.size() > 1:
				hd.guarddamage = Exp.eval_i(v[1], c)
		Op.hitDef_givepower:
			hd.hitgivepower = maxi(-2147483647, Exp.eval_i(v[0], c))
			if v.size() > 1:
				hd.guardgivepower = maxi(-2147483647, Exp.eval_i(v[1], c))
		Op.hitDef_numhits:
			hd.numhits = Exp.eval_i(v[0], c)
		Op.hitDef_hitsound:
			hd.hitsound_ffx = (v[0] as PackedByteArray).get_string_from_utf8()
			hd.hitsound[0] = Exp.eval_i(v[1], c)
			if v.size() > 2:
				hd.hitsound[1] = Exp.eval_i(v[2], c)
		# a guarded hit's, which stops the run by name; guard_velocity's x is also ground_cornerpush_veloff's default
		Op.hitDef_guardsound:
			hd.guardsound_ffx = (v[0] as PackedByteArray).get_string_from_utf8()
			hd.guardsound[0] = Exp.eval_i(v[1], c)
			if v.size() > 2:
				hd.guardsound[1] = Exp.eval_i(v[2], c)
		Op.hitDef_guard_velocity, Op.hitDef_airguard_velocity:
			var gv: Array = hd.guard_velocity if p[0] == Op.hitDef_guard_velocity else hd.airguard_velocity
			for i in mini(3, v.size()):
				gv[i] = Exp.eval_f(v[i], c)
		Op.hitDef_priority:
			hd.priority = Exp.eval_i(v[0], c)
			hd.prioritytype = Exp.eval_i(v[1], c)
		Op.hitDef_p1sprpriority:
			hd.p1sprpriority = Exp.eval_i(v[0], c)
		Op.hitDef_p2sprpriority:
			hd.p2sprpriority = Exp.eval_i(v[0], c)
		Op.hitDef_forcestand:
			hd.forcestand = int(Exp.eval_b(v[0], c))
		Op.hitDef_sparkno:
			hd.sparkno_ffx = (v[0] as PackedByteArray).get_string_from_utf8()
			hd.sparkno = Exp.eval_i(v[1], c)
		Op.hitDef_guard_sparkno:
			hd.guard_sparkno_ffx = (v[0] as PackedByteArray).get_string_from_utf8()
			hd.guard_sparkno = Exp.eval_i(v[1], c)
		Op.hitDef_sparkxy:
			hd.sparkxy[0] = Exp.eval_f(v[0], c)
			if v.size() > 1:
				hd.sparkxy[1] = Exp.eval_f(v[1], c)
		Op.hitDef_p1facing:
			hd.p1facing = Exp.eval_i(v[0], c)
		Op.hitDef_p1getp2facing:
			hd.p1getp2facing = Exp.eval_i(v[0], c)
		Op.hitDef_p2facing:
			hd.p2facing = Exp.eval_i(v[0], c)
		Op.hitDef_mindist, Op.hitDef_maxdist:
			var d: Array = hd.mindist if p[0] == Op.hitDef_mindist else hd.maxdist
			for i in mini(3, v.size()):
				d[i] = Exp.eval_f(v[i], c)
		Op.hitDef_snap:
			for i in mini(3, v.size()):
				hd.snap[i] = Exp.eval_f(v[i], c)
			if v.size() > 3:
				hd.snaptime = Exp.eval_i(v[3], c)
		Op.hitDef_ground_hittime:
			hd.ground_hittime = Exp.eval_i(v[0], c)
		Op.hitDef_pausetime:
			hd.pausetime[0] = Exp.eval_i(v[0], c)
			if v.size() > 1:
				hd.pausetime[1] = Exp.eval_i(v[1], c)
		Op.hitDef_ground_slidetime:
			hd.ground_slidetime = Exp.eval_i(v[0], c)
		Op.hitDef_ground_velocity_x:
			hd.ground_velocity[0] = Exp.eval_f(v[0], c)
		Op.hitDef_ground_velocity_y:
			hd.ground_velocity[1] = Exp.eval_f(v[0], c)
		Op.hitDef_ground_cornerpush_veloff:
			hd.ground_cornerpush_veloff = Exp.eval_f(v[0], c)
		Op.hitDef_yaccel:
			hd.yaccel = Exp.eval_f(v[0], c)
		# the falls' parameters (hitDef.runSub, bytecode.go 7587-7594, 7622-7623, 7679-7692, 7708-7709, 7743-7762,
		# 7815-7819)
		Op.hitDef_air_type:
			hd.air_type = Exp.eval_i(v[0], c)
		Op.hitDef_air_animtype:
			hd.air_animtype = Exp.eval_i(v[0], c)
		Op.hitDef_fall_animtype:
			hd.fall_animtype = Exp.eval_i(v[0], c)
		Op.hitDef_air_juggle:
			hd.air_juggle = Exp.eval_i(v[0], c)
		Op.hitDef_forcenofall:
			hd.forcenofall = Exp.eval_b(v[0], c)
		Op.hitDef_fall_damage:
			hd.fall_damage = Exp.eval_i(v[0], c)
		Op.hitDef_fall_xvelocity:
			hd.fall_xvelocity = Exp.eval_f(v[0], c)
		Op.hitDef_fall_yvelocity:
			hd.fall_yvelocity = Exp.eval_f(v[0], c)
		Op.hitDef_fall_kill:
			hd.fall_kill = Exp.eval_b(v[0], c)
		Op.hitDef_fall_recover:
			hd.fall_recover = Exp.eval_b(v[0], c)
		Op.hitDef_fall_recovertime:
			hd.fall_recovertime = Exp.eval_i(v[0], c)
		Op.hitDef_down_hittime:
			hd.down_hittime = Exp.eval_i(v[0], c)
		Op.hitDef_air_hittime:
			hd.air_hittime = Exp.eval_i(v[0], c)
		Op.hitDef_fall:
			hd.ground_fall = Exp.eval_b(v[0], c)
		Op.hitDef_air_fall:
			hd.air_fall = int(Exp.eval_b(v[0], c))
		Op.hitDef_air_cornerpush_veloff:
			hd.air_cornerpush_veloff = Exp.eval_f(v[0], c)
		Op.hitDef_fall_envshake_time:
			hd.fall_envshake_time = Exp.eval_i(v[0], c)
		Op.hitDef_fall_envshake_freq:
			hd.fall_envshake_freq = maxf(Exp.eval_f(v[0], c), 0.0)
		Op.hitDef_fall_envshake_phase:
			hd.fall_envshake_phase = Exp.eval_f(v[0], c)
		Op.hitDef_fall_envshake_ampl:
			hd.fall_envshake_ampl = Exp.eval_i(v[0], c)
		Op.hitDef_envshake_time:
			hd.envshake_time = Exp.eval_i(v[0], c)
		Op.hitDef_envshake_freq:
			hd.envshake_freq = maxf(Exp.eval_f(v[0], c), 0.0)
		Op.hitDef_envshake_phase:
			hd.envshake_phase = Exp.eval_f(v[0], c)
		Op.hitDef_envshake_ampl:
			hd.envshake_ampl = Exp.eval_i(v[0], c)
		Op.hitDef_down_bounce:
			hd.down_bounce = Exp.eval_b(v[0], c)
		Op.hitDef_down_velocity:
			hd.down_velocity[0] = Exp.eval_f(v[0], c)
			if v.size() > 1:
				hd.down_velocity[1] = Exp.eval_f(v[1], c)
		Op.hitDef_down_cornerpush_veloff:
			hd.down_cornerpush_veloff = Exp.eval_f(v[0], c)
		Op.hitDef_air_velocity:
			hd.air_velocity[0] = Exp.eval_f(v[0], c)
			if v.size() > 1:
				hd.air_velocity[1] = Exp.eval_f(v[1], c)
		_:
			if p[0] > Op.palFX_hue:
				Unported.reached("%s's parameter %d" % [what, p[0]])
				return
			_palfx_param(crun.hd_palfx(hd), p, c)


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


# screenBound.Run (bytecode.go 10223-10262): value sets or clears the screen bound; movecamera the camera's tracking
# in x and, with a second value, in y, cleared without one; stagebound the stage bound
static func _screen_bound(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.screenBound_redirectid, "ScreenBound")
	if crun == null:
		return false
	for p in params:
		match p[0]:
			Op.screenBound_value:
				crun.screen_bound = Exp.eval_b(p[1][0], c)
			Op.screenBound_movecamera:
				crun.move_camera_x = Exp.eval_b(p[1][0], c)
				crun.move_camera_y = Exp.eval_b(p[1][1], c) if p[1].size() > 1 else false
			Op.screenBound_stagebound:
				crun.stage_bound = Exp.eval_b(p[1][0], c)
	return false


# posSet.Run (bytecode.go 5786-5816): x from the camera's position, y from the ground (no ground level, no platform:
# 0) and z, each with the old position too (setPosX, setPosY, setPosZ with all); for one that is held, the bind's offset
# too (Entity.pos_set_x and the others).
static func _pos_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.posSet_redirectid, "PosSet")
	if crun == null:
		return false
	var redirscale := Support.f32(c.local_scale / crun.local_scale)
	Exp.other_x = null
	Exp.other_y = null
	for p in params:
		match p[0]:
			Op.posSet_x:
				crun.pos_set_x(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))
			Op.posSet_y:
				var v := Support.f32(Exp.eval_f(p[1][0], c) * redirscale)
				crun.pos_set_y_by(v, null if Exp.other_x == null else Exp.other_y)
			Op.posSet_z:
				crun.pos_set_z(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))
	return false


# changeState.Run (bytecode.go 5196-5222): ChangeState's ctrl and readplayerid are not ported yet, nor an anim from
# a common file
# changeState.Run and selfState.Run (bytecode.go 5196-5222, 5226-5257): value, ctrl and anim, then Char.changeState,
# or Char.selfState, into the entity's own states (readplayerid is not ported)
static func _change_state(params: Array, c: Entity, self_state := false) -> bool:
	var crun := _redirected(c, params, Op.changeState_redirectid, "SelfState" if self_state else "ChangeState")
	if crun == null:
		return false
	var stop := crun.id == c.id
	var v := -1
	var a := -1
	var ctrl := -1
	for p in params:
		match p[0]:
			Op.changeState_value:
				v = Exp.eval_i(p[1][0], c)
			Op.changeState_ctrl:
				ctrl = Exp.eval_i(p[1][0], c)
			Op.changeState_anim:
				a = Exp.eval_i(p[1][1], c)
				if p[1][0].get_string_from_utf8() != "":
					Unported.reached("ChangeState's anim from a common file")
			Op.changeState_continue:
				stop = not Exp.eval_b(p[1][0], c)
			_:
				Unported.reached("ChangeState's parameter %d" % p[0])
	StateRunner.change_state(crun, v, a, ctrl, crun.char_data if self_state else null)
	return stop


# targetBind.Run, targetState.Run, targetFacing.Run, targetLifeAdd.Run and targetPowerAdd.Run (bytecode.go 9690-9895,
# 10016-10040): the parameters in stored order, then the Char function; an index is IKEMEN GO's own
static func _target(type: String, params: Array, c: Entity) -> void:
	var ids := {"targetBind": [Op.targetBind_id, Op.targetBind_redirectid],
		"targetState": [Op.targetState_id, Op.targetState_redirectid],
		"targetFacing": [Op.targetFacing_id, Op.targetFacing_redirectid],
		"targetLifeAdd": [Op.targetLifeAdd_id, Op.targetLifeAdd_redirectid],
		"targetPowerAdd": [Op.targetPowerAdd_id, Op.targetPowerAdd_redirectid],
		"targetVelSet": [Op.targetVelSet_id, Op.targetVelSet_redirectid]}
	var axes := [] # TargetVelSet's
	var crun := _redirected(c, params, ids[type][1], type[0].to_upper() + type.substr(1))
	if crun == null:
		return
	crun.tg_begin()
	for p in params:
		var x: PackedByteArray = p[1][0]
		if p[0] == ids[type][0]:
			crun.tg_id = Exp.eval_i(x, c)
			continue
		match [type, p[0]]:
			["targetBind", Op.targetBind_time]:
				crun.tg_time = Exp.eval_i(x, c)
			["targetBind", Op.targetBind_pos]:
				for i in p[1].size():
					crun.tg_pos[i] = Exp.eval_f(p[1][i], c)
			["targetState", Op.targetState_value], ["targetFacing", Op.targetFacing_value], \
			["targetLifeAdd", Op.targetLifeAdd_value], ["targetPowerAdd", Op.targetPowerAdd_value]:
				crun.tg_value = Exp.eval_i(x, c)
			["targetVelSet", Op.targetVelSet_x], ["targetVelSet", Op.targetVelSet_y]:
				axes.append(0 if p[0] == Op.targetVelSet_x else 1)
				crun.tg_pos[axes[-1]] = Exp.eval_f(x, c)
			["targetLifeAdd", Op.targetLifeAdd_kill]:
				crun.tg_kill = Exp.eval_b(x, c)
			["targetLifeAdd", Op.targetLifeAdd_absolute]:
				crun.tg_absolute = Exp.eval_b(x, c)
			_:
				Unported.reached("%s's parameter %d" % [type, p[0]])
	match type:
		"targetBind":
			crun.target_bind()
		"targetState":
			crun.target_state()
		"targetFacing":
			crun.target_facing()
		"targetLifeAdd":
			crun.target_life_add()
		"targetPowerAdd":
			crun.target_power_add()
		"targetVelSet":
			for axis: int in axes:
				crun.target_vel_set(axis)


# bindToTarget.Run (bytecode.go 9774-9811): the parameters in stored order, then Char.bindToTarget
static func _bind_to_target(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.bindToTarget_redirectid, "BindToTarget")
	if crun == null:
		return
	crun.bt_begin()
	for p in params:
		match p[0]:
			Op.bindToTarget_id:
				crun.tg_id = Exp.eval_i(p[1][0], c)
			Op.bindToTarget_time:
				crun.tg_time = Exp.eval_i(p[1][0], c)
			Op.bindToTarget_pos:
				crun.tg_pos.x = Exp.eval_f(p[1][0], c)
				if p[1].size() > 1:
					crun.tg_pos.y = Exp.eval_f(p[1][1], c)
				if p[1].size() > 2:
					crun.tg_part = ["H", "M", ""][Exp.eval_i(p[1][2], c)]
			_:
				Unported.reached("BindToTarget's parameter %d" % p[0])
				return
	crun.bind_to_target()


# pause.Run (bytecode.go 10421-10447): the parameters in stored order, then Char.setPauseTime
static func _pause(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.pause_redirectid, "Pause")
	if crun == null:
		return
	crun.pause_begin()
	for p in params:
		var x: PackedByteArray = p[1][0]
		match p[0]:
			Op.pause_time:
				crun.sp_time = Exp.eval_i(x, c)
			Op.pause_movetime:
				crun.sp_move_time = Exp.eval_i(x, c)
			Op.pause_pausebg:
				crun.world.pause_bg = Exp.eval_b(x, c)
			Op.pause_endcmdbuftime:
				crun.world.pause_end_cmd_buf_time = Exp.eval_i(x, c)
	crun.set_pause_time(crun.sp_time, crun.sp_move_time)


# superPause.Run (bytecode.go 10463-10553): the parameters in stored order, poweradd and sound taking effect as they are
# read, then its spark and Char.setSuperPauseTime; brightness is IKEMEN GO's own and stops the run by name
static func _super_pause(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.superPause_redirectid, "SuperPause")
	if crun == null:
		return
	crun.sp_begin()
	for p in params:
		var x: PackedByteArray = p[1][0]
		match p[0]:
			Op.superPause_time:
				crun.sp_time = Exp.eval_i(x, c)
			Op.superPause_movetime:
				crun.sp_move_time = Exp.eval_i(x, c)
			Op.superPause_pausebg:
				crun.world.super_pause_bg = Exp.eval_b(x, c)
			Op.superPause_endcmdbuftime:
				crun.world.super_end_cmd_buf_time = Exp.eval_i(x, c)
			Op.superPause_darken:
				crun.world.super_brightness = 0.5 if Exp.eval_b(x, c) else 1.0
			Op.superPause_anim:
				crun.sp_ffx = x.get_string_from_utf8()
				crun.sp_anim = Exp.eval_i(p[1][1], c)
			Op.superPause_pos:
				for i in p[1].size():
					crun.sp_pos[i] = Exp.eval_f(p[1][i], c)
			Op.superPause_p2defmul:
				crun.sp_set_p2_def_mul(Exp.eval_f(x, c))
			Op.superPause_poweradd:
				crun.power_add(Exp.eval_i(x, c))
			Op.superPause_unhittable:
				crun.sp_unhittable = Exp.eval_b(x, c)
			Op.superPause_sound:
				crun.sp_sound_begin()
				crun.snd_ffx = x.get_string_from_utf8()
				crun.snd_group = Exp.eval_i(p[1][1], c)
				if p[1].size() > 2:
					crun.snd_number = Exp.eval_i(p[1][2], c)
				crun.play_sound()
			_:
				Unported.reached("SuperPause's parameter %d" % p[0])
	crun.super_pause()


# explod.Run (bytecode.go 6186-6502): the parameters in stored order, then its place and its action
static func _explod(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.explod_redirectid, "Explod")
	if crun == null or not crun.explod_begin():
		return
	var made := crun.explod
	for p in params:
		var v: Array = p[1]
		match p[0]:
			Op.explod_anim:
				made.set_anim(v[0].get_string_from_utf8(), Exp.eval_i(v[1], c))
			Op.explod_ownpal:
				made.own_pal = Exp.eval_b(v[0], c)
			Op.explod_id:
				made.id = maxi(0, Exp.eval_i(v[0], c))
			Op.explod_facing:
				made.set_facing(Exp.eval_i(v[0], c))
			Op.explod_vfacing:
				made.set_vfacing(Exp.eval_i(v[0], c))
			Op.explod_pos:
				for i in v.size():
					made.relative[i] = Exp.eval_f(v[i], c)
			Op.explod_random:
				for i in v.size():
					crun.explod_random(i, Exp.eval_f(v[i], c))
			Op.explod_postype:
				made.postype = POSTYPES[Exp.eval_i(v[0], c)]
			Op.explod_space:
				made.space = SPACES[Exp.eval_i(v[0], c)]
			Op.explod_velocity:
				for i in v.size():
					made.velocity[i] = Exp.eval_f(v[i], c)
			Op.explod_accel:
				for i in v.size():
					made.accel[i] = Exp.eval_f(v[i], c)
			Op.explod_scale:
				for i in v.size():
					made.scale[i] = Exp.eval_f(v[i], c)
			Op.explod_bindtime:
				made.bind_time = Exp.eval_i(v[0], c)
			Op.explod_removetime:
				made.remove_time = Exp.eval_i(v[0], c)
			Op.explod_supermove:
				made.super_move_time = -1 if Exp.eval_b(v[0], c) else 0
			Op.explod_supermovetime:
				made.super_move_time = Exp.eval_i(v[0], c)
			Op.explod_pausemovetime:
				made.pause_move_time = Exp.eval_i(v[0], c)
			Op.explod_sprpriority:
				made.sprpriority = Exp.eval_i(v[0], c)
			Op.explod_ontop:
				made.set_ontop(Exp.eval_b(v[0], c))
			Op.explod_under:
				made.under = Exp.eval_b(v[0], c)
			Op.explod_shadow:
				for i in v.size():
					made.shadow[i] = Exp.eval_i(v[i], c)
			Op.explod_removeongethit:
				made.remove_on_get_hit = Exp.eval_b(v[0], c)
			Op.explod_trans:
				made.alpha.x = clampi(Exp.eval_i(v[0], c), 0, 255)
				made.alpha.y = clampi(Exp.eval_i(v[1], c), 0, 255)
				made.trans = TRANS[Exp.eval_i(v[2], c)]
			Op.explod_ignorehitpause:
				made.ignore_hit_pause = Exp.eval_b(v[0], c)
			_:
				Unported.reached("Explod's parameter %d" % p[0])
	crun.explod_end()


# modifyExplod.Run (bytecode.go 6588-7198): each parameter worked out once and put into every explod of the id, which are looked for at the
# first one after it; then, when one was a postype, their place again
static func _modify_explod(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.modifyExplod_redirectid, "ModifyExplod")
	if crun == null:
		return
	var mugen := c.st_wgi().mugen_character()
	var asked := -1
	var placed := false
	var found: Array[Explod] = []
	for p in params:
		var v: Array = p[1]
		if p[0] == Op.explod_id:
			asked = Exp.eval_i(v[0], c)
			continue
		if found.is_empty():
			found = crun.explods_with_id(asked)
			if found.is_empty():
				return
		if p[0] in AFTER_POSTYPE and mugen and not placed:
			continue
		match p[0]:
			Op.explod_postype:
				placed = true
				var postype: String = POSTYPES[Exp.eval_i(v[0], c)]
				for x in found:
					if mugen:
						x.start_over(postype)
					else:
						x.postype = postype
			Op.explod_space:
				var space: String = SPACES[Exp.eval_i(v[0], c)]
				for x in found:
					x.space = space
			Op.explod_facing:
				var to := Exp.eval_f(v[0], c)
				for x in found:
					if mugen:
						x.turn_if_right(to)
					else:
						x.relative_facing = to
			Op.explod_vfacing:
				var to := Exp.eval_f(v[0], c)
				for x in found:
					if mugen:
						x.turn_if_upright(to)
					else:
						x.vfacing = to
			Op.explod_pos, Op.explod_velocity, Op.explod_accel, Op.explod_scale:
				var field: String = EXPLOD_VECTORS[p[0]]
				for i in v.size():
					var to := Exp.eval_f(v[i], c)
					for x in found:
						x[field][i] = to
			Op.explod_random:
				for i in v.size():
					var part := crun.random_part(Exp.eval_f(v[i], c))
					for x in found:
						x.relative[i] += part
			Op.explod_bindtime:
				var ticks := Exp.eval_i(v[0], c)
				for x in found:
					x.bind_for(ticks if mugen else x.from_now(ticks))
			Op.explod_removetime:
				var ticks := Exp.eval_i(v[0], c)
				for x in found:
					x.remove_time = ticks if mugen else x.from_now(ticks)
			Op.explod_supermove:
				var moves := Exp.eval_b(v[0], c)
				for x in found:
					x.super_move_time = -1 if moves else 0
			Op.explod_supermovetime:
				var ticks := Exp.eval_i(v[0], c)
				for x in found:
					x.super_move_time = ticks if mugen else x.from_now(ticks)
			Op.explod_pausemovetime:
				var ticks := Exp.eval_i(v[0], c)
				for x in found:
					x.pause_move_time = ticks if mugen else x.from_now(ticks)
			Op.explod_sprpriority:
				var priority := Exp.eval_i(v[0], c)
				for x in found:
					x.sprpriority = priority
			Op.explod_ontop:
				var on := Exp.eval_b(v[0], c)
				for x in found:
					x.set_ontop(on)
			Op.explod_under:
				var on := Exp.eval_b(v[0], c)
				for x in found:
					x.under = x.under or on
			Op.explod_shadow:
				for i in v.size():
					var to := Exp.eval_i(v[i], c)
					for x in found:
						x.shadow[i] = to
			Op.explod_removeongethit:
				var on := Exp.eval_b(v[0], c)
				for x in found:
					x.remove_on_get_hit = on
			Op.explod_trans:
				var alpha := Vector2i(clampi(Exp.eval_i(v[0], c), 0, 255), clampi(Exp.eval_i(v[1], c), 0, 255))
				var trans: String = TRANS[Exp.eval_i(v[2], c)]
				for x in found:
					x.alpha = alpha
					x.trans = trans
			Op.explod_ignorehitpause:
				var on := Exp.eval_b(v[0], c)
				for x in found:
					x.ignore_hit_pause = on
			Op.explod_ownpal: # changes nothing
				pass
			Op.explod_anim when mugen: # nor does anim for a MUGEN character
				pass
			_:
				Unported.reached("ModifyExplod's parameter %d" % p[0])
				return
	if placed:
		for x in found:
			x.place(crun)


# gameMakeAnim.Run (bytecode.go 7214-7275): the parameters in stored order, then its place and its action
static func _game_make_anim(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.gameMakeAnim_redirectid, "GameMakeAnim")
	if crun == null or not crun.game_anim_begin():
		return
	for p in params:
		var v: Array = p[1]
		match p[0]:
			Op.gameMakeAnim_pos:
				for i in v.size():
					crun.explod.relative[i] = Exp.eval_f(v[i], c)
			Op.gameMakeAnim_random:
				for i in v.size():
					crun.explod_random(i, Exp.eval_f(v[i], c))
			Op.gameMakeAnim_under:
				crun.explod.layer = 0 if Exp.eval_b(v[0], c) else 1
			Op.gameMakeAnim_anim:
				crun.explod.set_anim(v[0].get_string_from_utf8(), Exp.eval_i(v[1], c))
			_:
				Unported.reached("GameMakeAnim's parameter %d" % p[0])
	crun.game_anim_end()


# projectile.Run (bytecode.go 8098-8421): the parameters in stored order, any other than its own its HitDef's, then its place and its action
static func _projectile(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.projectile_redirectid, "Projectile")
	if crun == null or not crun.proj_begin():
		return
	var shot := crun.projectile
	for p in params:
		var v: Array = p[1]
		match p[0]:
			Op.projectile_postype:
				shot.postype = POSTYPES[Exp.eval_i(v[0], c)]
			Op.projectile_projid:
				shot.id = Exp.eval_i(v[0], c)
			Op.projectile_projremove:
				shot.remove = Exp.eval_b(v[0], c)
			Op.projectile_projremovetime:
				shot.remove_time = Exp.eval_i(v[0], c)
			Op.projectile_projshadow:
				for i in v.size():
					shot.shadow[i] = Exp.eval_i(v[i], c)
			Op.projectile_projmisstime:
				shot.miss_time = Exp.eval_i(v[0], c)
			Op.projectile_projhits:
				shot.hits = Exp.eval_i(v[0], c)
			Op.projectile_projpriority:
				shot.priority = Exp.eval_i(v[0], c)
			Op.projectile_velocity:
				for i in v.size():
					shot.velocity[i] = Exp.eval_f(v[i], c)
			Op.projectile_projscale:
				for i in v.size():
					shot.scale[i] = Exp.eval_f(v[i], c)
			Op.projectile_offset:
				for i in v.size():
					shot.offset[i] = Exp.eval_f(v[i], c)
			Op.projectile_projsprpriority:
				shot.sprpriority = Exp.eval_i(v[0], c)
			Op.projectile_projstagebound:
				shot.stage_bound = Exp.eval_i(v[0], c)
			Op.projectile_projedgebound:
				shot.edge_bound = Exp.eval_i(v[0], c)
			Op.projectile_projheightbound:
				for i in v.size():
					shot.height_bound[i] = Exp.eval_i(v[i], c)
			Op.projectile_projanim:
				shot.set_anim(v[0].get_string_from_utf8(), Exp.eval_i(v[1], c))
			_:
				_hit_def_param(shot.hitdef, p, c, crun, "Projectile")
	crun.proj_end()


# helper.Run (bytecode.go 5612-5745)
static func _helper(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.helper_redirectid, "Helper")
	if crun == null or not crun.helper_begin():
		return
	var made := crun.helper
	for p in params:
		var v: Array = p[1]
		match p[0]:
			Op.helper_helpertype:
				if Exp.eval_i(v[0], c) != 1:
					Unported.reached("Helper's helpertype other than normal")
					return
			Op.helper_name:
				pass
			Op.helper_postype:
				made.postype = POSTYPES[Exp.eval_i(v[0], c)]
			Op.helper_ownpal:
				made.entity.own_palette = Exp.eval_b(v[0], c)
			Op.helper_stateno:
				made.state_no = Exp.eval_i(v[0], c)
			Op.helper_facing:
				made.facing = Exp.eval_i(v[0], c)
			Op.helper_id:
				made.entity.helper_id = Exp.eval_i(v[0], c)
			Op.helper_pausemovetime:
				made.entity.pause_move_time = Exp.eval_i(v[0], c)
			Op.helper_supermovetime:
				made.entity.super_move_time = Exp.eval_i(v[0], c)
			Op.helper_pos:
				for i in v.size():
					made.pos[i] = Exp.eval_f(v[i], c)
			Op.helper_keyctrl:
				for x in v:
					made.key_control(Exp.eval_i(x, c))
			Op.helper_size_head_pos, Op.helper_size_mid_pos:
				for i in v.size():
					made.size("size.%s.pos.%s" % ["head" if p[0] == Op.helper_size_head_pos else "mid", "xy"[i]], Exp.eval_f(v[i], c))
			Op.helper_size_proj_doscale:
				made.size("size.proj.doscale", Exp.eval_i(v[0], c))
			_:
				if not HELPER_SIZES.has(p[0]):
					Unported.reached("Helper's parameter %d" % p[0])
					return
				made.size(HELPER_SIZES[p[0]], Exp.eval_f(v[0], c))
	crun.helper_end()


# bindToParent.Run and bindToRoot.Run (bytecode.go 11429-11518), whose parameters are the same
static func _bind_to(type: String, params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.bindToParent_redirectid, type)
	if crun == null:
		return
	crun.tg_begin()
	for p in params:
		match p[0]:
			Op.bindToParent_time:
				crun.tg_time = Exp.eval_i(p[1][0], c)
			Op.bindToParent_facing:
				crun.set_bind_facing(Exp.eval_i(p[1][0], c))
			Op.bindToParent_pos:
				for i in p[1].size():
					crun.tg_pos[i] = Exp.eval_f(p[1][i], c)
	if type == "bindToParent":
		crun.bind_to_parent()
	else:
		crun.bind_to_root()


# makeDust.Run (bytecode.go 10916-10967)
static func _make_dust(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.makeDust_redirectid, "MakeDust")
	if crun == null:
		return
	crun.dust_begin()
	for p in params:
		match p[0]:
			Op.makeDust_spacing:
				crun.dust_every = Exp.eval_i(p[1][0], c)
			Op.makeDust_pos:
				for i in p[1].size():
					crun.dust_pos[i] = Exp.eval_f(p[1][i], c)
			Op.makeDust_pos2: # never shown (Entity.dust_end); one that draws a random or assigns is refused
				pass
			_:
				Unported.reached("MakeDust's parameter %d" % p[0])
	crun.dust_end()


# palFX.Run (bytecode.go 6019-6050)
static func _pal_fx(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.palFX_redirectid, "PalFX")
	if crun == null or not crun.own_palette: # one that shows another's effect cannot set it (bytecode.go 6025)
		return
	crun.palfx.begin(c.st_wgi())
	for p in params:
		_palfx_param(crun.palfx, p, c)


# palFX.runSub (bytecode.go 5948-6017), one parameter of a palette effect
static func _palfx_param(fx: Object, p: Array, c: Entity) -> void:
	var v: Array = p[1]
	match p[0]:
		Op.palFX_time:
			fx.time = Exp.eval_i(v[0], c)
		Op.palFX_color:
			fx.set_color(Exp.eval_f(v[0], c))
		Op.palFX_add:
			for i in 3:
				fx.add[i] = Exp.eval_i(v[i], c)
		Op.palFX_mul:
			for i in 3:
				fx.mul[i] = Exp.eval_i(v[i], c)
		Op.palFX_sinadd:
			for i in 3:
				fx.sinadd[i] = Exp.eval_i(v[i], c)
			fx.set_sin_period(Exp.eval_i(v[3], c) if v.size() > 3 else 0) # IKEMEN GO works it out first, and twice: one that draws a random or assigns is refused
		Op.palFX_invertall:
			fx.invertall = Exp.eval_b(v[0], c)
		_:
			Unported.reached("a palette effect's parameter %d" % p[0])


# afterImage.Run (bytecode.go 7385-7413)
static func _after_image(params: Array, c: Entity) -> void:
	var crun := _redirected(c, params, Op.afterImage_redirectid, "AfterImage")
	if crun == null:
		return
	crun.after_image_begin()
	var ai := crun.after_image
	for p in params:
		var v: Array = p[1]
		match p[0]:
			Op.afterImage_time:
				ai.time = Exp.eval_i(v[0], c)
			Op.afterImage_length:
				ai.length = Exp.eval_i(v[0], c)
			Op.afterImage_timegap:
				ai.timegap = maxi(1, Exp.eval_i(v[0], c))
			Op.afterImage_framegap:
				ai.framegap = Exp.eval_i(v[0], c)
			Op.afterImage_trans:
				ai.alpha = Vector2i(Exp.eval_i(v[0], c), Exp.eval_i(v[1], c)) # trans's own: the parameter alpha is outside the scope
				ai.trans = TRANS[Exp.eval_i(v[2], c)]
			Op.afterImage_palcolor:
				ai.set_color(Exp.eval_i(v[0], c))
			Op.afterImage_palinvertall:
				ai.pal_invert = Exp.eval_b(v[0], c)
			Op.afterImage_palbright:
				for i in v.size():
					ai.pal_bright[i] = Exp.eval_i(v[i], c)
			Op.afterImage_palcontrast:
				for i in v.size():
					ai.pal_contrast[i] = Exp.eval_i(v[i], c)
			Op.afterImage_palpostbright:
				for i in v.size():
					ai.pal_postbright[i] = Exp.eval_i(v[i], c)
			Op.afterImage_paladd:
				for i in v.size():
					ai.pal_add[i] = Exp.eval_i(v[i], c)
			Op.afterImage_palmul:
				for i in v.size():
					ai.pal_mul[i] = Exp.eval_f(v[i], c)
			Op.afterImage_ignorehitpause:
				ai.ignore_hit_pause = Exp.eval_b(v[0], c)
			_:
				Unported.reached("AfterImage's parameter %d" % p[0])
	ai.setup()


# envShake.Run (bytecode.go 10302-10337): the shake set anew
static func _env_shake(params: Array, c: Entity) -> void:
	var shake := c.world.env_shake
	shake.clear()
	for p in params:
		match p[0]:
			Op.envShake_time:
				shake.time = Exp.eval_i(p[1][0], c)
			Op.envShake_ampl:
				shake.set_ampl(Exp.eval_i(p[1][0], c), c.local_scale)
			Op.envShake_freq:
				shake.freq = maxf(0.0, Exp.eval_f(p[1][0], c))
			Op.envShake_phase:
				shake.phase = clampf(Exp.eval_f(p[1][0], c), -180.0, 180.0)
			_:
				Unported.reached("EnvShake's parameter %d" % p[0])
	shake.start()


# posAdd.Run (bytecode.go 5822-5853): x, y and z times the redirect's scale (Entity.pos_add_x and the others)
static func _pos_add(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.posSet_redirectid, "PosAdd")
	if crun == null:
		return false
	var redirscale := Support.f32(c.local_scale / crun.local_scale)
	for p in params:
		match p[0]:
			Op.posSet_x:
				crun.pos_add_x(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))
			Op.posSet_y:
				crun.pos_add_y(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))
			Op.posSet_z:
				crun.pos_add_z(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))
	return false


# offset.Run (bytecode.go 11632-11649): each of the two alone, times the scale of the character that runs it
static func _offset(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.offset_redirectid, "Offset")
	if crun == null:
		return false
	for p in params:
		match p[0]:
			Op.offset_x:
				crun.offset.x = Support.f32(Exp.eval_f(p[1][0], c) * c.local_scale)
			Op.offset_y:
				crun.offset.y = Support.f32(Exp.eval_f(p[1][0], c) * c.local_scale)
	return false


# velAdd.Run (bytecode.go 5882-5900): plus the value times the redirect's scale; velMul.Run (5906-5923): times the
# value
static func _vel_add_mul(params: Array, c: Entity, mul: bool) -> bool:
	var crun := _redirected(c, params, Op.posSet_redirectid, "VelMul" if mul else "VelAdd")
	if crun == null:
		return false
	var redirscale := Support.f32(c.local_scale / crun.local_scale)
	for p in params:
		var axis: int = {Op.posSet_x: 0, Op.posSet_y: 1, Op.posSet_z: 2}.get(p[0], -1)
		if axis < 0:
			continue
		var v := Exp.eval_f(p[1][0], c)
		if mul:
			crun.vel[axis] = Support.f32(crun.vel[axis] * v)
		else:
			crun.vel[axis] = Support.f32(crun.vel[axis] + Support.f32(v * redirscale))
	return false


# stateTypeSet.Run (bytecode.go 10645-10663): each packed value by IKEMEN GO's constants (ST_ and MT_)
static func _state_type_set(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.stateTypeSet_redirectid, "StateTypeSet")
	if crun == null:
		return false
	var types := {1: "S", 2: "C", 4: "A", 8: "L", 16: "N"}
	for p in params:
		match p[0]:
			Op.stateTypeSet_statetype:
				crun.state_type = _flag(types, Exp.eval_i(p[1][0], c), "StateTypeSet's statetype")
			Op.stateTypeSet_movetype:
				crun.move_type = _flag({1 << 15: "I", 1 << 16: "H", 1 << 17: "A"}, Exp.eval_i(p[1][0], c),
						"StateTypeSet's movetype")
			Op.stateTypeSet_physics:
				crun.physics = _flag(types, Exp.eval_i(p[1][0], c), "StateTypeSet's physics")
	return false


# assertSpecial.Run (bytecode.go 5035-5078): each flag set on the entity, or a global one (flag_g) on the world, or
# cleared when enabled is false. Not ported: the other flags and noko.
static func _assert_special(params: Array, c: Entity) -> bool:
	var crun := _redirected(c, params, Op.assertSpecial_redirectid, "AssertSpecial")
	if crun == null:
		return false
	var enable := true
	for p in params:
		match p[0]:
			Op.assertSpecial_enabled:
				enable = Exp.eval_b(p[1][0], c)
			Op.assertSpecial_flag: # evalI64 of a constant: those ported fit an int32 (appendValue writes them so)
				match Exp.eval_i(p[1][0], c):
					ASF_NOWALK:
						crun.no_walk = enable
					ASF_NOAUTOTURN:
						crun.no_auto_turn = enable
					ASF_NOAIRGUARD:
						crun.no_air_guard = enable
					ASF_NOCROUCHGUARD:
						crun.no_crouch_guard = enable
					ASF_NOSTANDGUARD:
						crun.no_stand_guard = enable
					ASF_UNGUARDABLE:
						crun.unguardable = enable
					ASF_NOJUGGLECHECK:
						crun.no_juggle_check = enable
					ASF_INVISIBLE:
						crun.invisible = enable
					ASF_NOSHADOW:
						pass # no shadow is drawn yet
					var other:
						Unported.reached("AssertSpecial's flag %d" % other)
			Op.assertSpecial_flag_g:
				match Exp.eval_i(p[1][0], c):
					GSF_INTRO:
						c.world.assert_intro = enable
					GSF_TIMERFREEZE:
						c.world.assert_timer_freeze = enable
					GSF_NOBARDISPLAY:
						c.world.assert_no_bar_display = enable
					GSF_NOBG:
						c.world.assert_no_bg = enable
					GSF_NOFG:
						c.world.assert_no_fg = enable
					GSF_NOMUSIC:
						c.world.assert_no_music = enable
					GSF_NOKOSLOW:
						c.world.assert_no_ko_slow = enable
					GSF_NOKOSND:
						c.world.assert_no_ko_snd = enable
					GSF_ROUNDNOTOVER:
						c.world.assert_round_not_over = enable
					GSF_GLOBALNOSHADOW:
						pass # no shadow is drawn yet
					var other:
						Unported.reached("AssertSpecial's global flag %d" % other)
			_:
				Unported.reached("AssertSpecial's parameter %d" % p[0])
	return false


static func _flag(names: Dictionary, v: int, what: String) -> String:
	if not names.has(v):
		Unported.reached("%s %d" % [what, v])
		return ""
	return names[v]


# changeAnim.Run (bytecode.go 5480-5524): elem comes before value, which changes the animation and then, if elem was
# given, sets the element. Not ported: elemtime (IKEMEN GO's only, outside the scope), animplayerno, spriteplayerno,
# readplayerid, and an anim from a common file. changeAnim2.Run (5529-5567) is the same but for whose action it is: the
# state owner's.
static func _change_anim(params: Array, c: Entity, of_state_owner := false) -> bool:
	var crun := _redirected(c, params, Op.changeAnim_redirectid, "ChangeAnim2" if of_state_owner else "ChangeAnim")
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
				if of_state_owner:
					crun.change_anim2(Exp.eval_i(p[1][1], c))
				else:
					crun.change_anim(Exp.eval_i(p[1][1], c))
				if setelem:
					crun.set_anim_elem(elem)
			_:
				Unported.reached("ChangeAnim's parameter %d" % p[0])
	return false


# stateDef.Run (bytecode.go 4891-4942), from StateBytecode.init, which sets sys.workingState first: the Statedef's
# parameters, in stored order
static func enter(e: Entity, params: Array, old_pow: bool, pool: PackedStringArray, file: String) -> void:
	Exp.old_pow = old_pow
	Exp.pool = pool
	Coverage.file = file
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
			Op.stateDef_facep2: # the value, then shouldFaceP2 (nofacep2 is not ported), then the turn
				if Exp.eval_b(p[1][0], e) and e.should_face_p2():
					e.set_facing(-e.facing)
			Op.stateDef_poweradd:
				e.power_add(Exp.eval_i(p[1][0], e))
			Op.stateDef_sprpriority: # and layerNo 0: there are no layers yet
				e.spr_priority = Exp.eval_i(p[1][0], e)
			_:
				Unported.reached("the Statedef parameter %d" % p[0])
