//go:build go1.22

package cns

// The order of a command's steps the backend writes (LoopOrder, from the IR's steps) against the order IKEMEN GO's
// compiler computes (Command.loopOrder, which ReadCommandSymbols sets before a MUGEN character's compatibility
// rewrite), on random command definitions compiled by IKEMEN GO's own code as compiler.go compiles them. Written for
// vibugen.

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// vgRandCmd is a random definition: MUGEN-style motions, random steps of any key IKEMEN GO reads (its own L, R, N,
// d, w, m and "|" included) with "/", "~", a charge, "$" and ">", and definitions IKEMEN GO's compiler errs on.
func vgRandCmd(r *rand.Rand) string {
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	key := func() string {
		p := ""
		if r.Intn(4) == 0 {
			p = "~"
			if r.Intn(4) == 0 {
				p += pick("2", "10", "30")
			}
		}
		if r.Intn(6) == 0 {
			p = "/" + p
		}
		if r.Intn(100) < 55 {
			if r.Intn(4) == 0 {
				p += "$"
			}
			return p + pick("U", "D", "B", "F", "UB", "UF", "DB", "DF", "L", "R", "UL", "DR", "N")
		}
		return p + pick("a", "b", "c", "x", "y", "z", "s", "d", "w", "m")
	}
	switch n := r.Intn(100); {
	case n < 25:
		return pick("~D, DF, F, x", "~F, D, DF, a", "~30B, F, a", "F, F", "D, D, x", "/F, x", "x+y", "~D, DF, >F, c",
			"~D, DF, F, >c", "~$D, $U, s", "B, F, ~F, F", "~a, b, ~b", "F, x, F", "D, ~D, D, ~D, x")
	case n < 95:
		var steps []string
		for i, ns := 0, 1+r.Intn(6); i < ns; i++ {
			var keys []string
			for j, nk := 0, 1+r.Intn(5)/4; j < nk; j++ {
				keys = append(keys, key())
			}
			sep := "+"
			if r.Intn(12) == 0 {
				sep = "|"
			}
			s := strings.Join(keys, sep)
			if r.Intn(7) == 0 {
				s = ">" + s
			}
			steps = append(steps, s)
		}
		return strings.Join(steps, ", ")
	default:
		return pick("F,,x", "F, x,", "x+", "F+x|y", "Fx", "q", "~~F, x", ", F", "")
	}
}

func TestLoopOrderOfCompiled(t *testing.T) {
	r := rand.New(rand.NewSource(20261211))
	n, notReversed, bad := 0, 0, 0
	orders := map[string]bool{}
	for n < 20000 {
		src := vgRandCmd(r)
		c := newCommand()
		c.name = "t"
		c.maxtime, c.maxbuftime, c.maxsteptime = 15, 1, 15
		c.autogreater = r.Intn(5) > 0
		c.buffer_hitpause, c.buffer_pauseend, c.buffer_shared = true, true, true
		_ = c.ReadCommandSymbols(src, NewCommandKeyRemap()) // a MUGEN character's errors are ignored (compiler.go)
		if r.Intn(4) > 0 {
			c.ApplyBackwardCompatibility(0)
		}
		vc := vgCommand{Name: vgText("t"), Time: c.maxtime, BufferTime: c.maxbuftime, StepTime: c.maxsteptime}
		for _, s := range c.steps {
			vs := vgCmdStep{Greater: s.greater, OrLogic: s.orLogic}
			for _, k := range s.keys {
				vs.Keys = append(vs.Keys, vgCmdKey{Key: byte(k.key), Slash: k.slash, Tilde: k.tilde, Dollar: k.dollar,
					ChargeTime: k.chargetime})
			}
			vc.Steps = append(vc.Steps, vs)
		}
		ics, err := vgLiftCommands([]vgCommand{vc})
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		got, err := LoopOrder(ics[0])
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.loopOrder) {
			if bad++; bad <= 10 {
				t.Errorf("%q: LoopOrder gives %v, IKEMEN GO's compiler %v", src, got, c.loopOrder)
			}
		}
		reversed := true
		for i, s := range c.loopOrder {
			reversed = reversed && s == len(c.loopOrder)-1-i
		}
		if !reversed {
			notReversed++
		}
		orders[fmt.Sprint(c.loopOrder)] = true
		n++
	}
	t.Logf("%d definitions, %d distinct orders, %d of them not simply backwards; %d differ", n, len(orders),
		notReversed, bad)
	// The check can fail for the reason it is here: a backwards order alone would differ on these.
	if notReversed < 1000 {
		t.Errorf("only %d definitions have a forward run: too few to tell the order from a reversal", notReversed)
	}
}
