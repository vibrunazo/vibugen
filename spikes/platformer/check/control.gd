# The control (README.md, "The two rules"): Godot's own way for a platformer, a CharacterBody2D with move_and_slide, the ground 0 below him
# whenever is_on_floor() says so. It must fail where a state waits to be below the ground.
extends "res://level/level_environment.gd"

var body := CharacterBody2D.new()


func _init() -> void:
	var shape := CollisionShape2D.new()
	shape.shape = RectangleShape2D.new()
	shape.shape.size = Vector2(2 * HALF_WIDTH, 50) * PIXELS
	shape.position.y = -25 * PIXELS
	body.add_child(shape)
	body.collision_layer = 0
	body.collision_mask = FLOORS


func _resolve(e: Entity, own: bool) -> void:
	var p: Place = _places.get(e.id)
	if p == null:
		put(e, _place_of(e))
		return
	if not own: # once a tick: move_and_slide moves by a whole frame
		return
	body.global_position = p.at * PIXELS
	body.velocity = (_place_of(e) - p.at) * PIXELS * 60.0
	body.move_and_slide()
	var at := body.global_position / PIXELS
	e.set_pos_x(at.x / e.local_scale, true)
	e.set_pos_y(at.y / e.local_scale, true)
	_set_ground(e, at.y if body.is_on_floor() else _below(at))
	if body.is_on_floor():
		e.set_pos_y(e.ground_y, true)
	p.at = at
