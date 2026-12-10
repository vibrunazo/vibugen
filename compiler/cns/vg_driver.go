package main

// The driver: what IKEMEN GO's engine gives its compiler when it loads a character, given the same way (plan 4.1).
// The engine's configuration names the common files; the engine's folder is where "" and data/ are looked up; the
// constants table and the effect-pack prefixes are built as the engine builds them before it compiles; the error
// tolerance is the engine's own setting.
//
// The configuration is the engine's: IKEMEN GO's defaults with a configuration file over them, for the checks the
// oracle's pin (oracle/config/config.ini). The frontend compiles CNS only, so it differs from that configuration
// exactly where ZSS forces it, and only by an overlay the run names: a ZSS entry of [Common] States is removed by
// name (-drop-states), and when a character's stcommon lookup ends at a ZSS file, a CNS file named for the purpose
// stands in for it (-stcommon). Without them a ZSS file is refused, by name. Every run says its overlay.
//
// The parts marked "ported" follow IKEMEN GO v1.0.0: char.go (Char.load, Char.initConstants), fightscreen.go
// (loadCommonFightFx, loadFightFx, FightScreen.resolvePath, readMotifFightFromDef), motif.go (Motif.resolvePath) and
// config.go (the configuration's layering), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt). defaultConfig.ini
// is IKEMEN GO's own (src/resources), copied by cut/cut.sh, under the same licence. What the driver still does not do
// as the engine does is listed in README.md.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed defaultConfig.ini
var vgDefaultConfig string

// vgEngine is what the engine's configuration gives the compiler, and the run's overlay on it.
type vgEngine struct {
	Root   string // the engine's folder, where "" and data/ are looked up; empty for the working folder
	Config string // the configuration file layered over IKEMEN GO's defaults
	Hashes string // a SHA-256 list every common file in the engine's folder must match; empty for no check
	Motif  string // [Config] Motif, as configured
	// [Common], in the engine's order, the overlay's removals made
	States, Cmd, Const, Air, Fx []string
	// the overlay
	Dropped  []string // ZSS entries removed from States
	Stcommon string   // the CNS file that stands in where a character's stcommon lookup ends at a ZSS file
	// the files given, from the folder the run started in
	stcommonAbs, hashesAbs string
}

// vgTakeZSS says whether the compiler takes a ZSS state file. The frontend takes CNS only, so it refuses one; the
// switch keeps IKEMEN GO's ZSS reader in the cut, for IKEMEN GO's own features later (plan 1.2).
var vgTakeZSS = false

// vgRefuseZSS is what the compile says of a ZSS file.
func vgRefuseZSS(file string) error {
	return fmt.Errorf("%s is a ZSS file: the frontend compiles CNS state files only", file)
}

var (
	vgInStcommon  bool            // the compile is in the character's stcommon file (cut/patch.py, edit 5)
	vgStandIn     string          // the stcommon stand-in, as the compile reads it
	vgStoodInFor  string          // the ZSS file it stood in for, once it has
	vgConfigFiles map[string]bool // the configuration's state and command files, as the compile reads them
)

// vgOrigin says whose a file the compile read is: the run's stand-in for the character's stcommon ("overlay"), one
// the engine's configuration names ("configuration"), or one the character's .def names ("character").
func vgOrigin(file string) string {
	switch {
	case file == "":
		return ""
	case vgStandIn != "" && file == vgStandIn:
		return "overlay"
	case vgConfigFiles[file]:
		return "configuration"
	}
	return "character"
}

// vgZSS is what stateCompile does with a ZSS file (cut/patch.py, edit 4): where a character's stcommon lookup ended at
// one and the overlay names a stand-in, it compiles the stand-in as CNS in its place; otherwise it refuses.
func vgZSS(c *CharCompiler, states map[int32]StateBytecode, filename string, negoverride bool,
	constants map[string]float32) error {
	if !vgInStcommon || vgStandIn == "" {
		return vgRefuseZSS(filename)
	}
	text, err := LoadText(vgStandIn)
	if err != nil {
		return fmt.Errorf("stcommon stand-in %s: %w", vgStandIn, err)
	}
	vgStoodInFor = filename
	return c.stateCompileCNS(states, vgStandIn, text, negoverride, constants)
}

var reCommonKey = regexp.MustCompile(`(?i)^(states|cmd|const|air|fx)[0-9]*$`)

// vgIni reads an ini text as IKEMEN GO's configuration reader does (go-ini, as config.go sets it up): keys as
// written, case and all; the first value of a key repeated in one file; a value cut at an inline comment and
// stripped of surrounding quotes. Section names are compared without case here.
func vgIni(text string) map[string]map[string]string {
	out := map[string]map[string]string{}
	sec := ""
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			if k := strings.Index(line, "]"); k > 0 {
				sec = strings.ToLower(strings.TrimSpace(line[1:k]))
			}
			continue
		}
		k := strings.Index(line, "=")
		if k <= 0 {
			continue
		}
		key, val := strings.TrimSpace(line[:k]), strings.TrimSpace(line[k+1:])
		if c := strings.IndexAny(val, ";#"); c >= 0 {
			val = strings.TrimSpace(val[:c])
		}
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		}
		if out[sec] == nil {
			out[sec] = map[string]string{}
		}
		if _, dup := out[sec][key]; !dup {
			out[sec][key] = val
		}
	}
	return out
}

// vgReadEngine reads the configuration the engine runs with, IKEMEN GO's defaults with the given file over them (a
// key of the file replaces the default key of the same name), and applies the overlay: each entry of drop must be a
// ZSS entry of States, and the stand-in a CNS file.
func vgReadEngine(root, config, hashes string, drop []string, stcommon string) (*vgEngine, error) {
	if config == "" {
		return nil, fmt.Errorf("no configuration: give the engine's (for the checks, the pin: oracle/config/config.ini)")
	}
	b, err := os.ReadFile(config)
	if err != nil {
		return nil, err
	}
	ini := vgIni(vgDefaultConfig)
	for sec, keys := range vgIni(string(b)) {
		if ini[sec] == nil {
			ini[sec] = map[string]string{}
		}
		for k, v := range keys {
			ini[sec][k] = v
		}
	}
	e := vgEngineFrom(ini)
	e.Root, e.Config, e.Hashes, e.Stcommon = root, config, hashes, stcommon
	for _, d := range drop {
		if !HasExtension(d, ".zss") {
			return nil, fmt.Errorf("-drop-states %s: not a ZSS file; the overlay removes ZSS entries only", d)
		}
		k := -1
		for i, v := range e.States {
			if v == d {
				k = i
				break
			}
		}
		if k < 0 {
			return nil, fmt.Errorf("-drop-states %s: not in the configuration's States %v", d, e.States)
		}
		e.States = append(e.States[:k:k], e.States[k+1:]...)
		e.Dropped = append(e.Dropped, d)
	}
	if stcommon != "" {
		if HasExtension(stcommon, ".zss") {
			return nil, fmt.Errorf("-stcommon %s: the stand-in must be a CNS file", stcommon)
		}
		if e.stcommonAbs, err = filepath.Abs(stcommon); err != nil {
			return nil, err
		}
	}
	if hashes != "" {
		if e.hashesAbs, err = filepath.Abs(hashes); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// vgEngineFrom reads the motif and the [Common] lists out of a merged configuration.
func vgEngineFrom(ini map[string]map[string]string) *vgEngine {
	e := &vgEngine{}
	// a field is matched without case; the file's value was assigned last
	for k, v := range ini["config"] {
		if strings.EqualFold(k, "motif") && (e.Motif == "" || k != "Motif") {
			e.Motif = v
		}
	}
	common := map[string]string{}
	for k, v := range ini["common"] {
		if reCommonKey.MatchString(k) {
			common[k] = v
		}
	}
	for _, k := range SortedKeys(common) { // the engine's order: keys in natural order
		var list []string
		for _, v := range strings.Split(common[k], ",") {
			if v = strings.TrimSpace(v); v != "" {
				list = append(list, v)
			}
		}
		switch strings.ToLower(strings.TrimRight(k, "0123456789")) {
		case "states":
			e.States = append(e.States, list...)
		case "cmd":
			e.Cmd = append(e.Cmd, list...)
		case "const":
			e.Const = append(e.Const, list...)
		case "air":
			e.Air = append(e.Air, list...)
		case "fx":
			e.Fx = append(e.Fx, list...)
		}
	}
	return e
}

// Overlay says what the run differs from its configuration in.
func (e *vgEngine) Overlay() string {
	root := e.Root
	if root == "" {
		root = "the working folder"
	}
	s := fmt.Sprintf("driver: engine %s; configuration %s over IKEMEN GO's defaults; overlay:", root, e.Config)
	if len(e.Dropped) == 0 && e.Stcommon == "" {
		return s + " none"
	}
	if len(e.Dropped) > 0 {
		s += " removed from States " + strings.Join(e.Dropped, ", ") + ";"
	}
	switch {
	case e.Stcommon == "":
	case vgStoodInFor != "":
		s += fmt.Sprintf(" stcommon %s stood in for %s", e.Stcommon, vgStoodInFor)
	default:
		s += fmt.Sprintf(" stcommon stand-in %s, not used", e.Stcommon)
	}
	return strings.TrimSuffix(s, ";")
}

// vgMotifDef finds the motif's definition (ported from Motif.resolvePath).
func vgMotifDef(v string) string {
	if v == "" {
		return ""
	}
	v = filepath.ToSlash(v)
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "data/") && FileExist(v) != "" {
		return v
	}
	if strings.HasSuffix(lower, ".def") {
		if cand := SearchFile(v, []string{"data/"}); FileExist(cand) != "" {
			return filepath.ToSlash(cand)
		}
	}
	dir := filepath.ToSlash(filepath.Join("data", v)) + "/"
	if cand := SearchFile("system.def", []string{dir}); FileExist(cand) != "" {
		return filepath.ToSlash(cand)
	}
	return v
}

// vgFightDef finds the fight screen's definition from the motif's [Files] fight (ported from
// FightScreen.resolvePath and readMotifFightFromDef).
func vgFightDef(motif string) string {
	v := ""
	if motif != "" {
		tmp := motif
		_ = LoadFile(&tmp, []string{tmp, "", "data/"}, "", func(filename string) error {
			if filename == "" {
				return nil
			}
			str, err := LoadText(filename)
			if err != nil {
				return err
			}
			lines, i := SplitAndTrim(strings.ReplaceAll(str, "\r\n", "\n"), "\n"), 0
			for i < len(lines) {
				is, name, _ := ReadIniSection(lines, &i)
				if len(name) == 0 {
					break
				}
				if strings.EqualFold(name, "Files") {
					if f, ok := is["fight"]; ok {
						v = strings.TrimSpace(f)
					}
					break
				}
			}
			return nil
		})
	}
	v = filepath.ToSlash(v)
	if v == "" {
		v = "fight.def"
	}
	if r := SearchFile(v, []string{motif, "", "data/"}); FileExist(r) != "" {
		return filepath.ToSlash(r)
	}
	return v
}

// vgConstants builds the character's constants table (ported from Char.load and Char.initConstants): the engine's
// defaults, then the configuration's common constant files, then the character's own [Constants].
func vgConstants(def string, e *vgEngine) (map[string]float32, error) {
	c := map[string]float32{
		"default.attack.lifetopowermul": 0.7, "super.attack.lifetopowermul": 0,
		"default.gethit.lifetopowermul": 0.6, "super.gethit.lifetopowermul": 0.6,
		"super.targetdefencemul": 1.5, "default.lifetoguardpointsmul": 1.5, "super.lifetoguardpointsmul": -0.33,
		"default.lifetodizzypointsmul": 1.8, "super.lifetodizzypointsmul": 0,
		"default.lifetoredlifemul": 0.75, "super.lifetoredlifemul": 0.75,
		"default.legacygamedistancespec": 0, "default.legacyfallyvelyaccel": 0,
		"input.pauseonhitpause": 1, "input.fbflipenemydistance": -1,
	}
	for _, v := range e.Const {
		v := v
		if err := LoadFile(&v, []string{def, sys.motif.Def, sys.fightScreen.def, "", "data/"}, "", func(filename string) error {
			str, err := LoadText(filename)
			if err != nil {
				return err
			}
			lines, i := SplitAndTrim(str, "\n"), 0
			is, _, _ := ReadIniSection(lines, &i)
			for key, value := range is {
				c[key] = float32(Atof(value))
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	if cns := decodeShiftJIS(vgFiles(def)["cns"]); cns != "" {
		if err := LoadFile(&cns, []string{def, "", "data/"}, "", func(filename string) error {
			str, err := LoadText(filename)
			if err != nil {
				return err
			}
			lines, i := SplitAndTrim(str, "\n"), 0
			for i < len(lines) {
				is, name, _ := ReadIniSection(lines, &i)
				if name == "constants" {
					for key, value := range is {
						c[key] = float32(Atof(value))
					}
					return nil // the first [Constants] only
				}
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// vgFxFiles is the file each loaded effect pack came from, by prefix.
var vgFxFiles map[string]string

// vgLoadFx reads one effect pack's prefix into sys.ffx, with the engine's rules (ported from loadFightFx): a
// prefix must be declared, F and S are reserved, a trigger's name is refused, and a prefix already taken keeps its
// first pack. The pack's files must be found.
func vgLoadFx(def string) error {
	str, err := LoadText(def)
	if err != nil {
		return err
	}
	prefix := ""
	lines, i := SplitAndTrim(str, "\n"), 0
	info, files := true, true
	for i < len(lines) {
		is, name, _ := ReadIniSection(lines, &i)
		switch name {
		case "info":
			if info {
				info = false
				var ok bool
				prefix, ok, _ = is.getText("prefix")
				if !ok || prefix == "" {
					return Error("A prefix must be declared")
				}
				prefix = strings.ToLower(prefix)
				if prefix == "f" || prefix == "s" {
					return Error(fmt.Sprintf("The %s prefix is reserved for the system and cannot be used", strings.ToUpper(prefix)))
				}
				if _, ok := triggerMap[prefix]; ok {
					return Error(fmt.Sprintf("The %s prefix conflicts with an existing trigger name and cannot be used", strings.ToUpper(prefix)))
				}
				if _, ok := sys.ffx[prefix]; ok {
					return nil
				}
			}
		case "files":
			if files {
				files = false
				for _, k := range []string{"sff", "air", "snd"} {
					if err := is.LoadFile(k, []string{def, sys.motif.Def, "", "data/"}, "", func(filename string) error {
						if FileExist(filename) == "" {
							return Error("not found")
						}
						return nil
					}); err != nil {
						return err
					}
				}
			}
		}
	}
	sys.ffx[prefix] = &FightFx{}
	vgFxFiles[prefix] = def
	return nil
}

// vgLoadFxs loads the effect packs the engine loads before it compiles: the configuration's common packs (ported
// from loadCommonFightFx; a failure stops the match), then the character's own (ported from Char.load; a pack that
// is missing or fails is skipped).
func vgLoadFxs(def string, e *vgEngine) error {
	sys.ffx, vgFxFiles = map[string]*FightFx{}, map[string]string{}
	for _, v := range e.Fx {
		v := v
		if err := LoadFile(&v, []string{sys.fightScreen.def, sys.motif.Def, "", "data/"}, "", func(filename string) error {
			for _, f := range vgFxFiles {
				if f == filename {
					return nil
				}
			}
			return vgLoadFx(filename)
		}); err != nil {
			return err
		}
	}
	for _, v := range strings.Split(vgFiles(def)["fx"], ",") {
		if v = strings.TrimSpace(v); v == "" {
			continue
		}
		p := SearchFile(v, []string{def, "", "data/"})
		if FileExist(p) == "" {
			fmt.Fprintf(os.Stderr, "driver: effect pack not found, skipped as the engine does: %s\n", v)
			continue
		}
		if err := vgLoadFx(p); err != nil {
			fmt.Fprintf(os.Stderr, "driver: effect pack %s skipped as the engine does: %v\n", p, err)
		}
	}
	return nil
}

// vgEnter makes the engine's folder the working folder, as the engine runs in it, and gives the definition's path
// from there: relative, so that no absolute path reaches what the compile records.
func vgEnter(def string, e *vgEngine) (string, func(), error) {
	restore := func() {}
	if e.Root == "" {
		return def, restore, nil
	}
	abs, err := filepath.Abs(def)
	if err != nil {
		return "", restore, err
	}
	root, err := filepath.Abs(e.Root)
	if err != nil {
		return "", restore, err
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", restore, err
	}
	if err := os.Chdir(root); err != nil {
		return "", restore, err
	}
	return vgFromRoot(root, abs), func() { os.Chdir(wd) }, nil
}

func vgFromRoot(root, abs string) string {
	if rel, err := filepath.Rel(root, abs); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(abs)
}

// vgCheckHashes requires each common file the configuration names, found in the engine's folder, to have the SHA-256
// the list gives it (lines "<hash> [repo|release] <path>", as oracle/config/release.sha256).
func vgCheckHashes(def string, e *vgEngine) error {
	b, err := os.ReadFile(e.hashesAbs)
	if err != nil {
		return err
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if f := strings.Fields(l); len(f) >= 2 {
			want[strings.ToLower(f[len(f)-1])] = strings.ToLower(f[0])
		}
	}
	check := func(list []string, dirs []string) error {
		for _, v := range list {
			p := filepath.ToSlash(SearchFile(v, dirs))
			if FileExist(p) == "" || filepath.IsAbs(p) || strings.HasPrefix(p, "../") {
				continue // not found, or not the engine's: the compile says what it does with it
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			h, ok := want[strings.ToLower(p)]
			if !ok {
				return fmt.Errorf("%s is not in %s", p, e.Hashes)
			}
			if got := hex.EncodeToString(sum[:]); got != h {
				return fmt.Errorf("%s has SHA-256 %s; %s gives %s", p, got, e.Hashes, h)
			}
		}
		return nil
	}
	common := []string{def, sys.motif.Def, sys.fightScreen.def, "", "data/"}
	for _, l := range [][]string{e.Cmd, e.Const, e.Air} {
		if err := check(l, common); err != nil {
			return err
		}
	}
	return check(e.Fx, []string{sys.fightScreen.def, sys.motif.Def, "", "data/"})
}

// vgAirFiles finds the configuration's common animation files, which the engine merges into a character's
// animations (Char.load); the assets writer reads them.
func vgAirFiles(def string, e *vgEngine) []string {
	var out []string
	for _, v := range e.Air {
		if p := SearchFile(v, []string{def, sys.motif.Def, sys.fightScreen.def, "", "data/"}); FileExist(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// vgPrepare sets what the engine sets before it compiles a character, from the engine's folder (vgEnter). It returns
// the constants table.
func vgPrepare(def string, e *vgEngine) (map[string]float32, error) {
	// the engine's setting: errors that MUGEN characters are known to have are tolerated (system.go)
	sys.ignoreMostErrors = true
	sys.motif.Def = vgMotifDef(e.Motif)
	sys.fightScreen.def = vgFightDef(sys.motif.Def)
	sys.cfg.Common.States = map[string][]string{"States": e.States}
	sys.cfg.Common.Cmd = map[string][]string{"Cmd": e.Cmd}
	vgCmdReset()
	// found as the compile finds them (compiler.go: the common command and state files)
	vgConfigFiles = map[string]bool{}
	for _, v := range append(append([]string{}, e.States...), e.Cmd...) {
		vgConfigFiles[SearchFile(v, []string{def, sys.motif.Def, sys.fightScreen.def, "", "data/"})] = true
	}
	vgStandIn, vgStoodInFor = "", ""
	if e.stcommonAbs != "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		vgStandIn = vgFromRoot(wd, e.stcommonAbs)
	}
	if e.Hashes != "" {
		if err := vgCheckHashes(def, e); err != nil {
			return nil, err
		}
	}
	if err := vgLoadFxs(def, e); err != nil {
		return nil, err
	}
	return vgConstants(def, e)
}
