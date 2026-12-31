# What a character's surroundings answer: where it may stand, who counts as its enemy, which way it turns, and what drives the
# round. These are the fight's answers, IKEMEN GO's own on its flat stage; a game of another kind extends this script and gives the
# world its own (World.environment). It holds nothing of the world's, so one serves many. Written for vibugen.
#
# A game with a floor at another height sets the entity's ground_y in moved and in bound: it is a number the entity's own height is
# measured from, and stops nothing. Rounded to 1/256 of the entity's unit, a jump ends on the same tick as on a ground at 0.
class_name VibugenEnvironment
extends RefCounted


## Once a tick, before anyone's turn: the round's countdown, its end and the next one.
func step_round(world) -> void:
	world.step_round_state()


## An entity has just moved in its own turn, by its states and its velocity: before the test that lands it. Not asked for one
## that a pause or a hit pause holds.
func moved(_entity) -> void:
	pass


## Where an entity may be, asked wherever its place has changed: at the end of its turn, held or not, after each push, and for
## everyone at the end of a frame. One bound to another is put in its place after the end of the holder's turn.
func bound(entity) -> void:
	entity.x_screen_bound()


## An entity's state takes its place from another's: its new x comes from that one's Pos x and its new y, which is set after this, from that
## one's Pos y. Returns the ground that y is a height over: where the ground is not one height everywhere, the other's.
func placed_by(entity, _other) -> float:
	return entity.ground_y


## An entity's state gives it a y of its own, a height over the ground that the entity has after this call.
func places_itself(_entity) -> void:
	pass


## Which way an entity faces that is free to turn: before its keys are read, so that forward and back follow it.
func turn(entity) -> void:
	entity.auto_turn()


## Whether an entity that turns to what it faces must turn: asked by turn, and by a state that begins with facep2.
func faces_away(entity) -> bool:
	return entity.p2_is_behind()


## Of the enemies an entity has, those that count: as P2 (for_p2), or in EnemyNear, before the nearest is chosen, and in Enemy, in
## the order given.
func enemies(_entity, all: Array, _for_p2: bool) -> Array:
	return all
