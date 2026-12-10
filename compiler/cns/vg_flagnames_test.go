package main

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
