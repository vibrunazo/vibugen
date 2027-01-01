//go:build go1.22

package cns

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"

	"vibugen/compiler/ir"
)

// The scope check (plan 6.2 item 3; docs/ir-spec.md section 12; docs/scope-table.md, "Scope states"). Goal 2's scope
// is what MUGEN 1.1 documents. Each use, in the character's own files, of something IKEMEN GO compiles and MUGEN 1.1
// does not document gets a key, and the key's state is data: vgScopeStates, generated from scopeNotes in
// cut/gen/scope.go. An open key is a warning; a key with no state, or "out", fails the compile. What the engine's
// configuration adds and the run's stand-in for stcommon are vibugen's to answer for and are not checked.

// vgIsVibugenCommon reports whether a file is vibugen's own common states (common/vibugen-common.cns), by its bytes
// against the file VG_VIBUGEN_COMMON names: the one file whose states may read IKEMEN GO's MugenVersion, to branch on
// the character's version as IKEMEN GO's common states do. A character's own file is refused it, whatever its name;
// with no VG_VIBUGEN_COMMON, every file is.
func vgIsVibugenCommon(file string) bool {
	path := os.Getenv("VG_VIBUGEN_COMMON")
	if path == "" {
		return false
	}
	want, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	got, err := os.ReadFile(file)
	return err == nil && bytes.Equal(got, want)
}

// ScopeUse is one use outside MUGEN 1.1's documentation.
type ScopeUse struct {
	// ctrl:<controller>, param:<controller>.<key>, value:<controller>.<parameter>.<value>, statedef:<key>,
	// trig:<token>[.<argument>], redirect:<keyword>, cmdkey:<symbol> or cmdset:<key>
	Key   string
	State string // "open" or "out"
	File  string
	Line  int
}

func (u ScopeUse) String() string {
	return fmt.Sprintf("%s:%d: %s", u.File, u.Line, u.Key)
}

// vgCtrlKeys: the keys every controller takes (docs/cns.html), which no controller lists as its own.
var vgCtrlKeys = regexp.MustCompile(`^(type|triggerall|trigger[0-9]+|persistent|ignorehitpause)$`)

// vgVarForms: VarSet's alternate syntax (docs/sctrls.html, VarSet), which VarAdd, ParentVarSet and ParentVarAdd share.
var vgVarForms = regexp.MustCompile(`^(var|fvar|sysvar|sysfvar)\s*\(`)

// vgP2Comma: IKEMEN GO's p2 redirect, written "p2,"; MUGEN's P2Life and the like compile to the same opcode.
var vgP2Comma = regexp.MustCompile(`(?i)\bp2\s*,`)

// vgIkemenRedirects: the redirect opcodes only IKEMEN GO's keywords compile to (docs/scope-table.md, Triggers).
var vgIkemenRedirects = map[string]bool{"stateowner": true, "player": true, "playerindex": true, "helperindex": true}

// vgScopeState gives a key's state; a key with none is "out".
func vgScopeState(key string) string {
	if s, ok := vgScopeStates[key]; ok {
		return s
	}
	return "out"
}

// vgScopeCheck lists the uses outside the scope in the character's own files, sorted by file and line, without the
// ones whose state is "in".
func vgScopeCheck(ch *ir.Character) []ScopeUse {
	seen := map[ScopeUse]bool{}
	var out []ScopeUse
	add := func(key, file string, line int) {
		if strings.HasPrefix(key, "trig:mugenversion") && vgIsVibugenCommon(file) {
			return // vibugen's own common states read the character's version (the orchestrator's decision, 2026-12-20)
		}
		u := ScopeUse{Key: key, State: vgScopeState(key), File: file, Line: line}
		if u.State != "in" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, st := range ch.States {
		if st.Origin == "character" {
			for _, sl := range st.DefSource {
				if k := strings.ToLower(sl.Key); sl.Kept && sl.Read && !vgMugenStatedef[k] {
					add("statedef:"+k, st.File, sl.Line)
				}
			}
			for _, p := range st.Def {
				if p.Name == "velset" && len(p.Values) > 2 && !vgZero(p.Values[2].Expr) { // IKEMEN GO's third axis, where 0 changes nothing
					add("statedef:velset.z", st.File, vgLineOf(p.Line, st.Line))
				}
			}
			for _, p := range st.Def {
				for _, v := range p.Values {
					vgScopeNodes(v.Expr, st.File, vgLineOf(p.Line, st.Line), vgLinesAt(p.Line, st.DefSource), add)
				}
			}
			vgScopeNodes(st.Block.Trigger, st.File, st.Line, vgTriggerLines(st.DefSource), add)
		}
		for _, c := range st.Controllers {
			if c.Origin != "character" {
				continue
			}
			ctrl := strings.ToLower(c.Type)
			if c.IkemenOnly {
				add("ctrl:"+ctrl, c.File, c.Line)
			} else if c.Type != "null" {
				documented := map[string]bool{}
				for _, p := range vgMugenParams[c.Type] {
					documented[p] = true
				}
				for _, sl := range c.Source {
					k := strings.ToLower(sl.Key)
					if !sl.Kept || vgCtrlKeys.MatchString(k) || documented[k] {
						continue
					}
					if m := vgVarForms.FindStringSubmatch(k); m != nil && vgVarCtrls[c.Type] {
						if m[1] == "sysvar" || m[1] == "sysfvar" {
							add("param:"+ctrl+"."+m[1]+"(n)", c.File, sl.Line)
						}
						continue
					}
					if sl.Read {
						add("param:"+ctrl+"."+k, c.File, sl.Line)
					}
				}
				for _, p := range c.Params {
					docs, ok := vgMugenFlagValues[vgFlagTable(c.From, p.Name)]
					if !ok {
						continue
					}
					for _, v := range p.Values {
						if v.Expr == nil || v.Expr.Kind != "Flags" {
							continue
						}
						for _, f := range v.Expr.Flags {
							if !slices.Contains(docs, f) {
								add("value:"+ctrl+"."+strings.ToLower(p.Name)+"."+strings.ToLower(f), c.File, vgLineOf(p.Line, c.Line))
							}
						}
					}
				}
			}
			vgScopeNodes(c.Trigger, c.File, c.Line, vgTriggerLines(c.Source), add)
			for _, p := range c.Params {
				for _, v := range p.Values {
					vgScopeNodes(v.Expr, c.File, vgLineOf(p.Line, c.Line), vgLinesAt(p.Line, c.Source), add)
				}
			}
		}
	}
	for _, c := range ch.Commands {
		if c.Origin != "character" {
			continue
		}
		line := c.Line
		for _, sl := range c.Source {
			switch k := strings.ToLower(sl.Key); {
			case k == "command":
				line = sl.Line
			case sl.Read && k != "name" && k != "time" && k != "buffer.time":
				add("cmdset:"+k, c.File, sl.Line)
			}
		}
		for _, s := range c.Steps {
			if s.Or {
				add("cmdkey:|", c.File, line)
			}
			for _, k := range s.Keys {
				switch {
				case !vgMugenCmdKeys[k.Key]:
					add("cmdkey:"+k.Key, c.File, line)
				case k.IkemenOnly:
					add("cmdkey:/time", c.File, line)
				}
			}
		}
	}
	// the constant keys of the character's cns file beyond MUGEN's (constkey:<section>.<key>), and its [Constants]
	// (constkey:constants), in the sections Char.load applied
	if c := ch.Constants; c != nil {
		for _, s := range c.Sections {
			if s.Name == "constants" {
				add("constkey:constants", c.File, s.Line)
				continue
			}
			for _, sl := range s.Source {
				if sl.Kept && sl.Read && !vgConstKeys[s.Name][strings.ToLower(sl.Key)] {
					add("constkey:"+s.Name+"."+strings.ToLower(sl.Key), c.File, sl.Line)
				}
			}
		}
	}
	// the applied [Defaults] and [Remap] of the character's command file: a default beyond MUGEN's command.time and
	// command.buffer.time is the setting it gives every command (cmdset:<setting>, as in a [Command]); a button beyond
	// MUGEN's, remapped or remapped to, is IKEMEN GO's button (cmdkey:<symbol>)
	for _, s := range ch.CommandSettings {
		if s.Origin != "character" || !s.Applied {
			continue
		}
		for _, sl := range s.Source {
			if !sl.Kept || !sl.Read {
				continue
			}
			switch s.Kind {
			case "defaults":
				if k := strings.TrimPrefix(strings.ToLower(sl.Key), "command."); k != "time" && k != "buffer.time" {
					add("cmdset:"+k, s.File, sl.Line)
				}
			case "remap":
				for _, b := range []string{strings.ToLower(sl.Key), strings.ToLower(strings.TrimSpace(string(sl.Text)))} {
					if b != "" && !vgMugenCmdKeys[b] && vgCmdSettingKeysRead["remap"][b] {
						add("cmdkey:"+b, s.File, sl.Line)
					}
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// vgFlagTable names the flag table (vgFlagValues) of a parameter of a controller whose Run type is runType, by the
// parameter's IR name: its constant's, or "<type>.<constant>" where two of the type's chain share it.
func vgFlagTable(runType, name string) string {
	def := ""
	if i := strings.LastIndex(name, "."); i >= 0 {
		def, name = name[:i], name[i+1:]
	}
	for t := runType; t != ""; t = vgBase[t] {
		if def != "" && strings.ToLower(t) != def {
			continue
		}
		for _, n := range vgParams[t] {
			if n == name {
				return t + "_" + name
			}
		}
	}
	return ""
}

// vgVarCtrls: the controllers that take VarSet's alternate syntax.
var vgVarCtrls = map[string]bool{"VarSet": true, "VarAdd": true, "ParentVarSet": true, "ParentVarAdd": true}

func vgLineOf(line, fallback int) int {
	if line > 0 {
		return line
	}
	return fallback
}

// vgZero is whether an expression is the number 0
func vgZero(n *ir.Node) bool {
	return n != nil && (n.Kind == "Int" && n.Int == 0 || n.Kind == "Float" && n.Float != nil && *n.Float == 0)
}

// vgScopeNodes adds the IKEMEN GO-only triggers and redirects of an expression, at the first of the given source
// lines (a trigger block's trigger lines, or a parameter's line) that writes the token, else at the given line.
func vgScopeNodes(n *ir.Node, file string, line int, lines []ir.SourceLine, add func(key, file string, line int)) {
	if n == nil {
		return
	}
	switch {
	case n.Kind == "Trigger" && n.IkemenOnly:
		tok, key := strings.ToLower(n.Name), "trig:"+strings.ToLower(n.Name)
		if n.Arg != "" {
			key += "." + strings.ToLower(n.Arg) // an argument beyond MUGEN's of a trigger MUGEN documents (Vel z)
		}
		add(key, file, vgTokenLine(line, lines, tok, n.Arg))
	case n.Kind == "Trigger" && !n.IkemenOnly && n.From != nil && vgMugenTrigFlagValues[n.From.Op] != nil:
		// a flag value of a MUGEN trigger (StateType, MoveType, HitDefAttr) beyond those MUGEN documents
		for _, f := range n.Flags {
			if !slices.Contains(vgMugenTrigFlagValues[n.From.Op], f) {
				add("trig:"+strings.ToLower(n.Name)+"."+strings.ToLower(f), file, vgTokenLine(line, lines, strings.ToLower(n.Name), f))
			}
		}
	case n.Kind == "Trigger" && n.Name == "Const" && n.Arg == "" && len(n.Text) == 1:
		// a name looked up in the character's constants: in scope only if MUGEN names it
		if name := strings.ToLower(string(n.Text[0])); !slices.Contains(vgMugenTrigs["Const"], name) {
			add("trig:const."+name, file, vgTokenLine(line, lines, "const", name))
		}
	case n.Kind == "Redirect" && vgIkemenRedirects[n.Name]:
		add("redirect:"+n.Name, file, vgTokenLine(line, lines, n.Name))
	case n.Kind == "Redirect" && n.Name == "p2":
		for _, sl := range lines {
			if vgP2Comma.Match(sl.Text) {
				add("redirect:p2", file, sl.Line)
			}
		}
	}
	for _, k := range n.Kids {
		vgScopeNodes(k, file, line, lines, add)
	}
	vgScopeNodes(n.Body, file, line, lines, add)
}

func vgTriggerLines(src []ir.SourceLine) []ir.SourceLine {
	var out []ir.SourceLine
	for _, sl := range src {
		if strings.HasPrefix(strings.ToLower(sl.Key), "trigger") {
			out = append(out, sl)
		}
	}
	return out
}

func vgLinesAt(line int, src []ir.SourceLine) []ir.SourceLine {
	var out []ir.SourceLine
	for _, sl := range src {
		if sl.Line == line {
			out = append(out, sl)
		}
	}
	return out
}

// vgTokenLine: the first of the lines that writes each of the words (an empty word is skipped), else the given line.
func vgTokenLine(line int, lines []ir.SourceLine, words ...string) int {
	var res []*regexp.Regexp
	for _, w := range words {
		if w != "" {
			res = append(res, regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(w)+`\b`))
		}
	}
next:
	for _, sl := range lines {
		for _, re := range res {
			if !re.Match(sl.Text) {
				continue next
			}
		}
		return sl.Line
	}
	return line
}
