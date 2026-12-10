package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// constTable evaluates IKEMEN GO's integer constants, iota and implicit repetition included, from every file of its
// source: the values the flag tables print.
type constTable struct {
	specs map[string]constSpec
	vals  map[string]int64
	busy  map[string]bool
}

type constSpec struct {
	expr ast.Expr
	iota int64
	typ  string // the declared type's name, carried by implicit repetition ("" for an untyped constant)
}

func readConsts(dir string) *constTable {
	t := &constTable{specs: map[string]constSpec{}, vals: map[string]int64{}, busy: map[string]bool{}}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	fset := token.NewFileSet()
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		f, err := parser.ParseFile(fset, p, b, 0)
		if err != nil {
			continue // a file the build does not use on this platform may not parse alone; its constants are not needed
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			var last []ast.Expr
			typ := ""
			for i, sp := range gd.Specs {
				vs := sp.(*ast.ValueSpec)
				if len(vs.Values) > 0 {
					last = vs.Values
					typ = ""
					if id, ok := vs.Type.(*ast.Ident); ok {
						typ = id.Name
					}
				}
				for j, n := range vs.Names {
					if j < len(last) && n.Name != "_" {
						t.specs[n.Name] = constSpec{last[j], int64(i), typ}
					}
				}
			}
		}
	}
	return t
}

// value gives a constant's value, if it is an integer the table can evaluate.
func (t *constTable) value(name string) (int64, bool) {
	if v, ok := t.vals[name]; ok {
		return v, true
	}
	sp, ok := t.specs[name]
	if !ok || t.busy[name] {
		return 0, false
	}
	t.busy[name] = true
	v, ok := t.eval(sp.expr, sp.iota)
	t.busy[name] = false
	if ok {
		t.vals[name] = v
	}
	return v, ok
}

func (t *constTable) eval(e ast.Expr, iota int64) (int64, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		switch e.Kind {
		case token.INT:
			v, err := strconv.ParseInt(strings.ReplaceAll(e.Value, "_", ""), 0, 64)
			return v, err == nil
		case token.CHAR:
			r, _, _, err := strconv.UnquoteChar(e.Value[1:len(e.Value)-1], '\'')
			return int64(r), err == nil
		}
	case *ast.Ident:
		switch e.Name {
		case "iota":
			return iota, true
		case "true":
			return 1, true
		case "false":
			return 0, true
		}
		return t.value(e.Name)
	case *ast.ParenExpr:
		return t.eval(e.X, iota)
	case *ast.CallExpr: // a conversion: StateType(x), int32(x)
		if len(e.Args) == 1 {
			return t.eval(e.Args[0], iota)
		}
	case *ast.UnaryExpr:
		v, ok := t.eval(e.X, iota)
		switch e.Op {
		case token.SUB:
			return -v, ok
		case token.XOR:
			return ^v, ok
		case token.ADD:
			return v, ok
		}
	case *ast.BinaryExpr:
		a, ok1 := t.eval(e.X, iota)
		b, ok2 := t.eval(e.Y, iota)
		if !ok1 || !ok2 {
			return 0, false
		}
		switch e.Op {
		case token.ADD:
			return a + b, true
		case token.SUB:
			return a - b, true
		case token.MUL:
			return a * b, true
		case token.QUO:
			if b != 0 {
				return a / b, true
			}
		case token.REM:
			if b != 0 {
				return a % b, true
			}
		case token.SHL:
			return a << uint(b), true
		case token.SHR:
			return a >> uint(b), true
		case token.AND:
			return a & b, true
		case token.OR:
			return a | b, true
		case token.XOR:
			return a ^ b, true
		case token.AND_NOT:
			return a &^ b, true
		}
	}
	return 0, false
}

// declared says how a constant is declared: "bit" for a shift (1 << iota, 1 << (iota + 6)), the members of a set;
// "union" for an OR of other constants (AT_AA = AT_NA | AT_SA | AT_HA), a set's spelling for several members; "plain"
// for anything else (iota, a literal), the values of an enum.
func (t *constTable) declared(name string) string {
	sp, ok := t.specs[name]
	if !ok {
		return "plain"
	}
	kind := "plain"
	ast.Inspect(sp.expr, func(n ast.Node) bool {
		if b, ok := n.(*ast.BinaryExpr); ok {
			switch b.Op {
			case token.SHL:
				if kind == "plain" {
					kind = "bit"
				}
			case token.OR:
				kind = "union"
			}
		}
		return true
	})
	return kind
}

// typeOf gives a constant's declared type: its own, or that of the constants its value is made of (AT_AA =
// AT_NA | AT_SA | AT_HA is an AttackType).
func (t *constTable) typeOf(name string) string {
	sp, ok := t.specs[name]
	if !ok {
		return ""
	}
	if sp.typ != "" {
		return sp.typ
	}
	typ := ""
	ast.Inspect(sp.expr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name != name && typ == "" {
			if _, ok := t.specs[id.Name]; ok {
				typ = t.typeOf(id.Name)
			}
		}
		return typ == ""
	})
	return typ
}
