package main

import (
	"fmt"
	"go/ast"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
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

// readConstKeys reads the keys MUGEN 1.1 documents for a cns file's [Data], [Size], [Velocity] and [Movement]: the
// parameter each of Const's names returns (docs/trigger.html: data.liedown.time 'Returns value of the "liedown.time"
// parameter'), the keys of the sample sections in docs/tutorial3.html, and the key docs/upgrading.html says replaces
// [Data]'s volume. Names only.
func readConstKeys(dir string) map[string]map[string]bool {
	keys := map[string]map[string]bool{"data": {}, "size": {}, "velocity": {}, "movement": {}}
	text := func(f string) string {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			panic(err)
		}
		return html.UnescapeString(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(string(b), ""))
	}
	t := strings.Join(strings.Fields(text("trigger.html")), " ")
	for _, m := range regexp.MustCompile(`(data|size|velocity|movement)\.[A-Za-z0-9_.]+: [^"]{0,80}?"([^"]+)" param`).FindAllStringSubmatch(t, -1) {
		k := strings.ToLower(m[2])
		if b, ok := strings.CutSuffix(k, ".x"); ok {
			k = b
		} else if b, ok := strings.CutSuffix(k, ".y"); ok {
			k = b
		}
		keys[m[1]][k] = true
	}
	sec := ""
	for _, l := range strings.Split(text("tutorial3.html"), "\n") {
		l = strings.TrimSpace(l)
		if m := regexp.MustCompile(`^\[([A-Za-z]+)\]`).FindStringSubmatch(l); m != nil {
			sec = strings.ToLower(m[1])
			continue
		}
		if m := regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_.]*)\s*=`).FindStringSubmatch(l); m != nil && keys[sec] != nil {
			keys[sec][strings.ToLower(m[1])] = true
		}
	}
	if m := regexp.MustCompile(`\[Data\] "volume" parameter is now ignored\. Use "(\w+)"`).FindStringSubmatch(
		strings.Join(strings.Fields(text("upgrading.html")), " ")); m != nil {
		keys["data"][strings.ToLower(m[1])] = true
	} else {
		panic("readConstKeys: docs/upgrading.html no longer names the key that replaces [Data]'s volume")
	}
	for s, ks := range keys {
		if len(ks) == 0 {
			panic("readConstKeys: no documented key for [" + s + "]")
		}
	}
	return keys
}

// charConstKeys reads the keys Char.load reads in a cns file's [Data], [Size], [Velocity] and [Movement] (the first
// argument of each is.Read... and each is["..."] in those cases), by section.
func charConstKeys(s *source) map[string][]string {
	fd := s.method("Char", "load")
	if fd == nil {
		panic("charConstKeys: no Char.load")
	}
	out := map[string][]string{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok || len(cc.List) != 1 {
			return true
		}
		sec := strings.Trim(s.text(cc.List[0]), `"`)
		if sec != "data" && sec != "size" && sec != "velocity" && sec != "movement" {
			return true
		}
		seen := map[string]bool{}
		add := func(e ast.Expr) {
			if k, err := strconv.Unquote(s.text(e)); err == nil && !seen[strings.ToLower(k)] {
				seen[strings.ToLower(k)] = true
				out[sec] = append(out[sec], strings.ToLower(k))
			}
		}
		ast.Inspect(cc, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && s.text(sel.X) == "is" && strings.HasPrefix(sel.Sel.Name, "Read") && len(x.Args) > 0 {
					add(x.Args[0])
				}
			case *ast.IndexExpr:
				if s.text(x.X) == "is" {
					add(x.Index)
				}
			}
			return true
		})
		return false
	})
	for _, sec := range []string{"data", "size", "velocity", "movement"} {
		if len(out[sec]) == 0 {
			panic("charConstKeys: Char.load reads no key in [" + sec + "]")
		}
	}
	return out
}

// constKeysGo writes the keys Char.load reads, each with whether MUGEN 1.1 documents it (vg_names.go).
func constKeysGo(ikemen map[string][]string, mugen map[string]map[string]bool) string {
	var b strings.Builder
	b.WriteString("// vgConstKeys: the keys Char.load reads in a cns file's [Data], [Size], [Velocity] and [Movement] -> whether MUGEN\n" +
		"// 1.1 documents them (Const's parameters in docs/trigger.html, docs/tutorial3.html, docs/upgrading.html).\n" +
		"var vgConstKeys = map[string]map[string]bool{\n")
	for _, sec := range []string{"data", "movement", "size", "velocity"} {
		fmt.Fprintf(&b, "\t%q: {", sec)
		ks := append([]string{}, ikemen[sec]...)
		sort.Strings(ks)
		for _, k := range ks {
			fmt.Fprintf(&b, "%q: %t, ", k, mugen[sec][k])
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	return b.String()
}
