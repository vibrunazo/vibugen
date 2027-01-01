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
	"vibugen/compiler/stage"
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
	for _, renderer := range []string{"gl_compatibility", "forward_plus"} {
		t.Run(renderer, func(t *testing.T) {
			files := map[string][]byte{}
			for p, b := range baked {
				files[p] = b
			}
			dir, kitPy := captureProject(t, renderer, files, "golden")
			shots := filepath.Join(work, renderer)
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
			captureShots(t, kitPy, dir, "golden", outs)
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

// captureProject writes a project of these files, the runtime, harness/<scene>.gd and .tscn and the kit, in a window of 1280x720 drawn by a
// renderer, and imports it. It gives its folder and the kit's script in it. A capture of an empty scene comes first: where it cannot run
// (no display, no GPU renderer), the test is not run rather than failed, so that a swap or a sweep on such a machine reports what only it
// can catch as not judged (the line below names the kit, which those runs read as the harness failing).
func captureProject(t *testing.T, renderer string, files map[string][]byte, scene string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	files["project.godot"] = []byte(fmt.Sprintf("config_version=5\n\n[display]\n\n"+
		"window/size/viewport_width=1280\nwindow/size/viewport_height=720\nwindow/stretch/mode=\"disabled\"\n\n"+
		"[rendering]\n\nrenderer/rendering_method=%q\nrenderer/rendering_method.mobile=%q\n", renderer, renderer))
	withRuntime(t, files)
	for _, name := range []string{scene + ".gd", scene + ".tscn"} {
		files["harness/"+name] = readFile(t, filepath.Join(harnessSrc, name))
	}
	files["godot_kit.toml"] = readFile(t, kitConfig)
	files["empty.tscn"] = []byte("[gd_scene format=3]\n\n[node name=\"Empty\" type=\"Node2D\"]\n")
	addFolder(t, files, filepath.Join("..", "..", "runtimes", "godot", "addons", "godot_kit"), "addons/godot_kit")
	for p, b := range files {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
	}
	kitPy := filepath.Join(dir, "addons", "godot_kit", "kit.py")
	if out, err := exec.Command(python(t), kitPy, "import", "--project", dir).CombinedOutput(); err != nil {
		t.Fatalf("kit.py import: %v\n%s", err, tail(string(out), 20))
	}
	if out, err := exec.Command(python(t), kitPy, "capture", "scene", "empty.tscn", "--project", dir, "--scene-camera",
		"--at", "0.1", "--full-res", "--output", filepath.Join(t.TempDir(), "empty.png")).CombinedOutput(); err != nil {
		skipOrFail(t, "the kit did not run a capture of an empty scene (it needs a display and a GPU renderer): "+
			tail(string(out), 5))
	}
	return dir, kitPy
}

// captureShots takes every shot of a scene in one launch of the kit's capture: the scene shows shot k on its frames goldenBase +
// goldenEvery * k on, and each is taken in the middle of its window, so a frame of difference between the scene's count and the
// capturer's cannot take the wrong one. The log must name the frame each shot was asked for.
func captureShots(t *testing.T, kitPy, dir, scene string, outs []string) {
	t.Helper()
	args := []string{kitPy, "capture", "scene", "harness/" + scene + ".tscn", "--project", dir, "--scene-camera", "--full-res"}
	var frames []string
	for k := range outs {
		f := goldenBase + goldenEvery*k + goldenEvery/2
		frames = append(frames, strconv.Itoa(f))
		args = append(args, "--at", strconv.FormatFloat((float64(f)-0.5)/60, 'f', 6, 64), "--output", outs[k])
	}
	start := time.Now()
	out, err := exec.Command(python(t), args...).CombinedOutput()
	if err != nil {
		t.Fatalf("kit.py capture of %d shots: %v\n%s", len(outs), err, tail(string(out), 20))
	}
	t.Logf("%d shots in one launch: %.1f s", len(outs), time.Since(start).Seconds())
	var got []string
	for _, m := range shotLine.FindAllStringSubmatch(string(out), -1) {
		got = append(got, m[1])
	}
	if strings.Join(got, ",") != strings.Join(frames, ",") {
		t.Fatalf("the shots' frames %v, not the frames asked for %v", got, frames)
	}
}

var shotLine = regexp.MustCompile(`Screenshot captured at [0-9.]+ s \(frame (\d+)\)`)

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// addFolder puts a folder's files into a project, under a folder of it.
func addFolder(t *testing.T, files map[string][]byte, src, under string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		files[under+"/"+filepath.ToSlash(rel)] = readFile(t, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestTurnedImage: probe 95 (oracle/probes/p95-turned.md), what a game shows of a picture turned, sized, blended and covered by an EnvColor.
// vgangle's fight is run by the runtime and the middle of each of its ten cases drawn by the arena's own view and by the platformer
// level's (harness/turned.gd), captured at 1280x720. p95-check.py works out each picture from IKEMEN GO's source, and holds its committed
// shots to that first and then these: no pixel apart, along the edges of a turned picture none outside its neighbours', and what the
// stage has of its own, the arena's line or the level's wall, there but under an EnvColor.
func TestTurnedImage(t *testing.T) {
	needGodot(t)
	if err := exec.Command(python(t), "-c", "import numpy, PIL").Run(); err != nil {
		skipOrFail(t, "the comparison needs Python's numpy and Pillow: "+err.Error())
	}
	root := filepath.Join("..", "..")
	probe := filepath.Join(root, "oracle", "probes", "p95")
	def := withCommon(t, "vgangle", "vgangle.def")
	assets := filepath.Join(t.TempDir(), "assets")
	eng := testEngine(t)
	cns.WriteAssets(def, assets, eng)
	compare := func(what, dir string, options ...string) {
		args := append([]string{filepath.Join(root, "oracle", "probes", "p95-check.py"), assets, filepath.Join(probe, "p95.trace"), dir}, options...)
		out, err := exec.Command(python(t), args...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "10 cases, 0 wrong") {
			t.Errorf("%s: %v\n%s", what, err, out)
		}
	}
	compare("IKEMEN GO's shots", probe)

	ch := compileAll(t, "vgangle", "vgangle")["vgangle"]
	code, err := Emit(ch.ch, "vgangle", Options{Skip: ch.skip})
	if err != nil {
		t.Fatalf("%v: %v", err, code.Refusals)
	}
	a, err := cns.DecodeAssets(def, eng)
	if err != nil {
		t.Fatal(err)
	}
	baked, err := EmitAssets(a, "vgangle")
	if err != nil {
		t.Fatal(err)
	}
	for _, renderer := range []string{"gl_compatibility", "forward_plus"} {
		t.Run(renderer, func(t *testing.T) {
			files := map[string][]byte{"chars/vgangle/data/frames.json": framesOf(a.Anims)}
			for _, from := range []map[string][]byte{code.Files, baked.Files} {
				for p, b := range from {
					files[p] = b
				}
			}
			arena := filepath.Join(root, "examples", "godot-fighting-arena")
			addFolder(t, files, filepath.Join(arena, "effects"), "effects")
			for p, src := range map[string]string{"arena/view.gd": arena, "arena/sparks.gd": arena, "level/level_view.gd": "", "level/level_environment.gd": "",
				"level/bodies/outline.gd": ""} {
				if src == "" {
					src = filepath.Join(root, "spikes", "platformer")
				}
				files[p] = readFile(t, filepath.Join(src, filepath.FromSlash(p)))
			}
			st, err := stage.Load(filepath.Join(filepath.Dir(def), "stage.def"), 320)
			if err != nil {
				t.Fatal(err)
			}
			data, err := st.JSON()
			if err != nil {
				t.Fatal(err)
			}
			var ticks, outs []string
			shots := t.TempDir()
			for tick := 160; tick <= 340; tick += 20 {
				ticks = append(ticks, strconv.Itoa(tick))
			}
			for _, view := range []string{"arena", "level"} {
				for _, tick := range ticks {
					outs = append(outs, filepath.Join(shots, view+"-"+tick+".png"))
				}
			}
			files["golden/turned.json"] = []byte(fmt.Sprintf(`{"base": %d, "every": %d, "ticks": [%s], "stage": %s}`, goldenBase, goldenEvery,
				strings.Join(ticks, ","), data))
			dir, kitPy := captureProject(t, renderer, files, "turned")
			captureShots(t, kitPy, dir, "turned", outs)
			compare("the arena's view", shots, "arena-{N}.png", "--ours", "40,72,56", "line")
			compare("the level's view", shots, "level-{N}.png", "--ours", "40,72,56", "body")
		})
	}
}

// framesOf is the elements' pictures as the arena's build writes them for its view (build/main.go's framesJSON).
func framesOf(anims []cns.AssetAnim) []byte {
	flag := map[bool]int{true: 1}
	var flat []string
	for _, a := range anims {
		for _, f := range a.Frames {
			for _, x := range []int{int(f.Group), int(f.Number), int(f.Xoffset), int(f.Yoffset), flag[f.Hscale < 0], flag[f.Vscale < 0],
				int(f.TransType), int(f.SrcAlpha), int(f.DstAlpha)} {
				flat = append(flat, strconv.Itoa(x))
			}
		}
	}
	return []byte(`{"stride": 9, "frames": [` + strings.Join(flat, ",") + "]}")
}
