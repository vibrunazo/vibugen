# The on-screen display's screenshots, written for vibugen: the arena with player 1's keys and both players' life
# scripted, as a character's LifeAdd would change it, for smoke/capture.sh <folder> display. No attack is thrown.
extends Node2D

const SEED := 1220211399 # the smoke test's (smoke.gd)
const HELD_R := 8
# By tick of round 1's fight: [player, life added]
const BLOWS := {60: [[1, -180.0]], 100: [[0, -260.0]], 130: [[0, -120.0], [1, -240.0]], 200: [[1, -2000.0]]}

var _arena
var _struck := {}


func _ready() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = SEED
	_arena.script_input = _script
	add_child(_arena)


func _script(t: int) -> int:
	if _arena.world.round_no == 1 and BLOWS.has(t) and not _struck.has(t):
		_struck[t] = true
		for b: Array in BLOWS[t]:
			_arena.world.players[b[0]].life_add(b[1], true, true)
			_arena.world.players[1 - b[0]].power_add(roundi(-2 * b[1]))
	return HELD_R if t < 20 else 0 # not up to player 2: that is Bola's throw, which stops by name
