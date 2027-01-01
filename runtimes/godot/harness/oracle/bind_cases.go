package main

// The cases of a target's bind and of the five controllers of a target (step 1d.1), written for vibugen: three characters,
// in one another's states or their own, hold one another as targets and take a row of steps in an order drawn at random.
// Each step is one of IKEMEN GO's own functions (ikemen_bind.go, ikemen_char.go, ikemen_hitresult.go): a controller of a
// target, BindToTarget, PosSet or PosAdd, the end of a character's turn that places those it holds, its posUpdate, the bind's part of its
// tick, the targets it lets go, or P2Dist between two of them. After each step the case writes every character that it
// changed. harness/camera_adapter.gd's _run_bind takes the same steps with the runtime's port.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// bindStep is one step: what character C does (What), with the step's own values. Id is a controller's target id; Cam the
// camera's x, for a PosSet; Minus where in its turn C is, which TargetState and the version read
type bindStep struct {
	What           string
	C, Other, Axis int
	Id, Time       int32
	Value          int32
	At             [3]string
	Cam            string
	Kill, On       bool
	Minus          int8
}

// bindChar: all that a step may change of a character, as camera_adapter.gd's _bind_char writes it
func bindChar(c *Char) string {
	tb := ""
	for _, v := range c.ghv.targetedBy {
		tb += fmt.Sprintf("%d:%d,", v[0], v[1])
	}
	return fmt.Sprintf("%d f %s off %s %s %s pushed %d life %d pow %d kill %d gh %d ch %d dh %d hid %d tb %s tg %v%s%s", c.id,
		encF(c.facing), encF(c.ghv.xoff), encF(c.ghv.yoff), encF(c.ghv.zoff), Btoi(c.pushed), c.life, c.power, Btoi(c.ghv.kill),
		Btoi(c.csf(CSF_gethit)), Btoi(c.stchtmp), Btoi(c.downHitOffset), c.ghv.hitid, tb, c.targets, bindOf(c), ownState(c))
}

// distOf: a distance; one that is no number has no sign to compare
func distOf(f float32) string {
	if math.IsNaN(float64(f)) {
		return "nan"
	}
	return encF(f)
}

func runBind(_ *Char, chars []*Char, k camCase) string {
	intro, win, hitter, cam, width := sys.intro, sys.winType, sys.lastHitter, sys.cam.Pos[0], sys.gameWidth
	share := sys.cfg.Options.Team.PowerShare
	defer func() {
		sys.intro, sys.winType, sys.lastHitter, sys.cam.Pos[0], sys.gameWidth = intro, win, hitter, cam, width
		sys.cfg.Options.Team.PowerShare = share
	}()
	sys.intro, sys.gameWidth, sys.cfg.Options.Team.PowerShare = 0, 320, true // as defaultConfig.ini sets it
	last := make([]string, len(chars))
	for i, c := range chars {
		c.lifeMax, c.powerMax, c.power, c.ss.physics = 1000, 3000, 500, ST_N
		c.teamside-- // IKEMEN GO's sides are 0 and 1; the case holds the runtime's, 1 and 2
		c.ghv.xoff, c.ghv.yoff, c.ghv.zoff = 3, 5, 7
		c.global.movement.down.gethit.offset = [2]float32{0, 15}
		c.size.head.pos, c.size.mid.pos = [2]float32{float32(7*i - 5), -90.5}, [2]float32{float32(3 - 4*i), -60.3}
		last[i] = bindChar(c)
	}
	var out []string
	for _, s := range k.Op.Steps {
		c := chars[s.C]
		for _, g := range chars {
			g.minus = 3
		}
		c.minus = s.Minus
		at := [3]float32{f32(s.At[0]), f32(s.At[1]), f32(s.At[2])}
		line := s.What
		switch s.What {
		case "bind":
			c.targetBind(c.getTarget(s.Id, -1), s.Time, at[0], at[1], at[2])
		case "state":
			c.targetState(c.getTarget(s.Id, -1), s.Value)
		case "facing":
			c.targetFacing(c.getTarget(s.Id, -1), s.Value)
		case "life":
			c.targetLifeAdd(c.getTarget(s.Id, -1), s.Value, s.Kill, s.On, true, true)
		case "to": // BindToTarget: Value the part, and NaN what it was not given
			if tar := c.getTarget(s.Id, -1); len(tar) > 0 {
				c.bindToTarget(tar, s.Time, at[0], at[1], at[2], HMF(s.Value))
			}
		case "vel":
			if s.Axis == 0 {
				c.targetVelSetX(c.getTarget(s.Id, -1), at[0])
			} else {
				c.targetVelSetY(c.getTarget(s.Id, -1), at[1])
			}
		case "power":
			c.targetPowerAdd(c.getTarget(s.Id, -1), s.Value)
		case "set":
			sys.cam.Pos[0] = f32(s.Cam)
			c.posSetAxis(s.Axis, sys.cam.Pos[0]/c.localscl+at[0], at[1], at[2])
		case "add":
			c.posAddAxis(s.Axis, at[0], at[1], at[2])
		case "place":
			c.placeHeld()
		case "tick":
			c.tickBind()
		case "move":
			c.downHitOffset = s.On
			c.posUpdate()
		case "drop":
			c.targetDrop(s.Id, -1, s.On)
		case "exit":
			c.exitTarget()
		case "gethit":
			c.unsetCSF(CSF_gethit)
			if s.On {
				c.setCSF(CSF_gethit)
			}
		case "dist":
			o := chars[s.Other]
			line += " " + distOf(c.distX(o, c)) + " " + distOf(c.distY(o, o))
		}
		for i, g := range chars {
			if now := bindChar(g); now != last[i] {
				last[i] = now
				line += " / " + now
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, " | ")
}

// holderReversal draws reversal_attr for one that holds targets: none, a ReversalDef, one that is spent, or what a spent HitDef leaves
func holderReversal(r *rand.Rand) int32 {
	return []int32{0, 0, IErr, 7 | 0x3fc0, (7 | 0x3fc0) | IErr}[r.Intn(5)]
}

// genBind draws the bind cases
func genBind(r *rand.Rand, stage func() camStage, emit func(camCase) string) int {
	const cases = 6000
	arms, own := map[string]int{}, map[string]int{}
	rv := rand.New(rand.NewSource(20261240)) // the ReversalDefs, drawn apart so the cases stay as they were
	rt := rand.New(rand.NewSource(20270101)) // BindToTarget and TargetVelSet, drawn apart for the same reason
	num := func() string { return encF(float32(r.Intn(241)-120) * 0.35) }
	for i := 0; i < cases; i++ {
		chars := drawChars(r, 3, false)
		drawOwn(r, chars, []int32{0, 300, 310, 5050}, own)
		for j := range chars {
			h := chars[j].Hit
			h.Ikemen = r.Intn(4) == 0
			h.Targets, h.GhvTargetedBy, h.GhvHitid = nil, nil, int32(r.Intn(3)-1)
			h.Res.GetHit, h.Res.Ko = r.Intn(4) == 0, false
			h.Res.RevAttr = holderReversal(rv)
			h.Res.Life = []int32{1000, 60, 1}[r.Intn(3)]
			chars[j].Acttmp = []int8{-2, 0, 1, 1}[r.Intn(4)]
			chars[j].Facing = encF([]float32{1, -1}[r.Intn(2)])
			chars[j].Pushed = r.Intn(3) == 0
			for a := range chars[j].OldPos { // a place behind the holder's for the held one to take over
				chars[j].OldPos[a] = encF(f32(chars[j].Pos[a]) - float32(r.Intn(9))*0.7)
				chars[j].InterPos[a] = encF(f32(chars[j].Pos[a]) - float32(r.Intn(5))*0.45)
			}
		}
		for a := range chars {
			for b := range chars {
				if a != b && r.Intn(5) < 3 {
					chars[a].Hit.Targets = append(chars[a].Hit.Targets, int32(56+b))
					chars[b].Hit.GhvTargetedBy = append(chars[b].Hit.GhvTargetedBy, [2]int32{int32(56 + a), int32(r.Intn(16))})
				}
			}
		}
		op := &ownOp{}
		for n := 8 + r.Intn(7); n > 0; n-- {
			s := bindStep{C: r.Intn(3), Axis: r.Intn(3), Id: []int32{-1, -1, -1, 0, 1}[r.Intn(5)], At: [3]string{num(), num(), num()},
				Kill: r.Intn(2) == 0, On: r.Intn(3) == 0, Minus: 3, Cam: num()}
			s.Other = (s.C + 1 + r.Intn(2)) % 3
			switch d := r.Intn(26); {
			case d < 6:
				s.What, s.Time = "bind", []int32{1, 1, 2, 5, -1, -1, 0}[r.Intn(7)]
				for a := range s.At {
					if r.Intn(5) == 0 {
						s.At[a] = noPlace[a]
					}
				}
			case d < 8:
				s.What, s.Value = "state", []int32{-1, 0, 300, 310}[r.Intn(4)]
			case d < 9:
				s.What, s.Value = "facing", int32(r.Intn(5)-2)
			case d < 10:
				s.What, s.Value = "life", []int32{-900, -45, -1, 0, 20}[r.Intn(5)]
			case d < 11:
				s.What, s.Value = "power", []int32{-900, -45, 0, 20, 2990}[r.Intn(5)]
			case d < 12:
				s.What = "set"
			case d < 14:
				s.What = "add"
			case d < 18:
				s.What = "place"
			case d < 21:
				s.What = "tick"
			case d < 23:
				s.What = "move"
			case d < 24:
				s.What = "dist"
			case d < 25:
				s.What = "drop"
			default:
				s.What = []string{"exit", "gethit", "gethit"}[r.Intn(3)]
			}
			if s.What != "place" && s.What != "tick" && s.What != "move" && s.What != "exit" && s.What != "gethit" {
				s.Minus = []int8{-1, -2, -3, -4, 1}[r.Intn(5)]
			}
			op.Steps = append(op.Steps, s)
			if rt.Intn(4) == 0 {
				t := bindStep{What: "vel", C: rt.Intn(3), Axis: rt.Intn(2), Id: []int32{-1, -1, 0, 1}[rt.Intn(4)], Minus: 3, Cam: s.Cam, Other: s.Other}
				for a := range t.At {
					t.At[a] = encF(float32(rt.Intn(241)-120) * 0.35)
				}
				if rt.Intn(3) != 0 {
					t.What, t.Time, t.Value = "to", []int32{1, 1, 2, -1, 0}[rt.Intn(5)], int32(rt.Intn(3))
					for a := range t.At {
						if a == 2 || rt.Intn(8) < 1+3*a { // what it was not given, or a value that is none; no MUGEN character gives a depth
							t.At[a] = encF(float32(math.NaN()))
						}
					}
				}
				op.Steps = append(op.Steps, t)
			}
			if s.What == "exit" && rv.Intn(2) == 0 { // the two who may hold it bind it again: one with a ReversalDef still has it on its list
				for o := 1; o < 3; o++ {
					op.Steps = append(op.Steps, bindStep{What: "bind", C: (s.C + o) % 3, Id: -1, Time: int32(1 + rv.Intn(3)), At: s.At, Minus: -2, Cam: s.Cam, Other: s.C})
				}
				for t := 1 + rv.Intn(3); t > 0; t-- {
					op.Steps = append(op.Steps, bindStep{What: "tick", C: s.C, At: s.At, Minus: 3, Cam: s.Cam, Other: s.Other})
				}
			}
			if s.What == "add" || s.What == "set" { // read before its own posUpdate clears it
				t := s
				t.What = "dist"
				op.Steps = append(op.Steps, t)
			}
		}
		res := emit(camCase{Kind: "bind", Stage: stage(), Chars: chars, Op: op})
		for _, step := range strings.Split(res, " | ") {
			what := strings.Fields(step)[0]
			if strings.Contains(step, " / ") || what == "dist" {
				arms[what]++
			}
			if what == "tick" || what == "drop" {
				if strings.Contains(step, " own 5050 ") {
					arms[what+" into 5050"]++
				}
			}
			if strings.Contains(step, "dist nan") || strings.Contains(step, " nan") {
				arms["dist, no number"]++
			}
		}
	}
	fmt.Printf("bind, %d cases; steps that change a character, by kind:", cases)
	printArms(arms)
	return cases
}
