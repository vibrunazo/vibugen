# The runtime value port's side of runner.gd, written for vibugen (first for spike S1): builds core/value.gd's values
# from a case and reads them back. Harness code, not part of the runtime.
extends RefCounted

const S := preload("res://vibugen_runtime/core/support.gd")
const V := preload("res://vibugen_runtime/core/value.gd")

var unary := {"neg": V.neg, "not": V.bit_not, "blnot": V.blnot, "abs": V.abs_, "exp": V.exp_, "ln": V.ln,
	"cos": V.cos_, "sin": V.sin_, "tan": V.tan_, "acos": V.acos_, "asin": V.asin_, "atan": V.atan_,
	"floor": V.floor_, "ceil": V.ceil_}
var binary := {"mul": V.mul, "div": V.div, "mod": V.mod, "add": V.add, "sub": V.sub, "gt": V.gt, "ge": V.ge,
	"lt": V.lt, "le": V.le, "eq": V.eq, "ne": V.ne, "and": V.bit_and, "xor": V.bit_xor, "or": V.bit_or,
	"bland": V.bland, "blxor": V.blxor, "blor": V.blor, "log": V.log_}


# the same type and the same bits (== takes -0.0 for 0.0)
func _same(a: Array, b: Array) -> bool:
	return a[0] == b[0] and S.f64_bits(a[1]) == S.f64_bits(b[1])


func run_op(op: String, vals: Array, extra: int) -> Array:
	var v1 := V.BV.new(vals[0][0], vals[0][1])
	# the same value on both sides: the port gets the very same object, as an interpreter that shares v2 would
	var v2: V.BV = null
	if vals.size() >= 2:
		v2 = v1 if _same(vals[0], vals[1]) else V.BV.new(vals[1][0], vals[1][1])
	if op == "range":
		V.range_check(v1, v2, V.BV.new(vals[2][0], vals[2][1]), extra)
	elif op == "pow":
		V.pow_(v1, v2, extra == 1)
	elif vals.size() == 2:
		binary[op].call(v1, v2)
	else:
		unary[op].call(v1)
	return [v1.vtype, v1.value]

