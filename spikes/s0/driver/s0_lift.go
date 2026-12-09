package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// s0Node is one node of an expression tree recovered from IKEMEN GO's stack bytecode.
type s0Node struct {
	Op   string
	Imm  []string
	Args []*s0Node
	Body *s0Node // what a redirect evaluates in the other character
}

// String writes the tree as an s-expression.
func (n *s0Node) String() string {
	if n == nil {
		return "<nil>"
	}
	if len(n.Imm) == 0 && len(n.Args) == 0 && n.Body == nil {
		return n.Op
	}
	var sb strings.Builder
	sb.WriteString("(" + n.Op)
	for _, s := range n.Imm {
		sb.WriteString(" " + s)
	}
	for _, a := range n.Args {
		sb.WriteString(" " + a.String())
	}
	if n.Body != nil {
		sb.WriteString(" => " + n.Body.String())
	}
	sb.WriteString(")")
	return sb.String()
}

type s0Lifter struct {
	pn int
}

// lift turns one compiled expression into a tree.
func (l *s0Lifter) lift(be []OpCode) (*s0Node, error) {
	st, _, err := l.rng(be, 0, len(be), nil)
	if err != nil {
		return nil, err
	}
	if len(st) != 1 {
		return nil, fmt.Errorf("%d values left on the stack", len(st))
	}
	return st[0], nil
}

func s0i32(code []OpCode, i int) (int, error) {
	if i+4 > len(code) {
		return 0, fmt.Errorf("truncated int at %d", i)
	}
	b := []byte{byte(code[i]), byte(code[i+1]), byte(code[i+2]), byte(code[i+3])}
	return int(int32(binary.LittleEndian.Uint32(b))), nil
}

// rng lifts code[i:end] over the given stack. When the range ends on an unconditional jump it
// returns the jump's target; otherwise -1.
func (l *s0Lifter) rng(code []OpCode, i, end int, st []*s0Node) ([]*s0Node, int, error) {
	pop := func() (*s0Node, error) {
		if len(st) == 0 {
			return nil, fmt.Errorf("pop from an empty stack at %d", i)
		}
		n := st[len(st)-1]
		st = st[:len(st)-1]
		return n, nil
	}
	for i < end {
		at := i
		op := code[i]
		i++
		e, ok := s0Ops[""][op]
		if !ok {
			return nil, 0, fmt.Errorf("unknown opcode %d at %d", op, at)
		}
		if e.family == "" {
			s0Used[e.name]++
		}
		switch e.name {
		case "jz8", "jnz8", "jz", "jnz", "jmp8", "jmp":
			var tgt int
			if strings.HasSuffix(e.name, "8") {
				n := int(code[i])
				i++
				tgt = i + n
				if n == 0 {
					tgt = len(code)
				}
			} else {
				n, err := s0i32(code, i)
				if err != nil {
					return nil, 0, err
				}
				i += 4
				tgt = i + n
			}
			if tgt > len(code) {
				return nil, 0, fmt.Errorf("jump past the end at %d", at)
			}
			if e.name == "jmp8" || e.name == "jmp" {
				return st, tgt, nil
			}
			if len(st) == 0 {
				return nil, 0, fmt.Errorf("conditional jump on an empty stack at %d", at)
			}
			cond := st[len(st)-1]
			stop := tgt
			if stop > end {
				stop = end
			}
			a, jmp, err := l.rng(code, i, stop, append([]*s0Node{}, st...))
			if err != nil {
				return nil, 0, err
			}
			if len(a) != len(st) {
				return nil, 0, fmt.Errorf("a branch at %d changed the stack depth", at)
			}
			var n *s0Node
			if jmp > tgt {
				// condition ? a : b
				b, _, err := l.rng(code, tgt, jmp, append([]*s0Node{}, st...))
				if err != nil {
					return nil, 0, err
				}
				if len(b) != len(st) {
					return nil, 0, fmt.Errorf("the else branch at %d changed the stack depth", at)
				}
				n = &s0Node{Op: "cond", Args: []*s0Node{cond, a[len(a)-1], b[len(b)-1]}}
				i = jmp
			} else {
				name := "and_then" // jz: a false left side is the result, the right side is not evaluated
				if strings.HasPrefix(e.name, "jnz") {
					name = "or_else"
				}
				n = &s0Node{Op: name, Args: []*s0Node{cond, a[len(a)-1]}}
				i = stop
			}
			st[len(st)-1] = n
			if i > end {
				return st, i, nil
			}
			continue
		case "jsf8":
			// skips the next n bytes when the top is undefined; the tree keeps both
			i++
			continue
		case "run", "nordrun":
			n, err := s0i32(code, i)
			if err != nil {
				return nil, 0, err
			}
			i += 4
			if i+n > len(code) {
				return nil, 0, fmt.Errorf("sub-expression past the end at %d", at)
			}
			// a sub-expression may leave several values: the arguments of a redirect that takes two
			vals, _, err := l.rng(code[i:i+n], 0, n, nil)
			if err != nil {
				return nil, 0, err
			}
			i += n
			for _, v := range vals {
				if e.name == "nordrun" {
					v = &s0Node{Op: "in_caller", Args: []*s0Node{v}}
				}
				st = append(st, v)
			}
			continue
		case "int8":
			st = append(st, &s0Node{Op: strconv.Itoa(int(int8(code[i])))})
			i++
			continue
		case "int":
			n, err := s0i32(code, i)
			if err != nil {
				return nil, 0, err
			}
			st = append(st, &s0Node{Op: strconv.Itoa(n)})
			i += 4
			continue
		case "int64":
			var b [8]byte
			for k := range b {
				b[k] = byte(code[i+k])
			}
			st = append(st, &s0Node{Op: strconv.FormatInt(int64(binary.LittleEndian.Uint64(b[:])), 10)})
			i += 8
			continue
		case "float":
			b := []byte{byte(code[i]), byte(code[i+1]), byte(code[i+2]), byte(code[i+3])}
			f := math.Float32frombits(binary.LittleEndian.Uint32(b))
			st = append(st, &s0Node{Op: strconv.FormatFloat(float64(f), 'g', -1, 32) + "f"})
			i += 4
			continue
		case "pop":
			if _, err := pop(); err != nil {
				return nil, 0, err
			}
			continue
		case "dup":
			if len(st) == 0 {
				return nil, 0, fmt.Errorf("dup on an empty stack at %d", at)
			}
			st = append(st, st[len(st)-1])
			continue
		case "swap":
			if len(st) < 2 {
				return nil, 0, fmt.Errorf("swap on a short stack at %d", at)
			}
			st[len(st)-1], st[len(st)-2] = st[len(st)-2], st[len(st)-1]
			continue
		}
		name := e.name
		if e.family != "" {
			sub := code[i]
			i++
			fe, ok := s0Ops[e.family][sub]
			if !ok {
				return nil, 0, fmt.Errorf("unknown %s opcode %d at %d", e.family, sub, at)
			}
			switch e.family {
			case "const":
				name = "const." + fe.name
			case "st":
				name = "set." + fe.name
			default:
				name = fe.name
			}
			e = fe
			s0Used[name]++
		}
		if e.redirect {
			args := make([]*s0Node, e.pops)
			for k := e.pops - 1; k >= 0; k-- {
				a, err := pop()
				if err != nil {
					return nil, 0, err
				}
				args[k] = a
			}
			n, err := s0i32(code, i)
			if err != nil {
				return nil, 0, err
			}
			i += 4
			if i+n > len(code) {
				return nil, 0, fmt.Errorf("redirect block past the end at %d", at)
			}
			body, err := l.lift(code[i : i+n])
			if err != nil {
				return nil, 0, fmt.Errorf("in %s: %w", name, err)
			}
			i += n
			st = append(st, &s0Node{Op: name, Args: args, Body: body})
			continue
		}
		if e.odd && !s0KnownOdd[name] {
			return nil, 0, fmt.Errorf("opcode %s has an irregular stack effect", name)
		}
		node := &s0Node{Op: name}
		kinds := e.imm
		if k, ok := s0ImmFix[name]; ok {
			kinds = k
		}
		for _, k := range strings.Split(kinds, ",") {
			switch k {
			case "":
			case "u8":
				node.Imm = append(node.Imm, strconv.Itoa(int(code[i])))
				i++
			case "i32":
				n, err := s0i32(code, i)
				if err != nil {
					return nil, 0, err
				}
				node.Imm = append(node.Imm, strconv.Itoa(n))
				i += 4
			case "i64":
				i += 8
				node.Imm = append(node.Imm, "i64")
			case "str":
				n, err := s0i32(code, i)
				if err != nil {
					return nil, 0, err
				}
				s := "?"
				if list := sys.stringPool[l.pn].List; n >= 0 && n < len(list) {
					s = list[n]
				}
				node.Imm = append(node.Imm, strconv.Quote(s))
				i += 4
			}
		}
		in := e.pops
		if e.top {
			in++
		}
		node.Args = make([]*s0Node, in)
		for k := in - 1; k >= 0; k-- {
			a, err := pop()
			if err != nil {
				return nil, 0, fmt.Errorf("%s: %w", name, err)
			}
			node.Args[k] = a
		}
		if e.pushes > 0 || e.top {
			st = append(st, node)
		}
	}
	return st, -1, nil
}

// Opcodes the generator flags because their branches differ, checked by hand in bytecode.go:
// every branch pushes one value and reads the same immediate.
var s0KnownOdd = map[string]bool{
	"command": true, "selfcommand": true, "const.gameoption": true, "const.motifvar": true,
}

// Immediates the generator cannot see because they are read through unsafe pointers.
var s0ImmFix = map[string]string{
	"isassertedchar": "i64",
}

// chk is defined in IKEMEN GO's main.go, which is not part of the cut.
func chk(err error) {
	if err != nil {
		panic(err)
	}
}
