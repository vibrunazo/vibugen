# Every attack of Bola's that a key can reach, thrown once in the arena, written for vibugen, run by smoke/smoke.sh
# through the kit's scratch runner. Each HitDef of the states 200 to 640 and of the specials 1000, 1100 and 1220 has a
# case: a new round, player 1 put at a distance from player 2 (who stands still), the keys of its command, and what is
# expected of it: that it lands and its own spark shows, or the reason it stops by name. The jumping punches 600 and
# 610 never land on a standing opponent (measured in this runtime only): 600's boxes come down to the head only in the
# last tick of the jump, and reach it from 52 or nearer, where the players push each other 55 apart. For the two, player 2
# is held in the air. In 220 and 250 the controller Offset moves the picture back as the player moves forward: the arena
# must draw it there. It prints one ATTACK line for each case and "ATTACKS ..." at the end, and quits 0, or 1 when a case
# went otherwise.
extends SceneTree

const SEED := 1220211399 # the smoke test's (smoke.gd)
const LIMIT := 900 # ticks for the round's intro
const TICKS := 90 # ticks an attack is watched for
const U := 1
const D := 2
const L := 4
const R := 8
const A := 1 << 4
const B := 1 << 5
const X := 1 << 7
const Y := 1 << 8
const HELD_UP := -60.0
const ON_GROUND := 0.0 # not held
# state, HitDef's line, keys as [from, to, bits] in ticks of the fight, distance to player 2, the spark expected or the
# reason of the stop, the tick player 1 is put at that distance (0: at once; in a jump, later), player 2's height, and
# which of the attack's hits is this HitDef's
const CASES := [
	[200, "normal.sts:110", [[5, 7, X]], 40, 0, 0],
	[210, "normal.sts:269", [[5, 7, Y]], 40, 0, 0],
	[220, "normal.sts:396", [[4, 7, R], [7, 9, R | Y]], 75, 1, 0],
	[220, "normal.sts:416", [[4, 7, R], [7, 9, R | Y]], 75, 1, 0, ON_GROUND, 2],
	[230, "normal.sts:456", [[5, 7, A]], 40, 0, 0],
	[240, "normal.sts:516", [[5, 7, B]], 40, 0, 0],
	[250, "normal.sts:619", [[4, 7, R], [7, 9, R | B]], 75, 1, 0],
	[250, "normal.sts:639", [[4, 7, R], [7, 9, R | B]], 75, 1, 0, ON_GROUND, 2],
	[400, "normal.sts:697", [[5, 40, D], [20, 22, D | X]], 40, 0, 0],
	[410, "normal.sts:746", [[5, 40, D], [20, 22, D | Y]], 40, 2, 0],
	[430, "normal.sts:805", [[5, 40, D], [20, 22, D | A]], 40, 0, 0],
	[440, "normal.sts:856", [[5, 40, D], [20, 22, D | B]], 40, 1, 0],
	[600, "normal.sts:945", [[5, 10, U], [16, 18, X]], 40, 0, 0, HELD_UP],
	[610, "normal.sts:999", [[5, 10, U], [16, 18, Y]], 40, 1, 0, HELD_UP],
	[630, "normal.sts:1063", [[5, 10, U], [16, 18, A]], 40, 0, 0],
	[640, "normal.sts:1116", [[5, 10, U], [16, 18, B]], 40, 1, 0],
	[1000, "especial.sts:32", [[5, 8, D], [8, 11, D | R], [11, 14, R], [14, 16, X]], 75, 2, 0],
	[1100, "especial.sts:120", [[5, 8, D], [8, 11, D | L], [11, 14, L], [14, 16, A]], 40, 2, 0],
	[1100, "especial.sts:152", [[5, 10, U], [18, 21, D], [21, 24, D | L], [24, 27, L], [27, 29, A]], 0, 2, 17],
	[1220, "especial.sts:616", [[5, 8, D], [8, 11, D | R], [11, 14, R], [14, 16, A]], 75, 2, 0],
]

var _arena
var _case: Array
var _done := false


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.script_input = _keys
	_arena.first_seed = SEED
	root.add_child(_arena)


func _keys(t: int) -> int:
	var held := 0
	for k: Array in _case[2]:
		if t >= k[0] and t < k[1]:
			held = k[2]
	return held


# All cases in the first frame: the arena's own tick is called here, not by the engine, so nothing waits for 60 Hz.
func _process(_delta: float) -> bool:
	if _done:
		return true
	_done = true
	_arena.set_physics_process(false)
	var bad := 0
	for c: Array in CASES:
		_case = c
		bad += int(not _throw())
	print("ATTACKS %d cases, %d not as expected: %s" % [CASES.size(), bad, "PASS" if bad == 0 else "FAIL"])
	quit(1 if bad > 0 else 0)
	return true


func _throw() -> bool:
	_arena.halts.clear()
	_arena._halt_wait = 0 # the case before may have ended in a stop, which starts a new round after a while
	_arena.intro_restarts = 0
	_arena.states_seen = [{}, {}]
	_arena._new_world()
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	var ticks := 0
	while _arena.fight_ticks == 0 and ticks < LIMIT:
		_arena._physics_process(0.0)
		ticks += 1
	var life: int = p2.life
	var hits := [] # the tick of each fall of player 2's life
	var which: int = _case[7] if _case.size() > 7 else 1
	var sparks := [] # each spark made, in order
	var shown_for := {} # the ticks a sprite showed for it
	var most := 0
	var slid := 0.0 # the furthest the Offset has moved the picture
	var drawn := true
	while _arena.fight_ticks < TICKS and _arena.halts.is_empty():
		if _arena.fight_ticks == maxi(_case[5], 1):
			p1.set_pos_x(p2.pos.x - _case[3], true)
		if _case.size() > 6 and _case[6] != ON_GROUND and hits.is_empty():
			p2.set_pos_y(_case[6])
		var before: int = p2.life
		_arena._physics_process(0.0)
		if p2.life < before:
			hits.append(_arena.fight_ticks)
		if p1.offset != Vector2.ZERO:
			slid = maxf(slid, absf(p1.offset.x))
			drawn = drawn and _offset_drawn(p1)
		var shown := 0
		for s: Sprite2D in _arena._spark_layer.get_children():
			shown += int(s.visible)
		most = maxi(most, shown)
		for i in mini(shown, p1.explods.size()):
			if p1.explods[i] not in sparks:
				sparks.append(p1.explods[i])
			shown_for[p1.explods[i]] = shown_for.get(p1.explods[i], 0) + 1
	var entered: bool = _arena.states_seen[0].has(_case[0])
	var stop: String = "" if _arena.halts.is_empty() else _arena.halts[0]
	var ok := false
	if _case[4] is String:
		ok = stop.contains(_case[4])
	else:
		ok = entered and stop == "" and hits.size() >= which and sparks.size() >= which and \
			sparks[which - 1].anim_no == _case[4]
	ok = ok and drawn and (slid > 0.0) == (_case[0] in [220, 250])
	print("ATTACK %d %s hit %d entered=%s landed=%s life=%d->%d sparks=%s at_once=%d slid=%.0f%s stop=[%s] %s" % [_case[0],
		_case[1], which, entered, str(hits), life, p2.life,
		str(sparks.map(func(s): return "%d: %d ticks" % [s.anim_no, shown_for[s]])), most, slid,
		"" if drawn else " NOT DRAWN", stop, "ok" if ok else "NOT AS EXPECTED"])
	return ok


# Whether the arena's picture of an entity stands its offset away from where it would with none.
func _offset_drawn(e) -> bool:
	var nodes: Array = _arena._sprites[e.player_no]
	if nodes.is_empty() or not nodes[0].visible:
		return true
	var at: Vector2 = nodes[0].position
	var own: Vector2 = e.offset
	e.offset = Vector2.ZERO
	_arena._place_entity(e, nodes, _arena._view())
	var moved: Vector2 = (at - nodes[0].position) / _arena._view()[2]
	e.offset = own
	_arena._place_entity(e, nodes, _arena._view())
	return moved.distance_to(own / e.local_scale) < 0.01
