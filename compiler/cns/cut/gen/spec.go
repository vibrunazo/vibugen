package main

// spec.go reads, from IKEMEN GO's source, the tables of Milestone 0 step 3c:
//   - each trigger token, with its keyword argument, and the opcodes its case in expValue emits;
//   - the type of the value each opcode pushes, where the interpreter's code says it literally;
//   - each state controller: its compile function and Run type, its parameters in the order they are stored, and
//     what its Run function does with each one.
// The scope table also reads the controller, parameter and trigger names in MUGEN 1.1's documentation (names only).

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type source struct {
	dir    string // IKEMEN GO's src folder
	fset   *token.FileSet
	files  map[string]*ast.File // base name -> file
	base   map[string]string    // a type declared from another (type posAdd posSet) -> that type
	params map[string]bool      // the parameter constants: <controller type>_<name>
}

// index reads bytecode.go's type declarations and its parameter constants.
func (s *source) index() {
	s.base, s.params = map[string]string{}, map[string]bool{}
	types := map[string]bool{}
	var consts []string
	for _, d := range s.files["bytecode.go"].Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			switch sp := sp.(type) {
			case *ast.TypeSpec:
				types[sp.Name.Name] = true
				if id, ok := sp.Type.(*ast.Ident); ok {
					s.base[sp.Name.Name] = id.Name
				}
			case *ast.ValueSpec:
				if gd.Tok == token.CONST {
					for _, n := range sp.Names {
						if strings.HasSuffix(n.Name, "_last") && len(sp.Values) > 0 {
							continue // the end of a range of ids, not a parameter (main.go)
						}
						consts = append(consts, n.Name)
					}
				}
			}
		}
	}
	for _, c := range consts {
		if i := strings.Index(c, "_"); i > 0 && types[c[:i]] {
			s.params[c] = true
		}
	}
}

// typeMethod finds a method of the type or of the type it is declared from.
func (s *source) typeMethod(t, name string) *ast.FuncDecl {
	for t != "" {
		if fd := s.method(t, name); fd != nil {
			return fd
		}
		t = s.base[t]
	}
	return nil
}

func (s *source) pos(n ast.Node) string {
	p := s.fset.Position(n.Pos())
	return filepath.Base(p.Filename) + ":" + strconv.Itoa(p.Line)
}

func (s *source) text(n ast.Node) string {
	var b bytes.Buffer
	printer.Fprint(&b, s.fset, n)
	return strings.Join(strings.Fields(b.String()), " ")
}

// method finds func (x *recv) name or func (x recv) name in any file.
func (s *source) method(recv, name string) *ast.FuncDecl {
	for _, f := range s.files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name.Name != name || len(fd.Recv.List) != 1 {
				continue
			}
			t := fd.Recv.List[0].Type
			if st, ok := t.(*ast.StarExpr); ok {
				t = st.X
			}
			if id, ok := t.(*ast.Ident); ok && id.Name == recv {
				return fd
			}
		}
	}
	return nil
}

func isOp(name string) bool { return strings.HasPrefix(name, "OC_") && !strings.HasSuffix(name, "_") }

func isCToken(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "token" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "c"
}

func strLits(list []ast.Expr) []string {
	var out []string
	for _, e := range list {
		if bl, ok := e.(*ast.BasicLit); ok && bl.Kind == token.STRING {
			if v, err := strconv.Unquote(bl.Value); err == nil {
				out = append(out, v)
			}
		}
	}
	return out
}

// ---- trigger tokens ----

type trigUse struct {
	Token string   `json:"token"`
	Arg   string   `json:"arg,omitempty"`
	Ops   []string `json:"ops"`
	Line  string   `json:"line"`
}

// readTokens walks expValue's switch on c.token. Opcodes inside a nested switch on c.token belong to the token with
// that keyword argument; the others to the token itself. A call to one of expValue's own closures counts the
// closure's opcodes.
func readTokens(s *source) []trigUse {
	fn := s.method("CharCompiler", "expValue")
	closures := map[string]*ast.FuncLit{}
	var top *ast.SwitchStmt
	for _, st := range fn.Body.List {
		if as, ok := st.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok {
				if fl, ok := as.Rhs[0].(*ast.FuncLit); ok {
					closures[id.Name] = fl
				}
			}
		}
		if sw, ok := st.(*ast.SwitchStmt); ok && top == nil && isCToken(sw.Tag) {
			top = sw
		}
	}
	collect := func(n ast.Node, into map[string]bool) {
		var visit func(n ast.Node)
		visit = func(n ast.Node) {
			ast.Inspect(n, func(x ast.Node) bool {
				switch x := x.(type) {
				case *ast.Ident:
					if isOp(x.Name) {
						into[x.Name] = true
					}
				case *ast.CallExpr:
					if id, ok := x.Fun.(*ast.Ident); ok && closures[id.Name] != nil {
						visit(closures[id.Name].Body)
					}
				}
				return true
			})
		}
		visit(n)
	}
	var out []trigUse
	for _, cl := range top.Body.List {
		cc := cl.(*ast.CaseClause)
		toks := strLits(cc.List)
		own := map[string]bool{}
		args := map[string]map[string]bool{}
		argLine := map[string]string{}
		mine := map[string]bool{}
		for _, t := range toks {
			mine[t] = true
		}
		perTok := map[string]map[string]bool{}  // a nested switch on the case's own tokens: which of them it was
		dropTok := map[string]map[string]bool{} // opcodes a token's own branch overrides (opc = OC_ex_selfcommand)
		addTok := func(m map[string]map[string]bool, t string) map[string]bool {
			if m[t] == nil {
				m[t] = map[string]bool{}
			}
			return m[t]
		}
		// the variables that hold the token (trname := c.token), and those that hold an opcode (opc := OC_command)
		tokVars := map[string]bool{}
		opVars := map[string]string{}
		for _, st := range cc.Body {
			ast.Inspect(st, func(x ast.Node) bool {
				if as, ok := x.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
					if id, ok := as.Lhs[0].(*ast.Ident); ok {
						if isCToken(as.Rhs[0]) {
							tokVars[id.Name] = true
						}
						if r, ok := as.Rhs[0].(*ast.Ident); ok && isOp(r.Name) && as.Tok == token.DEFINE {
							opVars[id.Name] = r.Name
						}
					}
				}
				return true
			})
		}
		for _, st := range cc.Body {
			ast.Inspect(st, func(x ast.Node) bool {
				// if c.token == "selfcommand" { ... } else { ... }: the branch is that token's alone, the else the others'
				if ifs, ok := x.(*ast.IfStmt); ok {
					if lit := tokenEq(ifs.Cond, tokVars); lit != "" && mine[lit] {
						collect(ifs.Body, addTok(perTok, lit))
						ast.Inspect(ifs.Body, func(y ast.Node) bool {
							if as, ok := y.(*ast.AssignStmt); ok && as.Tok == token.ASSIGN && len(as.Lhs) == 1 {
								if id, ok := as.Lhs[0].(*ast.Ident); ok && opVars[id.Name] != "" {
									addTok(dropTok, lit)[opVars[id.Name]] = true
								}
							}
							return true
						})
						if ifs.Else != nil {
							for _, t := range toks {
								if t != lit {
									collect(ifs.Else, addTok(perTok, t))
								}
							}
						}
						return false
					}
				}
				sw, ok := x.(*ast.SwitchStmt)
				// a nested switch on the token, or on a name read from it (stagevar's svname), with text cases
				if ok && sw.Tag != nil && (isCToken(sw.Tag) || hasTextCases(sw)) {
					dispatch := true
					for _, cl2 := range sw.Body.List {
						for _, a := range strLits(cl2.(*ast.CaseClause).List) {
							dispatch = dispatch && mine[a]
						}
					}
					for _, cl2 := range sw.Body.List {
						cc2 := cl2.(*ast.CaseClause)
						names := strLits(cc2.List)
						if len(names) == 0 {
							// default: an error, or the token's own fallback (const's lookup by name)
							for _, b := range cc2.Body {
								collect(b, own)
							}
							continue
						}
						if dispatch {
							for _, a := range names {
								for _, b := range cc2.Body {
									collect(b, addTok(perTok, a))
									// opc = OC_const_p5name: the case's own opcode replaces the default
									ast.Inspect(b, func(y ast.Node) bool {
										if as, ok := y.(*ast.AssignStmt); ok && as.Tok == token.ASSIGN && len(as.Lhs) == 1 {
											if id, ok := as.Lhs[0].(*ast.Ident); ok && opVars[id.Name] != "" {
												addTok(dropTok, a)[opVars[id.Name]] = true
											}
										}
										return true
									})
								}
							}
							continue
						}
						for _, a := range names {
							if args[a] == nil {
								args[a] = map[string]bool{}
								argLine[a] = s.pos(cc2)
							}
							for _, b := range cc2.Body {
								collect(b, args[a])
							}
						}
					}
					return false
				}
				if id, ok := x.(*ast.Ident); ok && isOp(id.Name) {
					own[id.Name] = true
				}
				if c, ok := x.(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok && closures[id.Name] != nil {
						collect(closures[id.Name].Body, own)
					}
				}
				return true
			})
		}
		for _, t := range toks {
			ops := map[string]bool{}
			for o := range own {
				ops[o] = true
			}
			for o := range perTok[t] {
				ops[o] = true
			}
			for o := range dropTok[t] {
				delete(ops, o)
			}
			out = append(out, trigUse{Token: t, Ops: keys(ops), Line: s.pos(cc)})
			var as []string
			for a := range args {
				as = append(as, a)
			}
			sort.Strings(as)
			for _, a := range as {
				out = append(out, trigUse{Token: t, Arg: a, Ops: keys(args[a]), Line: argLine[a]})
			}
		}
	}
	return out
}

// tokenEq gives the text of a condition c.token == "text", or v == "text" for a variable that holds the token.
func tokenEq(e ast.Expr, vars map[string]bool) string {
	be, ok := e.(*ast.BinaryExpr)
	if !ok || be.Op != token.EQL {
		return ""
	}
	if id, ok := be.X.(*ast.Ident); !isCToken(be.X) && !(ok && vars[id.Name]) {
		return ""
	}
	if t := strLits([]ast.Expr{be.Y}); len(t) == 1 {
		return t[0]
	}
	return ""
}

func hasTextCases(sw *ast.SwitchStmt) bool {
	for _, cl := range sw.Body.List {
		if len(strLits(cl.(*ast.CaseClause).List)) > 0 {
			return true
		}
	}
	return false
}

func keys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---- result types ----

// readPushTypes reads each opcode's case in the interpreter: the types of what it pushes, where the code names the
// type (PushI, PushF, PushB, or Push of BytecodeInt, BytecodeFloat, BytecodeBool, BytecodeUndefined), "?" for a push of
// anything else, and "top" for a case that changes the value on top of the stack in place.
func readPushTypes(s *source) map[string][]string {
	fams := map[string]bool{"run": true, "run_st": true, "run_const": true, "run_ex": true, "run_ex2": true, "run_ex3": true}
	out := map[string][]string{}
	for _, d := range s.files["bytecode.go"].Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || !fams[fd.Name.Name] {
			continue
		}
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			sw, ok := x.(*ast.SwitchStmt)
			if !ok {
				return true
			}
			if id, ok := sw.Tag.(*ast.Ident); !ok || id.Name != "opc" {
				return true
			}
			var pending []string
			for _, cl := range sw.Body.List {
				cc := cl.(*ast.CaseClause)
				var names []string
				for _, e := range cc.List {
					if id, ok := e.(*ast.Ident); ok {
						names = append(names, id.Name)
					}
				}
				kinds := map[string]bool{}
				for _, st := range cc.Body {
					ast.Inspect(st, func(y ast.Node) bool {
						if _, ok := y.(*ast.FuncLit); ok {
							return false
						}
						// *sys.bcStack.Top() = <value>
						if as, ok := y.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 &&
							s.text(as.Lhs[0]) == "*sys.bcStack.Top()" {
							for _, k := range s.exprKinds(as.Rhs[0]) {
								kinds[k] = true
							}
						}
						c, ok := y.(*ast.CallExpr)
						if !ok {
							return true
						}
						sel, ok := c.Fun.(*ast.SelectorExpr)
						if !ok {
							return true
						}
						recv := s.text(sel.X)
						switch {
						case recv == "sys.bcStack":
							switch sel.Sel.Name {
							case "PushI", "PushI64":
								kinds["int"] = true
							case "PushF":
								kinds["float"] = true
							case "PushB":
								kinds["bool"] = true
							case "Push":
								for _, k := range s.exprKinds(c.Args[0]) {
									kinds[k] = true
								}
							case "Top":
							}
						case strings.HasSuffix(recv, "sys.bcStack.Top()") || recv == "v1" || recv == "v":
							switch sel.Sel.Name {
							case "SetI", "SetI64":
								kinds["int"] = true
							case "SetF":
								kinds["float"] = true
							case "SetB":
								kinds["bool"] = true
							}
						case recv == "be":
							for _, a := range c.Args {
								if strings.Contains(s.text(a), "sys.bcStack.Top()") {
									kinds["top"] = true
								}
							}
						}
						return true
					})
				}
				falls := false
				if n := len(cc.Body); n > 0 {
					if b, ok := cc.Body[n-1].(*ast.BranchStmt); ok && b.Tok == token.FALLTHROUGH {
						falls = true
					}
				}
				if falls {
					pending = append(pending, names...)
					continue
				}
				names = append(pending, names...)
				pending = nil
				for _, n := range names {
					out[n] = keys(kinds)
				}
			}
			return false
		})
	}
	return out
}

// exprKinds types a value pushed on the stack: a BytecodeInt (and the like) call, or a call to a function whose return
// statements are such calls, followed through returned calls up to three levels. A method call prefers Char's method.
func (s *source) exprKinds(e ast.Expr) []string { return s.exprKindsAt(e, 0) }

func (s *source) exprKindsAt(e ast.Expr, depth int) []string {
	if k := valueKind(e); k != "?" {
		return []string{k}
	}
	call, ok := e.(*ast.CallExpr)
	if !ok || depth > 3 {
		return []string{"?"}
	}
	var fd *ast.FuncDecl
	switch f := call.Fun.(type) {
	case *ast.SelectorExpr:
		fd = s.method("Char", f.Sel.Name)
		if fd == nil {
			fd = s.uniqueFunc(f.Sel.Name)
		}
	case *ast.Ident:
		fd = s.uniqueFunc(f.Name)
	}
	if fd == nil || fd.Body == nil {
		return []string{"?"}
	}
	kinds := map[string]bool{}
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		if _, ok := x.(*ast.FuncLit); ok {
			return false
		}
		if r, ok := x.(*ast.ReturnStmt); ok {
			for _, v := range r.Results {
				for _, k := range s.exprKindsAt(v, depth+1) {
					kinds[k] = true
				}
			}
		}
		return true
	})
	if len(kinds) == 0 {
		return []string{"?"}
	}
	return keys(kinds)
}

// uniqueFunc finds the one function or method with this name, or nothing if there are none or several.
func (s *source) uniqueFunc(name string) *ast.FuncDecl {
	var found []*ast.FuncDecl
	for _, f := range s.files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name && fd.Body != nil {
				found = append(found, fd)
			}
		}
	}
	if len(found) != 1 {
		return nil
	}
	return found[0]
}

func valueKind(e ast.Expr) string {
	if c, ok := e.(*ast.CallExpr); ok {
		if id, ok := c.Fun.(*ast.Ident); ok {
			switch id.Name {
			case "BytecodeInt", "BytecodeInt64":
				return "int"
			case "BytecodeFloat":
				return "float"
			case "BytecodeBool":
				return "bool"
			case "BytecodeUndefined":
				return "undefined"
			}
		}
	}
	return "?"
}
