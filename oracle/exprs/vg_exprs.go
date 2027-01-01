//go:build vgexprs

// The expression driver of Milestone 1a step 4: IKEMEN GO's own BytecodeExp.run on the expressions its compiler
// emitted, each run from a fresh copy of each scenario. Written for vibugen (MIT No Attribution); the code it calls is
// IKEMEN GO's, in the headless cut (spikes/s2). build.sh builds it into a copy of the cut as a second program,
// exprs.exe: init runs the driver and exits before main, so the trace binary, headless.exe, is never rebuilt.
//
//	exprs.exe <exprs.json> <scenarios.json> <out>
//
// scenarios.json holds each character's scenarios, in the order of exprs.json's characters. Each line of out is one
// run: the expression's index, the scenario's, the value's tag and its 64 bits, then each
// variable the run stored, as player slot, map and index = value (a float as its 32 bits).

package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

type vgXChar struct {
	MugenVersion  [2]uint16 `json:"mugenversion"`
	IkemenVersion [3]uint16 `json:"ikemenversion"`
	Pool          []string  `json:"pool"` // the compiled string pool, which P2Name's text indexes
}

type vgXExpr struct {
	Key   string `json:"key"`
	Char  int    `json:"char"`
	Bytes string `json:"bytes"`
}

type vgXFile struct {
	Chars []vgXChar `json:"chars"`
	Exprs []vgXExpr `json:"exprs"`
}

// vgXPlayer is one player of a scenario, in IKEMEN GO's own terms: teamside 0 or 1, floats as their 32 bits.
type vgXPlayer struct {
	Slot       int              `json:"slot"`
	TeamSide   int              `json:"teamside"`
	Life       int32            `json:"life"`
	VelX       uint32           `json:"vel_x"`
	StateNo    int32            `json:"stateno"`
	LocalCoord int32            `json:"localcoord"`
	Vars       map[int32]int32  `json:"vars"`
	FVars      map[int32]uint32 `json:"fvars"`
	SysVars    map[int32]int32  `json:"sysvars"`
	SysFVars   map[int32]uint32 `json:"sysfvars"`
	DataLife   int32            `json:"data_life"`
	DefenceMul uint32           `json:"defence_mul"` // data.fall.defence_mul as IKEMEN GO holds it
	Time       int32            `json:"time"`        // the time in the current state, ss.time
	// the scaled constants (velocities, friction thresholds), each under its const() name, as the bits of the
	// gi() field it reads
	Scaled map[string]uint32 `json:"scaled"`
	// step 3's second part: position, y velocity, control, the previous state, power, facing, state and move type,
	// [Size]'s ground.back, ground.front, height, air.back, air.front (bits) and xscale (bits)
	PosX      uint32    `json:"pos_x"`
	PosY      uint32    `json:"pos_y"`
	VelY      uint32    `json:"vel_y"`
	Ctrl      bool      `json:"ctrl"`
	PrevNo    int32     `json:"prevstateno"`
	Power     int32     `json:"power"`
	Facing    int32     `json:"facing"`
	StateType string    `json:"statetype"`
	MoveType  string    `json:"movetype"`
	Size      [5]uint32 `json:"size"`
	DoScale   int32     `json:"doscale"` // size.proj.doscale
	LifeMax   int32     `json:"lifemax"`
	XScale    uint32    `json:"xscale"`
	// step 5's contact fields: mctype (MC_Hit 0, MC_Guarded 1, MC_Reversed 2) and mctime
	MCType int32 `json:"mctype"`
	MCTime int32 `json:"mctime"`
	// step 1d.3's: hitdef.attr, which HitDefAttr reads
	HitDefAttr int32 `json:"hitdefattr"`
	// the guard's (step 1c.4): Char.inguarddist
	InGuardDist bool `json:"inguarddist"`
	// step 6's stop C: edgeWidth (bits) and default.legacygamedistancespec
	EdgeWidth [2]uint32 `json:"edge_width"`
	Legacy    bool      `json:"legacy"`
	Name      string    `json:"name"` // the .def's name, which P2Name compares lowercased (gi().nameLow)
	// step 1c.5: the slot of the character whose state it is in, which gives its local scale (stateChange1) and, where the
	// version is asked in a state's own code (minus 0), its version; and a version of its own, where not the expressions'
	Owner         int        `json:"owner"`
	Minus         int8       `json:"minus"`
	MugenVersion  *[2]uint16 `json:"mugenversion"`
	IkemenVersion *[3]uint16 `json:"ikemenversion"`
	// probe 88's: data.power and data.liedown.time, and sys.aiLevel's (bits)
	DataPower int32  `json:"data_power"`
	LieDown   int32  `json:"liedown_time"`
	AILevel   uint32 `json:"ai_level"`
}

type vgXScenario struct {
	RoundState int32       `json:"roundstate"`
	RandSeed   int32       `json:"randseed"` // sys.randseed, the generator's state before the run
	TMode      [2]int32    `json:"tmode"`    // sys.tmode by side (TM_Single 0 ... TM_Tag 3)
	NumSimul   [2]int32    `json:"numsimul"` // sys.numSimul by side
	GameTime   int32       `json:"gametime"` // sys.matchTime, the prematch time 0
	Runner     int         `json:"runner"`   // the slot of the player that runs the expression
	CodeOf     int         `json:"codeof"`   // the slot of the player whose state's code runs (sys.workingState)
	Players    []vgXPlayer `json:"players"`
	// step 6's stop C: sys.xmin, sys.xmax, sys.cam.ScreenPos and sys.cam.Scale (bits)
	XMin      uint32    `json:"xmin"`
	XMax      uint32    `json:"xmax"`
	ScreenPos [2]uint32 `json:"screenpos"`
	CamScale  uint32    `json:"camscale"`
}

func init() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: exprs <exprs.json> <scenarios.json> <out>, or exprs -hitdef <hitdef.json> <out>")
		os.Exit(2)
	}
	run := func() error { return vgExprs(os.Args[1], os.Args[2], os.Args[3]) }
	if os.Args[1] == "-hitdef" { // vg_hitdef.go
		run = func() error { return vgHitDefs(os.Args[2], os.Args[3]) }
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "exprs:", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func vgExprs(exprsPath, scenariosPath, outPath string) error {
	var xf vgXFile
	var scs [][]vgXScenario // by character
	for _, r := range []struct {
		path string
		v    any
	}{{exprsPath, &xf}, {scenariosPath, &scs}} {
		b, err := os.ReadFile(r.path)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, r.v); err != nil {
			return fmt.Errorf("%s: %v", r.path, err)
		}
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	sys.ignoreMostErrors = true // an invalid logarithm and the like print nothing
	for ei, x := range xf.Exprs {
		raw, err := base64.StdEncoding.DecodeString(x.Bytes)
		if err != nil {
			return fmt.Errorf("%s: %v", x.Key, err)
		}
		be := make(BytecodeExp, len(raw))
		for i, op := range raw {
			be[i] = OpCode(op)
		}
		for si := range scs[x.Char] {
			fmt.Fprintf(w, "%d %d %s\n", ei, si, vgXRun(be, &scs[x.Char][si], xf.Chars[x.Char]))
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return f.Close()
}

// vgXRun sets the scenario up and runs be as its runner, as StateBlock.Run sets the working character and
// StateBytecode.run the working state.
func vgXRun(be BytecodeExp, s *vgXScenario, ch vgXChar) (out string) {
	runner := vgXSetUp(s, ch)
	sys.bcStack = sys.bcStack[:0]
	defer func() {
		if r := recover(); r != nil {
			out = "PANIC " + strings.ReplaceAll(fmt.Sprint(r), "\n", " ")
		}
	}()
	v := be.run(runner)
	if n := len(sys.bcStack); n != 0 {
		return fmt.Sprintf("STACK %d", n)
	}
	// the generator's state after the run: a draw (Random) moves it, and the arms must draw the same number of times
	// and so must the lists of the nearest enemies, which a read of P2 or EnemyNear makes
	return fmt.Sprintf("%d %016x%s seed=%d near=%s", v.vtype, math.Float64bits(v.value), vgXStores(s), sys.randseed, vgXNear(s))
}

// vgXNear is each player's list for P2, its list for EnemyNear and the last P2 it found (CharList.enemyNear, Char.p2), or stale
// when the run read none, so that the next read empties them.
func vgXNear(s *vgXScenario) string {
	if sys.charList.enemyNearChanged {
		return "stale"
	}
	ids := func(l []int32) string {
		t := make([]string, len(l))
		for i, id := range l {
			t[i] = fmt.Sprint(id)
		}
		return strings.Join(t, ",")
	}
	var out []string
	for _, p := range s.Players {
		c := sys.chars[p.Slot][0]
		out = append(out, fmt.Sprintf("%d:%s/%s/%d", p.Slot, ids(c.p2EnemyList), ids(c.enemyNearList), c.p2EnemyBackup))
	}
	return strings.Join(out, ";")
}

func vgXSetUp(s *vgXScenario, ch vgXChar) *Char {
	for i := range sys.chars {
		sys.chars[i] = nil
	}
	var runner *Char
	coordOf := map[int]int32{}
	for _, p := range s.Players {
		coordOf[p.Slot] = p.LocalCoord
	}
	for _, p := range s.Players {
		c := newChar(p.Slot, 0)
		c.id = int32(p.Slot)
		c.teamside = p.TeamSide
		c.life = p.Life
		c.vel[0] = math.Float32frombits(p.VelX)
		c.ss.no = p.StateNo
		c.localscl = 320 / float32(coordOf[p.Owner])
		c.localcoord = float32(p.LocalCoord)
		c.ss.time = p.Time
		for k, v := range p.Vars {
			c.cnsvar[k] = v
		}
		for k, v := range p.FVars {
			c.cnsfvar[k] = math.Float32frombits(v)
		}
		for k, v := range p.SysVars {
			c.cnssysvar[k] = v
		}
		for k, v := range p.SysFVars {
			c.cnssysfvar[k] = math.Float32frombits(v)
		}
		gi := &sys.cgi[p.Slot]
		gi.mugenver, gi.ikemenver = ch.MugenVersion, ch.IkemenVersion
		if p.MugenVersion != nil {
			gi.mugenver, gi.ikemenver = *p.MugenVersion, *p.IkemenVersion
		}
		// the palette it was chosen with, which PalNo reads: 1, as the pin's quick match gives P1 (selectPalno,
		// system.go 6268-6275, then the check against the palettes the character has, char.go 4530-4555)
		gi.palno = 1
		// its own character's localcoord, which constp reads through the state owner (ss.sb.playerNo)
		gi.localcoord = [2]int32{p.LocalCoord, p.LocalCoord * 3 / 4}
		c.ss.sb.playerNo, c.minus = p.Owner, p.Minus
		gi.data.life, gi.data.power, gi.data.liedown.time = p.DataLife, p.DataPower, p.LieDown
		sys.aiLevel[p.Slot] = math.Float32frombits(p.AILevel)
		gi.data.fall.defence_mul = math.Float32frombits(p.DefenceMul)
		for name, bits := range p.Scaled {
			v := math.Float32frombits(bits)
			switch name {
			case "velocity.walk.fwd.x":
				gi.velocity.walk.fwd = v
			case "velocity.walk.back.x":
				gi.velocity.walk.back = v
			case "velocity.run.fwd.x":
				gi.velocity.run.fwd[0] = v
			case "velocity.run.fwd.y":
				gi.velocity.run.fwd[1] = v
			case "velocity.runjump.back.x":
				gi.velocity.runjump.back[0] = v
			case "movement.airjump.height":
				gi.movement.airjump.height = v
			case "velocity.run.back.x":
				gi.velocity.run.back[0] = v
			case "velocity.run.back.y":
				gi.velocity.run.back[1] = v
			case "velocity.runjump.fwd.x":
				gi.velocity.runjump.fwd[0] = v
			case "velocity.jump.neu.x":
				gi.velocity.jump.neu[0] = v
			case "velocity.jump.fwd.x":
				gi.velocity.jump.fwd = v
			case "velocity.jump.back.x":
				gi.velocity.jump.back = v
			case "velocity.jump.y":
				gi.velocity.jump.neu[1] = v
			case "velocity.airjump.neu.x":
				gi.velocity.airjump.neu[0] = v
			case "velocity.airjump.fwd.x":
				gi.velocity.airjump.fwd = v
			case "velocity.airjump.back.x":
				gi.velocity.airjump.back = v
			case "velocity.airjump.y":
				gi.velocity.airjump.neu[1] = v
			case "movement.yaccel":
				gi.movement.yaccel = v
			case "size.yscale": // the character's own, not gi()'s, as the one after
				c.size.yscale = v
			case "size.attack.dist":
				c.size.attack.dist.width[0] = v
			case "size.head.pos.x":
				c.size.head.pos[0] = v
			case "size.head.pos.y":
				c.size.head.pos[1] = v
			case "size.mid.pos.x":
				c.size.mid.pos[0] = v
			case "size.mid.pos.y":
				c.size.mid.pos[1] = v
			case "size.shadowoffset":
				c.size.shadowoffset = v
			case "movement.stand.friction.threshold":
				gi.movement.stand.friction_threshold = v
			case "movement.crouch.friction.threshold":
				gi.movement.crouch.friction_threshold = v
			case "movement.air.gethit.groundlevel":
				gi.movement.air.gethit.groundlevel = v
			case "movement.air.gethit.groundrecover.ground.threshold":
				gi.movement.air.gethit.groundrecover.ground.threshold = v
			case "movement.air.gethit.groundrecover.groundlevel":
				gi.movement.air.gethit.groundrecover.groundlevel = v
			case "movement.air.gethit.airrecover.threshold":
				gi.movement.air.gethit.airrecover.threshold = v
			case "movement.air.gethit.airrecover.yaccel":
				gi.movement.air.gethit.airrecover.yaccel = v
			case "movement.air.gethit.trip.groundlevel":
				gi.movement.air.gethit.trip.groundlevel = v
			case "movement.down.bounce.offset.x":
				gi.movement.down.bounce.offset[0] = v
			case "movement.down.bounce.offset.y":
				gi.movement.down.bounce.offset[1] = v
			case "movement.down.bounce.yaccel":
				gi.movement.down.bounce.yaccel = v
			case "movement.down.bounce.groundlevel":
				gi.movement.down.bounce.groundlevel = v
			case "movement.down.friction.threshold":
				gi.movement.down.friction_threshold = v
			case "velocity.air.gethit.airrecover.add.x":
				gi.velocity.air.gethit.airrecover.add[0] = v
			case "velocity.air.gethit.airrecover.add.y":
				gi.velocity.air.gethit.airrecover.add[1] = v
			case "velocity.air.gethit.airrecover.back":
				gi.velocity.air.gethit.airrecover.back = v
			case "velocity.air.gethit.airrecover.down":
				gi.velocity.air.gethit.airrecover.down = v
			case "velocity.air.gethit.airrecover.fwd":
				gi.velocity.air.gethit.airrecover.fwd = v
			case "velocity.air.gethit.airrecover.up":
				gi.velocity.air.gethit.airrecover.up = v
			case "velocity.air.gethit.groundrecover.x":
				gi.velocity.air.gethit.groundrecover[0] = v
			case "velocity.air.gethit.groundrecover.y":
				gi.velocity.air.gethit.groundrecover[1] = v
			case "velocity.air.gethit.airrecover.mul.x":
				gi.velocity.air.gethit.airrecover.mul[0] = v
			case "velocity.air.gethit.airrecover.mul.y":
				gi.velocity.air.gethit.airrecover.mul[1] = v
			default:
				panic("vg_exprs: no scaled constant " + name)
			}
		}
		c.pos[0], c.pos[1], c.vel[1] = math.Float32frombits(p.PosX), math.Float32frombits(p.PosY), math.Float32frombits(p.VelY)
		if p.Ctrl {
			c.setSCF(SCF_ctrl)
		} else {
			c.unsetSCF(SCF_ctrl)
		}
		c.size.proj.doscale, c.lifeMax = p.DoScale, p.LifeMax
		c.ss.prevno, c.power, c.facing = p.PrevNo, p.Power, float32(p.Facing)
		c.mctype, c.mctime, c.hitdef.attr = MoveContact(p.MCType), p.MCTime, p.HitDefAttr
		c.inguarddist = p.InGuardDist
		gi.name, gi.nameLow = p.Name, strings.ToLower(p.Name)
		c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A}[p.StateType]
		c.ss.moveType = map[string]MoveType{"I": MT_I, "A": MT_A, "H": MT_H}[p.MoveType]
		b := func(i int) float32 { return math.Float32frombits(p.Size[i]) }
		c.size.standbox = [4]float32{-b(0), -b(2), b(1), 0} // as the [Size] reader builds them (char.go 4060-4074)
		c.size.crouchbox = c.size.standbox
		c.size.airbox = [4]float32{-b(3), c.size.standbox[1], b(4), c.size.standbox[3]}
		c.size.xscale = math.Float32frombits(p.XScale)
		coordRatio := ((320 / c.localcoord) / c.localscl) // actionRun's reset (char.go 11999-12008)
		c.sizeWidth = [2]float32{c.baseWidthFront() * coordRatio, c.baseWidthBack() * coordRatio}
		c.sizeHeight = [2]float32{c.baseHeightTop() * coordRatio, c.baseHeightBottom() * coordRatio}
		c.edgeWidth = [2]float32{math.Float32frombits(p.EdgeWidth[0]), math.Float32frombits(p.EdgeWidth[1])}
		gi.constants = map[string]float32{"default.legacygamedistancespec": 0}
		if p.Legacy {
			gi.constants["default.legacygamedistancespec"] = 1
		}
		sys.chars[p.Slot] = []*Char{c}
		if p.Slot == s.Runner {
			runner = c
		}
	}
	// the run order and the id map enemyNear reads (P2, enemynear), in slot order, every list stale
	sys.charList.runOrder, sys.charList.idMap = nil, map[int32]*Char{}
	for _, cs := range sys.chars {
		if len(cs) > 0 && cs[0] != nil {
			sys.charList.runOrder = append(sys.charList.runOrder, cs[0])
			sys.charList.idMap[cs[0].id] = cs[0]
		}
	}
	sys.charList.enemyNearChanged = true
	// the creation order helperTrigger walks: the players only (helperIndex 0, which it skips); no helper exists
	sys.charList.creationOrder = append([]*Char(nil), sys.charList.runOrder...)
	for side := range sys.tmode {
		sys.tmode[side], sys.numSimul[side] = TeamMode(s.TMode[side]), s.NumSimul[side]
	}
	sys.randseed = s.RandSeed
	sys.xmin, sys.xmax = math.Float32frombits(s.XMin), math.Float32frombits(s.XMax)
	sys.cam.ScreenPos = [2]float32{math.Float32frombits(s.ScreenPos[0]), math.Float32frombits(s.ScreenPos[1])}
	sys.cam.Scale = math.Float32frombits(s.CamScale)
	// the running state's string pool (sys.stringPool[workingState.playerNo]), the character's
	sys.stringPool[s.CodeOf] = StringPool{List: ch.Pool, Map: map[string]int{}}
	sys.matchTime = s.GameTime
	// power sharing on, as IKEMEN GO's defaultConfig.ini sets it and the pin leaves it: a partner (slots 2 and 3)
	// reads its side's first player's power
	sys.cfg.Options.Team.PowerShare = true
	// and with it the maximum, as SetupCharRoundStart gives it when a round begins (system.go 4233-4246)
	for i, p := range sys.chars {
		if len(p) > 0 && p[0].teamside != -1 {
			pmax := Max(sys.cgi[i&1].data.power, sys.cgi[i].data.power)
			for j := i & 1; j < MaxSimul*2; j += 2 {
				if len(sys.chars[j]) > 0 {
					sys.chars[j][0].powerMax = pmax
				}
			}
		}
	}
	// roundState() reads these (system.go 1646-1661)
	sys.postMatchFlg, sys.finishType, sys.intro = false, FT_NotYet, 0
	if sys.fightScreen.round == nil { // no fight screen is loaded
		sys.fightScreen.round = &FightScreenRound{}
	}
	sys.fightScreen.round.ctrl_time, sys.fightScreen.round.over_waittime = 30, 45
	switch s.RoundState {
	case 0:
		sys.postMatchFlg = true
	case 1:
		sys.intro = 1
	case 3:
		sys.intro, sys.finishType = -1, FT_KO
	case 4:
		sys.intro, sys.finishType = -100, FT_KO
	}
	if got := sys.roundState(); got != s.RoundState {
		panic(fmt.Sprintf("the scenario's round state %d set up as %d", s.RoundState, got))
	}
	sys.workingState = &StateBytecode{playerNo: s.CodeOf}
	sys.workingChar = runner
	return runner
}

// vgXStores lists the variables whose value differs from the scenario's, in slot, map and index order.
func vgXStores(s *vgXScenario) string {
	var b strings.Builder
	for _, p := range s.Players {
		c := sys.chars[p.Slot][0]
		ints := func(name string, now, was map[int32]int32) {
			for _, k := range vgXKeys(now) {
				if w, ok := was[k]; !ok || w != now[k] {
					fmt.Fprintf(&b, " %d.%s[%d]=%d", p.Slot, name, k, now[k])
				}
			}
		}
		floats := func(name string, now map[int32]float32, was map[int32]uint32) {
			for _, k := range vgXKeys(now) {
				if w, ok := was[k]; !ok || w != math.Float32bits(now[k]) {
					fmt.Fprintf(&b, " %d.%s[%d]=f:%08x", p.Slot, name, k, math.Float32bits(now[k]))
				}
			}
		}
		ints("vars", c.cnsvar, p.Vars)
		floats("fvars", c.cnsfvar, p.FVars)
		ints("sysvars", c.cnssysvar, p.SysVars)
		floats("sysfvars", c.cnssysfvar, p.SysFVars)
	}
	return b.String()
}

func vgXKeys[V any](m map[int32]V) []int32 {
	ks := make([]int32, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	return ks
}
