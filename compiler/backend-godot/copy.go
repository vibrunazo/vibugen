//go:build go1.22

package godot

import (
	"io/fs"
	"os"
	"path/filepath"
)

// CopyRuntime copies the runtime (runtimes/godot/vibugen_runtime) into a project's folder, byte for byte: the same
// runtime gives the same bytes in every project (plan 8.1). It returns the files it copied, as slash paths under dst.
func CopyRuntime(src, dst string) ([]string, error) {
	var copied []string
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(out, b, 0o644); err != nil {
			return err
		}
		copied = append(copied, filepath.ToSlash(rel))
		return nil
	})
	return copied, err
}
