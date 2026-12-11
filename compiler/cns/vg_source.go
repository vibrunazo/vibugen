//go:build go1.22

package cns

import "strings"

// The source lines of a controller or a statedef. cut/patch.py (edit 3) makes IKEMEN GO's compiler call these: each
// key line of a [State] or [Statedef] section is recorded, and each parameter IKEMEN GO stores is recorded with the
// key whose reader stored it. A value the compiler stores itself, outside any reader, has no key.

type vgKeyLine struct {
	name, text string
	line       int
	kept       bool // false for a repeated key: IKEMEN GO keeps the first
	read       bool // a reader looked the key up (stateParam)
}

type vgParamSrc struct {
	id  byte
	key string
}

var (
	vgCurKey    string
	vgKeySink   *[]vgKeyLine
	vgParamSink *[]vgParamSrc
)

// vgSink names where the next section's key lines and stored parameters are recorded.
func vgSink(keys *[]vgKeyLine, params *[]vgParamSrc) {
	vgKeySink, vgParamSink = keys, params
}

// vgRecordKey is called by parseSection for each key line, before the section map takes it.
func vgRecordKey(is IniSection, name, data string, line int, isTrigger bool) {
	if vgKeySink == nil {
		return
	}
	_, dup := is[name]
	*vgKeySink = append(*vgKeySink, vgKeyLine{name: name, text: data, line: line, kept: isTrigger || !dup})
}

// vgReadKey is called by stateParam when it finds the key: the reader that follows stores under that key. It returns
// the key it replaces, for a reader inside another reader.
func vgReadKey(name string) string {
	if vgKeySink != nil {
		for i := range *vgKeySink {
			if k := &(*vgKeySink)[i]; k.name == name && k.kept {
				k.read = true
			}
		}
	}
	old := vgCurKey
	vgCurKey = name
	return old
}

// vgRecordParam is called by StateControllerBase.add for each parameter stored.
func vgRecordParam(id byte) {
	if vgParamSink != nil {
		*vgParamSink = append(*vgParamSink, vgParamSrc{id: id, key: vgCurKey})
	}
}

// The source of each [Command] section (cut/patch.py, edit 6). The compiler joins the character's command file and
// the configuration's common command files into one text before it reads the sections: vgCmdText records where each
// file starts in it, vgCmdSection each section's header and key lines, and vgCmdAdded which section each command of
// the command list came from.

type vgCmdFileStart struct {
	file string
	line int // the index in the joined text of the file's first line
}

type vgCmdSrc struct {
	file string
	line int // its [Command] header
	keys []vgKeyLine
}

var (
	vgCmdFiles       []vgCmdFileStart
	vgCmdSecs        []vgCmdSrc
	vgCmdWays        map[[2]int]int // (the name's index in the command list, the way's index) -> section
	vgCmdSettingSecs []vgCmdSettingSrc
)

// A [Defaults] or [Remap] section, and whether it is the one the compiler applied: the first of its kind in the
// joined text.
type vgCmdSettingSrc struct {
	kind    string
	applied bool
	src     vgCmdSrc
}

// vgCmdSettingKeysRead: the keys the compiler reads in a [Defaults] and in a [Remap] section (compiler.go).
var vgCmdSettingKeysRead = map[string]map[string]bool{
	"defaults": {"command.time": true, "command.steptime": true, "command.autogreater": true, "command.buffer.time": true,
		"command.buffer.hitpause": true, "command.buffer.pauseend": true, "command.buffer.shared": true},
	"remap": {"x": true, "y": true, "z": true, "a": true, "b": true, "c": true, "s": true, "d": true, "w": true, "m": true},
}

// vgCmdKeysRead: the keys the compiler reads in a [Command] section (compiler.go, where it parses the commands).
var vgCmdKeysRead = map[string]bool{"name": true, "command": true, "time": true, "steptime": true,
	"autogreater": true, "buffer.time": true, "buffer.hitpause": true, "buffer.pauseend": true, "buffer.shared": true}

func vgCmdReset() {
	vgCmdFiles, vgCmdSecs, vgCmdWays, vgCmdSettingSecs = nil, nil, map[[2]int]int{}, nil
}

func vgCmdText(file string, line int) {
	vgCmdFiles = append(vgCmdFiles, vgCmdFileStart{file, line})
}

// vgCmdSection records a [Command] section the compiler read from lines[from:to].
func vgCmdSection(lines []string, from, to int) {
	vgCmdSecs = append(vgCmdSecs, vgCmdSectionSrc(lines, from, to, vgCmdKeysRead))
}

// vgCmdSetting records a [Defaults] or [Remap] section, as vgCmdSection records a [Command], and whether the compiler
// applied it.
func vgCmdSetting(lines []string, from, to int, kind string, applied bool) {
	vgCmdSettingSecs = append(vgCmdSettingSecs, vgCmdSettingSrc{kind, applied, vgCmdSectionSrc(lines, from, to, vgCmdSettingKeysRead[kind])})
}

// vgCmdSectionSrc reads a section's header and key lines from lines[from:to]: its header is the first line there
// that names a section, and each key line after it is read as IniSection.Parse reads it (the first of a repeated key
// is kept); read says which keys the compiler reads.
func vgCmdSectionSrc(lines []string, from, to int, read map[string]bool) vgCmdSrc {
	h, keys := vgSectionLines(lines, from, to, read)
	file, base := "", 0
	for _, f := range vgCmdFiles {
		if f.line <= h {
			file, base = f.file, f.line
		}
	}
	for i := range keys {
		keys[i].line -= base
	}
	return vgCmdSrc{file: file, line: h - base + 1, keys: keys}
}

// vgSectionLines reads a section from lines[from:to], as ReadIniSection read it: its header is the first line there
// that names a section (its index), and each key line after it is read as IniSection.Parse reads it (the first of a
// repeated key is kept), with its index in lines plus 1; read says which keys the reader reads.
func vgSectionLines(lines []string, from, to int, read map[string]bool) (header int, keys []vgKeyLine) {
	h := from
	for h < to {
		if n, _ := SectionName(lines[h]); n != "" {
			break
		}
		h++
	}
	seen := map[string]bool{}
	for i := h + 1; i < to && i < len(lines); i++ {
		line := strings.TrimSpace(strings.SplitN(lines[i], ";", 2)[0])
		ia := strings.IndexAny(line, "= \t")
		if ia <= 0 {
			continue
		}
		name, data := strings.ToLower(line[:ia]), ""
		if k := strings.Index(line, "="); k >= 0 {
			data = strings.TrimSpace(line[k+1:])
		}
		keys = append(keys, vgKeyLine{name: name, text: data, line: i + 1, kept: !seen[name],
			read: !seen[name] && read[name]})
		seen[name] = true
	}
	return h, keys
}

// vgCmdAdded is called after the command list adds the command a section gave.
func vgCmdAdded(cl *CommandList, name string, section int) {
	g := cl.Names[name]
	vgCmdWays[[2]int{g, len(cl.Commands[g]) - 1}] = section
}
