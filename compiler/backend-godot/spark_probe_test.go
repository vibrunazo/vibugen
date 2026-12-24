//go:build go1.22

package godot

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// sparkPlaces are the sparks of the shots of probes 60 to 62 (SCENES in oracle/probes/p60-predict.py to p62-predict.py),
// by run and tick: slot, x, y, facing and element. IKEMEN GO's shots equal the images computed from these pixel for
// pixel, so a runtime whose sparks stand here draws them where IKEMEN GO does. Where two show, sparkOrder is the back
// one's owner, then the front's.
// The places are the world's: on p62's tick 2184 the camera stands at 100, so the shot has the spark at 22.
var sparkPlaces = map[string]map[int][]string{
	"p60": {
		205: {place(0, 64, -40, 1, 1)}, 208: {place(0, 64, -40, 1, 2)}, 214: {place(0, 64, -40, 1, 3)},
		565: {place(0, 64, -40, 1, 1), place(1, -64, -40, -1, 1)},
		625: {place(1, -64, -40, -1, 1)}, 628: {place(1, -64, -40, -1, 2)}, 634: {place(1, -64, -40, -1, 3)},
	},
	"p60o": {240: {place(0, 8, -46, 1, 2), place(1, -8, -46, -1, 2)}},
	"p61":  {265: {place(0, 104, -40, 1, 1)}},
	"p62":  {216: {place(0, 64, -40, 1, 1)}, 2184: {place(0, 122, -40, 1, 1)}},
}

var sparkOrder = map[string]map[int]string{"p60o": {240: "56,57"}}

func place(slot int, x, y, facing float32, elem int) string {
	b := func(v float32) string { return fmt.Sprintf("f:%08x", math.Float32bits(v)) }
	return fmt.Sprintf("%d %s %s %s %d", slot, b(x), b(y), b(facing), elem)
}

// TestSparkProbe: probe 60 (oracle/probes/p60-sparks.md) on the runtime in the three forms: vgspark's eight attacks,
// its run k, whose corner push comes from guard.velocity, and vgsparko's run o, with a drawing offset, sparks that
// never end and one through a KO. Beside what every probe compares: each spark on every tick, against the headless
// build's X lines (player, id, owner, action), and its place, facing and element, and the order two are drawn in, on
// the ticks of the shots.
func TestSparkProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgspark", "vgspark.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgspark", "vgsparko"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, r := range []struct{ run, name, life string }{
		{"p60", "vgspark", ""}, {"p60k", "vgspark", ""}, {"p60o", "vgsparko", "life=-1,20"}} {
		t.Run(r.run, func(t *testing.T) {
			var opts []string
			if r.life != "" {
				opts = append(opts, r.life)
			}
			probeScenarioWith(t, r.run, []string{r.name, r.name}, chars, -1, "", opts, func(c *comparison, got string) {
				compareSparks(c, got, sparkPlaces[r.run], sparkOrder[r.run])
			})
		})
	}
}

// TestOffsetProbe: probe 61 (oracle/probes/p61-offset.md) on the runtime in the three forms: the controller Offset on
// the attacker, on the getter, on one tick, through a hit pause for a character of MUGEN 1.0 and an older one, against
// player push, and with a getter of localcoord 640. In p61, the run with a shot of it, attack b's spark stands where the
// shot has it, its attacker's offset with it.
func TestOffsetProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgoffset", "vgoffset.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgoffset", "vgoffset09", "vgoffset640"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, r := range []struct{ run, p1, p2 string }{
		{"p61", "vgoffset", "vgoffset"}, {"p61o", "vgoffset09", "vgoffset09"}, {"p61w", "vgoffset", "vgoffset640"}} {
		t.Run(r.run, func(t *testing.T) {
			probeScenarioWith(t, r.run, []string{r.p1, r.p2}, chars, -1, "", nil, func(c *comparison, got string) {
				compareSparks(c, got, sparkPlaces[r.run], nil)
			})
		})
	}
}

// compareSparks compares the runtime's explods' places and order with the shots' on their ticks. Which there are, every probe
// compares (compareWorldExtra).
func compareSparks(c *comparison, got string, places map[int][]string, order map[int]string) {
	diff := func(format string, a ...any) { c.diffs = append(c.diffs, fmt.Sprintf(format, a...)) }
	at, drawn := map[int][]string{}, map[int]string{}
	for _, l := range strings.Split(got, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || f[0] != "X" && f[0] != "DRAWN" {
			continue
		}
		m := kvs(f[1:])
		n, _ := strconv.Atoi(m["t"])
		if f[0] == "DRAWN" {
			drawn[n] = m["back_to_front"]
			continue
		}
		at[n] = append(at[n], strings.Join([]string{m["slot"], m["x"], m["y"], m["facing"], m["elem"]}, " "))
	}
	var ticks []int
	for n := range places {
		ticks = append(ticks, n)
	}
	sort.Ints(ticks)
	for _, n := range ticks {
		c.compared["X places"] += len(places[n])
		if a, b := strings.Join(places[n], "; "), strings.Join(at[n], "; "); a != b {
			diff("tick %d, the sparks' places: the shot's [%s], runtime [%s]", n, a, b)
		}
		if order[n] != "" && order[n] != drawn[n] {
			diff("tick %d, the sparks' order, back to front: the shot's %s, runtime %s", n, order[n], drawn[n])
		}
	}
}
