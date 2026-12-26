# The move stick of the touch controls. It stands wherever the thumb lands, and rests in its corner while nobody touches it.
extends Control

const REACH := 80.0 # the farthest the knob goes from the middle
const DEAD_ZONE := 0.25 # the share of it that does nothing
const KNOB := 36.0
const BASE := Color(0.08, 0.07, 0.12, 0.4)
const OUTLINE := Color(0.83, 0.69, 0.37, 0.7)

## Where it points: no longer than 1, zero in the dead zone.
var direction := Vector2.ZERO

var _held := false
var _origin := Vector2.ZERO
var _knob := Vector2.ZERO


## Puts the stick under a thumb at a point on the screen.
func grab(point: Vector2) -> void:
	_held = true
	_origin = point - global_position
	pull(point)


## Follows the thumb. One that goes past the reach drags the stick along, so that turning back answers at once.
func pull(point: Vector2) -> void:
	_knob = point - global_position - _origin
	if _knob.length() > REACH:
		_origin += _knob - _knob.limit_length(REACH)
		_knob = _knob.limit_length(REACH)
	direction = _knob / REACH if _knob.length() > REACH * DEAD_ZONE else Vector2.ZERO
	queue_redraw()


func release() -> void:
	_held = false
	_knob = Vector2.ZERO
	direction = Vector2.ZERO
	queue_redraw()


func _draw() -> void:
	var middle := _origin if _held else size / 2.0
	draw_circle(middle, REACH, BASE, true, -1.0, true)
	draw_arc(middle, REACH, 0.0, TAU, 48, OUTLINE, 3.0, true)
	draw_circle(middle + _knob, KNOB, OUTLINE, true, -1.0, true)
