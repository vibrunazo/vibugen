package main

// Cases for the runtime's ports of IKEMEN GO's Char functions, written for vibugen: Char.posUpdate with its physics,
// Char.enemy, Char.isEnemyOf, CharList.updateRunOrder, CharList.enemyNear with Char.p2, shouldFaceP2, distX and
// rdDistX, autoTurn, setPos, inGuardState, the body distances (distY, rdDistY, bodyDistX, p2BodyDistX, p2BodyDistY,
// over sizeToBox and the base widths and heights) and power (powerAdd, powerSet, getPower) (ikemen_char.go, copied
// verbatim). Each case is a JSON line; the expected result is a text line the
// runtime's adapter (harness/char_adapter.gd) writes the same way. A posUpdate case outside the port's domain (a
// get-hit's friction: move type H in physics S or C) expects "stop": the port stops the run there, and IKEMEN GO's
// code is not run.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

type jsonChar struct {
	ID       int32  `json:"id"`
	TeamSide int    `json:"teamside"` // IKEMEN GO's: -1, 0 or 1
	Disabled bool   `json:"disabled"`
	Standby  bool   `json:"standby"`
	Move     string `json:"move"` // I, H or A
	Helper   int32  `json:"helper"`
	First    bool   `json:"first"`
	Last     bool   `json:"last"`
	// the near cases': x, x after the first call, local scale and facing (float32 bits)
	X        string `json:"x,omitempty"`
	X2       string `json:"x2,omitempty"`
	Localscl string `json:"localscl,omitempty"`
	Facing   string `json:"facing,omitempty"`
}

type charCase struct {
	Kind     string    `json:"kind"`
	Pos      [3]string `json:"pos,omitempty"`
	Vel      [3]string `json:"vel,omitempty"`
	Facing   string    `json:"facing,omitempty"`
	Localscl string    `json:"localscl,omitempty"`
	Physics  string    `json:"physics,omitempty"`
	Move     string    `json:"move,omitempty"`   // posUpdate: the move type, I, H or A
	Stand    string    `json:"stand,omitempty"`  // posUpdate: movement.stand.friction, crouch.friction, yaccel
	Crouch   string    `json:"crouch,omitempty"` // (float32 bits)
	// posUpdate: GetHitVar's stand and crouch friction, the HitDef's (NaN, reset's, when it gave none; read in move type H)
	GhvFriction [2]string  `json:"ghvfriction,omitempty"`
	Yaccel      string     `json:"yaccel,omitempty"`
	Coord       int        `json:"coord,omitempty"` // posUpdate: the character's localcoord width
	Width       int        `json:"width,omitempty"` // posUpdate: sys.gameWidth
	Chars       []jsonChar `json:"chars,omitempty"`
	C           int        `json:"c"`
	N           int32      `json:"n"`
	P2list      bool       `json:"p2list,omitempty"`  // near: which list
	N1          int32      `json:"n1"`                // near: the first call's n, before the move
	Changed     bool       `json:"changed,omitempty"` // near: whether the move is flagged (enemyNearChanged)
	Backup      int32      `json:"backup,omitempty"`  // near: c's p2EnemyBackup
	Target      int        `json:"target,omitempty"`  // near: whose rdDistX c reads
	Mugen       [2]uint16  `json:"mugen"`             // near: c's mugenversion and ikemenversion
	Ikemen      [3]uint16  `json:"ikemen"`
	Type        string     `json:"type,omitempty"` // near: c's state type, S, C or A, and action, before autoTurn
	Anim        int32      `json:"anim,omitempty"`
	Axis        int        `json:"axis,omitempty"`  // setpos: 0, 1 or 2, the value, whether all, the old position, a helper
	Value       string     `json:"value,omitempty"` // (float32 bits)
	All         bool       `json:"all,omitempty"`
	Old         [3]string  `json:"old,omitempty"`
	Helper      int32      `json:"helper,omitempty"`
	State       int32      `json:"state,omitempty"` // guardstate: the state number
	// power: each player's power, maximum (data.power) and side (teamside: 0, 1 or -1), the value added and the value
	// set (by player C), sys.intro; power sharing on, as IKEMEN GO's defaultConfig.ini sets it and the pin leaves it, or off
	Own    bool       `json:"own,omitempty"`
	Powers []int32    `json:"powers,omitempty"`
	Maxes  []int32    `json:"maxes,omitempty"`
	Sides  []int      `json:"sides,omitempty"`
	Add    int32      `json:"add,omitempty"`
	Set    int32      `json:"set,omitempty"`
	Intro  int32      `json:"intro,omitempty"`
	Bodies []jsonBody `json:"bodies,omitempty"` // body: c and its P2
	// posUpdate: a hit's corner push (checkCornerPush): the attacker's MoveHitVar velocity and the getters it reads
	Corner *jsonCorner `json:"corner,omitempty"`
}

// jsonCorner is a posupdate case's corner push: the attacker's (id 56) cornerpush_veloff, PosFreeze, an IKEMEN GO
// character or not (stWgi's ikemenver), sys.xmin and sys.xmax, the camera's view, and the getters in the run order
// after it (float32 bits)
type jsonCorner struct {
	Veloff     string
	Posfreeze  bool
	Ikemen     bool
	Thrown     bool // in the state of another, whose version Ikemen says and its own is not (step 1c.5)
	Xmin, Xmax string
	View       int
	Super      int32 // sys.supertime: none is pushed while it runs
	Getters    []jsonGetter
}

// jsonGetter is a corner push's getter: a player or a helper of another type, its move type, whether its GetHitVar
// playerid is the attacker's, its projid and hit shake time, its state type, x, x velocity, facing, local scale,
// ScreenBound, [Movement]'s frictions and its GetHitVar frictions (float32 bits)
type jsonGetter struct {
	Player      bool
	Move        string
	Mine        bool
	Projid      int32
	Shake       int32
	Type        string
	X, Vx       string
	Facing      string
	Localscl    string
	Screenbound bool
	Stand       string
	Crouch      string
	GhvFriction [2]string
}

// randCorner draws a corner push around an attacker at x: getters near the limits or not, each check's two sides
func randCorner(r *rand.Rand) *jsonCorner {
	lim := []float32{-160, -150.5, 0, 150.5, 160}
	k := &jsonCorner{Veloff: encF([]float32{0, -7.5, 3, -0.4, 12}[r.Intn(5)]), Posfreeze: r.Intn(5) == 0,
		Ikemen: r.Intn(2) == 0, Xmin: encF(lim[r.Intn(2)]), Xmax: encF(lim[3+r.Intn(2)]), View: []int{0, 0, 0, 2}[r.Intn(4)]}
	nan := encF(float32(math.NaN()))
	for i := r.Intn(3); i >= 0; i-- {
		g := jsonGetter{Player: r.Intn(6) != 0, Move: []string{"H", "H", "H", "I", "A"}[r.Intn(5)], Mine: r.Intn(5) != 0,
			Projid: []int32{-1, -1, -1, 3}[r.Intn(4)], Shake: []int32{0, 0, 4}[r.Intn(3)],
			Type: []string{"S", "C", "L", "A"}[r.Intn(4)], Facing: encF([]float32{1, -1}[r.Intn(2)]),
			Localscl: encF([]float32{1, 1, 0.5, 2}[r.Intn(4)]), Screenbound: r.Intn(6) != 0,
			Stand: encF(randConst(r, 0.85)), Crouch: encF(randConst(r, 0.82)), GhvFriction: [2]string{nan, nan}}
		x := []float32{-160, -158, -150.5, 0, 150.5, 158, 160, 161}[r.Intn(8)]
		g.Vx = encF([]float32{0, 0, 2.5, -2.5, 4}[r.Intn(5)])
		g.X = encF(x / decF(g.Localscl))
		if r.Intn(2) == 0 {
			g.GhvFriction = [2]string{encF(randConst(r, 0.7)), encF(randConst(r, 0.6))}
		}
		k.Getters = append(k.Getters, g)
	}
	return k
}

// jsonBody is a body case's character: x and y, local scale, facing (float32 bits), state type and [Size]'s
// ground.back, ground.front, height, air.back, air.front (float32 bits), versions.
type jsonBody struct {
	X, Y, Localscl, Facing string
	Type                   string
	Size                   [5]string
	Mugen                  [2]uint16
	Ikemen                 [3]uint16
}

var posFloats = []float32{0, float32(math.Copysign(0, -1)), 1, -1, 0.5, 3, -3, 2.4, -2.2, 160, -245, 1e-7, 0.1, 1.0 / 3,
	16777216, 16777217, -16777216, 3.4e38, -3.4e38, 1e-45}

func randPosFloat(r *rand.Rand) float32 {
	if r.Intn(2) == 0 {
		return posFloats[r.Intn(len(posFloats))]
	}
	return float32(r.NormFloat64() * 1000)
}

func (j jsonChar) char() *Char {
	c := &Char{id: j.ID, teamside: j.TeamSide, helperIndex: j.Helper}
	if j.Disabled {
		c.systemFlag |= SCF_disabled
	}
	if j.Standby {
		c.systemFlag |= SCF_standby
	}
	c.ss.moveType = map[string]MoveType{"I": MT_I, "H": MT_H, "A": MT_A}[j.Move]
	if j.First {
		c.asfFlags |= ASF_runfirst
	}
	if j.Last {
		c.asfFlags |= ASF_runlast
	}
	if j.X != "" {
		c.pos[0], c.localscl, c.facing = decF(j.X), decF(j.Localscl), decF(j.Facing)
	}
	return c
}

func randChars(r *rand.Rand, n int) []jsonChar {
	var cs []jsonChar
	ids := r.Perm(n * 3)
	for i := 0; i < n; i++ {
		cs = append(cs, jsonChar{ID: int32(ids[i]), TeamSide: r.Intn(3) - 1, Disabled: r.Intn(6) == 0,
			Standby: r.Intn(6) == 0, Move: []string{"I", "H", "A"}[r.Intn(3)], Helper: int32(r.Intn(3)) * int32(r.Intn(2)),
			First: r.Intn(5) == 0, Last: r.Intn(5) == 0})
	}
	return cs
}

func runCharCase(k charCase) string {
	switch k.Kind {
	case "posupdate":
		c := &Char{localcoord: float32(k.Coord), facing: decF(k.Facing), localscl: decF(k.Localscl)}
		c.ghv.standfriction, c.ghv.crouchfriction = decF(k.GhvFriction[0]), decF(k.GhvFriction[1])
		for i := 0; i < 3; i++ {
			c.pos[i], c.vel[i] = decF(k.Pos[i]), decF(k.Vel[i])
		}
		c.ss.physics = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A, "N": ST_N}[k.Physics]
		c.ss.moveType = map[string]MoveType{"I": MT_I, "H": MT_H, "A": MT_A}[k.Move]
		c.global.movement.stand.friction = decF(k.Stand)
		c.global.movement.crouch.friction = decF(k.Crouch)
		c.global.movement.yaccel = decF(k.Yaccel)
		sys.charList.enemyNearChanged = false
		sys.gameWidth = float32(k.Width)
		// the corner push sets globals the other kinds read (the camera cases run after these in one -gen): put back
		saved := [...]any{sys.charList.runOrder, sys.supertime, sys.cam.View, sys.xmin, sys.xmax}
		defer func() {
			sys.charList.runOrder, sys.supertime, sys.cam.View = saved[0].([]*Char), saved[1].(int32), saved[2].(CameraView)
			sys.xmin, sys.xmax = saved[3].(float32), saved[4].(float32)
		}()
		sys.charList.runOrder, sys.supertime, sys.cam.View = nil, 0, Fighting_View
		if cp := k.Corner; cp != nil {
			sys.supertime = cp.Super
			c.id = 56
			c.mhv.cornerpush_veloff = decF(cp.Veloff)
			if cp.Posfreeze {
				c.csfFlags |= CSF_posfreeze
			}
			if cp.Ikemen != cp.Thrown {
				c.global.ikemenver = [3]uint16{1, 0, 0}
			}
			if cp.Thrown {
				o := &Char{playerNo: 1}
				if cp.Ikemen {
					o.global.ikemenver = [3]uint16{1, 0, 0}
				}
				c.ss.sb.playerNo, sys.chars, sys.vgOwners = 1, [][]*Char{{c}, {o}}, true
				defer func() { sys.chars, sys.vgOwners = nil, false }()
			}
			sys.xmin, sys.xmax, sys.cam.View = decF(cp.Xmin), decF(cp.Xmax), CameraView(cp.View)
			sys.charList.runOrder = []*Char{c}
			for i, gj := range cp.Getters {
				g := &Char{id: int32(57 + i), facing: decF(gj.Facing), localscl: decF(gj.Localscl)}
				if !gj.Player {
					g.helperIndex, g.helperType = 1, 1
				}
				g.ss.moveType = map[string]MoveType{"I": MT_I, "H": MT_H, "A": MT_A}[gj.Move]
				g.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A, "L": ST_L}[gj.Type]
				g.ghv.playerid, g.ghv.projid, g.ghv.hitshaketime = 99, gj.Projid, gj.Shake
				if gj.Mine {
					g.ghv.playerid = 56
				}
				g.pos[0], g.vel[0] = decF(gj.X), decF(gj.Vx)
				if gj.Screenbound {
					g.csfFlags |= CSF_screenbound
				}
				g.global.movement.stand.friction, g.global.movement.crouch.friction = decF(gj.Stand), decF(gj.Crouch)
				g.ghv.standfriction, g.ghv.crouchfriction = decF(gj.GhvFriction[0]), decF(gj.GhvFriction[1])
				sys.charList.runOrder = append(sys.charList.runOrder, g)
			}
		}
		c.posUpdate()
		out := fmt.Sprintf("pos=%s old=%s vel=%s near=%t", f3s(c.pos), f3s(c.oldPos), f3s(c.vel),
			sys.charList.enemyNearChanged)
		if k.Corner != nil {
			out += " cp=" + encF(c.mhv.cornerpush_veloff)
		}
		return out
	case "enemy":
		sys.chars = nil
		var cs []*Char
		for _, j := range k.Chars {
			ch := j.char()
			cs = append(cs, ch)
			sys.chars = append(sys.chars, []*Char{ch})
		}
		got := cs[k.C].enemy(k.N)
		for i, ch := range cs {
			if ch == got {
				return fmt.Sprintf("enemy=%d", i)
			}
		}
		return "enemy=-1"
	case "near":
		sys.charList.runOrder, sys.charList.idMap = nil, map[int32]*Char{}
		var cs []*Char
		for _, j := range k.Chars {
			ch := j.char()
			cs = append(cs, ch)
			sys.charList.runOrder = append(sys.charList.runOrder, ch)
			sys.charList.idMap[ch.id] = ch
		}
		c := cs[k.C]
		c.global.mugenver, c.global.ikemenver, c.p2EnemyBackup = k.Mugen, k.Ikemen, k.Backup
		sys.charList.enemyNearChanged = true
		first := sys.charList.enemyNear(c, k.N1, k.P2list)
		for i, j := range k.Chars {
			if j.X2 != "" {
				cs[i].pos[0] = decF(j.X2)
			}
		}
		if k.Changed { // otherwise the flag is as the first call left it: a move or a turn that sets no flag
			sys.charList.enemyNearChanged = true
		}
		near := sys.charList.enemyNear(c, k.N, k.P2list)
		face := c.shouldFaceP2()
		rd := c.rdDistX(cs[k.Target], c).ToF()
		at := func(e *Char) int {
			for i, ch := range cs {
				if ch == e {
					return i
				}
			}
			return -1
		}
		c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A}[k.Type]
		c.animNo, c.vel[0] = k.Anim, decF(k.Vel[0])
		sys.stage.autoturn = true
		c.autoTurn()
		return fmt.Sprintf("first=%d near=%d face=%t rd=%s backup=%d anim=%d facing=%s velx=%s", at(first), at(near),
			face, encF(rd), c.p2EnemyBackup, c.animNo, encF(c.facing), encF(c.vel[0]))
	case "setpos":
		c := &Char{helperIndex: k.Helper}
		for i := 0; i < 3; i++ {
			c.pos[i], c.oldPos[i] = decF(k.Pos[i]), decF(k.Old[i])
		}
		c.p2EnemyList, c.enemyNearList = []int32{1, 2}, []int32{3}
		sys.charList.enemyNearChanged = false
		v := decF(k.Value)
		switch k.Axis {
		case 0:
			c.setPosX(v, k.All)
		case 1:
			c.setPosY(v, k.All)
		case 2:
			c.setPosZ(v, k.All)
		}
		return fmt.Sprintf("pos=%s old=%s near=%t lists=%d,%d", f3s(c.pos), f3s(c.oldPos),
			sys.charList.enemyNearChanged, len(c.p2EnemyList), len(c.enemyNearList))
	case "power":
		sys.intro, sys.cfg.Options.Team.PowerShare = k.Intro, !k.Own
		if sys.intro < 0 {
			return "stop" // power after the round ends: round flow, not ported
		}
		run := func(f func(c *Char) int32) string {
			sys.chars = make([][]*Char, len(k.Powers))
			var cs []*Char
			for i := range k.Powers {
				c := &Char{power: k.Powers[i], powerMax: k.Maxes[i], playerNo: i, teamside: k.Sides[i]}
				sys.chars[i] = []*Char{c}
				cs = append(cs, c)
			}
			for i, c := range cs { // the maximum of a side that shares its power, as SetupCharRoundStart gives it (system.go 4233-4246)
				if !k.Own && c.teamside != -1 {
					for j := i & 1; j < len(cs); j += 2 {
						cs[j].powerMax = Max(k.Maxes[i&1], k.Maxes[i])
					}
				}
			}
			got := f(cs[k.C])
			var ps []string
			for _, c := range cs {
				ps = append(ps, fmt.Sprint(c.power))
			}
			return fmt.Sprintf("%d:%s", got, strings.Join(ps, ","))
		}
		return fmt.Sprintf("add=%s set=%s get=%s", run(func(c *Char) int32 { c.powerAdd(k.Add); return 0 }),
			run(func(c *Char) int32 { c.powerSet(k.Set); return 0 }), run(func(c *Char) int32 { return c.getPower() }))
	case "body":
		sys.charList.runOrder, sys.charList.idMap = nil, map[int32]*Char{}
		var cs []*Char
		for i, j := range k.Bodies {
			c := &Char{id: int32(56 + i), teamside: i, playerNo: i, localscl: decF(j.Localscl), facing: decF(j.Facing)}
			c.pos[0], c.pos[1] = decF(j.X), decF(j.Y)
			c.localcoord = 320 / c.localscl
			c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A}[j.Type]
			b := j.Size
			c.size.standbox = [4]float32{-decF(b[0]), -decF(b[2]), decF(b[1]), 0} // char.go 4060-4074
			c.size.crouchbox = c.size.standbox
			c.size.airbox = [4]float32{-decF(b[3]), c.size.standbox[1], decF(b[4]), c.size.standbox[3]}
			c.global.mugenver, c.global.ikemenver = j.Mugen, j.Ikemen
			coordRatio := ((320 / c.localcoord) / c.localscl) // actionRun's reset, char.go 11999-12008
			c.sizeWidth = [2]float32{c.baseWidthFront() * coordRatio, c.baseWidthBack() * coordRatio}
			c.sizeHeight = [2]float32{c.baseHeightTop() * coordRatio, c.baseHeightBottom() * coordRatio}
			cs = append(cs, c)
			sys.charList.runOrder = append(sys.charList.runOrder, c)
			sys.charList.idMap[c.id] = c
		}
		sys.charList.enemyNearChanged = true
		c, opp, oc := cs[0], cs[1], cs[k.C]
		by := "stop" // P2BodyDist y for an IKEMEN GO character (bodyDistY): not ported
		if oc.stWgi().ikemenver[0] == 0 && oc.stWgi().ikemenver[1] == 0 {
			by = encF(c.p2BodyDistY(oc).ToF())
		}
		return fmt.Sprintf("dy=%s rdy=%s bx=%s p2bx=%s p2by=%s", encF(c.distY(opp, oc)), encF(c.rdDistY(opp, oc).ToF()),
			encF(c.bodyDistX(opp, oc)), encF(c.p2BodyDistX(oc).ToF()), by)
	case "guardstate":
		c := &Char{}
		c.ss.no = k.State
		return fmt.Sprintf("guard=%t", c.inGuardState())
	case "isenemy":
		return fmt.Sprintf("enemy=%t", k.Chars[0].char().isEnemyOf(k.Chars[1].char()))
	case "runorder":
		sys.charList.runOrder = nil
		for _, j := range k.Chars {
			sys.charList.runOrder = append(sys.charList.runOrder, j.char())
		}
		sys.charList.updateRunOrder()
		var ids []string
		set := 0
		for _, ch := range sys.charList.runOrder {
			ids = append(ids, fmt.Sprint(ch.id))
			if ch.asf(ASF_runfirst) || ch.asf(ASF_runlast) {
				set++
			}
		}
		return fmt.Sprintf("order=%s flags=%d", strings.Join(ids, ","), set)
	}
	panic("unknown case kind " + k.Kind)
}

func decF(h string) float32 {
	var u uint32
	fmt.Sscanf(h, "%08x", &u)
	return math.Float32frombits(u)
}

func f3s(a [3]float32) string { return encF(a[0]) + "," + encF(a[1]) + "," + encF(a[2]) }

func genChar(dir string) {
	r := rand.New(rand.NewSource(20261211))
	r2 := rand.New(rand.NewSource(20261224)) // whose state a corner push is in, apart so that the other cases keep their values
	cases, err := os.Create(filepath.Join(dir, "char.cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, "char.expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	emit := func(k charCase) {
		b, err := json.Marshal(k)
		check(err)
		fmt.Fprintln(cw, string(b))
		fmt.Fprintln(ew, runCharCase(k))
	}
	n := 0
	for i := 0; i < 3000; i++ {
		k := charCase{Kind: "posupdate", Facing: encF([]float32{1, -1}[r.Intn(2)]),
			Localscl: encF([]float32{1, 0.5, 2, 0.25, 4}[r.Intn(5)]), Physics: "N",
			Move: []string{"I", "H", "A"}[r.Intn(3)], Stand: encF(randConst(r, 0.85)), Crouch: encF(randConst(r, 0.82)),
			Yaccel: encF(randConst(r, 0.44)), Coord: []int{320, 640, 1280, 427, 240}[r.Intn(5)],
			Width: []int{320, 640, 1280, 427}[r.Intn(4)]}
		if i%2 == 1 {
			k.Physics = []string{"S", "C", "A"}[r.Intn(3)]
		}
		nan := encF(float32(math.NaN()))
		// a HitDef's stand and crouch friction, each NaN (not given) or not on its own: getCrouchFriction tests the
		// stand friction's NaN, so a case with one NaN and the other not tells the two apart
		k.GhvFriction = [2]string{nan, nan}
		if r.Intn(2) == 0 {
			k.GhvFriction[0] = encF(randConst(r, 0.7))
		}
		if r.Intn(2) == 0 {
			k.GhvFriction[1] = encF(randConst(r, 0.6))
		}
		for j := 0; j < 3; j++ {
			k.Pos[j], k.Vel[j] = encF(randPosFloat(r)), encF(randPosFloat(r))
		}
		if r.Intn(2) == 0 {
			k.Corner = randCorner(r)
			k.Corner.Thrown = r2.Intn(2) == 0
			k.Corner.Super = []int32{0, 0, 0, 0, 25}[r2.Intn(5)]
		}
		emit(k)
		n++
	}
	for i := 0; i < 3000; i++ {
		cs := randChars(r, 2+r.Intn(7))
		emit(charCase{Kind: "enemy", Chars: cs, C: r.Intn(len(cs)), N: int32(r.Intn(5)) - 1})
		emit(charCase{Kind: "isenemy", Chars: randChars(r, 2)})
		emit(charCase{Kind: "runorder", Chars: randChars(r, 1+r.Intn(8))})
		n += 3
	}
	// enemyNear: positions finite and within a stage's reach, often equal, 30 apart or under 0.0001 apart, so that ties
	// (broken by id), the 30 an enemy behind counts on the P2 list and distX's snap to 0 all happen. Each case calls it
	// twice, with a move between, flagged or not, so that the lists kept from the first call are read or rebuilt.
	xs := []float32{0, 10, -10, 15, -15, 30, -30, 40, -40, 160, -160, 0.5, -0.5, 2.75, -2.75, 0.00005, -0.00003,
		10.00005}
	for i := 0; i < 3000; i++ {
		cs := randChars(r, 2+r.Intn(7))
		for j := range cs {
			x := xs[r.Intn(len(xs))]
			if r.Intn(3) == 0 {
				x = float32(r.NormFloat64() * 300)
			}
			cs[j].X, cs[j].Localscl = encF(x), encF([]float32{1, 1, 0.5, 2}[r.Intn(4)])
			cs[j].Facing = encF([]float32{1, -1}[r.Intn(2)])
			if r.Intn(2) == 0 {
				cs[j].X2 = encF(xs[r.Intn(len(xs))])
			}
			if r.Intn(5) > 0 { // mostly players on two teams, so that most cases have enemies to sort
				cs[j].TeamSide, cs[j].Helper = r.Intn(2), 0
			}
		}
		k := charCase{Kind: "near", Chars: cs, C: r.Intn(len(cs)), N: []int32{-1, 0, 0, 0, 1, 1, 2, 3}[r.Intn(8)],
			P2list: r.Intn(2) == 0, N1: []int32{-1, 0, 1, 2, 3}[r.Intn(5)], Changed: r.Intn(2) == 0,
			Backup: -1, Target: r.Intn(len(cs)),
			Mugen:  [][2]uint16{{1, 0}, {1, 1}, {0, 0}, {2, 0}}[r.Intn(4)],
			Ikemen: [][3]uint16{{0, 0, 0}, {0, 0, 0}, {1, 0, 0}, {0, 1, 0}, {0, 0, 1}}[r.Intn(5)]}
		if r.Intn(2) == 0 {
			k.Backup = cs[r.Intn(len(cs))].ID
		}
		k.Type, k.Anim = []string{"S", "C", "A"}[r.Intn(3)], []int32{0, 5, 6}[r.Intn(3)]
		k.Vel[0] = encF(randPosFloat(r))
		emit(k)
		n++
	}
	for i := 0; i < 2000; i++ {
		k := charCase{Kind: "setpos", Axis: r.Intn(3), All: r.Intn(2) == 0, Helper: int32(r.Intn(2))}
		for j := 0; j < 3; j++ {
			k.Pos[j], k.Old[j] = encF(randPosFloat(r)), encF(randPosFloat(r))
		}
		k.Value = encF(randPosFloat(r))
		if r.Intn(3) == 0 {
			k.Value = k.Pos[k.Axis]
		}
		emit(k)
		n++
	}
	pows := []int32{0, 1, -1, 1000, 2999, 3000, 3001, math.MaxInt32, math.MinInt32, 500, -500}
	for i := 0; i < 2000; i++ {
		pick := func() int32 {
			if r.Intn(2) == 0 {
				return pows[r.Intn(len(pows))]
			}
			return int32(r.Uint32())
		}
		k := charCase{Kind: "power", Add: pick(), Set: pick(), Intro: []int32{0, 1, 60, -1}[r.Intn(4)], Own: i%4 == 3}
		for j := 0; j < 2+r.Intn(3); j++ {
			side := j % 2
			if r.Intn(6) == 0 {
				side = -1
			}
			k.Powers = append(k.Powers, pick())
			k.Maxes = append(k.Maxes, []int32{3000, 1000, 0, 1, 9999}[r.Intn(5)])
			k.Sides = append(k.Sides, side)
		}
		k.C = r.Intn(len(k.Powers))
		emit(k)
		n++
	}
	sizes := []float32{15, 16, 12, 60, 0, 1, 7.5, -3, 100}
	for i := 0; i < 3000; i++ {
		var bs []jsonBody
		for j := 0; j < 2; j++ {
			b := jsonBody{X: encF(xs[r.Intn(len(xs))]), Y: encF([]float32{0, -10, -35.5, 20, -0.00003}[r.Intn(5)]),
				Localscl: encF([]float32{1, 1, 0.5, 2}[r.Intn(4)]), Facing: encF([]float32{1, -1}[r.Intn(2)]),
				Type:   []string{"S", "C", "A"}[r.Intn(3)],
				Mugen:  [][2]uint16{{1, 0}, {1, 1}, {0, 0}, {2, 0}}[r.Intn(4)],
				Ikemen: [][3]uint16{{0, 0, 0}, {0, 0, 0}, {1, 0, 0}, {0, 1, 0}}[r.Intn(4)]}
			if r.Intn(3) == 0 {
				b.X = encF(float32(r.NormFloat64() * 300))
			}
			for m := range b.Size {
				b.Size[m] = encF(sizes[r.Intn(len(sizes))])
			}
			bs = append(bs, b)
		}
		emit(charCase{Kind: "body", Bodies: bs, C: r.Intn(2)})
		n++
	}
	for st := int32(-2); st <= 200; st++ {
		emit(charCase{Kind: "guardstate", State: st})
		n++
	}
	check(cw.Flush())
	check(ew.Flush())
	check(cases.Close())
	check(exp.Close())
	fmt.Printf("char: %d cases\n", n)
}

// randConst: a movement constant, usually the common one, else one of the edge values or a random one.
func randConst(r *rand.Rand, common float32) float32 {
	switch r.Intn(4) {
	case 0, 1:
		return common
	case 2:
		return []float32{0, 1, -1, 0.5, 1.25, 2, -0.44, 1e-7, 100}[r.Intn(9)]
	}
	return float32(r.NormFloat64())
}
