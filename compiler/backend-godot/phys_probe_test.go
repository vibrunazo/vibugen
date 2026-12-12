//go:build go1.22

package godot

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// Probe 39 (oracle/probes/p39-phys.md) on the runtime: vgphys walks right past P2 holding right and both turn, walks
// back, brakes into stand friction, crouches with a slide under crouch friction, jumps, air-jumps and lands into state
// 52, through the engine's own keys, with the replay's keys. Each form runs from tick 139 of the probe's stored
// headless trace. Step 3's first part (the movement mechanics) compares ticks 140 to 359 and leaves out part 2's rows
// ("3b" in their headers: the triggers and controllers part 2 ports), states 2000 and 2001's Statedef parameters, and
// the variables part 2's rows write; part 2 compares every tick and every value.

// Probe 40 (oracle/probes/p40-phys.md) runs vgphys on a second input, in its mode 2: the air-jump count, the crouch's
// reset of x velocity while walking, ChangeState's own turn, and (part 2's, from state 52's CtrlSet) the turn in state
// 52. Step 3's first part compares it to tick 431, before the landing that reaches the CtrlSet.

var (
	p39Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p39-tev.trace")
	p40Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p40-tev.trace")
)

const (
	p39Part1Last = 359
	p40Part1Last = 431
)

// p39Part2Vars are the variables part 2's records write: fvar(20) to fvar(29), var(30) to var(43).
var p39Part2Vars = func() map[int]bool {
	m := map[int]bool{}
	for i := 20; i <= 43; i++ {
		m[i] = true
	}
	return m
}()

// p39Part2Skip names part 2's rows and Statedefs, which part 1 leaves out of the build.
func p39Part2Skip(t *testing.T, ch *ir.Character) map[string]string {
	t.Helper()
	skip := map[string]string{}
	for _, st := range ch.States {
		if st.No == 2000 || st.No == 2001 {
			skip[fmt.Sprintf("%s:%d", filepath.Base(st.File), st.Line)] = "step 3's second part, not ported yet"
		}
		for _, c := range st.Controllers {
			if strings.Contains(string(c.Header), "3b") {
				skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "step 3's second part, not ported yet"
			}
		}
	}
	if len(skip) != 43 {
		t.Fatalf("%d controllers and Statedefs of part 2 to leave out, not 43 (24 records, state -1's change, 15 rows "+
			"of 2000 and 2001, 2 Statedefs, state 52's CtrlSet)", len(skip))
	}
	return skip
}

func TestPhysProbe(t *testing.T) { physProbe(t, p39Trace, "p39.input", p39Part1Last) }

func TestPhysProbe40(t *testing.T) { physProbe(t, p40Trace, "p40.input", p40Part1Last) }

// physProbe runs vgphys from tick 139 of a stored slice, with its input's keys, in the three forms, and compares
// ticks 140 to last, part 2's rows and variables left out.
func physProbe(t *testing.T, trace, input string, last int) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgphys", "vgphys.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := p39Part2Skip(t, ch)
	oracle := readOracle(t, trace)
	inputs := replayKeys(t, input)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgphys", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			files, opts := out.Files, []string{"inputs=" + inputs}
			if form == "interpreter" {
				files = map[string][]byte{"chars/vgphys/constants.gd": out.Files["chars/vgphys/constants.gd"],
					"chars/vgphys/bytecode.json":      skipBytecode(t, bc, skip),
					"chars/vgphys/data/commands.tres": out.Files["chars/vgphys/data/commands.tres"]}
				opts = append(opts, "vm")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, "vgphys", seedTick, last, opts...)
			c := compareTrace(oracle, got, p39Part2Vars, seedTick, last)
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

// TestAttackStop: an entity in move type A attacks, and IKEMEN GO's hit detection (not ported, 1c) may then put its
// enemy in guard distance, which the hard-coded keys and the guard flag read; the runtime stops the run where hit
// detection runs (World.global_collision). vgphys's state 40, the jump's start, is made move type A for the test.
// Written down before the first run: P1 presses up on tick 290 and enters state 40 in that tick's actionPrepare, so the
// run stops on tick 290, after its actions and charUpdate, with the hit-detection reason and P1 acting. In the plain
// and fallback forms, which the IR's move type reaches; the stop is the world's, the same in the interpreter's.
func TestAttackStop(t *testing.T) {
	needGodot(t)
	ch, _, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgphys", "vgphys.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := p39Part2Skip(t, ch)
	n := 0
	for i := range ch.States {
		if ch.States[i].No == 40 {
			ch.States[i].MoveType, n = "A", n+1
		}
	}
	if n != 1 {
		t.Fatalf("%d states 40", n)
	}
	const want = "hit detection: an entity in move type A, which may put an enemy in guard distance (1c) (entity 56,"
	oracle, inputs := readOracle(t, p39Trace), replayKeys(t, "p39.input")
	for _, form := range []string{"plain", "fallback"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgphys", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			got, log, _ := runTrace(t, project(t, out.Files), p39Trace, "vgphys", seedTick, 300, "inputs="+inputs)
			c := compareTrace(oracle, got, p39Part2Vars, seedTick, 300)
			if !strings.Contains(c.stop, want) || !strings.HasPrefix(c.stop, "290 ") {
				t.Fatalf("the run did not stop on tick 290 at hit detection: stop %q\n%s", c.stop, tail(log, 10))
			}
			t.Logf("%s form: stopped: %s", form, c.stop)
		})
	}
}

// skipBytecode leaves the controllers skip names out of the compiled bytes the interpreter runs, by their file and
// line, as Options.Skip leaves them out of the generated forms.
func skipBytecode(t *testing.T, bc []byte, skip map[string]string) []byte {
	t.Helper()
	var j map[string]interface{}
	if err := json.Unmarshal(bc, &j); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, s := range j["states"].([]interface{}) {
		st := s.(map[string]interface{})
		ctrls, _ := st["controllers"].([]interface{})
		var kept []interface{}
		for _, c := range ctrls {
			ctrl := c.(map[string]interface{})
			if _, ok := skip[fmt.Sprintf("%v:%v", ctrl["file"], ctrl["line"])]; ok {
				n++
				continue
			}
			kept = append(kept, c)
		}
		if ctrls != nil {
			st["controllers"] = kept
		}
	}
	if n == 0 {
		t.Fatal("no controller of the compiled bytes was left out")
	}
	b, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
