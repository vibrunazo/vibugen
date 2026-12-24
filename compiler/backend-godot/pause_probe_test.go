//go:build go1.22

package godot

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestPauseProbe: probe 67 (oracle/probes/p67-pauses.md) on the runtime in the three forms: Pause, SuperPause and HitAdd
// between an IKEMEN GO character and a MUGEN one of different localcoords, each the first player in one run (p67, p67s), and a
// round held by RoundNotOver whose last hit comes in a super pause, with the round after it (p67t); whose picture the boxes of a
// held character are (p67u); and the Width and the states -4 and +1 of a held one (p67v). Beside what every probe
// compares, PauseTime among it: each spark on every tick, the SuperPauses' included, against the headless build's X lines. Left
// out is the variable that keeps NumExplod, a trigger not ported yet.
func TestPauseProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgpause", "vgpausea.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgpausea", "vgpauseb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		skip := commonSkip(t, ch)
		for _, st := range ch.States {
			for _, c := range st.Controllers {
				if c.Header != nil && strings.HasSuffix(string(c.Header), ", its explods]") {
					skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "NumExplod (1d, with Explod)"
				}
			}
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: skip}
	}
	for _, r := range []struct{ run, p1, p2, stop string }{{"p67", "vgpausea", "vgpauseb", ""},
		{"p67s", "vgpauseb", "vgpausea", ""}, {"p67t", "vgpausea", "vgpauseb", "the match is over"},
		{"p67u", "vgpausea", "vgpauseb", ""}, {"p67v", "vgpausea", "vgpauseb", ""}} {
		t.Run(r.run, func(t *testing.T) {
			t.Parallel() // each run has a project and a user folder of its own
			var want map[int][]string
			last := 0
			if r.run == "p67" || r.run == "p67s" { // the others' traces hold no spark
				want, last = readSparks(t, r.run)
			}
			// SuperPause's default spark, as long as the release's
			probeScenarioWith(t, r.run, []string{r.p1, r.p2}, chars, -1, r.stop, []string{"common=100:30"},
				func(c *comparison, got string) {
					compareSparks(c, got, want, last, nil, nil)
					c.diffs = slices.DeleteFunc(c.diffs, func(d string) bool { return strings.Contains(d, " W vars[23]: ") })
				})
		})
	}
}
