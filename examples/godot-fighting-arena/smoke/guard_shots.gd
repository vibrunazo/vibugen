# The guard's screenshots, written for vibugen, for smoke/capture.sh <folder> guard: player 1 throws a strong punch
# (state 210) at a player 2 that guards standing, then a strong low kick (440) at one that guards crouching.
extends Node2D

const SEED := 1220211399 # the smoke test's (smoke.gd)
const DOWN := 2
const B := 1 << 5
const Y := 1 << 8
const AWAY := 40.0 # from player 2, as in smoke/attacks.gd

var _arena


func _ready() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = SEED
	_arena.script_input = _script
	_arena.guard_mode = _arena.Guard.STANDING
	add_child(_arena)


func _script(t: int) -> int:
	if t == 1 or t == 90:
		_arena.world.players[0].set_pos_x(_arena.world.players[1].pos.x - AWAY, true)
	if t == 90:
		_arena.guard_mode = _arena.Guard.CROUCHING
	if t in [5, 6]:
		return Y
	if t >= 105 and t < 140:
		return DOWN | (B if t in [120, 121] else 0)
	return 0
