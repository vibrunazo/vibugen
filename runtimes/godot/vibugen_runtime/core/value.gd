# A port by hand of IKEMEN GO v1.0.0's BytecodeValue and its operators (src/bytecode.go 75-83, 1086-1186, 1346-1788,
# and Min, Abs, Pow and Btoi from src/common.go), first written for spike S1. The generated code's fallback where a
# value may be undefined or its type is known only at run time. A port of IKEMEN GO's code: under IKEMEN GO's MIT
# licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).
#
# Go copies a BytecodeValue when it passes one by value; here v2 and v3 are references that no operator writes, and
# copy() is used where Go assigns one value to another variable.
extends RefCounted

const S := preload("res://vibugen_runtime/core/support.gd")

const VT_NONE := 0
const VT_FLOAT := 1
const VT_INT := 2
const VT_BOOL := 3
const VT_UNDEFINED := 4

const OC_RANGE_II := 0
const OC_RANGE_IE := 1
const OC_RANGE_EI := 2
const OC_RANGE_EE := 3


class BV:
	var vtype: int
	var value: float

	func _init(t: int = 0, v: float = 0.0) -> void:
		vtype = t
		value = v

	func copy() -> BV:
		return BV.new(vtype, value)

	func is_none() -> bool:
		return vtype == VT_NONE

	func is_undefined() -> bool:
		return vtype == VT_UNDEFINED or is_nan(value)

	func to_f() -> float:
		if is_undefined():
			return 0.0
		return S.f32(value)

	func to_i() -> int:
		if is_undefined():
			return 0
		return S.i32_of(value)

	func to_b() -> bool:
		if is_undefined() or value == 0.0:
			return false
		return true

	func set_f(f: float) -> void:
		if is_nan(f):
			set_undefined()
		else:
			vtype = VT_FLOAT
			value = f

	func set_i(i: int) -> void:
		vtype = VT_INT
		value = float(i)

	func set_b(b: bool) -> void:
		vtype = VT_BOOL
		value = 1.0 if b else 0.0

	func set_undefined() -> void:
		vtype = VT_UNDEFINED
		value = S.GO_NAN  # math.NaN()'s bits, fix 1


static func is_float_op(a: BV, b: BV) -> bool:
	return mini(a.vtype, b.vtype) == VT_FLOAT


static func neg(v: BV) -> void:
	if v.vtype == VT_FLOAT:
		v.value *= -1
	else:
		v.set_i(S.i32(-v.to_i()))


static func bit_not(v: BV) -> void:
	v.set_i(~v.to_i())


static func blnot(v: BV) -> void:
	if v.is_undefined():
		return
	v.set_b(not v.to_b())


# old: the character is older than MUGEN 1.0 and not IKEMEN GO's (sys.cgi[pn] in Go)
static func pow_(v1: BV, v2: BV, old: bool) -> void:
	if is_float_op(v1, v2) or v2.to_f() < 0:
		v1.set_f(S.f32(pow(v1.to_f(), v2.to_f())))
	else:
		var i1 := v1.to_i()
		var i2 := v2.to_i()
		var hb := -1
		while ((i2 & 0xFFFFFFFF) >> (hb + 1)) != 0:
			hb += 1
		var i := 1
		var tmp := i1
		var bit := 0
		while bit <= hb:
			var shift := bit
			if old and bit != hb:
				shift = (hb - 1) - bit
			if i2 & (1 << shift) != 0:
				i = S.i32(i * tmp)
			tmp = S.i32(tmp * tmp)
			bit += 1
		v1.set_i(i)


static func mul(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_f(S.f32(v1.to_f() * v2.to_f()))
	else:
		v1.set_i(S.i32(v1.to_i() * v2.to_i()))


static func div(v1: BV, v2: BV) -> void:
	if v2.to_f() == 0:
		v1.set_undefined()
	elif is_float_op(v1, v2):
		v1.set_f(S.f32(v1.to_f() / v2.to_f()))
	else:
		v1.set_i(S.i32(v1.to_i() / v2.to_i()))


static func mod(v1: BV, v2: BV) -> void:
	if v2.to_i() == 0:
		v1.set_undefined()
	else:
		v1.set_i(S.i32(v1.to_i() % v2.to_i()))


static func add(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_f(S.f32(v1.to_f() + v2.to_f()))
	else:
		v1.set_i(S.i32(v1.to_i() + v2.to_i()))


static func sub(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_f(S.f32(v1.to_f() - v2.to_f()))
	else:
		v1.set_i(S.i32(v1.to_i() - v2.to_i()))


static func gt(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() > v2.to_f())
	else:
		v1.set_b(v1.to_i() > v2.to_i())


static func ge(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() >= v2.to_f())
	else:
		v1.set_b(v1.to_i() >= v2.to_i())


static func lt(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() < v2.to_f())
	else:
		v1.set_b(v1.to_i() < v2.to_i())


static func le(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() <= v2.to_f())
	else:
		v1.set_b(v1.to_i() <= v2.to_i())


static func range_check(v1: BV, lo: BV, hi: BV, op: int) -> void:
	if v1.is_undefined() or lo.is_undefined() or hi.is_undefined():
		v1.set_undefined()
		return
	var min_pass: bool
	var max_pass: bool
	if mini(v1.vtype, mini(lo.vtype, hi.vtype)) == VT_FLOAT:
		var v := v1.to_f()
		min_pass = v >= lo.to_f() if op == OC_RANGE_II or op == OC_RANGE_IE else v > lo.to_f()
		max_pass = v <= hi.to_f() if op == OC_RANGE_II or op == OC_RANGE_EI else v < hi.to_f()
	else:
		var v := v1.to_i()
		min_pass = v >= lo.to_i() if op == OC_RANGE_II or op == OC_RANGE_IE else v > lo.to_i()
		max_pass = v <= hi.to_i() if op == OC_RANGE_II or op == OC_RANGE_EI else v < hi.to_i()
	v1.set_b(min_pass and max_pass)


static func eq(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() == v2.to_f())
	else:
		v1.set_b(v1.to_i() == v2.to_i())


static func ne(v1: BV, v2: BV) -> void:
	if is_float_op(v1, v2):
		v1.set_b(v1.to_f() != v2.to_f())
	else:
		v1.set_b(v1.to_i() != v2.to_i())


static func bit_and(v1: BV, v2: BV) -> void:
	v1.set_i(v1.to_i() & v2.to_i())


static func bit_xor(v1: BV, v2: BV) -> void:
	v1.set_i(v1.to_i() ^ v2.to_i())


static func bit_or(v1: BV, v2: BV) -> void:
	v1.set_i(v1.to_i() | v2.to_i())


static func bland(v1: BV, v2: BV) -> void:
	v1.set_b(v1.to_b() and v2.to_b())


static func blxor(v1: BV, v2: BV) -> void:
	v1.set_b(v1.to_b() != v2.to_b())


static func blor(v1: BV, v2: BV) -> void:
	v1.set_b(v1.to_b() or v2.to_b())


static func abs_(v1: BV) -> void:
	if v1.is_undefined():
		return
	if v1.vtype == VT_FLOAT:
		v1.value = absf(v1.value)
	else:
		v1.set_i(S.i32(absi(v1.to_i())))


static func exp_(v1: BV) -> void:
	v1.set_f(S.f32(exp(v1.value)))


static func ln(v1: BV) -> void:
	if v1.value <= 0:
		v1.set_undefined()
	else:
		v1.set_f(S.f32(log(v1.value)))


static func log_(v1: BV, v2: BV) -> void:
	if v1.value <= 0 or v2.value <= 0:
		v1.set_undefined()
	else:
		v1.set_f(S.f32(log(v2.value) / log(v1.value)))


static func cos_(v1: BV) -> void:
	if v1.is_undefined():
		return
	v1.set_f(S.f32(S.go_cos(v1.value)))  # fix 2: Go's own cosine


static func sin_(v1: BV) -> void:
	if v1.is_undefined():
		return
	v1.set_f(S.f32(S.go_sin(v1.value)))  # fix 3: Go's own sine


static func tan_(v1: BV) -> void:
	if v1.is_undefined():
		return
	v1.set_f(S.f32(tan(v1.value)))


static func acos_(v1: BV) -> void:
	if v1.is_undefined():
		return
	# fix 4: Godot's acos clamps its argument to [-1, 1]; Go's gives NaN outside it
	v1.set_f(S.f32(acos(v1.value)) if absf(v1.value) <= 1.0 else NAN)


static func asin_(v1: BV) -> void:
	if v1.is_undefined():
		return
	# fix 5: as acos
	v1.set_f(S.f32(asin(v1.value)) if absf(v1.value) <= 1.0 else NAN)


static func atan_(v1: BV) -> void:
	if v1.is_undefined():
		return
	v1.set_f(S.f32(atan(v1.value)))


static func floor_(v1: BV) -> void:
	if v1.is_undefined():
		return
	if v1.vtype == VT_FLOAT:
		var f := floorf(v1.value)
		if is_nan(f):
			v1.set_undefined()
		else:
			v1.set_i(S.i32_of(f))


static func ceil_(v1: BV) -> void:
	if v1.is_undefined():
		return
	if v1.vtype == VT_FLOAT:
		var f := ceilf(v1.value)
		if is_nan(f):
			v1.set_undefined()
		else:
			v1.set_i(S.i32_of(f))
