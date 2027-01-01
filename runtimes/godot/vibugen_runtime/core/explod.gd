# An explod: IKEMEN GO's Explod (char.go 1600-2160), made by the controllers Explod and MakeDust and changed by ModifyExplod, by a hit's spark
# (hitResultCheck, 11535-11563) and by a SuperPause's (bytecode.go 10534-10548). A port of IKEMEN GO's code, under IKEMEN GO's MIT
# licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# Not kept, for the parameters are IKEMEN GO's own or no known character writes them, and the build refuses them by name: remappal,
# friction, bindid, window, the angles, xshear, projection, layerno, the animation's element, the sync, the interpolation, the
# shaders, removeonchangestate, hidewithbars.
#
# For whoever draws it: World.explod_draw_order gives the order, draw_pos() its axis's place, on the stage or on the screen, and
# draw_scale() times action_scale() the size of its picture, below 0 where it is mirrored about the axis.
class_name VibugenExplod
extends RefCounted

const AnimSet = preload("res://vibugen_runtime/core/anim_set.gd")
const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

var id := -1 # an Explod's is 0 or more; the engine's own keep -1, which no trigger counts and no RemoveExplod takes
var owner_id := 0 # ownerId: the character that made it, which may be a helper, and gone
var player_no := 0 # its player's
var palfx # its maker's palette effect as it was made, which goes on when the maker has gone
var time := 0 # the ticks it has lived, those it was held left out
var timestamp := 0 # the match's tick it was made on
var local_scale := 1.0 # its owner's when it was made, in whoever's state; its places are in these units

var anim_no := 0
var anim_ffx := "" # the action's prefix: none or "s" its owner's own actions, any other the common ones (World.common_anims)
var anim: AnimClock
var cur_frame := -1 # the element shown, as an index into its animation set's arrays

var postype := "P1" # what pos is measured from: P1, P2, Front, Back, Left, Right, None
var space := "" # whether it stands on the stage or on the screen: stage, screen, or as its postype says, which place() decides
var relative := Vector3.ZERO # relativePos: the parameter pos, with random's part
var offset := Vector3.ZERO # of the screen's edge
var pos := Vector3.ZERO # what it is measured from, and how far it has moved
var old_pos := Vector3.ZERO
var new_pos := Vector3.ZERO
var inter_pos := Vector3.ZERO # interPos: where its axis is drawn
var velocity := Vector3.ZERO
var accel := Vector3.ZERO
var bind_id := -2 # bindId: whom it follows while bind_time is not 0
var bind_time := 1

var facing := 1.0 # that of what it is measured from
var relative_facing := 1.0 # relativef: the parameter facing
var vfacing := 1.0
var scale := Vector2.ONE
var sprpriority := 0
var layer := 0 # layerno: 1 in front of the characters
var ontop := false
var under := false # behind the characters whatever its priority, on layer 0
var trans := "default" # its transparency: none, add or sub, by alpha; default the action's own
var alpha := Vector2i(-1, 0)
var own_pal := false
var shadow := Vector3i.ZERO # its shadow's colour, or 0 for none: kept for whoever draws

var remove_time := -2 # -2: when its action ends; -1: never
var remove_on_get_hit := false
var super_move_time := 0 # how old it gets in a super pause before it is held; -1: it never is
var pause_move_time := 0
var ignore_hit_pause := true
var held := false # pauseBool

var _picture_scale := 1.0 # 320 over its owner's localcoord, whoever's state made it
var _common_scale := 1.0 # its owner's localcoord over 320
var _before_1_1 := false # oldVer: its owner is not a MUGEN 1.1 character


# Explod.initFromChar (1691-1737): its defaults, c its owner
func _init(c) -> void:
	owner_id = c.id
	player_no = c.player_no
	palfx = c.palfx
	local_scale = c.local_scale
	timestamp = c.world.match_time
	_picture_scale = c.char_data.local_scale
	_common_scale = Support.f32(c.char_data.localcoord.x / 320.0)
	_before_1_1 = c.char_data.mugen_version[0] != 1 or c.char_data.mugen_version[1] != 1


# explod.Run's parameters that set more than their own field (bytecode.go 6217-6335). A common action has a palette of its own
# whatever ownpal says, which is read before anim (compiler_functions.go 990, 1013)
func set_anim(ffx: String, no: int) -> void:
	if ffx != "" and ffx != "s":
		own_pal = true
	anim_no = no
	anim_ffx = ffx


func set_facing(v: int) -> void:
	relative_facing = -1.0 if v < 0 else 1.0


func set_vfacing(v: int) -> void:
	vfacing = -1.0 if v < 0 else 1.0


# ontop puts it on the front layer, and takes the priority given before it; without it one that was there goes back to the characters'
func set_ontop(on: bool) -> void:
	if on:
		layer = 1
		sprpriority = 0
	elif ontop:
		layer = 0
	ontop = on


# modifyExplod.Run's parameters that do more than set their own field (bytecode.go 6640-6900). In the state of a MUGEN character a postype
# puts the place, the velocity and the acceleration back to those of an explod without them, before the parameters after it
func start_over(new_postype: String) -> void:
	postype = new_postype
	space = ""
	offset = Vector3.ZERO
	relative = Vector3.ZERO
	stay_at(Vector3.ZERO)
	velocity = Vector3.ZERO
	accel = Vector3.ZERO
	bind_id = -2
	if bind_time == 0:
		bind_time = 1
	if true_facing() >= 0:
		relative_facing = 1.0
	if vfacing >= 0:
		vfacing = 1.0


# and facing and vfacing turn there only one that looks to the right, or stands upright
func turn_if_right(v: float) -> void:
	if true_facing() >= 0:
		relative_facing = v


func turn_if_upright(v: float) -> void:
	if vfacing >= 0:
		vfacing = v


# bindtime: from where it is now
func bind_for(ticks: int) -> void:
	bind_time = ticks
	stay_at(pos)


# The ticks an IKEMEN GO character gives are counted from now
func from_now(ticks: int) -> int:
	return time + ticks if ticks > 0 else ticks


func stay_at(at: Vector3) -> void:
	pos = at
	old_pos = at
	new_pos = at


# Explod.setPos (1767-1847), c its owner: without a space, that of its postype, the stage for P1, P2 and None and the screen for the others.
# Front and Back become Left or Right by the way c faces; only Back turns the explod, and its x
func place(c) -> void:
	if space == "":
		space = "stage" if postype == "P1" or postype == "P2" or postype == "None" else "screen"
	match postype:
		"P1":
			_place_at(c)
			return
		"P2":
			var p2 = c.p2()
			if p2 != null:
				_place_at(p2)
			return
		"Front":
			postype = "Right" if c.facing > 0 else "Left"
		"Back":
			facing = c.facing
			postype = "Left" if c.facing > 0 else "Right"
			if postype == "Right":
				relative.x *= -1
	if space == "screen": # from the screen's middle to its edge, the left one for None
		offset.x = Support.f32(Support.f32(c.world.game_width / local_scale) / 2.0)
		if postype != "Right":
			offset.x = -offset.x
	elif postype != "None": # from the screen's left edge as it is now; the way to the right one is update's
		offset.x = Support.f32(c.world.camera.screen_pos[0] / local_scale)


# pPos (1768-1789): at p's axis and drawing offset, turned as p is, its x forward; on the screen, where that is when the camera is at rest
func _place_at(p) -> void:
	bind_id = p.id
	facing = p.facing
	relative.x *= p.facing
	var at := Vector3(Support.f32(Support.f32(Support.f32(p.pos.x + p.offset_x()) * p.local_scale) / local_scale),
			Support.f32(Support.f32(Support.f32(p.pos.y + p.offset_y()) * p.local_scale) / local_scale),
			Support.f32(Support.f32(p.pos.z * p.local_scale) / local_scale))
	if space == "screen":
		offset = Vector3(at.x, Support.f32(Support.f32(p.world.camera.ground_level() * local_scale) + at.y), 0.0)
	else:
		stay_at(at)


# Its action begins (setAnim, setAnimElem and commitExplod, 1853-1909, 7087-7160), for one that exists
func start(actions: AnimSet, index: int) -> void:
	anim = AnimClock.new(actions, index)
	cur_frame = anim.update_sprite()


# Explod.trueFacing (2396-2398)
func true_facing() -> float:
	return facing * relative_facing


# What cueDraw gives the drawing (2212-2255), in units of 320 to the screen's width: where the axis is, how big the picture is, and
# its priority, which its place in the depth adds to. Stages here have no depth (zEnabled), so z moves and shrinks nothing
func draw_pos() -> Vector2:
	return Vector2(inter_pos.x * local_scale, inter_pos.y * local_scale)


func draw_scale() -> Vector2:
	return Vector2(_picture_scale * true_facing() * scale.x, _picture_scale * vfacing * scale.y)


# What the pictures of its action are bigger by before that (animSpriteSetup, 7395-7417): a common one's by its owner's localcoord over
# 320, so that it is as big whoever makes it
func action_scale() -> float:
	return 1.0 if anim_ffx == "" or anim_ffx == "s" else _common_scale


func draw_priority() -> int:
	return Support.i32(sprpriority + Support.i32_of(Support.f32(inter_pos.z * local_scale)))


# Explod.update (1941-2156) in one frame of world, which begins a tick, ends one, both or neither: c its maker, or null when that has
# gone. False once it is over
func update(c, world, begins: bool, ends: bool) -> bool:
	if begins and (remove_time >= 0 and time >= remove_time or remove_time <= -2 and anim.loop_end):
		return false
	if ends:
		if remove_on_get_hit and c != null and c.get_hit and not c.in_guard_state():
			return false
		held = _is_held(c, world)
	if not held:
		if bind_time != 0 and (space == "stage" or postype == "P1" or postype == "P2" or _before_1_1):
			var p = world.player_by_id(bind_id)
			if p != null:
				pos.x = _in_own_units(p.inter_pos.x, p) + _in_own_units(p.offset_x(), p)
				pos.y = _in_own_units(p.inter_pos.y, p) + _in_own_units(p.offset_y(), p)
				pos.z = _in_own_units(p.inter_pos.z, p)
		else:
			pos = new_pos - (new_pos - old_pos) * Support.f32(1.0 - world.tick_interpolation(ends))
		if begins:
			cur_frame = anim.update_sprite()
	var from_edge := relative
	if space == "stage": # as far from the screen's edge as the zoom shows it
		if postype == "Left":
			from_edge.x = Support.f32(relative.x / world.camera.scale)
		elif postype == "Right":
			from_edge.x = Support.f32(Support.f32(relative.x + world.game_width) / world.camera.scale)
	inter_pos = pos + offset + from_edge
	if ends:
		if held:
			stay_at(pos)
		else:
			time += 1
			if bind_time > 0:
				bind_time -= 1
			old_pos = pos
			new_pos = pos + Vector3(velocity.x * facing, velocity.y, velocity.z)
			velocity += accel
			anim.action()
	return true


func _in_own_units(v: float, p) -> float:
	return Support.f32(Support.f32(v * p.local_scale) / local_scale)


# Explod.pauseStatus (1911-1933)
func _is_held(c, w) -> bool:
	if w.super_time > 0:
		if super_move_time >= 0 and time >= super_move_time or super_move_time < -2:
			return true
	elif w.pause_time > 0:
		if pause_move_time >= 0 and time >= pause_move_time or pause_move_time < -2:
			return true
	return not ignore_hit_pause and c != null and c.act_tmp % 2 < 0
