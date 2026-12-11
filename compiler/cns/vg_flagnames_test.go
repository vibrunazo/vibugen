//go:build go1.22

package cns

// The test of the IR's flag names: every flag value MUGEN 1.1 documents (vgMugenFlagValues, the scope table's "Flag
// values MUGEN documents"), written as a character writes it, in a controller that stores it in its flag table, goes
// through IKEMEN GO's compiler and the decoder and must come back as that name, in that parameter. The byte round
// trip cannot see a wrong name that packs to the same bits; this can.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// How each documented flag table is written: the controller, its other lines, and the flag's line with %s where the
// value goes. A table is named by its parameter constant, as vgMugenFlagValues names it.
var vgFlagForms = map[string]struct{ ctrl, extra, line string }{
	"afterImage_trans":          {"AfterImage", "", "trans = %s"},
	"assertSpecial_flag":        {"AssertSpecial", "", "flag = %s"},
	"assertSpecial_flag_g":      {"AssertSpecial", "", "flag = %s"},
	"bindToTarget_pos":          {"BindToTarget", "", "pos = 0, 0, %s"},
	"explod_postype":            {"Explod", "anim = 0", "postype = %s"},
	"explod_space":              {"Explod", "anim = 0", "space = %s"},
	"explod_trans":              {"Explod", "anim = 0", "trans = %s"},
	"helper_postype":            {"Helper", "stateno = 0", "postype = %s"},
	"hitBy_attr":                {"HitBy", "", "value = %s"},
	"hitDef_air_animtype":       {"HitDef", "attr = S, NA", "air.animtype = %s"},
	"hitDef_air_type":           {"HitDef", "attr = S, NA", "air.type = %s"},
	"hitDef_animtype":           {"HitDef", "attr = S, NA", "animtype = %s"},
	"hitDef_attr":               {"HitDef", "", "attr = %s"},
	"hitDef_fall_animtype":      {"HitDef", "attr = S, NA", "fall.animtype = %s"},
	"hitDef_ground_type":        {"HitDef", "attr = S, NA", "ground.type = %s"},
	"hitDef_guardflag":          {"HitDef", "attr = S, NA", "guardflag = %s"},
	"hitDef_hitflag":            {"HitDef", "attr = S, NA", "hitflag = %s"},
	"hitDef_priority":           {"HitDef", "attr = S, NA", "priority = 4, %s"},
	"hitOverride_attr":          {"HitOverride", "stateno = 0", "attr = %s"},
	"projectile_postype":        {"Projectile", "projanim = 0", "postype = %s"},
	"reversalDef_reversal_attr": {"ReversalDef", "", "reversal.attr = %s"},
	"stateTypeSet_movetype":     {"StateTypeSet", "", "movetype = %s"},
	"stateTypeSet_physics":      {"StateTypeSet", "", "physics = %s"},
	"stateTypeSet_statetype":    {"StateTypeSet", "", "statetype = %s"},
	"trans_trans":               {"Trans", "", "trans = %s"},
}

// vgFlagToken is how a character writes the flag IKEMEN GO names n: the name itself, but for a hit attribute, whose
// state type and attack go in two parts, and hitflag's + and -.
func vgFlagToken(table, n string) string {
	switch {
	case strings.HasSuffix(table, "attr") && (n == "S" || n == "C" || n == "A"):
		return n + ", NA"
	case strings.HasSuffix(table, "attr"):
		return "S, " + n
	case n == "PLS":
		return "+"
	case n == "MNS":
		return "-"
	}
	return n
}

type vgFlagCase struct {
	table, name, src string
	line             int
}

// vgFlagSource writes one controller for each documented value of each documented flag table.
func vgFlagSource(t *testing.T) (string, []vgFlagCase) {
	var tables []string
	for k := range vgMugenFlagValues {
		tables = append(tables, k)
	}
	sort.Strings(tables)
	var b strings.Builder
	line := 0
	w := func(s string) {
		b.WriteString(s + "\n")
		line++
	}
	w("[Statedef 0]")
	w("type = S")
	var cases []vgFlagCase
	for _, k := range tables {
		f, ok := vgFlagForms[k]
		if !ok {
			t.Errorf("flag table %s has no form in vgFlagForms", k)
			continue
		}
		for _, n := range vgMugenFlagValues[k] {
			w("")
			w(fmt.Sprintf("[State 0, %s %s]", k, n))
			w("type = " + f.ctrl)
			w("trigger1 = 1")
			if f.extra != "" {
				w(f.extra)
			}
			src := fmt.Sprintf(f.line, vgFlagToken(k, n))
			w(src)
			cases = append(cases, vgFlagCase{k, n, src, line})
		}
	}
	for k := range vgFlagForms {
		if _, ok := vgMugenFlagValues[k]; !ok {
			t.Errorf("vgFlagForms has %s, which MUGEN does not document", k)
		}
	}
	return b.String(), cases
}

func TestMugenFlagValues(t *testing.T) {
	src, cases := vgFlagSource(t)
	dir := t.TempDir()
	files := map[string]string{
		"flags.def": "[Info]\nname = \"flags\"\nmugenversion = 1.0\n[Files]\ncmd = flags.cmd\ncns = flags.cns\nst = flags.cns\nstcommon = common1.cns\nanim = flags.air\n",
		"flags.cmd": "[Command]\nname = \"x\"\ncommand = x\ntime = 1\n\n[Statedef -1]\n",
		"flags.air": "[Begin Action 0]\n-1,-1, 0,0, 10\n",
		"flags.cns": src,
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := vgCompile(t, filepath.Join(dir, "flags.def"))
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	// each packed value written in flags.cns, by its line: the flag table its parameter packs into, and its names
	type got struct {
		table string
		flags []string
	}
	byLine := map[int][]got{}
	for _, st := range irc.States {
		for _, c := range st.Controllers {
			if !strings.HasSuffix(c.File, "flags.cns") {
				continue
			}
			for _, p := range c.Params {
				for _, v := range p.Values {
					if v.Expr != nil && v.Expr.Kind == "Flags" {
						byLine[p.Line] = append(byLine[p.Line], got{vgFlagTable(c.From, p.Name), v.Expr.Flags})
					}
				}
			}
		}
	}
	ok := 0
	for _, c := range cases {
		found := false
		for _, g := range byLine[c.line] {
			found = found || g.table == c.table && vgContains(g.flags, c.name)
		}
		if found {
			ok++
		} else {
			t.Errorf("flags.cns:%d %q (%s): not named %s; got %v", c.line, c.src, c.table, c.name, byLine[c.line])
		}
	}
	t.Logf("flag values: %d of %d named as written, in %d tables", ok, len(cases), len(vgMugenFlagValues))
}

// How each MUGEN trigger whose operand packs flags is written, by its opcode (vgMugenTrigFlagValues), with %s where
// the value goes. P2StateType and P2MoveType lift as a p2 redirect of StateType and MoveType.
var vgTrigFlagForms = map[string][]string{
	"statetype":  {"statetype = %s", "p2statetype = %s"},
	"movetype":   {"movetype = %s", "p2movetype = %s"},
	"hitdefattr": {"hitdefattr = %s"},
	"teammode":   {"teammode = %s"},
}

// TestMugenTrigFlagValues: every value MUGEN documents for StateType, P2StateType, MoveType, P2MoveType, HitDefAttr
// and TeamMode, written as a trigger, goes through IKEMEN GO's compiler and the decoder and must come back as that
// name in the trigger's flags, not as a packed immediate. (IKEMEN GO's own flag triggers fail as triggers; the round
// trip and the mutation check cover them.)
func TestMugenTrigFlagValues(t *testing.T) {
	var ops []string
	for op := range vgMugenTrigFlagValues {
		ops = append(ops, op)
		if _, ok := vgTrigFlagForms[op]; !ok {
			t.Errorf("trigger flag %s has no form in vgTrigFlagForms", op)
		}
	}
	sort.Strings(ops)
	var b strings.Builder
	line := 0
	w := func(s string) {
		b.WriteString(s + "\n")
		line++
	}
	w("[Statedef 0]")
	w("type = S")
	type tcase struct {
		op, name, src string
		line          int
	}
	var cases []tcase
	for _, op := range ops {
		for _, form := range vgTrigFlagForms[op] {
			for _, n := range vgMugenTrigFlagValues[op] {
				tok := n
				if op == "hitdefattr" {
					tok = vgFlagToken("hitDef_attr", n)
				}
				src := "trigger1 = " + fmt.Sprintf(form, tok)
				w("")
				w(fmt.Sprintf("[State 0, %s %s]", op, n))
				cases = append(cases, tcase{op, n, src, line})
				w("type = VarSet")
				w(src)
				w("v = 1")
				w("value = 1")
			}
		}
	}
	dir := t.TempDir()
	files := map[string]string{
		"trig.def": "[Info]\nname = \"trig\"\nmugenversion = 1.0\n[Files]\ncmd = trig.cmd\ncns = trig.cns\nst = trig.cns\nstcommon = common1.cns\nanim = trig.air\n",
		"trig.cmd": "[Command]\nname = \"x\"\ncommand = x\ntime = 1\n\n[Statedef -1]\n",
		"trig.air": "[Begin Action 0]\n-1,-1, 0,0, 10\n",
		"trig.cns": b.String(),
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := vgCompile(t, filepath.Join(dir, "trig.def"))
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	byLine := map[int]*ir.Node{}
	for _, st := range irc.States {
		for _, c := range st.Controllers {
			if strings.HasSuffix(c.File, "trig.cns") {
				byLine[c.Line] = c.Trigger
			}
		}
	}
	// the trigger node of an opcode under a node, with its flags
	var find func(x *ir.Node, op string) *ir.Node
	find = func(x *ir.Node, op string) *ir.Node {
		if x == nil {
			return nil
		}
		if x.Kind == "Trigger" && x.From != nil && x.From.Op == op {
			return x
		}
		for _, k := range append(x.Kids, x.Body) {
			if f := find(k, op); f != nil {
				return f
			}
		}
		return nil
	}
	ok := 0
	for _, c := range cases {
		n := find(byLine[c.line], c.op)
		switch {
		case n == nil:
			t.Errorf("trig.cns:%d %q: no %s trigger", c.line, c.src, c.op)
		case len(n.Imm) > 0 || !vgContains(n.Flags, c.name):
			t.Errorf("trig.cns:%d %q: flags %v, immediates %v, want %s", c.line, c.src, n.Flags, n.Imm, c.name)
		default:
			ok++
		}
	}
	t.Logf("trigger flag values: %d of %d named as written", ok, len(cases))
}

// TestTrigFlagLiterals: ProjVar, IKEMEN GO's, packs its flags in a literal last argument, complemented for !=. No
// benchmark character uses it, so this is where the literal path runs: each comes back as a Flags node of the
// trigger's spec (form ~ for the complement), and the compile's round trip holds.
func TestTrigFlagLiterals(t *testing.T) {
	cases := []struct {
		src, form string
		flags     []string
	}{
		{"projvar(1000, 0, attr) = SCA, NA", "", []string{"S", "C", "A", "NA"}},
		{"projvar(1000, 0, attr) != SCA, NA", "~", []string{"S", "C", "A", "NA"}},
		{"projvar(1000, 0, hitflag) = MAF", "", []string{"H", "L", "A", "F"}},
		{"projvar(1000, 0, guardflag) != HA", "~", []string{"H", "A"}},
	}
	var b strings.Builder
	b.WriteString("[Statedef 0]\ntype = S\n")
	line := 2
	lines := map[int]int{}
	for i, c := range cases {
		b.WriteString(fmt.Sprintf("\n[State 0, %d]\ntype = VarSet\ntrigger1 = %s\nv = 1\nvalue = 1\n", i, c.src))
		lines[line+2] = i
		line += 6
	}
	dir := t.TempDir()
	files := map[string]string{
		"lit.def": "[Info]\nname = \"lit\"\nmugenversion = 1.0\n[Files]\ncmd = lit.cmd\ncns = lit.cns\nst = lit.cns\nstcommon = common1.cns\nanim = lit.air\n",
		"lit.cmd": "[Command]\nname = \"x\"\ncommand = x\ntime = 1\n\n[Statedef -1]\n",
		"lit.air": "[Begin Action 0]\n-1,-1, 0,0, 10\n",
		"lit.cns": b.String(),
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := vgCompile(t, filepath.Join(dir, "lit.def"))
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, st := range irc.States {
		for _, c := range st.Controllers {
			i, ok := lines[c.Line]
			if !ok || !strings.HasSuffix(c.File, "lit.cns") {
				continue
			}
			seen++
			var trig *ir.Node
			var find func(x *ir.Node)
			find = func(x *ir.Node) {
				if x == nil || trig != nil {
					return
				}
				if x.Kind == "Trigger" && x.Name == "projvar" {
					trig = x
					return
				}
				for _, k := range append(x.Kids, x.Body) {
					find(k)
				}
			}
			find(c.Trigger)
			want := cases[i]
			if trig == nil || len(trig.Kids) == 0 {
				t.Errorf("%q: no projvar trigger", want.src)
				continue
			}
			last := trig.Kids[len(trig.Kids)-1]
			if last.Kind != "Flags" || last.Form != want.form || strings.Join(last.Flags, " ") != strings.Join(want.flags, " ") {
				b, _ := json.Marshal(last)
				t.Errorf("%q: last argument %s, want Flags %v form %q", want.src, b, want.flags, want.form)
			}
		}
	}
	if seen != len(cases) {
		t.Errorf("found %d of %d controllers", seen, len(cases))
	}
}

// TestTrigFlagAudit: every opcode the decoder reads a number immediate for is a trigger flag (vgTrigFlagValues, from
// cut/gen's audit) or one of the kinds whose immediate is not a flag. A trigger whose packed operand the audit misses
// (as it missed TeamMode's before it read every typed constant) fails here.
func TestTrigFlagAudit(t *testing.T) {
	notFlags := map[string]string{
		"int8": "a literal", "int": "a literal", "int64": "a literal", "float": "a literal",
		"jmp8": "a jump", "jnz8": "a jump", "jsf8": "a jump", "jz8": "a jump",
		"localvar": "a local variable's index",
	}
	for _, e := range vgOpTable() {
		num := false
		for _, k := range vgImmKinds(e.eff.name) {
			num = num || k != "str"
		}
		_, flag := vgTrigFlagValues[e.eff.name]
		if num && !flag && notFlags[e.eff.name] == "" {
			t.Errorf("%s reads %v and is neither a trigger flag nor a known immediate", e.eff.name, vgImmKinds(e.eff.name))
		}
		if flag && notFlags[e.eff.name] != "" {
			t.Errorf("%s is a trigger flag and %s", e.eff.name, notFlags[e.eff.name])
		}
	}
}
