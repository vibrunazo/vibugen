# A projectile: IKEMEN GO's Projectile (char.go 2409-2990, 7604-7655), made by the controller Projectile. A port of IKEMEN GO's code, under
# IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# Not ported, and refused by the build by name: projhitanim, projremanim and projcancelanim (a projectile that is over is gone at once),
# accel, velmul, remvelocity, supermovetime and pausemovetime (either pause holds it), ownpal and remappal (it is drawn in its maker's
# palette effect), an afterimage, and what is IKEMEN GO's own.
#
# World.projectiles holds them, and runs them: update, the trades, World.hit_detection_projectile, tick, cue. For whoever draws one,
# rendering/draw_order.gd gives its turn, draw_pos() its axis's place on the stage, and draw_scale() times action_scale() its size.
class_name VibugenProjectile
extends RefCounted

const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const HitDef = preload("res://vibugen_runtime/core/hit_def.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

const ACTIVE := 0 # ProjStatus (char.go 2400-2407)
const HIT := 1 # its last hit has landed
const CANCEL := 2 # another took its last hit
const REMOVED := 3 # its time or a bound
const PC_HIT := 0 # what one did to whom or what it touched: ProjContact (char.go 3061-3067)
const PC_GUARDED := 1
const PC_CANCEL := 2

var id := 0 # projid
var owner # the player whose it is (ownerId, and root), a helper's its player's: its hits, its power and the triggers that count it are his
var palfx # the palette effect it is drawn in: whoever's made it
var player_no := 0
var status := ACTIVE
var over := false # nothing is left of it: World takes it out (IKEMEN GO's id below 0)
var local_scale := 1.0 # its maker's then; its lengths are in these units
var hitdef := HitDef.new() # its own
var attack_mul: Array # parentAttackMul: its maker's attack multipliers then

var anim_no := 0
var anim_ffx := "" # the action's prefix: none or "s" its owner's own actions, any other the common ones (World.common_anims)
var anim: AnimClock
var cur_frame := -1 # the element shown, as an index into its animation set's arrays

var postype := "P1" # what offset is measured from: P1, P2, Front, Back, Left, Right, or None, the stage's middle
var offset := Vector3.ZERO
var pos := Vector3.ZERO
var old_pos := Vector3.ZERO
var inter_pos := Vector3.ZERO # interPos: where its axis is drawn
var velocity := Vector3.ZERO # forward and down
var facing := 1.0
var ground_y := 0.0 # the height of the ground under its maker then, which the screen's places and height_bound are measured from
var scale := Vector2.ONE
var clsn_scale := Vector2.ONE

var remove := true # projremove: whether its last hit takes it away
var remove_time := -1 # projremovetime: -1 never, -2 or less when its action ends
var hits := 1 # projhits: how many it has left
var miss_time := 0 # projmisstime: the ticks between two of them
var priority := 1 # projpriority: the points it has left (priorityPoints)
var edge_bound := 0 # how far past the screen's edge, the stage's edge, and up and down it may go
var stage_bound := 0
var height_bound := Vector2i.ZERO
var sprpriority := 3
var shadow := Vector3i.ZERO # its shadow's colour, or 0 for none: kept for whoever draws

var hit_pause := 0 # hitpause: the ticks its last hit holds it
var frozen := false # freezeflag: held on the tick before
var miss_left := 0 # curmisstime
var contact := false # contactflag: it has touched somebody on this tick
var held := false # pauseBool

var _picture_scale := 1.0 # 320 over its owner's localcoord, whoever's state made it
var _common_scale := 1.0 # its owner's localcoord over 320


# Projectile.initFromChar (2491-2554), made by c: a player's own, or his helper's, which cannot own one (2539-2543). In states -2 and -4 its units are the character's own, whoever's state it is in
func _init(c) -> void:
	local_scale = c.char_data.local_scale if c.minus == -2 or c.minus == -4 else c.local_scale
	owner = c.root_or_self()
	palfx = c.palfx
	player_no = c.player_no
	attack_mul = c.attack_mul.duplicate()
	edge_bound = Support.i32_of(Support.f32(40.0 / local_scale))
	stage_bound = edge_bound
	height_bound = Vector2i(Support.i32_of(Support.f32(-240.0 / local_scale)), Support.i32_of(Support.f32(1.0 / local_scale)))
	_picture_scale = c.char_data.local_scale
	_common_scale = Support.f32(c.char_data.localcoord.x / 320.0)
	hitdef.reset(c, self)


# projectile.Run's parameters that set more than their own field (bytecode.go 8130-8165)
func set_anim(ffx: String, no: int) -> void:
	anim_no = no
	anim_ffx = ffx


# Char.commitProjectile's part for its place and its facing (7604-7611, 7637-7642), with Char.helperPos (6951-7008) for one: it faces as
# its maker does, wherever it stands, and a velocity below 0 turns it round. The screen's edges are leftEdge's and rightEdge's (5620-5622,
# 6091-6093), and a height given from them is measured from the ground
func place(c) -> void:
	var f := Support.f32
	var ratio: float = f.call(c.local_scale / local_scale)
	ground_y = f.call(c.ground_y * ratio)
	facing = c.facing
	match postype:
		"P1":
			_place_at(c)
		"P2":
			var p2 = c.p2()
			if p2 != null:
				_place_at(p2)
			else:
				facing = 1.0
		"None":
			pos = offset + Vector3(0, ground_y, 0)
		_:
			var right: bool = postype == "Right" or postype == ("Front" if c.facing > 0 else "Back")
			var edge: float = c.right_edge() if right else c.left_edge()
			var forward: bool = c.facing > 0 or postype == "Left" or postype == "Right"
			pos.x = f.call(f.call(edge * ratio) + (offset.x if forward else -offset.x))
			pos.y = f.call(offset.y + ground_y)
			pos.z = offset.z
	old_pos = pos
	inter_pos = pos
	if velocity.x < 0:
		facing = -facing
		velocity.x = -velocity.x


func _place_at(p) -> void:
	pos = from_axis(p, offset, local_scale)


# The place that is at from p's axis, its x forward, in the units of own_scale
static func from_axis(p, at: Vector3, own_scale: float) -> Vector3:
	var ratio := Support.f32(p.local_scale / own_scale)
	return Vector3(Support.f32(Support.f32(p.pos.x * ratio) + Support.f32(at.x * p.facing)),
			Support.f32(Support.f32(p.pos.y * ratio) + at.y),
			Support.f32(Support.f32(p.pos.z * ratio) + at.z))


# Its action begins (7631, 7299-7302)
func start(actions: AnimSet, index: int) -> void:
	anim = AnimClock.new(actions, index)
	cur_frame = anim.base


# Projectile.isActive (2563)
func active() -> bool:
	return status == ACTIVE


# Projectile.update (2576-2705) in one frame, which begins a tick, ends one, both or neither: first whether it is over, asked where the
# last tick left it, then its move. With no action for its end it is over as soon as its status says so
func update(w, begins: bool, ends: bool) -> void:
	if owner.disabled:
		return
	if ends: # pauseStatus (2565-2574)
		held = w.super_time > 0 or w.pause_time > 0
	if begins and not held and hit_pause == 0:
		if status == ACTIVE and _ended(w):
			status = REMOVED
		if status != ACTIVE:
			over = true
	if held or hit_pause > 0 or frozen:
		old_pos = pos
		inter_pos = pos
		return
	if begins:
		pos += Vector3(velocity.x * facing, velocity.y, velocity.z)
	inter_pos = pos - (pos - old_pos) * Support.f32(1.0 - w.tick_interpolation(ends))
	if ends:
		old_pos = pos


# Its time, its action's end, or a bound passed: the screen's, wherever it goes, the stage's going that way, a height going up or down
func _ended(w) -> bool:
	if remove_time == 0 or remove_time <= -2 and (anim == null or anim.loop_end):
		return true
	var f := Support.f32
	var ahead := velocity.x * facing
	return pos.x < f.call(f.call(f.call(w.xmin - w.screen_left()) / local_scale) - float(edge_bound)) or \
			pos.x > f.call(f.call(f.call(w.xmax + w.screen_right()) / local_scale) + float(edge_bound)) or \
			ahead < 0 and pos.x < f.call(f.call(w.camera.xmin_cam / local_scale) - float(stage_bound)) or \
			ahead > 0 and pos.x > f.call(f.call(w.camera.xmax_cam / local_scale) + float(stage_bound)) or \
			velocity.y > 0 and pos.y > f.call(float(height_bound.y) + ground_y) or \
			velocity.y < 0 and pos.y < f.call(float(height_bound.x) + ground_y)


# Projectile.flagProjCancel (2708-2717)
func flag_cancel() -> void:
	status = CANCEL
	if not owner.disabled:
		owner.set_proj_contact(self, PC_CANCEL)


# Projectile.cancelHits (2720-2739): what meeting opp costs it, a point of its priority when it has more of them, else a hit; the one that
# goes on is held for its whole pausetime, a WinMUGEN character's too
func cancel_hits(opp) -> void:
	if priority > opp.priority:
		priority -= 1
	else:
		hits -= 1
	if hits <= 0:
		flag_cancel()
	hit_pause = maxi(0, hitdef.pausetime[0]) if hits > 0 else 0


# Its boxes: group 1 what it hits with, 2 what it meets another projectile with, of the element it is at (Animation.CurrentFrame)
func clsn(group: int) -> Array:
	return AnimSet.boxes(anim.set, anim.base + anim.cur_elem, group) if anim != null else []


# Whether it can meet another at all (2745-2753, 2774-2781)
func trades() -> bool:
	return hits >= 0 and status == ACTIVE and not clsn(2).is_empty()


# Whether the two are of a side that may trade (2784-2790): not when each affects only the other side and they are of one, nor when each
# affects only its own and they are not
func may_trade(opp) -> bool:
	var friendly: bool = hitdef.teamside == opp.hitdef.teamside
	return not (hitdef.affectteam > 0 and opp.hitdef.affectteam > 0 and friendly or
			hitdef.affectteam < 0 and opp.hitdef.affectteam < 0 and not friendly)


func box_scale() -> Array:
	return [Support.f32(clsn_scale.x * local_scale), Support.f32(clsn_scale.y * local_scale)]


func box_pos() -> Array:
	return [Support.f32(pos.x * local_scale), Support.f32(pos.y * local_scale)]


# Projectile.tick (2825-2877), after the collisions: a hit less for a contact, however many it touched; then, outside a pause, its times
# or, while a hit holds it, that
func tick() -> void:
	if owner.disabled:
		return
	if contact:
		contact = false
		miss_left = maxi(0, miss_time)
		if hits >= 0:
			hits -= 1
			if hits <= 0 and remove:
				status = HIT
		hitdef.air_juggle = 0
	if held:
		return
	if hit_pause > 0:
		hit_pause -= 1
		frozen = true
		return
	if remove_time > 0:
		remove_time -= 1
	if miss_left > 0:
		miss_left -= 1
	frozen = false


# Projectile.cueDraw's part on its action (2879-2923), once a frame after everything has moved; begins and ends: the frame to come
func cue(begins: bool, ends: bool) -> void:
	if anim == null or owner.disabled or hit_pause > 0 or held:
		return
	if begins or ends: # Animation.Action asks for its sprite too
		cur_frame = anim.update_sprite()
	if ends:
		anim.action()


# What cueDraw gives the drawing (2925-2977), in units of 320 to the screen's width: where the axis is, how big the picture is, and its
# priority. Stages here have no depth (zEnabled), so z moves and shrinks nothing
func draw_pos() -> Vector2:
	return Vector2(inter_pos.x * local_scale, inter_pos.y * local_scale)


func draw_scale() -> Vector2:
	return Vector2(_picture_scale * facing * scale.x, _picture_scale * scale.y)


# As an explod's (Explod.action_scale)
func action_scale() -> float:
	return 1.0 if anim_ffx == "" or anim_ffx == "s" else _common_scale


func draw_priority() -> int:
	return Support.i32(sprpriority + Support.i32_of(Support.f32(pos.z * local_scale)))
