//go:build go1.22

package cns

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLanguageVersion: every Go file of vibugen's own in compiler/ starts with //go:build go1.22, so that its loops
// give each iteration a variable of its own, as their author expects; IKEMEN GO's files, and the ones generated from
// them (vg_optable.go, vg_names.go), and the verbatim copies named ikemen_*.go keep compiler/go.mod's go 1.20, as in the engine (README: Loop variables).
// cut/gen and cut/shake are modules of their own.
func TestLanguageVersion(t *testing.T) {
	root := ".."
	n := map[bool]int{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
		if d.IsDir() {
			if rel == "cns/cut" || rel == "cns/testdata" || strings.HasSuffix(rel, "/testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		ikemen := filepath.ToSlash(filepath.Dir(rel)) == "cns" &&
			(!strings.HasPrefix(filepath.Base(rel), "vg_") || strings.Contains(s[:min(len(s), 300)], "Code generated")) ||
			strings.HasPrefix(filepath.Base(rel), "ikemen_") // IKEMEN GO's code copied verbatim (compiler/stage)
		tagged := strings.HasPrefix(s, "//go:build go1.22\n")
		n[ikemen]++
		if ikemen && tagged {
			t.Errorf("%s: IKEMEN GO's, or generated from it, yet it says //go:build go1.22", rel)
		}
		if !ikemen && !tagged {
			t.Errorf("%s: vibugen's, yet it does not start with //go:build go1.22", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("vibugen's files %d, IKEMEN GO's and generated from it %d", n[false], n[true])
}
