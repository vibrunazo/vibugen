# Put below a plain body, it lets a character hit and hold that body: the spike's sketch of plan 7.5's VibugenVictim, with the one level that
# allows everything. The body has a stand-in in the world (stand_in.gd), which the level makes and asks. This node is what the two agree on.
extends Node

## The body's own property for its health. A character's damage is taken off it as it is, one for one.
@export var health := &"health"
## Boxes a character can hit, from the body's shape: so many rows of them.
@export_range(1, 8) var rows := 4

signal hurt(amount: int)
## The world moves the body from here on: it was hit, or is held. Its own _physics_process is off, as in a pause.
signal taken
## And no longer
signal let_go

var _moves := true # by itself, as far as the world is concerned
var _had := true # its _physics_process as that ended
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


## Whether it moves by itself. When it may again its physics are as they were: a game may have had them off
func moves(by_itself: bool) -> void:
	if by_itself == _moves:
		return
	_moves = by_itself
	if not by_itself:
		_had = body.is_physics_processing()
	body.set_physics_process(by_itself and _had)


func take() -> void:
	taken.emit()


## speed: what it has as it is let go, in pixels a second
func give_back(speed: Vector2) -> void:
	if body is CharacterBody2D:
		body.velocity = speed
	let_go.emit()


## It has lain defeated for a while
func defeated() -> void:
	if body.has_method(&"defeated"):
		body.call(&"defeated")
	else:
		body.queue_free()
