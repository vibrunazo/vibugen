//go:build go1.22

package godot

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestSOCDDefault: the runtime ships IKEMEN GO's own SOCD default, 4 (neither of two opposing directions counts: the
// owner's decision, 2026-12-11), and the oracle's 0 (both count), which the harness's trace runs set, differs from it
// exactly where opposing directions are held together: for every combination of up, down, back and forward held, on a
// fresh reader, 4 drops a pair held together where 0 keeps it, and the two agree on all else. That the trace runs set 0
// is checked by probe 30, which holds back and forward together on tick 960 (planted: 4 there fails TestCommandProbe).
func TestSOCDDefault(t *testing.T) {
	needGodot(t)
	dir := project(t, map[string][]byte{"probe.gd": []byte(`extends SceneTree

const InputReader = preload("res://vibugen_runtime/input/input_reader.gd")


func _initialize() -> void:
	print("shipped ", InputReader.method)
	for m in [4, 0]:
		InputReader.method = m
		for held in 16:
			var r = InputReader.new()
			r.reset()
			var got: Array = r.socd_resolution(held & 1 != 0, held & 2 != 0, held & 4 != 0, held & 8 != 0)
			print("socd %d %d %s" % [m, held, got])
	quit()
`)})
	out, code := runGodot(t, dir, "probe.gd", 60*time.Second)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, tail(out, 20))
	}
	if !strings.Contains(out, "shipped 4\n") && !strings.Contains(out, "shipped 4\r\n") {
		t.Errorf("the shipped default is not 4:\n%s", tail(out, 20))
	}
	got := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "socd ") {
			f := strings.SplitN(l, " ", 4)
			got[f[1]+" "+f[2]] = f[3]
		}
	}
	differ := 0
	for held := 0; held < 16; held++ {
		u, d, b, f := held&1 != 0, held&2 != 0, held&4 != 0, held&8 != 0
		// method 0 lets every held direction through; method 4 none of an opposing pair held together
		want0 := fmt.Sprintf("[%t, %t, %t, %t]", u, d, b, f)
		want4 := fmt.Sprintf("[%t, %t, %t, %t]", u && !d, d && !u, b && !f, f && !b)
		if got[fmt.Sprintf("0 %d", held)] != want0 || got[fmt.Sprintf("4 %d", held)] != want4 {
			t.Errorf("held %04b: 0 gives %s (want %s), 4 gives %s (want %s)", held, got[fmt.Sprintf("0 %d", held)],
				want0, got[fmt.Sprintf("4 %d", held)], want4)
		}
		if want0 != want4 {
			differ++
		}
	}
	t.Logf("16 combinations: the two methods differ on %d, those holding an opposing pair together", differ)
}
