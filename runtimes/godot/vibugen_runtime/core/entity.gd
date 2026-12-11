# One entity the world runs: a player now, helpers later. It holds the fields of IKEMEN GO's Char that the tick reads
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

var world: World
var char_data: CharData # the character it is (IKEMEN GO's gi())
var state_owner: CharData # whose states it runs (the player of ss.sb.playerNo)
var id := 0
var player_no := 0 # from 0
var helper_index := 0 # 0 for a player
var player_type := true # isPlayerType: a player, or a helper of helpertype player
var team_side := 0 # the TeamSide trigger's value: IKEMEN GO's teamside + 1, so 1 or 2, and 0 for none
var key_ctrl := true # IKEMEN GO's keyctrl[0]: it runs its state -1
var disabled := false
var standby := false
var run_first := false # AssertSpecial runfirst, cleared by the run order
var run_last := false
var pause_bool := false # held by a Pause or SuperPause this tick
var commands: CommandList # its commands and their input buffer (IKEMEN GO's cmd); none where no input is given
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
var vel := Vector3.ZERO
var facing := 1.0
var p1_facing := 0.0
var local_scale := 1.0

var life := 0
var power := 0
var ctrl := false # SCF_ctrl
var hit_pause_time := 0
var anim_no := 0 # animNo: the action in use, which a change into one the character does not have leaves
var anim: AnimClock = null # its clock (anim); null before any
var hit_count := 0
var unique_hit_count := 0
var guard_count := 0
var move_contact_time := 0 # mctime
var counter_hit := false
var juggle := 0
var targets := PackedInt32Array() # IKEMEN GO's c.targets: the ids of the entities it holds as targets; no HitDef adds one yet

# The variables: maps with no upper index, as IKEMEN GO's (an unset one reads 0)
var vars := {}
var fvars := {}
var sysvars := {}
var sysfvars := {}

# The character's constants, as const() reads them (char_data's)
var constants := {}


# Char.hitPause (char.go 9281-9283)
func hit_pause() -> bool:
	return hit_pause_time > 0


# Char.setFacing (char.go 8263-8270)
func set_facing(f: float) -> void:
	if f != 0.0:
		if (facing < 0.0) != (f < 0.0):
			facing *= -1.0
			vel.x *= -1.0


# Char.setPosX (char.go 7467-7483), with all false: a player's move tells the world its enemy-near lists are stale
func set_pos_x(x: float) -> void:
	if pos.x != x:
		if player_type:
			world.enemy_near_changed = true
		else:
			Unported.reached("setPosX: a helper's enemy-near list")
		pos.x = x


# Char.setPosY (char.go 7485-7491), with all false
func set_pos_y(y: float) -> void:
	pos.y = y


# Char.setPosZ (char.go 7493-7507), with all false: z is in the enemy-near lists too
func set_pos_z(z: float) -> void:
	if pos.z != z:
		if player_type:
			world.enemy_near_changed = true
		else:
			Unported.reached("setPosZ: a helper's enemy-near list")
		pos.z = z


# Char.posUpdate (char.go 9793-9867), for the entities step 3 runs: unbound, not hit off the ground, without PosFreeze,
# with no corner push (no MoveHitVar has a corner-push velocity before hits are ported: checkCornerPush gives 0 and
# 1), and in physics N. Any other physics stops the run.
func pos_update() -> void:
	var push_dist := 0.0
	old_pos = pos # every axis unbound: oldPos and interPos take pos
	set_pos_x(Support.f32(Support.f32(old_pos.x + Support.f32(vel.x * facing)) + push_dist))
	set_pos_y(Support.f32(old_pos.y + vel.y))
	set_pos_z(Support.f32(old_pos.z + vel.z))
	if physics != "N":
		Unported.reached("posUpdate: physics " + physics)


# Char.changeAnim (char.go 4690-4716) and Char.changeAnimEx (char.go 4648-4688), for the character's own actions with
# no animplayerno or spriteplayerno: a negative number other than -2 is action 0; an action the character does not
# have changes nothing. IKEMEN GO's -2, an empty animation, is not ported.
func change_anim(no: int) -> void:
	if no < 0 and no != -2:
		no = 0
	if no == -2:
		Unported.reached("ChangeAnim to -2, IKEMEN GO's empty animation")
		return
	var index := char_data.anims.index_of(no) if char_data.anims != null else -1
	if index < 0:
		return
	anim = AnimClock.new(char_data.anims, index)
	anim_no = no


# Char.setAnimElem (char.go 4727-4753), with element time 0 (ChangeAnim's elemtime is IKEMEN GO's only, outside the
# scope): an element out of range is element 1
func set_anim_elem(elem: int) -> void:
	if anim == null:
		return
	if elem < 1 or elem > anim.count:
		elem = 1
	anim.set_elem(elem)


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


# Char.selfAnimExist (char.go 5269-5274), for a defined number: whether the character has the action
func self_anim_exist(no: int) -> bool:
	return char_data.anims != null and char_data.anims.index_of(no) >= 0


# Char.tick (char.go 12477-12671), its first part: the animation's step. Not ported: acttmp (a pause's move time,
# from actionPrepare, which stops on a pause), AssertSpecial's animatehitpause and animfreeze (their flags are not
# ported), Char.updateCurFrame (its frame is read by collisions, not ported) and the rest of the tick: binds, the
# change into a get-hit state, HitOverride, and fast recovery, none of which happen before hits; the hit pause's
# count down stops the run.
func tick() -> void:
	if disabled:
		return
	if not pause_bool and not hit_pause():
		if anim != null:
			anim.action()
	if hit_pause_time > 0:
		Unported.reached("Char.tick: the hit pause's count down")


# Char.updateFBFlip (char.go 6508-6531): back is right while the entity faces left. With the constant
# input.fbflipenemydistance at 0 or more IKEMEN GO decides by the distance to P2 instead, which is not ported.
func update_fb_flip() -> void:
	var setting: float = char_data.table.get("input.fbflipenemydistance", 0.0)
	fb_flip = facing < 0
	if setting >= 0:
		Unported.reached("updateFBFlip: input.fbflipenemydistance %s, the distance to P2" % setting)


# The command trigger (OC_command, bytecode.go 2194-2213, and Char.command, char.go 5343-5376), in the entity's own
# state: whether one of the commands of that name is buffered; false for an entity with no commands, as IKEMEN GO's
# c.cmd == nil (a run given no input has none). The AI's cheat is not ported: every entity is a player's, and none is
# the AI's.
func command(n: String) -> bool:
	if commands == null:
		return false
	if state_owner != char_data:
		Unported.reached("the trigger Command in another player's state")
		return false
	if not key_ctrl:
		return false
	return commands.get_state(n)


# Char.isHelper (char.go 5513-5545): whether the entity is a helper, of the id and index asked (MinInt32 for any). A
# player is none. Every entity is a player until the Helper controller is ported, so a helper's id and index are a
# branch not ported.
func is_helper(id: int, idx: int) -> bool:
	if helper_index == 0:
		return false
	Unported.reached("isHelper: a helper's id %d and index %d" % [id, idx])
	return false


# Char.numHelper (char.go 5919-5933): how many helpers of the entity's player, of the id asked (0 or less for any), are
# not being destroyed. The player's helpers are the world's list (World.helpers); no controller adds one yet, so a
# helper in it is a branch not ported, and the count is the empty list's.
func num_helper(id: int) -> int:
	var helpers: Array = world.helpers[player_no]
	if not helpers.is_empty():
		Unported.reached("numHelper(%d): a player's helpers" % id)
	return helpers.size()


# Char.numTarget (char.go 5968-5983): how many of the entity's targets were hit by the hit id asked (less than 0 for
# any). No HitDef adds a target yet, so a target is a branch not ported, and the count is the empty list's.
func num_target(id: int) -> int:
	if not targets.is_empty():
		Unported.reached("numTarget(%d): an entity's targets" % id)
	return targets.size()


# Char.numProjID (char.go 5950-5966): how many of the player's projectiles have the id asked (a negative one is 0,
# with a warning on IKEMEN GO's console). The player's projectiles are the world's list (World.projectiles); no
# Projectile controller adds one yet, so a projectile in it is a branch not ported, and the count is the empty list's.
func num_proj_id(id: int) -> int:
	var projs: Array = world.projectiles[player_no]
	if not projs.is_empty():
		Unported.reached("numProjID(%d): a player's projectiles" % maxi(id, 0))
	return projs.size()
