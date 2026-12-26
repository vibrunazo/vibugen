// The spike's own part of the build, written for vibugen: compiles the stand-in (stand_in/) with vibugen's common states into
// chars/stand_in, its states, constants and actions' times and boxes. It has no pictures and no sounds. RemapPal, which the backend
// does not port yet, is left out of state 5900, as the arena's build does.
//
//	go -C stand_in/build run .    (see ../../build.sh)
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	godot "vibugen/compiler/backend-godot"
	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

const (
	repo    = "../../../.." // go -C stand_in/build run . runs in this folder
	project = "../.."
	name    = "stand_in"
)

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func build() error {
	dir, err := os.MkdirTemp("", "vibugen-stand-in-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	files, err := filepath.Glob(filepath.Join(project, name, name+".*"))
	if err != nil {
		return err
	}
	for _, f := range append(files, filepath.Join(repo, "common/vibugen-common.cns")) {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		to := filepath.Base(f)
		if to == "vibugen-common.cns" {
			to = "common1.cns"
		}
		if err := os.WriteFile(filepath.Join(dir, to), b, 0o644); err != nil {
			return err
		}
	}
	def := filepath.Join(dir, name+".def")
	engine, err := filepath.Abs(filepath.Join(repo, "compiler/cns/testdata/driver/engine"))
	if err != nil {
		return err
	}
	eng, err := cns.ReadEngine(engine, filepath.Join(repo, "oracle/config/config.ini"), filepath.Join(engine, "release.sha256"),
		[]string{"data/system.zss"}, filepath.Join(repo, "compiler/cns/testdata/stcommon/common1.cns"))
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
	opts := godot.Options{FileName: func(p string) string { return path.Base(filepath.ToSlash(p)) }, Skip: map[string]string{}}
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			if st.No == 5900 && c.Type == "RemapPal" {
				opts.Skip[fmt.Sprintf("%s:%d", path.Base(filepath.ToSlash(c.File)), c.Line)] = "not ported yet"
			}
		}
	}
	out, err := godot.Emit(&ch, name, opts)
	if err != nil {
		return err
	}
	a, err := cns.DecodeAssets(def, eng)
	if err != nil {
		return err
	}
	baked, err := godot.EmitAssets(a, name)
	if err != nil {
		return err
	}
	for p, b := range baked.Files {
		if strings.HasSuffix(p, "/animations.tres") || strings.HasSuffix(p, "/commands.tres") {
			out.Files[p] = b
		}
	}
	n := 0
	for p, b := range out.Files {
		if !strings.HasPrefix(p, "chars/"+name+"/") {
			continue
		}
		dst := filepath.Join(project, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return err
		}
		n++
	}
	fmt.Printf("platformer: %d files of the stand-in\n", n)
	return nil
}
