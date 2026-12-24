//go:build go1.22

package godot

import (
	"path/filepath"
	"testing"
)

// TestExplodProbe: probe 69 (oracle/probes/p69-explods.md) on the runtime in the three forms, an IKEMEN GO character and a MUGEN
// one of different localcoords: which explods there are on every tick, what NumExplod gives of them before and after the tick's
// states (in the variables), what making one draws, the ground's dust, and a fall's shake as GetHitVar reads it (p69); and the
// explods that never end through a KO, and none of them in the round after it (p69r).
func TestExplodProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgexplod", "vgexploda.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgexploda", "vgexplodb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, run := range []string{"p69", "p69r"} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, []string{"vgexploda", "vgexplodb"}, chars, -1)
		})
	}
}
