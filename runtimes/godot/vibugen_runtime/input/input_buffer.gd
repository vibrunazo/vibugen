# A character's input buffer: how long each key has been held or not, and what a command step's key reads from that.
# IKEMEN GO's InputBuffer (input.go 673-1776: Reset, updateInputTime, State, StateCharge), ported for vibugen under
# IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# IKEMEN GO also counts L and R. They are B and F by the facing, and only keys the scope refuses (L, R and their
# diagonals) read them, so they are not kept. A charge after "/" (StateCharge for a key held, not released) is IKEMEN
# GO's only, and so are L, R, their diagonals and N: the buffer stops on them (core/unported.gd).
extends RefCounted

const CommandKey := preload("res://vibugen_runtime/input/command_key.gd")
const InputReader := preload("res://vibugen_runtime/input/input_reader.gd")
const S := preload("res://vibugen_runtime/core/support.gd")
const Unported := preload("res://vibugen_runtime/core/unported.gd")

var reader := InputReader.new()

# Each key's time held (1, 2, ...) or not held (-1, -2, ...) up to this tick, and its value a tick before: IKEMEN GO's
# Ub, Db, Bb, Fb, Nb (no direction held) and Up .. Np, and for the buttons ab .. mb and ap .. mp.
var u_buf := 0
var d_buf := 0
var b_buf := 0
var f_buf := 0
var n_buf := 0
var u_prev := 0
var d_prev := 0
var b_prev := 0
var f_prev := 0
var n_prev := 0
var button_buf := PackedInt32Array([0, 0, 0, 0, 0, 0, 0, 0, 0, 0]) # a b c x y z s d w m
var button_prev := PackedInt32Array([0, 0, 0, 0, 0, 0, 0, 0, 0, 0])

# What each key that a command names reads this tick, worked out once for every list on this buffer. Vibugen's own shortcut: IKEMEN
# GO's Step asks State for each key of each command. Whatever changes the times above works the readings out again.
var readings := PackedInt32Array()
var _named: Array[CommandKey] = [] # the key of each reading
var _places := {} # a key's number, "~" and "$", to its place in the two


# The place of a key's reading. A key that is IKEMEN GO's only has none: it stops the run when its turn comes, not before.
func place_of(k: CommandKey) -> int:
	if CommandKey.is_ikemen_only(k.key):
		return -1
	var form := k.key << 2 | int(k.tilde) << 1 | int(k.dollar)
	if not _places.has(form):
		_places[form] = _named.size()
		_named.append(k)
		readings.append(state(k.key, k.tilde, k.dollar))
	return _places[form]


func _read_keys() -> void:
	for i in _named.size():
		var k := _named[i]
		readings[i] = state(k.key, k.tilde, k.dollar)


func reset() -> void:
	u_buf = 0
	d_buf = 0
	b_buf = 0
	f_buf = 0
	n_buf = 0
	u_prev = 0
	d_prev = 0
	b_prev = 0
	f_prev = 0
	n_prev = 0
	button_buf.fill(0)
	button_prev.fill(0)
	reader.reset()
	_read_keys()


# updateInputTime: the directions as they reach the buffer, and the buttons as bits, a in bit 0 to m in bit 9.
func update_input_time(u: bool, d: bool, b: bool, f: bool, buttons: int) -> void:
	u_prev = u_buf
	d_prev = d_buf
	b_prev = b_buf
	f_prev = f_buf
	n_prev = n_buf
	button_prev = button_buf.duplicate()
	u_buf = _advance(u, u_buf)
	d_buf = _advance(d, d_buf)
	b_buf = _advance(b, b_buf)
	f_buf = _advance(f, f_buf)
	n_buf = _advance(not (u or d or b or f), n_buf)
	for i in 10:
		button_buf[i] = _advance(buttons & (1 << i) != 0, button_buf[i])
	_read_keys()


static func _advance(held: bool, buf: int) -> int:
	if held != (buf > 0):
		return 1 if held else -1
	return buf + 1 if held else buf - 1


# State: what a step's key reads this tick. A press or a release is 1 on the tick it happens; a key held ("/") reads
# above 0 while it is held.
func state(key: int, tilde: bool, dollar: bool) -> int:
	if CommandKey.is_ikemen_only(key):
		Unported.written("command.key", "command key %d (IKEMEN GO's only)" % key)
		return 0
	# a direction held alone: its time held, while each other direction's time not held is longer
	if not tilde and not dollar:
		match key:
			CommandKey.U:
				return mini(-maxi(b_buf, maxi(d_buf, f_buf)), u_buf)
			CommandKey.D:
				return mini(-maxi(b_buf, maxi(u_buf, f_buf)), d_buf)
			CommandKey.B:
				return mini(-maxi(d_buf, maxi(u_buf, f_buf)), b_buf)
			CommandKey.F:
				return mini(-maxi(d_buf, maxi(u_buf, b_buf)), f_buf)
			CommandKey.UF:
				return mini(-maxi(d_buf, b_buf), mini(u_buf, f_buf))
			CommandKey.UB:
				return mini(-maxi(d_buf, f_buf), mini(u_buf, b_buf))
			CommandKey.DF:
				return mini(-maxi(u_buf, b_buf), mini(d_buf, f_buf))
			CommandKey.DB:
				return mini(-maxi(u_buf, f_buf), mini(d_buf, b_buf))
	# "$", held, "the backward compatible way" (IKEMEN GO's comment): while the key's directions are held, the time
	# since any direction changed
	if not tilde and dollar:
		var held := false
		match key:
			CommandKey.U:
				held = u_buf > 0
			CommandKey.D:
				held = d_buf > 0
			CommandKey.B:
				held = b_buf > 0
			CommandKey.F:
				held = f_buf > 0
			CommandKey.UB:
				held = u_buf > 0 and b_buf > 0
			CommandKey.UF:
				held = u_buf > 0 and f_buf > 0
			CommandKey.DB:
				held = d_buf > 0 and b_buf > 0
			CommandKey.DF:
				held = d_buf > 0 and f_buf > 0
		if held:
			return mini(mini(absi(u_buf), absi(d_buf)), mini(absi(b_buf), absi(f_buf)))
	# a direction released, once it is not held or was held a tick before
	if tilde and not dollar:
		match key:
			CommandKey.U:
				if u_buf < 0 or u_prev > 0:
					return -mini(-maxi(b_buf, maxi(d_buf, f_buf)), u_buf)
			CommandKey.D:
				if d_buf < 0 or d_prev > 0:
					return -mini(-maxi(b_buf, maxi(u_buf, f_buf)), d_buf)
			CommandKey.B:
				if b_buf < 0 or b_prev > 0:
					return -mini(-maxi(d_buf, maxi(u_buf, f_buf)), b_buf)
			CommandKey.F:
				if f_buf < 0 or f_prev > 0:
					return -mini(-maxi(d_buf, maxi(u_buf, b_buf)), f_buf)
			CommandKey.UF:
				if (u_buf < 0 or u_prev > 0) and (f_buf < 0 or f_prev > 0):
					return -mini(-maxi(d_buf, b_buf), mini(u_buf, f_buf))
			CommandKey.UB:
				if (u_buf < 0 or u_prev > 0) and (b_buf < 0 or b_prev > 0):
					return -mini(-maxi(d_buf, f_buf), mini(u_buf, b_buf))
			CommandKey.DF:
				if (d_buf < 0 or d_prev > 0) and (f_buf < 0 or f_prev > 0):
					return -mini(-maxi(u_buf, b_buf), mini(d_buf, f_buf))
			CommandKey.DB:
				if (d_buf < 0 or d_prev > 0) and (b_buf < 0 or b_prev > 0):
					return -mini(-maxi(u_buf, f_buf), mini(d_buf, b_buf))
	# "$", released, the backward compatible way: the time not held, or while still held, since another direction
	# changed
	if tilde and dollar:
		match key:
			CommandKey.U:
				if u_buf < 0 or u_prev > 0:
					if u_buf < 0:
						return -u_buf
					return mini(absi(d_buf), mini(absi(b_buf), absi(f_buf)))
			CommandKey.D:
				if d_buf < 0 or d_prev > 0:
					if d_buf < 0:
						return -d_buf
					return mini(absi(u_buf), mini(absi(b_buf), absi(f_buf)))
			CommandKey.B:
				if b_buf < 0 or b_prev > 0:
					if b_buf < 0:
						return -b_buf
					return mini(absi(u_buf), mini(absi(d_buf), absi(f_buf)))
			CommandKey.F:
				if f_buf < 0 or f_prev > 0:
					if f_buf < 0:
						return -f_buf
					return mini(absi(u_buf), mini(absi(d_buf), absi(b_buf)))
			CommandKey.UB:
				if (u_buf < 0 or u_prev > 0) and (b_buf < 0 or b_prev > 0):
					if u_buf < 0 or b_buf < 0:
						return -mini(u_buf, b_buf)
					return mini(absi(d_buf), absi(f_buf))
			CommandKey.UF:
				if (u_buf < 0 or u_prev > 0) and (f_buf < 0 or f_prev > 0):
					if u_buf < 0 or f_buf < 0:
						return -mini(u_buf, f_buf)
					return mini(absi(d_buf), absi(b_buf))
			CommandKey.DB:
				if (d_buf < 0 or d_prev > 0) and (b_buf < 0 or b_prev > 0):
					if d_buf < 0 or b_buf < 0:
						return -mini(d_buf, b_buf)
					return mini(absi(u_buf), absi(f_buf))
			CommandKey.DF:
				if (d_buf < 0 or d_prev > 0) and (f_buf < 0 or f_prev > 0):
					if d_buf < 0 or f_buf < 0:
						return -mini(d_buf, f_buf)
					return mini(absi(u_buf), absi(b_buf))
	# a button: its time held, or released, its time not held once it is not held or was held a tick before
	if key >= CommandKey.BUTTON_A:
		var i := key - CommandKey.BUTTON_A
		if not tilde:
			return button_buf[i]
		if button_buf[i] < 0 or button_prev[i] > 0:
			return -button_buf[i]
	return 0


# StateCharge: how long a released key was held before its release, for a charge ("~30").
func state_charge(key: int, tilde: bool, dollar: bool) -> int:
	if CommandKey.is_ikemen_only(key) or not tilde:
		Unported.written("command.charge_held", "a charge on key %d held, not released (IKEMEN GO's only)" % key)
		return 0
	if dollar:
		# the direction, alone or in a diagonal: its time held a tick before
		match key:
			CommandKey.U:
				return u_prev
			CommandKey.D:
				return d_prev
			CommandKey.B:
				return b_prev
			CommandKey.F:
				return f_prev
			CommandKey.UF:
				return mini(u_prev, f_prev)
			CommandKey.UB:
				return mini(u_prev, b_prev)
			CommandKey.DF:
				return mini(d_prev, f_prev)
			CommandKey.DB:
				return mini(d_prev, b_prev)
	else:
		# the direction alone: its time held a tick before, while each other direction's time not held is longer,
		# a direction pressed this tick not counting
		match key:
			CommandKey.U:
				return _charge(maxi(_recent(b_buf), maxi(_recent(d_buf), _recent(f_buf))), u_prev)
			CommandKey.D:
				return _charge(maxi(_recent(u_buf), maxi(_recent(b_buf), _recent(f_buf))), d_prev)
			CommandKey.B:
				return _charge(maxi(_recent(u_buf), maxi(_recent(d_buf), _recent(f_buf))), b_prev)
			CommandKey.F:
				return _charge(maxi(_recent(u_buf), maxi(_recent(d_buf), _recent(b_buf))), f_prev)
			CommandKey.UF:
				return _charge(maxi(_recent(d_buf), _recent(b_buf)), mini(u_prev, f_prev))
			CommandKey.UB:
				return _charge(maxi(_recent(d_buf), _recent(f_buf)), mini(u_prev, b_prev))
			CommandKey.DB:
				return _charge(maxi(_recent(u_buf), _recent(f_buf)), mini(d_prev, b_prev))
			CommandKey.DF:
				return _charge(maxi(_recent(u_buf), _recent(b_buf)), mini(d_prev, f_prev))
	if key >= CommandKey.BUTTON_A:
		return button_prev[key - CommandKey.BUTTON_A]
	return 0


# ignoreRecent: a direction pressed this tick counts as never held.
static func _recent(buf: int) -> int:
	return S.I32_MIN if buf == 1 else buf


# Max(0, Min(-conflict, held)). When every conflicting direction was pressed this tick, IKEMEN GO negates MinInt32,
# which wraps to MinInt32: the charge reads 0.
static func _charge(conflict: int, held: int) -> int:
	return maxi(0, mini(S.i32(-conflict), held))
