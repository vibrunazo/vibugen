//go:build go1.22

package godot

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// The plain form of an expression: GDScript operators on plain numbers, exactly where they give IKEMEN GO's result
// (plan 6.2, 7.2).
//
// An expression is lowered in continuation-passing style. Each value has, on each path through the generated code,
// one IKEMEN GO tag (int, float, bool or undefined) known when the code is written. Where a fact known only at run
// time decides a tag (whether a redirect finds its target, whether a divisor is 0, which branch an ifelse takes when
// its branches' tags differ), the code splits with an if, and what follows of the expression, and of what it is for, is
// written once in each branch. Past Options.MaxPaths such paths, the controller is written in the fallback form instead
// (fallback.go). A trigger is only asked whether it holds, so its splits copy nothing of its controller (holds.go).
//
// The value model is ir-spec.md section 6. These forms equal IKEMEN GO's for finite values: a float that becomes
// infinite or NaN is not followed here (the harness stops where one is stored).
//
// Held values and the statements written while they are held. A value is often code not yet written (a read such as
// e.vars.get(1, 0), a slot's name, a redirect local's field) until the operator that uses it is written; IKEMEN GO's
// stack holds the value it had when pushed. So a value whose code reads something a later statement of the same unit
// (a controller, a Statedef parameter, a four-way expression) can write is stored when it is made. The writers inside
// a unit, and each reader held as code, with what protects it:
//
//	reader held as code       := store (e.vars[i] = ...)        redirect search (local = ...)      slot store
//	a variable read           stored at once when the unit       cannot happen: a search writes     cannot happen: a read
//	                          assigns that variable (fn.assigned) no variable                       names no slot
//	a := result               stored: the value itself, a        cannot happen                      cannot happen
//	                          constant or a slot of its own
//	                          (assign)
//	a redirect local's field  cannot happen: := under a          own local: a constant id has its   cannot happen
//	                          redirect is refused, and a read    id's local, a variable id one per
//	                          of another entity's variable is    site (fn.sites); p2 and <ent>_p2
//	                          not this entity's                  give the same entity each time
//	a slot                    cannot happen: a store writes      cannot happen                      the used flags: a held
//	                          no slot                                                               slot is not allocated
//
// A redirect that can give the entity itself makes a read through it a read of this entity's variables: playerid and helper do, and
// a variable read through it is stored as this entity's own are (mayBeSelf). enemy, p2, enemynear, target, parent and root never give the
// entity itself (no one is their own target, and a player has no parent and no root).

// kind is IKEMEN GO's value tag.
type kind int

const (
	kNone kind = iota
	kFloat
	kInt
	kBool
	kUndef
)

const (
	minI32 = math.MinInt32
	maxI32 = math.MaxInt32
	exactF = 1 << 24 // an int of this size or less is exact as a float32
)

// GDScript's operator precedence, tightest first: a value's code needs parentheses inside an operator that binds
// tighter than its own.
const (
	pAtom    = iota // a name, a literal of 0 or more, a call, an index
	pUnary          // -x, ~x
	pMul            // * / %
	pAdd            // + -
	pBitAnd         // &
	pBitXor         // ^
	pBitOr          // |
	pCmp            // == != < <= > >=
	pNot            // not
	pAnd            // and
	pOr             // or
	pTernary        // a if c else b
)

// slot is one element of a scratch array: round_f32 rounds what is stored in it to float32, wrap_i32 wraps it to
// int32.
type slot struct {
	f32 bool
	i   int
}

func (s slot) String() string {
	if s.f32 {
		return fmt.Sprintf("round_f32[%d]", s.i)
	}
	return fmt.Sprintf("wrap_i32[%d]", s.i)
}

// val is an expression's value on one path through the generated code.
type val struct {
	k      kind
	code   string     // GDScript for its number: an int, float or bool expression; "" when undefined
	konst  *cns.Value // a constant, folded by IKEMEN GO's own operators
	lo, hi int64      // an int's range; a bool's is 0 to 1
	prec   int        // the precedence of code's outermost operator
	owns   []slot     // the scratch slots its code reads, held until the value is used
	tern   *tern      // an ifelse of two constants: c, then a or b
	wide   bool       // a float not rounded to 32 bits yet: a comparison reads it as it is, a store rounds it
	truth  int8       // its truth where the path knows it and not its number: 1 true, -1 false, 0 not known
	// a bool's opposite where GDScript has a plain way to write it (x == 0 for x != 0), and that code's precedence
	neg     string
	negPrec int
	// what is so when this bool is true: tests that nothing changes while a controller is worked out (whether a redirect
	// found its target)
	implies []string
}

type tern struct {
	c    val
	a, b val
}

func undef() val { return val{k: kUndef} }

func konst(v cns.Value) val {
	switch {
	case v.IsUndefined():
		return undef()
	case v.IsFloat():
		code := floatLit(v.ToF())
		p := pAtom
		if strings.HasPrefix(code, "-") {
			p = pUnary
		}
		return val{k: kFloat, code: code, konst: &v, prec: p}
	case v.IsInt():
		i := int64(v.ToI())
		p := pAtom
		if i < 0 {
			p = pUnary
		}
		return val{k: kInt, code: intLit(i), konst: &v, lo: i, hi: i, prec: p}
	case v.IsBool():
		b, code := int64(0), "false"
		if v.ToB() {
			b, code = 1, "true"
		}
		return val{k: kBool, code: code, konst: &v, lo: b, hi: b}
	}
	panic(refusal("a value of type none"))
}

// in gives v's code as an operand of an operator of precedence p: on its right side, an operator of the same
// precedence also needs parentheses (GDScript's operators group left to right); comparisons never chain.
func in(v val, p int, right bool) string {
	if v.prec > p || right && v.prec == p || p == pCmp && v.prec == pCmp || p == pUnary && v.prec == pUnary {
		return "(" + v.code + ")"
	}
	return v.code
}

// known gives a condition's value when it is known as the code is written: a constant, or undefined, which IKEMEN GO
// reads as false.
func known(c val) (value, ok bool) {
	switch {
	case c.konst != nil:
		return c.konst.ToB(), true
	case c.k == kUndef:
		return false, true
	case c.truth != 0:
		return c.truth > 0, true
	}
	return false, false
}

// refusal is an expression or controller the backend has no form for yet: the build stops and names it.
type refusal string

// errFallback asks for the controller to be written in the fallback form.
var errFallback = errors.New("fallback")

// ctx is the entity an expression reads: ent, the one a trigger reads; oc, IKEMEN GO's oc, the one its evaluation
// started in, which a trigger's local scale is taken against; redirected, under a redirect.
type ctx struct {
	ent, oc    string
	redirected bool
}

var top = ctx{ent: "e", oc: "e"}

// writer holds generated lines.
type writer struct {
	lines []string
	ind   int
}

func (w *writer) line(format string, a ...any) {
	if format == "" {
		w.lines = append(w.lines, "")
		return
	}
	text := strings.NewReplacer(lineBreak, " ", opBreak, " ").Replace(fmt.Sprintf(format, a...))
	w.lines = append(w.lines, strings.Repeat("\t", w.ind)+text)
}

// fn is the state function being written.
type fn struct {
	w            *writer
	used         map[bool][]bool // scratch slots in use, by kind
	size         map[bool]int    // scratch slots the function declares, by kind
	targets      map[string]bool // redirect targets the function declares
	sites        int             // variable-id redirect sites numbered so far, each with a local of its own
	assigned     map[string]bool // the variables the code being lowered assigns with :=, by assignedKey
	pathsLeft    int             // the paths the attempt may still split into, the current one included; 0: no limit
	maxPaths     int             // what pathsLeft starts from: for each part of a trigger, and for the controller's own work
	ch           charFacts       // what the code reads from the character it is written for
	fallbackVars int             // fallback locals declared
	holes        []val           // the values the UndefinedGuards being written tested, innermost last
	fbHoles      []string        // the fallback form's
	// a trigger, as holds.go writes it
	answers  int               // the locals that keep whether a trigger holds, declared so far
	found    map[string]string // the searches made on every path to the code being written, by local; nil outside a trigger
	choosing bool              // a condition is written as one expression: split joins its arms (choose)
	got      *val              // what the condition being written gives
	facts    map[string]bool   // the tests decided on the way to the code being written, of those val.implies names
	// a PosSet that takes another's place (placedBy): on the way to the code being written, whether a Pos x of another has been read, and
	// the local of the first whose Pos y has
	otherX bool
	otherY string
	// the fallback form keeps the same two in locals, for a controller that has both
	fbPlaced bool
}

// charFacts is what the code written for a character reads from that character, the owner of every state it runs
// (IKEMEN GO's stateOwner, for the character's own states).
type charFacts struct {
	oldPow bool  // its pow takes the old bit order
	width  int32 // its localcoord's width
	// the code is the character's state -2 or -4 (or an expression that may be): it also runs while the character is in a
	// state of another's, so that what it reads from the state's owner is known only at run time
	foreign bool
	mugen   bool // a MUGEN character (ikemenversion 0.0): its counters carry over a change of state in a hit pause
}

func factsOf(ch *ir.Character) charFacts {
	mugen := ch.IkemenVersion[0] == 0 && ch.IkemenVersion[1] == 0
	facts := charFacts{oldPow: mugen && ch.MugenVersion[0] != 1, width: 320, mugen: mugen}
	if ch.Constants != nil { // a .def's [Info] with no localcoord gives 320
		facts.width = ch.Constants.Localcoord[0]
	}
	return facts
}

func newFn(ch charFacts) *fn {
	return &fn{w: &writer{}, used: map[bool][]bool{true: nil, false: nil}, size: map[bool]int{},
		targets: map[string]bool{}, ch: ch, maxPaths: defaultMaxPaths}
}

// fnState is what a failed attempt at a controller must not leave behind.
type fnState struct {
	used         map[bool][]bool
	size         map[bool]int
	targets      map[string]bool
	fallbackVars int
	answers      int
}

func (f *fn) snapshot() fnState {
	s := fnState{used: map[bool][]bool{}, size: map[bool]int{}, targets: map[string]bool{}, fallbackVars: f.fallbackVars, answers: f.answers}
	for k, v := range f.used {
		s.used[k] = append([]bool(nil), v...)
	}
	for k, v := range f.size {
		s.size[k] = v
	}
	for k, v := range f.targets {
		s.targets[k] = v
	}
	return s
}

func (f *fn) restore(s fnState) {
	f.used, f.size, f.targets, f.fallbackVars, f.answers = s.used, s.size, s.targets, s.fallbackVars, s.answers
}

func (f *fn) alloc(f32 bool) slot {
	u := f.used[f32]
	for i := range u {
		if !u[i] {
			u[i] = true
			return slot{f32, i}
		}
	}
	f.used[f32] = append(u, true)
	if n := len(f.used[f32]); n > f.size[f32] {
		f.size[f32] = n
	}
	return slot{f32, len(f.used[f32]) - 1}
}

func (f *fn) release(vs ...val) {
	for _, v := range vs {
		for _, s := range v.owns {
			f.used[s.f32][s.i] = false
		}
	}
}

func owns(vs ...val) []slot {
	var out []slot
	for _, v := range vs {
		out = append(out, v.owns...)
	}
	return out
}

// attempt writes body's lines into a writer of their own, at the current indentation, and gives them, or the refusal
// or error that stopped it (at names where), leaving f as it was before.
func (f *fn) attempt(at string, body func() error) (lines []string, err error) {
	outer := f.w
	save := f.snapshot()
	f.w = &writer{ind: outer.ind}
	outerPaths := f.pathsLeft
	f.pathsLeft = 0
	defer func() {
		f.pathsLeft = outerPaths // an attempt inside another gives the outer one its budget back
		f.choosing, f.found, f.facts = false, nil, nil
		if r := recover(); r != nil {
			switch r := r.(type) {
			case refusal:
				err = fmt.Errorf("%s: %s", at, string(r))
			case error:
				err = r
			default:
				panic(r)
			}
		}
		if err != nil {
			lines = nil
			f.restore(save)
		}
		f.w = outer
	}()
	if err := body(); err != nil {
		return nil, err
	}
	return f.w.lines, nil
}

// split writes "if cond:" with t in its branch and e in the else branch, leaving out one that writes nothing. Both arms
// start from the same scratch state, and each runs the rest of the expression and its continuation: the slots are restored
// between the arms only, since restoring them after the second would undo the releases its continuation made. In a
// condition written as one expression, the arms are joined into it instead (choose).
func (f *fn) split(cond val, t, e func()) {
	fact := ""
	if len(cond.implies) > 0 {
		fact = cond.implies[0]
	}
	if b, ok := f.facts[fact]; ok { // decided already
		if b {
			t()
		} else {
			e()
		}
		return
	}
	// Each split adds one path. The budget is checked before the continuation is written twice, since the
	// continuation can hold the rest of a long expression: past it, the attempt gives up (errFallback)
	if f.pathsLeft == 1 {
		panic(errFallback)
	}
	if f.pathsLeft > 1 {
		f.pathsLeft--
	}
	if f.choosing {
		f.choose(cond, t, e)
		return
	}
	save := map[bool][]bool{true: append([]bool(nil), f.used[true]...), false: append([]bool(nil), f.used[false]...)}
	found, outer := f.found, f.w
	branch := func(b func()) []string {
		f.w, f.found = &writer{ind: outer.ind + 1}, maps.Clone(found)
		b()
		return f.w.lines
	}
	var then, other []string
	f.given(fact, true, func() { then = branch(t) })
	f.used = save
	f.given(fact, false, func() { other = branch(e) })
	f.w, f.found = outer, found
	if len(then) == 0 {
		if len(other) == 0 {
			return
		}
		cond, then, other = notOf(cond), other, nil
	}
	f.w.line("if %s:", cond.code)
	f.w.lines = append(f.w.lines, then...)
	if len(other) > 0 {
		f.w.line("else:")
		f.w.lines = append(f.w.lines, other...)
	}
}

// given runs what is written where a fact is known; one without a name is none.
func (f *fn) given(fact string, is bool, run func()) {
	if fact == "" {
		run()
		return
	}
	known := f.facts
	f.facts = maps.Clone(known)
	if f.facts == nil {
		f.facts = map[string]bool{}
	}
	f.facts[fact] = is
	run()
	f.facts = known
}

// exists is the test of a redirect's local. Whether a search finds someone does not change while a controller is worked
// out: what a controller does before all its parameters are read (a move, for p2) can only change whom it finds.
func exists(local string) val {
	return val{k: kBool, code: local + " != null", lo: 0, hi: 1, prec: pCmp, neg: local + " == null", negPrec: pCmp,
		implies: []string{local}}
}

// search writes "local = code", a redirect's search, unless the same one has been made on every path to here.
func (f *fn) search(local, code string) {
	f.targets[local] = true
	if f.found != nil && f.found[local] == code {
		return
	}
	f.w.line("%s = %s", local, code)
	if f.found != nil {
		f.found[local] = code
	}
}

// store writes "slot = code" into a new slot and gives the value it holds.
func (f *fn) store(f32 bool, code string, from ...val) val {
	f.release(from...)
	s := f.alloc(f32)
	if code != s.String() { // a value already in the slot it gets back stays there
		f.w.line("%s = %s", s, code)
	}
	if f32 {
		return val{k: kFloat, code: s.String(), owns: []slot{s}}
	}
	return val{k: kInt, code: s.String(), lo: minI32, hi: maxI32, owns: []slot{s}}
}

// num gives v's number for a float operation, as IKEMEN GO's ToF reads it: an int that a float32 cannot hold exactly
// is rounded to one first.
func (f *fn) num(v val) val {
	switch {
	case v.konst != nil:
		return konst(cns.Float(v.konst.ToF()))
	case v.k == kFloat:
		return v
	case v.k == kInt && v.lo >= -exactF && v.hi <= exactF:
		return v
	case v.k == kInt:
		return f.store(true, v.code, v)
	case v.k == kBool:
		return val{k: kFloat, code: "float(" + v.code + ")", owns: v.owns}
	}
	return konst(cns.Float(0))
}

// floatOf gives v as a float-typed GDScript expression, as ToF reads it, for a store written in the very next line:
// the slots it reads are free again for the line after.
func (f *fn) floatOf(v val) string { return f.floatVal(v).code }

// floatVal is floatOf with its precedence, for a form that has an operator beside the value (in).
func (f *fn) floatVal(v val) val {
	if t := v.tern; t != nil {
		f.release(v)
		return val{k: kFloat, code: f.ternCode(t, konst(cns.Float(t.a.konst.ToF())), konst(cns.Float(t.b.konst.ToF()))), prec: pTernary}
	}
	n := f.num(v)
	if n.wide {
		n = f.store(true, n.code, n)
	}
	f.release(n, v)
	if n.k == kInt {
		return val{k: kFloat, code: "float(" + n.code + ")"}
	}
	return val{k: kFloat, code: n.code, prec: n.prec}
}

// intOf gives v's number as IKEMEN GO's ToI reads it, as an int expression and its range.
func (f *fn) intOf(v val) val {
	switch {
	case v.konst != nil:
		return konst(cns.Int(v.konst.ToI()))
	case v.tern != nil && v.k != kInt:
		a, b := konst(cns.Int(v.tern.a.konst.ToI())), konst(cns.Int(v.tern.b.konst.ToI()))
		return val{k: kInt, code: f.ternCode(v.tern, a, b), lo: min64(a.lo, b.lo), hi: max64(a.hi, b.hi),
			prec: pTernary, owns: v.owns}
	case v.k == kInt:
		return v
	case v.k == kBool:
		return val{k: kInt, code: "int(" + v.code + ")", lo: 0, hi: 1, owns: v.owns}
	case v.k == kFloat:
		return val{k: kInt, code: "Support.i32_of(" + v.code + ")", lo: minI32, hi: maxI32, owns: v.owns}
	}
	return konst(cns.Int(0))
}

func (f *fn) ternCode(t *tern, a, b val) string {
	return in(a, pTernary, false) + " if " + in(t.c, pTernary, false) + " else " + in(b, pTernary, true)
}

// boolOf gives v as a condition, as IKEMEN GO's ToB reads it.
func boolOf(v val) val {
	switch {
	case v.konst != nil:
		return konst(cns.Bool(v.konst.ToB()))
	case v.k == kBool:
		return v
	case v.k == kInt:
		return compare(in(v, pCmp, false), "!=", "==", "0", v.owns)
	case v.k == kFloat:
		return compare(in(v, pCmp, false), "!=", "==", "0.0", v.owns)
	}
	return konst(cns.Bool(false))
}

// opposites are the comparisons that hold where the other does not, of finite values.
var opposites = map[string]string{"Eq": "Ne", "Ne": "Eq", "Lt": "Ge", "Ge": "Lt", "Gt": "Le", "Le": "Gt"}

// compare is x op y, whose opposite is x other y.
func compare(x, op, other, y string, owns []slot) val {
	return val{k: kBool, code: x + " " + op + " " + y, lo: 0, hi: 1, prec: pCmp, neg: x + " " + other + " " + y, negPrec: pCmp, owns: owns}
}

// loweredKinds are the expression forms lower writes; any other is refused by name.
var loweredKinds = map[string]bool{"Int": true, "Float": true, "Undefined": true, "Var": true, "FVar": true,
	"SysVar": true, "SysFVar": true, "Assign": true, "Neg": true, "BitNot": true, "Not": true, "Add": true, "Sub": true,
	"Mul": true, "Div": true, "Mod": true, "Eq": true, "Ne": true, "Lt": true, "Le": true, "Gt": true, "Ge": true,
	"BitAnd": true, "BitOr": true, "BitXor": true, "And": true, "Or": true, "Xor": true, "Pow": true, "Range": true,
	"IfElse": true, "Cond": true, "AndThen": true, "OrElse": true, "Trigger": true, "Redirect": true,
	"UndefinedGuard": true, "Hole": true, "CallerArgs": true}

// lower writes n's statements and calls k with its value, once on each path.
func (f *fn) lower(n *ir.Node, cx ctx, k func(val)) {
	if !loweredKinds[n.Kind] {
		panic(refusal("the expression form " + n.Kind))
	}
	switch n.Kind {
	case "Int":
		if n.Int < minI32 || n.Int > maxI32 {
			panic(refusal(fmt.Sprintf("the int64 literal %d", n.Int)))
		}
		k(konst(cns.Int(int32(n.Int))))
	case "Float":
		if n.Float == nil {
			panic(refusal("Float literal without a value"))
		}
		k(konst(cns.Float(float32(*n.Float))))
	case "Undefined":
		k(undef())
	case "Var", "FVar", "SysVar", "SysFVar":
		f.lower(n.Kids[0], cx, func(ix val) {
			i := constIndex(ix, n.Kind)
			v := varRead(n.Kind, cx.ent, i)
			// a variable the same code assigns with := is read into a slot at once: IKEMEN GO pushes its value here,
			// and a read left as an expression would see the assignment written before the expression is
			if (cx.ent == "e" || mayBeSelf(cx.ent)) && f.assigned[assignedKey(n.Kind, i)] {
				v = f.store(v.k == kFloat, v.code)
			}
			k(v)
		})
	case "Assign":
		if cx.redirected {
			panic(refusal(":= under a redirect"))
		}
		f.lower(n.Kids[0], cx, func(ix val) {
			i := constIndex(ix, n.Name)
			f.lower(n.Kids[1], cx, func(v val) { k(f.assign(n.Name, i, v)) })
		})
	case "Neg", "BitNot", "Not":
		f.lower(n.Kids[0], cx, func(v val) { f.unary(n.Kind, v, k) })
	case "Add", "Sub", "Mul", "Div", "Mod", "Eq", "Ne", "Lt", "Le", "Gt", "Ge", "BitAnd", "BitOr", "BitXor", "And", "Or",
		"Xor":
		f.lower(n.Kids[0], cx, func(a val) {
			f.lower(n.Kids[1], cx, func(b val) { f.binary(n.Kind, a, b, k) })
		})
	case "Pow":
		panic(errFallback)
	case "Range":
		f.lower(n.Kids[0], cx, func(x val) {
			f.lower(n.Kids[1], cx, func(lo val) {
				f.lower(n.Kids[2], cx, func(hi val) { f.rangeCheck(n.Form, x, lo, hi, k) })
			})
		})
	case "IfElse":
		f.lower(n.Kids[0], cx, func(c val) {
			f.lower(n.Kids[1], cx, func(a val) {
				f.lower(n.Kids[2], cx, func(b val) { f.ifElse(c, a, b, k) })
			})
		})
	case "Cond":
		f.lower(n.Kids[0], cx, func(c val) {
			if b, ok := known(c); ok {
				f.release(c)
				if b {
					f.lower(n.Kids[1], cx, k)
				} else {
					f.lower(n.Kids[2], cx, k)
				}
				return
			}
			f.release(c)
			f.split(boolOf(c), func() { f.lower(n.Kids[1], cx, k) }, func() { f.lower(n.Kids[2], cx, k) })
		})
	case "AndThen", "OrElse":
		f.shortCircuit(n, cx, k)
	case "Trigger":
		f.trigger(n, cx, k)
	case "Redirect":
		f.redirect(n, cx, k)
	case "UndefinedGuard":
		// jsf8 (bytecode.go): an undefined value skips the comparison and is the result. On each path the value's
		// tag is known as the code is written, so the guard is written away: undefined, or the comparison of it.
		f.lower(n.Kids[0], cx, func(v val) {
			if v.k == kUndef {
				k(v)
				return
			}
			f.holes = append(f.holes, v)
			defer func() { f.holes = f.holes[:len(f.holes)-1] }()
			f.lower(n.Kids[1], cx, k)
		})
	case "CallerArgs":
		// OC_nordrun (bytecode.go 2033-2037): a redirected trigger's arguments run from oc, without the redirect, and
		// the redirect then applies to the trigger itself
		f.lower(n.Kids[0], ctx{ent: cx.oc, oc: cx.oc, redirected: cx.redirected}, k)
	case "Hole":
		if len(f.holes) == 0 {
			panic(refusal("a Hole outside an UndefinedGuard"))
		}
		k(f.holes[len(f.holes)-1])
	default:
		panic(refusal("the expression form " + n.Kind))
	}
}

// shortCircuit writes IKEMEN GO's and_then and or_else, the jz and jnz its compiler emits between the lines of a
// folded trigger (ir-spec section 5): the left operand c decides when it is false (AndThen) or true (OrElse), and is
// then the value, the right operand r not run; otherwise r is run and is the value. Two bools, the right one a single
// expression with no statement of its own, are GDScript's and and or, which stop early alike and give the same bool;
// anything else splits the paths, as a cond does, and on the path where c decides, c's value is the constant it must
// be where its kind gives one (an int's 0, a bool), and c itself otherwise (a float's zero keeps its sign).
func (f *fn) shortCircuit(n *ir.Node, cx ctx, k func(val)) {
	orElse := n.Kind == "OrElse"
	f.lower(n.Kids[0], cx, func(c val) {
		if b, ok := known(c); ok {
			if b == orElse {
				k(c)
			} else {
				f.release(c)
				f.lower(n.Kids[1], cx, k)
			}
			return
		}
		if c.k == kBool {
			if r, ok := f.pure(n.Kids[1], cx); ok && r.k == kBool {
				if orElse {
					k(val{k: kBool, code: in(c, pOr, false) + " or " + in(r, pOr, true), lo: 0, hi: 1, prec: pOr,
						owns: owns(c, r)})
				} else {
					k(val{k: kBool, code: in(c, pAnd, false) + " and " + in(r, pAnd, true), lo: 0, hi: 1, prec: pAnd,
						owns: owns(c, r)})
				}
				return
			} else if ok {
				f.release(r)
			}
		}
		decided := c
		switch {
		case c.k == kBool:
			decided = konst(cns.Bool(orElse))
		case c.k == kInt && !orElse:
			decided = konst(cns.Int(0))
		case orElse:
			decided.truth = 1
		default:
			decided.truth = -1
		}
		goOn := func() {
			f.release(c)
			f.lower(n.Kids[1], cx, k)
		}
		stop := func() {
			if decided.konst != nil {
				f.release(c)
			}
			k(decided)
		}
		if orElse {
			f.split(boolOf(c), stop, goOn)
		} else {
			f.split(boolOf(c), goOn, stop)
		}
	})
}

// pure lowers n alone and gives its value, if it is one expression that writes no statement of its own and takes one
// path; otherwise ok is false and f is as it was.
func (f *fn) pure(n *ir.Node, cx ctx) (v val, ok bool) {
	// a probe has the same limit as the expression it probes, so that a large operand cannot expand unchecked, and
	// gives back what it spent: only the real lowering is charged
	outer, save, budget, choosing, found := f.w, f.snapshot(), f.pathsLeft, f.choosing, maps.Clone(f.found)
	f.w, f.choosing = &writer{ind: outer.ind}, false
	defer func() {
		f.pathsLeft, f.choosing = budget, choosing
		written := len(f.w.lines)
		f.w = outer
		if !ok || written != 0 {
			ok = false
			f.restore(save)
			f.found = found // a search it wrote is not made
		}
	}()
	var got []val
	f.lower(n, cx, func(x val) { got = append(got, x) })
	if len(got) != 1 {
		return val{}, false
	}
	return got[0], true
}

func constIndex(ix val, what string) int64 {
	if ix.konst == nil || ix.konst.ToI() < 0 {
		panic(refusal(what + " with an index that is not a constant of 0 or more"))
	}
	return int64(ix.konst.ToI())
}

var varMaps = map[string]string{"Var": "vars", "FVar": "fvars", "SysVar": "sysvars", "SysFVar": "sysfvars"}

func varRead(kindName, ent string, i int64) val {
	m := varMaps[kindName]
	if kindName == "FVar" || kindName == "SysFVar" {
		return val{k: kFloat, code: fmt.Sprintf("%s.%s.get(%d, 0.0)", ent, m, i)}
	}
	return val{k: kInt, code: fmt.Sprintf("%s.%s.get(%d, 0)", ent, m, i), lo: minI32, hi: maxI32}
}

// assign writes var(i) := v and gives what IKEMEN GO's varSet returns, which OC_st_var leaves on the stack
// (bytecode.go 2402-2405, char.go 8104-8112): the value stored itself, a constant as it stands and any other value from a
// slot of its own, never a read of the variable, which a later := in the same unit could change.
func (f *fn) assign(name string, i int64, v val) val {
	m, ok := varMaps[name]
	if !ok {
		panic(refusal(":= on " + name))
	}
	var stored val
	if name == "FVar" || name == "SysFVar" {
		if v.konst != nil {
			stored = konst(cns.Float(v.konst.ToF()))
		} else {
			stored = f.store(true, f.floatOf(v), v)
		}
	} else {
		iv := f.intOf(v)
		if iv.konst != nil {
			stored = iv
		} else {
			lo, hi := iv.lo, iv.hi
			stored = f.store(false, iv.code, iv, v)
			stored.lo, stored.hi = lo, hi
		}
	}
	f.w.line("e.%s[%d] = %s", m, i, stored.code)
	return stored
}

// asInt0 reads an undefined operand as the int 0: every operator but !, the range checks and the functions does
// (ir-spec.md section 6; run, probe 12): ToI and ToF give 0, ToB false, and the tag decides the path as an int's.
func asInt0(v val) val {
	if v.k == kUndef {
		return konst(cns.Int(0))
	}
	return v
}

var gdOps = map[string]string{"Add": "+", "Sub": "-", "Mul": "*", "Div": "/", "Mod": "%", "Eq": "==", "Ne": "!=",
	"Lt": "<", "Le": "<=", "Gt": ">", "Ge": ">=", "BitAnd": "&", "BitOr": "|", "BitXor": "^"}

var opPrec = map[string]int{"Add": pAdd, "Sub": pAdd, "Mul": pMul, "Div": pMul, "Mod": pMul, "Eq": pCmp, "Ne": pCmp,
	"Lt": pCmp, "Le": pCmp, "Gt": pCmp, "Ge": pCmp, "BitAnd": pBitAnd, "BitOr": pBitOr, "BitXor": pBitXor}

// infix writes x op y with the parentheses GDScript's precedence needs.
func infix(op string, x, y val) string {
	p := opPrec[op]
	return in(x, p, false) + " " + gdOps[op] + " " + in(y, p, true)
}

func (f *fn) binary(op string, a, b val, k func(val)) {
	a, b = asInt0(a), asInt0(b)
	if (op == "Div" && b.konst != nil && b.konst.ToF() == 0) || (op == "Mod" && b.konst != nil && b.konst.ToI() == 0) {
		f.release(a, b)
		k(undef())
		return
	}
	if a.konst != nil && b.konst != nil {
		r, err := cns.Fold(op, *a.konst, *b.konst)
		if err != nil {
			panic(refusal(err.Error()))
		}
		k(konst(r))
		return
	}
	floatPath := a.k == kFloat || b.k == kFloat
	switch op {
	case "Add", "Sub", "Mul":
		if floatPath {
			x, y := f.num(a), f.num(b)
			k(f.store(true, infix(op, x, y), x, y))
			return
		}
		x, y := f.intOf(a), f.intOf(b)
		lo, hi := arith(op, x, y)
		f.intResult(infix(op, x, y), opPrec[op], lo, hi, k, x, y)
	case "Div":
		f.nonZero(b, false, func() {
			if floatPath {
				x, y := f.num(a), f.num(b)
				k(f.store(true, infix(op, x, y), x, y))
				return
			}
			x, y := f.intOf(a), f.intOf(b)
			m := max64(-x.lo, x.hi)
			if y.konst != nil {
				m /= max64(-y.lo, y.hi)
			}
			lo, hi := -m, m
			if !(x.lo == minI32 && y.lo <= -1 && y.hi >= -1) { // only MinInt32 / -1 overflows
				lo, hi = max64(lo, minI32), min64(hi, maxI32)
			}
			f.intResult(infix(op, x, y), pMul, lo, hi, k, x, y)
		}, k, a, b)
	case "Mod":
		y := f.intOf(b)
		f.nonZero(y, true, func() {
			x := f.intOf(a)
			m := max64(-y.lo, y.hi)
			lo, hi := -m+1, m-1
			if x.lo >= 0 {
				lo = 0
			}
			k(val{k: kInt, code: infix(op, x, y), lo: lo, hi: hi, prec: pMul, owns: owns(x, y)})
		}, k, a, y)
	case "Eq", "Ne", "Lt", "Le", "Gt", "Ge":
		var x, y val
		if floatPath {
			x, y = f.num(a), f.num(b)
		} else {
			x, y = f.intOf(a), f.intOf(b)
		}
		k(val{k: kBool, code: infix(op, x, y), lo: 0, hi: 1, prec: pCmp, neg: infix(opposites[op], x, y), negPrec: pCmp, owns: owns(x, y)})
	case "BitAnd", "BitOr", "BitXor":
		x, y := f.intOf(a), f.intOf(b)
		lo, hi := int64(minI32), int64(maxI32)
		if op == "BitAnd" {
			switch {
			case x.lo >= 0 && y.lo >= 0:
				lo, hi = 0, min64(x.hi, y.hi)
			case x.lo >= 0:
				lo, hi = 0, x.hi
			case y.lo >= 0:
				lo, hi = 0, y.hi
			}
		}
		k(val{k: kInt, code: infix(op, x, y), lo: lo, hi: hi, prec: opPrec[op], owns: owns(x, y)})
	case "And", "Or", "Xor":
		f.logical(op, boolOf(a), boolOf(b), k)
	default:
		panic(refusal("the operator " + op))
	}
}

// logical writes &&, || or ^^ on two conditions, both already evaluated: a constant operand decides or drops out.
func (f *fn) logical(op string, x, y val, k func(val)) {
	for _, pair := range [][2]val{{x, y}, {y, x}} {
		c, other := pair[0], pair[1]
		if c.konst == nil {
			continue
		}
		switch b := c.konst.ToB(); {
		case op == "And" && !b, op == "Or" && b:
			f.release(other)
			k(c)
		case op == "Xor" && b:
			f.unary("Not", other, k)
		default: // true and x, false or x, false xor x: x
			k(other)
		}
		return
	}
	switch op {
	case "And":
		k(val{k: kBool, code: in(x, pAnd, false) + " and " + in(y, pAnd, true), lo: 0, hi: 1, prec: pAnd,
			owns: owns(x, y)})
	case "Or":
		k(val{k: kBool, code: in(x, pOr, false) + " or " + in(y, pOr, true), lo: 0, hi: 1, prec: pOr, owns: owns(x, y)})
	default:
		k(val{k: kBool, code: in(x, pCmp, false) + " != " + in(y, pCmp, true), lo: 0, hi: 1, prec: pCmp,
			owns: owns(x, y)})
	}
}

// nonZero runs then when the divisor y is not 0 as IKEMEN GO tests it (ToF for /, ToI for %: asInt says y is already
// ToI's), and gives undefined otherwise: a constant decides it as the code is written, anything else at run time.
func (f *fn) nonZero(y val, asInt bool, then func(), k func(val), operands ...val) {
	if y.konst != nil {
		then()
		return
	}
	var zero val
	switch {
	case y.k == kFloat && !asInt:
		zero = compare(in(y, pCmp, false), "==", "!=", "0.0", y.owns)
	case y.k == kBool:
		zero = notOf(y)
	default:
		zero = compare(in(y, pCmp, false), "==", "!=", "0", y.owns)
	}
	f.split(zero, func() {
		f.release(operands...)
		k(undef())
	}, then)
}

func arith(op string, x, y val) (int64, int64) {
	switch op {
	case "Add":
		return x.lo + y.lo, x.hi + y.hi
	case "Sub":
		return x.lo - y.hi, x.hi - y.lo
	}
	ps := []int64{x.lo * y.lo, x.lo * y.hi, x.hi * y.lo, x.hi * y.hi}
	lo, hi := ps[0], ps[0]
	for _, p := range ps[1:] {
		lo, hi = min64(lo, p), max64(hi, p)
	}
	return lo, hi
}

// intResult gives an int operation's value: the plain expression when its range stays in int32, else a store into
// wrap_i32, which wraps as Go's int32 arithmetic does.
func (f *fn) intResult(code string, prec int, lo, hi int64, k func(val), from ...val) {
	if lo >= minI32 && hi <= maxI32 {
		k(val{k: kInt, code: code, lo: lo, hi: hi, prec: prec, owns: owns(from...)})
		return
	}
	k(f.store(false, code, from...))
}

func (f *fn) unary(op string, v val, k func(val)) {
	if op == "Not" && v.k == kUndef {
		k(undef()) // ! keeps undefined
		return
	}
	v = asInt0(v)
	if v.konst != nil {
		r, err := cns.Fold(op, *v.konst)
		if err != nil {
			panic(refusal(err.Error()))
		}
		k(konst(r))
		return
	}
	switch op {
	case "Neg":
		if v.k == kFloat {
			k(val{k: kFloat, code: "-" + in(v, pUnary, false), prec: pUnary, wide: v.wide, owns: v.owns})
			return
		}
		x := f.intOf(v)
		f.intResult("-"+in(x, pUnary, false), pUnary, -x.hi, -x.lo, k, x)
	case "BitNot":
		x := f.intOf(v)
		k(val{k: kInt, code: "~" + in(x, pUnary, false), lo: ^x.hi, hi: ^x.lo, prec: pUnary, owns: x.owns})
	case "Not":
		k(notOf(boolOf(v)))
	}
}

var rangeOps = map[string][2]string{"[]": {"<=", "<="}, "[)": {"<=", "<"}, "(]": {"<", "<="}, "()": {"<", "<"}}

func (f *fn) rangeCheck(form string, x, lo, hi val, k func(val)) {
	if x.k == kUndef || lo.k == kUndef || hi.k == kUndef {
		f.release(x, lo, hi)
		k(undef()) // a range check keeps undefined
		return
	}
	ops, ok := rangeOps[form]
	if !ok {
		panic(refusal("the range form " + form))
	}
	if x.konst != nil && lo.konst != nil && hi.konst != nil {
		r, err := cns.Fold("Range"+form, *x.konst, *lo.konst, *hi.konst)
		if err != nil {
			panic(refusal(err.Error()))
		}
		k(konst(r))
		return
	}
	if x.k == kFloat || lo.k == kFloat || hi.k == kFloat {
		x, lo, hi = f.num(x), f.num(lo), f.num(hi)
	} else {
		x, lo, hi = f.intOf(x), f.intOf(lo), f.intOf(hi)
	}
	code := fmt.Sprintf("%s %s %s and %s %s %s", in(lo, pCmp, false), ops[0], in(x, pCmp, true), in(x, pCmp, false),
		ops[1], in(hi, pCmp, true))
	k(val{k: kBool, code: code, lo: 0, hi: 1, prec: pAnd, owns: owns(x, lo, hi)})
}

// ifElse chooses between a and b, both already evaluated, as IKEMEN GO's ifelse does: the branch taken keeps its own
// tag. Two branches of the same tag are one expression; branches of different tags split the code.
func (f *fn) ifElse(c, a, b val, k func(val)) {
	if t, ok := known(c); ok {
		f.release(c)
		if t {
			f.release(b)
			k(a)
		} else {
			f.release(a)
			k(b)
		}
		return
	}
	cond := boolOf(c)
	if a.k != b.k {
		f.release(c)
		f.split(cond, func() { f.release(b); k(a) }, func() { f.release(a); k(b) }) // each path, the arm it does not use
		return
	}
	if a.k == kUndef {
		f.release(c)
		k(undef())
		return
	}
	v := val{k: a.k, code: in(a, pTernary, false) + " if " + in(cond, pTernary, false) + " else " + in(b, pTernary, true),
		lo: min64(a.lo, b.lo), hi: max64(a.hi, b.hi), prec: pTernary, wide: a.wide || b.wide, owns: owns(a, b, cond)}
	if a.konst != nil && b.konst != nil {
		v.tern = &tern{c: cond, a: a, b: b}
	}
	k(v)
}

// redirect evaluates its body in the entity it names: enemy(n), p2 or enemynear(n). A target that does not exist
// makes the whole term undefined and skips it (ir-spec.md section 7).
func (f *fn) redirect(n *ir.Node, cx ctx, k func(val)) {
	f.redirectTarget(n, cx, func(local string) {
		f.split(exists(local), func() {
			x, y := f.otherX, f.otherY
			defer func() { f.otherX, f.otherY = x, y }() // k writes all that follows on this path
			f.otherX = x || isPos(n.Body, "x")
			if y == "" && isPos(n.Body, "y") {
				f.otherY = local
			}
			f.redirectBody(n.Body, local, cx, k)
		}, func() { k(undef()) })
	})
}

// isPos reports whether a redirect's body is the trigger Pos x or Pos y itself.
func isPos(body *ir.Node, axis string) bool {
	return body.Kind == "Trigger" && body.Name == "Pos" && body.Arg == axis
}

// readsOther reports whether an expression has a redirect to Pos x or Pos y anywhere in it.
func readsOther(n *ir.Node, axis string) bool {
	if n == nil {
		return false
	}
	return n.Kind == "Redirect" && isPos(n.Body, axis) || readsOther(n.Body, axis) ||
		slices.ContainsFunc(n.Kids, func(k *ir.Node) bool { return readsOther(k, axis) })
}

// redirectTarget writes the search for a redirect's target into a local of its own, on each path the id's lowering
// takes, and goes on with the local: OC_enemy's Char.enemy (bytecode.go 1978-1984), OC_p2's Char.p2 (2006-2011),
// OC_parent's and OC_root's Char.parent and Char.root (1939-1952), OC_enemynear's Char.enemyNearTrigger (1985-1990), which is enemyNear without the P2 list (its log of a missing
// enemy is a message only), OC_playerid's Char.playerIDTrigger (1992-1998). The id is the stack's ToI, 0 when undefined.
func (f *fn) redirectTarget(n *ir.Node, cx ctx, k func(local string)) {
	if why := redirectRefusal(n, cx.redirected); why != "" {
		panic(refusal(why))
	}
	if n.Name == "p2" || n.Name == "parent" || n.Name == "root" {
		f.search(n.Name, cx.ent+"."+n.Name+"()")
		k(n.Name)
		return
	}
	if n.Name == "helper" || n.Name == "target" {
		f.pairTarget(n, cx, k)
		return
	}
	f.lower(n.Kids[0], cx, func(id val) {
		// a constant id has the local of its id; a variable id one of its own, since the body's value may still be an
		// unwritten expression on that local when a later search of the same kind runs
		base := redirectNames[n.Name]
		local, code := fmt.Sprintf("%s_n%d", base, f.sites), "0"
		switch {
		case id.konst != nil:
			local, code = targetName(base, id.konst.ToI()), fmt.Sprint(id.konst.ToI())
		case id.k != kUndef:
			code = f.intOf(id).code
		}
		if id.konst == nil {
			f.sites++
		}
		f.search(local, redirectSearch(n.Name, cx.ent, code))
		f.release(id)
		k(local)
	})
}

// redirectNames are the redirects of one argument, each with the name its local begins with.
var redirectNames = map[string]string{"enemy": "enemy", "enemynear": "enemy_near", "playerid": "player_id"}

// redirectSearch is the call that finds the target of one of them, from ent.
func redirectSearch(name, ent, id string) string {
	switch name {
	case "enemynear":
		return fmt.Sprintf("%s.world.enemy_near(%s, %s, false)", ent, ent, id)
	case "playerid":
		return fmt.Sprintf("%s.world.player_by_id(%s)", ent, id)
	}
	return fmt.Sprintf("Redirect.enemy(%s, %s)", ent, id)
}

// mayBeSelf reports whether a redirect's local may be the entity that redirects.
func mayBeSelf(local string) bool {
	return strings.HasPrefix(local, redirectNames["playerid"]) || strings.HasPrefix(local, "helper")
}

// pairTarget is redirectTarget for the redirects of two arguments, the id then the index (IKEMEN GO's compiler pushes
// -1 and 0 for target without them, and 0 for helper's index): OC_helper's Char.helperTrigger and OC_target's
// Char.targetTrigger (bytecode.go 1953-1970), each argument the stack's ToI, 0 when undefined. A constant id at index 0
// has the local of its id; any other pair one of its own.
func (f *fn) pairTarget(n *ir.Node, cx ctx, k func(local string)) {
	f.lower(n.Kids[0], cx, func(id val) {
		f.lower(n.Kids[1], cx, func(idx val) {
			code := func(v val) string {
				if v.k == kUndef {
					return "0"
				}
				return f.intOf(v).code
			}
			local := fmt.Sprintf("%s_n%d", n.Name, f.sites)
			if id.konst != nil && idx.konst != nil && idx.konst.ToI() == 0 {
				local = targetName(n.Name, id.konst.ToI())
			} else {
				f.sites++
			}
			f.search(local, fmt.Sprintf("%s.%s_trigger(%s, %s)", cx.ent, n.Name, code(id), code(idx)))
			f.release(id)
			f.release(idx)
			k(local)
		})
	})
}

// redirectRefusal is why the backend cannot write a redirect wherever it stands, or "": a redirect inside another, or
// one to anything but enemy(n), p2, enemynear(n), playerid(n), helper(id, index), target(id, index), parent and root. Whether n is a constant
// shows only as it is lowered.
func redirectRefusal(n *ir.Node, redirected bool) string {
	if redirected {
		return "a redirect inside a redirect"
	}
	switch n.Name {
	case "enemy", "enemynear", "playerid":
		if len(n.Kids) != 1 {
			return n.Name + " without one argument"
		}
	case "p2", "parent", "root":
		if len(n.Kids) != 0 {
			return n.Name + " with an argument"
		}
	case "helper", "target":
		if len(n.Kids) != 2 {
			return n.Name + " without two arguments"
		}
	default:
		return "the redirect " + n.Name
	}
	return ""
}

func targetName(base string, i int32) string {
	switch {
	case i == 0:
		return base
	case i < 0: // a name has no minus sign: target's default id, -1, is target_m1
		return fmt.Sprintf("%s_m%d", base, -int64(i))
	}
	return fmt.Sprintf("%s_%d", base, i)
}

// redirectBody lowers a redirect's body: under the reset marker in the caller, its target still checked; cond's run
// from the target, which is then IKEMEN GO's oc too (OC_run calls run(c), which takes c as its oc); any other term in
// the target, with oc still the caller.
func (f *fn) redirectBody(b *ir.Node, local string, cx ctx, k func(val)) {
	switch b.Kind {
	case "InCaller":
		f.lower(b.Kids[0], ctx{ent: cx.oc, oc: cx.oc, redirected: true}, k)
	case "RunIn":
		if len(b.Kids) != 1 {
			panic(refusal("a redirected run of more than one expression"))
		}
		f.lower(b.Kids[0], ctx{ent: local, oc: local, redirected: true}, k)
	case "CallerArgs":
		panic(refusal("a redirected trigger's arguments"))
	default:
		f.lower(b, ctx{ent: local, oc: cx.oc, redirected: true}, k)
	}
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// assignedKey names a variable for fn.assigned: its kind (Var, FVar, SysVar, SysFVar) and index.
func assignedKey(kind string, i int64) string { return fmt.Sprintf("%s:%d", kind, i) }

// assignedVars gives the variables the nodes assign with := at a constant index (the entity's own: := under a redirect
// is refused).
func assignedVars(ns ...*ir.Node) map[string]bool {
	out := map[string]bool{}
	var walk func(n *ir.Node)
	walk = func(n *ir.Node) {
		if n == nil {
			return
		}
		if n.Kind == "Assign" && len(n.Kids) == 2 && n.Kids[0].Kind == "Int" {
			out[assignedKey(n.Name, n.Kids[0].Int)] = true
		}
		for _, k := range n.Kids {
			walk(k)
		}
		walk(n.Body)
	}
	for _, n := range ns {
		walk(n)
	}
	return out
}
