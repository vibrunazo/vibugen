# What the arena draws of a character's effects, written for vibugen, run by smoke/smoke.sh through the kit's scratch runner: the
# afterimages, the flash of the whole screen, the stage darkened by a super, the screen's shake, a body hidden and the pictures of a super's
# start and of the dust, all from Bola's own moves, the dust of a light, a medium and a hard fall, a shake through a pause, a character turned,
# sized, blended and covered by an EnvColor (which no move of his does; how each looks is TestTurnedImage's), and what a new round clears.
# Everything is measured from the nodes that are drawn, their places, pictures, order and shaders, and compared with what Bola's code asks
# for, worked out here by hand, and with the ticks of IKEMEN GO's trace of the same super (oracle/probes/p68-bola-supers.md, run a). It
# prints EFFECTS lines and quits 0, or 1.
extends SceneTree

const Quiet = preload("res://smoke/quiet.gd")
const StateRunner = preload("res://vibugen_runtime/core/state_runner.gd")
const SEED := 1220211399 # the smoke test's (smoke.gd)
const LIMIT := 3000
const FILL := Color8(40, 72, 56)
const FLOOR := 600.0 # the ground's row, the camera at rest
const PIXELS := 3.0
const U := 1
const D := 2
const L := 4
const R := 8
const A := 1 << 4
const B := 1 << 5
const X := 1 << 7
const Y := 1 << 8

# 1220 with the weak kick (especial.sts:593): AfterImage, time = 5, length = 10, timegap and framegap 1, paladd -30, palmul 1, trans add. The
# n-th tick after it shows this many, the nearest the picture of one tick before, or of n - 3 once more than four have been kept: a picture
# is shown for four ticks (AfterImage.recAndCue, char.go 1547-1595)
const IMAGES := [1, 2, 3, 4, 4, 4, 4, 4, 4, 4, 3, 2, 1, 0, 0]
const IMAGE_ADD := -30.0

# The super from Bola's hold with x and y, and the keys run a presses in it: ticks after the throw's hit, as attacks.gd's
const SUPER := [[20, X | Y], [108, R | X], [138, U | Y], [188, D | X | Y]]
# Its flashes: the first tick, how many, the sine's height and its period (816's and 817's AllPalFX, normal.sts); the ticks are the trace's
const FLASHES := [[108, 5, 60.0, 10], [138, 10, 120.0, 20], [229, 20, 200.0, 40]]
# Its shakes begin on these ticks: a tick after each hit lands, 814's slam and those of 816 and 817, for a hit is checked once the tick's
# shake is done (system.go 2872, 2684); they begin the EnvShakes of 816 and 817 anew. Each HitDef has envshake.time = 10, freq = 30 and ampl = 20, and a hit's shake fades in even steps (char.go 11686)
const SHAKES := [62, 109, 139, 230]
const SHAKE_TICKS := 10
# The stage is drawn at half its light while its SuperPauses run, 814's of 32 ticks and 817's of 40, each from the tick after the state's
# first (in the trace they hold player 2 on 393 to 424 and 561 to 600, and the throw hits on 372)
const DARK := [[21, 32], [189, 40]]
# Bola is not drawn from 814's AssertSpecial invisible, on its 17th tick (it begins 20 after the throw's hit, and a super pause of 32 and a
# hit pause of 24 hold it), to the start of 819: the action of 816 and 817 has no picture
const HIDDEN := [92, 262]
const SUPER_END := 280
# Bola's moves with a projectile, as the fight of probe 79's run a (oracle/probes/p79-bola-projectiles.md) on the same seed, power and
# keys, by its trace's ticks: 3000, 3010 with the power that is left, and 1600
const SHOTS_SEED := 4147
const SHOTS_KEYS := {330: R | X | Y, 600: R | A | B, 820: U, 821: U, 822: U, 838: D | B}
# The beam is one projectile a tick, 47 of them from tick 370; where its axis is on some of them, by the trace's J lines. projscale = 3, 1
# and projsprpriority = 4, behind Bola's 5
const BEAM := {370: Vector2(-40, 2), 371: Vector2(-40.5, 2), 414: Vector2(-122, 2), 416: Vector2(-129, 2)}
const BEAM_FIRST := 370
const BEAM_TICKS := 47
# The ticks of the other two, which have no picture (actions 7010 and 7016 show sprite -1), and player 2's life on some
const UNSEEN := {7010: 635, 7016: 862}
# The moves that make a helper: the keys, by the helpers' states from which tick of the move and for how many each is there (0: to the
# end), and the projectiles and player 2's life after it: what fights with them gave on IKEMEN GO (probes 79, 81 and 83). The last of Demi's five
# hits, and is in 3022 from then on
const HELPERS := {1210: [L | X | Y, {1212: [[17, 360]]}, 1, 990], 3200: [A | B, {8000: [[1, 80]], 7100: [[71, 0]]}, 0, 1000],
	3020: [D | A | B, {3020: [[42, 50], [52, 50], [62, 50], [72, 50], [82, 11]], 3022: [[93, 39]]}, 0, 500]}
const SHOTS_LIFE := {370: 1000, 371: 996, 417: 812, 635: 812, 636: 742, 862: 742, 863: 702}
# The common actions with a picture that no hit makes, and how many frames and ticks each has (effects/README.md): the first of a super's
# own, which SuperPause makes, one of MakeDust's, and the three of a fall, which the common states 5100 and 5110 make
const ART := {60: ["land_light", 8, 10], 61: ["land_medium", 8, 10], 62: ["land_hard", 10, 17], 100: ["super_start", 12, 30], 120: ["dust", 9, 27]}
# Which one a fall makes: from how high it begins, how fast, and whether its dust is in front of the body. The states' own steps are landing
# speeds over 5 and over 14, rounded down; these land at 4, 9 and 17
const FALLS := {60: [-1.0, 0.0, false], 61: [-60.0, 6.0, false], 62: [-100.0, 14.5, true]}

var _arena
var _view
var _done := false
var _fails := PackedStringArray()
var _checks := 0
var _keys_now := {} # by fight tick


func _initialize() -> void:
	_arena = load("res://arena/arena.tscn").instantiate()
	_arena.script_input = func(t: int) -> int: return _keys_now.get(t, 0)
	_arena.first_seed = SEED
	root.add_child(_arena)


func _process(_delta: float) -> bool:
	if _done:
		return false
	_done = true
	_arena.set_physics_process(false)
	_view = _arena._view
	_afterimages()
	_super()
	_dust(1.0)
	_dust(-1.0)
	_falls()
	_shake_in_a_pause()
	_own_effect()
	_turned()
	_blends()
	_shots()
	_helpers()
	_a_new_round()
	if not _arena.halts.is_empty():
		_fails.append("halted: " + _arena.halts[0])
	print("EFFECTS %d checks, %d failed: %s" % [_checks, _fails.size(), "PASS" if _fails.is_empty() else
		"FAIL\n  " + "\n  ".join(_fails.slice(0, 16))])
	_finish(0 if _fails.is_empty() else 1)
	return false


# Ends the run, once the sounds have gone; the callback that called it goes on returning false until then
func _finish(code: int) -> void:
	await Quiet.silence(self, _arena)
	quit(code)


# How many afterimages there are on each tick, where each stands, its picture, its colours, and that it is behind the one before it
func _afterimages() -> void:
	_new_round()
	for k: Array in [[5, 8, D], [8, 11, D | R], [11, 14, R], [14, 16, A]]:
		for t in range(k[0], k[1]):
			_keys_now[t] = k[2]
	var p1 = _arena.world.players[0]
	p1.set_pos_x(_arena.world.players[1].pos.x - 200.0, true) # too far to hit, which would hold them
	var kept := [] # player 1's own picture on every tick, on the stage
	var from := -1
	var counts := []
	while _arena.fight_ticks < 60 and counts.size() < IMAGES.size() and _arena.halts.is_empty():
		_arena._physics_process(0.0)
		kept.append(_picture(_view.sprites_of(p1)[0]))
		if from < 0:
			if p1.state_no == 1220:
				from = kept.size() - 1
			continue
		var n: int = kept.size() - 1 - from
		var images := _images_of(p1)
		counts.append(images.size())
		var front: int = _view.sprites_of(p1)[0].get_index()
		for i in images.size():
			var s: Sprite2D = images[i]
			var back := maxi(1, n - 3) + i # how many ticks ago
			_same("the picture of the afterimage %d on tick %d" % [i + 1, n], _picture(s)[0], kept[-1 - back][0])
			_near("its place", _picture(s)[1].distance_to(kept[-1 - back][1]), 0.0)
			_near("its size", s.scale.x, kept[-1 - back][2])
			_same("it is behind the nearer one, or the character", s.get_index() < front, true)
			front = s.get_index()
			_near("its colours", s.material.get_shader_parameter("add").x * 255.0, IMAGE_ADD * (back - 1))
			_same("it is added", s.material.shader.resource_path.get_file(), "palette_palfx_add.gdshader")
	print("EFFECTS afterimages on each tick of 1220: %s" % str(counts))
	_same("how many afterimages", counts, IMAGES)


# Bola's super: its flashes, its shakes, and his body hidden while its afterimages show
func _super() -> void:
	_new_round()
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	p1.set_pos_x(p2.pos.x - 75.0, true)
	p1.power = 3000 # as in the trace: 814 takes 1000 and 817 the same again
	for t in range(5, 40):
		_keys_now[t] = R
	var hit := -1
	var flashed := []
	var shook := []
	var hidden := []
	var darkened := 0
	var moved := 0 # explods seen to move with the stage
	var art := {}
	while (hit < 0 or _arena.fight_ticks < hit + SUPER_END) and _arena.fight_ticks < LIMIT and _arena.halts.is_empty():
		_arena._physics_process(0.0)
		if hit < 0:
			if p1.state_no != 810:
				continue
			hit = _arena.fight_ticks
			_keys_now.clear()
			for k: Array in SUPER:
				_keys_now[hit + k[0] - 1] = k[1]
			_explod_on_screen(p1)
		var now: int = _arena.fight_ticks - hit
		var add := 0
		for f: Array in FLASHES:
			if now >= f[0] and now < f[0] + f[1]:
				add = int(f[2] * sin(TAU * (now - f[0]) / f[3]))
				flashed.append(now)
		var light := 1.0
		for d: Array in DARK:
			if now >= d[0] and now < d[0] + d[1]:
				light = 0.5
				darkened += 1
		_same("the stage's colour at %d" % now, _view._fill.color.to_html(),
			Color8(int(mini(40 + add, 255) * light), int(mini(72 + add, 255) * light), int(mini(56 + add, 255) * light)).to_html())
		_near("the light of the ground's line at %d" % now, _view._ground.color.g, light, 0.001)
		for e in [p1, p2]:
			for s: Sprite2D in _view.sprites_of(e):
				_near("P%d's flash at %d" % [e.player_no + 1, now], s.material.get_shader_parameter("add").y * 255.0, add)
		var shake := 0.0
		for from: int in SHAKES:
			var k := now - from
			if k >= 0 and k < SHAKE_TICKS:
				shake = _shake_at(k)
				shook.append(now)
		moved += _shaken(now, shake)
		_see_art(100, art)
		if _view.sprites_of(p1).is_empty():
			hidden.append(now)
	print("EFFECTS a super: %d ticks of flash, %d dark, %d of shake, which moved %d explods, hidden from %s to %s" % [flashed.size(), darkened, shook.size(), moved,
		hidden.front(), hidden.back()])
	_same("the super was seen", hit >= 0 and shook.size() == 40 and flashed.size() == 35 and darkened == 72 and moved > 0, true)
	_same("Bola hidden", hidden, range(HIDDEN[0], HIDDEN[1] + 1))
	_check_art(100, art)


# How far that shake moves the picture on its k-th tick, in units of the screen
func _shake_at(k: int) -> float:
	return 20.0 * sin(deg_to_rad(30.0 * k)) * (SHAKE_TICKS - k) / SHAKE_TICKS


# The same shake goes on in a super pause and in a pause, which hold everyone
func _shake_in_a_pause() -> void:
	for timer: String in ["super_time", "pause_time"]:
		_new_round()
		var world = _arena.world
		world.env_shake.clear()
		world.env_shake.time = SHAKE_TICKS
		world.env_shake.freq = 30.0
		world.env_shake.ampl = 20.0
		world.env_shake.decay = 1.0
		world.env_shake.start()
		world.super_brightness = 1.0
		world.set(timer, 2 * SHAKE_TICKS)
		for k in SHAKE_TICKS + 2:
			_arena._physics_process(0.0)
			_same("%s runs" % timer, world.get(timer) > 0, true)
			_shaken(k, _shake_at(k) if k < SHAKE_TICKS else 0.0)


# The dust of the low strong kick, 440, its maker facing right (1) and left (-1), which mirrors the picture
func _dust(facing: float) -> void:
	_new_round()
	var p1 = _arena.world.players[0]
	var p2 = _arena.world.players[1]
	if facing < 0:
		p2.set_pos_x(p2.pos.x - 170.0, true)
	p1.set_pos_x(p2.pos.x - 200.0 * facing, true) # too far to hit, which would hold it
	for t in range(5, 40):
		_keys_now[t] = D | (B if t in [20, 21] else 0) # as attacks.gd's
	var art := {}
	while _arena.fight_ticks < 120 and _arena.halts.is_empty():
		_arena._physics_process(0.0)
		_see_art(120, art)
		for x in art:
			for s: Sprite2D in _view.sprites_of(x):
				_same("a dust's picture, its maker facing %d" % facing, signf(s.scale.x), facing)
	_same("who makes the dust faces", p1.facing, facing)
	_check_art(120, art)


# The dust of a fall, once for each of the three. Player 1's crouching blow hits; the body is then put into the fall by hand, at the height
# and speed that land as FALLS says, and stays down until the dust is over
func _falls() -> void:
	for no: int in FALLS:
		_new_round()
		var p1 = _arena.world.players[0]
		var p2 = _arena.world.players[1]
		p1.set_pos_x(p2.pos.x - 70.0, true)
		for t in range(5, 16):
			_keys_now[t] = D | (X if t > 10 else 0)
		var fell := false
		var art := {}
		while _arena.fight_ticks < 100 and _arena.halts.is_empty():
			_arena._physics_process(0.0)
			if not fell and p2.state_no == 5001:
				fell = true
				StateRunner.change_state(p2, 5050)
				p2.ghv.fallflag = true
				p2.ghv.yaccel = 0.35
				p2.ghv.fall_yvelocity = 0.0 # no bounce
				p2.ghv.fall_recover = false
				p2.ghv.down_recovertime = 45
				p2.vel.x = 0.0
				p2.set_pos_y(FALLS[no][0], true)
				p2.vel.y = FALLS[no][1]
			_see_art(no, art, p2)
			for x in p2.explods:
				_same("the fall's common action", x.anim_no, no)
				if x in art and not _view.sprites_of(x).is_empty():
					_same("%s is in front of the body" % ART[no][0], _view.sprites_of(x)[0].get_index() > _view.sprites_of(p2)[0].get_index(), FALLS[no][2])
		_same("how many the fall of %d made" % no, art.size(), 1)
		_check_art(no, art)


# A character's own palette effect is in what is drawn of it, and of it alone
func _own_effect() -> void:
	_new_round()
	var p1 = _arena.world.players[0]
	p1.palfx.begin(p1.char_data)
	p1.palfx.time = 3
	p1.palfx.add = Vector3i(51, -102, 0)
	p1.palfx.mul = Vector3i(128, 256, 512)
	p1.palfx.color = 0.25
	p1.palfx.invertall = true
	for tick in 4:
		_arena._physics_process(0.0)
		for e in _arena.world.players:
			var on: bool = e == p1 and tick < 3
			var m: ShaderMaterial = _view.sprites_of(e)[0].material
			var what := "P%d on tick %d of its effect, " % [e.player_no + 1, tick]
			_near(what + "red added", m.get_shader_parameter("add").x, 0.2 if on else 0.0, 0.001)
			_near(what + "green added", m.get_shader_parameter("add").y, -0.4 if on else 0.0, 0.001)
			_near(what + "red times", m.get_shader_parameter("mult").x, 0.5 if on else 1.0, 0.001)
			_near(what + "blue times", m.get_shader_parameter("mult").z, 2.0 if on else 1.0, 0.001)
			_near(what + "gray", m.get_shader_parameter("gray"), 0.75 if on else 0.0, 0.001)
			_same(what + "inverted", m.get_shader_parameter("neg"), on)


# Adds the picture each explod of a common action shows now to those it has shown, by explod; player 1's when nobody is named
func _see_art(no: int, shown: Dictionary, owner = _arena.world.players[0]) -> void:
	for x in owner.explods:
		if x.anim_ffx != "f" or x.anim_no != no:
			continue
		var sprites: Array = _view.sprites_of(x)
		if not sprites.is_empty():
			shown.get_or_add(x, []).append(sprites[0].texture.resource_path)


# That the common action was seen, each time with every frame of its own picture in order, for its ticks
func _check_art(no: int, shown: Dictionary) -> void:
	var name: String = ART[no][0]
	print("EFFECTS the common %d, %s: seen %d times" % [no, name, shown.size()])
	_same("%s was seen" % name, shown.is_empty(), false)
	for paths: Array in shown.values():
		_same("%s's ticks" % name, paths.size(), ART[no][2])
		var frames := []
		for p in paths:
			if p not in frames:
				frames.append(p)
		_same("%s's pictures" % name, frames, range(ART[no][1]).map(func(i: int) -> String: return "res://effects/%s/frame_%02d.png" % [name, i]))


# That everything on the stage is drawn up by the shake, in units of the screen, and what is on the screen is not; gives how many explods
# moved. The place without it is what the arena draws when there is none
func _shaken(now: int, shake: float) -> int:
	var world = _arena.world
	var with := _places()
	var own: Vector2 = world.env_shake.offset
	world.env_shake.offset = Vector2.ZERO
	_arena._show()
	var without := _places()
	world.env_shake.offset = own
	_arena._show()
	var explods := 0
	for what in with:
		var still: bool = what.begins_with("the life") if what is String else what.space == "screen"
		_near("%s at %d moves" % [what if what is String else "an explod on the screen" if still else "an explod", now],
			with[what].distance_to(without[what] - Vector2(0, 0.0 if still else PIXELS * shake)), 0.0)
		explods += int(what is Object and not still and shake != 0.0)
	return explods


# Where each thing is drawn: the ground, the characters, the explods and the bars
func _places() -> Dictionary:
	var out := {"the ground": _view._ground.position}
	for pair: Array in _view.drawn:
		if pair[0].explod != null:
			out[pair[0].explod] = pair[1][0].position
	for e in _arena.world.players:
		for s: Sprite2D in _view.sprites_of(e):
			out["P%d" % (e.player_no + 1)] = s.position
	for side in 2:
		out["the life %d" % side] = _arena._display._fills[side]["life"].global_position
	return out


# One that stands on the screen, which no shake moves: the common action 1 again and again, at the left edge
func _explod_on_screen(e) -> void:
	e.explod_begin()
	e.explod.set_anim("f", 1)
	e.explod.postype = "Left"
	e.explod.relative = Vector3(30, 40, 0)
	e.explod.remove_time = -1
	e.explod_end()


# A shake, a flash and afterimages that would go on for long are gone on a new round's first frame, and the players stand on the ground
func _a_new_round() -> void:
	_new_round()
	var world = _arena.world
	world.players[1].life_add(-2000.0, true, true)
	world.env_shake.time = 100000
	world.env_shake.ampl = 15.0
	world.env_shake.start()
	world.all_palfx.time = 100000
	world.all_palfx.enable = true
	world.all_palfx.add = Vector3i(50, 50, 50)
	var p2 = world.players[1]
	var most := 0.0
	var images := 0
	var bright := false
	var white := false
	for i in LIMIT:
		_arena._physics_process(1.0 / 60.0)
		if p2.state_no == 5150 and not p2.has_after_image(): # on the ground: Bola's own code ends those of one still falling
			p2.after_image_begin()
			p2.after_image.set_time(-1)
			p2.after_image.setup()
		if world.round_no == 2 or not _arena.halts.is_empty():
			break
		images = maxi(images, _images_of(p2).size())
		most = maxf(most, absf(_view._ground.position.y - (FLOOR - 0.5) + _view._scale * float(world.camera.pos[1])))
		bright = bright or _view._fill.color.to_html() == Color8(90, 122, 106).to_html()
		if bright and images > 0 and most > 38.9 and world.env_color.time == 0: # all else is seen: a colour that would stay
			world.env_color.begin()
			world.env_color.time = -1
			p2.angle = 30.0 # no controller sets it again
		white = white or _view._fill.color == Color.WHITE
	print("EFFECTS a new round: the shake reached %.1f pixels before it" % most)
	# 15 units, at 60 degrees a tick: 15 * sin(60) * 3 pixels at most
	_near("the shake before it", most, 38.97)
	_same("the round ended bright, then white", [bright, white], [true, true])
	_same("the afterimages before it and in round 2", [images > 0, _images_of(p2).size()], [true, 0])
	_near("the ground of round 2", _view._ground.position.y, FLOOR - 0.5 - _view._scale * float(world.camera.pos[1]))
	_same("his angle in round 2", p2.angle, 0.0)
	_same("the colour of round 2", _view._fill.color.to_html(), FILL.to_html())


# What AngleDraw, Trans and EnvColor ask for, given to both by hand: where a picture's own directions point on the screen, how many passes it
# is drawn in, and what the colour leaves to be seen
func _turned() -> void:
	_new_round()
	var world = _arena.world
	var both: Array = world.players
	for e in both:
		var size: Vector2 = _view.sprites_of(e)[0].scale.abs()
		e.angle_draw = true
		e.angle = 30.0
		e.angle_draw_scale = Vector2(2.0, 0.5)
		_view.show_world()
		var s: Sprite2D = _view.sprites_of(e)[0]
		var ahead := s.transform.basis_xform(Vector2.RIGHT) # as it is drawn, he faces right
		var down := s.transform.basis_xform(Vector2.DOWN)
		for check: Array in [["ahead", ahead.x, e.facing * 2.0 * size.x * 0.8660], ["ahead is up", ahead.y, -size.x],
				["his feet", down.y, 0.5 * size.y * 0.8660], ["his feet are ahead", down.x, e.facing * 0.25 * size.y]]:
			_near("player %d turned, %s" % [e.player_no + 1, check[0]], check[1], check[2], 0.01)
		_same("his place", s.position, _view.on_screen(e.pos.x, e.pos.y))
		e.angle_draw = false
		e.angle_draw_scale = Vector2.ONE
		e.trans = "add"
		e.alpha = Vector2i(128, 128)
		_view.show_world()
		_same("half of him: the passes", _view.sprites_of(e).size(), 2)
		e.trans = "default"
	_same("players on both sides", both[0].facing, -both[1].facing)
	var colour = world.env_color
	colour.begin()
	colour.value = Vector3i(200, 100, 50)
	colour.time = 3
	_view.show_world()
	_same("an EnvColor's", [_view._fill.color.to_html(), _view._ground.visible, _view.drawn.size()], [Color8(200, 100, 50).to_html(), false, 0])
	colour.under = true
	_view.show_world()
	_same("one under them", [_view._ground.visible, _view.sprites_of(both[0]).size(), _view.sprites_of(both[1]).size()], [false, 1, 1])
	var lasts := 1
	while lasts < 10:
		_arena._physics_process(0.0)
		if _view._fill.color == FILL:
			break
		lasts += 1
	_same("how many ticks it is seen", [lasts, _view._ground.visible], [3, true])


# A Trans is the character's alone: an explod of his has its own, and an afterimage that of its AfterImage, with the angle its picture had
func _blends() -> void:
	_new_round()
	var p1 = _arena.world.players[0]
	p1.explod_begin()
	p1.explod.set_anim("", 0)
	p1.explod.remove_time = -1
	p1.explod.trans = "add"
	p1.explod.alpha = Vector2i(128, 128)
	p1.explod_end()
	var x = p1.explods[-1]
	_view.show_world()
	_same("half of an explod, and all of him: the passes", [_view.sprites_of(x).size(), _view.sprites_of(p1).size()], [2, 1])
	x.trans = "none"
	x.alpha = Vector2i(255, 0)
	p1.trans = "add"
	p1.alpha = Vector2i(128, 128)
	_view.show_world()
	_same("half of him, and all of the explod", [_view.sprites_of(x).size(), _view.sprites_of(p1).size()], [1, 2])
	p1.trans = "default"
	p1.after_image_begin()
	p1.after_image.trans = "add"
	p1.after_image.alpha = Vector2i(128, 128)
	p1.after_image.timegap = 1
	p1.after_image.framegap = 1
	p1.after_image.length = 3
	p1.after_image.set_time(-1)
	p1.after_image.setup()
	p1.angle_draw = true
	for angle: float in [10.0, 20.0, 30.0, 40.0]:
		p1.angle = angle
		p1.cue_after_images(true)
	p1.angle_draw = false
	_view.show_world()
	var turned := []
	for pair: Array in _view.drawn:
		if pair[0].image != null:
			turned.append([roundi(pair[1][0].rotation_degrees), pair[1].size()])
	_same("his afterimages, the farthest first: their angles and passes", turned, [[-10, 2], [-20, 2], [-30, 2]])


# Bola's three moves with a projectile: the beam's picture on every tick, that the other two show none, and what they do to player 2
func _shots() -> void:
	_arena.first_seed = SHOTS_SEED
	_new_round()
	_arena.first_seed = SEED
	var world = _arena.world
	var p1 = world.players[0]
	var p2 = world.players[1]
	p1.power = 3000
	for t: int in SHOTS_KEYS: # by the fight's ticks, as the arena asks
		_keys_now[t - 1 - world.ticks + _arena.fight_ticks] = SHOTS_KEYS[t]
	var beams := []
	while world.ticks < 870 and _arena.halts.is_empty():
		_arena._physics_process(0.0)
		if SHOTS_LIFE.has(world.ticks):
			_same("player 2's life on tick %d" % world.ticks, p2.life, SHOTS_LIFE[world.ticks])
		for p in world.projectiles:
			var shown: Array = _view.sprites_of(p)
			if p.id != 7000:
				_same("the tick of %d" % p.id, world.ticks, UNSEEN.get(p.id))
				_same("its pictures", shown.size(), 0)
				continue
			beams.append(world.ticks)
			_same("the beam's pictures on tick %d" % world.ticks, shown.size(), 1)
			var s: Sprite2D = shown[0]
			if BEAM.has(world.ticks):
				_near("its place on tick %d" % world.ticks, _picture(s)[1].distance_to(BEAM[world.ticks]), 0.0, 0.01)
			_near("its length", s.scale.x / _view._scale, 3.0, 0.001)
			_near("its height", s.scale.y / _view._scale, 1.0, 0.001)
			_same("it is added", s.material.shader.resource_path.get_file(), "palette_palfx_add.gdshader")
			var at: int = s.get_index()
			_same("it is behind who fires it and before the other", at < _view.sprites_of(p1)[0].get_index() and at > _view.sprites_of(p2)[0].get_index(), true)
	_same("the beam's ticks", beams, range(BEAM_FIRST, BEAM_FIRST + BEAM_TICKS))
	print("EFFECTS the beam of 3000 on %d ticks, player 2's life %d after the three moves" % [beams.size(), p2.life])


# On which ticks each helper is there, that it is drawn on all of them (8000 not on its first, whose frame is empty), and the mask over
# player 2 and on his head; and the last of Demi's over the one it has hit
func _helpers() -> void:
	for state: int in HELPERS:
		_new_round()
		var world = _arena.world
		var p1 = world.players[0]
		var p2 = world.players[1]
		p1.power = 3000
		for i in 2:
			_keys_now[_arena.fight_ticks + 30 + i] = HELPERS[state][0]
		var from := -1
		var there := {} # by the helpers' state, the ticks of the move
		var made := 0
		while world.ticks < 900 and (from < 0 or world.ticks - from < 390) and _arena.halts.is_empty():
			_arena._physics_process(0.0)
			made = maxi(made, world.projectiles.size())
			if from < 0 and p1.state_no == state:
				from = world.ticks
			for h in world.helpers[p1.player_no]:
				var on: Array = there.get_or_add(h.state_no, [])
				on.append(world.ticks - from)
				if not _arena.halts.is_empty():
					break
				_same("%d is drawn on tick %d" % [h.state_no, on[-1]], not _view.sprites_of(h).is_empty(), h.state_no != 8000 or on.size() > 1)
				if h.state_no == 1212 and not _view.sprites_of(h).is_empty():
					_near("the mask's place on tick %d" % on[-1], Vector2(h.pos.x, h.pos.y).distance_to(Vector2(p2.pos.x + 5 * p2.facing, p2.pos.y - 60)), 0.0, 0.01)
				if h.state_no in [1212, 3022] and not _view.sprites_of(h).is_empty():
					_same("%d is over him" % h.state_no, _view.sprites_of(h)[0].get_index() > _view.sprites_of(p2)[0].get_index(), true)
		var last: int = world.ticks - from
		var why: String = "" if _arena.halts.is_empty() else _arena.halts[0]
		_same("%d plays" % state, why, "")
		for s: int in HELPERS[state][1]:
			var ticks := []
			for k: Array in HELPERS[state][1][s]:
				ticks.append_array(range(k[0], k[0] + k[1] if k[1] > 0 else last + 1))
			ticks.sort()
			_same("the ticks of %d" % s, there.get(s, []), ticks)
		_same("no other helper", there.size(), HELPERS[state][1].size())
		_same("its projectiles, and player 2's life", [made, p2.life], HELPERS[state].slice(2))
		print("EFFECTS %d: helpers %s %s" % [state, there.keys(), why])
		_arena.halts.clear()
		_arena._halt_wait = 0


func _new_round() -> void:
	_keys_now.clear()
	_arena._new_world()
	for i in LIMIT:
		if _arena.fight_ticks > 0:
			return
		_arena._physics_process(0.0)


# A character's afterimages, the nearest first
func _images_of(e) -> Array:
	var out := []
	for pair: Array in _view.drawn:
		if pair[0].image != null and pair[0].entity == e:
			out.push_front(pair[1][0])
	return out


# What a sprite shows, and its place and size on the stage whatever the camera does
func _picture(s: Sprite2D) -> Array:
	return [[s.texture, s.region_rect], (s.position - _view.on_screen(0, 0)) / _view._scale, s.scale.x]


func _same(what: String, got, want) -> void:
	_checks += 1
	if got != want:
		_fails.append("%s: %s, not %s" % [what, str(got), str(want)])


func _near(what: String, got: float, want: float, within := 0.1) -> void:
	_checks += 1
	if absf(got - want) > within:
		_fails.append("%s: %.3f, not %.3f" % [what, got, want])
