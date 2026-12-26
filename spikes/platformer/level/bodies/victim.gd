# Put below a plain body, it lets a character hit and hold that body: the spike's sketch of plan 7.5's VibugenVictim, with the one level that
# allows everything. The body has a stand-in in the world (stand_in.gd), which the level makes and asks. This node is what the two agree on.
extends Node

## The body's own property for its health. A character's damage is taken off it as it is, one for one.
@export var health := &"health"
## Boxes a character can hit, from the body's shape: so many rows of them.
@export_range(1, 8) var rows := 4

signal hurt(amount: int)
## The world moves the body from here on: it was hit, or is held. Its own _physics_process is off.
signal taken
## And no longer
signal let_go

var body: Node2D:
	get:
		return get_parent()


func get_health() -> int:
	return body.get(health)


## Whether the body has a floor under it, by its own account
func stands() -> bool:
	return not body is CharacterBody2D or body.is_on_floor()


func change_health(by: int) -> void:
	body.set(health, get_health() + by)
	if by < 0:
		hurt.emit(-by)


func take() -> void:
	body.set_physics_process(false)
	taken.emit()


## speed: what it has as it is let go, in pixels a second
func give_back(speed: Vector2) -> void:
	if body is CharacterBody2D:
		body.velocity = speed
	body.set_physics_process(true)
	let_go.emit()


## It has lain defeated for a while
func defeated() -> void:
	if body.has_method(&"defeated"):
		body.call(&"defeated")
	else:
		body.queue_free()
