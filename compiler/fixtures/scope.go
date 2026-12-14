//go:build go1.22

package fixtures

import "strings"

// ScopeAllowed is the one list of the synthetic fixtures (tests/synthetic-fixtures) that use what is outside goal 2's
// scope (docs/scope-table.md: IKEMEN GO's own controllers, parameters, triggers and keys), each .def by its file name,
// with the keys it may use: an exact key, or a family of keys ending in "*". Every other fixture compiles with no use
// outside the scope, and the tests' compiles fail on any use this list does not allow (compiler/cns's
// TestSyntheticFixtures, compiler/backend-godot's compile). An exact key listed and no longer used fails too, so the
// list holds what the fixtures use, no more. Written for vibugen.
var ScopeAllowed = map[string][]string{
	// probe 14's: reads the third axis, the triggers Pos z and Vel z; kept as written, since its traces are stored
	"ord.def": {"trig:pos.z", "trig:vel.z"},
	// the scope check's own fixture: one use of each kind of key outside the scope
	"vgscope.def": {"cmdkey:d", "cmdkey:m", "cmdkey:w", "cmdset:buffer.hitpause", "cmdset:steptime",
		"ctrl:redlifeadd", "param:hitdef.redlife", "param:reversaldef.redlife", "param:veladd.z", "redirect:p2",
		"redirect:stateowner", "statedef:velset.z", "trig:const.data.dizzypoints", "trig:const.vg.custom",
		"trig:roundtime", "trig:teammode.tag", "value:assertspecial.flag.animatehitpause",
		"value:assertspecial.flag.animfreeze", "value:assertspecial.flag_g.globalnoko", "value:hitdef.guardflag.d"},
	// probe 48's: buttons d, w and m, IKEMEN GO's own, send three of its states (written so by mistake: kept, since its
	// traces are stored)
	"vgedge.def":    {"cmdkey:d", "cmdkey:m", "cmdkey:w"},
	"vgedge640.def": {"cmdkey:d", "cmdkey:m", "cmdkey:w"},
	// the unported rule's fixture: the command keys the runtime refuses when written
	"vgunported.def": {"cmdkey:/time", "cmdkey:L", "cmdkey:|"},
	// probe 27's: reads every constant IKEMEN GO loads, those MUGEN 1.1 does not name included
	"vgconst.def":          {"trig:const.*"},
	"vgconst-bola.def":     {"trig:const.*"},
	"vgconst-empty.def":    {"trig:const.*"},
	"vgconst-empty640.def": {"trig:const.*"},
	"vgconst-lang.def":     {"trig:const.*"},
	"vgconst-old.def":      {"trig:const.*"},
}

// ScopeAllows tells whether the fixture def (a .def's file name) may use key, a use outside the scope.
func ScopeAllows(def, key string) bool {
	for _, k := range ScopeAllowed[def] {
		if k == key || strings.HasSuffix(k, "*") && strings.HasPrefix(key, strings.TrimSuffix(k, "*")) {
			return true
		}
	}
	return false
}
