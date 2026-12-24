//go:build go1.22

package godot

import (
	"path/filepath"
	"testing"
)

// TestReversalDefProbe: probe 71 (oracle/probes/p71-reversaldef.md) on the runtime in the three forms, a MUGEN 1.1 character and a
// 1.0 one of different localcoords, each as the one that strikes (p71, p71x): which blow a ReversalDef reverses, what that
// does to both, the pauses, the times neither can be hit, and the targets. p71k: one reversed as a round ends, into the next.
func TestReversalDefProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgrev", "vgreva.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgreva", "vgrevb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p71": {"vgreva", "vgrevb"}, "p71x": {"vgrevb", "vgreva"}, "p71k": {"vgreva", "vgrevb"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}
