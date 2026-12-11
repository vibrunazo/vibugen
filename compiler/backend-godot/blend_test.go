//go:build go1.22

package godot

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBlendCases: the harness's blend cases (runtimes/godot/harness/run.sh blend) as a test, so that the swap check
// and the sweep run them on their runtime copies (VG_RUNTIME_SRC): IKEMEN GO's own alphaToBlend and renderWithBlending
// (the harness oracle's verbatim copy) write 20,000 draw transparencies and their passes, and the runtime's
// rendering/blend.gd runs them in headless Godot; every result must be the same, the passes' alphas to the bit.
func TestBlendCases(t *testing.T) {
	needGodot(t)
	dir := project(t, nil)
	cases := t.TempDir()
	gen := exec.Command("go", "run", ".", "-blend", cases)
	gen.Dir = filepath.Join("..", "..", "runtimes", "godot", "harness", "oracle")
	gen.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("oracle -blend: %v\n%s", err, out)
	}
	results := filepath.Join(cases, "blend.results")
	out, code := runGodot(t, dir, "harness/runner.gd", 120*time.Second, "res://harness/blend_adapter.gd", "blend",
		filepath.Join(cases, "blend.cases"), results)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, tail(out, 20))
	}
	read := func(p string) []string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
	}
	want, got := read(filepath.Join(cases, "blend.expected")), read(results)
	if len(want) != len(got) || len(want) != 20000 {
		t.Fatalf("%d results for %d cases", len(got), len(want))
	}
	differ := 0
	for i := range want {
		if want[i] != got[i] {
			if differ < 5 {
				t.Errorf("case %d: IKEMEN GO %q, the runtime %q", i, want[i], got[i])
			}
			differ++
		}
	}
	t.Logf("20000 cases, %d differ", differ)
	if differ > 0 {
		t.Errorf("%d differ", differ)
	}
}
