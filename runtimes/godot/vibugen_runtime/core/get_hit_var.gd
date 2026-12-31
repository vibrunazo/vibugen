# A character's get-hit values as IKEMEN GO holds them (char.go's GetHitVar, 1034-1116), with GetHitVar.reset
# (1119-1146), selectiveReset (1148-1192) and the juggle and target helpers (1198-1236). A port of IKEMEN GO's code,
# under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Every field is IKEMEN GO's,
# named as it names it in snake case (_type is hit_type). Floats hold 32-bit values (Support.f32). A new one holds
# what reset gives that needs no character (yaccel and fall_yvelocity, which do, start at 0 until a reset).
class_name VibugenGetHitVar
extends RefCounted

const Support = preload("res://vibugen_runtime/core/support.gd")

const RA_UNKNOWN := -1
# What selectiveReset keeps, stacking over hits
const _STACKED := ["guardko", "damage", "dizzypoints", "down_recovertime", "fallcount", "fallflag", "frame",
	"guardcount", "guarddamage", "guardpoints", "guardpower", "targeted_by", "hitcount", "hitdamage", "hitpower", "kill",
	"power"]

var targeted_by := [] # [id, juggle points left] for each attacker that holds the character as a target
var attr := 0
var hit_type := 0 # _type
var animtype := 0
var airanimtype := 0
var groundanimtype := 0
var airtype := 0
var groundtype := 0
var damage := 0
var hitcount := 0
var guardcount := 0
var fallcount := 0
var hitshaketime := 0
var hittime := -1
var slidetime := 0
var ctrltime := 0
var xvel := 0.0
var yvel := 0.0
var zvel := 0.0
var xaccel := 0.0
var yaccel := 0.0
var zaccel := 0.0
var xveladd := 0.0
var yveladd := 0.0
var hitid := -1
var xoff := 0.0
var yoff := 0.0
var zoff := 0.0
var fall_animtype := RA_UNKNOWN
var fall_xvelocity := NAN
var fall_yvelocity := 0.0
var fall_zvelocity := NAN
var fall_recover := false
var fall_recovertime := 0
var fall_damage := 0
var fall_kill := false
var fall_envshake_time := 0
var fall_envshake_freq := 0.0
var fall_envshake_ampl := 0
var fall_envshake_phase := 0.0
var fall_envshake_mul := 0.0
var fall_envshake_dir := 0.0
var fall_envshake_diradd := 0.0
var fall_envshake_decay := 0.0
var playerid := -1
var playerno := -2
var projid := -1
var fallflag := false
var guarded := false
var p2getp1state := false
var forcestand := false
var forcecrouch := false
var dizzypoints := 0
var guardpoints := 0
var redlife := 0
var score := 0.0
var hitdamage := 0
var guarddamage := 0
var power := 0
var hitpower := 0
var guardpower := 0
var hitredlife := 0
var guardredlife := 0
var kill := false
var priority := 0
var facing := 0
var ground_velocity := [0.0, 0.0, 0.0]
var air_velocity := [0.0, 0.0, 0.0]
var down_velocity := [0.0, 0.0, 0.0]
var guard_velocity := [0.0, 0.0, 0.0]
var airguard_velocity := [0.0, 0.0, 0.0]
var frame := false
var guardko := false
var down_recover := false
var down_recovertime := 0
var guardflag := 0
var keepstate := false
var standfriction := NAN
var crouchfriction := NAN
var teamside := -2


# GetHitVar.reset (char.go 1119-1146): every field back to its zero but these, and the offsets kept
func reset(c) -> void:
	var origin_ls: float
	if c.char_data.table.get("default.legacyfallyvelyaccel", 0.0) == 1:
		origin_ls = 1.0
	else:
		origin_ls = Support.f32(c.local_scale * Support.f32(320.0 / c.world.game_width))
	reset_in(origin_ls)


# The same in units of that scale. A new helper's are 1, whatever its character's: Char.init resets it before it is given any (3537-3542)
func reset_in(origin_ls: float) -> void:
	var keep := [xoff, yoff, zoff]
	var fresh: Object = (get_script() as GDScript).new()
	for p in fresh.get_property_list():
		if p["usage"] & PROPERTY_USAGE_SCRIPT_VARIABLE:
			var v = fresh.get(p["name"])
			set(p["name"], v.duplicate() if v is Array else v)
	hittime = -1
	yaccel = Support.f32(Support.f32(0.35) / origin_ls)
	xoff = keep[0]
	yoff = keep[1]
	zoff = keep[2]
	hitid = -1
	playerno = -2
	playerid = -1
	projid = -1
	teamside = -2
	fall_animtype = RA_UNKNOWN
	fall_xvelocity = NAN
	fall_yvelocity = Support.f32(Support.f32(-4.5) / origin_ls)
	fall_zvelocity = NAN
	standfriction = NAN
	crouchfriction = NAN


# GetHitVar.selectiveReset (char.go 1148-1192): reset, keeping what stacks over hits
func selective_reset(c) -> void:
	var kept := {}
	for k in _STACKED:
		kept[k] = get(k)
	reset(c)
	for k in _STACKED:
		set(k, kept[k])


# GetHitVar.chainId (char.go 1198-1203)
func chain_id() -> int:
	return hitid if hitid > 0 else 0


# GetHitVar.getJuggle (char.go 1214-1221): the juggle points left against the attacker id, or the default
func get_juggle(attacker_id: int, default_juggle: int) -> int:
	for v in targeted_by:
		if v[0] == attacker_id:
			return v[1]
	return default_juggle


# GetHitVar.idMatch (char.go 1205-1212): the id, or its opposite, among those that hold the character
func id_match(id: int) -> bool:
	for v in targeted_by:
		if v[0] == id or v[0] == -id:
			return true
	return false


# GetHitVar.dropPlayerId (char.go 1223-1230)
func drop_player_id(id: int) -> void:
	for i in targeted_by.size():
		if targeted_by[i][0] == id:
			targeted_by.remove_at(i)
			return


# GetHitVar.addId (char.go 1232-1236)
func add_id(id: int, juggle: int) -> void:
	juggle = get_juggle(id, juggle)
	drop_player_id(id)
	targeted_by.append([id, juggle])
