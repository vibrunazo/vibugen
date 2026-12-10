// translate: spike S1's Go-to-GDScript translator, written for vibugen. It reads a Go package with go/packages and
// go/types and writes one GDScript module of the declarations asked for. It is deterministic: the same input gives the
// same bytes. What it cannot translate exactly it refuses, by construct and line, and the output then calls
// S.refused() there; it never guesses.
//
//	translate -dir <package dir> -files a.go,b.go -out <module.gd> [-header <text file>]
//	translate -dir <package dir> -funcs T.M,F -out <module.gd> -report <report.md>
//
// The rules (spikes/s1/README.md, "The translator"):
//   - A struct becomes an inner class holding its fields; its methods and every function become static functions of
//     the module (T_M for a method of T), the receiver first. T_new, T_copy and T_set make, copy and overwrite one.
//   - Go copies a struct or an array on assignment, on passing it by value, on receiving it by value and on ranging
//     over it. The output copies at the same points, except where the copy cannot be told apart: a fresh value (a
//     call's result or a literal), and a parameter, receiver or range variable the function never writes while
//     writing no other value of its type through a pointer.
//   - int32 (and the other sized ints) wrap after +, -, *, /, % and <<, as Go's do; float32 rounds after +, -, * and
//     /; conversions follow Go's on amd64 (S.i32_of); shifts by a variable count go through S, which gives Go's
//     results for counts at or past the width.
//   - math's functions map onto Godot's where they agree with Go's and onto S's otherwise (sin, cos, asin, acos, NaN).
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

func main() {
	dir := flag.String("dir", ".", "the Go package's folder")
	files := flag.String("files", "", "translate every declaration of these files (base names, comma-separated)")
	funcs := flag.String("funcs", "", "translate only these functions and methods (F or T.M, comma-separated)")
	out := flag.String("out", "", "the GDScript module to write")
	header := flag.String("header", "", "a file whose text heads the module (the licence notice)")
	report := flag.String("report", "", "write the constructs met and the refusals here (markdown)")
	portmap := flag.String("portmap", "", "write each function's Go source span here (markdown)")
	flag.Parse()
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
		packages.NeedTypesInfo, Dir: *dir, Tests: false}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil || len(pkgs) != 1 {
		fail("load: %v (%d packages)", err, len(pkgs))
	}
	p := pkgs[0]
	for _, e := range p.Errors {
		fmt.Fprintln(os.Stderr, "package error:", e)
	}
	t := &tr{fset: p.Fset, info: p.TypesInfo, pkg: p.Types, counts: map[string]int{}, written: map[types.Object]bool{},
		structs: map[*types.Named]bool{}, ptrWrites: map[*types.Func]map[types.Type]bool{}}
	for _, f := range p.Syntax {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				if fn, ok := p.TypesInfo.Defs[fd.Name].(*types.Func); ok {
					declCache[fn] = fd
				}
			}
		}
	}
	want := map[string]bool{}
	for _, f := range strings.Split(*files, ",") {
		if f != "" {
			want[f] = true
		}
	}
	wantFn := map[string]bool{}
	for _, f := range strings.Split(*funcs, ",") {
		if f != "" {
			wantFn[f] = true
		}
	}
	var decls []ast.Decl
	for _, f := range p.Syntax {
		name := filepath.Base(p.Fset.Position(f.Pos()).Filename)
		for _, d := range f.Decls {
			switch {
			case want[name]:
				decls = append(decls, d)
			case len(wantFn) > 0:
				if fd, ok := d.(*ast.FuncDecl); ok && wantFn[funcKey(fd)] {
					decls = append(decls, fd)
				}
			}
		}
	}
	// by file name, then line: token positions depend on the order go/packages happened to parse the files in
	sort.SliceStable(decls, func(i, j int) bool {
		pi, pj := p.Fset.Position(decls[i].Pos()), p.Fset.Position(decls[j].Pos())
		if fi, fj := filepath.Base(pi.Filename), filepath.Base(pj.Filename); fi != fj {
			return fi < fj
		}
		return pi.Line < pj.Line
	})
	t.module(decls)
	var head string
	if *header != "" {
		b, err := os.ReadFile(*header)
		if err != nil {
			fail("%v", err)
		}
		head = string(b)
	}
	if err := os.WriteFile(*out, []byte(head+t.b.String()), 0o644); err != nil {
		fail("%v", err)
	}
	fmt.Printf("%s: %d lines, %d refusals\n", *out, strings.Count(t.b.String(), "\n"), len(t.refusals))
	if *report != "" {
		t.writeReport(*report)
	}
	if *portmap != "" {
		os.WriteFile(*portmap, []byte("| GDScript | Go |\n|---|---|\n"+strings.Join(t.portmap, "\n")+"\n"), 0o644)
	}
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

func funcKey(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	return recvName(fd.Recv.List[0].Type) + "." + fd.Name.Name
}

func recvName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.StarExpr:
		return recvName(x.X)
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return recvName(x.X)
	}
	return "?"
}

// ---- the translator ----

type refusal struct{ kind, where, what string }

type tr struct {
	fset      *token.FileSet
	info      *types.Info
	pkg       *types.Package
	b         strings.Builder
	refusals  []refusal
	counts    map[string]int // construct class -> times met
	written   map[types.Object]bool
	structs   map[*types.Named]bool
	ptrWrites map[*types.Func]map[types.Type]bool
	consts    []string // hoisted float constants
	portmap   []string
	constSeen map[uint64]string
	// per function
	fn      *funcCtx
	instSub map[*types.TypeParam]types.Type
}

type funcCtx struct {
	names    map[types.Object]string // locals, renamed where GDScript needs it
	used     map[string]int
	named    []string // named results
	post     []string // the enclosing three-clause loops' post statements, innermost last
	inSwitch int
	tmp      int
	writes   map[types.Object]bool // locals the function writes (fields, elements, pointer methods, address taken)
	body     *ast.BlockStmt        // the function's body
	ptrWrite map[types.Type]bool   // struct types the function writes through a pointer
}

// GDScript's keywords and the global functions the output calls: a Go name equal to one is renamed.
var reserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`and or not in is as self signal func static const var enum class class_name extends
		match when pass break continue return while for if elif else await yield preload assert breakpoint true false
		null void PI TAU INF NAN super trait namespace tool export onready abs absf absi min max mini maxi minf maxf exp
		log pow sin cos tan asin acos atan floor ceil floorf ceilf sign range len print str int float bool String
		Array Dictionary Callable Object is_nan is_inf typeof sqrt round fmod posmod clamp lerp S`) {
		reserved[w] = true
	}
}

func (t *tr) pos(n ast.Node) string {
	p := t.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
}

func (t *tr) refuse(n ast.Node, kind, what string) string {
	t.refusals = append(t.refusals, refusal{kind, t.pos(n), what})
	t.counts["refused: "+kind]++
	return fmt.Sprintf("S.refused(%q)", kind+" at "+t.pos(n))
}

func (t *tr) met(class string) { t.counts[class]++ }

func (t *tr) w(indent int, s string) {
	for i, l := range strings.Split(s, "\n") {
		if i == 0 || l != "" {
			t.b.WriteString(strings.Repeat("\t", indent) + l + "\n")
		}
	}
}

// ---- types ----

func (t *tr) under(ty types.Type) types.Type {
	if tp, ok := ty.(*types.TypeParam); ok && t.instSub != nil {
		if s, ok := t.instSub[tp]; ok {
			ty = s
		}
	}
	return ty.Underlying()
}

func (t *tr) typeOf(e ast.Expr) types.Type {
	ty := t.info.TypeOf(e)
	if tp, ok := ty.(*types.TypeParam); ok && t.instSub != nil {
		if s, ok := t.instSub[tp]; ok {
			return s
		}
	}
	return ty
}

func basicKind(ty types.Type) types.BasicKind {
	if b, ok := ty.Underlying().(*types.Basic); ok {
		return b.Kind()
	}
	return types.Invalid
}

func (t *tr) kind(ty types.Type) types.BasicKind {
	if ty == nil {
		return types.Invalid
	}
	if b, ok := t.under(ty).(*types.Basic); ok {
		return b.Kind()
	}
	return types.Invalid
}

func isStruct(ty types.Type) bool {
	_, ok := ty.Underlying().(*types.Struct)
	return ok
}

func isArray(ty types.Type) bool {
	_, ok := ty.Underlying().(*types.Array)
	return ok
}

func structName(ty types.Type) string {
	if n, ok := ty.(*types.Named); ok {
		return n.Obj().Name()
	}
	return ""
}

// gdType: the GDScript type of a Go type, "" where none fits.
func (t *tr) gdType(ty types.Type) string {
	switch u := t.under(ty).(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "bool"
		case u.Info()&types.IsInteger != 0:
			return "int"
		case u.Info()&types.IsFloat != 0:
			return "float"
		case u.Info()&types.IsString != 0:
			return "String"
		}
	case *types.Struct:
		if n := structName(ty); n != "" {
			return n
		}
	case *types.Pointer:
		if isStruct(u.Elem()) {
			return structName(u.Elem())
		}
	case *types.Array:
		return arrayGD(u)
	case *types.Slice:
		return "Array"
	case *types.Map:
		return "Dictionary"
	case *types.Signature:
		return "Callable"
	}
	return ""
}

func arrayGD(a *types.Array) string {
	switch basicKind(a.Elem()) {
	case types.Float32:
		return "PackedFloat32Array"
	case types.Float64:
		return "PackedFloat64Array"
	case types.Int32:
		return "PackedInt32Array"
	case types.Int, types.Int64, types.Int16, types.Int8, types.Uint8, types.Uint16, types.Uint32, types.Uint, types.Uint64:
		return "PackedInt64Array"
	}
	return "Array"
}

func (t *tr) zero(ty types.Type) string {
	switch u := t.under(ty).(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "false"
		case u.Info()&types.IsInteger != 0:
			return "0"
		case u.Info()&types.IsFloat != 0:
			return "0.0"
		case u.Info()&types.IsString != 0:
			return `""`
		}
	case *types.Struct:
		return t.structName(ty) + ".new()"
	case *types.Array:
		var es []string
		for i := int64(0); i < u.Len(); i++ {
			es = append(es, t.zero(u.Elem()))
		}
		g := arrayGD(u)
		if g == "Array" {
			return "[" + strings.Join(es, ", ") + "]"
		}
		return g + "([" + strings.Join(es, ", ") + "])"
	case *types.Slice:
		return "[]"
	case *types.Map:
		return "{}"
	}
	return "null"
}

// structName names a struct type's class, giving an anonymous struct field's type a class of its own.
func (t *tr) structName(ty types.Type) string {
	if n := structName(ty); n != "" {
		return n
	}
	return "_Anon" + strconv.Itoa(int(t.anonID(ty)))
}

var anonTypes []types.Type

func (t *tr) anonID(ty types.Type) int {
	for i, a := range anonTypes {
		if types.Identical(a, ty) {
			return i
		}
	}
	anonTypes = append(anonTypes, ty)
	return len(anonTypes) - 1
}

// ---- the module ----

func (t *tr) module(decls []ast.Decl) {
	t.w(0, "extends RefCounted\n\nconst S := preload(\"res://support.gd\")\n")
	var body strings.Builder
	saved := t.b
	t.b = strings.Builder{}
	// types, constants and variables first, then functions
	for _, d := range decls {
		if g, ok := d.(*ast.GenDecl); ok {
			t.genDecl(g)
		}
	}
	for _, d := range decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			t.funcDecl(f)
		}
	}
	body.WriteString(t.b.String())
	t.b = saved
	// the anonymous struct classes met, and the hoisted constants
	for i, a := range anonTypes {
		t.classDecl("_Anon"+strconv.Itoa(i), a.(*types.Struct))
	}
	for _, c := range t.consts {
		t.w(0, c)
	}
	t.b.WriteString("\n" + body.String())
}

func (t *tr) genDecl(g *ast.GenDecl) {
	for _, s := range g.Specs {
		switch sp := s.(type) {
		case *ast.TypeSpec:
			obj := t.info.Defs[sp.Name]
			if sp.TypeParams != nil {
				t.refuse(sp, "generic type", sp.Name.Name)
				continue
			}
			if st, ok := obj.Type().Underlying().(*types.Struct); ok {
				if _, isStructLit := sp.Type.(*ast.StructType); isStructLit {
					t.classDecl(sp.Name.Name, st)
				}
			}
			// other named types (ints, slices, a struct named again) need no declaration
		case *ast.ValueSpec:
			for i, n := range sp.Names {
				obj := t.info.Defs[n]
				if n.Name == "_" {
					continue
				}
				if c, ok := obj.(*types.Const); ok {
					t.w(0, fmt.Sprintf("const %s := %s", t.global(n.Name), t.constLit(c.Val(), c.Type())))
					continue
				}
				init := t.zero(obj.Type())
				if i < len(sp.Values) {
					init = t.expr(sp.Values[i])
				}
				t.met("globals")
				gt := t.gdType(obj.Type())
				if gt != "" {
					gt = ": " + gt
				}
				t.w(0, fmt.Sprintf("static var %s%s = %s", t.global(n.Name), gt, init))
			}
		}
	}
	t.w(0, "")
}

func (t *tr) global(name string) string {
	if reserved[name] {
		return name + "_"
	}
	return name
}

func (t *tr) classDecl(name string, st *types.Struct) {
	var fields, params, sets, copies []string
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Embedded() {
			t.met("embedded structs")
			t.refusals = append(t.refusals, refusal{"embedded struct", name, f.Name()})
			t.counts["refused: embedded struct"]++
		}
		fn := t.global(f.Name())
		gt := t.gdType(f.Type())
		decl := "var " + fn
		if gt != "" {
			decl += ": " + gt
		}
		fields = append(fields, decl+" = "+t.zero(f.Type()))
		params = append(params, "p"+strconv.Itoa(i))
		sets = append(sets, fmt.Sprintf("o.%s = p%d", fn, i))
		copies = append(copies, fmt.Sprintf("o.%s = %s", fn, t.copyOf("src."+fn, f.Type())))
	}
	t.w(0, "class "+name+":")
	if len(fields) == 0 {
		t.w(1, "pass")
	}
	for _, f := range fields {
		t.w(1, f)
	}
	t.w(0, "\n")
	t.w(0, fmt.Sprintf("static func %s_new(%s) -> %s:\n\tvar o := %s.new()", name, strings.Join(params, ", "), name, name))
	for _, s := range sets {
		t.w(1, s)
	}
	t.w(1, "return o\n\n")
	t.w(0, fmt.Sprintf("static func %s_copy(src: %s) -> %s:\n\tvar o := %s.new()", name, name, name, name))
	for _, s := range copies {
		t.w(1, s)
	}
	t.w(1, "return o\n\n")
	t.w(0, fmt.Sprintf("static func %s_set(dst: %s, src: %s) -> void:", name, name, name))
	for i := 0; i < st.NumFields(); i++ {
		fn := t.global(st.Field(i).Name())
		t.w(1, fmt.Sprintf("dst.%s = %s", fn, t.copyOf("src."+fn, st.Field(i).Type())))
	}
	if st.NumFields() == 0 {
		t.w(1, "pass")
	}
	t.w(0, "\n")
}

// copyOf: an expression's value copied as Go copies it.
func (t *tr) copyOf(x string, ty types.Type) string {
	switch u := ty.Underlying().(type) {
	case *types.Struct:
		t.met("struct values copied")
		return t.structName(ty) + "_copy(" + x + ")"
	case *types.Array:
		t.met("arrays as values")
		if arrayGD(u) == "Array" && (isStruct(u.Elem()) || isArray(u.Elem())) {
			return fmt.Sprintf("%s.map(func(e): return %s)", x, t.copyOf("e", u.Elem()))
		}
		return x + ".duplicate()"
	}
	return x
}

// ---- functions ----

func (t *tr) funcDecl(fd *ast.FuncDecl) {
	obj := t.info.Defs[fd.Name].(*types.Func)
	sig := obj.Type().(*types.Signature)
	if sig.TypeParams().Len() > 0 {
		// one function per instance the package uses
		t.met("generics")
		var insts []types.Instance
		var keys []string
		for id, in := range t.info.Instances {
			if t.info.Uses[id] == obj {
				k := types.TypeString(in.Type, nil)
				dup := false
				for _, x := range keys {
					dup = dup || x == k
				}
				if !dup {
					keys = append(keys, k)
					insts = append(insts, in)
				}
			}
		}
		sort.Slice(insts, func(i, j int) bool {
			return types.TypeString(insts[i].TypeArgs.At(0), nil) < types.TypeString(insts[j].TypeArgs.At(0), nil)
		})
		for _, in := range insts {
			t.instSub = map[*types.TypeParam]types.Type{}
			for i := 0; i < sig.TypeParams().Len(); i++ {
				t.instSub[sig.TypeParams().At(i)] = in.TypeArgs.At(i)
			}
			t.funcBody(fd, sig, fd.Name.Name+"__"+instName(in.TypeArgs))
		}
		t.instSub = nil
		return
	}
	name := fd.Name.Name
	if sig.Recv() != nil {
		name = recvName(fd.Recv.List[0].Type) + "_" + fd.Name.Name
	}
	t.funcBody(fd, sig, name)
}

func instName(l *types.TypeList) string {
	var s []string
	for i := 0; i < l.Len(); i++ {
		s = append(s, types.TypeString(l.At(i), func(*types.Package) string { return "" }))
	}
	return strings.Join(s, "_")
}

func (t *tr) newFn() *funcCtx {
	return &funcCtx{names: map[types.Object]string{}, used: map[string]int{}, writes: map[types.Object]bool{},
		ptrWrite: map[types.Type]bool{}}
}

func (t *tr) funcBody(fd *ast.FuncDecl, sig *types.Signature, name string) {
	outer := t.fn
	t.fn = t.newFn()
	t.fn.body = fd.Body
	defer func() { t.fn = outer }()
	t.scanWrites(fd.Body)
	var params []string
	k := 0
	addParam := func(id *ast.Ident, ty types.Type) {
		pn := fmt.Sprintf("_p%d", k)
		k++
		if id != nil && id.Name != "_" {
			pn = t.declare(t.info.Defs[id], id.Name)
		}
		if gt := t.gdType(ty); gt != "" {
			params = append(params, pn+": "+gt)
		} else {
			params = append(params, pn)
		}
	}
	if fd.Recv != nil && len(fd.Recv.List) > 0 {
		var id *ast.Ident
		if len(fd.Recv.List[0].Names) > 0 {
			id = fd.Recv.List[0].Names[0]
		}
		addParam(id, sig.Recv().Type())
	}
	pi := 0
	for _, f := range fd.Type.Params.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for j := 0; j < n; j++ {
			var id *ast.Ident
			if len(f.Names) > 0 {
				id = f.Names[j]
			}
			ty := sig.Params().At(pi).Type()
			if sig.Variadic() && pi == sig.Params().Len()-1 {
				t.met("variadic functions")
			}
			addParam(id, ty)
			pi++
		}
	}
	ret := ""
	res := sig.Results()
	switch res.Len() {
	case 0:
		ret = " -> void"
	case 1:
		if gt := t.gdType(res.At(0).Type()); gt != "" {
			ret = " -> " + gt
		}
	default:
		t.met("multiple returns")
		ret = " -> Array"
	}
	start, end := t.fset.Position(fd.Pos()), t.fset.Position(fd.End())
	t.portmap = append(t.portmap, fmt.Sprintf("| %s | %s %s, lines %d-%d |", name, filepath.Base(start.Filename),
		funcKey(fd), start.Line, end.Line))
	t.w(0, fmt.Sprintf("# Go: %s %s\nstatic func %s(%s)%s:", filepath.Base(start.Filename), funcKey(fd), name,
		strings.Join(params, ", "), ret))
	if fd.Type.Results != nil {
		for _, f := range fd.Type.Results.List {
			for _, n := range f.Names {
				obj := t.info.Defs[n]
				vn := t.declare(obj, n.Name)
				t.fn.named = append(t.fn.named, vn)
				t.w(1, fmt.Sprintf("var %s = %s", vn, t.zero(obj.Type())))
			}
		}
	}
	n := t.b.Len()
	t.block(1, fd.Body.List)
	if t.b.Len() == n {
		t.w(1, "pass")
	}
	t.w(0, "\n")
}

// declare names a local, renaming it where GDScript would not accept it or where it would shadow another.
func (t *tr) declare(obj types.Object, name string) string {
	n := name
	if reserved[n] {
		n += "_"
	}
	if k := t.fn.used[n]; k > 0 {
		t.met("shadowed names renamed")
		n = n + "_" + strconv.Itoa(k+1)
	}
	t.fn.used[name]++
	if obj != nil {
		t.fn.names[obj] = n
	}
	return n
}

// scanWrites marks what a function writes: locals written through a field, an element, a pointer method or &, and
// the struct types it writes through a pointer.
func (t *tr) scanWrites(body ast.Node) {
	root := func(e ast.Expr) types.Object {
		for {
			switch x := e.(type) {
			case *ast.SelectorExpr:
				e = x.X
			case *ast.IndexExpr:
				e = x.X
			case *ast.ParenExpr:
				e = x.X
			case *ast.StarExpr:
				if ty := t.info.TypeOf(x.X); ty != nil {
					if p, ok := ty.Underlying().(*types.Pointer); ok {
						t.fn.ptrWrite[p.Elem()] = true
					}
				}
				return nil
			case *ast.Ident:
				return t.info.Uses[x]
			default:
				return nil
			}
		}
	}
	markLHS := func(e ast.Expr) {
		switch e.(type) {
		case *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
			if sel, ok := e.(*ast.SelectorExpr); ok {
				if ty := t.info.TypeOf(sel.X); ty != nil {
					if p, ok := ty.Underlying().(*types.Pointer); ok {
						t.fn.ptrWrite[p.Elem()] = true
					}
				}
			}
			if o := root(e); o != nil {
				t.fn.writes[o] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				markLHS(l)
				if id, ok := l.(*ast.Ident); ok && x.Tok != token.DEFINE {
					if o := t.info.Uses[id]; o != nil {
						t.fn.writes[o] = true
					}
				}
			}
		case *ast.IncDecStmt:
			markLHS(x.X)
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := root(x.X); o != nil {
					t.fn.writes[o] = true
				}
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if s, ok := t.info.Selections[sel]; ok && s.Kind() == types.MethodVal {
					if f, ok := s.Obj().(*types.Func); ok {
						if _, ptr := f.Type().(*types.Signature).Recv().Type().(*types.Pointer); ptr {
							if o := root(sel.X); o != nil {
								t.fn.writes[o] = true
							}
							t.fn.ptrWrite[derefType(t.info.TypeOf(sel.X))] = true
						}
					}
				}
			}
		}
		return true
	})
}

func derefType(ty types.Type) types.Type {
	if p, ok := ty.(*types.Pointer); ok {
		return p.Elem()
	}
	return ty
}

// ---- statements ----

func (t *tr) block(ind int, list []ast.Stmt) {
	for _, s := range list {
		t.stmt(ind, s)
	}
}

func (t *tr) stmt(ind int, s ast.Stmt) {
	switch x := s.(type) {
	case *ast.ExprStmt:
		t.w(ind, t.expr(x.X))
	case *ast.AssignStmt:
		t.assign(ind, x)
	case *ast.IncDecStmt:
		op := token.ADD
		if x.Tok == token.DEC {
			op = token.SUB
		}
		lhs := t.expr(x.X)
		t.w(ind, lhs+" = "+t.arith(op, lhs, "1", t.typeOf(x.X), x))
	case *ast.DeclStmt:
		g := x.Decl.(*ast.GenDecl)
		for _, sp := range g.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				t.w(ind, t.refuse(sp, "local type or const", ""))
				continue
			}
			for i, n := range vs.Names {
				obj := t.info.Defs[n]
				vn := t.declare(obj, n.Name)
				init := t.zero(obj.Type())
				if i < len(vs.Values) {
					init = t.valueOf(vs.Values[i], obj.Type())
				}
				t.w(ind, t.varDecl(vn, obj.Type(), init))
			}
		}
	case *ast.ReturnStmt:
		if len(x.Results) == 0 {
			switch len(t.fn.named) {
			case 0:
				t.w(ind, "return")
			case 1:
				t.w(ind, "return "+t.fn.named[0])
			default:
				t.w(ind, "return ["+strings.Join(t.fn.named, ", ")+"]")
			}
			return
		}
		var rs []string
		for _, r := range x.Results {
			rs = append(rs, t.returned(r))
		}
		if len(rs) == 1 {
			t.w(ind, "return "+rs[0])
		} else {
			t.w(ind, "return ["+strings.Join(rs, ", ")+"]")
		}
	case *ast.IfStmt:
		if x.Init != nil {
			t.stmt(ind, x.Init)
		}
		t.w(ind, "if "+t.expr(x.Cond)+":")
		t.body(ind+1, x.Body.List)
		els := x.Else
		for els != nil {
			switch e := els.(type) {
			case *ast.IfStmt:
				if e.Init != nil {
					t.w(ind, "else:")
					t.stmt(ind+1, e)
					els = nil
					continue
				}
				t.w(ind, "elif "+t.expr(e.Cond)+":")
				t.body(ind+1, e.Body.List)
				els = e.Else
			case *ast.BlockStmt:
				t.w(ind, "else:")
				t.body(ind+1, e.List)
				els = nil
			}
		}
	case *ast.ForStmt:
		if x.Init != nil {
			t.stmt(ind, x.Init)
		}
		cond := "true"
		if x.Cond != nil {
			cond = t.expr(x.Cond)
		}
		post := ""
		if x.Post != nil {
			saved := t.b
			t.b = strings.Builder{}
			t.stmt(0, x.Post)
			post = strings.TrimSpace(t.b.String())
			t.b = saved
		}
		t.fn.post = append(t.fn.post, post)
		t.w(ind, "while "+cond+":")
		t.body(ind+1, x.Body.List)
		if post != "" {
			t.w(ind+1, post)
		}
		t.fn.post = t.fn.post[:len(t.fn.post)-1]
	case *ast.RangeStmt:
		t.rangeStmt(ind, x)
	case *ast.SwitchStmt:
		t.switchStmt(ind, x)
	case *ast.BranchStmt:
		switch {
		case x.Label != nil:
			t.met("labels and goto")
			t.w(ind, t.refuse(x, "label", x.Label.Name))
		case x.Tok == token.CONTINUE:
			if p := t.fn.post[len(t.fn.post)-1]; p != "" {
				t.w(ind, p)
			}
			t.w(ind, "continue")
		case x.Tok == token.BREAK:
			if t.fn.inSwitch > 0 {
				t.w(ind, t.refuse(x, "break in a switch", ""))
			} else {
				t.w(ind, "break")
			}
		default:
			t.met("labels and goto")
			t.w(ind, t.refuse(x, x.Tok.String(), ""))
		}
	case *ast.BlockStmt:
		t.block(ind, x.List)
	case *ast.LabeledStmt:
		t.met("labels and goto")
		t.w(ind, t.refuse(x, "label", x.Label.Name))
		t.stmt(ind, x.Stmt)
	case *ast.DeferStmt:
		t.w(ind, t.refuse(x, "defer", ""))
	case *ast.GoStmt, *ast.SelectStmt, *ast.SendStmt:
		t.w(ind, t.refuse(x, "goroutines and channels", ""))
	case *ast.TypeSwitchStmt:
		t.met("interfaces")
		t.w(ind, t.refuse(x, "type switch", ""))
	case *ast.EmptyStmt:
	default:
		t.w(ind, t.refuse(s, fmt.Sprintf("statement %T", s), ""))
	}
}

func (t *tr) body(ind int, list []ast.Stmt) {
	n := t.b.Len()
	t.block(ind, list)
	if t.b.Len() == n {
		t.w(ind, "pass")
	}
}

func (t *tr) varDecl(name string, ty types.Type, init string) string {
	if gt := t.gdType(ty); gt != "" {
		return fmt.Sprintf("var %s: %s = %s", name, gt, init)
	}
	return fmt.Sprintf("var %s = %s", name, init)
}

func (t *tr) assign(ind int, x *ast.AssignStmt) {
	if len(x.Rhs) == 1 && len(x.Lhs) > 1 {
		// v, ok := m[k], or a call with several results
		switch r := x.Rhs[0].(type) {
		case *ast.IndexExpr:
			t.met("slices and maps")
			if _, ok := t.typeOf(r.X).Underlying().(*types.Map); ok {
				m, k := t.expr(r.X), t.expr(r.Index)
				t.w(ind, t.lhs(x, 0, m+".get("+k+", "+t.zero(t.typeOf(x.Lhs[0]))+")"))
				t.w(ind, t.lhs(x, 1, m+".has("+k+")"))
				return
			}
		case *ast.CallExpr:
			t.met("multiple returns")
			t.fn.tmp++
			tmp := fmt.Sprintf("_t%d", t.fn.tmp)
			t.w(ind, "var "+tmp+" = "+t.expr(r))
			for i := range x.Lhs {
				t.w(ind, t.lhs(x, i, fmt.Sprintf("%s[%d]", tmp, i)))
			}
			return
		}
		t.w(ind, t.refuse(x, "assignment form", ""))
		return
	}
	if x.Tok != token.ASSIGN && x.Tok != token.DEFINE {
		// x op= y
		op := map[token.Token]token.Token{token.ADD_ASSIGN: token.ADD, token.SUB_ASSIGN: token.SUB,
			token.MUL_ASSIGN: token.MUL, token.QUO_ASSIGN: token.QUO, token.REM_ASSIGN: token.REM,
			token.AND_ASSIGN: token.AND, token.OR_ASSIGN: token.OR, token.XOR_ASSIGN: token.XOR,
			token.SHL_ASSIGN: token.SHL, token.SHR_ASSIGN: token.SHR, token.AND_NOT_ASSIGN: token.AND_NOT}[x.Tok]
		l := t.expr(x.Lhs[0])
		t.w(ind, l+" = "+t.binary(op, x.Lhs[0], x.Rhs[0], t.typeOf(x.Lhs[0]), x))
		return
	}
	if len(x.Lhs) > 1 {
		// a, b = x, y: every right side first
		var tmps []string
		for i, r := range x.Rhs {
			t.fn.tmp++
			tmp := fmt.Sprintf("_t%d", t.fn.tmp)
			tmps = append(tmps, tmp)
			t.w(ind, "var "+tmp+" = "+t.valueOf(r, t.typeOf(x.Lhs[i])))
		}
		for i := range x.Lhs {
			t.w(ind, t.lhs(x, i, tmps[i]))
		}
		return
	}
	t.w(ind, t.lhs(x, 0, t.valueOf(x.Rhs[0], t.typeOf(x.Lhs[0]))))
}

// lhs: one target of an assignment given its value's code.
func (t *tr) lhs(x *ast.AssignStmt, i int, v string) string {
	l := x.Lhs[i]
	if id, ok := l.(*ast.Ident); ok {
		if id.Name == "_" {
			return v
		}
		if x.Tok == token.DEFINE {
			if obj := t.info.Defs[id]; obj != nil {
				return t.varDecl(t.declare(obj, id.Name), obj.Type(), v)
			}
		}
	}
	if st, ok := l.(*ast.StarExpr); ok {
		// *p = v: overwrite the struct p points at
		ty := t.typeOf(st)
		if isStruct(ty) {
			if cl, ok := x.Rhs[i].(*ast.CompositeLit); ok && len(x.Lhs) == 1 {
				// a literal: its fields written in place, every value computed first (none is made and copied)
				return t.literalInto(t.expr(st.X), cl)
			}
			return fmt.Sprintf("%s_set(%s, %s)", t.structName(ty), t.expr(st.X), v)
		}
		t.met("pointers into structs and slices")
		return t.refuse(st, "a pointer to a non-struct", "")
	}
	if ix, ok := l.(*ast.IndexExpr); ok {
		if _, isMap := t.typeOf(ix.X).Underlying().(*types.Map); isMap {
			t.met("slices and maps")
		}
	}
	return t.expr(l) + " = " + v
}

// literalInto writes a struct literal's fields into the struct dst points at.
func (t *tr) literalInto(dst string, cl *ast.CompositeLit) string {
	u := t.typeOf(cl).Underlying().(*types.Struct)
	vals := make([]string, u.NumFields())
	for i := range vals {
		vals[i] = t.zero(u.Field(i).Type())
	}
	for i, el := range cl.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			for j := 0; j < u.NumFields(); j++ {
				if u.Field(j).Name() == kv.Key.(*ast.Ident).Name {
					vals[j] = t.valueOf(kv.Value, u.Field(j).Type())
				}
			}
		} else {
			vals[i] = t.valueOf(el, u.Field(i).Type())
		}
	}
	var pre, set []string
	for i, v := range vals {
		fn := t.global(u.Field(i).Name())
		// a value that is a literal or a name needs no temporary
		if _, err := strconv.ParseFloat(v, 64); err == nil || isName(v) {
			set = append(set, fmt.Sprintf("%s.%s = %s", dst, fn, v))
			continue
		}
		t.fn.tmp++
		tmp := fmt.Sprintf("_t%d", t.fn.tmp)
		pre = append(pre, "var "+tmp+" = "+v)
		set = append(set, fmt.Sprintf("%s.%s = %s", dst, fn, tmp))
	}
	return strings.Join(append(pre, set...), "\n")
}

func isName(s string) bool {
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return s != ""
}

// valueOf: a value assigned or passed where Go copies it.
func (t *tr) valueOf(e ast.Expr, to types.Type) string {
	s := t.convertTo(e, to)
	ty := t.typeOf(e)
	if (isStruct(ty) || isArray(ty)) && addressable(e) {
		return t.copyOf(s, ty)
	}
	return s
}

func (t *tr) returned(e ast.Expr) string {
	ty := t.typeOf(e)
	if (isStruct(ty) || isArray(ty)) && addressable(e) {
		if id, ok := e.(*ast.Ident); ok {
			if _, isVar := t.info.Uses[id].(*types.Var); isVar && t.info.Uses[id].Parent() != t.pkg.Scope() {
				return t.expr(e) // a local dies here: no copy can be told apart
			}
		}
		return t.copyOf(t.expr(e), ty)
	}
	return t.expr(e)
}

func addressable(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		return true
	case *ast.ParenExpr:
		return addressable(x.X)
	}
	return false
}

func (t *tr) rangeStmt(ind int, x *ast.RangeStmt) {
	xt := t.typeOf(x.X)
	key, val := "_i", ""
	if id, ok := x.Key.(*ast.Ident); ok && id.Name != "_" {
		key = t.declare(t.info.Defs[id], id.Name)
	}
	switch u := xt.Underlying().(type) {
	case *types.Slice, *types.Array:
		var elem types.Type
		if s, ok := u.(*types.Slice); ok {
			elem = s.Elem()
		} else {
			elem = u.(*types.Array).Elem()
		}
		src := t.expr(x.X)
		if _, isArr := u.(*types.Array); isArr && x.Value != nil {
			// Go ranges over a copy of an array
			src = t.copyOf(src, xt)
		}
		t.fn.tmp++
		coll := fmt.Sprintf("_r%d", t.fn.tmp)
		t.w(ind, "var "+coll+" = "+src)
		t.fn.post = append(t.fn.post, "")
		t.w(ind, fmt.Sprintf("for %s in %s.size():", key, coll))
		if id, ok := x.Value.(*ast.Ident); ok && id.Name != "_" {
			obj := t.info.Defs[id]
			val = t.declare(obj, id.Name)
			v := coll + "[" + key + "]"
			if (isStruct(elem) || isArray(elem)) && t.fn.writes[obj] {
				v = t.copyOf(v, elem)
			}
			t.w(ind+1, t.varDecl(val, elem, v))
		}
		t.body(ind+1, x.Body.List)
		t.fn.post = t.fn.post[:len(t.fn.post)-1]
	case *types.Basic:
		t.fn.post = append(t.fn.post, "")
		t.w(ind, fmt.Sprintf("for %s in %s:", key, t.expr(x.X)))
		t.body(ind+1, x.Body.List)
		t.fn.post = t.fn.post[:len(t.fn.post)-1]
	case *types.Map:
		t.met("slices and maps")
		t.w(ind, t.refuse(x, "range over a map", "Go's order is random; GDScript's is insertion order"))
	default:
		t.w(ind, t.refuse(x, "range over "+xt.String(), ""))
	}
}

func (t *tr) switchStmt(ind int, x *ast.SwitchStmt) {
	if x.Init != nil {
		t.stmt(ind, x.Init)
	}
	tag := ""
	if x.Tag != nil {
		t.fn.tmp++
		tag = fmt.Sprintf("_sw%d", t.fn.tmp)
		t.w(ind, "var "+tag+" = "+t.expr(x.Tag))
	}
	t.fn.inSwitch++
	defer func() { t.fn.inSwitch-- }()
	first := true
	var def *ast.CaseClause
	for _, c := range x.Body.List {
		cc := c.(*ast.CaseClause)
		for _, s := range cc.Body {
			if b, ok := s.(*ast.BranchStmt); ok && b.Tok == token.FALLTHROUGH {
				t.w(ind, t.refuse(b, "fallthrough", ""))
			}
		}
		if cc.List == nil {
			def = cc
			continue
		}
		var conds []string
		for _, e := range cc.List {
			if tag != "" {
				conds = append(conds, tag+" == "+t.expr(e))
			} else {
				conds = append(conds, "("+t.expr(e)+")")
			}
		}
		kw := "elif"
		if first {
			kw = "if"
		}
		first = false
		t.w(ind, kw+" "+strings.Join(conds, " or ")+":")
		t.body(ind+1, cc.Body)
	}
	if def != nil {
		if first {
			t.block(ind, def.Body)
		} else {
			t.w(ind, "else:")
			t.body(ind+1, def.Body)
		}
	}
}

// ---- expressions ----

func (t *tr) expr(e ast.Expr) string {
	if tv, ok := t.info.Types[e]; ok && tv.Value != nil {
		// a named constant of the package keeps its name, unless it takes a float type it was not declared with
		if id, ok := e.(*ast.Ident); ok {
			if c, ok := t.info.Uses[id].(*types.Const); ok && c.Parent() == t.pkg.Scope() &&
				types.Identical(c.Type(), tv.Type) {
				return t.global(id.Name)
			}
		}
		return t.constLit(tv.Value, t.typeOf(e))
	}
	switch x := e.(type) {
	case *ast.Ident:
		return t.ident(x)
	case *ast.ParenExpr:
		return "(" + t.expr(x.X) + ")"
	case *ast.BinaryExpr:
		// parenthesised: Go and GDScript rank & | ^ << >> differently against + - * and the comparisons
		t.precedence(x)
		return "(" + t.binary(x.Op, x.X, x.Y, t.typeOf(x), x) + ")"
	case *ast.UnaryExpr:
		return t.unary(x)
	case *ast.CallExpr:
		return t.call(x)
	case *ast.SelectorExpr:
		if s, ok := t.info.Selections[x]; ok {
			switch s.Kind() {
			case types.FieldVal:
				if len(s.Index()) > 1 {
					// a field promoted from an embedded struct: the class has no such field
					t.met("embedded structs")
					return t.refuse(x, "a field of an embedded struct", x.Sel.Name)
				}
				return t.expr(x.X) + "." + t.global(x.Sel.Name)
			default:
				t.met("method values")
				return t.refuse(x, "a method value", x.Sel.Name)
			}
		}
		// a package's name
		return t.pkgSel(x)
	case *ast.IndexExpr:
		if _, isMap := t.typeOf(x.X).Underlying().(*types.Map); isMap {
			t.met("slices and maps")
			return fmt.Sprintf("%s.get(%s, %s)", t.expr(x.X), t.expr(x.Index), t.zero(t.typeOf(x)))
		}
		if _, isSlice := t.typeOf(x.X).Underlying().(*types.Slice); isSlice {
			t.met("slices and maps")
		}
		if t.kind(t.typeOf(x.X)) == types.String {
			t.met("strings")
			return t.refuse(x, "indexing a string", "Go gives a byte, GDScript a character")
		}
		return t.expr(x.X) + "[" + t.expr(x.Index) + "]"
	case *ast.StarExpr:
		return t.expr(x.X)
	case *ast.CompositeLit:
		return t.composite(x)
	case *ast.FuncLit:
		return t.funcLit(x)
	}
	return t.refuse(e, fmt.Sprintf("expression %T", e), "")
}

func (t *tr) ident(x *ast.Ident) string {
	obj := t.info.Uses[x]
	if obj == nil {
		obj = t.info.Defs[x]
	}
	switch o := obj.(type) {
	case *types.Nil:
		return "null"
	case *types.Var:
		if n, ok := t.fn.names[o]; ok {
			return n
		}
		if o.Parent() == t.pkg.Scope() {
			t.met("globals")
			return t.global(x.Name)
		}
	case *types.Const:
		return t.global(x.Name)
	case *types.Func:
		return x.Name
	}
	return t.global(x.Name)
}

func (t *tr) constLit(v constant.Value, ty types.Type) string {
	k := t.kind(ty)
	switch v.Kind() {
	case constant.Bool:
		if constant.BoolVal(v) {
			return "true"
		}
		return "false"
	case constant.String:
		return strconv.Quote(constant.StringVal(v))
	}
	if k == types.Float32 || k == types.Float64 || k == types.UntypedFloat {
		f, _ := constant.Float64Val(v)
		if k == types.Float32 {
			f = float64(float32(f))
		}
		return t.floatLit(f)
	}
	if i, ok := constant.Int64Val(constant.ToInt(v)); ok {
		return strconv.FormatInt(i, 10)
	}
	if u, ok := constant.Uint64Val(constant.ToInt(v)); ok {
		t.met("unsigned and 64-bit ints")
		return strconv.FormatInt(int64(u), 10)
	}
	f, _ := constant.Float64Val(v)
	return t.floatLit(f)
}

// floatLit writes a float64 exactly: as a literal when a short one reads back to the same bits, otherwise as a
// module variable made from its bits.
func (t *tr) floatLit(f float64) string {
	if math.IsInf(f, 1) {
		return "INF"
	}
	if math.IsInf(f, -1) {
		return "-INF"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1<<53 && !(f == 0 && math.Signbit(f)) {
		return strconv.FormatFloat(f, 'f', 1, 64)
	}
	if s := strconv.FormatFloat(f, 'g', -1, 64); len(s) <= 8 && !strings.ContainsAny(s, "e") {
		return s
	}
	if t.constSeen == nil {
		t.constSeen = map[uint64]string{}
	}
	b := math.Float64bits(f)
	if n, ok := t.constSeen[b]; ok {
		return n
	}
	n := fmt.Sprintf("_K%d", len(t.consts))
	t.constSeen[b] = n
	t.consts = append(t.consts, fmt.Sprintf("static var %s := S.f64_from_bits(%d) # %s", n, int64(b),
		strconv.FormatFloat(f, 'g', -1, 64)))
	return n
}

// wrap: an integer result brought back into its Go type's range.
func (t *tr) wrap(code string, k types.BasicKind) string {
	switch k {
	case types.Int32:
		return "S.i32(" + code + ")"
	case types.Uint32:
		return "(" + code + ") & 0xFFFFFFFF"
	case types.Int16:
		return "S.i16(" + code + ")"
	case types.Uint16:
		return "(" + code + ") & 0xFFFF"
	case types.Int8:
		return "S.i8(" + code + ")"
	case types.Uint8:
		return "(" + code + ") & 0xFF"
	case types.Uint, types.Uint64, types.Uintptr:
		t.met("unsigned and 64-bit ints")
	}
	return code
}

func (t *tr) arith(op token.Token, a, b string, ty types.Type, n ast.Node) string {
	k := t.kind(ty)
	gop := map[token.Token]string{token.ADD: "+", token.SUB: "-", token.MUL: "*", token.QUO: "/", token.REM: "%",
		token.AND: "&", token.OR: "|", token.XOR: "^"}[op]
	switch {
	case k == types.String && op == token.ADD:
		return a + " + " + b
	case k == types.Float32:
		if op == token.REM {
			return t.refuse(n, "float32 %", "")
		}
		return "S.f32(" + a + " " + gop + " " + b + ")"
	case k == types.Float64 || k == types.UntypedFloat:
		return a + " " + gop + " " + b
	case op == token.AND_NOT:
		return t.wrap(a+" & ~("+b+")", k)
	case op == token.AND || op == token.OR || op == token.XOR:
		return "(" + a + " " + gop + " " + b + ")"
	case op == token.QUO:
		// Go's integer division truncates toward zero, as GDScript's does
		return t.wrap(a+" / "+b, k)
	}
	return t.wrap(a+" "+gop+" "+b, k)
}

func (t *tr) binary(op token.Token, xe, ye ast.Expr, ty types.Type, n ast.Node) string {
	switch op {
	case token.LAND:
		return t.expr(xe) + " and " + t.expr(ye)
	case token.LOR:
		return t.expr(xe) + " or " + t.expr(ye)
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		xt := t.typeOf(xe)
		if isStruct(xt) || isArray(xt) {
			return t.refuse(n, "comparing structs or arrays", "")
		}
		return t.expr(xe) + " " + op.String() + " " + t.expr(ye)
	case token.SHL, token.SHR:
		k := t.kind(ty)
		x, y := t.expr(xe), t.expr(ye)
		width := map[types.BasicKind]int{types.Int32: 32, types.Uint32: 32, types.Int: 64, types.Int64: 64,
			types.Uint: 64, types.Uint64: 64, types.Int16: 16, types.Uint16: 16, types.Int8: 8, types.Uint8: 8}[k]
		if width == 0 {
			return t.refuse(n, "shift of "+ty.String(), "")
		}
		if width == 64 && k != types.Int && k != types.Int64 {
			t.met("unsigned and 64-bit ints")
		}
		cv := t.info.Types[ye].Value
		signed := k == types.Int32 || k == types.Int || k == types.Int64 || k == types.Int16 || k == types.Int8
		if cv != nil {
			c, _ := constant.Int64Val(cv)
			if int(c) < width {
				if op == token.SHL {
					return t.wrap(x+" << "+strconv.Itoa(int(c)), k)
				}
				if signed || width == 64 {
					if !signed {
						return fmt.Sprintf("S.lsr64(%s, %d)", x, c)
					}
					return "(" + x + " >> " + strconv.Itoa(int(c)) + ")"
				}
				return "(" + x + " >> " + strconv.Itoa(int(c)) + ")"
			}
		}
		// a variable count: past the width, Go gives 0 (or the sign)
		if op == token.SHL {
			return t.wrap(fmt.Sprintf("S.shl(%s, %s, %d)", x, y, width), k)
		}
		if signed {
			return fmt.Sprintf("S.shr(%s, %s, %d)", x, y, width)
		}
		if width == 64 {
			return fmt.Sprintf("S.lsr64(%s, %s)", x, y)
		}
		return fmt.Sprintf("S.shr(%s, %s, %d)", x, y, width)
	}
	return t.arith(op, t.expr(xe), t.expr(ye), ty, n)
}

func (t *tr) unary(x *ast.UnaryExpr) string {
	ty := t.typeOf(x)
	switch x.Op {
	case token.NOT:
		return "not " + t.expr(x.X)
	case token.SUB:
		k := t.kind(ty)
		if k == types.Float32 || k == types.Float64 {
			return "-" + t.expr(x.X)
		}
		return t.wrap("-"+t.expr(x.X), k)
	case token.XOR:
		return t.wrap("~"+t.expr(x.X), t.kind(ty))
	case token.AND:
		// &v: a struct is already a reference
		if isStruct(t.typeOf(x.X)) {
			return t.expr(x.X)
		}
		t.met("pointers into structs and slices")
		return t.refuse(x, "a pointer to a non-struct", "")
	case token.ADD:
		return t.expr(x.X)
	}
	return t.refuse(x, "unary "+x.Op.String(), "")
}

// convertTo: an expression's value in a context of another type (an untyped constant takes its type).
func (t *tr) convertTo(e ast.Expr, to types.Type) string {
	return t.expr(e)
}

func (t *tr) conversion(x *ast.CallExpr, to types.Type) string {
	from := t.typeOf(x.Args[0])
	a := t.expr(x.Args[0])
	if tv, ok := t.info.Types[x]; ok && tv.Value != nil {
		return t.constLit(tv.Value, to)
	}
	tk, fk := t.kind(to), t.kind(from)
	isF := func(k types.BasicKind) bool {
		return k == types.Float32 || k == types.Float64 || k == types.UntypedFloat
	}
	isI := func(k types.BasicKind) bool {
		switch k {
		case types.Int, types.Int8, types.Int16, types.Int32, types.Int64, types.Uint, types.Uint8, types.Uint16,
			types.Uint32, types.Uint64, types.Uintptr, types.UntypedInt, types.UntypedRune:
			return true
		}
		return false
	}
	switch {
	case tk == types.Float32 && fk == types.Float32:
		return a
	case tk == types.Float32 && (fk == types.Float64 || fk == types.UntypedFloat):
		return "S.f32(" + a + ")"
	case tk == types.Float32 && isI(fk):
		if fk == types.Int || fk == types.Int64 || fk == types.Uint || fk == types.Uint64 {
			t.met("unsigned and 64-bit ints")
		}
		return "S.f32(float(" + a + "))"
	case tk == types.Float64 && isF(fk):
		return a
	case tk == types.Float64 && isI(fk):
		return "float(" + a + ")"
	case isI(tk) && isF(fk):
		switch tk {
		case types.Int32:
			return "S.i32_of(" + a + ")"
		case types.Int, types.Int64:
			return "S.i64_of(" + a + ")"
		}
		t.met("unsigned and 64-bit ints")
		return t.refuse(x, "float to "+to.String(), "")
	case isI(tk) && isI(fk):
		if tk == types.Uint || tk == types.Uint64 || fk == types.Uint64 {
			t.met("unsigned and 64-bit ints")
		}
		return t.wrap(a, tk)
	}
	// the same underlying type, a named type, an interface
	if _, ok := to.Underlying().(*types.Interface); ok {
		t.met("interfaces")
		return a
	}
	if !types.Identical(to.Underlying(), from.Underlying()) {
		// string(i), []byte(s), []rune(s) and the like change the representation
		t.met("strings")
		return t.refuse(x, "conversion from "+from.String()+" to "+to.String(), "")
	}
	return a
}

func (t *tr) call(x *ast.CallExpr) string {
	// a conversion
	if tv, ok := t.info.Types[x.Fun]; ok && tv.IsType() {
		return t.conversion(x, tv.Type)
	}
	if id, ok := x.Fun.(*ast.Ident); ok {
		if b, ok := t.info.Uses[id].(*types.Builtin); ok {
			return t.builtin(x, b.Name())
		}
	}
	if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
		if s, ok := t.info.Selections[sel]; ok && s.Kind() == types.MethodVal {
			return t.methodCall(x, sel, s)
		}
		if _, ok := t.info.Uses[sel.Sel].(*types.Func); ok && t.info.Selections[sel] == nil {
			if pk, ok := sel.X.(*ast.Ident); ok {
				if _, isPkg := t.info.Uses[pk].(*types.PkgName); isPkg {
					return t.pkgCall(x, pk.Name, sel.Sel.Name)
				}
			}
		}
	}
	fty := t.typeOf(x.Fun)
	sig, _ := fty.Underlying().(*types.Signature)
	args := t.args(x, sig, nil)
	switch f := x.Fun.(type) {
	case *ast.Ident:
		if fn, ok := t.info.Uses[f].(*types.Func); ok {
			name := f.Name
			if in, ok := t.info.Instances[f]; ok {
				// IKEMEN GO's Min and Max of two ints are Godot's mini and maxi (not of floats: minf and maxf
				// treat NaN otherwise than the Go loop)
				if (f.Name == "Min" || f.Name == "Max") && len(x.Args) == 2 && !x.Ellipsis.IsValid() &&
					t.under(in.TypeArgs.At(0)).(*types.Basic).Info()&types.IsInteger != 0 {
					t.met("IKEMEN GO helpers mapped to Godot's")
					return strings.ToLower(f.Name) + "i(" + t.expr(x.Args[0]) + ", " + t.expr(x.Args[1]) + ")"
				}
				name += "__" + instName(in.TypeArgs)
			}
			_ = fn
			return name + "(" + strings.Join(args, ", ") + ")"
		}
		// a function value: a parameter or a local
		t.met("closures")
		return t.expr(f) + ".call(" + strings.Join(args, ", ") + ")"
	case *ast.IndexExpr:
		if id, ok := f.X.(*ast.Ident); ok {
			if in, ok := t.info.Instances[id]; ok {
				return id.Name + "__" + instName(in.TypeArgs) + "(" + strings.Join(args, ", ") + ")"
			}
		}
	}
	t.met("closures")
	return "(" + t.expr(x.Fun) + ").call(" + strings.Join(args, ", ") + ")"
}

// args: the call's arguments, copied where Go copies them and the callee could tell.
func (t *tr) args(x *ast.CallExpr, sig *types.Signature, callee *types.Func) []string {
	var out []string
	if sig == nil {
		for _, a := range x.Args {
			out = append(out, t.expr(a))
		}
		return out
	}
	params := sig.Params()
	variadic := sig.Variadic() && !x.Ellipsis.IsValid()
	var varargs []string
	for i, a := range x.Args {
		var pt types.Type
		if variadic && i >= params.Len()-1 {
			pt = params.At(params.Len() - 1).Type().(*types.Slice).Elem()
		} else if i < params.Len() {
			pt = params.At(i).Type()
		}
		s := t.expr(a)
		at := t.typeOf(a)
		if (isStruct(at) || isArray(at)) && addressable(a) && !t.calleeSafe(callee, i, at) {
			s = t.copyOf(s, at)
		}
		_ = pt
		if variadic && i >= params.Len()-1 {
			varargs = append(varargs, s)
		} else {
			out = append(out, s)
		}
	}
	if variadic {
		out = append(out, "["+strings.Join(varargs, ", ")+"]")
	}
	return out
}

// calleeSafe: whether a by-value struct argument can be shared with the callee: it never writes the parameter and
// writes no value of the type through a pointer (where the caller's value could be reached).
func (t *tr) calleeSafe(callee *types.Func, i int, ty types.Type) bool {
	if callee == nil {
		return false
	}
	fd := t.declOf(callee)
	if fd == nil {
		return false
	}
	saved := t.fn
	t.fn = t.newFn()
	t.scanWrites(fd.Body)
	ptrWrite := t.fn.ptrWrite[ty]
	var obj types.Object
	k := 0
	for _, f := range fd.Type.Params.List {
		for _, n := range f.Names {
			if k == i {
				obj = t.info.Defs[n]
			}
			k++
		}
	}
	written := obj != nil && t.fn.writes[obj]
	t.fn = saved
	return !written && !ptrWrite
}

func (t *tr) declOf(f *types.Func) *ast.FuncDecl { return declCache[f] }

// declCache: every function declaration of the package, by its object.
var declCache = map[*types.Func]*ast.FuncDecl{}

func (t *tr) methodCall(x *ast.CallExpr, sel *ast.SelectorExpr, s *types.Selection) string {
	f := s.Obj().(*types.Func)
	sig := f.Type().(*types.Signature)
	recvT := sig.Recv().Type()
	if len(s.Index()) > 1 {
		t.met("embedded structs")
		return t.refuse(x, "a method of an embedded struct", sel.Sel.Name)
	}
	_, ptrRecv := recvT.(*types.Pointer)
	named := derefType(recvT)
	if _, isIface := named.Underlying().(*types.Interface); isIface {
		t.met("interfaces")
		return t.refuse(x, "an interface method call", sel.Sel.Name)
	}
	recv := t.expr(sel.X)
	xt := t.typeOf(sel.X)
	if !ptrRecv && (isStruct(xt) || isArray(xt)) && addressable(sel.X) {
		// received by value: copied if the method writes it
		if fd := declCache[f]; fd != nil {
			saved := t.fn
			t.fn = t.newFn()
			t.scanWrites(fd.Body)
			w := false
			if fd.Recv != nil && len(fd.Recv.List[0].Names) > 0 {
				w = t.fn.writes[t.info.Defs[fd.Recv.List[0].Names[0]]]
			}
			t.fn = saved
			if w {
				recv = t.copyOf(recv, xt)
			}
		}
	}
	name := structName(named)
	if name == "" {
		name = "?"
	}
	args := append([]string{recv}, t.args(x, sig, f)...)
	return name + "_" + sel.Sel.Name + "(" + strings.Join(args, ", ") + ")"
}

func (t *tr) builtin(x *ast.CallExpr, name string) string {
	switch name {
	case "len":
		if t.kind(t.typeOf(x.Args[0])) == types.String {
			return t.refuse(x, "len of a string", "bytes, not characters")
		}
		return t.expr(x.Args[0]) + ".size()"
	case "panic":
		return "S.go_panic(" + t.expr(x.Args[0]) + ")"
	case "append", "make", "copy", "delete", "cap", "new":
		t.met("slices and maps")
		return t.refuse(x, "builtin "+name, "")
	case "min", "max":
		var as []string
		for _, a := range x.Args {
			as = append(as, t.expr(a))
		}
		return name + "(" + strings.Join(as, ", ") + ")"
	}
	return t.refuse(x, "builtin "+name, "")
}

// math's functions: Godot's where they give Go's results, S's where they do not.
// Only the ones the harness runs: any other is refused until a case shows Godot's gives Go's results.
var mathFuncs = map[string]string{"IsNaN": "is_nan", "Abs": "absf", "Pow": "pow", "Exp": "exp", "Log": "log",
	"Tan": "tan", "Atan": "atan", "Floor": "floor", "Ceil": "ceil", "Sin": "S.go_sin", "Cos": "S.go_cos",
	"Asin": "S.go_asin", "Acos": "S.go_acos"}

func (t *tr) pkgCall(x *ast.CallExpr, pkg, name string) string {
	var args []string
	for _, a := range x.Args {
		args = append(args, t.expr(a))
	}
	if pkg == "math" {
		switch name {
		case "NaN":
			return "S.GO_NAN"
		case "IsInf":
			if v := t.info.Types[x.Args[1]].Value; v != nil {
				if s, _ := constant.Int64Val(v); s == 0 {
					return "is_inf(" + args[0] + ")"
				}
			}
		case "Float64bits":
			return "S.f64_bits(" + args[0] + ")"
		case "Float64frombits":
			return "S.f64_from_bits(" + args[0] + ")"
		case "Float32bits":
			return "S.f32_bits(" + args[0] + ")"
		}
		if g, ok := mathFuncs[name]; ok {
			return g + "(" + strings.Join(args, ", ") + ")"
		}
	}
	return t.refuse(x, "package function "+pkg+"."+name, "")
}

func (t *tr) pkgSel(x *ast.SelectorExpr) string {
	if pk, ok := x.X.(*ast.Ident); ok && pk.Name == "math" {
		switch x.Sel.Name {
		case "Pi":
			return t.floatLit(math.Pi)
		case "MaxInt32":
			return "2147483647"
		}
	}
	return t.refuse(x, "package name "+t.expr(x.X)+"."+x.Sel.Name, "")
}

func (t *tr) composite(x *ast.CompositeLit) string {
	ty := t.typeOf(x)
	switch u := ty.Underlying().(type) {
	case *types.Struct:
		vals := make([]string, u.NumFields())
		for i := range vals {
			vals[i] = t.zero(u.Field(i).Type())
		}
		for i, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				name := kv.Key.(*ast.Ident).Name
				for j := 0; j < u.NumFields(); j++ {
					if u.Field(j).Name() == name {
						vals[j] = t.valueOf(kv.Value, u.Field(j).Type())
					}
				}
			} else {
				vals[i] = t.valueOf(el, u.Field(i).Type())
			}
		}
		return t.structName(ty) + "_new(" + strings.Join(vals, ", ") + ")"
	case *types.Array:
		vals := make([]string, u.Len())
		for i := range vals {
			vals[i] = t.zero(u.Elem())
		}
		for i, el := range x.Elts {
			if _, ok := el.(*ast.KeyValueExpr); ok {
				return t.refuse(x, "an indexed array literal", "")
			}
			vals[i] = t.elemLit(el, u.Elem())
		}
		g := arrayGD(u)
		if g == "Array" {
			return "[" + strings.Join(vals, ", ") + "]"
		}
		return g + "([" + strings.Join(vals, ", ") + "])"
	case *types.Slice:
		t.met("slices and maps")
		var vals []string
		for _, el := range x.Elts {
			vals = append(vals, t.elemLit(el, u.Elem()))
		}
		return "[" + strings.Join(vals, ", ") + "]"
	case *types.Map:
		t.met("slices and maps")
		var vals []string
		for _, el := range x.Elts {
			kv := el.(*ast.KeyValueExpr)
			vals = append(vals, t.expr(kv.Key)+": "+t.elemLit(kv.Value, u.Elem()))
		}
		return "{" + strings.Join(vals, ", ") + "}"
	}
	return t.refuse(x, "a literal of "+ty.String(), "")
}

// elemLit: an element of a literal, whose type may be left out ({...} for a struct).
func (t *tr) elemLit(el ast.Expr, ty types.Type) string {
	if cl, ok := el.(*ast.CompositeLit); ok && cl.Type == nil {
		return t.composite(cl)
	}
	return t.valueOf(el, ty)
}

func (t *tr) funcLit(x *ast.FuncLit) string {
	t.met("closures")
	sig := t.typeOf(x).(*types.Signature)
	// a closure that assigns to a variable of the function around it would need Go's sharing: refused
	inner := map[types.Object]bool{}
	ast.Inspect(x.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o := t.info.Defs[id]; o != nil {
				inner[o] = true
			}
		}
		return true
	})
	for _, f := range x.Type.Params.List {
		for _, n := range f.Names {
			inner[t.info.Defs[n]] = true
		}
	}
	bad := ""
	ast.Inspect(x.Body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && as.Tok != token.DEFINE {
			for _, l := range as.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					if o := t.info.Uses[id]; o != nil && !inner[o] && o.Parent() != t.pkg.Scope() {
						bad = id.Name
					}
				}
			}
		}
		return true
	})
	if bad != "" {
		return t.refuse(x, "a closure assigning to "+bad, "GDScript's lambdas capture by value")
	}
	// a closure reading a local the function around it assigns again: GDScript's lambda would see the old value
	if stale := t.staleCapture(x, inner); stale != "" {
		return t.refuse(x, "a closure reading "+stale+", which is assigned again", "GDScript's lambdas capture by value")
	}
	var params []string
	for _, f := range x.Type.Params.List {
		for _, n := range f.Names {
			pn := t.declare(t.info.Defs[n], n.Name)
			if gt := t.gdType(t.info.TypeOf(f.Type)); gt != "" {
				pn += ": " + gt
			}
			params = append(params, pn)
		}
	}
	ret := ""
	if sig.Results().Len() == 1 {
		if gt := t.gdType(sig.Results().At(0).Type()); gt != "" {
			ret = " -> " + gt
		}
	}
	saved := t.b
	t.b = strings.Builder{}
	savedPost := t.fn.post
	t.fn.post = nil
	t.body(1, x.Body.List)
	t.fn.post = savedPost
	body := t.b.String()
	t.b = saved
	return "func(" + strings.Join(params, ", ") + ")" + ret + ":\n" + body
}

// ---- the report ----

func (t *tr) writeReport(path string) {
	var b strings.Builder
	b.WriteString("| Construct | Met |\n|---|---|\n")
	var ks []string
	for k := range t.counts {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Fprintf(&b, "| %s | %d |\n", k, t.counts[k])
	}
	b.WriteString("\n| Refused | Where | Note |\n|---|---|---|\n")
	for _, r := range t.refusals {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.kind, r.where, r.what)
	}
	os.WriteFile(path, []byte(b.String()), 0o644)
}

// Go's and GDScript's ranks of the binary operators, higher binding tighter.
var goRank = map[token.Token]int{token.MUL: 5, token.QUO: 5, token.REM: 5, token.SHL: 5, token.SHR: 5, token.AND: 5,
	token.AND_NOT: 5, token.ADD: 4, token.SUB: 4, token.OR: 4, token.XOR: 4, token.EQL: 3, token.NEQ: 3, token.LSS: 3,
	token.LEQ: 3, token.GTR: 3, token.GEQ: 3, token.LAND: 2, token.LOR: 1}
var gdRank = map[token.Token]int{token.MUL: 10, token.QUO: 10, token.REM: 10, token.ADD: 9, token.SUB: 9, token.SHL: 8,
	token.SHR: 8, token.AND: 7, token.AND_NOT: 7, token.XOR: 6, token.OR: 5, token.EQL: 4, token.NEQ: 4, token.LSS: 4,
	token.LEQ: 4, token.GTR: 4, token.GEQ: 4, token.LAND: 2, token.LOR: 1}

// precedence counts an operand Go groups one way and GDScript, written without the parentheses, would group another.
func (t *tr) precedence(x *ast.BinaryExpr) {
	for i, side := range []ast.Expr{x.X, x.Y} {
		c, ok := side.(*ast.BinaryExpr)
		if !ok {
			continue
		}
		// Go made c a subtree: GDScript keeps it one only if it ranks c above x (or equal, on the left)
		gd := gdRank[c.Op] > gdRank[x.Op] || (gdRank[c.Op] == gdRank[x.Op] && i == 0)
		if !gd {
			t.met("operator precedence differs (parenthesised)")
		}
	}
}

// staleCapture names a local the closure reads that the enclosing function assigns other than where it declares it.
func (t *tr) staleCapture(x *ast.FuncLit, inner map[types.Object]bool) string {
	read := map[types.Object]bool{}
	ast.Inspect(x.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o, ok := t.info.Uses[id].(*types.Var); ok && !inner[o] && o.Parent() != t.pkg.Scope() && !o.IsField() {
				read[o] = true
			}
		}
		return true
	})
	if t.fn == nil || t.fn.body == nil {
		return ""
	}
	// the loops around the closure: an assignment anywhere in one can come after the closure is made
	var loops []ast.Node
	var path []ast.Node
	ast.Inspect(t.fn.body, func(n ast.Node) bool {
		if n == nil {
			path = path[:len(path)-1]
			return true
		}
		if n == x {
			for _, p := range path {
				switch p.(type) {
				case *ast.ForStmt, *ast.RangeStmt:
					loops = append(loops, p)
				}
			}
		}
		path = append(path, n)
		return true
	})
	inLoop := func(n ast.Node) bool {
		for _, l := range loops {
			if n.Pos() >= l.Pos() && n.End() <= l.End() {
				return true
			}
		}
		return false
	}
	name := ""
	ast.Inspect(t.fn.body, func(n ast.Node) bool {
		if n == x {
			return false // the closure's own body
		}
		var ids []*ast.Ident
		switch a := n.(type) {
		case *ast.AssignStmt:
			if a.Tok == token.DEFINE {
				return true
			}
			for _, l := range a.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					ids = append(ids, id)
				}
			}
		case *ast.IncDecStmt:
			if id, ok := a.X.(*ast.Ident); ok {
				ids = append(ids, id)
			}
		}
		for _, id := range ids {
			// assigned after the closure is made, or in a loop around it: the lambda would keep the old value
			if read[t.info.Uses[id]] && (n.Pos() > x.End() || inLoop(n)) {
				name = id.Name
			}
		}
		return true
	})
	return name
}
