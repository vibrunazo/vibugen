//go:build go1.22

package godot

import (
	"path/filepath"
	"strings"
	"testing"
)

// Probe 35 (oracle/probes/p35-anims.md) on the runtime: the fixture vganim's actions (a loop start, a last element of
// -1 ticks, elements of 0 ticks, a loop that starts on one, an element of -1 ticks that is not the last), its
// ChangeAnims (with elem, past the last element, onto elements of 0 ticks, into a missing action, into the running
// one), ChangeState's anim, and the
// triggers that read the clock, recorded in state -3 and after the changes. Each form runs from tick 139 of the probe's
// stored headless trace and is compared with it on ticks 140 to 239, the E lines' animation and element included. The
// seed's clock is unknown (the trace does not hold it); the entry's change on tick 140 sets it before anything reads it.

var p35Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p35-ticks139-239.trace")

const p35Last = 239

func TestAnimProbe(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vganim", "vganim.def"))
	if err != nil {
		t.Fatal(err)
	}
	oracle := readOracle(t, p35Trace)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			var files map[string][]byte
			var opts []string
			if form == "interpreter" {
				out, err := Emit(ch, "vganim", Options{})
				if err != nil {
					t.Fatal(err)
				}
				files = map[string][]byte{"chars/vganim/constants.gd": out.Files["chars/vganim/constants.gd"],
					"chars/vganim/bytecode.json": bc}
				opts = []string{"vm", "coverage"}
			} else {
				out, err := Emit(ch, "vganim", Options{Fallback: form == "fallback"})
				if err != nil {
					t.Fatal(err)
				}
				files = out.Files
			}
			got, log, scriptError := runTrace(t, project(t, files), p35Trace, "vganim", seedTick, p35Last, opts...)
			c := compareTrace(oracle, got, nil, seedTick, p35Last)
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

// TestAnimSeedStop: a world seeded where an animation is under way does not guess its clock. Seeded from probe 35's
// tick 150, where P1 is 10 ticks into action 10, the first read of the clock (state -3's AnimTime, on tick 151) stops
// the run by name, in each form.
func TestAnimSeedStop(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vganim", "vganim.def"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "the animation clock of a seeded world, which the trace does not hold, before a change"
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vganim", Options{Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			files, opts := out.Files, []string(nil)
			if form == "interpreter" {
				files = map[string][]byte{"chars/vganim/constants.gd": out.Files["chars/vganim/constants.gd"],
					"chars/vganim/bytecode.json": bc}
				opts = []string{"vm"}
			}
			got, log, _ := runTrace(t, project(t, files), p35Trace, "vganim", 150, 160, opts...)
			c := compareTrace(readOracle(t, p35Trace), got, nil, 150, 160)
			if !strings.Contains(c.stop, want) || !strings.HasPrefix(c.stop, "151 ") {
				t.Fatalf("the run did not stop on tick 151 for the unknown clock: stop %q\n%s", c.stop, tail(log, 10))
			}
			t.Logf("%s form: stopped: %s", form, c.stop)
		})
	}
}
