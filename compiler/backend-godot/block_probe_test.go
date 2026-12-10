package godot

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Probe 29 (oracle/probes/p29-blocks.md) on the runtime: the fixture vgblock's state has a trigger that is false on
// some ticks and guards a traced value, persistent 0, 2, 3 and 200, persistence under a trigger that is false every
// other tick, an int and a float VarAdd, a ChangeState into the state that is running with a controller after it, and
// VelSet's y. Each form runs from tick 139 of the probe's stored headless trace. The generated forms refuse the rows
// whose header says "interpreter only" (persistence other than 1, VarAdd): they leave those rows out, and the rows'
// variables out of the comparison. The interpreter runs every row, and nothing is left out of its comparison.

var p29Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p29-ticks139-169.trace")

// p29InterpreterOnly are the variables the rows marked "interpreter only" write: var(21) to var(25), fvar(26), var(29).
var p29InterpreterOnly = map[int]bool{21: true, 22: true, 23: true, 24: true, 25: true, 26: true, 29: true}

func TestBlockProbe(t *testing.T) {
	godot := godotBin(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgblock", "vgblock.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := map[string]string{}
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			if strings.Contains(string(c.Header), "interpreter only") {
				skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "persistence other than 1, or VarAdd"
			}
		}
	}
	if len(skip) != len(p29InterpreterOnly) {
		t.Fatalf("%d rows marked interpreter only, not %d", len(skip), len(p29InterpreterOnly))
	}
	oracle := readOracle(t, p29Trace)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			var files map[string][]byte
			var opts []string
			leftOut := p29InterpreterOnly
			if form == "interpreter" {
				out, err := Emit(ch, "vgblock", Options{Skip: skip})
				if err != nil {
					t.Fatal(err)
				}
				files = map[string][]byte{"chars/vgblock/constants.gd": out.Files["chars/vgblock/constants.gd"],
					"chars/vgblock/bytecode.json": bc}
				opts, leftOut = []string{"vm"}, nil
			} else {
				out, err := Emit(ch, "vgblock", Options{Skip: skip, Fallback: form == "fallback"})
				if err != nil {
					t.Fatal(err)
				}
				files = out.Files
			}
			got, log := runTrace(t, godot, project(t, files), p29Trace, "vgblock", opts...)
			c := compareTrace(oracle, got, leftOut)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
			}
			if strings.Contains(log, "SCRIPT ERROR") || strings.Contains(log, "Parse Error") {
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
