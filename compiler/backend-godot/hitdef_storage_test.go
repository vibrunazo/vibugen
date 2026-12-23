//go:build go1.22

package godot

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/ir"
)

// hitDefStates are vghd's states, one HitDef each (tests/synthetic-fixtures/vghd/vghd.cns says what each sets).
var hitDefStates = []string{"200", "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211"}

// TestHitDefStorage: the HitDef a character's text becomes, against IKEMEN GO's own. For each of vghd's HitDefs, the
// HitDef the runtime holds after the controller runs (harness/hitdef_run.gd), in the plain, fallback and interpreter
// forms, field by field against the one IKEMEN GO's hitDef.Run leaves on a fresh character (oracle/exprs/vg_hitdef.go,
// in the expression driver: VG_EXPRS_DRIVER). Every field of the runtime's HitDef must be one of IKEMEN GO's.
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
	want := hitDefIkemen(t, driver, ch, bc)
	skip := commonSkip(t, ch)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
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
				append([]string{"vghd", arm, res}, hitDefStates...)...)
			if code != 0 {
				t.Fatalf("exit %d\n%s", code, tail(log, 20))
			}
			b, err := os.ReadFile(res)
			if err != nil {
				t.Fatal(err)
			}
			got := hitDefLines(t, string(b))
			compared, differ := 0, 0
			for _, s := range hitDefStates {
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
			}
			var missing []string
			for name := range want[hitDefStates[0]] {
				if _, ok := got[hitDefStates[0]][name]; !ok {
					missing = append(missing, name)
				}
			}
			sort.Strings(missing)
			t.Logf("%s form: %d fields of %d HitDefs compared, %d differ; IKEMEN GO's fields the runtime does not keep: %v",
				form, compared, len(hitDefStates), differ, missing)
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
			if cc.Type == "hitDef" {
				in.Controllers = append(in.Controllers, ctl{st.No, cc.Params})
			}
		}
	}
	if len(in.Controllers) != len(hitDefStates) {
		t.Fatalf("%d HitDef controllers in the compiled bytes, %d expected", len(in.Controllers), len(hitDefStates))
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
