package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// The opcodes the IR has kinds of its own for (ir-spec.md section 5): literals, operators, the lifter's shapes,
// redirects, variables and ifelse. Every other opcode lifts to a Trigger.
var irKindOps = map[string]bool{"ifelse": true, "var": true, "fvar": true, "sysvar": true, "sysfvar": true,
	"st_var": true, "st_fvar": true, "st_sysvar": true, "st_sysfvar": true,
	"jz8": true, "jnz8": true, "jz": true, "jnz": true, "jmp8": true, "dup": true, "swap": true}

type trigName struct {
	Name, Arg string
	Mugen     bool // MUGEN 1.1 documents the trigger, and the argument if it has one
	Shared    bool // another opcode lifts to the same name and argument: lowering needs the opcode
}

// nameOpcodes gives every opcode a trigger reaches its name and argument: MUGEN's name when a MUGEN token reaches it,
// a token whose case compiles to this opcode alone before others, a token named like the opcode before others.
// spellings: an opcode MUGEN's token names -> IKEMEN GO's other spellings that compile to it (statetime for time).
var spellings = map[string][]string{}

func argText(a string) string {
	if a == "" {
		return ""
	}
	return "(" + a + ")"
}

// mugenSpelling says whether a token, with its argument, is one MUGEN 1.1 documents.
func mugenSpelling(u trigUse, md *mugenDocs) bool {
	return md.trigs[u.Token] != "" && (u.Arg == "" || md.trigArgs[u.Token][strings.ToLower(u.Arg)])
}

func nameOpcodes(toks []trigUse, md *mugenDocs, tflags []*trigFlag) map[string]trigName {
	// an opcode that packs flags reached through a nested switch on the flag words (IsAsserted's): the words are its
	// flags, which the IR names, not an argument
	flagWords := map[string]map[string]bool{}
	for _, tf := range tflags {
		flagWords[tf.Op] = map[string]bool{}
		for _, c := range tf.Spec.cases {
			for _, t := range c.Text {
				flagWords[tf.Op][strings.ToLower(t)] = true
			}
		}
	}
	type cand struct {
		u     trigUse
		alone bool
	}
	cands := map[string][]cand{}
	for _, u := range toks {
		var own []string
		for _, o := range u.Ops {
			n := strings.TrimPrefix(o, "OC_")
			if !liftShapes[n] && !redirectOps[n] && !irKindOps[n] {
				own = append(own, n)
			}
		}
		for _, n := range own {
			cands[n] = append(cands[n], cand{u, len(own) == 1})
		}
	}
	out := map[string]trigName{}
	for op, cs := range cands {
		// MUGEN's spelling first, whatever else compiles to the opcode: then the name closest to the opcode's
		score := func(c cand) int {
			s := 0
			if mugenSpelling(c.u, md) {
				s += 16
			}
			if exactName(op, c.u) {
				s += 8
			}
			if c.alone {
				s += 2
			}
			return s
		}
		sort.SliceStable(cs, func(i, j int) bool {
			si, sj := score(cs[i]), score(cs[j])
			if si != sj {
				return si > sj
			}
			return cs[i].u.Token+"("+cs[i].u.Arg < cs[j].u.Token+"("+cs[j].u.Arg
		})
		c := cs[0]
		name := c.u.Token
		if md.trigs[name] != "" {
			name = md.trigs[name]
		}
		arg := c.u.Arg
		if flagWords[op][strings.ToLower(arg)] {
			arg = ""
		}
		out[op] = trigName{Name: name, Arg: arg, Mugen: mugenSpelling(c.u, md)}
		// the other spellings that compile to it
		for _, o := range cs[1:] {
			if !mugenSpelling(o.u, md) && out[op].Mugen {
				spellings[op] = append(spellings[op], o.u.Token+argText(o.u.Arg))
			}
		}
	}
	// a name and argument two opcodes share cannot name the opcode back
	by := map[string][]string{}
	for op, n := range out {
		by[n.Name+"("+n.Arg] = append(by[n.Name+"("+n.Arg], op)
	}
	for _, ops := range by {
		if len(ops) > 1 {
			for _, op := range ops {
				n := out[op]
				n.Shared = true
				out[op] = n
			}
		}
	}
	return out
}

// exactName says whether an opcode is named after the token, or the token and its argument: life for life,
// ex_gethitvar_animtype for gethitvar(animtype), const_data_life for const(data.life), pos_x for pos x.
func exactName(op string, u trigUse) bool {
	arg := strings.ReplaceAll(strings.ToLower(u.Arg), ".", "_")
	for _, p := range []string{"", "ex_", "ex2_", "ex3_", "const_"} {
		if u.Arg == "" && op == p+u.Token {
			return true
		}
		if u.Arg != "" && (op == p+u.Token+"_"+arg || op == p+arg && p == "const_") {
			return true
		}
	}
	return false
}

// ctrlDiscriminators finds, for Run types several controllers share, the integer the compile function hands its
// shared helper (varSetSub(is, sc, 1) for VarAdd): IKEMEN GO stores it as the controller's sctrltype.
func ctrlDiscriminators(s *source, ctrls []ctrl) map[string]int64 {
	out := map[string]int64{}
	for _, c := range ctrls {
		fd := s.method("CharCompiler", strings.SplitN(c.Compile, " ", 2)[0])
		if fd == nil {
			continue
		}
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			call, ok := x.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			if bl, ok := call.Args[len(call.Args)-1].(*ast.BasicLit); ok && bl.Kind == token.INT {
				if v, err := strconv.ParseInt(bl.Value, 0, 64); err == nil {
					out[c.Key] = v
				}
			}
			return true
		})
	}
	return out
}

// cmdKeys reads IKEMEN GO's command key codes (input.go's CK_ constants): each code's symbol is its constant's name
// without CK_, the letters a command writes for it.
func cmdKeys(ct *constTable) []string {
	byCode := map[int64]string{}
	for name := range ct.specs {
		if !strings.HasPrefix(name, "CK_") {
			continue
		}
		v, ok := ct.value(name)
		if !ok {
			panic("command key without a value: " + name)
		}
		if o, dup := byCode[v]; dup {
			panic(fmt.Sprintf("command keys %s and %s share code %d", o, name, v))
		}
		byCode[v] = strings.TrimPrefix(name, "CK_")
	}
	keys := make([]string, len(byCode))
	for v, n := range byCode {
		if v < 0 || v >= int64(len(keys)) {
			panic(fmt.Sprintf("command key %s has code %d, outside 0..%d", n, v, len(keys)-1))
		}
		keys[v] = n
	}
	return keys
}

func namesGo(names map[string]trigName, ctrls []ctrl, md *mugenDocs, discr map[string]int64, flags []*flagTable,
	specs map[string]*flagSpec, after map[string][]string, keys []string, tflags []*trigFlag, ccs []charConst) string {
	var b strings.Builder
	b.WriteString("// Code generated by compiler/cns/cut/gen -spec from IKEMEN GO's compiler and the names in MUGEN 1.1's\n" +
		"// documentation. DO NOT EDIT. IKEMEN GO's names under its MIT licence (LICENCE-IKEMEN-GO.txt).\n\npackage cns\n\n")
	b.WriteString("type vgTrigName struct {\n\tname, arg     string\n\tmugen, shared bool\n}\n\n")
	b.WriteString("// vgCmdKeys: IKEMEN GO's command key code -> the symbol a command writes for it (its CK_ constant's name).\n" +
		"var vgCmdKeys = []string{")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q", k)
	}
	b.WriteString("}\n\n")
	b.WriteString(charConstsGo(ccs))
	b.WriteString(constKeysGo(md.ikemenConstKeys, md.constKeys))
	// the trigger opcodes whose operand packs flags
	b.WriteString("type vgTrigFlag struct {\n\tliteral bool // the flags are the trigger's last argument, a literal, not its immediate\n" +
		"\tshift   int  // the immediate is the packed value shifted right by this many bits\n" +
		"\tnot     bool // the literal can be the complement of the packed value\n\tspec    vgFlagSpec\n}\n\n" +
		"// vgTrigFlagValues: a trigger opcode whose operand packs flags -> how (cut/gen's trigFlags; controller-schema.md,\n" +
		"// \"Trigger flags\").\nvar vgTrigFlagValues = map[string]vgTrigFlag{\n")
	for _, tf := range tflags {
		fmt.Fprintf(&b, "\t%q: {%t, %d, %t, vgFlagSpec{0, %t, []vgFlagConst{", tf.Op, tf.Literal, tf.Shift, tf.Not, tf.Spec.Set)
		for _, c := range tf.Spec.Consts {
			fmt.Fprintf(&b, "{%q, %d}, ", flagName(c.Name), c.Value)
		}
		b.WriteString("}}},\n")
	}
	b.WriteString("}\n\n// vgMugenTrigFlagValues: a MUGEN trigger's flag opcode -> the values MUGEN 1.1 documents for it (docs/trigger.html), " +
		"by IKEMEN GO's names.\nvar vgMugenTrigFlagValues = map[string][]string{\n")
	var tfk []string
	for op := range mugenTrigFlags {
		tfk = append(tfk, op)
	}
	sort.Strings(tfk)
	for _, op := range tfk {
		vs := mugenTrigFlags[op].values
		if t := mugenTrigFlags[op].table; t != "" {
			vs = md.flags[t]
		}
		var spec *flagSpec
		for _, tf := range tflags {
			if tf.Op == op {
				spec = tf.Spec
			}
		}
		if spec == nil {
			panic("mugenTrigFlags: no trigger flag " + op)
		}
		fmt.Fprintf(&b, "\t%q: {", op)
		for _, v := range vs {
			if !containsConstName(spec.Consts, v) {
				panic(fmt.Sprintf("mugenTrigFlags: %s's documented %q is not one of its flags", op, v))
			}
			fmt.Fprintf(&b, "%q, ", v)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	b.WriteString("// vgTrigNames: opcode -> the trigger it lifts to (ir-spec.md section 5).\nvar vgTrigNames = map[string]vgTrigName{\n")
	var ops []string
	for op := range names {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	for _, op := range ops {
		n := names[op]
		fmt.Fprintf(&b, "\t%q: {%q, %q, %v, %v},\n", op, n.Name, n.Arg, n.Mugen, n.Shared)
	}
	b.WriteString("}\n\n// vgCtrlNames: IKEMEN GO's Run type -> the controller's name, for a Run type one controller has.\n" +
		"var vgCtrlNames = map[string]string{\n")
	byType := map[string][]ctrl{}
	var types []string
	for _, c := range ctrls {
		if c.Key == "statedef" {
			continue
		}
		if byType[c.Type] == nil {
			types = append(types, c.Type)
		}
		byType[c.Type] = append(byType[c.Type], c)
	}
	sort.Strings(types)
	name := func(k string) string {
		if md.ctrls[k] != "" {
			return md.ctrls[k]
		}
		return k
	}
	for _, t := range types {
		if len(byType[t]) == 1 {
			fmt.Fprintf(&b, "\t%q: %q,\n", t, name(byType[t][0].Key))
		}
	}
	b.WriteString("}\n\n// vgCtrlShared: a Run type several controllers have -> its stored sctrltype -> the controller's name.\n" +
		"var vgCtrlShared = map[string]map[int64]string{\n")
	for _, t := range types {
		if len(byType[t]) < 2 {
			continue
		}
		vals := map[int64]bool{}
		for _, c := range byType[t] {
			vals[discr[c.Key]] = true
		}
		if len(vals) != len(byType[t]) {
			continue // no value tells them apart (IKEMEN GO's MapSet family): lifted under the Run type's name
		}
		fmt.Fprintf(&b, "\t%q: {", t)
		for _, c := range byType[t] {
			v, ok := discr[c.Key]
			if !ok {
				panic("no discriminator for " + c.Key)
			}
			fmt.Fprintf(&b, "%d: %q, ", v, name(c.Key))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n// vgMugenCtrl: the controllers MUGEN 1.1 documents, by name.\nvar vgMugenCtrl = map[string]bool{\n")
	var mk []string
	for _, c := range ctrls {
		if md.ctrls[c.Key] != "" {
			mk = append(mk, md.ctrls[c.Key])
		}
	}
	sort.Strings(mk)
	for _, k := range mk {
		fmt.Fprintf(&b, "\t%q: true,\n", k)
	}
	b.WriteString("}\n\n")
	// the packed flag parameters: where the packed value is, and the constants, by the names the IR gives them
	b.WriteString("type vgFlagConst struct {\n\tname  string\n\tvalue int64\n}\n\n" +
		"type vgFlagSpec struct {\n\tindex  int // the packed value's position among the parameter's values; from the end when negative\n" +
		"\tset    bool // a set of one-bit members, named by its members; else an enum, matched whole\n" +
		"\tconsts []vgFlagConst\n}\n\n" +
		"// vgFlagValues: a parameter constant whose reader packs flags -> its spec. A name is the constant's without its\n" +
		"// prefix (ST_S is S), or the whole constant where two would be the same. No two share a value, and a set's\n" +
		"// spellings for several members (AT_AA) are not names.\nvar vgFlagValues = map[string]vgFlagSpec{\n")
	var sk []string
	for k := range specs {
		sk = append(sk, k)
	}
	sort.Strings(sk)
	for _, k := range sk {
		sp := specs[k]
		short := map[string]bool{}
		collide := false
		for _, c := range sp.Consts {
			collide = collide || short[flagName(c.Name)]
			short[flagName(c.Name)] = true
		}
		fmt.Fprintf(&b, "\t%q: {%d, %t, []vgFlagConst{", k, sp.Index, sp.Set)
		for _, c := range sp.Consts {
			n := flagName(c.Name)
			if collide {
				n = c.Name
			}
			fmt.Fprintf(&b, "{%q, %d}, ", n, c.Value)
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n\n")
	// values stored after their reader: the keys whose readers set what they store
	b.WriteString("// vgStoredAfter: a parameter constant the compile function stores after the reader that set its value returns\n" +
		"// -> the keys of such readers. Its record has no key: the IR takes the one the section wrote.\n" +
		"var vgStoredAfter = map[string][]string{\n")
	var ak []string
	for k := range after {
		ak = append(ak, k)
	}
	sort.Strings(ak)
	for _, k := range ak {
		fmt.Fprintf(&b, "\t%q: {", k)
		for _, x := range after[k] {
			fmt.Fprintf(&b, "%q, ", x)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	// keys a reader reads besides its own, whose values it stores with its own
	b.WriteString("// vgAlsoKeys: a parameter constant -> the keys its reader reads besides its own (trans: alpha).\n" +
		"var vgAlsoKeys = map[string][]string{\n")
	also := map[string][]string{}
	for _, c := range ctrls {
		for _, p := range c.Params {
			for _, id := range p.IDs {
				for _, k := range p.Also {
					if !contains(also[id], k) {
						also[id] = append(also[id], k)
					}
				}
			}
		}
	}
	var alk []string
	for k := range also {
		alk = append(alk, k)
	}
	sort.Strings(alk)
	for _, k := range alk {
		fmt.Fprintf(&b, "\t%q: {", k)
		for _, x := range also[k] {
			fmt.Fprintf(&b, "%q, ", x)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	// MUGEN 1.1's documented names, for the test of the IR's names (names only)
	b.WriteString("// vgMugenTrigs: each trigger MUGEN 1.1 documents -> its documented keyword arguments, if it takes any.\n" +
		"var vgMugenTrigs = map[string][]string{\n")
	var tk []string
	for k := range md.trigs {
		tk = append(tk, k)
	}
	sort.Strings(tk)
	for _, k := range tk {
		var as []string
		for a := range md.trigArgs[k] {
			as = append(as, a)
		}
		sort.Strings(as)
		fmt.Fprintf(&b, "\t%q: {", md.trigs[k])
		for _, a := range as {
			fmt.Fprintf(&b, "%q, ", a)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n// vgScopeStates: a key outside MUGEN 1.1's documentation -> its state, \"in\", \"out\" or \"open\" " +
		"(scopeNotes in cut/gen/scope.go; docs/scope-table.md). A key with none is outside the scope.\n" +
		"var vgScopeStates = map[string]string{\n")
	states, family := scopeStates(md, ctrls)
	for k := range family {
		states[k] = "in"
	}
	var stateKeys []string
	for k := range states {
		stateKeys = append(stateKeys, k)
	}
	sort.Strings(stateKeys)
	for _, k := range stateKeys {
		fmt.Fprintf(&b, "\t%q: %q,\n", k, states[k])
	}
	// the [Statedef] keys and the flag values MUGEN documents, for the scope check
	var sd []string
	for k := range md.statedef {
		sd = append(sd, k)
	}
	sort.Strings(sd)
	if len(sd) != 13 {
		panic(fmt.Sprintf("docs/cns.html: %d [Statedef] keys, not 13: %v", len(sd), sd))
	}
	b.WriteString("}\n\n// vgMugenStatedef: the [Statedef] keys MUGEN 1.1 documents.\nvar vgMugenStatedef = map[string]bool{\n")
	for _, k := range sd {
		fmt.Fprintf(&b, "\t%q: true,\n", k)
	}
	b.WriteString("}\n\n// vgMugenFlagValues: a flag table (vgFlagValues) of a parameter MUGEN 1.1 documents -> the values it documents, " +
		"by IKEMEN GO's names.\nvar vgMugenFlagValues = map[string][]string{\n")
	var fk []string
	for k := range md.flags {
		fk = append(fk, k)
	}
	sort.Strings(fk)
	for _, k := range fk {
		sp, ok := specs[k]
		if !ok {
			panic("no flag table " + k)
		}
		names, short, collide := map[string]string{}, map[string]bool{}, false
		for _, c := range sp.Consts {
			collide = collide || short[flagName(c.Name)]
			short[flagName(c.Name)] = true
		}
		for _, c := range sp.Consts {
			n := flagName(c.Name)
			if collide {
				n = c.Name
			}
			names[strings.ToLower(n)] = n
		}
		fmt.Fprintf(&b, "\t%q: {", k)
		for _, v := range md.flags[k] {
			n, ok := names[strings.ToLower(v)]
			if !ok {
				panic(fmt.Sprintf("flag table %s: MUGEN's value %q is not one of IKEMEN GO's %v", k, v, names))
			}
			fmt.Fprintf(&b, "%q, ", n)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n// vgMugenParams: each controller MUGEN 1.1 documents -> its documented parameters.\n" +
		"var vgMugenParams = map[string][]string{\n")
	var ck []string
	for k := range md.ctrls {
		ck = append(ck, k)
	}
	sort.Strings(ck)
	for _, k := range ck {
		var ps []string
		for p := range md.params[k] {
			ps = append(ps, p)
		}
		sort.Strings(ps)
		fmt.Fprintf(&b, "\t%q: {", md.ctrls[k])
		for _, p := range ps {
			fmt.Fprintf(&b, "%q, ", p)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")
	// the [Statedef]'s type, movetype and physics: the letter each value stands for
	b.WriteString("// vgStateLetters: a [Statedef] field -> its value -> the letter written for it.\n" +
		"var vgStateLetters = map[string]map[int64]string{\n")
	fields := map[string]string{"type": "statetype", "movetype": "movetype", "physics": "physics"}
	for _, t := range flags {
		for _, u := range t.UsedBy {
			f, ok := fields[strings.TrimPrefix(u, "statedef.")]
			if !strings.HasPrefix(u, "statedef.") || !ok {
				continue
			}
			fmt.Fprintf(&b, "\t%q: {", f)
			for _, c := range t.Cases {
				if len(c.Constants) == 1 && len(c.Text) > 0 {
					fmt.Fprintf(&b, "%d: %q, ", c.Constants[0].Value, strings.ToUpper(c.Text[0]))
				}
			}
			b.WriteString("},\n")
		}
	}
	b.WriteString("}\n")
	return b.String()
}
