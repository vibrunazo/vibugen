package main

import (
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// ---- state controllers ----

type runUse struct {
	Line string   `json:"line,omitempty"` // the case in the Run function
	Sets []string `json:"sets,omitempty"` // what the case assigns, other than its own locals
	// What the Run function has when the parameter is absent:
	//   "preamble"        a variable the Run function sets before its loop (Default: its initial value)
	//   "reset"           a field of a struct a call before the loop resets (Default: the call)
	//   "made"            a field of a struct a call before the loop makes (Default: the call)
	//   "not applied"     the case acts on the entity, or on nothing the Run function reads later
	//   "before the loop" the parameter is read before the loop (a redirect)
	//   "unresolved"      the generator cannot follow it: read the case
	DefaultKind string `json:"default_kind"`
	Default     string `json:"default,omitempty"`
	Conditional bool   `json:"conditional,omitempty"` // the case evaluates the parameter only under a condition
}

type ctrlParam struct {
	Name        string   `json:"name"`            // the key in the source; "" for a value the compiler adds itself
	IDs         []string `json:"ids"`             // the parameter constants it is stored under
	Type        string   `json:"type,omitempty"`  // the value type it is compiled to
	Count       int      `json:"count,omitempty"` // how many values
	Required    bool     `json:"required,omitempty"`
	Via         string   `json:"via"`               // paramValue, stateParam, or "compiler" for a value the compiler adds
	Parsers     []string `json:"parsers,omitempty"` // the functions a stateParam's reader calls
	Compile     string   `json:"compile"`           // where it is compiled
	CompileCond bool     `json:"compile_conditional,omitempty"`
	Run         *runUse  `json:"run,omitempty"`
	Flags       []string `json:"flags,omitempty"` // the flag tables its reader uses (flag_tables in the JSON)
	Also        []string `json:"also,omitempty"`  // keys its reader reads as well, whose values it stores with its own (trans: alpha)
}

type ctrl struct {
	Key       string             `json:"key"`                   // the name IKEMEN GO's compiler looks up, lower case
	Compile   string             `json:"compile"`               // the compile function and its line
	Type      string             `json:"type"`                  // the Run type
	Run       string             `json:"run"`                   // the Run function's line
	Reads     []string           `json:"reads,omitempty"`       // keys the compile function reads from the section without storing them under their own name
	PreLoop   []string           `json:"pre_loop,omitempty"`    // parameters the Run function reads before its loop
	Before    []string           `json:"before_loop,omitempty"` // calls before the loop that reset or make what the cases set
	Params    []ctrlParam        `json:"params"`
	Unmatched []string           `json:"run_cases_without_a_parameter,omitempty"`
	readers   map[int][]ast.Node // parameter index -> its reader and the closures it calls, for the flag tables
	envs      map[int]map[string]string
}

func readControllers(s *source) []ctrl {
	// c.scmap = map[string]scFunc{"name": c.method, ...}
	scmap := map[string]string{}
	var order []string
	ast.Inspect(s.files["compiler.go"], func(x ast.Node) bool {
		as, ok := x.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || s.text(as.Lhs[0]) != "c.scmap" {
			return true
		}
		for _, el := range as.Rhs[0].(*ast.CompositeLit).Elts {
			kv := el.(*ast.KeyValueExpr)
			k := strLits([]ast.Expr{kv.Key})[0]
			scmap[k] = kv.Value.(*ast.SelectorExpr).Sel.Name
			order = append(order, k)
		}
		return false
	})
	var out []ctrl
	for _, key := range order {
		fd := s.method("CharCompiler", scmap[key])
		c := ctrl{Key: key, Compile: scmap[key] + " " + s.pos(fd)}
		// ret, err := (*T)(sc), c.stateSec(...)
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			if call, ok := x.(*ast.CallExpr); ok && c.Type == "" {
				if p, ok := call.Fun.(*ast.ParenExpr); ok {
					if st, ok := p.X.(*ast.StarExpr); ok {
						if id, ok := st.X.(*ast.Ident); ok {
							c.Type = id.Name
						}
					}
				}
			}
			return true
		})
		w := newWalker(s)
		w.stmts(fd.Body.List, map[string]ast.Expr{}, false)
		c.Params = w.params
		c.readers, c.envs = w.readers, w.envs
		for k := range w.reads {
			found := false
			for _, p := range c.Params {
				found = found || p.Name == k
			}
			if !found {
				c.Reads = append(c.Reads, k)
			}
		}
		sort.Strings(c.Reads)
		readRun(s, &c)
		out = append(out, c)
	}
	// the [Statedef] section, compiled like a controller (its type, movetype and physics set the state's fields)
	fd := s.method("CharCompiler", "stateDef")
	c := ctrl{Key: "statedef", Compile: "stateDef " + s.pos(fd), Type: "stateDef"}
	w := newWalker(s)
	w.stmts(fd.Body.List, map[string]ast.Expr{}, false)
	c.Params, c.readers, c.envs = w.params, w.readers, w.envs
	readRun(s, &c)
	out = append(out, c)
	return out
}

type walker struct {
	s       *source
	params  []ctrlParam
	reads   map[string]bool           // keys looked up in the section: is["alpha"], or a stateParam inside another's reader
	locals  map[string]*ast.FuncLit   // a compile function's own closures (AssertSpecial's flag reader): run when called
	readers map[int][]ast.Node        // parameter index -> the function that reads its text, and the closures it calls
	envs    map[int]map[string]string // parameter index -> what a helper's parameters are bound to where it reads
	depth   int
}

func newWalker(s *source) *walker {
	return &walker{s: s, reads: map[string]bool{}, locals: map[string]*ast.FuncLit{}, readers: map[int][]ast.Node{},
		envs: map[int]map[string]string{}}
}

// expand gives a reader and the bodies of the compile function's closures it calls (one level).
func (w *walker) expand(reader ast.Node, env map[string]ast.Expr) []ast.Node {
	nodes := []ast.Node{reader}
	seen := map[*ast.FuncLit]bool{}
	ast.Inspect(reader, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok {
				fl := w.locals[id.Name]
				if fl == nil {
					fl, _ = env[id.Name].(*ast.FuncLit)
				}
				if fl != nil && !seen[fl] {
					seen[fl] = true
					nodes = append(nodes, fl)
				}
			}
		}
		return true
	})
	return nodes
}

func inspectAll(nodes []ast.Node, f func(ast.Node) bool) {
	for _, n := range nodes {
		ast.Inspect(n, f)
	}
}

func (w *walker) stmts(list []ast.Stmt, env map[string]ast.Expr, cond bool) {
	for _, st := range list {
		w.stmt(st, env, cond)
	}
}

func (w *walker) stmt(st ast.Stmt, env map[string]ast.Expr, cond bool) {
	switch st := st.(type) {
	case *ast.IfStmt:
		if st.Init != nil {
			w.stmt(st.Init, env, cond)
		}
		w.expr(st.Cond, env, cond)
		w.stmts(st.Body.List, env, true)
		if st.Else != nil {
			w.stmt(st.Else, env, true)
		}
	case *ast.BlockStmt:
		w.stmts(st.List, env, cond)
	case *ast.SwitchStmt:
		if st.Init != nil {
			w.stmt(st.Init, env, cond)
		}
		if st.Tag != nil {
			w.expr(st.Tag, env, cond)
		}
		for _, cl := range st.Body.List {
			w.stmts(cl.(*ast.CaseClause).Body, env, true)
		}
	case *ast.ForStmt:
		w.stmts(st.Body.List, env, true)
	case *ast.RangeStmt:
		w.stmts(st.Body.List, env, true)
	case *ast.AssignStmt:
		// a closure the compile function defines runs where it is called, not where it is defined
		if len(st.Lhs) == 1 && len(st.Rhs) == 1 {
			if id, ok := st.Lhs[0].(*ast.Ident); ok {
				if fl, ok := st.Rhs[0].(*ast.FuncLit); ok {
					w.locals[id.Name] = fl
					return
				}
			}
		}
		w.expr(st, env, cond)
	default:
		w.expr(st, env, cond)
	}
}

func (w *walker) expr(n ast.Node, env map[string]ast.Expr, cond bool) {
	if n == nil {
		return
	}
	ast.Inspect(n, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.IndexExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Name == "is" {
				if k := w.str(x.Index, env); !strings.HasPrefix(k, "?") {
					w.reads[k] = true
				}
			}
		case *ast.FuncLit:
			// a function handed to stateSec or a helper: its statements run in order
			w.stmts(x.Body.List, env, cond)
			return false
		case *ast.CallExpr:
			return !w.call(x, env, cond)
		}
		return true
	})
}

func (w *walker) str(e ast.Expr, env map[string]ast.Expr) string {
	switch e := e.(type) {
	case *ast.BasicLit:
		if v, err := strconv.Unquote(e.Value); err == nil {
			return v
		}
	case *ast.Ident:
		if v, ok := env[e.Name]; ok {
			return w.str(v, nil)
		}
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return w.str(e.X, env) + w.str(e.Y, env)
		}
	}
	return "?" + w.s.text(e)
}

func (w *walker) id(e ast.Expr, env map[string]ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		if v, ok := env[id.Name]; ok {
			return w.id(v, nil)
		}
	}
	return w.s.text(e)
}

// call handles one call in a compile function; it says whether it took the call (and its arguments) in hand.
func (w *walker) call(x *ast.CallExpr, env map[string]ast.Expr, cond bool) bool {
	if id, ok := x.Fun.(*ast.Ident); ok {
		// a function handed to a helper, or one of the compile function's own closures, called here: read it in place
		if fl, ok := env[id.Name].(*ast.FuncLit); ok {
			w.stmts(fl.Body.List, env, cond)
			return true
		}
		if fl, ok := w.locals[id.Name]; ok {
			w.stmts(fl.Body.List, env, cond)
			return true
		}
	}
	sel, ok := x.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, name := w.s.text(sel.X), sel.Sel.Name
	at := w.s.pos(x)
	switch {
	case recv == "c" && name == "stateSec" && len(x.Args) == 2:
		// stateSec runs its function, then warns of the keys nothing read
		w.expr(x.Args[1], env, cond)
		return true
	case recv == "c" && name == "paramValue" && len(x.Args) == 7:
		n, _ := strconv.Atoi(w.s.text(x.Args[5]))
		w.params = append(w.params, ctrlParam{Name: w.str(x.Args[2], env), IDs: []string{w.id(x.Args[3], env)},
			Type: w.s.text(x.Args[4]), Count: n, Required: w.s.text(x.Args[6]) == "true", Via: "paramValue",
			Compile: at, CompileCond: cond})
		return true
	case recv == "c" && name == "stateParam" && len(x.Args) == 4:
		p := ctrlParam{Name: w.str(x.Args[1], env), Required: w.s.text(x.Args[2]) == "true", Via: "stateParam",
			Compile: at, CompileCond: cond}
		// the reader: a function literal, or a closure of the compile function's (or one handed to a helper)
		var reader ast.Node = x.Args[3]
		if id, ok := x.Args[3].(*ast.Ident); ok {
			if fl, ok := w.locals[id.Name]; ok {
				reader = fl
			} else if fl, ok := env[id.Name].(*ast.FuncLit); ok {
				reader = fl
			}
		}
		nodes := w.expand(reader, env)
		w.readers[len(w.params)] = nodes
		bound := map[string]string{}
		for k := range env {
			bound[k] = w.id(env[k], nil)
		}
		w.envs[len(w.params)] = bound
		parsers := map[string]bool{}
		inspectAll(nodes, func(y ast.Node) bool {
			c, ok := y.(*ast.CallExpr)
			if !ok {
				return true
			}
			s2, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			r2 := w.s.text(s2.X)
			switch {
			case r2 == "c" && s2.Sel.Name == "scAdd" && len(c.Args) >= 5:
				p.Type = w.s.text(c.Args[3])
				p.Count, _ = strconv.Atoi(w.s.text(c.Args[4]))
			case r2 == "sc" && s2.Sel.Name == "add":
			case r2 == "c" || r2 == "sc" || r2 == "strings":
				parsers[r2+"."+s2.Sel.Name] = true
			}
			return true
		})
		// the constants it stores under, wherever the reader names them (a local helper takes them as arguments)
		seen := map[string]bool{}
		inspectAll(nodes, func(y ast.Node) bool {
			if id, ok := y.(*ast.Ident); ok {
				n := w.id(id, env)
				if w.s.params[n] && !seen[n] {
					seen[n] = true
					p.IDs = append(p.IDs, n)
				}
			}
			return true
		})
		p.Parsers = keys(parsers)
		w.params = append(w.params, p)
		// keys its reader looks up as well (trans reads alpha)
		inspectAll(nodes, func(y ast.Node) bool {
			switch y := y.(type) {
			case *ast.CallExpr:
				if s2, ok := y.Fun.(*ast.SelectorExpr); ok && w.s.text(s2.X) == "c" && len(y.Args) >= 2 &&
					(s2.Sel.Name == "stateParam" || s2.Sel.Name == "paramValue") {
					a := y.Args[1]
					if s2.Sel.Name == "paramValue" {
						a = y.Args[2]
					}
					if k := w.str(a, env); !strings.HasPrefix(k, "?") {
						w.reads[k] = true
						if k != w.params[len(w.params)-1].Name && !contains(w.params[len(w.params)-1].Also, k) {
							w.params[len(w.params)-1].Also = append(w.params[len(w.params)-1].Also, k)
						}
					}
				}
			case *ast.IndexExpr:
				if id, ok := y.X.(*ast.Ident); ok && id.Name == "is" {
					if k := w.str(y.Index, env); !strings.HasPrefix(k, "?") {
						w.reads[k] = true
						if k != w.params[len(w.params)-1].Name && !contains(w.params[len(w.params)-1].Also, k) {
							w.params[len(w.params)-1].Also = append(w.params[len(w.params)-1].Also, k)
						}
					}
				}
			}
			return true
		})
		return true
	case recv == "c" && name == "scAdd" && len(x.Args) >= 2:
		w.params = append(w.params, ctrlParam{IDs: []string{w.id(x.Args[1], env)}, Via: "compiler", Compile: at, CompileCond: cond})
		return true
	case recv == "sc" && name == "add" && len(x.Args) >= 1:
		w.params = append(w.params, ctrlParam{IDs: []string{w.id(x.Args[0], env)}, Via: "compiler", Compile: at, CompileCond: cond})
		return true
	case recv == "c" && w.depth < 6:
		// a helper of the compiler that is handed the section: read it in place
		takesSection := false
		for _, a := range x.Args {
			if id, ok := a.(*ast.Ident); ok && id.Name == "is" {
				takesSection = true
			}
		}
		fd := w.s.method("CharCompiler", name)
		if !takesSection || fd == nil {
			return false
		}
		env2 := map[string]ast.Expr{}
		i := 0
		for _, f := range fd.Type.Params.List {
			for _, n := range f.Names {
				if i < len(x.Args) {
					a := x.Args[i]
					if id, ok := a.(*ast.Ident); ok {
						if v, ok := env[id.Name]; ok {
							a = v
						}
					}
					env2[n.Name] = a
				}
				i++
			}
		}
		before := len(w.params)
		w.depth++
		w.stmts(fd.Body.List, env2, cond)
		w.depth--
		for k := before; k < len(w.params); k++ {
			if w.params[k].Via != "compiler" {
				w.params[k].Via += " in " + name
			}
		}
		return true
	}
	return false
}

// readRun reads the controller's Run function: what it reads before its loop over the parameters, and for each
// parameter's case what it assigns and what a parameter that is absent leaves.
func readRun(s *source, c *ctrl) {
	fd := s.typeMethod(c.Type, "Run")
	if fd == nil {
		c.Run = "none found"
		return
	}
	c.Run = s.pos(fd)
	// the loop over the parameters is in Run, or in a method of the controller Run calls (hitBy.runSub)
	run0 := fd
	if !hasParamLoop(s, fd) {
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			if call, ok := x.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && s.text(sel.X) == "sc" {
					if m := s.typeMethod(c.Type, sel.Sel.Name); m != nil && hasParamLoop(s, m) {
						fd = m
						c.Run += " (its loop in " + sel.Sel.Name + " " + s.pos(m) + ")"
						return false
					}
				}
			}
			return true
		})
	}
	var loop *ast.CallExpr
	var clauses []boundCase
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		call, ok := x.(*ast.CallExpr)
		if !ok || loop != nil {
			return loop == nil
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "run" || !strings.HasPrefix(s.text(sel.X), "StateControllerBase(") || len(call.Args) != 2 {
			return true
		}
		loop = call
		if fl, ok := call.Args[1].(*ast.FuncLit); ok {
			clauses = paramCases(s, c.Type, fl.Body, "paramID", nil, 0)
		}
		return false
	})
	if loop == nil || len(clauses) == 0 {
		c.Run += " (no loop over the parameters found)"
		return
	}
	ids := map[string]bool{}
	for _, p := range c.Params {
		for _, id := range p.IDs {
			ids[id] = true
		}
	}
	// the preamble: top-level statements before the loop
	pre := map[string]string{}
	preLoop := map[string]bool{}
	resets := map[string]string{} // receiver -> the call that resets it
	fields := map[string]string{} // a field the preamble sets -> its value, with the condition if there is one
	for _, st := range fd.Body.List {
		if st.Pos() <= loop.Pos() && loop.End() <= st.End() {
			break
		}
		switch st := st.(type) {
		case *ast.IfStmt:
			// a field set before the loop under a condition (a mugenversion rule, for most)
			cond := s.text(st.Cond)
			for _, b := range st.Body.List {
				if as, ok := b.(*ast.AssignStmt); ok && as.Tok == token.ASSIGN && len(as.Lhs) == len(as.Rhs) {
					for i, l := range as.Lhs {
						if strings.ContainsAny(s.text(l), ".[") {
							fields[s.text(l)] = s.text(as.Rhs[i]) + " if " + cond
						}
					}
				}
			}
		case *ast.ExprStmt:
			if call, ok := st.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					n := strings.ToLower(sel.Sel.Name)
					if strings.Contains(n, "reset") || strings.Contains(n, "clear") || strings.HasPrefix(n, "init") {
						resets[s.text(sel.X)] = s.text(call)
						c.Before = append(c.Before, s.text(call))
					}
				}
			}
		case *ast.DeclStmt:
			for _, sp := range st.Decl.(*ast.GenDecl).Specs {
				if vs, ok := sp.(*ast.ValueSpec); ok {
					for i, n := range vs.Names {
						v := "zero value"
						if i < len(vs.Values) {
							v = s.text(vs.Values[i])
						}
						pre[n.Name] = v
					}
				}
			}
		case *ast.AssignStmt:
			if st.Tok == token.ASSIGN && len(st.Lhs) == len(st.Rhs) {
				for i, l := range st.Lhs {
					if strings.ContainsAny(s.text(l), ".[") {
						fields[s.text(l)] = s.text(st.Rhs[i])
					}
				}
			}
			if st.Tok == token.DEFINE {
				for i, l := range st.Lhs {
					if id, ok := l.(*ast.Ident); ok && i < len(st.Rhs) {
						pre[id.Name] = s.text(st.Rhs[i])
					} else if ok && len(st.Rhs) == 1 {
						pre[id.Name] = s.text(st.Rhs[0]) + " (one of its results)"
					}
					if id, ok := l.(*ast.Ident); ok && isMaker(pre[id.Name]) {
						c.Before = append(c.Before, id.Name+" := "+pre[id.Name])
					}
				}
			}
		}
		ast.Inspect(st, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && ids[id.Name] {
				preLoop[id.Name] = true
			}
			return true
		})
	}
	if run0 != fd {
		// what Run reads before it calls the method with the loop
		ast.Inspect(run0.Body, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && ids[id.Name] {
				preLoop[id.Name] = true
			}
			return true
		})
	}
	c.PreLoop = keys(preLoop)
	cases := map[string]*runUse{}
	for _, bc := range clauses {
		cc := bc.cc
		u := &runUse{Line: s.pos(cc)}
		locals := map[string]bool{}
		sets := map[string]bool{}
		for _, st := range cc.Body {
			ast.Inspect(st, func(x ast.Node) bool {
				switch x := x.(type) {
				case *ast.AssignStmt:
					for _, l := range x.Lhs {
						if id, ok := l.(*ast.Ident); ok && x.Tok == token.DEFINE {
							locals[id.Name] = true
							continue
						}
						if id, ok := l.(*ast.Ident); ok && id.Name == "_" {
							continue
						}
						t := l
						if ix, ok := l.(*ast.IndexExpr); ok {
							t = ix.X
						}
						sets[s.text(t)] = true
					}
				case *ast.IncDecStmt:
					sets[s.text(x.X)] = true
				}
				return true
			})
		}
		for k := range sets {
			if locals[k] || locals[rootOf(k)] {
				delete(sets, k)
			}
		}
		u.Sets = keys(sets)
		u.Conditional = evalUnderCondition(cc)
		kinds := map[string][]string{}
		for _, k := range u.Sets {
			kind, text := classifySet(k, bc.env, pre, resets, fields)
			kinds[kind] = append(kinds[kind], text)
		}
		switch {
		case len(u.Sets) == 0 || (len(kinds) == 1 && kinds["kept"] != nil):
			u.DefaultKind = "not applied"
		case len(kinds) == 1 && kinds["preamble"] != nil:
			u.DefaultKind, u.Default = "preamble", strings.Join(kinds["preamble"], "; ")
		case len(kinds) == 1 && kinds["reset"] != nil:
			u.DefaultKind, u.Default = "reset", strings.Join(uniq(kinds["reset"]), "; ")
		case len(kinds) == 1 && kinds["made"] != nil:
			u.DefaultKind, u.Default = "made", strings.Join(uniq(kinds["made"]), "; ")
		default:
			u.DefaultKind = "unresolved"
		}
		for _, e := range cc.List {
			if _, ok := cases[s.text(e)]; !ok {
				cases[s.text(e)] = u
			}
		}
	}
	used := map[string]bool{}
	for i := range c.Params {
		for _, id := range c.Params[i].IDs {
			if u, ok := cases[id]; ok {
				c.Params[i].Run = u
				used[id] = true
				break
			}
		}
		if c.Params[i].Run == nil {
			for _, id := range c.Params[i].IDs {
				if preLoop[id] {
					c.Params[i].Run = &runUse{DefaultKind: "before the loop"}
				}
			}
		}
	}
	for id := range cases {
		if !used[id] {
			c.Unmatched = append(c.Unmatched, id)
		}
	}
	sort.Strings(c.Unmatched)
}

// hasParamLoop says whether a function runs StateControllerBase(sc).run over the parameters.
func hasParamLoop(s *source, fd *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		if call, ok := x.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "run" &&
				strings.HasPrefix(s.text(sel.X), "StateControllerBase(") {
				found = true
			}
		}
		return !found
	})
	return found
}

type boundCase struct {
	cc  *ast.CaseClause
	env map[string]string // a method's parameter -> what the Run function handed it
}

// paramCases collects the case clauses of every switch on the parameter id in body, and in the methods body hands
// the id to (hitDef's runSub, palFX's runSub, ...), in the order they are met, with what each method was handed.
func paramCases(s *source, typ string, body ast.Node, param string, env map[string]string, depth int) []boundCase {
	var out []boundCase
	ast.Inspect(body, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.SwitchStmt:
			if id, ok := x.Tag.(*ast.Ident); ok && id.Name == param {
				for _, cl := range x.Body.List {
					out = append(out, boundCase{cl.(*ast.CaseClause), env})
				}
			}
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || depth > 3 {
				return true
			}
			pos := -1
			for i, a := range x.Args {
				if id, ok := a.(*ast.Ident); ok && id.Name == param {
					pos = i
				}
			}
			if pos < 0 {
				return true
			}
			// sc.runSub(...) or palFX(sc).runSub(...)
			t := typ
			if conv, ok := sel.X.(*ast.CallExpr); ok {
				if id, ok := conv.Fun.(*ast.Ident); ok {
					t = id.Name
				}
			} else if id, ok := sel.X.(*ast.Ident); !ok || id.Name != "sc" {
				return true
			}
			fd := s.typeMethod(t, sel.Sel.Name)
			if fd == nil {
				return true
			}
			env2 := map[string]string{}
			name := ""
			i := 0
			for _, f := range fd.Type.Params.List {
				for _, n := range f.Names {
					if i < len(x.Args) {
						env2[n.Name] = bind(s.text(x.Args[i]), env)
					}
					if i == pos {
						name = n.Name
					}
					i++
				}
			}
			if name != "" {
				out = append(out, paramCases(s, t, fd.Body, name, env2, depth+1)...)
			}
		}
		return true
	})
	return out
}

// bind rewrites a path through the names a method was handed: "hd.attr" with hd = &crun.hitdef is "crun.hitdef.attr".
func bind(path string, env map[string]string) string {
	r := rootOf(path)
	if v, ok := env[r]; ok {
		return strings.TrimPrefix(v, "&") + path[len(r):]
	}
	return path
}

func rootOf(path string) string {
	for i, ch := range path {
		if ch == '.' || ch == '[' || ch == '(' {
			return path[:i]
		}
	}
	return path
}

// isMaker says whether a variable's initial value is a call to a function whose name starts with "new" or "spawn".
func isMaker(init string) bool {
	if i := strings.Index(init, "("); i > 0 {
		f := init[:i]
		if j := strings.LastIndex(f, "."); j >= 0 {
			f = f[j+1:]
		}
		f = strings.ToLower(f)
		return strings.HasPrefix(f, "new") || strings.HasPrefix(f, "spawn")
	}
	return false
}

// classifySet says where the value a case sets comes from when the parameter is absent.
func classifySet(target string, env, pre, resets, fields map[string]string) (string, string) {
	path := bind(target, env)
	if !strings.ContainsAny(path, ".[") {
		if v, ok := pre[path]; ok {
			return "preamble", path + " = " + v
		}
		return "unresolved", path
	}
	if v, ok := fields[path]; ok {
		if !strings.Contains(v, " if ") {
			return "preamble", path + " = " + v
		}
		kind, made := classifySet(target, env, pre, resets, nil)
		if kind == "kept" {
			return "preamble", path + " = " + v + ", else as it is"
		}
		return kind, made + "; " + path + " = " + v
	}
	for r, call := range resets {
		if path == r || strings.HasPrefix(path, r+".") {
			return "reset", call
		}
	}
	if v, ok := pre[rootOf(path)]; ok && isMaker(v) {
		return "made", v
	}
	return "kept", path
}

func uniq(list []string) []string {
	m := map[string]bool{}
	var out []string
	for _, x := range list {
		if !m[x] {
			m[x] = true
			out = append(out, x)
		}
	}
	return out
}

// evalUnderCondition says whether the case evaluates a parameter's expression inside an if, a switch, a loop or the
// right side of && or ||, so that it is not always evaluated when written.
func evalUnderCondition(cc *ast.CaseClause) bool {
	var ranges [][2]token.Pos
	for _, st := range cc.Body {
		ast.Inspect(st, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.IfStmt:
				ranges = append(ranges, [2]token.Pos{x.Body.Pos(), x.End()})
			case *ast.CaseClause:
				ranges = append(ranges, [2]token.Pos{x.Colon, x.End()})
			case *ast.ForStmt:
				ranges = append(ranges, [2]token.Pos{x.Body.Pos(), x.End()})
			case *ast.RangeStmt:
				ranges = append(ranges, [2]token.Pos{x.Body.Pos(), x.End()})
			case *ast.BinaryExpr:
				if x.Op == token.LAND || x.Op == token.LOR {
					ranges = append(ranges, [2]token.Pos{x.Y.Pos(), x.Y.End()})
				}
			}
			return true
		})
	}
	found := false
	for _, st := range cc.Body {
		ast.Inspect(st, func(x ast.Node) bool {
			c, ok := x.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || !strings.HasPrefix(sel.Sel.Name, "eval") {
				return true
			}
			if ix, ok := sel.X.(*ast.IndexExpr); ok {
				if id, ok := ix.X.(*ast.Ident); ok && id.Name == "exp" {
					for _, r := range ranges {
						if r[0] <= c.Pos() && c.End() <= r[1] {
							found = true
						}
					}
				}
			}
			return true
		})
	}
	return found
}
