package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A flag table is one switch (or map) a parameter's reader uses to turn its text into constants: what a packed value
// is made of. Each case gives the text it matches and the constants it sets, with their values.
type flagCase struct {
	Text      []string    `json:"text"`
	Constants []flagConst `json:"constants"`
}

type flagConst struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

type flagTable struct {
	Where  string     `json:"where"` // the function and the line of the switch
	Cases  []flagCase `json:"cases"`
	UsedBy []string   `json:"used_by"`
}

var reFlagConst = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*_[A-Za-z0-9_]+$`)

// funcAt names the function declaration a position is in.
func (s *source) funcAt(p token.Pos) string {
	for _, f := range s.files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Pos() <= p && p <= fd.End() {
				n := fd.Name.Name
				if fd.Recv != nil && len(fd.Recv.List) == 1 {
					n = strings.TrimPrefix(s.text(fd.Recv.List[0].Type), "*") + "." + n
				}
				return n
			}
		}
	}
	return "?"
}

// The compiler's own methods a reader calls that read expressions, not flags.
var notFlagReaders = map[string]bool{"scAdd": true, "exprs": true, "stateParam": true, "paramValue": true,
	"fullExpression": true, "getDataPrefix": true, "charWarn": true, "tokenizer": true, "argExpression": true,
	"checkOpeningParenthesis": true, "checkClosingParenthesis": true, "expBoolOr": true, "number": true}

// flagTablesIn collects the flag tables of a reader and of the compiler methods it calls (two levels deep).
func flagTablesIn(s *source, ct *constTable, node ast.Node, depth int, tables map[string]*flagTable) []string {
	var keys []string
	add := func(n ast.Node, cases []flagCase) {
		if len(cases) == 0 {
			return
		}
		k := s.pos(n)
		if tables[k] == nil {
			tables[k] = &flagTable{Where: s.funcAt(n.Pos()) + " " + k, Cases: cases}
		}
		keys = append(keys, k)
	}
	consts := func(n ast.Node) []flagConst {
		var out []flagConst
		seen := map[string]bool{}
		ast.Inspect(n, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && reFlagConst.MatchString(id.Name) && !seen[id.Name] {
				if v, ok := ct.value(id.Name); ok {
					seen[id.Name] = true
					out = append(out, flagConst{id.Name, v})
				}
			}
			return true
		})
		return out
	}
	ast.Inspect(node, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.SwitchStmt:
			var cases []flagCase
			for _, cl := range x.Body.List {
				cc := cl.(*ast.CaseClause)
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
				if len(cc.List) == 0 {
					text = []string{"(any other)"}
				}
				var cs []flagConst
				for _, b := range cc.Body {
					cs = append(cs, consts(b)...)
				}
				if len(text) > 0 && len(cs) > 0 {
					cases = append(cases, flagCase{text, cs})
				}
			}
			add(x, cases)
		case *ast.CompositeLit:
			var cases []flagCase
			for _, el := range x.Elts {
				if kv, ok := el.(*ast.KeyValueExpr); ok {
					if t := strLits([]ast.Expr{kv.Key}); len(t) == 1 {
						if cs := consts(kv.Value); len(cs) > 0 {
							cases = append(cases, flagCase{t, cs})
						}
					}
				}
			}
			add(x, cases)
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || depth >= 2 || s.text(sel.X) != "c" || notFlagReaders[sel.Sel.Name] {
				return true
			}
			if fd := s.method("CharCompiler", sel.Sel.Name); fd != nil {
				keys = append(keys, flagTablesIn(s, ct, fd.Body, depth+1, tables)...)
			}
		}
		return true
	})
	return keys
}

// attachFlags gives each parameter the keys of its flag tables, and returns the tables.
func attachFlags(s *source, ct *constTable, ctrls []ctrl) []*flagTable {
	tables := map[string]*flagTable{}
	for ci := range ctrls {
		c := &ctrls[ci]
		for i, nodes := range c.readers {
			var ks []string
			for _, r := range nodes {
				ks = append(ks, flagTablesIn(s, ct, r, 0, tables)...)
			}
			seen := map[string]bool{}
			for _, k := range ks {
				if !seen[k] {
					seen[k] = true
					c.Params[i].Flags = append(c.Params[i].Flags, k)
					tables[k].UsedBy = append(tables[k].UsedBy, c.Key+"."+c.Params[i].Name)
				}
			}
		}
	}
	var out []*flagTable
	for _, t := range tables {
		sort.Strings(t.UsedBy)
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Where < out[j].Where })
	return out
}

func flagMarkdown(tables []*flagTable) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Flag decoding\n\nWhat a reader turns a parameter's text into: each switch (or map) it, or a compiler "+
		"method it calls, uses, with the text each case matches and the constants it sets. Values are IKEMEN GO's, "+
		"evaluated from its source; a packed value is these bits combined (OR) by the reader. %d tables.\n\n", len(tables))
	for _, t := range tables {
		fmt.Fprintf(&b, "### %s\n\nUsed by: %s.\n\n| Text | Constants |\n|---|---|\n", t.Where, strings.Join(t.UsedBy, ", "))
		for _, c := range t.Cases {
			var cs []string
			for _, k := range c.Constants {
				cs = append(cs, fmt.Sprintf("`%s` = %d (0x%x)", k.Name, k.Value, uint64(k.Value)&0xffffffff))
			}
			fmt.Fprintf(&b, "| %s | %s |\n", mdCode("`"+strings.Join(c.Text, "`, `")+"`"), strings.Join(cs, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}
