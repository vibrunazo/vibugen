//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/cns"
)

// keyCodeDiffs compares the code the backend writes for each key (its place in want) with the codes IKEMEN GO's own
// parser gave (got: "<symbol> <code>" lines), and gives the differences.
func keyCodeDiffs(want []string, got string) []string {
	codes := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(got), "\n") {
		if f := strings.Fields(l); len(f) == 2 {
			codes[f[0]] = f[1]
		}
	}
	var bad []string
	for i, k := range want {
		if codes[k] != fmt.Sprint(i) {
			bad = append(bad, fmt.Sprintf("%s: written as %d, IKEMEN GO's parser gives %q", k, i, codes[k]))
		}
	}
	return bad
}

// TestCommandKeyCodes: the code the backend writes for every key (cns.CommandKeys, from the cut's generated list) is
// the code IKEMEN GO's own parser gives a command of that key, in the harness's verbatim copy of it (oracle -keycodes),
// which is where the harness's command cases take theirs. Probe 30 presses only some keys; this covers all 25. Then
// the same with two keys planted swapped, which it must report.
func TestCommandKeyCodes(t *testing.T) {
	keys := cns.CommandKeys()
	cmd := exec.Command("go", append([]string{"run", ".", "-keycodes"}, keys...)...)
	cmd.Dir = filepath.Join("..", "..", "runtimes", "godot", "harness", "oracle")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("oracle -keycodes: %v", err)
	}
	for _, b := range keyCodeDiffs(keys, string(out)) {
		t.Error(b)
	}
	if len(keys) != 25 {
		t.Errorf("%d keys, not IKEMEN GO's 25", len(keys))
	}
	planted := append([]string{}, keys...)
	planted[0], planted[1] = planted[1], planted[0]
	if n := len(keyCodeDiffs(planted, string(out))); n != 2 {
		t.Errorf("two keys planted swapped: %d differences reported, not 2", n)
	}
}
