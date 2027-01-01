//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// docs/coverage.md, made from the runs' files in testdata/coverage (coverage_test.go).

var coveragePage = filepath.Join("..", "..", "docs", "coverage.md")

// commonSet are the runs that hold vibugen's common states against IKEMEN GO's own common1.cns: each was made on IKEMEN
// GO with either file, and no line differs (oracle/probes/p77-common-set.md).
var commonSet = regexp.MustCompile(`^p(42|57|58|62)`)

// noOpcode are the triggers of MUGEN's that IKEMEN GO compiles to another's opcode or to none, so that no evaluation
// tells them apart (docs/scope-table.md), and what shows in their place.
var noOpcode = map[string]string{
	"AnimElem": "AnimElemTime", "TimeMod": "Time", "P1Name": "Name", "ProjContact": "ProjContactTime",
	"ProjGuarded": "ProjGuardedTime", "ProjHit": "ProjHitTime", "Pi": "", "E": "",
}

// writtenControllers and writtenTriggers are the names the backend writes at all: a refusal of one is not of its name.
func writtenControllers(t *testing.T) map[string]bool {
	out := map[string]bool{}
	for _, n := range scopeNames(t, "Controllers") {
		if n == "Null" || !strings.Contains(actionRefusal(&ir.Controller{Type: n}), "the controller "+n) {
			out[n] = true
		}
	}
	return out
}

func writtenTriggers(t *testing.T) map[string]bool {
	out, names := map[string]bool{}, scopeNames(t, "Triggers")
	for _, ops := range cns.Opcodes() {
		for _, op := range ops {
			tr, ok := cns.OpcodeTrigger(op)
			n := names[strings.ToLower(tr.Name)]
			if ok && tr.MUGEN && n != "" && (loweredKinds[tr.Name] ||
				!strings.Contains(trigRefusal(&ir.Node{Kind: "Trigger", Name: tr.Name, Arg: tr.Arg}), "not ported")) {
				out[n] = true
			}
		}
	}
	for low, n := range names { // P2Life and the like: the redirect p2 and the trigger
		if rest, ok := strings.CutPrefix(low, "p2"); ok && out[names[rest]] {
			out[n] = true
		}
	}
	for n, as := range noOpcode {
		if as == "" || out[as] {
			out[n] = true
		}
	}
	if loweredKinds["Cond"] {
		out["Cond"] = true
	}
	return out
}

// runOrder sorts probes by number, then by the rest of the name.
func runOrder(runs []string) {
	num := regexp.MustCompile(`^p(\d+)(.*)$`)
	sort.Slice(runs, func(i, j int) bool {
		a, b := num.FindStringSubmatch(runs[i]), num.FindStringSubmatch(runs[j])
		if a == nil || b == nil {
			return runs[i] < runs[j]
		}
		x, _ := strconv.Atoi(a[1])
		y, _ := strconv.Atoi(b[1])
		return x < y || x == y && a[2] < b[2]
	})
}

// pageRow is a line of the page's two tables: the runs of each column that exercise the name, and whether kfm's do.
type pageRow struct {
	name    string
	written bool
	runs    [3][]string // Bola's own states, the fixtures', the common states
	kfm     bool
}

func pageRows(names map[string]string, written map[string]bool, runs []string, cov map[string]*runCoverage, kfm map[string]bool,
	of func(r *reached) map[string]bool) []pageRow {
	var rows []pageRow
	for _, n := range names {
		row := pageRow{name: n, written: written[n], kfm: kfm[n]}
		for _, run := range runs {
			c := cov[run]
			var in [3]bool
			for who, r := range c.own {
				k := 1
				if who == "bola" {
					k = 0
				}
				in[k] = in[k] || of(r)[n]
			}
			in[2] = of(c.common)[n]
			for k := range in {
				if in[k] {
					row.runs[k] = append(row.runs[k], run)
				}
			}
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return strings.ToLower(rows[i].name) < strings.ToLower(rows[j].name) })
	return rows
}

func (r pageRow) reached() bool { return len(r.runs[0])+len(r.runs[1])+len(r.runs[2]) > 0 }

func (r pageRow) text(note string) string {
	cells := make([]string, 3)
	for k, runs := range r.runs {
		cells[k] = strings.Join(runs[:min(3, len(runs))], " ")
		if len(runs) > 3 {
			cells[k] += fmt.Sprintf(" +%d", len(runs)-3)
		}
	}
	kfm := ""
	if r.kfm {
		kfm = "yes"
	}
	if note == "" && !r.written {
		note = "not written yet"
	} else if note == "" && !r.reached() && r.kfm {
		note = "written, only in `kfm`'s runs"
	} else if note == "" && !r.reached() {
		note = "**written, in no run**"
	}
	return "| " + strings.Join([]string{r.name, cells[0], cells[1], cells[2], kfm, note}, " | ") + " |\n"
}

// kfmColumn reads kfm's column back from the page: it is the only place that keeps it, as nothing made from kfm is stored
// but these names, and only TestKfmMatches can check it.
func kfmColumn(t *testing.T) (c *reached, ok bool) {
	t.Helper()
	b, err := os.ReadFile(coveragePage)
	if err != nil {
		return newReached(), false
	}
	c = newReached()
	var into map[string]bool
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		switch {
		case l == "## Controllers":
			into = c.ran
		case l == "## Triggers":
			into = c.read
		case strings.HasPrefix(l, "## "):
			into = nil
		case into != nil && strings.HasPrefix(l, "| "):
			if f := strings.Split(l, " | "); len(f) == 6 && strings.TrimSpace(f[4]) == "yes" {
				into[strings.TrimPrefix(f[0], "| ")] = true
			}
		}
	}
	return c, true
}

// checkKfmColumn compares the page's column with what kfm's runs exercised (VG_UPDATE_GOLDEN=1 writes it).
func checkKfmColumn(t *testing.T, got *reached) {
	t.Helper()
	if os.Getenv("VG_UPDATE_GOLDEN") == "1" {
		writePage(t, got)
		return
	}
	want, _ := kfmColumn(t)
	for _, w := range []struct {
		what      string
		want, got map[string]bool
	}{{"controllers", want.ran, got.ran}, {"triggers", want.read, got.read}} {
		if a, b := strings.Join(sortedNames(w.want), ", "), strings.Join(sortedNames(w.got), ", "); a != b {
			t.Errorf("kfm's column of docs/coverage.md, %s:\n%s\nits runs:\n%s", w.what, a, b)
		}
	}
}

func writePage(t *testing.T, kfm *reached) {
	t.Helper()
	if err := os.WriteFile(coveragePage, []byte(coverageText(t, kfm)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// coverageText makes the page.
func coverageText(t *testing.T, kfm *reached) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(coverageFolder, "*.txt"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no runs in %s (%v)", coverageFolder, err)
	}
	cov, runs := map[string]*runCoverage{}, []string{}
	for _, p := range paths {
		run := strings.TrimSuffix(filepath.Base(p), ".txt")
		cov[run], runs = parseCoverage(t, p), append(runs, run)
	}
	runOrder(runs)
	ctrls := pageRows(scopeNames(t, "Controllers"), writtenControllers(t), runs, cov, kfm.ran, func(r *reached) map[string]bool { return r.ran })
	trigs := pageRows(scopeNames(t, "Triggers"), writtenTriggers(t), runs, cov, kfm.read, func(r *reached) map[string]bool { return r.read })

	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	count := func(rows []pageRow, in func(r pageRow) bool) (n int) {
		for _, r := range rows {
			if in(r) {
				n++
			}
		}
		return
	}
	w("# What the compared runs exercise")
	w("")
	w("Which of MUGEN's controllers and triggers, and which of vibugen's common states, really ran in the runs that are")
	w("compared with IKEMEN GO tick for tick. `TestCoveragePage` writes this page from the runs' files in")
	w("`compiler/backend-godot/testdata/coverage`, and each run's own test holds its file; don't edit it.")
	w("")
	w("- **A controller counts when it ran**: its triggers held and the interpreter carried it out. One that was only looked")
	w("  at does not count.")
	w("- **A trigger counts when the interpreter evaluated its opcode.** One that is only named, after a condition that never")
	w("  held, does not count. `Cond` shows when its condition held. P2MoveType and its like are MoveType after a redirect, and")
	w("  count for both names.")
	w("- The interpreter form is what is counted. The plain and the fallback form of the same run equal it tick for tick.")
	w("- **Exercised is not checked.** A run can pass over a mistake that changes nothing in it. What no check catches is marked")
	w("  \"unchecked\" in the rows of the [port map](port-map.md#ikemen-gos-functions) and listed under")
	w("  [What no test catches yet](port-map.md#what-no-test-catches-yet).")
	w("- A cell names the first three runs, and how many more there are; `oracle/probes/p<number>-*.md` tells what each is.")
	w("  `kfm`'s runs are kept out of the repository, so its column says only yes, and only `TestKfmMatches` holds it.")
	w("- Not counted: the checks with a runner of their own, such as probe 76 and the expressions run four ways")
	w("  (`TestExprsFourWay`).")
	w("")
	w("| | Controllers, of %d | Triggers, of %d |", len(ctrls), len(trigs))
	w("|---|---|---|")
	for _, l := range []struct {
		what string
		in   func(r pageRow) bool
	}{
		{"The compiler writes", func(r pageRow) bool { return r.written }},
		{"Exercised in any of the %d stored runs", pageRow.reached},
		{"in Bola's own states", func(r pageRow) bool { return len(r.runs[0]) > 0 }},
		{"in the test characters' own states", func(r pageRow) bool { return len(r.runs[1]) > 0 }},
		{"in vibugen's common states", func(r pageRow) bool { return len(r.runs[2]) > 0 }},
		{"in `kfm`'s own states", func(r pageRow) bool { return r.kfm }},
	} {
		if strings.Contains(l.what, "%d") {
			l.what = fmt.Sprintf(l.what, len(runs))
		}
		w("| %s | %d | %d |", l.what, count(ctrls, l.in), count(trigs, l.in))
	}
	head := func(section, of string) {
		w("")
		w("## %s", section)
		w("")
		w("| %s | Bola | Test characters | Common states | `kfm` | |", of)
		w("|---|---|---|---|---|---|")
	}
	head("Controllers", "Controller")
	for _, r := range ctrls {
		b.WriteString(r.text(""))
	}
	head("Triggers", "Trigger")
	for _, r := range trigs {
		note := ""
		if as, ok := noOpcode[r.name]; ok && as == "" {
			note = "compiled to its number: nothing to evaluate"
		} else if ok {
			note = "compiled to " + as + ", and counted there"
			if !r.written {
				note += "; not written yet"
			}
		}
		b.WriteString(r.text(note))
	}
	commonText(t, w, runs, cov)
	w("")
	w("## The runs")
	w("")
	w("States entered by each player from the first compared tick on, the common ones among them.")
	w("")
	w("| Run | Player 1 | States | Player 2 | States |")
	w("|---|---|---|---|---|")
	for _, run := range runs {
		c := cov[run]
		for i := 0; i+1 < len(c.players); i += 2 { // a team's second players on a line of their own
			w("| %s | %s | %s | %s | %s |", run, c.players[i], numbers(sortedInts(c.entered[i])), c.players[i+1], numbers(sortedInts(c.entered[i+1])))
		}
	}
	return b.String()
}

// commonText writes what the common states' set of runs enters and runs of common/vibugen-common.cns, and what it does not.
func commonText(t *testing.T, w func(string, ...any), runs []string, cov map[string]*runCoverage) {
	t.Helper()
	ch, _, err := compileChild(t, commonFixture(t, "vgcommon.def"))
	if err != nil {
		t.Fatal(err)
	}
	var set []string
	versions, states, ran, anyStates, anyRan := map[string]bool{}, map[int]bool{}, map[string]bool{}, map[int]bool{}, map[string]bool{}
	for _, run := range runs {
		c := cov[run]
		in := commonSet.MatchString(run)
		if in {
			set = append(set, run)
			versions[c.versions[0]], versions[c.versions[1]] = true, true
		}
		for s := range c.commonStates {
			states[s], anyStates[s] = states[s] || in, true
		}
		for u := range c.commonRan {
			ran[u], anyRan[u] = ran[u] || in, true
		}
	}
	type line struct{ state, never, other string }
	var lines []line
	all, entered, units, unitsRan := 0, 0, 0, 0
	for _, st := range ch.States {
		if filepath.Base(st.File) != commonFile {
			continue
		}
		all++
		if states[int(st.No)] {
			entered++
		}
		var never, other []string
		for i, c := range st.Controllers {
			units++
			u := fmt.Sprintf("%d.%d", st.No, i+1)
			switch what := fmt.Sprintf("%s (%d)", c.Type, i+1); {
			case ran[u]:
				unitsRan++
			case anyRan[u]:
				other = append(other, what)
			default:
				never = append(never, what)
			}
		}
		name := fmt.Sprint(st.No)
		if !states[int(st.No)] {
			name += ", not entered"
			if anyStates[int(st.No)] {
				name += " by the set"
			}
		}
		if len(never)+len(other) > 0 || !states[int(st.No)] {
			lines = append(lines, line{name, strings.Join(never, ", "), strings.Join(other, ", ")})
		}
	}
	w("")
	w("## vibugen's common states")
	w("")
	// what a character's triggers read as mugenversion, and what gives it that
	of := map[string]string{"0.5": "0.5 (older than MUGEN 1.0)", "1.0": "1.0", "1.1": "1.1 (an IKEMEN GO character)"}
	var read []string
	for _, v := range sortedNames(versions) {
		if of[v] == "" {
			t.Fatalf("the common states' set has a character of version %s, which this page has no word for", v)
		}
		read = append(read, of[v])
	}
	w("`common/vibugen-common.cns` is held against IKEMEN GO's own common states by a set of runs, probes 42, 57, 58 and 62:")
	w("IKEMEN GO plays each with its own file and with ours, and no line of the two traces differs")
	w("([probe 77](../oracle/probes/p77-common-set.md)); the runtime plays ours, and is compared with that. The %d of them that", len(set))
	w("the runtime plays enter %d of the file's %d states and run %d of its %d controllers. Their characters read `mugenversion`", entered, all, unitsRan, units)
	w("as %s. A controller that waits for a version is", strings.Join(read, ", "))
	w("named below like any other when it did not run.")
	w("")
	w("The controllers by their place in the state, counted from 1:")
	w("")
	w("| State | Never ran in any stored run | Ran only outside the set |")
	w("|---|---|---|")
	for _, l := range lines {
		w("| %s | %s | %s |", l.state, l.never, l.other)
	}
}

// TestCoveragePage: the page is what the runs' files give, but for kfm's column, which it carries over as it stands
// (TestKfmMatches holds it). VG_UPDATE_GOLDEN=1 writes it: run it after the probes' tests.
func TestCoveragePage(t *testing.T) {
	kfm, there := kfmColumn(t)
	if os.Getenv("VG_UPDATE_GOLDEN") == "1" {
		writePage(t, kfm)
		return
	}
	if !there {
		t.Fatalf("no %s", coveragePage)
	}
	b, err := os.ReadFile(coveragePage)
	if err != nil {
		t.Fatal(err)
	}
	got, want := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), strings.Split(coverageText(t, kfm), "\n")
	for i := 0; i < max(len(got), len(want)); i++ {
		g, w := "(no line)", "(no line)"
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			t.Fatalf("docs/coverage.md, line %d:\n%s\nthe runs' files give:\n%s", i+1, g, w)
		}
	}
}
