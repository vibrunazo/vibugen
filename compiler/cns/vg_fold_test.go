//go:build go1.22

package cns

import (
	"math"
	"testing"
)

// TestFold checks Fold against results probe 12 ran in IKEMEN GO (oracle/probes/p12-operators.md): undefined read as
// 0 or kept, the type of a result, float32 rounding per operation and int32 wrapping.
func TestFold(t *testing.T) {
	u := Undefined()
	cases := []struct {
		op   string
		args []Value
		want Value
	}{
		{"Add", []Value{u, Int(5)}, Int(5)},                                           // row 100
		{"Div", []Value{u, Int(5)}, Int(0)},                                           // row 106
		{"Sub", []Value{Int(5), u}, Int(5)},                                           // row 103
		{"Neg", []Value{u}, Int(0)},                                                   // row 136
		{"BitNot", []Value{u}, Int(-1)},                                               // row 137
		{"Not", []Value{u}, u},                                                        // row 138
		{"Exp", []Value{u}, u},                                                        // row 183: computed on NaN, stored undefined
		{"Add", []Value{Int(2147483647), Int(1)}, Int(-2147483648)},                   // row 207's sum
		{"Div", []Value{Int(-2147483648), Int(2)}, Int(-1073741824)},                  // row 207
		{"Div", []Value{Int(3), Int(2)}, Int(1)},                                      // row 198, P1
		{"Div", []Value{Float(5), Int(2)}, Float(2.5)},                                // row 198, P2
		{"Add", []Value{Float(16777216), Float(1)}, Float(16777216)},                  // row 201: rounds per operation
		{"BitAnd", []Value{Float(5.7), Int(3)}, Int(1)},                               // row 229: the int path
		{"Range[]", []Value{Int(5), Int(5), Int(10)}, Bool(true)},                     // the range controls
		{"Range()", []Value{Int(5), Int(5), Int(10)}, Bool(false)},                    //
		{"Range[]", []Value{u, Int(5), Int(10)}, u},                                   // row 141
		{"And", []Value{Int(1000), Int(7)}, Bool(true)},                               // row 208: 1, not 7
		{"Lt", []Value{Float(float32(math.Inf(-1))), Int(0)}, Bool(true)},             // a comparison gives a bool
		{"Mul", []Value{Int(65536), Int(65536)}, Int(0)},                              // int32 wraps
		{"Floor", []Value{Float(-2.5)}, Int(-3)},                                      // floor gives an int
		{"Abs", []Value{Int(-2147483648)}, Int(-2147483648)},                          // Abs wraps as Go's does
		{"Eq", []Value{Float(float32(16777217)), Int(16777217)}, Bool(true)},          // the float path rounds the int
		{"Mod", []Value{Int(-7), Int(2)}, Int(-1)},                                    // % keeps the dividend's sign
		{"Log", []Value{Int(16), Int(256)}, Float(2)},                                 //
		{"Ln", []Value{Int(0)}, u},                                                    // ln of 0 or less is undefined
		{"Asin", []Value{Int(2)}, u},                                                  // NaN stored as undefined
		{"Xor", []Value{Bool(true), u}, Bool(true)},                                   // row 135's kind: undefined reads false
		{"Gt", []Value{u, Int(-1)}, Bool(true)},                                       // undefined reads 0
		{"BitOr", []Value{Int(-2147483648), Int(1)}, Int(-2147483647)},                //
		{"Ne", []Value{Float(float32(0.1)), Float(float32(0.1) + 1e-9)}, Bool(false)}, // equal as float32
	}
	for _, c := range cases {
		got, err := Fold(c.op, c.args...)
		if err != nil {
			t.Errorf("%s%v: %v", c.op, c.args, err)
			continue
		}
		same := got.b.vtype == c.want.b.vtype && (got.b.value == c.want.b.value || got.IsUndefined() && c.want.IsUndefined())
		if !same {
			t.Errorf("%s%v = %v, want %v", c.op, c.args, got, c.want)
		}
	}
	for _, c := range [][]Value{{Int(1), Int(0)}, {Int(1), u}, {Float(1), Float(0)}} {
		if _, err := Fold("Div", c...); err == nil {
			t.Errorf("Div%v folded: a division by 0 is IKEMEN GO's to log", c)
		}
	}
	if _, err := Fold("Pow", Int(2), Int(5)); err == nil {
		t.Errorf("Pow folded: its result depends on the running character's version")
	}
}
