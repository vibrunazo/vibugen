# The arena's on-screen display against the world, written for vibugen, run by smoke/smoke.sh through the kit's scratch
# runner. It plays matches in the arena, a frame a call, and changes life and power as a character's LifeAdd and PowerSet
# would. What is drawn is measured from the sprites, their places, crops and pictures, and compared with where
# hud/hud.json's numbers put it, written out here again for each side. It prints DISPLAY lines and quits 0, or 1.
extends SceneTree

const Quiet = preload("res://smoke/quiet.gd")
const SEED := 1220211399 # the smoke test's (smoke.gd)
const LIMIT := 3000 # frames a part may take

# hud.json's numbers in the window's pixels: a unit is 3 of them and the screen begins at 160
const LIFE_IN := [160 + 3 * 139.5, 160 + 3 * 180.5] # each side's end by the timer
const LIFE_LENGTH := 3 * 122.83
const POWER_OUT := [160 + 3 * 20.67, 160 + 3 * 299.33] # each side's outer end
const POWER_LENGTH := 3 * 71.16
const MARKS := [[160 + 3 * 126.0, 160 + 3 * 117.0], [160 + 3 * 182.0, 160 + 3 * 191.0]] # their left edges, inner first
const TENS := 160 + 3 * 143.0
const ONES := 160 + 3 * 157.0

var _arena
var _display
var _done := false
var _fails := PackedStringArray()
var _checks := 0
var _words := PackedStringArray() # each word as it came


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.script_input = func(_t: int) -> int: return 0
	_arena.first_seed = SEED
	root.add_child(_arena)


func _process(_delta: float) -> bool:
	if _done:
		return false
	_done = true
	_arena.set_physics_process(false)
	_display = _arena._display
	_bars()
	_match_to_its_end()
	_draws()
	_keys()
	if not _arena.halts.is_empty():
		_fails.append("halted: " + _arena.halts[0])
	print("DISPLAY %d checks, %d failed: %s" % [_checks, _fails.size(), "PASS" if _fails.is_empty() else
		"FAIL\n  " + "\n  ".join(_fails.slice(0, 12))])
	_finish(0 if _fails.is_empty() else 1)
	return false


# Ends the run, once the sounds have gone; the callback that called it goes on returning false until then
func _finish(code: int) -> void:
	await Quiet.silence(self, _arena)
	quit(code)


# Life and power at several values, each side's own, the life lost shrinking away, and the timer on every frame
func _bars() -> void:
	_until(func() -> bool: return _arena.world.round_state() == 2, "the fight")
	_bar("life at the start", 0, "life", 1.0)
	_bar("life at the start", 1, "life", 1.0)
	_same("no life lost yet", _display._fills[0]["lost"].visible or _display._fills[1]["lost"].visible, false)
	var p: Array = _arena.world.players
	var before := [1.0, 1.0]
	for lives: Array in [[750, 900], [333, 500], [1, 120]]:
		for side in 2:
			p[side].life_add(float(lives[side] - p[side].life), true, true)
			p[side].power_set(3 * lives[side])
		_frame()
		for side in 2:
			_same("P%d's life" % (side + 1), p[side].life, lives[side])
			_bar("life %d" % lives[side], side, "life", lives[side] / 1000.0)
			_lost(side, lives[side] / 1000.0, before[side])
			_bar("power %d" % (3 * lives[side]), side, "power", lives[side] / 1000.0)
			before[side] = lives[side] / 1000.0
		for i in 160:
			_frame()
		_same("the life lost is gone after 160 frames", _display._fills[0]["lost"].visible or
			_display._fills[1]["lost"].visible, false)
	print("DISPLAY bars and timer: %d checks so far, %d failed" % [_checks, _fails.size()])


# Player 1 wins two rounds: the markers, the slow motion, the bars full again, then a new match
func _match_to_its_end() -> void:
	_restart()
	_until(func() -> bool: return _arena.world.round_state() == 2, "round 1's fight")
	_marks("round 1", 0, 0)
	_end_round([1])
	var world = _arena.world
	var frames: int = world.frames
	var ticks: int = world.ticks
	var fight: int = _arena.fight_ticks
	var between := 0 # frames that begin no tick and yet move the loser's sprite: it is drawn on its way
	for i in 40:
		var t: int = world.ticks
		var at: Vector2 = _arena._view.sprites_of(world.players[1])[0].position
		_frame()
		between += int(world.ticks == t and _arena._view.sprites_of(world.players[1])[0].position != at)
	_same("the falling loser moves between ticks, on %d frames" % between, between >= 20, true)
	_same("40 frames of the slow motion are 10 to 13 ticks", world.ticks - ticks >= 10 and world.ticks - ticks <= 13, true)
	_same("the slow motion's frames", world.frames - frames, 40)
	_same("no fight tick after the KO", _arena.fight_ticks, fight)
	_until(func() -> bool: return world.round_no == 2, "round 2")
	_marks("round 2", 1, 0)
	_bar("life at round 2", 0, "life", 1.0)
	_bar("life at round 2", 1, "life", 1.0)
	_same("no life lost at round 2", _display._fills[1]["lost"].visible, false)
	_until(func() -> bool: return world.round_state() == 2, "round 2's fight")
	_end_round([1])
	_until(func() -> bool: return world.wins[0] == 2, "the second win")
	_marks("the match's end", 2, 0)
	_until(func() -> bool: return _arena.matches_ended == 1, "the match's end")
	_same("a new match's round and wins", [_arena.world.round_no, _arena.world.wins], [1, [0, 0]])
	_marks("the new match", 0, 0)
	_until(func() -> bool: return _arena.world.round_state() == 2, "the new match's fight")
	_said("a match won in two rounds", ["round_1", "fight", "ko", "round_2", "fight", "ko", "round_1", "fight"])


# A round each, a double KO, then the round nobody may draw again, by time over: the words with no picture among them
func _draws() -> void:
	_arena.round_time = 300
	_restart()
	for losers: Array in [[1], [0], [0, 1]]:
		var n: int = _arena.world.round_no
		_until(func() -> bool: return _arena.world.round_state() == 2, "round %d's fight" % n)
		_marks("round %d" % n, mini(n - 1, 1), maxi(0, mini(n - 2, 1)))
		_end_round(losers)
		_until(func() -> bool: return _arena.world.round_no == n + 1, "round %d" % (n + 1))
	_until(func() -> bool: return _arena.world.finish_type != 0, "the time over")
	_until(func() -> bool: return _arena.matches_ended >= 1, "the drawn match's end")
	_said("a match of draws", ["round_1", "fight", "ko", "round_2", "fight", "ko", "ROUND 3", "fight", "ko", "DRAW",
		"final_round", "fight", "TIME OVER", "DRAW"])


# The keyboard itself, with key events: a button in the intro does nothing (the intro's skip is not ported and would
# stop the world), the winner walks after the KO, and a button cuts the win pose short
func _keys() -> void:
	_arena.round_time = 0
	_arena.script_input = Callable()
	_restart()
	_until(func() -> bool: return _arena.world.round_state() == 1, "the intro")
	_key(KEY_Z, true)
	for i in 5:
		_frame()
	_key(KEY_Z, false)
	_until(func() -> bool: return _arena.world.round_state() == 2, "the fight after a button in the intro")
	_end_round([1])
	var p1 = _arena.world.players[0]
	var x: float = p1.pos.x
	_key(KEY_LEFT, true)
	for i in 60:
		_frame()
	_key(KEY_LEFT, false)
	_same("the winner walks back after the KO", p1.pos.x < x - 5.0, true)
	_until(func() -> bool: return p1.state_no in [181, 182], "the win pose")
	for i in 30:
		_frame()
	_key(KEY_Z, true)
	_frame()
	_key(KEY_Z, false)
	var frames := 0
	while _arena.world.round_no == 1 and frames < LIMIT:
		_frame()
		frames += 1
	print("DISPLAY keys: round 2 came %d frames after a button in the win pose" % frames)
	_same("round 2 within 120 frames of the button", frames <= 120, true)


func _key(key: Key, pressed: bool) -> void:
	var e := InputEventKey.new()
	e.physical_keycode = key
	e.pressed = pressed
	Input.parse_input_event(e)
	Input.flush_buffered_events()


func _restart() -> void:
	_arena.matches_ended = 0
	_arena._new_world()
	_words.clear()


func _end_round(losers: Array) -> void:
	for i: int in losers:
		_arena.world.players[i].life_add(-2000.0, true, true)
	_until(func() -> bool: return _arena.world.finish_type != 0, "the KO")


func _until(what: Callable, name: String) -> void:
	for i in LIMIT:
		if what.call() or not _arena.halts.is_empty():
			return
		_frame()
	_fails.append("%s did not come in %d frames" % [name, LIMIT])


# One frame of the arena, and what holds on every one: the timer's digits and one word at a time, in its place
func _frame() -> void:
	_arena._physics_process(1.0 / 60.0)
	var count := ceili(_arena.world.cur_round_time / 60.0)
	for i in 2:
		var d: Sprite2D = _display._digits[i]
		_same("the timer's digit", d.texture.resource_path, "res://hud/digit_%d.png" % [count / 10, count % 10][i])
		_near("the timer's digit's place", _rect(d).position.x, [TENS, ONES][i])
	var word: Sprite2D = _display._word
	var text: Node2D = _display._text
	_same("one word at a time", word.visible and text.visible, false)
	var shown := ""
	if word.visible:
		shown = word.texture.resource_path.get_file().get_basename().trim_prefix("word_")
		_same("the word is centered", absf(_rect(word).get_center().x - 640) <= 2.0, true)
	elif text.visible:
		shown = _display._word_now
	if shown != "" and (_words.is_empty() or _words[-1] != shown):
		_words.append(shown)


# A bar's drawn part: life ends by the timer and power begins at the outer end, and the picture is cropped to match
func _bar(what: String, side: int, which: String, share: float) -> void:
	var s: Sprite2D = _display._fills[side][which]
	var r := _rect(s)
	var label := "P%d %s" % [side + 1, what]
	_same(label + ": its picture", s.texture.resource_path, "res://hud/%s_fill.png" % which)
	_same(label + ": mirrored", s.flip_h, side == 1)
	if which == "life":
		_near(label + ": width", r.size.x, share * LIFE_LENGTH)
		_near(label + ": its end by the timer", r.end.x if side == 0 else r.position.x, LIFE_IN[side])
		_near(label + ": the picture's part", s.region_rect.end.x, 6 * (139.5 - 16))
	else:
		_near(label + ": width", r.size.x, share * POWER_LENGTH)
		_near(label + ": its outer end", r.position.x if side == 0 else r.end.x, POWER_OUT[side])
		_near(label + ": the picture's part", s.region_rect.position.x, 6 * (20.67 - 20))


# The life lost: from where the life ends now to where it was
func _lost(side: int, now: float, was: float) -> void:
	var s: Sprite2D = _display._fills[side]["lost"]
	var r := _rect(s)
	_same("P%d's life lost shows" % (side + 1), s.visible, true)
	_near("P%d's life lost: width" % (side + 1), r.size.x, (was - now) * LIFE_LENGTH)
	_near("P%d's life lost: beside the life" % (side + 1), r.end.x if side == 0 else r.position.x,
		LIFE_IN[side] + (-now if side == 0 else now) * LIFE_LENGTH)


func _marks(what: String, won1: int, won2: int) -> void:
	for side in 2:
		_same("P%d's markers" % (side + 1), _display._marks[side].size(), 2)
		for i in 2:
			var s: Sprite2D = _display._marks[side][i]
			_same("%s: P%d's marker %d" % [what, side + 1, i + 1], s.texture.resource_path,
				"res://hud/round_%s.png" % ("won" if i < [won1, won2][side] else "open"))
			_near("P%d's marker %d's place" % [side + 1, i + 1], _rect(s).position.x, MARKS[side][i])


func _said(what: String, words: Array) -> void:
	print("DISPLAY %s: %s" % [what, ", ".join(_words)])
	_same("the words of " + what, Array(_words), words)


# Where a sprite is drawn. Not by get_rect, which rounds a crop down to whole pixels of its picture
func _rect(s: Sprite2D) -> Rect2:
	return s.get_global_transform() * Rect2(s.offset, s.region_rect.size if s.region_enabled else s.texture.get_size())


func _same(what: String, got, want) -> void:
	_checks += 1
	if got != want:
		_fails.append("%s: %s, not %s" % [what, str(got), str(want)])


# Within a tenth of a pixel: hud.json rounds its numbers to a hundredth of a unit
func _near(what: String, got: float, want: float) -> void:
	_checks += 1
	if absf(got - want) > 0.1:
		_fails.append("%s: %.2f, not %.2f" % [what, got, want])
