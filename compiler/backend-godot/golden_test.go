//go:build go1.22

package godot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/cns"
)

// goldenProbe is one golden image: its character, the ticks of its committed stock trace and shots, its stage's
// fill, and the band of screen rows compared ("" for the whole fight area).
type goldenProbe struct {
	probe, def, char, ticks string
	fill                    [3]int
	rows                    string
}

// goldenBase and goldenEvery place the shots of one launch on golden.gd's frames (harness/golden.gd).
const goldenBase, goldenEvery = 20, 8

var goldenProbes = []goldenProbe{
	// probe 32 (oracle/probes/p32-golden.md): vggold's golden state, one tick in the middle of each of its ten
	// elements, and 150, the first tick of the second
	{"p32", filepath.Join("..", "..", "tests", "synthetic-fixtures", "vggold", "vggold.def"), "vggold",
		"145,150,155,165,175,185,195,205,215,225,235", [3]int{64, 96, 128}, ""},
	// probe 33 (oracle/probes/p33-bola-golden.md): Bola against Bola, its intro and its standing frames, in the band
	// that keeps the fight screen out
	{"p33", filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"), "bola",
		"155,165,175,185,195,320,327,334,341,348,355,362,369", [3]int{40, 72, 56}, "280-639"},
}

// TestGoldenImage: probes 32 and 33's golden images. For each, the prediction (p32-predict.py) is compared with IKEMEN
// GO's committed shots first, and must be exact. Then the characters' sprites and palettes are baked (EmitAssets)
// into one project, each tick of a committed stock trace is drawn by harness/golden.gd with the runtime's blending and
// shaders from the prediction's draw list, all the ticks of both probes captured at 1280x720 in one launch of the kit's
// capture for each renderer (each on the frame the log names), and compared with IKEMEN GO's committed shots
// (p32-check.py), each renderer against its own measured bar: Compatibility, the pages' tolerance (0 for the fill and
// opaque pixels, 1 a channel for blended ones); Forward+, exact. IKEMEN GO's shot is the reference for both. A shot in
// the middle and the last, each captured again alone, must be the same files byte for byte. Needs a display and a GPU renderer (the kit's
// capture), and Python's numpy and Pillow.
func TestGoldenImage(t *testing.T) {
	needGodot(t)
	if err := exec.Command(python(t), "-c", "import numpy, PIL").Run(); err != nil {
		skipOrFail(t, "the prediction and the comparison need Python's numpy and Pillow: "+err.Error())
	}
	probes := filepath.Join("..", "..", "oracle", "probes")
	eng := testEngine(t)
	work := t.TempDir()
	baked := map[string][]byte{}
	pred := map[string]string{}
	for _, g := range goldenProbes {
		a, err := cns.DecodeAssets(g.def, eng)
		if err != nil {
			t.Fatal(err)
		}
		out, err := EmitAssets(a, g.char)
		if err != nil {
			t.Fatal(err)
		}
		for p, b := range out.Files {
			baked[p] = b
		}
		assets := filepath.Join(work, g.probe+"-assets")
		pred[g.probe] = filepath.Join(work, g.probe+"-prediction")
		cns.WriteAssets(g.def, assets, eng)
		fill := fmt.Sprintf("%d,%d,%d", g.fill[0], g.fill[1], g.fill[2])
		if out, err := exec.Command(python(t), filepath.Join(probes, "p32-predict.py"), assets,
			filepath.Join(probes, g.probe, g.probe+".trace"), g.ticks, pred[g.probe], "--fill", fill).CombinedOutput(); err != nil {
			t.Fatalf("%s: p32-predict.py: %v\n%s", g.probe, err, out)
		}
		// the prediction against IKEMEN GO's shots: what was read of IKEMEN GO, placement, palettes and blending,
		// still holds
		if out, err := exec.Command(python(t), check(g, filepath.Join(probes, g.probe), "gold-{N}.png", pred[g.probe],
			"predict-{N}.png", pred[g.probe], "--exact")...).CombinedOutput(); err != nil {
			t.Fatalf("%s: the prediction against IKEMEN GO's shots: %v\n%s", g.probe, err, out)
		}
	}
	kit := filepath.Join("..", "..", "runtimes", "godot", "addons", "godot_kit")
	for _, renderer := range []string{"gl_compatibility", "forward_plus"} {
		t.Run(renderer, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string][]byte{"project.godot": []byte(fmt.Sprintf("config_version=5\n\n[display]\n\n"+
				"window/size/viewport_width=1280\nwindow/size/viewport_height=720\nwindow/stretch/mode=\"disabled\"\n\n"+
				"[rendering]\n\nrenderer/rendering_method=%q\nrenderer/rendering_method.mobile=%q\n", renderer, renderer))}
			for p, b := range baked {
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
			// Every tick of both probes in one launch of the kit's capture: golden.gd shows shot k on its frames
			// goldenBase + goldenEvery * k on, and each shot is taken in the middle of its window, so a frame of
			// difference between the scene's count and the capturer's cannot take the wrong tick. The log must name
			// the frame each shot was asked for.
			var specs []map[string]interface{}
			var outs []string
			for _, g := range goldenProbes {
				for _, n := range strings.Split(g.ticks, ",") {
					b, err := os.ReadFile(filepath.Join(pred[g.probe], "draws-"+n+".json"))
					if err != nil {
						t.Fatal(err)
					}
					var spec map[string]interface{}
					if err := json.Unmarshal(b, &spec); err != nil {
						t.Fatal(err)
					}
					spec["set"] = "res://chars/" + g.char + "/data/sprites.tres"
					spec["fill"] = g.fill
					specs = append(specs, spec)
					outs = append(outs, filepath.Join(shots, g.probe+"-godot-"+n+".png"))
				}
			}
			writeShots := func(s []map[string]interface{}) {
				b, err := json.Marshal(map[string]interface{}{"base": goldenBase, "every": goldenEvery, "shots": s})
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(dir, "golden", "shots.json"), b)
			}
			writeShots(specs)
			args := []string{kitPy, "capture", "scene", "harness/golden.tscn", "--project", dir, "--scene-camera",
				"--full-res"}
			var frames []string
			for k := range specs {
				f := goldenBase + goldenEvery*k + goldenEvery/2
				frames = append(frames, strconv.Itoa(f))
				args = append(args, "--at", strconv.FormatFloat((float64(f)-0.5)/60, 'f', 6, 64), "--output", outs[k])
			}
			start := time.Now()
			out, err := exec.Command(python(t), args...).CombinedOutput()
			if err != nil {
				t.Fatalf("kit.py capture of %d shots: %v\n%s", len(specs), err, tail(string(out), 20))
			}
			t.Logf("%d shots in one launch: %.1f s", len(specs), time.Since(start).Seconds())
			var got []string
			shotLine := regexp.MustCompile(`Screenshot captured at [0-9.]+ s \(frame (\d+)\)`)
			for _, m := range shotLine.FindAllStringSubmatch(string(out), -1) {
				got = append(got, m[1])
			}
			if strings.Join(got, ",") != strings.Join(frames, ",") {
				t.Fatalf("the shots' frames %v, not the frames asked for %v", got, frames)
			}
			// the cross-checks: a shot in the middle (12, the second of probe 33's) and the last, each captured again
			// alone, must be the same files: the last proves the end of the sequence, the middle one a switch skipped
			// or repeated midway that the end resynchronises, which IKEMEN GO's comparison would miss where two
			// neighbouring ticks draw the same pixels
			for _, k := range []int{len(specs) / 2, len(specs) - 1} {
				writeShots(specs[k : k+1])
				single := filepath.Join(shots, fmt.Sprintf("single-%d.png", k))
				if out, err := exec.Command(python(t), kitPy, "capture", "scene", "harness/golden.tscn", "--project", dir,
					"--scene-camera", "--at", "0.1", "--full-res", "--output", single).CombinedOutput(); err != nil {
					t.Fatalf("kit.py capture of shot %d alone: %v\n%s", k, err, tail(string(out), 20))
				}
				a, err1 := os.ReadFile(single)
				b, err2 := os.ReadFile(outs[k])
				if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
					t.Fatalf("shot %d alone differs from the same shot among %d (%v, %v)", k, len(specs), err1, err2)
				}
			}
			for _, g := range goldenProbes {
				extra := []string{"--diff", filepath.Join(shots, g.probe+"-diff")}
				if renderer == "forward_plus" {
					extra = append(extra, "--exact")
				}
				out, err := exec.Command(python(t), check(g, filepath.Join(probes, g.probe), "gold-{N}.png", shots,
					g.probe+"-godot-{N}.png", pred[g.probe], extra...)...).CombinedOutput()
				t.Logf("%s, %s against IKEMEN GO's shots:\n%s", g.probe, renderer, out)
				if err != nil {
					t.Errorf("%s: past %s's bar (difference images in %s)", g.probe, renderer, filepath.Join(shots, g.probe+"-diff"))
				}
			}
		})
	}
}

// check is p32-check.py's command line for a probe: expected, got and regions, its ticks and its band.
func check(g goldenProbe, expDir, expName, gotDir, gotName, regions string, extra ...string) []string {
	args := []string{filepath.Join("..", "..", "oracle", "probes", "p32-check.py"), expDir, expName, gotDir, gotName,
		regions, g.ticks}
	if g.rows != "" {
		args = append(args, "--rows", g.rows)
	}
	return append(args, extra...)
}
