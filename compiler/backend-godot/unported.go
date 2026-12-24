//go:build go1.22

package godot

import (
	"fmt"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// The compiler's side of the runtime's kind-1 stops (core/unported.gd, Unported.written; the owner's rule,
// 2026-12-11): what a character's files write that the runtime has not ported. Every id in unported_table.go, which
// TestUnportedTable generates from the runtime's own calls, has a detector here, and a character in which one fires
// is refused, naming the construct and where it is. A detector fires wherever the runtime could reach its stop, and
// may fire where it could not (a command no tick completes, an animation never played): TestUnportedCommands and
// TestUnportedTrans hold each to the runtime's own condition over every case of its domain.

// unportedStop is one of the runtime's kind-1 stops, as unported_table.go lists them: its id, the runtime file and
// function it is in, its text as the runtime writes it, and, for a stop in a match's catch-all arm, the cases the match
// handles.
type unportedStop struct {
	id, file, fn, what string
	arms               []string
}

// unportedDetectors are, for each id, what its detector reads and how a refusal names the construct.
// TestUnportedDetectors holds their ids to the table's.
var unportedDetectors = map[string]struct{ reads, what string }{
	"command.or":          {"commands", "'|' in a step (IKEMEN GO's)"},
	"command.key":         {"commands", "a key of IKEMEN GO's own (L, R, their diagonals or N)"},
	"command.charge_held": {"commands", "a charge on a key held, not released (IKEMEN GO's)"},
	"trans.subadd":        {"animations", "SubAdd blending (IKEMEN GO's sa or sas)"},
}

// ikemenOnlyKey is CommandKey.is_ikemen_only (input/command_key.gd) by the key's name: L, R, their diagonals and N,
// which the runtime numbers L, R and UL to N.
func ikemenOnlyKey(k string) bool {
	switch k {
	case "L", "R", "UL", "UR", "DL", "DR", "N":
		return true
	}
	return false
}

// commandKeyStops are the ids of the stops the runtime's matcher could reach reading the key: InputBuffer.state and
// Command.greater_check_fail on a key of IKEMEN GO's own, and InputBuffer.state_charge, which Command.step calls for
// a charge over 1, on such a key or one held ("/") rather than released ("~").
func commandKeyStops(k ir.CommandKey) []string {
	var ids []string
	if ikemenOnlyKey(k.Key) {
		ids = append(ids, "command.key")
	}
	if k.Charge > 1 && (ikemenOnlyKey(k.Key) || !k.Release) {
		ids = append(ids, "command.charge_held")
	}
	return ids
}

// unportedRefusal reads as the backend's other refusals do, "<file>:<line> <what it is in>: <why>", with the id last.
func unportedRefusal(id, where string) string {
	return fmt.Sprintf("%s: %s, not ported yet [%s]", where, unportedDetectors[id].what, id)
}

// ofConfiguration marks what comes from the configuration's files, not the character's: a refusal there refuses every
// character.
func ofConfiguration(configuration bool) string {
	if configuration {
		return " (the configuration's)"
	}
	return ""
}

// unportedCommands are the refusals for the commands the runtime reads, the character's and the configuration's:
// the matcher runs every command each tick, so any of these could be reached.
func unportedCommands(cs []ir.Command, fileName func(string) string) []string {
	var out []string
	for _, c := range cs {
		where := fmt.Sprintf("%s:%d the command %q%s", fileName(c.File), c.Line, c.Name, ofConfiguration(c.Origin == "configuration"))
		seen := map[string]bool{}
		add := func(id string) {
			if !seen[id] {
				seen[id] = true
				out = append(out, unportedRefusal(id, where))
			}
		}
		for _, s := range c.Steps {
			if s.Or {
				add("command.or")
			}
			for _, k := range s.Keys {
				for _, id := range commandKeyStops(k) {
					add(id)
				}
			}
		}
	}
	return out
}

// transStops is whether an animation element's blending reaches Blend.passes's SubAdd stop (rendering/blend.gd):
// alpha_to_blend keeps an element's own SubAdd, and gives another only from a controller's trans: an Explod's, whose
// SubAdd effectRefusal refuses, or a Trans's, a controller not ported yet.
func transStops(t cns.TransType) bool { return t == cns.TT_subadd }

// unportedAnims are the refusals for the animations the character draws from, its own and the configuration's.
func unportedAnims(anims []cns.AssetAnim) []string {
	var out []string
	for _, a := range anims {
		for i, f := range a.Frames {
			if transStops(f.TransType) {
				out = append(out, unportedRefusal("trans.subadd", fmt.Sprintf("%s action %d, element %d%s", a.File, a.No, i+1,
					ofConfiguration(a.Common))))
				break
			}
		}
	}
	return out
}
