package godot

import (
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

	"vibugen/compiler/ir"
)

// TestOpsBench is the benchmark of plan 7.2 (docs/benchmark.md): ops's state 1000, vgblock's state 1000, and each
// with its state 1000 emptied as the baseline, in the three forms. It measures and runs only when VG_BENCH is set;
// without it the test skips on purpose, even under VG_REQUIRE, since it checks nothing the other tests do not. Each
// run is a fresh Godot through the kit with --fps 0, started only once kit.py leftovers finds no headless Godot on
// the machine (it waits for other sessions' to end). Each run first writes ticks 140 to 169, which must equal the
// probe's trace (not for a baseline, whose state does nothing); then it discards warm ticks and times its ticks. The
// forms that run the same controllers must reach the same state after the warm ticks, and each form the same end
// state in every round. Rounds interleave every state and form, so drift on the machine falls on all; each state and
// form has a short and a long count of timed ticks (about 2 s and 6 s), which must give the same time a tick.
// VG_BENCH_OUT names a file the table is written to.
func TestOpsBench(t *testing.T) {
	if os.Getenv("VG_BENCH") == "" {
		t.Skip("VG_BENCH is not set: the benchmark runs only when asked")
	}
	needGodot(t)
	const reps, warm = 5, 300
	// timed ticks, short and long, so that they last about 2 s and 6 s on the editor build (docs/benchmark.md)
	counts := map[string]map[string][2]int{
		"ops":               {"plain": {4000, 12000}, "fallback": {600, 1800}, "interpreter": {120, 360}},
		"vgblock":           {"plain": {100000, 300000}, "fallback": {20000, 60000}, "interpreter": {3000, 9000}},
		"ops, baseline":     {"plain": {120000, 360000}, "fallback": {70000, 210000}, "interpreter": {24000, 72000}},
		"vgblock, baseline": {"plain": {120000, 360000}, "fallback": {70000, 210000}, "interpreter": {24000, 72000}},
	}
	forms := []string{"plain", "fallback", "interpreter"}

	type state struct {
		name, char, trace string
		baseline          bool
		ch                *ir.Character
		bc                []byte
		skip              map[string]map[string]string // by form: the controllers left out, "file:line"
		leftOut           map[string]map[int]bool      // by form: the rows the comparison leaves out
		dirs              map[string]string
	}
	key := func(c ir.Controller) string { return fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line) }
	state1000 := func(ch *ir.Character) []ir.Controller {
		for _, st := range ch.States {
			if st.No == 1000 {
				return st.Controllers
			}
		}
		t.Fatal("no state 1000")
		return nil
	}
	everything := func(ch *ir.Character) map[string]string {
		m := map[string]string{}
		for _, c := range state1000(ch) {
			m[key(c)] = "the baseline: state 1000 empty"
		}
		return m
	}
	opsCh := ops(t)
	opsSk := opsSkip(t, opsCh)
	blockCh, blockBC, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgblock", "vgblock.def"))
	if err != nil {
		t.Fatal(err)
	}
	blockSk := map[string]string{}
	for _, c := range state1000(blockCh) {
		if strings.Contains(string(c.Header), "interpreter only") {
			blockSk[key(c)] = "persistence other than 1, or VarAdd"
		}
	}
	states := []*state{
		{name: "ops", char: "ops", trace: opsTrace, ch: opsCh, bc: opsBC,
			skip:    map[string]map[string]string{"plain": opsSk, "fallback": opsSk, "interpreter": opsSk},
			leftOut: map[string]map[int]bool{"plain": opsLeftOutIndices(), "fallback": opsLeftOutIndices(), "interpreter": opsLeftOutIndices()}},
		{name: "vgblock", char: "vgblock", trace: p29Trace, ch: blockCh, bc: blockBC,
			skip:    map[string]map[string]string{"plain": blockSk, "fallback": blockSk, "interpreter": {}},
			leftOut: map[string]map[int]bool{"plain": p29InterpreterOnly, "fallback": p29InterpreterOnly}},
		{name: "ops, baseline", char: "ops", trace: opsTrace, baseline: true, ch: opsCh, bc: opsBC},
		{name: "vgblock, baseline", char: "vgblock", trace: p29Trace, baseline: true, ch: blockCh, bc: blockBC},
	}
	for _, s := range states {
		if s.baseline {
			all := everything(s.ch)
			s.skip = map[string]map[string]string{"plain": all, "fallback": all, "interpreter": all}
		}
		s.dirs = map[string]string{}
		for _, form := range forms {
			// the interpreter takes only constants.gd from Emit, which needs what the backend refuses left out
			out, err := Emit(s.ch, s.char, Options{Skip: s.skip[map[bool]string{true: "plain", false: form}[form == "interpreter"]],
				Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			files := out.Files
			if form == "interpreter" {
				files = map[string][]byte{"chars/" + s.char + "/constants.gd": out.Files["chars/"+s.char+"/constants.gd"],
					"chars/" + s.char + "/bytecode.json": withoutControllers(t, s.bc, s.skip[form])}
			}
			s.dirs[form] = project(t, files)
			t.Logf("%s, %s: state 1000 holds %d controllers", s.name, form, len(state1000(s.ch))-len(s.skip[form]))
		}
	}

	bench := regexp.MustCompile(`BENCH ticks=(\d+) usec=(\d+) warm=([0-9a-f]+) hash=([0-9a-f]+)`)
	usPerTick := map[string]map[int][]float64{} // by "state/form", then by short (0) and long (1)
	hashes := map[string]map[string]bool{}      // the states seen: after the warm ticks by group, at the end by form
	oracles := map[string]map[int]*oracleTick{}
	for rep := 0; rep < reps; rep++ {
		for length := 0; length < 2; length++ {
			for _, s := range states {
				for _, form := range forms {
					n := counts[s.name][form][length]
					quiet(t)
					trace, err := filepath.Abs(s.trace)
					if err != nil {
						t.Fatal(err)
					}
					out := filepath.Join(s.dirs[form], fmt.Sprintf("bench-%d-%d.trace", rep, n))
					args := []string{trace, s.char, strconv.Itoa(seedTick), strconv.Itoa(lastTick), out,
						strconv.Itoa(warm), strconv.Itoa(n)}
					if form == "interpreter" {
						args = append(args, "vm")
					}
					log, code := runGodotWith(t, s.dirs[form], "harness/bench.gd", 10*time.Minute,
						[]string{"--fps", "0"}, args...)
					if code != 0 {
						t.Fatalf("%s, %s, %d ticks: exit %d\n%s", s.name, form, n, code, tail(log, 20))
					}
					if !s.baseline {
						if oracles[s.trace] == nil {
							oracles[s.trace] = readOracle(t, s.trace)
						}
						b, _ := os.ReadFile(out)
						if c := compareTrace(oracles[s.trace], string(b), s.leftOut[form]); len(c.diffs) > 0 || c.stop != "" {
							t.Fatalf("%s, %s: the traced ticks differ from the probe's: %s", s.name, form, c)
						}
					}
					m := bench.FindStringSubmatch(log)
					if m == nil {
						t.Fatalf("%s, %s: no BENCH line\n%s", s.name, form, tail(log, 20))
					}
					usec, _ := strconv.ParseFloat(m[2], 64)
					k := s.name + "/" + form
					if usPerTick[k] == nil {
						usPerTick[k] = map[int][]float64{}
					}
					usPerTick[k][length] = append(usPerTick[k][length], usec/float64(n))
					group := "all forms"
					if s.name == "vgblock" {
						group = map[bool]string{true: "interpreter", false: "plain and fallback"}[form == "interpreter"]
					}
					for h, v := range map[string]string{
						fmt.Sprintf("%s, %s, after the warm ticks", s.name, group):   m[3],
						fmt.Sprintf("%s, %s, after %d timed ticks", s.name, form, n): m[4],
					} {
						if hashes[h] == nil {
							hashes[h] = map[string]bool{}
						}
						hashes[h][v] = true
					}
					t.Logf("round %d, %s, %s, %d ticks: %.1f µs a tick", rep, s.name, form, n, usec/float64(n))
				}
			}
		}
	}

	median := func(v []float64) float64 {
		v = append([]float64(nil), v...)
		sort.Float64s(v)
		return v[len(v)/2]
	}
	var table strings.Builder
	table.WriteString("| State | Form | Timed ticks | ms a tick: min, median, max | Less the baseline's median, ms |\n" +
		"|---|---|---|---|---|\n")
	for _, s := range states {
		for _, form := range forms {
			k := s.name + "/" + form
			var meds []float64
			for length := 0; length < 2; length++ {
				n := counts[s.name][form][length]
				v := append([]float64(nil), usPerTick[k][length]...)
				sort.Float64s(v)
				med := median(v)
				meds = append(meds, med)
				net := "–"
				if !s.baseline {
					net = fmt.Sprintf("%.4f", (med-median(usPerTick[s.name+", baseline/"+form][length]))/1000)
				}
				fmt.Fprintf(&table, "| %s | %s | %d | %.4f, %.4f, %.4f | %s |\n", s.name, form, n, v[0]/1000, med/1000,
					v[len(v)-1]/1000, net)
			}
			if d := math.Abs(meds[0]-meds[1]) / meds[1]; d > 0.15 {
				t.Errorf("%s, %s: %d and %d timed ticks give medians %.1f and %.1f µs a tick (%.0f%% apart)", s.name,
					form, counts[s.name][form][0], counts[s.name][form][1], meds[0], meds[1], 100*d)
			}
		}
	}
	for h, seen := range hashes {
		if len(seen) != 1 {
			t.Errorf("%s: the forms end in %d different states", h, len(seen))
		}
	}
	t.Logf("%d rounds, %d warm ticks discarded; every traced tick equal to its probe's\n%s", reps, warm, table.String())
	if p := os.Getenv("VG_BENCH_OUT"); p != "" {
		if err := os.WriteFile(p, []byte(table.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// quiet waits until kit.py leftovers finds no headless Godot on the machine, other sessions' included, so that no
// timing run starts beside one; it gives up after 15 minutes.
func quiet(t *testing.T) {
	t.Helper()
	start := time.Now()
	for leftovers(t, "", false) != 0 {
		if time.Since(start) > 15*time.Minute {
			t.Fatal("headless Godot processes have run on the machine for 15 minutes: no timing run starts")
		}
		time.Sleep(5 * time.Second)
	}
	if waited := time.Since(start); waited > 2*time.Second {
		t.Logf("waited %v for the machine's headless Godot processes to end", waited.Round(time.Second))
	}
}
