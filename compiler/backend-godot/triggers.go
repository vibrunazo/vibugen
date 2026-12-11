//go:build go1.22

package godot

import (
	"fmt"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// trig is a trigger the runtime has ported: its tag, an int's range, and the GDScript that reads it from an entity.
// Its tag is scope-table.md's Result for the trigger (TestTriggerTypes).
type trig struct {
	k      kind
	lo, hi int64
	read   func(ent string) string
	scaled bool // a distance or a velocity: multiplied by the entity's local scale over oc's (IKEMEN GO's c.localscl / oc.localscl)
}

// trigs are the triggers of step 3, keyed by the IR's Name, then " " and its Arg when it has one. Any other trigger
// has no form yet, and the build stops on it.
var trigs = map[string]trig{
	"Life":       {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".life" }},
	"TeamSide":   {k: kInt, lo: 0, hi: 2, read: func(e string) string { return e + ".team_side" }},
	"StateNo":    {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + ".state_no" }},
	"RoundState": {k: kInt, lo: minI32, hi: maxI32, read: func(string) string { return "e.world.round_state" }},
	"Vel x":      {k: kFloat, read: func(e string) string { return e + ".vel.x" }, scaled: true},
	"Const data.life": {k: kInt, lo: minI32, hi: maxI32,
		read: func(e string) string { return e + `.constants["data.life"]` }},
	"Const data.fall.defence_mul": {k: kFloat,
		read: func(e string) string { return e + `.constants["data.fall.defence_mul"]` }},
}

// mathFns are MUGEN's functions, which the IR writes as triggers with their arguments as kids.
var mathFns = map[string]int{"Abs": 1, "Exp": 1, "Ln": 1, "Log": 2, "Cos": 1, "Sin": 1, "Tan": 1, "Acos": 1, "Asin": 1,
	"Atan": 1, "Floor": 1, "Ceil": 1}

func trigKey(n *ir.Node) string {
	if n.Arg != "" {
		return n.Name + " " + n.Arg
	}
	return n.Name
}

func (f *fn) trigger(n *ir.Node, cx ctx, k func(val)) {
	if ar, ok := mathFns[n.Name]; ok {
		if len(n.Kids) != ar {
			panic(refusal(fmt.Sprintf("%s with %d arguments", n.Name, len(n.Kids))))
		}
		f.lower(n.Kids[0], cx, func(a val) {
			if ar == 1 {
				f.mathFn(n.Name, a, val{}, k)
				return
			}
			f.lower(n.Kids[1], cx, func(b val) { f.mathFn(n.Name, a, b, k) })
		})
		return
	}
	if n.Name == "Command" {
		// Char.command through OC_command (bytecode.go 2194-2213): the entity's own command of that name, buffered
		if len(n.Text) != 1 || len(n.Kids) != 0 {
			panic(refusal("a command trigger without one name"))
		}
		if cx.ent != cx.oc {
			panic(refusal("the trigger Command under a redirect, not ported yet"))
		}
		k(val{k: kBool, code: fmt.Sprintf("%s.command(%s)", cx.ent, textLit(n.Text[0])), lo: 0, hi: 1})
		return
	}
	t, ok := trigs[trigKey(n)]
	if !ok || len(n.Kids) != 0 {
		panic(refusal("the trigger " + trigKey(n) + ", not ported yet"))
	}
	code := t.read(cx.ent)
	if t.k == kFloat {
		if t.scaled && cx.ent != cx.oc {
			s := f.store(true, fmt.Sprintf("%s.local_scale / %s.local_scale", cx.ent, cx.oc))
			f.w.line("%s = %s * %s", s.code, code, s.code)
			k(s)
			return
		}
		k(val{k: kFloat, code: code})
		return
	}
	k(val{k: t.k, code: code, lo: t.lo, hi: t.hi})
}

// double gives what IKEMEN GO's math functions compute on: the value's number as a float64 (an int's is exact).
func double(v val) val {
	if v.k == kBool {
		return val{k: kFloat, code: "float(" + v.code + ")", owns: v.owns}
	}
	return v
}

// mathFn writes one of MUGEN's functions as IKEMEN GO's interpreter computes it (bytecode.go, abs to ceil): an
// undefined operand gives undefined, the trigonometric functions, exp, ln and log compute in float64 from the
// operand's number and round once to float32, ln or log of 0 or less is undefined, floor and ceil give an int through
// Go's int32 conversion and leave an int or a bool as it is. The math functions are Godot's, which gave Go's float32
// results on 10 million arguments (plan 7.4, "Math functions"); docs/vibugen-vs-ikemen.md says where they do not:
// sin and cos from 2^29 up, and asin and acos outside [-1, 1], where IKEMEN GO's result is undefined and Godot's
// clamps the argument.
func (f *fn) mathFn(name string, a, b val, k func(val)) {
	if a.k == kUndef || (name == "Log" && b.k == kUndef) {
		f.release(a, b)
		k(undef())
		return
	}
	if a.konst != nil && (name != "Log" || b.konst != nil) {
		args := []cns.Value{*a.konst}
		if name == "Log" {
			args = append(args, *b.konst)
		}
		if (name == "Ln" || name == "Log") && (a.konst.ToF() <= 0 || name == "Log" && b.konst.ToF() <= 0) {
			k(undef())
			return
		}
		r, err := cns.Fold(name, args...)
		if err != nil {
			panic(refusal(err.Error()))
		}
		k(konst(r))
		return
	}
	x := double(a)
	switch name {
	case "Abs":
		switch a.k {
		case kFloat:
			k(val{k: kFloat, code: "absf(" + a.code + ")", owns: a.owns})
		case kBool:
			k(val{k: kInt, code: "int(" + a.code + ")", lo: 0, hi: 1, owns: a.owns})
		default:
			f.intResult("absi("+a.code+")", pAtom, 0, max64(-a.lo, a.hi), k, a)
		}
	case "Exp":
		k(f.store(true, "exp("+x.code+")", x))
	case "Sin", "Cos", "Tan", "Atan", "Acos", "Asin":
		fnName := map[string]string{"Sin": "sin", "Cos": "cos", "Tan": "tan", "Atan": "atan", "Acos": "acos", "Asin": "asin"}[name]
		k(f.store(true, fnName+"("+x.code+")", x))
	case "Ln":
		f.positive([]val{x}, func() { k(f.store(true, "log("+x.code+")", x)) }, k)
	case "Log":
		y := double(b)
		f.positive([]val{x, y}, func() { k(f.store(true, "log("+y.code+") / log("+x.code+")", x, y)) }, k)
	case "Floor", "Ceil":
		if a.k != kFloat {
			k(a) // IKEMEN GO's floor and ceil leave an int or a bool as it is
			return
		}
		fnName := map[string]string{"Floor": "floor", "Ceil": "ceil"}[name]
		k(val{k: kInt, code: "Support.i32_of(" + fnName + "(" + a.code + "))", lo: minI32, hi: maxI32,
			owns: a.owns})
	}
}

// positive runs then when every value is more than 0, as ln and log require, and gives undefined otherwise.
func (f *fn) positive(vs []val, then func(), k func(val)) {
	var conds []string
	for _, v := range vs {
		if v.konst != nil && v.konst.ToF() > 0 || v.k == kInt && v.lo > 0 {
			continue
		}
		conds = append(conds, in(v, pCmp, false)+" <= 0")
	}
	if len(conds) == 0 {
		then()
		return
	}
	cond := conds[0]
	if len(conds) == 2 {
		cond = conds[0] + " or " + conds[1]
	}
	f.split(cond, func() {
		f.release(vs...)
		k(undef())
	}, then)
}
