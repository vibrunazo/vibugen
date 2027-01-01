# One entity the world runs, a player or a helper. It holds the fields of IKEMEN GO's Char that the tick reads
# and writes, named after the triggers that read them, and the Char methods ported so far. Written for vibugen; the
# methods are ports of IKEMEN GO's, each named with its source lines at v1.0.0 (docs/port-map.md), under IKEMEN GO's MIT
# licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# The runtime names its own scripts through preload constants and never through a global class name, so that it runs
# in a project the editor has not scanned (harness/unscanned.sh). The class name is for people in the editor.
class_name VibugenEntity
extends RefCounted

const World = preload("res://vibugen_runtime/core/world.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")
const CommandList = preload("res://vibugen_runtime/input/command_list.gd")
const InputBuffer = preload("res://vibugen_runtime/input/input_buffer.gd")
const Camera = preload("res://vibugen_runtime/core/camera.gd")
const HitDef = preload("res://vibugen_runtime/core/hit_def.gd")
const GetHitVar = preload("res://vibugen_runtime/core/get_hit_var.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const Redirect = preload("res://vibugen_runtime/core/redirect.gd")
const Explod = preload("res://vibugen_runtime/core/explod.gd")
const Projectile = preload("res://vibugen_runtime/core/projectile.gd")
const Helper = preload("res://vibugen_runtime/core/helper.gd")
const PalFx = preload("res://vibugen_runtime/rendering/palfx.gd")
const AfterImage = preload("res://vibugen_runtime/rendering/after_image.gd")
const SoundEvent = preload("res://vibugen_runtime/core/sound_event.gd")

## The explods a player may have at once (IKEMEN GO's ExplodMax, its default).
const EXPLOD_MAX := 512
## The projectiles a player may have at once (IKEMEN GO's ProjectileMax, its default).
const PROJECTILE_MAX := 256

# IKEMEN GO's MoveContact kinds (char.go 3056-3058) and the team modes (system.go 209-213)
const MC_HIT := 0
const MC_GUARDED := 1
const MC_REVERSED := 2
const TM_SINGLE := 0
const TM_SIMUL := 1
const TM_TURNS := 2
const TM_TAG := 3

## The most partners one has: a side has room for six numbers in IKEMEN GO (MaxPlayerNo, system.go 27-31), one's own among them.
const MOST_PARTNERS := 5
const MAX_LOOP := 2500 # IKEMEN GO's MaxLoop (bytecode.go 15)

var world: World
var char_data: CharData # the character it is (IKEMEN GO's gi())
var state_owner: CharData # whose states it runs (the player of ss.sb.playerNo)
var id := 0
var player_no := 0 # from 0
# gi().palno: the palette the player was chosen with, which PalNo reads, 1 for each of two different characters under
# the pin (main.lua 975-989: a character already on the other side takes the next palette it has, else 1)
var pal_no := 1
var helper_index := 0 # 0 for a player
var player_type := true # isPlayerType: a player, or a helper of helpertype player
var helper_id := 0 # helperId: the id its maker gave it
var parent_id := -1 # parentId: the id of who made it, -1 for a player
var helper: Helper = null # the one whose parameters a Helper is reading (helper_begin)
var own_sizes := {} # a helper's own sizes, by const()'s name (size_of), for those that are not its character's
var destroyed := false # CSF_destroy: it has ended itself, and goes in this tick's update (World.char_update)
var fresh := false # a helper until the end of its first tick, which no pause holds: IKEMEN GO's cmd is not there yet
var own_commands := true # false for a helper that has its root's command list
var team_side := 0 # the TeamSide trigger's value: IKEMEN GO's teamside + 1, so 1 or 2, and 0 for none
var key_ctrl := true # IKEMEN GO's keyctrl[0]: it runs its state -1, reads commands and is moved by its keys
var runs_minus_2 := false # keyctrl[1] and [2]: a helper runs its states -2 and -3; a player always does
var runs_minus_3 := false
var disabled := false
var standby := false
var run_first := false # AssertSpecial runfirst, cleared by the run order
var run_last := false
var pause_bool := false # held by a Pause or SuperPause this tick
var commands: CommandList # its commands and their input buffer (IKEMEN GO's cmd); none where no input is given
# Every other player's commands, by player number, matched against this one's keys (the rest of cmd): in a state of
# another's, Command reads that one's. A player with the same commands as this one has no list of its own here
var others_commands := {}
var input_held := 0 # its keys this tick, as CommandList.input_update takes them, set by whoever runs the tick
var fb_flip := false # back and forward swapped (fbFlip)

# The state (IKEMEN GO's StateState)
var state_no := 0
var prev_state_no := 0
var state_time := 0
var state_type := "S"
var move_type := "I"
var physics := "N"
var minus := 0 # which states are running: -4 to -1, 0 for the current state; 3 once the frame lets it act
var changing_state := false # stchtmp: a state change waits for stateChange2
# c.ss.sb.ctrlsps: the current state's persistence counters. The interpreter (vm/block.gd) keeps them; the generated
# form writes persistent 1 only, which needs none. A change of state empties them (stateChange1).
var persist_counters := []

# Position and motion, in the entity's own units. Vector3 holds 32-bit floats, as IKEMEN GO's [3]float32.
var pos := Vector3.ZERO
var old_pos := Vector3.ZERO
## The height of the ground this entity measures its own height from, in its own units: 0 in a fight, and what the level says
## in a game with floors at several heights. The trigger Pos Y is pos.y - ground_y (IKEMEN GO's platformPosY, char.go 3398). It is
## a number and no floor: nothing stops the entity there but its own states. What asks where two entities are to each other
## reads pos.y, the place in the world.
var ground_y := 0.0
var inter_pos := Vector3.ZERO # interPos: the position the camera tracks (update, track)
var vel := Vector3.ZERO
var facing := 1.0
var p1_facing := 0.0
var local_scale := 1.0

var life := 0
var life_max := 0 # lifeMax: data.life, the pin's life ratio being 1
var power := 0
var ctrl := false # SCF_ctrl
var over_alive := false # SCF_over_alive: sent to its win or lose pose this round (the round's end, World.round_over_step)
# finalDefense: the defence life is divided by, 1.0 from Char.init, then each tick data.defence / 100 in float32
# times DefenceMulSet's, SuperPause's and the fall's multipliers (World.update_tick)
var final_defense := 1.0
var la_absolute := false # LifeAdd's locals while its Run reads its parameters, in the generated forms (la_begin)
var la_kill := true
var td_exclude_id := -1 # targetDrop.Run's
var td_keep_one := true
var tg_id := -1 # the Run locals of TargetBind, TargetState, TargetLifeAdd, TargetFacing and TargetPowerAdd (tg_begin)
var tg_value := 0
var tg_time := 1
var tg_pos := Vector3.ZERO
var tg_part := "" # BindToTarget's: H the head, M the middle, none the feet
var tg_kill := true
var tg_absolute := false
var sp_time := 0 # the Run locals of SuperPause and Pause (sp_begin, pause_begin), of which Pause has the first two
var sp_move_time := 0
var sp_unhittable := true
var sp_p2_def_mul := 1.0
var sp_anim := -1
var sp_ffx := ""
var sp_pos := Vector3.ZERO
var hit_pause_time := 0
var anim_no := 0 # animNo: the action in use, which a change into one the character does not have leaves
var anim: AnimClock = null # its clock (anim); null before any
var anim_owner: CharData = null # whose table it comes from (animPN), once one was given: see anim_char
var hit_count := 0
var unique_hit_count := 0
var guard_count := 0
var move_contact_time := 0 # mctime
# mctype: the kind of the last contact, MC_Hit (0), MC_Guarded (1) or MC_Reversed (2) (char.go 3056-3058); MC_Hit from
# the start (char.go 3557). Only hit resolution sets another, which is not ported (1c)
var move_contact_type := 0
var counter_hit := false
var juggle := 0
var targets := PackedInt32Array() # IKEMEN GO's c.targets: the ids of the entities it holds as targets (addTarget, exitTarget)
var hitdef: HitDef = HitDef.new() # c.hitdef: the HitDef the entity last ran
# c.hitby: the HitBy and NotHitBy slots (char.go 1244-1251, 3362), each [flag, time, not, playerid, playerno, stack]:
# cleared, its flag 0, playerid and playerno 0 (HitBy.clear zeroes it)
var hitby := _cleared_hitby()
# c.hover: the HitOverride slots (char.go 1257-1271, 3363), each [attribute, state number, time, forceair], cleared [0, -1, 0,
# false]; -1 is a time without end. hover_idx is the slot that took this tick's hit (hoverIdx), -1 none: Char.tick reads it
var hover := _cleared_hover()
var hover_idx := -1
var unhittable_time := 0 # c.unhittableTime: while above 0 no attack can hit it
# The ticks it may still move in a super pause and in a pause (superMovetime, pauseMovetime), and what they were as this tick
# began, which only PauseTime reads (pause_time_left); and the ticks it is drawn bright in a super pause's darkness
# (ignoreDarkenTime), for whoever draws
var super_move_time := 0
var pause_move_time := 0
var prev_super_move_time := 0
var prev_pause_move_time := 0
var ignore_darken_time := 0
# What a hit's result reads and sets (core/hit_result.gd): attackMul, which AttackMulSet sets; MoveHitVar's fields
# (mhv); hitdefContact; the fall's time and its flag the tick before; receivedHits; the defence multipliers, of which
# DefenceMulSet sets customDefense and defenseMulDelay
var attack_mul := [1.0, 1.0, 1.0, 1.0]
var mhv_overridden := false
var mhv_power := 0
var mhv_cornerpush_veloff := 0.0
var offset := Vector2.ZERO # c.offset: the controller Offset's, times the entity's scale; emptied as each tick begins
var down_hit_offset := false # downHitOffset: hit while lying on the ground with a y velocity; posUpdate moves it once
var mhv_sparkxy := [0.0, 0.0]
var mhv_frame := false
var explods: Array[Explod] = [] # sys.explods[playerNo], in the order made: its Explods, its dust, the sparks of its hits and SuperPauses; and those of its helpers, whose list is this one
var explod: Explod = null # the one whose parameters an Explod is reading (explod_begin)
var projectile: Projectile = null # the one whose parameters a Projectile is reading (proj_begin); all of them are in World.projectiles
# What its projectiles last did (pctype, pctime, pcid): one of Projectile's PC_ kinds, the ticks since, -1 for never, and that one's id
var proj_contact_type := Projectile.PC_HIT
var proj_contact_time := -1
var proj_contact_id := 0
var dust_count := 0 # makeDustSpacing: the ticks it has acted since its last dust
var dust_pos := Vector3.ZERO # makeDust.Run's locals (dust_begin)
var dust_every := 3
var dust_last_x := 0.0 # where it was at its last state +1, on the stage (slide_dust)
var dust_last_z := 0.0
var mhv_playerid := 0
var mhv_playerno := 0
var hitdef_contact := false
var hit_state_change_idx := -1 # hitStateChangeIdx: a MUGEN character's controller that changed state in this hit pause
var current_sctrl_index := -1 # currentSctrlIndex: the index of the block StateBlock.Run runs
var fall_time := 0
var prev_fall_flag := false # prevfallflag: GetHitVar's fallflag as actionFinish left it
var received_hits := 0
var custom_defense := 1.0
var dm_value := 1.0 # DefenceMulSet's value while its Run reads it, in the generated forms
var defense_mul_delay := false
var super_defense_mul := 1.0
var super_defense_mul_buffer := 1.0 # superDefenseMulBuffer: the other side's p2defmul since its last update, multiplied up
var fall_defense_mul := 1.0
# The bind of a target (setBindToId, setBindTime, char.go 3261-3265): who holds it, -1 for nobody; for how many ticks, 0 for
# not at all, below 0 without end; where from the holder, along the holder's facing, an axis that is not held being NaN; and
# what its own PosAdd and PosSet added to that this tick. bindFacing is 0 whenever it is read, since TargetBind and the snap
# set it to 0 after setBindToId; BindToParent, BindToRoot and BindToTarget, which give it others, are not ported
var bind_to_id := -1
var bind_time := 0
var bind_pos := Vector3.ZERO
var bind_pos_add := Vector3.ZERO
var bind_facing := 0 # bindFacing: 1 to face as its holder does, -1 the other way, 0 as it does; a target's bind has none
var atk_tmp := 0 # atktmp: 1 when its HitDef can hit (Char.update), 0 when it cannot, -1 when a trade decided it
var hit_tmp := 0 # hittmp: 0 idle, 1 being hit, 2 falling, -1 hit by a ReversalDef
var get_hit := false # CSF_gethit: hit this tick (hit detection sets it; cleared for each getter)
var ghv: GetHitVar = GetHitVar.new() # c.ghv: the get-hit values; reset for a player by resetRound (clearState)
var hb_slot := -1 # hitBy.runSub's locals while its parameters are read, in the generated forms (hb_begin)
var hb_attr := -1
var hb_time := 1
var ho_slot := 0 # hitOverride.Run's, the same (ho_begin)
var ho_attr := 0
var ho_state := -1
var ho_time := 1
var ho_force_air := false
var hitdef_targets: Array[int] = [] # c.hitdefTargets: the ids its HitDef has hit
var hitdef_targets_buffer: Array[int] = [] # c.hitdefTargetsBuffer: this tick's, taken into the above by Char.tick
var p2_enemy_list: Array[int] = [] # p2EnemyList: the enemies by distance for P2, cached until the world marks it stale
var enemy_near_list: Array[int] = [] # enemyNearList: the same for enemynear
var p2_enemy_backup := 0 # p2EnemyBackup: the id of the last P2 found; 0, as IKEMEN GO's starts, is no entity's id
var air_jump_count := 0 # airJumpCount
var size_width := [0.0, 0.0] # sizeWidth: front, back, as actionRun last set them
var size_height := [0.0, 0.0] # sizeHeight: top, bottom
var pos_freeze := false # CSF_posfreeze: PosFreeze this tick, cleared in actionPrepare
# CSF_screenbound, CSF_stagebound, CSF_movecamera_x and _y: cleared in actionPrepare outside a hitpause, then the
# stage bound set, and for a player the screen bound and both camera flags; ScreenBound clears or sets them
var screen_bound := true
var stage_bound := true
var move_camera_x := true
var move_camera_y := true
var edge_width := [0.0, 0.0] # edgeWidth: front, back, set by Width's edge, else 0 each tick
# CSF_width and CSF_widthedge: Width set the size's width or the edge's this tick (setWidth, setWidthEdge), so
# actionRun's reset leaves it; cleared in actionPrepare outside a hitpause
var width_set := false
var width_edge_set := false
var pushed := false # pushed this tick or the last: the camera then tracks the position from before (update)
var player_push := false # CSF_playerpush: set each tick by actionPrepare, cleared by PlayerPush value 0
var push_priority := 0 # pushPriority and pushAffectTeam: reset each tick by actionPrepare, set by PlayerPush
var push_affect_team := 1
var cur_frame := -1 # curFrame: the element collisions read, as an index into the animation set's arrays; -1 none
var cur_frame_known := true # false while the animation's clock is a seed's, which the trace does not hold
var palfx := PalFx.new() # its palette effect, and that of its explods without a palette of their own; a helper's is its maker's
var own_palette := true # ownpal: palfx is its own
var after_image: AfterImage # its afterimages; null when it has none
var act_tmp := 0 # acttmp: above 0 when its turn ran outside a pause and a hitpause (actionRun)
# AssertSpecial's flags (assertFlag) of those ported: set by AssertSpecial, cleared in actionPrepare after the hard-coded
# keys read them. The three no-guard flags are read by the guard flag (actionRun), unguardable, the attacker's, by
# hitResultCheck; invisible, by whoever draws
var no_walk := false
var no_auto_turn := false
var no_stand_guard := false
var no_crouch_guard := false
var no_air_guard := false
var unguardable := false
var no_juggle_check := false # nojugglecheck, the attacker's or a projectile's owner's: read by the hit detection, and as the points are taken
var invisible := false # its picture is not drawn; its afterimages are
# How its picture is drawn, for whoever draws; nothing here reads it. The angle stays until it is set again, the rest is for the tick
var angle := 0.0 # anglerot: in degrees, to the left as seen by one who faces right; AngleSet's, AngleAdd's and AngleDraw's
var angle_draw := false # CSF_angledraw: AngleDraw has it turned by the angle on this tick
var angle_draw_scale := Vector2.ONE # AngleDraw's scales, one times the other
var trans := "default" # Trans: none, add or sub, by alpha; default the action's own
var alpha := Vector2i(255, 0)
var prev_no_stand_guard := false # prevNoStandGuard: the flag as it was before its last reset, which the walk reads
var ko := false # SCF_ko: set by actionFinish's KO check at life 0 (World.action_finish)
var over_ko := false # SCF_over_ko: out of the round, lying defeated in 5150 (World.action_finish); P2 passes it over
var ko_echo_timer := 0 # koEchoTimer: the frames since the KO's sound, plus 1, while its echo is due; 0 for none
var vr_v := 0 # VarRandom's locals while its Run reads its parameters (vr_begin, var_random)
var vrs_first := 0 # VarRangeSet's locals while its Run reads its parameters (vrs_begin, var_range_set)
var vrs_last := 59
var vr_lo := 0
var vr_hi := 1000
# PlaySnd's parameters while its Run reads them, or those of a hit's sound (newPlaySndParams, sound.go 1374-1382):
# snd_begin sets the defaults, play_sound hands them on. Of PlaySndParams only those PlaySnd's ported parameters set
var snd_ffx := ""
var snd_group := -1
var snd_number := 0
var snd_channel := -1
var snd_volume := 100
var snd_freqmul := 1.0
var snd_stop_on_get_hit := false
var snd_low_priority := false
var snd_loop := false
var snd_volume_scaled := false
var snd_pan := 0.0
var snd_abs_pan := false
var spr_priority := 0 # sprPriority: the drawing order, for whoever draws (rendering/draw_order.gd); set by the Statedef, SprPriority and a hit
var guard_flag := false # SCF_guard: it could guard this tick (actionRun)
# inguarddist: set by hit detection when an enemy in move type A has it in guard distance, cleared before each detection
# (World.action_finish)
var in_guard_dist := false

# The variables: maps with no upper index, as IKEMEN GO's (an unset one reads 0)
var vars := {}
var fvars := {}
var sysvars := {}
var sysfvars := {}

# The character's constants, as const() reads them (char_data's)
var constants := {} # const()'s values, in the units of the character whose state runs (CharData.constants_at)


# Char.hitPause (char.go 9281-9283)
func hit_pause() -> bool:
	return hit_pause_time > 0


# Char.setFacing (char.go 8263-8270)
func set_facing(f: float) -> void:
	if f != 0.0:
		if (facing < 0.0) != (f < 0.0):
			facing *= -1.0
			vel.x *= -1.0


# Char.setPosX (char.go 7467-7483): a player's move tells the world its enemy-near lists are stale, a helper's
# empties its own; with all, the old position takes the new one too
func set_pos_x(x: float, all := false) -> void:
	if pos.x != x:
		if player_type:
			world.enemy_near_changed = true
		else:
			enemy_near_clear()
		pos.x = x
	if all:
		old_pos.x = x
		inter_pos.x = x


# Char.setPosY (char.go 7485-7491)
func set_pos_y(y: float, all := false) -> void:
	pos.y = y
	if all:
		old_pos.y = y
		inter_pos.y = y


# Char.setPosZ (char.go 7493-7507): z is in the enemy-near lists too
func set_pos_z(z: float, all := false) -> void:
	if pos.z != z:
		if player_type:
			world.enemy_near_changed = true
		else:
			enemy_near_clear()
		pos.z = z
	if all:
		old_pos.z = z
		inter_pos.z = z


# Char.enemyNearP2Clear (char.go 3613-3616)
func enemy_near_clear() -> void:
	p2_enemy_list.clear()
	enemy_near_list.clear()


# Char.distX (char.go 8977-8998): opp's x minus this one's, in oc's local scale, 0 within 0.0001. In a state of a MUGEN
# character's, one that is held is where its holder has it, with what it added itself, and not where it stands
func dist_x(opp, oc) -> float:
	var cpos := Support.f32(pos.x * local_scale)
	if bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character():
		var bt = world.player_by_id(bind_to_id)
		if bt != null:
			cpos = Support.f32(Support.f32(bt.pos.x * bt.local_scale) +
					Support.f32(Support.f32(bt.facing * Support.f32(bind_pos.x + bind_pos_add.x)) * local_scale))
	var opos := Support.f32(opp.pos.x * opp.local_scale)
	var dist := Support.f32(Support.f32(opos - cpos) / oc.local_scale)
	if absf(dist) < Support.f32(0.0001):
		dist = 0.0
	return dist


# Char.rdDistX (char.go 9089-9101), for an entity that exists: the distance along the facing, truncated to a whole
# number for a character written before MUGEN 1.0
func rd_dist_x(rd, oc) -> float:
	var dist := Support.f32(facing * dist_x(rd, oc))
	if st_wgi().before_mugen_1():
		dist = float(Support.i32_of(dist))
	return dist


# Char.p2 (char.go 5136-5146): the nearest enemy, kept as the last P2 found
func p2():
	var p = world.enemy_near(self, 0, true)
	if p != null:
		p2_enemy_backup = p.id
	return p


# Whether what an entity faces is behind it, for the automatic turn and a state's own facep2: the environment says what that is.
func should_face_p2() -> bool:
	return world.environment.faces_away(self)


# Char.shouldFaceP2 (char.go 6534-6559): P2, or the last one found, is behind. z is off (the stage's zmin equals its
# zmax), so its tie breaker on z is not ported; AssertSpecial's noturntarget is not ported (its flag is never set).
func p2_is_behind() -> bool:
	var e = p2()
	if e == null:
		e = world.player_by_id(p2_enemy_backup)
	return e != null and rd_dist_x(e, self) < 0


# Char.autoTurn (char.go 6490-6504): a player whose P2 is behind turns, with the turning animation standing or
# crouching, unless AssertSpecial's noautoturn holds. The stage's autoturn is on (vibugen's stage writes it).
func auto_turn() -> void:
	if helper_index == 0 and not no_auto_turn and should_face_p2():
		if state_type == "S" and anim_no != 5:
			change_anim(5)
		elif state_type == "C" and anim_no != 6:
			change_anim(6)
		set_facing(-facing)


# Char.computeDamage (char.go 8667-8696), on the victim: the attack over the defence, at least 1, at most the life left
# (bounds), short of a KO without kill (a MUGEN character's too at life 0), rounded half away from zero
func compute_damage(damage: float, kill: bool, absolute: bool, atkmul: float, _attacker, bounds: bool) -> int:
	if damage == 0 or not absolute and atkmul == 0:
		return 0
	if not absolute:
		damage *= float(atkmul) / final_defense
	if damage > 0 and damage < 1:
		damage = 1
	if bounds and damage > float(life):
		damage = float(life)
	if not kill and damage >= float(life):
		if life > 0 or st_wgi().mugen_character():
			damage = float(life - 1)
	var r: float = round(damage) # math.Round, half away from zero; then F64toI32, clamped (common.go 334-342)
	if r >= 2147483647.0:
		return 2147483647
	if r <= -2147483648.0:
		return -2147483648
	return int(r)


# Char.gethitAnimtype (char.go 7879-7891)
func gethit_animtype() -> int:
	if ghv.fallflag:
		return ghv.fall_animtype
	if state_type == "A":
		return ghv.airanimtype
	if ghv.groundanimtype >= HitDef.RA_BACK and ghv.yvel == 0:
		return 2 # RA_Hard
	return ghv.groundanimtype


# Char.addTarget (char.go 9869-9873)
func add_target(target_id: int) -> void:
	if not has_target(target_id):
		targets.append(target_id)


# targetDrop.Run's locals (bytecode.go 10056): excludeid -1, keepone true, before its parameters
func td_begin() -> void:
	td_exclude_id = -1
	td_keep_one = true


# targetDrop.Run's end (bytecode.go 10066-10069) and Char.targetDrop with no character to exclude (char.go 8601-8640): with
# no excludeid every target is let go; with one, the targets whose last hit has that id stay, and of those keepone keeps one,
# drawn from the generator even when there is only one. One let go by keepone, or with every other, goes to its own state 5050
# if it was held and this character was hit on the last tick (8628-8633)
func target_drop() -> void:
	if targets.is_empty():
		return
	var kept := PackedInt32Array()
	for tid in targets:
		var t = world.player_by_id(tid)
		if td_exclude_id < 0 or t != null and t.ghv.hitid == td_exclude_id:
			kept.append(tid)
		elif t != null:
			_let_go(t)
	targets = kept
	if kept.is_empty() or td_exclude_id >= 0 and not td_keep_one:
		return
	var one := world.rand(0, kept.size() - 1) if td_exclude_id >= 0 else -1
	targets = PackedInt32Array()
	for i in kept.size():
		if i == one:
			targets.append(kept[i])
		else:
			var t = world.player_by_id(kept[i])
			if t != null:
				if get_hit and t.is_target_bound():
					StateRunner.change_state(t, 5050, -1, -1, t.char_data)
				_let_go(t)


# A target let go: out of its bind (gethitBindClear, char.go 10081-10085), then this character out of those that hold it
func _let_go(t) -> void:
	t.gethit_bind_clear()
	t.ghv.drop_player_id(id)


# The start of the Run of TargetBind, TargetState, TargetFacing, TargetLifeAdd, TargetPowerAdd and TargetVelSet (bytecode.go 9690-9895,
# 9908-9950, 10016-10040): any target, one tick, no offset, kill true, absolute false; value has no default, for each needs one
func tg_begin() -> void:
	tg_id = -1
	tg_value = 0
	tg_time = 1
	tg_pos = Vector3.ZERO
	tg_kill = true
	tg_absolute = false


# pause.Run's start (bytecode.go 10427-10428)
func pause_begin() -> void:
	sp_time = 0
	sp_move_time = 0
	world.pause_bg = true
	world.pause_end_cmd_buf_time = 0


# superPause.Run's start (bytecode.go 10469-10484): 30 ticks, unhittable, the stage at half its light and standing still, its
# spark the common action 100 at this character's axis
func sp_begin() -> void:
	sp_time = 30
	sp_move_time = 0
	sp_unhittable = true
	sp_p2_def_mul = Support.f32(char_data.table["super.targetdefencemul"])
	sp_anim = 100
	sp_ffx = "f"
	sp_pos = Vector3.ZERO
	world.super_brightness = 0.5
	world.super_pause_bg = true
	world.super_end_cmd_buf_time = 0


# superPause_p2defmul (bytecode.go 10515-10519): a value of 0 or less leaves the character's own
func sp_set_p2_def_mul(x: float) -> void:
	if x > 0:
		sp_p2_def_mul = x


# superPause.Run's end (bytecode.go 10531-10550): its spark, behind no other, then Char.setSuperPauseTime
func super_pause() -> void:
	if sp_anim >= 0:
		spawn_spark(sp_anim, sp_ffx, [sp_pos.x, sp_pos.y], 0)
	set_super_pause_time(sp_time, sp_move_time, sp_unhittable, sp_p2_def_mul)


# Char.setPauseTime (char.go 9155-9171): the pause that begins on the next tick, unless one another player asked for on this
# tick is as long: a player's own, or one asked for from a state of another's, replaces it whatever its length. Then this
# character's move time, none if it is longer than the pause; one tick less while a pause runs, for this tick was counted
func set_pause_time(t: int, move: int) -> void:
	if ~t < world.pause_time_buffer or world.pause_player_no == player_no or player_no != state_owner_player_no():
		world.pause_time_buffer = ~t
		world.pause_player_no = player_no
		if world.pause_end_cmd_buf_time < 0 or world.pause_end_cmd_buf_time > t:
			world.pause_end_cmd_buf_time = 0
	pause_move_time = maxi(0, move)
	if pause_move_time > t:
		pause_move_time = 0
	elif world.pause_time > 0 and pause_move_time > 0:
		pause_move_time -= 1


# Char.setSuperPauseTime (char.go 9173-9213): the same for a super pause; then, for one tick more, since the pause begins on the
# next, the ticks no attack can hit this character and those it is drawn bright; and p2defmul for every character of
# another side, taken by the next update of each (World.update_tick)
func set_super_pause_time(t: int, move: int, unhittable: bool, p2_def_mul: float) -> void:
	if ~t < world.super_time_buffer or world.super_player_no == player_no or player_no != state_owner_player_no():
		world.super_time_buffer = ~t
		world.super_player_no = player_no
		if world.super_end_cmd_buf_time < 0 or world.super_end_cmd_buf_time > t:
			world.super_end_cmd_buf_time = 0
	super_move_time = maxi(0, move)
	if super_move_time > t:
		super_move_time = 0
	elif world.super_time > 0 and super_move_time > 0:
		super_move_time -= 1
	var with_this := Support.i32(t + int(t > 0))
	if unhittable:
		unhittable_time = with_this
	ignore_darken_time = with_this
	_share_ignore_darken_time()
	if p2_def_mul != 1.0:
		for e in world.run_order:
			if e.team_side != team_side:
				e.super_defense_mul_buffer = Support.f32(e.super_defense_mul_buffer * p2_def_mul)


# Char.propagateIgnoreDarkenTime (char.go 9216-9253): bright too are all that share this one's palette effect: up from a helper without a
# palette of its own to the one whose it is, and from there down
func _share_ignore_darken_time() -> void:
	var top = self
	while not top.own_palette and top.parent() != null:
		top = top.parent()
	var asked := ignore_darken_time
	var shared := [top]
	while not shared.is_empty():
		var e = shared.pop_back()
		e.ignore_darken_time = asked
		for h in world.helpers[player_no]:
			if h.parent_id == e.id and not h.own_palette:
				shared.append(h)


# Char.pauseTimeTrigger (char.go 6035-6044), IKEMEN GO's PauseTime, which the traces hold: the ticks left of the pause that
# holds this character, the longer of the two; 0 for one that moved in it as this tick began
func pause_time_left() -> int:
	var p := 0
	if world.super_time > 0 and prev_super_move_time == 0:
		p = world.super_time
	if world.pause_time > 0 and prev_pause_move_time == 0 and p < world.pause_time:
		p = world.pause_time
	return p


# Char.hitAdd (char.go 7521-7553): hits added to this character's counts (HitCount and UniqHitCount), and to those received
# by its first target that exists or, when it holds none, by each player of the other side that has some or is in move
# type H. received_hits is read by the fight screen's combo count, which is not ported, and by nothing a character reads
func hit_add(h: int) -> void:
	if h == 0:
		return
	hit_count = Support.i32(hit_count + h)
	unique_hit_count = Support.i32(unique_hit_count + h)
	if not targets.is_empty():
		for tid in targets:
			var t = world.player_by_id(tid)
			if t != null:
				t.received_hits = Support.i32(t.received_hits + h)
				break
	elif team_side != 0:
		for e in world.players:
			if e.player_type and team_side - 1 != (e.player_no & 1) and (e.received_hits != 0 or e.move_type == "H"):
				e.received_hits = Support.i32(e.received_hits + h)


# Char.getTarget (char.go 8338-8364) with no index, which is IKEMEN GO's own: the targets that exist, with an id of 0 or more
# those last hit by a HitDef of that id
func _targets_asked() -> Array:
	var out := []
	for tid in targets:
		var t = world.player_by_id(tid)
		if t != null and (tg_id < 0 or t.ghv.hitid == tg_id):
			out.append(t)
	return out


# Char.targetBind (char.go 8381-8393): each target held by this one, at the offset in its own units. As IKEMEN GO writes it,
# the offset is scaled again for each target, not from the first
func target_bind() -> void:
	_hold(_targets_asked(), tg_pos)


func _hold(who: Array, at: Vector3) -> void:
	for t in who:
		t.set_bind_to(self)
		t.set_bind_time(tg_time)
		t.bind_facing = 0
		at *= Support.f32(local_scale / t.local_scale)
		t.bind_pos = at


# The start of bindToTarget.Run (bytecode.go 9782-9784): any target, one tick, at its feet, and at the height and depth this one has
func bt_begin() -> void:
	tg_id = -1
	tg_time = 1
	tg_pos = Vector3(0.0, NAN, NAN)
	tg_part = ""


# bindToTarget.Run's end and Char.bindToTarget (bytecode.go 9806-9809, char.go 8395-8427): this one to the first target, a place from
# its feet, its head (H) or its middle (M), x along the way it faces; and the target held where it then is, for as long
func bind_to_target() -> void:
	var found := _targets_asked()
	if found.is_empty():
		return
	var t = found[0]
	var at := tg_pos
	if tg_part != "":
		var part := "size.head.pos" if tg_part == "H" else "size.mid.pos"
		var units := Support.f32(t.char_data.local_scale / local_scale)
		at.x += Support.f32(t.size_of(part + ".x") * units)
		at.y += Support.f32(t.size_of(part + ".y") * units)
	var to_mine := Support.f32(t.local_scale / local_scale)
	var to_its := Support.f32(local_scale / t.local_scale)
	if not is_nan(at.x):
		set_pos_x(Support.f32(Support.f32(t.pos.x * to_mine) + Support.f32(at.x * t.facing)), true)
	if not is_nan(at.y):
		set_pos_y(Support.f32(Support.f32(t.pos.y * to_mine) + at.y), true)
	_hold([t], Vector3(Support.f32(facing * dist_x(t, self)), Support.f32(Support.f32(t.pos.y * to_mine) - Support.f32(pos.y * to_its)),
			Support.f32(Support.f32(t.pos.z * to_mine) - Support.f32(pos.z * to_its))))


# Char.targetVelSetX and targetVelSetY (char.go 8531-8549): each target's velocity, in its own units, from tg_pos; as IKEMEN GO writes
# it, the value is scaled again for each target, not from the first
func target_vel_set(axis: int) -> void:
	var v := tg_pos[axis]
	for t in _targets_asked():
		v = Support.f32(v * Support.f32(local_scale / t.local_scale))
		t.vel[axis] = v


# moveHitReset.Run (bytecode.go 11585-11597): Char.clearMoveHit (char.go 4636-4639), so that MoveContact and its like are 0 again. What has
# been hit, and how often, stays
func move_hit_reset() -> void:
	move_contact_time = 0
	counter_hit = false


# attackDist.Run (bytecode.go 10977-11006): how near in front (side 0) or behind (1) the HitDef lets an opponent guard
func attack_dist(side: int, distance: float) -> void:
	hitdef.guard_dist_x[side] = maxf(0.0, distance)


# Char.targetState (char.go 8516-8529): each target without control into a state of the state owner's, or from state -2 or -4
# of this character's own; nothing for a state below 0. The change waits for the target's own turn
func target_state() -> void:
	if tg_value < 0:
		return
	var owner: CharData = char_data if minus == -2 or minus == -4 else state_owner
	for t in _targets_asked():
		t.ctrl = false
		StateRunner.state_change_1(t, tg_value, owner)


# Char.targetFacing (char.go 8366-8379): each target turned as this one faces, or against it for a value below 0; 0 does nothing
func target_facing() -> void:
	if tg_value == 0:
		return
	for t in _targets_asked():
		t.set_facing(facing if tg_value > 0 else -facing)


# Char.targetLifeAdd (char.go 8429-8459): the value as damage, over the target's defence, taken at once; its kill stays among
# the get-hit values, where only the trigger GetHitVar(kill), IKEMEN GO's own, would read it before the next hit writes its
# own. Red life and dizzy points are IKEMEN GO's own too: not kept
func target_life_add() -> void:
	if tg_value == 0:
		return
	for t in _targets_asked():
		t.life_add(-float(t.compute_damage(-float(tg_value), tg_kill, tg_absolute, 1.0, self, true)), true, true)
		t.ghv.kill = tg_kill


# Char.targetPowerAdd (char.go 8461-8470): to each target that is a player
func target_power_add() -> void:
	for t in _targets_asked():
		if t.player_type:
			t.power_add(tg_value)


# Char.isTargetBound (char.go 7893-7895), GetHitVar(isbound) too: held by one of those that have it as a target
func is_target_bound() -> bool:
	return ghv.id_match(bind_to_id)


# Char.setBindToId (char.go 9923-9940) for a target's bind: held by to, which this one stops holding
func set_bind_to(to) -> void:
	bind_to_id = to.id
	if to.bind_to_id == id:
		to.reset_bind()


# Char.setBindTime (char.go 9909-9915): 0 ends the bind
func set_bind_time(time: int) -> void:
	if time == 0:
		reset_bind()
		return
	bind_time = time


# Char.resetBind (char.go 9917-9921): the offset stays, and nothing reads it
func reset_bind() -> void:
	bind_time = 0
	bind_to_id = -1
	bind_facing = 0


# bindToParent.Run and bindToRoot.Run (bytecode.go 11429-11518), their time, facing and pos in tg_time, bind_facing and tg_pos: held to
# its parent, or its root, from this tick's update on. Without one, as a player is, nothing happens but the facing, which nothing reads then
func set_bind_facing(way: int) -> void:
	if way != 0:
		bind_facing = signi(way)


func bind_to_parent() -> void:
	_bind_to(parent())


func bind_to_root() -> void:
	_bind_to(root())


func _bind_to(holder) -> void:
	if holder == null:
		return
	bind_pos = tg_pos
	set_bind_to(holder)
	set_bind_time(tg_time)


# Char.gethitBindClear (char.go 10081-10085)
func gethit_bind_clear() -> void:
	if is_target_bound():
		reset_bind()


# Char.updateBinding (char.go 9942-9978), called at the end of the holder's turn: a bind whose time ran out goes only now, so
# that isbound lasts until here; another gives this one the holder's velocity, a number that keeps its size in other units,
# x along the holder's facing, and its place
func update_binding() -> void:
	if bind_time == 0 and bind_to_id > 0:
		reset_bind()
	if bind_to_id < 0 or bind_time == 0:
		return
	var bt = world.player_by_id(bind_to_id)
	if bt == null:
		reset_bind()
		return
	if bt.has_target(id):
		if not is_nan(bind_pos.x):
			vel.x = Support.f32(Support.f32(facing * bt.facing) * bt.vel.x)
		if not is_nan(bind_pos.y):
			vel.y = bt.vel.y
		if not is_nan(bind_pos.z):
			vel.z = bt.vel.z
	bind_to_player(bt)


# Char.bindToPlayer (char.go 9981-10025): on each axis that is held, the holder's place plus the offset, x along its facing;
# the old and the drawn place as far behind as the holder's are; no offset of a hit left to apply; and its facing by the holder's. A
# helper is over its holder's ground
func bind_to_player(bt) -> void:
	if helper_index != 0:
		ground_y = Support.f32(bt.ground_y * Support.f32(bt.local_scale / local_scale))
	if not is_nan(bind_pos.x):
		set_pos_x(Support.f32(Support.f32(Support.f32(bt.pos.x * bt.local_scale) / local_scale) +
				Support.f32(bt.facing * Support.f32(bind_pos.x + bind_pos_add.x))), true)
		inter_pos.x = Support.f32(inter_pos.x + Support.f32(bt.inter_pos.x - bt.pos.x))
		old_pos.x = Support.f32(old_pos.x + Support.f32(bt.old_pos.x - bt.pos.x))
		pushed = pushed or bt.pushed
		ghv.xoff = 0.0
	if not is_nan(bind_pos.y):
		set_pos_y(Support.f32(Support.f32(Support.f32(bt.pos.y * bt.local_scale) / local_scale) +
				Support.f32(bind_pos.y + bind_pos_add.y)), true)
		inter_pos.y = Support.f32(inter_pos.y + Support.f32(bt.inter_pos.y - bt.pos.y))
		old_pos.y = Support.f32(old_pos.y + Support.f32(bt.old_pos.y - bt.pos.y))
		ghv.yoff = 0.0
	if not is_nan(bind_pos.z):
		set_pos_z(Support.f32(Support.f32(Support.f32(bt.pos.z * bt.local_scale) / local_scale) +
				Support.f32(bind_pos.z + bind_pos_add.z)), true)
		inter_pos.z = Support.f32(inter_pos.z + Support.f32(bt.inter_pos.z - bt.pos.z))
		old_pos.z = Support.f32(old_pos.z + Support.f32(bt.old_pos.z - bt.pos.z))
		pushed = pushed or bt.pushed
		ghv.zoff = 0.0
	if bind_facing != 0:
		set_facing(bt.facing * bind_facing)


# Char.dropTargets (char.go 10087-10110), at the end of actionPrepare: a target neither in move type H nor about to change
# state is let go before the attacker's states read its targets, one hit by a HitDef of type None first of all (the
# others leave by exitTarget, a part of a tick earlier). The last target takes its place. One with a ReversalDef keeps its own
func drop_targets() -> void:
	if hitdef.reversal_attr != 0 and hitdef.reversal_attr != HitDef.IERR:
		return
	var i := 0
	while i < targets.size():
		var t = world.player_by_id(targets[i])
		if t != null and t.move_type != "H" and not t.changing_state:
			targets[i] = targets[targets.size() - 1]
			targets.resize(targets.size() - 1)
			if t.ghv.hit_type != 0:
				t.ghv.hitid = -1
		else:
			i += 1


# Char.targetDrop(-1, keep, true) (char.go 8585-8599): every target but keep dropped, its hold on this one with it
# (_let_go)
func target_drop_keep(keep: int) -> void:
	var kept := PackedInt32Array()
	for tid in targets:
		var t = world.player_by_id(tid)
		if t == null:
			continue
		if t.id == keep:
			kept.append(tid)
		else:
			_let_go(t)
	targets = kept


# defenceMulSet.Run's end (bytecode.go 11065-11095): for a MUGEN character (the state owner's version: stWgi while
# the state runs) onHit and mulType 0, the multiplier 1 over the value, held back until a hit; otherwise the value
func defence_mul_set() -> void:
	var mugen: bool = st_wgi().mugen_character()
	custom_defense = Support.f32(1.0 / dm_value) if mugen else Support.f32(dm_value)
	defense_mul_delay = mugen


# Char.alive (char.go 5225-5227)
func alive() -> bool:
	return not ko


# Char.lifeAdd (char.go 8698-8736): nothing for 0; divided by the defence unless absolute; damage of at least 1;
# rounded half away from zero; a sum that wraps past int32 is 0; without kill, life stays at 1 (a MUGEN character's
# too when already at 0); then lifeSet. receivedDmg, which only the score reads, is not kept
func life_add(add: float, kill: bool, absolute: bool) -> void:
	if add == 0:
		return
	if not absolute:
		add /= final_defense
	if add > -1 and add < 0:
		add = -1
	var add_i := int(round(add))
	var new_life := Support.i32(life + add_i)
	if (add_i > 0 and new_life < life) or (add_i < 0 and new_life > life):
		new_life = 0
	if not kill and new_life <= 0:
		new_life = 1 if life > 0 or st_wgi().mugen_character() else 0
	life_set(new_life)


# lifeAdd.Run's start (bytecode.go 10088): absolute false, kill true
func la_begin() -> void:
	la_absolute = false
	la_kill = true


# lifeAdd.Run's value (bytecode.go 10096-10101): a heal by a MUGEN character made absolute, then Char.lifeAdd
func life_add_value(v: int) -> void:
	if v > 0 and st_wgi().mugen_character():
		la_absolute = true
	life_add(float(v), la_kill, la_absolute)


# Char.lifeSet (char.go 8738-8790): nothing for an alive entity in the round's no-damage time; clamped to 0 and the
# maximum. Life 0 of a living player writes the other side's win type: its own doing (Suicide, a blow of its own helper's
# too), its side's (Teammate), a guard that did not save it (Cheese), a hyper, a special, a throw or none of those
# (Normal). The KO itself is World.action_finish's. lastHitter, which only the score reads, is not kept
func life_set(v: int) -> void:
	if alive() and world.round_no_damage():
		return
	life = clampi(v, 0, life_max)
	if life != 0 or not player_type or team_side == 0 or not alive() or helper_index != 0:
		return
	var by: int = state_owner_player_no() if move_type != "H" else ghv.playerno
	var other := (~player_no) & 1
	if by == player_no:
		world.win_type[other] = World.WT_SUICIDE
	elif by >= 0 and by & 1 == player_no & 1:
		world.win_type[other] = World.WT_TEAMMATE
	elif move_type != "H": # in a state of the other side's: the win type stays as it was
		return
	elif ghv.guardko:
		world.win_type[other] = World.WT_CHEESE
	elif ghv.attr & HitDef.AT_AH != 0:
		world.win_type[other] = World.WT_HYPER
	elif ghv.attr & HitDef.AT_AS != 0:
		world.win_type[other] = World.WT_SPECIAL
	elif ghv.attr & HitDef.AT_AT != 0:
		world.win_type[other] = World.WT_THROW
	else:
		world.win_type[other] = World.WT_NORMAL


# Char.win, lose, drawgame, winKO, loseKO, winTime, loseTime, winPerfect (char.go 6357-6374, 5624-5637, 5427-5429):
# the round's winning side against the entity's; a perfect win type is WT_PNormal (11) to WT_CNormal (19), not included
func win() -> bool:
	return team_side != 0 and world.win_team == player_no & 1


func lose() -> bool:
	return team_side != 0 and world.win_team == (~player_no) & 1


func drawgame() -> bool:
	return world.round_state() >= 3 and world.win_team < 0


func win_ko() -> bool:
	return win() and world.finish_type == World.FT_KO


func lose_ko() -> bool:
	return lose() and world.finish_type == World.FT_KO


func win_time() -> bool:
	return win() and world.finish_type == World.FT_TO


func lose_time() -> bool:
	return lose() and world.finish_type == World.FT_TO


func win_perfect() -> bool:
	var t: int = world.win_type[player_no & 1]
	return win() and t >= 11 and t < 19


# The entity made ready for a round (System.resetRound's part for each player, system.go 2512-2518): its targets
# dropped and its explods removed, back at its start without control, then Char.clearState (char.go 3546-3571) and Char.prepareNextRound
# (3619-3661), what each clears and is kept here. The rest goes on from the round before: life and power, the animation, the
# last P2 found. The state is 0 until state 5900 (3226), whose PrevStateNo is so 0. prepareNextRound's flags that actionPrepare sets
# again before anything reads them (the screen bound, the push, the camera's) are left as they are.
func prepare_round() -> void:
	targets.clear()
	explods.clear() # clearPlayerAssets (2347-2374)
	world.remove_projectiles(self)
	pos_reset()
	_clear_state()
	if rounds_existed() > 0: # prepareNextRound, 3639-3655
		palfx.clear()
	else:
		palfx = PalFx.new()


# Char.clearState and prepareNextRound, but for the palette effect: what a helper is made with too
func _clear_state() -> void:
	state_type = "S"
	move_type = "I"
	physics = "N"
	state_no = 0
	hitdef.reset(self)
	ghv.reset(self)
	ghv.xoff = 0.0
	ghv.yoff = 0.0
	ghv.zoff = 0.0
	mhv_overridden = false
	mhv_power = 0
	mhv_cornerpush_veloff = 0.0
	mhv_sparkxy = [0.0, 0.0]
	mhv_frame = false
	mhv_playerid = 0
	mhv_playerno = 0
	hitby = _cleared_hitby()
	hover = _cleared_hover()
	move_contact_type = 0
	move_contact_time = 0
	proj_contact_type = Projectile.PC_HIT
	proj_contact_time = -1
	proj_contact_id = 0
	hitdef_contact = false
	fall_time = 0
	hit_state_change_idx = -1
	push_affect_team = 1
	# prepareNextRound: the system variables, and CharSystemVar's fields
	sysvars.clear()
	sysfvars.clear()
	air_jump_count = 0
	no_walk = false
	no_auto_turn = false
	no_stand_guard = false
	no_crouch_guard = false
	no_air_guard = false
	unguardable = false
	no_juggle_check = false
	invisible = false
	angle = 0.0
	angle_draw = false
	angle_draw_scale = Vector2.ONE
	trans = "default"
	alpha = Vector2i(255, 0)
	prev_no_stand_guard = false
	hit_count = 0
	guard_count = 0
	unique_hit_count = 0
	unhittable_time = 0
	super_move_time = 0
	pause_move_time = 0
	prev_super_move_time = 0
	prev_pause_move_time = 0
	ignore_darken_time = 0
	hit_pause_time = 0
	ctrl = false # systemFlag
	ko = false
	over_alive = false
	over_ko = false
	guard_flag = false
	standby = false
	get_hit = false # specialFlag
	reset_bind()
	bind_pos = Vector3.ZERO
	bind_pos_add = Vector3.ZERO
	pos_freeze = false
	width_set = false
	width_edge_set = false
	spr_priority = 0
	received_hits = 0
	# the sizes in its character's units, whatever units it is in (3627-3629): a helper made in the states of a character of another localcoord is
	# so, on its first tick, wider or narrower than it is from the next one on, when reset_size sets them
	var b := _size_box()
	size_width = [b[2], -b[0]]
	size_height = [-b[1], b[3]]
	edge_width = [0.0, 0.0]
	attack_mul = [1.0, 1.0, 1.0, 1.0]
	fall_defense_mul = 1.0
	super_defense_mul = 1.0
	super_defense_mul_buffer = 1.0
	custom_defense = 1.0
	defense_mul_delay = false
	final_defense = float(char_data.constants["data.defence"]) / 100.0
	counter_hit = false
	dust_count = 0
	old_pos = pos
	inter_pos = pos
	after_image = null
	enemy_near_clear()


# The start of hitDef.Run's palette effect for the one it hits, of this HitDef or of a projectile's: none until a parameter asks for it,
# then HitDef.reset's (char.go 825-828). reversalDef.Run has no part for MUGEN 1.1's inverted blend; its attribute is stored before any
# other parameter
func hd_palfx(hd: HitDef = hitdef) -> PalFx:
	if hd.palfx == null:
		hd.palfx = PalFx.new()
		if hd.reversal_attr == 0:
			hd.palfx.begin(st_wgi())
		else:
			hd.palfx.clear(true)
		hd.palfx.mul = Vector3i(255, 255, 255)
	return hd.palfx


# afterImage.Run's start (bytecode.go 7385-7401): new ones, always, in place of those there are
func after_image_begin() -> void:
	after_image = AfterImage.new(st_wgi())


# afterImageTime.Run (7422-7448): whether it has any to change; without, not even its value is worked out
func has_after_image() -> bool:
	return after_image != null


# Char.cueDraw's part on afterimages (char.go 12935, 13001-13008), once a frame, after everything has moved. ends: the frame to come
# ends its tick, on which a picture is kept, unless a pause holds the character
func cue_after_images(ends: bool) -> void:
	if after_image == null or anim == null:
		return
	if not after_image.active():
		after_image = null
		return
	var now := AfterImage.Picture.new()
	now.element = cur_frame
	now.owner = anim_char()
	now.place = _picture_pos()
	now.size = draw_scale()
	now.angle = draw_angle()
	now.facing = facing
	now.priority = spr_priority
	now.undarkened = ignore_darken_time > 0
	after_image.cue(now, ends and (act_tmp > 0 or hit_pause() and after_image.ignore_hit_pause))


# Where a character's picture is drawn (Char.cueDraw, char.go 12887-12888, 13010-13013), in units of the 320-wide screen: a hit shakes it
# back by one on every other tick
func draw_pos() -> Vector2:
	var at := _picture_pos()
	if ghv.hitshaketime > 0 and state_time & 1:
		at.x -= facing
	return at


func _picture_pos() -> Vector2:
	return Vector2(Support.f32(inter_pos.x * local_scale) + Support.f32(offset_x() * local_scale),
			Support.f32(inter_pos.y * local_scale) + Support.f32(offset_y() * local_scale))


# and at what size (12892-12901): its own, whoever's state it is in. x is below 0 when it faces left
func draw_scale() -> Vector2:
	return Vector2(Support.f32(char_data.local_scale * facing) * constants["size.xscale"], char_data.local_scale * constants["size.yscale"]) * angle_draw_scale


# How far it is turned about its axis, mirrored already, in degrees: to the left, as Sprite2D's rotation is not (Char.cueDraw, 12921-12934)
func draw_angle() -> float:
	if not angle_draw:
		return 0.0
	return -angle if facing < 0 else angle


# The start of explod.Run (bytecode.go 6186-6212): one more explod, whose parameters then go into explod; none, and no parameter is
# read, when the character has as many as it may (Char.spawnExplod, char.go 7011-7026). For a character of MUGEN 1.1's states its pos is
# measured from the stage's middle, unless postype says from what
func explod_begin() -> bool:
	if explods.size() >= EXPLOD_MAX:
		return false
	explod = Explod.new(self)
	explod.id = 0
	var v: Array = st_wgi().mugen_version
	if v[0] == 1 and v[1] == 1:
		explod.postype = "None"
		if PalFx.default_blend(st_wgi()) != 0: # its character's own palette effect, until the next PalFX
			palfx.invertblend = -2
	return true


# random (6253-6263): the axis's part of pos, moved by up to half of size either way. It draws for a size of 0 too
func explod_random(axis: int, size: float) -> void:
	explod.relative[axis] = Support.f32(explod.relative[axis] + random_part(size))


# A number drawn from as far below 0 as above, size between the two
func random_part(size: float) -> float:
	var half := Support.f32(size / 2.0)
	return world.rand_f(-half, half)


# gameMakeAnim.Run's start (bytecode.go 7220-7234): an explod of id 0 in front of the characters, behind every other there, from the
# character whatever its version; none, and no parameter is read, when there are too many
func game_anim_begin() -> bool:
	if explods.size() >= EXPLOD_MAX:
		return false
	explod = Explod.new(self)
	explod.id = 0
	explod.layer = 1
	explod.sprpriority = Support.I32_MIN
	explod.own_pal = true
	return true


# Its end (7267-7272)
func game_anim_end() -> void:
	explod.relative.x -= char_data.constants["size.draw.offset.x"]
	explod.relative.y -= char_data.constants["size.draw.offset.y"]
	explod_end()


# The end of an Explod (6498-6502)
func explod_end() -> void:
	explod.place(self)
	_commit_explod(explod)


# Char.commitExplod (char.go 7087-7160): with an action that does not exist there is no explod. The action is this character's own in
# another's state too (animPN)
func _commit_explod(x: Explod) -> void:
	var actions = char_data.anims if x.anim_ffx == "" or x.anim_ffx == "s" else world.common_anims
	var index: int = actions.index_of(x.anim_no) if actions != null else -1
	if index >= 0:
		x.start(actions, index)
		explods.append(x)


# Char.numExplod, through getMultipleExplods and matchId (char.go 5687-5697, 7029-7061, 1849-1851): those with this id, or for one below
# 0 all but the engine's own; of a player's and its helpers', each has its own
func num_explod(id_asked: int) -> int:
	var n := 0
	for x in explods:
		if x.id >= 0 and x.owner_id == id and (id_asked < 0 or x.id == id_asked):
			n += 1
	return n


# Those a ModifyExplod changes (Char.getMultipleExplods): the same ones
func explods_with_id(id_asked: int) -> Array[Explod]:
	return explods.filter(func(x: Explod) -> bool: return x.id >= 0 and x.owner_id == id and (id_asked < 0 or x.id == id_asked))


# Char.removeExplod (char.go 7175-7200), the same ones, at once
func remove_explods(id_asked: int) -> void:
	for i in range(explods.size() - 1, -1, -1):
		if explods[i].id >= 0 and explods[i].owner_id == id and (id_asked < 0 or explods[i].id == id_asked):
			explods.remove_at(i)


# The start of projectile.Run (bytecode.go 8098-8118): one more projectile, whose parameters then go into projectile, counted from here on;
# none, and no parameter is read, when the player and his helpers have as many as he may (Char.spawnProjectile, char.go 7586-7601)
func proj_begin() -> bool:
	if world.projectiles_of(player_no) >= PROJECTILE_MAX:
		return false
	projectile = Projectile.new(self)
	world.add_projectile(projectile)
	return true


# Its end (bytecode.go 8389-8421), then Char.commitProjectile (char.go 7604-7655). An action that does not exist is the one the character
# plays now, from its start
func proj_end() -> void:
	var p := projectile
	p.hitdef.finalize(self, p)
	p.id = maxi(0, p.id)
	p.place(self)
	if p.anim_no < -2:
		p.anim_no = 0
	var actions = char_data.anims if p.anim_ffx == "" or p.anim_ffx == "s" else world.common_anims
	var index: int = actions.index_of(p.anim_no) if actions != null else -1
	if index < 0 and anim != null:
		p.set_anim("", anim_no)
		actions = anim.set
		index = actions.index_of(anim_no)
	if index >= 0:
		p.start(actions, index)
	var size := Vector2(size_of("size.xscale"), size_of("size.yscale"))
	if size_of("size.proj.doscale") != 0:
		p.scale *= size
	p.clsn_scale = Vector2(anim_char().constants["size.xscale"], anim_char().constants["size.yscale"])
	if st_wgi().mugen_character(): # a MUGEN character's projectile has no chain
		p.hitdef.chainid = -1
		p.hitdef.nochainid.fill(-1)


# What a projectile of this character's has just done (char.go 2713-2716, 13818-13829): the clock of its contacts begins again
func set_proj_contact(p: Projectile, kind: int) -> void:
	proj_contact_type = kind
	proj_contact_time = 0
	proj_contact_id = p.id


# ProjHitTime, ProjGuardedTime, ProjContactTime and ProjCancelTime (Char.projTimeTrigger, char.go 6050-6085): the ticks since the last
# contact of any of its projectiles, if it was of that kind and, for an id above 0, that projectile's; else -1
func proj_hit_time(id_asked: int) -> int:
	return _proj_time(id_asked, proj_contact_type == Projectile.PC_HIT)


func proj_guarded_time(id_asked: int) -> int:
	return _proj_time(id_asked, proj_contact_type == Projectile.PC_GUARDED)


func proj_contact_time_of(id_asked: int) -> int:
	return _proj_time(id_asked, proj_contact_type != Projectile.PC_CANCEL)


func proj_cancel_time(id_asked: int) -> int:
	return _proj_time(id_asked, proj_contact_type == Projectile.PC_CANCEL)


func _proj_time(id_asked: int, of_the_kind: bool) -> int:
	if helper_index != 0 or id_asked > 0 and id_asked != proj_contact_id or not of_the_kind: # canOwnProjectiles (6046-6048)
		return -1
	return proj_contact_time


# The spark of a hit or of a SuperPause, as hitResultCheck's hitspark and superPause.Run make it (char.go 11535-11563, bytecode.go
# 10534-10548): offset from this character, or from the one its ReversalDef reversed, forward and down, on the front layer, held by no pause
func spawn_spark(no: int, ffx: String, at: Array, priority: int, from = self) -> void:
	if explods.size() >= EXPLOD_MAX:
		return
	var x := Explod.new(self)
	x.set_anim(ffx, no)
	x.own_pal = true
	x.layer = 1
	x.sprpriority = priority
	x.relative = Vector3(at[0], at[1], 0)
	x.super_move_time = -1
	x.pause_move_time = -1
	x.place(from)
	_commit_explod(x)


# makeDust.Run (bytecode.go 10916-10967): its parameters go into dust_pos and dust_every
func dust_begin() -> void:
	dust_pos = Vector3.ZERO
	dust_every = 3


# From the axis, whatever [Size]'s draw.offset says. A pos2 makes nothing: its turn comes with the count just put back to 0
func dust_end() -> void:
	make_dust(Support.f32(dust_pos.x - char_data.constants["size.draw.offset.x"]),
			Support.f32(dust_pos.y - char_data.constants["size.draw.offset.y"]), dust_pos.z, dust_every)


# Char.makeDust (char.go 9314-9341): common action 120 in front of all else on the characters' layer, once in so many of the ticks the
# character acts. AssertSpecial's nomakedust is IKEMEN GO's own, and refused
func make_dust(x: float, y: float, z: float, every: int) -> void:
	if dust_count < maxi(1, every):
		return
	dust_count = 0
	if explods.size() >= EXPLOD_MAX:
		return
	var dust := Explod.new(self)
	dust.set_anim("f", 120)
	dust.sprpriority = Support.I32_MAX
	dust.relative = Vector3(x, y, z)
	dust.place(self)
	_commit_explod(dust)


# The get-hit acceleration in x and z, which IKEMEN GO adds in state -4 of its own system.zss. A MUGEN HitDef has none, so all a
# character has of it is that a velocity of -0 becomes 0
func gethit_x_accel() -> void:
	if state_time > 0 and state_no in [5030, 5035, 5040, 5050, 5071, 5200] and pause_time_left() == 0:
		vel.x = Support.f32(vel.x + ghv.xaccel)
		vel.z = Support.f32(vel.z + ghv.zaccel)


# The dust of a slide, which IKEMEN GO makes in state +1 of its own system.zss, after the character's: in move type H on the ground,
# or in state 52, when the character is one of its units or more from where that state last had it, and no pause runs
func slide_dust() -> void:
	var x := Support.f32(pos_x_of(self) + camera_pos_x())
	if world.pause_time == 0 and world.super_time == 0 and pos.y == ground_y and \
			(move_type == "H" and (state_type == "S" or state_type == "C") or state_no == 52) and \
			(absf(Support.f32(x - dust_last_x)) >= 1 or absf(Support.f32(pos.z - dust_last_z)) >= 1):
		dust_begin()
		dust_end()
	dust_last_x = x
	dust_last_z = pos.z


# fallEnvShake.Run (bytecode.go 11107-11134): the shake the last hit left for the fall begins, once
func fall_env_shake() -> void:
	if ghv.fall_envshake_time > 0:
		world.env_shake.start_fall(ghv, local_scale)
		ghv.fall_envshake_time = 0


# GetHitVar(fall.envshake.ampl) (bytecode.go 3148-3151), in the units of oc, the character whose code reads it
func fall_shake_ampl(oc: VibugenEntity) -> int:
	return Support.i32_of(Support.f32(Support.f32(float(ghv.fall_envshake_ampl)) * Support.f32(local_scale / oc.local_scale)))


# System.explodUpdate (system.go 3048-3067) for this player's and its helpers': each updated, the ended ones removed. One whose maker has
# gone goes on without it
func update_explods(begins: bool, ends: bool) -> void:
	var over := false
	for x in explods:
		if not x.update(self if x.owner_id == id else world.player_by_id(x.owner_id), world, begins, ends):
			x.anim = null
			over = true
	if over:
		explods.assign(explods.filter(func(x: Explod) -> bool: return x.anim != null))


# Char.inputWait (char.go 9297-9312): after a time over, and from round state 4 until the win poses, its commands wait
# (AssertSpecial's postroundinput is not ported: the flag stops the run)
func input_wait() -> bool:
	if world.cur_round_time == 0:
		return true
	return world.intro <= -world.over_waittime and world.winpose_time >= 0


# Char.roundsExisted (char.go 6095-6106): its side's rounds, or for one on no team the rounds before this one (the
# Turns team members kept in the background, its other branch, are not ported: Turns is refused)
func rounds_existed() -> int:
	if team_side == 0:
		return world.round_no - 1
	return world.rounds_existed[player_no & 1]


# Char.activelyFighting (char.go 5231-5236): on a team, not in standby, not disabled
func actively_fighting() -> bool:
	return team_side != 0 and not standby and not disabled


# Char.posReset (char.go 7450-7465): the stage's start for the player, in its own units, and its facing; velocity 0.
# One on no team, or past the stage's players, goes to 0 facing right.
func pos_reset() -> void:
	if team_side == 0 or player_no < 0 or player_no >= world.stage.player_starts.size():
		facing = 1.0
		set_pos_x(0.0, true)
		set_pos_y(0.0, true)
		set_pos_z(0.0, true)
	else:
		var p: Array = world.stage.player_starts[player_no]
		var scl: float = world.stage.localscl
		facing = float(p[3])
		set_pos_x(Support.f32(Support.f32(float(p[0]) * scl) / local_scale), true)
		set_pos_y(Support.f32(Support.f32(float(p[1]) * scl) / local_scale), true)
		set_pos_z(Support.f32(Support.f32(float(p[2]) * scl) / local_scale), true)
	vel = Vector3.ZERO


# Char.ctrl (char.go 5422-5425): control, and not in standby (IKEMEN GO's dizzy and guard break are never set)
func ctrl_trigger() -> bool:
	return ctrl and not standby


# c.powerMax, set when a round is set up (char.go 3740, 6901; System.SetupCharRoundStart, system.go 4233-4246): the character's own
# data.power; with the power of a side shared, the greater of its first player's and its last one's, whatever one between has. Where the
# first has left, as in a game that lets one leave, the last one's
func power_max() -> int:
	var own := int(char_data.constants["data.power"])
	if not world.power_share:
		return own
	var first = world.player_numbered(player_no & 1)
	var most := own
	for p in world.players:
		if p.player_no & 1 == player_no & 1 and p.team_side > 0:
			most = int(p.char_data.constants["data.power"])
			if first != null:
				most = maxi(int(first.char_data.constants["data.power"]), most)
	return most


# Char.powerOwner (char.go 5486-5495): with Team.PowerShare on (World.power_share), as IKEMEN GO's defaultConfig.ini sets it
# and the pin leaves it, an entity of side 0 or 1 (IKEMEN GO's teamside) holds the power of its side's first player
# (sys.chars[teamside][0]); any other, and with it off everybody, its root player's (sys.chars[playerNo][0])
func power_owner():
	var side := team_side - 1
	var slot := side if world.power_share and (side == 0 or side == 1) else player_no
	var owner = world.player_numbered(slot)
	if owner == null:
		Unported.reached("powerOwner: no player in slot %d" % slot)
		return self
	return owner


# Char.getPower (char.go 5497-5499): the power owner's
func get_power() -> int:
	return power_owner().power


# Char.setPower (char.go 8796-8807), on the entity it is called on (its power owner, from powerAdd and powerSet):
# clamped to 0 and its power maximum; IKEMEN GO's max-power mode is off. Power does not change after
# the round ends (sys.intro below 0)
func set_power(p: int) -> void:
	if world.intro < 0:
		return
	power = clampi(p, 0, power_max())


# Char.powerAdd (char.go 8809-8816): nothing for 0; the sum saturated to int32 (F64toI32), set on the power owner
func power_add(add: int) -> void:
	if add == 0:
		return
	power_owner().set_power(clampi(get_power() + add, Support.I32_MIN, 2147483647))


# Char.powerSet (char.go 8819-8821): set on the power owner
func power_set(p: int) -> void:
	power_owner().set_power(p)


# Char.addX, addY, addZ (char.go 7509-7519): along the facing for x; x and y set the old position too, z does not
func add_x(x: float) -> void:
	set_pos_x(Support.f32(pos.x + Support.f32(x * facing)), true)


func add_y(y: float) -> void:
	set_pos_y(Support.f32(pos.y + y), true)


func add_z(z: float) -> void:
	set_pos_z(Support.f32(pos.z + z), false)


# Char.baseWidthFront, baseWidthBack, baseHeightTop, baseHeightBottom (char.go): the box of the state type, as IKEMEN
# GO loads it from [Size] (char.go 4060-4074): standing, crouching and lying down (-ground.back, -height,
# ground.front, 0: the crouch and down boxes default to the stand box, and the keys that would set them apart are
# IKEMEN GO's own), in the air (-air.back, -height, air.front, 0). A helper's own sizes change the standing box and the air's front and
# back alone (bytecode.go 5659-5668)
func _size_box() -> Array:
	var k := char_data.constants
	match state_type:
		"S":
			return [-size_of("size.ground.back"), -size_of("size.height"), size_of("size.ground.front"), 0.0]
		"C", "L":
			return [-k["size.ground.back"], -k["size.height"], k["size.ground.front"], 0.0]
		"A":
			return [-size_of("size.air.back"), -k["size.height"], size_of("size.air.front"), 0.0]
	Unported.reached("the size box of state type %s" % state_type)
	return [0.0, 0.0, 0.0, 0.0]


# One of its sizes (c.size), in its character's units: a helper's own, or its character's
func size_of(what: String) -> float:
	return own_sizes[what] if own_sizes.has(what) else float(char_data.constants[what])


# actionRun's reset of the widths and heights (char.go 11996-12010), unless in hitpause: the size's width unless Width
# set it this tick, the edge's unless Width set it; Height is not ported (its flag is never set)
func reset_size() -> void:
	if hit_pause():
		return
	var ratio := Support.f32(char_data.local_scale / local_scale)
	var b := _size_box()
	if not width_set:
		size_width = [Support.f32(b[2] * ratio), Support.f32(-b[0] * ratio)]
	if not width_edge_set:
		edge_width = [0.0, 0.0]
	size_height = [Support.f32(-b[1] * ratio), Support.f32(b[3] * ratio)]


# Char.setWidth (char.go 7786-7795): the size's width, the state type's box plus front and back, and CSF_width
func set_width(fw: float, bw: float) -> void:
	var ratio := Support.f32(char_data.local_scale / local_scale)
	var b := _size_box()
	size_width = [Support.f32(Support.f32(b[2] * ratio) + fw), Support.f32(Support.f32(-b[0] * ratio) + bw)]
	width_set = true


# Char.setWidthEdge (char.go 7815-7819): the edge's width, and CSF_widthedge
func set_width_edge(fe: float, be: float) -> void:
	edge_width = [fe, be]
	width_edge_set = true


# Char.sizeToBox (char.go 10185-10199), which getClsn(3) gives as getAnySizeBox with no ClsnOverride (not ported)
func size_to_box() -> Array:
	var back: float = -size_width[1]
	var front: float = size_width[0]
	if back > front:
		var t := back
		back = front
		front = t
	var top: float = -size_height[0]
	var bottom: float = size_height[1]
	if top > bottom:
		var t := top
		top = bottom
		bottom = t
	return [back, top, front, bottom]


# Char.updateCurFrame (char.go 5284-5290)
func update_cur_frame() -> void:
	if anim == null:
		cur_frame = -1
		return
	cur_frame = anim.base + anim.cur_elem
	cur_frame_known = anim.known


# Char.getClsn (char.go 10211-10291) for group 1 (attack) or 2 (hurt), with no ClsnOverride (not ported): the boxes of
# curFrame, or with minus under 2, while the states run, of the animation's current element. Each box is [left, top,
# right, bottom]. Of a seeded clock, whose element the trace does not hold, the boxes are known only when every element
# of the action has the same; otherwise the run stops.
func clsn(group: int) -> Array:
	var set: AnimClock.AnimSet = anim_char().anims
	var frame := cur_frame
	var known := cur_frame_known
	if minus < 2 and anim != null:
		frame = anim.base + anim.cur_elem
		known = anim.known
	if frame < 0:
		return []
	if not known:
		var first := AnimClock.AnimSet.boxes(set, anim.base, group)
		for i in range(1, anim.count):
			if AnimClock.AnimSet.boxes(set, anim.base + i, group) != first:
				Unported.reached("the Clsn%d boxes of a seeded animation clock, whose element the trace does not hold" % group)
				return []
		return first
	return AnimClock.AnimSet.boxes(set, frame, group)


# Char.clsnScale (updateClsnScale, char.go 7827-7849), with no clsnscale multiplier (AssertSpecial's and Helper's are not
# ported): the [Size] scale of the character whose action it plays, times 320 over that one's localcoord
func clsn_scale() -> Array:
	var owner := anim_char()
	return [Support.f32(owner.constants["size.xscale"] * owner.local_scale),
		Support.f32(owner.constants["size.yscale"] * owner.local_scale)]


# Char.offsetX, offsetY (char.go 10141-10147): [Size]'s draw.offset, forward, and the controller Offset's, to the right
# whichever way the entity faces
func offset_x() -> float:
	return Support.f32(Support.f32(Support.f32(char_data.constants["size.draw.offset.x"]) * facing) +
		Support.f32(offset.x / local_scale))


func offset_y() -> float:
	return Support.f32(Support.f32(char_data.constants["size.draw.offset.y"]) + Support.f32(offset.y / local_scale))


# Char.distY (char.go 9000-9012), with the offset of one held in a MUGEN character's state
func dist_y(opp, oc) -> float:
	var cpos := Support.f32(pos.y * local_scale)
	if bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character(): # as dist_x: x's test here too (9005)
		var bt = world.player_by_id(bind_to_id)
		if bt != null:
			cpos = Support.f32(Support.f32(bt.pos.y * bt.local_scale) +
					Support.f32(Support.f32(bind_pos.y + bind_pos_add.y) * local_scale))
	var opos := Support.f32(opp.pos.y * opp.local_scale)
	return Support.f32(Support.f32(opos - cpos) / oc.local_scale)


# Char.rdDistY (char.go 9103-9115), for an entity that exists: truncated for a character written before MUGEN 1.0
func rd_dist_y(rd, oc) -> float:
	var dist := dist_y(rd, oc)
	if st_wgi().before_mugen_1():
		dist = float(Support.i32_of(dist))
	return dist


# Char.bodyDistX (char.go 9021-9050): the x distance between the fronts, P2's front or back as the facings say
func body_dist_x(opp, oc) -> float:
	var dist := dist_x(opp, oc)
	var cbox := size_to_box()
	var obox: Array = opp.size_to_box()
	var cw := Support.f32(Support.f32(cbox[2] * facing) * Support.f32(local_scale / oc.local_scale))
	var ow: float
	if (Support.f32(dist * facing) >= 0) == (facing != opp.facing):
		ow = Support.f32(Support.f32(obox[2] * opp.facing) * Support.f32(opp.local_scale / oc.local_scale))
	else:
		ow = Support.f32(Support.f32(obox[0] * opp.facing) * Support.f32(opp.local_scale / oc.local_scale))
	return Support.f32(Support.f32(dist - cw) + ow)


# The working state's character (Char.stWgi, char.go 3679-3685): the state owner's in a state of its own number, the
# entity's own in a negative state
func st_wgi() -> CharData:
	return state_owner if minus == 0 else char_data


# Char.frontEdgeDist and backEdgeDist (char.go 5451-5456, 5313-5318): to xmax ahead when facing right, else to xmin, in
# the entity's own units
func front_edge_dist() -> float:
	if facing > 0:
		return Support.f32(Support.f32(world.xmax / local_scale) - pos.x)
	return Support.f32(pos.x - Support.f32(world.xmin / local_scale))


func back_edge_dist() -> float:
	if facing < 0:
		return Support.f32(Support.f32(world.xmax / local_scale) - pos.x)
	return Support.f32(pos.x - Support.f32(world.xmin / local_scale))


# The body distances' offset (char.go 5299-5311, 5438-5449): for a MUGEN character (the working state's), 0.5 in
# state type A and 1 in L, over the local scale; else 0
func _edge_body_offset() -> float:
	if st_wgi().mugen_character():
		if state_type == "A":
			return Support.f32(0.5 / local_scale)
		if state_type == "L":
			return Support.f32(1.0 / local_scale)
	return 0.0


# Char.frontEdgeBodyDist and backEdgeBodyDist: the distance less the edge's width and the offset
func front_edge_body_dist() -> float:
	return Support.f32(Support.f32(front_edge_dist() - edge_width[0]) - _edge_body_offset())


func back_edge_body_dist() -> float:
	return Support.f32(Support.f32(back_edge_dist() - edge_width[1]) - _edge_body_offset())


# Char.leftEdge and rightEdge (char.go 5620-5622, 6091-6093): the screen's edges on the stage, in its own units. The width is that of the
# state owner's localcoord (screenWidth, 6141-6143)
func left_edge() -> float:
	return Support.f32(world.camera.screen_pos[0] / local_scale)


func right_edge() -> float:
	return Support.f32(left_edge() + Support.f32(float(state_owner.localcoord.x) / world.camera.scale))


# The four triggers' bytecode cases (bytecode.go 2180-2183, 2220-2223): the distance times the local scale over oc's,
# made an int32
func edge_trigger(dist: float, oc) -> int:
	return Support.i32_of(Support.f32(dist * Support.f32(local_scale / oc.local_scale)))


# Char.screenPosX and screenPosY (char.go 6119-6127) over oc's local scale (bytecode.go 2337-2340): from the camera's
# screen position, which its zoom does not change in IKEMEN GO either
func screen_pos_x_of(oc) -> float:
	return Support.f32(Support.f32(Support.f32(pos.x * local_scale) - world.camera.screen_pos[0]) / oc.local_scale)


func screen_pos_y_of(oc) -> float:
	return Support.f32(Support.f32(Support.f32(pos.y * local_scale) - world.camera.screen_pos[1]) / oc.local_scale)


# CameraPos x (bytecode.go 2186-2187): the camera's place in this entity's units
func camera_pos_x() -> float:
	return Support.f32(world.camera.pos[0] / local_scale)


# OC_gamewidth (bytecode.go 2234-2241): Char.gameWidth (char.go 5462-5464), the state owner's localcoord width over
# the camera's scale; the screen width alone for a MUGEN 1.0 character (the working state's) whose
# default.legacygamedistancespec is 1
func game_width() -> float:
	var w := float(state_owner.localcoord.x)
	var v = st_wgi().mugen_version
	if v[0] == 1 and v[1] == 0 and float(char_data.table.get("default.legacygamedistancespec", 0.0)) == 1.0:
		return w
	return Support.f32(w / world.camera.scale)


# Char.constp (char.go 5418-5420) for Const240p and Const720p: the state owner's localcoord width over the screen's times the value
func const240p(v: float) -> float:
	return Support.f32(Support.f32(float(state_owner.localcoord.x) / 320.0) * v)


func const720p(v: float) -> float:
	return Support.f32(Support.f32(float(state_owner.localcoord.x) / 1280.0) * v)


# Char.p2BodyDistX (char.go 9125-9135), for a P2 that exists: truncated when mugenversion is not 1
func p2_body_dist_x(p, oc) -> float:
	var dist := Support.f32(facing * body_dist_x(p, oc))
	if st_wgi().mugen_version[0] != 1:
		dist = float(Support.i32_of(dist))
	return dist


# Char.p2BodyDistY (char.go 9137-9145), for a P2 that exists: for a MUGEN character (oc's) P2Dist y; an IKEMEN GO
# character's bodyDistY is not ported
func p2_body_dist_y(p, oc) -> float:
	if not oc.st_wgi().mugen_character():
		Unported.reached("P2BodyDist y for an IKEMEN GO character")
	return rd_dist_y(p, oc)


# Char.inGuardState (char.go 9694-9697)
func in_guard_state() -> bool:
	return state_no == 120 or (state_no >= 130 and state_no <= 132) or state_no == 140 or \
			(state_no >= 150 and state_no <= 155)


# Char.checkCornerPush (char.go 9717-9790): how far a hit's corner push moves the attacker this tick and what its
# velocity is multiplied by after: nothing in a super pause (a pause does not stop it). AssertSpecial's nocornerpush is
# refused, so the push always applies; whom a projectile hit pushes nobody (projid 0 or more). The reference getter is the last of the run
# order that is a player in move type H hit by this entity. stWgi in actionRun's posUpdate (minus 0) is the state
# owner's character.
func check_corner_push() -> Array:
	if mhv_cornerpush_veloff == 0.0 or world.super_time != 0:
		return [0.0, 1.0]
	var mul := 1.0
	var any_found := false
	var ikemen: bool = not st_wgi().mugen_character()
	for i in range(world.run_order.size() - 1, -1, -1):
		var g = world.run_order[i]
		if not g.player_type or g.move_type != "H" or g.ghv.playerid != id or g.ghv.projid >= 0:
			continue
		any_found = true
		if ikemen and g.ghv.hitshaketime > 0:
			continue
		if not ikemen:
			mul = Support.f32(0.7)
		elif g.state_type == "C" or g.state_type == "L":
			mul = g.crouch_friction()
		else:
			mul = g.stand_friction()
		var next_x: float = Support.f32(Support.f32(g.pos.x + Support.f32(g.vel.x * g.facing)) * g.local_scale)
		var cornered: bool = next_x <= world.xmin or next_x >= world.xmax
		if not cornered or world.camera.view != 0 or not g.screen_bound:
			continue
		return [mhv_cornerpush_veloff, mul]
	if not any_found:
		return [0.0, 0.0]
	return [0.0, mul]


# Char.posUpdate (char.go 9793-9867), for an entity unbound: a hit off the ground moves it by the down get-hit offset
# once; the position moves by the
# velocity and the corner push (checkCornerPush), then physics S and C slow it by their friction (S stops it under
# 1 / originLs) and A adds gravity; then the corner push's velocity is multiplied by its friction, and is 0 under
# 1 / originLs.
func pos_update() -> void:
	var push: Array = check_corner_push()
	var push_dist: float = push[0]
	# an axis on which it is held is moved by its holder alone (update_binding); on the others the old place is this one
	var free_x := bind_time == 0 or is_nan(bind_pos.x)
	var free_y := bind_time == 0 or is_nan(bind_pos.y)
	var free_z := bind_time == 0 or is_nan(bind_pos.z)
	if free_x:
		old_pos.x = pos.x
		inter_pos.x = pos.x
	if free_y:
		old_pos.y = pos.y
		inter_pos.y = pos.y
	if free_z:
		old_pos.z = pos.z
		inter_pos.z = pos.z
	if down_hit_offset: # a hit off the ground (char.go 9804-9815): movement.down.gethit.offset, scaled
		var f := Support.f32
		var scale: float = char_data.local_scale
		if free_x:
			add_x(f.call(f.call(f.call(float(char_data.constants["movement.down.gethit.offset.x"]) * scale) / local_scale) *
					facing))
		if free_y:
			add_y(f.call(f.call(float(char_data.constants["movement.down.gethit.offset.y"]) * scale) / local_scale))
		down_hit_offset = false
	if pos_freeze: # PosFreeze holds x at its old position (the corner push still applies) and y and z where they are
		if free_x:
			set_pos_x(Support.f32(old_pos.x + push_dist))
	else:
		if free_x:
			set_pos_x(Support.f32(Support.f32(old_pos.x + Support.f32(vel.x * facing)) + push_dist))
		if free_y:
			set_pos_y(Support.f32(old_pos.y + vel.y))
		if free_z:
			set_pos_z(Support.f32(old_pos.z + vel.z))
	var origin_ls := Support.f32(local_scale * Support.f32(320.0 / world.game_width))
	match physics:
		"S":
			var friction := stand_friction()
			vel.x = Support.f32(vel.x * friction)
			if absf(vel.x) < Support.f32(1.0 / origin_ls):
				vel.x = 0.0
			vel.z = Support.f32(vel.z * friction)
			if absf(vel.z) < Support.f32(1.0 / origin_ls):
				vel.z = 0.0
		"C":
			var friction := crouch_friction()
			vel.x = Support.f32(vel.x * friction)
			vel.z = Support.f32(vel.z * friction)
		"A":
			gravity()
	if mhv_cornerpush_veloff != 0.0:
		mhv_cornerpush_veloff = Support.f32(mhv_cornerpush_veloff * float(push[1]))
		if absf(mhv_cornerpush_veloff) < Support.f32(1.0 / origin_ls):
			mhv_cornerpush_veloff = 0.0
	bind_pos_add = Vector3.ZERO


# The trigger Pos x (OC_pos_x, bytecode.go 2307-2308): x relative to the camera, in the units of oc, the character
# whose code reads it
func pos_x_of(oc: VibugenEntity) -> float:
	return Support.f32(Support.f32(pos.x * Support.f32(local_scale / oc.local_scale)) -
			Support.f32(world.camera.pos[0] / oc.local_scale))


# posSet.Run (bytecode.go 5786-5816), unredirected, where redirscale is exactly 1: x is the camera's x in this entity's
# units plus the value, y is from the ground (ground_y), each with the old position too. One that is
# held adds the place itself to its bind's offset, as if it were an offset
func pos_set_x(v: float) -> void:
	var x := Support.f32(Support.f32(world.camera.pos[0] / local_scale) + v)
	set_pos_x(x, true)
	if _held_on(bind_pos.x):
		bind_pos_add.x = x


func pos_set_y(v: float) -> void:
	world.environment.places_itself(self)
	_set_y(v + ground_y)


func _set_y(place: float) -> void:
	var y := Support.f32(place)
	set_pos_y(y, true)
	if _held_on(bind_pos.y):
		bind_pos_add.y = y


# The same y for one whose place is taken from another's: his x read that one's Pos x and his y its Pos y. The surroundings say what ground
# that y is over, for in a level the two may stand on ground of different heights. other is null when nobody was found
func pos_set_y_by(v: float, other: VibugenEntity) -> void:
	if other != null and other != self:
		_set_y(v + world.environment.placed_by(self, other))
	else:
		pos_set_y(v)


func pos_set_z(z: float) -> void:
	set_pos_z(z, true)
	if _held_on(bind_pos.z):
		bind_pos_add.z = z


# posAdd.Run (bytecode.go 5828-5853): addX, addY, addZ, and for one that is held the same into its bind's offset. As IKEMEN GO
# writes it, z goes into x's, and asks for x's bind (5847-5848)
func pos_add_x(x: float) -> void:
	add_x(x)
	if _held_on(bind_pos.x):
		bind_pos_add.x = x


func pos_add_y(y: float) -> void:
	add_y(y)
	if _held_on(bind_pos.y):
		bind_pos_add.y = y


func pos_add_z(z: float) -> void:
	add_z(z)
	if _held_on(bind_pos.x):
		bind_pos_add.x = z


func _held_on(at: float) -> bool:
	return bind_to_id > 0 and not is_nan(at) and world.player_by_id(bind_to_id) != null


# Char.xScreenBound (char.go 10031-10051), with trackableByCamera (10027-10029) true in the fighting view: x held within
# the players' limits, widened by its edge, and within the stage's bounds
func x_screen_bound() -> void:
	var x := pos.x
	var before := x
	if world.camera.view == 0 and screen_bound and not standby:
		var lo: float = edge_width[0]
		var hi: float = Support.f32(-edge_width[1])
		if facing > 0:
			var t := lo
			lo = Support.f32(-hi)
			hi = Support.f32(-t)
		x = Camera.gclamp(x, Support.f32(lo + Support.f32(world.xmin / local_scale)),
				Support.f32(hi + Support.f32(world.xmax / local_scale)))
	if stage_bound:
		var s = world.stage
		x = Camera.gclamp(x, Support.f32(Support.f32(s.leftbound * s.localscl) / local_scale),
				Support.f32(Support.f32(s.rightbound * s.localscl) / local_scale))
	if x != before:
		set_pos_x(x, true)


# Char.track (char.go 12257-12311): widens the camera's reach to this entity's interpolated x with its edges, taking
# the edge entity's velocity, and to its y. One that cannot move, or is held on x, gives its holder's velocity, or 0.
func track() -> void:
	var cam = world.camera
	if cam.view != 0:
		return
	var f := Support.f32
	if move_camera_x and not standby:
		var edge_left: float = f.call(-edge_width[1])
		var edge_right: float = edge_width[0]
		if facing < 0:
			var t := edge_left
			edge_left = f.call(-edge_right)
			edge_right = f.call(-t)
		var char_left: float = f.call(f.call(inter_pos.x * local_scale) + f.call(edge_left * local_scale))
		var char_right: float = f.call(f.call(inter_pos.x * local_scale) + f.call(edge_right * local_scale))
		var can_move := act_tmp > 0 and not pos_freeze and (bind_time == 0 or is_nan(bind_pos.x))
		var mover = self if can_move else world.player_by_id(bind_to_id) if bind_to_id != -1 else null
		if char_left < cam.leftest:
			cam.leftest = char_left
			cam.leftestvel = f.call(f.call(mover.vel.x * mover.local_scale) * mover.facing) if mover != null else 0.0
		if char_right > cam.rightest:
			cam.rightest = char_right
			cam.rightestvel = f.call(f.call(mover.vel.x * mover.local_scale) * mover.facing) if mover != null else 0.0
	if move_camera_y and not standby and not is_inf(pos.y):
		cam.highest = Camera.gmin(f.call(inter_pos.y * local_scale), cam.highest)
		cam.lowest = Camera.gmax(f.call(inter_pos.y * local_scale), cam.lowest)


# Char.update's interpolation of the position (char.go 12431-12442), spd of the way into the tick (World's
# tick_interpolation: 1 at normal speed, less on the frames of a KO's slow motion)
func interpolate(spd: float) -> void:
	if act_tmp > 0:
		if pushed:
			spd = 0.0
		if not pos_freeze:
			for i in 3:
				inter_pos[i] = Support.f32(pos[i] - Support.f32(Support.f32(pos[i] - old_pos[i]) * Support.f32(1.0 - spd)))


# Char.getStandFriction and getCrouchFriction (char.go 9703-9715): the character's, but in move type H the HitDef's
# get-hit friction when it gave one (not NaN). As IKEMEN GO writes it, the crouch friction's test reads the stand one
func stand_friction() -> float:
	if move_type == "H" and not is_nan(ghv.standfriction):
		return ghv.standfriction
	return char_data.constants["movement.stand.friction"]


func crouch_friction() -> float:
	if move_type == "H" and not is_nan(ghv.standfriction):
		return ghv.crouchfriction
	return char_data.constants["movement.crouch.friction"]


# Char.gravity (char.go 9699-9701)
func gravity() -> void:
	var scale := Support.f32(char_data.local_scale / local_scale)
	vel.y = Support.f32(vel.y + Support.f32(char_data.constants["movement.yaccel"] * scale))


# The character whose table the current action comes from (IKEMEN GO's animPN): the entity's own, but another's after
# ChangeAnim2 in a state of that one's. Its sprites are the entity's own either way (spritePN)
func anim_char() -> CharData:
	return anim_owner if anim_owner != null else char_data


# Char.changeAnim (char.go 4690-4716), for the character's own actions with no animplayerno or spriteplayerno
func change_anim(no: int) -> void:
	_change_anim_of(char_data, no)


# Char.changeAnim2 (char.go 4718-4725), with no readplayerid: an action of the character whose state runs
func change_anim2(no: int) -> void:
	_change_anim_of(state_owner, no)


# Char.changeAnimEx (char.go 4648-4688) and the check of the number before it: a negative one other than -2 is action 0; an
# action the owner does not have changes nothing. IKEMEN GO's -2, an empty animation, is not ported.
func _change_anim_of(owner: CharData, no: int) -> void:
	if no < 0 and no != -2:
		no = 0
	if no == -2:
		Unported.reached("ChangeAnim to -2, IKEMEN GO's empty animation")
		return
	var index := owner.anims.index_of(no) if owner.anims != null else -1
	if index < 0:
		return
	anim = AnimClock.new(owner.anims, index)
	anim_no = no
	anim_owner = owner
	update_cur_frame() # char.go 4687, after updateClsnScale (see clsn_scale)


# Char.setAnimElem (char.go 4727-4753), with element time 0 (ChangeAnim's elemtime is IKEMEN GO's only, outside the
# scope): an element out of range is element 1
func set_anim_elem(elem: int) -> void:
	if anim == null:
		return
	if elem < 1 or elem > anim.count:
		elem = 1
	anim.set_elem(elem)
	update_cur_frame() # char.go 4751


# Char.animTime (char.go 5276-5281)
func anim_time() -> int:
	return anim.anim_time() if anim != null else 0


# Char.animElemNo (char.go 5238-5243): defined for a time no earlier than the animation's start
func anim_elem_no_defined(time: int) -> bool:
	if anim != null:
		anim._check()
	return anim != null and time >= -anim.cur_time


func anim_elem_no(time: int) -> int:
	return anim.elem_no(time)


# Char.animElemTime (char.go 5245-5250): defined for an element the animation has
func anim_elem_time_defined(elem: int) -> bool:
	return elem >= 1 and anim != null and elem <= anim.count


func anim_elem_time(elem: int) -> int:
	return anim.elem_time(elem)


# Char.animExist (char.go 5252-5267), for a defined number: whether the character whose action it plays has the action
func anim_exist(no: int) -> bool:
	var set := anim_char().anims
	return set != null and set.index_of(no) >= 0


# Char.selfAnimExist (char.go 5269-5274), for a defined number: whether the character has the action
func self_anim_exist(no: int) -> bool:
	return char_data.anims != null and char_data.anims.index_of(no) >= 0


# Char.updateFBFlip (char.go 6508-6531): back is right while the entity faces left. With the constant
# input.fbflipenemydistance at 0 or more IKEMEN GO decides by the distance to P2 instead, which is not ported.
func update_fb_flip() -> void:
	var setting: float = char_data.table.get("input.fbflipenemydistance", 0.0)
	fb_flip = facing < 0
	if setting >= 0:
		Unported.reached("updateFBFlip: input.fbflipenemydistance %s, the distance to P2" % setting)


# The command trigger (OC_command, bytecode.go 2194-2213, and Char.command, char.go 5343-5376), asked by reader (oc: null for
# the entity itself, or the one that redirects to it): whether a command of that name is buffered; false for an entity with
# no commands, as IKEMEN GO's c.cmd == nil (a run given no input has none). For a MUGEN reader the name is looked up in the
# commands of the reader's state owner, and the entity's keys are matched against those of its own state owner, at the
# place the name had: the two lists differ when one is in a state of another's and the other is not, and the answer is then
# the command at that place, whatever its name (probe 63, case f). The AI's cheat is not ported: every entity is a
# player's, and none is the AI's.
func command(n: String, reader = null) -> bool:
	if commands == null or not key_ctrl:
		return false
	var named := player_no
	var matched := player_no
	var oc = self if reader == null else reader
	if n != "recovery" and oc.st_wgi().mugen_character():
		named = oc.state_owner_player_no()
		matched = state_owner_player_no()
	var place: int = commands_of(named).names.get(n, -1)
	return commands_of(matched).at(place)


# This entity's keys matched against a player's commands (IKEMEN GO's c.cmd[pn])
func commands_of(pn: int) -> CommandList:
	return others_commands.get(pn, commands)


# Matches this entity's keys against another player's commands too, as IKEMEN GO makes a list for every player
# (char.go 12524-12534), all on one input buffer; but not a second time against the same commands
func add_others_commands(other) -> void:
	if commands != null and other.char_data.commands != char_data.commands:
		var list := CommandList.new(commands.buffer)
		list.add_rows(other.char_data.commands)
		others_commands[other.player_no] = list


# A helper's commands, at its first tick's end (char.go 12524-12536): with keyctrl a list of its own for each of its root's, on a buffer of its
# own; else its root's own ones, whose keys the guard and the fast recovery read
func take_commands() -> void:
	fresh = false
	var r = root_or_self()
	if r == null or r.commands == null:
		return
	if not key_ctrl:
		commands = r.commands
		others_commands = r.others_commands
		return
	own_commands = true
	commands = CommandList.new(InputBuffer.new())
	commands.add_rows(char_data.commands)
	for p in world.players:
		if p != r:
			add_others_commands(p)
	reset_commands()


# The commands stepped, every player's, and their buffers reset (char.go 13291-13312)
func step_commands(hold := false, extratime := 0) -> void:
	commands.step(hold, extratime)
	for list: CommandList in others_commands.values():
		list.step(hold, extratime)


func reset_commands() -> void:
	commands.buf_reset()
	for list: CommandList in others_commands.values():
		list.buf_reset()


# helper.Run (bytecode.go 5612-5627) and Char.newHelper (char.go 6856-6911): one more helper of this entity's player, made by this one, there and
# counted before its parameters are read into helper; none, and no parameter is read, when the player has as many as it may. IKEMEN GO puts it in
# the first slot nobody is in, which nothing reads
func helper_begin() -> bool:
	if world.helpers[player_no].size() >= world.helper_max:
		return false
	var h = (get_script() as GDScript).new()
	h.world = world
	h.char_data = char_data
	h.state_owner = char_data
	h.id = world.new_id()
	h.player_no = player_no
	h.helper_index = 1
	h.player_type = false
	h.key_ctrl = false
	h.parent_id = id
	h.team_side = team_side
	h.pal_no = pal_no
	h.local_scale = local_scale
	h.ground_y = ground_y
	h.own_sizes = own_sizes.duplicate()
	h.life_max = life_max
	h.life = life_max
	h.explods = root_or_self().explods
	h.own_palette = false
	h.own_commands = false
	h.fresh = true
	h.minus = 3
	h.constants = h.constants_at(local_scale)
	h._clear_state()
	h.ghv.reset_in(1.0)
	world.add_helper(h)
	helper = Helper.new(h)
	return true


# Its end (bytecode.go 5733-5745) and Char.helperInit (char.go 6914-6948): made by a state -2 or -4 it is in its character's units, else in
# its maker's; put in its place, with its maker's palette effect or one of its own, on its way into its first state with action 0 and control. Its
# turn comes in this same tick
func helper_end() -> void:
	var h = helper.entity
	if minus == -2 or minus == -4:
		h.local_scale = char_data.local_scale
	helper.place(self)
	h.vel = Vector3.ZERO
	if not h.own_palette:
		h.palfx = palfx
		h.ignore_darken_time = ignore_darken_time
	if PalFx.default_blend(char_data) != 0:
		h.palfx.invertblend = -2
	StateRunner.change_state(h, helper.state_no, 0, 1, char_data)
	h.constants = h.constants_at(h.local_scale) # with the sizes it was given
	h.helper_id = maxi(0, h.helper_id)
	StateRunner.action_prepare(h)


# Char.destroySelf (char.go 6825-6850): a helper has ended: true, and its state goes no further. World.char_update takes it out in this tick
func destroy_self() -> bool:
	if helper_index == 0:
		return false
	destroyed = true
	return true


# Char.parent (char.go 4853-4879): who made it, one that ends in this tick included; null for a player, and once that one has gone
func parent():
	return world.entity_by_id(parent_id) if helper_index != 0 else null


# Char.root (char.go 4881-4892): its player; null for a player
func root():
	return root_or_self() if helper_index != 0 else null


func root_or_self():
	if helper_index == 0:
		return self
	for p in world.players:
		if p.player_no == player_no:
			return p
	return null


# Char.isHelper (char.go 5513-5563): whether the entity is a helper, of the id and index asked (MinInt32 for any). A
# player is none. Below 0 is no id for a MUGEN character's states.
func is_helper(id_asked: int, idx: int) -> bool:
	if helper_index == 0:
		return false
	if idx < 0:
		if id_asked < 0:
			return id_asked == Support.I32_MIN or idx != Support.I32_MIN or not st_wgi().mugen_character()
		return helper_id == id_asked
	var count := 0
	for h in world.helpers[player_no]:
		if not h.destroyed and (id_asked < 0 or h.helper_id == id_asked):
			if count == idx:
				return h == self
			count += 1
	return false


# Char.numHelper (char.go 5919-5933): how many helpers of the entity's player, of the id asked (0 or less for any), are
# not being destroyed
func num_helper(id_asked: int) -> int:
	var n := 0
	for h in world.helpers[player_no]:
		if not h.destroyed and (id_asked <= 0 or h.helper_id == id_asked):
			n += 1
	return n


# Char.hitFallDamage (char.go 9343-9348): in move type H, the fall's damage taken (its kill flag, not absolute), then
# none left
func hit_fall_damage() -> void:
	if move_type == "H":
		life_add(-float(ghv.fall_damage), ghv.fall_kill, false)
		ghv.fall_damage = 0


# Char.hitFallVel (char.go 9350-9360): in move type H, the fall's bounce velocity (x and z only when the hit gave them)
func hit_fall_vel() -> void:
	if move_type == "H":
		if not is_nan(ghv.fall_xvelocity):
			vel.x = ghv.fall_xvelocity
		vel.y = ghv.fall_yvelocity
		if not is_nan(ghv.fall_zvelocity):
			vel.z = ghv.fall_zvelocity


# hitFallSet.Run's locals (bytecode.go 11202-11218): the fall flag to set (-1 none) and the fall velocities (NaN none);
# value stops the parameters after it when nobody holds the entity as a target
var hfs_flag := -1
var hfs_vel := [NAN, NAN, NAN]
var hfs_stopped := false


func hfs_begin() -> void:
	hfs_flag = -1
	hfs_vel = [NAN, NAN, NAN]
	hfs_stopped = false


func hfs_value(f: int) -> void:
	if hfs_stopped:
		return
	hfs_flag = f
	if ghv.targeted_by.is_empty():
		hfs_stopped = true


func hfs_velocity(axis: int, v: float) -> void:
	if not hfs_stopped:
		hfs_vel[axis] = v


# Char.hitFallSet (char.go 9362-9375)
func hfs_end() -> void:
	if hfs_flag >= 0:
		ghv.fallflag = hfs_flag != 0
	if not is_nan(hfs_vel[0]):
		ghv.fall_xvelocity = hfs_vel[0]
	if not is_nan(hfs_vel[1]):
		ghv.fall_yvelocity = hfs_vel[1]
	if not is_nan(hfs_vel[2]):
		ghv.fall_zvelocity = hfs_vel[2]


# Char.canRecover (char.go 5333-5335): the hit lets it recover from the fall, and its fall time has reached the hit's
# recover time
func can_recover() -> bool:
	return ghv.fall_recover and fall_time >= ghv.fall_recovertime


# Char.numTarget (char.go 5968-5983): how many of the entity's targets were hit by the hit id asked (less than 0 for
# any): a target counts for an id when it is a player or helper found by its id whose GetHitVar hitid is that id.
func num_target(id: int) -> int:
	var n := 0
	for tid in targets:
		if tid >= 0:
			if id < 0:
				n += 1
			else:
				var t = world.player_by_id(tid)
				if t != null and t.ghv.hitid == id:
					n += 1
	return n


# Char.moveContact, moveGuarded, moveHit (char.go 5639-5665): the time since the last contact of the kind asked, 0 for
# another kind; moveContact's is any kind but a reversal. IKEMEN GO's Abs leaves MinInt32 negative; Godot's absi is
# 64-bit, so its result is wrapped to 32 bits, as value.gd's abs_ does (run: the four-way's scenario with mctime
# MinInt32 and vgslots's row of the signs gave 5 in IKEMEN GO and 0 in the plain form before the wrap).
func move_contact() -> int:
	return Support.i32(absi(move_contact_time)) if move_contact_type != MC_REVERSED else 0


func move_guarded() -> int:
	return Support.i32(absi(move_contact_time)) if move_contact_type == MC_GUARDED else 0


func move_hit() -> int:
	return Support.i32(absi(move_contact_time)) if move_contact_type == MC_HIT else 0


# Char.hitDefAttr (char.go 5501-5503) and HitDef.testAttr (1024-1027): in move type A, whether the HitDef's attribute shares a state type
# and an attack with the flags asked. One that has hit still answers: its attribute is negative, and that bit is no attack
func hit_def_attr(flags: int) -> bool:
	var both: int = hitdef.attr & flags
	return move_type == "A" and both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK & ~HitDef.IERR != 0


# Char.moveReversed (char.go 5667-5672)
func move_reversed() -> int:
	return Support.i32(absi(move_contact_time)) if move_contact_type == MC_REVERSED else 0


# Char.partner (char.go 5056-5082): the nth other player of its side, by player number; null without one. A helper's is its player's
func partner(n: int):
	n = maxi(0, n)
	if n >= MOST_PARTNERS:
		return null
	var own := player_no >> 1 # its place on its side
	var p = world.player_numbered((player_no & 1) + 2 * (n if n < own else n + 1))
	return p if p != null and p.team_side > 0 else null


# Char.numEnemy (char.go 5674-5684)
func num_enemy() -> int:
	return Redirect.enemies(self).size()


# TeamMode's mode (bytecode.go 2350-2356): its side's
func team_mode() -> int:
	return TM_SINGLE if team_side < 1 else world.team_mode[player_no & 1]


# Char.getAILevel (char.go 5201-5209) as AILevel reads it (bytecode.go 2160-2165): a helper's is 0, but for a character of the time before
# MUGEN 1.0. AssertSpecial's noailevel is IKEMEN GO's own, and refused
func ai_level() -> int:
	if helper_index != 0 and char_data.mugen_version[0] == 1:
		return 0
	return Support.i32_of(world.ai_level.get(player_no, 0.0))


# Char.numPartner (char.go 5936-5941): the player's partners, numSimul - 1 of its side, in simul and tag modes only,
# and 0 for an entity of no side. The side is the player number's parity, as IKEMEN GO's playerNo&1.
func num_partner() -> int:
	var side := player_no & 1
	if (world.team_mode[side] != TM_SIMUL and world.team_mode[side] != TM_TAG) or team_side < 1:
		return 0
	return Support.i32(world.num_simul[side] - 1)


# OC_playeridexist (System.playerIDExist, system.go 1666-1672)
func player_id_exist(id_asked: int) -> bool:
	return world.player_by_id(id_asked) != null


# Char.numProj (char.go 5943-5948) and numProjID (5950-5966), through getMultipleProjs (7664-7698): how many of its projectiles are active,
# all or those of an id (a negative one is 0, with a warning on IKEMEN GO's console); none for a helper, whose projectiles are its player's
func num_proj() -> int:
	return _count_projectiles(-1)


func num_proj_id(id_asked: int) -> int:
	return _count_projectiles(maxi(id_asked, 0))


func _count_projectiles(id_asked: int) -> int:
	var n := 0
	for p: Projectile in world.projectiles:
		if p.owner == self and p.active() and (id_asked < 0 or p.id == id_asked):
			n += 1
	return n


# Char.helperTrigger (char.go 4899-4930): the helper of the entity's player of the id asked (0 or less for any) at the
# index asked, in creation order, or null; the one who asks may be found. A negative index finds none (a warning on IKEMEN GO's console)
func helper_trigger(id_asked: int, idx: int):
	if idx < 0:
		return null
	var count := 0
	for h in world.helpers[player_no]:
		if not h.destroyed and (id_asked <= 0 or h.helper_id == id_asked):
			if count == idx:
				return h
			count += 1
	return null


# Char.targetTrigger (char.go 5031-5054): the entity's target of the hit id asked (less than 0 for any) at the index
# asked, or null. A negative index finds none (a warning on IKEMEN GO's console), as does a list without it (another).
func target_trigger(id: int, idx: int):
	if idx < 0:
		return null
	var count := 0
	for tid in targets:
		var t = world.player_by_id(tid)
		if t != null and (id < 0 or id == t.ghv.hitid):
			if count == idx:
				return t
			count += 1
	return null


# varRandom.Run's locals (bytecode.go 11379-11380): v 0, and min and max 0 and 1000, before its parameters
func vr_begin() -> void:
	vr_v = 0
	vr_lo = 0
	vr_hi = 1000


# varRangeSet.Run's start (bytecode.go 11239-11240): first 0, last 59, "the legacy default"
func vrs_begin() -> void:
	vrs_first = 0
	vrs_last = 59


# varRangeSetSub (char.go 8201-8245) on one of the variable maps, from vrs_first to vrs_last: nothing for a range that
# is empty or starts below 0; for 0, the range's variables taken out of the map (the whole map for 0 to the last
# int32), in index order, at most MaxLoop of them; otherwise each index of the range set, at most MaxLoop
func var_range_set(m: Dictionary, val) -> void:
	if vrs_first < 0 or vrs_first > vrs_last:
		return
	if val == 0 and vrs_first == 0 and vrs_last >= Support.I32_MAX:
		m.clear()
		return
	var count := 0
	if val == 0:
		var keys := m.keys().filter(func(k) -> bool: return k >= vrs_first and k <= vrs_last)
		keys.sort()
		for k in keys:
			m.erase(k)
			count += 1
			if count >= MAX_LOOP:
				break
		return
	var i := vrs_first
	while i <= vrs_last:
		m[i] = val
		count += 1
		if count >= MAX_LOOP or i == Support.I32_MAX:
			break
		i += 1


# varRandom.Run's end (bytecode.go 11393): Char.varSet(v, RandI(min, max)), the draw made whatever v is; a negative
# index sets nothing (a warning on IKEMEN GO's console)
func var_random() -> void:
	var r := world.rand_i(vr_lo, vr_hi)
	if vr_v >= 0:
		vars[vr_v] = r


# The player number of the character whose state runs (ss.sb.playerNo, stateOwner().playerNo)
func state_owner_player_no() -> int:
	return player_no if state_owner == char_data else state_owner.player_no


# Char.stateChange1's change of units (char.go 6572-6614), for a state of a character of another localcoord: what the entity
# holds in its units, times the old local scale over the new one (of the bind's offset x and y alone, 6610-6611). The depths
# do nothing with z off. The ground's height goes with them, which IKEMEN GO's platformPosY does not: it is worked out anew each tick
func change_scale(scale: float) -> void:
	var ratio := Support.f32(local_scale / scale)
	pos *= ratio
	ground_y = Support.f32(ground_y * ratio)
	old_pos = pos
	inter_pos = pos
	vel *= ratio
	for k in ["xvel", "yvel", "zvel", "fall_xvelocity", "fall_yvelocity", "fall_zvelocity", "xaccel", "yaccel", "zaccel"]:
		ghv.set(k, Support.f32(ghv.get(k) * ratio))
	for pair: Array in [size_width, size_height, edge_width]:
		pair[0] = Support.f32(pair[0] * ratio)
		pair[1] = Support.f32(pair[1] * ratio)
	bind_pos.x *= ratio
	bind_pos.y *= ratio
	local_scale = scale
	constants = constants_at(scale)


# const()'s values for this entity at a local scale: its character's, and a helper's own sizes in their place, which is so a table of its own
func constants_at(scale: float) -> Dictionary:
	var shared := char_data.constants_at(scale)
	if own_sizes.is_empty():
		return shared
	var own := shared.duplicate()
	var ratio := Support.f32(char_data.local_scale / scale)
	for what: String in own_sizes:
		own[what] = Support.f32(own_sizes[what] * ratio) if scale != char_data.local_scale and what in CharData.SCALED else own_sizes[what]
	return own


# The HitBy slots cleared (HitBy.clear, char.go 1253-1255): eight, as Char.init's array holds them
static func _cleared_hitby() -> Array:
	var out := []
	for i in 8:
		out.append([0, 0, false, 0, 0, false])
	return out


# hitBy.runSub's start (bytecode.go 4957-4962): slot -1, attr -1, time 1; playerno, playerid and stack are IKEMEN GO's
# own parameters, outside the scope, so they keep their defaults (-1, -1, false)
func hb_begin() -> void:
	hb_slot = -1
	hb_attr = -1
	hb_time = 1


# hitBy.runSub's set (bytecode.go 4963-4975), called once after the parameters with the last slot read: nothing for a
# slot below 0; a slot past the eight is slot 0
func hb_set(is_not: bool) -> void:
	if hb_slot < 0:
		return
	var slot := hb_slot if hb_slot < hitby.size() else 0
	hitby[slot] = [hb_attr, hb_time, is_not, -1, -2, false]


# The HitOverride slots cleared (HitOverride.clear, char.go 1269-1271)
static func _cleared_hover() -> Array:
	var out := []
	for i in 8:
		out.append([0, -1, 0, false])
	return out


# hitOverride.Run's start (bytecode.go 10356-10359): slot 0, no attribute, no state, time 1. forceguard, keepstate, guardflag
# and guardflag.not are IKEMEN GO's own parameters, outside the scope
func ho_begin() -> void:
	ho_slot = 0
	ho_attr = 0
	ho_state = -1
	ho_time = 1
	ho_force_air = false


# hitOverride.Run's end (10396-10407), with its clamps (10365-10376): a slot outside the eight is slot 0; a time of 0 or below -1
# is 1. The slot is written whole. The state is one of the character's own (playerNo is always its own: no RedirectID)
func ho_set() -> void:
	hover[ho_slot if ho_slot >= 0 and ho_slot <= 7 else 0] = [ho_attr, ho_state, 1 if ho_time < -1 or ho_time == 0 else ho_time,
			ho_force_air]


# Char.hasTarget (char.go 9875-9882)
func has_target(target_id: int) -> bool:
	return targets.has(target_id)


# Char.hasTargetOfHitdef (char.go 9884-9891)
func has_target_of_hitdef(target_id: int) -> bool:
	return hitdef_targets.has(target_id)


# Char.checkHitBySlot (char.go 10532-10557): a NotHitBy slot lets the hit through when none of its defined checks
# matches, a HitBy slot when all of them do; the player number and id checks are IKEMEN GO's own (never defined here)
func _check_hitby_slot(hb: Array, getter_no: int, getter_id: int, ghd_attr: int, attr_sca: int) -> bool:
	var attr_check: bool = hb[0] >= 0
	var sca_match: bool = hb[0] & attr_sca != 0
	var atk_match: bool = hb[0] & ghd_attr & ~HitDef.ST_MASK != 0
	var pno_check: bool = hb[4] >= 0
	var pno_match: bool = hb[4] == getter_no
	var pid_check: bool = hb[3] >= 0
	var pid_match: bool = hb[3] == getter_id
	if hb[2]:
		return not ((attr_check and (sca_match or atk_match)) or (pno_check and pno_match) or (pid_check and pid_match))
	return (not attr_check or (sca_match and atk_match)) and (not pno_check or pno_match) and (not pid_check or pid_match)


# Char.checkHitByAllSlots (char.go 10559-10597): the stacked slots OR'd, the others AND'd
func _check_hitby_all_slots(getter_no: int, getter_id: int, ghd_attr: int, attr_sca: int) -> bool:
	var stack_hit := false
	var has_stack := false
	var non_stack_hit := true
	for hb in hitby:
		if hb[1] == 0:
			continue
		if hb[5]:
			has_stack = true
			if _check_hitby_slot(hb, getter_no, getter_id, ghd_attr, attr_sca):
				stack_hit = true
		elif not _check_hitby_slot(hb, getter_no, getter_id, ghd_attr, attr_sca):
			non_stack_hit = false
	if has_stack:
		return stack_hit and non_stack_hit
	return non_stack_hit


# Char.attrCheck (char.go 10599-10704): whether the attacker's HitDef or ReversalDef ghd may
# hit this entity at all: not while unhittable; not with no attribute; chainid and nochainid against the last hit
# taken; the hitflag against this entity's state type and its being hit or falling (H, L, A, D; F, -, +); then the
# HitBy and NotHitBy slots, with the attacker's state type as the attribute's SCA for a MUGEN attacker, but for a projectile (gstyp "")
func attr_check(getter, ghd, gstyp: String) -> bool:
	if unhittable_time > 0:
		return false
	if ghd.attr <= 0 and ghd.reversal_attr <= 0:
		return false
	if ghd.chainid >= 0 and ghv.hitid != ghd.chainid:
		return false
	if (not ghv.targeted_by.is_empty() and ghv.targeted_by[-1][0] == getter.id) or ghv.hitshaketime > 0:
		for nci in ghd.nochainid:
			if nci >= 0 and ghv.hitid == nci and ghv.playerid == ghd.playerid:
				return false
	# a ReversalDef asks only this entity's HitDef (10631-10661): valid, active, and of its attribute. Its guardflags and
	# ignorereversaldef are IKEMEN GO's own, refused
	if ghd.reversal_attr > 0:
		var both: int = hitdef.attr & ghd.reversal_attr
		return hitdef.attr > 0 and atk_tmp != 0 and both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK != 0
	if (ghd.hitflag & HitDef.HF_H == 0 and state_type == "S") or (ghd.hitflag & HitDef.HF_L == 0 and state_type == "C") or \
			(ghd.hitflag & HitDef.HF_A == 0 and state_type == "A") or (ghd.hitflag & 8 == 0 and state_type == "L"):
		return false
	if ghd.hitflag & HitDef.HF_F == 0 and hit_tmp >= 2: # AssertSpecial's nofallhitflag arm is dropped: the backend refuses the flag (assertFlags)
		return false
	if ghd.hitflag & 64 != 0 and hit_tmp > 0: # "-"
		return false
	if ghd.hitflag & 128 != 0 and (hit_tmp <= 0 or in_guard_state()): # "+"
		return false
	var attr_sca: int = ghd.attr & HitDef.ST_MASK
	# getter.stWgi(): at collision time minus is 2 or 3 (actionFinish, char.go 12254; update, 12472), so it is the
	# entity's own character, not the owner of the state it is in
	if getter.char_data.mugen_character() and gstyp != "":
		attr_sca = {"S": HitDef.ST_S, "C": HitDef.ST_C, "A": HitDef.ST_A, "L": 8}[gstyp]
	return _check_hitby_all_slots(getter.player_no, getter.id, ghd.attr, attr_sca)


# Char.hittableByChar (char.go 10706-10790): whether the attacker getter's
# HitDef ghd hits this entity c, when c may be attacking too. c wins when ghd cannot hit it at all; loses when its own
# HitDef already hit getter, or when it has no valid attack; a ReversalDef beats a HitDef that does not connect with it too, and of two
# the one asked first wins where both connect; else by priority: the lower loses, the higher wins unless
# its own attack also connects (countercheck), and at equal priority by the trade types, with Rand(0, 1) deciding two
# attacks that both connect when c's unhittabletime[0] is above 0 and getter's hitonce is not 0 (throws)
func hittable_by_char(getter, ghd, gst: String, proj: bool) -> bool:
	if not attr_check(getter, ghd, gst):
		return false
	if has_target_of_hitdef(getter.id):
		return true
	if atk_tmp == 0 or (hitdef.attr <= 0 or state_type == "L") and hitdef.reversal_attr <= 0:
		return true
	var countercheck := func() -> bool:
		if proj:
			return false
		return (getter.atk_tmp >= 0 or not has_target(getter.id)) and not getter.has_target_of_hitdef(id) and \
				getter.attr_check(self, hitdef, state_type) and world.clsn_check(self, getter, 1, hitdef.p2clsncheck)
	if hitdef.reversal_attr > 0:
		if ghd.reversal_attr > 0: # 10741-10748
			if countercheck.call():
				atk_tmp = -1
				return getter.atk_tmp < 0
			return true
		return not countercheck.call()
	if ghd.reversal_attr > 0: # 10752-10754
		return true
	if hitdef.priority < ghd.priority:
		return true
	if hitdef.priority > ghd.priority:
		return not countercheck.call()
	if hitdef.prioritytype == 2 or ghd.prioritytype == 2 or ghd.prioritytype == 1: # Dodge, Dodge, Miss
		return not countercheck.call()
	if hitdef.prioritytype == HitDef.TT_HIT:
		if hitdef.unhittabletime[0] > 0 and ghd.hitonce != 0 and countercheck.call():
			atk_tmp = -1
			return getter.atk_tmp < 0 or world.rand(0, 1) == 1
		return true
	return true


# hitDef.Run's start (bytecode.go 7972-7977): the HitDef reset; MUGEN 1.1's invertblend belongs with PalFX, refused
func hd_begin() -> void:
	hitdef.reset(self)


# hitDef.Run's end (bytecode.go 7998): finalizeParams
func hd_finish() -> void:
	hitdef.finalize(self)


# playSnd.Run's start (bytecode.go 5109-5112): newPlaySndParams' defaults
func snd_begin() -> void:
	snd_ffx = ""
	snd_group = -1
	snd_number = 0
	snd_channel = -1
	snd_volume = 100
	snd_freqmul = 1.0
	snd_stop_on_get_hit = false
	snd_low_priority = false
	snd_loop = false
	snd_volume_scaled = false
	snd_pan = 0.0
	snd_abs_pan = false


# superPause.Run's sound (bytecode.go 10520-10530) starts as PlaySnd's does, but is given no place: it is heard from the middle of the screen
func sp_sound_begin() -> void:
	snd_begin()
	snd_abs_pan = true


# playSnd_channel (bytecode.go 5126-5130): a sound on channel 0 stops when its character is hit
func snd_set_channel(x: int) -> void:
	snd_channel = x
	if x == 0:
		snd_stop_on_get_hit = true


# playSnd_volume (bytecode.go 5136-5137): the volume plus the value times 25/128, converted to int32 as Go converts
func snd_add_volume(x: int) -> void:
	snd_volume = Support.i32(snd_volume + Support.i32_of(float(x) * (25.0 / 128.0)))


# playSnd_volumescale (bytecode.go 5138-5140): the volume itself, whatever volume gave
func snd_set_volume(x: int) -> void:
	snd_volume = x
	snd_volume_scaled = true


# playSnd_abspan and sndPan_abspan (bytecode.go 5132-5135, 11355-11357): from the middle of the screen, not from the character
func snd_set_abs_pan(x: float) -> void:
	snd_pan = x
	snd_abs_pan = true


# playSnd_freqmul (bytecode.go 5141-5142): Clamp(value, 0.01, 5) in float32 (common.go 86-94: NaN passes)
func snd_set_freqmul(x: float) -> void:
	var lo := Support.f32(0.01)
	snd_freqmul = lo if x < lo else (5.0 if x > 5.0 else x)


# Char.playSound, as far as what it is given: recorded as the world's sound event, which the headless observer writes
# as its first act (spikes/s2/driver/s2_observe.go, vgSoundEvent). Playing it is the game's (the example arena's
# arena/sounds.gd)
func play_sound() -> void:
	var s := SoundEvent.new(SoundEvent.PLAY, id)
	s.ffx = snd_ffx
	s.group = snd_group
	s.number = snd_number
	s.channel = snd_channel
	s.freqmul = snd_freqmul
	s.volume = snd_volume
	if snd_loop and not snd_volume_scaled and st_wgi().mugen_character(): # its loop is never quieter (playSnd.Run, 5170-5176)
		s.volume = 100
	s.stop_on_get_hit = snd_stop_on_get_hit
	s.low_priority = snd_low_priority
	s.loop = snd_loop
	s.pan = snd_pan
	s.abs_pan = snd_abs_pan
	world.sound_events.append(s)


# stopSnd.Run (bytecode.go 11302-11325)
func stop_sound(channel: int) -> void:
	var s := SoundEvent.new(SoundEvent.STOP, id)
	s.channel = channel
	world.sound_events.append(s)


# sndPan.Run's end (bytecode.go 11361-11364), after snd_begin and its parameters
func pan_sound() -> void:
	var s := SoundEvent.new(SoundEvent.PAN, id)
	s.channel = snd_channel
	s.pan = snd_pan
	s.abs_pan = snd_abs_pan
	world.sound_events.append(s)


# What a hit that is not guarded does to the sounds of the character hit (char.go 11034-11043): those a get-hit stops
# end. Recorded among the sounds, in order, for whoever plays them
func stop_sounds_on_get_hit() -> void:
	world.sound_events.append(SoundEvent.new(SoundEvent.STOP_ON_GET_HIT, id))


# The KO's sound, 11,0 of the character's own (char.go 12224-12229, 12450-12456)
func play_ko_sound(volume: int) -> void:
	var s := SoundEvent.new(SoundEvent.PLAY, id)
	s.group = 11
	s.volume = volume
	world.sound_events.append(s)
