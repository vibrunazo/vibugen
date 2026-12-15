//go:build go1.22

package godot

import (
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
		t.Run("p44"+s, func(t *testing.T) { probeScenario(t, "p44"+s, names, chars) })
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
	probeScenario(t, "p47", []string{"vgrand"}, chars)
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
		t.Run("p48"+s, func(t *testing.T) { probeScenario(t, "p48"+s, names, chars) })
	}
}

type pushChar struct {
	ch   *ir.Character
	bc   []byte
	skip map[string]string
}

// probeScenario runs one stored slice (run, as p44a) in the three forms against the characters named, P1 first.
func probeScenario(t *testing.T, run string, names []string, chars map[string]*pushChar) {
	trace := filepath.Join("..", "..", "oracle", "probes", "traces", run+"-tev.trace")
	oracle := readOracle(t, trace)
	last := 0
	for tick := range oracle {
		last = max(last, tick)
	}
	inputs := replayKeys(t, run+".input")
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
			opts := []string{"inputs=" + inputs}
			if form == "interpreter" {
				opts = append(opts, "vm")
			}
			got, log, scriptError := runTrace(t, project(t, files), trace, strings.Join(names, ","), seedTick, last,
				opts...)
			c := compareTrace(oracle, got, nil, seedTick, last)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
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
