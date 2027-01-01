# The arena's drawing (arena/view.gd) with the level's bodies behind the characters, each a plain coloured shape. The bodies stand
# still in Godot's own space, where the characters ask about them; what is drawn is a copy of their shapes that the camera moves.
extends "res://arena/view.gd"

const LevelEnvironment = preload("res://level/level_environment.gd")
const Outline = preload("res://level/bodies/outline.gd")

var _look := Node2D.new()
var _parents: Array[Node] = [] # of the bodies


func _init(char_name: String, parents: Array[Node]) -> void:
	super(char_name)
	_parents = parents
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


# The bodies are all there is of a stage here, and no line marks a ground
func show_stage(on: bool) -> void:
	_look.visible = on
	_ground.visible = false


func _draw_level() -> void:
	for parent in _parents:
		for body: Node2D in parent.get_children():
			for polygon in Outline.of(body):
				_look.draw_colored_polygon(polygon, body.get_meta("color"))


# A plain body is drawn as a body; what its stand-in is shown as is nobody's to see
func _draw_item(item: DrawOrder.Item) -> void:
	if item.explod != null or item.entity.char_data.name != "stand_in":
		super(item)
