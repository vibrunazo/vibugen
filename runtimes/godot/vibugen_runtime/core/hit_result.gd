# A hit's result: IKEMEN GO's Char.hitResultCheck (char.go 10792-11716) for a player's HitDef or a projectile's against a player, and
# the ends of CharList.hitDetectionPlayer (13535-13657) and hitDetectionProjectile (13816-13829) that act on it. A port of IKEMEN GO's code, under IKEMEN GO's
# MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Ported: a hit (hitResult 1) on a getter
# standing, crouching, in the air or lying down, with a fall or without, a KO, a guarded hit (hitResult 2), and a hit of
# type None (hitResult -1), and a ReversalDef that reverses an attack (-1 too). Every other arm a character can reach stops the run by
# name with its step (docs/port-map.md lists them): KeepState, a score. HitOverride's slots are asked here too, and Char.tick changes the state.
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const HitDef = preload("res://vibugen_runtime/core/hit_def.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")

const MC_HIT := 0
const MC_GUARDED := 1
const MC_REVERSED := 2
const HT_NONE := 0
const HT_TRIP := 3


static func _stop(what: String) -> int:
	Unported.reached("hitResultCheck: " + what)
	return 0


static func _stop_hit(what: String) -> bool:
	_stop(what)
	return false


# Char.hitResultCheck (char.go 10792-11716), c the attacker, for its own HitDef or for that of its projectile proj, whose place, facing
# and attack multipliers count then in place of c's. What a hit does to the attacker, a projectile's leaves out: its sprite priority, its
# facing, its targets of the HitDef, the corner push and hitonce's drop of the other targets
static func check(c, getter, proj = null) -> int:
	var hd = c.hitdef
	var attack_mul: Array = c.attack_mul
	var pos_diff := Vector3.ZERO # from c to the projectile, in the projectile's units (10807-10811)
	if proj != null:
		hd = proj.hitdef
		attack_mul = proj.attack_mul
		pos_diff = proj.pos - c.pos * Support.f32(c.local_scale / proj.local_scale)
		if c.state_type == "L": # one lying down hits with no projectile (10813-10817)
			c.hitdef.ltypehit = true
			return 0
	# p2stateno's and p1stateno's early returns (10821-10834)
	if getter.changing_state and getter.state_owner_player_no() != hd.state_pn:
		if getter.get_hit:
			if hd.p2stateno >= 0:
				return 0
		elif getter.act_tmp > 0:
			return 0
	if hd.p1stateno >= 0 and (c.get_hit or c.changing_state and c.state_owner_player_no() != hd.state_pn):
		return 0
	if getter.get_hit and getter.ghv.attr & HitDef.AT_AT != 0:
		return 0
	var getter_in_combo: bool = (getter.move_type == "H" or getter.get_hit) and not getter.ghv.guarded
	# guard (10845-10882): the getter's guard flag, unless the attacker asserts unguardable; a getter hit earlier this tick
	# only if that hit was guarded. AssertSpecial's autoguard is IKEMEN GO's own, refused
	var canguard: bool = not c.unguardable and getter.guard_flag and (not getter.get_hit or getter.ghv.guarded)
	var hit_result := 1
	getter.ghv.kill = hd.kill
	if canguard:
		if hd.guardflag & HitDef.HF_H != 0 and getter.state_type == "S" or \
				hd.guardflag & HitDef.HF_L != 0 and getter.state_type == "C" or \
				hd.guardflag & HitDef.HF_A != 0 and getter.state_type == "A":
			# the guard, unless the getter would not survive it (10871-10879): then a hit with the guard's kill flag
			getter.ghv.kill = hd.guard_kill
			var gatk: float = Support.f32(attack_mul[0] * Support.f32(float(c.char_data.constants["data.attack"]) / 100.0))
			if getter.life > getter.compute_damage(hd.guarddamage, hd.guard_kill, false, gatk, c, true):
				hit_result = 2 # AssertSpecial's globalnoko, noko and noguardko, which also give it, are refused
			else:
				getter.ghv.guardko = true
	# a ReversalDef, or a hit of type None: hitResult -1, or -2 when guarded (10884-10895)
	if hd.reversal_attr > 0 or (hd.air_type if getter.state_type == "A" else hd.ground_type) == HT_NONE:
		hit_result = -hit_result
	if getter.ghv.damage >= getter.life:
		getter.ghv.kill = true
	# where the hit sends the getter, unless one of this tick has already changed its state (10903-10986)
	var p2s := false
	if not getter.changing_state or not getter.get_hit:
		var slot := _override_slot(c, getter, hd, proj != null)
		c.mhv_overridden = false
		if slot >= 0:
			# with p1stateno or p2stateno the HitDef misses, a projectile's does not (10930-10936; missonoverride is IKEMEN GO's own: -1)
			if proj == null and (hd.p1stateno >= 0 or hd.p2stateno >= 0):
				return 0
			c.mhv_overridden = true
			getter.hover_idx = slot
			hit_result = _overridden(getter, hd, hit_result)
		elif absi(hit_result) == 1 and hd.p2stateno >= 0 and not hd.keep_state:
			# p2stateno (10968-10983), a change of state made here and now, into the states of the character whose HitDef it is,
			# or the getter's own with p2getp1state 0
			var owner = c.world.char_data_of(hd.state_pn) if hd.p2getp1state else getter.char_data
			if StateRunner.state_change_1(getter, hd.p2stateno, owner):
				getter.move_type = "H"
				getter.ctrl = false
				p2s = true
				getter.hover_idx = -1
	var unguarded: bool = absi(hit_result) == 1
	if proj == null:
		c.hitdef_targets_buffer.append(getter.id)
	var ghvset: bool = not getter.get_hit or not getter.changing_state or p2s
	var ghv = getter.ghv
	if ghvset:
		ghv.hitid = hd.id
		ghv.playerno = hd.playerno
		ghv.playerid = hd.playerid
		ghv.teamside = hd.teamside
		ghv.projid = hd.projid
		ghv.keepstate = hd.keep_state
		ghv.groundtype = hd.ground_type
		ghv.airtype = hd.air_type
		ghv.hit_type = ghv.airtype if getter.state_type == "A" else ghv.groundtype
		if proj == null and hd.p1sprpriority != HitDef.IERR:
			c.spr_priority = hd.p1sprpriority
		getter.spr_priority = hd.p2sprpriority
	# the attacker's facing (11015-11027), as it is for a guarded hit and one of type None
	var byf: float = c.facing if proj == null else proj.facing
	if hit_result != 1 or proj != null:
		pass
	elif hd.p1getp2facing != 0:
		byf = getter.facing
		if hd.p1getp2facing < 0:
			byf *= -1
	elif hd.p1facing < 0:
		byf *= -1
	if hit_result > 0 and not _get_hit(c, getter, hd, attack_mul, c.pos + pos_diff, byf, ghvset, p2s, getter_in_combo,
			hit_result == 2):
		return 0
	# the hits received (11451-11455): a reversal adds its numhits too, where one of type None adds none: of c's own
	# HitDef's type None, a projectile's hit too. The fight screen's combo count is not ported
	if unguarded and (ghvset or getter.get_hit) and getter.hover_idx < 0 and \
			(c.hitdef.air_type if getter.state_type == "A" else c.hitdef.ground_type) != HT_NONE:
		getter.received_hits += hd.numhits
	# the score (11450-11461)
	if unguarded and (not is_nan(hd.score[0]) or not is_nan(hd.score[1])):
		return _stop("a HitDef's score")
	# the hit's spark and sound or the guard's (11538-11572). A reversal's spark is the one reversed's
	var spark_at := _spark_offset(c, getter, hd) if proj == null else _projectile_spark_offset(c, hd, proj, pos_diff)
	var p1 = getter if hd.reversal_attr > 0 else c
	var sparkno: int = hd.sparkno if unguarded else hd.guard_sparkno
	if sparkno >= 0:
		c.spawn_spark(sparkno, hd.sparkno_ffx if unguarded else hd.guard_sparkno_ffx, spark_at,
				Support.I32_MIN, p1)
	var sound: Array = hd.hitsound if unguarded else hd.guardsound
	if sound[0] >= 0 and sound[1] >= 0:
		c.snd_begin()
		c.snd_ffx = hd.hitsound_ffx if unguarded else hd.guardsound_ffx
		c.snd_group = sound[0]
		c.snd_number = sound[1]
		c.snd_channel = hd.hitsound_channel if unguarded else hd.guardsound_channel
		c.play_sound()
	# the targets (11576-11605): the attacker's, a helper's own and not its player's. One that a HitOverride takes is none
	var overridden: bool = getter.hover_idx >= 0
	if not overridden:
		if proj == null and hd.hitonce > 0:
			c.target_drop_keep(getter.id)
		c.add_target(getter.id)
		ghv.add_id(c.id, int(c.char_data.constants["data.airjuggle"]))
	if not ghvset:
		return hit_result
	getter.p1_facing = 0.0
	if overridden: # 11632-11635
		pass
	elif unguarded:
		_after_unguarded(c, getter, hd, proj != null, byf, hit_result)
	elif hit_result == 2 and proj == null and getter.helper_index == 0: # the corner push of a guard, standing, crouching or in the air (11705-11713)
		var veloff: float = hd.airguard_cornerpush_veloff if getter.state_type == "A" else hd.guard_cornerpush_veloff
		c.mhv_cornerpush_veloff = Support.f32(veloff * c.facing)
	if proj == null:
		byf = c.p1_facing if c.p1_facing != 0 else c.facing
	_invert_xvel(getter, byf)
	return hit_result


# Where a hit's spark goes, from the one it is made by, in c's units (11464-11531): the front of the one hit, less sparkxy; kept for
# MoveHitVar, made or not. A reversal measures it from the one reversed to the reverser, and adds the y of the reversed HitDef's
# (11497-11499, 11541)
static func _spark_offset(c, getter, hd) -> Array:
	var off := [0.0, 0.0]
	var reversal: bool = hd.reversal_attr > 0
	var p1 = getter if reversal else c
	var p2 = c if reversal else getter
	off[0] = Support.f32(Support.f32(p2.pos.x * p2.local_scale) - Support.f32(p1.pos.x * p1.local_scale))
	if (p1.facing < 0) != (p2.facing < 0):
		off[0] = Support.f32(off[0] + Support.f32(Support.f32(p2.facing * p2.size_width[0]) * p2.local_scale))
	else:
		off[0] = Support.f32(off[0] - Support.f32(Support.f32(p2.facing * p2.size_width[1]) * p2.local_scale))
	off[0] = Support.f32(off[0] * p1.facing)
	off[0] = Support.f32(off[0] - Support.f32(hd.sparkxy[0] * c.local_scale))
	off[1] = Support.f32(off[1] + Support.f32(hd.sparkxy[1] * c.local_scale))
	if reversal:
		off[1] = Support.f32(off[1] + Support.f32(getter.hitdef.sparkxy[1] * c.local_scale))
	c.mhv_sparkxy = [Support.f32(off[0] / c.local_scale), Support.f32(off[1] / c.local_scale)]
	return c.mhv_sparkxy


# The same for a projectile's hit (11466-11511): from the projectile's axis, sparkxy the way it faces, wherever the one hit is
static func _projectile_spark_offset(c, hd, proj, pos_diff: Vector3) -> Array:
	var x := Support.f32(Support.f32(pos_diff.x * c.facing) * c.local_scale)
	x = Support.f32(x + Support.f32(hd.sparkxy[0] * proj.facing * c.facing * c.local_scale))
	var y := Support.f32(Support.f32(pos_diff.y * c.local_scale) + Support.f32(hd.sparkxy[1] * c.local_scale))
	return [Support.f32(x / c.local_scale), Support.f32(y / c.local_scale)]


# The getter's first HitOverride slot that takes the attack (char.go 10906-10944), or -1: one that is active, shares the attack's
# type, and whose S, C and A hold the attacker's state type, not its HitDef's; of a projectile, its HitDef's. guardflag and
# guardflag.not are IKEMEN GO's own
static func _override_slot(c, getter, hd, of_projectile: bool) -> int:
	var type: int = hd.attr & ~HitDef.ST_MASK
	var from: int = {"S": HitDef.ST_S, "C": HitDef.ST_C, "A": HitDef.ST_A, "L": 8}[c.state_type]
	if of_projectile:
		from = hd.attr & HitDef.ST_MASK
	for i in getter.hover.size():
		var ho: Array = getter.hover[i]
		if ho[2] != 0 and ho[0] & type != 0 and ho[0] & from != 0:
			return i
	return -1


# What the slot in hover_idx makes of the hit's result (char.go 10946-10966): forceair settles whether it is one of type None by
# the air's type, then puts a getter that did not guard in the air; and a guarded hit is a hit
static func _overridden(getter, hd, hit_result: int) -> int:
	if getter.hover[getter.hover_idx][3]:
		if hit_result > 0 and hd.air_type == HT_NONE or \
				hit_result < 0 and hd.ground_type == HT_NONE and hd.air_type != HT_NONE:
			hit_result = -hit_result
		if absi(hit_result) == 1:
			getter.state_type = "A"
	return 1 if hit_result > 0 else hit_result


# hitResultCheck's part for a hit not guarded (11638-11703), one of type None included: the facings, the fall's juggle
# points, p1stateno, PalFX, EnvShake and the corner push.
static func _after_unguarded(c, getter, hd, of_projectile: bool, byf: float, hit_result: int) -> void:
	var ghv = getter.ghv
	if not of_projectile and (hd.p1getp2facing != 0 or hd.p1facing < 0) and c.facing != byf:
		c.p1_facing = byf
	if hd.p2facing < 0:
		getter.p1_facing = byf
	elif hd.p2facing > 0:
		getter.p1_facing = -byf
	if getter.p1_facing == getter.facing:
		getter.p1_facing = 0.0
	ghv.facing = hd.p2facing
	if hd.p1stateno >= 0 and StateRunner.state_change_1(c, hd.p1stateno, c.world.char_data_of(hd.state_pn)):
		c.ctrl = false
	# the juggle points spent when the getter was falling before the hit or is after it (11655-11666), none under AssertSpecial's
	# nojugglecheck; the character's cost goes back to 0 either way, a projectile's own as its tick ends (Projectile.tick)
	if getter.prev_fall_flag or ghv.fallflag:
		if not c.no_juggle_check:
			var last: Array = ghv.targeted_by[ghv.targeted_by.size() - 1]
			last[1] = Support.i32(last[1] - (hd.air_juggle if of_projectile else c.juggle))
		if not of_projectile:
			c.juggle = 0
	if hd.palfx != null and hd.palfx.time > 0:
		getter.palfx.take(hd.palfx)
	if hd.envshake_time > 0:
		c.world.env_shake.start_hit(hd, c.local_scale)
	var veloff: float = hd.ground_cornerpush_veloff # standing or crouching; in the air, air's; lying, down's
	if getter.state_type == "A":
		veloff = hd.air_cornerpush_veloff
	elif getter.state_type == "L":
		veloff = hd.down_cornerpush_veloff
	if hit_result > 0 and not of_projectile and getter.helper_index == 0: # nobody is pushed back by a helper it hits (11693)
		c.mhv_cornerpush_veloff = Support.f32(veloff * c.facing)


# hitResultCheck's part for a getter that takes the hit or guards it (11029-11449), which type None skips: the
# GetHitVars, the get-hit flag, the damage, the KO, power, the counter hit and the counts; by_pos and byf the place and the facing of
# what hits, the attacker or its projectile, p2s a p2stateno taken. False when the run stopped by name.
static func _get_hit(c, getter, hd, attack_mul: Array, by_pos: Vector3, byf: float, ghvset: bool, p2s: bool, getter_in_combo: bool,
		guarded: bool) -> bool:
	var ghv = getter.ghv
	# the getter hit (11029-11421)
	if not guarded:
		getter.stop_sounds_on_get_hit()
	if getter.bind_to_id == c.id: # a hit by its holder ends the bind (11044-11046)
		getter.reset_bind()
	if hd.keep_state:
		return _stop_hit("KeepState")
	if ghvset:
		var scaleratio: float = Support.f32(c.local_scale / getter.local_scale)
		ghv.selective_reset(getter)
		ghv.attr = hd.attr
		ghv.guardflag = hd.guardflag
		ghv.hitid = hd.id
		ghv.playerno = hd.playerno
		ghv.playerid = hd.playerid
		ghv.teamside = hd.teamside
		ghv.projid = hd.projid
		ghv.xaccel = Support.f32(Support.f32(hd.xaccel * scaleratio) * -byf)
		ghv.yaccel = Support.f32(hd.yaccel * scaleratio)
		ghv.zaccel = Support.f32(hd.zaccel * scaleratio)
		ghv.groundtype = hd.ground_type
		ghv.airtype = hd.air_type
		if hd.forcenofall:
			ghv.fallflag = false
		ghv.hit_type = ghv.airtype if getter.state_type == "A" else ghv.groundtype
		if guarded:
			_guard_values(getter, hd, byf, scaleratio)
		else:
			_hit_values(c, getter, hd, byf, scaleratio, getter_in_combo)
		ghv.groundanimtype = hd.animtype
		ghv.airanimtype = hd.air_animtype
		ghv.fall_animtype = hd.fall_animtype
		ghv.animtype = getter.gethit_animtype()
		var snap := _snap(c, getter, hd, by_pos, byf, scaleratio, not guarded or getter.state_type == "A")
		# a snap with a time binds the getter, on the axes on which it moved it (11277-11297), unless a HitOverride takes it
		if hd.snaptime != 0 and getter.hover_idx < 0:
			getter.set_bind_to(c)
			getter.set_bind_time(hd.snaptime + int(hd.snaptime > 0 and c.act_tmp > -2))
			for i in 3:
				getter.bind_pos[i] = NAN if is_nan(snap[i]) else Support.f32(hd.mindist[i] * scaleratio)
		for k in ["ground_velocity", "air_velocity", "down_velocity", "guard_velocity", "airguard_velocity"]:
			var v: Array = hd.get(k)
			ghv.set(k, [Support.f32(Support.f32(v[0] * scaleratio) * -byf), Support.f32(v[1] * scaleratio),
				Support.f32(v[2] * scaleratio)])
		ghv.priority = hd.priority
	# a hit in a pause lets the getter move for as long as it shakes (11317-11322)
	if c.world.super_time > 0:
		getter.super_move_time = maxi(getter.super_move_time, ghv.hitshaketime)
	elif c.world.pause_time > 0:
		getter.pause_move_time = maxi(getter.pause_move_time, ghv.hitshaketime)
	if not p2s and not getter.get_hit:
		getter.changing_state = false
	getter.get_hit = true
	ghv.frame = true
	ghv.standfriction = hd.stand_friction
	ghv.crouchfriction = hd.crouch_friction
	# the damage (11335-11366), more than the life left only while a HitOverride slot is active, whatever it takes (bnd).
	# AssertSpecial's no-damage flags are refused. Red life, dizzy points and guard points are IKEMEN GO's own (their
	# triggers are refused): held, never applied
	var bnd := true
	for ho in getter.hover:
		if ho[2] != 0:
			bnd = false
			break
	var atk: float = Support.f32(attack_mul[0] * Support.f32(float(c.char_data.constants["data.attack"]) / 100.0))
	ghv.damage += getter.compute_damage(hd.guarddamage if guarded else hd.hitdamage, ghv.kill, false, atk, c, bnd)
	var atk1: float = Support.f32(attack_mul[1] * Support.f32(float(c.char_data.constants["data.attack"]) / 100.0))
	var atk2: float = Support.f32(attack_mul[2] * Support.f32(float(c.char_data.constants["data.attack"]) / 100.0))
	ghv.redlife += getter.compute_damage(hd.guardredlife if guarded else hd.hitredlife, true, false, atk1, c, bnd)
	if guarded:
		var atk3: float = Support.f32(attack_mul[3] * Support.f32(float(c.char_data.constants["data.attack"]) / 100.0))
		ghv.guardpoints += getter.compute_damage(hd.guardpoints, true, false, atk3, c, false)
	else:
		ghv.dizzypoints += getter.compute_damage(hd.dizzypoints, true, false, atk2, c, false)
	ghv.hitpower += hd.hitgivepower
	ghv.guardpower += hd.guardgivepower
	ghv.hitdamage += getter.compute_damage(hd.hitdamage, true, false, atk, c, false)
	ghv.guarddamage += getter.compute_damage(hd.guarddamage, true, false, atk, c, false)
	ghv.hitredlife += getter.compute_damage(hd.hitredlife, true, false, atk1, c, false)
	ghv.guardredlife += getter.compute_damage(hd.guardredlife, true, false, atk1, c, false)
	# the KO (11376-11420): life would reach 0, measured after computeDamage; kill = 0 leaves 1
	if ghvset and ghv.damage >= getter.life:
		if ghv.kill or not getter.alive():
			_ko(getter)
		else:
			ghv.damage = getter.life - 1
	# power (11423-11435), none to a helper that is hit, the counter hit (11438-11441) and the counts (11443-11449)
	c.mhv_power += hd.guardgetpower if guarded else hd.hitgetpower
	if getter.helper_index == 0:
		ghv.power += hd.guardgivepower if guarded else hd.hitgivepower
	if not guarded:
		c.counter_hit = getter.move_type == "A"
	return true


# The GetHitVars of a guarded hit alone (11085-11106): the guard's times, and its velocity, the air guard's in the air.
# What a hit sets beyond them stays as selectiveReset leaves it, and the hit count as it was. Elecbyte's ground guard has
# no y velocity: HitDef's guard.velocity keeps 0 there unless it is given
static func _guard_values(getter, hd, byf: float, scaleratio: float) -> void:
	var ghv = getter.ghv
	var air: bool = getter.state_type == "A"
	ghv.guarded = true
	ghv.hitshaketime = maxi(0, hd.guard_pausetime[1])
	ghv.hittime = maxi(0, hd.guard_hittime)
	ghv.slidetime = hd.guard_slidetime
	ghv.ctrltime = hd.airguard_ctrltime if air else hd.guard_ctrltime
	_set_vel(ghv, hd.airguard_velocity if air else hd.guard_velocity, scaleratio, byf)
	ghv.fallflag = false
	ghv.guardcount += 1


# The GetHitVars of a hit that is not guarded (11106-11201)
static func _hit_values(c, getter, hd, byf: float, scaleratio: float, getter_in_combo: bool) -> void:
	var ghv = getter.ghv
	ghv.guarded = false
	ghv.hitshaketime = maxi(0, hd.pausetime[1])
	ghv.slidetime = hd.ground_slidetime
	ghv.p2getp1state = hd.p2getp1state
	ghv.forcestand = hd.forcestand != 0
	ghv.forcecrouch = hd.forcecrouch != 0
	getter.fall_time = 0
	if hd.unhittabletime[1] >= 0:
		getter.unhittable_time = hd.unhittabletime[1]
	_fall_values(ghv, hd, scaleratio)
	# the getter in the air, lying down, or on the ground (11133-11175)
	if getter.state_type == "A":
		ghv.hittime = hd.air_hittime
		ghv.ctrltime = hd.air_hittime # MUGEN leaves the control time of an air hit as it is
		_set_vel(ghv, hd.air_velocity, scaleratio, byf)
		ghv.fallflag = ghv.fallflag or hd.air_fall != 0
	elif getter.state_type == "L":
		ghv.hittime = hd.down_hittime
		ghv.ctrltime = hd.down_hittime
		ghv.fallflag = ghv.fallflag or hd.ground_fall
		if getter.pos.y == getter.ground_y:
			_set_vel(ghv, hd.down_velocity, scaleratio, byf)
			if not hd.down_bounce and ghv.yvel != 0:
				ghv.fall_xvelocity = NAN
				ghv.fall_yvelocity = 0.0
				ghv.fall_zvelocity = NAN
		else:
			_set_vel(ghv, hd.air_velocity, scaleratio, byf)
	else:
		ghv.ctrltime = hd.ground_hittime
		_set_vel(ghv, hd.ground_velocity, scaleratio, byf)
		ghv.fallflag = ghv.fallflag or hd.ground_fall
		if ghv.fallflag and ghv.yvel == 0: # MUGEN's own workaround
			ghv.yvel = Support.f32(Support.f32(-0.001) * scaleratio)
		ghv.hittime = hd.air_hittime if ghv.yvel != 0 else hd.ground_hittime
	if ghv.hittime < 0:
		ghv.hittime = 0
	# a frame sooner to guard in IKEMEN GO than in MUGEN (11180): stWgi at collision time is the entity's own
	if c.char_data.mugen_character() and ghv.hittime > 0:
		ghv.hittime += 1
	if getter_in_combo:
		ghv.hitcount += 1
	else:
		ghv.hitcount = 1
	ghv.down_recover = hd.down_recover
	var liedown := int(getter.char_data.constants["data.liedown.time"])
	if hd.down_recovertime < 0:
		if ghv.down_recovertime > liedown or getter.state_type != "L":
			ghv.down_recovertime = liedown
	elif ghv.down_recovertime > hd.down_recovertime or getter.state_type != "L":
		ghv.down_recovertime = hd.down_recovertime


# The fall's group, of a hit (11117-11131) and of a reversal (13587-13601)
static func _fall_values(ghv, hd, scaleratio: float) -> void:
	ghv.fall_xvelocity = Support.f32(hd.fall_xvelocity * scaleratio)
	ghv.fall_yvelocity = Support.f32(hd.fall_yvelocity * scaleratio)
	ghv.fall_zvelocity = Support.f32(hd.fall_zvelocity * scaleratio)
	ghv.fall_recover = hd.fall_recover
	ghv.fall_recovertime = hd.fall_recovertime
	ghv.fall_damage = hd.fall_damage
	ghv.fall_kill = hd.fall_kill
	ghv.fall_envshake_time = hd.fall_envshake_time
	ghv.fall_envshake_freq = hd.fall_envshake_freq
	ghv.fall_envshake_ampl = Support.i32_of(Support.f32(float(hd.fall_envshake_ampl) * scaleratio))
	ghv.fall_envshake_phase = hd.fall_envshake_phase
	ghv.fall_envshake_mul = hd.fall_envshake_mul
	ghv.fall_envshake_dir = hd.fall_envshake_dir


# "Hit behavior on KO" (11382-11421), for a hit that takes the getter's life to 0 or lands on one KO'd already: it
# falls, its animation type is the fall's, and a player gets the KO's velocity. In the air: x grows by the character's
# air.gethit.ko.add (away from 0; none at 0), and a y of 0 or upward by its y, held at air.gethit.ko.ymin or higher
# up. On the ground the same with ground.gethit.ko's, x first times its xmul when the hit has no y velocity. Lying
# down: none. What it adds is kept for GetHitVar(xveladd) and (yveladd). AssertSpecial's nokofall and nokovelocity are
# refused by the build
static func _ko(getter) -> void:
	var ghv = getter.ghv
	ghv.fallflag = true
	ghv.animtype = getter.gethit_animtype()
	if getter.helper_index != 0: # kovelocity (3517, 3521)
		return
	var x0: float = ghv.xvel
	var y0: float = ghv.yvel
	if getter.state_type != "L":
		var air: bool = getter.state_type == "A"
		var con: Dictionary = getter.char_data.constants
		var pre := "velocity.air.gethit.ko." if air else "velocity.ground.gethit.ko."
		if not air and ghv.yvel == 0:
			ghv.xvel = Support.f32(ghv.xvel * con[pre + "xmul"])
		if ghv.xvel != 0:
			ghv.xvel = Support.f32(ghv.xvel - con[pre + "add.x"] * (1.0 if ghv.xvel > 0 else -1.0))
		if ghv.yvel <= 0:
			ghv.yvel = Support.f32(ghv.yvel + con[pre + "add.y"])
			if ghv.yvel > con[pre + "ymin"]:
				ghv.yvel = con[pre + "ymin"]
	ghv.xveladd = Support.f32(ghv.xvel - x0)
	ghv.yveladd = Support.f32(ghv.yvel - y0)


# minDist, maxDist and snap (11210-11264): the offsets a get-hit state may read; snap_y false for a guard on the ground,
# which none moves in y (11242). It returns the place on each axis, NaN where the getter stays
static func _snap(c, getter, hd, by_pos: Vector3, byf: float, scaleratio: float, snap_y: bool) -> Array:
	var snap := [NAN, NAN, NAN]
	var gls: float = Support.f32(getter.local_scale / c.local_scale)
	if not is_nan(hd.mindist[0]):
		if byf < 0:
			if getter.pos.x > Support.f32(by_pos.x - hd.mindist[0]):
				snap[0] = Support.f32(by_pos.x - hd.mindist[0])
		elif getter.pos.x < Support.f32(by_pos.x + hd.mindist[0]):
			snap[0] = Support.f32(by_pos.x + hd.mindist[0])
	if not is_nan(hd.maxdist[0]):
		if byf < 0:
			if Support.f32(getter.pos.x * gls) < Support.f32(by_pos.x - hd.maxdist[0]):
				snap[0] = Support.f32(by_pos.x - hd.maxdist[0])
		elif Support.f32(getter.pos.x * gls) > Support.f32(by_pos.x + hd.maxdist[0]):
			snap[0] = Support.f32(by_pos.x + hd.maxdist[0])
	if snap_y and not is_nan(hd.mindist[1]) and Support.f32(getter.pos.y * gls) < Support.f32(by_pos.y + hd.mindist[1]):
		snap[1] = Support.f32(by_pos.y + hd.mindist[1])
	if snap_y and not is_nan(hd.maxdist[1]) and Support.f32(getter.pos.y * gls) > Support.f32(by_pos.y + hd.maxdist[1]):
		snap[1] = Support.f32(by_pos.y + hd.maxdist[1])
	if not is_nan(hd.mindist[2]) and Support.f32(getter.pos.z * gls) < Support.f32(by_pos.z + hd.mindist[2]):
		snap[2] = Support.f32(by_pos.z + hd.mindist[2])
	if not is_nan(hd.maxdist[2]) and Support.f32(getter.pos.z * gls) > Support.f32(by_pos.z + hd.maxdist[2]):
		snap[2] = Support.f32(by_pos.z + hd.maxdist[2])
	if not is_nan(snap[0]):
		getter.ghv.xoff = Support.f32(Support.f32(snap[0] * scaleratio) - getter.pos.x)
	if not is_nan(snap[1]):
		getter.ghv.yoff = Support.f32(Support.f32(snap[1] * scaleratio) - getter.pos.y)
	if not is_nan(snap[2]):
		getter.ghv.zoff = Support.f32(Support.f32(snap[2] * scaleratio) - getter.pos.z)
	return snap


# A hit's velocity into the GetHitVars (11138-11165): x times the attacker's facing, negated; y and z as they are; each
# scaled to the getter
static func _set_vel(ghv, v: Array, scaleratio: float, byf: float) -> void:
	ghv.xvel = Support.f32(Support.f32(v[0] * scaleratio) * -byf)
	ghv.yvel = Support.f32(v[1] * scaleratio)
	ghv.zvel = Support.f32(v[2] * scaleratio)


# invertXvel (11612-11627): a getter facing the way the attack goes has its high and low swapped
static func _invert_xvel(getter, byf: float) -> void:
	if (getter.facing < 0) == (byf < 0):
		var g = getter.ghv
		if g.groundtype == 1 or g.groundtype == 2:
			g.groundtype += 3 - g.groundtype * 2
		if g.airtype == 1 or g.airtype == 2:
			g.airtype += 3 - g.airtype * 2


# CharList.hitDetectionPlayer after the boxes meet (char.go 13536-13650), for a hit (hitResult 1), one of type None (-1),
# a guarded one (2) and a guarded one of type None (-2, which leaves the attacker's last contact as it was, but pauses it). A
# ReversalDef's contact counts guarded or not, and not guarded it does its part to the one reversed
static func after_hit(c, getter, hit_result: int) -> void:
	var hpfix: bool = not c.char_data.mugen_character() or c.char_data.mugen_version[0] == 1
	if hit_result >= -1 or c.hitdef.reversal_attr > 0:
		c.move_contact_type = MC_GUARDED if absi(hit_result) == 2 else MC_HIT
		c.move_contact_time = -1
	if absi(hit_result) == 2:
		if not c.get_hit: # char.go 13632-13640
			c.hit_pause_time = maxi(1, c.hitdef.guard_pausetime[0] + int(hpfix))
	else:
		if c.hitdef.reversal_attr > 0:
			_reversed(c, getter, hpfix)
		if not c.get_hit and (getter.state_type == "A" and c.hitdef.air_type != HT_NONE or
				getter.state_type != "A" and c.hitdef.ground_type != HT_NONE): # char.go 13624-13625
			c.hit_pause_time = maxi(1, c.hitdef.pausetime[0] + int(hpfix))
		c.unique_hit_count += 1
	if c.hitdef.hitonce > 0:
		c.hitdef.hitonce = -1
	c.hitdef_contact = true
	c.mhv_frame = true
	c.mhv_playerid = getter.id
	c.mhv_playerno = getter.player_no
	if c.hitdef.unhittabletime[0] >= 0:
		c.unhittable_time = c.hitdef.unhittabletime[0]


# What a ReversalDef does to the one whose attack it reverses (char.go 13552-13622): its HitDef is spent (hitflag 0, hitonce -1), its last
# contact is a reversed one, it cannot be hit for a time, its GetHitVars take the reverser and the fall's group and keep what they
# stacked, the reverser is counted as hit by its HitDef, hittmp -1 marks it as reversed, and it waits its pause
static func _reversed(c, getter, hpfix: bool) -> void:
	var hd = c.hitdef
	var ghv = getter.ghv
	c.mhv_power += hd.hitgetpower
	getter.hitdef.hitflag = 0
	getter.move_contact_type = MC_REVERSED
	getter.move_contact_time = -1
	getter.hitdef_contact = true
	getter.mhv_frame = true
	getter.mhv_playerid = c.id
	getter.mhv_playerno = c.player_no
	getter.hitdef.hitonce = -1
	if hd.unhittabletime[1] >= 0:
		getter.unhittable_time = hd.unhittabletime[1]
	ghv.selective_reset(getter)
	ghv.attr = hd.attr
	ghv.hitid = hd.id
	ghv.playerno = c.player_no
	ghv.playerid = c.id
	ghv.teamside = hd.teamside
	getter.fall_time = 0
	if hd.forcenofall:
		ghv.fallflag = false
	elif not ghv.fallflag:
		ghv.fallflag = hd.air_fall != 0 if getter.state_type == "A" else hd.ground_fall
	ghv.fall_animtype = hd.fall_animtype
	_fall_values(ghv, hd, Support.f32(c.local_scale / getter.local_scale))
	ghv.down_recover = hd.down_recover
	ghv.down_recovertime = hd.down_recovertime if hd.down_recovertime >= 0 else \
			int(getter.char_data.constants["data.liedown.time"])
	getter.hitdef_targets_buffer.append(c.id)
	if getter.hit_tmp == 0:
		getter.hit_tmp = -1
	if not getter.get_hit:
		getter.hit_pause_time = maxi(1, Support.i32(hd.pausetime[1] + int(hpfix)))


# CharList.hitDetectionProjectile after the boxes meet (char.go 13816-13829), for a hit, one of type None (-1, -2) or a guarded one: the
# contact its tick counts, its pause, one tick shorter for a WinMUGEN character, and the contact its owner's triggers read
static func after_projectile_hit(c, p, hit_result: int) -> void:
	p.contact = true
	var guarded := absi(hit_result) != 1
	var pause: int = p.hitdef.guard_pausetime[0] if guarded else p.hitdef.pausetime[0]
	p.hit_pause = maxi(0, Support.i32(pause - int(c.char_data.mugen_version[0] == 0)))
	c.set_proj_contact(p, p.PC_GUARDED if guarded else p.PC_HIT)
