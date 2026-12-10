# Go's int32 and float32 arithmetic in GDScript, whose int is 64-bit and whose float is a double. Written for vibugen,
# shared by the hand port and the machine port of spike S1; except go_sin, go_cos and their helpers, a port of Go's
# math package (src/math/sin.go, trig_reduce.go, and math/bits' Mul64, Add64 and LeadingZeros64), under Go's BSD
# licence (spikes/s1/LICENCE-Go.txt).
extends RefCounted

const I32_MIN := -2147483648
const I32_MAX := 2147483647

static var _f := PackedFloat32Array([0.0])
static var _b := PackedByteArray([0, 0, 0, 0, 0, 0, 0, 0])


# float32(x): round a double to the nearest float32.
static func f32(x: float) -> float:
	_f[0] = x
	return _f[0]


# int32 wrap-around of a 64-bit int, as Go's int32 arithmetic.
static func i32(x: int) -> int:
	return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


# int32(f) for a float64 f, as Go compiles it on amd64 (CVTTSD2SL): truncation toward zero, and MinInt32 for NaN or
# a value outside int32.
static func i32_of(f: float) -> int:
	if is_nan(f) or f >= 2147483648.0 or f <= -2147483649.0:
		return I32_MIN
	return int(f)


static func f64_from_bits(u: int) -> float:
	_b.encode_s64(0, u)
	return _b.decode_double(0)


static func f64_bits(f: float) -> int:
	_b.encode_double(0, f)
	return _b.decode_s64(0)


# math.NaN(): Go's NaN has the payload 1.
static var GO_NAN := f64_from_bits(0x7FF8000000000001)


# ---- Go's math.Sin and math.Cos, for bit-equal results (Godot's reduce large arguments otherwise) ----

static var _SIN := [f64_from_bits(0x3de5d8fd1fd19ccd), f64_from_bits(-4730215684050968739), f64_from_bits(0x3ec71de3567d48a1),
	f64_from_bits(-4671919876305068285), f64_from_bits(0x3f8111111110f7d0), f64_from_bits(-4628199217061079736)]
static var _COS := [f64_from_bits(-4780295810321081701), f64_from_bits(0x3e21ee9d7b4e3f05), f64_from_bits(-4714566980010751034),
	f64_from_bits(0x3efa01a019c844f5), f64_from_bits(-4659324094485803119), f64_from_bits(0x3fa555555555554b)]
static var _PI4A := f64_from_bits(0x3fe921fb40000000)
static var _PI4B := f64_from_bits(0x3e64442d00000000)
static var _PI4C := f64_from_bits(0x3ce8469898cc5170)
static var _PI4 := f64_from_bits(0x3fe921fb54442d18)
static var _4_PI := f64_from_bits(0x3ff45f306dc9c883)
const _REDUCE_THRESHOLD := 536870912.0
const _M_PI4 := [1, 5040379952546458195, -554312585572664447, -5276763892624187261, -242412250269775165,
	7946843935494350272, 905889640498799673, -271387810574676355, -3385462365541201655, -3226582509936509822,
	8296664548579374057, 4109744767560208502, 4607516669194743839, -2423460969061230018, -2707510419574615186,
	-7022098299024845734, -1562901285013036298, 8795094592981902804, -2884908082597807600, -6051042886442100905]


# x >> n for a uint64 held in an int
static func _lsr(x: int, n: int) -> int:
	if n <= 0:
		return x
	if n >= 64:
		return 0
	return (x >> n) & ((1 << (64 - n)) - 1)


static func _lsl(x: int, n: int) -> int:
	if n >= 64:
		return 0
	return x << n


# bits.Mul64: the high and low words of x * y
static func _mul64(x: int, y: int) -> Array:
	var mask32 := 0xFFFFFFFF
	var x0 := x & mask32
	var x1 := _lsr(x, 32)
	var y0 := y & mask32
	var y1 := _lsr(y, 32)
	var w0 := x0 * y0
	var t := x1 * y0 + _lsr(w0, 32)
	var w1 := t & mask32
	var w2 := _lsr(t, 32)
	w1 += x0 * y1
	return [x1 * y1 + w2 + _lsr(w1, 32), x * y]


# bits.Add64: the sum and the carry out
static func _add64(x: int, y: int, carry: int) -> Array:
	var sum := x + y + carry
	return [sum, _lsr((x & y) | ((x | y) & ~sum), 63)]


static func _leading_zeros64(x: int) -> int:
	if x == 0:
		return 64
	var n := 0
	while x > 0:  # the top bit is clear while the int is positive
		x <<= 1
		n += 1
	return n


static func _trig_reduce(x: float) -> Array:
	if x < _PI4:
		return [0, x]
	var ix := f64_bits(x)
	var exp := (_lsr(ix, 52) & 0x7FF) - 1023 - 52
	ix &= ~(0x7FF << 52)
	ix |= 1 << 52
	var digit := (exp + 61) / 64
	var bitshift := (exp + 61) % 64
	var z0 := _lsl(_M_PI4[digit], bitshift) | _lsr(_M_PI4[digit + 1], 64 - bitshift)
	var z1 := _lsl(_M_PI4[digit + 1], bitshift) | _lsr(_M_PI4[digit + 2], 64 - bitshift)
	var z2 := _lsl(_M_PI4[digit + 2], bitshift) | _lsr(_M_PI4[digit + 3], 64 - bitshift)
	var z2hi: int = _mul64(z2, ix)[0]
	var m1 := _mul64(z1, ix)
	var z0lo := z0 * ix
	var a := _add64(m1[1], z2hi, 0)
	var lo: int = a[0]
	var hi: int = _add64(z0lo, m1[0], a[1])[0]
	var j := _lsr(hi, 61)
	hi = _lsl(hi, 3) | _lsr(lo, 61)
	var lz := _leading_zeros64(hi)
	var e := 1023 - (lz + 1)
	hi = _lsl(hi, lz + 1) | _lsr(lo, 64 - (lz + 1))
	hi = _lsr(hi, 64 - 52)
	hi |= e << 52
	var z := f64_from_bits(hi)
	if j & 1 == 1:
		j += 1
		j &= 7
		z -= 1
	return [j, z * _PI4]


static func _poly_sin(z: float, zz: float) -> float:
	return z + z * zz * ((((((_SIN[0] * zz) + _SIN[1]) * zz + _SIN[2]) * zz + _SIN[3]) * zz + _SIN[4]) * zz + _SIN[5])


static func _poly_cos(zz: float) -> float:
	return 1.0 - 0.5 * zz + zz * zz * ((((((_COS[0] * zz) + _COS[1]) * zz + _COS[2]) * zz + _COS[3]) * zz + _COS[4]) * zz + _COS[5])


static func _octant(x: float) -> Array:
	var j: int
	var z: float
	if x >= _REDUCE_THRESHOLD:
		var r := _trig_reduce(x)
		j = r[0]
		z = r[1]
	else:
		j = int(x * _4_PI)
		var y := float(j)
		if j & 1 == 1:
			j += 1
			y += 1
		j &= 7
		z = ((x - y * _PI4A) - y * _PI4B) - y * _PI4C
	return [j, z]


static func go_cos(x: float) -> float:
	if is_nan(x) or is_inf(x):
		return GO_NAN
	var sign := false
	x = absf(x)
	var r := _octant(x)
	var j: int = r[0]
	var z: float = r[1]
	if j > 3:
		j -= 4
		sign = not sign
	if j > 1:
		sign = not sign
	var zz := z * z
	var y := _poly_sin(z, zz) if j == 1 or j == 2 else _poly_cos(zz)
	return -y if sign else y


static func go_sin(x: float) -> float:
	if x == 0 or is_nan(x):
		return x
	if is_inf(x):
		return GO_NAN
	var sign := false
	if x < 0:
		x = -x
		sign = true
	var r := _octant(x)
	var j: int = r[0]
	var z: float = r[1]
	if j > 3:
		sign = not sign
		j -= 4
	var zz := z * z
	var y := _poly_cos(zz) if j == 1 or j == 2 else _poly_sin(z, zz)
	return -y if sign else y


static func f32_bits(f: float) -> int:
	_b.encode_float(0, f)
	return _b.decode_u32(0)


static func f32_from_bits(u: int) -> float:
	_b.encode_u32(0, u)
	return _b.decode_float(0)


static func f64_bits_hex(f: float) -> String:
	_b.encode_double(0, f)
	return "%08x.%08x" % [_b.decode_u32(4), _b.decode_u32(0)]


static func f64_from_hex(hi_lo: String) -> float:
	var parts := hi_lo.split(".")
	_b.encode_u32(4, parts[0].hex_to_int())
	_b.encode_u32(0, parts[1].hex_to_int())
	return _b.decode_double(0)


static func f32_hex(f: float) -> String:
	return "%08x" % f32_bits(f)


static func f32_from_hex(h: String) -> float:
	return f32_from_bits(h.hex_to_int())


# ---- what the translator's output calls (spikes/s1/translate) ----

# x << n for Go's sized ints: 0 once n reaches the width (the caller wraps the result).
static func shl(x: int, n: int, width: int) -> int:
	if n >= width:
		return 0
	return x << n


# x >> n: past the width Go gives the sign (or 0 for an unsigned value, held non-negative).
static func shr(x: int, n: int, width: int) -> int:
	return x >> mini(n, 63)


# x >> n for a uint64 held in an int.
static func lsr64(x: int, n: int) -> int:
	return _lsr(x, n)


# int64(f) as Go compiles it on amd64 (CVTTSD2SQ): MinInt64 for NaN or a value outside int64.
static func i64_of(f: float) -> int:
	if is_nan(f) or f >= 9223372036854775808.0 or f < -9223372036854775808.0:
		return -9223372036854775807 - 1
	return int(f)


static func i16(x: int) -> int:
	return ((x + 0x8000) & 0xFFFF) - 0x8000


static func i8(x: int) -> int:
	return ((x + 0x80) & 0xFF) - 0x80


# math.Asin and math.Acos: NaN outside [-1, 1], where Godot's clamp the argument.
static func go_asin(x: float) -> float:
	return asin(x) if absf(x) <= 1.0 else GO_NAN


static func go_acos(x: float) -> float:
	return acos(x) if absf(x) <= 1.0 else GO_NAN


# Where the translator refused a construct: the output says so where it is reached.
static func refused(what: String) -> Variant:
	push_error("refused by the translator: " + what)
	return null


static func go_panic(v: Variant) -> void:
	push_error("panic: " + str(v))
