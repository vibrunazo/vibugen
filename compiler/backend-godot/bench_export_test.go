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

// TestExportBench is the benchmark in exported builds (docs/benchmark.md), through the kit. One project made for the
// bench holds every state and form (chars/<state>_<form>, harness/bench_main.tscn its main scene), and is exported as
// a desktop release, a desktop debug and a web build. The editor build runs each state, form and count once for the
// hashes every build must reach: the traced ticks' (which TestOpsBench checks against the probes), the state after the
// warm ticks, and the end state. The debug export runs each once under --strict and must exit 0 with those hashes; a
// release export reports no script error, so it is trusted only where the debug one agrees. The release export is
// then timed as the editor build was, interleaved, its hashes checked on every run, each run started only once no
// headless Godot and no bench game runs on the machine. The web build is timed in the browser: the test writes its
// driver page, web/bench.html, and the editor build's hashes, web/expected.txt. It runs only when VG_BENCH_EXPORT is
// set, and skips on purpose otherwise. VG_BENCH_EXPORT_DIR keeps the project and the exports; VG_BENCH_OUT names a
// file the release table is written to.
func TestExportBench(t *testing.T) {
	if os.Getenv("VG_BENCH_EXPORT") == "" {
		t.Skip("VG_BENCH_EXPORT is not set: the export benchmark runs only when asked")
	}
	needGodot(t)
	const reps, warm = 5, 300
	root := os.Getenv("VG_BENCH_EXPORT_DIR")
	if root == "" {
		root = t.TempDir()
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	proj, exports := filepath.Join(root, "project"), filepath.Join(root, "exports")
	tag := "vg-bench=" + root
	states := benchStates(t)
	traceFile := map[string]string{opsTrace: "res://traces/p12.trace", p29Trace: "res://traces/p29.trace"}
	name := func(s *benchState, form string) string {
		return s.char + map[bool]string{true: "base", false: ""}[s.baseline] + "_" + form
	}

	// the project, made for the bench: an export scans it
	files := map[string][]byte{
		"project.godot": []byte("config_version=5\n\n[application]\n\nconfig/name=\"vibugen bench\"\n" +
			"run/main_scene=\"res://harness/bench_main.tscn\"\n"),
		"export_presets.cfg": []byte(benchPresets),
	}
	for trace, as := range traceFile {
		b, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		files[strings.TrimPrefix(as, "res://")] = b
	}
	stagePath := strings.TrimPrefix(stageOption(t, oracleStage), "stage=")
	stageData, err := os.ReadFile(stagePath)
	if err != nil {
		t.Fatal(err)
	}
	const stageFile = "res://traces/stage.json"
	files[strings.TrimPrefix(stageFile, "res://")] = stageData
	for _, f := range []string{"trace_lib.gd", "bench_main.gd", "bench_main.tscn"} {
		b, err := os.ReadFile(filepath.Join(harnessSrc, f))
		if err != nil {
			t.Fatal(err)
		}
		files["harness/"+f] = b
	}
	for _, s := range states {
		for _, form := range benchForms {
			for p, b := range s.files(t, form, name(s, form)) {
				files[p] = b
			}
		}
	}
	if err := os.RemoveAll(proj); err != nil {
		t.Fatal(err)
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
	for _, e := range []struct{ preset, mode, out string }{
		{"Windows Desktop", "release", filepath.Join(exports, "release", "bench.exe")},
		{"Windows Desktop", "debug", filepath.Join(exports, "debug", "bench.exe")},
		{"Web", "release", filepath.Join(exports, "web", "index.html")},
	} {
		quiet(t)
		out, err := exec.Command(python(t), kitPy, "export", e.preset, e.out, "--mode", e.mode, "--project", proj,
			"--config", kitConfig, "--timeout", "600", "--follow-parent").CombinedOutput()
		if err != nil {
			t.Fatalf("kit.py export %s %s: %v\n%s", e.preset, e.mode, err, tail(string(out), 20))
		}
		t.Logf("exported %s, %s", e.preset, e.mode)
	}

	// the hashes every build must reach, from the editor build
	bench := regexp.MustCompile(benchLine)
	type ref struct{ traced, warm, end string }
	refs := map[string]ref{}
	args := func(s *benchState, form string, n int, trace, stage, as, out string) []string {
		a := []string{trace, as, strconv.Itoa(seedTick), strconv.Itoa(lastTick), out, strconv.Itoa(warm), strconv.Itoa(n), stage}
		if form == "interpreter" {
			a = append(a, "vm")
		}
		return a
	}
	runKey := func(s *benchState, form string, length int) string {
		return fmt.Sprintf("%s, %s, %d ticks", s.name, form, s.counts[form][length])
	}
	for _, s := range states {
		for _, form := range benchForms {
			dir := project(t, s.files(t, form, s.char))
			for length := 0; length < 2; length++ {
				trace, err := filepath.Abs(s.trace)
				if err != nil {
					t.Fatal(err)
				}
				log, code := runGodotWith(t, dir, "harness/bench.gd", 10*time.Minute, []string{"--fps", "0"},
					args(s, form, s.counts[form][length], trace, stagePath, s.char, filepath.Join(dir, "traced.txt"))...)
				m := bench.FindStringSubmatch(log)
				if code != 0 || m == nil {
					t.Fatalf("editor build, %s: exit %d\n%s", runKey(s, form, length), code, tail(log, 20))
				}
				refs[runKey(s, form, length)] = ref{m[3], m[4], m[5]}
			}
		}
	}

	// an exported build's run: its line, checked against the editor build's hashes
	appdata := filepath.Join(root, "appdata") // the games' user:// folder, not the user's own
	runExport := func(binary string, strict bool, s *benchState, form string, length int) float64 {
		t.Helper()
		kitArgs := []string{kitPy, "run-export", binary, "--timeout", "600", "--follow-parent"}
		if strict {
			kitArgs = append(kitArgs, "--strict")
		}
		kitArgs = append(append(kitArgs, "--"), args(s, form, s.counts[form][length], traceFile[s.trace], stageFile, name(s, form),
			"user://traced.txt")...)
		cmd := exec.Command(python(t), append(kitArgs, tag)...)
		cmd.Env = append(os.Environ(), "APPDATA="+appdata)
		out, err := cmd.CombinedOutput()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		m := bench.FindStringSubmatch(string(out))
		if code != 0 || m == nil {
			t.Fatalf("%s, %s: exit %d\n%s", binary, runKey(s, form, length), code, tail(string(out), 20))
		}
		if r := refs[runKey(s, form, length)]; (ref{m[3], m[4], m[5]}) != r {
			t.Fatalf("%s, %s: hashes %v, the editor build's %v", binary, runKey(s, form, length), ref{m[3], m[4], m[5]}, r)
		}
		usec, _ := strconv.ParseFloat(m[2], 64)
		return usec / float64(s.counts[form][length])
	}
	quietAll := func() {
		quiet(t)
		for leftoversExe(t, "bench.exe", tag) != 0 {
			time.Sleep(5 * time.Second)
		}
	}
	debug, release := filepath.Join(exports, "debug", "bench.exe"), filepath.Join(exports, "release", "bench.exe")
	for _, s := range states {
		for _, form := range benchForms {
			for length := 0; length < 2; length++ {
				quietAll()
				runExport(debug, true, s, form, length)
			}
		}
	}
	t.Log("the debug export, under --strict: every run exit 0, with the editor build's hashes")

	usPerTick := map[string]map[int][]float64{}
	for rep := 0; rep < reps; rep++ {
		for length := 0; length < 2; length++ {
			for _, s := range states {
				for _, form := range benchForms {
					quietAll()
					us := runExport(release, false, s, form, length)
					k := s.name + "/" + form
					if usPerTick[k] == nil {
						usPerTick[k] = map[int][]float64{}
					}
					usPerTick[k][length] = append(usPerTick[k][length], us)
					t.Logf("round %d, release, %s: %.1f µs a tick", rep, runKey(s, form, length), us)
				}
			}
		}
	}
	if n := leftoversExe(t, "bench.exe", tag); n != 0 {
		t.Errorf("%d bench games left running", n)
	}
	table := benchTable(t, states, usPerTick)
	t.Logf("the release export, %d rounds, %d warm ticks discarded; every run with the editor build's hashes\n%s", reps,
		warm, table)
	if p := os.Getenv("VG_BENCH_OUT"); p != "" {
		if err := os.WriteFile(p, []byte(table), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// the web build's driver page, and the hashes it must print
	var runs, expected []string
	for rep := 0; rep < reps; rep++ {
		for length := 0; length < 2; length++ {
			for _, s := range states {
				for _, form := range benchForms {
					a := args(s, form, s.counts[form][length], traceFile[s.trace], stageFile, name(s, form), "user://traced.txt")
					runs = append(runs, fmt.Sprintf("[%q, %q]", runKey(s, form, length), strings.Join(a, ",")))
					if rep == 0 {
						r := refs[runKey(s, form, length)]
						expected = append(expected, fmt.Sprintf("%s\ttraced=%s warm=%s hash=%s", runKey(s, form, length),
							r.traced, r.warm, r.end))
					}
				}
			}
		}
	}
	page := strings.Replace(benchDriver, "RUNS", "[\n"+strings.Join(runs, ",\n")+"\n]", 1)
	for p, b := range map[string]string{"bench.html": page, "expected.txt": strings.Join(expected, "\n") + "\n"} {
		if err := os.WriteFile(filepath.Join(exports, "web", p), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// benchTable gives the timings' table: by state and form, each count's min, median and max over the rounds, and
// the median less the baseline's. It fails the test where a state and form's two counts are more than 15% apart.
func benchTable(t *testing.T, states []*benchState, usPerTick map[string]map[int][]float64) string {
	t.Helper()
	median := func(v []float64) float64 {
		v = append([]float64(nil), v...)
		sort.Float64s(v)
		return v[len(v)/2]
	}
	var table strings.Builder
	table.WriteString("| State | Form | Timed ticks | ms a tick: min, median, max | Less the baseline's median, ms |\n" +
		"|---|---|---|---|---|\n")
	for _, s := range states {
		for _, form := range benchForms {
			k := s.name + "/" + form
			var meds []float64
			for length := 0; length < 2; length++ {
				v := append([]float64(nil), usPerTick[k][length]...)
				sort.Float64s(v)
				med := median(v)
				meds = append(meds, med)
				net := "–"
				if !s.baseline {
					net = fmt.Sprintf("%.4f", (med-median(usPerTick[s.name+", baseline/"+form][length]))/1000)
				}
				fmt.Fprintf(&table, "| %s | %s | %d | %.4f, %.4f, %.4f | %s |\n", s.name, form, s.counts[form][length],
					v[0]/1000, med/1000, v[len(v)-1]/1000, net)
			}
			if d := math.Abs(meds[0]-meds[1]) / meds[1]; d > 0.15 {
				t.Errorf("%s, %s: %d and %d timed ticks give medians %.1f and %.1f µs a tick (%.0f%% apart)", s.name,
					form, s.counts[form][0], s.counts[form][1], meds[0], meds[1], 100*d)
			}
		}
	}
	return table.String()
}

// leftoversExe counts the exported games named exe whose command line holds needle (kit.py leftovers --exe).
func leftoversExe(t *testing.T, exe, needle string) int {
	t.Helper()
	out, err := exec.Command(python(t), kitPy, "leftovers", "--exe", exe, "--needle="+needle).CombinedOutput()
	var exit *exec.ExitError
	if err == nil {
		return 0
	} else if errors.As(err, &exit) && exit.ExitCode() == 3 {
		t.Fatalf("kit.py leftovers --exe: the listing failed, so whether a game is left is unknown\n%s", out)
	} else if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("kit.py leftovers --exe: %v\n%s", err, out)
	}
	return strings.Count(string(out), "\n  pid ")
}

// benchPresets are the export presets: the desktop with its .pck beside the binary, and the web without threads;
// both carry the traces and the compiled bytes, which are not resources.
const benchPresets = `[preset.0]

name="Windows Desktop"
platform="Windows Desktop"
runnable=true
export_filter="all_resources"
include_filter="*.json, *.trace"
exclude_filter=""
export_path=""

[preset.0.options]

binary_format/embed_pck=false

[preset.1]

name="Web"
platform="Web"
runnable=true
export_filter="all_resources"
include_filter="*.json, *.trace"
exclude_filter=""
export_path=""

[preset.1.options]

variant/thread_support=false
`

// benchDriver is the web build's driver page: it runs each run in a fresh frame of the export (index.html, its
// arguments in the query), one after another, takes the BENCH line each posts back, and writes every line into the
// page, then DONE.
const benchDriver = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>vibugen bench, web</title></head>
<body><pre id="out"></pre>
<script>
const runs = RUNS;
const out = document.getElementById("out");
let i = 0;
function next() {
  if (i >= runs.length) { out.textContent += "DONE\n"; return; }
  const [label, args] = runs[i++];
  const frame = document.createElement("iframe");
  frame.width = 64; frame.height = 64;
  const done = (e) => {
    if (e.source !== frame.contentWindow) return;
    window.removeEventListener("message", done);
    out.textContent += label + "\t" + e.data + "\n";
    frame.remove();
    setTimeout(next, 500);
  };
  window.addEventListener("message", done);
  frame.src = "index.html?args=" + encodeURIComponent(args);
  document.body.appendChild(frame);
}
out.textContent = navigator.userAgent + "\n";
next();
</script></body></html>
`
