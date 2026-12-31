//go:build go1.22

package godot

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/stage"
)

// The comparison of step 3 (Milestone 1a): ops's generated states, run on the Godot runtime from tick 139 of probe
// 12's stored trace, against that trace on ticks 140 to 169, value for value, floats as their 32-bit patterns. Each
// run assembles a project the editor has never scanned: the runtime as CopyRuntime copies it, the generated character
// and the harness's trace_run.gd. Godot runs through the kit (kit_test.go): it needs GODOT_BIN and Python; without
// them the test skips.

var (
	opsTrace   = filepath.Join("..", "..", "oracle", "probes", "traces", "p12-ticks139-169.trace")
	runtimeSrc = runtimeFolder()
	harnessSrc = harnessFolder()
)

// harnessFolder is the harness the tests copy from: VG_HARNESS_SRC when set (runtimes/godot/harness/golden_plants.py
// runs the golden image on a planted copy), else the repository's.
func harnessFolder() string {
	if s := os.Getenv("VG_HARNESS_SRC"); s != "" {
		return s
	}
	return filepath.Join("..", "..", "runtimes", "godot", "harness")
}

// runtimeFolder is the runtime the comparison copies: VG_RUNTIME_SRC when set (runtimes/godot/harness/sweep.py runs
// the comparison on altered copies), else the repository's.
func runtimeFolder() string {
	if s := os.Getenv("VG_RUNTIME_SRC"); s != "" {
		return s
	}
	return filepath.Join("..", "..", "runtimes", "godot", "vibugen_runtime")
}

// traceSuffix is what a stored trace's name has after its run's.
var traceSuffix = regexp.MustCompile(`(-tev|-ticks\d+-\d+)?\.trace$`)

const seedTick, lastTick = 139, 169

// project assembles a fresh Godot project holding the runtime, files, and the harness's trace runner and bench.
func project(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "project.godot"), []byte("config_version=5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CopyRuntime(runtimeSrc, filepath.Join(dir, "vibugen_runtime")); err != nil {
		t.Fatal(err)
	}
	all := map[string][]byte{}
	for _, name := range []string{"trace_run.gd", "trace_lib.gd", "bench.gd", "cmd_trace.gd", "runner.gd", "hitdef_run.gd",
		"blend_adapter.gd", "palfx_adapter.gd"} {
		b, err := os.ReadFile(filepath.Join(harnessSrc, name))
		if err != nil {
			t.Fatal(err)
		}
		all["harness/"+name] = b
	}
	for p, b := range files {
		all[p] = b
		if name, ok := strings.CutSuffix(strings.TrimPrefix(p, "chars/"), "/constants.gd"); ok && strings.HasPrefix(p, "chars/") {
			bakedAnimationsMu.Lock()
			if anims := bakedAnimations[name]; anims != nil {
				all["chars/"+name+"/data/animations.tres"] = anims
			}
			bakedAnimationsMu.Unlock()
		}
	}
	for p, b := range all {
		dst := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// oracleStage is vibugen's stage, which the oracle runs on unless a probe names another; vgbolagold's is Bola's.
var (
	oracleStage = filepath.Join("..", "..", "oracle", "config", "stage", "oracle.def")
	bolaStage   = filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgbolagold", "stage.def")
)

// stageOption builds a stage's data from its .def as the world reads it (compiler/stage, for the pin's game width of
// 320), and gives the trace runner's option naming it.
func stageOption(t *testing.T, def string) string {
	t.Helper()
	s, err := stage.Load(def, 320)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "stage.json")
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return "stage=" + out
}

// traceLimit ends a trace run that hangs. It is a hang's limit, not a slow machine's: probe 67s takes the interpreter 64 seconds alone on
// the owner's machine and 72 to 169 beside other programs, and on GitHub's 299; probe 67 there once passed 302, over the 5 minutes this was.
const traceLimit = 15 * time.Minute

// lastWholeTick is the last tick a trace holds whole, numbered as tickKeys does: the one before its last T line, -1 for none.
func lastWholeTick(trace string) int {
	keys, whole, cur := newTickKeys(), -1, -1
	for _, l := range strings.Split(trace, "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == "T" {
			if n, err := strconv.Atoi(f[1]); err == nil {
				whole, cur = cur, keys.next(n)
			}
		}
	}
	return whole
}

// runTrace runs the trace runner in the project on the character name from the oracle trace's seed tick, and gives
// its trace, what Godot printed, and whether it printed a script error (the kit ends the run there). options go to
// the runner: vm (the interpreter runs the character's compiled bytes), nonfinite (a non-finite store is not a stop),
// stage (the run's stage, vibugen's oracle stage when none is given).
//
// With the option coverage (and vm), what the run reached is compared with its stored file (coverage_test.go), and with
// coverage=<group> it is kept in groupCoverage; the trace returned is without it.
func runTrace(t *testing.T, dir, trace, name string, seed, last int, options ...string) (string, string, bool) {
	t.Helper()
	coverage, group := false, ""
	for i, o := range options {
		if o == "coverage" || strings.HasPrefix(o, "coverage=") {
			coverage, group = !mutated(), strings.TrimPrefix(strings.TrimPrefix(o, "coverage"), "=")
			options = append(append([]string{}, options[:i]...), options[i+1:]...)
			break
		}
	}
	if coverage {
		options = append(options, "coverage")
	}
	oracle, err := filepath.Abs(trace)
	if err != nil {
		t.Fatal(err)
	}
	named := false
	for _, o := range options {
		named = named || strings.HasPrefix(o, "stage=")
	}
	if !named {
		options = append(options, stageOption(t, oracleStage))
	}
	out := filepath.Join(dir, "godot.trace")
	log, code := runGodot(t, dir, "harness/trace_run.gd", traceLimit,
		append([]string{oracle, name, strconv.Itoa(seed), strconv.Itoa(last), out}, options...)...)
	b, _ := os.ReadFile(out)
	if code == kitTimedOut { // what a run that was cut has written ends anywhere, and says nothing of the runtime
		t.Fatalf("the run did not finish in time: cut after %v, the last whole tick %d of %d", traceLimit, lastWholeTick(string(b)), last)
	}
	if code == 1 && !strings.Contains(string(b), "STOP ") || code == 0 && len(b) == 0 {
		// The runner quits with 1 only after it wrote the stop (trace_run.gd): this run ended before it
		t.Fatalf("Godot died before the runner's end: exit %d, a trace of %d bytes:\n%s", code, len(b), tail(log, 20))
	}
	if _, err := os.Stat(filepath.Join(dir, ".godot")); err == nil {
		t.Errorf("the run made a .godot folder: the project was scanned")
	}
	got := string(b)
	if coverage {
		c := readCoverage(t, dir, name, seed, got)
		if group == "" {
			checkCoverage(t, traceSuffix.ReplaceAllString(filepath.Base(trace), ""), c)
		} else {
			groupCoverageMu.Lock()
			groupCoverage[group] = append(groupCoverage[group], c)
			groupCoverageMu.Unlock()
		}
		if i := strings.Index(got, "\nU "); i >= 0 { // the U lines are the trace's last
			got = got[:i+1]
		}
	}
	return got, log, code == kitScriptError
}

// oracleTick is one tick of the oracle's trace, by slot: E's fields, W's fields and V's values; and the camera's x
// and y from the T line.
type oracleTick struct {
	e, w map[int][]string
	v    map[int]map[string]string
	cam  [2]string
	rs   string   // the T line's round state
	n    int      // and its frame counter
	k    []string // the headless observer's K line: scale, y target, zoom-in delay, snap, previous tracking
	// the headless observer's O line, the round's state: each field left of its bar by name, a pair as "a,b" (the
	// settings right of the bar are the World's inputs, never compared); nil where the trace has no O line
	o map[string]string
}

// oPairs are the O line's fields that hold one value for each side.
var oPairs = map[string]bool{"wintype": true, "wins": true, "effloss": true, "pal": true}

// parseO reads an O line's fields left of its bar.
func parseO(f []string) map[string]string {
	m := map[string]string{}
	for i := 1; i < len(f) && f[i] != "|"; {
		if oPairs[f[i]] && i+2 < len(f) {
			m[f[i]] = f[i+1] + "," + f[i+2]
			i += 3
		} else if i+1 < len(f) {
			m[f[i]] = f[i+1]
			i += 2
		} else {
			break
		}
	}
	return m
}

// tickKeys numbers a trace's ticks: a round after the first starts its ticks at 0 again, and they are numbered on from
// the last round's, as the trace runner does (TraceLib.read_trace).
type tickKeys struct{ base, cur int }

func newTickKeys() *tickKeys { return &tickKeys{cur: -1} }

func (k *tickKeys) next(tick int) int {
	if k.base+tick <= k.cur {
		k.base = k.cur + 1
	}
	k.cur = k.base + tick
	return k.cur
}

func readOracle(t *testing.T, trace string) map[int]*oracleTick {
	t.Helper()
	keys := newTickKeys()
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	ticks := map[int]*oracleTick{}
	var cur *oracleTick
	slotOfID := map[string]int{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch f[0] {
		case "T":
			n, _ := strconv.Atoi(f[1])
			cur = &oracleTick{e: map[int][]string{}, w: map[int][]string{}, v: map[int]map[string]string{}}
			if len(f) > 7 {
				cur.cam = [2]string{f[6], f[7]}
			}
			if len(f) > 3 {
				cur.rs = f[3]
				cur.n, _ = strconv.Atoi(f[2])
			}
			ticks[keys.next(n)] = cur
		case "E":
			slot, _ := strconv.Atoi(f[2])
			cur.e[slot] = f
			slotOfID[f[3]] = slot
		case "W":
			cur.w[slotOfID[f[1]]] = f
		case "O":
			cur.o = parseO(f)
		case "K": // K scale s ywb y zidt z snap n prev l r h lo
			if len(f) == 14 {
				cur.k = []string{f[2], f[4], f[6], f[8], f[10], f[11], f[12], f[13]}
			}
		case "V":
			slot, _ := strconv.Atoi(f[2])
			m := map[string]string{}
			for _, kv := range f[3:] {
				p := strings.SplitN(kv, "=", 2)
				m[p[0]] = p[1]
			}
			cur.v[slot] = m
		}
	}
	return ticks
}

// f32Pattern writes an oracle float (9 significant digits, enough for a float32) as the trace runner writes floats.
// A NaN is "f:nan": the oracle's text does not keep a NaN's bits (probe 28).
func f32Pattern(s string) string {
	f, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return "unreadable:" + s
	}
	return nanPattern(fmt.Sprintf("f:%08x", math.Float32bits(float32(f))))
}

// nanPattern writes a float pattern of the runtime's that is a NaN, whatever its sign and payload, as "f:nan".
func nanPattern(p string) string {
	if !strings.HasPrefix(p, "f:") {
		return p
	}
	b, err := strconv.ParseUint(p[2:], 16, 32)
	if err == nil && b&0x7f800000 == 0x7f800000 && b&0x007fffff != 0 {
		return "f:nan"
	}
	return p
}

func kvs(fields []string) map[string]string {
	m := map[string]string{}
	for _, kv := range fields {
		if p := strings.SplitN(kv, "=", 2); len(p) == 2 {
			m[p[0]] = nanPattern(p[1])
		}
	}
	return m
}

// parseMap reads a variable map, "{k=v,...}", writing floats as patterns when floats is set.
func parseMap(s string, floats bool) map[string]string {
	m := map[string]string{}
	for _, kv := range strings.Split(strings.Trim(s, "{}"), ",") {
		if p := strings.SplitN(kv, "=", 2); len(p) == 2 {
			if floats && !strings.HasPrefix(p[1], "f:") && !strings.HasPrefix(p[1], "notf32:") {
				p[1] = f32Pattern(p[1])
			}
			m[p[0]] = nanPattern(p[1])
		}
	}
	return m
}

// comparison is what compareTrace found: values compared by line kind, and the differences, in order.
type comparison struct {
	compared map[string]int
	diffs    []string
	stop     string
	form     string // the form that ran, where a test's own comparison asks (probeScenarioWith)
}

// compareTrace compares the runtime's trace with the oracle's on ticks seedTick+1 to lastTick. leftOut are variable
// indices whose controllers were left out: they are compared nowhere.
func compareTrace(oracle map[int]*oracleTick, got string, leftOut map[int]bool, seed, last int) comparison {
	c := comparison{compared: map[string]int{}}
	diff := func(format string, a ...any) { c.diffs = append(c.diffs, fmt.Sprintf(format, a...)) }
	type gotTick struct {
		e, w, v map[int]map[string]string
		k, o    map[string]string
		rs      string
		n       int
	}
	ticks := map[int]*gotTick{}
	for _, l := range strings.Split(got, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		if f[0] == "STOP" {
			c.stop = strings.Join(f[1:], " ")
			continue
		}
		m := kvs(f[1:])
		n, _ := strconv.Atoi(m["t"])
		slot, _ := strconv.Atoi(m["slot"])
		if ticks[n] == nil {
			ticks[n] = &gotTick{e: map[int]map[string]string{}, w: map[int]map[string]string{}, v: map[int]map[string]string{}}
		}
		switch f[0] {
		case "E":
			ticks[n].e[slot] = m
		case "W":
			ticks[n].w[slot] = m
		case "V":
			ticks[n].v[slot] = m
		case "K":
			ticks[n].k = m
		case "R":
			ticks[n].rs = m["rs"]
			ticks[n].n, _ = strconv.Atoi(m["frame"])
		case "O":
			ticks[n].o = m
		}
	}
	eFields := []struct {
		name  string
		index int
		float bool
	}{{"state", 7, false}, {"statetype", 8, false}, {"movetype", 9, false}, {"vx", 12, true}, {"vy", 13, true},
		{"anim", 14, false}, {"elem", 15, false}, {"life", 16, false}, {"power", 17, false}, {"ctrl", 18, false},
		{"facing", 19, true}, {"hitpause", 20, false}, {"pausetime", 21, false}, {"shake", 22, false}, {"targets", 23, false}}
	for n := seed + 1; n <= last; n++ {
		o, g := oracle[n], ticks[n]
		if g == nil {
			diff("tick %d: missing from the runtime's trace", n)
			continue
		}
		// the round state: the T line's, against the world's (R)
		c.compared["R"]++
		if g.rs != o.rs {
			diff("tick %d round state: oracle %s, runtime %s", n, o.rs, g.rs)
		}
		// the frames from the tick before to this one: more than one in a KO's slow motion
		if n > seed+1 && oracle[n-1] != nil && ticks[n-1] != nil {
			c.compared["T"]++
			if want, have := o.n-oracle[n-1].n, g.n-ticks[n-1].n; want != have {
				diff("tick %d frames since the tick before: oracle %d, runtime %d", n, want, have)
			}
		}
		// the round's state: the observer's O line where the trace has it, field by field, against the runtime's O
		names := make([]string, 0, len(o.o))
		for name := range o.o {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			c.compared["O"]++
			if g.o[name] != o.o[name] {
				diff("tick %d O %s: oracle %s, runtime %s", n, name, o.o[name], g.o[name])
			}
		}
		// the camera: the T line's x and y, and the observer's K line where the trace has it, against the runtime's K
		for i, name := range []string{"camx", "camy"} {
			c.compared["K"]++
			if want := f32Pattern(o.cam[i]); g.k[name] != want {
				diff("tick %d K %s: oracle %s, runtime %s", n, name, want, g.k[name])
			}
		}
		for i, name := range []string{"scale", "ywb", "zidt", "snap", "prevl", "prevr", "prevh", "prevlo"} {
			if len(o.k) == 0 {
				break
			}
			want := o.k[i]
			if name != "snap" {
				want = f32Pattern(want)
			}
			c.compared["K"]++
			if g.k[name] != want {
				diff("tick %d K %s: oracle %s, runtime %s", n, name, want, g.k[name])
			}
		}
		c.compared["E"]++
		if len(g.e) != len(o.e) {
			diff("tick %d: %d entities in the oracle's trace, %d in the runtime's", n, len(o.e), len(g.e))
		}
		for slot, e := range o.e {
			ge := g.e[slot]
			for _, fd := range eFields {
				want := e[fd.index]
				if fd.float {
					want = f32Pattern(want)
				}
				c.compared["E"]++
				if ge[fd.name] != want {
					diff("tick %d slot %d E %s: oracle %s, runtime %s", n, slot, fd.name, want, ge[fd.name])
				}
			}
			w, gw := o.w[slot], g.w[slot]
			if w == nil { // a trace that keeps its W lines on the seed tick only (probe 30's)
				if len(o.w) > 0 {
					diff("tick %d slot %d: no W line in the oracle's trace", n, slot)
				}
			} else {
				for _, xy := range [][2]string{{"x", w[3]}, {"y", w[5]}} {
					c.compared["W"]++
					if want := f32Pattern(xy[1]); gw[xy[0]] != want {
						diff("tick %d slot %d W %s: oracle %s, runtime %s", n, slot, xy[0], want, gw[xy[0]])
					}
				}
				for i, name := range []string{"vars", "fvars", "sysvars", "sysfvars"} {
					floats := strings.HasPrefix(name, "f") || strings.HasPrefix(name, "sysf")
					om, gm := parseMap(w[7+2*i], floats), parseMap(gw[name], false)
					keys := map[string]bool{}
					for k := range om {
						keys[k] = true
					}
					for k := range gm {
						keys[k] = true
					}
					for k := range keys {
						idx, _ := strconv.Atoi(k)
						if leftOut[idx] && (name == "vars" || name == "fvars") {
							continue
						}
						c.compared["W"]++
						if om[k] != gm[k] {
							diff("tick %d slot %d W %s[%s]: oracle %q, runtime %q", n, slot, name, k, om[k], gm[k])
						}
					}
				}
			}
			for k, v := range o.v[slot] {
				idx, _ := strconv.Atoi(strings.TrimPrefix(k, "f"))
				if leftOut[idx] {
					continue
				}
				want := v
				if strings.HasPrefix(k, "f") {
					want = f32Pattern(v)
				}
				c.compared["V"]++
				if g.v[slot][k] != want {
					diff("tick %d slot %d V %s: oracle %s, runtime %s", n, slot, k, want, g.v[slot][k])
				}
			}
		}
	}
	return c
}

func opsLeftOutIndices() map[int]bool {
	m := map[int]bool{}
	for r := range opsLeftOut {
		m[r] = true
	}
	return m
}

func (c comparison) String() string {
	var kinds []string
	for k, n := range c.compared {
		kinds = append(kinds, fmt.Sprintf("%s %d", k, n))
	}
	sort.Strings(kinds)
	return fmt.Sprintf("compared %s; %d differ", strings.Join(kinds, ", "), len(c.diffs))
}

// vmBytes gives ops's compiled bytes without the controllers skip names ("file:line"), as chars/ops/bytecode.json:
// the interpreter leaves out what the generated forms leave out.
func vmBytes(t *testing.T, skip map[string]string) []byte {
	t.Helper()
	return withoutControllers(t, opsBC, skip)
}

// withoutControllers gives compiled bytes (cns.Result.Bytecode's JSON) without the controllers skip names by
// "file:line"; every one it names must be found.
func withoutControllers(t *testing.T, bc []byte, skip map[string]string) []byte {
	t.Helper()
	var ch map[string]any
	if err := json.Unmarshal(bc, &ch); err != nil {
		t.Fatal(err)
	}
	left := 0
	for _, s := range ch["states"].([]any) {
		st := s.(map[string]any)
		keep := []any{} // an empty state stays a list, not null
		for _, c := range st["controllers"].([]any) {
			ct := c.(map[string]any)
			if _, ok := skip[fmt.Sprintf("%s:%d", ct["file"], int(ct["line"].(float64)))]; ok {
				left++
				continue
			}
			keep = append(keep, c)
		}
		st["controllers"] = keep
	}
	if left != len(skip) {
		t.Fatalf("%d of the %d controllers to leave out found in the compiled bytes", left, len(skip))
	}
	b, err := json.Marshal(ch)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestOpsTrace: ops's states in the three forms, run on the runtime, against probe 12's trace on ticks 140 to 169:
// the generated plain and fallback forms, and IKEMEN GO's compiled bytes run by the interpreter.
func TestOpsTrace(t *testing.T) {
	needGodot(t)
	ch := ops(t)
	skip := opsSkip(t, ch)
	var rows []int
	for r := range opsLeftOut {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	var names []string
	for _, r := range rows {
		names = append(names, fmt.Sprintf("%d (%s)", r, opsLeftOut[r]))
	}
	t.Logf("left out, %d rows, compared nowhere: %s", len(rows), strings.Join(names, ", "))
	oracle := readOracle(t, opsTrace)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "ops", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			files := out.Files
			if form == "interpreter" {
				files = map[string][]byte{"chars/ops/constants.gd": out.Files["chars/ops/constants.gd"],
					"chars/ops/bytecode.json": vmBytes(t, skip)}
			}
			var opts []string
			if form == "interpreter" {
				opts = []string{"vm", "coverage"}
			}
			got, log, scriptError := runTrace(t, project(t, files), opsTrace, "ops", seedTick, lastTick, opts...)
			c := compareTrace(oracle, got, opsLeftOutIndices(), seedTick, lastTick)
			t.Logf("%s form: %s", form, c)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
			}
			for i, d := range c.diffs {
				if i == 10 {
					t.Errorf("... and %d more", len(c.diffs)-10)
					break
				}
				t.Error(d)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
		})
	}
}

// TestOpsTracePlants plants one error at a time, each in the runtime or the generated code, and requires the
// comparison to fail on it: a comparison that passes is not proof until it can fail for the reason it checks.
func TestOpsTracePlants(t *testing.T) {
	needGodot(t)
	ch := ops(t)
	out, err := Emit(ch, "ops", Options{Skip: opsSkip(t, ch)})
	if err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(runtimeSrc, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cns := string(out.Files["chars/ops/states/ops_cns.gd"])
	plants := []struct {
		name, file, old, new string
		every                bool // change every occurrence, not the only one
	}{
		{"P2 runs before P1", "vibugen_runtime/core/world.gd", "return a.id < b.id)", "return a.id > b.id)", false},
		{"posUpdate before the states", "vibugen_runtime/core/state_runner.gd",
			"\te.minus = -4\n\tif not e.hit_pause():\n", "\te.pos_update()\n\te.minus = -4\n\tif not e.hit_pause():\n", false},
		{"state -1 after the current state", "vibugen_runtime/core/state_runner.gd",
			"\t\te.minus = -1\n\t\tif e.state_owner == e.char_data and e.key_ctrl:\n\t\t\t_run_negative(e, -1)\n" +
				"\t\tstate_change_2(e)\n\t\te.minus = 0\n\t\t_run_current(e)\n",
			"\t\te.minus = 0\n\t\t_run_current(e)\n\t\te.minus = -1\n" +
				"\t\tif e.state_owner == e.char_data and e.key_ctrl:\n\t\t\t_run_negative(e, -1)\n\t\tstate_change_2(e)\n", false},
		// row 196 and its ! twin both assign var(303) in their ifelse's unused branch: a lazy ifelse skips both
		{"a lazy ifelse", "chars/ops/states/ops_cns.gd", "\te.vars[303] = 9\n", "", true},
		{"rounding only at the store", "chars/ops/states/ops_cns.gd",
			"\tround_f32[0] = e.fvars.get(300, 0.0) + 1.0\n\tround_f32[0] = round_f32[0] + 1.0\n\te.fvars[201] = round_f32[0]\n",
			"\te.fvars[201] = e.fvars.get(300, 0.0) + 1.0 + 1.0\n", false},
		{"no int32 wrap", "chars/ops/states/ops_cns.gd",
			"\twrap_i32[0] = e.vars.get(302, 0) + 1\n\tround_f32[0] = wrap_i32[0] / 2\n",
			"\tround_f32[0] = (e.vars.get(302, 0) + 1) / 2\n", false},
		{"facing ignored", "vibugen_runtime/core/entity.gd", "Support.f32(vel.x * facing)", "Support.f32(vel.x)", false},
		{"exp reading the enemy", "chars/ops/states/ops_cns.gd", "exp(e.vel.x)\n\t\te.fvars[213]", "exp(enemy.vel.x)\n\t\te.fvars[213]", false},
		{"the wrong index", "chars/ops/states/ops_cns.gd", "e.fvars[203] = ", "e.fvars[204] = ", false},
		{"an int past 2^24 stored as a double", "chars/ops/states/ops_cns.gd",
			"\tround_f32[0] = wrap_i32[0]\n\te.fvars[254] = round_f32[0]\n", "\te.fvars[254] = float(wrap_i32[0])\n", false},
		{"a global class name", "chars/ops/states/ops_cns.gd", "static func state_1000(e: Entity,",
			"static func state_1000(e: VibugenEntity,", false},
		// in the interpreter (vibugen_runtime/vm), which runs ops's compiled bytes
		{"a redirect kept past its opcode", "vibugen_runtime/vm/exp.gd", "\t\tc = oc\n\t\ti += 1\n", "\t\ti += 1\n", false},
		{"sub's operands swapped", "vibugen_runtime/vm/exp.gd", "Value.sub(top(), v2)", "Value.sub(v2, top())", false},
		{"VelSet's x written to y", "vibugen_runtime/vm/controllers.gd", "\t\t\t\tcrun.vel.x = Support.f32(Exp.eval_f(",
			"\t\t\t\tcrun.vel.y = Support.f32(Exp.eval_f(", false},
		// (ops stores no fractional sysfvar: reading only type 3's value as an int passes the comparison)
		{"an fvar's value read as an int", "vibugen_runtime/vm/controllers.gd", "if var_type == 1 or var_type == 3:",
			"if var_type == 3:", false},
		{"pow's other bit order", "vibugen_runtime/vm/block.gd", "Exp.old_pow = state[\"old_pow\"]",
			"Exp.old_pow = not state[\"old_pow\"]", false},
	}
	oracle := readOracle(t, opsTrace)
	// unplanted first, in both kinds of project: a catch counts only if the same run passes without the plant (a
	// harness that does not parse would fail every plant)
	for _, vm := range []bool{false, true} {
		files, opts := out.Files, []string(nil)
		if vm {
			files = map[string][]byte{"chars/ops/constants.gd": out.Files["chars/ops/constants.gd"],
				"chars/ops/bytecode.json": vmBytes(t, opsSkip(t, ch))}
			opts = []string{"vm"}
		}
		got, log, scriptError := runTrace(t, project(t, files), opsTrace, "ops", seedTick, lastTick, opts...)
		if c := compareTrace(oracle, got, opsLeftOutIndices(), seedTick, lastTick); len(c.diffs) > 0 || c.stop != "" || scriptError {
			t.Fatalf("unplanted (vm %v), the comparison fails: %s\n%s", vm, c, tail(log, 20))
		}
	}
	for _, p := range plants {
		t.Run(p.name, func(t *testing.T) {
			vm := strings.HasPrefix(p.file, "vibugen_runtime/vm/")
			files := map[string][]byte{}
			for k, v := range out.Files {
				files[k] = v
			}
			if vm {
				files = map[string][]byte{"chars/ops/constants.gd": out.Files["chars/ops/constants.gd"],
					"chars/ops/bytecode.json": vmBytes(t, opsSkip(t, ch))}
			}
			var text string
			if strings.HasPrefix(p.file, "chars/") {
				text = cns
			} else {
				text = read(strings.TrimPrefix(p.file, "vibugen_runtime/"))
			}
			n := strings.Count(text, p.old)
			if n == 0 || n > 1 && !p.every {
				t.Fatalf("%s: the text to change occurs %d times", p.file, n)
			}
			files[p.file] = []byte(strings.ReplaceAll(text, p.old, p.new))
			var opts []string
			if vm {
				opts = []string{"vm"}
			}
			got, log, scriptError := runTrace(t, project(t, files), opsTrace, "ops", seedTick, lastTick, opts...)
			c := compareTrace(oracle, got, opsLeftOutIndices(), seedTick, lastTick)
			failed := len(c.diffs) > 0 || c.stop != "" || scriptError
			first := ""
			switch {
			case c.stop != "":
				first = "STOP " + c.stop
			case scriptError: // the error's own line, for the log
				for _, l := range strings.Split(log, "\n") {
					if strings.Contains(l, "SCRIPT ERROR") || strings.Contains(l, "Parse Error") {
						first = strings.TrimSpace(l)
						break
					}
				}
			case len(c.diffs) > 0:
				first = c.diffs[0]
			}
			if !failed {
				t.Errorf("planted %q, and the comparison passed", p.name)
				return
			}
			t.Logf("caught: %d differ; first: %s", len(c.diffs), first)
		})
	}
}

// TestOpsStoredTrace: the stored slice is what the oracle gives now. VG_P12_TRACE names a fresh headless trace of
// probe 12 (the command is in oracle/probes/p12-operators.md); its ticks 139 to 169, header included, must equal the
// stored slice byte for byte, so a changed pin, fixture or engine shows here before the comparison trusts the slice.
// The headless observer's O lines (the round's state, added for probe 51) are dropped from the fresh run first, and
// only they: the stored slice predates them, and a slice older than probe 51 is never stored again with them.
func TestOpsStoredTrace(t *testing.T) {
	fresh := os.Getenv("VG_P12_TRACE")
	if fresh == "" {
		skipOrFail(t, "VG_P12_TRACE: a fresh headless trace of probe 12")
	}
	b, err := os.ReadFile(fresh)
	if err != nil {
		t.Fatal(err)
	}
	var slice strings.Builder
	tick := -1
	for _, l := range strings.SplitAfter(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "#") {
			slice.WriteString(l)
			continue
		}
		if strings.HasPrefix(l, "O ") {
			continue
		}
		if f := strings.Fields(l); len(f) > 1 && f[0] == "T" {
			tick, _ = strconv.Atoi(f[1])
		}
		if tick >= seedTick && tick <= lastTick {
			slice.WriteString(l)
		}
	}
	stored, err := os.ReadFile(opsTrace)
	if err != nil {
		t.Fatal(err)
	}
	if slice.String() != strings.ReplaceAll(string(stored), "\r\n", "\n") {
		t.Errorf("ticks %d to %d of %s differ from the stored %s: rerun the probe and store the slice again",
			seedTick, lastTick, fresh, opsTrace)
	}
}
