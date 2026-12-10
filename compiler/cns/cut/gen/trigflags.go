package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// A trigger flag: an opcode of the expression compiler (expValue) whose operand packs flags, found by reading where
// each trigger's case emits it. The IR names the operand from the spec, as it names a controller's packed value.
type trigFlag struct {
	Op       string   // the opcode, as the decoder names it (IKEMEN GO's constant without OC_)
	Triggers []string // the trigger tokens whose case emits it
	Literal  bool     // the flags are a literal argument pushed before the opcode, not its immediate
	Shift    int      // the immediate is the packed value shifted right by this many bits (MoveType: 15)
	Not      bool     // the packed value can be written complemented (!= writes ^flags)
	Types    []string // the declared types of its constants
	Spec     *flagSpec
	Where    []string // the emitting calls
}

// trigFlags reads expValue's switch on the trigger token. In each case it finds the calls that emit an opcode with an
// operand (out.append(..., OC_x, OpCode(v)), out.appendI32Op(op, v), out.appendI64Op(op, v)) or push a literal
// (x.appendValue(v)), and follows the operand back: a flag constant in it, a variable the case sets from flag
// constants, or from a reader that returns flags (c.trgAttr, the closure flagSub), through a shift or a complement.
// Where the opcode is a variable (opc), it takes the opcodes assigned to it in the inner cases that also give the
// guard the emission depends on (isFlag) its value. isFlag says which constants are flags: any typed constant that is
// not an opcode, or one declared as bits.
func trigFlags(s *source, ct *constTable, specs map[string]*flagSpec) []*trigFlag {
	flagTypes := map[string]bool{}
	for _, sp := range specs {
		for _, c := range sp.Consts {
			flagTypes[ct.typeOf(c.Name)] = true
		}
	}
	delete(flagTypes, "")
	isFlag := func(name string) bool {
		if strings.HasPrefix(name, "OC_") || !reFlagConst.MatchString(name) {
			return false
		}
		if _, ok := ct.value(name); !ok {
			return false
		}
		// any typed constant but an opcode: an enum only triggers use (TeamMode's TM_) is a flag too
		t := ct.typeOf(name)
		return t != "OpCode" && (t != "" || ct.declared(name) != "plain")
	}
	fd := s.method("CharCompiler", "expValue")
	if fd == nil {
		panic("trigFlags: no CharCompiler.expValue")
	}
	// the switch on the token: the one with the most cases
	var sw *ast.SwitchStmt
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.SwitchStmt); ok && (sw == nil || len(x.Body.List) > len(sw.Body.List)) {
			sw = x
		}
		return true
	})
	// the closures expValue defines (flagSub := func() ...)
	closures := map[string]*ast.FuncLit{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok {
				if fl, ok := as.Rhs[0].(*ast.FuncLit); ok {
					closures[id.Name] = fl
				}
			}
		}
		return true
	})
	// casesIn: the switch cases in a body that set flag constants, with their texts
	casesIn := func(n ast.Node) []flagCase {
		var out []flagCase
		ast.Inspect(n, func(x ast.Node) bool {
			cc, ok := x.(*ast.CaseClause)
			if !ok {
				return true
			}
			var cs []flagConst
			seen := map[string]bool{}
			for _, st := range cc.Body {
				ast.Inspect(st, func(y ast.Node) bool {
					if id, ok := y.(*ast.Ident); ok && isFlag(id.Name) && !seen[id.Name] {
						v, _ := ct.value(id.Name)
						seen[id.Name] = true
						cs = append(cs, flagConst{id.Name, v})
					}
					return true
				})
			}
			if len(cs) > 0 {
				out = append(out, flagCase{Text: caseTexts(cc), Constants: cs})
			}
			return true
		})
		return out
	}
	byOp := map[string]*trigFlag{}
	for _, st := range sw.Body.List {
		cc := st.(*ast.CaseClause)
		toks := caseTexts(cc)
		// each node of the case with its ancestors
		var stack []ast.Node
		parents := map[ast.Node][]ast.Node{}
		ast.Inspect(cc, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			parents[n] = append([]ast.Node{}, stack...)
			stack = append(stack, n)
			return true
		})
		// admissible says whether an assignment can be on the path to opcode op: under an "if v == OC_k", only for
		// op k in its body and the other opcodes in its else
		admissible := func(n ast.Node, op string) bool {
			if op == "" {
				return true
			}
			for _, p := range parents[n] {
				ifs, ok := p.(*ast.IfStmt)
				if !ok {
					continue
				}
				be, ok := ifs.Cond.(*ast.BinaryExpr)
				if !ok || be.Op != token.EQL || !strings.HasPrefix(s.text(be.Y), "OC_") {
					continue
				}
				inBody := ifs.Body.Pos() <= n.Pos() && n.End() <= ifs.Body.End()
				if inBody != (s.text(be.Y) == op) {
					return false
				}
			}
			return true
		}
		// operand follows an operand back to its flag cases, with its shift and complement, for opcode op ("": any)
		var operand func(e ast.Expr, depth int, op string) (cases []flagCase, shift int, not bool)
		operand = func(e ast.Expr, depth int, op string) (cases []flagCase, shift int, not bool) {
			if depth > 4 {
				return
			}
			for {
				switch x := e.(type) {
				case *ast.ParenExpr:
					e = x.X
					continue
				case *ast.CallExpr: // OpCode(v), int32(v), int64(v), BytecodeInt(v)
					if id, ok := x.Fun.(*ast.Ident); ok && len(x.Args) == 1 && id.Name != "append" {
						if _, isClosure := closures[id.Name]; !isClosure {
							e = x.Args[0]
							continue
						}
					}
				case *ast.BinaryExpr:
					if x.Op == token.SHR {
						if n, err := strconv.Atoi(s.text(x.Y)); err == nil {
							shift += n
							e = x.X
							continue
						}
					}
				case *ast.UnaryExpr:
					if x.Op == token.XOR {
						not = true
						e = x.X
						continue
					}
				}
				break
			}
			// a flag constant written in the operand
			var direct []flagConst
			ast.Inspect(e, func(y ast.Node) bool {
				if id, ok := y.(*ast.Ident); ok && isFlag(id.Name) {
					v, _ := ct.value(id.Name)
					direct = append(direct, flagConst{id.Name, v})
				}
				return true
			})
			if len(direct) > 0 {
				// the case that writes it, for its text
				text := toks
				for _, p := range parents[e] {
					if c, ok := p.(*ast.CaseClause); ok && c != cc {
						text = caseTexts(c)
					}
				}
				cases = append(cases, flagCase{Text: text, Constants: direct})
				return
			}
			id, ok := e.(*ast.Ident)
			if !ok {
				return
			}
			// the case's assignments to the variable
			ast.Inspect(cc, func(y ast.Node) bool {
				as, ok := y.(*ast.AssignStmt)
				if !ok || !admissible(as, op) {
					return true
				}
				for i, l := range as.Lhs {
					if lid, ok := l.(*ast.Ident); !ok || lid.Name != id.Name {
						continue
					}
					r := as.Rhs[0]
					if len(as.Rhs) == len(as.Lhs) {
						r = as.Rhs[i]
					}
					// a reader that returns flags: a method of the compiler, or one of expValue's closures
					if call, ok := r.(*ast.CallExpr); ok {
						// a reader returns its flags as an integer (trgAttr, flagSub); one that returns an
						// expression (expBoolOr) is not a reader
						var body ast.Node
						var typ *ast.FuncType
						switch f := call.Fun.(type) {
						case *ast.SelectorExpr:
							if s.text(f.X) == "c" {
								if m := s.method("CharCompiler", f.Sel.Name); m != nil {
									body, typ = m.Body, m.Type
								}
							}
						case *ast.Ident:
							if fl, ok := closures[f.Name]; ok {
								body, typ = fl.Body, fl.Type
							}
						}
						if body != nil {
							if typ.Results != nil && len(typ.Results.List) > 0 {
								switch s.text(typ.Results.List[0].Type) {
								case "int32", "int64", "int":
									cases = append(cases, casesIn(body)...)
								}
							}
							continue
						}
					}
					c2, sh, n2 := operand(r, depth+1, op)
					cases = append(cases, c2...)
					shift += sh
					not = not || n2
				}
				return true
			})
			return
		}
		// opcodes: a constant, or a variable's values in the inner cases that also give a guard of the emission (an if
		// on a variable, or a case of a switch on one) its value. The guard taken is the nearest one some inner case
		// assigns together with the opcode variable.
		opcodes := func(e ast.Expr, at ast.Node) []string {
			id, ok := e.(*ast.Ident)
			if !ok {
				return nil
			}
			if strings.HasPrefix(id.Name, "OC_") {
				return []string{id.Name}
			}
			// the inner cases' assignments: case -> variable -> the values it is given
			type assigns map[string][]string
			var inner []assigns
			ast.Inspect(cc, func(y ast.Node) bool {
				c, ok := y.(*ast.CaseClause)
				if !ok || c == cc {
					return true
				}
				a := assigns{}
				for _, st := range c.Body {
					if as, ok := st.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
						a[s.text(as.Lhs[0])] = append(a[s.text(as.Lhs[0])], s.text(as.Rhs[0]))
					}
				}
				inner = append(inner, a)
				return true
			})
			ps := parents[at]
			for i := len(ps) - 1; i >= 0; i-- {
				guard, value := "", ""
				switch p := ps[i].(type) {
				case *ast.IfStmt:
					if g, ok := p.Cond.(*ast.Ident); ok {
						guard, value = g.Name, "true"
					}
				case *ast.CaseClause:
					if i >= 2 && len(p.List) == 1 {
						if ss, ok := ps[i-2].(*ast.SwitchStmt); ok {
							if g, ok := ss.Tag.(*ast.Ident); ok {
								guard, value = g.Name, s.text(p.List[0])
							}
						}
					}
				}
				if guard == "" {
					continue
				}
				var out []string
				for _, a := range inner {
					if contains(a[guard], value) {
						for _, v := range a[id.Name] {
							if strings.HasPrefix(v, "OC_") {
								out = append(out, v)
							}
						}
					}
				}
				if len(out) > 0 {
					return out
				}
			}
			panic(fmt.Sprintf("trigFlags: %s: no guard gives the opcode variable %s", s.pos(at), id.Name))
		}
		record := func(opExpr ast.Expr, e ast.Expr, literal bool, at ast.Node) {
			if cases, _, _ := operand(e, 0, ""); len(cases) == 0 {
				return
			}
			for _, op := range opcodes(opExpr, at) {
				cases, shift, not := operand(e, 0, op)
				name := strings.TrimPrefix(op, "OC_")
				tf := byOp[name]
				if tf == nil {
					tf = &trigFlag{Op: name, Literal: literal, Shift: shift, Spec: &flagSpec{}}
					byOp[name] = tf
				}
				if tf.Shift != shift || tf.Literal != literal {
					panic(fmt.Sprintf("trigFlags: %s emitted with shift %d and %d, or as a literal and not", name, tf.Shift, shift))
				}
				tf.Not = tf.Not || not
				tf.Triggers = append(tf.Triggers, toks...)
				tf.Where = append(tf.Where, s.pos(at))
				for _, c := range cases {
					tf.Spec.cases = append(tf.Spec.cases, c)
					for _, x := range c.Constants {
						if !containsConst(tf.Spec.Consts, x.Name) {
							tf.Spec.Consts = append(tf.Spec.Consts, x)
						}
					}
				}
			}
		}
		ast.Inspect(cc, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "append":
				var op ast.Expr
				for _, a := range call.Args {
					if c, ok := a.(*ast.CallExpr); ok {
						if f, ok := c.Fun.(*ast.Ident); ok && f.Name == "OpCode" && op != nil {
							record(op, c, false, call)
							continue
						}
					}
					op = a
				}
			case "appendI32Op", "appendI64Op":
				if len(call.Args) == 2 {
					record(call.Args[0], call.Args[1], false, call)
				}
			case "appendValue":
				// a literal argument: the opcodes are those of the guard its flags are set under. It must be the
				// trigger's last argument: its buffer is the last one appended before the opcode.
				if len(call.Args) == 1 {
					if id, ok := call.Args[0].(*ast.Ident); ok {
						if cs, _, _ := operand(id, 0, ""); len(cs) > 0 {
							lastArgument(s, cc, s.text(sel.X))
						}
						ast.Inspect(cc, func(y ast.Node) bool {
							as, ok := y.(*ast.AssignStmt)
							if ok && len(as.Lhs) == 1 && s.text(as.Lhs[0]) == id.Name {
								var opc ast.Expr
								ast.Inspect(cc, func(z ast.Node) bool {
									if a2, ok := z.(*ast.AssignStmt); ok && len(a2.Lhs) == 1 && strings.HasPrefix(s.text(a2.Rhs[0]), "OC_") {
										opc = a2.Lhs[0]
									}
									return opc == nil
								})
								if opc != nil {
									record(opc, as.Rhs[0], true, as)
								}
							}
							return true
						})
					}
				}
			}
			return true
		})
	}
	var out []*trigFlag
	for _, tf := range byOp {
		tf.Triggers = uniq(tf.Triggers)
		tf.Where = uniq(tf.Where)
		sort.Strings(tf.Triggers)
		sort.Strings(tf.Where)
		sort.Slice(tf.Spec.Consts, func(i, j int) bool { return tf.Spec.Consts[i].Name < tf.Spec.Consts[j].Name })
		for _, c := range tf.Spec.Consts {
			tf.Types = append(tf.Types, ct.typeOf(c.Name))
		}
		tf.Types = uniq(tf.Types)
		sort.Strings(tf.Types)
		classify(ct, tf.Op, tf.Spec)
		out = append(out, tf)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Op < out[j].Op })
	return out
}

// checkSharedTrigFlags fails when two trigger flag opcodes that lift to one name and argument (IsAsserted's character
// and match flags) share a flag name: lowering picks the opcode by which spec holds the name.
func checkSharedTrigFlags(names map[string]trigName, tfs []*trigFlag) {
	by := map[string][]string{}
	specs := map[string]*flagSpec{}
	for _, tf := range tfs {
		specs[tf.Op] = tf.Spec
		if n, ok := names[tf.Op]; ok {
			by[n.Name+"("+n.Arg] = append(by[n.Name+"("+n.Arg], tf.Op)
		}
	}
	for k, ops := range by {
		if len(ops) > 1 {
			sort.Strings(ops)
			disjointNames("trigger "+k+")", ops, func(op string) *flagSpec { return specs[op] })
		}
	}
}

func caseTexts(cc *ast.CaseClause) []string {
	var text []string
	for _, e := range cc.List {
		if bl, ok := e.(*ast.BasicLit); ok {
			if v, err := strconv.Unquote(bl.Value); err == nil {
				text = append(text, v)
			} else if bl.Kind == token.CHAR {
				text = append(text, strings.Trim(bl.Value, "'"))
			}
		}
	}
	return text
}

func containsConst(cs []flagConst, name string) bool {
	for _, c := range cs {
		if c.Name == name {
			return true
		}
	}
	return false
}

// trigFlagReport prints the audit: each opcode, and for each type a controller's flag spec uses, the trigger opcodes
// that pack it, or none.
func trigFlagReport(tfs []*trigFlag, ct *constTable, specs map[string]*flagSpec) string {
	var b strings.Builder
	for _, tf := range tfs {
		kind := "enum"
		if tf.Spec.Set {
			kind = "set"
		}
		form := "immediate"
		if tf.Literal {
			form = "literal argument"
		}
		var names []string
		for _, c := range tf.Spec.Consts {
			names = append(names, flagName(c.Name))
		}
		fmt.Fprintf(&b, "trigger flag %s (%s): %s, %s %s, shift %d, complement %v: %s\n", tf.Op, strings.Join(tf.Triggers, ", "),
			form, kind, strings.Join(tf.Types, "+"), tf.Shift, tf.Not, strings.Join(names, " "))
	}
	used := map[string][]string{}
	for _, tf := range tfs {
		for _, t := range tf.Types {
			used[t] = append(used[t], tf.Op)
		}
	}
	types := map[string]bool{} // the types controllers' flag specs use, and the triggers' own
	for _, sp := range specs {
		for _, c := range sp.Consts {
			types[ct.typeOf(c.Name)] = true
		}
	}
	for t := range used {
		types[t] = true
	}
	var ts []string
	for t := range types {
		ts = append(ts, t)
	}
	sort.Strings(ts)
	for _, t := range ts {
		if len(used[t]) == 0 {
			fmt.Fprintf(&b, "trigger flags of type %s: none\n", t)
		} else {
			fmt.Fprintf(&b, "trigger flags of type %s: %s\n", t, strings.Join(uniq(used[t]), ", "))
		}
	}
	return b.String()
}

// lastArgument checks that a buffer holding a trigger's literal argument is the last one appended before the opcode
// variable is: the literal is then the trigger's last argument.
func lastArgument(s *source, cc *ast.CaseClause, buf string) {
	last, ok := "", false
	ast.Inspect(cc, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !isCall || ok {
			return !ok
		}
		sel, isSel := call.Fun.(*ast.SelectorExpr)
		if !isSel || sel.Sel.Name != "append" {
			return true
		}
		if call.Ellipsis.IsValid() && len(call.Args) == 1 {
			last = s.text(call.Args[0])
			return true
		}
		for _, a := range call.Args {
			if id, isID := a.(*ast.Ident); isID && !strings.HasPrefix(id.Name, "OC_") {
				ok = true // the opcode variable's emission
			}
		}
		return true
	})
	if !ok || last != buf {
		panic(fmt.Sprintf("trigFlags: the literal in %s is not the last argument (%q, last %q)", buf, buf, last))
	}
}

// trigFlagMarkdown prints the trigger flags for the schema page: what the IR names each trigger opcode's packed
// operand by, and, for each type a controller's flag spec uses, which trigger opcodes pack it.
func trigFlagMarkdown(tfs []*trigFlag, ct *constTable, specs map[string]*flagSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Trigger flags\n\nThe trigger opcodes whose operand packs flags, found by reading where each case of "+
		"expValue's switch on the trigger token emits an opcode with an operand or pushes a literal, and following the "+
		"operand back to flag constants (cut/gen's trigFlags). The IR names the operand from the spec, as it names a "+
		"controller's packed value (*Flags*): an immediate is shifted left by its shift first; a literal argument is the "+
		"trigger's last, and a complemented one (`!=` writes `^flags`) is a *Flags* node of form `~`. %d opcodes.\n\n"+
		"| Opcode | Case of | Operand | Kind | Shift | Complement | Names | Spellings |\n|---|---|---|---|---|---|---|---|\n", len(tfs))
	for _, tf := range tfs {
		kind := "enum"
		if tf.Spec.Set {
			kind = "set"
		}
		form := "immediate"
		if tf.Literal {
			form = "last argument, a literal"
		}
		var names []string
		for _, c := range tf.Spec.Consts {
			names = append(names, flagName(c.Name))
		}
		var sps []string
		for _, u := range tf.Spec.Spellings {
			var of []string
			for _, c := range u.Of {
				of = append(of, flagName(c))
			}
			sps = append(sps, "`"+strings.Join(u.Text, "`, `")+"`: "+strings.Join(of, " "))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s (%s) | %d | %v | %s | %s |\n", tf.Op, strings.Join(tf.Triggers, ", "), form, kind,
			strings.Join(tf.Types, ", "), tf.Shift, tf.Not, strings.Join(names, ", "), mdCode(strings.Join(sps, "; ")))
	}
	b.WriteString("\nBy type, for each type a controller's flag spec or a trigger uses:\n\n")
	for _, l := range strings.Split(typeLines(tfs, ct, specs), "\n") {
		if l != "" {
			b.WriteString("- " + strings.TrimPrefix(l, "trigger flags of type ") + "\n")
		}
	}
	return b.String()
}

// typeLines is trigFlagReport's list by type.
func typeLines(tfs []*trigFlag, ct *constTable, specs map[string]*flagSpec) string {
	r := trigFlagReport(tfs, ct, specs)
	var out []string
	for _, l := range strings.Split(r, "\n") {
		if strings.HasPrefix(l, "trigger flags of type ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// containsConstName says whether a spec has a constant of this IR name.
func containsConstName(cs []flagConst, name string) bool {
	for _, c := range cs {
		if flagName(c.Name) == name {
			return true
		}
	}
	return false
}
