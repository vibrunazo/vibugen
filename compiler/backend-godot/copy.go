//go:build go1.22

package godot

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CopyRuntime copies the runtime (runtimes/godot/vibugen_runtime) into a project's folder, byte for byte: the same
// runtime gives the same bytes in every project (plan 8.1). Beside each script and shader it writes the uid file
// vibugen gives it at res://vibugen_runtime/, where generated code finds the runtime (uidFile), so that an import adds
// nothing; a uid file in src is not copied. It returns the files it wrote, as slash paths under dst.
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
		if strings.HasSuffix(p, ".uid") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(out, b, 0o644); err != nil {
			return err
		}
		copied = append(copied, filepath.ToSlash(rel))
		if needsUID(rel) {
			if err := os.WriteFile(out+".uid", uidFile(runtimeRoot+filepath.ToSlash(rel)), 0o644); err != nil {
				return err
			}
			copied = append(copied, filepath.ToSlash(rel)+".uid")
		}
		return nil
	})
	return copied, err
}
