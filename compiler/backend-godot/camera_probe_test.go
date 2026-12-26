//go:build go1.22

package godot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Probe 45 (oracle/probes/p45-camera.md), its scenario a, on the runtime: vgcommon against vgcommon on vibugen's
// stage, with vibugen's own common states beside it (as TestCommonProbe builds it), with the replay's keys. P1 walks
// back to its screen edge, the camera following it to its bound; P1 walks forward; P2 walks to the right edge and
// jumps. Each form runs from tick 139 of the ours arm's stored headless slice and compares every tick to 999: the E
// fields, the W lines and the camera's x and y (K). At 640 (vgcommon640.def) too, where the players' units are half
// the world's.

var (
	p45aTrace    = filepath.Join("..", "..", "oracle", "probes", "traces", "p45a-tev.trace")
	p45aTrace640 = filepath.Join("..", "..", "oracle", "probes", "traces", "p45a-640-tev.trace")
)

const p45aLast = 999

func TestCameraProbe(t *testing.T) { cameraProbe(t, "vgcommon.def", p45aTrace) }

func TestCameraProbe640(t *testing.T) { cameraProbe(t, "vgcommon640.def", p45aTrace640) }

func cameraProbe(t *testing.T, def, trace string) {
	needGodot(t)
	name := charName(def) // its own animations are kept by this name
	ch, bc, err := compileChild(t, commonFixture(t, def))
	if err != nil {
		t.Fatal(err)
	}
	skip := commonSkip(t, ch)
	oracle := readOracle(t, trace)
	inputs := replayKeys(t, "p45a.input")
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, name, Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("%v: %v", err, out.Refusals)
			}
			files, opts := out.Files, []string{"inputs=" + inputs}
			if form == "interpreter" {
				files = map[string][]byte{"chars/" + name + "/constants.gd": out.Files["chars/"+name+"/constants.gd"],
					"chars/" + name + "/bytecode.json":      skipBytecode(t, bc, skip),
					"chars/" + name + "/data/commands.tres": out.Files["chars/"+name+"/data/commands.tres"]}
				opts = append(opts, "vm", "coverage")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, name, seedTick, p45aLast, opts...)
			c := compareTrace(oracle, got, nil, seedTick, p45aLast)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
			t.Logf("%s form: %s", form, c)
			for i, d := range c.diffs {
				if i == 15 {
					t.Errorf("... and %d more", len(c.diffs)-15)
					break
				}
				t.Error(d)
			}
		})
	}
}

// TestCameraSeedMoved: a seed after the camera's first move takes the camera from the K line (the scale, the y
// target and the rest the T line does not show): probe 45a's plain form seeded at tick 600, the camera moved since
// tick 418, compared to tick 999 (the players' clocks from their history: P1 walks there). Without K lines (a copy of the slice with them taken out), the same seed stops by
// name, as its scale is then not in the trace.
func TestCameraSeedMoved(t *testing.T) {
	needGodot(t)
	ch, _, err := compileChild(t, commonFixture(t, "vgcommon.def"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Emit(ch, "vgcommon", Options{Skip: commonSkip(t, ch)})
	if err != nil {
		t.Fatalf("%v: %v", err, out.Refusals)
	}
	inputs := "inputs=" + replayKeys(t, "p45a.input")
	got, _, _ := runTrace(t, project(t, out.Files), p45aTrace, "vgcommon", 600, p45aLast, inputs, "history")
	c := compareTrace(readOracle(t, p45aTrace), got, nil, 600, p45aLast)
	if c.stop != "" || len(c.diffs) > 0 {
		first := ""
		if len(c.diffs) > 0 {
			first = c.diffs[0]
		}
		t.Errorf("seeded at 600 from the K line: stop %q, %d differ, the first: %s", c.stop, len(c.diffs), first)
	}
	if c.compared["K"] == 0 {
		t.Errorf("no K line compared")
	}
	t.Logf("seeded at 600: %s", c)
	b, err := os.ReadFile(p45aTrace)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(l, "K ") {
			kept = append(kept, l)
		}
	}
	noK := filepath.Join(t.TempDir(), "p45a-no-k.trace")
	if err := os.WriteFile(noK, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _, _ = runTrace(t, project(t, out.Files), noK, "vgcommon", 600, 610, inputs, "history")
	c = compareTrace(readOracle(t, noK), got, nil, 600, 600)
	if !strings.Contains(c.stop, "a seed after the camera moved (tick 418)") {
		t.Errorf("with no K line, the run's stop: %q, not the seed's", c.stop)
	}
}
