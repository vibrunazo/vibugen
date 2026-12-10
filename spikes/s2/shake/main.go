// shake cuts one Go package down to what a set of root functions can reach.
//
// It type-checks the package (errors from imports that need cgo are tolerated), walks references
// from the roots, and writes a copy of the sources that keeps only reachable declarations.
// Struct fields nobody reads are dropped too, and functions named by -stub keep their signature
// but lose their body, so what they called is not pulled in.
//
//	shake -dir <package dir> -out <dir> -roots main,init -stub 'regexp' -keepfields 'regexp'
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type node struct {
	fn    *ast.FuncDecl // a function or method
	spec  ast.Spec      // or one type/var spec
	gen   *ast.GenDecl  // its declaration (a const block is one node)
	name  string
	stub  bool
	noop  bool // body replaced by a return of zero values
	reach bool
}

var (
	info    *types.Info
	pkg     *types.Package
	fset    *token.FileSet
	nodeOf  = map[types.Object]*node{}
	fieldAt = map[*types.Var]*ast.Field{}
	fieldOn = map[*types.Var]bool{}
	// values of keyed struct literals wait here until their field is known to be used
	pending = map[*types.Var][]ast.Expr{}
	work    []*node
	// method names kept on every reachable type, for interfaces from other packages
	extNames = map[string]bool{}
)

func main() {
	dir := flag.String("dir", ".", "package directory")
	out := flag.String("out", "", "output directory")
	roots := flag.String("roots", "main", "comma-separated root functions")
	stubRe := flag.String("stub", "", "regexp of Type.Method or func names whose bodies are cut")
	noopRe := flag.String("noop", "", "regexp of Type.Method or func names whose bodies become a return of zero values")
	keepFileFields := flag.String("keepfilefields", "", "regexp of file names whose struct fields are all kept, nested ones included (for reflection)")
	noopFiles := flag.String("noopfiles", "", "regexp of file names whose every function body becomes a return of zero values")
	keepRe := flag.String("keepfields", "", "regexp of struct type names whose fields are all kept")
	ext := flag.String("ext", "Error,String,Read,Write,Close,Seek,Len,Less,Swap", "method names always kept")
	flag.Parse()
	for _, n := range strings.Split(*ext, ",") {
		extNames[n] = true
	}

	fset = token.NewFileSet()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo,
		Dir:  *dir,
		Fset: fset,
		Env:  append(os.Environ(), "CGO_ENABLED=0", "GOEXPERIMENT=arenas"),
	}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil || len(pkgs) != 1 {
		fmt.Fprintln(os.Stderr, "load:", err, len(pkgs))
		os.Exit(1)
	}
	p := pkgs[0]
	info, pkg = p.TypesInfo, p.Types
	fmt.Printf("loaded %d files, %d type errors\n", len(p.Syntax), len(p.Errors))

	var stub, keep, noop, noopf *regexp.Regexp
	if *noopRe != "" {
		noop = regexp.MustCompile(*noopRe)
	}
	if *noopFiles != "" {
		noopf = regexp.MustCompile(*noopFiles)
	}
	if *stubRe != "" {
		stub = regexp.MustCompile(*stubRe)
	}
	if *keepRe != "" {
		keep = regexp.MustCompile(*keepRe)
	}

	// index declarations and struct fields
	for _, f := range p.Syntax {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				n := &node{fn: d, name: funcName(d)}
				if stub != nil && d.Body != nil && stub.MatchString(n.name) {
					n.stub = true
				}
				if d.Body != nil && ((noop != nil && noop.MatchString(n.name)) ||
					(noopf != nil && noopf.MatchString(filepath.Base(fset.Position(d.Pos()).Filename)))) {
					n.noop, n.stub = true, true
				}
				if o := info.Defs[d.Name]; o != nil {
					nodeOf[o] = n
				}
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				var block *node
				if d.Tok == token.CONST {
					block = &node{gen: d, name: "const"}
				}
				for _, s := range d.Specs {
					n := block
					if n == nil {
						n = &node{spec: s, gen: d}
					}
					switch s := s.(type) {
					case *ast.TypeSpec:
						n.name = s.Name.Name
						nodeOf[info.Defs[s.Name]] = n
					case *ast.ValueSpec:
						for _, id := range s.Names {
							if o := info.Defs[id]; o != nil {
								nodeOf[o] = n
							}
						}
					}
				}
			}
		}
		ast.Inspect(f, func(x ast.Node) bool {
			st, ok := x.(*ast.StructType)
			if !ok {
				return true
			}
			for _, fl := range st.Fields.List {
				for _, id := range fl.Names {
					if v, ok := info.Defs[id].(*types.Var); ok {
						fieldAt[v] = fl
						if *keepFileFields != "" && regexp.MustCompile(*keepFileFields).MatchString(filepath.Base(fset.Position(fl.Pos()).Filename)) {
							fieldOn[v] = true
						}
					}
				}
			}
			return true
		})
	}
	// structs whose fields are all kept
	if keep != nil {
		for v, fl := range fieldAt {
			_ = fl
			if owner := ownerName(v); owner != "" && keep.MatchString(owner) {
				fieldOn[v] = true
			}
		}
	}

	for _, r := range strings.Split(*roots, ",") {
		found := false
		for o, n := range nodeOf {
			if n.fn != nil && n.name == r {
				_ = o
				mark(n)
				found = true
			}
		}
		if !found {
			fmt.Fprintln(os.Stderr, "root not found:", r)
			os.Exit(1)
		}
	}

	for {
		for len(work) > 0 {
			n := work[len(work)-1]
			work = work[:len(work)-1]
			visit(n)
		}
		if !satisfy() {
			break
		}
	}

	if err := emit(p, *out); err != nil {
		fmt.Fprintln(os.Stderr, "emit:", err)
		os.Exit(1)
	}
}

func funcName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + d.Name.Name
		}
		return "?." + d.Name.Name
	}
}

// ownerName is the named struct type a field belongs to, when it has one.
func ownerName(v *types.Var) string {
	for o, n := range nodeOf {
		ts, ok := n.spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, fl := range st.Fields.List {
			if fl == fieldAt[v] {
				return o.Name()
			}
		}
	}
	return ""
}

func mark(n *node) {
	if n == nil || n.reach {
		return
	}
	n.reach = true
	work = append(work, n)
}

func useField(v *types.Var) {
	if fieldOn[v] {
		return
	}
	fieldOn[v] = true
	if fl := fieldAt[v]; fl != nil {
		walk(fl.Type)
	}
	for _, e := range pending[v] {
		walk(e)
	}
	delete(pending, v)
}

func visit(n *node) {
	switch {
	case n.fn != nil:
		if n.fn.Recv != nil {
			walk(n.fn.Recv)
		}
		walk(n.fn.Type)
		if !n.stub && n.fn.Body != nil {
			walk(n.fn.Body)
		}
	case n.spec != nil:
		walk(n.spec)
	default:
		walk(n.gen)
	}
}

// walk marks everything an expression or statement refers to.
func walk(root ast.Node) {
	if root == nil {
		return
	}
	ast.Inspect(root, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.StructType:
			// fields are followed only once something uses them; embedded ones always
			for _, fl := range x.Fields.List {
				if len(fl.Names) == 0 {
					walk(fl.Type)
					continue
				}
				on := false
				for _, id := range fl.Names {
					if v, ok := info.Defs[id].(*types.Var); ok && fieldOn[v] {
						on = true
					}
				}
				if on {
					walk(fl.Type)
				}
			}
			return false
		case *ast.CompositeLit:
			if x.Type != nil {
				walk(x.Type)
			}
			st := structOf(info.TypeOf(x))
			for _, e := range x.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					// positional literal: every field of the struct is needed
					if st != nil {
						for i := 0; i < st.NumFields(); i++ {
							useField(st.Field(i))
						}
					}
					walk(e)
					continue
				}
				if st != nil {
					if id, ok := kv.Key.(*ast.Ident); ok {
						if v, ok := info.Uses[id].(*types.Var); ok && v.IsField() && fieldAt[v] != nil {
							if fieldOn[v] {
								walk(kv.Value)
							} else {
								pending[v] = append(pending[v], kv.Value)
							}
							continue
						}
					}
				}
				walk(kv.Key)
				walk(kv.Value)
			}
			return false
		case *ast.Ident:
			use(info.Uses[x])
		}
		return true
	})
}

func structOf(t types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	st, _ := t.Underlying().(*types.Struct)
	return st
}

func use(o types.Object) {
	if o == nil || o.Pkg() != pkg {
		return
	}
	if v, ok := o.(*types.Var); ok && v.IsField() {
		useField(v)
		return
	}
	if f, ok := o.(*types.Func); ok {
		f = f.Origin()
		mark(nodeOf[f])
		return
	}
	mark(nodeOf[o])
}

// satisfy keeps the methods a reachable type needs to go on implementing a reachable interface.
// It reports whether it marked anything new.
func satisfy() bool {
	var ifaces []*types.Interface
	var named []*types.Named
	for o, n := range nodeOf {
		tn, ok := o.(*types.TypeName)
		if !ok || !n.reach {
			continue
		}
		nt, ok := tn.Type().(*types.Named)
		if !ok {
			continue
		}
		if it, ok := nt.Underlying().(*types.Interface); ok {
			ifaces = append(ifaces, it)
		} else {
			named = append(named, nt)
		}
	}
	before := len(work)
	for _, t := range named {
		pt := types.NewPointer(t)
		for _, it := range ifaces {
			if it.NumMethods() == 0 || !types.Implements(pt, it) {
				continue
			}
			for i := 0; i < it.NumMethods(); i++ {
				keepMethod(pt, it.Method(i).Name())
			}
		}
		for name := range extNames {
			keepMethod(pt, name)
		}
	}
	return len(work) > before
}

func keepMethod(pt types.Type, name string) {
	o, _, _ := types.LookupFieldOrMethod(pt, true, pkg, name)
	if f, ok := o.(*types.Func); ok {
		mark(nodeOf[f.Origin()])
	}
}

type edit struct {
	from, to int
	text     string
}

func emit(p *packages.Package, out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	type stat struct {
		name       string
		kept, from int
	}
	var stats []stat
	total, totalFrom := 0, 0
	for i, f := range p.Syntax {
		path := p.CompiledGoFiles[i]
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tf := fset.File(f.Pos())
		off := func(pos token.Pos) int { return tf.Offset(pos) }
		lineStart := func(o int) int {
			for o > 0 && src[o-1] != '\n' {
				o--
			}
			return o
		}
		lineEnd := func(o int) int {
			for o < len(src) && src[o] != '\n' {
				o++
			}
			if o < len(src) {
				o++
			}
			return o
		}
		var edits []edit
		cut := func(doc *ast.CommentGroup, from, to token.Pos) {
			a := off(from)
			if doc != nil {
				a = off(doc.Pos())
			}
			edits = append(edits, edit{lineStart(a), lineEnd(off(to)), ""})
		}
		keptDecls := 0
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				n := nodeOf[info.Defs[d.Name]]
				if n == nil || !n.reach {
					cut(d.Doc, d.Pos(), d.End())
					continue
				}
				keptDecls++
				if n.noop {
					edits = append(edits, edit{off(d.Body.Lbrace), off(d.Body.Rbrace) + 1, zeroBody(d, src, off)})
				} else if n.stub {
					edits = append(edits, edit{off(d.Body.Lbrace), off(d.Body.Rbrace) + 1, "{ panic(\"s0: cut\") }"})
				}
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				alive := 0
				for _, s := range d.Specs {
					if specReach(s) {
						alive++
					}
				}
				if alive == 0 {
					cut(d.Doc, d.Pos(), d.End())
					continue
				}
				keptDecls++
				if d.Tok == token.CONST {
					continue
				}
				for _, s := range d.Specs {
					if specReach(s) {
						continue
					}
					switch s := s.(type) {
					case *ast.TypeSpec:
						cut(s.Doc, s.Pos(), s.End())
					case *ast.ValueSpec:
						cut(s.Doc, s.Pos(), s.End())
					}
				}
			}
		}
		// unused struct fields and the literal entries that set them
		ast.Inspect(f, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.StructType:
				for _, fl := range x.Fields.List {
					if len(fl.Names) == 0 {
						continue
					}
					on := false
					for _, id := range fl.Names {
						if v, ok := info.Defs[id].(*types.Var); ok && fieldOn[v] {
							on = true
						}
					}
					if !on {
						cut(fl.Doc, fl.Pos(), fl.End())
					}
				}
			case *ast.CompositeLit:
				if structOf(info.TypeOf(x)) == nil {
					return true
				}
				for _, e := range x.Elts {
					kv, ok := e.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					id, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					v, ok := info.Uses[id].(*types.Var)
					if !ok || !v.IsField() || fieldAt[v] == nil || fieldOn[v] {
						continue
					}
					a, b := off(kv.Pos()), off(kv.End())
					for b < len(src) && (src[b] == ' ' || src[b] == '\t') {
						b++
					}
					if b < len(src) && src[b] == ',' {
						b++
					}
					edits = append(edits, edit{a, b, ""})
				}
			}
			return true
		})
		if keptDecls == 0 {
			continue
		}
		sort.Slice(edits, func(a, b int) bool {
			if edits[a].from != edits[b].from {
				return edits[a].from < edits[b].from
			}
			return edits[a].to > edits[b].to
		})
		var sb strings.Builder
		pos := 0
		for _, e := range edits {
			if e.from < pos {
				continue // inside something already cut
			}
			sb.Write(src[pos:e.from])
			sb.WriteString(e.text)
			pos = e.to
		}
		sb.Write(src[pos:])
		res := sb.String()
		if err := os.WriteFile(filepath.Join(out, filepath.Base(path)), []byte(res), 0o644); err != nil {
			return err
		}
		k, fr := strings.Count(res, "\n"), strings.Count(string(src), "\n")
		stats = append(stats, stat{filepath.Base(path), k, fr})
		total += k
		totalFrom += fr
	}
	sort.Slice(stats, func(a, b int) bool { return stats[a].kept > stats[b].kept })
	for _, s := range stats {
		fmt.Printf("%-28s %6d of %6d lines\n", s.name, s.kept, s.from)
	}
	fmt.Printf("%-28s %6d of %6d lines, %d files\n", "TOTAL", total, totalFrom, len(stats))
	return nil
}

func specReach(s ast.Spec) bool {
	switch s := s.(type) {
	case *ast.TypeSpec:
		n := nodeOf[info.Defs[s.Name]]
		return n != nil && n.reach
	case *ast.ValueSpec:
		for _, id := range s.Names {
			if n := nodeOf[info.Defs[id]]; n != nil && n.reach {
				return true
			}
		}
	}
	return false
}

// zeroBody is a function body that returns the zero value of each result: *new(T) is valid for any type T.
func zeroBody(d *ast.FuncDecl, src []byte, off func(token.Pos) int) string {
	r := d.Type.Results
	if r == nil || len(r.List) == 0 {
		return "{}"
	}
	if len(r.List[0].Names) > 0 {
		return "{ return }"
	}
	var vals []string
	for _, f := range r.List {
		vals = append(vals, "*new("+string(src[off(f.Type.Pos()):off(f.Type.End())])+")")
	}
	return "{ return " + strings.Join(vals, ", ") + " }"
}
