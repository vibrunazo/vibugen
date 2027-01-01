//go:build go1.22

// Package godot is the Godot backend: it writes a character's IR (vibugen/compiler/ir) as GDScript that runs on the
// Godot runtime (runtimes/godot/vibugen_runtime), as plan 6.2 and 7.2 describe.
//
// Generated code is for people to read. Each state is a static function of the entity it runs on and the state's
// owner, grouped into one file per source file, with the author's own lines above each controller. Expressions are
// plain GDScript where the result provably equals IKEMEN GO's (lower.go), and IKEMEN GO's own value semantics where
// it does not (fallback.go). A file names the runtime code it calls through preload constants, never a global class
// name, so it runs in a project the editor has not scanned.
//
// Step 3 of Milestone 1a covers what the ops fixture needs: VarSet, VelSet and ChangeState, the Statedef's entry, and
// the triggers in triggers.go. Anything else stops the build with its name (Output.Refusals).
package godot

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// defaultMaxPaths is Options.MaxPaths's default.
const defaultMaxPaths = 4

// Options changes what Emit writes.
type Options struct {
	// FileName names an IR source path in comments and in the generated file names: a path relative to the
	// character's folder. The default is the path's last element.
	FileName func(irPath string) string
	// Skip leaves controllers out, by "file:line" of their header as FileName gives it, with the reason printed in
	// their place, and a Statedef's parameters, by its header's: for a comparison that leaves out what is not ported
	// yet. "file:line the Statedef" leaves out only the Statedef's parameters the backend has no form for. A real
	// build skips nothing.
	Skip map[string]string
	// LeftOutStates names the states a comparison's Skip left units out of because its run does not enter them, with
	// why: constants.gd lists them as LEFT_OUT, and the runtime halts on entering one. A real build names none.
	LeftOutStates map[int32]string
	// Fallback writes every controller in the fallback form.
	Fallback bool
	// MaxPaths is how many paths the plain form may split one part of a trigger, what the controller does, or one
	// Statedef parameter into before it is written in the fallback form instead. 0 means 4.
	MaxPaths int
}

// Output is what Emit wrote.
type Output struct {
	Files    map[string][]byte // slash paths in the project, from its root
	Refusals []string          // what has no form yet, each with its controller or state
	Plain    int               // controllers written in the plain form
	Fallback int               // controllers written in the fallback form
	Skipped  []string          // controllers left out by Options.Skip, as "file:line"
}

// ErrRefused is returned when something in the character has no form yet.
var ErrRefused = errors.New("the character uses what the backend cannot write yet")

const runtimeRoot = "res://vibugen_runtime/"

var preloads = []struct{ name, path string }{
	{"Entity", "core/entity.gd"}, {"CharData", "core/char_data.gd"}, {"Redirect", "core/redirect.gd"},
	{"StateRunner", "core/state_runner.gd"}, {"StateDef", "controllers/state_def.gd"},
	{"Support", "core/support.gd"}, {"Value", "core/value.gd"},
}

// Emit writes the states of the character, named name (its folder under res://chars/), from its IR.
func Emit(ch *ir.Character, name string, opts Options) (*Output, error) {
	if opts.FileName == nil {
		opts.FileName = func(p string) string { return path.Base(strings.ReplaceAll(p, "\\", "/")) }
	}
	if opts.MaxPaths == 0 {
		opts.MaxPaths = defaultMaxPaths
	}
	out := &Output{Files: map[string][]byte{}}
	facts := factsOf(ch)
	type entry struct {
		no            int32
		file, fn      string
		typ, mov, phy string
		persistence   []int32 // a MUGEN character's: each controller's persistence by its index
	}
	var reg []entry
	var notGenerated []string
	files := map[string]*strings.Builder{}
	srcOf := map[string]string{}
	var order []string
	for i := range ch.States {
		st := &ch.States[i]
		if st.Origin != "character" {
			notGenerated = append(notGenerated, fmt.Sprint(st.No))
			continue
		}
		src := opts.FileName(st.File)
		gd := scriptName(src)
		if files[gd] == nil {
			files[gd] = &strings.Builder{}
			srcOf[gd] = src
			order = append(order, gd)
		}
		e := &stateEmitter{opts: &opts, out: out, src: src, ch: facts}
		text, err := e.state(st)
		if err != nil {
			out.Refusals = append(out.Refusals, strings.Split(err.Error(), "\n")...)
			continue
		}
		files[gd].WriteString(text)
		var table []int32
		if facts.mugen && st.No >= 0 {
			table = make([]int32, st.Counters)
			for _, c := range st.Controllers {
				if c.PersistentIndex >= 0 && int(c.PersistentIndex) < len(table) {
					table[c.PersistentIndex] = c.Persistent
				}
			}
		}
		reg = append(reg, entry{st.No, gd, fnName("state", st.No), st.StateType, st.MoveType, st.Physics, table})
	}
	for _, gd := range order {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: the states of %s, generated by vibugen. Compiling the character rewrites this file.\n", gd,
			srcOf[gd])
		b.WriteString("@warning_ignore_start(\"integer_division\")\n\n")
		body := files[gd].String()
		floats, err := floatVars(body)
		if err != nil {
			return out, err
		}
		for _, p := range preloads {
			if p.name == "Entity" || p.name == "CharData" || strings.Contains(floats+body, p.name+".") {
				fmt.Fprintf(&b, "const %s = preload(\"%s%s\")\n", p.name, runtimeRoot, p.path)
			}
		}
		if floats != "" {
			b.WriteString("\n" + floats)
		}
		b.WriteString(body)
		out.Files["chars/"+name+"/states/"+gd] = []byte(b.String())
	}
	var b strings.Builder
	b.WriteString("# The states of the character " + name + " by number: their state type, move type and physics, and the\n")
	b.WriteString("# functions that enter and run them. Generated by vibugen.\n")
	if len(notGenerated) > 0 {
		b.WriteString("# Not generated here: the common states " + strings.Join(notGenerated, ", ") + ".\n")
	}
	b.WriteString("\n")
	seen := map[string]bool{}
	for _, gd := range order {
		if !seen[gd] {
			seen[gd] = true
			fmt.Fprintf(&b, "const %s = preload(\"res://chars/%s/states/%s\")\n", constName(gd), name, gd)
		}
	}
	sort.Slice(reg, func(i, j int) bool { return reg[i].no < reg[j].no })
	if facts.mugen {
		b.WriteString("\n# state number: [state type, move type, physics, enter, run, its controllers' count and the persistence of each\n")
		b.WriteString("# whose persistence is not 1, by index (a change of state inside a hit pause carries a MUGEN character's counters\n")
		b.WriteString("# and corrects them by it)]; a negative state: [run]\n")
	} else {
		b.WriteString("\n# state number: [state type, move type, physics, enter, run]; a negative state: [run]\n")
	}
	b.WriteString("static var STATES := {\n")
	for _, r := range reg {
		c := constName(r.file)
		if r.no < 0 {
			fmt.Fprintf(&b, "\t%d: [%s.%s],\n", r.no, c, r.fn)
		} else {
			table := ""
			if facts.mugen {
				var ps []string
				for i, v := range r.persistence {
					if v != 1 {
						ps = append(ps, fmt.Sprintf("%d: %d", i, v))
					}
				}
				table = fmt.Sprintf(", {\"count\": %d, \"persistent\": {%s}}", len(r.persistence), strings.Join(ps, ", "))
			}
			fmt.Fprintf(&b, "\t%d: [\"%s\", \"%s\", \"%s\", %s.%s, %s.%s%s],\n", r.no, r.typ, r.mov, r.phy, c,
				fnName("enter", r.no), c, r.fn, table)
		}
	}
	b.WriteString("}\n")
	out.Files["chars/"+name+"/states/index.gd"] = []byte(b.String())
	cmds, err := commandsFile(name, ch.Commands, opts.FileName)
	if err != nil {
		return out, err
	}
	out.Refusals = append(out.Refusals, unportedCommands(ch.Commands, opts.FileName)...)
	out.Files["chars/"+name+"/data/commands.tres"] = cmds
	if ch.Constants != nil {
		text, err := constantsFile(name, ch.Name, ch.Author, ch.PaletteExists, ch.Constants, ch.MugenVersion, ch.IkemenVersion,
			opts.LeftOutStates)
		if err != nil {
			return out, err
		}
		out.Files["chars/"+name+"/constants.gd"] = text
	}
	var scripts []string
	for p := range out.Files {
		if needsUID(p) {
			scripts = append(scripts, p)
		}
	}
	for _, p := range scripts {
		out.Files[p+".uid"] = uidFile("res://" + p)
	}
	if len(out.Refusals) > 0 {
		return out, ErrRefused
	}
	return out, nil
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

// scriptName is the GDScript file a source file's states go into: ops.cns gives ops_cns.gd.
func scriptName(src string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(src), "_"), "_") + ".gd"
}

// constName is the preload constant a script file is named by: ops_cns.gd gives OpsCns.
func constName(gd string) string {
	var b strings.Builder
	for _, w := range strings.Split(strings.TrimSuffix(gd, ".gd"), "_") {
		if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

func fnName(prefix string, no int32) string {
	if no < 0 {
		return fmt.Sprintf("%s_minus_%d", prefix, -no)
	}
	return fmt.Sprintf("%s_%d", prefix, no)
}

// stateEmitter writes one state.
type stateEmitter struct {
	opts      *Options
	out       *Output
	src       string
	ch        charFacts
	ignoresHP bool  // the state's block runs in a hit pause: each controller's block tests it for itself
	no        int32 // the state's number
}

// state writes a state's entry function (for a state of 0 or more) and its run function, or an error naming each
// refusal.
func (s *stateEmitter) state(st *ir.State) (string, error) {
	if err := checkBlock(st.Block, "the state"); err != "" {
		return "", fmt.Errorf("%s:%d %s", s.src, st.Line, err)
	}
	var b strings.Builder
	var refusals []string
	if st.No >= 0 {
		text, err := s.enter(st)
		if err != nil {
			refusals = append(refusals, err.Error())
		}
		b.WriteString(text)
	}
	s.ch.foreign = st.No == -2 || st.No == -4
	f := newFn(s.ch)
	s.no = st.No
	s.ignoresHP = st.Block.IgnoreHitPause >= -1
	// the persistence counters the state's blocks use: none in a negative state, whose controllers IKEMEN GO's compiler
	// (the frontend's cut) stores with persistence 1, as it reads persistent only in a state numbered 0 or more
	counters := int32(0)
	for _, c := range st.Controllers {
		if (c.Persistent != 1 || s.carries(&c)) && c.PersistentIndex+1 > counters {
			counters = c.PersistentIndex + 1
		}
	}
	for i := range st.Controllers {
		if err := s.controller(f, &st.Controllers[i]); err != "" {
			refusals = append(refusals, err)
		}
	}
	if len(refusals) > 0 {
		return "", errors.New(strings.Join(refusals, "\n"))
	}
	b.WriteString("\n\n")
	if st.No < 0 {
		fmt.Fprintf(&b, "# %s  %s:%d\n", commentText(st.Header), s.src, st.Line)
	}
	fmt.Fprintf(&b, "static func %s(e: Entity, _owner: CharData) -> bool:\n", fnName("state", st.No))
	if !s.ignoresHP { // StateBytecode.run: the state's block is skipped in a hit pause
		b.WriteString("\tif e.hit_pause():\n\t\treturn false\n")
	}
	if counters > 0 { // the blocks' persistence counters: the state's own, emptied by a change of state
		fmt.Fprintf(&b, "\tvar counters := StateRunner.counters(e, %d)\n", counters)
	}
	f.writeBody(&b)
	b.WriteString("\treturn false\n")
	return b.String(), nil
}

// writeBody writes a function's declarations, its scratch arrays and redirect targets, and then its lines.
func (f *fn) writeBody(b *strings.Builder) {
	if n := f.size[true]; n > 0 {
		b.WriteString("\t# A store into round_f32 rounds to 32 bits, as IKEMEN GO does after every float operation.\n")
		fmt.Fprintf(b, "\tvar round_f32 := PackedFloat32Array(%s)\n", zeros(n, "0.0"))
	}
	if n := f.size[false]; n > 0 {
		b.WriteString("\t# A store into wrap_i32 wraps to 32 bits, as Go's int32 arithmetic does.\n")
		fmt.Fprintf(b, "\tvar wrap_i32 := PackedInt32Array(%s)\n", zeros(n, "0"))
	}
	var targets []string
	for t := range f.targets {
		targets = append(targets, t)
	}
	sort.Strings(targets)
	for _, t := range targets {
		fmt.Fprintf(b, "\tvar %s: Entity = null\n", t)
	}
	for _, l := range f.w.lines {
		if l == "" {
			b.WriteString("\n")
		} else {
			b.WriteString("\t" + l + "\n")
		}
	}
}

func zeros(n int, z string) string {
	return "[" + strings.Repeat(z+", ", n-1) + z + "]"
}

// checkBlock accepts the block form step 3 writes: each controller runs every time its triggers hold (persistent 1)
// and none runs during a hit pause (ignorehitpause -2 for every controller and the state).
// checkBlock is why the backend cannot write a block's persistence, or "": a state's own block of persistence other
// than 1 (MUGEN's CNS writes none), or a controller of persistence other than 1 with no counter of its own.
func checkBlock(b ir.Block, what string) string {
	switch {
	case what == "the state" && b.Persistent != 1:
		return fmt.Sprintf("%s: persistent %d: a state's own persistence other than 1 is not written yet", what, b.Persistent)
	case b.Persistent != 1 && b.PersistentIndex < 0:
		return fmt.Sprintf("%s: persistent %d with no counter of its own", what, b.Persistent)
	}
	return ""
}

// comments writes a section's header and its key lines, as the author wrote them.
func comments(w *writer, header ir.Text, src string, line int, lines []ir.SourceLine) {
	w.line("# %s  %s:%d", commentText(header), src, line)
	for _, l := range lines {
		w.line("# %s = %s", commentText(ir.Text(l.Key)), commentText(l.Text))
	}
}

// commentText is a character's source text as a comment of a script, which Godot reads as UTF-8: as it is when it is
// UTF-8, else each byte as the Latin-1 character of its value (a character's files are often in a one-byte code
// page; a comment changes no behaviour, and Latin-1 keeps every byte readable).
func commentText(t ir.Text) string {
	if utf8.Valid(t) {
		return string(t)
	}
	r := make([]rune, len(t))
	for i, b := range t {
		r[i] = rune(b)
	}
	return string(r)
}

// controller writes one controller in the plain form, or in the fallback form where the plain one splits too often or
// has no form. It returns a refusal, or "".
func (s *stateEmitter) controller(f *fn, c *ir.Controller) (refused string) {
	at := fmt.Sprintf("%s:%d", s.src, c.Line)
	f.w.line("")
	comments(f.w, c.Header, s.src, c.Line, c.Source)
	if why, ok := s.opts.Skip[at]; ok {
		f.w.line("# Left out of this build: %s", why)
		s.out.Skipped = append(s.out.Skipped, at)
		return ""
	}
	if err := checkBlock(c.Block, "the controller"); err != "" {
		return at + " " + err
	}
	exprs := []*ir.Node{c.Trigger}
	for _, p := range c.Params {
		for _, v := range p.Values {
			exprs = append(exprs, v.Expr)
		}
	}
	f.assigned = assignedVars(exprs...)
	try := func(fallback bool) ([]string, error) {
		return f.attempt(at+" "+c.Type, func() error {
			if !fallback { // the plain form's budget, spent at each split (fn.split)
				f.pathsLeft, f.maxPaths = s.opts.MaxPaths, s.opts.MaxPaths
			}
			s.body(f, c, fallback)
			return nil
		})
	}
	lines, err := try(s.opts.Fallback)
	if errors.Is(err, errFallback) {
		lines, err = try(true)
		if err == nil {
			s.out.Fallback++
		}
	} else if err == nil {
		if s.opts.Fallback {
			s.out.Fallback++
		} else {
			s.out.Plain++
		}
	}
	if err != nil {
		return err.Error()
	}
	for kind, u := range f.used {
		for i, held := range u {
			if held {
				panic(fmt.Sprintf("internal: %s leaves scratch slot %v held", at, slot{kind, i}))
			}
		}
	}
	f.w.lines = append(f.w.lines, lines...)
	return ""
}

// carries reports whether a controller of persistence 1 still needs its counter: a MUGEN character's controller that
// runs in a hit pause, in a state of 0 or more, can be held back by a counter carried into the state by a change of
// state inside the hit pause (char.go 6644-6670); other controllers of persistence 1 behave as with no counter.
func (s *stateEmitter) carries(c *ir.Controller) bool {
	return s.ch.mugen && s.no >= 0 && c.Persistent == 1 && c.IgnoreHitPause >= -1
}

// persistence says what a block's persistence means, for the comment beside its counter.
func persistence(p int32) string {
	if p == 1 {
		return "persistent 1: a MUGEN character's counter, for one carried over a change of state in a hit pause"
	}
	if p == maxI32 {
		return "persistent 0: once in each entry into the state"
	}
	return fmt.Sprintf("persistent %d: every %d runs of the block", p, p)
}

// body writes a controller's block as StateBlock.Run runs it (bytecode.go 4575-4732): in a state whose block runs in a
// hit pause, the block's own test of it; its persistence counter, counted down before its triggers; its triggers;
// its controller, skipped in a hit pause unless the block's controllers ignore it; and the counter set to the
// persistence after the controller, unless the controller stopped the state.
func (s *stateEmitter) body(f *fn, c *ir.Controller, fallback bool) {
	if s.ignoresHP && c.IgnoreHitPause < -1 {
		f.w.line("if not e.hit_pause():")
		f.w.ind++
		defer func() { f.w.ind-- }()
	}
	if s.ch.mugen && c.IgnoreHitPause >= -1 { // a MUGEN character's controller that runs in a hit pause
		f.w.line("if not StateRunner.skipped(e, %d):  # MUGEN: not in the hit pause a change of state from index %d began",
			c.PersistentIndex, c.PersistentIndex)
		f.w.ind++
		defer func() { f.w.ind-- }()
		if c.Type == "ChangeState" || c.Type == "SelfState" {
			f.w.line("e.current_sctrl_index = %d  # the index a change of state in a hit pause keeps", c.PersistentIndex)
		}
	}
	persist := c.Persistent
	if s.carries(c) {
		persist = 1
	}
	if c.Persistent != 1 || s.carries(c) {
		f.w.line("if StateRunner.persist(counters, %d):  # %s", c.PersistentIndex, persistence(persist))
		f.w.ind++
		defer func() { f.w.ind-- }()
	}
	act := func() {
		guard := s.ignoresHP && !c.CtrlsIgnoreHitPause
		if guard {
			f.w.line("if not e.hit_pause():")
			f.w.ind++
		}
		n := len(f.w.lines)
		s.action(f, c, fallback)
		if guard {
			if len(f.w.lines) == n {
				f.w.line("pass")
			}
			f.w.ind--
		}
		// the counter set to the persistence after the controller: not for persistence 1, whose counter (kept for one
		// carried in) would only go back to 1, which behaves as the 0 or below it reaches without (a carried counter
		// shows only when above 1)
		if c.Persistent != 1 && (guard || c.Type != "ChangeState") { // a ChangeState that ran returned: no reset
			value := strconv.Itoa(int(c.Persistent))
			if c.Persistent == maxI32 {
				value = "StateRunner.MAX_INT32"
			}
			f.w.line("counters[%d] = %s", c.PersistentIndex, value)
		}
	}
	if c.Trigger == nil {
		act()
		return
	}
	if fallback {
		if !s.opts.Fallback { // the trigger is plain still, unless it is what has no plain form
			if lines, err := f.attempt("", func() error { f.when(c.Trigger, act); return nil }); err == nil {
				f.w.lines = append(f.w.lines, lines...)
				return
			}
		}
		t := f.fb(c.Trigger, top)
		f.w.line("if %s.to_b():", t)
		f.w.ind++
		act()
		f.w.ind--
		return
	}
	f.when(c.Trigger, act)
}

func param(c *ir.Controller, name string) *ir.Param {
	for i := range c.Params {
		if strings.EqualFold(c.Params[i].Name, name) {
			return &c.Params[i]
		}
	}
	return nil
}

func constParam(c *ir.Controller, name string) int64 {
	p := param(c, name)
	if p == nil || len(p.Values) != 1 || p.Values[0].Expr == nil || p.Values[0].Expr.Kind != "Int" {
		panic(refusal("the parameter " + name + " is not a constant int"))
	}
	return p.Values[0].Expr.Int
}

// value lowers one expression and calls k with it, in the plain or the fallback form; in the fallback form k gets a
// Value local's name as a val of kind kNone.
func (f *fn) value(n *ir.Node, fallback bool, k func(v val, fbName string)) {
	if fallback {
		k(val{}, f.fb(n, top))
		return
	}
	f.lower(n, top, func(v val) { k(v, "") })
}

// actionParams are the controller types the backend writes, each with the parameters it writes. null is IKEMEN GO's
// controller that does nothing: its triggers run, and then nothing. Turn and Gravity have one parameter, unnamed
// (IKEMEN GO's turn_ and gravity_), whose presence runs them.
var actionParams = map[string]map[string]bool{"VarSet": {"index": true, "varType": true, "value": true, "sctrltype": true},
	"VarAdd":       {"index": true, "varType": true, "value": true, "sctrltype": true},
	"ParentVarSet": {"index": true, "varType": true, "value": true, "sctrltype": true},
	"ParentVarAdd": {"index": true, "varType": true, "value": true, "sctrltype": true},
	"Helper":       helperParams, "DestroySelf": {}, "AttackMulSet": {"value": true},
	"BindToParent": {"time": true, "facing": true, "pos": true}, "BindToRoot": {"time": true, "facing": true, "pos": true},
	"DisplayToClipboard": {"text": true, "params": true}, "AppendToClipboard": {"text": true, "params": true}, "ClearClipboard": {"": true},
	"VelSet": {"x": true, "y": true, "z": true}, "ChangeState": {"value": true, "ctrl": true, "anim": true}, "null": {},
	"ChangeAnim": {"elem": true, "value": true}, "PosSet": {"x": true, "y": true, "z": true},
	"ChangeAnim2": {"elem": true, "value": true}, "TargetDrop": {"excludeid": true, "keepone": true},
	"TargetBind": {"id": true, "time": true, "pos": true}, "TargetState": {"id": true, "value": true},
	"TargetFacing": {"id": true, "value": true}, "TargetPowerAdd": {"id": true, "value": true},
	"TargetLifeAdd": {"id": true, "value": true, "kill": true, "absolute": true},
	"PosAdd":        {"x": true, "y": true, "z": true}, "VelAdd": {"x": true, "y": true, "z": true},
	"VelMul": {"x": true, "y": true, "z": true}, "CtrlSet": {"value": true}, "Turn": {"": true}, "Gravity": {"": true},
	"PowerAdd": {"value": true}, "PowerSet": {"value": true}, "PosFreeze": {"value": true},
	"Offset":  {"x": true, "y": true},
	"LifeAdd": {"absolute": true, "kill": true, "value": true}, "LifeSet": {"value": true},
	"HitVelSet": {"x": true, "y": true, "z": true}, "DefenceMulSet": {"value": true},
	"HitFallVel": {"": true}, "HitFallDamage": {"": true}, "HitFallSet": {"value": true, "xvel": true, "yvel": true},
	"StateTypeSet": {"statetype": true, "movetype": true, "physics": true},
	"SelfState":    {"value": true, "ctrl": true, "anim": true}, "AssertSpecial": {"flag": true, "flag_g": true},
	"VarRandom": {"v": true, "range": true}, "PlaySnd": {"value": true, "channel": true, "volume": true, "freqmul": true,
		"lowpriority": true, "loop": true, "pan": true, "abspan": true, "volumescale": true},
	"StopSnd": {"channel": true}, "SndPan": {"channel": true, "pan": true, "abspan": true},
	"ForceFeedback": {"waveform": true, "time": true, "freq": true, "ampl": true}, "MoveHitReset": {"": true}, "AttackDist": {"x": true},
	"GameMakeAnim": {"pos": true, "random": true, "under": true, "anim": true}, "TargetVelSet": {"id": true, "x": true, "y": true},
	"BindToTarget": {"id": true, "time": true, "pos": true},
	"ScreenBound":  {"value": true, "movecamera": true, "stagebound": true}, "PlayerPush": {"value": true},
	"SprPriority": {"value": true},
	"Width":       {"edge": true, "player": true, "value": true},
	"VarRangeSet": {"first": true, "last": true, "value": true, "fvalue": true},
	"HitDef":      hitDefParams, "ReversalDef": reversalDefParams, "HitBy": {"slot": true, "attr": true, "time": true},
	"NotHitBy":    {"slot": true, "attr": true, "time": true},
	"HitOverride": {"attr": true, "slot": true, "stateno": true, "time": true, "forceair": true},
	"Pause":       {"time": true, "movetime": true, "pausebg": true, "endcmdbuftime": true},
	"SuperPause": {"time": true, "movetime": true, "pausebg": true, "endcmdbuftime": true, "darken": true, "anim": true,
		"pos": true, "p2defmul": true, "poweradd": true, "unhittable": true, "sound": true},
	"HitAdd": {"value": true}, "Explod": explodParams, "ModifyExplod": explodParams, "RemoveExplod": {"id": true}, "Projectile": projParams,
	"MakeDust": {"spacing": true, "pos": true, "pos2": true}, "FallEnvShake": {"": true},
	"AngleSet": {"value": true}, "AngleAdd": {"value": true}, "AngleDraw": {"value": true, "scale": true}, "Trans": {"trans": true},
	"EnvColor": {"value": true, "time": true, "under": true},
	"PalFX":    palfxParams, "AllPalFX": palfxParams, "BGPalFX": palfxParams, "AfterImage": afterImageParams,
	"AfterImageTime": {"time": true}, "EnvShake": {"time": true, "ampl": true, "freq": true, "phase": true}}

// hitDefParams are HitDef's parameters ported since step 1c.1 (oracle/probes/p55-hit.md lists them), by the IR's names; any other is
// refused by name, and IKEMEN GO's own by the scope check before the backend sees them.
var hitDefParams = map[string]bool{"attr": true, "guardflag": true, "hitflag": true, "affectteam": true,
	"ground_type": true, "animtype": true, "damage": true, "getpower": true, "givepower": true, "numhits": true,
	"pausetime": true, "ground_hittime": true, "ground_slidetime": true, "ground_velocity_x": true,
	"ground_velocity_y": true, "ground_cornerpush_veloff": true, "yaccel": true, "hitsound": true, "sparkno": true,
	"guard_sparkno": true, "id": true, "chainid": true, "nochainid": true, "hitonce": true, "kill": true,
	"priority": true, "p1facing": true, "p1getp2facing": true, "p2facing": true, "p1sprpriority": true,
	"p2sprpriority": true, "forcestand": true, "mindist": true, "maxdist": true, "snap": true, "sparkxy": true,
	"air_type": true, "air_animtype": true, "fall": true, "air_fall": true, "fall_animtype": true, "fall_xvelocity": true,
	"fall_yvelocity": true, "fall_recover": true, "fall_recovertime": true, "fall_damage": true, "fall_kill": true, "air_velocity": true,
	"air_hittime": true, "air_juggle": true, "down_velocity": true, "down_hittime": true, "down_bounce": true,
	"air_cornerpush_veloff": true, "down_cornerpush_veloff": true, "forcenofall": true,
	"guardsound": true, "guard_velocity": true, "airguard_velocity": true, "guard_kill": true, "guard_pausetime": true,
	"guard_hittime": true, "guard_slidetime": true, "guard_ctrltime": true, "airguard_ctrltime": true,
	"guard_dist_x": true, "guard_cornerpush_veloff": true, "airguard_cornerpush_veloff": true, // the guard's: step 1c.4
	"p1stateno": true, "p2stateno": true, "p2getp1state": true, // the custom states': step 1c.5
	"envshake_time": true, "envshake_freq": true, "envshake_phase": true, "envshake_ampl": true, // step 1d.2a
	"fall_envshake_time": true, "fall_envshake_freq": true, "fall_envshake_phase": true, "fall_envshake_ampl": true,
	"palfx.time": true, "color": true, "add": true, "mul": true, "sinadd": true, "invertall": true} // palfx's: 1d.2b

// reversalDefParams are ReversalDef's: its own reversal.attr, and every one of HitDef's, which its Run hands on to HitDef's (step 1d.3).
// Its two guardflags are IKEMEN GO's own
var reversalDefParams = func() map[string]bool {
	params := maps.Clone(hitDefParams)
	params["reversal_attr"] = true
	return params
}()

// attrFlags are the controllers whose attr is a hit attribute of literal flags, each with the constant that packs it
var attrFlags = map[string]string{"HitBy": "hitBy_attr", "NotHitBy": "hitBy_attr", "HitOverride": "hitOverride_attr"}

// hitDefFlagParams are HitDef's and ReversalDef's parameters whose value is packed flags, each the constant whose flag values pack it;
// each sets the field of its name
var hitDefFlagParams = map[string]string{"attr": "hitDef_attr", "guardflag": "hitDef_guardflag", "hitflag": "hitDef_hitflag",
	"ground_type": "hitDef_ground_type", "animtype": "hitDef_animtype", "air_type": "hitDef_air_type",
	"air_animtype": "hitDef_air_animtype", "fall_animtype": "hitDef_fall_animtype", "reversal_attr": "reversalDef_reversal_attr"}

// assertFlags are AssertSpecial's flags that are ported, each the entity's field it sets: ASF_nowalk and ASF_noautoturn,
// which the hard-coded walk and the automatic turn read, the three no-guard flags, which the guard flag reads, and
// ASF_unguardable, which hitResultCheck reads on the attacker, ASF_nojugglecheck, which the hit detection and the juggle points read on
// the attacker or a projectile's owner, and ASF_invisible, which whatever draws reads. noshadow and
// globalnoshadow are accepted and set nothing: no shadow is drawn yet (docs/vibugen-vs-ikemen.md). Any other flag is refused.
var assertFlags = map[string]string{"nowalk": "no_walk", "noautoturn": "no_auto_turn",
	"nostandguard": "no_stand_guard", "nocrouchguard": "no_crouch_guard", "noairguard": "no_air_guard",
	"unguardable": "unguardable", "nojugglecheck": "no_juggle_check", "invisible": "invisible", "noshadow": noShadow}

// noShadow stands for a flag about the shadows, which nothing draws
const noShadow = "(shadow)"

// assertGlobalFlags are AssertSpecial's global flags that are ported, each the world's field it sets: GSF_intro, which
// holds the round's countdown, GSF_timerfreeze, which stops its timer, GSF_roundnotover, which holds the round's
// fade-out, GSF_nokosnd, which silences the KO's sound, GSF_nokoslow, which the slow motion's speed reads, and the
// drawing's four, which whatever draws reads; any other is refused.
var assertGlobalFlags = map[string]string{"intro": "assert_intro", "timerfreeze": "assert_timer_freeze",
	"nobardisplay": "assert_no_bar_display", "nobg": "assert_no_bg", "nofg": "assert_no_fg", "nomusic": "assert_no_music",
	"nokosnd": "assert_no_ko_snd", "nokoslow": "assert_no_ko_slow", "roundnotover": "assert_round_not_over",
	"globalnoshadow": noShadow}

// eachParam evaluates the controller's parameters of names, those it has, in that order (IKEMEN GO's compiled order,
// in which its Run reads them), each as a float ('f'), an int ('i') or a bool ('b'), and has write put the effect of
// each in place as soon as it is evaluated, as IKEMEN GO's Run callbacks do; then the path ends.
func (f *fn) eachParam(c *ir.Controller, fallback bool, names []string, as byte, write func(name, code string)) {
	var present []string
	for _, n := range names {
		if param(c, n) != nil {
			present = append(present, n)
		}
	}
	var next func(int)
	next = func(i int) {
		if i == len(present) {
			return
		}
		f.value(param(c, present[i]).Values[0].Expr, fallback, func(v val, fb string) {
			var code string
			switch {
			case fb != "":
				code = fb + map[byte]string{'f': ".to_f()", 'i': ".to_i()", 'b': ".to_b()"}[as]
			case as == 'f':
				code = f.floatOf(v)
			case as == 'i':
				code = f.intOf(v).code
			default:
				code = boolOf(v).code
			}
			write(present[i], code)
			f.release(v)
			next(i + 1)
		})
	}
	next(0)
}

// params runs one for each of the controller's parameters in stored order (IKEMEN GO's compiled order, in which its
// Run reads them), one after the other on every path, then end.
func (f *fn) params(c *ir.Controller, fallback bool, one func(p *ir.Param, done func()), end func()) {
	var next func(int)
	next = func(i int) {
		if i == len(c.Params) {
			end()
			return
		}
		one(&c.Params[i], func() { next(i + 1) })
	}
	next(0)
}

// intParam evaluates an expression as an int, the value's ToI, and gives write its code.
func (f *fn) intParam(x *ir.Node, fallback bool, write func(code string)) {
	f.value(x, fallback, func(v val, fb string) {
		if fb != "" {
			write(fb + ".to_i()")
			return
		}
		code := f.intOf(v).code
		write(code)
		f.release(v)
	})
}

// actionRefusal is why the backend cannot write a controller's type or one of its parameters, or "".
func actionRefusal(c *ir.Controller) string {
	ok := actionParams[c.Type]
	if ok == nil {
		return "the controller " + c.Type + ", not ported yet"
	}
	for _, p := range c.Params {
		if !ok[p.Name] {
			return c.Type + "'s parameter " + p.Name + ", not ported yet"
		}
		if c.Type == "HitDef" || c.Type == "ReversalDef" {
			if why := hitDefRefusal(&p); why != "" {
				return c.Type + "'s " + why
			}
		}
		if c.Type == "Helper" {
			if why := helperRefusal(&p); why != "" {
				return "Helper's " + why
			}
		}
		if c.Type == "Projectile" {
			if why := projRefusal(&p); why != "" {
				return "Projectile's " + why
			}
		}
		if why := effectRefusal(c, &p); why != "" {
			return why
		}
		if konst := attrFlags[c.Type]; konst != "" && p.Name == "attr" {
			fl := p.Values[0].Expr
			if fl == nil || fl.Kind != "Flags" || fl.Form != "" {
				return c.Type + "'s attr not literal flags"
			}
			if _, err := cns.ParamFlags(konst, fl.Flags); err != nil {
				return c.Type + "'s attr: " + err.Error()
			}
		}
		if c.Type == "AssertSpecial" {
			fl := p.Values[0].Expr
			if fl == nil || fl.Kind != "Flags" || len(fl.Flags) != 1 {
				return "AssertSpecial's flag not one named flag"
			}
			if p.Name == "flag" && assertFlags[fl.Flags[0]] == "" {
				return "AssertSpecial's flag " + fl.Flags[0] + ", not ported yet"
			}
			if p.Name == "flag_g" && assertGlobalFlags[fl.Flags[0]] == "" {
				return "AssertSpecial's global flag " + fl.Flags[0] + ", not ported yet"
			}
		}
	}
	return ""
}

// hitDefRefusal is why the backend cannot write one of a HitDef's or ReversalDef's ported parameters as given, or "": a flag parameter
// whose flags are not one literal set; affectteam other than E, B or F; priority's type not one literal flag.
func hitDefRefusal(p *ir.Param) string {
	if konst, ok := hitDefFlagParams[p.Name]; ok {
		fl := p.Values[0].Expr
		if fl == nil || fl.Kind != "Flags" || fl.Form != "" {
			return p.Name + " not literal flags"
		}
		if _, err := cns.ParamFlags(konst, fl.Flags); err != nil {
			return p.Name + ": " + err.Error()
		}
	}
	switch p.Name {
	case "affectteam":
		if !constantIn(p.Values[0].Expr, -1, 1) {
			return "affectteam not one of E, B and F"
		}
	case "priority":
		if len(p.Values) > 1 {
			if fl := p.Values[1].Expr; fl == nil || fl.Kind != "Flags" || len(fl.Flags) != 1 {
				return "priority type not one literal flag"
			}
		}
	}
	return ""
}

// action writes what a controller does once its triggers hold.
func (s *stateEmitter) action(f *fn, c *ir.Controller, fallback bool) {
	if why := actionRefusal(c); why != "" { // a type with no parameters included: it must not pass as written
		panic(refusal(why))
	}
	switch c.Type {
	case "VarSet", "VarAdd", "ParentVarSet", "ParentVarAdd":
		// varSet.Run (bytecode.go 9626-9656) and Char.cnsVarSet: sctrltype 0 sets, 1 adds (VarAdd), and 2 and 3 set and
		// add a parent's variable, once the value is worked out; nothing without a parent. 4 and 5, a root's, are IKEMEN GO's own
		i, typ, sc := constParam(c, "index"), constParam(c, "varType"), constParam(c, "sctrltype")
		if sc > 3 || sc < 0 {
			panic(refusal("a VarSet or VarAdd of the root's variable"))
		}
		m := []string{"vars", "fvars", "sysvars", "sysfvars"}[typ]
		p := param(c, "value")
		f.value(p.Values[0].Expr, fallback, func(v val, fb string) {
			var value string
			switch {
			case fb != "" && typ%2 == 1:
				value = fb + ".to_f()"
			case fb != "":
				value = fb + ".to_i()"
			case typ%2 == 1:
				value = f.floatOf(v)
			default:
				value = f.intOf(v).code
			}
			of := "e"
			if sc >= 2 {
				of = "parent"
				f.search(of, "e.parent()")
				f.w.line("if %s:", exists(of).code)
				f.w.ind++
				defer func() { f.w.ind-- }()
			}
			switch {
			case sc%2 == 1 && typ%2 == 1: // Exp.var_set's add: the sum rounded to float32
				f.w.line("%s.%s[%d] = Support.f32(%s.%s.get(%d, 0.0) + %s)", of, m, i, of, m, i, value)
			case sc%2 == 1: // the sum wrapped to int32
				f.w.line("%s.%s[%d] = Support.i32(%s.%s.get(%d, 0) + %s)", of, m, i, of, m, i, value)
			default:
				f.w.line("%s.%s[%d] = %s", of, m, i, value)
			}
			f.release(v)
		})
	case "VelSet":
		var axes []string
		for _, a := range []string{"x", "y", "z"} {
			if param(c, a) != nil {
				axes = append(axes, a)
			}
		}
		var next func(int)
		next = func(i int) {
			if i == len(axes) {
				return
			}
			// velSet.Run multiplies by c.localscl / crun.localscl, which is 1 with no redirectid
			f.value(param(c, axes[i]).Values[0].Expr, fallback, func(v val, fb string) {
				if fb != "" {
					f.w.line("e.vel.%s = %s.to_f()", axes[i], fb)
				} else {
					f.w.line("e.vel.%s = %s", axes[i], f.floatOf(v))
					f.release(v)
				}
				next(i + 1)
			})
		}
		next(0)
	case "ChangeState", "SelfState":
		// changeState.Run and selfState.Run (bytecode.go 5196-5222, 5226-5257): value, ctrl, then anim, each evaluated
		// in that order, then Char.changeState, or Char.selfState, which goes into the entity's own states
		// (readplayerid is not ported)
		owner := ""
		if c.Type == "SelfState" {
			owner = "e.char_data"
		}
		f.changeState(c, fallback, owner)
	case "PosAdd":
		// posAdd.Run (bytecode.go 5822-5853), the redirect's scale 1 with no redirectid
		f.eachParam(c, fallback, []string{"x", "y", "z"}, 'f', func(a, code string) {
			f.w.line("e.pos_add_%s(%s)", a, code)
		})
	case "VelAdd", "VelMul":
		// velAdd.Run and velMul.Run (bytecode.go 5882-5900, 5906-5923)
		op := map[string]string{"VelAdd": "+", "VelMul": "*"}[c.Type]
		f.eachParam(c, fallback, []string{"x", "y", "z"}, 'f', func(a, code string) {
			f.w.line("e.vel.%s = Support.f32(e.vel.%s %s %s)", a, a, op, code)
		})
	case "CtrlSet":
		// ctrlSet.Run (bytecode.go 5761-5775): Char.setCtrl
		f.eachParam(c, fallback, []string{"value"}, 'b', func(_, code string) { f.w.line("e.ctrl = %s", code) })
	case "null":
		// IKEMEN GO's null controller: its triggers run (above), then nothing; a statement, since Godot wants one
		f.w.line("pass")
	case "Turn":
		// turn.Run (bytecode.go 9665-9678): setFacing(-facing), which flips x velocity too
		f.w.line("e.set_facing(-e.facing)")
	case "Gravity":
		// gravity.Run (bytecode.go 11404-11417): Char.gravity
		f.w.line("e.gravity()")
	case "LifeAdd":
		// lifeAdd.Run (bytecode.go 10082-10106): absolute and kill, from false and true, then for value Char.lifeAdd, a
		// heal by a MUGEN character made absolute; in stored order, its Run's locals being the entity's la_ fields
		f.w.line("e.la_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			x := p.Values[0].Expr
			switch p.Name {
			case "absolute", "kill":
				f.value(x, fallback, func(v val, fb string) {
					code := fb + ".to_b()"
					if fb == "" {
						code = boolOf(v).code
					}
					f.w.line("e.la_%s = %s", p.Name, code)
					f.release(v)
					done()
				})
			case "value":
				f.intParam(x, fallback, func(code string) { f.w.line("e.life_add_value(%s)", code); done() })
			}
		}, func() {})
	case "HitVelSet":
		// hitVelSet.Run (bytecode.go 10188-10212): for each axis given true, the velocity from the get-hit values, x
		// times the facing
		f.eachParam(c, fallback, []string{"x", "y", "z"}, 'b', func(a, code string) {
			src := map[string]string{"x": "Support.f32(e.ghv.xvel * e.facing)", "y": "e.ghv.yvel", "z": "e.ghv.zvel"}[a]
			f.w.line("if %s:", code)
			f.w.ind++
			f.w.line("e.vel.%s = %s", a, src)
			f.w.ind--
		})
	case "HitFallVel":
		// hitFallVel.Run (bytecode.go 11170-11184): Char.hitFallVel
		f.w.line("e.hit_fall_vel()")
	case "HitFallDamage":
		// hitFallDamage.Run (bytecode.go 11147-11161): Char.hitFallDamage
		f.w.line("e.hit_fall_damage()")
	case "HitFallSet":
		// hitFallSet.Run (bytecode.go 11196-11221): the parameters in stored order, value stopping those after it when
		// nobody holds the entity as a target; then Char.hitFallSet
		f.w.line("e.hfs_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			if p.Name == "value" {
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.hfs_value(%s)", code); done() })
				return
			}
			axis := map[string]int{"xvel": 0, "yvel": 1}[p.Name]
			f.value(p.Values[0].Expr, fallback, func(v val, fb string) {
				code := fb + ".to_f()"
				if fb == "" {
					code = f.floatOf(v)
					f.release(v)
				}
				f.w.line("e.hfs_velocity(%d, %s)", axis, code)
				done()
			})
		}, func() { f.w.line("e.hfs_end()") })
	case "DefenceMulSet":
		// defenceMulSet.Run (bytecode.go 11059-11097): value from 1; a MUGEN character's multiplier divides and waits
		// for a hit (onhit and multype are IKEMEN GO's own, refused by the scope check)
		f.w.line("e.dm_value = 1.0")
		f.eachParam(c, fallback, []string{"value"}, 'f', func(_, code string) { f.w.line("e.dm_value = %s", code) })
		f.w.line("e.defence_mul_set()")
	case "LifeSet":
		// lifeSet.Run (bytecode.go 10116-10130): Char.lifeSet
		f.eachParam(c, fallback, []string{"value"}, 'i', func(_, code string) { f.w.line("e.life_set(%s)", code) })
	case "PowerAdd", "PowerSet":
		// powerAdd.Run and powerSet.Run (bytecode.go 10139-10152, 10162-10175): Char.powerAdd, Char.powerSet
		call := map[string]string{"PowerAdd": "power_add", "PowerSet": "power_set"}[c.Type]
		f.eachParam(c, fallback, []string{"value"}, 'i', func(_, code string) { f.w.line("e.%s(%s)", call, code) })
	case "AssertSpecial":
		// assertSpecial.Run (bytecode.go 5035-5078): each flag set, the entity's or the world's (flag_g), enabled being
		// true (the parameter is refused)
		for _, p := range c.Params {
			flag, at, fields := p.Values[0].Expr.Flags[0], "e.", assertFlags
			if p.Name == "flag_g" {
				at, fields = "e.world.", assertGlobalFlags
			}
			if fields[flag] == noShadow {
				f.w.line("pass # %s: no shadow is drawn yet", flag)
				continue
			}
			f.w.line("%s%s = true", at, fields[flag])
		}
	case "VarRangeSet":
		// varRangeSet.Run (bytecode.go 11233-11258): first and last, from 0 and 59, then value or fvalue, in stored order,
		// each setting the range when it is read (varRangeSetSub); its Run's locals are the entity's vrs_ fields
		f.w.line("e.vrs_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			x := p.Values[0].Expr
			switch p.Name {
			case "first", "last":
				f.intParam(x, fallback, func(code string) { f.w.line("e.vrs_%s = %s", p.Name, code); done() })
			case "value":
				f.intParam(x, fallback, func(code string) { f.w.line("e.var_range_set(e.vars, %s)", code); done() })
			case "fvalue":
				f.value(x, fallback, func(v val, fb string) {
					code := fb + ".to_f()"
					if fb == "" {
						code = f.floatOf(v)
					}
					f.w.line("e.var_range_set(e.fvars, %s)", code)
					f.release(v)
					done()
				})
			}
		}, func() {})
	case "VarRandom":
		// varRandom.Run (bytecode.go 11373-11395): v, and range as max (from 0) or min and max, in stored order; then
		// the variable set to RandI(min, max), the world's generator; its Run's locals are the entity's vr_ fields
		f.w.line("e.vr_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			switch p.Name {
			case "v":
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.vr_v = %s", code); done() })
			case "range":
				f.intParam(p.Values[0].Expr, fallback, func(code string) {
					if len(p.Values) == 1 {
						f.w.line("e.vr_lo = 0")
						f.w.line("e.vr_hi = %s", code)
						done()
						return
					}
					f.w.line("e.vr_lo = %s", code)
					f.intParam(p.Values[1].Expr, fallback, func(code string) { f.w.line("e.vr_hi = %s", code); done() })
				})
			}
		}, func() {
			f.w.line("e.var_random()")
		})
	case "PlaySnd":
		// playSnd.Run (bytecode.go 5103-5190), MUGEN's parameters: value (its prefix, then group and number) and the others, in
		// stored order; then Char.playSound, recorded as the world's sound event
		f.w.line("e.snd_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			switch p.Name {
			case "value":
				f.w.line("e.snd_ffx = %s", textLit(prefixOf(p)))
				f.intParam(p.Values[1].Expr, fallback, func(code string) {
					f.w.line("e.snd_group = %s", code)
					if len(p.Values) < 3 {
						done()
						return
					}
					f.intParam(p.Values[2].Expr, fallback, func(code string) { f.w.line("e.snd_number = %s", code); done() })
				})
			case "channel":
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.snd_set_channel(%s)", code); done() })
			case "volume":
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.snd_add_volume(%s)", code); done() })
			case "volumescale":
				f.list(p, fallback, "i", []string{"e.snd_set_volume(%s)"}, done)
			case "lowpriority":
				f.list(p, fallback, "b", []string{"e.snd_low_priority = %s"}, done)
			case "loop":
				f.list(p, fallback, "b", []string{"e.snd_loop = %s"}, done)
			case "pan", "abspan":
				f.pan(p, fallback, done)
			case "freqmul":
				f.value(p.Values[0].Expr, fallback, func(v val, fb string) {
					if fb != "" {
						f.w.line("e.snd_set_freqmul(%s.to_f())", fb)
					} else {
						f.w.line("e.snd_set_freqmul(%s)", f.floatOf(v))
						f.release(v)
					}
					done()
				})
			}
		}, func() { f.w.line("e.play_sound()") })
	case "StopSnd": // stopSnd.Run (bytecode.go 11302-11325)
		f.eachParam(c, fallback, []string{"channel"}, 'i', func(_, code string) { f.w.line("e.stop_sound(%s)", code) })
	case "SndPan":
		// sndPan.Run (bytecode.go 11336-11366): the parameters in stored order, then the sounds moved
		f.w.line("e.snd_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			if p.Name == "channel" {
				f.list(p, fallback, "i", []string{"e.snd_channel = %s"}, done)
				return
			}
			f.pan(p, fallback, done)
		}, func() { f.w.line("e.pan_sound()") })
	case "AttackDist": // attackDist.Run (bytecode.go 10977-11006): in front, then behind
		f.params(c, fallback, func(p *ir.Param, done func()) {
			f.list(p, fallback, "ff", []string{"e.attack_dist(0, %s)", "e.attack_dist(1, %s)"}, done)
		}, func() {})
	case "MoveHitReset":
		f.w.line("e.move_hit_reset()")
	case "HitDef", "ReversalDef":
		f.hitDef(c, fallback)
	case "HitBy", "NotHitBy":
		// hitBy.runSub (bytecode.go 4956-4997): slot, attr and time in stored order (MUGEN's value and value2 each
		// store a slot and an attr), then one set with the last slot read
		f.w.line("e.hb_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			switch p.Name {
			case "slot":
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.hb_slot = maxi(0, %s)", code); done() })
			case "attr":
				v, _ := cns.ParamFlags(attrFlags[c.Type], p.Values[0].Expr.Flags)
				f.w.line("e.hb_attr = %d", v)
				done()
			case "time":
				f.intParam(p.Values[0].Expr, fallback, func(code string) { f.w.line("e.hb_time = %s", code); done() })
			}
		}, func() { f.w.line("e.hb_set(%t)", c.Type == "NotHitBy") })
	case "HitOverride":
		// hitOverride.Run (bytecode.go 10350-10410): each parameter in stored order, then the slot written whole
		f.w.line("e.ho_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			if p.Name == "attr" {
				v, _ := cns.ParamFlags(attrFlags[c.Type], p.Values[0].Expr.Flags)
				f.w.line("e.ho_attr = %d", v)
				done()
				return
			}
			as := byte('i')
			if p.Name == "forceair" {
				as = 'b'
			}
			field := map[string]string{"slot": "ho_slot", "stateno": "ho_state", "time": "ho_time", "forceair": "ho_force_air"}[p.Name]
			f.eachParam(c, fallback, []string{p.Name}, as, func(_, code string) { f.w.line("e.%s = %s", field, code); done() })
		}, func() { f.w.line("e.ho_set()") })
	case "PosFreeze":
		// posFreeze.Run (bytecode.go 10271-10286): the flag, when the value is true
		f.eachParam(c, fallback, []string{"value"}, 'b', func(_, code string) {
			f.w.line("if %s:", code)
			f.w.line("\te.pos_freeze = true")
		})
	case "Offset":
		// offset.Run (bytecode.go 11632-11649): each of the two alone, times the character's scale
		f.eachParam(c, fallback, []string{"x", "y"}, 'f', func(a, code string) {
			f.w.line("e.offset.%s = Support.f32(%s * e.local_scale)", a, code)
		})
	case "SprPriority":
		// sprPriority.Run (bytecode.go 9594-9614): the drawing order, 0 with no value, and layerNo 0 (there are no layers
		// yet: a layerno is refused)
		if param(c, "value") == nil {
			f.w.line("e.spr_priority = 0")
		}
		f.eachParam(c, fallback, []string{"value"}, 'i', func(_, code string) {
			f.w.line("e.spr_priority = %s", code)
		})
	case "PlayerPush":
		// playerPush.Run (bytecode.go 10612-10634): value sets or clears the push. priority and affectteam are IKEMEN
		// GO's own parameters, outside the scope.
		f.eachParam(c, fallback, []string{"value"}, 'b', func(_, code string) {
			f.w.line("e.player_push = %s", code)
		})
	case "Width":
		// width.Run (bytecode.go 9548-9585), with no redirect, so redirscale is exactly 1: in stored order (edge, then
		// player, or value alone: compiler_functions.go 2581-2615), each one or two values, the second 0 when left
		// out; edge sets the edge's width (setWidthEdge), player the size's (setWidth), value both
		setter := map[string][]string{"edge": {"set_width_edge"}, "player": {"set_width"},
			"value": {"set_width", "set_width_edge"}}
		var next func(int)
		next = func(i int) {
			if i == len(c.Params) {
				return
			}
			p := c.Params[i]
			var codes []string
			var vals []val
			var each func(j int)
			each = func(j int) {
				if j == len(p.Values) {
					second := "0.0"
					if len(codes) > 1 {
						second = codes[1]
					}
					for _, m := range setter[p.Name] {
						f.w.line("e.%s(%s, %s)", m, codes[0], second)
					}
					f.release(vals...)
					next(i + 1)
					return
				}
				f.value(p.Values[j].Expr, fallback, func(v val, fb string) {
					if fb != "" {
						codes = append(codes, fb+".to_f()")
					} else {
						codes = append(codes, f.floatOf(v))
						vals = append(vals, v)
					}
					each(j + 1)
					codes = codes[:len(codes)-1]
					if fb == "" {
						vals = vals[:len(vals)-1]
					}
				})
			}
			each(0)
		}
		next(0)
	case "StateTypeSet":
		// stateTypeSet.Run (bytecode.go 10645-10663): changeStateType, changeMoveType (each keeping the one before,
		// which nothing ported reads) and the physics, each a constant flag
		for _, a := range []string{"statetype", "movetype", "physics"} {
			if p := param(c, a); p != nil {
				fl := p.Values[0].Expr
				if fl == nil || fl.Kind != "Flags" || len(fl.Flags) != 1 || fl.Form != "" {
					panic(refusal("StateTypeSet's " + a + " not one constant flag"))
				}
				field := map[string]string{"statetype": "state_type", "movetype": "move_type", "physics": "physics"}[a]
				f.w.line("e.%s = %q", field, fl.Flags[0])
			}
		}
	case "PosSet":
		// posSet.Run (bytecode.go 5786-5816), in IKEMEN GO's compiled order. One that reads another's Pos x for its x and another's
		// Pos y for its y takes that one's place, which a level must know of (Entity.pos_set_y_by): IKEMEN GO has no such call
		x, y := param(c, "x"), param(c, "y")
		f.fbPlaced = fallback && x != nil && y != nil && readsOther(x.Values[0].Expr, "x") && readsOther(y.Values[0].Expr, "y")
		if f.fbPlaced {
			f.targets["other_x"], f.targets["other_y"] = true, true
			f.w.line("other_x = null")
			f.w.line("other_y = null")
		}
		f.eachParam(c, fallback, []string{"x", "y", "z"}, 'f', func(a, code string) {
			switch {
			case a == "y" && f.fbPlaced:
				f.w.line("e.pos_set_y_by(%s, null if other_x == null else other_y)", code)
			case a == "y" && f.otherX && f.otherY != "":
				f.w.line("e.pos_set_y_by(%s, %s)", code, f.otherY)
			default:
				f.w.line("e.pos_set_%s(%s)", a, code)
			}
		})
		f.fbPlaced = false
	case "ScreenBound":
		// screenBound.Run (bytecode.go 10223-10262): value sets or clears the screen bound; movecamera the camera's
		// tracking in x and, with a second value, in y, which is cleared without one; stagebound the stage bound. The
		// compiler gives value and movecamera their default 0 when a controller has none (compiler_functions.go
		// 3275-3310).
		type item struct {
			field string
			x     *ir.Node
		}
		var items []item
		for _, p := range c.Params {
			switch p.Name {
			case "value":
				items = append(items, item{"screen_bound", p.Values[0].Expr})
			case "movecamera":
				items = append(items, item{"move_camera_x", p.Values[0].Expr})
				if len(p.Values) > 1 {
					items = append(items, item{"move_camera_y", p.Values[1].Expr})
				} else {
					items = append(items, item{"move_camera_y", nil})
				}
			case "stagebound":
				items = append(items, item{"stage_bound", p.Values[0].Expr})
			}
		}
		var next func(int)
		next = func(i int) {
			if i == len(items) {
				return
			}
			if items[i].x == nil {
				f.w.line("e.%s = false", items[i].field)
				next(i + 1)
				return
			}
			f.value(items[i].x, fallback, func(v val, fb string) {
				if fb != "" {
					f.w.line("e.%s = %s.to_b()", items[i].field, fb)
				} else {
					f.w.line("e.%s = %s", items[i].field, boolOf(v).code)
					f.release(v)
				}
				next(i + 1)
			})
		}
		next(0)
	case "TargetDrop":
		// targetDrop.Run (bytecode.go 10050-10071): excludeid and keepone, from -1 and true, then Char.targetDrop
		f.w.line("e.td_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			f.value(p.Values[0].Expr, fallback, func(v val, fb string) {
				switch {
				case p.Name == "excludeid" && fb != "":
					f.w.line("e.td_exclude_id = %s.to_i()", fb)
				case p.Name == "excludeid":
					f.w.line("e.td_exclude_id = %s", f.intOf(v).code)
				case fb != "":
					f.w.line("e.td_keep_one = %s.to_b()", fb)
				default:
					f.w.line("e.td_keep_one = %s", boolOf(v).code)
				}
				f.release(v)
				done()
			})
		}, func() { f.w.line("e.target_drop()") })
	case "TargetBind", "TargetState", "TargetFacing", "TargetLifeAdd", "TargetPowerAdd":
		// their Run functions (bytecode.go 9690-9895, 10016-10040): the parameters in stored order, then the Char function
		call := map[string]string{"TargetBind": "target_bind", "TargetState": "target_state", "TargetFacing": "target_facing",
			"TargetLifeAdd": "target_life_add", "TargetPowerAdd": "target_power_add"}[c.Type]
		f.w.line("e.tg_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			switch p.Name {
			case "pos":
				f.list(p, fallback, "fff", []string{"e.tg_pos.x = %s", "e.tg_pos.y = %s", "e.tg_pos.z = %s"}, done)
			case "kill", "absolute":
				f.list(p, fallback, "b", []string{"e.tg_" + p.Name + " = %s"}, done)
			default:
				f.list(p, fallback, "i", []string{"e.tg_" + p.Name + " = %s"}, done)
			}
		}, func() { f.w.line("e.%s()", call) })
	case "TargetVelSet":
		// targetVelSet.Run (bytecode.go 9908-9950): the parameters in stored order, then the axes given
		f.w.line("e.tg_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			if p.Name == "id" {
				f.list(p, fallback, "i", []string{"e.tg_id = %s"}, done)
				return
			}
			f.list(p, fallback, "f", []string{"e.tg_pos." + p.Name + " = %s"}, done)
		}, func() {
			for i, axis := range []string{"x", "y"} {
				if param(c, axis) != nil {
					f.w.line("e.target_vel_set(%d)", i)
				}
			}
		})
	case "BindToTarget":
		// bindToTarget.Run (bytecode.go 9774-9811): the parameters in stored order, then Char.bindToTarget
		f.w.line("e.bt_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			if p.Name != "pos" {
				f.list(p, fallback, "i", []string{"e.tg_" + p.Name + " = %s"}, done)
				return
			}
			f.list(p, fallback, "ff", []string{"e.tg_pos.x = %s", "e.tg_pos.y = %s"}, func() {
				if part := oneFlag(p, 2); part != "" && part != "F" {
					f.w.line("e.tg_part = %q", part)
				}
				done()
			})
		}, func() { f.w.line("e.bind_to_target()") })
	case "Pause":
		// pause.Run (bytecode.go 10421-10447): the parameters in stored order, then Char.setPauseTime
		f.w.line("e.pause_begin()")
		f.params(c, fallback, func(p *ir.Param, done func()) {
			switch p.Name {
			case "time":
				f.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)
			case "movetime":
				f.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)
			case "pausebg":
				f.list(p, fallback, "b", []string{"e.world.pause_bg = %s"}, done)
			case "endcmdbuftime":
				f.list(p, fallback, "i", []string{"e.world.pause_end_cmd_buf_time = %s"}, done)
			}
		}, func() { f.w.line("e.set_pause_time(e.sp_time, e.sp_move_time)") })
	case "SuperPause":
		f.superPause(c, fallback)
	case "Explod":
		f.explod(c, fallback)
	case "ModifyExplod":
		f.modifyExplod(c, fallback)
	case "GameMakeAnim":
		f.gameMakeAnim(c, fallback)
	case "AngleSet", "AngleAdd", "AngleDraw":
		f.angle(c, fallback)
	case "Trans": // trans.Run (bytecode.go 10563-10608)
		f.params(c, fallback, func(p *ir.Param, done func()) { f.trans(p, fallback, "e", done) }, func() {})
	case "EnvColor":
		f.envColor(c, fallback)
	case "Projectile":
		f.projectile(c, fallback)
	case "Helper":
		f.helper(c, fallback)
	case "DestroySelf":
		// destroySelf.Run (bytecode.go 5443-5464): the state goes no further in a helper; nothing in a player
		f.w.line("if e.destroy_self():")
		f.w.line("\treturn true")
	case "BindToParent", "BindToRoot":
		f.bindTo(c, fallback)
	case "AttackMulSet":
		// attackMulSet.Run (bytecode.go 11022-11046)
		f.eachParam(c, fallback, []string{"value"}, 'f', func(_, code string) { f.w.line("e.attack_mul.fill(%s)", code) })
	case "DisplayToClipboard", "AppendToClipboard", "ClearClipboard", "ForceFeedback": // a text and a gamepad's shake, neither kept
		f.notKept(c, fallback)
	case "RemoveExplod":
		// removeExplod.Run (bytecode.go 11529-11548): an id below 0, as with none given, takes them all
		if param(c, "id") == nil {
			f.w.line("e.remove_explods(-1)")
		}
		f.eachParam(c, fallback, []string{"id"}, 'i', func(_, code string) { f.w.line("e.remove_explods(%s)", code) })
	case "MakeDust":
		f.makeDust(c, fallback)
	case "PalFX", "AllPalFX", "BGPalFX":
		f.palfx(c, fallback)
	case "AfterImage":
		f.afterImage(c, fallback)
	case "AfterImageTime":
		// afterImageTime.Run (bytecode.go 7422-7448)
		f.w.line("if e.has_after_image():")
		f.w.ind++
		f.eachParam(c, fallback, []string{"time"}, 'i', func(_, code string) { f.w.line("e.after_image.set_time(%s)", code) })
		f.w.ind--
	case "EnvShake":
		f.envShake(c, fallback)
	case "FallEnvShake":
		f.w.line("e.fall_env_shake()")
	case "HitAdd":
		// hitAdd.Run (bytecode.go 11608-11624): Char.hitAdd
		f.eachParam(c, fallback, []string{"value"}, 'i', func(_, code string) { f.w.line("e.hit_add(%s)", code) })
	case "ChangeAnim", "ChangeAnim2":
		// changeAnim.Run (bytecode.go 5480-5524): elem, if given, then value, which changes the animation
		// (Char.changeAnim) and then, if elem was given, sets the element (Char.setAnimElem). elemtime is IKEMEN GO's
		// only, outside the scope (scope-table.md). changeAnim2.Run (5529-5567) is the same with Char.changeAnim2: an
		// action of the state owner's.
		method := map[string]string{"ChangeAnim": "change_anim", "ChangeAnim2": "change_anim2"}[c.Type]
		change := func(elem string, held ...val) {
			f.value(animExpr(param(c, "value"), c.Type+"'s value"), fallback, func(x val, fb string) {
				anim := fb + ".to_i()"
				if fb == "" {
					anim = f.intOf(x).code
				}
				f.w.line("e.%s(%s)", method, anim)
				if elem != "" {
					f.w.line("e.set_anim_elem(%s)", elem)
				}
				f.release(append(held, x)...)
			})
		}
		p := param(c, "elem")
		if p == nil {
			change("")
			return
		}
		f.value(p.Values[0].Expr, fallback, func(v val, fb string) {
			switch {
			case fb != "":
				change(f.fbLocal(fb + ".to_i()"))
			case v.konst != nil:
				change(f.intOf(v).code)
			default: // read after value is evaluated: a value of its own first
				s := f.store(false, f.intOf(v).code, v)
				change(s.code, s)
			}
		})
	}
}

// superPause writes superPause.Run (bytecode.go 10463-10553): the parameters in stored order, poweradd and sound taking
// effect as they are read, then its spark and Char.setSuperPauseTime. brightness is IKEMEN GO's own, outside the scope
// (scope-table.md); an anim or a sound given without a prefix is a common one (the compiler's prefix f).
func (f *fn) superPause(c *ir.Controller, fallback bool) {
	f.w.line("e.sp_begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "time":
			f.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)
		case "movetime":
			f.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)
		case "pausebg":
			f.list(p, fallback, "b", []string{"e.world.super_pause_bg = %s"}, done)
		case "endcmdbuftime":
			f.list(p, fallback, "i", []string{"e.world.super_end_cmd_buf_time = %s"}, done)
		case "darken":
			f.list(p, fallback, "b", []string{"e.world.super_brightness = 0.5 if %s else 1.0"}, done)
		case "anim":
			f.w.line("e.sp_ffx = %s", textLit(prefixOf(p)))
			f.intParam(p.Values[1].Expr, fallback, func(code string) { f.w.line("e.sp_anim = %s", code); done() })
		case "pos":
			f.list(p, fallback, "fff", []string{"e.sp_pos.x = %s", "e.sp_pos.y = %s", "e.sp_pos.z = %s"}, done)
		case "p2defmul":
			f.list(p, fallback, "f", []string{"e.sp_set_p2_def_mul(%s)"}, done)
		case "poweradd":
			f.list(p, fallback, "i", []string{"e.power_add(%s)"}, done)
		case "unhittable":
			f.list(p, fallback, "b", []string{"e.sp_unhittable = %s"}, done)
		case "sound":
			f.w.line("e.sp_sound_begin()")
			f.w.line("e.snd_ffx = %s", textLit(prefixOf(p)))
			numbers := *p
			numbers.Values = p.Values[1:]
			f.list(&numbers, fallback, "ii", []string{"e.snd_group = %s", "e.snd_number = %s"}, func() {
				f.w.line("e.play_sound()")
				done()
			})
		}
	}, func() { f.w.line("e.super_pause()") })
}

// prefixOf is the prefix an action's or a sound's parameter starts with, the compiler's first value for it
func prefixOf(p *ir.Param) ir.Text {
	if p.Values[0].Text == nil {
		return nil
	}
	return *p.Values[0].Text
}

// animExpr gives an anim parameter's number, refusing an anim from a common file (an F or S prefix).
func animExpr(p *ir.Param, what string) *ir.Node {
	if len(p.Values) != 2 || p.Values[0].Text == nil || len(*p.Values[0].Text) != 0 {
		panic(refusal(what + " from a common file (F prefix)"))
	}
	return p.Values[1].Expr
}

// enter writes a state's entry: its Statedef's parameters, in the order IKEMEN GO's stateDef.Run applies them. The
// state type, move type and physics are in the registry.
func (s *stateEmitter) enter(st *ir.State) (text string, err error) {
	f := newFn(s.ch)
	defer func() {
		if r := recover(); r != nil {
			if r == errFallback { // an entry has no fallback form
				r = refusal("a Statedef parameter past the path budget")
			}
			re, ok := r.(refusal)
			if !ok {
				panic(r)
			}
			err = fmt.Errorf("%s:%d the Statedef: %s", s.src, st.Line, string(re))
		}
	}()
	if why, ok := s.opts.Skip[fmt.Sprintf("%s:%d", s.src, st.Line)]; ok { // its parameters left out, as a controller is
		s.out.Skipped = append(s.out.Skipped, fmt.Sprintf("%s:%d", s.src, st.Line))
		return fmt.Sprintf("\n\nstatic func %s(_e: Entity) -> void:\n\t# The Statedef's parameters, left out of this build: %s\n"+
			"\tpass\n", fnName("enter", st.No), why), nil
	}
	var defaults []string
	for _, p := range st.Def {
		if !p.Written() && len(p.Values) == 1 && p.Values[0].Expr != nil && p.Values[0].Expr.Kind == "Int" &&
			p.Values[0].Expr.Int == 0 {
			defaults = append(defaults, p.Name)
		}
	}
	if len(defaults) > 0 {
		f.w.line("# The Statedef's defaults: %s 0.", strings.Join(defaults, ", "))
	}
	for _, p := range st.Def {
		f.pathsLeft = s.opts.MaxPaths // each parameter its own budget: its splits copy no later one
		var vals []*ir.Node
		for _, v := range p.Values {
			vals = append(vals, v.Expr)
		}
		f.assigned = assignedVars(vals...)
		switch p.Name {
		case "hitcountpersist", "movehitpersist", "hitdefpersist":
			call := map[string]string{"hitcountpersist": "clear_hit_count", "movehitpersist": "clear_move_hit",
				"hitdefpersist": "reset_hit_def"}[p.Name]
			f.lower(p.Values[0].Expr, top, func(v val) {
				switch {
				case v.konst != nil && v.konst.ToB():
				case v.konst != nil:
					f.w.line("StateDef.%s(e)", call)
				default:
					f.w.line("if not %s:", in(boolOf(v), pNot, false))
					f.w.line("\tStateDef.%s(e)", call)
				}
				f.release(v)
			})
		case "velset":
			for i, v := range p.Values {
				f.lower(v.Expr, top, func(x val) {
					f.w.line("e.vel.%s = %s", "xyz"[i:i+1], f.floatOf(x))
					f.release(x)
				})
			}
		case "anim":
			if len(p.Values) != 2 || p.Values[0].Text == nil || len(*p.Values[0].Text) != 0 {
				panic(refusal("an anim from a common file (F prefix)"))
			}
			f.lower(p.Values[1].Expr, top, func(x val) {
				if x.konst == nil || x.konst.ToI() != -1 {
					f.w.line("StateDef.change_anim(e, %s)", f.intOf(x).code)
				}
				f.release(x)
			})
		case "ctrl":
			f.lower(p.Values[0].Expr, top, func(x val) {
				f.w.line("StateDef.set_ctrl(e, %s)", boolOf(x).code)
				f.release(x)
			})
		case "facep2":
			// stateDef.Run (bytecode.go 4914-4917): the value, then shouldFaceP2 (nofacep2 is not ported), then the turn
			f.lower(p.Values[0].Expr, top, func(x val) {
				switch {
				case x.konst != nil && !x.konst.ToB():
				case x.konst != nil:
					f.w.line("if e.should_face_p2():")
					f.w.line("\te.set_facing(-e.facing)")
				default:
					f.w.line("if %s and e.should_face_p2():", in(boolOf(x), pAnd, false))
					f.w.line("\te.set_facing(-e.facing)")
				}
				f.release(x)
			})
		case "sprpriority":
			// stateDef.Run (bytecode.go 4911-4913): the drawing order, and layerNo 0 (there are no layers yet)
			f.lower(p.Values[0].Expr, top, func(x val) {
				f.w.line("e.spr_priority = %s", f.intOf(x).code)
				f.release(x)
			})
		case "juggle":
			// stateDef.Run (bytecode.go 4918-4919): the juggle points the state's attacks cost
			f.lower(p.Values[0].Expr, top, func(x val) {
				f.w.line("e.juggle = %s", f.intOf(x).code)
				f.release(x)
			})
		case "poweradd":
			// stateDef.Run (bytecode.go 4937-4938): Char.powerAdd
			f.lower(p.Values[0].Expr, top, func(x val) {
				f.w.line("e.power_add(%s)", f.intOf(x).code)
				f.release(x)
			})
		default:
			// "file:line the Statedef" in Skip leaves out the Statedef's parameters the backend has no form for, and
			// writes the rest
			if why, ok := s.opts.Skip[fmt.Sprintf("%s:%d the Statedef", s.src, st.Line)]; ok {
				f.w.line("# The Statedef's %s, left out of this build: %s", p.Name, why)
				continue
			}
			panic(refusal("the Statedef parameter " + p.Name + ", not ported yet"))
		}
	}
	var b strings.Builder
	b.WriteString("\n\n")
	cw := &writer{}
	comments(cw, st.Header, s.src, st.Line, st.DefSource)
	for _, l := range cw.lines {
		b.WriteString(l + "\n")
	}
	fmt.Fprintf(&b, "static func %s(e: Entity) -> void:\n", fnName("enter", st.No))
	if len(f.w.lines) == 0 {
		b.WriteString("\tpass\n")
	}
	f.writeBody(&b) // its scratch and redirect targets, as a state's function declares them, then its lines
	return b.String(), nil
}

// constantsFile writes the character's constants, as IKEMEN GO loads them (ir-spec.md section 2): before the scale
// const() applies to the ones it marks; and its constants table, which the runtime reads where IKEMEN GO's own code
// does (gi().constants).
func constantsFile(name, defName, author string, palettes []bool, c *ir.Constants, mugen [2]uint16, ikemen [3]uint16,
	leftOut map[int32]string) ([]byte, error) {
	var vals, scaled, table strings.Builder
	for _, v := range c.Values {
		switch {
		case v.Int != nil:
			fmt.Fprintf(&vals, "\t%q: %d,\n", v.Name, *v.Int)
		case v.Float != nil:
			fmt.Fprintf(&vals, "\t%q: %s,\n", v.Name, floatLit(float32(*v.Float)))
		default:
			return nil, fmt.Errorf("the constant %s has no value", v.Name)
		}
		if v.Scaled {
			fmt.Fprintf(&scaled, "\t%q,\n", v.Name)
		}
	}
	var names []string
	for k := range c.Table {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Fprintf(&table, "\t%q: %s,\n", k, floatLit(float32(c.Table[k])))
	}
	floats, err := floatVars(vals.String() + table.String())
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("# The constants of the character " + name + ", as IKEMEN GO loads them from its files. Generated by\n")
	b.WriteString("# vibugen.\n")
	if floats != "" || strings.Contains(vals.String()+table.String(), "Support.") {
		fmt.Fprintf(&b, "const Support = preload(\"%score/support.gd\")\n", runtimeRoot)
	}
	if floats != "" {
		b.WriteString("\n" + floats)
	}
	fmt.Fprintf(&b, "\nconst LOCALCOORD := Vector2i(%d, %d)\n", c.Localcoord[0], c.Localcoord[1])
	b.WriteString("\n# The .def's name, lowercased as IKEMEN GO does at load (gi().nameLow, strings.ToLower, char.go 3851), which\n")
	b.WriteString("# P2Name compares.\n")
	fmt.Fprintf(&b, "const NAME_LOW := %s\n", textLit(ir.Text(strings.ToLower(defName))))
	b.WriteString("\n# Its author, lowercased in the same way (gi().authorLow, char.go 3853), which AuthorName compares.\n")
	fmt.Fprintf(&b, "const AUTHOR_LOW := %s\n", textLit(ir.Text(strings.ToLower(author))))
	b.WriteString("\n# For palette number n+1, whether the character has it (gi().palInfo's exists, after Char.loadPalettes), which\n")
	b.WriteString("# the palette a match asks for falls back on (char.go 4530-4551).\n")
	var exists []string
	for _, e := range palettes {
		exists = append(exists, strconv.FormatBool(e))
	}
	fmt.Fprintf(&b, "const PALETTE_EXISTS := [%s]\n", strings.Join(exists, ", "))
	b.WriteString("\n# The states this build left units out of because the run it was made for does not enter them: entering one\n")
	b.WriteString("# halts the world (Options.LeftOutStates). A real build has none.\n")
	var nos []int
	for no := range leftOut {
		nos = append(nos, int(no))
	}
	sort.Ints(nos)
	b.WriteString("const LEFT_OUT := {")
	for i, no := range nos {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%d: %s", no, textLit(ir.Text(leftOut[int32(no)])))
	}
	b.WriteString("}\n")
	b.WriteString("\n# The .def's mugenversion and ikemenversion, as IKEMEN GO's loader reads them (gi().mugenver, ikemenver).\n")
	fmt.Fprintf(&b, "const MUGEN_VERSION := [%d, %d]\nconst IKEMEN_VERSION := [%d, %d, %d]\n", mugen[0], mugen[1],
		ikemen[0], ikemen[1], ikemen[2])
	b.WriteString("\nstatic var VALUES := {\n" + vals.String() + "}\n")
	b.WriteString("\n# The constants const() multiplies by (320 / the owner's localcoord) / the reader's local scale.\n")
	b.WriteString("const SCALED := [\n" + scaled.String() + "]\n")
	b.WriteString("\n# The constants table, by name: the engine's defaults, the configuration's common constant files, then the\n")
	b.WriteString("# character's [Constants].\n")
	b.WriteString("static var TABLE := {\n" + table.String() + "}\n")
	return []byte(b.String()), nil
}

// changeState writes ChangeState or SelfState: value, ctrl, then anim, each evaluated in that order, then
// StateRunner.change_state, into owner's states ("" for the state owner's), and the state's run ends. Only a := in ctrl
// or anim could change a value read before it: a variable the controller assigns is read into a slot (fn.assigned), and
// a := gives its stored value itself (fn.assign), so each value is as it was when evaluated. When Random is ported, the
// order of the draws matters too: value, ctrl, then anim, as here.
func (f *fn) changeState(c *ir.Controller, fallback bool, owner string) {
	type part struct {
		name string
		n    *ir.Node
	}
	parts := []part{{"value", param(c, "value").Values[0].Expr}}
	if p := param(c, "ctrl"); p != nil {
		parts = append(parts, part{"ctrl", p.Values[0].Expr})
	}
	if p := param(c, "anim"); p != nil {
		parts = append(parts, part{"anim", animExpr(p, c.Type+"'s anim")})
	}
	got := map[string]string{}
	var held []val
	var next func(int)
	next = func(i int) {
		if i == len(parts) {
			args := []string{"e", got["value"]}
			anim, ctrl := got["anim"], got["ctrl"]
			if anim == "" && (ctrl != "" || owner != "") {
				anim = "-1"
			}
			if ctrl == "" && owner != "" {
				ctrl = "-1"
			}
			for _, a := range []string{anim, ctrl, owner} {
				if a != "" {
					args = append(args, a)
				}
			}
			f.w.line("StateRunner.change_state(%s)", strings.Join(args, ", "))
			f.release(held...)
			f.w.line("return true")
			return
		}
		f.value(parts[i].n, fallback, func(v val, fb string) {
			code := fb + ".to_i()"
			if fb == "" {
				code = f.intOf(v).code
			}
			got[parts[i].name] = code
			held = append(held, v)
			next(i + 1)
			held = held[:len(held)-1]
		})
	}
	next(0)
}
