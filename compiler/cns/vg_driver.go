package main

// The driver: what IKEMEN GO's engine gives its compiler when it loads a character, given the same way (plan 4.1).
// The engine's configuration names the common files; the engine's folder is where "" and data/ are looked up; the
// constants table and the effect-pack prefixes are built as the engine builds them before it compiles; the error
// tolerance is the engine's own setting.
//
// The parts marked "ported" follow IKEMEN GO v1.0.0: char.go (Char.load, Char.initConstants), fightscreen.go
// (loadCommonFightFx, loadFightFx, FightScreen.resolvePath, readMotifFightFromDef) and motif.go
// (Motif.resolvePath), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt). defaultConfig.ini is IKEMEN GO's own
// (src/resources), copied by cut/cut.sh, under the same licence.
//
// What the driver does not do as the engine does:
//   - In a match the effect packs are shared between the players: a pack the other player loaded is a prefix here
//     too. The driver compiles one character, with the configuration's packs and its own.
//   - The engine parses a pack's sprite, animation and sound files and drops a pack that fails to parse; the driver
//     checks only that they are found.
//   - The configuration is layered by the driver's own reader, not by IKEMEN GO's (go-ini).

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed defaultConfig.ini
var vgDefaultConfig string

// vgEngine is what the engine's configuration gives the compiler.
type vgEngine struct {
	Root   string // the engine's folder, where "" and data/ are looked up; empty for the working folder
	Config string // the configuration layered over IKEMEN GO's defaults; empty for none
	Motif  string // [Config] Motif, as configured
	// [Common], in the engine's order
	States, Cmd, Const, Fx []string
}

// vgTakeZSS says whether the compiler takes a ZSS state file. The frontend takes CNS only, so it refuses one; the
// switch keeps IKEMEN GO's ZSS reader in the cut, for IKEMEN GO's own features later (plan 1.2).
var vgTakeZSS = false

// vgRefuseZSS is what stateCompile returns for a ZSS file (cut/patch.py, edit 4).
func vgRefuseZSS(file string) error {
	return fmt.Errorf("%s is a ZSS file: the frontend compiles CNS state files only", file)
}

var reCommonKey = regexp.MustCompile(`^(states|cmd|const|fx)[0-9]*$`)

// vgIni reads an ini text into section -> key (lower case) -> value, a later value of a key replacing an earlier.
func vgIni(text string, into map[string]map[string]string) {
	sec := ""
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}
		if strings.HasPrefix(line, "[") {
			sec = strings.ToLower(strings.Trim(line, "[] "))
			continue
		}
		if k := strings.Index(line, "="); k > 0 {
			if into[sec] == nil {
				into[sec] = map[string]string{}
			}
			into[sec][strings.ToLower(strings.TrimSpace(line[:k]))] = strings.TrimSpace(line[k+1:])
		}
	}
}

// vgReadEngine reads the configuration the engine runs with: IKEMEN GO's built-in defaults, with the given file
// layered over them. With no file the driver gives no configuration at all: no common files and no motif.
func vgReadEngine(root, config string) (*vgEngine, error) {
	e := &vgEngine{Root: root, Config: config}
	if config == "" {
		return e, nil
	}
	ini := map[string]map[string]string{}
	vgIni(vgDefaultConfig, ini)
	b, err := os.ReadFile(config)
	if err != nil {
		return nil, err
	}
	vgIni(string(b), ini)
	e.Motif = ini["config"]["motif"]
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
		switch strings.TrimRight(k, "0123456789") {
		case "states":
			e.States = append(e.States, list...)
		case "cmd":
			e.Cmd = append(e.Cmd, list...)
		case "const":
			e.Const = append(e.Const, list...)
		case "fx":
			e.Fx = append(e.Fx, list...)
		}
	}
	return e, nil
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

// vgPrepare sets what the engine sets before it compiles a character. It returns the definition's path as the
// compile must see it, the constants table, and a function that restores the working folder.
func vgPrepare(def string, e *vgEngine) (string, map[string]float32, func(), error) {
	restore := func() {}
	if e.Root != "" {
		abs, err := filepath.Abs(def)
		if err != nil {
			return "", nil, restore, err
		}
		root, err := filepath.Abs(e.Root)
		if err != nil {
			return "", nil, restore, err
		}
		// relative to the engine's folder, so that no absolute path reaches what the compile records
		if rel, err := filepath.Rel(root, abs); err == nil {
			def = filepath.ToSlash(rel)
		} else {
			def = filepath.ToSlash(abs)
		}
		wd, err := os.Getwd()
		if err != nil {
			return "", nil, restore, err
		}
		if err := os.Chdir(root); err != nil {
			return "", nil, restore, err
		}
		restore = func() { os.Chdir(wd) }
	}
	// the engine's setting: errors that MUGEN characters are known to have are tolerated (system.go)
	sys.ignoreMostErrors = true
	sys.motif.Def = vgMotifDef(e.Motif)
	sys.fightScreen.def = ""
	if e.Config != "" {
		sys.fightScreen.def = vgFightDef(sys.motif.Def)
	}
	sys.cfg.Common.States = map[string][]string{"States": e.States}
	sys.cfg.Common.Cmd = map[string][]string{"Cmd": e.Cmd}
	if err := vgLoadFxs(def, e); err != nil {
		return "", nil, restore, err
	}
	constants, err := vgConstants(def, e)
	if err != nil {
		return "", nil, restore, err
	}
	return def, constants, restore, nil
}
