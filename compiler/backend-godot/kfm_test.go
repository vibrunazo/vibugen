//go:build go1.22

package godot

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"vibugen/compiler/ir"
)

// TestKfmMatches is Milestone 1d's gate (oracle/probes/p73-kfm.md): kfm against kfm and against kfm720, on either side, in the three forms,
// against the traces oracle/probes/p73-run.sh has made. It runs only when asked, since nothing of kfm is in the repository: VG_KFM names the folder
// that holds kfm and kfm720, VG_KFM_RUNS that script's work folder. The page gives its last run. What it prints names a unit by its file and line,
// a state by its number and a value by its field, never a line of the character's.
func TestKfmMatches(t *testing.T) {
	folder, work := os.Getenv("VG_KFM"), os.Getenv("VG_KFM_RUNS")
	if folder == "" || work == "" {
		t.Skip("VG_KFM and VG_KFM_RUNS are not set: kfm's matches run only when asked")
	}
	needGodot(t)
	list, err := os.ReadFile(filepath.Join(work, "p73.runs"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{}
	for _, name := range []string{"kfm", "kfm720"} {
		ch, bc, err := compileChild(t, withCommonIn(t, filepath.Join(folder, name), name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		// what is left out: state 5900's RemapPal and nothing else
		c := &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
		for u, why := range censusReasons(ch) {
			if len(why) > 0 && c.skip[u] == "" {
				t.Errorf("%s: %s is refused: %v", name, u, why)
			}
		}
		chars[name] = c
	}
	if t.Failed() {
		return
	}
	var mu sync.Mutex
	seen := map[string]*kfmSeen{"kfm": newKfmSeen(), "kfm720": newKfmSeen()}
	ticks := 0
	t.Run("runs", func(t *testing.T) {
		for _, l := range strings.Split(strings.TrimSpace(string(list)), "\n") {
			f := strings.Split(strings.TrimSpace(l), "|")
			for pair, players := range map[string][]string{"kk": {"kfm", "kfm"}, "k7": {"kfm", "kfm720"}, "7k": {"kfm720", "kfm"}} {
				trace := filepath.Join(work, pair, f[0]+".trace")
				if _, err := os.Stat(trace); err != nil {
					if os.Getenv("VG_REQUIRE") == "1" {
						t.Errorf("VG_REQUIRE=1, and %s %s has no trace", pair, f[0])
					} else {
						t.Logf("%s %s: no trace, not compared", pair, f[0])
					}
					continue
				}
				t.Run(pair+"/"+f[0], func(t *testing.T) {
					oracle := readOracle(t, trace)
					extra := worldExtra(t, trace)
					last := 0
					for n := range oracle {
						last = max(last, n)
					}
					compared, stop := last, "" // the tick a match is over on is where the runtime stops by name
					if f[3] != "" {
						compared, stop = last-1, fmt.Sprintf("%d %s", last, f[3])
					}
					keys := keysByFrame(t, replayText(t, strings.TrimSuffix(trace, ".trace")+".replay"), oracle)
					for _, form := range []string{"plain", "fallback", "interpreter"} {
						t.Run(form, func(t *testing.T) {
							t.Parallel()
							files := map[string][]byte{}
							for _, name := range uniq(players) {
								c := chars[name]
								out, err := Emit(c.ch, name, Options{Skip: c.skip, Fallback: form == "fallback"})
								if err != nil {
									t.Fatalf("%v: %v", err, out.Refusals)
								}
								for p, b := range out.Files {
									if form != "interpreter" || strings.HasSuffix(p, "/constants.gd") || strings.HasSuffix(p, "/data/commands.tres") {
										files[p] = b
									}
								}
								if form == "interpreter" {
									files["chars/"+name+"/bytecode.json"] = skipBytecode(t, c.bc, c.skip)
								}
							}
							opts := append([]string{"inputs=" + keys}, strings.Fields(f[2])...)
							if form == "interpreter" {
								opts = append(opts, "vm", "coverage")
							}
							got, log, bad := runTrace(t, project(t, files), trace, strings.Join(players, ","), -1, last, opts...)
							c := compareTrace(oracle, got, nil, -1, compared)
							compareWorldExtra(&c, got, extra, nil, -1, compared)
							if c.stop != stop {
								t.Errorf("the run's stop: %q, expected %q", c.stop, stop)
							}
							if bad && stop == "" {
								t.Errorf("Godot reported errors:\n%.1500s", log)
							}
							t.Logf("%s", c)
							for i, d := range c.diffs {
								if i == 12 {
									t.Errorf("... and %d more", len(c.diffs)-i)
									break
								}
								t.Error(d)
							}
							if form == "interpreter" {
								mu.Lock()
								defer mu.Unlock()
								ticks += last + 1
								for _, name := range uniq(players) {
									seen[name].add(t, chars[name].ch, got, players, name)
									one := newKfmSeen()
									one.add(t, chars[name].ch, got, players, name)
									counts, _, _ := strings.Cut(one.line(t, chars[name].ch), "\n")
									t.Logf("this run, %s: %s", name, counts)
								}
							}
						})
					}
				})
			}
		}
	})
	for _, name := range []string{"kfm", "kfm720"} {
		t.Logf("%s, all runs: %s", name, seen[name].line(t, chars[name].ch))
	}
	t.Logf("%d ticks in each form", ticks)
}

// kfmSeen is what the runs reached of one character: its states by the runtime's E lines, its controllers by the interpreter's U lines.
type kfmSeen struct {
	states map[int]bool
	units  map[string]string // "ran", or "read": its triggers were read and it never ran
}

func newKfmSeen() *kfmSeen { return &kfmSeen{map[int]bool{}, map[string]string{}} }

func (s *kfmSeen) add(t *testing.T, ch *ir.Character, got string, players []string, name string) {
	for _, l := range strings.Split(got, "\n") {
		f := strings.Fields(l)
		if len(f) > 3 && f[0] == "E" {
			m := kvs(f[1:])
			var slot, state int
			fmt.Sscan(m["slot"], &slot)
			fmt.Sscan(m["state"], &state)
			if slot < 2 && players[slot] == name {
				s.states[state] = true
			}
		}
		// both characters' files have one name for the states they share: a unit counts for the one that has it
		if len(f) == 3 && f[0] == "U" && s.units[f[2]] != "ran" {
			s.units[f[2]] = f[1]
		}
	}
}

// line counts what was reached out of what the character has: its own states and controllers, the common ones (vibugen's file) apart, and the kinds
// and the MUGEN triggers of its own controllers; then names what was not.
func (s *kfmSeen) line(t *testing.T, ch *ir.Character) string {
	ctrls, trigs := scopeNames(t, "Controllers"), scopeNames(t, "Triggers")
	type tally struct{ states, statesOf, units, unitsOf int }
	var own, common tally
	kinds, kindsOf, read, readOf := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	var noState, noUnit []string
	for i := range ch.States {
		st := &ch.States[i]
		n, isOwn := &own, filepath.Base(st.File) != "common1.cns"
		if !isOwn {
			n = &common
		}
		if st.No >= 0 {
			n.statesOf++
			if s.states[int(st.No)] {
				n.states++
			} else if isOwn {
				noState = append(noState, fmt.Sprint(st.No))
			} else {
				noState = append(noState, fmt.Sprintf("(%d)", st.No))
			}
		}
		not := map[string]int{}
		for j := range st.Controllers {
			c := &st.Controllers[j]
			n.unitsOf++
			how := s.units[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)]
			if how == "ran" {
				n.units++
			} else if isOwn && (st.No < 0 || s.states[int(st.No)]) {
				not[c.Type]++
			}
			if !isOwn {
				continue
			}
			names := map[string]bool{}
			triggerNames(c.Trigger, trigs, names)
			for _, p := range c.Params {
				for _, v := range p.Values {
					triggerNames(v.Expr, trigs, names)
				}
			}
			for k := range names {
				readOf[k] = true
				if how != "" {
					read[k] = true
				}
			}
			if k, ok := ctrls[strings.ToLower(c.Type)]; ok {
				kindsOf[k] = true
				if how == "ran" {
					kinds[k] = true
				}
			}
		}
		if len(not) > 0 {
			var l []string
			for k, v := range not {
				l = append(l, fmt.Sprintf("%d %s", v, k))
			}
			sort.Strings(l)
			noUnit = append(noUnit, fmt.Sprintf("%d: %s", st.No, strings.Join(l, ", ")))
		}
	}
	missing := func(have, of map[string]bool) string {
		var l []string
		for k := range of {
			if !have[k] {
				l = append(l, k)
			}
		}
		sort.Strings(l)
		return strings.Join(l, ", ")
	}
	return fmt.Sprintf("own states %d of %d, own controllers run %d of %d, their kinds %d of %d (not: %s), their triggers %d of %d (not: %s); common states %d of %d, controllers %d of %d\n"+
		"states not entered (the common ones in brackets): %s\nof the states entered, own controllers that never ran: %s",
		own.states, own.statesOf, own.units, own.unitsOf, len(kinds), len(kindsOf), missing(kinds, kindsOf), len(read), len(readOf), missing(read, readOf),
		common.states, common.statesOf, common.units, common.unitsOf, strings.Join(noState, " "), strings.Join(noUnit, "; "))
}

// withCommonIn copies a character's folder from anywhere, with vibugen's common states under the name its .def gives, and returns the copy's .def.
func withCommonIn(t *testing.T, src, def string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src).(fs.FS)); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "common", "vibugen-common.cns"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "common1.cns"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, def)
}
