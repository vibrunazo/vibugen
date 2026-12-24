# A spark: what IKEMEN GO's Explod (char.go 1600-2420) does for the one a hit makes (hitResultCheck's hitspark, char.go
# 11535-11563) and the one a SuperPause makes (superPause.Run, bytecode.go 10531-10548). A port of IKEMEN GO's code, under
# IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). The Explod controller is not ported, so a
# value a spark leaves at its default is not kept here.
#
# For whoever draws it: above both players (layer 1), mirrored about its axis when it faces left, an action of the
# character's own in that character's palette without its PalFX (ownpal). World.explod_draw_order gives their order.
class_name VibugenExplod
extends RefCounted

const AnimClock = preload("res://vibugen_runtime/core/anim_clock.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

var owner_id := 0 # ownerId: the attacker, or whoever ran the SuperPause
var anim_no := 0
var anim_ffx := "" # the action's prefix: "s" the owner's own actions, any other the common ones (World.common_anims)
var anim: AnimClock
var cur_frame := -1 # the element shown, as an index into its animation set's arrays; -1 before its first update
var facing := 1.0
var pos := Vector2.ZERO # interPos: where its axis is, in the owner's coordinates
var timestamp := 0 # the match's tick it was made on
var _relative := Vector2.ZERO # relativePos
var _bind_time := 1 # bindtime: the owner's place is taken in its first update, and then it follows nobody
var _base := Vector2.ZERO # pos: the owner's place then
var priority := 0 # sprpriority: a hit's spark has the lowest there is, MinInt32, a SuperPause's 0; a higher one is in front


# initFromChar (1691-1737), the fields either sets and setPos (1767-1787): offset from the owner, forward and down
func _init(c, clock: AnimClock, no: int, ffx: String, offset: Array, prio: int) -> void:
	owner_id = c.id
	anim_no = no
	anim_ffx = ffx
	anim = clock
	priority = prio
	facing = c.facing
	timestamp = c.world.match_time
	_relative = Vector2(offset[0] * facing, offset[1])


# Explod.update (1941-2155) in one frame, which begins a tick, ends one, both or neither: c the owner. False once its
# action has played through (removetime -2). Neither a hit pause nor a pause holds it (ignorehitpause; move times -1).
func update(c, begins: bool, ends: bool) -> bool:
	if begins and anim.loop_end:
		return false
	if _bind_time != 0:
		var s: float = c.local_scale
		_base.x = Support.f32(Support.f32(c.inter_pos.x * s) / s) + Support.f32(Support.f32(c.offset_x() * s) / s)
		_base.y = Support.f32(Support.f32(c.inter_pos.y * s) / s) + Support.f32(Support.f32(c.offset_y() * s) / s)
	pos = _base + _relative
	if begins or ends:
		cur_frame = anim.update_sprite()
	if ends:
		if _bind_time > 0:
			_bind_time -= 1
		anim.action()
	return true
