//go:build go1.22

package godot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// haltLine is harness/halt_main.gd's line: the world's tick the halt came on, its reason, how many times the world
// emitted halted, the state, var(0), the x position and the state's time at the halt, whether any of them or the
// world's tick count changed over the ten ticks asked after it, the tick the world reports after them, and the
// entity's minus at the halt, which says whether the rest of the tick ran, and the other player's var(0) at the halt,
// which says whether its turn in the halted tick ran.
var haltLine = regexp.MustCompile(`HALT tick=(-?\d+) reason=(.*) signals=(\d+) state=(\d+) var0=(\d+) pos=(\S+) time=(\d+) moved=(\w+) after=(-?\d+) minus=(-?\d+) other=(\d+)`)

// TestHalt: a kind-2 stop (core/unported.gd, reached) halts the world on the tick it comes on, in an exported build,
// where no script error exists to stop anything: the release export and the debug one, run through the kit. The
// fixture vghalt counts its ticks in state 1000 and on the third enters state 140, whose own transitions actionRun has
// not ported (physics S itself until Milestone 1b step 3, then a get-hit's stand friction until step 1c.1 ported it;
// written down before the first run: halt on the world's tick 3, reason "posUpdate: physics S", then "posUpdate: a
// get-hit's stand friction", now "actionRun: state 140's own transitions", reached just before posUpdate, with the
// acting entity, "(entity 56, player 1, state 140)", one signal, state 140, var(0) 3, x 2.0 (the stop records and the
// turn goes on: posUpdate runs), the state's time 1 (actionRun counts it after the stop), nothing moved over ten ticks more, the halt still on tick 3, and minus 1, where actionRun leaves it: the
// halt drops the rest of the tick, whose charUpdate would set 3; and, written down before the run that added it, the
// second player's var(0) 2: it acts after 56, and its turn in the halted tick does not run).
func TestHalt(t *testing.T) {
	needGodot(t)
	ch, _, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vghalt", "vghalt.def"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Emit(ch, "vghalt", Options{})
	if err != nil {
		t.Fatalf("%v: %v", err, out.Refusals)
	}
	root, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj, exports := filepath.Join(root, "project"), filepath.Join(root, "exports")
	files := out.Files
	// a name of its own: the editor that exports it logs under the user's folder by project name, and the sweep runs
	// this test in several slots at once (runtimes/godot/harness/sweep.py)
	files["project.godot"] = []byte("config_version=5\n\n[application]\n\nconfig/name=\"vibugen halt " +
		filepath.Base(root) + "\"\nrun/main_scene=\"res://harness/halt_main.tscn\"\n")
	files["export_presets.cfg"] = []byte(benchPresets)
	for _, f := range []string{"halt_main.gd", "halt_main.tscn"} {
		b, err := os.ReadFile(filepath.Join(harnessSrc, f))
		if err != nil {
			t.Fatal(err)
		}
		files["harness/"+f] = b
	}
	for p, b := range files {
		dst := filepath.Join(proj, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := CopyRuntime(runtimeSrc, filepath.Join(proj, "vibugen_runtime")); err != nil {
		t.Fatal(err)
	}
	tag := "vg-halt=" + root
	appdata := filepath.Join(root, "appdata") // the game's user:// folder, not the user's own
	want := []string{"3", "actionRun: state 140's own transitions (entity 56, player 1, state 140)", "1", "140", "3", "2.0", "1", "false", "3", "1", "2"}
	for _, mode := range []string{"release", "debug"} {
		bin := filepath.Join(exports, mode, "halt.exe")
		b, err := exec.Command(python(t), kitPy, "export", "Windows Desktop", bin, "--mode", mode, "--project", proj,
			"--config", kitConfig, "--timeout", "600", "--follow-parent").CombinedOutput()
		if err != nil {
			t.Fatalf("kit.py export %s: %v\n%s", mode, err, tail(string(b), 20))
		}
		cmd := exec.Command(python(t), kitPy, "run-export", bin, "--timeout", "120", "--follow-parent", "--", tag)
		cmd.Env = append(os.Environ(), "APPDATA="+appdata)
		b, err = cmd.CombinedOutput()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		m := haltLine.FindStringSubmatch(string(b))
		if m == nil {
			t.Fatalf("%s: no HALT line (%v)\n%s", mode, err, tail(string(b), 20))
		}
		for i, w := range want {
			if m[i+1] != w {
				t.Errorf("%s: %s, not as written down: field %d is %q, not %q", mode, m[0], i+1, m[i+1], w)
			}
		}
		if err != nil {
			t.Errorf("%s: %v\n%s", mode, err, tail(string(b), 20))
		}
		t.Logf("%s export: %s", mode, m[0])
	}
}
