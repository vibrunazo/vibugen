# THE SUPPORT FILE AS THE HAND PORT FIRST RAN WITH IT, kept beside that port (spikes/s1/README.md): i32_of takes the low
# 32 bits, and there is no Go NaN or Go sine and cosine. Written for vibugen.
extends RefCounted

const I32_MIN := -2147483648

static var _f := PackedFloat32Array([0.0])
static var _b := PackedByteArray([0, 0, 0, 0, 0, 0, 0, 0])


# float32(x): round a double to the nearest float32.
static func f32(x: float) -> float:
	_f[0] = x
	return _f[0]


# int32 wrap-around of a 64-bit int, as Go's int32 arithmetic.
static func i32(x: int) -> int:
	return ((x + 0x80000000) & 0xFFFFFFFF) - 0x80000000


# int32(f) for a float64 f: truncation toward zero, then the low 32 bits.
static func i32_of(f: float) -> int:
	return i32(int(f))
