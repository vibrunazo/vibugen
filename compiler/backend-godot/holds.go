//go:build go1.22

package godot

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// A controller's trigger, written as what it is asked: whether it holds, which is IKEMEN GO's ToB of its value, false
// when undefined (StateBlock.Run, bytecode.go 4575-4732). Its kind on each path does not matter, so it is not followed:
// the trigger is one condition where it can be, else a local that a few lines set (holds_1).
//
// What is left out. IKEMEN GO works out both sides of a || or && inside one trigger line, and only between the lines
// does it stop at the one that decides (and_then, or_else). GDScript's and and or stop early in both. That is right
// where what they skip only gives a value. Two rules keep it so:
//   - a read that changes something is a statement (trigger, redirectTarget, assign), and the statements a line needs on
//     every path are written before its condition;
//   - the right side of a || or && stands inside an if only when every read in it is quiet (below).
// A search with a constant id already made earlier in the same trigger, on every path that leads here, is not made
// again: nothing moves while a trigger is worked out, so it would find the same and leave the same (fn.found).

// quietReads are the triggers and redirects, by the IR's Name, whose reading changes nothing in IKEMEN GO: each opcode's
// case, and every function it calls, writes no field (bytecode.go 1894-4300; oracle/probes/p76-nearest.md). One that is
// not named here is never skipped. Not named: Random, which moves the generator; P2 in every form (p2, P2Dist, P2BodyDist,
// P2Name), P4Name and EnemyNear, which fix the order of the nearest enemies until someone moves (CharList.enemyNear, char.go
// 14247-14340), and P2 also the last one found (Char.p2, 5136-5146). TestQuietReads holds the list to that.
var quietReads = map[string]bool{
	"Life": true, "LifeMax": true, "Power": true, "Alive": true, "ID": true, "TeamSide": true, "PalNo": true, "Facing": true, "Ctrl": true,
	"StateNo": true, "PrevStateNo": true, "StateType": true, "MoveType": true, "Time": true, "Anim": true, "AnimTime": true,
	"AnimElemNo": true, "AnimElemTime": true, "AnimExist": true, "SelfAnimExist": true, "Command": true, "Const": true,
	"Const240p": true, "Const720p": true, "mugenversion": true, "AuthorName": true, "Pos": true, "Vel": true, "ScreenPos": true,
	"CameraPos": true, "GameWidth": true, "FrontEdgeDist": true, "BackEdgeDist": true, "FrontEdgeBodyDist": true,
	"BackEdgeBodyDist": true, "InGuardDist": true, "MoveContact": true, "MoveGuarded": true, "MoveHit": true,
	"MoveReversed": true, "HitCount": true, "UniqHitCount": true, "HitPauseTime": true, "HitOver": true, "HitShakeOver": true,
	"HitFall": true, "HitVel": true, "CanRecover": true, "GetHitVar": true, "HitDefAttr": true, "IsHelper": true, "NumHelper": true,
	"NumTarget": true, "NumExplod": true, "NumProj": true, "NumProjID": true, "ProjHitTime": true, "ProjGuardedTime": true,
	"ProjContactTime": true, "ProjCancelTime": true, "NumPartner": true, "PlayerIDExist": true, "IsHomeTeam": true, "RoundState": true,
	"RoundNo": true, "RoundsExisted": true, "GameTime": true, "MatchNo": true, "MatchOver": true, "Win": true, "Lose": true,
	"NumEnemy": true, "Name": true, "P3Name": true, "TeamMode": true, "PowerMax": true, "AILevel": true, "RootDist": true, "ParentDist": true,
	"WinKO": true, "LoseKO": true, "WinTime": true, "LoseTime": true, "WinPerfect": true, "DrawGame": true,
	// MUGEN's functions
	"Abs": true, "Exp": true, "Ln": true, "Log": true, "Cos": true, "Sin": true, "Tan": true, "Acos": true, "Asin": true,
	"Atan": true, "Floor": true, "Ceil": true,
	// redirects
	"enemy": true, "playerid": true, "helper": true, "target": true, "parent": true, "root": true, "partner": true,
}

// isQuiet reports whether working n out only gives its value: no read that is not quiet, and no assignment.
func isQuiet(n *ir.Node) bool {
	if n == nil {
		return true
	}
	if n.Kind == "Assign" || (n.Kind == "Trigger" || n.Kind == "Redirect") && !quietReads[n.Name] {
		return false
	}
	for _, k := range n.Kids {
		if !isQuiet(k) {
			return false
		}
	}
	return isQuiet(n.Body)
}

// errChoice says that a condition needs a statement on some of its paths only, so that it is not one expression.
var errChoice = errors.New("a statement on some paths only")

// Where a long condition may be broken: between the author's trigger lines, and inside one. Both are a space when it is not
// (writer.line).
const (
	lineBreak = "\x01"
	opBreak   = "\x02"
	longLine  = 120
)

// when writes what act writes, run when the trigger n holds.
func (f *fn) when(n *ir.Node, act func()) {
	paths := f.pathsLeft
	f.found = map[string]string{}
	v, ok := f.holds(n, top, true, true)
	if !ok {
		f.answers++
		h := &holder{name: fmt.Sprintf("holds_%d", f.answers)}
		f.answer(h, n, top, true)
		v = val{k: kBool, code: h.name, lo: 0, hi: 1}
	}
	f.found, f.pathsLeft = nil, paths
	f.release(v)
	switch b, ok := known(v); {
	case ok && b:
		act()
	case ok:
		f.w.line("pass  # its triggers are always false")
	default:
		f.condition("if ", v, ":")
		f.w.ind++
		act()
		f.w.ind--
	}
}

// holds gives whether n holds as one expression, or, with want false, whether n is defined and does not hold, which is
// what ! of it asks. The statements n needs on every path are written before; with statements false there may be none.
// ok is false, and nothing is written, where n has no such form.
func (f *fn) holds(n *ir.Node, cx ctx, want, statements bool) (v val, ok bool) {
	outer, save, budget, found, facts := f.w, f.snapshot(), f.pathsLeft, maps.Clone(f.found), f.facts
	f.w = &writer{ind: outer.ind}
	defer func() {
		r := recover()
		lines := f.w.lines
		f.w, f.pathsLeft, f.choosing, f.facts = outer, budget, false, facts
		if r != nil && r != any(errChoice) && r != any(errFallback) {
			panic(r)
		}
		if ok = r == nil && (statements || len(lines) == 0); !ok {
			f.restore(save)
			f.found = found
			return
		}
		f.w.lines = append(f.w.lines, lines...)
	}()
	return f.asks(n, cx, want), true
}

// asks is holds without its way back: it panics with errChoice.
func (f *fn) asks(n *ir.Node, cx ctx, want bool) val {
	switch n.Kind {
	case "Not": // ! keeps undefined, which does not hold either way (blnot, bytecode.go 1368-1377)
		return f.asks(n.Kids[0], cx, !want)
	case "And", "Or": // always a bool (bland, blor, 1644-1680)
		a := f.asks(n.Kids[0], cx, true)
		var b val
		if n.Kind == "Or" {
			b = f.asks(n.Kids[1], cx, true)
		} else {
			b = f.after(a, func() val { return f.asks(n.Kids[1], cx, true) })
		}
		v := join(f, n.Kind == "Or", a, b, opBreak)
		if !want {
			v = notOf(v)
		}
		return v
	case "AndThen", "OrElse": // the value of the side that decides, so that ! of it may be undefined: not written here
		if !want {
			panic(errChoice)
		}
		or := n.Kind == "OrElse"
		a := f.asks(n.Kids[0], cx, true)
		if b, ok := known(a); ok {
			if b == or {
				return a
			}
			return f.asks(n.Kids[1], cx, true)
		}
		before := len(f.w.lines)
		var b val
		if or {
			b = f.asks(n.Kids[1], cx, true)
		} else {
			b = f.after(a, func() val { return f.asks(n.Kids[1], cx, true) })
		}
		if len(f.w.lines) != before { // a statement that must not run when a has decided
			panic(errChoice)
		}
		return join(f, or, a, b, lineBreak)
	}
	f.choosing, f.got, f.pathsLeft = true, nil, f.maxPaths
	f.lower(n, cx, func(x val) {
		v := f.asked(x, want)
		f.got = &v
	})
	f.choosing = false
	return *f.got
}

// after gives b, the right side of an and whose left one is a: what a implies need not be tested again. The statements b
// needs come before the whole condition, where nothing is implied yet: one that needs any is written without that.
func (f *fn) after(a val, b func() val) val {
	if len(a.implies) == 0 {
		return b()
	}
	save, found, known, n := f.snapshot(), maps.Clone(f.found), f.facts, len(f.w.lines)
	f.assume(a)
	v := b()
	f.facts = known
	if len(f.w.lines) == n {
		return v
	}
	f.w.lines = f.w.lines[:n]
	f.restore(save)
	f.found = found
	return b()
}

// assume takes what v implies as known from here on.
func (f *fn) assume(v val) {
	f.facts = maps.Clone(f.facts)
	if f.facts == nil {
		f.facts = map[string]bool{}
	}
	for _, fact := range v.implies {
		f.facts[fact] = true
	}
}

// asked is what holds gives of a value.
func (f *fn) asked(x val, want bool) val {
	if x.k == kUndef {
		return konst(cns.Bool(false))
	}
	if b, ok := known(x); ok {
		f.release(x)
		return konst(cns.Bool(b == want))
	}
	if v := boolOf(x); want {
		return v
	} else {
		return notOf(v)
	}
}

// notOf is the opposite of a bool.
func notOf(v val) val {
	if v.konst != nil {
		return konst(cns.Bool(!v.konst.ToB()))
	}
	r := val{k: kBool, code: v.neg, lo: 0, hi: 1, neg: v.code, owns: v.owns}
	if v.neg == "" {
		r.code = "not " + beside(v.code, pAtom, false)
	}
	return r
}

// join is a or b, or a and b, of two bools; a constant decides or drops out.
func join(f *fn, or bool, a, b val, space string) val {
	for _, p := range [][2]val{{a, b}, {b, a}} {
		if p[0].konst != nil {
			if p[0].konst.ToB() == or {
				f.release(p[1])
				return p[0]
			}
			return p[1]
		}
	}
	op, p := "and ", pAnd
	if or {
		op, p = "or ", pOr
	}
	v := val{k: kBool, code: in(a, p, false) + space + op + in(b, p, false), lo: 0, hi: 1, owns: owns(a, b)}
	if !or {
		v.implies = append(append(v.implies, a.implies...), b.implies...)
	}
	return v
}

// choose is split where a condition is written as one expression: whether each arm holds, joined with the test. An arm
// that writes a statement has no place in one.
func (f *fn) choose(cond val, t, e func()) {
	start := f.used
	arm := func(b func()) (val, map[bool][]bool) {
		f.used = map[bool][]bool{true: append([]bool(nil), start[true]...), false: append([]bool(nil), start[false]...)}
		n := len(f.w.lines)
		f.got = nil
		b()
		if len(f.w.lines) != n || f.got == nil {
			panic(errChoice)
		}
		return *f.got, f.used
	}
	fact := ""
	if len(cond.implies) > 0 {
		fact = cond.implies[0]
	}
	var tv, ev val
	var held map[bool][]bool
	f.given(fact, true, func() { tv, held = arm(t) })
	f.given(fact, false, func() { ev, _ = arm(e) })
	for kind, u := range held { // what either arm still holds
		for i, b := range u {
			f.used[kind][i] = f.used[kind][i] || b
		}
	}
	var v val
	tk, tok := known(tv)
	ek, eok := known(ev)
	switch {
	case tok && eok && tk == ek:
		v = tv
	case tok && eok && tk, eok && !ek && !tok: // the test, and what the arm asks
		v = join(f, false, cond, tv, " ")
	case tok && eok, eok && ek && !tok:
		v = join(f, true, notOf(cond), tv, " ")
	case tok && tk:
		v = join(f, true, cond, ev, " ")
	case tok:
		v = join(f, false, notOf(cond), ev, " ")
	case tv.code == ev.code:
		v = tv
	default:
		if len(tv.code)+len(ev.code) > longLine/2 { // easier to read as an if and an else
			panic(errChoice)
		}
		v = val{k: kBool, code: choice(tv.code, cond.code, ev.code),
			lo: 0, hi: 1, owns: owns(cond, tv, ev)}
	}
	for _, s := range v.owns {
		f.used[s.f32][s.i] = true
	}
	f.got = &v
}

// holder is the local that keeps whether a trigger holds.
type holder struct {
	name     string
	declared bool
	now      int8 // its value where the code being written runs: 1 true, -1 false, 0 not known
}

// leave writes v into the local, unless it is what the local has.
func (f *fn) leave(h *holder, v val) {
	f.release(v)
	if b, ok := known(v); ok && h.declared && h.now != 0 && b == (h.now > 0) {
		return
	}
	if h.declared {
		f.condition(h.name+" = ", v, "")
	} else {
		f.condition("var "+h.name+": bool = ", v, "") // := cannot tell a value's type from every read
	}
	h.declared = true
}

// answer writes the statements that leave in the local whether n holds (want as holds has it).
func (f *fn) answer(h *holder, n *ir.Node, cx ctx, want bool) {
	if v, ok := f.holds(n, cx, want, true); ok {
		f.leave(h, v)
		return
	}
	switch n.Kind {
	case "Not":
		f.answer(h, n.Kids[0], cx, !want)
		return
	case "AndThen", "OrElse":
		if want {
			f.chain(h, n, cx)
			return
		}
	case "And", "Or":
		if isQuiet(n.Kids[1]) {
			f.chain(h, n, cx)
			if !want {
				f.w.line("%s = not %s", h.name, h.name)
			}
			return
		}
	}
	if !h.declared {
		f.w.line("var %s: bool = false", h.name)
		h.declared, h.now = true, -1
	}
	f.pathsLeft = f.maxPaths
	f.lower(n, cx, func(x val) { f.leave(h, f.asked(x, want)) })
}

// chain writes a run of && or of ||: its first part, then one if after the other, all at one level, each run while nothing
// has decided. Parts in a row that need no statement are one condition.
func (f *fn) chain(h *holder, n *ir.Node, cx ctx) {
	or := n.Kind == "Or" || n.Kind == "OrElse"
	parts, spaces := flat(n, or)
	var first map[string]string
	facts := f.facts
	for i := 0; i < len(parts); {
		begin, outer := i, f.w
		if begin > 0 {
			f.w = &writer{ind: outer.ind + 1}
			h.now = map[bool]int8{true: -1, false: 1}[or]
		}
		decided := false
		if v, ok := f.holds(parts[i], cx, true, true); ok {
			for i++; i < len(parts); i++ {
				if b, ok := known(v); ok && b == or {
					break
				}
				known := f.facts
				if !or {
					f.assume(v)
				}
				w, ok := f.holds(parts[i], cx, true, false)
				f.facts = known
				if !ok {
					break
				}
				v = join(f, or, v, w, spaces[i])
			}
			if !or { // what runs after this runs only when it held
				f.assume(v)
			}
			b, ok := known(v)
			decided = ok && b == or
			f.leave(h, v)
		} else {
			f.answer(h, parts[i], cx, true)
			i++
		}
		if begin == 0 {
			first = maps.Clone(f.found)
		} else if lines := f.w.lines; true {
			f.w = outer
			if len(lines) > 0 {
				f.w.line("if %s%s:", map[bool]string{true: "not ", false: ""}[or], h.name)
				f.w.lines = append(f.w.lines, lines...)
			}
		}
		if decided {
			break
		}
	}
	f.found, f.facts = first, facts // what only some of the paths found is found again
	h.now = 0
}

// flat is a run of && (or of ||) as its parts, and what stands before each: between two trigger lines, or inside one,
// where a right side that is not quiet stays with its left one.
func flat(n *ir.Node, or bool) (parts []*ir.Node, spaces []string) {
	lazy, eager := "AndThen", "And"
	if or {
		lazy, eager = "OrElse", "Or"
	}
	var walk func(n *ir.Node, space string)
	walk = func(n *ir.Node, space string) {
		switch {
		case n.Kind == lazy:
			walk(n.Kids[0], space)
			walk(n.Kids[1], lineBreak)
		case n.Kind == eager && isQuiet(n.Kids[1]):
			walk(n.Kids[0], space)
			walk(n.Kids[1], opBreak)
		default:
			parts, spaces = append(parts, n), append(spaces, space)
		}
	}
	walk(n, "")
	return parts, spaces
}

// condition writes one line with a condition in it, or, past longLine characters, the condition in brackets over several:
// one for each triggerall and each triggerN, and for a part of one that is still too long.
func (f *fn) condition(before string, v val, after string) {
	code := v.code
	if width(f.w.ind, before+code+after) <= longLine || !strings.ContainsAny(code, lineBreak+opBreak) {
		f.w.line("%s%s%s", before, code, after)
		return
	}
	f.w.line("%s(", before)
	f.w.ind += 2
	f.rows(code, false)
	f.w.ind -= 2
	f.w.line(")%s", after)
}

// width is how far a line reaches, a tab as four: writeBody puts one tab before every line.
func width(ind int, code string) int { return 4*(ind+1) + len([]rune(code)) }

// rows writes a condition over several lines, broken at its outermost or, else its outermost and; within says that it is
// itself a line of one, whose further lines stand one deeper.
func (f *fn) rows(code string, within bool) {
	var rows []string
	for _, op := range []string{lineBreak + "or ", lineBreak + "and ", opBreak + "or ", opBreak + "and "} {
		if rows = breakAt(code, op); len(rows) > 1 {
			break
		}
	}
	for i, r := range rows {
		if within && i == 1 {
			f.w.ind++
		}
		open, body, ok := bracketed(r)
		long := width(f.w.ind, r) > longLine && strings.ContainsAny(r, lineBreak+opBreak)
		switch {
		case ok && (long || strings.Contains(body, lineBreak+"or ")):
			f.w.line("%s(", open)
			f.w.ind++
			f.rows(body, false)
			f.w.ind--
			f.w.line(")")
		case long && len(rows) > 1:
			f.rows(r, true)
		default:
			f.w.line("%s", r)
		}
	}
	if within && len(rows) > 1 {
		f.w.ind--
	}
}

// outside walks over code and gives each place that stands outside brackets and texts.
func outside(code string, at func(i int)) {
	depth, text := 0, false
	for i := 0; i < len(code); i++ {
		switch c := code[i]; {
		case text && c == '\\':
			i++
		case c == '"':
			text = !text
		case text:
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			if depth--; depth == 0 {
				at(i)
			}
		case depth == 0:
			at(i)
		}
	}
}

// breakAt cuts a condition before each op that stands outside brackets.
func breakAt(code, op string) (rows []string) {
	from := 0
	outside(code, func(i int) {
		if strings.HasPrefix(code[i:], op) {
			rows = append(rows, code[from:i])
			from = i + 1
		}
	})
	return append(rows, code[from:])
}

// bracketed takes a row that is one bracket, after its and or or, apart.
func bracketed(row string) (open, body string, ok bool) {
	for _, op := range []string{"and ", "or "} {
		if strings.HasPrefix(row, op) {
			open, row = op, row[len(op):]
			break
		}
	}
	first := -1 // the first place outside: the bracket's end, when the row is one bracket
	outside(row, func(i int) {
		if first < 0 {
			first = i
		}
	})
	if !strings.HasPrefix(row, "(") || first != len(row)-1 {
		return "", "", false
	}
	return open, row[1 : len(row)-1], true
}
