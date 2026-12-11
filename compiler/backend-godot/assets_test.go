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
		"project.godot":             []byte("config_version=5\n"),
		"chars/toy/states/index.gd": []byte("extends RefCounted\n"),
		resFile(idx):                indexPNG(w, h, pix),
		resFile(idx) + ".import":    textureImport(idx),
		resFile(bank):               paletteBankPNG(pals),
		resFile(bank) + ".import":   textureImport(bank),
	}
	return files, map[string][]byte{idx: pix, bank: rgba}
}

func resFile(res string) string { return strings.TrimPrefix(res, "res://") }

// importCheck writes files into a project the editor never scanned, imports it (kit.py import), and gives what differs
// from what was written outside .godot, then what a run reads back: each texture's image against want (its format and
// bytes, the hidden colours included) and each path's uid against the one vibugen gives it.
func importCheck(t *testing.T, files, want map[string][]byte) (changed, read []string) {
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
		if !strings.HasSuffix(c, ".gd.uid") || !strings.HasPrefix(c, "added ") {
			t.Errorf("the import changed what was written: %s", c)
		}
	}
	for _, r := range read {
		t.Errorf("read back: %s", r)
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
