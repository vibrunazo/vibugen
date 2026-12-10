// Copied verbatim from IKEMEN GO v1.0.0, src/bytecode.go and src/common.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these; the oracle links them
// as they are.

package main

import "math"

// bytecode.go 75-83
type ValueType int

const (
	VT_None ValueType = iota
	VT_Float
	VT_Int
	VT_Bool
	VT_Undefined
)

// bytecode.go 1086-1186
type BytecodeValue struct {
	vtype ValueType
	value float64
}

func (bv BytecodeValue) IsNone() bool {
	return bv.vtype == VT_None
}

func (bv BytecodeValue) IsUndefined() bool {
	return bv.vtype == VT_Undefined || math.IsNaN(bv.value)
}

func (bv BytecodeValue) ToF() float32 {
	if bv.IsUndefined() {
		// Returning NaN here would destroy any math expression where the value was found
		return 0
	}
	return float32(bv.value)
}

func (bv BytecodeValue) ToI() int32 {
	if bv.IsUndefined() {
		return 0
	}
	return int32(bv.value)
}

func (bv BytecodeValue) ToI64() int64 {
	if bv.IsUndefined() {
		return 0
	}
	return int64(bv.value)
}

func (bv BytecodeValue) ToB() bool {
	if bv.IsUndefined() || bv.value == 0 {
		return false
	}
	return true
}

func (bv BytecodeValue) ToAny() interface{} {
	if bv.IsUndefined() {
		return UndefinedFormatter{} // Uses our custom fmt.Formatter
	}
	if bv.vtype == VT_Float {
		return bv.ToF()
	}
	return bv.ToI()
}

func (bv *BytecodeValue) SetF(f float32) {
	if math.IsNaN(float64(f)) {
		*bv = BytecodeUndefined()
	} else {
		*bv = BytecodeValue{VT_Float, float64(f)}
	}
}

func (bv *BytecodeValue) SetI(i int32) {
	*bv = BytecodeValue{VT_Int, float64(i)}
}

func (bv *BytecodeValue) SetI64(i int64) {
	*bv = BytecodeValue{VT_Int, float64(i)}
}

func (bv *BytecodeValue) SetB(b bool) {
	bv.vtype = VT_Bool
	bv.value = float64(Btoi(b))
}

func bvNone() BytecodeValue {
	return BytecodeValue{VT_None, 0}
}

func BytecodeUndefined() BytecodeValue {
	return BytecodeValue{VT_Undefined, math.NaN()}
}

func BytecodeFloat(f float32) BytecodeValue {
	if math.IsNaN(float64(f)) {
		return BytecodeUndefined() // Intercept NaN as invalid
	}
	return BytecodeValue{VT_Float, float64(f)}
}

func BytecodeInt(i int32) BytecodeValue {
	return BytecodeValue{VT_Int, float64(i)}
}

func BytecodeInt64(i int64) BytecodeValue {
	return BytecodeValue{VT_Int, float64(i)}
}

func BytecodeBool(b bool) BytecodeValue {
	return BytecodeValue{VT_Bool, float64(Btoi(b))}
}

type BytecodeStack []BytecodeValue

// bytecode.go 1346-1788: MUGEN's operators and functions
func (BytecodeExp) neg(v *BytecodeValue) {
	//if v.IsUndefined() {
	//	return
	//}
	if v.vtype == VT_Float {
		v.value *= -1
	} else {
		v.SetI(-v.ToI())
	}
}

// Bitwise not
// Documented in Mugen but just crashes all versions when executing
func (BytecodeExp) not(v *BytecodeValue) {
	// We have no way to check what happens here in Mugen
	// Not that it matters much, since Mugen chars couldn't use this operator before
	//if v.IsUndefined() {
	//	return
	//}
	v.SetI(^v.ToI())
}

func (BytecodeExp) blnot(v *BytecodeValue) {
	// Note: !Undefined in Mugen is true
	// That doesn't make any sense, so we won't replicate it until it's strictly necessary
	// Because of how ranges are compiled in Ikemen, preserving Undefined is also necessary for "Undefined != range"
	// https://github.com/ikemen-engine/Ikemen-GO/issues/3949
	if v.IsUndefined() {
		return
	}
	v.SetB(!v.ToB())
}

// This one's interesting in Mugen because 0**-1 is not treated the same as 1/0
// In Mugen 1.1 it's considered infinity
// In WinMugen it's considered infinity if it's called as a float, but result alternates between 0 and 2**31 if called as an int
// These bugs are not reproduced in Ikemen
// TODO: Perhaps Ikemen characters should treat 0**-1 the same as 1/0
func (BytecodeExp) pow(v1 *BytecodeValue, v2 BytecodeValue, pn int) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float || v2.ToF() < 0 {
		// Float power
		v1.SetF(Pow(v1.ToF(), v2.ToF()))
	} else {
		// Int power
		i1, i2, hb := v1.ToI(), v2.ToI(), int32(-1)
		for uint32(i2)>>uint(hb+1) != 0 {
			hb++
		}
		var i, bit, tmp int32 = 1, 0, i1

		oldVersion := sys.cgi[pn].ikemenver[0] == 0 && sys.cgi[pn].ikemenver[1] == 0 && sys.cgi[pn].mugenver[0] != 1

		for ; bit <= hb; bit++ {
			shift := uint(bit)
			if oldVersion && bit != hb {
				shift = uint((hb - 1) - bit)
			}
			if i2&(1<<shift) != 0 {
				i *= tmp
			}
			tmp *= tmp
		}
		v1.SetI(i)
	}

	// Print error for invalid operations
	result := float64(v1.ToF())
	if math.IsNaN(result) || math.IsInf(result, 0) {
		sys.printBytecodeError("Invalid exponentiation")
	}
}

func (BytecodeExp) mul(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() * v2.ToF())
	} else {
		v1.SetI(v1.ToI() * v2.ToI())
	}
}

func (BytecodeExp) div(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v2.ToF() == 0 {
		// Division by 0
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Division by 0")
	} else if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		// Float division
		v1.SetF(v1.ToF() / v2.ToF())
	} else {
		// Int division
		v1.SetI(v1.ToI() / v2.ToI())
	}
}

func (BytecodeExp) mod(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v2.ToI() == 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Modulus by 0")
	} else {
		v1.SetI(v1.ToI() % v2.ToI())
	}
}

func (BytecodeExp) add(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() + v2.ToF())
	} else {
		v1.SetI(v1.ToI() + v2.ToI())
	}
}

func (BytecodeExp) sub(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() - v2.ToF())
	} else {
		v1.SetI(v1.ToI() - v2.ToI())
	}
}

func (BytecodeExp) gt(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() > v2.ToF())
	} else {
		v1.SetB(v1.ToI() > v2.ToI())
	}
}

func (BytecodeExp) ge(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() >= v2.ToF())
	} else {
		v1.SetB(v1.ToI() >= v2.ToI())
	}
}

func (BytecodeExp) lt(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() < v2.ToF())
	} else {
		v1.SetB(v1.ToI() < v2.ToI())
	}
}

func (BytecodeExp) le(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() <= v2.ToF())
	} else {
		v1.SetB(v1.ToI() <= v2.ToI())
	}
}

// For some reason Mugen respects "undefined" in this one but not in greater/less than
func (BytecodeExp) rangeCheck(v1 *BytecodeValue, min BytecodeValue, max BytecodeValue, op OpCode) {
	if v1.IsUndefined() || min.IsUndefined() || max.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}

	var minPass, maxPass bool

	// Check if any of the values are floats to determine the precision needed
	if ValueType(Min(int32(v1.vtype), Min(int32(min.vtype), int32(max.vtype)))) == VT_Float {
		vF := v1.ToF()
		minF := min.ToF()
		maxF := max.ToF()

		if op == OC_range_ii || op == OC_range_ie {
			minPass = vF >= minF
		} else {
			minPass = vF > minF
		}

		if op == OC_range_ii || op == OC_range_ei {
			maxPass = vF <= maxF
		} else {
			maxPass = vF < maxF
		}
	} else {
		vI := v1.ToI()
		minI := min.ToI()
		maxI := max.ToI()

		if op == OC_range_ii || op == OC_range_ie {
			minPass = vI >= minI
		} else {
			minPass = vI > minI
		}

		if op == OC_range_ii || op == OC_range_ei {
			maxPass = vI <= maxI
		} else {
			maxPass = vI < maxI
		}
	}

	v1.SetB(minPass && maxPass)
}

func (BytecodeExp) eq(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() == v2.ToF())
	} else {
		v1.SetB(v1.ToI() == v2.ToI())
	}
}

func (BytecodeExp) ne(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() != v2.ToF())
	} else {
		v1.SetB(v1.ToI() != v2.ToI())
	}
}

func (BytecodeExp) and(v1 *BytecodeValue, v2 BytecodeValue) {
	// TODO: Ikemen characters could probably use these commented out logic branches instead of arbitrarily handling what "undefined" means
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetI(v1.ToI() & v2.ToI())
}

func (BytecodeExp) xor(v1 *BytecodeValue, v2 BytecodeValue) {
	// XOR always requires both operands to be known
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetI(v1.ToI() ^ v2.ToI())
}

func (BytecodeExp) or(v1 *BytecodeValue, v2 BytecodeValue) {
	// If one is undefined, use short-circuiting logic
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	switch {
	//	case v1.IsUndefined() && v2.IsUndefined():
	//		*v1 = BytecodeUndefined()
	//	case !v1.IsUndefined() && v1.ToI() != 0:
	//		v1.SetI(v1.ToI())
	//	case !v2.IsUndefined() && v2.ToI() != 0:
	//		v1.SetI(v2.ToI())
	//	default:
	//		*v1 = BytecodeUndefined()
	//	}
	//	return
	//}
	v1.SetI(v1.ToI() | v2.ToI())
}

func (BytecodeExp) bland(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetB(v1.ToB() && v2.ToB())
}

func (BytecodeExp) blxor(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetB(v1.ToB() != v2.ToB())
}

func (BytecodeExp) blor(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	switch {
	//	case v1.IsUndefined() && v2.IsUndefined():
	//		*v1 = BytecodeUndefined()
	//	case !v1.IsUndefined() && v1.ToB():
	//		v1.SetB(true)
	//	case !v2.IsUndefined() && v2.ToB():
	//		v1.SetB(true)
	//	default:
	//		*v1 = BytecodeUndefined()
	//	}
	//	return
	//}
	v1.SetB(v1.ToB() || v2.ToB())
}

func (BytecodeExp) abs(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		v1.value = math.Abs(v1.value)
	} else {
		v1.SetI(Abs(v1.ToI()))
	}
}

func (BytecodeExp) exp(v1 *BytecodeValue) {
	//if v1.IsUndefined() {
	//	return
	//}
	v1.SetF(float32(math.Exp(v1.value)))
}

func (BytecodeExp) ln(v1 *BytecodeValue) {
	//if v1.IsUndefined() {
	//	return
	//}
	if v1.value <= 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Invalid logarithm")
	} else {
		v1.SetF(float32(math.Log(v1.value)))
	}
}

func (BytecodeExp) log(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v1.value <= 0 || v2.value <= 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Invalid logarithm")
	} else {
		v1.SetF(float32(math.Log(v2.value) / math.Log(v1.value)))
	}
}

func (BytecodeExp) cos(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Cos(v1.value)))
}

func (BytecodeExp) sin(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Sin(v1.value)))
}

func (BytecodeExp) tan(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Tan(v1.value)))
}

func (BytecodeExp) acos(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Acos(v1.value)))
}

func (BytecodeExp) asin(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Asin(v1.value)))
}

func (BytecodeExp) atan(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Atan(v1.value)))
}

func (BytecodeExp) floor(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		f := math.Floor(v1.value)
		if math.IsNaN(f) {
			*v1 = BytecodeUndefined()
		} else {
			v1.SetI(int32(f))
		}
	}
}

func (BytecodeExp) ceil(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		f := math.Ceil(v1.value)
		if math.IsNaN(f) {
			*v1 = BytecodeUndefined()
		} else {
			v1.SetI(int32(f))
		}
	}
}

// common.go 68-75, 121-130, 356-361
func Min[T int | int32 | int64 | float32 | float64](args ...T) (min T) {
	for i, x := range args {
		if i == 0 || x < min {
			min = x
		}
	}
	return
}

func Abs[T int | int32 | int64 | float32 | float64](val T) (res T) {
	if val < 0 {
		return -val
	}
	return val
}

func Pow(x, y float32) float32 {
	return float32(math.Pow(float64(x), float64(y)))
}

func Btoi(b bool) int32 {
	if b {
		return 1
	}
	return 0
}
