//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fightChar is a character of TestLocalFights: whole for the interpreter, which stops by name at a unit that is not ported, and for the written forms
// without the units the build refuses.
type fightChar struct {
	*pushChar
	refused map[string]string
}

// TestLocalFights plays the fights oracle/probes/p90-fights.py has made on IKEMEN GO between characters beside the repository
// (oracle/probes/p90-fights.md): the interpreter to the end or its first stop by name, then the written forms up to the tick before, or to
// the one before it first runs a unit that only the written forms refuse. It runs only when
// asked, since nothing of those characters is in the repository: VG_FIGHTS names that script's work folder. It prints a unit's reason, a state's number or a field,
// never a line of a character's.
func TestLocalFights(t *testing.T) {
	work := os.Getenv("VG_FIGHTS")
	if work == "" {
		t.Skip("VG_FIGHTS is not set: the benchmark characters' fights are played only when asked")
	}
	needGodot(t)
	list, err := os.ReadFile(filepath.Join(work, "fights.list"))
	if err != nil {
		t.Fatal(err)
	}
	var fights [][]string
	chars := map[string]*fightChar{}
	for _, l := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		f := strings.Split(strings.TrimSpace(l), "|") // the fight, P1, P2, their .def files, the run's options
		fights = append(fights, f)
		for i := 1; i <= 2; i++ {
			if chars[f[i]] != nil {
				continue
			}
			ch, bc, err := compileChild(t, withCommonIn(t, filepath.Join(work, "chars", f[i]), f[i+2]))
			if err != nil {
				t.Fatalf("%s: %v", f[i], err)
			}
			c := &fightChar{&pushChar{ch: ch, bc: bc, skip: map[string]string{}}, map[string]string{}}
			for _, st := range ch.States { // the common 5900's, which some characters have a state of their own in place of
				for _, one := range st.Controllers {
					if st.No == 5900 && one.Type == "RemapPal" {
						c.skip[fmt.Sprintf("%s:%d", filepath.Base(one.File), one.Line)] = "RemapPal, the palette's remap (not ported)"
					}
				}
			}
			bakedAnimationsMu.Lock() // kept by the .def's name, which two folders can share
			bakedAnimations["fight_"+f[i]] = bakedAnimations[charName(f[i+2])]
			bakedAnimationsMu.Unlock()
			for u, why := range censusReasons(ch) {
				if len(why) > 0 {
					c.refused[u] = strings.Join(keys(why), "; ")
				}
			}
			for u, why := range c.skip {
				c.refused[u] = why
			}
			chars[f[i]] = c
		}
	}
	var mu sync.Mutex
	stops, ticks := map[string][]string{}, map[string]int{}
	t.Run("fights", func(t *testing.T) {
		for _, f := range fights {
			t.Run(f[0], func(t *testing.T) {
				t.Parallel()
				players := f[1:3]
				trace := filepath.Join(work, f[0]+".trace")
				oracle, extra := readOracle(t, trace), worldExtra(t, trace)
				last := 0
				for n := range oracle {
					last = max(last, n)
				}
				inputs := "inputs=" + keysByFrame(t, replayText(t, filepath.Join(work, f[0]+".replay")), oracle)
				writtenTo, writtenWhy := last, ""
				// play runs one form to a tick and compares what it wrote before it stopped
				play := func(form string, to int) (comparison, string, bool) {
					files := map[string][]byte{}
					for _, name := range uniq(players) {
						c := chars[name]
						out, err := Emit(c.ch, "fight_"+name, Options{Skip: c.refused, Fallback: form == "fallback"})
						if err != nil {
							t.Fatalf("%s: %v: %v", name, err, out.Refusals)
						}
						for p, b := range out.Files {
							if form != "interpreter" || strings.HasSuffix(p, "/constants.gd") || strings.HasSuffix(p, "/data/commands.tres") {
								files[p] = b
							}
						}
						if form == "interpreter" {
							files["chars/fight_"+name+"/bytecode.json"] = skipBytecode(t, c.bc, c.skip)
						}
					}
					opts := append([]string{inputs}, strings.Fields(f[5])...)
					if form == "interpreter" {
						opts = append(opts, "vm", "first")
					}
					got, log, bad := runTrace(t, project(t, files), trace, "fight_"+players[0]+",fight_"+players[1], -1, to, opts...)
					at := compareTrace(oracle, got, nil, -1, -1).stop
					if n, _, ok := strings.Cut(at, " "); ok {
						k, err := strconv.Atoi(n)
						if err != nil {
							t.Fatalf("%s: a stop without a tick: %q", form, at)
						}
						to = min(to, k-1)
					}
					for _, l := range strings.Split(got, "\n") {
						if f := strings.SplitN(strings.TrimRight(l, "\r"), " ", 4); len(f) == 4 && f[0] == "U" && f[1] == "first" {
							who, unit, _ := strings.Cut(strings.TrimPrefix(f[3], "fight_"), "/")
							if why, ok := chars[who].refused[unit]; ok && chars[who].skip[unit] == "" {
								if k, _ := strconv.Atoi(f[2]); k-2 < writtenTo {
									writtenTo, writtenWhy = k-2, why
								}
							}
						}
					}
					c := compareTrace(oracle, got, nil, -1, to)
					compareWorldExtra(&c, got, extra, nil, -1, to)
					for i, d := range c.diffs {
						if i == 6 {
							t.Errorf("%s: ... and %d more", form, len(c.diffs)-i)
							break
						}
						t.Errorf("%s: %s", form, d)
					}
					return c, log, bad
				}
				c, log, bad := play("interpreter", last)
				to, why := last, "to its end"
				if n, said, ok := strings.Cut(c.stop, " "); ok {
					k, _ := strconv.Atoi(n)
					to, why = k-1, said
					if said == "the match is over" && k != last {
						t.Errorf("interpreter: the match is over at tick %d, in IKEMEN GO at %d", k, last)
					}
				} else if bad {
					t.Errorf("interpreter: Godot reported errors:\n%.1500s", log)
				}
				t.Logf("interpreter: ticks 0 to %d of %d, %s: %s", to, last, why, c)
				if writtenTo < to {
					t.Logf("the written forms only to %d, for what follows is refused: %s", writtenTo, writtenWhy)
				}
				for _, form := range []string{"plain", "fallback"} {
					c, log, bad := play(form, min(to, writtenTo))
					if c.stop != "" || bad {
						t.Errorf("%s: stopped: %q\n%.1500s", form, c.stop, log)
					}
				}
				mu.Lock()
				defer mu.Unlock()
				why, _, _ = strings.Cut(why, " (entity") // who reached it, and in which state, is in the fight's own line
				stops[why] = append(stops[why], fmt.Sprintf("%s at %d", f[0], to+1))
				ticks["of IKEMEN GO's"], ticks["played"] = ticks["of IKEMEN GO's"]+last+1, ticks["played"]+to+1
			})
		}
	})
	t.Logf("%d fights, %d ticks played of %d", len(fights), ticks["played"], ticks["of IKEMEN GO's"])
	whys := keys(stops)
	sort.SliceStable(whys, func(i, j int) bool { return len(stops[whys[i]]) > len(stops[whys[j]]) })
	for _, why := range whys {
		sort.Strings(stops[why])
		t.Logf("%3d  %s: %s", len(stops[why]), why, strings.Join(stops[why], ", "))
	}
}
