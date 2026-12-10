package fixtures

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Every clean-room fixture's clean.sff and clean.snd are the bytes ArtFiles writes: the committed files are this
// code's output, nothing else.
func TestCommittedArt(t *testing.T) {
	sff, snd, err := ArtFiles()
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "vg*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no clean-room fixture folders (%v)", err)
	}
	for _, d := range dirs {
		for name, want := range map[string][]byte{"clean.sff": sff, "clean.snd": snd} {
			got, err := os.ReadFile(filepath.Join(d, name))
			if err != nil {
				t.Errorf("%s: %v", d, err)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s: %s is not what ArtFiles writes", d, name)
			}
		}
	}
}
