//go:build go1.22

package godot

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/cns"
)

// testEngine is the engine folder the backend's tests compile with (compile), for the asset decode.
func testEngine(t *testing.T) *cns.Engine {
	t.Helper()
	eng, err := engineForAssets()
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func engineForAssets() (*cns.Engine, error) {
	abs := func(p string) string {
		a, err := filepath.Abs(p)
		if err != nil {
			panic(err)
		}
		return a
	}
	cnsData := filepath.Join("..", "cns", "testdata")
	return cns.ReadEngine(abs(filepath.Join(cnsData, "driver", "engine")),
		abs(filepath.Join("..", "..", "oracle", "config", "config.ini")),
		abs(filepath.Join(cnsData, "driver", "engine", "release.sha256")), []string{"data/system.zss"},
		abs(filepath.Join(cnsData, "stcommon", "common1.cns")))
}

// assetsChild writes def's assets with the cut's -assets writer into out, in a child process of the tests, since
// the writer ends its process on an error (TestBakeBenchmarkChars).
func assetsChild(def, out string) int {
	eng, err := engineForAssets()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 3
	}
	cns.WriteAssets(def, out, eng)
	return 0
}

// bakeChars are the committed characters with sprites: the synthetic fixtures that have an SFF (v2, palettes 1,1 and
// 1,2 of 16 colours) and Bola (v1, PCX, 12 .act palettes).
func bakeChars(t *testing.T) []string {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "*", "*.def"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, d := range defs {
		if _, err := os.Stat(filepath.Join(filepath.Dir(d), "clean.sff")); err == nil && filepath.Base(d) != "stage.def" {
			out = append(out, d)
		}
	}
	if len(out) < 12 {
		t.Fatalf("%d fixtures with sprites, not the 12 or more expected", len(out))
	}
	return append(out, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"))
}

// tresArrays reads the packed arrays of a sprite set the baker wrote (name = PackedXArray(...)), as written.
func tresArrays(text string) map[string][]int {
	out := map[string][]int{}
	re := regexp.MustCompile(`(?m)^(\w+) = Packed(?:Int32|Byte)Array\(([^)]*)\)$`)
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		var v []int
		for _, f := range strings.Split(m[2], ",") {
			if f = strings.TrimSpace(f); f != "" {
				n, err := strconv.Atoi(f)
				if err != nil {
					panic(err)
				}
				v = append(v, n)
			}
		}
		out[m[1]] = v
	}
	return out
}

// decodedAssets is what the cut's -assets writer wrote: sprites.json and sprites.bin, palettes.json and
// palette_table.json.
type decodedAssets struct {
	sprites []struct {
		Group, Number int
		Size          [2]int
		Axis          [2]int
		PalIdx        int `json:"palidx"`
		Depth         int
		BinOffset     int `json:"bin_offset"`
		BinLen        int `json:"bin_len"`
	}
	bin      []byte
	palettes [][]uint32
	table    cns.PaletteTable
}

func readDecoded(t *testing.T, dir string) *decodedAssets {
	t.Helper()
	d := &decodedAssets{}
	for name, v := range map[string]interface{}{"sprites.json": &d.sprites, "palettes.json": &d.palettes,
		"palette_table.json": &d.table} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			t.Fatal(err)
		}
	}
	var err error
	if d.bin, err = os.ReadFile(filepath.Join(dir, "sprites.bin")); err != nil {
		t.Fatal(err)
	}
	return d
}

// roundTrip compares what the baker wrote for a character with what the cut decoded, and gives the differences.
func roundTrip(name string, files map[string][]byte, d *decodedAssets) []string {
	var bad []string
	errf := func(f string, a ...interface{}) { bad = append(bad, fmt.Sprintf(f, a...)) }
	base := "chars/" + name + "/"
	arr := tresArrays(string(files[base+"data/sprites.tres"]))
	if len(arr["groups"]) != len(d.sprites) {
		return []string{fmt.Sprintf("%d sprites in the set, %d decoded", len(arr["groups"]), len(d.sprites))}
	}
	atlases := map[int]*image.Gray{}
	atlas := func(i int) *image.Gray {
		if a, ok := atlases[i]; ok {
			return a
		}
		im, err := png.Decode(bytes.NewReader(files[fmt.Sprintf("%sassets/sprites/atlas_%d.png", base, i)]))
		g, ok := im.(*image.Gray)
		if err != nil || !ok {
			errf("atlas %d: not an 8-bit greyscale PNG (%v)", i, err)
		}
		atlases[i] = g
		return g
	}
	for i, s := range d.sprites {
		at := fmt.Sprintf("sprite %d,%d", s.Group, s.Number)
		if arr["groups"][i] != s.Group || arr["numbers"][i] != s.Number {
			errf("%s: the set has %d,%d in its place", at, arr["groups"][i], arr["numbers"][i])
			continue
		}
		if arr["axes"][2*i] != s.Axis[0] || arr["axes"][2*i+1] != s.Axis[1] || arr["palettes"][i] != s.PalIdx {
			errf("%s: axis or palette differs", at)
		}
		pix := d.bin[s.BinOffset : s.BinOffset+s.BinLen]
		w, h := s.Size[0], s.Size[1]
		kind := kindIndexed
		switch {
		case s.Depth > 8:
			kind = kindTrueColour
		case w == 0 || h == 0 || len(pix) == 0:
			kind = kindEmpty
		}
		if arr["kinds"][i] != kind {
			errf("%s: kind %d, not %d", at, arr["kinds"][i], kind)
			continue
		}
		r := arr["rects"][4*i : 4*i+4]
		if kind != kindIndexed {
			if arr["atlas_of"][i] != -1 {
				errf("%s: kind %d, yet in atlas %d", at, kind, arr["atlas_of"][i])
			}
			continue
		}
		g := atlas(arr["atlas_of"][i])
		if g == nil {
			continue
		}
		if r[2] != w || r[3] != h || r[0] < 1 || r[1] < 1 || r[0]+w+1 > g.Rect.Dx() || r[1]+h+1 > g.Rect.Dy() {
			errf("%s: rectangle %v for %dx%d in an atlas %v", at, r, w, h, g.Rect.Size())
			continue
		}
		differ := 0
		for y := -1; y <= h; y++ {
			for x := -1; x <= w; x++ {
				sx, sy := min(max(x, 0), w-1), min(max(y, 0), h-1)
				if g.Pix[(r[1]+y)*g.Stride+r[0]+x] != pix[sy*w+sx] {
					differ++
				}
			}
		}
		if differ > 0 {
			errf("%s: %d of its pixels and gutter differ", at, differ)
		}
	}
	if len(arr["palette_lengths"]) != len(d.palettes) {
		errf("%d palettes in the set, %d decoded", len(arr["palette_lengths"]), len(d.palettes))
		return bad
	}
	if len(d.palettes) == 0 {
		if files[base+"assets/palette_bank.png"] != nil {
			errf("a palette bank for no palettes")
		}
		return bad
	}
	im, err := png.Decode(bytes.NewReader(files[base+"assets/palette_bank.png"]))
	if err != nil || im.Bounds().Dx() != 256 || im.Bounds().Dy() != len(d.palettes) {
		errf("the palette bank: %v, %v", err, im)
		return bad
	}
	for r, p := range d.palettes {
		if arr["palette_lengths"][r] != len(p) {
			errf("palette %d: length %d, not %d", r, arr["palette_lengths"][r], len(p))
		}
		differ := 0
		for x := 0; x < 256; x++ {
			var want uint32 // past the palette: transparent black
			if x < len(p) {
				want = p[x]
			}
			c := color.NRGBAModel.Convert(im.At(x, r)).(color.NRGBA)
			if uint32(c.R)|uint32(c.G)<<8|uint32(c.B)<<16|uint32(c.A)<<24 != want {
				differ++
			}
		}
		if differ > 0 {
			errf("palette %d: %d texels differ", r, differ)
		}
	}
	var table []int
	for _, e := range d.table.Table {
		table = append(table, e[0], e[1], e[2])
	}
	var exists []int
	for _, e := range d.table.Exists {
		n := 0
		if e {
			n = 1
		}
		exists = append(exists, n)
	}
	for _, c := range []struct {
		name string
		want []int
	}{{"palette_table", table}, {"palette_exists", exists}} {
		if fmt.Sprint(arr[c.name]) != fmt.Sprint(c.want) {
			errf("%s differs", c.name)
		}
	}
	return bad
}

// TestBakeRoundTrip: for each committed character with sprites, what the baker writes (EmitAssets, from
// cns.DecodeAssets) read back from its files, the rectangles parsed from its sprite set, against what the cut's
// -assets writer wrote: each sprite's pixels and gutter, kind, axis and palette, each palette's row in the bank, and
// the palette table. Then three planted errors, each of which it must report.
func TestBakeRoundTrip(t *testing.T) {
	eng := testEngine(t)
	chars, distinct := 0, map[string]int{} // the sprites' and palettes' bytes -> sprites
	for _, def := range bakeChars(t) {
		name := strings.ToLower(strings.TrimSuffix(filepath.Base(def), ".def"))
		a, err := cns.DecodeAssets(def, eng)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		chars++
		h := sha256.New()
		for _, s := range a.Sprites {
			fmt.Fprint(h, s.Group, s.Number, s.Size, s.Axis, s.Palette, s.Depth, len(s.Pix))
			h.Write(s.Pix)
		}
		fmt.Fprint(h, a.Palettes, a.Table)
		distinct[string(h.Sum(nil))] = len(a.Sprites)
		out, err := EmitAssets(a, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		dir := t.TempDir()
		cns.WriteAssets(def, dir, eng)
		d := readDecoded(t, dir)
		for _, b := range roundTrip(name, out.Files, d) {
			t.Errorf("%s: %s", name, b)
		}
		t.Logf("%s: %d sprites, %d palettes, atlases %v, stops %v", name, len(d.sprites), len(d.palettes), out.Atlases, out.Stops)
		if name != "bola" {
			continue
		}
		defer func() {
			var sizes []int
			for _, n := range distinct {
				sizes = append(sizes, n)
			}
			sort.Ints(sizes)
			t.Logf("%d characters compared; their sprites and palettes are %d distinct sets, of %v sprites", chars,
				len(distinct), sizes)
		}()
		base := "chars/bola/"
		plants := map[string]func(f map[string][]byte){
			"an atlas index +1": func(f map[string][]byte) {
				im, _ := png.Decode(bytes.NewReader(f[base+"assets/sprites/atlas_0.png"]))
				g := im.(*image.Gray)
				arr := tresArrays(string(f[base+"data/sprites.tres"]))
				for i, k := range arr["kinds"] {
					if k == kindIndexed && arr["atlas_of"][i] == 0 {
						g.Pix[arr["rects"][4*i+1]*g.Stride+arr["rects"][4*i]+2]++
						break
					}
				}
				var b bytes.Buffer
				png.Encode(&b, g)
				f[base+"assets/sprites/atlas_0.png"] = b.Bytes()
			},
			"a rectangle one pixel off": func(f map[string][]byte) {
				s := string(f[base+"data/sprites.tres"])
				m := regexp.MustCompile(`(?m)^rects = PackedInt32Array\((\d+), `).FindStringSubmatchIndex(s)
				n, _ := strconv.Atoi(s[m[2]:m[3]])
				f[base+"data/sprites.tres"] = []byte(s[:m[2]] + strconv.Itoa(n+1) + s[m[3]:])
			},
			"two palette rows swapped": func(f map[string][]byte) {
				p := append([][]uint32{}, a.Palettes...)
				p[2], p[3] = p[3], p[2]
				f[base+"assets/palette_bank.png"] = paletteBankPNG(p)
			},
		}
		for pn, plant := range plants {
			files := map[string][]byte{}
			for k, v := range out.Files {
				files[k] = v
			}
			plant(files)
			if len(roundTrip(name, files, d)) == 0 {
				t.Errorf("plant %q: not caught", pn)
			}
		}
	}
}

// TestBakeBenchmarkChars: the round trip of TestBakeRoundTrip over the benchmark characters beside the repository
// (MUGEN 1.1's and the community's: local use only, never committed, never named), which reports counts only, and
// fails on any difference. Each character's decode runs here; the -assets writer's, which ends its process on an error,
// runs in a child.
func TestBakeBenchmarkChars(t *testing.T) {
	var defs []string
	for _, pat := range []string{"../../../engines/mugen-1.1b1/mugen-1.1b1/chars/*/*.def",
		"../../../community-chars/*/*.def", "../../../community-chars/*/*/*.def"} {
		m, _ := filepath.Glob(filepath.FromSlash(pat))
		defs = append(defs, m...)
	}
	if len(defs) == 0 {
		skipOrFail(t, "no benchmark characters beside the repository")
	}
	eng := testEngine(t)
	var n struct {
		defs, noSprites, decodeFailed, writeFailed, chars, differs, v1, v2, refused int
		sprites, kinds                                                              [4]int
		atlases, mostAtlases, palettes, mostPalettes, oversize                      int
	}
	n.defs = len(defs)
	stops := map[string]int{}
	for i, def := range defs {
		var a *cns.Assets
		err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic: %v", r)
				}
			}()
			a, err = cns.DecodeAssets(def, eng)
			return err
		}()
		if err != nil {
			n.decodeFailed++
			t.Logf("character %d: the decode failed%s", i, map[bool]string{true: ": " + err.Error()}[os.Getenv("VG_NAME_FAILURES") != ""])
			continue
		}
		if len(a.Sprites) == 0 {
			n.noSprites++
			continue
		}
		out, err := EmitAssets(a, "c")
		if errors.Is(err, ErrRefused) { // baked whole; what it draws with is refused (unportedAnims)
			n.refused++
			err = nil
		}
		if err != nil {
			n.differs++
			t.Errorf("character %d: the baker: %v", i, err)
			continue
		}
		dir := t.TempDir()
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), "VG_ASSETS_CHILD="+def, "VG_ASSETS_OUT="+dir)
		if err := cmd.Run(); err != nil {
			n.writeFailed++
			continue
		}
		n.chars++
		if bad := roundTrip("c", out.Files, readDecoded(t, dir)); len(bad) > 0 {
			n.differs++
			t.Errorf("character %d: %d differences, the first: %s", i, len(bad), bad[0])
		}
		if a.SffVersion == 1 {
			n.v1++
		} else {
			n.v2++
		}
		for _, k := range tresArrays(string(out.Files["chars/c/data/sprites.tres"]))["kinds"] {
			n.kinds[k]++
		}
		n.atlases += len(out.Atlases)
		n.mostAtlases = max(n.mostAtlases, len(out.Atlases))
		for _, at := range out.Atlases {
			if at[0] > 2048 || at[1] > 2048 {
				n.oversize++
			}
		}
		n.palettes += len(a.Palettes)
		n.mostPalettes = max(n.mostPalettes, len(a.Palettes))
		for k, v := range out.Stops {
			stops[k] += v
		}
	}
	t.Logf(".def files %d: characters baked and compared %d (SFF v1 %d, v2 %d), no sprites %d, decode failed %d, "+
		"the -assets writer failed %d, differing %d; with an animation the runtime cannot draw (unportedAnims) %d",
		n.defs, n.chars, n.v1, n.v2, n.noSprites, n.decodeFailed, n.writeFailed, n.differs, n.refused)
	t.Logf("sprites: indexed %d, no pixels %d, true colour %d, own palette %d; atlases %d (at most %d for one, %d "+
		"oversize); palettes %d (at most %d for one); not baked: %v", n.kinds[0], n.kinds[1], n.kinds[2], n.kinds[3],
		n.atlases, n.mostAtlases, n.oversize, n.palettes, n.mostPalettes, stops)
}
