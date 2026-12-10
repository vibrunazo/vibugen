package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"vibugen/compiler/ir"
)

// The scope check (plan 6.2 item 3; docs/ir-spec.md section 12; docs/scope-table.md, "Scope states"). Goal 2's scope
// is what MUGEN 1.1 documents. Each use, in the character's own files, of something IKEMEN GO compiles and MUGEN 1.1
// does not document gets a key, and the key's state is data: vgScopeStates, generated from scopeNotes in
// cut/gen/scope.go. An open key is a warning; a key with no state, or "out", fails the compile. What the engine's
// configuration adds and the run's stand-in for stcommon are vibugen's to answer for and are not checked.

// vgScopeUse is one use outside MUGEN 1.1's documentation.
type vgScopeUse struct {
	Key   string // ctrl:<controller>, param:<controller>.<key>, trig:<token>[.<argument>], redirect:<keyword>, cmdkey:<symbol>, cmdset:<key>
	State string // "open" or "out"
	File  string
	Line  int
}

func (u vgScopeUse) String() string {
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

// vgScopeState gives a key's state: its own, or for a parameter, its controller's; none is "out".
func vgScopeState(key, ctrl string) string {
	if s, ok := vgScopeStates[key]; ok {
		return s
	}
	if ctrl != "" {
		if s, ok := vgScopeStates["ctrl:"+ctrl]; ok {
			return s
		}
	}
	return "out"
}

// vgScopeCheck lists the uses outside the scope in the character's own files, sorted by file and line, without the
// ones whose state is "in".
func vgScopeCheck(ch *ir.Character) []vgScopeUse {
	seen := map[vgScopeUse]bool{}
	var out []vgScopeUse
	add := func(key, ctrl, file string, line int) {
		u := vgScopeUse{Key: key, State: vgScopeState(key, ctrl), File: file, Line: line}
		if u.State != "in" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, st := range ch.States {
		if st.Origin == "character" {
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
				add("ctrl:"+ctrl, "", c.File, c.Line)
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
							add("param:"+ctrl+"."+m[1]+"(n)", ctrl, c.File, sl.Line)
						}
						continue
					}
					if sl.Read {
						add("param:"+ctrl+"."+k, ctrl, c.File, sl.Line)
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
				add("cmdset:"+k, "", c.File, sl.Line)
			}
		}
		for _, s := range c.Steps {
			if s.Or {
				add("cmdkey:|", "", c.File, line)
			}
			for _, k := range s.Keys {
				switch {
				case !vgMugenCmdKeys[k.Key]:
					add("cmdkey:"+k.Key, "", c.File, line)
				case k.IkemenOnly:
					add("cmdkey:/time", "", c.File, line)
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

// vgVarCtrls: the controllers that take VarSet's alternate syntax.
var vgVarCtrls = map[string]bool{"VarSet": true, "VarAdd": true, "ParentVarSet": true, "ParentVarAdd": true}

func vgLineOf(line, fallback int) int {
	if line > 0 {
		return line
	}
	return fallback
}

// vgScopeNodes adds the IKEMEN GO-only triggers and redirects of an expression, at the first of the given source
// lines (a trigger block's trigger lines, or a parameter's line) that writes the token, else at the given line.
func vgScopeNodes(n *ir.Node, file string, line int, lines []ir.SourceLine, add func(key, ctrl, file string, line int)) {
	if n == nil {
		return
	}
	switch {
	case n.Kind == "Trigger" && n.IkemenOnly:
		tok, key := strings.ToLower(n.Name), "trig:"+strings.ToLower(n.Name)
		if n.Arg != "" {
			key += "." + strings.ToLower(n.Arg) // an argument beyond MUGEN's of a trigger MUGEN documents (Vel z)
		}
		add(key, "", file, vgTokenLine(tok, line, lines))
	case n.Kind == "Redirect" && vgIkemenRedirects[n.Name]:
		add("redirect:"+n.Name, "", file, vgTokenLine(n.Name, line, lines))
	case n.Kind == "Redirect" && n.Name == "p2":
		for _, sl := range lines {
			if vgP2Comma.Match(sl.Text) {
				add("redirect:p2", "", file, sl.Line)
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

func vgTokenLine(tok string, line int, lines []ir.SourceLine) int {
	re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(tok) + `\b`)
	for _, sl := range lines {
		if re.Match(sl.Text) {
			return sl.Line
		}
	}
	return line
}
