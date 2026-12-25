//go:build go1.22

package godot

import "testing"

// TestHitDefPersistProbe: probe 75 (oracle/probes/p75-hitdefpersist.md) on the runtime in the three forms: a Statedef's hitdefpersist by a
// number, by an expression and left out, a HitDef that hits from the next state, and one that has hit already, with hitonce and without.
func TestHitDefPersistProbe(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, withCommon(t, "vghdp", "vghdp.def"))
	if err != nil {
		t.Fatal(err)
	}
	probeScenario(t, "p75", []string{"vghdp", "vghdp"}, map[string]*pushChar{"vghdp": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}, -1)
}
