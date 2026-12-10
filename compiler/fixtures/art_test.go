package fixtures

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every clean-room fixture's clean.sff and clean.snd are the bytes ArtFiles writes: the committed files are this
// code's output, nothing else. A fixture whose .def names one must have it; a fixture with no sprites or sounds,
// such as vgnan, has neither, and adding them would change its traces' pins, which hash every file of the folder.
func TestCommittedArt(t *testing.T) {
	sff, snd, err := ArtFiles()
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "vg*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no clean-room fixture folders (%v)", err)
	}
	checked := 0
	for _, d := range dirs {
		defs, err := filepath.Glob(filepath.Join(d, "*.def"))
		if err != nil || len(defs) == 0 {
			t.Errorf("%s: no .def (%v)", d, err)
			continue
		}
		var text strings.Builder
		for _, def := range defs {
			b, err := os.ReadFile(def)
			if err != nil {
				t.Fatal(err)
			}
			text.WriteString(strings.ToLower(string(b)))
		}
		for name, want := range map[string][]byte{"clean.sff": sff, "clean.snd": snd} {
			got, err := os.ReadFile(filepath.Join(d, name))
			if os.IsNotExist(err) && !strings.Contains(text.String(), name) {
				continue
			}
			if err != nil {
				t.Errorf("%s names %s: %v", d, name, err)
				continue
			}
			checked++
			if !bytes.Equal(got, want) {
				t.Errorf("%s: %s is not what ArtFiles writes", d, name)
			}
		}
	}
	t.Logf("%d art files checked in %d folders", checked, len(dirs))
}
