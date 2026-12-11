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

// harnessCases runs one of the harness oracle's kinds of case as a test: the oracle writes the cases and IKEMEN GO's
// results (oracle -<kind>), the runtime runs them through adapter in headless Godot, and every result must be the same.
func harnessCases(t *testing.T, kind, adapter string, want int) {
	t.Helper()
	needGodot(t)
	dir := project(t, nil)
	cases := t.TempDir()
	gen := exec.Command("go", "run", ".", "-"+kind, cases)
	gen.Dir = filepath.Join("..", "..", "runtimes", "godot", "harness", "oracle")
	gen.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("oracle -%s: %v\n%s", kind, err, out)
	}
	results := filepath.Join(cases, kind+".results")
	out, code := runGodot(t, dir, "harness/runner.gd", 120*time.Second, adapter, kind,
		filepath.Join(cases, kind+".cases"), results)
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
	expected, got := read(filepath.Join(cases, kind+".expected")), read(results)
	if len(expected) != len(got) || len(expected) != want {
		t.Fatalf("%d results for %d cases", len(got), len(expected))
	}
	differ := 0
	for i := range expected {
		if expected[i] != got[i] {
			if differ < 5 {
				t.Errorf("case %d: IKEMEN GO %q, the runtime %q", i, expected[i], got[i])
			}
			differ++
		}
	}
	t.Logf("%d cases, %d differ", want, differ)
	if differ > 0 {
		t.Errorf("%d differ", differ)
	}
}

// TestPalfxCases: the harness's palette-effect cases (runtimes/godot/harness/run.sh palfx) as a test: IKEMEN GO's own
// PalFX.getFinalPalFx, getSynFx and synthesize (the harness oracle's verbatim copy) on 20,000 character PalFX,
// AllPalFX, blend modes and alphas, and the runtime's rendering/palfx.gd on the same: the shader's PalFX to the bit
// and the character's PalFX after the call must be the same.
func TestPalfxCases(t *testing.T) {
	harnessCases(t, "palfx", "res://harness/palfx_adapter.gd", 20000)
}

// TestBlendCases: the harness's blend cases (runtimes/godot/harness/run.sh blend) as a test, so that the swap check
// and the sweep run them on their runtime copies (VG_RUNTIME_SRC): IKEMEN GO's own alphaToBlend and renderWithBlending
// (the harness oracle's verbatim copy) write 20,000 draw transparencies and their passes, and the runtime's
// rendering/blend.gd runs them in headless Godot; every result must be the same, the passes' alphas to the bit.
func TestBlendCases(t *testing.T) {
	harnessCases(t, "blend", "res://harness/blend_adapter.gd", 20000)
}
