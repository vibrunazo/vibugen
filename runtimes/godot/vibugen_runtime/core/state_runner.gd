# Runs an entity's states in its turn: the negative states, a buffered change of state, the current state. Written
# for vibugen.
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const World = preload("res://vibugen_runtime/core/world.gd")


# Whether the entity's world is in the given round state: a typed edge back to the world, for the load check.
static func in_round_state(e: Entity, state: int) -> bool:
	var w: World = e.world
	return w.round_state == state
