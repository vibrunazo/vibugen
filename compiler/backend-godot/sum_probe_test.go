//go:build go1.22

package godot

import "testing"

// TestSumProbe: probes 85 and 86 (oracle/probes/p85-one-of-two.md, p86-one-of-two-again.md) on the runtime in the three forms: a value that is
// one of two, added to a variable, a helper's player's variable or a velocity, multiplied with a velocity or by the character's scale, beside
// other operators, and with one of two inside it. The written code must put it in brackets.
func TestSumProbe(t *testing.T) {
	needGodot(t)
	for run, name := range map[string]string{"p85": "vgsum", "p86": "vgvel"} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			ch, bc, err := compileChild(t, withCommon(t, "vgsum", name+".def"))
			if err != nil {
				t.Fatal(err)
			}
			probeScenario(t, run, []string{name, name}, map[string]*pushChar{name: {ch: ch, bc: bc, skip: commonSkip(t, ch)}}, -1)
		})
	}
}
