# The arena's drawing (arena/view.gd) with the level's bodies behind the characters, each a plain coloured shape. The bodies stand
# still in Godot's own space, where the characters ask about them; what is drawn is a copy of their shapes that the camera moves.
extends "res://arena/view.gd"

const LevelEnvironment = preload("res://level/level_environment.gd")

var _look := Node2D.new()
var _bodies: Array[Node] = []


func _init(char_name: String, bodies: Array[Node]) -> void:
	super(char_name)
	_bodies = bodies
	_ground.visible = false
	add_child(_look)
	move_child(_look, 1)
	_look.draw.connect(_draw_level)


## The part of the picture the stage's colour covers, for a screen of another shape.
func fill(rect: Rect2) -> void:
	_fill.position = rect.position
	_fill.size = rect.size


func show_world() -> void:
	super()
	_look.position = _origin
	_look.scale = Vector2.ONE * _scale / LevelEnvironment.PIXELS
	_look.modulate = stage_color(Color.WHITE)
	_look.queue_redraw()


func _draw_level() -> void:
	for body: Node2D in _bodies:
		for shape: Node in body.get_children():
			var points: PackedVector2Array
			if shape is CollisionPolygon2D:
				points = shape.global_transform * shape.polygon
			elif shape is CollisionShape2D and shape.shape is RectangleShape2D:
				var half: Vector2 = shape.shape.size / 2.0
				points = shape.global_transform * PackedVector2Array([-half, Vector2(half.x, -half.y), half, Vector2(-half.x, half.y)])
			else:
				continue
			_look.draw_colored_polygon(points, body.get_meta("color"))
