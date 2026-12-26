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
// 52, through the engine's own keys, with the replay's keys; then P1 runs state 2000's controllers and state 2001's
// Statedef. Probe 40 (oracle/probes/p40-phys.md) runs vgphys on a second input, in its mode 2: the air-jump count, the
// crouch's reset of x velocity while walking, ChangeState's own turn, and the turn in state 52. Each form runs from
// tick 139 of the probe's stored headless trace and compares every tick to the trace's last, leaving out the one row
// that reads Pos x, which is relative to the camera (step 6), and fvar(20), which it writes.

var (
	p39Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p39-tev.trace")
	p40Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p40-tev.trace")
)

const (
	p39Last = 419
	p40Last = 469
)

// physLeftOut is the variable the Pos x row writes, fvar(20).
var physLeftOut = map[int]bool{20: true}

// physSkip names the Pos x row, which the build leaves out until the camera is ported.
func physSkip(t *testing.T, ch *ir.Character) map[string]string {
	t.Helper()
	skip := map[string]string{}
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			if strings.Contains(string(c.Header), "Pos x,") {
				skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "Pos x, relative to the camera (step 6)"
			}
		}
	}
	if len(skip) != 1 {
		t.Fatalf("%d rows that read Pos x, not 1", len(skip))
	}
	return skip
}

func TestPhysProbe(t *testing.T) { physProbe(t, p39Trace, "p39.input", p39Last) }

func TestPhysProbe40(t *testing.T) { physProbe(t, p40Trace, "p40.input", p40Last) }

// physProbe runs vgphys from tick 139 of a stored slice, with its input's keys, in the three forms, and compares
// ticks 140 to last, the Pos x row and its variable left out.
func physProbe(t *testing.T, trace, input string, last int) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgphys", "vgphys.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := physSkip(t, ch)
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
				opts = append(opts, "vm", "coverage")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, "vgphys", seedTick, last, opts...)
			c := compareTrace(oracle, got, physLeftOut, seedTick, last)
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

// TestAttackStop: an entity in move type A with no HitDef hits nothing. Since step 1c.1 hit detection runs: an attack
// with no HitDef has no attribute, so attrCheck refuses it and no hit is reached, and its guard distance is the reset's
// 0, which puts no enemy in guard distance. vgphys's state 40, the jump's start, is made move type A for the test; P1
// enters it on tick 290. The run must go on to tick 300 with no stop, and differ from the trace (where state 40 is
// move type I) only in that move type and in the two variables that read it, var(33) (MoveType = I) and P2's var(41)
// (P2MoveType = I), in the plain and fallback forms, which the IR's move type reaches.
func TestAttackStop(t *testing.T) {
	needGodot(t)
	ch, _, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgphys", "vgphys.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := physSkip(t, ch)
	n := 0
	for i := range ch.States {
		if ch.States[i].No == 40 {
			ch.States[i].MoveType, n = "A", n+1
		}
	}
	if n != 1 {
		t.Fatalf("%d states 40", n)
	}
	oracle, inputs := readOracle(t, p39Trace), replayKeys(t, "p39.input")
	for _, form := range []string{"plain", "fallback"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgphys", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			got, log, _ := runTrace(t, project(t, out.Files), p39Trace, "vgphys", seedTick, 300, "inputs="+inputs)
			c := compareTrace(oracle, got, physLeftOut, seedTick, 300)
			if c.stop != "" {
				t.Fatalf("the run stopped: %s\n%s", c.stop, tail(log, 10))
			}
			moves := 0
			for _, d := range c.diffs {
				readsMoveType := false
				for _, v := range []string{" V 33:", " V 41:", " vars[33]:", " vars[41]:"} {
					readsMoveType = readsMoveType || strings.Contains(d, v)
				}
				if !strings.Contains(d, "movetype") && !readsMoveType {
					t.Errorf("a difference other than the move type: %s", d)
				}
				moves++
			}
			if moves == 0 {
				t.Errorf("no tick shows the move type A: the test does not run state 40")
			}
			t.Logf("%s form: %s; %d differences, each the move type or a variable that reads it", form, c, moves)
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
	if n == 0 && len(skip) > 0 {
		t.Fatal("no controller of the compiled bytes was left out")
	}
	b, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
