//go:build go1.22

package cns

// vibugen's decoder for IKEMEN GO's expression bytecode: lifts the stack code into trees, and encodes
// trees back into the same bytes. The trees keep IKEMEN GO's own opcode names.

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// vgNode is one node of an expression tree lifted from IKEMEN GO's stack bytecode.
//
// A tree keeps everything its bytecode holds except what can be computed from the tree: the length of
// a sub-expression or redirect body and the distance of a jump are not stored. Encoding a tree computes
// them again, so comparing the encoded bytes with the compiled ones checks the shape of the tree.
//
// Op is an opcode name, IKEMEN GO's constant without "OC_" (family members keep their prefix: ex_,
// ex2_, ex3_, const_, st_), or one of the shapes the lifter builds out of several opcodes:
//
//	and_then (c r)     c jz r: if c is false it is the value, else r; r is not run
//	or_else (c r)      c jnz r: if c is true it is the value, else r
//	cond (c a b)       c jz a jmp b: a or b, only the chosen one is run
//	jmp (x)            x, then a jump to the end of the running code; it changes nothing but the bytes
//	jsf8 (x y)         if x is undefined it is the value and y is not run; else y, where _ in y is x
//	_                  the value jsf8 tested
//	pop (x y)          x is run and its value dropped, then y
//	rdreset (x)        a redirect body that starts with rdreset
//	run, nordrun (...) a sub-expression with its own end; it may leave more than one value
type vgNode struct {
	Op string `json:"op"`
	// Immediates in byte order. A float constant's is its 32-bit pattern; a str immediate is its
	// index in the character's string pool.
	Imm []int64 `json:"imm,omitempty"`
	// The pool text of each str immediate, for reading, with its bytes (vgText). Encoding uses Imm.
	Str  []vgText  `json:"str,omitempty"`
	Args []*vgNode `json:"args,omitempty"`
	// A redirect's body: the bytes after the redirect opcode and its 32-bit length, which IKEMEN GO
	// skips when the redirect fails. Which of them run in the other entity is a reading for ir-spec.md
	// (in IKEMEN GO's run loop the redirect holds for the next opcode only).
	Body *vgNode `json:"body,omitempty"`
	// The form of each jump in the shape: "8" (8-bit distance), "end" (8-bit 0: to the end of the
	// running code) or "32" (32-bit distance). and_then, or_else, jmp and jsf8 have one; cond has two.
	J []string `json:"j,omitempty"`
}

// vgHole is the value jsf8 tested, inside its second operand.
const vgHole = "_"

type vgOpInfo struct {
	prefix []byte // the opcode, or a family's opcode and the member's
	eff    vgEff
}

var vgByName map[string]vgOpInfo

// vgOpTable builds the reverse of the generated table: name to bytes.
func vgOpTable() map[string]vgOpInfo {
	if vgByName != nil {
		return vgByName
	}
	vgByName = map[string]vgOpInfo{}
	famOp := map[string]OpCode{}
	for op, e := range vgOps[""] {
		if e.family != "" {
			famOp[e.family] = op
		}
	}
	for fam, ops := range vgOps {
		for op, e := range ops {
			info := vgOpInfo{eff: e}
			if fam == "" {
				info.prefix = []byte{byte(op)}
			} else {
				info.prefix = []byte{byte(famOp[fam]), byte(op)}
			}
			if _, dup := vgByName[e.name]; dup {
				panic("two opcodes named " + e.name)
			}
			vgByName[e.name] = info
		}
	}
	return vgByName
}

// vgCheckFixes reports hand-made table entries that name no opcode, for example after a rename.
func vgCheckFixes() []string {
	var bad []string
	for name := range vgKnownOdd {
		if e, ok := vgOpTable()[name]; !ok || !e.eff.odd {
			bad = append(bad, name+" (known odd)")
		}
	}
	for name := range vgImmFix {
		if _, ok := vgOpTable()[name]; !ok {
			bad = append(bad, name+" (immediate fix)")
		}
	}
	return bad
}

func vgOpcode(name string) byte {
	info, ok := vgOpTable()[name]
	if !ok || len(info.prefix) != 1 {
		panic("no top-level opcode " + name)
	}
	return info.prefix[0]
}

// String writes the tree as an s-expression.
func (n *vgNode) String() string {
	if n == nil {
		return "<empty>"
	}
	var sb strings.Builder
	n.write(&sb)
	return sb.String()
}

func (n *vgNode) write(sb *strings.Builder) {
	switch n.Op {
	case "int8", "int", "int64":
		sb.WriteString(strconv.FormatInt(n.Imm[0], 10))
		if n.Op != "int8" {
			sb.WriteString("_" + n.Op)
		}
		return
	case "float":
		f := math.Float32frombits(uint32(n.Imm[0]))
		if f != f {
			fmt.Fprintf(sb, "nan_0x%08x", uint32(n.Imm[0]))
		} else {
			sb.WriteString(strconv.FormatFloat(float64(f), 'g', -1, 32) + "f")
		}
		return
	}
	if len(n.Imm) == 0 && len(n.Args) == 0 && n.Body == nil && len(n.J) == 0 {
		sb.WriteString(n.Op)
		return
	}
	sb.WriteString("(" + n.Op)
	for _, j := range n.J {
		sb.WriteString("/" + j)
	}
	for k, v := range n.Imm {
		if k < len(n.Str) && len(n.Str[k]) != 0 {
			sb.WriteString(" " + strconv.Quote(string(n.Str[k])))
		} else {
			sb.WriteString(" #" + strconv.FormatInt(v, 10))
		}
	}
	for _, a := range n.Args {
		sb.WriteString(" ")
		a.write(sb)
	}
	if n.Body != nil {
		sb.WriteString(" => ")
		n.Body.write(sb)
	}
	sb.WriteString(")")
}

// ---- lifting

// vgSlot is one value on the lifter's stack: a node, or one of the values a sub-expression left.
type vgSlot struct {
	n    *vgNode
	part int
	of   int // how many values n left
}

type vgStack struct {
	s []vgSlot
	// A value dropped by a pop that no jump explains, waiting for the next value pushed at its depth.
	dropped map[int]*vgNode
}

func (st *vgStack) clone() *vgStack {
	c := &vgStack{s: append([]vgSlot{}, st.s...), dropped: map[int]*vgNode{}}
	for k, v := range st.dropped {
		c.dropped[k] = v
	}
	return c
}

func (st *vgStack) push(n *vgNode) {
	if x, ok := st.dropped[len(st.s)]; ok {
		delete(st.dropped, len(st.s))
		n = &vgNode{Op: "pop", Args: []*vgNode{x, n}}
	}
	st.s = append(st.s, vgSlot{n: n, of: 1})
}

// take pops k slots and returns them as operands: the values one sub-expression left count as one operand.
func (st *vgStack) take(k int) ([]*vgNode, error) {
	if k > len(st.s) {
		return nil, fmt.Errorf("pop from a short stack")
	}
	sl := st.s[len(st.s)-k:]
	st.s = st.s[:len(st.s)-k]
	var args []*vgNode
	for j := 0; j < len(sl); {
		s := sl[j]
		if s.part != 0 || j+s.of > len(sl) {
			return nil, fmt.Errorf("an operand takes part of a sub-expression's values")
		}
		for p := 1; p < s.of; p++ {
			if sl[j+p].n != s.n || sl[j+p].part != p {
				return nil, fmt.Errorf("a sub-expression's values are not taken together")
			}
		}
		args = append(args, s.n)
		j += s.of
	}
	return args, nil
}

type vgLifter struct {
	code []byte // the running code: a whole expression, or a run/nordrun sub-expression
	pool []string
}

// vgJumpOut is an unconditional jump that ends a range.
type vgJumpOut struct {
	target int
	form   string
}

func (l *vgLifter) i32(i int) (int, error) {
	if i+4 > len(l.code) {
		return 0, fmt.Errorf("truncated int at %d", i)
	}
	return int(int32(binary.LittleEndian.Uint32(l.code[i:]))), nil
}

// jump reads a jump's operand at i: its target, where the next opcode is, and its form.
func (l *vgLifter) jump(i int, wide bool) (tgt, next int, form string, err error) {
	if wide {
		n, err := l.i32(i)
		if err != nil {
			return 0, 0, "", err
		}
		return i + 4 + n, i + 4, "32", nil
	}
	if i >= len(l.code) {
		return 0, 0, "", fmt.Errorf("truncated jump at %d", i)
	}
	if n := int(l.code[i]); n != 0 {
		return i + 1 + n, i + 1, "8", nil
	}
	return len(l.code), i + 1, "end", nil
}

// vgLift lifts one compiled expression. Empty code is a nil tree.
func vgLift(code []byte, pool []string) (*vgNode, error) {
	if len(code) == 0 {
		return nil, nil
	}
	l := &vgLifter{code: code, pool: pool}
	vals, err := l.values(0, len(code))
	if err != nil {
		return nil, err
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("%d values left at the end", len(vals))
	}
	return vals[0], nil
}

// values lifts code[i:end] over an empty stack: a whole running code or a redirect body.
func (l *vgLifter) values(i, end int) ([]*vgNode, error) {
	st, j, err := l.seq(i, end, &vgStack{dropped: map[int]*vgNode{}})
	if err != nil {
		return nil, err
	}
	if err := l.finish(st, j, end); err != nil {
		return nil, err
	}
	if len(st.dropped) != 0 {
		return nil, fmt.Errorf("a dropped value is never replaced")
	}
	var out []*vgNode
	for k := 0; k < len(st.s); {
		s := st.s[k]
		if s.part != 0 {
			return nil, fmt.Errorf("a range leaves part of a sub-expression")
		}
		out = append(out, s.n)
		k += s.of
	}
	return out, nil
}

// finish handles the jump a range ended on, if any: one to the end of the range is kept as a jmp node.
func (l *vgLifter) finish(st *vgStack, j *vgJumpOut, end int) error {
	if j == nil {
		return nil
	}
	if j.target != end {
		return fmt.Errorf("a jump leaves its range")
	}
	if len(st.s) == 0 || st.s[len(st.s)-1].of != 1 {
		return fmt.Errorf("a jump with no single value to carry")
	}
	top := &st.s[len(st.s)-1]
	top.n = &vgNode{Op: "jmp", J: []string{j.form}, Args: []*vgNode{top.n}}
	return nil
}

// branch lifts code[i:end] over st with its top removed (the pop after a conditional jump) and returns
// the one value it leaves in the top's place, and the jump the range ended on.
func (l *vgLifter) branch(i, end int, st *vgStack) (*vgNode, *vgJumpOut, error) {
	if i >= len(l.code) || OpCode(l.code[i]) != OC_pop {
		return nil, nil, fmt.Errorf("a conditional jump not followed by pop at %d", i)
	}
	b := st.clone()
	b.s = b.s[:len(b.s)-1]
	under := len(b.s)
	r, j, err := l.seq(i+1, end, b)
	if err != nil {
		return nil, nil, err
	}
	if len(r.s) != under+1 || r.s[under].of != 1 || len(r.dropped) != len(st.dropped) {
		return nil, nil, fmt.Errorf("a branch at %d does not leave one value", i)
	}
	for k := 0; k < under; k++ {
		if r.s[k] != st.s[k] {
			return nil, nil, fmt.Errorf("a branch at %d changes the stack under it", i)
		}
	}
	return r.s[under].n, j, nil
}

// seq lifts code[i:end] over st. If the range ends on an unconditional jump, it returns the jump.
func (l *vgLifter) seq(i, end int, st *vgStack) (*vgStack, *vgJumpOut, error) {
	code := l.code
	for i < end {
		at := i
		op := OpCode(code[i])
		i++
		e, ok := vgOps[""][op]
		if !ok {
			return nil, nil, fmt.Errorf("unknown opcode %d at %d", op, at)
		}
		vgUsed[e.name]++
		switch e.name {
		case "jz8", "jnz8", "jz", "jnz":
			tgt, next, form, err := l.jump(i, e.name == "jz" || e.name == "jnz")
			if err != nil {
				return nil, nil, err
			}
			if tgt > end {
				return nil, nil, fmt.Errorf("%s at %d leaves its range", e.name, at)
			}
			if len(st.s) == 0 || st.s[len(st.s)-1].of != 1 {
				return nil, nil, fmt.Errorf("%s at %d tests no single value", e.name, at)
			}
			c := st.s[len(st.s)-1].n
			a, j, err := l.branch(next, tgt, st)
			if err != nil {
				return nil, nil, err
			}
			var n *vgNode
			switch {
			case j == nil:
				n = &vgNode{Op: "and_then", J: []string{form}, Args: []*vgNode{c, a}}
				i = tgt
			case j.target == tgt:
				// the branch ends on a jump to where the test would have gone: kept as a jmp
				a = &vgNode{Op: "jmp", J: []string{j.form}, Args: []*vgNode{a}}
				n = &vgNode{Op: "and_then", J: []string{form}, Args: []*vgNode{c, a}}
				i = tgt
			case strings.HasPrefix(e.name, "jz") && j.target > tgt && j.target <= end:
				b, j2, err := l.branch(tgt, j.target, st)
				if err != nil {
					return nil, nil, err
				}
				if j2 != nil {
					return nil, nil, fmt.Errorf("cond at %d: the second branch ends on a jump", at)
				}
				n = &vgNode{Op: "cond", J: []string{form, j.form}, Args: []*vgNode{c, a, b}}
				i = j.target
			default:
				return nil, nil, fmt.Errorf("%s at %d: a branch ends on a jump to %d", e.name, at, j.target)
			}
			if strings.HasPrefix(e.name, "jnz") {
				if n.Op != "and_then" {
					return nil, nil, fmt.Errorf("jnz at %d with an else branch", at)
				}
				n.Op = "or_else"
			}
			st.s[len(st.s)-1].n = n
			continue
		case "jmp8", "jmp":
			tgt, next, form, err := l.jump(i, e.name == "jmp")
			if err != nil {
				return nil, nil, err
			}
			if next != end {
				return nil, nil, fmt.Errorf("%s at %d is not the last opcode of its range", e.name, at)
			}
			return st, &vgJumpOut{target: tgt, form: form}, nil
		case "jsf8":
			tgt, next, form, err := l.jump(i, false)
			if err != nil {
				return nil, nil, err
			}
			if tgt > end || tgt == next {
				return nil, nil, fmt.Errorf("jsf8 at %d skips nothing or leaves its range", at)
			}
			if len(st.s) == 0 || st.s[len(st.s)-1].of != 1 {
				return nil, nil, fmt.Errorf("jsf8 at %d tests no single value", at)
			}
			hole := &vgNode{Op: vgHole}
			b := &vgStack{s: []vgSlot{{n: hole, of: 1}}, dropped: map[int]*vgNode{}}
			r, j, err := l.seq(next, tgt, b)
			if err != nil {
				return nil, nil, err
			}
			if j != nil || len(r.s) != 1 || r.s[0].of != 1 || len(r.dropped) != 0 || r.s[0].n == hole {
				return nil, nil, fmt.Errorf("jsf8 at %d: what it skips does not replace the value", at)
			}
			if k := vgCount(r.s[0].n, hole); k != 1 {
				return nil, nil, fmt.Errorf("jsf8 at %d: what it skips reads the value %d times", at, k)
			}
			top := &st.s[len(st.s)-1]
			top.n = &vgNode{Op: "jsf8", J: []string{form}, Args: []*vgNode{top.n, r.s[0].n}}
			i = tgt
			continue
		case "run", "nordrun":
			n, err := l.i32(i)
			if err != nil {
				return nil, nil, err
			}
			i += 4
			if n < 0 || i+n > end {
				return nil, nil, fmt.Errorf("%s at %d runs past its range", e.name, at)
			}
			sub := &vgLifter{code: code[i : i+n], pool: l.pool}
			vals, err := sub.values(0, n)
			if err != nil {
				return nil, nil, fmt.Errorf("in %s at %d: %w", e.name, at, err)
			}
			if len(vals) == 0 {
				return nil, nil, fmt.Errorf("%s at %d leaves no value", e.name, at)
			}
			node := &vgNode{Op: e.name, Args: vals}
			if len(vals) == 1 {
				st.push(node)
			} else {
				// several values, taken together by the next opcode (a helper's or target's two arguments)
				if _, ok := st.dropped[len(st.s)]; ok {
					return nil, nil, fmt.Errorf("%s at %d replaces a dropped value", e.name, at)
				}
				for p := range vals {
					st.s = append(st.s, vgSlot{n: node, part: p, of: len(vals)})
				}
			}
			i += n
			continue
		case "int8":
			if i >= end {
				return nil, nil, fmt.Errorf("truncated int8 at %d", at)
			}
			st.push(&vgNode{Op: "int8", Imm: []int64{int64(int8(code[i]))}})
			i++
			continue
		case "int", "float":
			if i+4 > end {
				return nil, nil, fmt.Errorf("truncated %s at %d", e.name, at)
			}
			v := binary.LittleEndian.Uint32(code[i:])
			if e.name == "int" {
				st.push(&vgNode{Op: "int", Imm: []int64{int64(int32(v))}})
			} else {
				st.push(&vgNode{Op: "float", Imm: []int64{int64(v)}})
			}
			i += 4
			continue
		case "int64":
			if i+8 > end {
				return nil, nil, fmt.Errorf("truncated int64 at %d", at)
			}
			st.push(&vgNode{Op: "int64", Imm: []int64{int64(binary.LittleEndian.Uint64(code[i:]))}})
			i += 8
			continue
		case "pop":
			// a pop that follows a conditional jump is read with the jump; this one drops a value
			if len(st.s) == 0 || st.s[len(st.s)-1].of != 1 {
				return nil, nil, fmt.Errorf("pop at %d of no single value", at)
			}
			if _, ok := st.dropped[len(st.s)-1]; ok {
				return nil, nil, fmt.Errorf("pop at %d: two values dropped at one depth", at)
			}
			st.dropped[len(st.s)-1] = st.s[len(st.s)-1].n
			st.s = st.s[:len(st.s)-1]
			continue
		case "dup", "swap", "rdreset":
			// IKEMEN GO's compiler emits no dup or swap, and rdreset only at the start of a redirect body
			return nil, nil, fmt.Errorf("%s at %d", e.name, at)
		}
		name := e.name
		if e.family != "" {
			if i >= end {
				return nil, nil, fmt.Errorf("truncated %s at %d", name, at)
			}
			fe, ok := vgOps[e.family][OpCode(code[i])]
			if !ok {
				return nil, nil, fmt.Errorf("unknown %s opcode %d at %d", e.family, code[i], at)
			}
			i++
			e, name = fe, fe.name
			vgUsed[name]++
		}
		if e.redirect {
			args, err := st.take(e.pops)
			if err != nil {
				return nil, nil, fmt.Errorf("%s at %d: %w", name, at, err)
			}
			n, err := l.i32(i)
			if err != nil {
				return nil, nil, err
			}
			i += 4
			if n <= 0 || i+n > end {
				return nil, nil, fmt.Errorf("%s at %d: its body runs past its range", name, at)
			}
			body, err := l.body(i, i+n)
			if err != nil {
				return nil, nil, fmt.Errorf("in %s at %d: %w", name, at, err)
			}
			st.push(&vgNode{Op: name, Args: args, Body: body})
			i += n
			continue
		}
		if e.odd {
			imm, ok := vgKnownOdd[name]
			if !ok {
				return nil, nil, fmt.Errorf("opcode %s has an irregular stack effect", name)
			}
			e.pops, e.pushes, e.top, e.imm = 0, 1, false, imm
		}
		if e.pushes+vgBtoi(e.top) != 1 {
			return nil, nil, fmt.Errorf("opcode %s leaves %d values", name, e.pushes+vgBtoi(e.top))
		}
		node := &vgNode{Op: name}
		kinds := e.imm
		if k, ok := vgImmFix[name]; ok {
			kinds = k
		}
		for _, k := range vgSplit(kinds) {
			size := map[string]int{"u8": 1, "i32": 4, "str": 4, "i64": 8}[k]
			if size == 0 || i+size > end {
				return nil, nil, fmt.Errorf("%s at %d: immediate %q", name, at, k)
			}
			var v int64
			switch k {
			case "u8":
				v = int64(code[i])
			case "i32", "str":
				v = int64(int32(binary.LittleEndian.Uint32(code[i:])))
			case "i64":
				v = int64(binary.LittleEndian.Uint64(code[i:]))
			}
			node.Imm = append(node.Imm, v)
			if k == "str" {
				for len(node.Str) < len(node.Imm)-1 {
					node.Str = append(node.Str, nil)
				}
				if v < 0 || int(v) >= len(l.pool) {
					return nil, nil, fmt.Errorf("%s at %d: no pool string %d", name, at, v)
				}
				node.Str = append(node.Str, vgText(l.pool[v]))
			}
			i += size
		}
		args, err := st.take(e.pops + vgBtoi(e.top))
		if err != nil {
			return nil, nil, fmt.Errorf("%s at %d: %w", name, at, err)
		}
		node.Args = args
		st.push(node)
	}
	return st, nil, nil
}

// body lifts a redirect's body, which must leave one value. rdreset is read only at its start.
func (l *vgLifter) body(i, end int) (*vgNode, error) {
	reset := OpCode(l.code[i]) == OC_rdreset
	if reset {
		vgUsed["rdreset"]++
		i++
	}
	vals, err := l.values(i, end)
	if err != nil {
		return nil, err
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("a redirect body leaves %d values", len(vals))
	}
	if reset {
		return &vgNode{Op: "rdreset", Args: vals}, nil
	}
	return vals[0], nil
}

func vgCount(n, x *vgNode) int {
	if n == nil {
		return 0
	}
	k := 0
	if n == x {
		k++
	}
	for _, a := range n.Args {
		k += vgCount(a, x)
	}
	return k + vgCount(n.Body, x)
}

func vgBtoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func vgSplit(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// Opcodes the generator flags because their branches differ, checked by hand in bytecode.go: every
// branch pops nothing, pushes one value and reads one immediate, of the kind given here.
var vgKnownOdd = map[string]string{
	"command": "str", "ex_selfcommand": "str", "const_gameoption": "str", "const_motifvar": "str",
}

// Immediates the generator cannot see because they are read through unsafe pointers.
var vgImmFix = map[string]string{
	"ex_isassertedchar": "i64",
}

// ---- encoding

func vgLE32(out []byte, v int64) []byte {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(int32(v)))
	return append(out, b[:]...)
}

// vgJumpBytes writes a jump of the given form over dist bytes.
func vgJumpBytes(out []byte, op8, op32, form string, dist int) ([]byte, error) {
	switch form {
	case "end":
		return append(out, vgOpcode(op8), 0), nil
	case "8":
		if dist < 1 || dist > 255 {
			return nil, fmt.Errorf("%s over %d bytes", op8, dist)
		}
		return append(out, vgOpcode(op8), byte(dist)), nil
	case "32":
		if op32 == "" {
			return nil, fmt.Errorf("%s has no 32-bit form", op8)
		}
		return vgLE32(append(out, vgOpcode(op32)), int64(dist)), nil
	}
	return nil, fmt.Errorf("jump form %q", form)
}

// vgEncode writes a tree back as IKEMEN GO's bytecode. A nil tree is empty code.
func vgEncode(n *vgNode) ([]byte, error) {
	if n == nil {
		return nil, nil
	}
	// _ encodes to nothing, so the bytes cannot show where it is: it must be where jsf8 left the value
	if h, j := vgCountOp(n, vgHole), vgCountOp(n, "jsf8"); h != j {
		return nil, fmt.Errorf("%d values tested by jsf8 for %d jsf8", h, j)
	}
	return n.encode(nil)
}

func vgCountOp(n *vgNode, op string) int {
	if n == nil {
		return 0
	}
	k := 0
	if n.Op == op {
		k++
	}
	for _, a := range n.Args {
		k += vgCountOp(a, op)
	}
	return k + vgCountOp(n.Body, op)
}

// vgFirst gives the node whose bytes come first in a tree's encoding.
func vgFirst(n *vgNode) *vgNode {
	switch n.Op {
	case "rdreset", "run", "nordrun":
		return n
	}
	if len(n.Args) > 0 && n.Args[0] != nil {
		return vgFirst(n.Args[0])
	}
	return n
}

func (n *vgNode) encode(out []byte) ([]byte, error) {
	enc := func(m *vgNode) ([]byte, error) {
		if m == nil {
			return nil, fmt.Errorf("%s: a missing operand", n.Op)
		}
		return m.encode(nil)
	}
	nargs := func(k int) error {
		if len(n.Args) != k {
			return fmt.Errorf("%s with %d operands", n.Op, len(n.Args))
		}
		return nil
	}
	jform := func(k int) error {
		if len(n.J) != k {
			return fmt.Errorf("%s with %d jump forms", n.Op, len(n.J))
		}
		return nil
	}
	var err error
	switch n.Op {
	case vgHole:
		return out, nil
	case "int8":
		if len(n.Imm) != 1 || n.Imm[0] < -128 || n.Imm[0] > 127 {
			return nil, fmt.Errorf("int8 %v", n.Imm)
		}
		return append(out, vgOpcode("int8"), byte(int8(n.Imm[0]))), nil
	case "int", "float":
		if len(n.Imm) != 1 {
			return nil, fmt.Errorf("%s %v", n.Op, n.Imm)
		}
		return vgLE32(append(out, vgOpcode(n.Op)), n.Imm[0]), nil
	case "int64":
		if len(n.Imm) != 1 {
			return nil, fmt.Errorf("int64 %v", n.Imm)
		}
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(n.Imm[0]))
		return append(append(out, vgOpcode("int64")), b[:]...), nil
	case "and_then", "or_else":
		if err := nargs(2); err != nil {
			return nil, err
		}
		if err := jform(1); err != nil {
			return nil, err
		}
		c, err := enc(n.Args[0])
		if err != nil {
			return nil, err
		}
		r, err := enc(n.Args[1])
		if err != nil {
			return nil, err
		}
		op8, op32 := "jz8", "jz"
		if n.Op == "or_else" {
			op8, op32 = "jnz8", "jnz"
		}
		out = append(out, c...)
		if out, err = vgJumpBytes(out, op8, op32, n.J[0], 1+len(r)); err != nil {
			return nil, err
		}
		return append(append(out, vgOpcode("pop")), r...), nil
	case "cond":
		if err := nargs(3); err != nil {
			return nil, err
		}
		if err := jform(2); err != nil {
			return nil, err
		}
		var parts [3][]byte
		for k := range parts {
			if parts[k], err = enc(n.Args[k]); err != nil {
				return nil, err
			}
		}
		tail := append([]byte{vgOpcode("pop")}, parts[2]...)
		head := append([]byte{vgOpcode("pop")}, parts[1]...)
		if head, err = vgJumpBytes(head, "jmp8", "jmp", n.J[1], len(tail)); err != nil {
			return nil, err
		}
		out = append(out, parts[0]...)
		if out, err = vgJumpBytes(out, "jz8", "jz", n.J[0], len(head)); err != nil {
			return nil, err
		}
		return append(append(out, head...), tail...), nil
	case "jmp":
		if err := nargs(1); err != nil {
			return nil, err
		}
		if err := jform(1); err != nil {
			return nil, err
		}
		x, err := enc(n.Args[0])
		if err != nil {
			return nil, err
		}
		return vgJumpBytes(append(out, x...), "jmp8", "jmp", n.J[0], 0)
	case "jsf8":
		if err := nargs(2); err != nil {
			return nil, err
		}
		if err := jform(1); err != nil {
			return nil, err
		}
		x, err := enc(n.Args[0])
		if err != nil {
			return nil, err
		}
		if n.Args[1] == nil || vgCountOp(n.Args[1], vgHole) != 1 || vgFirst(n.Args[1]).Op != vgHole {
			return nil, fmt.Errorf("jsf8: what it skips does not read the tested value first")
		}
		y, err := enc(n.Args[1])
		if err != nil {
			return nil, err
		}
		out = append(out, x...)
		if out, err = vgJumpBytes(out, "jsf8", "", n.J[0], len(y)); err != nil {
			return nil, err
		}
		return append(out, y...), nil
	case "pop":
		if err := nargs(2); err != nil {
			return nil, err
		}
		x, err := enc(n.Args[0])
		if err != nil {
			return nil, err
		}
		y, err := enc(n.Args[1])
		if err != nil {
			return nil, err
		}
		return append(append(append(out, x...), vgOpcode("pop")), y...), nil
	case "rdreset":
		if err := nargs(1); err != nil {
			return nil, err
		}
		x, err := enc(n.Args[0])
		if err != nil {
			return nil, err
		}
		return append(append(out, vgOpcode("rdreset")), x...), nil
	case "run", "nordrun":
		var sub []byte
		for _, a := range n.Args {
			b, err := enc(a)
			if err != nil {
				return nil, err
			}
			sub = append(sub, b...)
		}
		return append(vgLE32(append(out, vgOpcode(n.Op)), int64(len(sub))), sub...), nil
	}
	info, ok := vgOpTable()[n.Op]
	if !ok {
		return nil, fmt.Errorf("unknown opcode %q", n.Op)
	}
	for _, a := range n.Args {
		b, err := enc(a)
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	out = append(out, info.prefix...)
	if info.eff.redirect {
		body, err := enc(n.Body)
		if err != nil {
			return nil, err
		}
		return append(vgLE32(out, int64(len(body))), body...), nil
	}
	kinds := info.eff.imm
	if k, ok := vgImmFix[n.Op]; ok {
		kinds = k
	}
	if k, ok := vgKnownOdd[n.Op]; ok && info.eff.odd {
		kinds = k
	}
	ks := vgSplit(kinds)
	if len(ks) != len(n.Imm) {
		return nil, fmt.Errorf("%s with %d immediates", n.Op, len(n.Imm))
	}
	for k, kind := range ks {
		v := n.Imm[k]
		switch kind {
		case "u8":
			if v < 0 || v > 255 {
				return nil, fmt.Errorf("%s: u8 %d", n.Op, v)
			}
			out = append(out, byte(v))
		case "i32", "str":
			out = vgLE32(out, v)
		case "i64":
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(v))
			out = append(out, b[:]...)
		}
	}
	return out, nil
}
