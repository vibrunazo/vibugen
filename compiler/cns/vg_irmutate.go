package main

// The check of the IR's round trip: change one thing the IR says at a time (a trigger's name, an operator, a range's
// form, a redirect's keyword, a parameter's name, a controller's type, a state's letter) and require the lowered bytes
// to change. A change the bytes do not show would mean the IR's names do not decide what lowering writes.

import (
	"fmt"
	"sort"
	"strings"

	"vibugen/compiler/ir"
)

type vgIRTally struct{ Tried, Caught int }

// Each kind's mutation: another kind lowering writes with another opcode.
var vgKindSwaps = map[string]string{
	"Add": "Sub", "Sub": "Add", "Mul": "Div", "Div": "Mul", "Mod": "Mul", "Pow": "Mul",
	"Eq": "Ne", "Ne": "Eq", "Lt": "Gt", "Gt": "Lt", "Le": "Ge", "Ge": "Le",
	"BitAnd": "BitOr", "BitOr": "BitAnd", "BitXor": "BitAnd", "And": "Or", "Or": "And", "Xor": "And",
	"Neg": "BitNot", "BitNot": "Neg", "Not": "Neg",
	"Var": "FVar", "FVar": "Var", "SysVar": "SysFVar", "SysFVar": "SysVar",
	"AndThen": "OrElse", "OrElse": "AndThen", "RunIn": "CallerArgs", "CallerArgs": "RunIn",
}

var vgFormSwaps = map[string]string{"[]": "[)", "[)": "(]", "(]": "()", "()": "[]"}

// vgIRMutate tries each mutation on a copy of one expression at a time and counts what the bytes catch.
func vgIRMutate(irc *ir.Character, pool []string) map[string]*vgIRTally {
	tally := map[string]*vgIRTally{}
	count := func(kind string, caught bool) {
		if tally[kind] == nil {
			tally[kind] = &vgIRTally{}
		}
		tally[kind].Tried++
		if caught {
			tally[kind].Caught++
		}
	}
	l := newVgLowerer(pool)
	encode := func(x *ir.Node) (string, error) {
		n, err := l.node(x)
		if err != nil {
			return "", err
		}
		b, err := vgEncode(n)
		return string(b), err
	}
	// another trigger for each trigger: the first other name lowering knows, in a fixed order
	var names []string
	for k := range l.trigOps {
		names = append(names, k)
	}
	sort.Strings(names)
	otherTrigger := func(x *ir.Node) (string, string) {
		self := x.Name + "(" + x.Arg
		for _, k := range names {
			if k != self {
				i := strings.Index(k, "(")
				return k[:i], k[i+1:]
			}
		}
		return "", ""
	}
	exprs := func(fn func(*ir.Node)) {
		for si := range irc.States {
			s := &irc.States[si]
			fn(s.Block.Trigger)
			for _, p := range s.Def {
				for _, v := range p.Values {
					fn(v.Expr)
				}
			}
			for ci := range s.Controllers {
				c := &s.Controllers[ci]
				fn(c.Trigger)
				for _, p := range c.Params {
					for _, v := range p.Values {
						fn(v.Expr)
					}
				}
			}
		}
	}
	exprs(func(root *ir.Node) {
		if root == nil {
			return
		}
		want, err := encode(root)
		if err != nil {
			count("lowering failed", false)
			return
		}
		var walk func(x *ir.Node)
		walk = func(x *ir.Node) {
			if x == nil {
				return
			}
			try := func(kind string, apply, undo func()) {
				apply()
				got, err := encode(root)
				undo()
				count(kind, err != nil || got != want)
			}
			switch {
			case x.Kind == "Trigger" && len(names) > 1:
				n, a := x.Name, x.Arg
				nn, na := otherTrigger(x)
				try("trigger name", func() { x.Name, x.Arg = nn, na }, func() { x.Name, x.Arg = n, a })
			case x.Kind == "Range":
				f := x.Form
				try("range form", func() { x.Form = vgFormSwaps[f] }, func() { x.Form = f })
			case x.Kind == "Redirect":
				n := x.Name
				other := "enemy"
				if n == "enemy" {
					other = "enemynear"
				}
				try("redirect keyword", func() { x.Name = other }, func() { x.Name = n })
			case x.Kind == "Assign":
				n := x.Name
				try("assigned variable", func() { x.Name = vgKindSwaps[n] }, func() { x.Name = n })
			case x.Kind == "Int":
				v := x.Int
				try("literal", func() { x.Int = v + 1 }, func() { x.Int = v })
			case vgKindSwaps[x.Kind] != "":
				k := x.Kind
				try("kind "+k, func() { x.Kind = vgKindSwaps[k] }, func() { x.Kind = k })
			}
			for _, k := range x.Kids {
				walk(k)
			}
			walk(x.Body)
		}
		walk(root)
	})
	// parameter names, controller types and state letters, through the whole character's lowering
	whole := func() string {
		ch, err := l.character(irc)
		if err != nil {
			return "error: " + err.Error()
		}
		var sb strings.Builder
		for _, s := range ch.States {
			fmt.Fprintf(&sb, "%d %d %d;", s.StateType, s.MoveType, s.Physics)
			for _, c := range s.Controllers {
				b, _ := vgEncodeParams(c.Params)
				sb.WriteString(c.Type + ":" + string(b) + ";")
			}
		}
		return sb.String()
	}
	want := whole()
	for si := range irc.States {
		s := &irc.States[si]
		if si%7 == 0 { // a sample: each change lowers the whole character
			old := s.StateType
			s.StateType = map[string]string{"S": "C", "C": "A", "A": "S", "L": "S", "U": "S"}[old]
			count("state letter", whole() != want)
			s.StateType = old
		}
		for ci := range s.Controllers {
			c := &s.Controllers[ci]
			if c.Type == "null" || (si*31+ci)%11 != 0 {
				continue
			}
			old := c.Type
			c.Type = "Turn"
			if old == "Turn" {
				c.Type = "CtrlSet"
			}
			count("controller type", whole() != want)
			c.Type = old
			if len(c.Params) > 1 {
				a, b := c.Params[0].Name, c.Params[1].Name
				if a != b {
					c.Params[0].Name, c.Params[1].Name = b, a
					count("parameter names", whole() != want)
					c.Params[0].Name, c.Params[1].Name = a, b
				}
			}
		}
	}
	return tally
}

func vgPrintIRTally(t map[string]*vgIRTally) (missed int) {
	var ks []string
	for k := range t {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var parts []string
	for _, k := range ks {
		parts = append(parts, fmt.Sprintf("%s %d/%d", k, t[k].Caught, t[k].Tried))
		missed += t[k].Tried - t[k].Caught
	}
	fmt.Printf("ir mutations caught: %s\n", strings.Join(parts, ", "))
	return missed
}
