package main

// The cases of the explods (step 1d.2b), written for vibugen: three characters, of localcoords and versions of their own and in one
// another's states or their own, take a row of steps in an order drawn at random. A step makes an explod or several, removes some, makes
// dust, moves a character or hits it, starts or ends a pause, or runs one frame of IKEMEN GO's own Explod.update (ikemen_explod.go),
// which begins a tick, ends one, both or neither. After each step the case writes every explod it changed, whole; after a frame,
// what is drawn too, in its order, with its place and size. harness/camera_adapter.gd's _run_explods takes the same steps with the
// runtime's port.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// explodOp: the screen's width, where the camera is (its left edge, its zoom, the ground), the match's tick, each character's version and actions, the common actions, the steps
type explodOp struct {
	Width   string
	Cam     [3]string
	Tick    int32
	Mugen   [][2]uint16
	Actions []map[int32]vgAction
	Common  map[int32]vgAction
	Images  []bool // whether a character has afterimages
	Order   []int  // the run order
	Steps   []explodStep
}

// explodStep is one step (What) of character C. make: Made; frame: Begins, Ends, Spd (how far into its tick it is); pauses: Super and
// Pause; char: Places (where it is, where it is drawn, its offset), Acttmp, Hit, State, Prio, Dark (ignoreDarkenTime), Invisible; remove: Id; dust: Places' first, Id its
// spacing, after so many ticks (Acttmp) the character has acted; fall: the shake the last hit left for its fall, Shake: time and ampl, and
// Wave: freq, phase, mul, dir, diradd and decay
type explodStep struct {
	What         string
	C            int
	Made         *explodMade `json:",omitempty"`
	Begins, Ends bool
	Spd          string
	Super, Pause int32
	Places       [3][3]string
	Acttmp       int8
	Hit          bool
	State, Id    int32
	Prio         int32
	Dark         int32
	Invisible    bool
	Shake        [2]int32
	Wave         [6]string
}

// explodMade: an explod's fields once its parameters are read
type explodMade struct {
	Id, Anim, Prio, Layer, Bind, Remove, Supermove, Pausemove int32
	Ffx, Postype, Space                                       string
	Pos, Vel, Accel                                           [3]string
	Scale                                                     [2]string
	Facing, Vfacing                                           string
	Ontop, Under, OnHit, Hitpause, OwnPal                     bool
}

var explodSpaces = []string{"", "stage", "screen"}

var explodPostypes = []string{"P1", "P2", "Front", "Back", "Left", "Right", "None"}

func encF3(v [3]float32) string { return encF(v[0]) + "," + encF(v[1]) + "," + encF(v[2]) }

func f32s3(v [3]string) [3]float32 { return [3]float32{f32(v[0]), f32(v[1]), f32(v[2])} }

// explodState: all that the runtime keeps of an explod, as camera_adapter.gd's _explod_state writes it
func explodState(e *Explod) string {
	return fmt.Sprintf("%d of %d %d%s t %d at %d to %d %d %s %s rm %d pos %s %s %s in %s rel %s off %s v %s f %s %s %s pr %d %d held %d an %d %d %d %d",
		e.id, e.ownerId, e.animNo, e.anim_ffx, e.time, e.timestamp, e.bindId, e.bindtime, explodPostypes[e.postype], explodSpaces[e.space],
		e.removetime, encF3(e.pos), encF3(e.oldPos), encF3(e.newPos), encF3(e.interPos), encF3(e.relativePos), encF3(e.offset),
		encF3(e.velocity), encF(e.facing), encF(e.relativef), encF(e.vfacing), e.sprpriority, e.layerno, Btoi(e.pauseBool),
		e.anim.curelem, e.anim.curelemtime, e.anim.curtime, Btoi(e.anim.loopend))
}

// explodsDrawn: the sprites the frame adds, sorted as each pass draws them (system.go 3684-3781): an explod by player and place among its
// explods, a character by its place, an afterimage by its character's and its step's; the last number, but an afterimage's, says whose
// palette effect it takes: 11 and up a character's, 0 none's
func explodsDrawn() string {
	names := map[*Animation]string{}
	images := map[*PalFX]string{}
	for i, l := range sys.chars {
		names[l[0].anim] = fmt.Sprintf("P%d", i)
		if l[0].aimg != nil {
			for n, p := range l[0].aimg.palfx {
				images[p] = fmt.Sprintf("P%d~%d", i, n)
			}
		}
	}
	for p, l := range sys.explods {
		for i, e := range l {
			names[e.anim] = fmt.Sprintf("%d.%d", p, i)
		}
	}
	sys.spriteList = sys.spriteList[:0]
	sys.afterImageCount = [3]int32{}
	for i, l := range sys.projs { // System.cueDraw (system.go 2765-2771): these first
		for j, p := range l {
			names[p.anim] = fmt.Sprintf("shot %d.%d", i, j)
			p.cueDraw()
		}
	}
	for _, c := range sys.charList.runOrder { // CharList.cueDraw (char.go 14224-14228)
		c.cueDraw()
	}
	sys.explodCueDraw()
	var out []string
	for _, pass := range []struct {
		layer int32
		under bool
	}{{0, true}, {0, false}, {1, false}} {
		vgDrawn = nil
		sys.spriteList.draw(pass.layer, pass.under, 0, 0, 1)
		for _, i := range vgDrawn {
			s := sys.spriteList[i]
			name, image := images[s.pfx]
			if !image {
				name = names[s.anim]
			}
			if image {
				out = append(out, fmt.Sprintf("%s %d", name, Btoi(s.undarken)))
				continue
			}
			if name[0] == 'P' {
				out = append(out, fmt.Sprintf("%s %d %d", name, Btoi(s.undarken), s.pfx.eAdd[0]))
				continue
			}
			out = append(out, fmt.Sprintf("%s %s %s %s %s %s %d %d %d", names[s.anim], encF(s.pos[0]), encF(s.pos[1]), encF(s.scl[0]), encF(s.scl[1]),
				encF(s.anim.start_scale[0]), Btoi(s.screen), Btoi(s.undarken), s.pfx.eAdd[0]))
		}
	}
	return strings.Join(out, "; ")
}

func runExplods(chars []*Char, op *explodOp) string {
	width, cam := sys.gameWidth, sys.cam
	defer func() {
		sys.cam = cam
		sys.gameWidth, sys.supertime, sys.pausetime, sys.matchTime = width, 0, 0, 0
		vgInterpolation, vgBegins, vgEnds = 1, true, true
		vgNoExplods(3)
	}()
	sys.gameWidth, sys.matchTime = f32(op.Width), op.Tick
	sys.cam.ScreenPos[0], sys.cam.Scale, sys.cam.zoff = f32(op.Cam[0]), f32(op.Cam[1]), f32(op.Cam[2])
	sys.cam.aspectcorrection, sys.cam.zoomanchorcorrection = 0, 0
	sys.explods, sys.vgActions, sys.vgCommon = make([][]*Explod, len(chars)), op.Actions, op.Common
	sys.cfg.Config.AfterImageMax = 128
	sys.charList.runOrder = nil
	for _, i := range op.Order {
		sys.charList.runOrder = append(sys.charList.runOrder, chars[i])
	}
	for i, c := range chars {
		c.global.mugenver = op.Mugen[i]
		c.anim, c.palfx, c.aimg, c.trans, c.zScale = &Animation{spr: &Sprite{}}, newPalFX(), nil, TT_default, 1
		c.size.xscale, c.size.yscale, c.angleDrawScale, c.sprPriority, c.ignoreDarkenTime = 1, 1, [2]float32{1, 1}, 0, 0
		c.palfx.eAdd[0] = int32(11 + i)
		if op.Images[i] {
			c.aimg = newAfterImage()
			c.aimg.time, c.aimg.length, c.aimg.framegap = -1, 3, 1
			c.aimg.setup(c)
		}
	}
	last := map[*Explod]string{}
	var out []string
	for _, s := range op.Steps {
		were := last
		last = map[*Explod]string{} // of those that remain: IKEMEN GO makes a new explod in a gone one's place
		c := chars[s.C]
		switch s.What {
		case "make":
			e, i := c.spawnExplod()
			if e == nil {
				break
			}
			x := s.Made
			e.id, e.animNo, e.anim_ffx, e.sprpriority, e.layerno, e.ontop, e.under = x.Id, x.Anim, x.Ffx, x.Prio, x.Layer, x.Ontop, x.Under
			e.bindtime, e.removetime, e.supermovetime, e.pausemovetime = x.Bind, x.Remove, x.Supermove, x.Pausemove
			e.relativePos, e.velocity, e.accel = f32s3(x.Pos), f32s3(x.Vel), f32s3(x.Accel)
			e.scale, e.relativef, e.vfacing = [2]float32{f32(x.Scale[0]), f32(x.Scale[1])}, f32(x.Facing), f32(x.Vfacing)
			e.removeongethit, e.ignorehitpause, e.ownpal = x.OnHit, x.Hitpause, x.OwnPal
			for n, name := range explodPostypes {
				if name == x.Postype {
					e.postype = PosType(n)
				}
			}
			for n, name := range explodSpaces {
				if name == x.Space {
					e.space = Space(n)
				}
			}
			e.setPos(c)
			c.commitExplod(i)
		case "game": // gameMakeAnim.Run (bytecode.go 7220-7272), its parameters read: Pos and Vel's pos and random, Scale the draw offset
			e, i := c.spawnExplod()
			if e == nil {
				break
			}
			x := s.Made
			e.id, e.layerno, e.sprpriority, e.ownpal = 0, 1, math.MinInt32, true
			e.relativePos = f32s3(x.Pos)
			if x.Under {
				e.layerno = 0
			}
			e.anim_ffx, e.animNo = x.Ffx, x.Anim
			c.size.draw.offset = [2]float32{f32(x.Scale[0]), f32(x.Scale[1])}
			e.relativePos[0] -= float32(c.size.draw.offset[0])
			e.relativePos[1] -= float32(c.size.draw.offset[1])
			e.setPos(c)
			c.commitExplod(i)
			c.size.draw.offset = [2]float32{}
		case "frame":
			vgBegins, vgEnds, vgInterpolation = s.Begins, s.Ends, f32(s.Spd)
			sys.explodUpdate()
			if s.Ends {
				sys.matchTime++
			}
		case "pauses":
			sys.supertime, sys.pausetime = s.Super, s.Pause
		case "char":
			c.pos, c.interPos, c.offset = f32s3(s.Places[0]), f32s3(s.Places[1]), [2]float32{f32(s.Places[2][0]), f32(s.Places[2][1])}
			c.acttmp, c.ss.no, c.sprPriority = s.Acttmp, s.State, s.Prio
			c.ignoreDarkenTime = s.Dark
			c.unsetASF(ASF_invisible)
			if s.Invisible {
				c.setASF(ASF_invisible)
			}
			c.unsetCSF(CSF_gethit)
			if s.Hit {
				c.setCSF(CSF_gethit)
			}
		case "remove":
			c.removeExplod(s.Id, -1)
		case "dust":
			c.makeDustSpacing = int(s.Acttmp)
			at := f32s3(s.Places[0])
			c.makeDust(at[0], at[1], at[2], int(s.Id))
		case "fall":
			g := &c.ghv
			g.fall_envshake_time, g.fall_envshake_ampl = s.Shake[0], s.Shake[1]
			g.fall_envshake_freq, g.fall_envshake_phase, g.fall_envshake_mul = f32(s.Wave[0]), f32(s.Wave[1]), f32(s.Wave[2])
			g.fall_envshake_dir, g.fall_envshake_diradd, g.fall_envshake_decay = f32(s.Wave[3]), f32(s.Wave[4]), f32(s.Wave[5])
			sys.envShake.clear()
			sys.envShake.time = 77
			c.vgFallShake(c)
			c.vgFallShake(c) // once: the second finds none left
		}
		line := s.What
		if s.What == "fall" {
			es := &sys.envShake
			line += fmt.Sprintf(" %d %d %s %s %s %s %s %s %s left %d", es.time, es.curTime, encF(es.ampl), encF(es.freq), encF(es.phase), encF(es.mul),
				encF(es.dir), encF(es.diradd), encF(es.decay), c.ghv.fall_envshake_time)
			for _, oc := range chars {
				line += fmt.Sprintf(" %d", c.vgFallAmpl(oc))
			}
		}
		for p, l := range sys.explods {
			n := 0
			for _, e := range l {
				if e.id == IErr { // its action does not exist: gone at the next update, and nothing finds it before
					continue
				}
				last[e] = explodState(e)
				if last[e] != were[e] {
					line += fmt.Sprintf(" / %d.%d %s", p, n, last[e])
				}
				n++
			}
			line += fmt.Sprintf(" / %d: %d", p, n)
			for _, id := range []int32{-1, 0, 1} {
				line += fmt.Sprintf(" %d", len(chars[p].getMultipleExplods(id, -1, false)))
			}
		}
		if s.What == "frame" {
			line += " / drawn " + explodsDrawn()
		}
		out = append(out, line)
	}
	return strings.Join(out, " | ")
}

// genExplods draws the explod cases
func genExplods(r *rand.Rand, stage func() camStage, emit func(camCase) string) int {
	const cases = 3000
	arms, own := map[string]int{}, map[string]int{}
	of := func(vs ...int32) int32 { return vs[r.Intn(len(vs))] }
	fl := func(vs ...float32) string { return encF(vs[r.Intn(len(vs))]) }
	at := func(n int, k float32) string { return encF(float32(r.Intn(2*n+1)-n) * k) }
	action := func() vgAction {
		x := vgAction{}
		for i := 1 + r.Intn(3); i > 0; i-- {
			x.Times = append(x.Times, of(1, 2, 3, 0))
		}
		if last := len(x.Times) - 1; x.Times[last] == 0 { // an action of no ticks at all is another matter: AnimClock's own
			x.Times[last] = of(-1, 2, 4)
		}
		x.Loop = int32(r.Intn(len(x.Times)))
		return x
	}
	rg := rand.New(rand.NewSource(20270101)) // GameMakeAnim's, drawn apart so the cases stay as they were
	rs := rand.New(rand.NewSource(20270103)) // and an Explod's space
	for i := 0; i < cases; i++ {
		chars := drawChars(r, 3, false)
		drawOwn(r, chars, []int32{0, 5050}, own)
		op := &explodOp{Width: fl(320, 320, 427, 640), Tick: of(1, 300)}
		op.Cam = [3]string{encF(float32(rs.Intn(601)-300) * 0.7), encF([]float32{1, 1, 0.8, 1.25}[rs.Intn(4)]), encF(float32(190 + rs.Intn(40)))}
		op.Common = map[int32]vgAction{0: action(), 120: action()}
		op.Order = r.Perm(3)
		for range chars {
			op.Mugen = append(op.Mugen, [][2]uint16{{1, 1}, {1, 0}, {0, 5}, {0, 0}}[r.Intn(4)])
			op.Actions = append(op.Actions, map[int32]vgAction{0: action(), 1: action()})
			op.Images = append(op.Images, r.Intn(3) == 0)
		}
		place := func() (p [3][3]string) {
			p[0] = [3]string{at(300, 0.7), at(100, 0.7), encF(0)}
			p[1] = p[0]
			if r.Intn(2) == 0 { // a frame within its tick: drawn on its way
				p[1] = [3]string{at(300, 0.7), at(100, 0.7), encF(0)}
			}
			p[2] = [3]string{fl(0, 0, 3.3), fl(0, 0, -5.7), encF(0)}
			return p
		}
		make1 := func(c int) explodStep {
			x := &explodMade{Id: of(0, 1, 2, -1), Anim: of(0, 1, 0, 1, 9), Ffx: []string{"", "", "s", "f"}[r.Intn(4)],
				Postype: explodPostypes[r.Intn(7)], Space: explodSpaces[rs.Intn(3)], Prio: of(0, 0, 0, 3, -2, math.MinInt32), Layer: of(0, 0, 1), Bind: of(1, 1, 0, -1, 4),
				Remove: of(-2, -2, -1, 0, 1, 5, -3), Supermove: of(0, 0, 2, -1, -3), Pausemove: of(0, 0, 2, -1, -3),
				Pos: [3]string{at(60, 0.7), at(60, 0.7), encF(0)}, Vel: [3]string{at(9, 0.35), at(9, 0.35), encF(0)},
				Accel: [3]string{fl(0, 0.1, -0.33), fl(0, 0.1, 0.45), encF(0)}, Scale: [2]string{fl(1, 0.5, 1.3), fl(1, 0.7)},
				Facing: fl(1, -1), Vfacing: fl(1, 1, -1), Ontop: r.Intn(5) == 0, Under: r.Intn(4) == 0,
				OnHit: r.Intn(3) == 0, Hitpause: r.Intn(3) != 0, OwnPal: r.Intn(3) == 0}
			return explodStep{What: "make", C: c, Made: x}
		}
		for n := 14 + r.Intn(10); n > 0; n-- {
			if rg.Intn(6) == 0 {
				num := func(n int, k float32) string { return encF(float32(rg.Intn(2*n+1)-n) * k) }
				op.Steps = append(op.Steps, explodStep{What: "game", C: rg.Intn(3), Made: &explodMade{Anim: []int32{0, 1, 0, 9, 120}[rg.Intn(5)],
					Ffx: []string{"f", "f", "", "s"}[rg.Intn(4)], Pos: [3]string{num(60, 0.7), num(60, 0.7), encF(0)},
					Scale: [2]string{num(8, 0.5), num(8, 1.25)}, Under: rg.Intn(3) == 0}})
			}
			s := explodStep{C: r.Intn(3)}
			switch d := r.Intn(20); {
			case d < 6:
				op.Steps = append(op.Steps, make1(s.C), make1(r.Intn(3)))
				continue
			case d < 15:
				s.What, s.Begins, s.Ends, s.Spd = "frame", r.Intn(3) != 0, r.Intn(3) != 0, encF(1)
				if !s.Ends {
					s.Spd = fl(0, 0.25, 0.7, 1)
				}
			case d < 16:
				s.What, s.Super, s.Pause = "pauses", of(0, 0, 9), of(0, 0, 9)
			case d < 18:
				s.What, s.Places, s.Acttmp, s.Hit, s.State = "char", place(), int8(of(-2, -1, 0, 1, 1)), r.Intn(2) == 0, of(0, 5000, 150, 120)
				s.Prio, s.Dark, s.Invisible = of(0, 1, 3, -2), of(0, 0, 4), r.Intn(4) == 0
			case d < 19:
				s.What, s.Id = "remove", of(-1, 0, 1, 7)
			default:
				s.What, s.Places, s.Acttmp, s.Id = "dust", place(), int8(of(0, 1, 2, 3, 9)), of(3, 1, 2, 0)
			}
			op.Steps = append(op.Steps, s)
		}
		op.Steps = append(op.Steps, explodStep{What: "fall", C: r.Intn(3), Shake: [2]int32{of(12, 1, 0, -2), of(-4, 7, 9, 0)},
			Wave: [6]string{fl(60, 90, 178), fl(float32(math.NaN()), 45), fl(1, 0.5), fl(0, 90), fl(0, 10), fl(0, 1)}})
		if i < 6 { // as many as a player may have, and more
			// first a frame: until then one whose action does not exist holds a place, in IKEMEN GO alone (docs/vibugen-vs-ikemen.md)
			op.Steps = append(op.Steps, explodStep{What: "frame", Begins: true, Ends: true, Spd: encF(1)})
			for n := 0; n < vgExplodMax+3; n++ {
				s := make1(i % 3)
				s.Made.Remove, s.Made.OnHit = -1, false
				s.Made.Anim, s.Made.Ffx = 0, ""
				op.Steps = append(op.Steps, s)
			}
			op.Steps = append(op.Steps, explodStep{What: "game", C: i % 3, Made: &explodMade{Ffx: "f", Pos: [3]string{encF(1), encF(2), encF(0)}, Scale: [2]string{encF(0), encF(0)}}})
			op.Steps = append(op.Steps, explodStep{What: "dust", C: i % 3, Places: place(), Acttmp: 3, Id: 1}, explodStep{What: "remove", C: i % 3, Id: 1}, make1(i%3), explodStep{What: "frame", Begins: true, Ends: true, Spd: encF(1)})
		}
		res := emit(camCase{Kind: "explods", Stage: stage(), Chars: chars, Op: &ownOp{Explods: op}})
		drawn := 0
		for _, step := range strings.Split(res, " | ") {
			what := strings.Fields(step)[0]
			if strings.Contains(step, " of ") {
				arms[what]++
			}
			arms["held"] += strings.Count(step, " held 1 ")
			arms["on the screen"] += strings.Count(step, " screen rm ")
			if j := strings.Index(step, " / drawn "); j >= 0 {
				drawn = max(drawn, strings.Count(step[j:], ";")+1)
			}
		}
		if drawn > 1 {
			arms["cases that draw several"]++
		}
	}
	fmt.Printf("explods, %d cases; steps that change one, by kind:", cases)
	printArms(arms)
	return cases
}
