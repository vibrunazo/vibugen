//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

// countSteps is the order docs/benchmark-count.md proposes: each step's reasons, by what the census calls them.
var countSteps = []struct{ name, reasons string }{
	{"triggers about the players", `NumEnemy|trigger Name|P[34]Name|TeamMode|redirect partner|PowerMax|AILevel`},
	{"constants and distances", `trigger Const|RootDist|ParentDist`},
	{"sound", `StopSnd|SndPan|PlaySnd's`},
	{"ForceFeedback", `ForceFeedback`},
	{"GameMakeAnim", `GameMakeAnim`},
	{"small controllers", `AttackDist|MoveHitReset|BindToTarget|TargetVel`},
	{"turned, scaled and blended pictures", `controller Angle|controller Trans|EnvColor`},
	{"ModifyExplod", `ModifyExplod|Explod's|expression form Flags`},
	{"projectile parameters", `Projectile's`},
	{"forms of expressions", `index|varType|IsHelper with|inside a redirect|:= under|Discard`},
	{"a helper of type player", `helpertype`},
	{"what one character asks", `StageVar|GameHeight|VictoryQuote|RemapPal`},
}

// TestBenchmarkCount: what the build refuses of each benchmark character beside the repository (MUGEN 1.1's and the community's), by the
// census (censusReasons), and how many characters each step of countSteps frees. It measures and checks nothing, so it runs only when
// asked (VG_COUNT); docs/benchmark-count.md is its last run. A folder both places have counts once, and so does one with several .def files.
func TestBenchmarkCount(t *testing.T) {
	if os.Getenv("VG_COUNT") == "" {
		t.Skip("VG_COUNT is not set: the count runs only when asked")
	}
	defs := map[string]string{}
	for _, pat := range []string{"../../../community-chars/*/*.def", "../../../community-chars/*/*/*.def",
		"../../../engines/mugen-1.1b1/mugen-1.1b1/chars/*/*.def"} {
		m, _ := filepath.Glob(filepath.FromSlash(pat))
		// of several, the one named as its folder is, else the shortest name: the others end in _ex and the like
		named := func(def string) bool {
			return strings.EqualFold(filepath.Base(def), filepath.Base(filepath.Dir(def))+".def")
		}
		sort.SliceStable(m, func(i, j int) bool {
			if named(m[i]) != named(m[j]) {
				return named(m[j])
			}
			return len(m[i]) > len(m[j])
		})
		for _, def := range m {
			b, err := os.ReadFile(def)
			if err != nil {
				t.Fatal(err)
			}
			if regexp.MustCompile(`(?im)^\s*cmd\s*=`).Match(b) && regexp.MustCompile(`(?im)^\s*cns\s*=`).Match(b) { // not a storyboard
				rel, _ := filepath.Rel(filepath.FromSlash(strings.Split(pat, "*")[0]), def)
				defs[strings.Split(rel, string(filepath.Separator))[0]] = def
			}
		}
	}
	if len(defs) == 0 {
		t.Fatal("no benchmark characters beside the repository")
	}
	type unit struct {
		state int32
		why   map[string]bool
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan bool, 6)
	refused, failed, units := map[string][]unit{}, map[string]string{}, 0
	for name, def := range defs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- true
			defer func() { <-slots }()
			ch, _, err := compileChild(t, def)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				var said []string
				for _, l := range strings.Split(strings.TrimSpace(err.Error()), "\n") {
					if !strings.Contains(l, "WARNING") {
						said = append(said, strings.TrimSpace(l))
					}
				}
				failed[name] = strings.Join(said, " / ")
				return
			}
			states := map[string]int32{}
			for _, st := range ch.States {
				src := filepath.Base(strings.ReplaceAll(st.File, "\\", "/"))
				states[fmt.Sprintf("%s:%d the Statedef", src, st.Line)], states[fmt.Sprintf("%s:%d the state", src, st.Line)] = st.No, st.No
				for _, c := range st.Controllers {
					states[fmt.Sprintf("%s:%d", src, c.Line)] = st.No
				}
			}
			refused[name] = nil
			for u, why := range censusReasons(ch) {
				units++
				if len(why) > 0 {
					refused[name] = append(refused[name], unit{states[u], why})
				}
			}
		}()
	}
	wg.Wait()
	// the states every character passes through by standing, moving and being hit, and those that run on every tick
	basic := func(no int32) bool { return no < 200 || no >= 5000 && no < 6000 }
	all, inBasic, n := map[string]map[string]bool{}, map[string]map[string]bool{}, map[string]int{}
	for name, us := range refused {
		for _, u := range us {
			for why := range u.why {
				if all[why] == nil {
					all[why], inBasic[why] = map[string]bool{}, map[string]bool{}
				}
				all[why][name] = true
				if n[why]++; basic(u.state) {
					inBasic[why][name] = true
				}
			}
		}
	}
	t.Logf("%d characters, %d compile, %d units of theirs, %d reasons", len(defs), len(refused), units, len(all))
	for _, name := range keys(failed) {
		t.Logf("%s does not compile: %s", name, failed[name])
	}
	whys := keys(all)
	sort.SliceStable(whys, func(i, j int) bool { return len(all[whys[i]]) > len(all[whys[j]]) })
	for _, why := range whys {
		t.Logf("%3d characters, %3d in a basic state, %5d units: %s", len(all[why]), len(inBasic[why]), n[why], why)
	}
	done := regexp.MustCompile(`^$`)
	step := func(name string) {
		whole, stand, left := 0, 0, 0
		for _, us := range refused {
			w, s := true, true
			for _, u := range us {
				open := false
				for why := range u.why {
					open = open || !done.MatchString(why)
				}
				if open {
					left++
					w, s = false, s && !basic(u.state)
				}
			}
			if w {
				whole++
			}
			if s {
				stand++
			}
		}
		t.Logf("%-36s whole %3d, basic states whole %3d, units refused %5d", name, whole, stand, left)
	}
	step("now")
	so := "^$"
	for _, s := range countSteps {
		so += "|" + s.reasons
		done = regexp.MustCompile(so)
		step("+ " + s.name)
	}
	for _, name := range keys(refused) {
		of, where := map[string]bool{}, "basic states whole"
		for _, u := range refused[name] {
			if basic(u.state) {
				where = "some in the basic states"
			}
			for why := range u.why {
				of[why] = true
			}
		}
		t.Logf("%s: %d units refused, %s, %d reasons: %s", name, len(refused[name]), where, len(of), strings.Join(keys(of), "; "))
	}
}
