//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// The coverage line (plan section 11, each step's exit gate): from a run of the interpreter form with the harness's
// coverage option, the states each player is in on the compared ticks (from the run's own E lines), and of the
// character's own states, the MUGEN controllers it ran and the MUGEN triggers in the controllers whose trigger it
// evaluated or that it ran (their triggers and parameters), each out of the names docs/scope-table.md lists. The common
// states are vibugen's generated ones, which the interpreter does not run: their controllers are not counted.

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

// triggerNames adds to names the MUGEN triggers an expression reads.
func triggerNames(x *ir.Node, mugen map[string]string, names map[string]bool) {
	if x == nil {
		return
	}
	look := func(n string) {
		if m, ok := mugen[strings.ToLower(n)]; ok {
			names[m] = true
		}
	}
	switch x.Kind {
	case "Trigger":
		look(x.Name)
	case "Var", "FVar", "SysVar", "SysFVar", "IfElse", "Cond":
		look(x.Kind)
	case "Redirect":
		if (x.Name == "p2" || x.Name == "enemynear") && x.Body != nil && x.Body.Kind == "Trigger" {
			look("P2" + x.Body.Name)
		}
	}
	for _, k := range x.Kids {
		triggerNames(k, mugen, names)
	}
	triggerNames(x.Body, mugen, names)
}

// ownUnits gives a character's own controllers by unit ("file:line" of its [State] header).
func ownUnits(ch *ir.Character) map[string]*ir.Controller {
	out := map[string]*ir.Controller{}
	for _, st := range ch.States {
		if st.Origin != "character" {
			continue
		}
		for i := range st.Controllers {
			c := &st.Controllers[i]
			out[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = c
		}
	}
	return out
}

// coverageLine builds the line from a run's trace (with U lines) and the character's IR. other is the opponent's
// IR when it is another character (vgcmd), whose units the line leaves out, and whose player's states it does not
// count; nil when both players are the character.
func coverageLine(t *testing.T, ch, other *ir.Character, got string, seed int) string {
	t.Helper()
	ctrls, trigs := scopeNames(t, "Controllers"), scopeNames(t, "Triggers")
	byUnit := ownUnits(ch)
	otherUnits := map[string]*ir.Controller{}
	if other != nil {
		otherUnits = ownUnits(other)
	}
	entered := [2]map[int]bool{{}, {}}
	ran, read := map[string]bool{}, map[string]bool{}
	for _, l := range strings.Split(got, "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) > 3 && f[0] == "E": // the runtime's E line: E t=<tick> slot=<slot> id=<id> state=<state> ...
			m := kvs(f[1:])
			n, _ := strconv.Atoi(m["t"])
			s, _ := strconv.Atoi(m["slot"])
			if n > seed && s < 2 && (s == 0 || other == nil) {
				st, _ := strconv.Atoi(m["state"])
				entered[s][st] = true
			}
		case len(f) == 3 && f[0] == "U":
			c := byUnit[f[2]]
			if c == nil && otherUnits[f[2]] != nil {
				continue
			}
			if c == nil {
				t.Errorf("coverage: %s is no controller of the character's own states", f[2])
				continue
			}
			triggerNames(c.Trigger, trigs, read)
			if f[1] == "ran" {
				if m, ok := ctrls[strings.ToLower(c.Type)]; ok {
					ran[m] = true
				}
				for _, p := range c.Params {
					for _, v := range p.Values {
						triggerNames(v.Expr, trigs, read)
					}
				}
			}
		}
	}
	list := func(m map[string]bool) string {
		var s []string
		for k := range m {
			s = append(s, k)
		}
		sort.Strings(s)
		return strings.Join(s, ", ")
	}
	states := func(m map[int]bool) string {
		var s []int
		for k := range m {
			s = append(s, k)
		}
		sort.Ints(s)
		return strings.Trim(fmt.Sprint(s), "[]")
	}
	p2 := states(entered[1])
	if other != nil {
		p2 = "not counted (" + other.Name + ")"
	}
	return fmt.Sprintf("states entered: P1 %s; P2 %s\ncontrollers run, of the character's own states: %d of %d: %s\n"+
		"triggers named in controllers reached, of the character's own states: %d of %d: %s\n", states(entered[0]), p2,
		len(ran), len(ctrls), list(ran), len(read), len(trigs), list(read))
}

// checkCoverage compares a run's coverage line with its stored one (VG_UPDATE_GOLDEN=1 writes it), and logs it.
func checkCoverage(t *testing.T, path, line string) {
	t.Helper()
	t.Logf("coverage:\n%s", line)
	if os.Getenv("VG_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(b), "\r\n", "\n") != line {
		t.Errorf("the coverage line differs from %s:\n%s", path, line)
	}
}

// coverageUnion builds 1b's line from the stored lines of Bola's world runs: the states the runs' Bola players
// entered, and the controllers and triggers of any run, each out of the same totals.
func coverageUnion(t *testing.T, paths []string) string {
	t.Helper()
	states := map[int]bool{}
	sets := [2]map[string]bool{{}, {}}
	totals := [2]string{}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
		if len(lines) != 3 {
			t.Fatalf("%s: %d lines, 3 expected", path, len(lines))
		}
		for _, part := range strings.Split(strings.TrimPrefix(lines[0], "states entered: "), "; ") {
			for _, w := range strings.Fields(part)[1:] {
				if n, err := strconv.Atoi(w); err == nil {
					states[n] = true
				}
			}
		}
		for i, l := range lines[1:] {
			f := strings.SplitN(l, ": ", 3) // what, "n of total", the names
			if len(f) != 3 {
				t.Fatalf("%s: %q", path, l)
			}
			totals[i] = strings.Fields(f[1])[2]
			for _, n := range strings.Split(f[2], ", ") {
				if n != "" {
					sets[i][n] = true
				}
			}
		}
	}
	list := func(m map[string]bool) string {
		var s []string
		for k := range m {
			s = append(s, k)
		}
		sort.Strings(s)
		return strings.Join(s, ", ")
	}
	var st []int
	for k := range states {
		st = append(st, k)
	}
	sort.Ints(st)
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = filepath.Base(p)
	}
	return fmt.Sprintf("Milestone 1b, Bola's world runs (%s)\nstates Bola entered: %s\n"+
		"controllers run, of Bola's own states: %d of %s: %s\n"+
		"triggers named in controllers reached, of Bola's own states: %d of %s: %s\n",
		strings.Join(names, ", "), strings.Trim(fmt.Sprint(st), "[]"), len(sets[0]), totals[0], list(sets[0]),
		len(sets[1]), totals[1], list(sets[1]))
}

// TestBolaCoverageUnion: 1b's coverage line, the union of the stored lines of Bola's four world runs (probes 43, 46,
// 53a and 53b, each written and checked by its own test), compared with its stored file. The synthetic fixtures'
// probes carry no line: their controllers are written to probe one rule each, not a character's.
func TestBolaCoverageUnion(t *testing.T) {
	var paths []string
	for _, r := range []bolaRun{p43Run, p46Run, p53aRun, p53bRun} {
		paths = append(paths, r.coverage)
	}
	checkCoverage(t, filepath.Join("testdata", "bola-1b-coverage.txt"), coverageUnion(t, paths))
}
