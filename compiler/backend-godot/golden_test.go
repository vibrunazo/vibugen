//go:build go1.22

package godot

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/cns"
)

// goldenTicks are probe 32's (oracle/probes/p32-golden.md): one in the middle of each of the golden state's ten
// elements, and 150, the first tick of the second.
const goldenTicks = "145,150,155,165,175,185,195,205,215,225,235"

// TestGoldenImage: probe 32's golden image. The prediction (p32-predict.py) is compared with IKEMEN GO's committed
// shots first, and must hold within the tolerance. Then vggold's sprites and palettes are baked (EmitAssets), each tick of the
// committed stock trace is drawn by harness/golden.gd with the runtime's blending and shaders from the prediction's
// draw list (p32-predict.py), captured through the kit at 1280x720, and compared with IKEMEN GO's committed shots in
// the fight area (p32-check.py), each renderer against its own measured bar: Compatibility, the page's tolerance (0
// for the fill and opaque pixels, 1 a channel for blended ones); Forward+, exact. IKEMEN GO's shot is the reference
// for both. Needs a display and
// a GPU renderer (the kit's capture).
func TestGoldenImage(t *testing.T) {
	needGodot(t)
	if err := exec.Command(python(t), "-c", "import numpy, PIL").Run(); err != nil {
		skipOrFail(t, "the prediction and the comparison need Python's numpy and Pillow: "+err.Error())
	}
	probes := filepath.Join("..", "..", "oracle", "probes")
	eng := testEngine(t)
	def := filepath.Join("..", "..", "tests", "synthetic-fixtures", "vggold", "vggold.def")
	a, err := cns.DecodeAssets(def, eng)
	if err != nil {
		t.Fatal(err)
	}
	baked, err := EmitAssets(a, "vggold")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	assets, pred := filepath.Join(work, "assets"), filepath.Join(work, "prediction")
	cns.WriteAssets(def, assets, eng)
	if out, err := exec.Command(python(t), filepath.Join(probes, "p32-predict.py"), assets,
		filepath.Join(probes, "p32", "p32.trace"), goldenTicks, pred).CombinedOutput(); err != nil {
		t.Fatalf("p32-predict.py: %v\n%s", err, out)
	}
	// the prediction against IKEMEN GO's shots: what was read of IKEMEN GO, placement and blending, still holds
	if out, err := exec.Command(python(t), filepath.Join(probes, "p32-check.py"), pred, "predict-{N}.png",
		filepath.Join(probes, "p32"), "gold-{N}.png", pred, goldenTicks).CombinedOutput(); err != nil {
		t.Fatalf("the prediction against IKEMEN GO's shots: %v\n%s", err, out)
	}
	kit := filepath.Join("..", "..", "runtimes", "godot", "addons", "godot_kit")
	for _, renderer := range []string{"gl_compatibility", "forward_plus"} {
		t.Run(renderer, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string][]byte{"project.godot": []byte(fmt.Sprintf("config_version=5\n\n[display]\n\n"+
				"window/size/viewport_width=1280\nwindow/size/viewport_height=720\nwindow/stretch/mode=\"disabled\"\n\n"+
				"[rendering]\n\nrenderer/rendering_method=%q\nrenderer/rendering_method.mobile=%q\n", renderer, renderer))}
			for p, b := range baked.Files {
				files[p] = b
			}
			withRuntime(t, files)
			for _, name := range []string{"golden.gd", "golden.tscn"} {
				b, err := os.ReadFile(filepath.Join(harnessSrc, name))
				if err != nil {
					t.Fatal(err)
				}
				files["harness/"+name] = b
			}
			b, err := os.ReadFile(kitConfig)
			if err != nil {
				t.Fatal(err)
			}
			files["godot_kit.toml"] = b
			filepath.WalkDir(kit, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					b, _ := os.ReadFile(p)
					rel, _ := filepath.Rel(kit, p)
					files["addons/godot_kit/"+filepath.ToSlash(rel)] = b
				}
				return nil
			})
			for p, b := range files {
				writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
			}
			kitPy := filepath.Join(dir, "addons", "godot_kit", "kit.py")
			if out, err := exec.Command(python(t), kitPy, "import", "--project", dir).CombinedOutput(); err != nil {
				t.Fatalf("kit.py import: %v\n%s", err, tail(string(out), 20))
			}
			shots := filepath.Join(work, renderer)
			// a capture of an empty scene first: where it cannot run (no display, no GPU renderer), the test is not
			// run rather than failed, so that a swap or a sweep on such a machine reports what only it can catch as
			// not judged (the line below names the kit, which those runs read as the harness failing)
			writeFile(t, filepath.Join(dir, "empty.tscn"), []byte("[gd_scene format=3]\n\n[node name=\"Empty\" type=\"Node2D\"]\n"))
			if out, err := exec.Command(python(t), kitPy, "capture", "scene", "empty.tscn", "--project", dir, "--scene-camera",
				"--at", "0.1", "--full-res", "--output", filepath.Join(work, renderer+"-empty.png")).CombinedOutput(); err != nil {
				skipOrFail(t, "the kit did not run a capture of an empty scene (it needs a display and a GPU renderer): "+
					tail(string(out), 5))
			}
			for _, n := range strings.Split(goldenTicks, ",") {
				draws, err := os.ReadFile(filepath.Join(pred, "draws-"+n+".json"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(dir, "golden", "draws.json"), draws)
				out, err := exec.Command(python(t), kitPy, "capture", "scene", "harness/golden.tscn", "--project", dir,
					"--scene-camera", "--at", "0.1", "--full-res", "--output",
					filepath.Join(shots, "godot-"+n+".png")).CombinedOutput()
				if err != nil {
					t.Fatalf("tick %s: kit.py capture: %v\n%s", n, err, tail(string(out), 20))
				}
			}
			args := []string{filepath.Join(probes, "p32-check.py"), filepath.Join(probes, "p32"), "gold-{N}.png", shots,
				"godot-{N}.png", pred, goldenTicks, "--diff", filepath.Join(shots, "diff")}
			if renderer == "forward_plus" {
				args = append(args, "--exact")
			}
			out, err := exec.Command(python(t), args...).CombinedOutput()
			t.Logf("%s against IKEMEN GO's shots:\n%s", renderer, out)
			if err != nil {
				t.Errorf("past %s's bar (difference images in %s)", renderer, filepath.Join(shots, "diff"))
			}
		})
	}
}
