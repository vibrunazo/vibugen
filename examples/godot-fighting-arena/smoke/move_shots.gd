# The screenshots of Bola's moves with a projectile, written for vibugen, for smoke/capture.sh <folder> moves [ticks]: the fight of
# probe 79's run a (oracle/probes/p79-bola-projectiles.md), the same seed, stage, power and keys, so that a tick here is that tick of its
# trace: 3000, the beam, from tick 330, 3010 from tick 600, 1600 from tick 838. Each tick named is held for HOLD frames, from frame START on.
# The stage's colour is left as it is in a flash, as IKEMEN GO leaves this stage's, which is no picture but what it clears the screen with.
extends Node2D

const SEED := 4147
const START := 30 # the capture is late with its first picture
const HOLD := 10
const U := 1
const D := 2
const R := 8
const A := 1 << 4
const B := 1 << 5
const X := 1 << 7
const Y := 1 << 8
const KEYS := {330: R | X | Y, 600: R | A | B, 820: U, 821: U, 822: U, 838: D | B}
const TICKS := [370, 389, 639, 862]

var _arena
var _ticks: Array = []
var _frames := 0


func _ready() -> void:
	for a in OS.get_cmdline_user_args():
		if a.is_valid_int():
			_ticks.append(int(a))
	if _ticks.is_empty():
		_ticks = TICKS.duplicate()
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = SEED
	_arena.script_input = func(_t: int) -> int: return KEYS.get(_arena.world.ticks + 1, 0)
	add_child(_arena)
	_arena.set_physics_process(false)
	for e in _arena.world.players:
		e.power = 3000


func _physics_process(_delta: float) -> void:
	if _frames >= START and _frames % HOLD == 0 and not _ticks.is_empty():
		var to: int = _ticks.pop_front()
		while _arena.world.ticks < to:
			_arena._physics_process(0.0)
		_arena._view._fill.color = _arena._view.FILL
		_say()
	_frames += 1


# What is drawn of player 1 and of its projectiles
func _say() -> void:
	var w = _arena.world
	var p1 = w.players[0]
	print("SHOT tick %d: P1 state %d at %s, P2 state %d at %s life %d" % [w.ticks, p1.state_no, p1.pos, w.players[1].state_no, w.players[1].pos, w.players[1].life])
	for p in w.projectiles:
		for s: Sprite2D in _arena._view.sprites_of(p):
			print("  projectile %d: at %s, scale %s, picture %s, axis %s, index %d, P1's %d" % [p.id, s.position, s.scale, s.region_rect.size, -s.offset,
				s.get_index(), _arena._view.sprites_of(p1)[0].get_index()])
