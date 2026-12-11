//go:build go1.22

package cns

// The test of the IR's names: compile every trigger and controller MUGEN 1.1 documents, with each documented argument
// and parameter, from synthetic source written from vgMugenTrigs and vgMugenParams (the scope table's MUGEN columns),
// and require the IR to name each by MUGEN's name, not as IKEMEN GO's. The round trip tests that the IR loses nothing;
// this tests that it names things right.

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

// How a trigger is written, where it is not its bare name or Name(arg). The expression must run, not fold.
var vgTrigForms = map[string]string{
	"Var": "var(1)", "FVar": "fvar(1)", "SysVar": "sysvar(1)", "SysFVar": "sysfvar(1)",
	"IfElse": "ifelse(life > 0, 1, 2)", "Cond": "cond(life > 0, 1, 2)",
	"AnimElemNo": "animelemno(0)", "AnimElemTime": "animelemtime(1)", "AnimExist": "animexist(0)",
	"SelfAnimExist": "selfanimexist(0)", "PlayerIDExist": "playeridexist(0)",
	"ProjCancelTime": "projcanceltime(0)", "ProjContactTime": "projcontacttime(0)",
	"ProjGuardedTime": "projguardedtime(0)", "ProjHitTime": "projhittime(0)",
	"NumExplod": "numexplod(1)", "NumHelper": "numhelper(1)", "NumProjID": "numprojid(1)", "NumTarget": "numtarget(1)",
	"AuthorName": `authorname = "x"`, "Name": `name = "x"`, "P1Name": `p1name = "x"`, "P2Name": `p2name = "x"`,
	"P3Name": `p3name = "x"`, "P4Name": `p4name = "x"`, "Command": `command = "x"`,
	"HitDefAttr": "hitdefattr = SCA, NA", "MoveType": "movetype = A", "P2MoveType": "p2movetype = A",
	"StateType": "statetype = S", "P2StateType": "p2statetype = S",
	"AnimElem": "animelem = 1", "TimeMod": "timemod = 2, 1",
	"ProjContact": "projcontact = 1", "ProjGuarded": "projguarded = 1", "ProjHit": "projhit = 1",
	"Const240p": "const240p(1)", "Const480p": "const480p(1)", "Const720p": "const720p(1)",
	"Abs": "abs(life)", "Exp": "exp(life)", "Ln": "ln(life)", "Log": "log(2, life)", "Cos": "cos(life)",
	"Sin": "sin(life)", "Tan": "tan(life)", "Acos": "acos(life)", "Asin": "asin(life)", "Atan": "atan(life)",
	"Floor": "floor(life)", "Ceil": "ceil(life)", "IsHelper": "ishelper(1)",
}

// Triggers MUGEN 1.1 documents with an argument written after the name, not in parentheses.
var vgTrigComponents = map[string]bool{"Pos": true, "Vel": true, "HitVel": true, "ScreenPos": true, "CameraPos": true,
	"P2Dist": true, "P2BodyDist": true, "RootDist": true, "ParentDist": true}

// What a trigger lifts to where that is not a Trigger of its own name: the IR's name, as ir-spec.md section 5 says.
var vgTrigLifts = map[string]string{
	"Var": "kind Var", "FVar": "kind FVar", "SysVar": "kind SysVar", "SysFVar": "kind SysFVar",
	"IfElse": "kind IfElse", "Cond": "kind Cond", "Pi": "kind Float", "E": "kind Float",
	"AnimElem": "AnimElemTime", "TimeMod": "Time", "ProjContact": "ProjContactTime",
	"ProjGuarded": "ProjGuardedTime", "ProjHit": "ProjHitTime",
	"P2Life": "Life", "P2StateNo": "StateNo", "P2MoveType": "MoveType", "P2StateType": "StateType",
	"P1Name": "Name", // the same trigger as Name: one opcode
}

// How a parameter is written, where 1 will not do.
var vgParamForms = map[string]string{
	"attr": "S, NA", "reversal.attr": "S, NA", "value2": "S, NA", "hitflag": "MAF", "guardflag": "MA",
	"add": "1, 1, 1", "mul": "256, 256, 256", "sinadd": "1, 1, 1, 1", "paladd": "1, 1, 1", "palmul": "1, 1, 1",
	"palbright": "1, 1, 1", "palcontrast": "1, 1, 1", "palpostbright": "1, 1, 1", "pos": "0, 0", "vel": "0, 0",
	"accel": "0, 0", "random": "0, 0", "scale": "1, 1", "velocity": "0, 0", "air.velocity": "0, 0",
	"airguard.velocity": "0, 0", "down.velocity": "0, 0", "sparkxy": "0, 0", "shadow": "0, 0, 0",
	"size.head.pos": "0, 0", "size.mid.pos": "0, 0", "offset": "0, 0", "edge": "1, 1", "player": "1, 1",
	"remappal": "1, 1", "source": "1, 1", "dest": "1, 1", "pos2": "0, 0", "movecamera": "1, 1", "hitsound": "1, 0",
	"guardsound": "1, 0", "fall.envshake.ampl": "1", "p1sprpriority": "1",
	"animtype": "Light", "air.animtype": "Light", "fall.animtype": "Light", "ground.type": "High", "air.type": "High",
	"postype": "p1", "trans": "add", "space": "screen", "affectteam": "E", "helpertype": "normal",
	"name": `"x"`, "text": `"x"`, "priority": "4, Hit", "waveform": "sine", "statetype": "S", "movetype": "I",
	"physics": "N", "flag": "nowalk", "flag2": "nowalk", "flag3": "nowalk", "range": "0, 10",
}

// The flags each written flag text must come back as: the IR's names for what the reader packs.
var vgFlagExpect = map[string][]string{
	"attr": {"S", "NA"}, "reversal.attr": {"S", "NA"}, "value2": {"S", "NA"}, "hitflag": {"H", "L", "A", "F"},
	"guardflag": {"H", "L", "A"}, "animtype": {"Light"}, "air.animtype": {"Light"}, "fall.animtype": {"Light"},
	"ground.type": {"High"}, "air.type": {"High"}, "postype": {"P1"}, "trans": {"add"}, "space": {"screen"},
	"priority": {"Hit"}, "statetype": {"S"}, "movetype": {"I"}, "physics": {"N"}, "flag": {"nowalk"},
	"flag2": {"nowalk"}, "flag3": {"nowalk"},
}

// Values a controller's parameter takes there, where its name means something else elsewhere.
var vgCtrlParamForms = map[string]map[string]string{
	"HitBy": {"value": "S, NA"}, "NotHitBy": {"value": "S, NA"}, "HitOverride": {"attr": "S, NA"},
	"EnvColor": {"value": "255, 255, 255"}, "Width": {"value": "1, 1"}, "PlaySnd": {"value": "1, 0"},
	"HitFallSet": {"value": "1"}, "TargetBind": {"pos": "0, 0"}, "BindToTarget": {"pos": "0, 0, Foot"},
}

// Groups of parameters a controller takes one at a time: each group goes in a section of its own.
var vgExclusive = map[string][][]string{
	"VarSet": {{"v"}, {"fv"}}, "VarAdd": {{"v"}, {"fv"}}, "ParentVarSet": {{"v"}, {"fv"}},
	"ParentVarAdd": {{"v"}, {"fv"}}, "VarRangeSet": {{"value"}, {"fvalue"}}, "HitBy": {{"value"}, {"value2"}},
	"NotHitBy": {{"value"}, {"value2"}}, "AfterImageTime": {{"time"}, {"value"}},
	"ExplodBindTime": {{"time"}, {"value"}}, "SndPan": {{"pan"}, {"abspan"}},
	"Width": {{"edge", "player"}, {"value"}}, // IKEMEN GO reads value only without edge and player
}

// VarSet's alternate syntax, which MUGEN 1.1 documents for VarSet: a variable as the key.
var vgVarSetAlternates = []string{"var(1) = 1", "fvar(1) = 1.5"}

// MUGEN 1.1's redirect keywords (docs/cns.html), each with and without its id where it takes one.
var vgRedirectForms = map[string][]string{"parent": {"parent"}, "root": {"root"}, "helper": {"helper", "helper(1)"},
	"target": {"target", "target(1)"}, "partner": {"partner"}, "enemy": {"enemy", "enemy(1)"},
	"enemynear": {"enemynear", "enemynear(1)"}, "playerid": {"playerid(1)"}}

// The [Statedef] parameters MUGEN 1.1 documents (docs/cns.html), and how each is written.
var vgStatedefForms = [][2]string{{"type", "S"}, {"movetype", "I"}, {"physics", "N"}, {"anim", "0"}, {"velset", "0, 0"},
	{"ctrl", "1"}, {"poweradd", "1"}, {"juggle", "1"}, {"facep2", "1"}, {"hitdefpersist", "1"},
	{"movehitpersist", "1"}, {"hitcountpersist", "1"}, {"sprpriority", "1"}}

type vgNameCase struct {
	line            int
	what, src, want string
}

// vgNamesSource writes the character: state 1000 holds a VarSet per trigger form, state 1001 a section per controller.
func vgNamesSource() (string, []vgNameCase) {
	var b strings.Builder
	line := 1
	w := func(s string) {
		b.WriteString(s + "\n")
		line += strings.Count(s, "\n") + 1
	}
	w("[Data]\nlife = 1000\npower = 3000\n[Size]\n[Velocity]\n[Movement]\n\n[Statedef 1000]\ntype = S\nanim = 0")
	var cases []vgNameCase
	var names []string
	for n := range vgMugenTrigs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		args := vgMugenTrigs[n]
		forms := map[string]string{} // argument -> source
		switch {
		case len(args) == 0:
			f, ok := vgTrigForms[n]
			if !ok {
				f = strings.ToLower(n)
			}
			forms[""] = f
		case vgTrigComponents[n]:
			for _, a := range args {
				forms[a] = strings.ToLower(n) + " " + a
			}
		case n == "TeamMode":
			for _, a := range args {
				forms[a] = "teammode = " + a
			}
		case n == "StageVar":
			for _, a := range args {
				forms[a] = "stagevar(" + a + `) = "x"`
			}
		default:
			for _, a := range args {
				forms[a] = strings.ToLower(n) + "(" + a + ")"
			}
		}
		var as []string
		for a := range forms {
			as = append(as, a)
		}
		sort.Strings(as)
		for _, a := range as {
			want := n
			if l, ok := vgTrigLifts[n]; ok {
				want = l
			}
			if a != "" && n != "TeamMode" {
				want += "(" + a + ")"
			}
			w("")
			cases = append(cases, vgNameCase{line: line, what: "trigger " + n + argTextT(a), src: forms[a], want: want})
			// into a float variable: Pi and E fold to literals, which an int variable would cut
			w(fmt.Sprintf("[State 1000, t]\ntype = VarSet\ntrigger1 = 1\nfv = 1\nvalue = %s", forms[a]))
		}
	}
	var rds []string
	for k := range vgRedirectForms {
		rds = append(rds, k)
	}
	sort.Strings(rds)
	for _, k := range rds {
		for _, f := range vgRedirectForms[k] {
			w("")
			cases = append(cases, vgNameCase{line: line, what: "redirect " + f, src: f + ", life", want: "redirect " + k})
			w(fmt.Sprintf("[State 1000, r]\ntype = VarSet\ntrigger1 = 1\nfv = 1\nvalue = %s, life", f))
		}
	}
	for _, c := range []string{"VarSet", "VarAdd", "ParentVarSet", "ParentVarAdd"} {
		for _, a := range vgVarSetAlternates {
			w("")
			cases = append(cases, vgNameCase{line: line, what: "controller " + c + " " + a, want: c, src: a})
			w(fmt.Sprintf("[State 1001, a]\ntype = %s\ntrigger1 = 1\n%s", c, a))
		}
	}
	sd := "\n[Statedef 1002]"
	for _, kv := range vgStatedefForms {
		sd += "\n" + kv[0] + " = " + kv[1]
	}
	w(sd)
	w("\n[Statedef 1001]\ntype = S")
	var ctrls []string
	for c := range vgMugenParams {
		ctrls = append(ctrls, c)
	}
	sort.Strings(ctrls)
	for _, c := range ctrls {
		ps := vgMugenParams[c]
		excl := map[string]bool{}
		for _, g := range vgExclusive[c] {
			for _, p := range g {
				excl[p] = true
			}
		}
		var sections [][]string
		var common []string
		for _, p := range ps {
			if !excl[p] {
				common = append(common, p)
			}
		}
		if len(vgExclusive[c]) == 0 {
			sections = [][]string{common}
		}
		for _, g := range vgExclusive[c] {
			sec := append([]string{}, common...)
			for _, p := range g {
				if vgContains(ps, p) {
					sec = append(sec, p)
				}
			}
			if len(sec) > len(common) {
				sections = append(sections, sec)
			}
		}
		for _, sec := range sections {
			w("")
			cases = append(cases, vgNameCase{line: line, what: "controller " + c, want: c, src: strings.Join(sec, ",")})
			body := fmt.Sprintf("[State 1001, c]\ntype = %s\ntrigger1 = 1", c)
			for _, p := range sec {
				v, ok := vgCtrlParamForms[c][p]
				if !ok {
					if v, ok = vgParamForms[p]; !ok {
						// palfx.add is written as add is
						if v, ok = vgParamForms[p[strings.LastIndex(p, ".")+1:]]; !ok {
							v = "1"
						}
					}
				}
				body += "\n" + p + " = " + v
			}
			w(body)
		}
	}
	return b.String(), cases
}

func argTextT(a string) string {
	if a == "" {
		return ""
	}
	return "(" + a + ")"
}

func vgContains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// vgFindName says whether an expression holds the node a case wants, unflagged: "kind X", or a trigger Name(arg).
func vgFindName(x *ir.Node, want string) (found, flagged bool) {
	if x == nil {
		return
	}
	switch {
	case strings.HasPrefix(want, "kind "):
		if x.Kind == want[5:] {
			return true, false
		}
	case strings.HasPrefix(want, "redirect "):
		if x.Kind == "Redirect" && x.Name == want[9:] {
			return true, false
		}
	case x.Kind == "Trigger":
		got := x.Name + argTextT(x.Arg)
		if strings.EqualFold(got, want) {
			return true, x.IkemenOnly
		}
		// Const of a name IKEMEN GO looks up: the name is its text
		if x.Arg == "" && len(x.Text) == 1 && strings.EqualFold(x.Name+argTextT(string(x.Text[0])), want) {
			return true, x.IkemenOnly
		}
	}
	for _, k := range append(x.Kids, x.Body) {
		if f, fl := vgFindName(k, want); f {
			return f, fl
		}
	}
	return
}

func TestMugenNames(t *testing.T) {
	src, cases := vgNamesSource()
	dir := os.Getenv("VG_NAMES_DIR") // to write the character somewhere to read
	if dir == "" {
		dir = t.TempDir()
	}
	files := map[string]string{
		"names.def": "[Info]\nname = \"names\"\nmugenversion = 1.0\n[Files]\ncmd = names.cmd\ncns = names.cns\nst = names.cns\nstcommon = common1.cns\nanim = names.air\n",
		"names.cmd": "[Command]\nname = \"x\"\ncommand = x\ntime = 1\n\n[Statedef -1]\n",
		"names.air": "[Begin Action 0]\n-1,-1, 0,0, 10\n",
		"names.cns": src,
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := vgCompile(t, filepath.Join(dir, "names.def"))
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	byLine := map[int]*ir.Controller{}
	for si := range irc.States {
		for ci := range irc.States[si].Controllers {
			c := &irc.States[si].Controllers[ci]
			if strings.HasSuffix(c.File, "names.cns") {
				byLine[c.Line] = c
			}
		}
	}
	trig, trigOK, ctrl, ctrlOK := 0, 0, 0, 0
	for _, k := range cases {
		c := byLine[k.line]
		if c == nil {
			t.Errorf("%s: no controller at line %d", k.what, k.line)
			continue
		}
		if strings.HasPrefix(k.what, "trigger") || strings.HasPrefix(k.what, "redirect") {
			trig++
			var expr *ir.Node
			for _, p := range c.Params {
				if p.Name == "value" && len(p.Values) == 1 {
					expr = p.Values[0].Expr
				}
			}
			found, flagged := vgFindName(expr, k.want)
			switch {
			case !found:
				b, _ := json.Marshal(expr)
				t.Errorf("%s (%s): no %s in %.300s", k.what, k.src, k.want, b)
			case flagged:
				t.Errorf("%s (%s): %s is flagged as IKEMEN GO's only", k.what, k.src, k.want)
			default:
				trigOK++
			}
			continue
		}
		ctrl++
		ok := true
		if !strings.EqualFold(c.Type, k.want) || c.IkemenOnly {
			t.Errorf("%s: the IR names it %s (IKEMEN GO's only: %v)", k.what, c.Type, c.IkemenOnly)
			ok = false
		}
		written := map[string]bool{}
		for _, p := range c.Params {
			written[p.Key] = true
			for _, a := range p.Also {
				written[a.Key] = true
			}
		}
		for _, s := range c.Source {
			if s.Key == "type" || strings.HasPrefix(s.Key, "trigger") || s.Key == "persistent" || s.Key == "ignorehitpause" {
				continue
			}
			if !s.Read || !s.Kept {
				t.Errorf("%s: key %s (line %d) not read", k.what, s.Key, s.Line)
				ok = false
			}
			// the written bit: some stored parameter names the key
			if !written[s.Key] {
				t.Errorf("%s: key %s (line %d) is read, and no parameter says it was written", k.what, s.Key, s.Line)
				ok = false
			}
		}
		if ok {
			ctrlOK++
		}
	}
	// packed flags: each written flag text comes back as the names it stands for
	flagsOK, flagsTried := 0, 0
	for _, k := range cases {
		c := byLine[k.line]
		if c == nil || !strings.HasPrefix(k.what, "controller") {
			continue
		}
		for _, p := range c.Params {
			want, ok := vgFlagExpect[p.Key]
			if c.Type == "BindToTarget" && p.Key == "pos" {
				want, ok = []string{"F"}, true
			}
			if (c.Type == "HitBy" || c.Type == "NotHitBy") && p.Key == "value" {
				want, ok = []string{"S", "NA"}, true
			}
			if !ok {
				continue
			}
			var got *ir.Node
			for _, v := range p.Values {
				if v.Expr != nil && v.Expr.Kind == "Flags" {
					got = v.Expr
				}
			}
			if got == nil {
				continue // a key this controller stores without flags (StateTypeSet's value)
			}
			flagsTried++
			g := append([]string{}, got.Flags...)
			w := append([]string{}, want...)
			sort.Strings(g)
			sort.Strings(w)
			if strings.Join(g, ",") != strings.Join(w, ",") {
				t.Errorf("%s %s = %s: flags %v, want %v", c.Type, p.Key, k.src, got.Flags, want)
			} else {
				flagsOK++
			}
		}
	}
	// every flag key the source wrote was decoded somewhere
	if flagsTried < 40 {
		t.Errorf("only %d flag values decoded", flagsTried)
	}
	// the [Statedef]: every documented key read
	sdOK := 0
	for _, st := range irc.States {
		if st.No != 1002 {
			continue
		}
		read := map[string]bool{}
		for _, s := range st.DefSource {
			read[s.Key] = s.Read && s.Kept
		}
		for _, kv := range vgStatedefForms {
			if read[kv[0]] {
				sdOK++
			} else {
				t.Errorf("[Statedef] key %s not read", kv[0])
			}
		}
	}
	t.Logf("triggers, arguments and redirects: %d of %d named as MUGEN's; controller sections: %d of %d named, every "+
		"key read; [Statedef] keys: %d of %d read; flag values: %d of %d named as written", trigOK, trig, ctrlOK, ctrl,
		sdOK, len(vgStatedefForms), flagsOK, flagsTried)
}
