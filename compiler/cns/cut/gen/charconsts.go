package main

import (
	"fmt"
	"go/ast"
	"sort"
	"strings"
)

// A character constant: what const(name) reads from a character, as IKEMEN GO's run code reads it (BytecodeExp.run_const).
type charConst struct {
	Name   string // as const() writes it: data.life, size.ground.front
	Kind   string // "int" or "float": what the opcode pushes
	Scaled bool   // const() multiplies it by (320 / c.localcoord) / oc.localscl: the reader's scale over the owner's
	Expr   string // IKEMEN GO's expression for it on the character c, without that factor
	Op     string // the opcode, without OC_
}

// charConsts reads run_const's switch: each case that pushes a value read from the character alone (c.gi() and c.size;
// not the stage, a name, another character or the reader), with the read-time factor taken off and noted. The names
// are the const() arguments the opcodes lift to (names).
func charConsts(s *source, names map[string]trigName) []charConst {
	fd := s.method("BytecodeExp", "run_const")
	if fd == nil {
		panic("charConsts: no BytecodeExp.run_const")
	}
	const factor = "((320 / c.localcoord) / oc.localscl)"
	var out []charConst
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok || len(cc.List) != 1 || len(cc.Body) != 1 {
			return true
		}
		op := strings.TrimPrefix(s.text(cc.List[0]), "OC_")
		es, ok := cc.Body[0].(*ast.ExprStmt)
		if !ok {
			return true
		}
		call, ok := es.X.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		kind := map[string]string{"sys.bcStack.PushI": "int", "sys.bcStack.PushF": "float"}[s.text(call.Fun)]
		if kind == "" {
			return true
		}
		arg, scaled := call.Args[0], false
		if be, ok := arg.(*ast.BinaryExpr); ok && be.Op.String() == "*" && s.text(be.Y) == factor {
			arg, scaled = be.X, true
		}
		// the character's own: every identifier is c, a field or method on it, or a constant
		own := true
		ast.Inspect(arg, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && (id.Name == "oc" || id.Name == "sys" || id.Name == "be" || id.Name == "i") {
				own = false
			}
			return own
		})
		if !own || !strings.Contains(s.text(arg), "c.") {
			return true
		}
		t, ok := names[op]
		if !ok || t.Name != "Const" || t.Arg == "" {
			panic(fmt.Sprintf("charConsts: %s has no const() name", op))
		}
		out = append(out, charConst{Name: t.Arg, Kind: kind, Scaled: scaled, Expr: strings.Join(strings.Fields(s.text(arg)), " "), Op: op})
		return true
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// charConstsGo writes the table vibugen reads a loaded character's constants with (vg_names.go).
func charConstsGo(ccs []charConst) string {
	var b strings.Builder
	b.WriteString("type vgCharConst struct {\n\tname, kind string // as const() writes the name; \"int\" or \"float\"\n" +
		"\tscaled     bool   // const() multiplies it by (320 / c.localcoord) / oc.localscl: the reader's scale over the owner's\n" +
		"\tget        func(c *Char) float64\n}\n\n" +
		"// vgCharConsts: what const(name) reads from a character, by IKEMEN GO's run code (BytecodeExp.run_const) with the\n" +
		"// read-time factor taken off: the constants as the loaded character holds them.\nvar vgCharConsts = []vgCharConst{\n")
	for _, cc := range ccs {
		fmt.Fprintf(&b, "\t{%q, %q, %t, func(c *Char) float64 { return float64(%s) }},\n", cc.Name, cc.Kind, cc.Scaled, cc.Expr)
	}
	b.WriteString("}\n\n")
	return b.String()
}

// charConstsMarkdown prints the character constants for the schema page.
func charConstsMarkdown(ccs []charConst) string {
	if len(ccs) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Character constants\n\nWhat `const(name)` reads from a character, from IKEMEN GO's run code "+
		"(`BytecodeExp.run_const`): the field of the loaded character it reads, and whether it multiplies the value by "+
		"`(320 / c.localcoord) / oc.localscl`, the owner's scale over the reader's (1 when a character reads its own). "+
		"The IR holds each as the loaded character holds it, without that factor (`ir-spec.md` section 2). %d constants.\n\n"+
		"| const() | Kind | Scaled when read | IKEMEN GO reads |\n|---|---|---|---|\n", len(ccs))
	for _, cc := range ccs {
		fmt.Fprintf(&b, "| %s | %s | %v | `%s` |\n", cc.Name, cc.Kind, cc.Scaled, mdCode(cc.Expr))
	}
	return b.String()
}
