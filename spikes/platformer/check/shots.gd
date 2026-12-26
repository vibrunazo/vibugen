# The level's screenshots, for check/capture.sh: the hero is put on a place at a tick, with its keys from then on.
extends Node2D

const R := 8
const L := 4
const U := 1
const X := 1 << 7
const STOPS := {1: [Vector2(0, 0), 0], 40: [Vector2(155, -61), X], 80: [Vector2(318, -121), R], 140: [Vector2(-150, -7), L],
	200: [Vector2(425, 0), U], 260: [Vector2(515, 0), 0], 262: [Vector2(515, 0), U],
	340: [Vector2(-130, 0), R], 460: [Vector2(340, 0), R], 580: [Vector2(590, -21), R]} # up to each of the enemies, and into the throw

var _level
var _keys := 0


func _ready() -> void:
	_level = load("res://level/level.tscn").instantiate()
	_level.script_input = _script
	add_child(_level)


func _script(t: int) -> int:
	if STOPS.has(t):
		_level.environment.put(_level.hero, STOPS[t][0])
		_keys = STOPS[t][1]
	return _keys
