package main

// The cases of the palette effects, the afterimages and the shake (step 1d.2b), written for vibugen: two characters, of localcoords of
// their own, take a row of steps in an order drawn at random. A step sets a palette effect, afterimages or the shake, as the controllers
// leave them (TestHitDefStorage checks those against IKEMEN GO's own), changes a character, runs a tick of IKEMEN GO's own PalFX.step,
// for each character and for the match's two, and EnvShake.update, or cues the drawing (Char.cueDraw). After a tick the case writes the
// effects and the shake whole; after a cue, every picture, in the order IKEMEN GO adds them, with its place, its size, its priority and its
// colours. harness/camera_adapter.gd's _run_effects takes the same steps with the runtime's port.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

type effectOp struct {
	Mugen    [][2]uint16
	Xscale   [][2]string // [Size]'s xscale and yscale
	Localscl []string    // each one's own scale while its state is another's
	Steps    []effectStep
}

// effectStep is one step (What) of character C. palfx: Fx, on it (On 0), on everything (1) or on the stage (2); give: the one hit takes
// the other's HitDef's; images: Images; imagetime: Time; shake: Time and Wave; char: the rest; cue: Ends
type effectStep struct {
	What       string
	C, On      int
	Fx         *effectFx     `json:",omitempty"`
	Images     *effectImages `json:",omitempty"`
	Time       int32
	Wave       [3]string
	Pos        [2]string
	Offset     [2]string
	Facing     string
	Prio, Elem int32
	Acttmp     int8
	Hitpause   int32
	Shaken     int32 // hitshaketime
	StateTime  int32
	Darken     int32 // ignoreDarkenTime
	Invisible  bool
	Paused     bool
	Ends       bool
	Turned     bool // AngleDraw on this tick, by Angle degrees and Scale; Trans and Alpha are Trans's
	Angle      string
	Scale      [2]string
	Trans      int32
	Alpha      [2]int32
}

type effectFx struct {
	Time, Period int32
	Color        string
	Add, Mul     [3]int32
	Sinadd       [3]int32
	Invert       bool
	Blend        int32 // of a HitDef's: invertblend
	NoTime       bool  // its controller has no time
}

// def is the effect as its controller asks for it
func (x *effectFx) def() PalFXDef {
	def := *newPalFXDef()
	def.time, def.color, def.add, def.mul, def.invertall, def.invertblend = x.Time, f32(x.Color), x.Add, x.Mul, x.Invert, x.Blend
	def.sinadd, def.cycletime[0] = x.Sinadd, x.Period
	if x.NoTime {
		def.time = newPalFXDef().time
	}
	return def
}

type effectImages struct {
	Time, Length, Timegap, Framegap, Color int32
	Trans                                  int32
	Alpha                                  [2]int32
	Bright, Contrast, Postbright, Add      [3]int32
	Mul                                    [3]string
	Invert, Hitpause                       bool
}

func effectState(p *PalFX) string {
	return fmt.Sprintf("%d %d %d add %v mul %v color %s invert %d %d neg %d", Btoi(p.enable), p.time, p.sintime[0], p.eAdd, p.eMul, encF(p.eColor),
		Btoi(p.eInvertall), p.eInvertblend, Btoi(p.eAllowNeg))
}

func runEffects(chars []*Char, op *effectOp) string {
	defer func() { sys.allPalFX, sys.bgPalFX, sys.spriteList, vgEnds = nil, nil, nil, true }()
	sys.allPalFX, sys.bgPalFX, sys.envShake = newPalFX(), newPalFX(), EnvShake{}
	sys.envShake.clear()
	sys.cfg.Config.AfterImageMax = 128
	for i, c := range chars {
		c.global.mugenver = op.Mugen[i]
		c.localscl, c.zScale, c.angleDrawScale, c.ownpal = f32(op.Localscl[i]), 1, [2]float32{1, 1}, true
		c.size.xscale, c.size.yscale = f32(op.Xscale[i][0]), f32(op.Xscale[i][1])
		c.palfx, c.aimg, c.trans, c.alpha, c.minus = newPalFX(), nil, TT_default, [2]int32{255, 0}, 1
		c.anim = &Animation{spr: &Sprite{}}
	}
	eleven := func(c *Char) bool { return c.global.mugenver == [2]uint16{1, 1} && c.global.ikemenver == [3]uint16{} }
	near := func(x float32) string { // 0 where Go's sine and Godot's differ, beside a root: by less than 1e-15 of a pixel
		if math.Abs(float64(x)) < 1e-12 {
			x = 0
		}
		return encF(x)
	}
	var out []string
	for _, s := range op.Steps {
		c := chars[s.C]
		line := s.What
		switch s.What {
		case "palfx":
			def := s.Fx.def()
			p := []*PalFX{c.palfx, sys.allPalFX, sys.bgPalFX}[s.On]
			p.clearWithNeg(s.On == 0)
			if s.On == 2 {
				def.invertblend = -3
			} else if s.On == 0 && eleven(c) {
				def.invertblend = -2
			}
			p.PalFXDef = def
		case "images":
			c.aimg = newAfterImage()
			if eleven(c) {
				c.aimg.palfx[0].invertblend = -2
			}
			ai, x := c.aimg, s.Images
			ai.time, ai.length, ai.timegap, ai.framegap, ai.trans, ai.alpha = x.Time, x.Length, x.Timegap, x.Framegap, TransType(x.Trans), x.Alpha
			ai.setPalColor(x.Color)
			ai.setPalInvertall(x.Invert)
			ai.palfx[0].eAdd, ai.palfx[0].eMul, ai.postbright, ai.add = x.Bright, x.Contrast, x.Postbright, x.Add
			ai.mul, ai.ignorehitpause = f32s3(x.Mul), x.Hitpause
			ai.setup(c)
		case "imagetime":
			if c.aimg != nil && c.aimg.timegap > 0 {
				c.aimg.time, c.aimg.timecount = s.Time, 0
			}
		case "shake":
			es := &sys.envShake
			es.clear()
			es.time, es.ampl, es.freq, es.phase = s.Time, f32(s.Wave[0]), f32(s.Wave[1]), f32(s.Wave[2])
			es.mul, es.dir, es.diradd, es.decay = f32(s.Pos[0]), f32(s.Pos[1]), f32(s.Offset[0]), f32(s.Offset[1])
			es.setDefaultPhase()
			es.restart()
		case "char":
			c.interPos, c.offset = [3]float32{f32(s.Pos[0]), f32(s.Pos[1]), 0}, [2]float32{f32(s.Offset[0]), f32(s.Offset[1])}
			c.facing, c.sprPriority, c.anim.curelem, c.acttmp, c.hitPauseTime = f32(s.Facing), s.Prio, s.Elem, s.Acttmp, s.Hitpause
			c.ghv.hitshaketime, c.ss.time, c.ignoreDarkenTime, c.pauseBool = s.Shaken, s.StateTime, s.Darken, s.Paused
			c.unsetASF(ASF_invisible)
			if s.Invisible {
				c.setASF(ASF_invisible)
			}
			c.unsetCSF(CSF_angledraw)
			if s.Turned {
				c.setCSF(CSF_angledraw)
			}
			c.anglerot[0], c.angleDrawScale = f32(s.Angle), [2]float32{f32(s.Scale[0]), f32(s.Scale[1])}
			c.trans, c.alpha = TransType(s.Trans), s.Alpha
		case "tick":
			for _, x := range chars {
				if !x.pauseBool {
					x.palfx.step()
				}
				line += " / " + effectState(x.palfx)
			}
			sys.allPalFX.step()
			sys.bgPalFX.step()
			sys.envShake.update()
			es := &sys.envShake
			line += fmt.Sprintf(" / %s / %s / shake %d %d %s %s", effectState(sys.allPalFX), effectState(sys.bgPalFX), es.time, es.curTime,
				near(es.curOffset[0]), near(es.curOffset[1]))
		case "cue":
			vgEnds = s.Ends
			sys.spriteList, sys.afterImageCount = sys.spriteList[:0], [3]int32{}
			for i, x := range chars {
				from := len(sys.spriteList)
				x.cueDraw()
				line += fmt.Sprintf(" / %d %d", i, Btoi(x.aimg != nil))
				for _, d := range sys.spriteList[from:] {
					line += fmt.Sprintf(" ; %d at %s %s f %s pr %d dark %d", d.anim.curelem, encF(d.pos[0]), encF(d.pos[1]), encF(d.facing), d.priority, Btoi(d.undarken))
					if d.pfx != x.palfx {
						p := d.pfx
						line += fmt.Sprintf(" of it t %d %v add %v mul %v color %s invert %d %d", d.trans, d.alpha, p.eAdd, p.eMul, encF(p.eColor), Btoi(p.eInvertall), p.eInvertblend)
					}
					if d.pfx == x.palfx {
						line += fmt.Sprintf(" t %d %v", d.trans, d.alpha)
					}
					line += " size " + encF(d.scl[0]) + " " + encF(d.scl[1]) + " turned " + encF(d.rot.angle)
				}
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, " | ")
}

// genEffects draws the effect cases
func genEffects(r *rand.Rand, stage func() camStage, emit func(camCase) string) int {
	const cases = 3000
	own, arms := map[string]int{}, map[string]int{}
	of := func(vs ...int32) int32 { return vs[r.Intn(len(vs))] }
	fl := func(vs ...float32) string { return encF(vs[r.Intn(len(vs))]) }
	at := func(n int, k float32) string { return encF(float32(r.Intn(2*n+1)-n) * k) }
	three := func(lo, hi int32) [3]int32 {
		return [3]int32{lo + r.Int31n(hi-lo+1), lo + r.Int31n(hi-lo+1), lo + r.Int31n(hi-lo+1)}
	}
	rt := rand.New(rand.NewSource(20270102)) // what AngleDraw and Trans do, drawn apart so the cases stay as they were
	oft := func(vs ...float32) string { return encF(vs[rt.Intn(len(vs))]) }
	for i := 0; i < cases; i++ {
		chars := drawChars(r, 2, false)
		drawOwn(r, chars, []int32{0, 5050}, own)
		op := &effectOp{}
		for range chars {
			op.Mugen = append(op.Mugen, [][2]uint16{{1, 1}, {1, 0}, {0, 5}}[r.Intn(3)])
			op.Xscale = append(op.Xscale, [2]string{fl(1, 1, 0.85, 1.2), fl(1, 1, 0.9)})
			op.Localscl = append(op.Localscl, fl(1, 1, 0.5, 0.25, 320.0/427))
		}
		char := func() effectStep {
			alpha := [2]int32{rt.Int31n(256), rt.Int31n(256)}
			return effectStep{Turned: rt.Intn(2) == 0, Angle: oft(0, 30, -90, 725.5, 0.1), Scale: [2]string{oft(1, 1, 0.5, 1.3, 0.7), oft(1, 1, 2, 0.9)},
				Trans: rt.Int31n(5), Alpha: alpha, What: "char", C: r.Intn(2), Pos: [2]string{at(300, 0.7), at(100, 0.7)}, Offset: [2]string{fl(0, 0, 3.3), fl(0, 0, -5.7)},
				Facing: fl(1, -1), Prio: of(0, 0, 1, 3, -2), Elem: r.Int31n(9), Acttmp: int8(of(1, 1, 1, 0, -1, -2)), Hitpause: of(0, 0, 0, 5),
				Shaken: of(0, 0, 4), StateTime: r.Int31n(6), Darken: of(0, 0, 3), Invisible: r.Intn(4) == 0, Paused: r.Intn(5) == 0}
		}
		images := func() effectStep {
			x := &effectImages{Time: of(1, 5, 20, 40, -1, 0, 2), Length: of(20, 1, 6, 10, 60, 0, 3, 90, -4), Timegap: of(1, 1, 2, 3, 5), Framegap: of(4, 1, 2, 3, 0, 7),
				Color: of(256, 0, 100, 300, -7), Trans: of(4, 1, 2, 0), Alpha: [2]int32{of(-1, 255, 128), of(0, 255, 100)},
				Bright: three(-40, 60), Contrast: three(0, 300), Postbright: three(-9, 30), Add: three(-20, 30),
				Mul: [3]string{fl(0.65, 1, 0.9, 1.3), fl(0.65, 1, 0.5), fl(0.75, 0, 0.99)}, Invert: r.Intn(4) == 0, Hitpause: r.Intn(4) != 0}
			return effectStep{What: "images", C: r.Intn(2), Images: x}
		}
		op.Steps = append(op.Steps, char(), images())
		for n := 6 + r.Intn(8); n > 0; n-- {
			s := effectStep{C: r.Intn(2)}
			switch d := r.Intn(12); {
			case d < 4:
				s.What, s.On = "palfx", r.Intn(3)
				s.Fx = &effectFx{Time: of(1, 3, 10, -1, 0, 30), Period: of(0, 1, 2, 3, 7, 8, 30), Color: fl(1, 0, 0.5, 1.3), Add: three(-255, 255), Mul: three(0, 400),
					Sinadd: three(-128, 128), Invert: r.Intn(3) == 0, NoTime: r.Intn(8) == 0}
			case d < 6:
				s = images()
			case d < 7:
				s.What, s.Time = "imagetime", of(0, 2, 9, -1)
			case d < 9:
				s.What, s.Time = "shake", of(1, 4, 15, 30, 0, -3)
				s.Wave = [3]string{at(20, 1), fl(60, 90, 100, 0, 178.5), fl(float32(math.NaN()), 90, -45, 180)}
				s.Pos, s.Offset = [2]string{fl(1, 0.8, 0, 1.5), fl(0, 0, 90, 45)}, [2]string{fl(0, 0, 10), fl(0, 1, 2.5)} // mul, dir; diradd, decay
			default:
				s = char()
			}
			op.Steps = append(op.Steps, s)
			for m := r.Intn(12); m > 0; m-- { // and some ticks, in whole frames or in parts
				if r.Intn(3) == 0 {
					op.Steps = append(op.Steps, char())
				}
				op.Steps = append(op.Steps, effectStep{What: "tick"})
				for f := of(1, 1, 1, 3); f > 0; f-- {
					op.Steps = append(op.Steps, effectStep{What: "cue", Ends: f == 1})
				}
			}
		}
		res := emit(camCase{Kind: "effects", Stage: stage(), Chars: chars, Op: &ownOp{Effects: op}})
		for _, step := range strings.Split(res, " | ") {
			arms[strings.Fields(step)[0]]++
			arms["afterimages"] += strings.Count(step, " of it ")
			if strings.HasPrefix(step, "tick") && !strings.HasSuffix(step, "shake 0 0 00000000 00000000") {
				arms["ticks that shake"]++
			}
			if strings.HasPrefix(step, "tick / 1") {
				arms["ticks with an effect"]++
			}
		}
	}
	fmt.Printf("effects, %d cases; steps, by kind:", cases)
	printArms(arms)
	return cases
}
