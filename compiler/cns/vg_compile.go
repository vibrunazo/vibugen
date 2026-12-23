//go:build go1.22

// Package cns is IKEMEN GO's character compiler and asset readers, cut out of the engine (cut/cut.sh) and run with no
// window, GPU or audio device, with vibugen's decoder around them. Compile compiles one MUGEN character as IKEMEN GO
// v1.0.0 does, decodes every compiled state and command into trees, encodes them again and compares the bytes with
// what IKEMEN GO compiled, lifts the trees to the IR (vibugen/compiler/ir) and lowers that back to the same bytes, and
// checks the character's own files against the scope (docs/scope-table.md). IKEMEN GO's compiler keeps global state,
// so a process compiles one character: a second Compile fails, and a program that compiles several characters runs
// itself once for each (compiler/cmd/vibugen).
package cns

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"vibugen/compiler/ir"
)

var vgUsed = map[string]int{} // opcode name -> how many times the lifter met it

var vgInitOnce sync.Once

// Engine is the engine's folder and configuration, as IKEMEN GO reads them, that a character is compiled under.
type Engine struct{ e *vgEngine }

// ReadEngine reads the engine's folder (root; "" is the working folder) and the configuration the engine runs with,
// layered over IKEMEN GO's defaults. hashes, if given, is a SHA-256 list every common file in the folder must match.
// drop and stcommon are the run's overlay: ZSS entries of [Common] States to remove, and the CNS file that stands in
// where a character's stcommon lookup ends at a ZSS file.
func ReadEngine(root, config, hashes string, drop []string, stcommon string) (*Engine, error) {
	vgInitOnce.Do(vgInitParams)
	e, err := vgReadEngine(root, config, hashes, drop, stcommon)
	if err != nil {
		return nil, err
	}
	return &Engine{e}, nil
}

// Overlay describes what the run's overlay changed in the configuration.
func (e *Engine) Overlay() string { return e.e.Overlay() }

// Result is one character, compiled, decoded and checked.
type Result struct {
	JSON  []byte     // the decoded character, as JSON
	IR    []byte     // the character's IR (vibugen/compiler/ir), as JSON; nil if lifting failed
	Scope []ScopeUse // each use, in the character's own files, outside MUGEN 1.1's documentation
	// The compiled states as IKEMEN GO's compiler emitted them, as JSON: each state's block and Statedef, each
	// controller's trigger and packed parameter list, in base64, with the operations each expression uses
	Bytecode []byte
	r        *vgResult
}

var vgCompiled bool

// Compile compiles the character a .def file names with IKEMEN GO's compiler, under the engine, and checks the
// decode, the IR and the scope. With mutate it also breaks each tree and controller in turn and counts what the round
// trip catches (MutationReport). Once per process: a second call fails.
func Compile(def string, eng *Engine, mutate bool) (*Result, error) {
	if vgCompiled {
		return nil, errors.New("cns: one compile per process: IKEMEN GO's compiler keeps global state")
	}
	vgCompiled = true
	vgInitOnce.Do(vgInitParams)
	r, err := vgRun(def, mutate, eng.e)
	if err != nil {
		return nil, err
	}
	return &Result{JSON: r.JSON, IR: r.IR, Scope: r.Scope, Bytecode: r.Bytecode, r: r}, nil
}

// Failed says whether a check of the compile failed: a difference in the decoder's round trip or the IR's, or an IR
// that could not be made.
func (r *Result) Failed() bool {
	return len(r.r.Diffs) > 0 || r.r.IRErr != nil || len(r.r.IRDiffs) > 0
}

// Listing is the decoded states as text, one s-expression per value, for reading.
func (r *Result) Listing() string { return vgListing(r.r.Character) }

// Report writes what the compile found: its counts, the round trip's differences (the first 20), and the IR's.
func (r *Result) Report(w io.Writer) {
	st := r.r.Stats
	fmt.Fprintf(w, "states=%d controllers=%d null=%d exprs=%d text_values=%d unnamed_params=%d index_gaps=%d index_shared=%d commands=%d bytes_compared=%d differences=%d\n",
		st.States, st.Controllers, st.Null, st.Exprs, st.TextValues, st.Unnamed, st.IndexGaps, st.IndexShared,
		len(r.r.Character.Commands), r.r.Compared, len(r.r.Diffs))
	for k, d := range r.r.Diffs {
		if k == 20 {
			fmt.Fprintf(w, "  ... %d more\n", len(r.r.Diffs)-k)
			break
		}
		fmt.Fprintln(w, "  "+d)
	}
	if r.r.IRErr != nil {
		fmt.Fprintln(w, "ir: "+r.r.IRErr.Error())
		return
	}
	fmt.Fprintf(w, "%s; bytes_compared=%d differences=%d\n", r.r.IRStats, r.r.IRCompared, len(r.r.IRDiffs))
	for k, d := range r.r.IRDiffs {
		if k == 20 {
			fmt.Fprintf(w, "  ... %d more\n", len(r.r.IRDiffs)-k)
			break
		}
		fmt.Fprintln(w, "  ir: "+d)
	}
}

// MutationReport writes, for a compile made with mutate, what each kind of breakage applied and caught, and returns how
// many the round trip missed.
func (r *Result) MutationReport(w io.Writer) (missed int) {
	if r.r.Tally == nil {
		return 0
	}
	return vgPrintTally(w, r.r.Tally)
}

// IRMutate changes one name, kind or form of the IR at a time, writes what the bytes caught, and returns how many
// changes they missed. With no IR it does nothing.
func (r *Result) IRMutate(w io.Writer) (missed int, err error) {
	if r.r.IRErr != nil {
		return 0, nil
	}
	var irc ir.Character
	if err := json.Unmarshal(r.r.IR, &irc); err != nil {
		return 0, err
	}
	pool := make([]string, len(r.r.Character.StringPool))
	for i, s := range r.r.Character.StringPool {
		pool[i] = string(s)
	}
	return vgPrintIRTally(w, vgIRMutate(&irc, pool)), nil
}

// WriteAssets writes the character's decoded animations, sprites, palettes and sounds into a folder, as the engine
// reads them.
func WriteAssets(def, dir string, eng *Engine) { vgAssets(def, dir, eng.e) }

// DecodeAssets decodes the character's sprites, and the palettes a match draws them with, as the engine reads them
// from its folder. Unlike Compile it keeps no state, so a process may call it for any number of characters.
func DecodeAssets(def string, eng *Engine) (*Assets, error) {
	cdef, restore, err := vgEnter(def, eng.e)
	defer restore()
	if err != nil {
		return nil, err
	}
	sff, a, err := vgSprites(cdef, eng.e.Language, eng.e.PaletteMax)
	if err != nil {
		return nil, err
	}
	files := vgFiles(cdef, eng.e.Language)
	if a.Sounds, err = vgSounds(cdef, files); err != nil {
		return nil, err
	}
	anims, _, err := vgAnims(cdef, files, sff, vgAirFiles(cdef, eng.e))
	for _, an := range anims {
		file := an.file
		if rel, err := filepath.Rel(filepath.Dir(cdef), file); err == nil {
			file = rel
		}
		a.Anims = append(a.Anims, AssetAnim{No: an.No, Frames: an.Frames, File: filepath.ToSlash(file), Common: an.common,
			Loopstart: an.Loopstart, Totaltime: an.Totaltime, Looptime: an.Looptime, Prelooptime: an.Prelooptime})
	}
	return a, err
}

// WriteOpcodeUse writes the opcodes the lifter met, with how many times.
func WriteOpcodeUse(w io.Writer) {
	var names []string
	for n := range vgUsed {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(w, "  %-28s %d\n", n, vgUsed[n])
	}
}

// SelfCheck checks the generated tables and writes what it found.
func SelfCheck(w io.Writer) {
	vgInitOnce.Do(vgInitParams)
	vgSelfCheck(w)
}

// vgResult is one character, decoded and checked.
type vgResult struct {
	Character *vgCharacter
	JSON      []byte // the decoded character as written to -out
	Stats     vgStats
	Diffs     []string
	Compared  int
	Tally     map[string]*vgTally // with mutate
	// The IR's round trip: its JSON, what lowering took from provenance, and the differences from the compiled bytes.
	IR         []byte
	IRStats    *vgLowerStats
	IRDiffs    []string
	IRCompared int
	IRErr      error
	// The uses outside MUGEN 1.1's documentation in the character's own files (vg_scope.go)
	Scope []ScopeUse
	// The compiled states as the compiler emitted them (vg_bytecode.go), as JSON
	Bytecode []byte
}

// vgRun compiles one character with IKEMEN GO's compiler, decodes it and checks the decode by encoding
// it again. The round trip is made from the JSON, so it checks what a later stage reads.
func vgRun(def string, mutate bool, eng *vgEngine) (*vgResult, error) {
	pn := 0
	sys.chars[pn] = []*Char{{}}
	sys.stringPool[pn] = *NewStringPool()
	cdef, restore, err := vgEnter(def, eng)
	defer restore()
	if err != nil {
		return nil, fmt.Errorf("driver: %w", err)
	}
	constants, err := vgPrepare(cdef, eng, sys.chars[pn][0])
	if err != nil {
		return nil, fmt.Errorf("driver: %w", err)
	}
	states, err := newCharCompiler().Compile(pn, cdef, constants)
	if err != nil {
		return nil, fmt.Errorf("compile: %w", err)
	}
	pool := sys.stringPool[pn].List
	name, author := vgDefInfo(cdef)
	ch := &vgCharacter{Def: def, Name: name, Author: author, MugenVersion: sys.cgi[pn].mugenver, IkemenVersion: sys.cgi[pn].ikemenver}
	// the palettes it has, as a match's Char.loadPalettes leaves them (vgPalettes, with the SFF read as the engine does)
	if _, a, err := vgSprites(cdef, eng.Language, eng.PaletteMax); err != nil {
		return nil, fmt.Errorf("palettes: %w", err)
	} else {
		ch.PaletteExists = a.PaletteTable.Exists
	}
	for _, s := range pool {
		ch.StringPool = append(ch.StringPool, vgText(s))
	}
	r := &vgResult{}
	if ch.States, err = vgDecodeStates(states, pool, &r.Stats); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if cl := sys.chars[pn][0].cmd; len(cl) > pn {
		if ch.Commands, err = vgDecodeCommands(&cl[pn]); err != nil {
			return nil, fmt.Errorf("commands: %w", err)
		}
	}
	for _, s := range vgCmdSettingSecs {
		vs := vgCmdSettings{Kind: s.kind, Applied: s.applied, File: s.src.file, Line: s.src.line}
		for _, k := range s.src.keys {
			vs.Source = append(vs.Source, vgSrcLine{Key: k.name, Line: k.line, Text: vgText(k.text), Kept: k.kept, Read: k.read})
		}
		ch.CommandSettings = append(ch.CommandSettings, vs)
	}
	if r.JSON, err = json.Marshal(ch); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	var back vgCharacter
	if err := json.Unmarshal(r.JSON, &back); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	r.Character = &back
	cl := &sys.chars[pn][0].cmd[pn]
	r.Diffs, r.Compared = vgRoundTrip(states, cl, pool, &back)
	if r.Bytecode, err = vgBytecode(states, pool, &back); err != nil {
		return nil, err
	}
	r.IR, r.IRStats, r.IRDiffs, r.IRCompared, r.IRErr = vgIRRoundTrip(states, cl, pool, &back, vgIRConstants(sys.chars[pn][0], constants))
	if r.IRErr == nil {
		var irc ir.Character
		if err := json.Unmarshal(r.IR, &irc); err != nil {
			return nil, fmt.Errorf("ir: %w", err)
		}
		r.Scope = vgScopeCheck(&irc)
	}
	if mutate {
		r.Tally = vgMutate(states, pool, &back)
	}
	return r, nil
}

// vgListing writes the decoded states as text, for reading.
func vgListing(ch *vgCharacter) string {
	var sb strings.Builder
	params := func(indent string, ps []vgParam) {
		for _, p := range ps {
			sb.WriteString(indent + p.Name + " =")
			for k, v := range p.Values {
				if k > 0 {
					sb.WriteString(",")
				}
				if v.Text != nil {
					sb.WriteString(" " + fmt.Sprintf("%q", string(*v.Text)))
				} else {
					sb.WriteString(" " + v.Expr.String())
				}
			}
			if p.Key != "" {
				fmt.Fprintf(&sb, "  ; %s, line %d", p.Key, p.Line)
			} else {
				sb.WriteString("  ; stored by the compiler")
			}
			sb.WriteString("\n")
		}
	}
	// the source's trigger lines, and its keys that were repeated or that nothing read
	source := func(indent string, src []vgSrcLine) {
		var trig, rep, unread []string
		for _, k := range src {
			at := fmt.Sprintf("%s (line %d)", k.Key, k.Line)
			switch {
			case strings.HasPrefix(k.Key, "trigger"):
				trig = append(trig, at)
			case !k.Kept:
				rep = append(rep, at)
			case !k.Read && k.Key != "type" && k.Key != "persistent" && k.Key != "ignorehitpause":
				unread = append(unread, at)
			}
		}
		for _, l := range []struct {
			what  string
			lines []string
		}{{"trigger lines", trig}, {"repeated, not kept", rep}, {"not read", unread}} {
			if len(l.lines) > 0 {
				sb.WriteString(indent + "; " + l.what + ": " + strings.Join(l.lines, ", ") + "\n")
			}
		}
	}
	for _, s := range ch.States {
		fmt.Fprintf(&sb, "[Statedef %d] statetype=%d movetype=%d physics=%d counters=%d ignorehitpause=%d\n",
			s.No, s.StateType, s.MoveType, s.Physics, s.Counters, s.Block.IgnoreHitPause)
		params("  ", s.Def)
		source("  ", s.DefSource)
		for _, c := range s.Controllers {
			fmt.Fprintf(&sb, "  [%s] %s:%d index=%d persistent=%d ignorehitpause=%d/%v\n",
				c.Type, c.File, c.Line, c.PersistentIndex, c.Persistent, c.IgnoreHitPause, c.CtrlsIgnoreHitPause)
			sb.WriteString("    trigger = " + c.Trigger.String() + "\n")
			source("    ", c.Source)
			params("    ", c.Params)
		}
	}
	return sb.String()
}

// vgSelfCheck looks for ways the generated tables could mislabel something.
func vgSelfCheck(w io.Writer) {
	// a controller type declared from another one must not reuse its parameter ids
	var types []string
	for t := range vgBase {
		types = append(types, t)
	}
	sort.Strings(types)
	overlaps := 0
	for _, t := range types {
		for b := vgBase[t]; b != ""; b = vgBase[b] {
			var both []string
			for id, n := range vgParams[t] {
				if bn, ok := vgParams[b][id]; ok {
					both = append(both, fmt.Sprintf("%d:%s/%s", id, n, bn))
				}
			}
			if len(both) > 0 {
				sort.Strings(both)
				if len(both) > 4 {
					both = append(both[:4], "...")
				}
				fmt.Fprintf(w, "  %s reuses %d parameter ids of %s: %v\n", t, len(both), b, both)
				overlaps++
			}
		}
	}
	ops, odd := 0, 0
	for _, fam := range vgOps {
		for _, e := range fam {
			ops++
			if e.odd {
				odd++
			}
		}
	}
	vgOpTable() // panics if two opcodes share a name
	bad := vgCheckFixes()
	for _, b := range bad {
		fmt.Fprintln(w, "  no such opcode: "+b)
	}
	fmt.Fprintf(w, "selfcheck: %d derived controller types, %d with reused ids; %d opcodes, %d irregular; %d hand fixes naming no opcode\n",
		len(types), overlaps, ops, odd, len(bad))
}

// chk is defined in IKEMEN GO's main.go, which the cut leaves out.
func chk(err error) {
	if err != nil {
		panic(err)
	}
}

// vgDefInfo is the .def's name and author as Char.load reads them (char.go 3833-3846): the first [Info] section's,
// their quotes removed by getText, and kept as written when it has none. Written for vibugen.
func vgDefInfo(def string) (name, author string) {
	str, err := LoadText(def)
	if err != nil {
		return "", ""
	}
	lines, lnidx := SplitAndTrim(str, "\n"), 0
	for lnidx < len(lines) {
		is, section, _ := ReadIniSection(lines, &lnidx)
		if section == "info" {
			name, _, _ = is.getText("name")
			author, _, _ = is.getText("author")
			return name, author
		}
	}
	return "", ""
}
