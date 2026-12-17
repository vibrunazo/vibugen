# What a Statedef's parameters do when its state is entered: a port of the cases of IKEMEN GO's stateDef.Run
# (bytecode.go 4891-4942) and the Char methods they call, as far as step 3 runs them (docs/port-map.md), under IKEMEN
# GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Generated enter functions call these in the
# Statedef's order.

const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")


# hitcountpersist 0: Char.clearHitCount (char.go 4630-4634)
static func clear_hit_count(e: Entity) -> void:
	e.hit_count = 0
	e.unique_hit_count = 0
	e.guard_count = 0


# movehitpersist 0: Char.clearMoveHit (char.go 4636-4639)
static func clear_move_hit(e: Entity) -> void:
	e.move_contact_time = 0
	e.counter_hit = false


# hitdefpersist 0 (bytecode.go 4902-4909): the HitDef's reset, then its guard distances from the character's
# attack.dist, which HitDef.reset keeps
static func reset_hit_def(e: Entity) -> void:
	e.hitdef.reset(e)
	var k: Dictionary = e.constants
	e.hitdef.guard_dist_x = [Support.f32(k["size.attack.dist"]), Support.f32(k["size.attack.dist.width.back"])]
	e.hitdef.guard_dist_y = [Support.f32(k["size.attack.dist.height.top"]), Support.f32(k["size.attack.dist.height.bottom"])]
	e.hitdef.guard_dist_z = [Support.f32(k["size.attack.dist.depth.top"]), Support.f32(k["size.attack.dist.depth.bottom"])]


# anim: Char.changeAnim (Entity.change_anim)
static func change_anim(e: Entity, anim_no: int) -> void:
	e.change_anim(anim_no)


# ctrl: Char.setCtrl (char.go 4785-4791)
static func set_ctrl(e: Entity, ctrl: bool) -> void:
	e.ctrl = ctrl
