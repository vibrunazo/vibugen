# The screenshots of Bola's moves with a projectile or a helper, written for vibugen, for smoke/capture.sh <folder> moves [fight] [ticks]: a fight of
# the probes (oracle/probes), the same seed, stage, power and keys, so that a tick here is that tick of its trace. 79a: 3000, the beam, from tick
# 330, 3010 from 600, 1600 from 838. 79b: 1210 from 1204. 81a: 3200 from 330 and 480. 81b: 3200 by both on 330, 1200 from 500 and 520. 83a: 3020 from 330.
# Each tick named is held for HOLD frames, from frame START on.
# The stage's colour takes AllPalFX alone, no BGPalFX and no darkness, as IKEMEN GO does with this stage's, which is no picture but what it clears
# the screen with (System.draw, system.go 3657-3667; FillRect, render.go 958).
extends Node2D

const START := 30 # the capture is late with its first picture
const HOLD := 10
const BITS := "UDLRabcxyz" # the held bits in their order, as the probes' .input files write them
const FIGHTS := { # its seed, and the lines of its .input file
	"79a": [4147, ["330 p1 Rxy", "600 p1 Rab", "820-822 p1 U", "838 p1 Db", "1000 p2 Lxy"]],
	"79b": [4147, ["326-400 p2 R", "330 p1 Rab", "600-660 p2 R", "600-602 p1 U", "618 p1 Db", "850 p2 Lxy", "850-945 p1 L", "1200-1240 p2 R", "1204 p1 Lxy"]],
	"81a": [8101, ["330 p1 ab", "480 p1 ab"]],
	"81b": [8102, ["330 p1 ab", "330 p2 ab", "500 p1 xa", "501-515 p1 RU", "520 p1 xa", "521-535 p1 LD"]],
	"83a": [8301, ["320-335 p1 D", "330 p1 Dab"]],
}

var _arena
var _ticks: Array = []
var _frames := 0
var _keys := [{}, {}]


func _ready() -> void:
	var fight := "79a"
	for a in OS.get_cmdline_user_args():
		if a.is_valid_int():
			_ticks.append(int(a))
		elif FIGHTS.has(a):
			fight = a
	for line: String in FIGHTS[fight][1]:
		var part := line.split(" ")
		var span := part[0].split("-")
		var keys: Dictionary = _keys[int(part[1].right(1)) - 1]
		for t in range(int(span[0]), int(span[-1]) + 1):
			for k in part[2]:
				keys[t] = keys.get(t, 0) | 1 << BITS.find(k)
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.first_seed = FIGHTS[fight][0]
	_arena.script_input = func(_t: int) -> int: return _keys[0].get(_arena.world.ticks, 0)
	_arena.script_input_2 = func(_t: int) -> int: return _keys[1].get(_arena.world.ticks, 0)
	add_child(_arena)
	_arena.set_physics_process(false)
	for e in _arena.world.players:
		e.power = 3000


func _physics_process(_delta: float) -> void:
	if _frames >= START and _frames % HOLD == 0 and not _ticks.is_empty():
		var to: int = _ticks.pop_front()
		while _arena.world.ticks <= to: # a trace calls its first tick 0, after which the world has counted 1
			_arena._physics_process(0.0)
		_arena._view._fill.color = _arena._view.stage_color(_arena._view.FILL, null, 1.0)
		_say()
	_frames += 1


# What is drawn of the players, their helpers and their projectiles
func _say() -> void:
	var w = _arena.world
	for e in w.run_order:
		var s = _arena._view.sprites_of(e)[0]
		print("SHOT tick %d: %d of P%d state %d at %s life %d, scale %s, picture %s, index %d" % [w.ticks - 1, e.id, e.player_no + 1, e.state_no, e.pos, e.life,
			s.scale, s.region_rect.size, s.get_index()])
	for p in w.projectiles:
		for s: Sprite2D in _arena._view.sprites_of(p):
			print("  projectile %d: at %s, scale %s, picture %s, axis %s, index %d" % [p.id, s.position, s.scale, s.region_rect.size, -s.offset, s.get_index()])
