package main

// The cases of a character in another's states and of its targets (step 1c.5), written for vibugen: a change of state
// alone (IKEMEN GO's own Char.stateChange1), the change a hit makes on the tick after it (the get-hit part of Char.tick), and the
// targets a character lets go (Char.dropTargets, Char.targetDrop). harness/camera_adapter.gd runs the runtime's port on the
// same case and writes the result the same way. The hit cases with own fields run p1stateno, p2stateno and
// p2getp1state through hitResultCheck, between characters of two localcoords, in their own states or the other's.

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// ownProps is what a change of state reads and writes of a character beyond the hit cases' fields: whose state it is in, its
// number, the one before and its time; its control; its HitDef's three parameters and whose state the HitDef came from;
// the hit pause it is in; the GetHitVar velocities, falls and accelerations, in the units of its state's owner; its
// persistence counters and the controller that ran; and the states it has: each one's controllers by their
// persistence, in order. AnimOwner is whose action it shows (ChangeAnim2).
type ownProps struct {
	Owner, StatePN, AnimOwner int
	No, Prevno, Time          int32
	Ctrl, P2getp1state        bool
	P2stateno, HitPauseTime   int32
	Ghv                       [9]string
	Counters                  []int32
	CurIdx, ChangeIdx         int32
	Minus                     int8
	States                    map[int32][]int32
	// the gethit cases': the hit's type, whose states it goes to, and the change pending
	GhvType                 int32
	GhvPlayerno             int
	Forcestand, Forcecrouch bool
}

// ownOp is what a change, targets or bind case runs: the change's state and owner, the targets let go, or the binds' steps
type ownOp struct {
	Steps       []bindStep `json:",omitempty"`
	Pause       *pauseOp   `json:",omitempty"`
	Explods     *explodOp  `json:",omitempty"`
	Effects     *effectOp  `json:",omitempty"`
	Shots       *shotOp    `json:",omitempty"`
	No, Exclude int32
	Pn          int
	Keepone     bool
	Drop        bool // dropTargets, else targetDrop
	Targets     []ownTarget
	List        []int32 // the character's targets, one of them perhaps nobody
	// the version cases': LifeAdd's value, kill and absolute, DefenceMulSet's value, or the HitDef's own defaults
	What           string
	Value          int32
	Kill, Absolute bool
	F              string
}

// ownTarget is what letting a target go reads and writes of it
type ownTarget struct {
	MoveType   string
	Changing   bool
	Hitid      int32
	HitType    int32
	Bound      int32 // whom it is held by, 0 for nobody
	BoundTime  int32
	TargetedBy [][2]int32
}

var ownGhv = [9]func(g *GetHitVar) *float32{
	func(g *GetHitVar) *float32 { return &g.xvel }, func(g *GetHitVar) *float32 { return &g.yvel },
	func(g *GetHitVar) *float32 { return &g.zvel }, func(g *GetHitVar) *float32 { return &g.fall_xvelocity },
	func(g *GetHitVar) *float32 { return &g.fall_yvelocity }, func(g *GetHitVar) *float32 { return &g.fall_zvelocity },
	func(g *GetHitVar) *float32 { return &g.xaccel }, func(g *GetHitVar) *float32 { return &g.yaccel },
	func(g *GetHitVar) *float32 { return &g.zaccel }}

// stateTable: a player's states as a change of state reads them
func stateTable(states map[int32][]int32, pn int) map[int32]StateBytecode {
	t := map[int32]StateBytecode{}
	for no, ps := range states {
		sb := *newStateBytecode(pn)
		for i, p := range ps {
			sb.block.ctrls = append(sb.block.ctrls, StateBlock{persistent: p, persistentIndex: int32(i)})
		}
		sb.ctrlsps = make([]int32, len(ps))
		t[no] = sb
	}
	return t
}

// setOwn gives a character its ownProps; one with none is in its own state, with the one state the older hit cases'
// p1stateno names
func setOwn(c *Char, cc camChar) {
	c.localcoord = float32(cc.Push.Localcoord)
	c.minus = 3 // outside the states' code, as hit detection and the tick's end run (char.go 12472)
	c.hitStateChangeIdx, c.currentSctrlIndex = -1, -1
	x := cc.Own
	if x == nil {
		sys.cgi[c.playerNo].states = stateTable(map[int32][]int32{300: nil}, c.playerNo)
		return
	}
	sys.cgi[c.playerNo].states = stateTable(x.States, c.playerNo)
	c.ss.sb.playerNo, c.hitdef.statePN = x.Owner, x.StatePN
	c.ss.no, c.ss.prevno, c.ss.time, c.vgCtrl = x.No, x.Prevno, x.Time, x.Ctrl
	c.hitdef.p2stateno, c.hitdef.p2getp1state = x.P2stateno, x.P2getp1state
	c.hitPauseTime = x.HitPauseTime
	for i, f := range ownGhv {
		*f(&c.ghv) = f32(x.Ghv[i])
	}
	c.ss.sb.ctrlsps = append([]int32{}, x.Counters...)
	c.currentSctrlIndex, c.hitStateChangeIdx, c.minus = x.CurIdx, x.ChangeIdx, x.Minus
}

// swapAnims gives a character the other's boxes and their scale, as ChangeAnim2 leaves it: updateClsnScale takes the size of the
// action's owner (char.go 7827-7849) and changeAnimEx its localcoord (4682)
func swapAnims(ks []camChar, chars []*Char) {
	type anim struct {
		clsn1, clsn2 [][4]float32
		scale        [2]float32
	}
	var as []anim
	for _, c := range chars {
		as = append(as, anim{c.clsn1, c.clsn2, c.clsnScale})
	}
	for i, c := range chars {
		if x := ks[i].Own; x != nil {
			a := as[x.AnimOwner]
			c.clsn1, c.clsn2, c.clsnScale = a.clsn1, a.clsn2, a.scale
		}
	}
}

// ownState: what a change of state leaves on a character, as camera_adapter.gd's _own_state writes it
func ownState(c *Char) string {
	mt := map[MoveType]string{MT_I: "I", MT_A: "A", MT_H: "H"}[c.ss.moveType]
	fs := []float32{c.localscl, c.pos[0], c.pos[1], c.pos[2], c.oldPos[0], c.oldPos[1], c.oldPos[2], c.interPos[0], c.interPos[1],
		c.interPos[2], c.vel[0], c.vel[1], c.vel[2], c.sizeWidth[0], c.sizeWidth[1], c.sizeHeight[0], c.sizeHeight[1],
		c.edgeWidth[0], c.edgeWidth[1]}
	for _, f := range ownGhv {
		fs = append(fs, *f(&c.ghv))
	}
	var o []string
	for _, f := range fs {
		o = append(o, encF(f))
	}
	ps := c.ss.sb.ctrlsps // without its last zeros: the runtime's grows with them as its controllers run
	for len(ps) > 0 && ps[len(ps)-1] == 0 {
		ps = ps[:len(ps)-1]
	}
	return fmt.Sprintf(" own %d %d %d of %d ctl %d mt %s ps %v ci %d %s", c.ss.no, c.ss.prevno, c.ss.time, c.ss.sb.playerNo,
		Btoi(c.vgCtrl), mt, ps, c.hitStateChangeIdx, strings.Join(o, " "))
}

// runOwn runs a change, gethit or targets case
func runOwn(k camCase) string {
	var chars []*Char
	for i, cc := range k.Chars {
		chars = append(chars, makeHitChar(cc, int32(56+i)))
	}
	sys.ignoreMostErrors, sys.changeStateNest = true, 0
	sys.charList.runOrder, sys.charList.idMap = chars, map[int32]*Char{}
	sys.chars = nil
	for _, c := range chars {
		sys.charList.idMap[c.id] = c
		sys.chars = append(sys.chars, []*Char{c})
	}
	sys.vgOwners = true
	vgNoExplods(len(chars))
	sys.randseed = 12345
	defer func() {
		sys.vgOwners, sys.chars, sys.charList.runOrder = false, nil, nil
	}()
	c := chars[0]
	switch k.Kind {
	case "change":
		ok := c.stateChange1(k.Op.No, k.Op.Pn)
		return fmt.Sprint(Btoi(ok), " ", Btoi(c.stchtmp), ownState(c))
	case "gethit":
		c.ghv._type, c.ghv.playerno, c.ghv.p2getp1state = HitType(k.Chars[0].Own.GhvType), k.Chars[0].Own.GhvPlayerno, k.Chars[0].Own.P2getp1state
		c.ghv.forcestand, c.ghv.forcecrouch = k.Chars[0].Own.Forcestand, k.Chars[0].Own.Forcecrouch
		c.tickGetHit()
		st := map[StateType]string{ST_S: "S", ST_C: "C", ST_A: "A", ST_L: "L"}[c.ss.stateType]
		return fmt.Sprintf("%d %d %s %d%s", Btoi(c.stchtmp), c.hitPauseTime, st, Btoi(c.downHitOffset), ownState(c))
	case "bind":
		return runBind(c, chars, k)
	case "pause":
		return runPause(chars, k.Op.Pause)
	case "explods":
		return runExplods(chars, k.Op.Explods)
	case "effects":
		return runEffects(chars, k.Op.Effects)
	case "shots":
		return runShots(k.Chars, chars, k.Op.Shots)
	case "version": // what goes by the character's version, or by its state's owner's while a state's own code runs
		c.minus = k.Chars[0].Own.Minus
		switch k.Op.What {
		case "lifeadd":
			intro, win := sys.intro, sys.winType
			sys.intro, c.lifeMax = 0, 1000
			c.lifeAddRun(k.Op.Value, k.Op.Kill, k.Op.Absolute)
			sys.intro, sys.winType = intro, win
			return fmt.Sprint(c.life)
		case "defence":
			c.defenceMulSetRun(f32(k.Op.F))
			return fmt.Sprint(encF(c.customDefense), " ", Btoi(c.defenseMulDelay))
		}
		hd := &c.hitdef
		nan := float32(math.NaN())
		hd.attr = k.Op.Value
		hd.ground_hittime, hd.ground_slidetime, hd.guard_hittime, hd.air_juggle = 11, 7, IErr, 4
		hd.ground_velocity[0], hd.guard_velocity[0], hd.ground_cornerpush_veloff = -5, f32(k.Op.F), nan
		c.juggle = 9
		hd.finalizeParams(c, nil)
		return fmt.Sprint(hd.guard_hittime, " ", encF(hd.ground_cornerpush_veloff), " ", c.juggle, " ", hd.statePN)
	}
	// targets: the others by id after the character, each with its own hit's marks
	for i, t := range k.Op.Targets {
		g := &Char{id: int32(60 + i), localscl: c.localscl, localcoord: c.localcoord}
		g.ss.moveType = map[string]MoveType{"I": MT_I, "A": MT_A, "H": MT_H}[t.MoveType]
		g.stchtmp, g.ghv.hitid, g.ghv._type = t.Changing, t.Hitid, HitType(t.HitType)
		g.ghv.targetedBy = append([][2]int32{}, t.TargetedBy...)
		g.bindToId, g.bindTime, g.minus = t.Bound, t.BoundTime, 3
		g.hitStateChangeIdx, g.currentSctrlIndex = -1, -1
		chars = append(chars, g)
		sys.charList.idMap[g.id] = g
	}
	c.targets = append([]int32{}, k.Op.List...)
	if k.Op.Drop {
		c.dropTargets()
	} else {
		c.targetDrop(k.Op.Exclude, -1, k.Op.Keepone)
	}
	o := []string{fmt.Sprint(sys.randseed, " ", c.targets)}
	for _, g := range chars[len(k.Chars):] {
		tb := ""
		for _, v := range g.ghv.targetedBy {
			tb += fmt.Sprintf("%d:%d,", v[0], v[1])
		}
		o = append(o, fmt.Sprintf("%d %s to %d %d st %d %d %d", g.ghv.hitid, tb, g.bindToId, g.bindTime, g.ss.no, g.ss.prevno,
			Btoi(g.stchtmp)))
	}
	return strings.Join(o, " | ")
}

// ownCoords are the localcoord widths the cases draw: a change of units by a whole power of two, and by one that rounds
var ownCoords = []int32{320, 320, 640, 1280, 427}

// ownStates draws a player's states: every number a case may change to, each with up to four controllers of
// persistence 1, 0 (as the compiled code holds it, the largest int32) or 3
func ownStates(r *rand.Rand, nos []int32) map[int32][]int32 {
	m := map[int32][]int32{}
	for _, no := range nos {
		ps := []int32{}
		for i := r.Intn(5); i > 0; i-- {
			ps = append(ps, []int32{1, math.MaxInt32, 3}[r.Intn(3)])
		}
		m[no] = ps
	}
	return m
}

// drawOwn gives two characters of a case their ownProps, and the localcoord and units that go with them. A character's
// place and speed are given in the world's units and written in its state's owner's
func drawOwn(r *rand.Rand, chars []camChar, nos []int32, arms map[string]int) {
	var lcs []int32
	for range chars {
		lcs = append(lcs, ownCoords[r.Intn(len(ownCoords))])
	}
	for j := range chars {
		c, p := &chars[j], chars[j].Push
		x := &ownProps{Owner: j, StatePN: j, AnimOwner: j, No: []int32{0, 200, 5000}[r.Intn(3)], Prevno: int32(r.Intn(3)),
			Time: int32(r.Intn(9)), Ctrl: r.Intn(2) == 0, P2stateno: -1, CurIdx: int32(r.Intn(5) - 1),
			ChangeIdx: int32(r.Intn(4) - 1), Minus: 3, States: ownStates(r, nos)}
		if r.Intn(3) == 0 {
			x.Owner = (j + 1) % len(chars)
			arms["in the other's state"]++
		}
		if r.Intn(4) == 0 {
			x.AnimOwner = (j + 1) % len(chars)
			arms["the other's action"]++
		}
		for i := r.Intn(5); i > 0; i-- {
			x.Counters = append(x.Counters, []int32{0, 1, 2, math.MaxInt32}[r.Intn(4)])
		}
		for i := range x.Ghv {
			x.Ghv[i] = encF(float32(r.Intn(41)-20) * 0.35)
		}
		p.Localcoord = lcs[j]
		p.Xscale, p.Yscale = encF([]float32{1, 1.25, 0.75}[r.Intn(3)]), encF([]float32{1, 0.8}[r.Intn(2)])
		ls := 320 / float32(lcs[x.Owner])
		c.Localscl = encF(ls)
		for i := range c.Pos {
			c.Pos[i], c.OldPos[i] = encF(f32(c.Pos[i])/ls), encF(f32(c.OldPos[i])/ls)
			c.InterPos[i], c.Vel[i] = encF(f32(c.InterPos[i])/ls), encF(f32(c.Vel[i])/ls)
		}
		for i := range p.Size {
			p.Size[i] = encF(float32(5+r.Intn(60)) / ls)
		}
		c.Edge = [2]string{encF(float32(r.Intn(30))), encF(float32(r.Intn(30)))}
		for _, boxes := range [][][4]string{p.Clsn1, p.Clsn2} { // the same size in the world whatever the localcoord
			for b := range boxes {
				for i := range boxes[b] {
					boxes[b][i] = encF(f32(boxes[b][i]) * float32(lcs[j]) / 320)
				}
			}
		}
		c.Own = x
	}
}

// drawChars draws n characters whose boxes meet, each second one facing the others, the first's HitDef mostly landing
func drawChars(r *rand.Rand, n int, attack bool) []camChar {
	chars := randPushChars(r, n)
	at := float32(r.Intn(200) - 100)
	for j := range chars {
		p := chars[j].Push
		p.Disabled, chars[j].Standby, p.NoAnim = false, false, false
		p.DrawOffset, p.Offset = [2]string{encF(0), encF(0)}, [2]string{encF(0), encF(0)}
		chars[j].Pos = [3]string{encF(at + float32(j)*float32(20+r.Intn(40))), encF(0), encF(0)}
		for i := range chars[j].Vel {
			chars[j].Vel[i] = encF(float32(r.Intn(25)-12) * 0.4)
		}
		chars[j].Facing = encF([]float32{1, -1}[j%2])
		p.Clsn1 = [][4]string{{encF(0), encF(-70), encF(float32(50 + r.Intn(60))), encF(-20)}}
		p.Clsn2 = [][4]string{{encF(-20), encF(-80), encF(20), encF(0)}}
		chars[j].Hit = randHitProps(r, j, map[string]int{}, true)
		chars[j].Hit.Res = randHitRes(r, map[string]int{})
		chars[j].BindTo, chars[j].BindTime, chars[j].BindPos = -1, 0, noPlace
		p.MoveType, chars[j].Hit.Atktmp = "A", 1
		if attack && j == 1 && r.Intn(3) != 0 { // the second mostly only takes the hit
			chars[j].Hit.Attr, chars[j].Hit.Atktmp = 0, 0
			p.MoveType = []string{"I", "I", "H", "A"}[r.Intn(4)]
		}
		if r.Intn(3) != 0 {
			chars[j].Hit.Res.Guarding = false
		}
		chars[j].Hit.Res.SoundFfx = [2]string{"f", "f"}
	}
	return chars
}

// genOwn draws the hit cases with own fields and the change, gethit, targets and version cases (own.cases), and the ones that go step after
// step: the binds and the pauses (turns.cases), the explods and the drawn effects (drawn.cases), and the projectiles (shots.cases)
func genOwn(dir string) {
	r := rand.New(rand.NewSource(20261224))
	emit, done := camCases(dir, "own")
	arms, n := map[string]int{}, 0
	stage := func() camStage {
		s, one := randStage(r), encF(1)
		s.View, s.AutoZoom, s.ZoomActive = 0, false, false
		s.Ztopscale, s.Startzoom, s.Zoomin, s.Zoomout = one, one, one, one
		return s
	}
	draw := func(attack bool) []camChar { // two characters whose boxes meet, the first's HitDef mostly landing
		return drawChars(r, 2, attack)
	}
	changed, threw, went := 0, 0, 0
	rb, held := rand.New(rand.NewSource(20261227)), map[string]int{}  // the binds, drawn apart so the cases stay as they were
	rp := rand.New(rand.NewSource(20261229))                          // and the pauses
	rs, shook := rand.New(rand.NewSource(20261231)), map[string]int{} // and the screen's shake
	rf := rand.New(rand.NewSource(20270102))                          // and the palette effect
	ro, over := rand.New(rand.NewSource(20261237)), map[string]int{}  // and the HitOverride slots
	rv := rand.New(rand.NewSource(20261239))                          // and the ReversalDef of one that lets its targets go
	for i := 0; i < 8000; i++ {
		chars := draw(true)
		drawOwn(r, chars, []int32{0, 300, 310, 5000}, arms)
		for j := range chars {
			x := chars[j].Own
			if r.Intn(3) != 0 {
				chars[j].Hit.Res.P1stateno = []int32{0, 300, 310}[r.Intn(3)]
			}
			if r.Intn(3) != 0 {
				x.P2stateno = []int32{0, 300, 310}[r.Intn(3)]
			}
			x.P2getp1state = r.Intn(4) != 0
			x.StatePN = x.Owner // finalizeParams: the owner of the state the HitDef is in, which it may have left since
			if r.Intn(4) == 0 {
				x.StatePN = 1 - x.Owner
			}
			if x.P2stateno >= 0 {
				chars[j].Hit.Res.More.Bools = without(chars[j].Hit.Res.More.Bools, "p2getp1state")
			} else {
				x.P2getp1state = chars[j].Hit.Res.More.Bools["p2getp1state"]
			}
			randBind(rb, &chars[j], 1-j, held)
			if rb.Intn(6) == 0 {
				chars[j].Acttmp = -2
			}
			randOver(ro, &chars[j].Hit.Res, []int32{0, 300, 310}, over)
			chars[j].Hit.MoveTimes = [2]int32{[]int32{0, 0, 3, 40}[rp.Intn(4)], []int32{0, 0, 3, 40}[rp.Intn(4)]}
			randShake(rs, chars[j].Hit.Res.More, shook)
		}
		pauses := [2]int32{[]int32{0, 0, 20}[rp.Intn(3)], []int32{0, 0, 20}[rp.Intn(3)]}
		var fx []*effectFx
		for range chars {
			fx = append(fx, randFx(rf))
		}
		res := emit(camCase{Kind: "hit", Stage: stage(), Chars: chars, Pauses: pauses, Fx: fx})
		if strings.Contains(res, "mc 0 -1 ") {
			changed++
			if chars[0].Own.P2stateno >= 0 && strings.Contains(strings.Split(res, " | ")[2], fmt.Sprintf(" own %d ", chars[0].Own.P2stateno)) {
				threw++
			}
			if p1 := chars[0].Hit.Res.P1stateno; p1 >= 0 && strings.Contains(strings.Split(res, " | ")[1], fmt.Sprintf(" own %d ", p1)) {
				went++
			}
		}
		n++
	}
	fmt.Printf("own hits: %d of 8000 cases land a hit; %d throw the getter into p2stateno, %d take the attacker to p1stateno\n",
		changed, threw, went)
	fmt.Print("own hits, by character:")
	printArms(held)
	units := 0
	for i := 0; i < 5000; i++ {
		chars := draw(false)
		drawOwn(r, chars, []int32{0, 300, 310, 5000}, arms)
		x := chars[0].Own
		x.HitPauseTime, x.Minus = []int32{0, 0, 4}[r.Intn(3)], []int8{-2, 0, 3}[r.Intn(3)]
		chars[0].Hit.Ikemen, chars[1].Hit.Ikemen = r.Intn(3) == 0, r.Intn(3) == 0
		op := &ownOp{No: []int32{-3, 0, 300, 310, 5000}[r.Intn(5)], Pn: r.Intn(2)}
		if chars[op.Pn].Push.Localcoord != chars[x.Owner].Push.Localcoord {
			units++
		}
		emit(camCase{Kind: "change", Stage: stage(), Chars: chars, Op: op})
		n++
	}
	into := map[string]int{}
	for i := 0; i < 8000; i++ {
		chars := draw(false)
		drawOwn(r, chars, []int32{150, 152, 154, 5000, 5010, 5020, 5070, 5080}, arms)
		h, x := chars[0].Hit, chars[0].Own
		h.StateType = []string{"S", "C", "A", "L"}[r.Intn(4)]
		if r.Intn(4) == 0 {
			chars[0].Pos[1] = encF(-20)
		}
		h.Res.GetHit = r.Intn(12) != 0
		h.Res.Changing = r.Intn(3) == 0
		h.Res.GhvGuarded = r.Intn(3) == 0
		h.Res.Life, h.Res.GhvDamage = []int32{1000, 60}[r.Intn(2)], []int32{0, 20, 60}[r.Intn(3)]
		x.GhvType, x.GhvPlayerno, x.P2getp1state = int32(r.Intn(4)), r.Intn(2), r.Intn(2) == 0
		x.Forcestand, x.Forcecrouch, x.HitPauseTime = r.Intn(4) == 0, r.Intn(4) == 0, int32(r.Intn(3))
		x.States[0] = nil // a slot's state may be 0, which is one
		randOver(ro, &chars[0].Hit.Res, []int32{0, 150, 5000, 5010, 5070}, over)
		res := strings.Fields(emit(camCase{Kind: "gethit", Stage: stage(), Chars: chars}))
		if h.Res.GetHit {
			what := "into"
			if h.Res.Changing {
				what = "PrevStateNo"
				into[what+" "+res[6]]++
			} else {
				into[what+" "+res[5]+" of "+map[bool]string{true: "its own", false: "the other's"}[res[9] == "0"]]++
			}
		}
		n++
	}
	fmt.Printf("change: %d of 5000 cases change the units; gethit: %d kinds of outcome in 8000 cases:", units, len(into))
	printArms(into)
	left := map[string]int{}
	for i := 0; i < 5000; i++ {
		chars := draw(false)[:1]
		chars[0].Own = plainOwn([]int32{0, 5050})
		chars[0].Localscl = encF(320 / float32(chars[0].Push.Localcoord))
		chars[0].Hit.Res.RevAttr = holderReversal(rv)
		op := &ownOp{Exclude: int32(r.Intn(4) - 1), Keepone: r.Intn(3) != 0, Drop: r.Intn(2) == 0}
		for j := r.Intn(5); j > 0; j-- {
			t := ownTarget{MoveType: []string{"I", "A", "H", "H"}[r.Intn(4)], Changing: r.Intn(3) == 0, Hitid: int32(r.Intn(4) - 1),
				HitType: int32(r.Intn(4)), Bound: []int32{0, 0, 0, 0, 0, 0, 56, 57}[r.Intn(8)]}
			if t.Bound != 0 {
				t.BoundTime = int32(r.Intn(4) - 1)
			}
			for _, id := range []int32{56, 57} {
				if r.Intn(2) == 0 {
					t.TargetedBy = append(t.TargetedBy, [2]int32{id, int32(r.Intn(16))})
				}
			}
			op.List = append(op.List, int32(60+len(op.Targets)))
			op.Targets = append(op.Targets, t)
		}
		if r.Intn(8) == 0 {
			op.List = append(op.List, 99) // a target that is no longer there
		}
		r.Shuffle(len(op.List), func(i, j int) { op.List[i], op.List[j] = op.List[j], op.List[i] })
		res := emit(camCase{Kind: "targets", Stage: stage(), Chars: chars, Op: op})
		now := strings.Count(strings.SplitN(res, " | ", 2)[0], " ")
		if strings.Contains(strings.SplitN(res, " | ", 2)[0], "[]") {
			now = 0
		}
		what := map[bool]string{true: "dropTargets", false: "targetDrop"}[op.Drop]
		how := map[bool]string{true: "lets some go", false: "keeps all"}[now < len(op.List)]
		if strings.Contains(res, " st 5050 ") {
			how += ", one into 5050"
		}
		left[what+" "+how]++
		n++
	}
	fmt.Print("targets, 5000 cases:")
	printArms(left)
	apart := map[string]int{}
	for i := 0; i < 4000; i++ {
		chars := draw(false)
		drawOwn(r, chars, []int32{0}, arms)
		x := chars[0].Own
		x.Minus = []int8{0, 0, -2, 3}[r.Intn(4)]
		chars[0].Hit.Ikemen, chars[1].Hit.Ikemen = r.Intn(2) == 0, r.Intn(2) == 0
		h := chars[0].Hit.Res
		h.Life, h.Defence = []int32{0, 1, 20, 400}[r.Intn(4)], []int32{100, 100, 50, 200}[r.Intn(4)]
		op := &ownOp{What: []string{"lifeadd", "lifeadd", "defence", "finalize"}[r.Intn(4)], Kill: r.Intn(3) == 0,
			Absolute: r.Intn(3) == 0, F: encF([]float32{0.5, 1, 2.5, -3}[r.Intn(4)])}
		op.Value = []int32{0, 1, 35, -1, -20, -900}[r.Intn(6)]
		if op.What == "finalize" {
			op.Value = []int32{int32(ST_S), int32(ST_A)}[r.Intn(2)] | int32(AT_NA)
		}
		emit(camCase{Kind: "version", Stage: stage(), Chars: chars, Op: op})
		if x.Owner != 0 && chars[0].Hit.Ikemen != chars[1].Hit.Ikemen {
			apart[fmt.Sprintf("%s at minus %d", op.What, x.Minus)]++
		}
		n++
	}
	fmt.Print("version, 4000 cases; the two versions apart:")
	printArms(apart)
	fmt.Print("own fields, by character:")
	printArms(arms)
	fmt.Print("HitOverride slots, of those hit:")
	printArms(over)
	done()
	emit, done = camCases(dir, "turns")
	n += genBind(rand.New(rand.NewSource(20261226)), stage, emit)
	n += genPause(rand.New(rand.NewSource(20261228)), stage, emit)
	done()
	emit, done = camCases(dir, "drawn")
	n += genExplods(rand.New(rand.NewSource(20261234)), stage, emit)
	n += genEffects(rand.New(rand.NewSource(20261235)), stage, emit)
	done()
	emit, done = camCases(dir, "shots")
	n += genShots(rand.New(rand.NewSource(20261229)), stage, emit)
	done()
	fmt.Printf("%d cases of own, turns, drawn and shots\n", n)
}

// plainOwn is a character in its own state 0, with the states of the numbers given, of no controllers
func plainOwn(nos []int32) *ownProps {
	x := &ownProps{P2stateno: -1, CurIdx: -1, ChangeIdx: -1, Minus: 3, States: map[int32][]int32{}}
	for i := range x.Ghv {
		x.Ghv[i] = encF(0)
	}
	for _, no := range nos {
		x.States[no] = nil
	}
	return x
}

func without(m map[string]bool, key string) map[string]bool {
	out := map[string]bool{}
	for k, v := range m {
		if k != key {
			out[k] = v
		}
	}
	return out
}

// randFx draws a HitDef's palette effect; with a time of 0 or below the one hit keeps its own
func randFx(r *rand.Rand) *effectFx {
	of := func(vs ...int32) int32 { return vs[r.Intn(len(vs))] }
	three := func(n int32) [3]int32 { return [3]int32{r.Int31n(n), -r.Int31n(n), r.Int31n(n)} }
	return &effectFx{Time: of(1, 5, 20, 0, -1), Period: of(0, 1, 7, 30), Color: encF([]float32{1, 0, 0.5}[r.Intn(3)]), Add: three(256), Mul: three(300),
		Sinadd: three(128), Invert: r.Intn(3) == 0, Blend: of(0, -2)}
}

// randShake draws a HitDef's shake, two hits in three with one: each of its fields off its default one time in two, the
// time below 0 at times (then the screen does not shake), and the two that a hit does not read (diradd and decay)
func randShake(r *rand.Rand, m hitMore, drawn map[string]int) {
	if r.Intn(3) == 0 {
		return
	}
	m.Ints["envshake_time"] = []int32{1, 8, 25, -3}[r.Intn(4)]
	drawn["envshake_time"]++
	if r.Intn(2) == 0 {
		m.Ints["envshake_ampl"] = []int32{-7, 9, 5}[r.Intn(3)]
		drawn["envshake_ampl"]++
	}
	for _, f := range []struct {
		name string
		opts []float32
	}{{"envshake_freq", []float32{0, 30.5, 89.5, 90, 178}}, {"envshake_phase", []float32{0, 45.5, 90}},
		{"envshake_mul", []float32{0.5, 2}}, {"envshake_dir", []float32{90, -45}},
		{"envshake_diradd", []float32{3}}, {"envshake_decay", []float32{0, 0.5}}} {
		if r.Intn(2) == 0 {
			m.Floats[f.name] = encF(f.opts[r.Intn(len(f.opts))])
			drawn[f.name]++
		}
	}
}
