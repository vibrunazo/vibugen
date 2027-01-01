//go:build go1.22

package godot

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// groundShift is how much lower the second of each pair of runs takes place, in the stage's units.
const groundShift = 64

// groundFights are the runs of TestGroundShift: a probe, its characters and their fixture, whether they use vibugen's common
// states, and the tick the run starts from (-1: the round's start)
var groundFights = []struct {
	run, fixture string
	names        []string
	common       bool
	seed         int
}{
	{"p40", "vgphys", []string{"vgphys"}, false, seedTick},
	{"p58ig", "vgfalli", []string{"vgfalli", "vgfalli"}, true, -1},
	{"p58ih", "vgfalli", []string{"vgfalli", "vgfalli"}, true, -1},
	{"p58ik", "vgfalli", []string{"vgfalli", "vgfalli"}, true, -1},
	{"p58io", "vgfalli", []string{"vgfalli", "vgfalli"}, true, -1},
	{"p69", "vgexplod", []string{"vgexploda", "vgexplodb"}, true, -1},
	{"p78", "vgshot", []string{"vgshota", "vgshotb"}, true, -1},
	{"p78x", "vgshot", []string{"vgshotb", "vgshota"}, true, -1},
}

// TestGroundShift: what reads or sets a character's own height takes it from the ground it stands on (Entity.ground_y) and not
// from 0. Every other test's ground is 0, where the two are one. Each fight runs twice, as it is and with the players and
// their ground 64 lower, and the second must write what the first does, but for a y, which is 64 more. The runs reach the eight
// places (spikes/platformer/README.md): Pos y and PosSet y and the landing in all of them; the air jump in p40; a hit on
// one who lies, its velocity and its offset in p58i's g, h, k and o; a slide's dust in p69; where a
// projectile is made from the screen's edges, and how high it may go, in p78 and p78x.
func TestGroundShift(t *testing.T) {
	needGodot(t)
	for _, f := range groundFights {
		t.Run(f.run, func(t *testing.T) {
			t.Parallel()
			chars, scales := map[string]*pushChar{}, []float64{}
			for _, name := range uniq(f.names) {
				path := filepath.Join("..", "..", "tests", "synthetic-fixtures", f.fixture, name+".def")
				if f.common {
					path = filepath.Join(filepath.Dir(withCommon(t, f.fixture, name+".def")), name+".def")
				}
				ch, bc, err := compileChild(t, path)
				if err != nil {
					t.Fatal(err)
				}
				c := &pushChar{ch: ch, bc: bc}
				if f.common {
					c.skip = commonSkip(t, ch)
				} else {
					c.skip = physSkip(t, ch)
				}
				chars[name] = c
				scales = append(scales, 320/float64(ch.Constants.Localcoord[0]))
			}
			trace := filepath.Join("..", "..", "oracle", "probes", "traces", f.run+"-tev.trace")
			oracle := readOracle(t, trace)
			last := 0
			for tick := range oracle {
				last = max(last, tick)
			}
			inputs := replayKeys(t, f.run+".input")
			if f.seed < 0 {
				inputs = keysByFrame(t, inputs, oracle)
			}
			for _, form := range []string{"plain", "interpreter"} {
				files, opts := map[string][]byte{}, []string{"inputs=" + inputs}
				for name, c := range chars {
					out, err := Emit(c.ch, name, Options{Skip: c.skip})
					if err != nil {
						t.Fatalf("%v: %v", err, out.Refusals)
					}
					for p, b := range out.Files {
						if form == "plain" || strings.HasSuffix(p, "/constants.gd") || strings.HasSuffix(p, "/data/commands.tres") {
							files[p] = b
						}
					}
					if form == "interpreter" {
						files["chars/"+name+"/bytecode.json"] = skipBytecode(t, c.bc, c.skip)
					}
				}
				if form == "interpreter" {
					opts = append(opts, "vm")
				}
				var runs [2][]string
				for i, ground := range []int{0, groundShift} {
					got, log, scriptError := runTrace(t, project(t, files), trace, strings.Join(f.names, ","),
						f.seed, last, append(opts, "ground="+strconv.Itoa(ground))...)
					if scriptError {
						t.Fatalf("%s, ground %d: Godot reported errors:\n%s", form, ground, tail(log, 20))
					}
					if strings.Contains(got, "STOP ") {
						t.Fatalf("%s, ground %d: the run stopped: %s", form, ground, got[strings.LastIndex(got, "STOP "):])
					}
					runs[i] = strings.Split(strings.TrimSpace(got), "\n")
				}
				diffs, ys := groundDiffs(runs[0], runs[1], scales)
				t.Logf("%s: %d lines, %d ys %d more", form, len(runs[0]), ys, groundShift)
				if ys == 0 {
					t.Errorf("%s: no y was compared", form)
				}
				for i, d := range diffs {
					if i == 6 {
						t.Errorf("... and %d more", len(diffs)-6)
						break
					}
					t.Errorf("%s: %s", form, d)
				}
			}
		})
	}
}

// groundDiffs compares two runs' traces line by line and value by value: a player's y must be groundShift more in the
// second (in the units of one of the characters), and a projectile's, an explod's that or the same (one placed from the screen), the camera's height is not compared, and all the rest is
// the same: to within 0.001, for a 32-bit number keeps fewer places further from 0. It gives what differs and how many players' ys it compared.
func groundDiffs(flat, low []string, scales []float64) (diffs []string, ys int) {
	if len(flat) != len(low) {
		diffs = append(diffs, strconv.Itoa(len(flat))+" lines, and "+strconv.Itoa(len(low))+" on the lower ground")
	}
	for i := range min(len(flat), len(low)) {
		if flat[i] == low[i] && !strings.HasPrefix(flat[i], "W ") && !strings.HasPrefix(flat[i], "J ") {
			continue
		}
		cut := func(r rune) bool { return r == ' ' || r == ',' || r == '{' || r == '}' }
		a, b := strings.FieldsFunc(flat[i], cut), strings.FieldsFunc(low[i], cut)
		same := len(a) == len(b)
		for j := range min(len(a), len(b)) {
			key, _, _ := strings.Cut(a[j], "=")
			if a[0] == "Q" && j > 0 && strings.HasPrefix(a[j-1], "at=") { // an explod's place whole, x and then y
				key, a[j], b[j] = "y", "y="+a[j], "y="+b[j]
			}
			switch {
			case a[0] == "K" && (key == "camy" || key == "ywb" || key == "prevh" || key == "prevlo"):
			case key == "y" && (a[0] == "W" || a[0] == "X" || a[0] == "J" || a[0] == "Q"):
				// in the units of the character whose state it is in: vgexplodb counts twice as many
				shifted := false
				for _, s := range scales {
					shifted = shifted || near(floatOf(b[j]), floatOf(a[j])+groundShift/s)
				}
				if a[0] == "W" {
					ys++
				}
				same = same && (shifted || (a[0] == "X" || a[0] == "Q") && a[j] == b[j])
			default:
				same = same && (a[j] == b[j] || strings.Contains(a[j], "=f:") && strings.HasPrefix(b[j], key+"=f:") &&
					near(floatOf(a[j]), floatOf(b[j])))
			}
		}
		if !same {
			diffs = append(diffs, "\n  flat  "+flat[i]+"\n  lower "+low[i])
		}
	}
	return diffs, ys
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.001 }

// floatOf is the number of a trace's key=f:bits
func floatOf(s string) float64 {
	_, bits, _ := strings.Cut(s, "=f:")
	n, _ := strconv.ParseUint(bits, 16, 32)
	return float64(math.Float32frombits(uint32(n)))
}
