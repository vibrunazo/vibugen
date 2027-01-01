package main

// The cases of the projectiles (Milestone 2), written for vibugen: two to four characters, of localcoords and versions of their own and
// in one another's states or their own, take a row of steps. A step makes a projectile as projectile.Run does, changes what a character
// is doing, starts or ends a pause, or runs one frame of IKEMEN GO's own code (ikemen_proj.go) for everything about them: update; on a
// tick's last frame the trades, the players' hits, each getter's hits by projectiles, and the tick; then what is drawn. After each step
// the case writes every projectile and every character it changed, whole, and what each character's triggers say of its projectiles.
// harness/camera_adapter.gd's _run_shots takes the same steps with the runtime's port.

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// shotOp: the screen's width, the camera (its place, its scale and how far it goes) and the players' limits, each character's version,
// [Size] and actions, the common actions, the run order, the steps
type shotOp struct {
	Width, CamX, CamScale string
	CamEnds, Ends         [2]string
	Mugen                 [][2]uint16
	Doscale               []int32
	Dist                  [][6]string // proj.attack.dist: width front and back, height top and bottom, depth top and bottom
	Actions               []map[int32]vgAction
	Common                map[int32]vgAction
	Order                 []int
	Steps                 []shotStep
}

// shotStep is one step (What) of character C. make: Made; frame: Begins, Ends, Spd (how far into its tick it is) and Next, whether the
// frame after begins and ends one; pauses: Super and Pause; char: Char
type shotStep struct {
	What         string
	C            int
	Made         *shotMade `json:",omitempty"`
	Begins, Ends bool
	Next         [2]bool
	Spd          string
	Super, Pause int32
	Char         *shotChar `json:",omitempty"`
}

// shotMade: a projectile's parameters. Bounds: projedgebound, projstagebound and projheightbound, where given; Dist: whether guard.dist
// is; Juggle: air.juggle, IErr when not given; Minus: the state it is made in, -2 and -4 the negative ones; Helper: 0, or 1 more than the
// player whose helper the character is as it makes it; Size: that helper's own size, x and y, and its size.proj.doscale
type shotMade struct {
	Id, Anim, Remove, Hits, Miss, Priority, Prio int32
	Ffx, Postype                                 string
	Off, Vel                                     [3]string
	Scale                                        [2]string
	Bounds                                       []int32
	Goes, Dist                                   bool
	Minus                                        int8
	Hit                                          *hitProps
	Juggle, P2stateno                            int32
	P2getp1state                                 bool
	Helper                                       int `json:",omitempty"`
	Size                                         []string `json:",omitempty"`
	Fx                                           *effectFx `json:",omitempty"`
}

// shotChar: what a character is doing from here on; Out: 1 disabled, 2 on standby
type shotChar struct {
	Pos                                  [2]string
	Facing, Attack                       string
	StateType, MoveType                  string
	Acttmp, Hittmp, Out                  int8
	GetHit, Changing, Guarding, FellBack bool
	Life, StateNo, Dark                  int32
	TargetedBy                           [][2]int32
}

func f32s4(vs [][4]string) (out [][4]float32) {
	for _, v := range vs {
		out = append(out, [4]float32{f32(v[0]), f32(v[1]), f32(v[2]), f32(v[3])})
	}
	return out
}

// shotState: all that the runtime keeps of a projectile, as camera_adapter.gd's _shot_state writes it
func shotState(p *Projectile) string {
	an := "none"
	if p.anim != nil {
		an = fmt.Sprintf("%d %d %d %d shows %d", p.anim.curelem, p.anim.curelemtime, p.anim.curtime, Btoi(p.anim.loopend), p.anim.vgShown)
	}
	h := &p.hitdef
	return fmt.Sprintf("%d of %d st %d %d pos %s %s %s v %s f %s sc %s %s cs %s %s rm %d %d hits %d miss %d %d pr %d %d b %d %d %d %d hp %d fz %d ct %d held %d an %s "+
		"hd %d chain %d %v by %d %d %d %d gd %s %s %s %s jg %d ho %d mul %s", p.id, p.ownerId, p.status, p.animNo, encF3(p.pos), encF3(p.oldPos),
		encF3(p.interPos), encF3(p.velocity), encF(p.facing), encF(p.scale[0]), encF(p.scale[1]), encF(p.clsnScale[0]), encF(p.clsnScale[1]), Btoi(p.remove),
		p.removetime, p.hits, p.misstime, p.curmisstime, p.priorityPoints, p.sprpriority, p.edgebound, p.stagebound, p.heightbound[0], p.heightbound[1],
		p.hitpause, Btoi(p.freezeflag), Btoi(p.contactflag), Btoi(p.pauseBool), an, h.attr, h.chainid, h.nochainid, h.statePN, h.playerno, h.playerid,
		h.projid, encF(h.guard_dist_x[0]), encF(h.guard_dist_x[1]), encF(h.guard_dist_y[0]), encF(h.guard_dist_y[1]), h.air_juggle, h.hitonce,
		encF(p.parentAttackMul[0]))
}

// shotChars: what a step may change of a character, as camera_adapter.gd's _shot_char writes it
func shotCharState(c *Char) string {
	p := c.palfx
	return fmt.Sprintf("%d %d lt %d a %d fx %d %d %d %d %s%s", Btoi(c.inguarddist), c.atktmp, Btoi(c.hitdef.ltypehit), c.ss.stateType, p.time, p.add[0], p.mul[1],
		p.sinadd[2], hitState(c), ownState(c))
}

// shotTriggers: what a character's triggers say of its projectiles, for ids below 0, 0, 1 and 2
func shotTriggers(c *Char) string {
	s := fmt.Sprint(c.numProj())
	for _, id := range []int32{-1, 0, 1, 2} {
		b := BytecodeInt(id)
		s += fmt.Sprintf(" %d:%d:%d:%d:%d", c.numProjID(b).ToI(), c.projHitTime(b).ToI(), c.projGuardedTime(b).ToI(), c.projContactTime(b).ToI(),
			c.projCancelTime(b).ToI())
	}
	return s
}

// shotMuls: the constants that make power and points of a damage, each a value of its own
var shotMuls = map[string]float32{"attack.lifetopowermul": 0.7, "gethit.lifetopowermul": 0.6, "lifetodizzypointsmul": 1.8,
	"lifetoguardpointsmul": 1.5, "lifetoredlifemul": 0.75}

// shotSetUp: the characters as the case has them, over makeHitChar's
func shotSetUp(ks []camChar, chars []*Char, op *shotOp) {
	sys.vgActions, sys.vgCommon = op.Actions, op.Common
	sys.cfg.Config.ProjectileMax, sys.cfg.Config.AfterImageMax = 256, 128
	sys.projs = make([][]*Projectile, len(chars))
	sys.charList.runOrder = nil
	for _, i := range op.Order {
		sys.charList.runOrder = append(sys.charList.runOrder, chars[i])
	}
	swapAnims(ks, chars)
	for i, c := range chars {
		of := i
		if ks[i].Own != nil {
			of = ks[i].Own.AnimOwner
		}
		c.global.mugenver, c.global.localcoord = op.Mugen[i], [2]int32{ks[i].Push.Localcoord, ks[i].Push.Localcoord * 3 / 4}
		c.animNo, c.anim = 0, c.getAnimSprite(0, of, of, "", true)
		c.anim.spr = &Sprite{}
		c.curFrame = c.anim.CurrentFrame()
		c.palfx, c.aimg, c.trans, c.zScale = newPalFX(), nil, TT_default, 1
		c.palfx.eAdd[0] = int32(11 + i)
		c.size.xscale, c.size.yscale = f32(ks[i].Push.Xscale), f32(ks[i].Push.Yscale)
		c.size.proj.doscale = op.Doscale[i]
		d := &c.size.proj.attack.dist
		d.width, d.height = [2]float32{f32(op.Dist[i][0]), f32(op.Dist[i][1])}, [2]float32{f32(op.Dist[i][2]), f32(op.Dist[i][3])}
		d.depth = [2]float32{f32(op.Dist[i][4]), f32(op.Dist[i][5])}
		c.angleDrawScale, c.sprPriority, c.ignoreDarkenTime = [2]float32{1, 1}, 0, 0
		c.pctype, c.pctime, c.pcid = PC_Hit, -1, 0
		c.global.constants = map[string]float32{}
		for k, v := range shotMuls {
			c.global.constants["default."+k], c.global.constants["super."+k] = v, v/4
		}
	}
	for i, c := range chars {
		of := i
		if ks[i].Own != nil {
			of = ks[i].Own.AnimOwner
		}
		c.clsnBaseScale = [2]float32{chars[of].size.xscale, chars[of].size.yscale} // updateClsnScale (char.go 7827-7844)
	}
}

// asHelper has c be a helper of root's as it makes a projectile: of his number and his character, with a place, units and an attack of its
// own. ownAction: the action it plays is its own, and so his; own: its size, where it has one of its own (helper.Run, bytecode.go 5640-5657).
// It gives what puts c back
func asHelper(c, root *Char, ownAction bool, own []string) func() {
	no, global, coord, size, base, state := c.playerNo, c.global, c.localcoord, c.size, c.clsnBaseScale, c.ss.sb.playerNo
	if state == no {
		c.ss.sb.playerNo = root.playerNo
	}
	c.helperIndex, c.playerNo, c.global, c.localcoord, c.size = 1, root.playerNo, root.global, root.localcoord, root.size
	if ownAction {
		c.clsnBaseScale = [2]float32{root.size.xscale, root.size.yscale}
	}
	if own != nil {
		c.size.xscale, c.size.yscale, c.size.proj.doscale = f32(own[0]), f32(own[1]), int32(f32(own[2]))
	}
	return func() {
		c.helperIndex, c.playerNo, c.global, c.localcoord, c.size, c.clsnBaseScale, c.ss.sb.playerNo = 0, no, global, coord, size, base, state
	}
}

// makeShot is projectile.Run (bytecode.go 8098-8421) with the case's parameters
func makeShot(c *Char, x *shotMade) {
	was := c.minus
	c.minus = x.Minus
	defer func() { c.minus = was }()
	p := c.spawnProjectile()
	if p == nil {
		return
	}
	pt := PT_P1
	for n, name := range explodPostypes {
		if name == x.Postype {
			pt = PosType(n)
		}
	}
	p.id, p.remove, p.removetime, p.misstime, p.hits = x.Id, x.Goes, x.Remove, x.Miss, x.Hits
	p.priority, p.priorityPoints, p.sprpriority = x.Priority, x.Priority, x.Prio
	p.scale, p.velocity = [2]float32{f32(x.Scale[0]), f32(x.Scale[1])}, f32s3(x.Vel)
	if x.Bounds != nil {
		p.edgebound, p.stagebound, p.heightbound = x.Bounds[0], x.Bounds[1], [2]int32{x.Bounds[2], x.Bounds[3]}
	}
	p.anim_ffx, p.animNo = x.Ffx, x.Anim
	hd := &p.hitdef
	distX, distY := hd.guard_dist_x, hd.guard_dist_y
	setHitDef(hd, x.Hit)
	if !x.Dist {
		hd.guard_dist_x, hd.guard_dist_y = distX, distY
	}
	hd.air_juggle, hd.p2stateno, hd.p2getp1state = x.Juggle, x.P2stateno, x.P2getp1state
	if x.Fx != nil {
		hd.palfx = x.Fx.def()
	}
	sys.workingState = &workingStateStub{playerNo: c.playerNo}
	if c.minus == 0 {
		sys.workingState.playerNo = c.ss.sb.playerNo
	}
	hd.finalizeParams(c, p)
	if p.hitanim == -1 {
		p.hitanim_ffx = p.anim_ffx
	}
	if p.remanim == IErr {
		p.remanim, p.remanim_ffx = p.hitanim, p.hitanim_ffx
	}
	if p.cancelanim == IErr {
		p.cancelanim, p.cancelanim_ffx = p.remanim, p.remanim_ffx
	}
	off := f32s3(x.Off)
	c.commitProjectile(p, pt, off[0], off[1], off[2], false, 0, 0, false)
}

// shotCollision is System.globalCollision (system.go 2677-2685) and collisionDetection (char.go 14158-14214) without the push, then the
// part of globalTick the projectiles have. shotsTaken counts the projectiles a character's own blow took away
func shotCollision(chars []*Char) {
	for i := range sys.projs {
		for j, p := range sys.projs[i] {
			p.tradeDetection(i, j)
		}
	}
	sorted := append([]*Char{}, chars...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i].hitdef.attr > 0, sorted[j].hitdef.attr > 0
		if a != b {
			return a
		}
		return sorted[i].id < sorted[j].id
	})
	for _, g := range sorted {
		sys.charList.hitDetectionPlayer(g)
	}
	cancelled := map[*Projectile]bool{}
	for _, l := range sys.projs {
		for _, p := range l {
			cancelled[p] = p.status == ProjCancel
		}
	}
	for _, g := range sys.charList.runOrder {
		sys.charList.hitDetectionProjectile(g)
	}
	for _, c := range chars {
		c.tickContact()
	}
	for _, l := range sys.projs {
		for _, p := range l {
			shotsTaken += int(Btoi(p.status == ProjCancel && !cancelled[p]))
			p.tick()
		}
	}
}

var shotsTaken int

func runShots(ks []camChar, chars []*Char, op *shotOp) string {
	width, cam, xmin, xmax := sys.gameWidth, sys.cam, sys.xmin, sys.xmax
	defer func() {
		sys.gameWidth, sys.cam, sys.xmin, sys.xmax = width, cam, xmin, xmax
		sys.supertime, sys.pausetime, sys.projs = 0, 0, nil
		vgInterpolation, vgBegins, vgEnds = 1, true, true
		vgNoExplods(3)
	}()
	sys.gameWidth, sys.cam.ScreenPos[0], sys.cam.Scale = f32(op.Width), f32(op.CamX), f32(op.CamScale)
	sys.cam.XMin, sys.cam.XMax, sys.xmin, sys.xmax = f32(op.CamEnds[0]), f32(op.CamEnds[1]), f32(op.Ends[0]), f32(op.Ends[1])
	sys.envShake.clear()
	shotSetUp(ks, chars, op)
	for _, c := range chars {
		c.hitdef.finalizeParams(c, nil)
	}
	var out []string
	last := map[*Projectile]string{}
	lastChar := make([]string, len(chars))
	for _, s := range op.Steps {
		c, drawn := chars[s.C], ""
		switch s.What {
		case "make":
			back := func() {}
			if s.Made.Helper > 0 {
				back = asHelper(c, chars[s.Made.Helper-1], ks[s.C].Own == nil || ks[s.C].Own.AnimOwner == s.C, s.Made.Size)
			}
			makeShot(c, s.Made)
			back()
		case "frame":
			vgBegins, vgEnds, vgInterpolation = s.Begins, s.Ends, f32(s.Spd)
			sys.projectileUpdate()
			if s.Ends {
				shotCollision(chars)
			}
			vgBegins, vgEnds = s.Next[0], s.Next[1]
			drawn = explodsDrawn()
		case "pauses":
			sys.supertime, sys.pausetime = s.Super, s.Pause
		case "char":
			x := s.Char
			c.pos[0], c.pos[1], c.facing = f32(x.Pos[0]), f32(x.Pos[1]), f32(x.Facing)
			c.attackMul[0], c.acttmp, c.hittmp, c.stchtmp, c.prevfallflag = f32(x.Attack), x.Acttmp, x.Hittmp, x.Changing, x.FellBack
			c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A, "L": ST_L}[x.StateType]
			c.ss.moveType = pauseMoves[x.MoveType]
			c.ss.no, c.life, c.ignoreDarkenTime = x.StateNo, x.Life, x.Dark
			c.unsetCSF(CSF_gethit)
			if x.GetHit {
				c.setCSF(CSF_gethit)
			}
			c.systemFlag &^= SCF_guard | SCF_ko | SCF_disabled | SCF_standby
			c.systemFlag |= []SystemCharFlag{0, SCF_disabled, SCF_standby}[x.Out]
			if x.Guarding {
				c.systemFlag |= SCF_guard
			}
			c.ghv.targetedBy = append([][2]int32{}, x.TargetedBy...)
			c.ghv.hitshaketime, c.ghv.damage, c.inguarddist, c.unhittableTime = 0, 0, false, 0
		}
		line := s.What
		for i, l := range sys.projs {
			for j, p := range l {
				if now := shotState(p); now != last[p] {
					last[p] = now
					line += fmt.Sprintf(" / %d.%d %s", i, j, now)
				}
			}
			line += fmt.Sprintf(" / %d: %d", i, len(l))
		}
		for p := range last { // IKEMEN GO makes a new one in a gone one's place
			gone := true
			for _, l := range sys.projs {
				for _, q := range l {
					gone = gone && p != q
				}
			}
			if gone {
				delete(last, p)
			}
		}
		for i, g := range chars {
			if now := shotCharState(g); now != lastChar[i] {
				lastChar[i] = now
				line += fmt.Sprintf(" / P%d %s", i, now)
			}
			line += fmt.Sprintf(" / %d says %s", i, shotTriggers(g))
		}
		if s.What == "frame" {
			es := &sys.envShake
			line += fmt.Sprintf(" / rand %d shake %d %s / drawn %s", sys.randseed, es.time, encF(es.ampl), drawn)
		}
		out = append(out, line)
	}
	return strings.Join(out, " | ")
}

// genShots draws the projectile cases
func genShots(r *rand.Rand, stage func() camStage, emit func(camCase) string) int {
	const cases = 4000
	arms, own := map[string]int{}, map[string]int{}
	of := func(vs ...int32) int32 { return vs[r.Intn(len(vs))] }
	fl := func(vs ...float32) string { return encF(vs[r.Intn(len(vs))]) }
	at := func(n int, k float32) string { return encF(float32(r.Intn(2*n+1)-n) * k) }
	box := func(x, y, w, h int, k float32) [4]string {
		return [4]string{encF(float32(-r.Intn(x)) * k), encF(float32(-r.Intn(y)) * k), encF(float32(r.Intn(w)) * k), encF(float32(r.Intn(h)) * k)}
	}
	states := []int32{0, 5050}
	for i := 0; i < cases; i++ {
		n := 2 + r.Intn(3)
		chars := drawChars(r, n, true)
		drawOwn(r, chars, states, own)
		op := &shotOp{Width: fl(320, 320, 427, 640), CamX: at(200, 0.7), CamScale: fl(1, 1, 0.75, 1.3), Order: r.Perm(n), Common: map[int32]vgAction{}}
		op.CamEnds = [2]string{encF(float32(-60 - r.Intn(400))), encF(float32(60 + r.Intn(400)))}
		op.Ends = [2]string{encF(float32(-100 - r.Intn(200))), encF(float32(100 + r.Intn(200)))}
		action := func(k float32) vgAction { // a projectile's: boxes that come and go from element to element
			x := vgAction{}
			for e := 1 + r.Intn(3); e > 0; e-- {
				x.Times = append(x.Times, of(1, 2, 4, 1, 2, 4, 0))
				b := [2][][4]string{{}, {}}
				for g := range b {
					for r.Intn(3) != 0 && len(b[g]) < 2 {
						b[g] = append(b[g], box(60, 100, 90, 40, k))
					}
				}
				x.Boxes = append(x.Boxes, b)
			}
			if r.Intn(3) == 0 {
				x.Times[len(x.Times)-1] = -1
			}
			x.Loop = int32(r.Intn(len(x.Times)))
			return x
		}
		for no := int32(0); no < 3; no++ {
			op.Common[no] = action(1)
		}
		op.Common[100] = vgAction{Times: []int32{5}, Boxes: make([][2][][4]string, 1)}
		sides := r.Intn(4)
		blow := -1 // whose own blow may take a projectile away
		if r.Intn(6) == 0 {
			blow = r.Intn(n)
		}
		for j := range chars {
			p, h := chars[j].Push, chars[j].Hit
			h.Teamside = 1 + j%2
			if sides == 0 {
				h.Teamside = 1 + r.Intn(2)
			}
			p.Teamside = h.Teamside
			chars[j].Own.Minus = 3
			chars[j].Edge = [2]string{encF(0), encF(0)}
			h.Hitflag &^= int32(HF_P)
			if r.Intn(3) != 0 { // most do nothing of their own
				h.Attr, h.Atktmp, h.Affectteam = 0, 0, 1
				p.MoveType = []string{"I", "I", "H", "A"}[r.Intn(4)]
			}
			if j == blow {
				h.Attr, h.Atktmp, h.Hitflag, h.Affectteam = 1|64, 1, 31|int32(HF_P), of(1, 0)
				h.Res.P1stateno = of(-1, -1, 0, 5050)
			}
			if r.Intn(3) == 0 {
				randOver(r, &h.Res, []int32{0, 5050}, map[string]int{})
			}
			h.Hitby = nil
			if r.Intn(3) == 0 { // by the attribute's state type alone, or its kind too
				h.Hitby = []hitBySlot{{Flag: of(1, 2, 4, 3, 5) | of(0x3fc0, 0x3fc0, 2048|256|16384), Time: of(1, 1, 0), Not: r.Intn(2) == 0}}
			}
			k := float32(p.Localcoord) / 320
			body := vgAction{Times: []int32{-1}, Boxes: [][2][][4]string{{p.Clsn1, p.Clsn2}}}
			op.Actions = append(op.Actions, map[int32]vgAction{0: body, 1: action(k), 2: action(k), 3: action(k)})
			op.Mugen = append(op.Mugen, [][2]uint16{{1, 1}, {1, 0}, {0, 5}, {0, 0}}[r.Intn(4)])
			op.Doscale = append(op.Doscale, of(0, 0, 1))
			op.Dist = append(op.Dist, [6]string{fl(90, 160), fl(0, 30), fl(1000, 50), fl(1000, 20), fl(10, 2), fl(10, 4)})
		}
		out := make([]bool, n) // who is disabled: its states do not run, so it makes nothing
		made := func(j int) *shotMade {
			ls := f32(chars[j].Localscl)
			hit := randHitProps(r, 0, map[string]int{}, r.Intn(4) != 0)
			hit.Res = randHitRes(r, map[string]int{})
			hit.Res.P1stateno = of(-1, -1, -1, -1, 0, 5050)
			hit.Res.SoundFfx = [2]string{"f", "f"}
			hit.Res.Getpower, hit.Res.Givepower = of(IErr, 21), of(IErr, 13)
			hit.Teamside, hit.Affectteam = chars[j].Hit.Teamside, of(1, 1, 1, 0, 0, -1)
			if hit.Attr == 0 || r.Intn(3) != 0 {
				hit.Attr = of(1, 2, 4) | of(256, 2048, 16384, 64, 512, 1024)
			}
			if r.Intn(25) == 0 {
				hit.Attr = 0
			}
			if i%6 == 0 { // of type None: one that is hit may be hit again on this tick
				hit.Res.GroundType = 0
				delete(hit.Res.More.Ints, "air_type")
			}
			x := &shotMade{Id: of(0, 1, 2, -1), Anim: of(1, 2, 3, 1, 2, 9, 0, -4), Remove: of(-1, -1, 0, 1, 3, 8, -2), Hits: of(1, 1, 2, 5, 0, -1), Miss: of(0, 0, 1, 3, -1),
				Priority: of(1, 1, 2, 5), Prio: of(3, 0, -2, 4), Ffx: []string{"", "", "", "s", "f"}[r.Intn(5)], Postype: explodPostypes[r.Intn(7)],
				Off: [3]string{encF(float32(r.Intn(81)-20) / ls), encF(float32(r.Intn(61)-50) / ls), fl(0, 0, 6, -2.5)}, Vel: [3]string{at(9, 0.7/ls), fl(0, 0, -3.5, 2.7), fl(0, 0, 0.75, -3)},
				Scale: [2]string{fl(1, 1, 3, 0.5), fl(1, 0.7)}, Goes: r.Intn(4) != 0, Dist: r.Intn(3) == 0, Minus: int8(of(0, 0, -2, -1, -3, -4)), Hit: hit,
				Juggle: of(IErr, 0, 2, 5, 16), P2stateno: of(-1, -1, -1, 0, 5050, 5050), P2getp1state: r.Intn(2) == 0}
			if r.Intn(3) != 0 { // most where the others are
				x.Postype = "P1"
			}
			if r.Intn(3) == 0 {
				x.Bounds = []int32{of(0, 40, 200), of(0, 40), of(-100, -240, 0), of(1, 100, 0)}
			}
			if r.Intn(3) == 0 {
				x.Fx = randFx(r)
			}
			if r.Intn(4) == 0 {
				if of := r.Intn(n); of != j && !out[of] { // one who is out has none that runs
					x.Helper = of + 1
					arms["made by a helper"]++
					if r.Intn(2) == 0 {
						x.Size = []string{fl(1, 0.5, 2), fl(1, 0.75, 1.5), fl(0, 1)}
						arms["made by a helper with a size of its own"]++
					}
				}
			}
			arms["made with p2stateno"] += int(Btoi(x.P2stateno >= 0))
			return x
		}
		turn := func(j int) *shotChar {
			ls := f32(chars[j].Localscl)
			x := &shotChar{Pos: [2]string{encF(float32(r.Intn(160)-80) / ls), encF([]float32{0, 0, 0, -15.5, -60}[r.Intn(5)] / ls)}, Facing: fl(1, -1), Attack: fl(1, 1, 1.5, 0.4),
				StateType: []string{"S", "S", "C", "A", "L"}[r.Intn(5)], MoveType: []string{"I", "A", "H"}[r.Intn(3)], Acttmp: int8(of(-2, 0, 1, 1)),
				Hittmp: int8(of(0, 0, 1, 2)), GetHit: r.Intn(8) == 0, Changing: r.Intn(6) == 0, Guarding: r.Intn(4) == 0, FellBack: r.Intn(4) == 0,
				Life: of(1000, 1000, 60, 1), StateNo: of(0, 0, 130, 5000), Dark: of(0, 0, 4), Out: int8(of(0, 0, 0, 0, 0, 0, 0, 0, 1, 2))}
			for o := range chars {
				if o != j && r.Intn(3) == 0 {
					x.TargetedBy = append(x.TargetedBy, [2]int32{int32(56 + o), int32(r.Intn(16))})
				}
			}
			out[j] = x.Out == 1
			return x
		}
		for j := range chars {
			op.Steps = append(op.Steps, shotStep{What: "char", C: j, Spd: encF(1), Char: turn(j)})
		}
		for left := 12 + r.Intn(10); left > 0; left-- {
			s := shotStep{C: r.Intn(n), Spd: encF(1)}
			switch d := r.Intn(20); {
			case !out[s.C] && (d < 5 || i%6 == 0 && d < 9):
				s.What, s.Made = "make", made(s.C)
			case d < 16:
				s.What, s.Begins, s.Ends = "frame", r.Intn(4) != 0, r.Intn(4) != 0
				s.Next = [2]bool{r.Intn(4) != 0, r.Intn(4) != 0}
				if !s.Ends {
					s.Spd = fl(0, 0.25, 0.7, 1)
				}
			case d < 17:
				s.What, s.Super, s.Pause = "pauses", of(0, 0, 9), of(0, 0, 9)
			default:
				s.What, s.Char = "char", turn(s.C)
			}
			op.Steps = append(op.Steps, s)
		}
		if i < 3 { // as many as a player may have, and more
			op.Steps = append(op.Steps, shotStep{What: "char", C: i % n, Spd: encF(1), Char: turn(i % n)})
			op.Steps[len(op.Steps)-1].Char.Out = 0
			for more := 0; more < 260; more++ {
				x := made(i % n)
				x.Remove, x.Anim, x.Hits = -1, 1, 1
				op.Steps = append(op.Steps, shotStep{What: "make", C: i % n, Spd: encF(1), Made: x})
			}
		}
		taken := shotsTaken
		res := emit(camCase{Kind: "shots", Stage: stage(), Chars: chars, Op: &ownOp{Shots: op}})
		arms[fmt.Sprintf("of %d characters", n)]++
		arms["taken away by a blow with P"] += shotsTaken - taken
		for _, step := range strings.Split(res, " | ") {
			for _, what := range []string{"st 1 ", "st 2 ", "held 1 ", " ct 1 ", " fz 1 "} {
				arms["shots with "+strings.TrimSpace(what)] += strings.Count(step, what)
			}
			if hits := strings.Count(step, "st 1 "); hits > 1 {
				arms["steps with two hits spent"]++
			}
		}
	}
	fmt.Printf("shots, %d cases:", cases)
	printArms(arms)
	return cases
}

var _ = math.MaxInt32
