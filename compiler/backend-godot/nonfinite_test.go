//go:build go1.22

package godot

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Probe 28 (oracle/probes/p28-nonfinite.md) on the runtime: the fixture vgnan's rows make +inf, inf - inf,
// (inf - inf) + 1 and a NaN that VarAdd stores. Each form runs from tick 139 of the probe's stored headless trace, once
// with the trace runner's check for non-finite stores on and once with it off. The probe's page says, before the run,
// where each form should differ from IKEMEN GO; the test holds each form to exactly that.

var p28Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p28-ticks139-169.trace")

// p28Expected are the values each form should differ on, with the check off (the probe's page, "Expected").
var p28Expected = map[string][]string{
	"interpreter": nil,
	// VarAdd is left out of the build: fvar(13) stays +Inf, and fvar(14) is +Inf + 1
	"fallback": {"V f13", "V f14", "W fvars[13]", "W fvars[14]"},
	// and inf - inf is a float NaN, stored as such. The V line reads it through ToF, as stock's Lua does, so a NaN
	// shows there as 0: fvar(11)'s NaN, where the oracle has 0, differs on the W line only.
	"plain": {"V f12", "V f13", "V f14", "W fvars[11]", "W fvars[12]", "W fvars[13]", "W fvars[14]"},
}

var diffKey = regexp.MustCompile(`^tick \d+ slot \d+ ((?:[EWV]) [^:]+):`)

func TestNonFiniteProbe(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgnan", "vgnan.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip := map[string]string{}
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			if string(c.Header) == "[State 1000, row 13 add]" {
				skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "VarAdd, which the backend refuses"
			}
		}
	}
	if len(skip) != 1 {
		t.Fatalf("%d VarAdd controllers found, not 1", len(skip))
	}
	oracle := readOracle(t, p28Trace)
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			out, err := Emit(ch, "vgnan", Options{Skip: skip, Fallback: form == "fallback"})
			if err != nil {
				t.Fatal(err)
			}
			files, opts := out.Files, []string(nil)
			if form == "interpreter" {
				files = map[string][]byte{"chars/vgnan/constants.gd": out.Files["chars/vgnan/constants.gd"],
					"chars/vgnan/bytecode.json": bc}
				opts = []string{"vm"}
			}
			got, _, _ := runTrace(t, project(t, files), p28Trace, "vgnan", seedTick, lastTick, opts...)
			c := compareTrace(oracle, got, nil, seedTick, lastTick)
			const wantStop = "140 a non-finite float stored to fvars[10] of entity 56"
			if c.stop != wantStop {
				t.Errorf("with the check on: stopped at %q, not %q", c.stop, wantStop)
			}
			opts = append(opts, "nonfinite")
			if form == "interpreter" {
				opts = append(opts, "coverage")
			}
			got, log, scriptError := runTrace(t, project(t, files), p28Trace, "vgnan", seedTick, lastTick, opts...)
			c = compareTrace(oracle, got, nil, seedTick, lastTick)
			if c.stop != "" {
				t.Errorf("with the check off, the run stopped: %s", c.stop)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
			count := map[string]int{}
			for _, d := range c.diffs {
				m := diffKey.FindStringSubmatch(d)
				if m == nil {
					t.Errorf("unexpected: %s", d)
					continue
				}
				count[m[1]]++
			}
			var keys []string
			for k, n := range count {
				keys = append(keys, fmt.Sprintf("%s (%d)", k, n))
			}
			sort.Strings(keys)
			t.Logf("%s form: %s; differs on %s", form, c, strings.Join(keys, ", "))
			want := map[string]bool{}
			for _, k := range p28Expected[form] {
				want[k] = true
				if count[k] == 0 {
					t.Errorf("expected to differ on %s, and it does not", k)
				}
			}
			for k := range count {
				if !want[k] {
					for _, d := range c.diffs {
						if strings.Contains(d, " "+k+":") {
							t.Errorf("not expected to differ on %s: %s", k, d)
							break
						}
					}
				}
			}
		})
	}
}
