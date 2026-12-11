# Go's int32 and float32 arithmetic in GDScript, whose int is 64-bit and whose float is a double: the one rounding form
# every runtime function uses (plan 6.2, 7.4). Written for vibugen in spike S1. The math functions are Godot's own
# (plan 7.4, "Math functions"; docs/vibugen-vs-ikemen.md says where they differ from Go's).
extends RefCounted

const I32_MIN := -2147483648
const I32_MAX := 2147483647

static var _f := PackedFloat32Array([0.0])
# Negative zero for generated code. GDScript 4.7 keeps one constant for 0.0 and -0.0 within a function (the first it
# meets; the initialiser of a script's static variables is one function too), so generated code never writes the
# literal -0.0, and this variable is computed from a variable, not written as a constant.
static var NEG_ZERO := _negative_zero()
static var _b := PackedByteArray([0, 0, 0, 0, 0, 0, 0, 0])


static func _negative_zero() -> float:
	var zero := 0.0
	return -zero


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
