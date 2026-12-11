//go:build go1.22

package cns

// Commands in the IR. The command syntax MUGEN 1.1 documents (in the comments of its sample character's command
// file, the only place it does) is written here in synthetic commands of our own, and the IR must give back what was
// written, in the same syntax, with the changes the compiler documents or makes. Each expected answer was written
// from MUGEN's documentation and IKEMEN GO's source (input.go: ReadCommandSymbols, AutoGreaterExpand,
// ApplyBackwardCompatibility; compiler.go: the [Command], [Defaults] and [Remap] reading) before the test first ran.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// vgRenderCommand writes an IR command in MUGEN's command syntax.
func vgRenderCommand(c ir.Command) string {
	var steps []string
	for _, s := range c.Steps {
		var keys []string
		for i, k := range s.Keys {
			var b strings.Builder
			if s.Greater && i == 0 {
				b.WriteString(">")
			}
			if k.Release {
				b.WriteString("~")
				if k.Charge != 0 {
					fmt.Fprint(&b, k.Charge)
				}
			}
			if k.Hold {
				b.WriteString("/")
				if !k.Release && k.Charge != 0 {
					fmt.Fprint(&b, k.Charge)
				}
			}
			if k.FourWay {
				b.WriteString("$")
			}
			b.WriteString(k.Key)
			keys = append(keys, b.String())
		}
		sep := "+"
		if s.Or {
			sep = "|"
		}
		st := strings.Join(keys, sep)
		if s.Greater && len(s.Keys) == 0 {
			st = ">"
		}
		steps = append(steps, st)
	}
	return strings.Join(steps, ", ")
}

type vgCmdCase struct {
	name, source string // the [Command] section's name and command
	extra        string // more keys of the section
	want         string // the compiled command, in the same syntax
	steps        int
	time, buffer int32
	ikemen       bool // a key or step is IKEMEN GO's own
}

// vgCompileCommands writes a character with the command file given and returns its IR commands.
func vgCompileCommands(t *testing.T, name, head string, cases []vgCmdCase) []ir.Command {
	t.Helper()
	dir := t.TempDir()
	var cmd strings.Builder
	cmd.WriteString(head)
	// where each [Command] header and each key line is written
	type keyAt struct {
		key  string
		line int
	}
	var headers []int
	var keys [][]keyAt
	for _, c := range cases {
		at := strings.Count(cmd.String(), "\n") + 2
		headers = append(headers, at)
		ks := []keyAt{{"name", at + 1}, {"command", at + 2}}
		for i, l := range strings.Split(strings.TrimSuffix(c.extra, "\n"), "\n") {
			if k := strings.Index(l, "="); k > 0 {
				ks = append(ks, keyAt{strings.TrimSpace(l[:k]), at + 3 + i})
			}
		}
		keys = append(keys, ks)
		fmt.Fprintf(&cmd, "\n[Command]\nname = %q\ncommand = %s\n%s", c.name, c.source, c.extra)
	}
	files := map[string]string{
		name + ".def": "[Info]\nname = \"" + name + "\"\nmugenversion = 1.0\n[Files]\ncmd = " + name + ".cmd\ncns = " + name + ".cns\nst = " + name + ".cns\n",
		name + ".cmd": cmd.String(),
		name + ".cns": "[Statedef 0]\ntype = S\n\n[State 0, 0]\ntype = Null\ntrigger1 = command = \"" + cases[0].name + "\"\n",
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := vgCompile(t, filepath.Join(dir, name+".def"))
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	// the state's file, header line and origin
	for _, st := range irc.States {
		if st.No == 0 && (filepath.Base(st.File) != name+".cns" || st.Line != 1 || st.Origin != "character") {
			t.Errorf("state 0: %s line %d, %s; want %s.cns line 1, character", st.File, st.Line, st.Origin, name)
		}
	}
	// each command's file, header, key lines and origin; the configuration's common command file comes after the
	// character's (vgPinEnv's engine folder holds one, its command at line 3)
	source := func(c ir.Command) []keyAt {
		var out []keyAt
		for _, l := range c.Source {
			out = append(out, keyAt{l.Key, l.Line})
		}
		return out
	}
	var own []ir.Command
	for _, c := range irc.Commands {
		if c.Origin == "configuration" {
			if string(c.Name) == "vg common" && (!strings.HasSuffix(c.File, "data/common.cmd") || c.Line != 3 ||
				fmt.Sprint(source(c)) != fmt.Sprint([]keyAt{{"name", 4}, {"command", 5}, {"time", 6}})) {
				t.Errorf("the configuration's command: %s line %d, keys %v", c.File, c.Line, source(c))
			}
			continue
		}
		if i := len(own); i < len(cases) && (filepath.Base(c.File) != name+".cmd" || c.Line != headers[i] ||
			c.Origin != "character" || fmt.Sprint(source(c)) != fmt.Sprint(keys[i])) {
			t.Errorf("%s: %s line %d, %s, keys %v; want %s.cmd line %d, character, keys %v", c.Name, c.File, c.Line,
				c.Origin, source(c), name, headers[i], keys[i])
		}
		own = append(own, c)
	}
	return own
}

// vgCheckCommands requires one IR command per case, in order, each as the case expects.
func vgCheckCommands(t *testing.T, got []ir.Command, cases []vgCmdCase) {
	t.Helper()
	if len(got) != len(cases) {
		t.Fatalf("%d commands in the IR, %d written", len(got), len(cases))
	}
	for i, c := range cases {
		g := got[i]
		ikemen := false
		for _, s := range g.Steps {
			ikemen = ikemen || s.IkemenOnly
			for _, k := range s.Keys {
				ikemen = ikemen || k.IkemenOnly
			}
		}
		if string(g.Name) != c.name || vgRenderCommand(g) != c.want || len(g.Steps) != c.steps || g.Time != c.time ||
			g.BufferTime != c.buffer || ikemen != c.ikemen {
			t.Errorf("%s = %s: got %s = %s (%d steps, time %d, buffer.time %d, IKEMEN GO's %v); want %s (%d steps, time %d, buffer.time %d, IKEMEN GO's %v)",
				c.name, c.source, g.Name, vgRenderCommand(g), len(g.Steps), g.Time, g.BufferTime, ikemen,
				c.want, c.steps, c.time, c.buffer, c.ikemen)
		}
	}
}

// The documented syntax, with [Defaults] of time 20 and buffer.time 3.
func TestMugenCommands(t *testing.T) {
	cases := []vgCmdCase{
		// "/": held; a command that only holds keys has buffer.time 1, as MUGEN documents
		{"hold", "/U", "", "/U", 1, 20, 1, false},
		{"hold then press", "/UF, c", "", "/UF, c", 2, 20, 3, false},
		// "~": released, with a charge time
		{"release", "~z", "", "~z", 1, 20, 3, false},
		{"release then press", "~B, U, x", "", "~B, U, x", 3, 20, 3, false},
		{"charge", "~45b", "", "~45b", 1, 20, 3, false},
		// "$": a direction in four ways
		{"four ways up", "$U", "", "$U", 1, 20, 3, false},
		{"four ways forward", "$F", "", "$F", 1, 20, 3, false},
		// "+": together
		{"two together", "b+c", "", "b+c", 1, 20, 3, false},
		{"three together", "a+b+c", "", "a+b+c", 1, 20, 3, false},
		// ">": nothing else in between
		{"press and release", "c, >~c", "", "c, >~c", 2, 20, 3, false},
		{"combined", "~40$B, x+y", "", "~40$B, x+y", 2, 20, 3, false},
		// a repeated direction is expanded, as MUGEN documents
		{"twice forward", "B, B", "", "B, >~B, >B", 3, 20, 3, false},
		{"motion", "~D, DB, B, z", "", "~D, DB, B, z", 4, 20, 3, false},
		{"long motion", "~B, DB, D, DF, F, y", "", "~B, DB, D, DF, F, y", 6, 20, 3, false},
		{"tapped", "x, x, x", "time = 25\n", "x, x, x", 3, 25, 3, false},
		{"charged motion", "~50$F, B, y", "time = 12\nbuffer.time = 5\n", "~50$F, B, y", 3, 12, 5, false},
		// two commands of one name are both kept, one after the other
		{"either", "a", "", "a", 1, 20, 3, false},
		{"either", "b", "", "b", 1, 20, 3, false},
		// buffer.time is at least 1
		{"no buffer", "y", "buffer.time = 0\n", "y", 1, 20, 1, false},
	}
	// every key: MUGEN's eight directions, six buttons and s, then IKEMEN GO's own
	for _, k := range []string{"U", "D", "B", "F", "UB", "UF", "DB", "DF", "a", "b", "c", "x", "y", "z", "s"} {
		cases = append(cases, vgCmdCase{"key " + k, k, "", k, 1, 20, 3, false})
	}
	for _, k := range []string{"L", "R", "UL", "UR", "DL", "DR", "N", "d", "w", "m"} {
		cases = append(cases, vgCmdCase{"key " + k, k, "", k, 1, 20, 3, true})
	}
	got := vgCompileCommands(t, "cmds", "[Defaults]\ncommand.time = 20\ncommand.buffer.time = 3\n", cases)
	// the IR groups commands by name, in the order each name first appears
	vgCheckCommands(t, got, cases)
	if len(vgCmdKeys) != 25 {
		t.Errorf("%d key codes; every one is written above", len(vgCmdKeys))
	}
}

// [Remap]: a button written in a command compiles as the button it is remapped to. A blank entry, which MUGEN
// documents as a button that cannot be pressed, leaves IKEMEN GO's button as it was.
func TestMugenCommandRemap(t *testing.T) {
	cases := []vgCmdCase{
		{"a", "a", "", "x", 1, 15, 1, false},
		{"x", "x", "", "a", 1, 15, 1, false},
		{"c", "c", "", "c", 1, 15, 1, false},
	}
	vgCheckCommands(t, vgCompileCommands(t, "remap", "[Remap]\na = x\nx = a\nc =\n", cases), cases)
}

// What IKEMEN GO makes of commands it tolerates in a MUGEN character, and its own forms.
func TestCommandForms(t *testing.T) {
	cases := []vgCmdCase{
		{"blank", "", "", "", 0, 15, 1, false},
		{"empty step", "a,,b", "", "a, , b", 3, 15, 1, false},
		{"plus with no key", "a+", "", "a", 1, 15, 1, false},
		{"plus and bar", "a+b|c", "", "", 1, 15, 1, false},
		{"two keys", "ab", "", "a", 1, 15, 1, false},
		{"unknown symbol", "q", "", "", 1, 15, 1, false},
		// MUGEN compatibility: "/" spreads to the whole step
		{"held together", "/x+y", "", "/x+/y", 1, 15, 1, false},
		// "$" is dropped from a button
		{"four-way button", "$a", "", "a", 1, 15, 1, false},
		// no expansion without autogreater; expansion of each repeat; a release then a press is no repeat
		{"no autogreater", "F, F", "autogreater = 0\n", "F, F", 2, 15, 1, false},
		{"three times", "F, F, F", "", "F, >~F, >F, >~F, >F", 5, 15, 1, false},
		{"release then press", "~F, F", "", "~F, F", 2, 15, 1, false},
		// IKEMEN GO's: any one of the keys, and a charge time after "/"
		{"any of", "x|y", "", "x|y", 1, 15, 1, true},
		{"held charge", "/30a, b", "", "/30a, b", 2, 15, 1, true},
	}
	vgCheckCommands(t, vgCompileCommands(t, "forms", "", cases), cases)
}

// IKEMEN GO's own settings, each written with a value other than its default, in a [Command] and in [Defaults]:
// each must reach its own field of the IR.
func TestCommandSettings(t *testing.T) {
	type set struct {
		stepTime                            int32
		autoGreater, hitpause, pauseEnd, sh bool
	}
	check := func(head string, cases []vgCmdCase, want []set) {
		t.Helper()
		got := vgCompileCommands(t, "settings", head, cases)
		if len(got) != len(cases) {
			t.Fatalf("%d commands, %d written", len(got), len(cases))
		}
		for i, w := range want {
			g := got[i]
			// every key written in the section is one the compiler reads, and kept
			for _, l := range g.Source {
				if !l.Read || !l.Kept {
					t.Errorf("%s: key %s (line %d) read %v, kept %v", g.Name, l.Key, l.Line, l.Read, l.Kept)
				}
			}
			if g.StepTime != w.stepTime || g.AutoGreater != w.autoGreater || g.BufferHitpause != w.hitpause ||
				g.BufferPauseEnd != w.pauseEnd || g.BufferShared != w.sh {
				t.Errorf("%s: steptime %d, autogreater %v, buffer.hitpause %v, buffer.pauseend %v, buffer.shared %v; want %+v",
					g.Name, g.StepTime, g.AutoGreater, g.BufferHitpause, g.BufferPauseEnd, g.BufferShared, w)
			}
		}
	}
	// IKEMEN GO's defaults: steptime is the time; the four settings are on
	check("", []vgCmdCase{
		{name: "defaults", source: "a"},
		{name: "steptime", source: "a", extra: "steptime = 7\n"},
		{name: "autogreater", source: "a", extra: "autogreater = 0\n"},
		{name: "hitpause", source: "a", extra: "buffer.hitpause = 0\n"},
		{name: "pauseend", source: "a", extra: "buffer.pauseend = 0\n"},
		{name: "shared", source: "a", extra: "buffer.shared = 0\n"},
	}, []set{
		{stepTime: 15, autoGreater: true, hitpause: true, pauseEnd: true, sh: true},
		{stepTime: 7, autoGreater: true, hitpause: true, pauseEnd: true, sh: true},
		{stepTime: 15, autoGreater: false, hitpause: true, pauseEnd: true, sh: true},
		{stepTime: 15, autoGreater: true, hitpause: false, pauseEnd: true, sh: true},
		{stepTime: 15, autoGreater: true, hitpause: true, pauseEnd: false, sh: true},
		{stepTime: 15, autoGreater: true, hitpause: true, pauseEnd: true, sh: false},
	})
	// [Defaults] sets them for every command that does not write its own
	check("[Defaults]\ncommand.steptime = 9\ncommand.autogreater = 0\ncommand.buffer.hitpause = 0\n"+
		"command.buffer.pauseend = 0\ncommand.buffer.shared = 0\n", []vgCmdCase{
		{name: "defaults", source: "a"},
		{name: "own", source: "a", extra: "steptime = 4\nautogreater = 1\nbuffer.shared = 1\n"},
	}, []set{
		{stepTime: 9},
		{stepTime: 4, autoGreater: true, sh: true},
	})
}
