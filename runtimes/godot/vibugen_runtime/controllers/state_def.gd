# What a Statedef's parameters do when its state is entered: a port of the cases of IKEMEN GO's stateDef.Run
# (bytecode.go 4891-4942) and the Char methods they call, as far as step 3 runs them (docs/port-map.md), under IKEMEN
# GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime). Generated enter functions call these in the
# Statedef's order.

const Entity = preload("res://vibugen_runtime/core/entity.gd")


# hitcountpersist 0: Char.clearHitCount (char.go 4630-4634)
static func clear_hit_count(e: Entity) -> void:
	e.hit_count = 0
	e.unique_hit_count = 0
	e.guard_count = 0


# movehitpersist 0: Char.clearMoveHit (char.go 4636-4639)
static func clear_move_hit(e: Entity) -> void:
	e.move_contact_time = 0
	e.counter_hit = false


# hitdefpersist 0: IKEMEN GO resets the HitDef and its guard distances. Not ported yet: the runtime has no HitDef
# before hits are ported, and nothing a step-3 trace compares reads one.
static func reset_hit_def(_e: Entity) -> void:
	pass


# anim: Char.changeAnim, in part: the animation's number and its first element. The runtime has no animation data yet,
# so nothing is looked up and nothing steps; a step-3 trace does not compare the animation.
static func change_anim(e: Entity, anim_no: int) -> void:
	e.anim_no = anim_no
	e.anim_elem = 1


# ctrl: Char.setCtrl (char.go 4785-4791)
static func set_ctrl(e: Entity, ctrl: bool) -> void:
	e.ctrl = ctrl
