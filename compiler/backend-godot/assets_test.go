//go:build go1.22

package godot

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"image"
	"image/png"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// TestUIDText: vibugen's uid text for 300 path-hashed ids and the edge ids is Godot's own (ResourceUID.id_to_text), and
// Godot reads each text back to its id.
func TestUIDText(t *testing.T) {
	needGodot(t)
	ids := []int64{0, 1, 24, 25, 33, 34, 35, 34 * 34, 1<<63 - 1}
	for i := 0; i < 300; i++ {
		ids = append(ids, resUID(fmt.Sprintf("res://chars/c%d/assets/sprites/atlas_%d.png", i%7, i)))
	}
	var s strings.Builder
	s.WriteString("extends SceneTree\n\nconst CASES := [\n")
	for _, id := range ids {
		fmt.Fprintf(&s, "\t[%d, %q],\n", id, uidText(id))
	}
	s.WriteString(`]


func _initialize() -> void:
	var bad := 0
	for c: Array in CASES:
		if ResourceUID.id_to_text(c[0]) != c[1] or ResourceUID.text_to_id(c[1]) != c[0]:
			bad += 1
			print("differs: ", c[0], " ", c[1], " Godot's ", ResourceUID.id_to_text(c[0]))
	print("uids compared: ", CASES.size(), ", differing: ", bad)
	quit(1 if bad > 0 else 0)
`)
	dir, tag := kitProject(t, s.String())
	out, code := runGodot(t, dir, "probe.gd", 60*time.Second, tag)
	if code != 0 || !strings.Contains(out, fmt.Sprintf("uids compared: %d, differing: 0", len(ids))) {
		t.Fatalf("exit %d:\n%s", code, tail(out, 20))
	}
}

// importToy is two textures as the baker writes them, with their .import files: an index atlas holding the indices
// 0, 1, 127, 128, 254 and 255, and a palette bank whose rows hold a colour with alpha 0 and non-zero RGB beside
// opaque ones (what fix_alpha_border would overwrite) and a short palette. It gives the files and, by res:// path, the
// bytes Godot's image of each must hold: L8 for the atlas, RGBA8 for the bank.
func importToy() (map[string][]byte, map[string][]byte) {
	const w, h = 7, 5
	pix := make([]byte, w*h)
	for i := range pix {
		pix[i] = []byte{0, 1, 127, 128, 254, 255, 9}[i%7] + byte(i/7)%2
	}
	pals := [][]uint32{make([]uint32, 256), make([]uint32, 16), make([]uint32, 256)}
	for i := range pals[0] {
		pals[0][i] = 0xff000000 | uint32(i)<<16 | uint32(255-i)<<8 | uint32(i*7)
		pals[2][i] = uint32(i) << 24 // alpha 0 to 255, colour 0
	}
	pals[0][0], pals[0][5] = 0x00112233, 0x00ddeeff // hidden colours: alpha 0, RGB not 0
	for i := range pals[1] {
		pals[1][i] = 0xff102030 + uint32(i)
	}
	rgba := make([]byte, 256*4*len(pals))
	for y, p := range pals {
		for x, c := range p {
			copy(rgba[(y*256+x)*4:], []byte{byte(c), byte(c >> 8), byte(c >> 16), byte(c >> 24)})
		}
	}
	idx, bank := "res://chars/toy/assets/sprites/atlas_0.png", "res://chars/toy/assets/palette_bank.png"
	files := map[string][]byte{
		"project.godot":                 []byte("config_version=5\n"),
		"chars/toy/states/index.gd":     []byte("extends RefCounted\n"),
		"chars/toy/states/index.gd.uid": uidFile("res://chars/toy/states/index.gd"),
		resFile(idx):                    indexPNG(w, h, pix),
		resFile(idx) + ".import":        textureImport(idx),
		resFile(bank):                   paletteBankPNG(pals),
		resFile(bank) + ".import":       textureImport(bank),
	}
	return files, map[string][]byte{idx: pix, bank: rgba}
}

func resFile(res string) string { return strings.TrimPrefix(res, "res://") }

// importCheck writes files into a project the editor never scanned, imports it (kit.py import), and gives what differs
// from what was written outside .godot, then what a run reads back: each texture's image against want (its format and
// bytes, the hidden colours included) and each path's uid against the one vibugen gives it.
func importCheck(t *testing.T, files, want map[string][]byte, sets ...spriteSetWant) (changed, read []string) {
	t.Helper()
	needGodot(t)
	dir := t.TempDir()
	for p, b := range files {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
	}
	out, err := exec.Command(python(t), kitPy, "import", "--project", dir, "--config", kitConfig).CombinedOutput()
	if err != nil {
		t.Fatalf("kit.py import: %v\n%s", err, tail(string(out), 20))
	}
	after := map[string][]byte{}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, dir+string(filepath.Separator)))
		if d.IsDir() {
			if rel == ".godot" {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		after[rel] = b
		return nil
	})
	for p, b := range after {
		if w, ok := files[p]; !ok {
			changed = append(changed, "added "+p)
		} else if !bytes.Equal(w, b) {
			changed = append(changed, "rewritten "+p)
		}
	}
	for p := range files {
		if _, ok := after[p]; !ok {
			changed = append(changed, "removed "+p)
		}
	}
	sort.Strings(changed)

	var s strings.Builder
	s.WriteString("extends SceneTree\n\nconst WANT := [\n")
	var paths []string
	for p := range want {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		fmt.Fprintf(&s, "\t[%q, %d, %q],\n", p, resUID(p), hex.EncodeToString(want[p]))
	}
	s.WriteString("]\n\nconst SETS := [\n")
	for _, w := range sets {
		var fields, dups []string
		for _, name := range sortedKeys(w.arrays) {
			fields = append(fields, fmt.Sprintf("[%q, [%s]]", name, joinInts(w.arrays[name])))
		}
		for _, k := range sortedIntKeys(w.duplicates) {
			dups = append(dups, fmt.Sprintf("%d: [%s]", k, joinInts(w.duplicates[k])))
		}
		fmt.Fprintf(&s, "\t[%q, [%s], %d, [%s], {%s}, %d],\n", w.path, quoteAll(w.textures), w.sprites,
			strings.Join(fields, ", "), strings.Join(dups, ", "), w.sffVersion)
	}
	s.WriteString(`]


func _initialize() -> void:
	for w: Array in WANT:
		var tex: Texture2D = load(w[0])
		var im := tex.get_image()
		var data: PackedByteArray = w[2].hex_decode()
		var format := Image.FORMAT_L8 if data.size() == im.get_width() * im.get_height() else Image.FORMAT_RGBA8
		if im.get_format() != format:
			print("read: ", w[0], " format ", im.get_format(), ", not ", format)
		elif im.get_data() != data:
			var n := 0
			var px: PackedByteArray = im.get_data()
			for i in data.size():
				if px[i] != data[i]:
					n += 1
			print("read: ", w[0], " ", n, " of ", data.size(), " bytes differ")
		if ResourceLoader.get_resource_uid(w[0]) != w[1]:
			print("read: ", w[0], " uid ", ResourceLoader.get_resource_uid(w[0]), ", not ", w[1])
		elif not ResourceUID.has_id(w[1]) or ResourceUID.get_id_path(w[1]) != w[0]:
			print("read: ", w[0], " uid ", w[1], " does not lead back to it")
	for s: Array in SETS:
		var set: Resource = load(s[0])
		var texs: Array = []
		for a: Texture2D in set.atlases:
			texs.append(a.resource_path)
		texs.append(set.palette_bank.resource_path if set.palette_bank != null else "")
		if set.get_script().resource_path != "res://vibugen_runtime/rendering/sprite_set.gd":
			print("read: ", s[0], " script ", set.get_script().resource_path)
		elif texs != s[1] or set.groups.size() != s[2]:
			print("read: ", s[0], " textures ", texs, ", ", set.groups.size(), " sprites")
		for f: Array in s[3]:
			if Array(set.get(f[0])) != f[1]:
				print("read: ", s[0], " ", f[0], " differs")
		var dup: Dictionary = set.duplicates
		if dup.size() != s[4].size():
			print("read: ", s[0], " duplicates ", dup)
		for k: int in s[4]:
			if not dup.has(k) or Array(dup[k]) != s[4][k]:
				print("read: ", s[0], " duplicates of ", k, " differ")
		if set.sff_version != s[5]:
			print("read: ", s[0], " sff_version ", set.sff_version)
	print("readback done")
	quit()
`)
	writeFile(t, filepath.Join(dir, "readback.gd"), []byte(s.String()))
	out2, code := runGodot(t, dir, "readback.gd", 60*time.Second, "vg-import-check="+filepath.Base(dir))
	if code != 0 || !strings.Contains(out2, "readback done") {
		t.Fatalf("readback: exit %d:\n%s", code, tail(out2, 20))
	}
	for _, l := range strings.Split(out2, "\n") {
		if strings.HasPrefix(l, "read: ") {
			read = append(read, strings.TrimSpace(strings.TrimPrefix(l, "read: ")))
		}
	}
	return changed, read
}

func writeFile(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestTextureImport: an import of the baker's textures from a project with no .godot leaves every file as written,
// and the imported textures read back to the bytes written, hidden colours included, each under the uid vibugen gave
// it. Then three planted errors, each of which the check must report.
func TestTextureImport(t *testing.T) {
	files, want := importToy()
	bank := "chars/toy/assets/palette_bank.png.import"
	changed, read := importCheck(t, files, want)
	t.Logf("clean: changed %q, read %q", changed, read)
	for _, c := range changed {
		t.Errorf("the import changed what was written, or added to it: %s", c)
	}
	for _, r := range read {
		t.Errorf("read back: %s", r)
	}
	// planted: the script's uid file left out, which Godot then adds
	noUID := map[string][]byte{}
	for k, v := range files {
		if k != "chars/toy/states/index.gd.uid" {
			noUID[k] = v
		}
	}
	if changed, _ := importCheck(t, noUID, want); fmt.Sprint(changed) != "[added chars/toy/states/index.gd.uid]" {
		t.Errorf("a script's uid file left out: %q, not Godot's addition of it", changed)
	}
	for _, p := range []struct{ name, from, to string }{
		{"fix_alpha_border on", "process/fix_alpha_border=false\n", "process/fix_alpha_border=true\n"},
		{"fix_alpha_border left out", "process/fix_alpha_border=false\n", ""},
		{"a uid not the path's", "uid=\"uid://", "uid=\"uid://b"},
	} {
		t.Run("plant: "+p.name, func(t *testing.T) {
			planted := map[string][]byte{}
			for k, v := range files {
				planted[k] = v
			}
			planted[bank] = bytes.Replace(files[bank], []byte(p.from), []byte(p.to), 1)
			changed, read := importCheck(t, planted, want)
			t.Logf("changed %q, read %q", changed, read)
			if len(read) == 0 {
				t.Errorf("the readback did not see it")
			}
		})
	}
}

// spriteSetWant is what a sprite set the baker wrote must load as: its textures' paths (the atlases, then the bank),
// its sprite count, every packed array as the file holds it, its duplicates and its SFF version.
type spriteSetWant struct {
	path       string
	textures   []string
	sprites    int
	arrays     map[string][]int
	duplicates map[int][]int
	sffVersion int
}

// setWant is what the sprite set EmitAssets wrote for name must load as.
func setWant(name string, a *cns.Assets, out *AssetOutput) spriteSetWant {
	w := spriteSetWant{path: "res://chars/" + name + "/data/sprites.tres", sprites: len(a.Sprites),
		arrays: tresArrays(string(out.Files["chars/"+name+"/data/sprites.tres"])), duplicates: a.Duplicates,
		sffVersion: int(a.SffVersion)}
	for i := range out.Atlases {
		w.textures = append(w.textures, fmt.Sprintf("res://chars/%s/assets/sprites/atlas_%d.png", name, i))
	}
	bank := ""
	if len(a.Palettes) > 0 {
		bank = "res://chars/" + name + "/assets/palette_bank.png"
	}
	w.textures = append(w.textures, bank)
	return w
}

// pngWants adds to want, by res:// path, the pixels of every PNG in files: L8 bytes for an atlas, RGBA8 for a bank.
func pngWants(t *testing.T, files, want map[string][]byte) {
	t.Helper()
	for p, b := range files {
		if !strings.HasSuffix(p, ".png") {
			continue
		}
		im, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		switch im := im.(type) {
		case *image.Gray:
			want["res://"+p] = im.Pix
		case *image.NRGBA:
			want["res://"+p] = im.Pix
		default:
			t.Fatalf("%s: a %T", p, im)
		}
	}
}

// withRuntime adds the runtime's files to a project's files.
func withRuntime(t *testing.T, files map[string][]byte) {
	t.Helper()
	rt := t.TempDir()
	if _, err := CopyRuntime(runtimeSrc, rt); err != nil {
		t.Fatal(err)
	}
	filepath.WalkDir(rt, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			files["vibugen_runtime/"+filepath.ToSlash(strings.TrimPrefix(p, rt+string(filepath.Separator)))] = b
		}
		return nil
	})
}

func sortedKeys(m map[string][]int) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

func sortedIntKeys(m map[int][]int) []int {
	var k []int
	for x := range m {
		k = append(k, x)
	}
	sort.Ints(k)
	return k
}

func quoteAll(v []string) string {
	q := make([]string, len(v))
	for i, x := range v {
		q[i] = fmt.Sprintf("%q", x)
	}
	return strings.Join(q, ", ")
}

// TestTresStrings: a text written by tresLit into a resource and by textLit into a script reads as the same string
// in Godot: quotes, backslashes, control characters, characters beyond ASCII and bytes that are not UTF-8.
func TestTresStrings(t *testing.T) {
	needGodot(t)
	texts := []ir.Text{ir.Text("plain"), ir.Text("a\"b\\c"), ir.Text("tab\tnl\x01\x7f"), ir.Text("caf\xc3\xa9 \xe6\x97\xa5"),
		ir.Text("sj\x82\xa0\x93\xfa"), ir.Text("\xff\x80"), ir.Text("")}
	var gd, tres strings.Builder
	gd.WriteString("extends RefCounted\n\nconst TEXTS := [\n")
	tres.WriteString("[gd_resource type=\"Resource\" format=3]\n\n[ext_resource type=\"Script\" path=\"res://holder.gd\" id=\"1\"]\n\n[resource]\nscript = ExtResource(\"1\")\nrows = [")
	for i, x := range texts {
		gd.WriteString("\t" + textLit(x) + ",\n")
		if i > 0 {
			tres.WriteString(", ")
		}
		tres.WriteString(tresLit(x))
	}
	gd.WriteString("]\n")
	tres.WriteString("]\n")
	dir, tag := kitProject(t, `extends SceneTree


func _initialize() -> void:
	var want: Array = load("res://texts.gd").TEXTS
	var got: Array = load("res://texts.tres").rows
	var bad := 0
	for i in want.size():
		if got[i] != want[i]:
			bad += 1
			print("differs: ", i, " ", want[i].to_utf8_buffer(), " ", got[i].to_utf8_buffer())
	print("texts: ", want.size(), ", ", got.size(), " read; differing: ", bad)
	quit(1 if bad > 0 or got.size() != want.size() else 0)
`)
	writeFile(t, filepath.Join(dir, "texts.gd"), []byte(gd.String()))
	writeFile(t, filepath.Join(dir, "texts.tres"), []byte(tres.String()))
	writeFile(t, filepath.Join(dir, "holder.gd"), []byte("extends Resource\n\n@export var rows: Array = []\n"))
	out, code := runGodot(t, dir, "probe.gd", 60*time.Second, tag)
	if code != 0 || !strings.Contains(out, fmt.Sprintf("texts: %d, %d read; differing: 0", len(texts), len(texts))) {
		t.Fatalf("exit %d:\n%s", code, tail(out, 20))
	}
}

// TestBakeImport: vggold and Bola, baked into one project with the runtime, imported from no .godot: nothing written
// is rewritten (Godot adds a .gd.uid beside each script), every atlas and bank reads back as the bytes the PNG holds,
// each under its path's uid (two characters, no uid shared), and each sprite set loads with its textures.
func TestBakeImport(t *testing.T) {
	needGodot(t)
	eng := testEngine(t)
	files := map[string][]byte{"project.godot": []byte("config_version=5\n")}
	want := map[string][]byte{}
	var sets []spriteSetWant
	for _, def := range []string{filepath.Join("..", "..", "tests", "synthetic-fixtures", "vggold", "vggold.def"),
		filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def")} {
		name := strings.TrimSuffix(filepath.Base(def), ".def")
		a, err := cns.DecodeAssets(def, eng)
		if err != nil {
			t.Fatal(err)
		}
		out, err := EmitAssets(a, name)
		if err != nil {
			t.Fatal(err)
		}
		for p, b := range out.Files {
			files[p] = b
		}
		pngWants(t, out.Files, want)
		sets = append(sets, setWant(name, a, out))
	}
	withRuntime(t, files)
	uids := map[int64]string{}
	for p := range want {
		if o, ok := uids[resUID(p)]; ok {
			t.Errorf("%s and %s share a uid", p, o)
		}
		uids[resUID(p)] = p
	}
	changed, read := importCheck(t, files, want, sets...)
	for _, c := range changed {
		t.Errorf("the import changed what was written, or added to it: %s", c)
	}
	t.Logf("%d files written, %d textures read back, %d sprite sets loaded; the import changed or added %d",
		len(files), len(want), len(sets), len(changed))
	for _, r := range read {
		t.Errorf("read back: %s", r)
	}
}

// TestSpriteSetFields: a sprite set made from decoded assets built by hand, with a record of each kind (an indexed
// sprite, the same pixels again, one with no pixels, a true-colour one, one with a palette of its own), a short and a
// long palette, and a duplicate: what EmitAssets writes for each, and that Godot reads every field of it as written.
// A sprite whose pixels are not its size is refused.
func TestSpriteSetFields(t *testing.T) {
	px := []byte{1, 2, 3, 4, 5, 6}
	a := &cns.Assets{
		Sprites: []cns.AssetSprite{
			{Group: 0, Number: 0, Size: [2]uint16{3, 2}, Axis: [2]int16{1, -2}, Palette: 1, Depth: 8, Pix: px},
			{Group: 0, Number: 1, Depth: 8},
			{Group: 5, Number: 0, Size: [2]uint16{2, 2}, Axis: [2]int16{4, 5}, Depth: 32, Pix: make([]byte, 16)},
			{Group: 5, Number: 1, Size: [2]uint16{2, 1}, Depth: 8, Pix: []byte{7, 8}, OwnPalette: true},
			{Group: 9, Number: 0, Size: [2]uint16{3, 2}, Axis: [2]int16{-7, 9}, Palette: 2, Depth: 8, Pix: px},
		},
		Palettes: [][]uint32{{0x00ff0000, 0xff00ff00}, make([]uint32, 256), {0xff0000ff}},
		PaletteTable: cns.PaletteTable{Table: [][3]int{{1, 1, 0}, {1, 2, 1}, {2, 0, 2}},
			Duplicates: map[int][]int{0: {2}}, Exists: []bool{true, true, false}, SffVersion: 2},
	}
	out, err := EmitAssets(a, "hand")
	if err != nil {
		t.Fatal(err)
	}
	arr := tresArrays(string(out.Files["chars/hand/data/sprites.tres"]))
	r := arr["rects"]
	for _, c := range []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"kinds", arr["kinds"], []int{kindIndexed, kindEmpty, kindTrueColour, kindOwnPalette, kindIndexed}},
		{"atlas_of", arr["atlas_of"], []int{0, -1, -1, -1, 0}},
		{"the same pixels' rectangles", r[16:20], r[0:4]},
		{"the others' rectangles", r[4:16], make([]int, 12)},
		{"axes", arr["axes"], []int{1, -2, 0, 0, 4, 5, 0, 0, -7, 9}},
		{"palettes", arr["palettes"], []int{1, 0, 0, 0, 2}},
		{"palette_lengths", arr["palette_lengths"], []int{2, 256, 1}},
		{"palette_table", arr["palette_table"], []int{1, 1, 0, 1, 2, 1, 2, 0, 2}},
		{"palette_exists", arr["palette_exists"], []int{1, 1, 0}},
		{"stops", len(out.Stops), 2},
	} {
		if fmt.Sprint(c.got) != fmt.Sprint(c.want) {
			t.Errorf("%s: %v, not %v", c.name, c.got, c.want)
		}
	}
	files := map[string][]byte{"project.godot": []byte("config_version=5\n")}
	for p, b := range out.Files {
		files[p] = b
	}
	withRuntime(t, files)
	want := map[string][]byte{}
	pngWants(t, out.Files, want)
	// the same set again, expected wrongly in three fields: the readback must name those three and nothing else
	planted := setWant("hand", a, out)
	planted.arrays = map[string][]int{"axes": append([]int{2}, planted.arrays["axes"][1:]...)}
	planted.duplicates = map[int][]int{0: {1}}
	planted.sffVersion = 1
	changed, read := importCheck(t, files, want, setWant("hand", a, out), planted)
	for _, c := range changed {
		t.Errorf("the import changed what was written, or added to it: %s", c)
	}
	var caught []string
	for _, r := range read {
		caught = append(caught, strings.TrimPrefix(r, "res://chars/hand/data/sprites.tres "))
	}
	if fmt.Sprint(caught) != "[axes differs duplicates of 0 differ sff_version 2]" {
		t.Errorf("read back: %q, not the three planted differences alone", caught)
	}
	a.Sprites[0].Pix = px[:5]
	if _, err := EmitAssets(a, "hand"); err == nil || !strings.Contains(err.Error(), "5 bytes of pixels for 3x2") {
		t.Errorf("a sprite whose pixels are not its size: %v", err)
	}
}
