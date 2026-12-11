//go:build go1.22

package cns

// A check of the round trip itself. Each mutation removes or changes one thing the decoder has to keep,
// in one place at a time, and the round trip must then report a difference. A mutation it does not
// catch is a hole in the check, not a pass.

import (
	"fmt"
	"io"
	"sort"
)

type vgTally struct{ Applied, Caught int }

type vgMutator struct {
	tally map[string]*vgTally
	poolN int
}

func (m *vgMutator) count(kind string, caught bool) {
	t := m.tally[kind]
	if t == nil {
		t = &vgTally{}
		m.tally[kind] = t
	}
	t.Applied++
	if caught {
		t.Caught++
	}
}

// vgCopy copies a tree, putting with in place of every node that is what.
func vgCopy(n, what, with *vgNode) *vgNode {
	if n == nil {
		return nil
	}
	if n == what {
		return with
	}
	c := *n
	c.Args = make([]*vgNode, len(n.Args))
	for k, a := range n.Args {
		c.Args[k] = vgCopy(a, what, with)
	}
	c.Body = vgCopy(n.Body, what, with)
	return &c
}

func vgFind(n *vgNode, op string) *vgNode {
	if n == nil {
		return nil
	}
	if n.Op == op {
		return n
	}
	for _, a := range n.Args {
		if f := vgFind(a, op); f != nil {
			return f
		}
	}
	return vgFind(n.Body, op)
}

func vgEncEq(a, b *vgNode) bool {
	x, e1 := vgEncode(a)
	y, e2 := vgEncode(b)
	return e1 == nil && e2 == nil && string(x) == string(y)
}

// variants gives the mutations of one node, each a replacement for it.
func (m *vgMutator) variants(n *vgNode) map[string]*vgNode {
	out := map[string]*vgNode{}
	cp := func() *vgNode {
		c := *n
		c.Args = append([]*vgNode{}, n.Args...)
		c.J = append([]string{}, n.J...)
		c.Imm = append([]int64{}, n.Imm...)
		return &c
	}
	switch n.Op {
	case "jsf8":
		// the spike's reading: the guard skipped, the comparison made on the value itself
		out["jsf8 dropped"] = vgCopy(n.Args[1], vgFind(n.Args[1], vgHole), n.Args[0])
	case "rdreset":
		out["rdreset dropped"] = n.Args[0]
	case "jmp":
		out["jmp dropped"] = n.Args[0]
	case "pop":
		out["dropped value lost"] = n.Args[1]
	case "and_then", "or_else":
		c := cp()
		c.Op = map[string]string{"and_then": "or_else", "or_else": "and_then"}[n.Op]
		out["and/or flipped"] = c
	case "cond":
		if !vgEncEq(n.Args[1], n.Args[2]) {
			c := cp()
			c.Args[1], c.Args[2] = n.Args[2], n.Args[1]
			out["cond branches swapped"] = c
		}
	case "int8":
		c := cp()
		c.Op = "int"
		out["constant form"] = c
	case "int":
		c := cp()
		c.Op = "int64"
		out["constant form"] = c
	case "int64":
		c := cp()
		c.Op = "int"
		out["constant form"] = c
	case "float":
		c := cp()
		c.Imm[0] ^= 1
		out["float low bit"] = c
	case "run", "nordrun":
		if len(n.Args) > 1 {
			c := cp()
			c.Args = n.Args[:len(n.Args)-1]
			out["sub-expression value lost"] = c
		}
	}
	for k, f := range n.J {
		c := cp()
		c.J[k] = map[string]string{"end": "32", "8": "32", "32": "end"}[f]
		out["jump form"] = c
	}
	if info, ok := vgOpTable()[n.Op]; ok {
		if info.eff.redirect && n.Body != nil && n.Body.Op != "rdreset" {
			c := cp()
			c.Body = &vgNode{Op: "rdreset", Args: []*vgNode{n.Body}}
			out["rdreset added"] = c
		}
		if !info.eff.redirect && len(n.Args) >= 2 && !vgEncEq(n.Args[0], n.Args[1]) {
			c := cp()
			c.Args[0], c.Args[1] = n.Args[1], n.Args[0]
			out["operands swapped"] = c
		}
		for k := range n.Str {
			if len(n.Str[k]) != 0 && m.poolN > 1 {
				c := cp()
				c.Imm[k] = (c.Imm[k] + 1) % int64(m.poolN)
				out["string index"] = c
			}
		}
	}
	return out
}

// tree mutates every node of one expression in turn and checks that its encoding changes.
func (m *vgMutator) tree(root **vgNode) {
	if *root == nil {
		return
	}
	orig, err := vgEncode(*root)
	if err != nil {
		m.count("unencodable tree", false)
		return
	}
	var slots []**vgNode
	var walk func(p **vgNode)
	walk = func(p **vgNode) {
		if *p == nil {
			return
		}
		slots = append(slots, p)
		for k := range (*p).Args {
			walk(&(*p).Args[k])
		}
		walk(&(*p).Body)
	}
	walk(root)
	for _, p := range slots {
		saved := *p
		vs := m.variants(saved)
		kinds := make([]string, 0, len(vs))
		for k := range vs {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		for _, kind := range kinds {
			*p = vs[kind]
			got, err := vgEncode(*root)
			m.count(kind, err != nil || string(got) != string(orig))
			*p = saved
		}
	}
}

func vgMutate(states map[int32]StateBytecode, pool []string, ch *vgCharacter) map[string]*vgTally {
	m := &vgMutator{tally: map[string]*vgTally{}, poolN: len(ch.StringPool)}
	for k := range ch.StringPool {
		saved := ch.StringPool[k]
		ch.StringPool[k] = append(append(vgText{}, saved...), ' ')
		d, _ := vgSamePool(pool, ch)
		m.count("string pool text", len(d) > 0)
		ch.StringPool[k] = saved
	}
	params := func(ps []vgParam) {
		for k := range ps {
			for v := range ps[k].Values {
				if ps[k].Values[v].Expr != nil {
					m.tree(&ps[k].Values[v].Expr)
				}
			}
		}
	}
	for k := range ch.States {
		s := &ch.States[k]
		sb := states[s.No]
		caught := func() bool {
			d, _ := vgRoundTripState(&sb, s)
			return len(d) > 0
		}
		params(s.Def)
		m.tree(&s.Block.Trigger)
		for c := range s.Controllers {
			ctrl := &s.Controllers[c]
			m.tree(&ctrl.Trigger)
			params(ctrl.Params)
			// controller-level mutations, checked through the whole state's round trip
			for p := 0; p+1 < len(ctrl.Params); p++ {
				a, _ := vgEncodeParams(ctrl.Params[p : p+1])
				b, _ := vgEncodeParams(ctrl.Params[p+1 : p+2])
				if string(a) == string(b) {
					continue
				}
				ctrl.Params[p], ctrl.Params[p+1] = ctrl.Params[p+1], ctrl.Params[p]
				m.count("parameters swapped", caught())
				ctrl.Params[p], ctrl.Params[p+1] = ctrl.Params[p+1], ctrl.Params[p]
			}
			for p := range ctrl.Params {
				for v := range ctrl.Params[p].Values {
					if t := ctrl.Params[p].Values[v].Text; t != nil {
						saved := *t
						*t = append(append(vgText{}, saved...), ' ')
						m.count("text value changed", caught())
						*t = saved
					}
				}
			}
			ctrl.PersistentIndex++
			m.count("persistent index", caught())
			ctrl.PersistentIndex--
			ctrl.Persistent++
			m.count("persistent", caught())
			ctrl.Persistent--
			if ctrl.Type == "null" {
				saved := s.Controllers
				s.Controllers = append(append([]vgCtrl{}, saved[:c]...), saved[c+1:]...)
				m.count("null controller dropped", caught())
				s.Controllers = saved
				ctrl = &s.Controllers[c]
				ctrl.Type = "changeState"
				m.count("null read as another type", caught())
				ctrl.Type = "null"
			}
		}
	}
	return m.tally
}

func vgPrintTally(w io.Writer, t map[string]*vgTally) (missed int) {
	var kinds []string
	for k := range t {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		fmt.Fprintf(w, "  mutation %-28s applied %7d caught %7d\n", k, t[k].Applied, t[k].Caught)
		missed += t[k].Applied - t[k].Caught
	}
	return missed
}
