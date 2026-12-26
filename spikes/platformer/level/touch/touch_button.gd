# An on-screen button of the touch controls: round when it is as wide as high, else a pill. TouchControls gives it its touches.
extends Control

const FILL := Color(0.08, 0.07, 0.12, 0.5)
const HELD := Color(0.83, 0.69, 0.37, 0.55)
const OUTLINE := Color(0.83, 0.69, 0.37, 0.8)

var label := "":
	set(value):
		label = value
		queue_redraw()
var label_size := 26
## Pixels around the button that still belong to it. Where several reach, the nearest gets the touch.
var reach := 60.0
## What it holds in the character's keys (CommandList), 0 for none.
var keys := 0
## Called when it is pressed, if it is no key.
var pressed := Callable()
## How many fingers are on it.
var fingers := 0:
	set(value):
		fingers = value
		queue_redraw()


## Pixels from its edge to a point on the screen, below 0 inside.
func miss(point: Vector2) -> float:
	var r := size.y / 2.0
	var from := get_global_rect().get_center()
	var straight := size.x / 2.0 - r
	from.x += clampf(point.x - from.x, -straight, straight)
	return from.distance_to(point) - r


func _draw() -> void:
	var box := StyleBoxFlat.new()
	box.bg_color = HELD if fingers > 0 else FILL
	box.border_color = OUTLINE
	box.set_border_width_all(3)
	box.set_corner_radius_all(int(size.y / 2.0))
	box.corner_detail = 16
	draw_style_box(box, Rect2(Vector2.ZERO, size))
	var font := get_theme_default_font()
	var wide := font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, label_size).x
	draw_string(font, Vector2((size.x - wide) / 2.0, (size.y + font.get_ascent(label_size) - font.get_descent(label_size)) / 2.0), label,
		HORIZONTAL_ALIGNMENT_LEFT, -1, label_size)
