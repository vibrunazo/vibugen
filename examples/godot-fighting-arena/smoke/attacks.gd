# Every attack of Bola's that a key can reach, thrown in the arena at a player 2 that stands still, guards standing
# and guards crouching, written for vibugen, run by smoke/smoke.sh through the kit's scratch runner. Each HitDef of
# the states 200 to 640 and of the specials 1000, 1100 and 1220 has a case: a new round, player 1 put at a distance
# from player 2 (who stands still), the keys of its command, and what is expected of it: that it lands and its own
# spark shows, or the reason it stops by name. The jumping punches 600 and 610 never land on a standing opponent
# (measured in this runtime only): 600's boxes come down to the head only in the last tick of the jump, and reach it
# from 52 or nearer, where the players push each other 55 apart. For the two, player 2 is held in the air. In 220 and
# 250 the controller Offset moves the picture back as the player moves forward: the arena must draw it there, and
# player 2 a unit back on every other tick of its shake. A guard stops an attack or not by its guardflag (THROUGH),
# and a guarded one shows the guard's spark. Each contact makes one common sound, which a player must start: the
# guard's, or the hit's (SOUNDS); Bola's own voice comes with each attack (VOICES); and a long sound of player 2's, put
# there before the attack, ends with the first hit that is not guarded, and only then. It prints one ATTACK line for
# each case and "ATTACKS ..." at the end, and quits 0, or 1 when a case went otherwise.
# Then Bola's throw, made by walking into player 2, which no guard stops, and what he can do while he holds (THROWS):
# each state of both players on its tick from the throw's hit, the life, the sounds, and the picture of the one held:
# Bola's action for it, behind the thrower. One THROW line for each.
extends SceneTree

const Quiet = preload("res://smoke/quiet.gd")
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
const DUST := 120 # the common action of MakeDust, which 440 makes before it hits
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

# The attacks a guard does not stop, by the arena's guard mode, each as state, or state and hit: from their guardflags in
# normal.sts and especial.sts. The low kicks and the low punch of 400, 430 and 440 pass a standing guard; the second hit
# of 220 and the jumping attacks a crouching one
const THROUGH := {1: [400, 430, 440], 2: [[220, 2], 600, 610, 630, 640]}
# Bola's boxes (bola.air) are 81 high when he stands and 38 when he guards crouching or in the air, so against a guard:
# the light punch, whose box ends 46 above the ground, passes over the crouching one; player 2 is held higher for the
# jumping punches; and the other attacks of a jump come later in it, on the way down to a crouching player 2
const PASSES_OVER := {2: [200]}
const GUARD_LOWER := 55.0
const LATER_WHEN_CROUCHING := {"normal.sts:1063": 37, "normal.sts:1116": 37, "especial.sts:152": 26}
# The sparks a guarded attack may show: the fireball punch (1000) names 40 on every third tick and 200 on the others
const GUARD_SPARKS := {1000: [40, 200]}
# The sound of each HitDef's hit and its pitch, from normal.sts and especial.sts: the PlaySnd of the same state that
# waits for MoveHit, or the HitDef's own hitsound (the specials: 5,2 and var(30), 0 for the weak ones thrown here)
const SOUNDS := {
	"normal.sts:110": ["hit_light", 1.0], "normal.sts:269": ["hit_light", 0.9], "normal.sts:396": ["hit_hard", 1.0],
	"normal.sts:416": ["hit_medium", 1.0], "normal.sts:456": ["hit_medium", 1.0], "normal.sts:516": ["hit_medium", 0.9],
	"normal.sts:619": ["hit_hard", 1.0], "normal.sts:639": ["hit_medium", 1.0], "normal.sts:697": ["hit_light", 1.0],
	"normal.sts:746": ["hit_heavy", 1.0], "normal.sts:805": ["hit_medium", 1.0], "normal.sts:856": ["hit_hard", 1.0],
	"normal.sts:945": ["hit_light", 1.0], "normal.sts:999": ["hit_heavy", 1.0], "normal.sts:1063": ["hit_medium", 1.0],
	"normal.sts:1116": ["hit_heavy", 1.0], "especial.sts:32": ["hit_hard", 1.0], "especial.sts:120": ["hit_hard", 1.0],
	"especial.sts:152": ["hit_hard", 1.0], "especial.sts:616": ["hit_hard", 1.0],
}
# Bola's throw: the name, the buttons pressed while he holds as [tick, bits], player 1's and player 2's states, each with its
# tick from the throw's hit ("/t": a state of the thrower's), player 2's life at the end, and player 1's sounds with
# their ticks and pitches. All from IKEMEN GO's trace of the same throws (oracle/probes/p65-bola-throw.md). Player 2's end with
# its first state of its own: before the hit and after that it steps back or crouches as its guard mode has it
const THROWS := [
	["held to the end", [], "800:-4 810:0 801:52 0:64", "820/t:0 0:51", 1000, [["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0]]],
	["x", [[20, X]], "800:-4 810:0 811:20 810:23 801:75 0:87", "820/t:0 0:74", 985,
		[["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0], ["hit_hard", 23, 1.5]]],
	# with 1000 power these two are supers (oracle/probes/p68-bola-supers.md, run b), whose effects the build leaves out and
	# says so (build/main.go's superEffects). The sounds are those up to the tick the other is free
	["x and y with a bar", [[20, X | Y]], "800:-4 810:0 814:20 816:97 819:131 52:165 0:180", "820/t:0 822/t:61 5050:130", 953,
		[["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0], ["super", 20, 1.0], ["hit_slam", 61, 0.9], ["own 7_0", 91, 2.0]], "state 814"],
	["a and b with a bar", [[20, A | B]], "800:-4 810:0 815:20 819:318 52:352 0:367", "820/t:0 823/t:61 5110:312", 852,
		[["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0], ["super", 20, 1.0], ["hit_slam", 61, 0.9], ["own 7_0", 91, 2.0]], "state 815"],
	["y", [[20, Y]], "800:-4 810:0 812:20 810:29 801:44 0:56", "820/t:0 5000:29", 950,
		[["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0], ["hit_heavy", 29, 1.0]]],
	["b", [[20, B]], "800:-4 810:0 813:20 810:29 801:44 0:56", "820/t:0 5000:29", 950,
		[["own 0_2", 0, 1.0], ["own 7_0", 13, 0.0], ["hit_heavy", 29, 1.0]]],
]
const THROW_FROM := 75.0 # the distance the walk starts at
const THROW_TICKS := 130
const SUPER_TICKS := 450
const SUPER_DARK := 32 # the ticks of 814's and 815's SuperPause
const HELD_ACTIONS := {820: 0, 821: 10, 822: 20, 823: 10} # bola.air's actions of the one held, each with its sprite of group 5010
const COMMON_SOUNDS := "res://effects/sounds/"
# Bola's own voice in each attack, its pitch (0: not checked, fvar(9)), its level and whether a hit on him ends it:
# state -3's grunt on the second tick of a normal attack, which is on channel 0, and the specials' own, in
# especial.sts. 1220's has volume = 50, which is 109 of 100 to IKEMEN GO: the hit's sound after it must be at 100 again
const OWN_SOUNDS := "res://chars/bola/sounds/"
const VOICES := {1000: ["0_0", 1.0, 1.0, false], 1100: ["7_1", 1.1, 1.0, false], 1220: ["0_1", 1.4, 279.0 / 256.0, false]}
const GRUNT := ["7_0", 0.0, 1.0, true]
# The fireball punch hits on every tick while it is out, which move_contact_time shows as one contact: its hits are
# counted by the life each takes, 2, or 1 when guarded
const EVERY_TICK := 1000
const LONG_CHANNEL := 9 # Bola uses 0 and 1

var _arena
var _heard: Array = [] # each sound player 1 asked for in the case: its file, pitch, level, whether a hit ends it and whether it started
var _case: Array
var _done := false


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.script_input = _keys
	_arena.first_seed = SEED
	root.add_child(_arena)


func _hear(ev: Array, player: AudioStreamPlayer) -> void:
	if ev[0] == _arena.world.players[0].id and _arena.fight_ticks > 0:
		_heard.append(["none, asked for %s%d,%d" % [ev[1], ev[2], ev[3]], 0.0, 0.0, false, false] if player == null else
			[player.stream.resource_path, player.pitch_scale, db_to_linear(player.volume_db), ev[7], player.playing])


func _keys(t: int) -> int:
	var held := 0
	for k: Array in _case[2]:
		var late := 0
		if _arena.guard_mode == _arena.Guard.CROUCHING and k[2] != U:
			late = LATER_WHEN_CROUCHING.get(_case[1], 0)
		if t >= k[0] + late and t < k[1] + late:
			held = k[2]
	return held


# All cases in the first frame: the arena's own tick is called here, not by the engine, so nothing waits for 60 Hz.
func _process(_delta: float) -> bool:
	if _done:
		return false
	_done = true
	_arena.set_physics_process(false)
	_arena._sounds.asked.connect(_hear)
	var bad := 0
	for mode: int in _arena.Guard.size():
		_arena.guard_mode = mode
		var bad_before := bad
		for c: Array in CASES:
			_case = c
			bad += int(not _throw(mode))
		for c: Array in THROWS:
			bad += int(not _grab(c))
		print("ATTACKS, player 2 %s: %d cases, %d not as expected" % [_arena.GUARD_NAMES[mode],
			CASES.size() + THROWS.size(), bad - bad_before])
	bad += int(not _order_right()) + int(not _sparks_order_right())
	print("ATTACKS %d cases, %d not as expected: %s" % [(CASES.size() + THROWS.size()) * _arena.Guard.size() + 2, bad,
		"PASS" if bad == 0 else "FAIL"])
	_finish(1 if bad > 0 else 0)
	return false


# Ends the run, once the sounds have gone; the callback that called it goes on returning false until then
func _finish(code: int) -> void:
	await Quiet.silence(self, _arena)
	quit(code)


# A new round, run to the fight's start.
func _new_round() -> void:
	_arena.halts.clear()
	_arena._halt_wait = 0 # the case before may have ended in a stop, which starts a new round after a while
	_arena.intro_restarts = 0
	_arena.states_seen = [{}, {}]
	_arena._new_world()
	var ticks := 0
	while _arena.fight_ticks == 0 and ticks < LIMIT:
		_arena._physics_process(0.0)
		ticks += 1


# Bola's throw and what he does while he holds.
func _grab(c: Array) -> bool:
	_case = [800, "", [[5, 40, R]]] # forward, until the throw: _keys
	_new_round()
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	p1.set_pos_x(p2.pos.x - THROW_FROM, true)
	if c.size() > 6:
		p1.power = 1000
	var noted: bool = c.size() < 7 # a super's effects left out, said on screen
	var end: int = SUPER_TICKS if c.size() > 6 else THROW_TICKS
	var dark := 0 # ticks player 2 was drawn darker, and player 1 not
	_arena._note_text = ""
	_heard.clear()
	var hit := -1 # the tick of the throw's hit
	var states := [[], []]
	var last := [p1.state_no, p2.state_no]
	var sounds := []
	var pictures := {} # the actions of the one held that were shown, and right
	var wrong := 0 # ticks in the hold with another picture, or before the thrower's
	while _arena.fight_ticks < end and _arena.halts.is_empty():
		_arena._physics_process(0.0)
		var now: int = _arena.fight_ticks
		noted = noted or _arena._note_text.contains(c[6])
		for e in [p1, p2]:
			var theirs := "/t" if e.state_owner != e.char_data else ""
			if e.state_no != last[e.player_no]:
				states[e.player_no].append([str(e.state_no) + theirs, now])
				last[e.player_no] = e.state_no
		if hit < 0 and p1.state_no == 810:
			hit = now
			_case[2] = c[1].map(func(k: Array) -> Array: return [hit + k[0] - 1, hit + k[0], k[1]])
		for s: Array in _heard:
			sounds.append([s, now])
		_heard.clear()
		dark += int(_drawn_at(p2) < _drawn_at(p1))
		if hit >= 0 and now > hit and p2.state_no == 820 and p2.state_owner != p2.char_data:
			if _held_drawn(p1, p2):
				pictures[p2.anim_no] = true
			else:
				wrong += 1
	var got := states.map(func(l: Array) -> String: return " ".join(l.map(func(s: Array) -> String: return "%s:%d" % [s[0], s[1] - hit])))
	var held: Array = states[1].filter(func(s: Array) -> bool: return hit >= 0 and s[1] >= hit)
	var free: int = held.find_custom(func(s: Array) -> bool: return not s[0].ends_with("/t"))
	got[1] = " ".join(held.slice(0, free + 1 if free >= 0 else held.size()).map(func(s: Array) -> String: return "%s:%d" % [s[0], s[1] - hit]))
	got[0] = got[0].trim_prefix("20:%d " % (states[0][0][1] - hit if not states[0].is_empty() else 0)) # the walk
	if c.size() > 6 and free >= 0:
		sounds = sounds.filter(func(s: Array) -> bool: return s[1] < held[free][1])
	var sounds_ok: bool = sounds.size() == c[5].size()
	for i in mini(sounds.size(), c[5].size()):
		var w: Array = c[5][i]
		var own: bool = w[0].begins_with("own ")
		sounds_ok = sounds_ok and sounds[i][1] - hit == w[1] and _is_sound(sounds[i][0], OWN_SOUNDS if own else COMMON_SOUNDS,
			[w[0].trim_prefix("own "), w[2], 1.0, w[0] == "own 7_0" and w[2] == 0.0]) # state -3's grunt is on channel 0
	var ok: bool = noted and got == [c[2], c[3]] and p2.life == c[4] and sounds_ok and wrong == 0 and pictures.keys() == [820] and \
		dark == (SUPER_DARK if c.size() > 6 else 0) and \
		_arena.halts.is_empty()
	print("THROW %s%s: P1 [%s] P2 [%s] life=%d held pictures=%s%s darker=%d sounds=%s%s stop=[%s] %s" % [c[0], "" if noted else " (its note not shown)", got[0], got[1], p2.life,
		str(pictures.keys()), "" if wrong == 0 else " WRONG on %d ticks" % wrong, dark,
		str(sounds.map(func(s): return "%s pitch %.2f at %d" % [s[0][0].get_file(), s[0][1], s[1] - hit])), "" if sounds_ok else " WRONG",
		"" if _arena.halts.is_empty() else _arena.halts[0], "ok" if ok else "NOT AS EXPECTED"])
	return ok


# Whether the player of the higher sprite priority is drawn in front, and of two alike the one whose turn comes first.
func _order_right() -> bool:
	var turns: Array = _arena.world.run_order
	var ok := true
	for c: Array in [[1, 0, 0], [0, 1, 1], [2, 2, 0]]: # the two's priorities, in the order of their turns, and who is in front
		for i in 2:
			turns[i].spr_priority = c[i]
		_arena._place_sprites()
		ok = ok and _arena._layers[turns[c[2]].player_no].get_index() == 1
	print("ORDER of the players' pictures %s" % ("ok" if ok else "NOT AS EXPECTED"))
	return ok


# The sparks' order, from the back (system.go 3070-3119 and anim.go 1331-1391, read): a hit's behind a SuperPause's, whatever
# their ages; of two hits' the newer behind; of two of one tick the later player's behind.
func _sparks_order_right() -> bool:
	var p: Array = _arena.world.players
	const HIT := -2147483648
	var ok := true
	# each spark: its player, priority and tick; then the order wanted
	for c: Array in [[[[0, 0, 5], [1, HIT, 3]], [1, 0]], [[[0, HIT, 5], [1, 0, 3]], [0, 1]], [[[0, HIT, 3], [0, HIT, 5]], [1, 0]],
			[[[0, HIT, 5], [1, HIT, 3]], [0, 1]], [[[0, HIT, 4], [1, HIT, 4]], [1, 0]]]:
		var made := []
		p[0].explods.clear()
		p[1].explods.clear()
		for s: Array in c[0]:
			p[s[0]].spawn_spark(0, "f", [0.0, 0.0], s[1])
			made.append(p[s[0]].explods[-1])
			made[-1].timestamp = s[2]
		ok = ok and _arena.world.explod_draw_order().map(func(x) -> int: return made.find(x)) == c[1]
	p[0].explods.clear()
	p[1].explods.clear()
	print("ORDER of the sparks %s" % ("ok" if ok else "NOT AS EXPECTED"))
	return ok


# How bright a player's picture is drawn, 1 or less; 1 when it has none
func _drawn_at(e) -> float:
	var shown: Array = _arena._sprites[e.player_no].filter(func(n: Sprite2D) -> bool: return n.visible)
	return shown[-1].material.get_shader_parameter("alpha") if not shown.is_empty() else 1.0 # the pass that has the colours


# Whether the one held shows its own sprite for the thrower's action, and stands behind the thrower.
func _held_drawn(thrower, held) -> bool:
	var node: Sprite2D = _arena._sprites[held.player_no][0]
	if held.anim_no not in HELD_ACTIONS or not node.visible or held.anim_char() == held.char_data:
		return false
	var i: int = _arena._sprite_index[5010 << 16 | HELD_ACTIONS[held.anim_no]]
	var at := Vector2(_arena._sprite_set.rects[4 * i], _arena._sprite_set.rects[4 * i + 1])
	return node.region_rect.position == at and \
		_arena._layers[held.player_no].get_index() < _arena._layers[thrower.player_no].get_index()


func _throw(mode: int) -> bool:
	_new_round()
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	var life: int = p2.life
	var hits := [] # the tick of each contact
	var guarded := [] # whether each was guarded
	var which: int = _case[7] if _case.size() > 7 else 1
	var through: bool = mode == 0 or _case[0] in THROUGH[mode] or [_case[0], which] in THROUGH[mode]
	var sparks := [] # each spark made, in order
	var shown_for := {} # the ticks a sprite showed for it
	var most := 0
	var slid := 0.0 # the furthest the Offset has moved the picture
	var drawn := true
	var shaken := 0 # the ticks player 2 was drawn off its place by its shake
	var cut := [] # by contact: whether player 2's long sound has ended by then
	_heard.clear()
	while _arena.fight_ticks < TICKS and _arena.halts.is_empty():
		if _arena.fight_ticks == maxi(_case[5], 1):
			p1.set_pos_x(p2.pos.x - _case[3], true)
		if _case.size() > 6 and _case[6] != ON_GROUND and hits.is_empty():
			p2.set_pos_y(_case[6] - (GUARD_LOWER if mode > 0 else 0.0))
		if _arena.fight_ticks == 1: # it lasts 10 s at a tenth of its pitch
			_arena.world.sound_events.append([p2.id, "", 7, 1, LONG_CHANNEL, 0.1, 100, true])
		var before: int = p1.move_contact_time
		_arena._physics_process(0.0)
		if p1.move_contact_time == 1 and before != 1:
			hits.append(_arena.fight_ticks)
			guarded.append(p1.move_contact_type == p1.MC_GUARDED)
			cut.append(_arena._sounds.sounding(1, LONG_CHANNEL).is_empty())
		if p1.offset != Vector2.ZERO:
			slid = maxf(slid, absf(p1.offset.x))
			drawn = drawn and _offset_drawn(p1)
		if p2.ghv.hitshaketime > 0 and p2.state_time & 1:
			shaken += int(_shake_drawn(p2))
		var shown := 0
		for s: Sprite2D in _arena._spark_layer.get_children():
			shown += int(s.visible)
		most = maxi(most, shown)
		for i in mini(shown, p1.explods.size()):
			if p1.explods[i].anim_no == DUST:
				continue
			if p1.explods[i] not in sparks:
				sparks.append(p1.explods[i])
			shown_for[p1.explods[i]] = shown_for.get(p1.explods[i], 0) + 1
	var entered: bool = _arena.states_seen[0].has(_case[0])
	var stop: String = "" if _arena.halts.is_empty() else _arena.halts[0]
	var ok := false
	if _case[4] is String:
		ok = stop.contains(_case[4])
	elif _case[0] in PASSES_OVER.get(mode, []):
		ok = entered and stop == "" and hits.is_empty() and sparks.is_empty()
	else:
		var expected: Array = [_case[4]] if through else GUARD_SPARKS.get(_case[0], [40])
		ok = entered and stop == "" and hits.size() >= which and sparks.size() >= which and \
			guarded[which - 1] == not through and sparks[which - 1].anim_no in expected
	ok = ok and drawn and (shaken > 0) == not hits.is_empty() and (slid > 0.0) == (_case[0] in [220, 250])
	var contacts := _heard.filter(func(s): return s[0].begins_with(COMMON_SOUNDS + "hit_") or s[0].begins_with(COMMON_SOUNDS + "guard"))
	var contacts_due: int = hits.size() if _case[0] != EVERY_TICK else (life - p2.life) / (2 if through else 1)
	var voice: Array = VOICES.get(_case[0], GRUNT)
	var sounds_ok := contacts.size() == contacts_due and _heard.any(_is_sound.bind(OWN_SOUNDS, voice))
	if not hits.is_empty() and contacts.size() >= which:
		var want: Array = SOUNDS[_case[1]] if through else ["guard", 1.0]
		sounds_ok = sounds_ok and _is_sound(contacts[which - 1], COMMON_SOUNDS, want + [1.0, false])
	for i in hits.size(): # once a hit is not guarded, the long sound is over
		sounds_ok = sounds_ok and cut[i] == guarded.slice(0, i + 1).has(false)
	sounds_ok = sounds_ok and (guarded.has(false) or not _arena._sounds.sounding(1, LONG_CHANNEL).is_empty())
	ok = ok and sounds_ok
	print("ATTACK %d %s hit %d entered=%s landed=%s guarded=%s life=%d->%d sparks=%s at_once=%d slid=%.0f%s shaken=%d sounds=%s%s stop=[%s] %s" % [_case[0],
		_case[1], which, entered, str(hits), str(guarded), life, p2.life,
		str(sparks.map(func(s): return "%d: %d ticks" % [s.anim_no, shown_for[s]])), most, slid,
		"" if drawn else " NOT DRAWN", shaken, _heard_text(), "" if sounds_ok else " WRONG", stop, "ok" if ok else "NOT AS EXPECTED"])
	return ok


# Whether a sound heard started, and is the one expected: its name in the folder, its pitch (0: any), its
# level and whether a hit ends it
func _is_sound(heard: Array, folder: String, want: Array) -> bool:
	return heard[0] == folder + want[0] + ".wav" and (want[1] == 0.0 or is_equal_approx(heard[1], want[1])) and \
		absf(heard[2] - want[2]) < 0.001 and heard[3] == want[3] and heard[4]


# The sounds heard, each with its pitch and how many times it came
func _heard_text() -> String:
	var times := {}
	for s: Array in _heard:
		var text := "%s pitch %.2f level %.2f%s" % [s[0].trim_prefix("res://").trim_suffix(".wav"), s[1], s[2],
			"" if s[4] else " NOT STARTED"]
		times[text] = times.get(text, 0) + 1
	return str(times.keys().map(func(k): return k if times[k] == 1 else "%s (%d times)" % [k, times[k]]))


# Whether the arena's picture of a shaking character stands a unit further back than it would a tick later.
func _shake_drawn(e) -> bool:
	var nodes: Array = _arena._sprites[e.player_no]
	if nodes.is_empty() or not nodes[0].visible:
		return false
	var at: Vector2 = nodes[0].position
	e.state_time += 1
	_arena._place_entity(e, nodes, _arena._view())
	var moved: Vector2 = (at - nodes[0].position) / _arena._view()[2]
	e.state_time -= 1
	_arena._place_entity(e, nodes, _arena._view())
	return moved.distance_to(Vector2(-e.facing, 0)) < 0.01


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
