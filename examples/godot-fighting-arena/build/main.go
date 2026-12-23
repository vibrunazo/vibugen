// The arena's build, written for vibugen: compiles Bola (chars/bola-v1.1) with vibugen's common states into this
// Godot project, as the backend's world tests do (compiler/backend-godot, bolaWorldFixture and compile), and writes
// beside it what the arena's scene needs that the backend does not write yet: each animation element's sprite, offset,
// flips and blending (data/frames.json), its own sounds (sounds/), its display name (data/display_name.txt), the
// stage's numbers (stage.json) and what this build left out (left_out.txt).
//
// The vibugen program refuses Bola as a whole while any of its units has no form yet. A playable build cannot wait for
// that, so this one leaves units out, as the world tests do: the units of compiler/backend-godot/testdata/bola-skips.txt
// every MakeDust (an explod no hit depends on and no trigger can find: it has no id, so NumExplod passes it by),
// and the common states' RemapPal and FallEnvShake (the screen's shake as a player lands; stopping on it, no round
// would end by KO) are left out with no stop; any other refused unit is left out and its state named in
// Options.LeftOutStates, so that entering it halts the world by name. A refused unit in a negative state (one that runs
// every tick) cannot halt on entry: it is left out and listed, and the build says so. The changes into the supers of Bola's
// throw (throwSupers) are left out too: two buttons in the hold would halt the round.
//
//	go -C build run .    (from examples/godot-fighting-arena, with CGO_ENABLED=0 and GOEXPERIMENT=arenas; see build.sh)
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	godot "vibugen/compiler/backend-godot"
	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
	"vibugen/compiler/stage"
)

const (
	repo    = "../../.." // go -C build run . runs in this folder
	project = ".."
)

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func abs(p string) string {
	a, err := filepath.Abs(filepath.Join(repo, p))
	if err != nil {
		panic(err)
	}
	return a
}

func build() error {
	def, cleanup, err := fixture()
	if err != nil {
		return err
	}
	defer cleanup()
	engine := abs("compiler/cns/testdata/driver/engine")
	eng, err := cns.ReadEngine(engine, abs("oracle/config/config.ini"), filepath.Join(engine, "release.sha256"),
		[]string{"data/system.zss"}, abs("compiler/cns/testdata/stcommon/common1.cns"))
	if err != nil {
		return err
	}
	r, err := cns.Compile(def, eng, false)
	if err != nil {
		return err
	}
	if r.Failed() {
		return fmt.Errorf("the compile's checks failed")
	}
	var ch ir.Character
	if err := json.Unmarshal(r.IR, &ch); err != nil {
		return err
	}
	out, leftOutLines, notes, err := emit(&ch)
	if err != nil {
		return err
	}
	a, err := cns.DecodeAssets(def, eng)
	if err != nil {
		return err
	}
	baked, err := godot.EmitAssets(a, "bola")
	if baked == nil {
		return err
	}
	for _, r := range baked.Refusals {
		leftOutLines = append(leftOutLines, "asset, not baked: "+r)
	}
	for what, n := range baked.Stops {
		leftOutLines = append(leftOutLines, fmt.Sprintf("asset, a stop when drawn: %d %s", n, what))
	}
	for p, b := range baked.Files {
		out.Files[p] = b
	}
	frames, n := framesJSON(a.Anims)
	out.Files["chars/bola/data/frames.json"] = frames
	if err := addSounds(out.Files, a.Sounds); err != nil {
		return err
	}
	name, err := displayName(def)
	if err != nil {
		return err
	}
	out.Files["chars/bola/data/display_name.txt"] = []byte(name)
	if want := elementCount(baked.Files["chars/bola/data/animations.tres"]); want != n {
		return fmt.Errorf("frames.json has %d elements, animations.tres %d: they must agree", n, want)
	}
	st, err := stage.Load(abs("tests/synthetic-fixtures/vgbolagold/stage.def"), 320)
	if err != nil {
		return err
	}
	sj, err := st.JSON()
	if err != nil {
		return err
	}
	out.Files["arena/stage.json"] = sj
	out.Files["arena/left_out.txt"] = []byte(strings.Join(leftOutLines, "\n") + "\n")
	nj, err := json.MarshalIndent(notes, "", "\t")
	if err != nil {
		return err
	}
	out.Files["arena/notes.json"] = append(nj, '\n')
	if err := os.RemoveAll(filepath.Join(project, "chars")); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(project, "vibugen_runtime")); err != nil {
		return err
	}
	var paths []string
	for p := range out.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		dst := filepath.Join(project, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, out.Files[p], 0o644); err != nil {
			return err
		}
	}
	files, err := godot.CopyRuntime(abs("runtimes/godot/vibugen_runtime"), filepath.Join(project, "vibugen_runtime"))
	if err != nil {
		return err
	}
	fmt.Printf("arena: %d files of Bola (%d controllers plain, %d fallback, %d left out), %d animation elements, the runtime's %d files\n",
		len(paths), out.Plain, out.Fallback, len(out.Skipped), n, len(files))
	fmt.Println("arena: what this build leaves out is in arena/left_out.txt")
	return nil
}

// addSounds writes the character's own sounds as the .snd holds them, one WAV each, and beside them the list the
// arena's sounds.gd reads, in the shape of the common sounds' (effects/sounds/sounds.json), with what each must decode
// to, for the smoke test.
func addSounds(files map[string][]byte, sounds []cns.AssetSound) error {
	type entry struct {
		Group   int32  `json:"group"`
		Number  int32  `json:"number"`
		File    string `json:"file"`
		Rate    int    `json:"rate"`
		Samples int    `json:"samples"`
	}
	list := map[string]entry{}
	for _, s := range sounds {
		name := fmt.Sprintf("%d_%d", s.Group, s.Number)
		list[name] = entry{s.Group, s.Number, name + ".wav", s.Rate, s.Samples}
		files["chars/bola/sounds/"+name+".wav"] = s.Wav
	}
	b, err := json.MarshalIndent(map[string]any{"sounds": list}, "", "\t")
	if err != nil {
		return err
	}
	files["chars/bola/sounds/sounds.json"] = append(b, '\n')
	return nil
}

// displayName reads the name the .def gives for the screen, which no trigger reads and the IR leaves out.
func displayName(def string) (string, error) {
	b, err := os.ReadFile(def)
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.SplitN(l, ";", 2)[0], "=")
		if ok && strings.EqualFold(strings.TrimSpace(k), "displayname") {
			return strings.Trim(strings.TrimSpace(v), `"`), nil
		}
	}
	return "", fmt.Errorf("%s: no displayname", filepath.Base(def))
}

// fixture copies Bola into a temporary folder with vibugen's common states beside it as common1.cns, the name its
// .def's stcommon gives.
func fixture() (string, func(), error) {
	dir, err := os.MkdirTemp("", "vibugen-arena-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	src := abs("chars/bola-v1.1")
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
	if err == nil {
		var b []byte
		if b, err = os.ReadFile(abs("common/vibugen-common.cns")); err == nil {
			err = os.WriteFile(filepath.Join(dir, "common1.cns"), b, 0o644)
		}
	}
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return filepath.Join(dir, "bola.def"), cleanup, nil
}

// throwSupers are the states -1's changes of state go to from a hold, with two buttons and 1000 power, that would halt on
// entry (SuperPause and more, not ported). holdStates are the ones they leave from, whose notes say so.
var throwSupers = map[int32]string{814: "x and y", 815: "a and b"}
var holdStates = []string{"810", "811", "812"}

// leaveOutSupers leaves out the changes of state into throwSupers.
func leaveOutSupers(ch *ir.Character, opts *godot.Options, notes map[string][]string) ([]string, error) {
	var lines []string
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			if st.No != -1 || c.Type != "ChangeState" {
				continue
			}
			for _, s := range c.Source {
				no, err := strconv.Atoi(strings.TrimSpace(string(s.Text)))
				buttons, ok := throwSupers[int32(no)]
				if err != nil || !ok || !strings.EqualFold(s.Key, "value") {
					continue
				}
				unit := fmt.Sprintf("%s:%d", path.Base(filepath.ToSlash(c.File)), c.Line)
				opts.Skip[unit] = fmt.Sprintf("the throw's super, state %d, would halt the round", no)
				lines = append(lines, fmt.Sprintf("left out, no stop: %s the change to state %d, the throw's super", unit, no))
				for _, k := range holdStates {
					notes[k] = append(notes[k], fmt.Sprintf("its super (%s with 1000 power, state %d)", buttons, no))
				}
			}
		}
	}
	if len(lines) != len(throwSupers) {
		return nil, fmt.Errorf("%d changes into the throw's supers found, not %d", len(lines), len(throwSupers))
	}
	return lines, nil
}

// emit writes Bola's states, leaving out what has no form yet (see the top of this file), and gives the lines of
// left_out.txt and, by state, what was left out of it with no stop (notes.json, which the scene shows on entry).
func emit(ch *ir.Character) (*godot.Output, []string, map[string][]string, error) {
	notes := map[string][]string{}
	listed, err := skipList()
	if err != nil {
		return nil, nil, nil, err
	}
	stateOf := map[string]int32{}
	typeOf := map[string]string{}
	for _, st := range ch.States {
		src := path.Base(filepath.ToSlash(st.File))
		stateOf[fmt.Sprintf("%s:%d the Statedef", src, st.Line)] = st.No
		for _, c := range st.Controllers {
			u := fmt.Sprintf("%s:%d", path.Base(filepath.ToSlash(c.File)), c.Line)
			stateOf[u], typeOf[u] = st.No, c.Type
		}
	}
	opts := godot.Options{FileName: func(p string) string { return path.Base(filepath.ToSlash(p)) },
		Skip: map[string]string{}, LeftOutStates: map[int32]string{}}
	lines, err := leaveOutSupers(ch, &opts, notes)
	if err != nil {
		return nil, nil, nil, err
	}
	for round := 0; ; round++ {
		out, err := godot.Emit(ch, "bola", opts)
		if err == nil {
			sort.Strings(lines)
			return out, lines, notes, nil
		}
		if round == 20 || len(out.Refusals) == 0 {
			return nil, nil, nil, fmt.Errorf("%v: %v", err, out.Refusals)
		}
		added := 0
		for _, ref := range out.Refusals {
			unit, why := unitOf(ref)
			if unit == "" {
				continue
			}
			st, known := stateOf[unit]
			if _, done := opts.Skip[unit]; done {
				// a Statedef whose unported parameters are left out still refuses another: all its parameters are
				// left out (the key without " the Statedef"), and the state halts on entry
				whole, isDef := strings.CutSuffix(unit, " the Statedef")
				if _, wholeDone := opts.Skip[whole]; !isDef || wholeDone || st < 0 {
					continue
				}
				opts.Skip[whole] = why
				if _, ok := opts.LeftOutStates[st]; !ok {
					opts.LeftOutStates[st] = fmt.Sprintf("%s: %s", unit, why)
				}
				lines = append(lines, fmt.Sprintf("state %d halts on entry: %s %s", st, unit, why))
				added++
				continue
			}
			switch {
			case listed[unit]:
				opts.Skip[unit] = "measured to change nothing compared (bola-skips.txt): " + why
				lines = append(lines, fmt.Sprintf("left out, no stop (bola-skips.txt): %s %s", unit, why))
				if known {
					k := strconv.Itoa(int(st))
					notes[k] = append(notes[k], fmt.Sprintf("%s %s: left out", unit, why))
				}
			case known && typeOf[unit] == "MakeDust", st == 5900 && typeOf[unit] == "RemapPal",
				(st == 5100 || st == 5110) && typeOf[unit] == "FallEnvShake":
				opts.Skip[unit] = "not ported: " + why
				lines = append(lines, fmt.Sprintf("left out, no stop: %s %s", unit, why))
			case known && st >= 0:
				opts.Skip[unit] = why
				if whole, isDef := strings.CutSuffix(unit, " the Statedef"); isDef {
					opts.Skip[whole] = why // the state halts on entry: none of its Statedef's parameters is needed
				}
				if _, ok := opts.LeftOutStates[st]; !ok {
					opts.LeftOutStates[st] = fmt.Sprintf("%s: %s", unit, why)
				}
				lines = append(lines, fmt.Sprintf("state %d halts on entry: %s %s", st, unit, why))
			case known:
				opts.Skip[unit] = why
				lines = append(lines, fmt.Sprintf("LEFT OUT in negative state %d, no stop possible: %s %s", st, unit, why))
			default:
				return nil, nil, nil, fmt.Errorf("a refusal this build cannot place in a state: %s", ref)
			}
			added++
		}
		if added == 0 {
			return nil, nil, nil, fmt.Errorf("%v: %v", err, out.Refusals)
		}
	}
}

// unitOf splits a refusal, "<file>:<line>[ the Statedef] ...: <why>", into its unit and its reason.
func unitOf(ref string) (string, string) {
	f := strings.SplitN(ref, " ", 2)
	if len(f) < 2 || !strings.Contains(f[0], ":") {
		return "", ""
	}
	unit, rest := f[0], f[1]
	if strings.HasPrefix(rest, "the Statedef") {
		unit += " the Statedef"
	}
	if i := strings.Index(rest, ": "); i >= 0 {
		rest = rest[i+2:]
	}
	return unit, rest
}

func skipList() (map[string]bool, error) {
	f, err := os.Open(abs("compiler/backend-godot/testdata/bola-skips.txt"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		out[strings.SplitN(l, "\t", 2)[0]] = true
	}
	return out, sc.Err()
}

// framesJSON writes each animation element's sprite and how it is drawn, in the order EmitAnimations writes the
// elements' times (an entity's cur_frame indexes both): [group, number, xoffset, yoffset, hflip, vflip, trans, src,
// dst] each, flat. Gives the number of elements.
func framesJSON(anims []cns.AssetAnim) ([]byte, int) {
	var flat []int
	n := 0
	for _, an := range anims {
		for _, f := range an.Frames {
			h, v := 0, 0
			if f.Hscale < 0 {
				h = 1
			}
			if f.Vscale < 0 {
				v = 1
			}
			flat = append(flat, int(f.Group), int(f.Number), int(f.Xoffset), int(f.Yoffset), h, v,
				int(f.TransType), int(f.SrcAlpha), int(f.DstAlpha))
			n++
		}
	}
	s := make([]string, len(flat))
	for i, x := range flat {
		s[i] = strconv.Itoa(x)
	}
	return []byte(`{"stride": 9, "frames": [` + strings.Join(s, ",") + "]}\n"), n
}

// elementCount reads how many element times animations.tres holds.
func elementCount(tres []byte) int {
	for _, l := range strings.Split(string(tres), "\n") {
		if v, ok := strings.CutPrefix(l, "times = PackedInt32Array("); ok {
			v = strings.TrimSuffix(v, ")")
			if v == "" {
				return 0
			}
			return strings.Count(v, ",") + 1
		}
	}
	return -1
}
