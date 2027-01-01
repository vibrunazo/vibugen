//go:build go1.22

package godot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"vibugen/compiler/cns"
)

// What the probes' runs exercise, for docs/coverage.md (plan section 11, each step's exit gate). A run of the interpreter
// form with the harness's coverage option ends its trace with U lines: the controllers whose trigger the interpreter
// evaluated, those it ran, and the opcodes it evaluated, each by the character and the file it stands in. runTrace makes
// a runCoverage of them and compares it with the run's own file in testdata/coverage (VG_UPDATE_GOLDEN=1 writes it), so a
// run that comes to reach less, or more, fails its own test; TestCoveragePage makes the page of all the files. A
// controller counts when it ran, a trigger when its opcode was evaluated: named is not enough. Exercised is not checked:
// what a run reads of the value is the comparison's and the sweep's matter (docs/port-map.md, "unchecked").
//
// No test sees a file here whose run has gone: delete it with the probe.

var coverageFolder = filepath.Join("testdata", "coverage")

// commonFile is the name vibugen's common states stand under beside every character of a run (withCommon).
const commonFile = "common1.cns"

// scopeNames gives the MUGEN names of the first table of one section of docs/scope-table.md ("Controllers" or
// "Triggers"), by their name in lower case.
func scopeNames(t *testing.T, section string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "scope-table.md"))
	if err != nil {
		t.Fatal(err)
	}
	out, in, started := map[string]string{}, false, false
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "## ") {
			in, started = l == "## "+section, false
			continue
		}
		if in && started && !strings.HasPrefix(l, "|") {
			break
		}
		if !in || !strings.HasPrefix(l, "| ") {
			continue
		}
		started = true
		name := strings.TrimSpace(strings.SplitN(l[2:], "|", 2)[0])
		if name == "" || name == "MUGEN" || strings.HasPrefix(name, "---") {
			continue
		}
		out[strings.ToLower(name)] = name
	}
	return out
}

// reached is what the states of one character, or the common ones, exercised, by MUGEN's names.
type reached struct{ ran, read map[string]bool }

// groupCoverage holds the runs of a trace test whose coverage option names a group (coverage=<group>), for the test to
// read when they have ended: kfm's, whose every run has no file here.
var (
	groupCoverageMu sync.Mutex
	groupCoverage   = map[string][]*runCoverage{}
)

func newReached() *reached { return &reached{map[string]bool{}, map[string]bool{}} }

func (r *reached) add(o *reached) {
	for n := range o.ran {
		r.ran[n] = true
	}
	for n := range o.read {
		r.read[n] = true
	}
}

// runCoverage is what one run reached. A common controller is "<state>.<which of the state's, from 1>".
type runCoverage struct {
	players      []string // each player's character
	versions     []string // and its mugenversion
	entered      []map[int]bool
	own          map[string]*reached // by character: its own files' states
	common       *reached            // vibugen's common states
	commonStates map[int]bool
	commonRan    map[string]bool
	units        map[string]string // "ran", or "eval": only its trigger was evaluated; as the U lines name them
}

type coverageUnit struct {
	name, file string
	state, nth int
}

// readCoverage makes it from the project's compiled characters, the run's players (the runner's list) and its trace.
func readCoverage(t *testing.T, dir, players string, seed int, got string) *runCoverage {
	t.Helper()
	c := &runCoverage{own: map[string]*reached{}, common: newReached(), commonStates: map[int]bool{},
		commonRan: map[string]bool{}, units: map[string]string{}}
	units := map[string]coverageUnit{}
	names := strings.Split(players, ",")
	for slot := 0; slot < max(2, len(names)); slot++ {
		name := names[min(slot, len(names)-1)]
		c.players, c.entered = append(c.players, name), append(c.entered, map[int]bool{})
		b, err := os.ReadFile(filepath.Join(dir, "chars", name, "bytecode.json"))
		if err != nil {
			t.Fatal(err)
		}
		var ch struct {
			MugenVersion [2]int `json:"mugenversion"`
			States       []struct {
				No          int `json:"no"`
				Controllers []struct {
					Name string `json:"name"`
					File string `json:"file"`
					Line int    `json:"line"`
				} `json:"controllers"`
			} `json:"states"`
		}
		if err := json.Unmarshal(b, &ch); err != nil {
			t.Fatal(err)
		}
		c.versions = append(c.versions, fmt.Sprintf("%d.%d", ch.MugenVersion[0], ch.MugenVersion[1]))
		c.own[name] = newReached()
		for _, s := range ch.States {
			for i, k := range s.Controllers {
				units[fmt.Sprintf("%s/%s:%d", name, k.File, k.Line)] = coverageUnit{k.Name, k.File, s.No, i + 1}
			}
		}
	}
	ctrls, trigs := scopeNames(t, "Controllers"), scopeNames(t, "Triggers")
	ops := cns.Opcodes()
	of := func(where string) *reached { // where: "character/file"
		who, file, _ := strings.Cut(where, "/")
		if file == commonFile {
			return c.common
		}
		return c.own[who]
	}
	for _, l := range strings.Split(got, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "E "): // the runtime's E line: E t=<tick> slot=<slot> id=<id> state=<state> ...
			m := kvs(strings.Fields(l)[1:])
			n, _ := strconv.Atoi(m["t"])
			s, _ := strconv.Atoi(m["slot"])
			if n > seed && s < len(c.entered) {
				st, _ := strconv.Atoi(m["state"])
				c.entered[s][st] = true
			}
		case strings.HasPrefix(l, "U op "):
			f := strings.SplitN(l, " ", 4)
			n, err := strconv.Atoi(f[2])
			r := of(f[3])
			if err != nil || r == nil {
				t.Fatalf("coverage: %q", l)
			}
			op := ops[""][byte(n/256)]
			read := func(name string) {
				if m, ok := trigs[strings.ToLower(name)]; ok {
					r.read[m] = true
				}
			}
			switch with := byte(n % 256); {
			case op == "p2": // and with it the first opcode of its block, by which it is P2Life and the like
				if tr, ok := cns.OpcodeTrigger(ops[""][with]); ok && tr.MUGEN {
					read("P2" + tr.Name)
				}
			case op == "jmp" || op == "jmp8" && with != 0:
				read("Cond") // its condition held; the other way it jumps as && does, and is not told from it
			case strings.HasSuffix(op, "_"):
				op = ops[strings.TrimSuffix(op, "_")][with]
				fallthrough
			default:
				if tr, ok := cns.OpcodeTrigger(op); ok && tr.MUGEN {
					read(tr.Name)
				}
			}
		case strings.HasPrefix(l, "U "):
			f := strings.SplitN(l, " ", 3)
			u, ok := units[f[2]]
			if !ok {
				t.Fatalf("coverage: %s is no controller of the players' characters", f[2])
			}
			if f[1] == "ran" || c.units[f[2]] == "" {
				c.units[f[2]] = f[1]
			}
			if u.file == commonFile {
				c.commonStates[u.state] = true
			}
			if f[1] != "ran" {
				continue
			}
			if u.file == commonFile {
				c.commonRan[fmt.Sprintf("%d.%d", u.state, u.nth)] = true
			}
			if m, ok := ctrls[strings.ToLower(u.name)]; ok {
				of(f[2][:strings.LastIndex(f[2], ":")]).ran[m] = true
			}
		}
	}
	return c
}

func sortedNames(m map[string]bool) []string {
	s := make([]string, 0, len(m))
	for k := range m {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}

func sortedInts(m map[int]bool) []int {
	s := make([]int, 0, len(m))
	for k := range m {
		s = append(s, k)
	}
	sort.Ints(s)
	return s
}

// sortedUnits sorts "<state>.<n>" by both numbers.
func sortedUnits(m map[string]bool) []string {
	s := sortedNames(m)
	at := func(u string) (a, b int) { fmt.Sscanf(u, "%d.%d", &a, &b); return }
	sort.Slice(s, func(i, j int) bool {
		a, b := at(s[i])
		c, d := at(s[j])
		return a < c || a == c && b < d
	})
	return s
}

func numbers(s []int) string { return strings.Trim(fmt.Sprint(s), "[]") }

// text is the run's file: one line for each thing, "<what>: <names>".
func (c *runCoverage) text() string {
	var b strings.Builder
	line := func(what, names string) { b.WriteString(strings.TrimRight(what+": "+names, " ") + "\n") }
	var players, entered []string
	for i, who := range c.players {
		players, entered = append(players, who+" "+c.versions[i]), append(entered, numbers(sortedInts(c.entered[i])))
	}
	line("players", strings.Join(players, ", "))
	line("states entered", strings.Join(entered, " / "))
	for _, who := range uniq(c.players) {
		line(who+" ran", strings.Join(sortedNames(c.own[who].ran), ", "))
		line(who+" read", strings.Join(sortedNames(c.own[who].read), ", "))
	}
	line("common states", numbers(sortedInts(c.commonStates)))
	line("common ran", strings.Join(sortedNames(c.common.ran), ", "))
	line("common read", strings.Join(sortedNames(c.common.read), ", "))
	line("common controllers run", strings.Join(sortedUnits(c.commonRan), " "))
	return b.String()
}

// parseCoverage reads a run's file back.
func parseCoverage(t *testing.T, path string) *runCoverage {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c := &runCoverage{own: map[string]*reached{}, common: newReached(), commonStates: map[int]bool{}, commonRan: map[string]bool{}}
	set := func(m map[string]bool, names, sep string) {
		for _, n := range strings.Split(names, sep) {
			if n != "" {
				m[n] = true
			}
		}
	}
	ints := func(m map[int]bool, names string) {
		for _, n := range strings.Fields(names) {
			k, err := strconv.Atoi(n)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			m[k] = true
		}
	}
	for _, l := range strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n") {
		what, names, ok := strings.Cut(l, ":")
		names = strings.TrimSpace(names)
		who, how, _ := strings.Cut(what, " ")
		switch {
		case !ok:
			t.Fatalf("%s: %q", path, l)
		case what == "players":
			for _, p := range strings.Split(names, ", ") {
				name, version, _ := strings.Cut(p, " ")
				c.players, c.versions = append(c.players, name), append(c.versions, version)
				if c.own[name] == nil {
					c.own[name] = newReached()
				}
			}
		case what == "states entered":
			for _, p := range strings.Split(names, "/") {
				c.entered = append(c.entered, map[int]bool{})
				ints(c.entered[len(c.entered)-1], p)
			}
		case what == "common states":
			ints(c.commonStates, names)
		case what == "common controllers run":
			set(c.commonRan, names, " ")
		case what == "common ran":
			set(c.common.ran, names, ", ")
		case what == "common read":
			set(c.common.read, names, ", ")
		case how == "ran" && c.own[who] != nil:
			set(c.own[who].ran, names, ", ")
		case how == "read" && c.own[who] != nil:
			set(c.own[who].read, names, ", ")
		default:
			t.Fatalf("%s: %q", path, l)
		}
	}
	if c.text() != strings.ReplaceAll(string(b), "\r\n", "\n") {
		t.Errorf("%s: not as the test writes it", path)
	}
	return c
}

// mutated says that the tests run on a changed copy of the runtime or of the harness, as the sweep and the swap check
// make them: there only a check of behaviour may fail, and what a run reaches is none.
func mutated() bool { return os.Getenv("VG_RUNTIME_SRC") != "" || os.Getenv("VG_HARNESS_SRC") != "" }

// checkCoverage compares what a run reached with its stored file (VG_UPDATE_GOLDEN=1 writes it).
func checkCoverage(t *testing.T, run string, c *runCoverage) {
	t.Helper()
	path := filepath.Join(coverageFolder, run+".txt")
	if os.Getenv("VG_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(coverageFolder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(c.text()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.ReplaceAll(string(b), "\r\n", "\n"); want != c.text() {
		t.Errorf("what the run reached differs from %s, which says:\n%s\nthe run:\n%s", path, want, c.text())
	}
}
