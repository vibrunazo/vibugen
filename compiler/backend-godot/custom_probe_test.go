//go:build go1.22

package godot

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCustomStateProbe: probe 63 (oracle/probes/p63-custom-states.md) on the runtime in the three forms: throws between
// two characters of different localcoords, versions, sizes, constants, actions and commands, each the thrower of the
// other's (p63), and the two with their places changed (p63s); and probe 26's two throws on one tick, where each one's
// states run the other's character, with either player's turn first (p26, p26b). Probe 64 (oracle/probes/p64-thrown.md)
// between an IKEMEN GO character and one older than MUGEN 1.0: what p63 left out (p64, p64s), and a KO in the thrower's
// state with the round after it (p64k).
func TestCustomStateProbe(t *testing.T) {
	needGodot(t)
	chars := map[string]*pushChar{}
	for _, f := range []struct{ folder, name string }{{"vgcus", "vgcusa"}, {"vgcus", "vgcusb"}, {"vgthrow", "vgthrow"},
		{"vgown", "vgowna"}, {"vgown", "vgownb"}} {
		dir := filepath.Dir(withCommon(t, f.folder, f.name+".def"))
		ch, bc, err := compileChild(t, filepath.Join(dir, f.name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[f.name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, r := range []struct{ run, p1, p2 string }{{"p63", "vgcusa", "vgcusb"}, {"p63s", "vgcusb", "vgcusa"},
		{"p26", "vgthrow", "vgthrow"}, {"p26b", "vgthrow", "vgthrow"}, {"p64", "vgowna", "vgownb"}, {"p64s", "vgownb", "vgowna"},
		{"p64k", "vgowna", "vgownb"}} {
		t.Run(r.run, func(t *testing.T) { probeScenario(t, r.run, []string{r.p1, r.p2}, chars, -1) })
	}
}

// TestScaledConstants: the constants const() gives in the units of whoever's state runs are one list, written twice: the
// backend's (scaledConsts), which gives each its read, and the runtime's (core/char_data.gd's SCALED), which scales them.
func TestScaledConstants(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(runtimeFolder(), "core", "char_data.gd"))
	if err != nil {
		t.Fatal(err)
	}
	_, list, found := strings.Cut(string(b), "const SCALED: Array[String] = [")
	list, _, end := strings.Cut(list, "]")
	if !found || !end {
		t.Fatal("char_data.gd has no SCALED")
	}
	runtime := map[string]bool{}
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(list, -1) {
		if runtime[m[1]] {
			t.Errorf("SCALED names %s twice", m[1])
		}
		runtime[m[1]] = true
	}
	for _, name := range scaledConsts() {
		if !runtime[name] {
			t.Errorf("the backend scales %s, the runtime does not", name)
		}
		delete(runtime, name)
	}
	for name := range runtime {
		t.Errorf("the runtime scales %s, the backend does not", name)
	}
	for _, name := range plainConsts {
		if strings.Contains(list, `"`+name+`"`) {
			t.Errorf("the runtime scales %s, which const() reads as it is", name)
		}
	}
}
