//go:build go1.22

package godot

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// loadTemplates are the runtime's ported scripts the stand-in controllers copy, in turn (docs/load-time.md).
var loadTemplates = []string{"input/command.gd", "input/input_buffer.gd", "input/command_list.gd",
	"core/state_runner.gd", "core/entity.gd", "rendering/palfx.gd", "rendering/blend.gd", "vm/controllers.gd"}

var loadLine = regexp.MustCompile(`LOADTIME runtime_us=(\d+) runtime_scripts=(\d+) set_us=(\d+) set_scripts=(\d+)`)

// TestLoadTime: script load time (docs/load-time.md, plan 7.4). A project holds the runtime, 89 stand-in controller
// scripts (copies of the runtime's ported scripts, class_name taken out) and the ops fixture's generated states. Each
// run is a fresh Godot that loads the runtime, then one set: all 89 stand-ins, 58, 44, 32 or none, or ops's states;
// from source (the kit's scratch, headless) and in a desktop release export, five runs a set and way, interleaved,
// each started only once no headless Godot runs on the machine. It logs the medians, the spread, and a fit of the
// sets' time against scripts and lines. It runs only when VG_LOADTIME is set; VG_LOADTIME_OUT names a file the table
// is written to; VG_LOADTIME_DIR keeps the project and its export there.
func TestLoadTime(t *testing.T) {
	if os.Getenv("VG_LOADTIME") == "" {
		t.Skip("VG_LOADTIME is not set: the load-time measurement runs only when asked")
	}
	needGodot(t)
	const reps = 5
	dir := os.Getenv("VG_LOADTIME_DIR") // kept, to look into the project and its export; a fresh one when unset
	if dir == "" {
		dir = t.TempDir()
	} else if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"project.godot": []byte("config_version=5\n\n[application]\n\nconfig/name=\"vibugen load time\"\n" +
			"run/main_scene=\"res://harness/loadtime_main.tscn\"\n"),
		// the bench's presets, which also export the list files the runs read (a .txt file is not a resource, and the
		// export leaves out what its include filter does not name)
		"export_presets.cfg": []byte(strings.Replace(benchPresets, `include_filter="*.json, *.trace"`,
			`include_filter="*.json, *.trace, loadtime/*.txt"`, 1)),
	}
	for _, f := range []string{"loadtime_lib.gd", "loadtime_run.gd", "loadtime_main.gd", "loadtime_main.tscn"} {
		b, err := os.ReadFile(filepath.Join(harnessSrc, f))
		if err != nil {
			t.Fatal(err)
		}
		files["harness/"+f] = b
	}
	// the runtime's scripts, the first phase of every run
	var runtime []string
	filepath.WalkDir(runtimeSrc, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".gd") {
			rel, _ := filepath.Rel(runtimeSrc, p)
			runtime = append(runtime, "res://vibugen_runtime/"+filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(runtime)
	files["loadtime/runtime.txt"] = []byte(strings.Join(runtime, "\n") + "\n")
	// the stand-ins
	type set struct {
		name         string
		paths        []string
		scripts, loc int
	}
	var standins []string
	lines := map[string]int{}
	for i := 0; i < 89; i++ {
		b, err := os.ReadFile(filepath.Join(runtimeSrc, filepath.FromSlash(loadTemplates[i%len(loadTemplates)])))
		if err != nil {
			t.Fatal(err)
		}
		text := regexp.MustCompile(`(?m)^class_name .*\n`).ReplaceAllString(string(b), "")
		p := fmt.Sprintf("loadtime/controllers/standin_%02d.gd", i)
		files[p] = []byte(text)
		lines["res://"+p] = strings.Count(text, "\n")
		standins = append(standins, "res://"+p)
	}
	var sets []set
	for _, n := range []int{89, 58, 44, 32, 0} {
		s := set{name: fmt.Sprintf("controllers %d", n), paths: standins[:n], scripts: n}
		for _, p := range s.paths {
			s.loc += lines[p]
		}
		sets = append(sets, s)
	}
	// two sets of 32 of one size each, small and large, so that the fit can tell a script's cost from a line's
	for _, v := range []struct{ name, template string }{{"small", "input/command_list.gd"}, {"large", "vm/exp.gd"}} {
		b, err := os.ReadFile(filepath.Join(runtimeSrc, filepath.FromSlash(v.template)))
		if err != nil {
			t.Fatal(err)
		}
		text := regexp.MustCompile(`(?m)^class_name .*\n`).ReplaceAllString(string(b), "")
		s := set{name: fmt.Sprintf("32 %s (%s)", v.name, v.template), scripts: 32}
		for i := 0; i < 32; i++ {
			p := fmt.Sprintf("loadtime/controllers/%s_%02d.gd", v.name, i)
			files[p] = []byte(text)
			s.paths = append(s.paths, "res://"+p)
			s.loc += strings.Count(text, "\n")
		}
		sets = append(sets, s)
	}
	// the anchor: ops's generated states (the committed golden files)
	ops := set{name: "ops's states"}
	golden := filepath.Join("testdata", "ops")
	filepath.WalkDir(golden, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(golden, p)
			b, _ := os.ReadFile(p)
			files[filepath.ToSlash(rel)] = b
			if strings.HasSuffix(p, ".gd") {
				ops.paths = append(ops.paths, "res://"+filepath.ToSlash(rel))
				ops.loc += strings.Count(string(b), "\n")
			}
		}
		return nil
	})
	sort.Strings(ops.paths)
	ops.scripts = len(ops.paths)
	sets = append(sets, ops)
	for i, s := range sets {
		files[fmt.Sprintf("loadtime/set_%d.txt", i)] = []byte(strings.Join(s.paths, "\n") + "\n")
	}
	for p, b := range files {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
	}
	if _, err := CopyRuntime(runtimeSrc, filepath.Join(dir, "vibugen_runtime")); err != nil {
		t.Fatal(err)
	}
	runtimeLoc := 0
	for _, p := range runtime {
		b, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, "res://"))))
		runtimeLoc += strings.Count(string(b), "\n")
	}

	parse := func(out string, i int) (float64, float64) {
		m := loadLine.FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no LOADTIME line:\n%s", tail(out, 20))
		}
		// a run that read fewer scripts than its lists name timed something else (an export that left the lists out
		// read none)
		if m[2] != strconv.Itoa(len(runtime)) || m[4] != strconv.Itoa(len(sets[i].paths)) {
			t.Fatalf("%s: the run loaded %s and %s scripts, not the lists' %d and %d", sets[i].name, m[2], m[4],
				len(runtime), len(sets[i].paths))
		}
		r, _ := strconv.ParseFloat(m[1], 64)
		s, _ := strconv.ParseFloat(m[3], 64)
		return r, s
	}
	type key struct {
		way string
		set int
	}
	setUs, runtimeUs := map[key][]float64{}, map[string][]float64{}
	record := func(way string, i int, r, s float64) {
		setUs[key{way, i}] = append(setUs[key{way, i}], s)
		runtimeUs[way] = append(runtimeUs[way], r)
	}
	// from source: a fresh, unscanned project, through the kit's scratch
	for rep := 0; rep < reps; rep++ {
		for i := range sets {
			quiet(t)
			out, code := runGodot(t, dir, "harness/loadtime_run.gd", 120*time.Second, fmt.Sprintf("res://loadtime/set_%d.txt", i))
			if code != 0 {
				t.Fatalf("source, %s: exit %d\n%s", sets[i].name, code, tail(out, 20))
			}
			r, s := parse(out, i)
			record("source", i, r, s)
		}
	}
	// the desktop release export
	exe := filepath.Join(dir, "exports", "loadtime.exe")
	if out, err := exec.Command(python(t), kitPy, "export", "Windows Desktop", exe, "--mode", "release", "--project",
		dir, "--config", kitConfig, "--timeout", "600", "--follow-parent").CombinedOutput(); err != nil {
		t.Fatalf("kit.py export: %v\n%s", err, tail(string(out), 20))
	}
	tag := "vg-loadtime=" + filepath.Base(dir)
	for rep := 0; rep < reps; rep++ {
		for i := range sets {
			quiet(t)
			for leftoversExe(t, "loadtime.exe", tag) != 0 {
				time.Sleep(5 * time.Second)
			}
			cmd := exec.Command(python(t), kitPy, "run-export", exe, "--timeout", "120", "--follow-parent", "--",
				fmt.Sprintf("res://loadtime/set_%d.txt", i), tag)
			cmd.Env = append(os.Environ(), "APPDATA="+filepath.Join(dir, "appdata"))
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			r, s := parse(string(out), i)
			record("release export", i, r, s)
		}
	}

	median := func(v []float64) (float64, float64, float64) {
		w := append([]float64{}, v...)
		sort.Float64s(w)
		return w[len(w)/2], w[0], w[len(w)-1]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "the runtime: %d scripts, %d lines; the stand-ins: 89 scripts, %d lines; ops's states: %d scripts, %d lines\n\n",
		len(runtime), runtimeLoc, sets[0].loc, ops.scripts, ops.loc)
	b.WriteString("| Way | Set | Scripts | Lines | Median (ms) | Least, most (ms) |\n|---|---|---|---|---|---|\n")
	for _, way := range []string{"source", "release export"} {
		m, lo, hi := median(runtimeUs[way])
		fmt.Fprintf(&b, "| %s | the runtime (first phase, all %d runs) | %d | %d | %.2f | %.2f, %.2f |\n", way,
			len(runtimeUs[way]), len(runtime), runtimeLoc, m/1000, lo/1000, hi/1000)
		for i, s := range sets {
			m, lo, hi := median(setUs[key{way, i}])
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %.2f | %.2f, %.2f |\n", way, s.name, s.scripts, s.loc, m/1000, lo/1000, hi/1000)
		}
	}
	// a fit of the stand-in sets' medians (all but ops's), through zero, as the empty set takes none: µs = a * scripts +
	// p * lines (least squares)
	for _, way := range []string{"source", "release export"} {
		var sxx, sxy, syy, sxt, syt float64
		var pts [][3]float64
		for i, s := range sets[:7] {
			m, _, _ := median(setUs[key{way, i}])
			x, y := float64(s.scripts), float64(s.loc)
			sxx, sxy, syy, sxt, syt = sxx+x*x, sxy+x*y, syy+y*y, sxt+x*m, syt+y*m
			pts = append(pts, [3]float64{x, y, m})
		}
		det := sxx*syy - sxy*sxy
		a, p := (sxt*syy-syt*sxy)/det, (syt*sxx-sxt*sxy)/det
		var worst float64
		for _, q := range pts {
			if q[2] >= 1000 { // the empty set's median is noise around 0
				worst = math.Max(worst, math.Abs(a*q[0]+p*q[1]-q[2])/q[2])
			}
		}
		all, _, _ := median(setUs[key{way, 0}])
		bola, _, _ := median(setUs[key{way, 1}])
		fmt.Fprintf(&b, "\n%s: fit %.0f µs a script + %.1f µs a line (each set's median within %.0f%% of it); Bola's 58 against all 89 saves %.1f ms of %.1f ms\n",
			way, a, p, 100*worst, (all-bola)/1000, all/1000)
	}
	t.Logf("\n%s", b.String())
	if p := os.Getenv("VG_LOADTIME_OUT"); p != "" {
		if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
