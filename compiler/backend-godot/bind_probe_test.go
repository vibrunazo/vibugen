//go:build go1.22

package godot

import (
	"fmt"
	"path/filepath"
	"testing"
)

// TestBindProbe: probe 66 (oracle/probes/p66-binds.md) on the runtime in the three forms: a target held by TargetBind and by a
// HitDef's snap, and the target controllers, between an IKEMEN GO character and a MUGEN one of different localcoords, each
// holding the other (p66, p66s); a KO by TargetLifeAdd in the hold (p66k) and the time running out in it (p66t), each with
// the round after it, up to the match's end in p66t; one held that moves itself in its own hit pause, and a holder at the
// screen's edge (p66e). In case i the one held is held on x alone, and to a MUGEN character's
// states P2Dist y is then no number (docs/vibugen-vs-ikemen.md, "A distance that is no number"): the plain form, and only it,
// differs in the variable that keeps its floor, on the six ticks of the hold.
func TestBindProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgbind", "vgbinda.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgbinda", "vgbindb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, r := range []struct{ run, p1, p2, stop, noNumber string }{{"p66", "vgbinda", "vgbindb", "", "vars[22]"},
		{"p66s", "vgbindb", "vgbinda", "", "vars[32]"}, {"p66k", "vgbinda", "vgbindb", "", ""},
		{"p66t", "vgbinda", "vgbindb", "the match is over", ""}, {"p66e", "vgbinda", "vgbindb", "", ""}} {
		t.Run(r.run, func(t *testing.T) {
			probeScenarioWith(t, r.run, []string{r.p1, r.p2}, chars, -1, r.stop, nil, func(c *comparison, _ string) {
				known, rest := map[string]bool{}, []string(nil)
				if r.noNumber != "" {
					for n := 925; n <= 930; n++ {
						known[fmt.Sprintf("tick %d slot 1 W %s: oracle \"0\", runtime \"-2147483648\"", n, r.noNumber)] = true
					}
				}
				found := 0
				for _, d := range c.diffs {
					if known[d] {
						found++
					} else {
						rest = append(rest, d)
					}
				}
				want := 0
				if c.form == "plain" {
					want = len(known)
				}
				if c.diffs = rest; found != want {
					t.Errorf("%s form: %d values of a distance that is no number differ, not %d", c.form, found, want)
				}
			})
		})
	}
}
