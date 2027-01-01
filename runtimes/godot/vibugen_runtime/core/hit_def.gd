# A HitDef as IKEMEN GO holds it (char.go's HitDef, 549-683): what the controller stores, with HitDef.reset's defaults
# (685-833) and finalizeParams (835-1017). A port of IKEMEN GO's code, under IKEMEN GO's MIT licence
# (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Every field is IKEMEN GO's, named as it names it in snake
# case; the parameters a character may set are those docs/controller-schema.md lists, of which the backend and the
# interpreter store what is ported (docs/port-map.md) and refuse the rest by name. A character has one, and each projectile its own.
class_name VibugenHitDef
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")

const IERR := -2147483648 # IKEMEN GO's IErr: an int parameter not given
# Attributes (bytecode.go 18-50): the state types in the low six bits, then the attack types
const ST_S := 1
const ST_C := 2
const ST_A := 4
const ST_MASK := 63
const AT_NT := 1 << 7
const AT_NP := 1 << 8
const AT_SA := 1 << 9
const AT_ST := 1 << 10
const AT_SP := 1 << 11
const AT_HA := 1 << 12
const AT_HT := 1 << 13
const AT_HP := 1 << 14
const AT_AT := AT_NT | AT_ST | AT_HT
const AT_AP := AT_NP | AT_SP | AT_HP
const AT_AS := AT_SA | AT_ST | AT_SP
const AT_AH := AT_HA | AT_HT | AT_HP
# Hit flags (bytecode.go 61-73)
const HF_H := 1
const HF_L := 2
const HF_A := 4
const HF_F := 16
const HF_P := 32
# Reactions, hit types, trade types (char.go 518-546)
const RA_LIGHT := 0
const RA_BACK := 3
const RA_UP := 4
const RA_UNKNOWN := -1
const HT_HIGH := 1
const HT_UNKNOWN := -1
const TT_HIT := 0

var state_pn := -1
var playerno := -1
var playerid := -1
var projid := -1
var attr := 0
var reversal_attr := 0
var hitflag := 0
var guardflag := 0
var reversal_guardflag := IERR
var reversal_guardflag_not := IERR
var affectteam := 1
var teamside := 0
var animtype := RA_LIGHT
var air_animtype := RA_UNKNOWN
var priority := 4
var prioritytype := TT_HIT
var hitdamage := 0
var guarddamage := 0
var pausetime := [0, 0]
var guard_pausetime := [IERR, IERR]
var sparkno := 0
var sparkno_ffx := "f"
var sparkangle := 0.0
var sparkscale := [1.0, 1.0]
var guard_sparkno := 0
var guard_sparkno_ffx := "f"
var guard_sparkangle := 0.0
var guard_sparkscale := [1.0, 1.0]
var sparkxy := [0.0, 0.0]
var hitsound := [-1, 0]
var hitsound_channel := 0
var hitsound_ffx := "f"
var guardsound := [-1, 0]
var guardsound_channel := 0
var guardsound_ffx := "f"
var ground_type := HT_HIGH
var air_type := HT_UNKNOWN
var ground_slidetime := 0
var guard_slidetime := IERR
var ground_hittime := 0
var guard_hittime := IERR
var air_hittime := 20
var guard_ctrltime := IERR
var airguard_ctrltime := IERR
var guard_dist_x := [0.0, 0.0]
var guard_dist_y := [0.0, 0.0]
var guard_dist_z := [0.0, 0.0]
var xaccel := 0.0
var yaccel := 0.0
var zaccel := 0.0
var ground_velocity := [0.0, 0.0, 0.0]
var guard_velocity := [NAN, 0.0, NAN]
var air_velocity := [0.0, 0.0, 0.0]
var airguard_velocity := [NAN, NAN, NAN]
var ground_cornerpush_veloff := NAN
var air_cornerpush_veloff := NAN
var down_cornerpush_veloff := NAN
var guard_cornerpush_veloff := NAN
var airguard_cornerpush_veloff := NAN
var air_juggle := IERR
var p1sprpriority := IERR
var p2sprpriority := 0
var p1getp2facing := 0
var p1facing := 0
var p2facing := 0
var p1stateno := -1
var p2stateno := -1
var p2getp1state := false
var missonoverride := -1
var forcestand := IERR
var forcecrouch := IERR
var ground_fall := false
var air_fall := IERR
var down_velocity := [NAN, NAN, NAN]
var down_hittime := 20
var down_bounce := false
var down_recover := true
var down_recovertime := -1
var id := 0
var chainid := -1
var nochainid := [-1, -1, -1, -1, -1, -1, -1, -1]
var hitonce := -1
var numhits := 1
var hitgetpower := IERR
var guardgetpower := IERR
var hitgivepower := IERR
var guardgivepower := IERR
var envshake_time := 0
var envshake_freq := 60.0
var envshake_ampl := -4
var envshake_phase := NAN
var envshake_mul := 1.0
var envshake_dir := 0.0
var envshake_diradd := 0.0
var envshake_decay := 0.0
var mindist := [NAN, NAN, NAN]
var maxdist := [NAN, NAN, NAN]
var snap := [NAN, NAN, NAN]
var snaptime := 0
var fall_animtype := RA_UNKNOWN
var fall_xvelocity := NAN
var fall_yvelocity := 0.0
var fall_zvelocity := 0.0
var fall_recover := true
var fall_recovertime := 4
var fall_damage := 0
var fall_kill := true
var fall_envshake_time := 0
var fall_envshake_freq := 60.0
var fall_envshake_ampl := IERR
var fall_envshake_phase := NAN
var fall_envshake_mul := 1.0
var fall_envshake_dir := 0.0
var fall_envshake_diradd := 0.0
var fall_envshake_decay := 0.0
var kill := true
var guard_kill := true
var forcenofall := false
var ltypehit := false
var dizzypoints := IERR
var guardpoints := IERR
var hitredlife := IERR
var guardredlife := IERR
var score := [NAN, NAN]
var p2clsncheck := -1
var p2clsnrequire := -1
var attack_depth := [0.0, 0.0]
var unhittabletime := [IERR, IERR]
var stand_friction := NAN
var crouch_friction := NAN
var keep_state := false
var palfx: Object = null # the palette effect of the one hit (Entity.hd_palfx); null for none, as IKEMEN GO's with a time of 0
var ignore_reversal_def := 0


# HitDef.reset (char.go 685-833) for a character's HitDef: every field back to its default, keeping the
# guard distances, which change only when given (hitdefpersist 0 resets them, in actionPrepare); the character's
# HitDef targets cleared. For a new projectile's (proj), in the projectile's units, with the guard distances of [Size]'s
# proj.attack.dist, and the character's targets left alone.
func reset(c, proj = null) -> void:
	var origin_ls: float
	if c.char_data.table.get("default.legacyfallyvelyaccel", 0.0) == 1:
		origin_ls = 1.0
	else:
		origin_ls = Support.f32((c.local_scale if proj == null else proj.local_scale) * Support.f32(320.0 / c.world.game_width))
	if proj == null:
		var keep := [guard_dist_x, guard_dist_y, guard_dist_z]
		var fresh: Object = (get_script() as GDScript).new()
		for p in fresh.get_property_list():
			if p["usage"] & PROPERTY_USAGE_SCRIPT_VARIABLE:
				var v = fresh.get(p["name"])
				set(p["name"], v.duplicate() if v is Array else v)
		guard_dist_x = keep[0]
		guard_dist_y = keep[1]
		guard_dist_z = keep[2]
		c.hitdef_targets.clear()
		c.hitdef_targets_buffer.clear()
	else:
		var size: Dictionary = c.char_data.constants
		guard_dist_x = [size["size.proj.attack.dist"], size["size.proj.attack.dist.width.back"]]
		guard_dist_y = [size["size.proj.attack.dist.height.top"], size["size.proj.attack.dist.height.bottom"]]
		guard_dist_z = [size["size.proj.attack.dist.depth.top"], size["size.proj.attack.dist.depth.bottom"]]
	hitflag = HF_H | HF_L | HF_A | HF_F
	teamside = c.team_side
	sparkno = int(c.constants["data.sparkno"])
	guard_sparkno = int(c.constants["data.guard.sparkno"])
	hitsound_channel = int(c.constants["data.hitsound.channel"])
	guardsound_channel = int(c.constants["data.guardsound.channel"])
	yaccel = Support.f32(Support.f32(0.35) / origin_ls)
	fall_yvelocity = Support.f32(Support.f32(-4.5) / origin_ls)
	attack_depth = [Support.f32(c.constants["size.attack.depth.top"]), Support.f32(c.constants["size.attack.depth.bottom"])]


# HitDef.finalizeParams (char.go 835-1017) for a character's HitDef: the owner's references, the defaults that depend
# on other parameters, power from damage, snap into min and max distance, p2clsncheck, unhittabletime and air.juggle.
# A projectile's (proj) is of the player whose code makes it (sys.workingState), which in a negative state is the character's own.
func finalize(c, proj = null) -> void:
	var gi = c.st_wgi()
	var ikemen: bool = gi.ikemen_version[0] != 0 or gi.ikemen_version[1] != 0
	state_pn = c.state_owner_player_no() if proj == null or c.minus == 0 else c.player_no
	playerno = c.player_no
	playerid = c.id
	if proj != null:
		playerid = proj.owner.id
		projid = proj.id
	if attr & ~ST_MASK == 0:
		attr = 0
	if hitonce < 0:
		hitonce = 1 if attr & AT_AT != 0 else 0
	if guard_pausetime[0] == IERR:
		guard_pausetime[0] = pausetime[0]
	if guard_pausetime[1] == IERR:
		guard_pausetime[1] = pausetime[1]
	if guard_hittime == IERR:
		guard_hittime = ground_hittime if ikemen else ground_slidetime
	if guard_slidetime == IERR:
		guard_slidetime = guard_hittime
	if guard_ctrltime == IERR:
		guard_ctrltime = guard_slidetime
	if airguard_ctrltime == IERR:
		airguard_ctrltime = guard_ctrltime
	guard_velocity[0] = _nan_set(guard_velocity[0], ground_velocity[0])
	guard_velocity[2] = _nan_set(guard_velocity[2], ground_velocity[2])
	airguard_velocity[0] = _nan_set(airguard_velocity[0], Support.f32(air_velocity[0] * 1.5))
	airguard_velocity[1] = _nan_set(airguard_velocity[1], Support.f32(air_velocity[1] * 0.5))
	airguard_velocity[2] = _nan_set(airguard_velocity[2], Support.f32(air_velocity[2] * 1.5))
	for i in 3:
		down_velocity[i] = _nan_set(down_velocity[i], air_velocity[i])
	if fall_envshake_ampl == IERR:
		fall_envshake_ampl = -4
	if air_animtype == RA_UNKNOWN:
		air_animtype = animtype
	if fall_animtype == RA_UNKNOWN:
		fall_animtype = air_animtype if air_animtype >= RA_UP else RA_BACK
	if air_type == HT_UNKNOWN:
		air_type = ground_type
	if forcestand == IERR:
		forcestand = int(ground_velocity[1] != 0)
	if forcecrouch == IERR:
		forcecrouch = 0
	if air_fall == IERR:
		air_fall = int(ground_fall)
	if attr & ST_A != 0:
		ground_cornerpush_veloff = _nan_set(ground_cornerpush_veloff, 0.0)
	elif not ikemen:
		ground_cornerpush_veloff = _nan_set(ground_cornerpush_veloff, Support.f32(guard_velocity[0] * Support.f32(1.3)))
	else:
		ground_cornerpush_veloff = _nan_set(ground_cornerpush_veloff, ground_velocity[0])
	air_cornerpush_veloff = _nan_set(air_cornerpush_veloff, ground_cornerpush_veloff)
	down_cornerpush_veloff = _nan_set(down_cornerpush_veloff, ground_cornerpush_veloff)
	guard_cornerpush_veloff = _nan_set(guard_cornerpush_veloff, ground_cornerpush_veloff)
	airguard_cornerpush_veloff = _nan_set(airguard_cornerpush_veloff, ground_cornerpush_veloff)
	var t: Dictionary = c.char_data.table
	var pre := "super." if attr & AT_AH != 0 else "default."
	if hitgetpower == IERR:
		hitgetpower = _times(t[pre + "attack.lifetopowermul"], hitdamage)
	if hitgivepower == IERR:
		hitgivepower = _times(t[pre + "gethit.lifetopowermul"], hitdamage)
	if dizzypoints == IERR:
		dizzypoints = _times(t[pre + "lifetodizzypointsmul"], hitdamage)
	if guardpoints == IERR:
		guardpoints = _times(t[pre + "lifetoguardpointsmul"], hitdamage)
	if hitredlife == IERR:
		hitredlife = _times(t[pre + "lifetoredlifemul"], hitdamage)
	if guardredlife == IERR:
		guardredlife = _times(t[pre + "lifetoredlifemul"], guarddamage)
	if guardgetpower == IERR:
		guardgetpower = Support.i32_of(Support.f32(float(hitgetpower) * 0.5))
	if guardgivepower == IERR:
		guardgivepower = Support.i32_of(Support.f32(float(hitgivepower) * 0.5))
	for i in 3:
		if not is_nan(snap[i]):
			maxdist[i] = snap[i]
			mindist[i] = snap[i]
	if p2clsncheck < 0:
		p2clsncheck = 1 if reversal_attr != 0 else 2
	if unhittabletime[0] == IERR or unhittabletime[1] == IERR:
		var extra := Support.i32(pausetime[0] + 1)
		if reversal_attr != 0:
			unhittabletime[1] = extra
		if attr & AT_AT != 0:
			unhittabletime[0] = extra
			unhittabletime[1] = extra
		if unhittabletime[0] == IERR:
			unhittabletime[0] = -1
		if unhittabletime[1] == IERR:
			unhittabletime[1] = -1
	if air_juggle == IERR:
		air_juggle = 0
	elif ikemen and proj == null:
		c.juggle = air_juggle


static func _nan_set(v: float, src: float) -> float:
	return src if is_nan(v) else v


# int32(constant * float32(damage)): the constant as the table holds it (a float32), the product in float32, then Go's
# conversion to int32
static func _times(k: float, damage: int) -> int:
	return Support.i32_of(Support.f32(Support.f32(k) * Support.f32(float(damage))))


# guard.dist (bytecode.go 7767-7780): how near in front (side 0) or behind (1) an opponent may already guard; a negative
# one is ignored
func set_guard_dist(side: int, distance: float) -> void:
	if distance >= 0:
		guard_dist_x[side] = distance


# HitDef.updateStateType (char.go 1018-1022): the attribute's state type made the attacker's, and the attribute
# negative, so the HitDef hits no more; the same for the ReversalDef's
func update_state_type(state_type: String) -> void:
	take_state_type(state_type)
	attr = Support.i32(attr | IERR) # -1 << 31 is IErr's bits
	reversal_attr = Support.i32(reversal_attr | IERR)


# The attribute's state type made the attacker's (char.go 1019, 12543-12544)
func take_state_type(state_type: String) -> void:
	attr = Support.i32((attr & ~ST_MASK) | {"S": ST_S, "C": ST_C, "A": ST_A, "L": 8}[state_type])
	ltypehit = false
