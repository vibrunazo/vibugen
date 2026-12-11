//go:build go1.22

// vibugen compiles a MUGEN character as IKEMEN GO v1.0.0 does (vibugen/compiler/cns), checks the decode, the IR and
// the scope, and writes what is asked for. IKEMEN GO's compiler keeps global state, so a run compiles one character.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	godot "vibugen/compiler/backend-godot"
	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

func main() {
	outPath := flag.String("out", "", "write the decoded character here as JSON")
	textPath := flag.String("text", "", "write the decoded states here as text, one s-expression per value")
	assetDir := flag.String("assets", "", "write the decoded animations, sprites, palettes and sounds into this folder")
	opcodes := flag.Bool("opcodes", false, "list the opcodes the character uses")
	mutate := flag.Bool("mutate", false, "check the round trip: break each tree and controller in turn and count what it catches")
	selfcheck := flag.Bool("selfcheck", false, "check the generated tables and exit")
	irPath := flag.String("ir", "", "write the character's IR (vibugen/compiler/ir) here as JSON")
	bytecodePath := flag.String("bytecode", "", "write the character's states as IKEMEN GO compiled them here as JSON")
	godotDir := flag.String("godot", "", "write the character's states as GDScript into this Godot project's folder, under chars/<name>/")
	runtimeDir := flag.String("runtime", "", "with -godot: copy this runtime folder (runtimes/godot/vibugen_runtime) into the project")
	engineDir := flag.String("engine", "", "the engine's folder: IKEMEN GO looks files up in it and in its data/ (default: the working folder)")
	configPath := flag.String("config", "", "the configuration the engine runs with, layered over IKEMEN GO's defaults (for the checks, the pin: oracle/config/config.ini)")
	hashes := flag.String("hashes", "", "a SHA-256 list (oracle/config/release.sha256) every common file in the engine's folder must match")
	dropStates := flag.String("drop-states", "", "overlay: ZSS entries of [Common] States to remove, comma-separated")
	stcommon := flag.String("stcommon", "", "overlay: the CNS file that stands in where a character's stcommon lookup ends at a ZSS file")
	irMutate := flag.Bool("irmutate", false, "check the IR's round trip: change one name, kind or form at a time and count what the bytes catch")
	flag.Parse()
	if *selfcheck {
		cns.SelfCheck(os.Stdout)
		return
	}
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vibugen [-engine folder] -config config.ini [-hashes list] [-drop-states a.zss,...] [-stcommon file.cns] [-out char.json] [-ir char.ir.json] [-bytecode char.bytecode.json] [-godot project [-runtime folder]] [-text char.txt] [-assets dir] [-mutate] [-irmutate] [-opcodes] <char.def>")
		os.Exit(2)
	}
	def := flag.Arg(0)
	var drop []string
	for _, d := range strings.Split(*dropStates, ",") {
		if d = strings.TrimSpace(d); d != "" {
			drop = append(drop, d)
		}
	}
	eng, err := cns.ReadEngine(*engineDir, *configPath, *hashes, drop, *stcommon)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	r, err := cns.Compile(def, eng, *mutate)
	fmt.Println(eng.Overlay())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	write := func(path string, b []byte) {
		if err := os.WriteFile(path, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
	if *outPath != "" {
		write(*outPath, r.JSON)
	}
	if *irPath != "" && r.IR != nil {
		write(*irPath, r.IR)
	}
	if *bytecodePath != "" {
		write(*bytecodePath, r.Bytecode)
	}
	if *textPath != "" {
		write(*textPath, []byte(r.Listing()))
	}
	if *godotDir != "" && !writeGodot(def, eng, *engineDir, *godotDir, *runtimeDir, r.IR) {
		os.Exit(1)
	}
	if *assetDir != "" {
		cns.WriteAssets(def, *assetDir, eng)
	}
	r.Report(os.Stdout)
	if *opcodes {
		cns.WriteOpcodeUse(os.Stdout)
	}
	missed := 0
	if *irMutate {
		m, err := r.IRMutate(os.Stdout)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if m > 0 {
			fmt.Printf("ir mutations missed: %d\n", m)
			missed += m
		}
	}
	if *mutate {
		if m := r.MutationReport(os.Stdout); m > 0 {
			missed += m
			fmt.Printf("mutations missed: %d\n", m)
		}
	}
	out := 0
	for _, u := range r.Scope {
		if u.State == "open" {
			fmt.Fprintln(os.Stderr, "scope: open, a warning: "+u.String())
		} else {
			fmt.Fprintln(os.Stderr, "scope: outside MUGEN 1.1's documentation: "+u.String())
			out++
		}
	}
	if out > 0 {
		fmt.Fprintf(os.Stderr, "scope: %d uses outside the scope (docs/scope-table.md)\n", out)
	}
	if r.Failed() || missed > 0 || out > 0 {
		os.Exit(1)
	}
}

// writeGodot writes the character's states as GDScript under the project's chars/<name>/, and copies the runtime
// into it when runtime names one. Source files are named relative to the character's folder.
func writeGodot(def string, eng *cns.Engine, engineDir, project, runtime string, irJSON []byte) bool {
	fail := func(err error) bool {
		fmt.Fprintln(os.Stderr, "godot:", err)
		return false
	}
	if irJSON == nil {
		return fail(fmt.Errorf("no IR to write from"))
	}
	var ch ir.Character
	if err := json.Unmarshal(irJSON, &ch); err != nil {
		return fail(err)
	}
	root, err := filepath.Abs(engineDir)
	if err != nil {
		return fail(err)
	}
	defDir, err := filepath.Abs(filepath.Dir(def))
	if err != nil {
		return fail(err)
	}
	name := strings.ToLower(strings.TrimSuffix(filepath.Base(def), filepath.Ext(def)))
	out, err := godot.Emit(&ch, name, godot.Options{FileName: func(p string) string {
		if rel, err := filepath.Rel(defDir, filepath.Join(root, p)); err == nil {
			return filepath.ToSlash(rel)
		}
		return filepath.ToSlash(p)
	}})
	for _, r := range out.Refusals {
		fmt.Fprintln(os.Stderr, "godot: no form yet:", r)
	}
	a, err2 := cns.DecodeAssets(def, eng)
	if err2 != nil {
		return fail(err2)
	}
	baked, err2 := godot.EmitAssets(a, name)
	if baked != nil {
		for _, r := range baked.Refusals {
			fmt.Fprintln(os.Stderr, "godot: no form yet:", r)
		}
		for what, n := range baked.Stops {
			fmt.Fprintf(os.Stderr, "godot: not baked, a stop when drawn: %d %s\n", n, what)
		}
	}
	if err != nil {
		return fail(err)
	}
	if err2 != nil {
		return fail(err2)
	}
	for p, b := range baked.Files {
		out.Files[p] = b
	}
	var paths []string
	for p := range out.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		dst := filepath.Join(project, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fail(err)
		}
		if err := os.WriteFile(dst, out.Files[p], 0o644); err != nil {
			return fail(err)
		}
	}
	fmt.Printf("godot: %d files, %d controllers in the plain form, %d in the fallback form; %d sprites in %d atlases, %d palettes\n",
		len(paths), out.Plain, out.Fallback, len(a.Sprites), len(baked.Atlases), len(a.Palettes))
	if runtime != "" {
		files, err := godot.CopyRuntime(runtime, filepath.Join(project, "vibugen_runtime"))
		if err != nil {
			return fail(err)
		}
		fmt.Printf("godot: the runtime, %d files\n", len(files))
	}
	return true
}
