//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	forms := benchForms
	states := benchStates(t)
	for _, s := range states {
		s.dirs = map[string]string{}
		for _, form := range forms {
			s.dirs[form] = project(t, s.files(t, form, s.char))
			t.Logf("%s, %s: state 1000 holds %d controllers", s.name, form, s.held(form))
		}
	}

	stagePath := strings.TrimPrefix(stageOption(t, oracleStage), "stage=")
	bench := regexp.MustCompile(benchLine)
	usPerTick := map[string]map[int][]float64{} // by "state/form", then by short (0) and long (1)
	hashes := map[string]map[string]bool{}      // the states seen: after the warm ticks by group, at the end by form
	oracles := map[string]map[int]*oracleTick{}
	for rep := 0; rep < reps; rep++ {
		for length := 0; length < 2; length++ {
			for _, s := range states {
				for _, form := range forms {
					n := s.counts[form][length]
					quiet(t)
					trace, err := filepath.Abs(s.trace)
					if err != nil {
						t.Fatal(err)
					}
					out := filepath.Join(s.dirs[form], fmt.Sprintf("bench-%d-%d.trace", rep, n))
					args := []string{trace, s.char, strconv.Itoa(seedTick), strconv.Itoa(lastTick), out,
						strconv.Itoa(warm), strconv.Itoa(n), stagePath}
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
						if c := compareTrace(oracles[s.trace], string(b), s.leftOut[form], seedTick, lastTick); len(c.diffs) > 0 || c.stop != "" {
							t.Fatalf("%s, %s: the traced ticks differ from the probe's: %s, the first %q", s.name, form, c, append(c.diffs, "")[0])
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
						fmt.Sprintf("%s, %s, after the warm ticks", s.name, group):   m[4],
						fmt.Sprintf("%s, %s, after %d timed ticks", s.name, form, n): m[5],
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

	table := benchTable(t, states, usPerTick)
	for h, seen := range hashes {
		if len(seen) != 1 {
			t.Errorf("%s: the forms end in %d different states", h, len(seen))
		}
	}
	t.Logf("%d rounds, %d warm ticks discarded; every traced tick equal to its probe's\n%s", reps, warm, table)
	if p := os.Getenv("VG_BENCH_OUT"); p != "" {
		if err := os.WriteFile(p, []byte(table), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

var benchForms = []string{"plain", "fallback", "interpreter"}

// benchState is one state the benchmark times (docs/benchmark.md): ops's or vgblock's state 1000, or one of them
// emptied as its baseline.
type benchState struct {
	name, char, trace string
	baseline          bool
	ch                *ir.Character
	bc                []byte
	skip              map[string]map[string]string // by form: the controllers left out, "file:line"
	leftOut           map[string]map[int]bool      // by form: the rows the comparison leaves out
	counts            map[string][2]int            // by form: timed ticks, short and long, about 2 s and 6 s
	in1000            int                          // the controllers state 1000 holds before any is left out
	dirs              map[string]string            // by form: the editor build's project
}

// benchStates gives the four states, with the timed ticks set on the editor build (docs/benchmark.md).
func benchStates(t *testing.T) []*benchState {
	t.Helper()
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
	baseCounts := map[string][2]int{"plain": {120000, 360000}, "fallback": {70000, 210000}, "interpreter": {24000, 72000}}
	states := []*benchState{
		{name: "ops", char: "ops", trace: opsTrace, ch: opsCh, bc: opsBC,
			skip:    map[string]map[string]string{"plain": opsSk, "fallback": opsSk, "interpreter": opsSk},
			leftOut: map[string]map[int]bool{"plain": opsLeftOutIndices(), "fallback": opsLeftOutIndices(), "interpreter": opsLeftOutIndices()},
			counts:  map[string][2]int{"plain": {4000, 12000}, "fallback": {600, 1800}, "interpreter": {120, 360}}},
		{name: "vgblock", char: "vgblock", trace: p29Trace, ch: blockCh, bc: blockBC,
			skip:    map[string]map[string]string{"plain": blockSk, "fallback": blockSk, "interpreter": {}},
			leftOut: map[string]map[int]bool{"plain": p29InterpreterOnly, "fallback": p29InterpreterOnly},
			counts:  map[string][2]int{"plain": {100000, 300000}, "fallback": {20000, 60000}, "interpreter": {3000, 9000}}},
		{name: "ops, baseline", char: "ops", trace: opsTrace, baseline: true, ch: opsCh, bc: opsBC, counts: baseCounts},
		{name: "vgblock, baseline", char: "vgblock", trace: p29Trace, baseline: true, ch: blockCh, bc: blockBC,
			counts: baseCounts},
	}
	for _, s := range states {
		s.in1000 = len(state1000(s.ch))
		if s.baseline {
			all := everything(s.ch)
			s.skip = map[string]map[string]string{"plain": all, "fallback": all, "interpreter": all}
		}
	}
	return states
}

// files gives a form's character files, as the character as (under chars/<as>/). The interpreter takes only
// constants.gd from Emit, which needs what the backend refuses left out.
func (s *benchState) files(t *testing.T, form, as string) map[string][]byte {
	t.Helper()
	emitSkip := s.skip[form]
	if form == "interpreter" {
		emitSkip = s.skip["plain"]
	}
	out, err := Emit(s.ch, as, Options{Skip: emitSkip, Fallback: form == "fallback"})
	if err != nil {
		t.Fatal(err)
	}
	if form != "interpreter" {
		return out.Files
	}
	return map[string][]byte{"chars/" + as + "/constants.gd": out.Files["chars/"+as+"/constants.gd"],
		"chars/" + as + "/bytecode.json": withoutControllers(t, s.bc, s.skip[form])}
}

// held gives how many controllers the form's state 1000 holds.
func (s *benchState) held(form string) int { return s.in1000 - len(s.skip[form]) }

// benchLine is TraceLib.bench's line: the timed ticks, their microseconds, and the hashes of the traced ticks, of the
// state after the warm ticks and of the end state.
const benchLine = `BENCH ticks=(\d+) usec=(\d+) traced=([0-9a-f]+) warm=([0-9a-f]+) hash=([0-9a-f]+)`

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
