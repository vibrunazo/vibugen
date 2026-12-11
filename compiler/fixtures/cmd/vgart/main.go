//go:build go1.22

// vgart writes the clean-room fixtures' shared art, clean.sff and clean.snd, into each folder it is given.
//
//	go run ./fixtures/cmd/vgart ../tests/synthetic-fixtures/vghelper ...
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"vibugen/compiler/fixtures"
)

func main() {
	sff, snd, err := fixtures.ArtFiles()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, dir := range os.Args[1:] {
		for name, b := range map[string][]byte{"clean.sff": sff, "clean.snd": snd} {
			if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
