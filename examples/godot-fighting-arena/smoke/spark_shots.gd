# The sparks' screenshots, written for vibugen, for smoke/capture.sh <folder> sparks: player 1 hits player 2 with a
# strong punch (state 210) from the left, then goes past and hits again from the right, where the spark is mirrored.
extends Node2D

const SEED := 1220211399 # the smoke test's (smoke.gd)
const Y := 1 << 8
const AWAY := 40.0 # from player 2, as in smoke/attacks.gd

var _arena


func _ready() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = SEED
	_arena.script_input = _script
	add_child(_arena)


func _script(t: int) -> int:
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	if t == 1:
		p1.set_pos_x(p2.pos.x - AWAY, true)
	elif t == 90:
		p1.set_pos_x(p2.pos.x + AWAY, true)
	return Y if t in [5, 6, 120, 121] else 0
