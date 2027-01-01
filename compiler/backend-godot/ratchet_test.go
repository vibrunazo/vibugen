//go:build go1.22

package godot

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/ir"
)

// persistenceKey stands for checkBlock's refusal, which carries the numbers it found.
const persistenceKey = "persistence the backend cannot write: a state's own other than 1, or a controller's with no counter"

// censusReasons gives, for each unit of a character's own states (a controller, "file:line", or a state's own entry,
// "file:line the Statedef" or "the state"; Emit writes no other state), every reason the backend has no form for it: what the character writes, dead
// branches included, through the backend's own gates (actionRefusal, loweredKinds, trigRefusal, redirectRefusal,
// checkBlock, enter) and its own lowering of each expression alone, which catches what depends on context.
func censusReasons(ch *ir.Character) map[string]map[string]bool {
	facts := factsOf(ch)
	out := map[string]map[string]bool{}
	add := func(unit, why string) {
		if out[unit] == nil {
			out[unit] = map[string]bool{}
		}
		if why != "" {
			out[unit][why] = true
		}
	}
	for si := range ch.States {
		st := &ch.States[si]
		if st.Origin != "character" {
			continue
		}
		src := path.Base(strings.ReplaceAll(st.File, "\\", "/"))
		if st.No >= 0 {
			unit := fmt.Sprintf("%s:%d the Statedef", src, st.Line)
			add(unit, "")
			for _, p := range st.Def {
				one := *st
				one.Def = []ir.Param{p}
				e := &stateEmitter{opts: &Options{FileName: func(p string) string { return path.Base(p) }, MaxPaths: 4},
					out: &Output{Files: map[string][]byte{}}, src: src, ch: facts}
				if _, err := e.enter(&one); err != nil {
					add(unit, refusalText(err.Error()))
				}
				for _, v := range p.Values {
					exprReasons(v.Expr, facts, func(w string) { add(unit, w) })
				}
			}
		}
		if checkBlock(st.Block, "the state") != "" {
			add(fmt.Sprintf("%s:%d the state", src, st.Line), persistenceKey)
		}
		for ci := range st.Controllers {
			c := &st.Controllers[ci]
			unit := fmt.Sprintf("%s:%d", src, c.Line)
			add(unit, "")
			if checkBlock(c.Block, "the controller") != "" {
				add(unit, persistenceKey)
			}
			for _, why := range actionReasons(c) {
				add(unit, why)
			}
			if c.Type == "VarSet" {
				for _, name := range []string{"index", "varType", "sctrltype"} {
					p := param(c, name)
					if p == nil || len(p.Values) != 1 || p.Values[0].Expr == nil || p.Values[0].Expr.Kind != "Int" {
						add(unit, "the parameter "+name+" is not a constant int")
					} else if name == "sctrltype" && p.Values[0].Expr.Int != 0 {
						add(unit, "VarAdd, or a VarSet of the parent's or the root's variable")
					}
				}
			}
			exprReasons(c.Trigger, facts, func(w string) { add(unit, w) })
			for _, p := range c.Params {
				for _, v := range p.Values {
					if (c.Type == "StateTypeSet" || c.Type == "AssertSpecial" || c.Type == "HitDef" || c.Type == "HitBy" ||
						c.Type == "NotHitBy" || c.Type == "HitOverride" || c.Type == "ReversalDef" || c.Type == "Explod" || c.Type == "ModifyExplod" || c.Type == "Trans" || c.Type == "Projectile" || c.Type == "Helper" || c.Type == "AfterImage" || c.Type == "BindToTarget") && v.Expr != nil && v.Expr.Kind == "Flags" {
						continue // a constant flag, which the controller writes as it stands (its refusal is the action's)
					}
					exprReasons(v.Expr, facts, func(w string) { add(unit, w) })
				}
			}
		}
	}
	return out
}

// actionReasons is every reason actionRefusal has against a controller: actionRefusal returns at the first, so each
// parameter is judged alone, and the controller's type with none.
func actionReasons(c *ir.Controller) []string {
	seen, out := map[string]bool{}, []string{}
	for i := -1; i < len(c.Params); i++ {
		one := *c
		one.Params = nil
		if i >= 0 {
			one.Params = c.Params[i : i+1]
		}
		if why := actionRefusal(&one); why != "" && !seen[why] {
			seen[why] = true
			out = append(out, why)
		}
	}
	return out
}

// TestCensusEveryReason: a controller with two refusals has both in the census. The build stops at the first, and until
// 2026-12-22 the census did too: Bola's guardsound hid its hit sparks. The two names are no parameter's, so that no
// port takes their refusal away.
func TestCensusEveryReason(t *testing.T) {
	number := func(n int64) []ir.Value { return []ir.Value{{Expr: &ir.Node{Kind: "Int", Int: n}}} }
	hd := ir.Controller{Type: "HitDef", Line: 5, Params: []ir.Param{{Name: "refused_one", Values: number(6)},
		{Name: "refused_two", Values: number(2)}}}
	ch := &ir.Character{States: []ir.State{{No: 200, Origin: "character", File: "a.cns", Line: 1,
		Controllers: []ir.Controller{hd}}}}
	got := censusReasons(ch)["a.cns:5"]
	for _, name := range []string{"refused_one", "refused_two"} {
		one := hd
		for _, p := range hd.Params {
			if p.Name == name {
				one.Params = []ir.Param{p}
			}
		}
		if why := actionRefusal(&one); why == "" || !got[why] {
			t.Errorf("the census of a HitDef with two refusals lacks %s's: %q; it has %v", name, why, got)
		}
	}
}

// refusalText is a refusal's own text, without the "<where>: " the build puts before it.
func refusalText(s string) string {
	for _, pre := range []string{" the Statedef: ", " the state: ", " the controller: "} {
		if i := strings.Index(s, pre); i >= 0 {
			s = s[i+len(pre):]
			break
		}
	}
	if strings.HasPrefix(s, "persistent ") {
		return persistenceKey
	}
	return s
}

// exprReasons adds every reason in an expression: each node the gates refuse, wherever it stands, and the first
// refusal the backend's lowering of the whole expression meets (what depends on where a node stands: an index or an
// enemy that is not a constant, a store under a redirect, a literal out of range).
func exprReasons(n *ir.Node, ch charFacts, add func(string)) {
	if n == nil {
		return
	}
	var walk func(n *ir.Node, redirected bool)
	walk = func(n *ir.Node, redirected bool) {
		if n == nil {
			return
		}
		switch n.Kind {
		case "Trigger":
			add(trigRefusal(n))
		case "Redirect":
			add(redirectRefusal(n, redirected))
			for _, k := range n.Kids {
				walk(k, redirected)
			}
			if b := n.Body; b != nil {
				switch b.Kind {
				case "InCaller":
					for _, k := range b.Kids {
						walk(k, true)
					}
				case "RunIn":
					if len(b.Kids) != 1 {
						add("a redirected run of more than one expression")
					}
					for _, k := range b.Kids {
						walk(k, true)
					}
				case "CallerArgs":
					add("a redirected trigger's arguments")
				default:
					walk(b, true)
				}
			}
			return
		case "Assign":
			if redirected {
				add(":= under a redirect")
			}
		}
		if !loweredKinds[n.Kind] {
			add("the expression form " + n.Kind)
		}
		for _, k := range n.Kids {
			walk(k, redirected)
		}
	}
	walk(n, false)
	var lower func(n *ir.Node)
	lower = func(n *ir.Node) {
		if n == nil {
			return
		}
		f := newFn(ch)
		_, err := f.attempt("x", func() error {
			// the build's budget (Options.MaxPaths): with none, the lowering splits without limit, which on a trigger
			// of many conditions grows exponentially (Axel's state -1 never ended); past it the build writes the fallback
			f.pathsLeft = defaultMaxPaths
			f.lower(n, top, func(v val) { f.release(v) })
			return nil
		})
		if errors.Is(err, errFallback) { // what stands past the budget was not looked at: each part by itself
			if n.Body != nil {
				for _, k := range n.Body.Kids {
					lower(k)
				}
			}
			for _, k := range n.Kids {
				lower(k)
			}
		} else if err != nil {
			add(strings.TrimPrefix(err.Error(), "x: "))
		}
	}
	lower(n)
}

// buildRefusal is one refusal the build reports: the unit and the first reason.
var buildRefusal = regexp.MustCompile(`^(\S+:\d+) (the Statedef|the state|the controller|\S+): (.*)$`)

// firstReasons runs the build and gives each refused unit's first reason, and the units it wrote.
func firstReasons(t *testing.T, ch *ir.Character, name string) map[string]string {
	t.Helper()
	out, err := Emit(ch, name, Options{})
	if err != nil && !errors.Is(err, ErrRefused) {
		t.Fatal(err)
	}
	first := map[string]string{}
	for _, r := range out.Refusals {
		m := buildRefusal.FindStringSubmatch(r)
		if m == nil || strings.Contains(r, "not ported yet [") { // the kind-1 refusals: a command or an animation's
			continue
		}
		unit := m[1]
		if m[2] == "the Statedef" || m[2] == "the state" {
			unit += " " + m[2]
		}
		if _, dup := first[unit]; dup {
			t.Fatalf("%s: refused twice", unit)
		}
		first[unit] = refusalText(m[3])
	}
	return first
}

// TestCensus holds the census to the build, on Bola and every committed fixture: each unit the build refuses has its
// first reason among the census's; and each unit the build writes (a controller of a state the build does not refuse
// at once, or a state's entry) has none, so the census cannot report more than there is. A reason in code the build
// never reaches (a trigger folded to false, a branch a constant decides) would fail that second check: none does
// today, and one that does is to be handled, not hidden.
func TestCensus(t *testing.T) {
	defs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "*", "*.def"))
	if err != nil {
		t.Fatal(err)
	}
	defs = append(defs, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"))
	unreached := 0
	for _, def := range defs {
		if filepath.Base(def) == "stage.def" {
			continue
		}
		ch, _, err := compileChild(t, def)
		if err != nil {
			t.Fatalf("%s: %v", def, err)
		}
		name := strings.TrimSuffix(filepath.Base(def), ".def")
		census, first := censusReasons(ch), firstReasons(t, ch, name)
		dropped := map[string]bool{} // states the build refuses at once: their controllers are never tried
		for unit := range first {
			if strings.HasSuffix(unit, " the state") {
				dropped[strings.TrimSuffix(unit, " the state")] = true
			}
		}
		for unit, why := range first {
			if !census[unit][why] {
				t.Errorf("%s: %s: the build refuses it for %q, which the census does not find (it finds %v)", name, unit,
					why, keys(census[unit]))
			}
		}
		for si := range ch.States {
			st := &ch.States[si]
			src := path.Base(strings.ReplaceAll(st.File, "\\", "/"))
			if st.Origin != "character" || dropped[fmt.Sprintf("%s:%d", src, st.Line)] {
				continue
			}
			units := []string{}
			if st.No >= 0 {
				units = append(units, fmt.Sprintf("%s:%d the Statedef", src, st.Line))
			}
			for _, c := range st.Controllers {
				units = append(units, fmt.Sprintf("%s:%d", src, c.Line))
			}
			for _, unit := range units {
				if _, refused := first[unit]; refused || len(census[unit]) == 0 {
					continue
				}
				unreached++
				t.Errorf("%s: %s: written, yet the census finds %v", name, unit, keys(census[unit]))
			}
		}
	}
	t.Logf("%d units written with a reason in code the build does not reach", unreached)
}

func keys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ratchetFile is Bola's table of refusals, every reason, which TestBolaRatchet keeps (compiler/: its line ends are
// LF in every checkout).
var ratchetFile = filepath.Join("testdata", "bola-refusals.md")

// TestBolaRatchet: the distance between the backend and Bola, as every reason the census finds, each with how many
// units hold it, and the build's first reasons beside, for reading. The test fails when a count of every reason rises
// or a new reason appears, and when one falls, until the table is rewritten (VG_UPDATE_GOLDEN=1, which refuses to
// write a rise).
func TestBolaRatchet(t *testing.T) {
	ch, _, err := compileChild(t, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"))
	if err != nil {
		t.Fatal(err)
	}
	census, first := censusReasons(ch), firstReasons(t, ch, "bola")
	every, firstCount := map[string]int{}, map[string]int{}
	controllers, clean, statesClean := 0, 0, 0
	stateHas := map[string]bool{}
	for unit, rs := range census {
		for r := range rs {
			every[r]++
		}
		if !strings.Contains(unit, " the ") {
			controllers++
			if len(rs) == 0 {
				clean++
			}
		}
	}
	own := 0
	for si := range ch.States {
		st := &ch.States[si]
		if st.Origin != "character" {
			continue
		}
		own++
		src := path.Base(strings.ReplaceAll(st.File, "\\", "/"))
		key := fmt.Sprintf("%s:%d", src, st.Line)
		has := len(census[key+" the Statedef"]) > 0 || len(census[key+" the state"]) > 0
		for _, c := range st.Controllers {
			if len(census[fmt.Sprintf("%s:%d", src, c.Line)]) > 0 {
				has = true
			}
		}
		stateHas[key] = has
		if !has {
			statesClean++
		}
	}
	for _, why := range first {
		firstCount[why]++
	}
	var b strings.Builder
	b.WriteString("# Bola's refusals, every reason\n\n")
	b.WriteString("Generated by compiler/backend-godot's TestBolaRatchet from Bola's IR, the backend's own gates and its own\n")
	b.WriteString("lowering (censusReasons); do not edit: VG_UPDATE_GOLDEN=1 rewrites it, and refuses to write a count that rose.\n")
	b.WriteString("A count is the units (controllers, and states' entries) that hold the reason, in what Bola writes, dead\n")
	b.WriteString("branches included; the first-reason column is what the build reports, for reading, not held.\n\n")
	fmt.Fprintf(&b, "- Bola's own states: %d; with no reason in their entry or any of their controllers: %d\n", own, statesClean)
	fmt.Fprintf(&b, "- controllers: %d; with no reason: %d\n", controllers, clean)
	fmt.Fprintf(&b, "- units the build refuses: %d\n\n", len(first))
	b.WriteString("| Every | First | Reason |\n|---|---|---|\n")
	var rs []string
	for r := range every {
		rs = append(rs, r)
	}
	sort.Slice(rs, func(i, j int) bool {
		if every[rs[i]] != every[rs[j]] {
			return every[rs[i]] > every[rs[j]]
		}
		return rs[i] < rs[j]
	})
	for _, r := range rs {
		fmt.Fprintf(&b, "| %d | %d | %s |\n", every[r], firstCount[r], strings.ReplaceAll(r, "|", "\\|"))
	}
	var splits []string
	for child, parent := range ratchetSplits {
		splits = append(splits, fmt.Sprintf("- %s: split from %s\n", child, parent))
	}
	sort.Strings(splits)
	if len(splits) > 0 {
		b.WriteString("\nSplit reasons, each held together with the reason it was split from (ratchetSplits): the sum over a\n")
		b.WriteString("reason and those split from it may not rise.\n\n" + strings.Join(splits, ""))
	}
	text := b.String()
	held, err := os.ReadFile(ratchetFile)
	if err != nil && os.Getenv("VG_UPDATE_GOLDEN") != "1" {
		t.Fatalf("%s: %v (VG_UPDATE_GOLDEN=1 writes it)", ratchetFile, err)
	}
	was := ratchetCounts(string(held))
	rose := ratchetRose(every, was, ratchetSplits)
	var fell []string
	for r, w := range was {
		if every[r] < w {
			fell = append(fell, fmt.Sprintf("%q %d, was %d", r, every[r], w))
		}
	}
	sort.Strings(rose)
	sort.Strings(fell)
	if len(held) > 0 && len(rose) > 0 {
		t.Errorf("rose, which the ratchet does not let through:\n  %s", strings.Join(rose, "\n  "))
		return
	}
	if os.Getenv("VG_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(ratchetFile, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if len(fell) > 0 {
		t.Errorf("fell: lower the table (VG_UPDATE_GOLDEN=1):\n  %s", strings.Join(fell, "\n  "))
	}
	if string(held) != text {
		t.Errorf("%s differs from what the census gives (VG_UPDATE_GOLDEN=1 rewrites it)", ratchetFile)
	}
	t.Logf("%d reasons; %d of %d controllers and %d of %d states have none", len(every), clean, controllers, statesClean, own)
}

// ratchetCounts reads the table's every-reason counts back.
// ratchetSplits names each reason a port split out of another, by the reason it came from. A port may make one reason
// two (PosSet's y and z ported, its x not: "the controller PosSet" became "PosSet's parameter x"); the ratchet then
// holds the sum over the reason and those split from it, so a split moves units between them and never adds one.
var ratchetSplits = map[string]string{
	"PosSet's parameter x, not ported yet":               "the controller PosSet, not ported yet",
	"AssertSpecial's flag invisible, not ported yet":     "the controller AssertSpecial, not ported yet",
	"AssertSpecial's flag nojugglecheck, not ported yet": "the controller AssertSpecial, not ported yet",
	"AssertSpecial's flag noshadow, not ported yet":      "the controller AssertSpecial, not ported yet",
	"AssertSpecial's parameter flag_g, not ported yet":   "the controller AssertSpecial, not ported yet",
}

// ratchetRose: the families (a reason and the reasons split from it, splits naming each child's parent) whose units
// rose against the held table, or that the held table has no units of: a reason no split declares is a family of its
// own, and a new one rises.
func ratchetRose(every, was map[string]int, splits map[string]string) []string {
	family := func(r string) string {
		for i := 0; i < 16; i++ {
			p, ok := splits[r]
			if !ok && strings.HasPrefix(r, "HitDef's ") {
				// since step 1c.1 HitDef is written in part: each reason for one of its parameters splits from the
				// controller's
				p, ok = "the controller HitDef, not ported yet", true
			}
			if !ok {
				break
			}
			r = p
		}
		return r
	}
	now, held := map[string]int{}, map[string]int{}
	for r, n := range every {
		now[family(r)] += n
	}
	for r, w := range was {
		held[family(r)] += w
	}
	var rose []string
	for f, n := range now {
		if w, ok := held[f]; !ok || n > w {
			rose = append(rose, fmt.Sprintf("%q and the reasons split from it %d, was %d", f, n, w))
		}
	}
	sort.Strings(rose)
	return rose
}

// TestRatchetSplitRule: a declared split that moves units passes; one that adds a unit, or a new reason no split
// declares, rises.
func TestRatchetSplitRule(t *testing.T) {
	splits := map[string]string{"x of P": "P"}
	was := map[string]int{"P": 18, "Q": 3}
	if r := ratchetRose(map[string]int{"P": 9, "x of P": 9, "Q": 3}, was, splits); len(r) != 0 {
		t.Errorf("a split moving 9 units rose: %v", r)
	}
	if r := ratchetRose(map[string]int{"x of P": 18, "Q": 2}, was, splits); len(r) != 0 {
		t.Errorf("a split moving every unit rose: %v", r)
	}
	if r := ratchetRose(map[string]int{"P": 10, "x of P": 9, "Q": 3}, was, splits); len(r) != 1 {
		t.Errorf("a split adding a unit: %v, not one family risen", r)
	}
	if r := ratchetRose(map[string]int{"P": 9, "y of P": 9, "Q": 3}, was, splits); len(r) != 1 {
		t.Errorf("an undeclared new reason: %v, not one risen", r)
	}
	if r := ratchetRose(map[string]int{"P": 18, "Q": 4}, was, splits); len(r) != 1 {
		t.Errorf("a reason risen: %v, not one risen", r)
	}
}

func ratchetCounts(s string) map[string]int {
	out := map[string]int{}
	row := regexp.MustCompile(`^\| (\d+) \| \d+ \| (.*) \|$`)
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if m := row.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			out[strings.ReplaceAll(m[2], "\\|", "|")] = n
		}
	}
	return out
}

// TestStatedefVelsetScratch: a [Statedef]'s velset of an int needs a scratch slot for the conversion to float (found
// with the fixture vglogic in step 7, when a state's entry declared none and the state was refused); the entry now
// declares its scratch as a state's function does, before the line that uses it.
func TestStatedefVelsetScratch(t *testing.T) {
	v14 := &ir.Node{Kind: "Var", Kids: []*ir.Node{{Kind: "Int", Int: 14}}}
	st := &ir.State{No: 1000, Line: 1, Def: []ir.Param{{Name: "velset",
		Values: []ir.Value{{Expr: v14}, {Expr: &ir.Node{Kind: "Int", Int: 0}}}}}}
	e := &stateEmitter{opts: &Options{MaxPaths: 4}, out: &Output{Files: map[string][]byte{}}, src: "x.cns"}
	text, err := e.enter(st)
	if err != nil {
		t.Fatalf("velset = var(14), 0: %v", err)
	}
	decl, use := strings.Index(text, "var round_f32 :="), strings.Index(text, "round_f32[0] =")
	if decl < 0 || use < decl {
		t.Fatalf("velset = var(14), 0: no scratch declared before its use:\n%s", text)
	}
}

// TestParameterlessType: a controller of a type the backend does not write, with no parameters at all, under a trigger
// that does not fold, is refused by its type, not written as an empty branch (before step 7's item 4 it was: Bola had
// 5 DestroySelf and 1 MakeDust so, both written since). null, which does nothing, with no parameters, is written.
func TestParameterlessType(t *testing.T) {
	trig := &ir.Node{Kind: "Eq", Kids: []*ir.Node{{Kind: "Var", Kids: []*ir.Node{{Kind: "Int", Int: 0}}}, {Kind: "Int", Int: 1}}}
	for _, c := range []struct {
		typ  string
		want string
	}{{"RemapPal", "the controller RemapPal, not ported yet"}, {"null", ""}} {
		st := &ir.State{No: 1000, Line: 1, Block: ir.Block{Persistent: 1, IgnoreHitPause: -2}, Controllers: []ir.Controller{{Type: c.typ, Line: 2,
			Block: ir.Block{Persistent: 1, IgnoreHitPause: -2, Trigger: trig}}}}
		e := &stateEmitter{opts: &Options{MaxPaths: 4}, out: &Output{Files: map[string][]byte{}}, src: "x.cns"}
		text, err := e.state(st)
		switch {
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s with no parameters: %v, not %q", c.typ, err, c.want)
		case c.want == "" && err != nil:
			t.Errorf("%s with no parameters: refused, %v", c.typ, err)
		case c.want == "" && !strings.Contains(text, "if e.vars.get(0, 0) == 1:"):
			t.Errorf("%s with no parameters: its trigger is not written:\n%s", c.typ, text)
		}
	}
}

// TestModifyExplodAnim: a ModifyExplod's anim changes nothing for a MUGEN character, which its comment says, and is refused by name for an
// IKEMEN GO one, for which it changes the action.
func TestModifyExplodAnim(t *testing.T) {
	one := []ir.Value{{Expr: &ir.Node{Kind: "Int", Int: 1}}}
	st := &ir.State{No: 1000, Line: 1, Block: ir.Block{Persistent: 1, IgnoreHitPause: -2}, Controllers: []ir.Controller{{Type: "ModifyExplod", Line: 2,
		Block:  ir.Block{Persistent: 1, IgnoreHitPause: -2, Trigger: &ir.Node{Kind: "Int", Int: 1}},
		Params: []ir.Param{{Name: "id", Values: one}, {Name: "sprpriority", Values: one}, {Name: "anim", Values: one}}}}}
	for _, mugen := range []bool{true, false} {
		e := &stateEmitter{opts: &Options{MaxPaths: 4}, out: &Output{Files: map[string][]byte{}}, src: "x.cns", ch: charFacts{mugen: mugen}}
		text, err := e.state(st)
		if mugen && (err != nil || !strings.Contains(text, "# for a MUGEN character, without a postype, this changes nothing: anim\n")) {
			t.Errorf("a MUGEN character's: %v\n%s", err, text)
		}
		if !mugen && (err == nil || !strings.Contains(err.Error(), "ModifyExplod's anim of an IKEMEN GO character")) {
			t.Errorf("an IKEMEN GO character's is not refused by name: %v\n%s", err, text)
		}
	}
}

// TestCensusSplitBudget: the census lowers each expression with the build's path budget. Without it, a trigger of many
// conditions splits without limit, and the census of a benchmark character never ended. This one is written for the
// test, in the shape of the one found (twelve triggers, each reading AnimElemTime twice: each read splits on whether
// it is defined), in a state -1 added to vgcommon; its census must end within 20 seconds.
func TestCensusSplitBudget(t *testing.T) {
	def := commonFixture(t, "vgcommon.def")
	cmd := filepath.Join(filepath.Dir(def), "vgcommon.cmd")
	b, err := os.ReadFile(cmd)
	if err != nil {
		t.Fatal(err)
	}
	many := `
[State -1, many conditions]
type = ChangeState
value = 0
triggerall = var(1) >= 1 && roundstate = 2 && statetype != A && power >= 1000
triggerall = !(enemynear, ctrl) && (enemynear, stateno != [120, 155])
trigger1 = stateno = 300 && anim = 300 && animelemtime(2) > 0 && animelemtime(4) < 0 && random < 50
trigger2 = stateno = 310 && anim = 310 && animelemtime(3) > 0 && animelemtime(5) < 0 && random < 51
trigger3 = stateno = 320 && anim = 320 && animelemtime(4) > 0 && animelemtime(6) < 0 && random < 52
trigger4 = stateno = 330 && anim = 330 && animelemtime(5) > 0 && animelemtime(7) < 0 && random < 53
trigger5 = stateno = 340 && anim = 340 && animelemtime(6) > 0 && animelemtime(8) < 0 && random < 54
trigger6 = stateno = 350 && anim = 350 && animelemtime(2) > 0 && animelemtime(4) < 0 && random < 55
trigger7 = stateno = 360 && anim = 360 && animelemtime(3) > 0 && animelemtime(5) < 0 && random < 56
trigger8 = stateno = 370 && anim = 370 && animelemtime(4) > 0 && animelemtime(6) < 0 && random < 57
trigger9 = stateno = 380 && anim = 380 && animelemtime(5) > 0 && animelemtime(7) < 0 && random < 58
trigger10 = stateno = 390 && anim = 390 && animelemtime(6) > 0 && animelemtime(8) < 0 && random < 59
trigger11 = stateno = 400 && anim = 400 && animelemtime(2) > 0 && animelemtime(4) < 0 && random < 60
trigger12 = stateno = 410 && anim = 410 && animelemtime(3) > 0 && animelemtime(5) < 0 && random < 61
`
	if err := os.WriteFile(cmd, append(b, []byte(many)...), 0o644); err != nil {
		t.Fatal(err)
	}
	ch, _, err := compileChild(t, def)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan map[string]map[string]bool, 1)
	go func() { done <- censusReasons(ch) }()
	select {
	case census := <-done:
		t.Logf("the census of %d units ended", len(census))
	case <-time.After(20 * time.Second):
		t.Fatal("the census did not end in 20 seconds: the lowering split without the build's budget")
	}
}
