//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"vibugen/compiler/ir"
)

// Probe 42 (oracle/probes/p42-common.md) on the runtime: vgcommon, which writes no state the common states write,
// stands, walks, crouches, jumps, air-jumps, runs and hops back through vibugen's own common states
// (common/vibugen-common.cns, beside it under the name its stcommon gives, as oracle/run.sh's VG_STCOMMON puts it), with
// the replay's keys. Each form runs from tick 139 of the ours arm's stored headless trace and compares every tick to the
// trace's last. Left out, with the reason named: state 106's MakeDust (an explod, 1c) and state 5900's controllers
// (round flow, step 7; 5900 runs only in the round's first tick, before the seed).

var (
	p42Trace    = filepath.Join("..", "..", "oracle", "probes", "traces", "p42-tev.trace")
	p42Trace640 = filepath.Join("..", "..", "oracle", "probes", "traces", "p42-640-tev.trace")
)

const p42Last = 859

// commonFixture copies vgcommon into a folder of its own with vibugen's common states beside it as common1.cns, the
// name its .def's stcommon gives, and gives the path of def there.
func commonFixture(t *testing.T, def string) string { return withCommon(t, "vgcommon", def) }

// withCommon copies the synthetic fixture name into a folder of its own with vibugen's common states as its
// common1.cns, and gives the path of its def there.
func withCommon(t *testing.T, name, def string) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join("..", "..", "tests", "synthetic-fixtures", name)
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	copyFile := func(from, to string) {
		b, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range entries {
		copyFile(filepath.Join(src, e.Name()), filepath.Join(dir, e.Name()))
	}
	copyFile(filepath.Join("..", "..", "common", "vibugen-common.cns"), filepath.Join(dir, "common1.cns"))
	return filepath.Join(dir, def)
}

// commonSkip names state 106's MakeDust and state 5900's RemapPal, which are not ported.
func commonSkip(t *testing.T, ch *ir.Character) map[string]string {
	t.Helper()
	skip := map[string]string{}
	dust, round, gethit := 0, 0, 0
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			at := fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)
			switch {
			case st.No == 106 && c.Type == "MakeDust":
				skip[at], dust = "MakeDust, an explod (1c, with Explod)", dust+1
			case st.No == 5900 && c.Type == "RemapPal":
				skip[at], round = "RemapPal, the palette's remap (not ported)", round+1
			case (st.No == 5000 || st.No == 5001 || st.No == 5010 || st.No == 5011) && filepath.Base(c.File) == "common1.cns":
				// entered only by a hit's result, which halts the runtime first, until step 1c.1's item c ports it
				skip[at], gethit = "a get-hit state (hitResultCheck, step 1c.1 item c)", gethit+1
			}
		}
	}
	if dust != 1 || round != 1 || gethit%6 != 0 {
		t.Fatalf("%d MakeDust in state 106, %d RemapPal in 5900 and %d controllers of the get-hit states 5000 to 5011, "+
			"not 1, 1 and six to a state", dust, round, gethit)
	}
	return skip
}

func TestCommonProbe(t *testing.T) { commonProbe(t, "vgcommon.def", p42Trace) }

// TestCommonProbe640: the same at localcoord 640 (vgcommon640.def), where const240p(-2) is -4.
func TestCommonProbe640(t *testing.T) { commonProbe(t, "vgcommon640.def", p42Trace640) }

// commonProbe runs vgcommon, as def gives it, from tick 139 of trace in the three forms and compares ticks 140 to the
// last.
func commonProbe(t *testing.T, def, trace string) {
	needGodot(t)
	ch, bc, err := compileChild(t, commonFixture(t, def))
	if err != nil {
		t.Fatal(err)
	}
	skip := commonSkip(t, ch)
	oracle := readOracle(t, trace)
	inputs := replayKeys(t, "p42.input")
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgcommon", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("%v: %v", err, out.Refusals)
			}
			files, opts := out.Files, []string{"inputs=" + inputs}
			if form == "interpreter" {
				files = map[string][]byte{"chars/vgcommon/constants.gd": out.Files["chars/vgcommon/constants.gd"],
					"chars/vgcommon/bytecode.json":      skipBytecode(t, bc, skip),
					"chars/vgcommon/data/commands.tres": out.Files["chars/vgcommon/data/commands.tres"]}
				opts = append(opts, "vm")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, "vgcommon", seedTick, p42Last, opts...)
			c := compareTrace(oracle, got, nil, seedTick, p42Last)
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
