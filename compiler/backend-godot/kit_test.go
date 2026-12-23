//go:build go1.22

package godot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Every Godot launch goes through the owner's kit (runtimes/godot/addons/godot_kit, AGENTS.md): its scratch runner
// kills the whole process tree at the timeout, ends a run at the first script error (--strict), and takes Godot down
// as soon as the test binary that started it is gone (--follow-parent), as when the sweep kills one at its timeout.

var (
	kitPy     = filepath.Join("..", "..", "runtimes", "godot", "addons", "godot_kit", "kit.py")
	kitConfig = filepath.Join("..", "..", "runtimes", "godot", "godot_kit.toml") // the pinned engine, no import
)

// The kit's own exit codes; any other is the script's (kit.py scratch --help).
const (
	kitNeverRan    = 2
	kitScriptError = 3
	kitTimedOut    = 124
)

var (
	pythonOnce sync.Once
	pythonExe  string
	pythonErr  error
)

// needGodot skips the test, or fails it with VG_REQUIRE=1, when the kit cannot start Godot: GODOT_BIN unset (the
// engine; the kit takes a *_console.exe wrapper's engine itself) or no Python.
func needGodot(t *testing.T) {
	t.Helper()
	if os.Getenv("GODOT_BIN") == "" {
		skipOrFail(t, "GODOT_BIN is not set: the kit needs the Godot 4.8 engine")
	}
	if python(t) == "" {
		skipOrFail(t, "no Python for the kit: "+pythonErr.Error())
	}
}

// python is the interpreter itself, not a launcher in front of it: --follow-parent watches the process that started
// the kit, and a launcher would outlive the test binary.
func python(t *testing.T) string {
	pythonOnce.Do(func() {
		var b []byte
		b, pythonErr = exec.Command("python", "-c", "import sys; print(sys.executable)").Output()
		pythonExe = strings.TrimSpace(string(b))
		if pythonErr == nil && pythonExe == "" {
			pythonErr = errors.New("python printed no sys.executable")
		}
	})
	return pythonExe
}

// runGodot runs script (a path in the project dir) through the kit, with args after -- and then the project's folder
// as a tag (vg-project=<dir>: the kit runs Godot with --path ., so only a forwarded argument lets kit.py leftovers
// find the run), and gives what the kit and Godot printed and the exit code: the script's own, or kitScriptError or
// kitTimedOut. A run the kit never started, and one that died, fail the test. The project is never imported, so one the editor never
// scanned stays so.
func runGodot(t *testing.T, dir, script string, timeout time.Duration, args ...string) (string, int) {
	t.Helper()
	return runGodotWith(t, dir, script, timeout, nil, args...)
}

// runGodotWith is runGodot with more of the kit's own flags, such as --fps 0 for a timing run.
func runGodotWith(t *testing.T, dir, script string, timeout time.Duration, kitFlags []string, args ...string) (string, int) {
	t.Helper()
	return runGodotEnv(t, dir, script, timeout, kitFlags, nil, args...)
}

// userFolder is the environment that gives a launch a Godot user folder of its own. Godot writes its log there by
// project name, and the test projects have none, so launches of one process that run side by side each need one.
func userFolder(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	return append(os.Environ(), "APPDATA="+dir, "XDG_DATA_HOME="+dir)
}

// runGodotEnv is runGodotWith in the environment env, the test's own when nil.
func runGodotEnv(t *testing.T, dir, script string, timeout time.Duration, kitFlags, env []string, args ...string) (string, int) {
	t.Helper()
	needGodot(t)
	flags := append([]string{kitPy, "scratch", script, "--project", dir, "--config", kitConfig, "--no-import", "--strict",
		"--follow-parent", "--timeout", strconv.Itoa(int(timeout.Seconds()))}, kitFlags...)
	cmd := exec.Command(python(t), append(append(append(flags, "--"), args...), "vg-project="+dir)...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("the kit did not start: %v", err)
	}
	if code == kitNeverRan {
		t.Fatalf("the kit did not run %s:\n%s", script, tail(string(out), 20))
	}
	// Any other code is no script's (they quit with 0 or 1) nor the kit's: the engine died, or the kit did (Python exits
	// 1). Neither says anything of what the test checks, so sweep.py and swaps.py read this line as an error, no catch.
	if code != 0 && code != 1 && code != kitScriptError && code != kitTimedOut ||
		code == 1 && strings.Contains(string(out), "Traceback (most recent call last)") {
		t.Fatalf("Godot died in %s: exit %d (%#x):\n%s", script, code, uint32(code), tail(string(out), 20))
	}
	return string(out), code
}

// leftovers counts the headless Godot processes whose command line holds needle (kit.py leftovers).
func leftovers(t *testing.T, needle string, reap bool) int {
	t.Helper()
	args := []string{kitPy, "leftovers", "--needle=" + needle}
	if reap {
		args = append(args, "--reap")
	}
	out, err := exec.Command(python(t), args...).CombinedOutput()
	var exit *exec.ExitError
	if err == nil {
		return 0
	} else if errors.As(err, &exit) && exit.ExitCode() == 3 {
		t.Fatalf("kit.py leftovers: the listing failed, so whether a Godot is left is unknown\n%s", out)
	} else if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("kit.py leftovers: %v\n%s", err, out)
	}
	return strings.Count(string(out), "\n  pid ")
}

// kitProject writes a project the editor never scanned, holding one script, and gives its folder and the tag that
// finds its runs (the kit runs Godot with --path ., so only a forwarded argument names the run).
func kitProject(t *testing.T, script string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"project.godot": "config_version=5\n", "probe.gd": script} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, "vg-kit-check=" + filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir)
}

const neverQuits = "extends SceneTree\n\n\nfunc _initialize() -> void:\n\tpass # and never quit()\n"

// TestKitTimeout: a script that never quits ends as the kit's timeout, and no Godot is left.
func TestKitTimeout(t *testing.T) {
	needGodot(t)
	dir, tag := kitProject(t, neverQuits)
	start := time.Now()
	out, code := runGodot(t, dir, "probe.gd", 3*time.Second, tag)
	if code != kitTimedOut {
		t.Fatalf("exit %d, not the timeout's %d:\n%s", code, kitTimedOut, tail(out, 20))
	}
	if n := leftovers(t, tag, true); n > 0 {
		t.Errorf("%d Godot left after the timeout, %v after the start", n, time.Since(start))
	}
}

// TestKitScriptError: a script error before quit() ends the run at once with the kit's code for it; without --strict
// Godot would idle until the timeout.
func TestKitScriptError(t *testing.T) {
	needGodot(t)
	dir, tag := kitProject(t, "extends SceneTree\n\n\nfunc _initialize() -> void:\n\tvar a: Array = []\n\tprint(a[3])\n\tquit(0)\n")
	start := time.Now()
	out, code := runGodot(t, dir, "probe.gd", 60*time.Second, tag)
	took := time.Since(start)
	if code != kitScriptError || !strings.Contains(out, "SCRIPT ERROR") {
		t.Fatalf("exit %d, not %d with the error printed:\n%s", code, kitScriptError, tail(out, 20))
	}
	if took > 15*time.Second {
		t.Errorf("the run took %v to end after its error", took)
	}
	if n := leftovers(t, tag, true); n > 0 {
		t.Errorf("%d Godot left after the error", n)
	}
}

// TestKitCallerKilled: a test binary killed while its Godot runs, the shape the sweep makes when it kills one at its
// timeout. With --follow-parent no Godot is left within a few seconds. Without it the Godot is still there: the check
// can see a leak (that Godot is then killed by its tag).
func TestKitCallerKilled(t *testing.T) {
	if dir := os.Getenv("VG_KIT_CHILD"); dir != "" { // the test binary that gets killed
		args := []string{kitPy, "scratch", "probe.gd", "--project", dir, "--config", kitConfig, "--no-import",
			"--strict", "--timeout", "90"}
		if os.Getenv("VG_KIT_FOLLOW") == "1" {
			args = append(args, "--follow-parent")
		}
		_ = exec.Command(python(t), append(args, "--", os.Getenv("VG_KIT_TAG"))...).Run()
		return
	}
	needGodot(t)
	for _, follow := range []bool{false, true} {
		name := map[bool]string{false: "without --follow-parent", true: "with --follow-parent"}[follow]
		t.Run(name, func(t *testing.T) {
			dir, tag := kitProject(t, neverQuits)
			child := childCmd("^TestKitCallerKilled$", "VG_KIT_CHILD="+dir, "VG_KIT_TAG="+tag,
				"VG_KIT_FOLLOW="+map[bool]string{false: "0", true: "1"}[follow])
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			defer leftovers(t, tag, true)
			deadline := time.Now().Add(30 * time.Second)
			for leftovers(t, tag, false) == 0 {
				if time.Now().After(deadline) {
					_ = child.Process.Kill()
					t.Fatal("the child's Godot never started")
				}
				time.Sleep(250 * time.Millisecond)
			}
			if err := child.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = child.Wait()
			killed := time.Now()
			left := leftovers(t, tag, false)
			for left > 0 && time.Since(killed) < 5*time.Second {
				time.Sleep(250 * time.Millisecond)
				left = leftovers(t, tag, false)
			}
			switch {
			case follow && left > 0:
				t.Errorf("%d Godot left 5 s after the test binary was killed", left)
			case !follow && left == 0:
				t.Errorf("no Godot left without --follow-parent: this check cannot see a leak")
			default:
				t.Logf("%d Godot left %v after the test binary was killed", left, time.Since(killed).Round(time.Millisecond))
			}
		})
	}
}
