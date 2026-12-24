//go:build go1.22

package godot

import (
	"path/filepath"
	"testing"
)

// TestGuardProbe: probe 62 (oracle/probes/p62-guard.md) on the runtime in the three forms: the guard's 27 cases with a
// character of MUGEN 1.0, an older one and a getter of localcoord 640 (p62, p62o, p62w); the attacker pushed back when
// P2 guards in the corner (p62c); a KO through the guard with the round after it (p62k); a guard on landing, before
// control is back (p62l); and a slide longer than its hit, the walk back as nostandguard comes and goes, and 130 and 131
// changing into each other (p62g). vibugen's own guard states run on both sides. In p62 the guard's sparks stand where the shots have them.
func TestGuardProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgguard", "vgguard.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgguard", "vgguard09", "vgguard640"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, r := range []struct{ run, p1, p2 string }{
		{"p62", "vgguard", "vgguard"}, {"p62o", "vgguard09", "vgguard09"}, {"p62w", "vgguard", "vgguard640"},
		{"p62c", "vgguard", "vgguard"}, {"p62k", "vgguard", "vgguard"},
		{"p62l", "vgguard", "vgguard"}, {"p62g", "vgguard", "vgguard"}} {
		t.Run(r.run, func(t *testing.T) {
			if r.run == "p62c" || r.run == "p62k" || r.run == "p62g" { // no spark in these
				probeScenario(t, r.run, []string{r.p1, r.p2}, chars, -1)
				return
			}
			want, last := readSparks(t, r.run)
			opts := []string{"common=40:12"} // the common spark case b names, as long as the release's
			probeScenarioWith(t, r.run, []string{r.p1, r.p2}, chars, -1, "", opts, func(c *comparison, got string) {
				compareSparks(c, got, want, last, sparkPlaces[r.run], nil)
			})
		})
	}
}
