//go:build go1.22

package cns

import "fmt"

// Constant folding for the Godot backend, by IKEMEN GO's own operators: a constant the backend writes into generated
// code is what IKEMEN GO's interpreter would compute at run time, not a second implementation of its arithmetic.

// Value is an IKEMEN GO value, as BytecodeValue holds it: a tag and a number.
type Value struct{ b BytecodeValue }

// Float, Int and Bool make a value as IKEMEN GO's BytecodeFloat, BytecodeInt and BytecodeBool do: a float is held as
// a float32, and a NaN float is undefined.
func Float(f float32) Value { return Value{BytecodeFloat(f)} }
func Int(i int32) Value     { return Value{BytecodeInt(i)} }
func Bool(b bool) Value     { return Value{BytecodeBool(b)} }

// Undefined is IKEMEN GO's undefined value.
func Undefined() Value { return Value{BytecodeUndefined()} }

// IsFloat, IsInt and IsBool tell the value's tag; IsUndefined, ToF, ToI and ToB read it as BytecodeValue does.
func (v Value) IsFloat() bool     { return v.b.vtype == VT_Float }
func (v Value) IsInt() bool       { return v.b.vtype == VT_Int }
func (v Value) IsBool() bool      { return v.b.vtype == VT_Bool }
func (v Value) IsUndefined() bool { return v.b.IsUndefined() }
func (v Value) ToF() float32      { return v.b.ToF() }
func (v Value) ToI() int32        { return v.b.ToI() }
func (v Value) ToB() bool         { return v.b.ToB() }

// String writes the value's tag and number, for messages.
func (v Value) String() string {
	return fmt.Sprintf("%s:%v", map[ValueType]string{VT_None: "none", VT_Float: "float", VT_Int: "int", VT_Bool: "bool",
		VT_Undefined: "undefined"}[v.b.vtype], v.b.value)
}

// Fold applies the named operator of IKEMEN GO's interpreter to constant operands. The names are the IR's node kinds
// (ir-spec.md section 5) and, for a function, its trigger name: Neg, BitNot, Not, Add, Sub, Mul, Div, Mod, Eq, Ne,
// Lt, Le, Gt, Ge, BitAnd, BitOr, BitXor, And, Or, Xor, Range[], Range[), Range(], Range(), Abs, Exp, Ln, Log, Cos,
// Sin, Tan, Acos, Asin, Atan, Floor and Ceil. Pow is not folded: IKEMEN GO's depends on the running character's
// version. A division or modulus by 0 is refused: IKEMEN GO logs it, and its result is undefined.
func Fold(op string, args ...Value) (Value, error) {
	var be BytecodeExp
	want := map[string]int{"Neg": 1, "BitNot": 1, "Not": 1, "Abs": 1, "Exp": 1, "Ln": 1, "Cos": 1, "Sin": 1, "Tan": 1,
		"Acos": 1, "Asin": 1, "Atan": 1, "Floor": 1, "Ceil": 1, "Add": 2, "Sub": 2, "Mul": 2, "Div": 2, "Mod": 2,
		"Eq": 2, "Ne": 2, "Lt": 2, "Le": 2, "Gt": 2, "Ge": 2, "BitAnd": 2, "BitOr": 2, "BitXor": 2, "And": 2, "Or": 2,
		"Xor": 2, "Log": 2, "Range[]": 3, "Range[)": 3, "Range(]": 3, "Range()": 3}
	n, ok := want[op]
	if !ok {
		return Value{}, fmt.Errorf("fold: %s is not an operator IKEMEN GO folds here", op)
	}
	if len(args) != n {
		return Value{}, fmt.Errorf("fold: %s takes %d operands, not %d", op, n, len(args))
	}
	if (op == "Div" && args[1].ToF() == 0) || (op == "Mod" && args[1].ToI() == 0) {
		return Value{}, fmt.Errorf("fold: %s by 0", op)
	}
	v := args[0].b
	var w, x BytecodeValue
	if n > 1 {
		w = args[1].b
	}
	if n > 2 {
		x = args[2].b
	}
	switch op {
	case "Neg":
		be.neg(&v)
	case "BitNot":
		be.not(&v)
	case "Not":
		be.blnot(&v)
	case "Abs":
		be.abs(&v)
	case "Exp":
		be.exp(&v)
	case "Ln":
		be.ln(&v)
	case "Cos":
		be.cos(&v)
	case "Sin":
		be.sin(&v)
	case "Tan":
		be.tan(&v)
	case "Acos":
		be.acos(&v)
	case "Asin":
		be.asin(&v)
	case "Atan":
		be.atan(&v)
	case "Floor":
		be.floor(&v)
	case "Ceil":
		be.ceil(&v)
	case "Add":
		be.add(&v, w)
	case "Sub":
		be.sub(&v, w)
	case "Mul":
		be.mul(&v, w)
	case "Div":
		be.div(&v, w)
	case "Mod":
		be.mod(&v, w)
	case "Eq":
		be.eq(&v, w)
	case "Ne":
		be.ne(&v, w)
	case "Lt":
		be.lt(&v, w)
	case "Le":
		be.le(&v, w)
	case "Gt":
		be.gt(&v, w)
	case "Ge":
		be.ge(&v, w)
	case "BitAnd":
		be.and(&v, w)
	case "BitOr":
		be.or(&v, w)
	case "BitXor":
		be.xor(&v, w)
	case "And":
		be.bland(&v, w)
	case "Or":
		be.blor(&v, w)
	case "Xor":
		be.blxor(&v, w)
	case "Log":
		be.log(&v, w)
	case "Range[]":
		be.rangeCheck(&v, w, x, OC_range_ii)
	case "Range[)":
		be.rangeCheck(&v, w, x, OC_range_ie)
	case "Range(]":
		be.rangeCheck(&v, w, x, OC_range_ei)
	case "Range()":
		be.rangeCheck(&v, w, x, OC_range_ee)
	}
	return Value{v}, nil
}
