# An enemy as a game has it, written with nothing of vibugen in mind: it walks to and fro by Godot's own physics, has some health, and
# goes when that is used up. What a character's hit does to it is the matter of the node Victim below it (victim.gd).
extends CharacterBody2D

@export var health := 200
@export var speed := 60.0 ## pixels a second; 0 stands
@export var to_and_fro := 120.0 ## how far to each side of where it began
@export var gravity := 2400.0

var _from := 0.0
var _way := 1.0


func _ready() -> void:
	_from = position.x


func _physics_process(delta: float) -> void:
	if absf(position.x + _way * speed * delta - _from) > to_and_fro or is_on_wall():
		_way = -1.0 if position.x > _from else 1.0
	if is_on_floor():
		velocity.x = _way * speed
	velocity.y += gravity * delta
	move_and_slide()


func defeated() -> void:
	queue_free()
