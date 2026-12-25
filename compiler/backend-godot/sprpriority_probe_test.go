//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// p72Front is who stock IKEMEN GO draws in front in probe 72's shots, by tick (oracle/probes/p72-sprpriority.md, its results).
var p72Front = map[int]int{147: 1, 155: 1, 165: 2, 175: 1, 185: 1, 195: 2, 205: 2, 215: 1, 223: 1, 227: 2, 235: 2, 245: 1, 255: 2, 265: 1, 275: 1}

// TestSprPriorityProbe: probe 72 on the runtime in the three forms: each player's place in the drawing order on every tick, by SprPriority, a
// Statedef and a HitDef, against stock's sprPriority() (oracle/driver/spr.lua); and who the draw order puts in front, against the shots.
func TestSprPriorityProbe(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, withCommon(t, "vgspr", "vgspr.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vgspr": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	b, err := os.ReadFile(filepath.Join("..", "..", "oracle", "probes", "traces", "p72.spr"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		var tick, slot, v int
		if n, _ := fmt.Sscanf(l, "S %d %d %d", &tick, &slot, &v); n == 3 {
			want[fmt.Sprintf("S t=%d slot=%d sprpriority=%d", tick, slot, v)] = true
		}
	}
	if len(want) == 0 {
		t.Fatal("p72.spr has no S line")
	}
	for tick, front := range p72Front {
		want[fmt.Sprintf("FRONT t=%d back_to_front=%d,%d", tick, 3-front, front)] = true
	}
	probeScenarioWith(t, "p72", []string{"vgspr", "vgspr"}, chars, -1, "", nil, func(c *comparison, got string) {
		had := map[string]bool{}
		for _, l := range strings.Split(got, "\n") {
			had[strings.TrimSpace(l)] = true
		}
		for l := range want {
			c.compared[strings.Fields(l)[0]]++
			if !had[l] {
				c.diffs = append(c.diffs, "not in the runtime's trace: "+l)
			}
		}
	})
}
