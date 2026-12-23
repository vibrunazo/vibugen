# The arena's on-screen display, written for vibugen: the pictures of hud/ put together by hud/hud.json and
# hud/README.md. Everything it shows it reads from the world each frame: life, power, the timer, the wins, the round's
# number and the round's phases. Only how long a word stays and how the lost life shrinks away are its own.
extends Node2D

const World = preload("res://vibugen_runtime/core/world.gd")

const FOLDER := "res://hud/"
const LEFT := 160.0 # the screen's left edge in the window, whose sides are black
const UNIT := 3.0 # the window's pixels to a unit of the 320x240 screen
const TICKS_PER_COUNT := 60 # the timer counts seconds
# In frames, 60 a second whatever the slow motion does:
const LOST_WAIT := 45 # how long the life lost stays whole after the last blow
const LOST_SHRINKS := 0.01 # the share of the bar it gives up a frame after that
const WORD_STAYS := {"fight": 60, "ko": 120, "TIME OVER": 120, "DRAW": 180} # a round's word stays until FIGHT
const WORD_FADES := 10
const TEXT_SIZE := 66 # a word with no picture, in the names' font, as tall as the pictures' letters
const TEXT_OUTLINE := 5.0
const TEXT_BASELINE := 90.0 # in units

var _hud: Dictionary
var _font: Font
var _world: World
var _names: Array = ["", ""]
var _bars := Node2D.new() # all but the words: nobardisplay hides it
var _text := Node2D.new() # a word with no picture
var _fills: Array = [{}, {}] # by side: the sprites life, lost and power
var _marks: Array = [[], []] # by side: the round markers' sprites, the first next to the timer
var _digits: Array = [] # tens, ones
var _word := Sprite2D.new()
var _textures := {}
var _lost := [1.0, 1.0] # by side: where the lost life begins, as a share of the bar
var _life := [1.0, 1.0]
var _waits := [0, 0]
var _round := 0
var _word_now := ""
var _word_age := 0


func _init() -> void:
	texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR # the pictures are drawn at half their size
	_hud = JSON.parse_string(FileAccess.get_file_as_string(FOLDER + "hud.json"))
	_font = load(FOLDER + String(_hud["name"]["font"]))
	add_child(_bars)
	for side in 2:
		_place(_bars, _hud["life"]["frame"], side)
		_place(_bars, _hud["power"]["frame"], side)
		_fills[side] = {"lost": _place(_bars, _hud["life"]["lost"], side), "life": _place(_bars, _hud["life"]["fill"], side),
			"power": _place(_bars, _hud["power"]["fill"], side)}
	var timer: Dictionary = _hud["timer"]
	for i in 2:
		_digits.append(_place(_bars, {"file": timer["digits"][0], "at": timer["at"], "size": timer["size"]}, 0,
			i * timer["step"]))
	_bars.draw.connect(_draw_names)
	_word.centered = false
	_word.scale = Vector2.ONE * UNIT / _hud["pixels_per_unit"]
	add_child(_word)
	add_child(_text)
	_text.draw.connect(_draw_text)


## A new match's world, and each side's name.
func begin(world: World, names: Array) -> void:
	_world = world
	_names = names
	_round = 0
	for side in 2:
		for m: Sprite2D in _marks[side]:
			m.free()
		_marks[side] = []
		for i in world.match_wins[side]:
			_marks[side].append(_place(_bars, _hud["round"]["open"], side, i * _hud["round"]["step"]))
	_bars.queue_redraw()


## Shows the world as it stands, once a frame.
func show_world() -> void:
	_bars.visible = not _world.assert_no_bar_display
	var new_round := _round != _world.round_no
	_round = _world.round_no
	for side in 2:
		var e = _world.players[side]
		var life := clampf(float(e.life) / e.life_max, 0.0, 1.0)
		if new_round or life >= _lost[side]:
			_lost[side] = life
		elif life < _life[side]:
			_waits[side] = LOST_WAIT
		elif _waits[side] > 0:
			_waits[side] -= 1
		else:
			_lost[side] = maxf(life, _lost[side] - LOST_SHRINKS)
		_life[side] = life
		_crop(_fills[side]["life"], _hud["life"], "fill", side, 0.0, life)
		_crop(_fills[side]["lost"], _hud["life"], "lost", side, life, _lost[side])
		_crop(_fills[side]["power"], _hud["power"], "fill", side, 0.0,
			clampf(float(e.power) / float(e.constants["data.power"]), 0.0, 1.0))
		for i in _marks[side].size():
			_marks[side][i].texture = _texture(_hud["round"]["won" if i < _world.wins[side] else "open"]["file"])
	var count := clampi(ceili(float(_world.cur_round_time) / TICKS_PER_COUNT), 0, 99)
	_digits[0].texture = _texture(_hud["timer"]["digits"][count / 10])
	_digits[1].texture = _texture(_hud["timer"]["digits"][count % 10])
	_show_word()


# The word the round calls for: its number once it is called, FIGHT, then how it ended, and DRAW after that when nobody
# won. One at a time.
func _show_word() -> void:
	var w := ""
	if _world.finish_type != 0:
		w = "ko" if _world.finish_type in [World.FT_KO, World.FT_DKO] else "TIME OVER"
		var drawn: bool = _world.win_team < 0 and _world.round_ended()
		if drawn and (_word_now == "DRAW" or _word_now == w and _word_age >= WORD_STAYS[w]):
			w = "DRAW"
	elif _world.fight_display_phase > 0:
		w = "fight"
	elif _world.round_display_phase > 0:
		w = _round_word()
	_word_age = _word_age + 1 if w == _word_now else 0
	_word_now = w
	var left: int = WORD_STAYS[w] - _word_age if WORD_STAYS.has(w) else WORD_FADES
	var pictured: bool = _hud["words"].has(w)
	_word.visible = pictured and left > 0
	_text.visible = not pictured and w != "" and left > 0
	var see := Color(1, 1, 1, clampf(float(left) / WORD_FADES, 0.0, 1.0))
	_word.modulate = see
	_text.modulate = see
	if pictured:
		_word.texture = _texture(_hud["words"][w]["file"])
		_word.position = _screen(_hud["words"][w]["at"][0], _hud["words"][w]["at"][1])
	_text.queue_redraw()


# A round is the final one as IKEMEN GO's fight screen has it (System.roundIsFinal, system.go 1911-1925): not the first,
# each side a win away from the match, and no draw left that would add another
func _round_word() -> String:
	var final: bool = _world.round_no > 1
	for side in 2:
		final = final and _world.wins[side] >= _world.match_wins[side] - 1 and _world.max_draws_reached(side)
	if final:
		return "final_round"
	var w := "round_%d" % _world.round_no
	return w if _hud["words"].has(w) else "ROUND %d" % _world.round_no


# A picture where the file says, or mirrored for player 2, moved outwards by more units if asked
func _place(parent: Node, part: Dictionary, side: int, more := 0.0) -> Sprite2D:
	var s := Sprite2D.new()
	s.centered = false
	s.texture = _texture(part["file"])
	s.scale = Vector2.ONE * UNIT / _hud["pixels_per_unit"]
	s.flip_h = side == 1
	s.position = _screen(_across(part["at"][0] + more, part["size"][0], side), part["at"][1])
	parent.add_child(s)
	return s


# Shows of a bar's picture the shares between two values, 0 where it empties last and 1 where it empties first
func _crop(s: Sprite2D, bar: Dictionary, which: String, side: int, from: float, to: float) -> void:
	s.visible = to > from
	if not s.visible:
		return
	var part: Dictionary = bar[which]
	var ppu: float = _hud["pixels_per_unit"]
	var length: float = bar["span"][1] - bar["span"][0]
	var x: float = bar["span"][1] - to * length if bar["empties_from"] == "left" else bar["span"][0] + from * length
	var width := (to - from) * length
	s.region_enabled = true
	s.region_rect = Rect2((x - part["at"][0]) * ppu, 0, width * ppu, part["size"][1] * ppu)
	s.position = _screen(_across(x, width, side), part["at"][1])


func _across(x: float, width: float, side: int) -> float:
	return x if side == 0 else _hud["screen"][0] - x - width


func _screen(x: float, y: float) -> Vector2:
	return Vector2(LEFT + UNIT * x, UNIT * y)


func _texture(file: String) -> Texture2D:
	if not _textures.has(file):
		_textures[file] = load(FOLDER + file)
	return _textures[file]


# Each name on its baseline, player 2's ending where player 1's begins on the other side, smaller if it is too long
func _draw_names() -> void:
	var n: Dictionary = _hud["name"]
	for side in 2:
		var size := roundi(n["font_size"] * UNIT)
		while size > 1 and _font.get_string_size(_names[side], HORIZONTAL_ALIGNMENT_LEFT, -1, size).x > n["width"] * UNIT:
			size -= 1
		var width := _font.get_string_size(_names[side], HORIZONTAL_ALIGNMENT_LEFT, -1, size).x / UNIT
		_write(_bars, _names[side], _screen(_across(n["at"][0], width, side), n["at"][1]), size, n["outline"] * UNIT)


func _draw_text() -> void:
	if _text.visible:
		var width := _font.get_string_size(_word_now, HORIZONTAL_ALIGNMENT_LEFT, -1, TEXT_SIZE).x / UNIT
		_write(_text, _word_now, _screen((_hud["screen"][0] - width) / 2, TEXT_BASELINE), TEXT_SIZE, TEXT_OUTLINE)


# outline is how far the dark edge reaches on each side, in pixels: a quarter of Godot's outline size, as measured
func _write(on: Node2D, text: String, at: Vector2, size: int, outline: float) -> void:
	on.draw_string_outline(_font, at, text, HORIZONTAL_ALIGNMENT_LEFT, -1, size, roundi(outline * 4),
		Color.html(_hud["name"]["outline_color"]))
	on.draw_string(_font, at, text, HORIZONTAL_ALIGNMENT_LEFT, -1, size, Color.html(_hud["name"]["color"]))
