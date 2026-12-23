# The arena's smoke test, written for vibugen, run by smoke/smoke.sh through the kit's scratch runner: the main scene
# loads, runs its round's intro, then 120 ticks of the fight with player 1's keys scripted: walk forward 30, crouch
# 20, nothing 10, jump straight up (up for 5, then nothing for 35), walk back 20. It passes when nothing halted, no
# script error was logged (the runner's --strict), the pinned seed's intro did not stop, and player 1 entered walk
# (20), crouch (11), jump start (40) and the air (50) and its x moved. It prints "SMOKE ..." with what it saw and
# quits 0, or 1 when a check failed.
extends SceneTree

const Quiet = preload("res://smoke/quiet.gd")
const HELD_U := 1
const HELD_D := 2
const HELD_L := 4
const HELD_R := 8
const SEED := 1220211399 # a seed whose intro picks state 191, not 192, which stops (a Helper)
const LIMIT := 900 # ticks the whole run may take, intro included

var _arena
var _ticks := 0
var _start_x := 0.0
var _started := false
var _done := false


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.script_input = _keys
	_arena.first_seed = SEED
	root.add_child(_arena)


func _keys(t: int) -> int:
	if t < 30:
		return HELD_R
	if t < 50:
		return HELD_D
	if t < 60:
		return 0
	if t < 65:
		return HELD_U
	if t < 100:
		return 0
	return HELD_L


func _physics_process(_delta: float) -> bool:
	if _done:
		return false
	_ticks += 1
	if not _started and _arena.fight_ticks > 0:
		_started = true
		_start_x = _arena.world.players[0].pos.x
	if _arena.fight_ticks < 120 and _ticks < LIMIT and _arena.halts.is_empty():
		return false
	var p1: Dictionary = _arena.states_seen[0]
	var moved: float = absf(_arena.world.players[0].pos.x - _start_x)
	var fails := PackedStringArray()
	if not _arena.halts.is_empty():
		fails.append("halted: " + _arena.halts[0])
	if _arena.intro_restarts > 0:
		fails.append("the intro stopped %d times with the pinned seed" % _arena.intro_restarts)
	if _arena.fight_ticks < 120:
		fails.append("only %d fight ticks in %d" % [_arena.fight_ticks, _ticks])
	for st in [20, 11, 40, 50]:
		if not p1.has(st):
			fails.append("P1 never entered state %d" % st)
	if moved < 1.0:
		fails.append("P1 did not move")
	var seen := p1.keys()
	seen.sort()
	print("SMOKE seed=%d restarts=%d ticks=%d fight=%d p1_states=%s moved=%.1f %s" % [_arena.seed_now, _arena.intro_restarts, _ticks, _arena.fight_ticks, str(seen), moved,
		"PASS" if fails.is_empty() else "FAIL: " + "; ".join(fails)])
	_done = true
	_finish(0 if fails.is_empty() else 1)
	return false


# Ends the run, once the sounds have gone; the callback that called it goes on returning false until then
func _finish(code: int) -> void:
	await Quiet.silence(self, _arena)
	quit(code)
