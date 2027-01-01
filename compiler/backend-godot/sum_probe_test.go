//go:build go1.22

package godot

import "testing"

// TestSumProbe: probe 85 (oracle/probes/p85-one-of-two.md) on the runtime in the three forms: a VarAdd, a helper's ParentVarAdd and an
// Offset of a value that is one of two, which the written code must put in brackets.
func TestSumProbe(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, withCommon(t, "vgsum", "vgsum.def"))
	if err != nil {
		t.Fatal(err)
	}
	probeScenario(t, "p85", []string{"vgsum", "vgsum"}, map[string]*pushChar{"vgsum": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}, -1)
}
