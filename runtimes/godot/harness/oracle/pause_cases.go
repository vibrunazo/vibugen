package main

// The cases of the pauses and of HitAdd (step 1d.2a), written for vibugen: three characters, in one another's states or their
// own, take a row of steps in an order drawn at random. Each step is IKEMEN GO's own code (ikemen_pause.go): a Pause, a
// SuperPause or a HitAdd, the pauses' part of a tick, of a character's actionPrepare and of its update; two of the case's own
// change what those read (the global flags asserted, a character's state). After each step the case writes every character that it
// changed and, if it changed them, the two pauses. harness/camera_adapter.gd's _run_pause takes the same steps with the
// runtime's port.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// pauseOp: the two pauses as the case begins (time, buffer, player, endcmdbuftime), each character, the steps
type pauseOp struct {
	Super, Pause [4]int32
	Chars        []pauseStart
	Steps        []pauseStep
}

// pauseStart: what the steps read of a character. Mul: superDefenseMul, its buffer, fallDefenseMul, customDefense; Hits:
// hitCount, uniqHitCount, receivedHits
type pauseStart struct {
	Move, Prev                             [2]int32
	Dark, HitPause, Defence, DefenceUp     int32
	Mul                                    [4]string
	Delay                                  bool
	StateNo, StateTime, Fallcount, Recover int32
	Hits                                   [3]int32
	Buffers                                bool      // it buffers its commands through a hit pause (input.pauseonhitpause)
	Offset                                 [3]string // its hit's offsets, still to be added to its place
}

// pauseStep is one step (What) of character C. Time and Move are a pause's; End its endcmdbuftime; On and F SuperPause's
// unhittable and p2defmul; Anim, Ffx and At its spark. HitAdd's value is Time. A state step sets the move type (Ffx), the
// state's number (Time) and time (Move) and the hit pause left (End). A commands step says how every character's commands
// are buffered
type pauseStep struct {
	What            string
	C               int
	Time, Move, End int32
	On              bool
	F               string
	Anim            int32
	Ffx             string
	At              [2]string
}

// pauseChar: all that a step may change of a character, as camera_adapter.gd's _pause_char writes it
func pauseChar(c *Char) string {
	snd := ""
	for _, e := range sys.explods[c.playerNo] {
		if e.id == IErr { // its action does not exist: it goes with the next update
			continue
		}
		snd += fmt.Sprintf(" spark %d:%d:%s:%s:%s:%s:%d", e.ownerId, e.animNo, e.anim_ffx, encF(e.relativePos[0]),
			encF(e.relativePos[1]), encF(e.facing), e.sprpriority)
	}
	return fmt.Sprintf("%d mt %d %d prev %d %d dark %d ut %d pb %d at %d super %s %s fall %s def %s hits %d %d %d ht %d ak %d fc %d dr %d hb %d %d tg %v pt %d pos %s %s %s%s",
		c.id, c.superMovetime, c.pauseMovetime, c.prevSuperMovetime, c.prevPauseMovetime, c.ignoreDarkenTime,
		c.unhittableTime, Btoi(c.pauseBool), c.acttmp, encF(c.superDefenseMul), encF(c.superDefenseMulBuffer),
		encF(c.fallDefenseMul), encF(float32(c.finalDefense)), c.hitCount, c.uniqHitCount, c.receivedHits, c.hittmp, c.atktmp,
		c.ghv.fallcount, c.ghv.down_recovertime, c.hitby[0].flag, c.hitby[0].time, c.targets, c.pauseTimeTrigger(),
		encF(c.pos[0]), encF(c.pos[1]), encF(c.pos[2]), snd) + overOf(c)
}

func pauseWorld() string {
	return fmt.Sprintf("%d %d %d %d / %d %d %d %d / %d %d %d %d", sys.supertime, sys.supertimebuffer, sys.superplayerno,
		sys.superendcmdbuftime, sys.pausetime, sys.pausetimebuffer, sys.pauseplayerno, sys.pauseendcmdbuftime,
		Btoi(sys.gsf(GSF_nokoslow)), Btoi(sys.gsf(GSF_timerfreeze)), Btoi(sys.gsf(GSF_intro)), Btoi(sys.gsf(GSF_roundnotover)))
}

var pauseMoves = map[string]MoveType{"I": MT_I, "A": MT_A, "H": MT_H}

func runPause(chars []*Char, op *pauseOp) string {
	flags := sys.specialFlag
	defer func() {
		sys.specialFlag = flags
		sys.supertime, sys.supertimebuffer, sys.superplayerno, sys.superendcmdbuftime = 0, 0, 0, 0
		sys.pausetime, sys.pausetimebuffer, sys.pauseplayerno, sys.pauseendcmdbuftime = 0, 0, 0, 0
	}()
	sys.specialFlag = 0
	sys.supertime, sys.supertimebuffer, sys.superplayerno, sys.superendcmdbuftime = op.Super[0], op.Super[1], int(op.Super[2]), op.Super[3]
	sys.pausetime, sys.pausetimebuffer, sys.pauseplayerno, sys.pauseendcmdbuftime = op.Pause[0], op.Pause[1], int(op.Pause[2]), op.Pause[3]
	last := make([]string, len(chars))
	for i, c := range chars {
		x := op.Chars[i]
		c.teamside-- // IKEMEN GO's sides are 0 and 1; the case holds the runtime's, 1 and 2
		c.cmd, c.ownpal = &struct{}{}, true
		c.superMovetime, c.pauseMovetime = x.Move[0], x.Move[1]
		c.prevSuperMovetime, c.prevPauseMovetime = x.Prev[0], x.Prev[1]
		c.ignoreDarkenTime, c.hitPauseTime = x.Dark, x.HitPause
		c.superDefenseMul, c.superDefenseMulBuffer = f32(x.Mul[0]), f32(x.Mul[1])
		c.fallDefenseMul, c.customDefense, c.defenseMulDelay = f32(x.Mul[2]), f32(x.Mul[3]), x.Delay
		c.global.defenceBase = x.Defence
		c.global.data.fall.defence_mul = (float32(x.DefenceUp) + 100) / 100 // char.go 4027
		c.ss.no, c.ss.time = x.StateNo, x.StateTime
		if c.global.constants = map[string]float32{}; x.Buffers {
			c.global.constants["input.pauseonhitpause"] = 1
		}
		c.hitCount, c.uniqHitCount, c.receivedHits = x.Hits[0], x.Hits[1], x.Hits[2]
		c.ghv.fallcount, c.ghv.down_recovertime = x.Fallcount, x.Recover
		c.ghv.xoff, c.ghv.yoff, c.ghv.zoff = f32(x.Offset[0]), f32(x.Offset[1]), f32(x.Offset[2])
		last[i] = pauseChar(c)
	}
	world := pauseWorld()
	var out []string
	for _, s := range op.Steps {
		c := chars[s.C]
		switch s.What {
		case "pause":
			sys.pauseendcmdbuftime = s.End
			c.setPauseTime(s.Time, s.Move)
		case "super":
			sys.superendcmdbuftime = s.End
			c.superPauseEnd(c, s.Anim, s.Ffx, [3]float32{f32(s.At[0]), f32(s.At[1]), 0}, s.Time, s.Move, s.On, f32(s.F))
		case "flags":
			sys.specialFlag = GSF_nokoslow | GSF_timerfreeze | GSF_intro | GSF_roundnotover
		case "timers":
			sys.stepPauses()
		case "prepare":
			c.preparePause()
		case "update":
			c.updateHurt()
		case "hitadd":
			c.hitAdd(s.Time)
		case "state":
			c.ss.moveType, c.ss.no, c.ss.time, c.hitPauseTime = pauseMoves[s.Ffx], s.Time, s.Move, s.End
		}
		line := s.What
		for i, g := range chars {
			if now := pauseChar(g); now != last[i] {
				last[i] = now
				line += " / " + now
			}
		}
		if now := pauseWorld(); now != world {
			world = now
			line += " / world " + now
		}
		if s.What == "commands" {
			for _, g := range chars {
				hold, extra := g.pauseCommands()
				line += fmt.Sprintf(" / %d %d", Btoi(hold), extra)
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, " | ")
}

// genPause draws the pause cases
func genPause(r *rand.Rand, stage func() camStage, emit func(camCase) string) int {
	const cases = 6000
	rc := rand.New(rand.NewSource(20261232)) // the commands' steps, drawn apart so the others stay as they were
	ro := rand.New(rand.NewSource(20261233)) // and the hits' offsets
	rv := rand.New(rand.NewSource(20261238)) // and the HitOverride slots
	off := func() string { return encF([]float32{0, 0, 12.5, -7.3}[ro.Intn(4)]) }
	arms, own := map[string]int{}, map[string]int{}
	of := func(vs ...int32) int32 { return vs[r.Intn(len(vs))] }
	mul := func(vs ...float32) string { return encF(vs[r.Intn(len(vs))]) }
	pause := func() [4]int32 {
		return [4]int32{of(0, 0, 1, 2, 30), of(0, 0, -1, -4, -31), of(0, 1, 2), of(0, 0, 5, -1)}
	}
	for i := 0; i < cases; i++ {
		chars := drawChars(r, 3, false)
		drawOwn(r, chars, []int32{0, 5050}, own)
		op := &pauseOp{Super: pause(), Pause: pause()}
		for j := range chars {
			h := chars[j].Hit
			h.Targets, h.GhvTargetedBy = nil, nil
			h.Teamside = int(of(1, 1, 1, 2, 0)) // of two sides, or none
			if j == 1 {
				h.Teamside = int(of(2, 2, 2, 1, 0))
			}
			if r.Intn(8) == 0 {
				h.Targets = append(h.Targets, 99) // a target that is no longer there
			}
			h.UnhittableTime = of(0, 0, 1, 6)
			chars[j].Acttmp = int8(of(-2, 0, 1, 1))
			randOver(rv, &h.Res, []int32{0, 5050}, own)
			op.Chars = append(op.Chars, pauseStart{Move: [2]int32{of(0, 0, 1, 7), of(0, 0, 1, 7)}, Prev: [2]int32{of(0, 0, 3), of(0, 0, 3)},
				Dark: of(0, 1, 9), HitPause: of(0, 0, 0, 3), Defence: of(100, 80, 125, 0), DefenceUp: of(50, 0, 33),
				Mul:   [4]string{mul(1, 1, 1.5), mul(1, 1, 1.5, 0.3), mul(1, 1, 1.5), mul(1, 1, 0.7, 2)},
				Delay: r.Intn(2) == 0, StateNo: of(0, 5070, 5100, 5150), StateTime: of(0, 1, 1), Fallcount: of(0, 1, 2),
				Recover: of(-3, 0, 9, 20, 21, 60), Hits: [3]int32{of(0, math.MaxInt32), of(0, math.MaxInt32), of(0, 0, 4, math.MaxInt32)},
				Buffers: rc.Intn(2) == 0, Offset: [3]string{off(), off(), off()}})
		}
		for a := range chars {
			for b := range chars {
				if a != b && r.Intn(4) == 0 {
					chars[a].Hit.Targets = append(chars[a].Hit.Targets, int32(56+b))
					chars[b].Hit.GhvTargetedBy = append(chars[b].Hit.GhvTargetedBy, [2]int32{int32(56 + a), int32(r.Intn(16))})
				}
			}
		}
		for n := 10 + r.Intn(8); n > 0; n-- {
			s := pauseStep{C: r.Intn(3), F: encF(1), At: [2]string{encF(0), encF(0)}}
			switch d := r.Intn(20); {
			case d < 3:
				s.What, s.Time, s.Move, s.End = "pause", of(-5, 0, 1, 12, 40, math.MaxInt32), of(-2, 0, 1, 11, 12, 13, 40), of(-1, 0, 5, 12, 13)
			case d < 6:
				s.What, s.Time, s.Move, s.End = "super", of(-5, 0, 1, 12, 40, math.MaxInt32), of(-2, 0, 1, 11, 12, 13, 40), of(-1, 0, 5, 12, 13)
				s.On, s.F = r.Intn(3) != 0, mul(1, 1.5, 0.7, 3)
				s.Anim, s.Ffx = of(-1, 0, 100), []string{"f", "f", "s"}[r.Intn(3)]
				s.At = [2]string{encF(float32(r.Intn(81)-40) * 0.7), encF(float32(r.Intn(81)-60) * 0.7)}
			case d < 7:
				s.What = "flags"
			case d < 10:
				s.What = "timers"
			case d < 14:
				s.What = "prepare"
			case d < 17:
				s.What = "update"
			case d < 18:
				s.What, s.Time = "hitadd", of(0, 1, 3, -2)
			default:
				s.What, s.Ffx = "state", []string{"I", "A", "H", "H", "H"}[r.Intn(5)]
				s.Time, s.Move, s.End = of(0, 5070, 5100, 5150), of(0, 1, 1), of(0, 0, 3)
			}
			op.Steps = append(op.Steps, s)
			if rc.Intn(4) == 0 {
				op.Steps = append(op.Steps, pauseStep{What: "commands", F: encF(1), At: [2]string{encF(0), encF(0)}})
			}
		}
		res := emit(camCase{Kind: "pause", Stage: stage(), Chars: chars, Op: &ownOp{Pause: op}})
		for _, step := range strings.Split(res, " | ") {
			what := strings.Fields(step)[0]
			if strings.Contains(step, " / ") {
				arms[what]++
			}
			if what == "prepare" && strings.Contains(step, " pb 1 ") {
				arms["prepare, held"]++
			}
		}
	}
	fmt.Printf("pause, %d cases; steps that change something, by kind:", cases)
	printArms(arms)
	return cases
}
