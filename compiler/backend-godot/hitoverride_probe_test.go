//go:build go1.22

package godot

import (
	"path/filepath"
	"testing"
)

// TestHitOverrideProbe: probe 70 (oracle/probes/p70-hitoverride.md) on the runtime in the three forms, an IKEMEN GO character and a
// MUGEN 1.0 one of different localcoords, each as the one that strikes (p70, p70x): which slot takes a blow, what the blow
// does to both, the state it leads to and the damage that waits for that state's move type. p70k: the slots through a round's end.
func TestHitOverrideProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgslot", "vgslota.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgslota", "vgslotb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p70": {"vgslota", "vgslotb"}, "p70x": {"vgslotb", "vgslota"}, "p70k": {"vgslota", "vgslotb"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}
