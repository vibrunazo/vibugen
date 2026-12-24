//go:build go1.22

package godot

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/ir"
)

// hitDefStates are vghd's states, one HitDef each (tests/synthetic-fixtures/vghd/vghd.cns says what each sets).
var hitDefStates = []string{"198", "199", "200", "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211",
	"212", "213"}

// pauseStates are the ones with a SuperPause or a Pause instead (step 1d.2a)
var pauseStates = []string{"214", "215", "216", "217", "218", "219", "220"}

// explodStates are the ones with an Explod or a MakeDust (step 1d.2b)
var explodStates = []string{"221", "222", "223", "224", "225", "226", "227", "228", "229"}

// effectStates are the ones with a palette effect, an afterimage, a shake or a drawn flag (step 1d.2b)
var effectStates = []string{"230", "231", "232", "233", "234", "235", "236", "237", "238", "239", "240", "241", "242", "243", "244",
	"245", "246", "247"}

// overrideStates are the ones with a HitOverride (step 1d.3)
var overrideStates = []string{"248", "249", "250", "251", "252", "253", "254", "255"}

// reversalStates are the ones with a ReversalDef (step 1d.3), which leaves a HitDef as one does
var reversalStates = []string{"256", "257", "258", "259", "260", "261", "262", "263", "264", "265", "266", "267", "268", "269", "270", "271",
	"272", "273"}

// effectTypes are IKEMEN GO's types of those, and of the pauses, the explods and the HitOverrides
var effectTypes = map[string]bool{"pause": true, "superPause": true, "explod": true, "makeDust": true, "palFX": true, "allPalFX": true,
	"bgPalFX": true, "assertSpecial": true, "afterImage": true, "afterImageTime": true, "envShake": true, "hitOverride": true,
	"reversalDef": true}

// TestLeavesTrace: a value IKEMEN GO works out twice, or for nothing, is refused by name when working it out draws a random or assigns to
// a variable (effects.go's leavesTrace): the period of a palette effect's sine, a HitDef's and a ReversalDef's too, and a
// MakeDust's pos2
func TestLeavesTrace(t *testing.T) {
	for _, value := range []string{"1 + random", "1 + (var(5) := 3)"} {
		def := withCommon(t, "vghd", "vghd.def")
		path := filepath.Join(filepath.Dir(def), "vghd.cns")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, r := range [][2]string{{"pos2 = 5, 6", "pos2 = 5, "}, {"palfx.sinadd = 64, 32, 16, -10", "palfx.sinadd = 64, 32, 16, "},
			{"\nsinadd = 64, 32, 16, 10", "\nsinadd = 64, 32, 16, "}, {"\nsinadd = 1, 2, 3, -4", "\nsinadd = 1, 2, 3, "},
			{"PalFX, worked out]\ntype = PalFX", "PalFX, worked out]\ntype = BGPalFX"}, {"6, -8 - var(1)", "6, "}} {
			times := 1
			if strings.HasPrefix(r[0], "palfx.") { // a HitDef's, and the ReversalDef's with its text
				times = 2
			}
			if strings.Count(text, r[0]) != times {
				t.Fatalf("%q is %d times in vghd.cns", r[0], strings.Count(text, r[0]))
			}
			if strings.HasSuffix(r[1], ", ") {
				r[1] += value
			}
			text = strings.ReplaceAll(text, r[0], r[1])
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		ch, _, err := compileChild(t, def)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := Emit(ch, "vghd", Options{Skip: commonSkip(t, ch)})
		got := []string{}
		for _, r := range out.Refusals {
			got = append(got, r[strings.LastIndex(r, ": ")+2:])
		}
		sort.Strings(got)
		period := "'s sinadd with a period that draws a random or assigns"
		want := []string{"AllPalFX" + period, "BGPalFX" + period, "HitDef" + period, "MakeDust's pos2 with a value that draws a random or assigns",
			"PalFX" + period, "ReversalDef" + period}
		if !slices.Equal(got, want) {
			t.Errorf("%s: refused %q, not %q", value, out.Refusals, want)
		}
	}
}

// TestHitDefStorage: the HitDef a character's text becomes, against IKEMEN GO's own. For each of vghd's HitDefs, the
// HitDef the runtime holds after the controller runs (harness/hitdef_run.gd), in the plain, fallback and interpreter
// forms, field by field against the one IKEMEN GO's hitDef.Run leaves on a fresh character (oracle/exprs/vg_hitdef.go,
// in the expression driver: VG_EXPRS_DRIVER). Every field of the runtime's HitDef must be one of IKEMEN GO's.
// Its Pauses and SuperPauses the same way, by what their Run writes on the two characters and the match, and the spark; and its
// Explods, by the explod they make, its palette effects, afterimages and shakes, and its HitOverrides, by the slots; its ReversalDefs, as HitDefs. All of it twice: as the MUGEN 1.0 character it is, and as one of 1.1.
func TestHitDefStorage(t *testing.T) {
	needGodot(t)
	driver := os.Getenv("VG_EXPRS_DRIVER")
	if driver == "" {
		skipOrFail(t, "VG_EXPRS_DRIVER is not set: the check needs the expression driver oracle/exprs/build.sh builds")
		return
	}
	ch, bc, err := compileChild(t, withCommon(t, "vghd", "vghd.def"))
	if err != nil {
		t.Fatal(err)
	}
	states := slices.Concat(hitDefStates, pauseStates, explodStates, effectStates, overrideStates, reversalStates)
	skip := commonSkip(t, ch)
	wants := map[uint16]map[string]map[string]string{}
	for _, minor := range []uint16{0, 1} {
		ch.MugenVersion = [2]uint16{1, minor}
		wants[minor] = hitDefIkemen(t, driver, ch, bc)
	}
	for _, r := range []struct {
		form  string
		minor uint16
	}{{"plain", 0}, {"fallback", 0}, {"interpreter", 0}, {"plain", 1}, {"fallback", 1}, {"interpreter", 1}} {
		form, want := r.form, wants[r.minor]
		t.Run(fmt.Sprintf("%s, 1.%d", form, r.minor), func(t *testing.T) {
			ch.MugenVersion = [2]uint16{1, r.minor}
			out, err := Emit(ch, "vghd", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("%v: %v", err, out.Refusals)
			}
			files := map[string][]byte{}
			for p, b := range out.Files {
				if form != "interpreter" || strings.HasSuffix(p, "/constants.gd") ||
					strings.HasSuffix(p, "/data/commands.tres") {
					files[p] = b
				}
			}
			arm := "plain"
			if form == "interpreter" {
				files["chars/vghd/bytecode.json"] = skipBytecode(t, bc, skip)
				arm = "vm"
			}
			dir := project(t, files)
			res := filepath.Join(dir, "hitdef.out")
			log, code := runGodot(t, dir, "harness/hitdef_run.gd", time.Minute,
				append([]string{"vghd", arm, res}, states...)...)
			if code != 0 {
				t.Fatalf("exit %d\n%s", code, tail(log, 20))
			}
			b, err := os.ReadFile(res)
			if err != nil {
				t.Fatal(err)
			}
			got := hitDefLines(t, string(b))
			compared, differ := 0, 0
			for _, s := range states {
				for name, v := range got[s] {
					w, ok := want[s][name]
					if !ok {
						t.Errorf("state %s: the runtime's field %s is none of IKEMEN GO's HitDef's", s, name)
						continue
					}
					compared++
					if v != w {
						differ++
						if differ <= 12 {
							t.Errorf("state %s, %s: runtime %s, IKEMEN GO %s", s, name, v, w)
						}
					}
				}
				if len(got[s]) == 0 {
					t.Errorf("state %s: the runtime wrote no field", s)
				}
				if s >= pauseStates[0] && s < reversalStates[0] && len(got[s]) != len(want[s]) {
					t.Errorf("state %s: %d values, IKEMEN GO %d: %v, %v", s, len(got[s]), len(want[s]), got[s], want[s])
				}
			}
			var missing []string
			for name := range want[hitDefStates[0]] {
				if _, ok := got[hitDefStates[0]][name]; !ok {
					missing = append(missing, name)
				}
			}
			sort.Strings(missing)
			t.Logf("%s form: %d fields of %d HitDefs, pauses and effects compared, %d differ; IKEMEN GO's fields the runtime does not keep: %v",
				form, compared, len(states), differ, missing)
		})
	}
}

// hitDefLines reads "state name value" lines into state -> name -> value; a STOP line fails the test.
func hitDefLines(t *testing.T, s string) map[string]map[string]string {
	t.Helper()
	out := map[string]map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		f := strings.SplitN(l, " ", 3)
		if len(f) < 3 {
			continue
		}
		if f[1] == "STOP" {
			t.Errorf("state %s: %s", f[0], f[2])
			continue
		}
		if out[f[0]] == nil {
			out[f[0]] = map[string]string{}
		}
		out[f[0]][f[1]] = f[2]
	}
	return out
}

// hitDefIkemen runs the expression driver's HitDef mode on the character's HitDef controllers (bytecode.json's) and
// reads what IKEMEN GO's HitDef holds after each.
func hitDefIkemen(t *testing.T, driver string, c *ir.Character, bc []byte) map[string]map[string]string {
	t.Helper()
	var bcj struct {
		States []struct {
			No          int32 `json:"no"`
			Controllers []struct {
				Type   string `json:"type"`
				Params string `json:"params"`
			} `json:"controllers"`
		} `json:"states"`
	}
	if err := json.Unmarshal(bc, &bcj); err != nil {
		t.Fatal(err)
	}
	type ctl struct {
		State  int32  `json:"state"`
		Type   string `json:"type"`
		Params string `json:"params"`
	}
	in := struct {
		MugenVersion  [2]uint16          `json:"mugenversion"`
		IkemenVersion [3]uint16          `json:"ikemenversion"`
		LocalCoord    int32              `json:"localcoord"`
		Constants     map[string]float32 `json:"constants"`
		Data          map[string]int32   `json:"data"`
		AttackDepth   [2]float32         `json:"attack_depth"`
		Controllers   []ctl              `json:"controllers"`
	}{MugenVersion: c.MugenVersion, IkemenVersion: c.IkemenVersion, LocalCoord: c.Constants.Localcoord[0],
		Constants: map[string]float32{},
		Data:      map[string]int32{}}
	for k, v := range c.Constants.Table {
		in.Constants[k] = float32(v)
	}
	for _, v := range c.Constants.Values {
		switch {
		case v.Int != nil && strings.HasPrefix(v.Name, "data."):
			in.Data[v.Name] = *v.Int
		case v.Float != nil && v.Name == "size.attack.depth.top":
			in.AttackDepth[0] = float32(*v.Float)
		case v.Float != nil && v.Name == "size.attack.depth.bottom":
			in.AttackDepth[1] = float32(*v.Float)
		}
	}
	for _, st := range bcj.States {
		for _, cc := range st.Controllers {
			if cc.Type == "hitDef" || effectTypes[cc.Type] && st.No >= 214 && st.No < 300 {
				in.Controllers = append(in.Controllers, ctl{st.No, cc.Type, cc.Params})
			}
		}
	}
	if n := len(hitDefStates) + len(pauseStates) + len(explodStates) + len(effectStates) + len(overrideStates) +
		len(reversalStates); len(in.Controllers) != n {
		t.Fatalf("%d HitDefs, pauses and effects in the compiled bytes, %d expected", len(in.Controllers), n)
	}
	dir := t.TempDir()
	inPath, outPath := filepath.Join(dir, "hitdef.json"), filepath.Join(dir, "hitdef.out")
	b, _ := json.Marshal(in)
	if err := os.WriteFile(inPath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if log, err := exec.Command(driver, "-hitdef", inPath, outPath).CombinedOutput(); err != nil {
		t.Fatalf("the driver: %v\n%s", err, log)
	}
	ob, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return hitDefLines(t, string(ob))
}
