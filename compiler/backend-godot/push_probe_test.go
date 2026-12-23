//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// Probe 44 (oracle/probes/p44-push.md) on the runtime: vgpush against vgpush on vibugen's stage, with vibugen's own
// common states beside it, each scenario with its replay's keys: a walk into a player standing and the mirror, a
// PlayerPush 0 walked through, the corner, a long PosAdd past a player, a localcoord 640 player (p44f, vgpush640 as
// P2), a push at the camera's edge, a PosAdd on the tick after a push, a ScreenBound of one movecamera value and
// ScreenBound's value and movecamera left out. Each form runs from tick 139 of the ours arm's stored headless slice and
// compares every tick to the slice's last: the E fields, the W lines and the camera (K).

func TestPushProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgpush", "vgpush.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgpush", "vgpush640"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, s := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		names := []string{"vgpush"}
		if s == "f" {
			names = append(names, "vgpush640")
		}
		t.Run("p44"+s, func(t *testing.T) { probeScenario(t, "p44"+s, names, chars, seedTick) })
	}
}

// Probe 47 (oracle/probes/p47-varrandom.md) on the runtime: vgrand against vgrand, both drawing with VarRandom's
// default range for 60 ticks; the draws are compared in the W lines' variables.
func TestVarRandomProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgrand", "vgrand.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vgrand.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vgrand": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	probeScenario(t, "p47", []string{"vgrand"}, chars, seedTick)
}

// Probe 48 (oracle/probes/p48-edge.md) on the runtime: vgedge's state -2 writes the edge and screen triggers to
// fvar(10) to fvar(16) every tick, which the W lines compare, at both edges, facing both ways, with Width's edge part,
// its player part (the push) and its value, a jump, state type L, the push's y overlap, localcoord 640 (p48d with
// vgedge640 as P2, p48e and p48i as P1; p48i in A and L shows the body offsets' sizes), and Width after a state type
// change in the same tick (p48j).
func TestEdgeProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgedge", "vgedge.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgedge", "vgedge640"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, s := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		names := []string{"vgedge"}
		switch s {
		case "d":
			names = []string{"vgedge", "vgedge640"}
		case "e", "i":
			names = []string{"vgedge640", "vgedge"}
		}
		t.Run("p48"+s, func(t *testing.T) { probeScenario(t, "p48"+s, names, chars, seedTick) })
	}
}

type pushChar struct {
	ch   *ir.Character
	bc   []byte
	skip map[string]string
}

// Probe 49 (oracle/probes/p49-round.md) on the runtime, from the round's start (seed -1, World.start_match): vgintro's
// players through the intros, the countdown's hold while the intro flag is asserted, the fight call's wait, the
// position reset, control and state 0 at the fight, with a later intro (p49b) and a 640 player (p49c). Every tick from
// 0 is compared, the round state with it.
func TestRoundStartProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgintro", "vgintroa.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgintroa", "vgintroa640", "vgintro0", "vgintrob"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, names := range map[string][]string{"p49a": {"vgintroa", "vgintro0"}, "p49b": {"vgintroa", "vgintrob"},
		"p49c": {"vgintroa640", "vgintro0"}} {
		t.Run(run, func(t *testing.T) { probeScenario(t, run, names, chars, -1) })
	}
}

// probeScenario runs one stored slice (run, as p44a) in the three forms against the characters named, P1 first, from
// the seed tick, or from the round's start for -1.
func probeScenario(t *testing.T, run string, names []string, chars map[string]*pushChar, seed int) {
	probeScenarioStop(t, run, names, chars, seed, "")
}

// probeScenarioStop is probeScenario for a slice whose last tick is where the runtime stops by name: the world must
// halt on that tick with a reason holding stop, and the ticks before it are compared. With stop "", the run must not
// halt, and every tick is compared.
func probeScenarioStop(t *testing.T, run string, names []string, chars map[string]*pushChar, seed int, stop string) {
	probeScenarioWith(t, run, names, chars, seed, stop, nil, nil)
}

// probeScenarioWith is probeScenarioStop with options of the run's own for the harness (life=...) and a comparison of
// its own (nil for none), given each form's trace.
func probeScenarioWith(t *testing.T, run string, names []string, chars map[string]*pushChar, seed int, stop string,
	options []string, more func(c *comparison, got string)) {
	trace := filepath.Join("..", "..", "oracle", "probes", "traces", run+"-tev.trace")
	oracle := readOracle(t, trace)
	gen, snd := worldExtra(t, trace)
	last := 0
	for tick := range oracle {
		last = max(last, tick)
	}
	compareLast := last
	if stop != "" {
		compareLast = last - 1
	}
	inputs := keysByFrame(t, replayKeys(t, run+".input"), oracle)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			files := map[string][]byte{}
			for _, name := range uniq(names) {
				c := chars[name]
				out, err := Emit(c.ch, name, Options{Skip: c.skip, Fallback: form == "fallback"})
				if err != nil {
					t.Fatalf("%v: %v", err, out.Refusals)
				}
				for p, b := range out.Files {
					if form != "interpreter" || strings.HasSuffix(p, "/constants.gd") ||
						strings.HasSuffix(p, "/data/commands.tres") {
						files[p] = b
					}
				}
				if form == "interpreter" {
					files["chars/"+name+"/bytecode.json"] = skipBytecode(t, c.bc, c.skip)
				}
			}
			opts := append([]string{"inputs=" + inputs}, options...)
			if form == "interpreter" {
				opts = append(opts, "vm")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, strings.Join(names, ","), seed, last,
				opts...)
			c := compareTrace(oracle, got, nil, seed, compareLast)
			compareWorldExtra(&c, got, gen, snd, nil, seed, compareLast)
			if more != nil {
				more(&c, got)
			}
			switch {
			case stop == "" && c.stop != "":
				t.Errorf("the run stopped: %s", c.stop)
			case stop != "" && !strings.Contains(c.stop, stop):
				t.Errorf("the run should stop on tick %d by %q; it stopped by %q", last, stop, c.stop)
			case stop != "" && !strings.HasPrefix(c.stop, fmt.Sprintf("%d ", last)):
				t.Errorf("the run should stop on tick %d: %s", last, c.stop)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
			t.Logf("%s form: %s", form, c)
			for i, d := range c.diffs {
				if i == 15 {
					t.Errorf("... and %d more", len(c.diffs)-15)
					break
				}
				t.Error(d)
			}
		})
	}
}

// TestTimeOverProbe: probe 51 (oracle/probes/p51-timeover.md) on the runtime, from the round's start, vgover on both
// sides in its five runs, each in the three forms against its slice: the round's end by time over, the win types,
// wins and draws, round state 4's wait, the win and lose poses, the round's triggers (in vgover's variables), LifeAdd,
// the palettes, and the run's settings from the O line. Each slice's last tick is the round's fade-out (a to d) or the
// win poses skipped (e), where the runtime stopped before step 1c.3. Probe 52 (oracle/probes/p52-lifeset.md) is vgover's run f, LifeSet:
// set, clamped to the maximum, changing the round's end while it is decided, and ignored in the no-damage time.
func TestTimeOverProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgover", "vgover.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vgover.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vgover": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	for _, run := range []string{"p51a", "p51b", "p51c", "p51d", "p51e", "p52"} {
		t.Run(run, func(t *testing.T) { probeScenario(t, run, []string{"vgover", "vgover"}, chars, -1) })
	}
}

// TestTurnProbe: probe 54 (oracle/probes/p54-turn.md) on the runtime, from the round's start, in the three forms
// against its two slices: vgturn's state -2 puts P1 half a pixel past P2, then one pixel further. The MUGEN 1.0 copy
// (run a) turns both players at 0.5, on tick 201; the copy older than 1.0 (run b) only at 1.5, on tick 221, its
// distance truncated (rdDistX).
func TestTurnProbe(t *testing.T) {
	needGodot(t)
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgturn", "vgturn09"} {
		dir := filepath.Dir(withCommon(t, "vgturn", name+".def"))
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, name := range map[string]string{"p54a": "vgturn", "p54b": "vgturn09"} {
		t.Run(run, func(t *testing.T) { probeScenario(t, run, []string{name, name}, chars, -1) })
	}
}

// TestGuardDistProbe: probe 56 (oracle/probes/p56-guard-dist.md) on the runtime, in the three forms against its two
// slices. vggd's attack (move type A with a HitDef, ticks 200 to 219) puts P2 in guard distance and never touches it.
// Run a: P2 holds back from tick 230 and walks, because actionFinish cleared the flag the attack set (char.go 12210);
// a flag that stuck would reach the guard start on tick 230 and halt. Run b, the control: P2 holds back on tick 210,
// inside the attack, and the runtime halts at the guard start by name on that tick.
func TestGuardDistProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vggd", "vggd.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vggd.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vggd": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	t.Run("p56a", func(t *testing.T) { probeScenario(t, "p56a", []string{"vggd", "vggd"}, chars, -1) })
	t.Run("p56b", func(t *testing.T) {
		probeScenarioStop(t, "p56b", []string{"vggd", "vggd"}, chars, -1, "the guard start (state 120)")
	})
}

// TestHitProbe: probe 55's runs a and b (oracle/probes/p55-hit.md) on the runtime, in the three forms against their
// slices: vghit's attack hits P2 standing (run a, contact on tick 140) and crouching (run b, tick 200), from the
// hit's result through 5000 and 5001 (5010 and 5011) to state 0 (11) with control, vibugen's common states included.
func TestHitProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vghit", "vghit.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vghit.def"))
	if err != nil {
		t.Fatal(err)
	}
	ik, bcik, err := compileChild(t, filepath.Join(dir, "vghitik.def"))
	if err != nil {
		t.Fatal(err)
	}
	c09, bc09, err := compileChild(t, filepath.Join(dir, "vghit09.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vghit": {ch: ch, bc: bc, skip: commonSkip(t, ch)},
		"vghitik": {ch: ik, bc: bcik, skip: commonSkip(t, ik)}, "vghit09": {ch: c09, bc: bc09, skip: commonSkip(t, c09)}}
	// run h with vghit as a character older than MUGEN 1.0 on both sides
	t.Run("p55h09", func(t *testing.T) { probeScenario(t, "p55h09", []string{"vghit09", "vghit09"}, chars, -1) })
	for _, run := range []string{"p55a", "p55b", "p55c", "p55d", "p55e", "p55f", "p55g", "p55g2", "p55i", "p55e2",
		"p55h", "p55h2"} {
		t.Run(run, func(t *testing.T) { probeScenario(t, run, []string{"vghit", "vghit"}, chars, -1) })
	}
	// run h2 with vghit as an IKEMEN GO character on both sides (p55h2ik.input is p55h2.input)
	t.Run("p55h2ik", func(t *testing.T) { probeScenario(t, "p55h2ik", []string{"vghitik", "vghitik"}, chars, -1) })
}

// TestFallProbe: probe 58's runs (oracle/probes/p58-falls.md) against their headless slices, in the three forms: vgfall
// (MUGEN 1.0) in runs a to h, vgfall09 (older than 1.0) in e09, f09 and h09, each against itself, with vibugen's
// common states.
func TestFallProbe(t *testing.T) {
	needGodot(t)
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgfall", "vgfall09"} {
		dir := filepath.Dir(withCommon(t, "vgfall", name+".def"))
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for _, run := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "e09", "f09", "h09"} {
		name := "vgfall"
		if strings.HasSuffix(run, "09") {
			name = "vgfall09"
		}
		t.Run("p58"+run, func(t *testing.T) { probeScenario(t, "p58"+run, []string{name, name}, chars, -1) })
	}
}

// TestFallProbe58i: probe 58i's runs (oracle/probes/p58i-falls.md) against their headless slices, in the three forms:
// what probe 58's fixture leaves at its default or never enters. vgfalli (MUGEN 1.0) against itself; vgfalli09 (older)
// in b09, vgfalliik (an IKEMEN GO character) in mik, vgfallq (liedown.time 0) in q.
func TestFallProbe58i(t *testing.T) {
	needGodot(t)
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgfalli", "vgfalli09", "vgfalliik", "vgfallq"} {
		dir := filepath.Dir(withCommon(t, "vgfalli", name+".def"))
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	defs := map[string]string{"b09": "vgfalli09", "mik": "vgfalliik", "q": "vgfallq"}
	for _, run := range []string{"a", "b", "b09", "r2", "c", "d", "e", "f", "g", "o", "h", "i", "j", "k", "l", "m",
		"mik", "n", "p", "q"} {
		name := defs[run]
		if name == "" {
			name = "vgfalli"
		}
		t.Run("p58i"+run, func(t *testing.T) { probeScenario(t, "p58i"+run, []string{name, name}, chars, -1) })
	}
}

// TestKOProbe: probe 59 (oracle/probes/p59-ko.md) on the runtime, from the round's start, vgko against itself in the
// probe's twenty-three runs, each in the three forms against its slice: life reaching 0 by a hit on the ground, in the air,
// lying down and crouching, by a fall's damage and by LifeSet; the KO's velocity, its fall and lying defeated; a double
// KO and its last tick; a hit on one KO'd already; the winner losing its P2; the slow motion's frames; the round's end,
// and in runs a, o, r, s, v and w the round after it, with what it clears of the variables. Run w: a living player's fall,
// the screen's edge, nokoslow asserted for a while, a hit on the lying defeated, and a key held into the next round. Run
// n's match is one round and run s's ends with its second KO: each ends in place of the slice's last tick.
func TestKOProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgko", "vgko.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vgko.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vgko": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	names := []string{"vgko", "vgko"}
	for _, run := range []string{"a", "b", "c", "d", "e", "f", "g", "h1", "h2", "k1", "k2", "l1", "l2", "n",
		"o", "p", "q", "r", "s", "t", "u", "v", "w"} {
		stop := ""
		if run == "n" || run == "s" {
			stop = "the match is over"
		}
		t.Run("p59"+run, func(t *testing.T) { probeScenarioStop(t, "p59"+run, names, chars, -1, stop) })
	}
}

// TestMugenVersionRefused: IKEMEN GO's MugenVersion, which vibugen's common states read, is refused by the scope check
// in a character's own file (vgfall with a state of its own reading it).
func TestMugenVersionRefused(t *testing.T) {
	dir := filepath.Dir(withCommon(t, "vgfall", "vgfall.def"))
	cns := filepath.Join(dir, "vgfall.cns")
	b, err := os.ReadFile(cns)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, []byte("\n[Statedef 900]\ntype = S\n\n[State 900, its own]\ntype = VarSet\ntrigger1 = mugenversion(major) = 1\nvar(5) = 1\n")...)
	if err := os.WriteFile(cns, b, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err = compileChild(t, filepath.Join(dir, "vgfall.def"))
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "mugenversion") {
		t.Fatalf("a character's own MugenVersion: %v, want the scope check's refusal", err)
	}
	t.Log(err)
}

// uniq is names without repeats, in order.
func uniq(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// TestIntroSkipHalt: a button held in the intro, while vgintroa asserts the intro flag before the round call, starts
// IKEMEN GO's shutter, which skips the intros (System.runIntroSkip); it is not ported, so the world halts there by name
// on that tick. A direction held on the same tick is no button (IB_anybutton), and the run goes on to its end, equal to
// p49a's slice. The keys are p49a's (none) but for tick 40.
func TestIntroSkipHalt(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgintro", "vgintroa.def"))
	files := map[string][]byte{}
	for _, name := range []string{"vgintroa", "vgintro0"} {
		ch, _, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		out, err := Emit(ch, name, Options{Skip: commonSkip(t, ch)})
		if err != nil {
			t.Fatalf("%v: %v", err, out.Refusals)
		}
		for p, b := range out.Files {
			files[p] = b
		}
	}
	trace := filepath.Join("..", "..", "oracle", "probes", "traces", "p49a-tev.trace")
	oracle := readOracle(t, trace)
	for _, k := range []struct {
		name string
		bits int // player 1's keys on tick 40: IKEMEN GO's input bits, U D L R then the buttons a to m
		stop string
	}{{"button a", 1 << 4, "STOP 40 the intro skip (runIntroSkip): a button pressed in the intro"}, {"forward", 1 << 3, ""}} {
		t.Run(k.name, func(t *testing.T) {
			var w strings.Builder
			for tick := 0; tick <= 329; tick++ {
				p1 := 0
				if tick == 40 {
					p1 = k.bits
				}
				fmt.Fprintf(&w, "%d %d 0 0 0 0 0 0 0\n", tick, p1)
			}
			keys := filepath.Join(t.TempDir(), "probe.keys")
			if err := os.WriteFile(keys, []byte(w.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, "vgintroa,vgintro0", -1, 329, "inputs="+keys)
			if scriptError {
				t.Fatalf("Godot reported errors:\n%s", log)
			}
			c := compareTrace(oracle, got, nil, -1, 329)
			if k.stop == "" {
				if c.stop != "" || len(c.diffs) != 0 {
					t.Errorf("%s; stopped: %q; first: %v", c, c.stop, c.diffs[:min(len(c.diffs), 3)])
				}
				return
			}
			if !strings.Contains(got, k.stop) {
				t.Errorf("not %q: stopped %q", k.stop, c.stop)
			}
		})
	}
}

// Probe 50 (oracle/probes/p50-varrangeset.md) on the runtime, from the round's start: vgvrs on both sides, VarRangeSet
// in each of its branches (MaxLoop's cap, the default last index, a range of one and a partial clear included) and
// RoundNo, RoundsExisted, AuthorName and PalNo read into variables, all compared on the W lines to tick 161.
func TestVarRangeSetProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgvrs", "vgvrs.def"))
	ch, bc, err := compileChild(t, filepath.Join(dir, "vgvrs.def"))
	if err != nil {
		t.Fatal(err)
	}
	chars := map[string]*pushChar{"vgvrs": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}
	probeScenario(t, "p50", []string{"vgvrs"}, chars, -1)
}
