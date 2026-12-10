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
	// The parameter each constant is stored in where the case stores it itself (sc.add(assertSpecial_flag_g,
	// ...GSF_intro...)): one switch can fill two parameters, and each takes only its own constants.
	stores map[string]string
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
				stores := map[string]string{}
				for _, b := range cc.Body {
					cs = append(cs, consts(b)...)
					storesIn(s, b, stores)
				}
				if len(text) > 0 && len(cs) > 0 {
					cases = append(cases, flagCase{text, cs, stores})
				}
			}
			add(x, cases)
		case *ast.CompositeLit:
			var cases []flagCase
			for _, el := range x.Elts {
				if kv, ok := el.(*ast.KeyValueExpr); ok {
					if t := strLits([]ast.Expr{kv.Key}); len(t) == 1 {
						if cs := consts(kv.Value); len(cs) > 0 {
							cases = append(cases, flagCase{t, cs, nil})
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

// storesIn records, for each flag constant inside an sc.add(id, value) in a node, the id it is stored in.
func storesIn(s *source, n ast.Node, out map[string]string) {
	ast.Inspect(n, func(x ast.Node) bool {
		call, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || s.text(sel.X) != "sc" || sel.Sel.Name != "add" || len(call.Args) != 2 {
			return true
		}
		id := s.text(call.Args[0])
		ast.Inspect(call.Args[1], func(y ast.Node) bool {
			if c, ok := y.(*ast.Ident); ok && reFlagConst.MatchString(c.Name) {
				out[c.Name] = id
			}
			return true
		})
		return true
	})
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

// flagSpecMarkdown prints each flag spec: what the IR names a packed value by, and which parameters read it.
func flagSpecMarkdown(specs map[string]*flagSpec, ctrls []ctrl) string {
	var b strings.Builder
	readBy := map[string][]string{}
	for _, c := range ctrls {
		for _, p := range c.Params {
			for _, id := range p.IDs {
				if specs[id] != nil && p.Name != "" {
					readBy[id] = append(readBy[id], c.Key+"."+strings.ToLower(p.Name))
				}
			}
		}
	}
	var ids []string
	for id := range specs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	fmt.Fprintf(&b, "## Flag specs\n\nWhat the IR names a packed value by, per parameter constant (`flag_values` in the JSON). "+
		"A *set*'s value is its one-bit members combined (OR), and the IR names it by its members; an *enum*'s value "+
		"is one of its constants, matched whole. The kind is read from how IKEMEN GO declares the constants (`1 << "+
		"iota` or plain). No two names of a spec share a value. A set's spellings are words its reader takes for "+
		"several members at once; the IR names the members, never a spelling. Names are the constants without their "+
		"prefix. %d specs.\n\n", len(ids))
	for _, id := range ids {
		sp := specs[id]
		kind := "enum"
		if sp.Set {
			kind = "set"
		}
		sort.Strings(readBy[id])
		where := fmt.Sprintf("value %d", sp.Index)
		if sp.Index < 0 {
			where = fmt.Sprintf("value %d from the end", -sp.Index)
		}
		fmt.Fprintf(&b, "### %s (%s)\n\nRead by: %s. The packed value is the parameter's %s.\n\n| Name | Value |\n|---|---|\n",
			id, kind, strings.Join(uniq(readBy[id]), ", "), where)
		cs := append([]flagConst{}, sp.Consts...)
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].Value < cs[j].Value })
		for _, c := range cs {
			fmt.Fprintf(&b, "| %s | %d (0x%x) |\n", flagName(c.Name), c.Value, uint64(c.Value))
		}
		if len(sp.Spellings) > 0 {
			b.WriteString("\n| Spelling | Stands for |\n|---|---|\n")
			for _, u := range sp.Spellings {
				var of []string
				for _, c := range u.Of {
					of = append(of, flagName(c))
				}
				fmt.Fprintf(&b, "| %s | %s |\n", mdCode("`"+strings.Join(u.Text, "`, `")+"`"), strings.Join(of, ", "))
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// A flag store: a parameter constant and the position of the value its reader packs from flags (from the end of the
// values when negative: append(exprs, sc.iToExp(flags)...)).
type flagStore struct {
	ID    string
	Index int
}

// flagStoresIn finds each sc.add in a reader, and in the compiler methods it calls, whose value packs a flag: a
// variable the reader's switches set or a flag method returns, or a flag constant itself.
func flagStoresIn(s *source, ct *constTable, node ast.Node, env map[string]string, depth int) []flagStore {
	return flagStoresWith(s, ct, node, env, depth, flagVarsIn(s, ct, node), false)
}

// flagVarsIn gives the variables a node sets from flags: from a flag constant, or from a method whose switches set them.
func flagVarsIn(s *source, ct *constTable, node ast.Node) map[string]bool {
	isFlagConst := func(n string) bool {
		_, ok := ct.value(n)
		return reFlagConst.MatchString(n) && ok
	}
	flagVars := map[string]bool{}
	ast.Inspect(node, func(x ast.Node) bool {
		as, ok := x.(*ast.AssignStmt)
		if !ok {
			return true
		}
		fromFlags := false
		for _, r := range as.Rhs {
			ast.Inspect(r, func(y ast.Node) bool {
				switch y := y.(type) {
				case *ast.Ident:
					fromFlags = fromFlags || isFlagConst(y.Name)
				case *ast.CallExpr:
					// attr, err := c.attr(data, true): a method whose switches set flags
					if sel, ok := y.Fun.(*ast.SelectorExpr); ok && s.text(sel.X) == "c" {
						if fd := s.method("CharCompiler", sel.Sel.Name); fd != nil {
							tables := map[string]*flagTable{}
							fromFlags = fromFlags || len(flagTablesIn(s, ct, fd.Body, 1, tables)) > 0
						}
					}
				}
				return true
			})
		}
		if fromFlags {
			for _, l := range as.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					flagVars[id.Name] = true
				}
			}
		}
		return true
	})
	return flagVars
}

// flagStoresWith finds the stores of flagVars (and of flag constants) in a node.
// With onlyVars, only stores of flagVars count, and called methods are not read (a compile function's own stores).
func flagStoresWith(s *source, ct *constTable, node ast.Node, env map[string]string, depth int, flagVars map[string]bool,
	onlyVars bool) []flagStore {
	isFlagConst := func(n string) bool {
		_, ok := ct.value(n)
		return reFlagConst.MatchString(n) && ok
	}
	isFlag := func(e ast.Expr) bool {
		for {
			c, ok := e.(*ast.CallExpr) // int32(x), int64(x)
			if !ok || len(c.Args) != 1 {
				break
			}
			if id, ok := c.Fun.(*ast.Ident); !ok || (id.Name != "int32" && id.Name != "int64" && id.Name != "int") {
				break
			}
			e = c.Args[0]
		}
		id, ok := e.(*ast.Ident)
		return ok && (flagVars[id.Name] || !onlyVars && isFlagConst(id.Name))
	}
	toExpArgs := func(e ast.Expr) []ast.Expr {
		if c, ok := e.(*ast.CallExpr); ok {
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "iToExp" || sel.Sel.Name == "i64ToExp") {
				return c.Args
			}
		}
		return nil
	}
	bindID := func(e ast.Expr) string {
		t := s.text(e)
		if v, ok := env[t]; ok {
			return v
		}
		return t
	}
	var out []flagStore
	ast.Inspect(node, func(x ast.Node) bool {
		call, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		switch {
		case s.text(sel.X) == "sc" && sel.Sel.Name == "add" && len(call.Args) == 2:
			id := bindID(call.Args[0])
			val := call.Args[1]
			if args := toExpArgs(val); args != nil {
				for i, a := range args {
					if isFlag(a) {
						out = append(out, flagStore{id, i})
					}
				}
			}
			// append(prefix, sc.iToExp(flags)...)
			if c, ok := val.(*ast.CallExpr); ok {
				if f, ok := c.Fun.(*ast.Ident); ok && f.Name == "append" && len(c.Args) == 2 {
					if args := toExpArgs(c.Args[1]); args != nil {
						for i, a := range args {
							if isFlag(a) {
								out = append(out, flagStore{id, i - len(args)})
							}
						}
					}
				}
			}
			// exp[k] = sc.iToExp(flags)[0], then sc.add(id, exp)
			if v, ok := val.(*ast.Ident); ok {
				ast.Inspect(node, func(y ast.Node) bool {
					as, ok := y.(*ast.AssignStmt)
					if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
						return true
					}
					ix, ok := as.Lhs[0].(*ast.IndexExpr)
					if !ok || s.text(ix.X) != v.Name {
						return true
					}
					k, err := strconv.Atoi(s.text(ix.Index))
					if r, ok := as.Rhs[0].(*ast.IndexExpr); ok && err == nil {
						if args := toExpArgs(r.X); len(args) == 1 && isFlag(args[0]) {
							out = append(out, flagStore{id, k})
						}
					}
					return true
				})
			}
		case s.text(sel.X) == "c" && depth < 2 && !onlyVars && !notFlagReaders[sel.Sel.Name]:
			// c.parseHitFlag(sc, hitDef_hitflag, data): the method's own sc.add, its id bound to the call's
			if fd := s.method("CharCompiler", sel.Sel.Name); fd != nil {
				env2 := map[string]string{}
				i := 0
				for _, f := range fd.Type.Params.List {
					for _, n := range f.Names {
						if i < len(call.Args) {
							env2[n.Name] = bindID(call.Args[i])
						}
						i++
					}
				}
				out = append(out, flagStoresIn(s, ct, fd.Body, env2, depth+1)...)
			}
		}
		return true
	})
	return out
}

// A flag spec: where a parameter's packed value is, and the constants it is made of, by the names the IR gives them.
// A set's value is its members combined (OR), each one bit, and is named by its members, never by a spelling; an
// enum's value is one of its constants, matched whole. Within a spec no two constants share a value.
type flagSpec struct {
	Index  int
	Set    bool
	Consts []flagConst
	// A set's spellings: the words its reader takes for several members at once, by a union constant (aa: AT_AA =
	// AT_NA | AT_SA | AT_HA) or by setting each (M: HF_H and HF_L). The IR names the members, never a spelling.
	Spellings []flagSpelling `json:",omitempty"`
	cases     []flagCase     // the cases of the parameter's tables, with the constants this spec takes from each
}

type flagSpelling struct {
	Text  []string // the case's text
	Of    []string // the members it stands for, by their constants
	Union string   `json:",omitempty"` // the union constant it sets, if it sets one
}

// flagSpecs gives each parameter constant a flags reader packs its spec, from the param's readers and flag tables.
func flagSpecs(s *source, ct *constTable, ctrls []ctrl, tables []*flagTable) map[string]*flagSpec {
	byKey := map[string]*flagTable{}
	for _, t := range tables {
		byKey[t.Where[strings.LastIndex(t.Where, " ")+1:]] = t
	}
	out := map[string]*flagSpec{}
	filled := map[string][]string{} // a parameter -> the specs its reader fills
	for _, c := range ctrls {
		for i, p := range c.Params {
			if len(p.Flags) == 0 {
				continue
			}
			var stores []flagStore
			vars := map[string]bool{}
			for _, n := range c.readers[i] {
				stores = append(stores, flagStoresIn(s, ct, n, c.envs[i], 0)...)
				for v := range flagVarsIn(s, ct, n) {
					vars[v] = true
				}
			}
			// the reader only sets a variable; the compile function stores it after (ReversalDef's reversal.attr)
			if len(stores) == 0 && len(vars) > 0 {
				if fd := s.method("CharCompiler", strings.SplitN(c.Compile, " ", 2)[0]); fd != nil {
					stores = flagStoresWith(s, ct, fd.Body, c.envs[i], 0, vars, true)
				}
			}
			for _, st := range stores {
				if k := c.Key + "." + p.Name; !contains(filled[k], st.ID) {
					filled[k] = append(filled[k], st.ID)
				}
				sp := out[st.ID]
				if sp == nil {
					sp = &flagSpec{Index: st.Index}
					out[st.ID] = sp
				}
				if sp.Index != st.Index {
					panic(fmt.Sprintf("%s: flags at value %d and %d", st.ID, sp.Index, st.Index))
				}
				for _, k := range p.Flags {
					for _, cs := range byKey[k].Cases {
						var taken []flagConst
						for _, x := range cs.Constants {
							// stored by the case itself, in another parameter
							if to := cs.stores[x.Name]; to != "" && s.params[to] && to != st.ID {
								continue
							}
							taken = append(taken, x)
							seen := false
							for _, y := range sp.Consts {
								seen = seen || y.Name == x.Name
							}
							if !seen {
								sp.Consts = append(sp.Consts, x)
							}
						}
						if len(taken) > 0 {
							sp.cases = append(sp.cases, flagCase{Text: cs.Text, Constants: taken})
						}
					}
				}
			}
		}
	}
	for id, sp := range out {
		sort.Slice(sp.Consts, func(i, j int) bool { return sp.Consts[i].Name < sp.Consts[j].Name })
		classify(ct, id, sp)
	}
	// one reader filling two specs (AssertSpecial's flag and flag_g) must not give a name to both: the name would not
	// say which parameter the value is stored in
	for k, ids := range filled {
		sort.Strings(ids)
		disjointNames("parameter "+k, ids, func(id string) *flagSpec { return out[id] })
	}
	return out
}

// disjointNames fails when two of the specs share a flag name.
func disjointNames(what string, ids []string, spec func(string) *flagSpec) {
	in := map[string]string{}
	for _, id := range ids {
		for _, c := range spec(id).Consts {
			n := strings.ToLower(flagName(c.Name))
			if o, ok := in[n]; ok && o != id {
				panic(fmt.Sprintf("%s: the flag name %s is in both %s and %s", what, flagName(c.Name), o, id))
			}
			in[n] = id
		}
	}
}

// classify makes a spec a set or an enum by how IKEMEN GO declares its constants, takes a set's union constants out of
// its names, lists its spellings, and fails when a spec mixes the two kinds, when a set's member is not one bit, when
// a union is not of members, or when two names share a value: a value must decode to the one name it was written as.
func classify(ct *constTable, id string, sp *flagSpec) {
	kinds := map[string]int{}
	var members, unions []flagConst
	for _, c := range sp.Consts {
		k := ct.declared(c.Name)
		kinds[k]++
		if k == "union" {
			unions = append(unions, c)
		} else {
			members = append(members, c)
		}
	}
	switch {
	case kinds["bit"] > 0 && kinds["plain"] == 0:
		sp.Set = true
	case kinds["bit"] == 0 && kinds["union"] == 0:
	default:
		panic(fmt.Sprintf("flag spec %s mixes a set's and an enum's constants: %v", id, kinds))
	}
	sp.Consts = members
	byValue := map[int64]string{}
	for _, c := range members {
		if sp.Set && (c.Value <= 0 || c.Value&(c.Value-1) != 0) {
			panic(fmt.Sprintf("flag spec %s: %s = %d is not one bit", id, c.Name, c.Value))
		}
		if o, ok := byValue[c.Value]; ok {
			panic(fmt.Sprintf("flag spec %s: %s and %s share the value %d", id, o, c.Name, c.Value))
		}
		byValue[c.Value] = c.Name
	}
	unionOf := map[string][]string{}
	for _, u := range unions {
		var or int64
		for _, c := range members {
			if u.Value&c.Value == c.Value {
				or |= c.Value
				unionOf[u.Name] = append(unionOf[u.Name], c.Name)
			}
		}
		if or != u.Value || len(unionOf[u.Name]) < 2 {
			panic(fmt.Sprintf("flag spec %s: %s = %d is not a union of its members", id, u.Name, u.Value))
		}
	}
	if !sp.Set {
		return
	}
	member := map[string]bool{}
	for _, c := range members {
		member[c.Name] = true
	}
	seen := map[string]bool{}
	for _, cs := range sp.cases {
		var of []string
		union := ""
		for _, c := range cs.Constants {
			if u, ok := unionOf[c.Name]; ok {
				of, union = append(of, u...), c.Name
			} else if member[c.Name] {
				of = append(of, c.Name)
			}
		}
		of = uniq(of)
		sort.Strings(of)
		if k := strings.Join(cs.Text, ","); len(of) > 1 && !seen[k] {
			seen[k] = true
			sp.Spellings = append(sp.Spellings, flagSpelling{Text: cs.Text, Of: of, Union: union})
		}
	}
	sort.Slice(sp.Spellings, func(i, j int) bool {
		return strings.Join(sp.Spellings[i].Text, ",") < strings.Join(sp.Spellings[j].Text, ",")
	})
}

// flagName is a constant's name in the IR: IKEMEN GO's without its prefix (ST_S is S, RA_Light is Light).
func flagName(c string) string {
	return c[strings.Index(c, "_")+1:]
}

// storedAfter finds the values a compile function stores after a reader returns, from variables the reader set:
// a stored constant -> the keys whose readers set what it stores (ReversalDef's reversal.attr; VarSet's v, fv, sysv
// or sysfv for its index). The record of such a value has no key; the IR takes it from here.
func storedAfter(s *source, ctrls []ctrl) map[string][]string {
	out := map[string][]string{}
	for _, c := range ctrls {
		for i, p := range c.Params {
			nodes := c.readers[i]
			if len(nodes) == 0 || p.Name == "" || strings.HasPrefix(p.Name, "?") {
				continue
			}
			// only a reader that stores nothing itself: one that stores, stores its own value
			stores := false
			for _, n := range nodes {
				ast.Inspect(n, func(x ast.Node) bool {
					if call, ok := x.(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
							r := s.text(sel.X)
							stores = stores || (r == "sc" && sel.Sel.Name == "add") ||
								(r == "c" && (sel.Sel.Name == "scAdd" || strings.HasPrefix(sel.Sel.Name, "param") ||
									sel.Sel.Name == "parseHitFlag"))
						}
					}
					return true
				})
			}
			if stores {
				continue
			}
			// the variables the reader sets that live outside it
			vars := map[string]bool{}
			local := map[string]bool{}
			for _, n := range nodes {
				ast.Inspect(n, func(x ast.Node) bool {
					if as, ok := x.(*ast.AssignStmt); ok {
						for _, l := range as.Lhs {
							if id, ok := l.(*ast.Ident); ok && id.Name != "_" && id.Name != "err" {
								if as.Tok == token.DEFINE {
									local[id.Name] = true
								} else {
									vars[id.Name] = true
								}
							}
						}
					}
					return true
				})
			}
			for v := range local {
				delete(vars, v)
			}
			if len(vars) == 0 {
				continue
			}
			// the function the reader is in, and its stores of those variables outside the reader
			var fd *ast.FuncDecl
			for _, f := range s.files {
				for _, d := range f.Decls {
					if x, ok := d.(*ast.FuncDecl); ok && x.Pos() <= nodes[0].Pos() && nodes[0].End() <= x.End() {
						fd = x
					}
				}
			}
			if fd == nil {
				continue
			}
			inReader := func(n ast.Node) bool {
				for _, r := range nodes {
					if r.Pos() <= n.Pos() && n.End() <= r.End() {
						return true
					}
				}
				return false
			}
			uses := func(e ast.Node) bool {
				found := false
				ast.Inspect(e, func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok && vars[id.Name] {
						found = true
					}
					return !found
				})
				return found
			}
			bind := func(e ast.Expr) string {
				t := s.text(e)
				if v, ok := c.envs[i][t]; ok {
					return v
				}
				return t
			}
			ast.Inspect(fd.Body, func(x ast.Node) bool {
				call, ok := x.(*ast.CallExpr)
				if !ok || inReader(call) {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				id, args := "", []ast.Expr(nil)
				switch {
				case s.text(sel.X) == "sc" && sel.Sel.Name == "add" && len(call.Args) == 2:
					id, args = bind(call.Args[0]), call.Args[1:]
				case s.text(sel.X) == "c" && sel.Sel.Name == "scAdd" && len(call.Args) >= 3:
					id, args = bind(call.Args[1]), call.Args[2:]
				default:
					return true
				}
				for _, a := range args {
					if uses(a) && s.params[id] && !contains(out[id], p.Name) {
						out[id] = append(out[id], p.Name)
					}
				}
				return true
			})
		}
	}
	return out
}
