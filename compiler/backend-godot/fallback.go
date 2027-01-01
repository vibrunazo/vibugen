//go:build go1.22

package godot

import (
	"fmt"
	"strings"

	"vibugen/compiler/ir"
)

// The fallback form: each value is a Value (runtimes/godot/vibugen_runtime/core/value.gd, IKEMEN GO's BytecodeValue
// and its operators, ported and checked against IKEMEN GO's own on 811,638 cases), and each operator is IKEMEN GO's,
// applied in its order. It is written where the plain form would split the code more than Options.MaxPaths times,
// or has no form (**, whose int path is a loop); a test writes every controller this way and runs it against the
// same trace as the plain form.

var fbOps = map[string]string{"Add": "add", "Sub": "sub", "Mul": "mul", "Div": "div", "Mod": "mod", "Eq": "eq",
	"Ne": "ne", "Lt": "lt", "Le": "le", "Gt": "gt", "Ge": "ge", "BitAnd": "bit_and", "BitOr": "bit_or",
	"BitXor": "bit_xor", "And": "bland", "Or": "blor", "Xor": "blxor", "Neg": "neg", "BitNot": "bit_not",
	"Not": "blnot", "Abs": "abs_", "Exp": "exp_", "Ln": "ln", "Log": "log_", "Cos": "cos_", "Sin": "sin_",
	"Tan": "tan_", "Acos": "acos_", "Asin": "asin_", "Atan": "atan_", "Floor": "floor_", "Ceil": "ceil_"}

var fbRanges = map[string]string{"[]": "OC_RANGE_II", "[)": "OC_RANGE_IE", "(]": "OC_RANGE_EI", "()": "OC_RANGE_EE"}

// fbLocal declares a new Value local holding code and gives its name.
func (f *fn) fbLocal(code string) string {
	f.fallbackVars++
	name := fmt.Sprintf("v%d", f.fallbackVars)
	f.w.line("var %s := %s", name, code)
	return name
}

// fbWrap gives a plain value as a new Value.
func (f *fn) fbWrap(v val) string {
	defer f.release(v)
	switch v.k {
	case kUndef:
		n := f.fbLocal("Value.BV.new()")
		f.w.line("%s.set_undefined()", n)
		return n
	case kFloat:
		return f.fbLocal("Value.BV.new(Value.VT_FLOAT, " + v.code + ")")
	}
	typ := map[kind]string{kInt: "VT_INT", kBool: "VT_BOOL"}[v.k]
	if v.konst != nil { // the number IKEMEN GO holds: an int's or a bool's, as a float64
		return f.fbLocal(fmt.Sprintf("Value.BV.new(Value.%s, %d.0)", typ, v.konst.ToI()))
	}
	return f.fbLocal(fmt.Sprintf("Value.BV.new(Value.%s, float(%s))", typ, v.code))
}

// fb writes n's statements and gives the name of the Value local holding its value.
func (f *fn) fb(n *ir.Node, cx ctx) string {
	switch n.Kind {
	case "Int", "Float", "Undefined":
		var out string
		f.lower(n, cx, func(v val) { out = f.fbWrap(v) })
		return out
	case "Var", "FVar", "SysVar", "SysFVar":
		var out string
		f.lower(n.Kids[0], cx, func(ix val) { out = f.fbWrap(varRead(n.Kind, cx.ent, constIndex(ix, n.Kind))) })
		return out
	case "CallerArgs": // OC_nordrun (bytecode.go 2033-2037): run from oc, without the redirect, as lower writes it
		return f.fb(n.Kids[0], ctx{ent: cx.oc, oc: cx.oc, redirected: cx.redirected})
	case "Assign":
		if cx.redirected {
			panic(refusal(":= under a redirect"))
		}
		var i int64
		f.lower(n.Kids[0], cx, func(ix val) { i = constIndex(ix, n.Name) })
		v := f.fb(n.Kids[1], cx)
		m, ok := varMaps[n.Name]
		if !ok {
			panic(refusal(":= on " + n.Name))
		}
		if n.Name == "FVar" || n.Name == "SysFVar" {
			f.w.line("e.%s[%d] = %s.to_f()", m, i, v)
			return f.fbLocal(fmt.Sprintf("Value.BV.new(Value.VT_FLOAT, e.%s[%d])", m, i))
		}
		f.w.line("e.%s[%d] = %s.to_i()", m, i, v)
		return f.fbLocal(fmt.Sprintf("Value.BV.new(Value.VT_INT, float(e.%s[%d]))", m, i))
	case "Neg", "BitNot", "Not":
		v := f.fb(n.Kids[0], cx)
		f.w.line("Value.%s(%s)", fbOps[n.Kind], v)
		return v
	case "Add", "Sub", "Mul", "Div", "Mod", "Eq", "Ne", "Lt", "Le", "Gt", "Ge", "BitAnd", "BitOr", "BitXor", "And", "Or",
		"Xor":
		a := f.fb(n.Kids[0], cx)
		b := f.fb(n.Kids[1], cx)
		f.w.line("Value.%s(%s, %s)", fbOps[n.Kind], a, b)
		return a
	case "Pow":
		a := f.fb(n.Kids[0], cx)
		b := f.fb(n.Kids[1], cx)
		f.w.line("Value.pow_(%s, %s, %t)", a, b, f.ch.oldPow)
		return a
	case "Range":
		x := f.fb(n.Kids[0], cx)
		lo := f.fb(n.Kids[1], cx)
		hi := f.fb(n.Kids[2], cx)
		op, ok := fbRanges[n.Form]
		if !ok {
			panic(refusal("the range form " + n.Form))
		}
		f.w.line("Value.range_check(%s, %s, %s, Value.%s)", x, lo, hi, op)
		return x
	case "IfElse":
		c := f.fb(n.Kids[0], cx)
		a := f.fb(n.Kids[1], cx)
		b := f.fb(n.Kids[2], cx)
		return f.fbLocal(fmt.Sprintf("%s if %s.to_b() else %s", a, c, b))
	case "Cond":
		c := f.fb(n.Kids[0], cx)
		out := f.fbLocal("Value.BV.new()")
		f.w.line("if %s.to_b():", c)
		f.w.ind++
		f.w.line("%s = %s", out, f.fb(n.Kids[1], cx))
		f.w.ind--
		f.w.line("else:")
		f.w.ind++
		f.w.line("%s = %s", out, f.fb(n.Kids[2], cx))
		f.w.ind--
		return out
	case "AndThen", "OrElse": // shortCircuit's: the left operand, unless it does not decide; then the right one
		v := f.fbLocal(f.fb(n.Kids[0], cx))
		goOn := map[bool]string{false: "", true: "not "}[n.Kind == "OrElse"]
		f.w.line("if %s%s.to_b():", goOn, v)
		f.w.ind++
		f.w.line("%s = %s", v, f.fb(n.Kids[1], cx))
		f.w.ind--
		return v
	case "Trigger":
		if ar, ok := mathFns[n.Name]; ok {
			if len(n.Kids) != ar {
				panic(refusal(fmt.Sprintf("%s with %d arguments", n.Name, len(n.Kids))))
			}
			a := f.fb(n.Kids[0], cx)
			if ar == 2 {
				f.w.line("Value.%s(%s, %s)", fbOps[n.Name], a, f.fb(n.Kids[1], cx))
			} else {
				f.w.line("Value.%s(%s)", fbOps[n.Name], a)
			}
			return a
		}
		if a, ok := argTrigs[n.Name]; ok { // argTrigger's: each argument run in order, then the method on their ToI
			if why := trigRefusal(n); why != "" {
				panic(refusal(why))
			}
			var ints []string
			for _, k := range n.Kids {
				ints = append(ints, f.fb(k, cx)+".to_i()")
			}
			call := fmt.Sprintf("Value.BV.new(Value.%s, float(%s.%s(%s)))", map[kind]string{kInt: "VT_INT", kBool: "VT_BOOL"}[a.k],
				cx.ent, a.method, strings.Join(ints, ", "))
			if a.defined != "" { // undefined where the entity's method says so, for the argument's ToI
				out := f.fbLocal("Value.BV.new()")
				f.w.line("if not %s.%s(%s):", cx.ent, a.defined, ints[0])
				f.w.line("\t%s.set_undefined()", out)
				f.w.line("else:")
				f.w.line("\t%s = %s", out, call)
				return out
			}
			if !a.undef {
				return f.fbLocal(call)
			}
			out := f.fbLocal("Value.BV.new()") // an undefined id: undefined, the count not asked
			f.w.line("if %s.is_undefined():", strings.TrimSuffix(ints[0], ".to_i()"))
			f.w.line("\t%s.set_undefined()", out)
			f.w.line("else:")
			f.w.line("\t%s = %s", out, call)
			return out
		}
		if m, ok := distTrigs[trigKey(n)]; ok { // whom, then the distance, or undefined with nobody
			if why := trigRefusal(n); why != "" {
				panic(refusal(why))
			}
			local := f.whom(cx.ent, m.whom, "."+m.whom+"()")
			out := f.fbLocal("Value.BV.new()")
			f.w.line("if %s == null:", local)
			f.w.line("\t%s.set_undefined()", out)
			f.w.line("else:")
			f.w.line("\t%s = Value.BV.new(Value.VT_FLOAT, %s.%s(%s, %s))", out, cx.ent, m.method, local, cx.oc)
			return out
		}
		var out string
		f.trigger(n, cx, func(v val) { out = f.fbWrap(v) })
		return out
	case "Redirect":
		return f.fbRedirect(n, cx)
	case "UndefinedGuard": // jsf8 (bytecode.go): an undefined value skips the comparison and stays the result
		v := f.fbLocal(f.fb(n.Kids[0], cx))
		f.w.line("if not %s.is_undefined():", v)
		f.w.ind++
		f.fbHoles = append(f.fbHoles, v)
		f.w.line("%s = %s", v, f.fb(n.Kids[1], cx))
		f.fbHoles = f.fbHoles[:len(f.fbHoles)-1]
		f.w.ind--
		return v
	case "Hole":
		if len(f.fbHoles) == 0 {
			panic(refusal("a Hole outside an UndefinedGuard"))
		}
		return f.fbLocal(f.fbHoles[len(f.fbHoles)-1])
	}
	panic(refusal("the expression form " + n.Kind))
}

func (f *fn) fbRedirect(n *ir.Node, cx ctx) string {
	if why := redirectRefusal(n, cx.redirected); why != "" {
		panic(refusal(why))
	}
	// the search, as redirectTarget writes it, with the id as a value of the fallback form (its ToI, 0 when undefined)
	local := "p2"
	if n.Name == "p2" || n.Name == "parent" || n.Name == "root" {
		local = n.Name
		f.w.line("%s = %s.%s()", local, cx.ent, local)
	} else if n.Name == "helper" || n.Name == "target" {
		// the id then the index, each as a value of the fallback form, as pairTarget writes them
		arg := func(x *ir.Node) (string, *int32) {
			if v, ok := f.pure(x, cx); ok && v.konst != nil {
				i := v.konst.ToI()
				return fmt.Sprint(i), &i
			}
			return f.fb(x, cx) + ".to_i()", nil
		}
		id, idk := arg(n.Kids[0])
		idx, ixk := arg(n.Kids[1])
		local = fmt.Sprintf("%s_n", n.Name)
		if idk != nil && ixk != nil && *ixk == 0 {
			local = targetName(n.Name, *idk)
		}
		f.w.line("%s = %s.%s_trigger(%s, %s)", local, cx.ent, n.Name, id, idx)
	} else {
		base := redirectNames[n.Name]
		local = base + "_n"
		var id string
		if v, ok := f.pure(n.Kids[0], cx); ok && v.konst != nil { // a constant id is written as it stands
			local, id = targetName(base, v.konst.ToI()), fmt.Sprint(v.konst.ToI())
		} else {
			id = f.fb(n.Kids[0], cx) + ".to_i()"
		}
		f.w.line("%s = %s", local, redirectSearch(n.Name, cx.ent, id))
	}
	f.targets[local] = true
	out := f.fbLocal("Value.BV.new()")
	f.w.line("if %s == null:", local)
	f.w.ind++
	f.w.line("%s.set_undefined()", out)
	f.w.ind--
	f.w.line("else:")
	f.w.ind++
	b := n.Body
	if f.fbPlaced && isPos(b, "x") {
		f.w.line("other_x = %s", local)
	} else if f.fbPlaced && isPos(b, "y") {
		f.w.line("other_y = %s if other_y == null else other_y", local)
	}
	var bcx ctx
	switch b.Kind {
	case "InCaller":
		b, bcx = b.Kids[0], ctx{ent: cx.oc, oc: cx.oc, redirected: true}
	case "RunIn":
		if len(b.Kids) != 1 {
			panic(refusal("a redirected run of more than one expression"))
		}
		b, bcx = b.Kids[0], ctx{ent: local, oc: local, redirected: true}
	case "CallerArgs":
		panic(refusal("a redirected trigger's arguments"))
	default:
		bcx = ctx{ent: local, oc: cx.oc, redirected: true}
	}
	f.w.line("%s = %s", out, f.fb(b, bcx))
	f.w.ind--
	return out
}
