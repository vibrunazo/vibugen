package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// TestScope compiles vgscope, which uses one of each thing outside MUGEN 1.1's documentation the scope check knows
// (an IKEMEN GO controller, parameter, flag value, trigger, constant, redirect, command key and command setting, and
// a Statedef velset's third value), two open keys, and on a
// ReversalDef one of IKEMEN GO's HitDef parameters, which the open ReversalDef decision does not cover, beside
// MUGEN's forms the check must leave be (P2Life, VarSet's var(n) = ..., a ~30 charge). The configuration's common
// command file holds a command with IKEMEN GO's button and setting, which must not be reported. Each use is expected
// at the line that writes it.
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
	want := []vgScopeUse{
		{"statedef:velset.z", "out", "vgscope.cns", lineOf("vgscope.cns", "velset = 0, 0, 0")},
		{"value:hitdef.guardflag.d", "out", "vgscope.cns", lineOf("vgscope.cns", "guardflag = MD")},
		{"value:assertspecial.flag.animfreeze", "out", "vgscope.cns", lineOf("vgscope.cns", "flag2 = animfreeze")},
		{"trig:const.vg.custom", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger1 = const(vg.custom) = 0")},
		{"trig:const.data.dizzypoints", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = const(data.dizzypoints) = 0")},
		{"cmdkey:d", "out", "vgscope.cmd", lineOf("vgscope.cmd", "command = d")},
		{"cmdset:buffer.hitpause", "out", "vgscope.cmd", lineOf("vgscope.cmd", "buffer.hitpause = 0")},
		{"ctrl:redlifeadd", "out", "vgscope.cns", lineOf("vgscope.cns", "[State 200, an IKEMEN GO controller]")},
		{"param:hitdef.redlife", "out", "vgscope.cns", lineOf("vgscope.cns", "redlife = 10")},
		{"param:reversaldef.attr", "open", "vgscope.cns", lineOf("vgscope.cns", "attr = S, NT")},
		{"param:reversaldef.redlife", "out", "vgscope.cns", lineOf("vgscope.cns", "redlife = 20")},
		{"param:velset.z", "open", "vgscope.cns", lineOf("vgscope.cns", "z = 0")},
		{"trig:roundtime", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = roundtime < 0")},
		{"redirect:stateowner", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger1 = stateowner, time = 4")},
		{"redirect:p2", "out", "vgscope.cns", lineOf("vgscope.cns", "trigger2 = p2, life < 0")},
	}
	tag := false
	for _, c := range r.Character.Commands {
		tag = tag || string(c.Name) == "vg tag"
	}
	if !tag {
		t.Errorf("the configuration's command vg tag was not compiled")
	}
	got := map[vgScopeUse]bool{}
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
}

// TestScopeStatedefKeys: IKEMEN GO v1.0.0's Statedef compiler reads only the 13 keys MUGEN documents, so no character
// can write one of IKEMEN GO's; the check is given one directly.
func TestScopeStatedefKeys(t *testing.T) {
	ch := &ir.Character{States: []ir.State{{Origin: "character", File: "x.cns", Line: 1, DefSource: []ir.SourceLine{
		{Key: "type", Line: 2, Kept: true, Read: true}, {Key: "priority", Line: 3, Kept: true, Read: true},
		{Key: "juggle", Line: 4, Kept: true, Read: true}}}}}
	got := vgScopeCheck(ch)
	if len(got) != 1 || got[0] != (vgScopeUse{"statedef:priority", "out", "x.cns", 3}) {
		t.Errorf("got %v", got)
	}
	ch.States[0].Origin = "configuration"
	if got := vgScopeCheck(ch); len(got) != 0 {
		t.Errorf("configuration: got %v", got)
	}
}
