package main

// vibugen-cns: IKEMEN GO's character compiler and asset readers, run with no window, GPU or audio
// device. It compiles one character, decodes every compiled state into trees, encodes them again and
// compares the bytes with what IKEMEN GO compiled. IKEMEN GO's compiler keeps global state, so one
// character per process.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"vibugen/compiler/ir"
)

var vgUsed = map[string]int{} // opcode name -> how many times the lifter met it

func main() {
	outPath := flag.String("out", "", "write the decoded character here as JSON")
	textPath := flag.String("text", "", "write the decoded states here as text, one s-expression per value")
	assetDir := flag.String("assets", "", "write the decoded animations, sprites, palettes and sounds into this folder")
	opcodes := flag.Bool("opcodes", false, "list the opcodes the character uses")
	mutate := flag.Bool("mutate", false, "check the round trip: break each tree and controller in turn and count what it catches")
	selfcheck := flag.Bool("selfcheck", false, "check the generated tables and exit")
	irPath := flag.String("ir", "", "write the character's IR (vibugen/compiler/ir) here as JSON")
	engineDir := flag.String("engine", "", "the engine's folder: IKEMEN GO looks files up in it and in its data/ (default: the working folder)")
	configPath := flag.String("config", "", "the configuration the engine runs with, layered over IKEMEN GO's defaults (for the checks, the pin: oracle/config/config.ini)")
	hashes := flag.String("hashes", "", "a SHA-256 list (oracle/config/release.sha256) every common file in the engine's folder must match")
	dropStates := flag.String("drop-states", "", "overlay: ZSS entries of [Common] States to remove, comma-separated")
	stcommon := flag.String("stcommon", "", "overlay: the CNS file that stands in where a character's stcommon lookup ends at a ZSS file")
	irMutate := flag.Bool("irmutate", false, "check the IR's round trip: change one name, kind or form at a time and count what the bytes catch")
	flag.Parse()
	vgInitParams()
	if *selfcheck {
		vgSelfCheck()
		return
	}
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: vibugen-cns [-engine folder] -config config.ini [-hashes list] [-drop-states a.zss,...] [-stcommon file.cns] [-out char.json] [-ir char.ir.json] [-text char.txt] [-assets dir] [-mutate] [-irmutate] [-opcodes] <char.def>")
		os.Exit(2)
	}
	def := flag.Arg(0)
	var drop []string
	for _, d := range strings.Split(*dropStates, ",") {
		if d = strings.TrimSpace(d); d != "" {
			drop = append(drop, d)
		}
	}
	eng, err := vgReadEngine(*engineDir, *configPath, *hashes, drop, *stcommon)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	r, err := vgRun(def, *mutate, eng)
	fmt.Println(eng.Overlay())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *outPath != "" {
		if err := os.WriteFile(*outPath, r.JSON, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
	if *irPath != "" && r.IR != nil {
		if err := os.WriteFile(*irPath, r.IR, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
	if *textPath != "" {
		if err := os.WriteFile(*textPath, []byte(vgListing(r.Character)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
	if *assetDir != "" {
		vgAssets(def, *assetDir, eng)
	}
	st := r.Stats
	fmt.Printf("states=%d controllers=%d null=%d exprs=%d text_values=%d unnamed_params=%d index_gaps=%d index_shared=%d commands=%d bytes_compared=%d differences=%d\n",
		st.States, st.Controllers, st.Null, st.Exprs, st.TextValues, st.Unnamed, st.IndexGaps, st.IndexShared,
		len(r.Character.Commands), r.Compared, len(r.Diffs))
	for k, d := range r.Diffs {
		if k == 20 {
			fmt.Printf("  ... %d more\n", len(r.Diffs)-k)
			break
		}
		fmt.Println("  " + d)
	}
	if r.IRErr != nil {
		fmt.Println("ir: " + r.IRErr.Error())
	} else {
		fmt.Printf("%s; bytes_compared=%d differences=%d\n", r.IRStats, r.IRCompared, len(r.IRDiffs))
		for k, d := range r.IRDiffs {
			if k == 20 {
				fmt.Printf("  ... %d more\n", len(r.IRDiffs)-k)
				break
			}
			fmt.Println("  ir: " + d)
		}
	}
	if *opcodes {
		var names []string
		for n := range vgUsed {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Printf("  %-28s %d\n", n, vgUsed[n])
		}
	}
	missed := 0
	if *irMutate && r.IRErr == nil {
		var irc ir.Character
		if err := json.Unmarshal(r.IR, &irc); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		pool := make([]string, len(r.Character.StringPool))
		for i, s := range r.Character.StringPool {
			pool[i] = string(s)
		}
		if m := vgPrintIRTally(vgIRMutate(&irc, pool)); m > 0 {
			fmt.Printf("ir mutations missed: %d\n", m)
			missed += m
		}
	}
	if *mutate {
		if m := vgPrintTally(r.Tally); m > 0 {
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
	if len(r.Diffs) > 0 || missed > 0 || r.IRErr != nil || len(r.IRDiffs) > 0 || out > 0 {
		os.Exit(1)
	}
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
	Scope []vgScopeUse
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
	constants, err := vgPrepare(cdef, eng)
	if err != nil {
		return nil, fmt.Errorf("driver: %w", err)
	}
	states, err := newCharCompiler().Compile(pn, cdef, constants)
	if err != nil {
		return nil, fmt.Errorf("compile: %w", err)
	}
	pool := sys.stringPool[pn].List
	ch := &vgCharacter{Def: def, MugenVersion: sys.cgi[pn].mugenver, IkemenVersion: sys.cgi[pn].ikemenver}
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
	r.IR, r.IRStats, r.IRDiffs, r.IRCompared, r.IRErr = vgIRRoundTrip(states, cl, pool, &back)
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
func vgSelfCheck() {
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
				fmt.Printf("  %s reuses %d parameter ids of %s: %v\n", t, len(both), b, both)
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
		fmt.Println("  no such opcode: " + b)
	}
	fmt.Printf("selfcheck: %d derived controller types, %d with reused ids; %d opcodes, %d irregular; %d hand fixes naming no opcode\n",
		len(types), overlaps, ops, odd, len(bad))
}

// chk is defined in IKEMEN GO's main.go, which the cut leaves out.
func chk(err error) {
	if err != nil {
		panic(err)
	}
}
