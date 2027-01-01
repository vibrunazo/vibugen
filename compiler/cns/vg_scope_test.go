//go:build go1.22

package cns

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// TestScope compiles vgscope, which uses one of each thing outside MUGEN 1.1's documentation the scope check knows
// (an IKEMEN GO controller, parameter, flag value, trigger, constant, redirect, command key and command setting, and
// a Statedef velset's third value that is not 0), and on a ReversalDef one of IKEMEN GO's HitDef parameters, which the accepted
// ReversalDef key does not cover, beside MUGEN's forms the check must leave be (P2Life, VarSet's var(n) = ..., a ~30
// charge). The configuration's common command file holds a command with IKEMEN GO's button and setting, which must
// not be reported. Each use is expected at the line that writes it: IKEMEN GO's own AssertSpecial flags in the
// parameter each is stored in, and MUGEN's own (timerfreeze, intro, NT, ST and HT alone, and the AA, AT and AP
// spellings) not at all. The fixture also uses each of the 17 keys the owner accepted (plan D11) and one of each
// relation by which keys are accepted with them by family, none of which may be reported, and each of which the check
// must give at its line once its state is taken away: a key spelled otherwise than the check spells it, or a line the
// check no longer reads, fails here. VelAdd's z, which no family reaches, is reported.
func TestScope(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "tests", "synthetic-fixtures", "vgscope")
	r := vgCompile(t, filepath.Join(dir, "vgscope.def"))
	lineOf := func(file, text string) int {
		b, err := os.ReadFile(filepath.Join("testdata", dir, file))
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(b), "\n") {
			if strings.TrimSpace(l) == text {
				return i + 1
			}
		}
		t.Fatalf("%s: no line %q", file, text)
		return 0
	}
	want := []ScopeUse{
		{"statedef:velset.z", "out", "vgscope.cns", lineOf("vgscope.cns", "velset = 0, 0, 0.5")},
		{"value:hitdef.guardflag.d", "out", "vgscope.cns", lineOf("vgscope.cns", "guardflag = MD")},
		{"value:assertspecial.flag.animfreeze", "out", "vgscope.cns", lineOf("vgscope.cns", "flag2 = animfreeze")},
		{"trig:const.vg.custom", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger1 = const(vg.custom) = 0")},
		{"trig:const.data.dizzypoints", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = const(data.dizzypoints) = 0")},
		{"cmdkey:d", "out", "vgscope.cmd", lineOf("vgscope.cmd", "command = d")},
		{"cmdset:buffer.hitpause", "out", "vgscope.cmd", lineOf("vgscope.cmd", "buffer.hitpause = 0")},
		{"ctrl:redlifeadd", "out", "vgscope.cns", lineOf("vgscope.cns", "[State 200, an IKEMEN GO controller]")},
		{"param:hitdef.redlife", "out", "vgscope.cns", lineOf("vgscope.cns", "redlife = 10")},
		{"param:reversaldef.redlife", "out", "vgscope.cns", lineOf("vgscope.cns", "redlife = 20")},
		{"trig:roundtime", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = roundtime < 0")},
		{"redirect:stateowner", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger1 = stateowner, time = 4")},
		{"redirect:p2", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = p2, life < 0")},
		{"value:assertspecial.flag_g.globalnoko", "out", "vgscope.cns", lineOf("vgscope.cns", "flag = globalnoko")},
		{"value:assertspecial.flag.animatehitpause", "out", "vgscope.cns", lineOf("vgscope.cns", "flag2 = animatehitpause")},
		{"param:veladd.z", "out", "vgscope.cns", lineOf("vgscope.cns", "z = 2")},
		{"trig:teammode.tag", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger1 = teammode = tag")},
		{"cmdkey:d", "out", "vgscope.cmd", lineOf("vgscope.cmd", "d = d")},
		{"cmdkey:w", "out", "vgscope.cmd", lineOf("vgscope.cmd", "y = w")},
		{"cmdset:steptime", "out", "vgscope.cmd", lineOf("vgscope.cmd", "command.steptime = 2")},
		{"cmdkey:m", "out", "vgscope.cmd", lineOf("vgscope.cmd", "m = a")},
		{"constkey:data.dizzypoints", "open", "vgscope.cns", lineOf("vgscope.cns", "dizzypoints = 900")},
		{"constkey:constants", "open", "vgscope.cns", lineOf("vgscope.cns", "[Constants]")},
	}
	tag := false
	for _, c := range r.Character.Commands {
		tag = tag || string(c.Name) == "vg tag"
	}
	if !tag {
		t.Errorf("the configuration's command vg tag was not compiled")
	}
	got := map[ScopeUse]bool{}
	for _, u := range r.Scope {
		u.File = filepath.Base(u.File)
		got[u] = true
	}
	for _, u := range want {
		if !got[u] {
			t.Errorf("not reported: %s %s", u.State, u)
		}
		delete(got, u)
	}
	for u := range got {
		t.Errorf("reported and not expected: %s %s", u.State, u)
	}

	// The owner's 17 (docs/scope-table.md, "Decided by the owner, plan D11"), ctrl:reversaldef by one of the
	// parameters it covers; then the keys accepted with them by family ("Accepted by family"), one of each relation.
	accepted := []struct{ key, text string }{
		{"param:reversaldef.attr", "attr = S, NT"},
		{"param:reversaldef.sprpriority", "sprpriority = 3"},
		{"param:velset.z", "z = 0"},
		{"param:velmul.z", "z = 1"},
		{"param:varset.sysvar(n)", "sysvar(0) = 1"},
		{"param:varset.sysfvar(n)", "sysfvar(0) = 1.0"},
		{"param:varadd.sysvar(n)", "sysvar(1) = 1"},
		{"param:varadd.sysfvar(n)", "sysfvar(1) = 1.0"},
		{"param:parentvarset.sysvar(n)", "sysvar(2) = 1"},
		{"param:parentvarset.sysfvar(n)", "sysfvar(2) = 1.0"},
		{"param:parentvaradd.sysvar(n)", "sysvar(3) = 1"},
		{"param:parentvaradd.sysfvar(n)", "sysfvar(3) = 1.0"},
		{"param:explod.velocity", "velocity = 1, 0"},
		{"param:explod.under", "under = 1"},
		{"param:hitdef.sprpriority", "sprpriority = 2"},
		{"value:hitdef.guardflag.f", "guardflag = HF"},
		{"value:projectile.hitflag.p", "hitflag = MAFP"},
		{"param:projectile.sprpriority", "sprpriority = 4"},
		{"param:modifyexplod.velocity", "velocity = 2, 0"},
		{"param:modifyexplod.under", "under = 0"},
		{"value:projectile.guardflag.f", "guardflag = HAF"},
		{"value:hitdef.hitflag.p", "hitflag = HAP"},
		{"value:reversaldef.hitflag.p", "hitflag = LP"},
		{"value:reversaldef.guardflag.f", "guardflag = LF"},
	}
	var ch ir.Character
	if err := json.Unmarshal(r.IR, &ch); err != nil {
		t.Fatal(err)
	}
	for _, a := range accepted {
		if s := vgScopeStates[a.key]; s != "in" {
			t.Errorf("%s: state %q, not in", a.key, s)
			continue
		}
		u := ScopeUse{a.key, "out", "vgscope.cns", lineOf("vgscope.cns", a.text)}
		delete(vgScopeStates, a.key)
		found := false
		for _, g := range vgScopeCheck(&ch) {
			g.File = filepath.Base(g.File)
			found = found || g == u
		}
		vgScopeStates[a.key] = "in"
		if !found {
			t.Errorf("without its state, not reported: %s", u)
		}
	}
}

// TestScopeStatedefKeys: IKEMEN GO v1.0.0's Statedef compiler reads only the 13 keys MUGEN documents, so no character
// can write one of IKEMEN GO's; the check is given one directly.
func TestScopeStatedefKeys(t *testing.T) {
	ch := &ir.Character{States: []ir.State{{Origin: "character", File: "x.cns", Line: 1, DefSource: []ir.SourceLine{
		{Key: "type", Line: 2, Kept: true, Read: true}, {Key: "priority", Line: 3, Kept: true, Read: true},
		{Key: "juggle", Line: 4, Kept: true, Read: true}}}}}
	got := vgScopeCheck(ch)
	if len(got) != 1 || got[0] != (ScopeUse{"statedef:priority", "out", "x.cns", 3}) {
		t.Errorf("got %v", got)
	}
	ch.States[0].Origin = "configuration"
	if got := vgScopeCheck(ch); len(got) != 0 {
		t.Errorf("configuration: got %v", got)
	}
}

// TestScopeTrigFlags: a MUGEN trigger's flag value beyond those MUGEN documents is reported by the trigger and the
// value. From source only TeamMode's tag reaches it (vgscope); IKEMEN GO's parser takes only MUGEN's letters for
// StateType and MoveType and only spellings of documented members for HitDefAttr, so the check is given the IR
// directly. IsAsserted, IKEMEN GO's own, is reported by its name alone: its flags are no argument.
func TestScopeTrigFlags(t *testing.T) {
	trig := func(name, op string, ikemen bool, flags ...string) *ir.Node {
		return &ir.Node{Kind: "Trigger", Name: name, IkemenOnly: ikemen, Flags: flags, From: &ir.From{Op: op}}
	}
	ch := &ir.Character{States: []ir.State{{Origin: "character", File: "x.cns", Line: 1, Controllers: []ir.Controller{
		{Origin: "character", Type: "null", File: "x.cns", Line: 2, Block: ir.Block{Trigger: trig("StateType", "statetype", false, "U")}},
		{Origin: "character", Type: "null", File: "x.cns", Line: 3, Block: ir.Block{Trigger: trig("MoveType", "movetype", false, "A")}},
		{Origin: "character", Type: "null", File: "x.cns", Line: 4, Block: ir.Block{Trigger: trig("isasserted", "ex_isassertedglobal", true, "intro")}},
	}}}}
	got := vgScopeCheck(ch)
	want := []ScopeUse{{"trig:statetype.u", "out", "x.cns", 2}, {"trig:isasserted", "out", "x.cns", 4}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v", got, want)
	}
}
