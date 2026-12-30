package main

// Cases for the runtime's port of IKEMEN GO's camera and screen bounds, written for vibugen: Camera.Reset and Init,
// then the camera as System.action runs it, tick after tick (the tracking reset, Camera.action, the x lowered to a
// quarter, Update, the x limits: system.go 2799-2800, 2894-2917), Char.xScreenBound, Char.track and Char.update's
// interpolation (ikemen_camera.go, copied verbatim). Every key of the stage's camera, Bound and PlayerInfo groups the
// copies read varies, around the values of the stages the probes use, and the window's height, the logic speed and
// the zoom switch with them. Each case is a JSON line; the expected result is a text line the runtime's adapter
// (harness/camera_adapter.gd) writes the same way. A case the port stops on (the Follow or Free view; a stage that
// zooms) expects "stop".

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// camStage is every input Reset, Init, action, Update and the x limits read: the stage's camera keys, the stage's
// own fields and the system's.
type camStage struct {
	Startx, Starty, Boundleft, Boundright, Boundhigh, Boundlow int32
	Verticalfollow                                             string
	Floortension, Tensionhigh, Tensionlow                      int32
	Lowestcap                                                  bool
	Tension                                                    int32
	Tensionvel                                                 string
	Overdrawlow, Cuthigh, Cutlow                               int32
	Localcoord                                                 [2]int32
	Localscl                                                   string
	Zoffset                                                    int32
	Ztopscale, Startzoom, Zoomin, Zoomout                      string
	Ytensionenable, Autocenter, Zoomanchor, AutoZoom           bool
	Boundhighzoomdelta, Verticalfollowzoomdelta                string
	Zoomindelay, Zoominspeed, Zoomoutspeed, Yscrollspeed       string
	Screenleft, Screenright                                    int32
	StageLocalscl                                              string
	Offset                                                     [2]string
	GameWidth, GameHeight, HeightScale                         string
	LogicSpeed                                                 int32
	ZoomActive                                                 bool
	Freeze                                                     bool
	View                                                       int
}

// camTick is one tick's tracking, as the players' track calls leave it: unset (math.MaxFloat32 and its negative)
// where no player is tracked on that axis.
type camTick struct {
	Leftest, Rightest, Highest, Lowest, Leftvel, Rightvel string
}

type camChar struct {
	Pos, OldPos, InterPos, Vel [3]string
	Edge                       [2]string
	Facing, Localscl           string
	Screenbound, Stagebound    bool
	MoveX, MoveY, Standby      bool
	Posfreeze, Pushed          bool
	Acttmp                     int8
	BindTime                   int32
	BindPos, BindAdd           [3]string  // NaN on an axis that is not held
	BindTo                     int        // -1: no character bound to; else the index of the other character
	Push                       *pushProps `json:",omitempty"` // push: what pushDetection reads besides the above
	EdgeP                      *edgeProps `json:",omitempty"` // edge: what the edge triggers and Width read
	Hit                        *hitProps  `json:",omitempty"` // hit: what hit detection reads besides Push
	Ko                         *koProps   `json:",omitempty"` // ko: what the KO's functions read
	Own                        *ownProps  `json:",omitempty"` // hit, change, gethit: whose states it is in (own_cases.go)
}

// hitProps is what hit detection reads of a character beyond the push's fields (step 1c.1): its HitDef as
// finalizeParams leaves it (the 1c.1 fields detection reads), its attack and hit temporaries, the juggle points its
// state costs and its [Data] airjuggle, whether it is an IKEMEN GO character, its unhittable timer, state type and
// number, its HitBy slots, its HitDef targets and targets, and its get-hit values (last hit id and attacker, the juggle
// record, the shake time).
type hitProps struct {
	Attr, Hitflag, Affectteam, Hitonce, Priority, Chainid int32
	Prioritytype, Teamside                                int
	Nochainid                                             [8]int32
	Unhittabletime                                        [2]int32
	GuardDistX, GuardDistY                                [2]string
	Atktmp, Hittmp                                        int8
	Juggle, Airjuggle, UnhittableTime, StateNo            int32
	Ikemen                                                bool
	StateType                                             string
	Hitby                                                 []hitBySlot
	HitdefTargets, Targets                                []int32
	GhvHitid, GhvPlayerid, GhvShake                       int32
	GhvTargetedBy                                         [][2]int32
	MoveTimes                                             [2]int32 // superMovetime, pauseMovetime
	Contact                                               [2]int32 // mctype and mctime, an earlier contact's
	Res                                                   hitResProps
}

// hitResProps is what the hit's result reads beyond detection (step 1c.1's item c): the HitDef's other parameters as
// the case gives them after HitDef.reset (the rest stay reset's), and the character's life, defence, attack, version,
// guard flag, move type, a change of state pending and the get-hit values a hit before left. One parameter outside the
// ported domain at most is set in a case (Out names it), so the stop the case reaches has one name.
type hitResProps struct {
	GroundType, Animtype, Damage, Hittime, Slidetime  int32
	Pausetime, Hitsound                               [2]int32
	GroundVelocity                                    [2]string
	P1facing, P2facing, P1getp2facing                 int32
	Forcestand, Forcecrouch, Numhits, Sparkno, Id     int32
	Getpower, Givepower, P1sprpriority, P2sprpriority int32
	Guardflag, Snaptime, P1stateno, Unhittable1       int32
	Cornerpush, Mindist                               string
	Kill, GroundFall, Score                           bool
	RevAttr                                           int32     `json:",omitempty"` // reversal.attr: a ReversalDef
	SparkOwn                                          bool      // sparkno has the prefix S
	SoundFfx                                          [2]string // the prefixes of hitsound and guardsound
	Life, Defence, Attack                             int32
	Mugen10, Guarding, Changing, GetHit               bool
	Unguardable                                       bool // the attacker asserts it
	GhvGuarded, GhvFallflag                           bool
	GhvDamage, GhvHitcount                            int32
	Ko                                                bool      // KO'd before this hit
	FallTime                                          int32     `json:",omitempty"` // the ticks since it began to fall
	KoVel                                             [7]string // velocity.ground.gethit.ko: xmul, add x and y, ymin; air: add x and y, ymin
	Out                                               string
	More                                              hitMore
	Over                                              []overSlot `json:",omitempty"` // its HitOverride slots
	OverTook                                          int32      `json:",omitempty"` // the one that took a hit this tick: 1 and on; 0 none
}

// overSlot is a HitOverride slot: which of the eight, what the controller stores there
type overSlot struct {
	Slot, Attr, State, Time int32
	Air                     bool
}

// randOver gives a character, two times in three, one to three HitOverride slots; it draws from a source of its own, so that the
// cases stay as they were but for them. states are the numbers a slot leads to
func randOver(r *rand.Rand, x *hitResProps, states []int32, arms map[string]int) {
	if r.Intn(3) == 0 {
		return
	}
	for n := 1 + r.Intn(3); n > 0; n-- {
		s := overSlot{Slot: int32(r.Intn(8)), Attr: []int32{1, 2, 4, 8, 7, 7, 7}[r.Intn(7)] | []int32{0x3fc0, 0x3fc0, 0x3fc0, 64, 512, 4096, 128}[r.Intn(7)],
			State: append(states, -1)[r.Intn(len(states)+1)], Time: []int32{-1, -1, 1, 3, 0}[r.Intn(5)], Air: r.Intn(3) == 0}
		x.Over = append(x.Over, s)
		if r.Intn(4) == 0 {
			x.OverTook = 1 + s.Slot
		}
	}
	arms["with HitOverride slots"]++
}

// slotTook finds a hit that a slot took in what a hit case writes (hitState's end)
var slotTook = regexp.MustCompile(` over [0-7]( \d:\S+)* 1 \d own `)

// setOver puts a case's slots on the character
func setOver(c *Char, x hitResProps) {
	for i := range c.hover {
		c.hover[i].clear()
	}
	for _, s := range x.Over {
		c.hover[s.Slot] = HitOverride{attr: s.Attr, stateno: s.State, time: s.Time, forceair: s.Air, guardflag: IErr, guardflag_not: IErr, playerNo: c.playerNo}
	}
	c.hoverIdx = int(x.OverTook) - 1
	c.mhv.overridden = x.OverTook > 0 // what a hit before left
}

// overOf: a character's HitOverride slots and the one that took the hit, as camera_adapter.gd's _over writes them
func overOf(c *Char) string {
	s := fmt.Sprintf(" over %d", c.hoverIdx)
	for i, ho := range c.hover {
		if ho.attr != 0 || ho.stateno != -1 || ho.time != 0 || ho.forceair {
			s += fmt.Sprintf(" %d:%d:%d:%d:%d", i, ho.attr, ho.stateno, ho.time, Btoi(ho.forceair))
		}
	}
	return s
}

// hitMore: the HitDef fields a case draws off their defaults one by one, each by the runtime's name (hit_def.gd), so
// that a line copying one into the GetHitVars differs from no line: the fall group, the accelerations, the z
// velocity, the frictions, the down recovery, the animation and air types, the guard and red-life values, sparkxy,
// minDist's y and z and maxDist
type hitMore struct {
	Ints   map[string]int32  `json:",omitempty"`
	Floats map[string]string `json:",omitempty"`
	Bools  map[string]bool   `json:",omitempty"`
}

var hitMoreInts = []struct {
	name string
	opts []int32
}{{"guarddamage", []int32{5, 40}}, {"dizzypoints", []int32{0, 30}}, {"hitredlife", []int32{0, 25}},
	{"guardredlife", []int32{0, 15}}, {"guardgivepower", []int32{0, 12}}, {"fall_recovertime", []int32{0, 20}},
	{"fall_damage", []int32{10, 70}}, {"fall_envshake_time", []int32{6, 15}}, {"fall_envshake_ampl", []int32{-4, 8}},
	{"down_recovertime", []int32{0, 5, 90}}, {"air_animtype", []int32{0, 1, 2, 3, 4, 5}},
	{"fall_animtype", []int32{0, 1, 2, 3, 4, 5}}, {"air_type", []int32{0, 1, 2, 3}},
	{"guard_hittime", []int32{0, 13, -2}}, {"guard_slidetime", []int32{0, 9}}, {"guard_ctrltime", []int32{4, 17}},
	{"airguard_ctrltime", []int32{3, 21}}, {"guard_pausetime0", []int32{0, 6}}, {"guard_pausetime1", []int32{0, 11, -3}},
	{"guardgetpower", []int32{0, 15, -4}}, {"guardpoints", []int32{0, 45}}, {"guard_sparkno", []int32{-1, 0, 2}},
	{"guardsound0", []int32{0, 6}}, {"guardsound1", []int32{0, 1}}}

var hitMoreFloats = []struct {
	name string
	opts []float32
}{{"yaccel", []float32{0.35, -0.5}}, {"zaccel", []float32{0.2, -1}}, {"ground_velocity2", []float32{1.5, -2}},
	{"air_velocity0", []float32{-2.5, 4}}, {"air_velocity1", []float32{-6, 3}},
	{"fall_xvelocity", []float32{0, -2.5}}, {"fall_yvelocity", []float32{-6, 3}}, {"fall_zvelocity", []float32{1.25}},
	{"fall_envshake_freq", []float32{30, 90.5}}, {"fall_envshake_phase", []float32{0, 45}},
	{"fall_envshake_mul", []float32{0.5, 2}}, {"fall_envshake_dir", []float32{90, -45}},
	{"stand_friction", []float32{0.85, 0}}, {"crouch_friction", []float32{0.82, 0}}, {"sparkxy0", []float32{12, -7.5}},
	{"sparkxy1", []float32{-30, 4}}, {"maxdist0", []float32{40, 5}}, {"mindist1", []float32{-20, 10}},
	{"maxdist1", []float32{-5, 30}}, {"mindist2", []float32{-3, 6}}, {"maxdist2", []float32{3, -6}},
	{"guard_velocity0", []float32{-5.5, 2}}, {"guard_velocity1", []float32{-1.5, 0.5}}, {"guard_velocity2", []float32{0.75}},
	{"airguard_velocity0", []float32{-3.5, 1}}, {"airguard_velocity1", []float32{-4.5, 2}},
	{"airguard_velocity2", []float32{-0.5}}, {"guard_cornerpush_veloff", []float32{-6.5, 4}},
	{"airguard_cornerpush_veloff", []float32{-8.5, 1.5}}}

var hitMoreBools = []struct {
	name string
	v    bool
}{{"forcenofall", true}, {"p2getp1state", true}, {"down_recover", false}, {"fall_recover", false},
	{"fall_kill", false}, {"guard_kill", false}}

// randHitMore draws each of hitMore's fields off its default one time in three, on its own; the guard's, which only a
// guarded hit reads, two times in three
func randHitMore(r *rand.Rand, arms map[string]int) hitMore {
	m := hitMore{map[string]int32{}, map[string]string{}, map[string]bool{}}
	drawn := func(name string) bool {
		n := r.Intn(3)
		return n == 0 || n == 1 && strings.Contains(name, "guard")
	}
	for _, f := range hitMoreInts {
		if drawn(f.name) {
			m.Ints[f.name] = f.opts[r.Intn(len(f.opts))]
			arms["more "+f.name]++
		}
	}
	for _, f := range hitMoreFloats {
		if drawn(f.name) {
			m.Floats[f.name] = encF(f.opts[r.Intn(len(f.opts))])
			arms["more "+f.name]++
		}
	}
	for _, f := range hitMoreBools {
		if drawn(f.name) {
			m.Bools[f.name] = f.v
			arms["more "+f.name]++
		}
	}
	return m
}

// setHitMore writes a case's hitMore into the HitDef, each name to its field
func setHitMore(hd *HitDef, m hitMore) {
	for n, v := range m.Ints {
		switch n {
		case "guarddamage":
			hd.guarddamage = v
		case "dizzypoints":
			hd.dizzypoints = v
		case "hitredlife":
			hd.hitredlife = v
		case "guardredlife":
			hd.guardredlife = v
		case "guardgivepower":
			hd.guardgivepower = v
		case "fall_recovertime":
			hd.fall_recovertime = v
		case "fall_damage":
			hd.fall_damage = v
		case "envshake_time":
			hd.envshake_time = v
		case "envshake_ampl":
			hd.envshake_ampl = v
		case "fall_envshake_time":
			hd.fall_envshake_time = v
		case "fall_envshake_ampl":
			hd.fall_envshake_ampl = v
		case "down_recovertime":
			hd.down_recovertime = v
		case "air_animtype":
			hd.air_animtype = Reaction(v)
		case "fall_animtype":
			hd.fall_animtype = Reaction(v)
		case "air_type":
			hd.air_type = HitType(v)
		case "guard_hittime":
			hd.guard_hittime = v
		case "guard_slidetime":
			hd.guard_slidetime = v
		case "guard_ctrltime":
			hd.guard_ctrltime = v
		case "airguard_ctrltime":
			hd.airguard_ctrltime = v
		case "guard_pausetime0", "guard_pausetime1":
			hd.guard_pausetime[n[len(n)-1]-'0'] = v
		case "guardgetpower":
			hd.guardgetpower = v
		case "guardpoints":
			hd.guardpoints = v
		case "guard_sparkno":
			hd.guard_sparkno = v
		case "guardsound0", "guardsound1":
			hd.guardsound[n[len(n)-1]-'0'] = v
		default:
			panic("hitMore int " + n)
		}
	}
	for n, e := range m.Floats {
		v := f32(e)
		switch n {
		case "yaccel":
			hd.yaccel = v
		case "zaccel":
			hd.zaccel = v
		case "air_velocity0":
			hd.air_velocity[0] = v
		case "air_velocity1":
			hd.air_velocity[1] = v
		case "ground_velocity2":
			hd.ground_velocity[2] = v
		case "fall_xvelocity":
			hd.fall_xvelocity = v
		case "fall_yvelocity":
			hd.fall_yvelocity = v
		case "fall_zvelocity":
			hd.fall_zvelocity = v
		case "envshake_freq":
			hd.envshake_freq = v
		case "envshake_phase":
			hd.envshake_phase = v
		case "envshake_mul":
			hd.envshake_mul = v
		case "envshake_dir":
			hd.envshake_dir = v
		case "envshake_diradd":
			hd.envshake_diradd = v
		case "envshake_decay":
			hd.envshake_decay = v
		case "fall_envshake_freq":
			hd.fall_envshake_freq = v
		case "fall_envshake_phase":
			hd.fall_envshake_phase = v
		case "fall_envshake_mul":
			hd.fall_envshake_mul = v
		case "fall_envshake_dir":
			hd.fall_envshake_dir = v
		case "stand_friction":
			hd.StandFriction = v
		case "crouch_friction":
			hd.CrouchFriction = v
		case "sparkxy0":
			hd.sparkxy[0] = v
		case "sparkxy1":
			hd.sparkxy[1] = v
		case "maxdist0":
			hd.maxdist[0] = v
		case "mindist1":
			hd.mindist[1] = v
		case "maxdist1":
			hd.maxdist[1] = v
		case "mindist2":
			hd.mindist[2] = v
		case "maxdist2":
			hd.maxdist[2] = v
		case "guard_velocity0", "guard_velocity1", "guard_velocity2":
			hd.guard_velocity[n[len(n)-1]-'0'] = v
		case "airguard_velocity0", "airguard_velocity1", "airguard_velocity2":
			hd.airguard_velocity[n[len(n)-1]-'0'] = v
		case "guard_cornerpush_veloff":
			hd.guard_cornerpush_veloff = v
		case "airguard_cornerpush_veloff":
			hd.airguard_cornerpush_veloff = v
		default:
			panic("hitMore float " + n)
		}
	}
	for n, v := range m.Bools {
		switch n {
		case "forcenofall":
			hd.forcenofall = v
		case "p2getp1state":
			hd.p2getp1state = v
		case "down_recover":
			hd.down_recover = v
		case "fall_recover":
			hd.fall_recover = v
		case "fall_kill":
			hd.fall_kill = v
		case "guard_kill":
			hd.guard_kill = v
		default:
			panic("hitMore bool " + n)
		}
	}
}

type hitBySlot struct {
	Flag, Time int32
	Not, Stack bool
}

// setHitDef writes a case's HitDef, a character's or a projectile's, over what HitDef.reset leaves
func setHitDef(hd *HitDef, h *hitProps) {
	hd.attr, hd.hitflag, hd.affectteam, hd.hitonce, hd.priority = h.Attr, h.Hitflag, h.Affectteam, h.Hitonce, h.Priority
	hd.chainid, hd.prioritytype, hd.teamside, hd.nochainid = h.Chainid, TradeType(h.Prioritytype), h.Teamside, h.Nochainid
	hd.unhittabletime, hd.p2clsncheck = h.Unhittabletime, 2
	hd.reversal_guardflag, hd.reversal_guardflag_not, hd.p2clsnrequire = IErr, IErr, -1
	hd.guard_dist_x = [2]float32{f32(h.GuardDistX[0]), f32(h.GuardDistX[1])}
	hd.guard_dist_y = [2]float32{f32(h.GuardDistY[0]), f32(h.GuardDistY[1])}
	x := h.Res
	hd.ground_type, hd.animtype, hd.hitdamage, hd.ground_hittime = HitType(x.GroundType), Reaction(x.Animtype), x.Damage, x.Hittime
	hd.ground_slidetime, hd.pausetime, hd.hitsound = x.Slidetime, x.Pausetime, x.Hitsound
	hd.ground_velocity = [3]float32{f32(x.GroundVelocity[0]), f32(x.GroundVelocity[1]), 0}
	hd.p1facing, hd.p2facing, hd.p1getp2facing = x.P1facing, x.P2facing, x.P1getp2facing
	hd.forcestand, hd.forcecrouch, hd.numhits, hd.sparkno, hd.id = x.Forcestand, x.Forcecrouch, x.Numhits, x.Sparkno, x.Id
	if x.SparkOwn {
		hd.sparkno_ffx = "s"
	}
	hd.hitsound_ffx, hd.guardsound_ffx = x.SoundFfx[0], x.SoundFfx[1]
	hd.hitgetpower, hd.hitgivepower, hd.p1sprpriority, hd.p2sprpriority = x.Getpower, x.Givepower, x.P1sprpriority, x.P2sprpriority
	hd.guardflag, hd.snaptime, hd.p1stateno = x.Guardflag, x.Snaptime, x.P1stateno
	hd.unhittabletime[1] = x.Unhittable1
	hd.ground_cornerpush_veloff, hd.mindist[0] = f32(x.Cornerpush), f32(x.Mindist)
	hd.kill, hd.ground_fall = x.Kill, x.GroundFall
	setHitMore(hd, x.More)
	if x.Score {
		hd.score[0] = 1
	}
	hd.reversal_attr = x.RevAttr
}

func makeHitChar(cc camChar, id int32) *Char {
	c := makePushChar(cc, id)
	h := cc.Hit
	hd := &c.hitdef
	hd.reset(c, nil)
	setHitDef(hd, h)
	hd.playerid, hd.playerno, hd.statePN = id, int(id-56), int(id-56)
	c.atktmp, c.hittmp, c.juggle, c.unhittableTime = h.Atktmp, h.Hittmp, h.Juggle, h.UnhittableTime
	c.global.data.airjuggle = h.Airjuggle
	if h.Ikemen {
		c.global.ikemenver = [3]uint16{1, 0, 0}
	}
	c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A, "L": ST_L}[h.StateType]
	c.ss.no = h.StateNo
	for i, hb := range h.Hitby {
		c.hitby[i] = HitBy{flag: hb.Flag, time: hb.Time, not: hb.Not, playerid: -1, playerno: -2, stack: hb.Stack}
	}
	c.hitdefTargets, c.targets = h.HitdefTargets, h.Targets
	c.ghv.hitid, c.ghv.playerid, c.ghv.hitshaketime, c.ghv.targetedBy = h.GhvHitid, h.GhvPlayerid, h.GhvShake, h.GhvTargetedBy
	c.superMovetime, c.pauseMovetime = h.MoveTimes[0], h.MoveTimes[1]
	c.mctype, c.mctime = MoveContact(h.Contact[0]), h.Contact[1]
	c.playerNo = int(id - 56)
	c.teamside = h.Teamside
	x := h.Res
	c.fallTime = x.FallTime
	c.life, c.global.attackBase = x.Life, x.Attack
	c.finalDefense = float64(float32(x.Defence) / 100)
	c.global.data.liedown.time = 60
	c.attackMul = [4]float32{1, 1, 1, 1}
	if x.Mugen10 {
		c.global.mugenver = [2]uint16{1, 0}
	}
	if x.Guarding {
		c.systemFlag |= SCF_guard
	}
	if x.Unguardable {
		c.asfFlags |= ASF_unguardable
	}
	if x.GetHit {
		c.csfFlags |= CSF_gethit
	}
	if x.Ko {
		c.systemFlag |= SCF_ko
	}
	c.kovelocity = true // a player's (char.go 3517)
	gv, av := &c.global.velocity.ground.gethit.ko, &c.global.velocity.air.gethit.ko
	gv.xmul, gv.add, gv.ymin = f32(x.KoVel[0]), [2]float32{f32(x.KoVel[1]), f32(x.KoVel[2])}, f32(x.KoVel[3])
	av.add, av.ymin = [2]float32{f32(x.KoVel[4]), f32(x.KoVel[5])}, f32(x.KoVel[6])
	c.stchtmp = x.Changing
	setOver(c, x)
	if cc.BindTo >= 0 {
		c.bindToId = int32(56 + cc.BindTo)
	}
	c.ss.sb.playerNo = c.playerNo
	c.ghv.reset(c)
	c.ghv.hitid, c.ghv.playerid, c.ghv.hitshaketime, c.ghv.targetedBy = h.GhvHitid, h.GhvPlayerid, h.GhvShake, h.GhvTargetedBy
	c.ghv.guarded, c.ghv.damage, c.ghv.hitcount = x.GhvGuarded, x.GhvDamage, x.GhvHitcount
	c.ghv.fallflag = x.GhvFallflag
	setOwn(c, cc)
	return c
}

// hitState: what a hit's result leaves on a character, the fields the runtime writes the same way (camera_adapter.gd)
func hitState(c *Char) string {
	g := &c.ghv
	tb := ""
	for _, v := range g.targetedBy {
		tb += fmt.Sprintf("%d:%d,", v[0], v[1])
	}
	snd := c.vgSounds
	for _, e := range sys.explods[c.playerNo] {
		if e.id == IErr { // its action does not exist: it goes with the next update
			continue
		}
		snd += fmt.Sprintf(" spark %d:%d:%s:%s:%s:%s:%d:%d:%d:%d:%d:%d:%s:%s", e.ownerId, e.animNo, e.anim_ffx, encF(e.relativePos[0]),
			encF(e.relativePos[1]), encF(e.facing), e.sprpriority, e.layerno, Btoi(e.ownpal), e.supermovetime, e.pausemovetime,
			e.bindId, encF(e.pos[0]), encF(e.pos[1]))
	}
	return fmt.Sprintf("mc %d %d hp %d tg %v hdtb %v hdt %v jg %d pw %d %d uhc %d rh %d ch %d ut %d hc %d p1f %s spr %d gh %d st %d snd %s "+
		"hd %d %d %d %d ghv %d %d %d %d %s %s %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %s %s %s %s",
		c.mctype, c.mctime, c.hitPauseTime, c.targets, c.hitdefTargetsBuffer, c.hitdefTargets, c.juggle, c.mhv.power, g.power,
		c.uniqHitCount, c.receivedHits, Btoi(c.counterHit), c.unhittableTime, Btoi(c.hitdefContact), encF(c.p1facing), c.sprPriority,
		Btoi(c.csf(CSF_gethit)), Btoi(c.stchtmp), snd, c.hitdef.hitonce, c.hitdef.attr, c.hitdef.hitflag, c.hitdef.reversal_attr,
		g.hitshaketime, g.hittime, g.slidetime, g.ctrltime, encF(g.xvel), encF(g.yvel), g.groundtype, g.airtype, g.animtype,
		g.damage, g.hitcount, g.hitid, g.playerid, g.playerno, g.teamside, g.attr, Btoi(g.guarded), Btoi(g.fallflag),
		Btoi(g.kill), g.hitpower, g.hitdamage, g.facing, g.priority, g._type, tb, encF(g.xoff), encF(c.mhv.cornerpush_veloff),
		encF(g.ground_velocity[0])) + hitStateFall(c) + bindOf(c) + fmt.Sprintf(" mt %d %d", c.superMovetime, c.pauseMovetime) +
		overOf(c) + fmt.Sprintf(" %d %d ht %d", Btoi(c.mhv.overridden), c.ss.stateType, c.hittmp)
}

// hitStateFall is the rest of what a hit's result writes and the hit cases read: the GetHitVar fields hitState leaves
// out (the fall's, the accelerations, the frictions, the lying-down recovery, the life and guard sums), the
// attacker's MoveHitVar spark offset and frame, and the getter's fall time
func hitStateFall(c *Char) string {
	g := &c.ghv
	return fmt.Sprintf(" ghf %d %d %d %d %d %d %d %d %s %s %s %s %s %s %s %s %s %s %s %d %d %d %d %d %d %s %s %s %s %d %d %d %d %d %d %d "+
		"%d %d %d mhv %d %d %d %s %s ft %d ko %s %s gd %d %d %d",
		g.projid, g.guardflag, Btoi(g.keepstate), Btoi(g.forcestand), Btoi(g.forcecrouch), Btoi(g.p2getp1state),
		Btoi(g.frame), Btoi(g.down_recover), encF(g.xaccel), encF(g.yaccel), encF(g.zaccel), encF(g.zvel), encF(g.yoff),
		encF(g.zoff), encF(g.standfriction), encF(g.crouchfriction), encF(g.fall_xvelocity), encF(g.fall_yvelocity),
		encF(g.fall_zvelocity), Btoi(g.fall_recover), g.fall_recovertime, g.fall_damage, Btoi(g.fall_kill),
		g.fall_envshake_time, g.fall_envshake_ampl, encF(g.fall_envshake_freq), encF(g.fall_envshake_phase),
		encF(g.fall_envshake_mul), encF(g.fall_envshake_dir), g.down_recovertime, g.airanimtype, g.fall_animtype,
		g.redlife, g.dizzypoints, g.guardpower, g.guarddamage, g.hitredlife, g.guardredlife, g.fallcount,
		Btoi(c.mhv.frame), c.mhv.playerid, c.mhv.playerno, encF(c.mhv.sparkxy[0]), encF(c.mhv.sparkxy[1]), c.fallTime,
		encF(g.xveladd), encF(g.yveladd), g.guardcount, g.guardpoints, Btoi(g.guardko))
}

// edgeProps is what the edge and screen triggers and the Width controller read of a character beyond the camera's
// fields (step 6 stop C): its state type, its localcoord's width and that of the character reading the trigger (oc,
// whose local scale the trigger's case divides by), whether it is an IKEMEN GO character (ikemenversion 1.0), a
// mugenversion 1.0 character and its default.legacygamedistancespec, [Size]'s ground and air widths and height, a hit
// pause (actionRun's reset skipped), and the Width controllers it then runs, each edge, player or value with one or
// two values.
type edgeProps struct {
	StateType                 string
	Localcoord, OcLocalcoord  int32
	Ikemen, Mugen10, Legacy   bool
	HitPause                  bool
	GroundFront, GroundBack   string
	AirFront, AirBack, Height string
	Ops                       []widthOp
}

type widthOp struct {
	Kind string
	V    []string
}

// pushProps is what CharList.pushDetection and the Clsn check read of a character beyond the camera's fields: its
// size box as actionRun leaves it (sizeWidth front and back, sizeHeight top and bottom), its frame's Clsn1 and Clsn2
// boxes (the clsn kind reads the attacker's Clsn1),
// [Size]'s scale, draw offset, weight and push factor, its localcoord's width (the Clsn scale's 320 over it), the push's
// flag, priority and team, its team side and move type, and whether it is disabled.
type pushProps struct {
	Size                 [4]string
	Clsn1, Clsn2         [][4]string
	Xscale, Yscale       string
	DrawOffset           [2]string
	Offset               [2]string // the controller Offset's, as offset.Run stores it: times the character's scale
	Weight               int32
	Pushfactor           string
	Localcoord           int32
	PlayerPush, Disabled bool
	Priority, AffectTeam int32
	Teamside             int
	MoveType             string
	NoAnim               bool `json:",omitempty"` // clsn: the character has no animation (the check's first gate)
}

type camCase struct {
	Kind  string    `json:"kind"` // reset, seq, bound, track, interp, push, clsn, edge, hit, ko, change, gethit, targets
	Stage camStage  `json:"stage"`
	Cam   [7]string `json:"cam,omitempty"` // seq: Pos x, Pos y, Scale, ywithoutbound, zoomindelaytime, then
	// snapToTarget (0 or 1) and the prev* tracking as 4 more below
	Prev  [4]string `json:"prev,omitempty"`
	Ticks []camTick `json:"ticks,omitempty"`
	Chars []camChar `json:"chars,omitempty"` // bound, track, interp: the first is the one run; track adds a bound-to;
	// push: every player, in run order, each with its push fields
	Xmin   string      `json:"xmin,omitempty"` // bound: the limits
	Xmax   string      `json:"xmax,omitempty"`
	Bound  [2]string   `json:"leftright,omitempty"` // bound: the stage's leftbound and rightbound
	Track  [6]string   `json:"tracking,omitempty"`  // track: the camera's tracking before the call
	Spd    string      `json:"spd,omitempty"`       // interp: how far into its tick the frame is
	Round  *koRound    `json:",omitempty"`          // ko: the round
	Op     *ownOp      `json:",omitempty"`          // change, targets: what is run
	Pauses [2]int32    // hit: sys.supertime and sys.pausetime
	Fx     []*effectFx `json:",omitempty"` // hit: each one's HitDef's palette effect
}

func f32(s string) float32 {
	var u uint32
	fmt.Sscanf(s, "%08x", &u)
	return math.Float32frombits(u)
}

// randStage: the probes' stage (boundleft -100, boundright 100, tension 50, screenleft and screenright 15, no zoom),
// with each key changed on about one case in four, and at times everything at once; the zoom's keys on one case in
// twenty each.
func randStage(r *rand.Rand) camStage {
	k := camStage{Boundleft: -100, Boundright: 100, Boundhigh: -40, Boundlow: 0, Verticalfollow: encF(0.2),
		Tension: 50, Tensionvel: encF(1), Localcoord: [2]int32{320, 240}, Localscl: encF(1), Zoffset: 220,
		Ztopscale: encF(1), Startzoom: encF(1), Zoomin: encF(1), Zoomout: encF(1),
		Boundhighzoomdelta: encF(0), Verticalfollowzoomdelta: encF(0), Zoomindelay: encF(0), Zoominspeed: encF(1),
		Zoomoutspeed: encF(1), Yscrollspeed: encF(1), Screenleft: 15, Screenright: 15, StageLocalscl: encF(1),
		Offset: [2]string{encF(0), encF(0)}, GameWidth: encF(320), GameHeight: encF(240), HeightScale: encF(3),
		LogicSpeed: 60, ZoomActive: true, Cutlow: math.MinInt32}
	all := r.Intn(8) == 0
	p := func() bool { return all || r.Intn(4) == 0 }
	// the keys of a stage that zooms, which the runtime stops on: rarely, and never in a case that changes every key,
	// so that most cases run the camera
	z := func() bool { return r.Intn(20) == 0 }
	pick := func(fs ...float32) string { return encF(fs[r.Intn(len(fs))]) }
	if p() {
		k.Startx = int32(r.Intn(201) - 100)
	}
	if p() {
		k.Starty = int32(r.Intn(41) - 20)
	}
	if p() {
		k.Boundleft = int32(-r.Intn(500))
	}
	if p() {
		k.Boundright = int32(r.Intn(500))
	}
	if p() {
		k.Boundhigh = int32(-r.Intn(300))
	}
	if p() {
		k.Boundlow = int32(r.Intn(60) - 20)
	}
	if p() {
		k.Verticalfollow = pick(0, 0.1, 0.2, 0.5, 1, 1.3, -0.2)
	}
	if p() {
		k.Floortension = int32(r.Intn(120))
	}
	if p() {
		k.Tensionhigh, k.Tensionlow = int32(r.Intn(80)), int32(r.Intn(80))
	}
	if p() {
		k.Lowestcap = r.Intn(2) == 0
	}
	if p() {
		k.Tension = int32(r.Intn(200) - 10)
	}
	if p() {
		k.Tensionvel = pick(1, 0.5, 2, 0, -1, 25, 1.7)
	}
	if p() {
		k.Overdrawlow = int32(r.Intn(60))
	}
	if p() {
		k.Cuthigh, k.Cutlow = int32(r.Intn(40)), int32(r.Intn(40))
	}
	if p() {
		c := [][2]int32{{320, 240}, {640, 480}, {427, 240}, {1280, 720}, {400, 300}}[r.Intn(5)]
		k.Localcoord = c
		k.Localscl = encF(320 / float32(c[0]))
		k.StageLocalscl = k.Localscl
		k.Screenleft = int32(float32(k.Screenleft) * float32(c[0]) / 320)
		k.Screenright = int32(float32(k.Screenright) * float32(c[0]) / 320)
	}
	if p() {
		k.Zoffset = int32(r.Intn(300))
	}
	if z() {
		k.Ztopscale = pick(1, 0.8, 1.25)
	}
	if z() {
		k.Startzoom = pick(1, 0.8, 1.2)
	}
	if z() {
		k.Zoomin, k.Zoomout = pick(1, 1.2, 1.5), pick(1, 0.8, 0.625)
	}
	if p() {
		k.Ytensionenable = r.Intn(2) == 0
	}
	if p() {
		k.Autocenter = r.Intn(2) == 0
	}
	if p() {
		k.Zoomanchor = r.Intn(2) == 0
	}
	if z() {
		k.AutoZoom = true
	}
	if p() {
		k.Boundhighzoomdelta = pick(0, 1, 0.5)
	}
	if p() {
		k.Verticalfollowzoomdelta = pick(0, 0.5, 1)
	}
	if p() {
		k.Zoomindelay = pick(0, 25, 3)
	}
	if p() {
		k.Zoominspeed, k.Zoomoutspeed = pick(1, 0.4, 0.9, -1), pick(1, 0.4, 0.2)
	}
	if p() {
		k.Yscrollspeed = pick(1, 0.5, 0.25)
	}
	if p() {
		k.Screenleft, k.Screenright = int32(r.Intn(80)), int32(r.Intn(80))
	}
	if p() {
		k.Offset = [2]string{pick(0, 3, -7.5, 160), pick(0, 1.5, -20)}
	}
	if p() {
		k.GameWidth = pick(320, 427, 426.66666)
	}
	if p() {
		k.HeightScale = pick(3, 1, 2, 4.5)
	}
	if p() {
		k.LogicSpeed = []int32{60, 30, 90, 1}[r.Intn(4)]
	}
	if p() {
		k.ZoomActive = r.Intn(2) == 0
	}
	if r.Intn(50) == 0 {
		k.Freeze = true
	}
	if r.Intn(50) == 0 {
		k.View = 1 + r.Intn(2)
	}
	return k
}

// setStage puts a case's stage into the copied code's state: what stage.go and System.nextRound leave in sys.stage
// and sys.cam before Reset.
func setStage(k camStage) {
	sys.gameWidth, sys.gameHeight, sys.heightScale = f32(k.GameWidth), f32(k.GameHeight), f32(k.HeightScale)
	sys.logicSpeed = k.LogicSpeed
	sys.cfg.Config.ZoomActive = k.ZoomActive
	sys.specialFlag = 0
	if k.Freeze {
		sys.specialFlag = GSF_camerafreeze
	}
	sc := *newStageCamera()
	sc.startx, sc.starty, sc.boundleft, sc.boundright = k.Startx, k.Starty, k.Boundleft, k.Boundright
	sc.boundhigh, sc.boundlow, sc.verticalfollow, sc.floortension = k.Boundhigh, k.Boundlow, f32(k.Verticalfollow), k.Floortension
	sc.tensionhigh, sc.tensionlow, sc.lowestcap, sc.tension = k.Tensionhigh, k.Tensionlow, k.Lowestcap, k.Tension
	sc.tensionvel, sc.overdrawlow, sc.cuthigh, sc.cutlow = f32(k.Tensionvel), k.Overdrawlow, k.Cuthigh, k.Cutlow
	sc.localcoord, sc.localscl, sc.zoffset = k.Localcoord, f32(k.Localscl), k.Zoffset
	sc.ztopscale, sc.startzoom, sc.zoomin, sc.zoomout = f32(k.Ztopscale), f32(k.Startzoom), f32(k.Zoomin), f32(k.Zoomout)
	sc.ytensionenable, sc.autocenter, sc.zoomanchor, sc.autoZoom = k.Ytensionenable, k.Autocenter, k.Zoomanchor, k.AutoZoom
	sc.boundhighzoomdelta, sc.verticalfollowzoomdelta = f32(k.Boundhighzoomdelta), f32(k.Verticalfollowzoomdelta)
	sc.zoomindelay, sc.zoominspeed, sc.zoomoutspeed = f32(k.Zoomindelay), f32(k.Zoominspeed), f32(k.Zoomoutspeed)
	sc.yscrollspeed = f32(k.Yscrollspeed)
	sys.stage = stageStub{screenleft: k.Screenleft, screenright: k.Screenright, localscl: f32(k.StageLocalscl),
		stageCamera: sc}
	sys.stage.bga.offset = [2]float32{f32(k.Offset[0]), f32(k.Offset[1])}
	sys.cam = *newCamera()
	sys.cam.stageCamera = sc
	sys.cam.View = CameraView(k.View)
}

// camState writes everything of the camera a later tick or a trigger reads, then the x limits.
func camState() string {
	c := &sys.cam
	fs := []float32{c.Pos[0], c.Pos[1], c.ScreenPos[0], c.ScreenPos[1], c.Offset[0], c.Offset[1], c.Scale,
		c.ywithoutbound, c.zoomindelaytime, c.prevLeftest, c.prevRightest, c.prevHighest, c.prevLowest,
		c.zoomanchorcorrection, c.zoff, sys.xmin, sys.xmax}
	out := make([]string, 0, len(fs)+1)
	for _, f := range fs {
		out = append(out, encF(f))
	}
	out = append(out, fmt.Sprint(Btoi(c.snapToTarget)))
	return strings.Join(out, " ")
}

// resetState writes what Reset and Init leave.
func resetState() string {
	c := &sys.cam
	fs := []float32{c.boundL, c.boundR, c.halfWidth, c.XMin, c.XMax, c.aspectcorrection, c.zoomin, c.zoomout,
		float32(c.cutlow), c.boundH, c.boundLo, float32(c.boundlow), float32(c.boundhigh), c.tensionvel, c.MinScale,
		c.maxRight, c.minLeft, c.ExtraBoundH}
	out := make([]string, 0, len(fs)+2)
	for _, f := range fs {
		out = append(out, encF(f))
	}
	out = append(out, fmt.Sprint(Btoi(c.ytensionenable)), camState())
	return strings.Join(out, " ")
}

// camTickRun is one tick of the camera as System.action runs it: the values it captures at the tick's start, the
// tracking reset and set as the players' track calls leave it, Camera.action, the lowering to a quarter, Update and the
// x limits.
func camTickRun(t camTick) {
	var x, y, scl float32 = sys.cam.Pos[0], sys.cam.Pos[1], sys.cam.Scale / sys.cam.BaseScale()
	sys.cam.ResetTracking()
	sys.cam.leftest, sys.cam.rightest = f32(t.Leftest), f32(t.Rightest)
	sys.cam.highest, sys.cam.lowest = f32(t.Highest), f32(t.Lowest)
	sys.cam.leftestvel, sys.cam.rightestvel = f32(t.Leftvel), f32(t.Rightvel)
	x, y, scl = sys.cam.action(x, y, scl, false)
	if !sys.cam.zoomEnabled() {
		x = float32(math.Ceil(float64(x)*4-0.5) / 4)
	}
	sys.cam.Update(scl, x, y)
	sys.xLimits()
}

// randTicks: two players walking, running, jumping and at times moved outright, the tracking their track calls leave
// (with no edge width), and on some ticks no player tracked on an axis.
func randTicks(r *rand.Rand, n int) []camTick {
	px := [2]float32{-70 + float32(r.Intn(200)-100), 70 + float32(r.Intn(200)-100)}
	py := [2]float32{0, 0}
	vx := [2]float32{}
	vy := [2]float32{}
	var out []camTick
	for t := 0; t < n; t++ {
		for i := 0; i < 2; i++ {
			switch r.Intn(12) {
			case 0:
				vx[i] = float32(r.Intn(13)-6) * 0.6
			case 1:
				if py[i] == 0 {
					vy[i] = -float32(4 + r.Intn(5))
				}
			case 2:
				px[i] += float32(r.Intn(401) - 200) // a PosSet or a long PosAdd
			}
			px[i] += vx[i]
			py[i] += vy[i]
			vy[i] += 0.44
			if py[i] >= 0 {
				py[i], vy[i] = 0, 0
			}
		}
		k := camTick{Leftest: encF(math.MaxFloat32), Rightest: encF(-math.MaxFloat32),
			Highest: encF(math.MaxFloat32), Lowest: encF(-math.MaxFloat32), Leftvel: encF(0), Rightvel: encF(0)}
		if r.Intn(15) != 0 {
			l, rr := 0, 1
			if px[1] < px[0] {
				l, rr = 1, 0
			}
			k.Leftest, k.Rightest = encF(px[l]), encF(px[rr])
			k.Leftvel, k.Rightvel = encF(vx[l]), encF(vx[rr])
		}
		if r.Intn(15) != 0 {
			k.Highest, k.Lowest = encF(Min(py[0], py[1])), encF(Max(py[0], py[1]))
		}
		out = append(out, k)
	}
	return out
}

// noPlace is a bind's offset on no axis
var noPlace = [3]string{encF(float32(math.NaN())), encF(float32(math.NaN())), encF(float32(math.NaN()))}

func randCamChar(r *rand.Rand) camChar {
	pick := func(fs ...float32) string { return encF(fs[r.Intn(len(fs))]) }
	c := camChar{Facing: pick(1, -1), Localscl: pick(1, 0.5, 2), Screenbound: r.Intn(4) != 0,
		Stagebound: r.Intn(3) != 0, MoveX: r.Intn(4) != 0, MoveY: r.Intn(4) != 0, Standby: r.Intn(10) == 0,
		Posfreeze: r.Intn(8) == 0, Pushed: r.Intn(3) == 0, Acttmp: int8(r.Intn(4) - 1), BindTo: -1,
		BindPos: noPlace, BindAdd: [3]string{encF(0), encF(0), encF(0)}}
	for j := 0; j < 3; j++ {
		c.Pos[j] = encF(float32(r.Intn(1200)-600) + float32(r.Intn(100))/16)
		c.OldPos[j] = encF(f32(c.Pos[j]) + float32(r.Intn(21)-10)*0.3)
		c.InterPos[j] = encF(f32(c.Pos[j]) + float32(r.Intn(5)-2))
		c.Vel[j] = encF(float32(r.Intn(25)-12) * 0.4)
	}
	if r.Intn(3) == 0 {
		c.Pos[1] = encF(float32(math.Inf(1 - 2*r.Intn(2))))
	}
	if r.Intn(3) == 0 {
		c.Edge = [2]string{pick(0, 5, 12.5), pick(0, 3, 20)}
	} else {
		c.Edge = [2]string{encF(0), encF(0)}
	}
	if r.Intn(4) == 0 {
		c.BindTime = int32(1 + r.Intn(5))
		if r.Intn(2) == 0 {
			c.BindPos[0] = encF(3)
		}
		if r.Intn(2) == 0 {
			c.BindTo = 1
		}
	}
	return c
}

func makeChar(c camChar, id int32) *Char {
	ch := &Char{id: id, facing: f32(c.Facing), localscl: f32(c.Localscl), acttmp: c.Acttmp, pushed: c.Pushed,
		bindTime: c.BindTime, bindToId: -1}
	for j := 0; j < 3; j++ {
		ch.pos[j], ch.oldPos[j], ch.interPos[j], ch.vel[j] = f32(c.Pos[j]), f32(c.OldPos[j]), f32(c.InterPos[j]), f32(c.Vel[j])
	}
	for j := range ch.bindPos {
		ch.bindPos[j], ch.bindPosAdd[j] = f32(c.BindPos[j]), f32(c.BindAdd[j])
	}
	ch.edgeWidth = [2]float32{f32(c.Edge[0]), f32(c.Edge[1])}
	flag := func(on bool, f CharSpecialFlag) {
		if on {
			ch.csfFlags |= f
		}
	}
	flag(c.Screenbound, CSF_screenbound)
	flag(c.Stagebound, CSF_stagebound)
	flag(c.MoveX, CSF_movecamera_x)
	flag(c.MoveY, CSF_movecamera_y)
	flag(c.Posfreeze, CSF_posfreeze)
	if c.Standby {
		ch.systemFlag |= SCF_standby
	}
	return ch
}

func charState(c *Char) string {
	fs := []float32{c.pos[0], c.pos[1], c.pos[2], c.oldPos[0], c.oldPos[1], c.oldPos[2], c.interPos[0],
		c.interPos[1], c.interPos[2]}
	out := make([]string, 0, len(fs)+1)
	for _, f := range fs {
		out = append(out, encF(f))
	}
	out = append(out, fmt.Sprint(Btoi(c.pushed)))
	return strings.Join(out, " ")
}

// holdSome has one in five held on x by another, at an offset of either sign whatever side it stands on: which way the push
// goes is read from where the bind puts it (distX).
func holdSome(r *rand.Rand, chars []camChar) {
	for i := range chars {
		c := &chars[i]
		c.BindTo, c.BindTime, c.BindPos = -1, 0, noPlace
		if r.Intn(5) == 0 {
			c.BindTo, c.BindTime = (i+1+r.Intn(len(chars)-1))%len(chars), int32(1+r.Intn(3))
			c.BindPos[0], c.BindAdd[0] = encF(float32(r.Intn(81)-40)*0.75), encF(float32(r.Intn(3)-1)*4.1)
		}
	}
}

func makePushChar(cc camChar, id int32) *Char {
	c := makeChar(cc, id)
	p := cc.Push
	c.sizeWidth = [2]float32{f32(p.Size[0]), f32(p.Size[1])}
	c.sizeHeight = [2]float32{f32(p.Size[2]), f32(p.Size[3])}
	for _, b := range p.Clsn1 {
		c.clsn1 = append(c.clsn1, [4]float32{f32(b[0]), f32(b[1]), f32(b[2]), f32(b[3])})
	}
	for _, b := range p.Clsn2 {
		c.clsn2 = append(c.clsn2, [4]float32{f32(b[0]), f32(b[1]), f32(b[2]), f32(b[3])})
	}
	c.anim = &Animation{}
	if p.NoAnim {
		c.anim = nil
	}
	// updateClsnScale (char.go 7827-7849) for the character's own animation, no multiplier: [Size]'s scale times
	// animlocalscl, 320 over its localcoord (char.go 4682)
	animlocalscl := 320 / float32(p.Localcoord)
	c.clsnScale = [2]float32{f32(p.Xscale) * 1 * animlocalscl, f32(p.Yscale) * 1 * animlocalscl}
	c.size.draw.offset = [2]float32{f32(p.DrawOffset[0]), f32(p.DrawOffset[1])}
	c.offset = [2]float32{f32(p.Offset[0]), f32(p.Offset[1])}
	c.size.weight, c.size.pushfactor = p.Weight, f32(p.Pushfactor)
	c.pushPriority, c.pushAffectTeam, c.teamside = p.Priority, p.AffectTeam, p.Teamside
	c.ss.moveType = map[string]MoveType{"I": MT_I, "A": MT_A, "H": MT_H}[p.MoveType]
	if p.PlayerPush {
		c.csfFlags |= CSF_playerpush
	}
	if p.Disabled {
		c.systemFlag |= SCF_disabled
	}
	return c
}

func randPushChars(r *rand.Rand, n int) []camChar {
	pick := func(fs ...float32) string { return encF(fs[r.Intn(len(fs))]) }
	base := float32(r.Intn(600) - 300)
	var out []camChar
	for i := 0; i < n; i++ {
		c := randCamChar(r)
		c.Standby, c.Pushed = r.Intn(20) == 0, false
		c.Pos[0] = encF(base + float32(r.Intn(81)-40) + float32(r.Intn(8))/8)
		c.Pos[1] = pick(0, 0, 0, -20, -45.5, -70, 10)
		c.Pos[2] = encF(0)
		if r.Intn(10) == 0 && i > 0 {
			c.Pos[0] = out[0].Pos[0] // a tie in position
		}
		p := &pushProps{Xscale: pick(1, 1, 1, 0.5, 2, -1), Yscale: pick(1, 1, 0.5, 2), Weight: []int32{100, 100, 50, 200}[r.Intn(4)],
			Pushfactor: pick(1, 1, 0.5, 2), Localcoord: []int32{320, 320, 640}[r.Intn(3)],
			PlayerPush: r.Intn(8) != 0, Disabled: r.Intn(25) == 0, Priority: []int32{0, 0, 0, 1, -1}[r.Intn(5)],
			AffectTeam: []int32{1, 1, 1, -1, 0}[r.Intn(5)], Teamside: 1 + i%2, MoveType: []string{"I", "I", "A", "H"}[r.Intn(4)]}
		if r.Intn(6) == 0 {
			p.Teamside = 1 + r.Intn(2)
		}
		p.DrawOffset = [2]string{pick(0, 0, 0, 3, -2.5), pick(0, 0, 4)}
		p.Offset = [2]string{pick(0, 0, 0, 4.3, -7.7), pick(0, 0, 6.1)}
		p.Size = [4]string{pick(16, 15, 12, 0, 8), pick(15, 16, 12, 0, 20), pick(60, 60, 40, 0), pick(0, 0, 0, 5)}
		for j := r.Intn(5) - 1; j > 0; j-- { // none on two fifths of them, else one to three boxes
			l := float32(-r.Intn(30))
			t := float32(-r.Intn(80))
			p.Clsn2 = append(p.Clsn2, [4]string{encF(l), encF(t), encF(l + float32(r.Intn(50))), encF(t + float32(r.Intn(80)))})
		}
		c.Push = p
		out = append(out, c)
	}
	return out
}

// randPushAimed is n players close together whose boxes mostly overlap: size boxes 16 and 15 wide and 60 high, one
// Clsn2 box each that spans them, weights that differ, every one with the push flag and none disabled or in
// standby. On about a third, one player stands at a y about the size box's height above the others (yNear); on about
// a third, the first stands at xmin or xmax (atLimit), the others beside it on the screen's side.
func randPushAimed(r *rand.Rand, n int, xmin, xmax float32) (out []camChar, yNear, atLimit bool) {
	pick := func(fs ...float32) string { return encF(fs[r.Intn(len(fs))]) }
	weights := []int32{100, 50, 200, 30, 150, 75}
	base := (xmin + xmax) / 2
	limit := r.Intn(3)
	switch limit {
	case 1:
		base, atLimit = xmin, true
	case 2:
		base, atLimit = xmax, true
	}
	yNear = r.Intn(3) == 0
	w0 := weights[r.Intn(len(weights))]
	for i := 0; i < n; i++ {
		c := randCamChar(r)
		c.Standby, c.Pushed = false, false
		x := base
		if i > 0 {
			d := float32(r.Intn(41)) + float32(r.Intn(8))/8 // 0 to 40.875 from the first, inwards at a limit
			if limit == 2 || (limit == 0 && r.Intn(2) == 0) {
				d = -d
			}
			x = base + d
		}
		c.Pos[0], c.Pos[1], c.Pos[2] = encF(x), encF(0), encF(0)
		if yNear && i == n-1 {
			c.Pos[1] = pick(-60, -59.5, -60.5, -59, -61, -60.25)
		}
		w := w0
		if i > 0 {
			for w == w0 {
				w = weights[r.Intn(len(weights))]
			}
		}
		lc := []int32{320, 320, 640}[r.Intn(3)]
		p := &pushProps{Xscale: encF(1), Yscale: encF(1), Weight: w, Pushfactor: pick(1, 1, 0.5, 2), Localcoord: lc,
			PlayerPush: true, Priority: []int32{0, 0, 0, 1, -1}[r.Intn(5)], AffectTeam: 1, Teamside: 1 + i%2,
			MoveType: []string{"I", "I", "A", "H"}[r.Intn(4)]}
		p.DrawOffset, p.Offset = [2]string{encF(0), encF(0)}, [2]string{encF(0), encF(0)}
		p.Size = [4]string{encF(16), encF(15), encF(60), encF(0)}
		p.Clsn2 = [][4]string{{encF(-20), encF(-70), encF(25), encF(0)}}
		c.Push = p
		out = append(out, c)
	}
	return out, yNear, atLimit
}

// randEdgeChar is a character for the edge kind: anywhere near the players' limits, either facing, at localcoord 320
// or 640, read by itself or by a character of the other localcoord, in each state type, and one to three Width
// controllers.
func randEdgeChar(r *rand.Rand, xmin, xmax float32) camChar {
	pick := func(fs ...float32) string { return encF(fs[r.Intn(len(fs))]) }
	lcs := []int32{320, 320, 640}
	p := &edgeProps{StateType: []string{"S", "S", "C", "A", "L"}[r.Intn(5)], Localcoord: lcs[r.Intn(3)],
		Ikemen: r.Intn(5) == 0, Mugen10: r.Intn(4) != 0, Legacy: r.Intn(3) != 0, HitPause: r.Intn(10) == 0,
		GroundFront: pick(16, 15, 12, 0, 20.5), GroundBack: pick(15, 16, 12, 0), AirFront: pick(12, 16, 10),
		AirBack: pick(12, 15, 8), Height: pick(60, 40)}
	p.OcLocalcoord = p.Localcoord
	if r.Intn(3) == 0 {
		p.OcLocalcoord = lcs[r.Intn(3)]
	}
	for n := r.Intn(4); n > 0; n-- {
		op := widthOp{Kind: []string{"edge", "player", "value"}[r.Intn(3)]}
		op.V = []string{pick(30, 10, 0, -5, 12.5, 25)}
		if r.Intn(3) != 0 {
			op.V = append(op.V, pick(10, 0, 5, -3, 7.25))
		}
		p.Ops = append(p.Ops, op)
	}
	ls := 320 / float32(p.Localcoord)
	c := camChar{Facing: pick(1, -1), Localscl: encF(ls), BindTo: -1, BindPos: noPlace, BindAdd: [3]string{encF(0), encF(0), encF(0)}}
	var x float32
	switch r.Intn(3) {
	case 0: // at or near the left limit
		x = xmin + float32(r.Intn(41)-10) + float32(r.Intn(8))/8
	case 1:
		x = xmax - float32(r.Intn(41)-10) - float32(r.Intn(8))/8
	default:
		x = xmin + float32(r.Intn(int(xmax-xmin)+1)) + float32(r.Intn(16))/16
	}
	c.Pos = [3]string{encF(x / ls), pick(0, 0, -40.5, -100, 7), encF(0)}
	c.OldPos, c.InterPos, c.Vel = c.Pos, c.Pos, [3]string{encF(0), encF(0), encF(0)}
	if r.Intn(3) == 0 {
		c.Edge = [2]string{pick(0, 5, 12.5, 30), pick(0, 3, 10)}
	} else {
		c.Edge = [2]string{encF(0), encF(0)}
	}
	c.EdgeP = p
	return c
}

// makeEdgeChar is the character of an edge case, with localscl 320 over lc and its global info
func makeEdgeChar(cc camChar, lc int32, id int32) *Char {
	c := makeChar(cc, id)
	p := cc.EdgeP
	c.localcoord, c.localscl = float32(lc), 320/float32(lc)
	c.ss.stateType = map[string]StateType{"S": ST_S, "C": ST_C, "A": ST_A, "L": ST_L}[p.StateType]
	// [Size] as the loader reads it (char.go 4060-4075): the crouch and down boxes the stand box
	c.size.standbox = [4]float32{-f32(p.GroundBack), -f32(p.Height), f32(p.GroundFront), 0}
	c.size.crouchbox, c.size.downbox = c.size.standbox, c.size.standbox
	c.size.airbox = [4]float32{-f32(p.AirBack), -f32(p.Height), f32(p.AirFront), 0}
	if p.Ikemen {
		c.global.ikemenver = [3]uint16{1, 0, 0}
	}
	c.global.mugenver = [2]uint16{1, 1}
	if p.Mugen10 {
		c.global.mugenver = [2]uint16{1, 0}
	}
	c.global.localcoord = [2]int32{lc, lc * 3 / 4}
	c.global.constants = map[string]float32{"default.legacygamedistancespec": float32(Btoi(p.Legacy))}
	c.hitPauseOn = p.HitPause
	return c
}

// edgeTriggers are the seven triggers as their bytecode cases give them, read by oc: bytecode.go 2180-2183 and
// 2220-2223 (the edge distances times c.localscl / oc.localscl, made an int32), 2234-2241 (GameWidth) and 2337-2340
// (ScreenPos over oc's local scale)
func edgeTriggers(c, oc *Char) string {
	var gw float32
	if c.stWgi().mugenver[0] == 1 && c.stWgi().mugenver[1] == 0 &&
		c.gi().constants["default.legacygamedistancespec"] == 1 {
		gw = c.screenWidth()
	} else {
		gw = c.gameWidth()
	}
	ints := []int32{int32(c.frontEdgeDist() * (c.localscl / oc.localscl)), int32(c.backEdgeDist() * (c.localscl / oc.localscl)),
		int32(c.frontEdgeBodyDist() * (c.localscl / oc.localscl)), int32(c.backEdgeBodyDist() * (c.localscl / oc.localscl))}
	var o []string
	for _, v := range ints {
		o = append(o, fmt.Sprint(v))
	}
	for _, v := range []float32{c.screenPosX() / oc.localscl, c.screenPosY() / oc.localscl, gw} {
		o = append(o, encF(v))
	}
	return strings.Join(o, " ")
}

func widthState(c *Char) string {
	return strings.Join([]string{encF(c.sizeWidth[0]), encF(c.sizeWidth[1]), encF(c.edgeWidth[0]), encF(c.edgeWidth[1])}, " ")
}

// runEdge: the triggers; the Width controllers as width.Run gives them with no redirect (bytecode.go 9548-9585:
// redirscale exactly 1), then the widths and the triggers; actionRun's reset with Width's flags as the controllers
// left them, then the widths; the flags cleared (actionPrepare) and the reset again, then the widths
func runEdge(k camCase) string {
	cc := k.Chars[0]
	c := makeEdgeChar(cc, cc.EdgeP.Localcoord, 56)
	oc := makeEdgeChar(cc, cc.EdgeP.OcLocalcoord, 57)
	sys.xmin, sys.xmax = f32(k.Xmin), f32(k.Xmax)
	sys.cam.ScreenPos = [2]float32{f32(k.Cam[0]), f32(k.Cam[1])}
	sys.cam.Scale = f32(k.Cam[2])
	hp := c.hitPauseOn
	c.hitPauseOn = false
	c.resetWidths() // the widths as the tick before left them
	c.edgeWidth = [2]float32{f32(cc.Edge[0]), f32(cc.Edge[1])}
	c.hitPauseOn = hp
	out := []string{edgeTriggers(c, oc)}
	redirscale := (320 / c.localcoord) / (320 / c.localcoord)
	for _, op := range cc.EdgeP.Ops {
		v1 := f32(op.V[0])
		var v2 float32
		if len(op.V) > 1 {
			v2 = f32(op.V[1])
		}
		switch op.Kind {
		case "player":
			c.setWidth(v1*redirscale, v2*redirscale)
		case "edge":
			c.setWidthEdge(v1*redirscale, v2*redirscale)
		case "value":
			c.setWidth(v1*redirscale, v2*redirscale)
			c.setWidthEdge(v1*redirscale, v2*redirscale)
		}
	}
	out = append(out, widthState(c), edgeTriggers(c, oc))
	c.resetWidths()
	out = append(out, widthState(c))
	c.csfFlags &^= CSF_width | CSF_widthedge
	c.resetWidths()
	out = append(out, widthState(c))
	return strings.Join(out, " | ")
}

// zooms is a stage the runtime stops on: one that zooms, until a probe runs one (core/camera.gd, take_stage).
func zooms(s camStage) bool {
	return f32(s.Zoomin) != 1 || f32(s.Zoomout) != 1 || s.AutoZoom || f32(s.Startzoom) != 1 || f32(s.Ztopscale) != 1
}

func runCamCase(k camCase) (out string) {
	if zooms(k.Stage) {
		return "stop"
	}
	setStage(k.Stage)
	switch k.Kind {
	case "reset":
		sys.cam.Init()
		sys.xLimits()
		return resetState()
	case "seq":
		if k.Stage.View != 0 {
			return "stop"
		}
		sys.cam.Init()
		sys.cam.Pos[0], sys.cam.Pos[1], sys.cam.Scale = f32(k.Cam[0]), f32(k.Cam[1]), f32(k.Cam[2])
		sys.cam.ywithoutbound, sys.cam.zoomindelaytime = f32(k.Cam[3]), f32(k.Cam[4])
		sys.cam.snapToTarget = k.Cam[5] == "1"
		sys.cam.prevLeftest, sys.cam.prevRightest = f32(k.Prev[0]), f32(k.Prev[1])
		sys.cam.prevHighest, sys.cam.prevLowest = f32(k.Prev[2]), f32(k.Prev[3])
		var lines []string
		for _, t := range k.Ticks {
			camTickRun(t)
			lines = append(lines, camState())
		}
		return strings.Join(lines, " | ")
	case "bound":
		if k.Stage.View != 0 {
			return "stop"
		}
		sys.xmin, sys.xmax = f32(k.Xmin), f32(k.Xmax)
		sys.stage.leftbound, sys.stage.rightbound = f32(k.Bound[0]), f32(k.Bound[1])
		c := makeChar(k.Chars[0], 0)
		c.xScreenBound()
		return charState(c)
	case "track":
		if k.Stage.View != 0 {
			return "stop"
		}
		c := makeChar(k.Chars[0], 0)
		other := makeChar(k.Chars[1], 1)
		sys.chars, sys.charList.idMap = [][]*Char{{c}, {other}}, map[int32]*Char{0: c, 1: other}
		if k.Chars[0].BindTo >= 0 {
			c.bindToId = 1
		}
		cm := &sys.cam
		cm.leftest, cm.rightest, cm.highest = f32(k.Track[0]), f32(k.Track[1]), f32(k.Track[2])
		cm.lowest, cm.leftestvel, cm.rightestvel = f32(k.Track[3]), f32(k.Track[4]), f32(k.Track[5])
		c.track()
		sys.chars = nil
		fs := []float32{cm.leftest, cm.rightest, cm.highest, cm.lowest, cm.leftestvel, cm.rightestvel}
		var o []string
		for _, f := range fs {
			o = append(o, encF(f))
		}
		return strings.Join(o, " ")
	case "interp":
		c := makeChar(k.Chars[0], 0)
		vgInterpolation = f32(k.Spd)
		c.interpolate()
		vgInterpolation = 1
		return charState(c)
	case "edge":
		return runEdge(k)
	case "push":
		if k.Stage.View != 0 {
			return "stop"
		}
		sys.xmin, sys.xmax = f32(k.Xmin), f32(k.Xmax)
		sys.stage.leftbound, sys.stage.rightbound = f32(k.Bound[0]), f32(k.Bound[1])
		var chars []*Char
		sys.charList.idMap = map[int32]*Char{}
		for i, cc := range k.Chars {
			c := makePushChar(cc, int32(56+i))
			if cc.BindTo >= 0 {
				c.bindToId = int32(56 + cc.BindTo)
			}
			chars, sys.charList.idMap[c.id] = append(chars, c), c
		}
		sys.charList.runOrder = chars
		// collisionDetection's sortedOrder with no HitDef or ReversalDef (char.go 14146-14191): by id, which run
		// order already is here
		for _, g := range chars {
			sys.charList.pushDetection(g)
		}
		sys.charList.runOrder, sys.charList.idMap = nil, nil
		var o []string
		for _, c := range chars {
			o = append(o, charState(c))
		}
		return strings.Join(o, " | ")
	case "hit":
		// collisionDetection's player hit detection (char.go 14158-14205): sortedOrder (a ReversalDef first, then a HitDef, then by id),
		// then hitDetectionPlayer for each getter, the hit's result included; then what the run leaves on each
		// character, or the stop the case's one parameter outside the domain reached (hitOutReached)
		var chars []*Char
		for i, cc := range k.Chars {
			chars = append(chars, makeHitChar(cc, int32(56+i)))
		}
		swapAnims(k.Chars, chars)
		sys.charList.runOrder = chars
		for i, x := range k.Fx {
			chars[i].hitdef.palfx, chars[i].palfx = x.def(), newPalFX()
			chars[i].palfx.time, chars[i].palfx.add, chars[i].palfx.sintime[0] = 9, [3]int32{1, 2, 3}, 4 // of an earlier one
		}
		sys.charList.idMap = map[int32]*Char{} // playerID finds the case's own characters, not a kind before's
		sys.chars, sys.vgOwners, sys.ignoreMostErrors = nil, true, true
		vgNoExplods(len(chars))
		for _, c := range chars {
			sys.charList.idMap[c.id] = c
			sys.chars = append(sys.chars, []*Char{c})
		}
		defer func() { sys.vgOwners, sys.chars = false, nil }()
		sys.randseed = 12345
		sys.envShake.clear()
		sys.supertime, sys.pausetime = k.Pauses[0], k.Pauses[1]
		defer func() { sys.supertime, sys.pausetime = 0, 0 }()
		sys.workingState = &workingStateStub{}
		vgHitStop = nil
		sorted := append([]*Char{}, chars...)
		pr := func(c *Char) int { // getPr, 14168-14176
			if c.hitdef.reversal_attr > 0 {
				return 2
			}
			return int(Btoi(c.hitdef.attr > 0))
		}
		sort.SliceStable(sorted, func(i, j int) bool {
			if pr(sorted[i]) != pr(sorted[j]) {
				return pr(sorted[i]) > pr(sorted[j])
			}
			return sorted[i].id < sorted[j].id
		})
		for _, g := range sorted {
			sys.charList.hitDetectionPlayer(g)
		}
		sys.charList.runOrder = nil
		if hitDiag { // every stop IKEMEN GO's code met, not only the case's own
			var met []string
			for _, o := range []string{"score"} {
				if hitOutReached(o, chars) {
					met = append(met, o)
				}
			}
			if len(met) > 0 {
				if os.Getenv("VG_HITDIAGSTATE") != "" {
					st := ""
					for _, c := range chars {
						st += " | " + hitState(c)
					}
					return "stop " + strings.Join(met, ",") + st
				}
				return "stop " + strings.Join(met, ",")
			}
		} else if out := k.Chars[0].Hit.Res.Out; out != "" && hitOutReached(out, chars) {
			return "stop " + out
		}
		o := []string{fmt.Sprint(sys.randseed)}
		for _, c := range chars {
			o = append(o, fmt.Sprintf("%d %d %s%s", Btoi(c.inguarddist), c.atktmp, hitState(c), ownState(c)))
		}
		es := &sys.envShake
		o = append(o, fmt.Sprintf("shake %d %s %s %s %s %s %s %s %d", es.time, encF(es.freq), encF(es.ampl), encF(es.phase),
			encF(es.mul), encF(es.dir), encF(es.diradd), encF(es.decay), es.curTime))
		for i := range k.Fx {
			p := chars[i].palfx
			o = append(o, fmt.Sprintf("palfx %d %d add %v mul %v sinadd %v %d color %s invert %d %d neg %d", p.time, p.sintime[0], p.add, p.mul, p.sinadd,
				p.cycletime[0], encF(p.color), Btoi(p.invertall), p.invertblend, Btoi(p.allowNeg)))
		}
		for _, c := range chars { // and what the tick after makes of it
			c.tickContact()
			o = append(o, fmt.Sprintf("tick %d %d %d %d hdtb %v hdt %v mc %d %d hits %d %d", Btoi(c.hitdefContact), c.hitdef.attr, c.hitdef.reversal_attr,
				Btoi(c.hitdef.ltypehit), c.hitdefTargetsBuffer, c.hitdefTargets, c.mctype, c.mctime, c.hitCount, c.guardCount))
		}
		return strings.Join(o, " | ")
	case "ko":
		return runKo(k)
	case "change", "gethit", "targets", "version", "bind", "pause", "explods", "effects", "shots":
		return runOwn(k)
	case "clsn":
		// a HitDef's box check (hitDetectionPlayer, char.go 13527): the attacker's Clsn1 against the getter's group
		// p2clsncheck, 2 for a HitDef (char.go 975-981), with reqcheck
		c, g := makePushChar(k.Chars[0], 56), makePushChar(k.Chars[1], 57)
		return fmt.Sprint(Btoi(c.clsnCheck(g, 1, 2, true)))
	}
	panic("camera case kind " + k.Kind)
}

// camCases opens the files of a kind of cases run through runCamCase: emit runs a case and writes it with its result
func camCases(dir, kind string) (emit func(camCase) string, done func()) {
	cases, err := os.Create(filepath.Join(dir, kind+".cases"))
	check(err)
	exp, err := os.Create(filepath.Join(dir, kind+".expected"))
	check(err)
	cw, ew := bufio.NewWriter(cases), bufio.NewWriter(exp)
	return func(k camCase) string {
			b, err := json.Marshal(k)
			check(err)
			fmt.Fprintln(cw, string(b))
			res := runCamCase(k)
			fmt.Fprintln(ew, res)
			return res
		}, func() {
			check(cw.Flush())
			check(ew.Flush())
			check(cases.Close())
			check(exp.Close())
		}
}

func genCam(dir string) {
	r := rand.New(rand.NewSource(20261214))
	emit, done := camCases(dir, "cam")
	n := 0
	for i := 0; i < 2000; i++ {
		emit(camCase{Kind: "reset", Stage: randStage(r)})
		n++
	}
	// The sequences: from Init (the first move snaps), or from a camera somewhere (a seed), 60 ticks each. Scale is
	// counted where it leaves 1 on a stage with no zoom, for the seed table (p45-camera.md).
	scaleOff, noZoomTicks := 0, 0
	for i := 0; i < 3000; i++ {
		k := camCase{Kind: "seq", Stage: randStage(r), Ticks: randTicks(r, 60)}
		k.Cam = [7]string{encF(float32(r.Intn(201) - 100)), encF(float32(-r.Intn(30))), encF(1), encF(0), encF(0),
			"1", ""}
		if i%2 == 1 {
			k.Cam[5] = "0"
			k.Cam[3] = k.Cam[1]
		}
		k.Prev = [4]string{encF(float32(r.Intn(200) - 100)), encF(float32(r.Intn(200) - 100)), encF(0), encF(0)}
		res := emit(k)
		n++
		if res != "stop" {
			for _, tick := range strings.Split(res, " | ") {
				noZoomTicks++
				if f32(strings.Fields(tick)[6]) != 1 {
					scaleOff++
				}
			}
		}
	}
	fmt.Printf("camera: on stages with no zoom, Scale leaves 1 on %d of %d ticks\n", scaleOff, noZoomTicks)
	for i := 0; i < 3000; i++ {
		k := camCase{Kind: "bound", Stage: randStage(r), Chars: []camChar{randCamChar(r)}}
		x := float32(r.Intn(400) - 200)
		k.Xmin, k.Xmax = encF(x-145), encF(x+145)
		if r.Intn(10) == 0 {
			k.Xmax = k.Xmin
		}
		k.Bound = [2]string{encF(float32(-r.Intn(1200))), encF(float32(r.Intn(1200)))}
		emit(k)
		emit(camCase{Kind: "track", Stage: k.Stage, Chars: []camChar{randCamChar(r), randCamChar(r)},
			Track: [6]string{encF(math.MaxFloat32), encF(-math.MaxFloat32), encF(math.MaxFloat32),
				encF(-math.MaxFloat32), encF(0), encF(0)}})
		t := randTicks(r, 1)[0]
		emit(camCase{Kind: "track", Stage: k.Stage, Chars: []camChar{randCamChar(r), randCamChar(r)},
			Track: [6]string{t.Leftest, t.Rightest, t.Highest, t.Lowest, t.Leftvel, t.Rightvel}})
		emit(camCase{Kind: "interp", Spd: encF([]float32{1, 0.25, 0.7, 0.99609375}[r.Intn(4)]), Stage: k.Stage, Chars: []camChar{randCamChar(r)}})
		n += 4
	}
	// The push: two players, or three (one of them the other's partner), near enough that most size boxes overlap
	pushed := 0
	for i := 0; i < 4000; i++ {
		k := camCase{Kind: "push", Stage: randStage(r), Chars: randPushChars(r, 2+r.Intn(4)/3)}
		holdSome(r, k.Chars)
		x := float32(r.Intn(400) - 200)
		k.Xmin, k.Xmax = encF(x-145), encF(x+145)
		k.Bound = [2]string{encF(float32(-r.Intn(1200))), encF(float32(r.Intn(1200)))}
		if res := emit(k); res != "stop" && (strings.Contains(res, " 1 |") || strings.HasSuffix(res, " 1")) {
			pushed++
		}
		n++
	}
	fmt.Printf("push: %d of 4000 cases push\n", pushed)
	// Then 4,000 aimed where the stop B review's plants were caught by 15 to 24 cases only (step 6 stop C): weights
	// that differ, a y gap about the size box's height, a player at its screen limit, three or four players
	var tally [5]int // pushing cases: all, unequal weights, y near the height, at a limit, three or more
	for i := 0; i < 4000; i++ {
		x := float32(r.Intn(400) - 200)
		chars, yNear, atLimit := randPushAimed(r, 2+r.Intn(3), x-145, x+145)
		holdSome(r, chars)
		k := camCase{Kind: "push", Stage: randStage(r), Chars: chars}
		k.Stage.View, k.Stage.AutoZoom, k.Stage.ZoomActive = 0, false, false // a stage the push runs on
		one := encF(1)
		k.Stage.Ztopscale, k.Stage.Startzoom, k.Stage.Zoomin, k.Stage.Zoomout = one, one, one, one
		k.Xmin, k.Xmax = encF(x-145), encF(x+145)
		k.Bound = [2]string{encF(-1000), encF(1000)}
		res := emit(k)
		n++
		if res == "stop" || !(strings.Contains(res, " 1 |") || strings.HasSuffix(res, " 1")) {
			continue
		}
		tally[0]++
		parts := strings.Split(res, " | ")
		if chars[0].Push.Weight != chars[1].Push.Weight {
			tally[1]++
		}
		if yNear && strings.HasSuffix(parts[len(parts)-1], " 1") { // the raised player pushed
			tally[2]++
		}
		if atLimit && strings.HasSuffix(parts[0], " 1") { // the player at the limit pushed
			tally[3]++
		}
		if len(chars) >= 3 {
			tally[4]++
		}
	}
	// The edge and screen triggers and Width (step 6 stop C): 4,000, the limits and the camera's screen position from
	// a camera somewhere, its scale 1 on most and a few units from it on some (the zoomout branch with no zoom)
	for i := 0; i < 4000; i++ {
		x := float32(r.Intn(400) - 200)
		scale := []float32{1, 1, 1, 0.99999988, 0.99999982, 1.25}[r.Intn(6)]
		k := camCase{Kind: "edge", Stage: randStage(r)}
		k.Stage.View, k.Stage.AutoZoom, k.Stage.ZoomActive = 0, false, false
		one := encF(1)
		k.Stage.Ztopscale, k.Stage.Startzoom, k.Stage.Zoomin, k.Stage.Zoomout = one, one, one, one
		xmin, xmax := x-145, x+145
		k.Xmin, k.Xmax = encF(xmin), encF(xmax)
		k.Cam = [7]string{encF(x - 160/scale), encF(float32(r.Intn(60)-30) - 200), encF(scale), encF(0), encF(0), "0",
			encF(0)}
		k.Chars = []camChar{randEdgeChar(r, xmin, xmax)}
		emit(k)
		n++
	}
	// A HitDef's box check (step 1c.1): the attacker's Clsn1 against the getter's Clsn2, 4,000 random (either facing,
	// [Size] scales of 1, 0.5, 2 and -1, localcoord 320 or 640, draw offsets, none to three boxes each, a character
	// with no animation now and then), then 2,000 aimed so that a box edge of one lies exactly on one of the other's
	clsnHit, clsnTouch := 0, 0
	for i := 0; i < 6000; i++ {
		chars := randPushChars(r, 2)
		aimed := i >= 4000
		for j := range chars {
			p := chars[j].Push
			p.Disabled, chars[j].Standby, p.NoAnim = false, false, !aimed && r.Intn(30) == 0
			chars[j].Localscl = encF(320 / float32(p.Localcoord))
		}
		a := chars[0].Push
		a.Clsn1 = nil
		for j := r.Intn(5) - 1; j > 0; j-- {
			l := float32(r.Intn(60) - 20)
			t := float32(-r.Intn(90))
			a.Clsn1 = append(a.Clsn1, [4]string{encF(l), encF(t), encF(l + float32(1+r.Intn(60))), encF(t + float32(1+r.Intn(60)))})
		}
		if aimed {
			// one Clsn1 box and one Clsn2 box, scale 1 or 2, localcoord 320 or 640, whole positions; the getter placed
			// so that its box's near edge is the attacker's far edge, or one pixel either side
			g := chars[1].Push
			for _, p := range []*pushProps{a, g} {
				p.Xscale, p.Yscale = encF([]float32{1, 1, 2}[r.Intn(3)]), encF(1)
				p.DrawOffset, p.Offset = [2]string{encF(0), encF(0)}, [2]string{encF(0), encF(0)}
			}
			a.Clsn1 = [][4]string{{encF(5), encF(-70), encF(45), encF(-30)}}
			g.Clsn2 = [][4]string{{encF(-15), encF(-80), encF(15), encF(0)}}
			af, gf := []float32{1, -1}[r.Intn(2)], []float32{1, -1}[r.Intn(2)]
			chars[0].Facing, chars[1].Facing = encF(af), encF(gf)
			ax := float32(r.Intn(200) - 100)
			chars[0].Pos = [3]string{encF(ax), encF(0), encF(0)}
			chars[1].Pos[1], chars[1].Pos[2] = encF(0), encF(0)
			als, gls := 320/float32(a.Localcoord), 320/float32(g.Localcoord)
			asc, gsc := f32(a.Xscale)*als, f32(g.Xscale)*gls
			// world x of the attacker's far edge, and the getter's near half-width (its box is symmetric)
			far := ax*als + af*45*asc
			half := 15 * gsc
			gx := (far + af*half + af*float32(r.Intn(3)-1)) / gls
			chars[1].Pos[0] = encF(gx)
		}
		k := camCase{Kind: "clsn", Stage: randStage(r), Chars: chars}
		res := emit(k)
		if res == "1" {
			clsnHit++
			if aimed {
				clsnTouch++
			}
		}
		n++
	}
	fmt.Printf("clsn: %d of 6000 cases connect, %d of them among the 2000 aimed at a shared edge\n", clsnHit, clsnTouch)
	// Hit detection (step 1c.1): 12,000 cases of two players whose boxes mostly meet, every input detection reads drawn
	// so that each arm of each check is taken often; the counts by arm are of the inputs (what the case gives the check),
	// printed so a branch no case reaches shows
	var arms = map[string]int{}
	hitReached := 0
	rg := rand.New(rand.NewSource(20261223)) // the guard's later additions, drawn apart so the cases stay as they were
	rb := rand.New(rand.NewSource(20261225)) // and the binds'
	ro := rand.New(rand.NewSource(20261236)) // and the HitOverride slots
	rr := rand.New(rand.NewSource(20261238)) // and the ReversalDefs': cases of their own, after the others
	reversals := map[string]int{}
	for i := 0; i < 23000; i++ {
		aimed := i >= 12000 // both attack, every gate of the getter open: the trades, priorities and throws
		r, arms := r, arms
		if i >= 15000 {
			r, arms, aimed = rr, reversals, i%2 == 0
		}
		chars := randPushChars(r, 2)
		x := float32(r.Intn(200) - 100)
		for j := range chars {
			p := chars[j].Push
			p.Disabled, chars[j].Standby, p.NoAnim = false, r.Intn(40) == 0, false
			p.Xscale, p.Yscale = encF(1), encF(1)
			p.Localcoord = 320
			chars[j].Localscl = encF(1)
			chars[j].Pos = [3]string{encF(x + float32(j)*float32(20+r.Intn(60))), encF(0), encF(0)}
			chars[j].Facing = encF([]float32{1, -1}[j])
			if r.Intn(5) == 0 {
				chars[j].Facing = encF([]float32{1, -1}[r.Intn(2)])
			}
			p.Clsn1 = [][4]string{{encF(0), encF(-70), encF(float32(30 + r.Intn(60))), encF(-20)}}
			p.Clsn2 = [][4]string{{encF(-20), encF(-80), encF(20), encF(0)}}
			if r.Intn(12) == 0 {
				p.Clsn1 = nil
			}
			chars[j].Hit = randHitProps(r, j, arms, aimed)
			chars[j].Hit.Res = randHitRes(r, arms)
			chars[j].BindTo = -1
			chars[j].Hit.Atktmp = int8(Btoi(p.MoveType != "I")) // Char.update's atktmp (char.go 12411), no ReversalDef
			if r.Intn(15) == 0 {
				chars[j].Hit.Atktmp = -1 // a trade decided it on the tick before
			}
			if aimed {
				p.MoveType, chars[j].Hit.Atktmp, chars[j].Standby = "A", 1, false
				if r.Intn(2) == 0 { // against a guard of any state type
					chars[j].Hit.Res.Guarding, chars[j].Hit.Res.Guardflag = true, 7
				}
				p.Clsn1 = [][4]string{{encF(0), encF(-70), encF(90), encF(-20)}}
			}
		}
		// a getter in the air or lying down, a fall and a y velocity are ported (step 1c.2): no longer stops
		out := ""
		if r.Intn(4) == 0 {
			out = []string{"score", "", "p1stateno", ""}[r.Intn(4)]
		}
		arms["out="+out]++
		if r.Intn(10) == 0 { // P1's mindist exactly at P2 (the comparison's edge)
			chars[0].Hit.Res.Mindist = encF(f32(chars[1].Pos[0]) - f32(chars[0].Pos[0]))
			arms["mindist=at P2"]++
		}
		for j := range chars {
			setHitOut(&chars[j], out, j)
		}
		if out == "p1stateno" { // ported (step 1c.5): the attacker goes on to a state of its own
			chars[0].Hit.Res.Out, chars[1].Hit.Res.Out = "", ""
		}
		// a guard the getter would not survive (guard damage 40 against life 20), so the hit lands with the guard's kill
		// flag (char.go 10871-10879); the hit's own damage of 1 kills no one
		if r.Intn(8) == 0 {
			for j := range chars {
				x := &chars[j].Hit.Res
				x.Life, x.Damage, x.Guarding, x.Guardflag = 20, 1, true, 7
				if x.More.Ints == nil {
					x.More.Ints = map[string]int32{}
				}
				x.More.Ints["guarddamage"] = 40
			}
			arms["guard KO"]++
		}
		// a fall flag a hit before left, on a getter whose attacker's forcenofall clears it
		for j := range chars {
			if len(chars) == 2 && chars[1-j].Hit.Res.More.Bools["forcenofall"] && r.Intn(2) == 0 {
				chars[j].Hit.Res.GhvFallflag = true
				arms["fallflag before, forcenofall"]++
			}
		}
		if len(chars) == 2 { // a snap with a time, and a getter the attacker, or the getter, holds already
			for j := range chars {
				randBind(rb, &chars[j], 1-j, arms)
			}
		}
		// the two sounds' prefixes, told apart by their length (playSound's record); a fall flag a hit before left, on a
		// getter that may guard, which a guarded hit clears (char.go 11104)
		for j := range chars {
			ffx := []string{"f", "", "own"}
			chars[j].Hit.Res.SoundFfx = [2]string{ffx[rg.Intn(3)], ffx[rg.Intn(3)]}
			if chars[j].Hit.Res.Guarding && rg.Intn(3) == 0 {
				chars[j].Hit.Res.GhvFallflag = true
				arms["fallflag before, guarding"]++
			}
		}
		// a second hit on one tick that may not kill: the damage held is under the life and the two together reach it, so
		// 1 of life is left (char.go 11423), whether the second is guarded or not
		if rg.Intn(12) == 0 {
			for j := range chars {
				x := &chars[j].Hit.Res
				x.GetHit, x.Changing, x.GhvDamage, x.Life, x.Ko = true, false, 15, 20, false
				x.Damage, x.Kill = 10, false
				if x.More.Ints == nil {
					x.More.Ints = map[string]int32{}
				}
				if x.More.Bools == nil {
					x.More.Bools = map[string]bool{}
				}
				x.More.Ints["guarddamage"], x.More.Bools["guard_kill"] = 10, false
			}
			arms["a second hit, kill=0"]++
		}
		for j := range chars {
			randOver(ro, &chars[j].Hit.Res, []int32{0, 300}, arms)
		}
		if i >= 15000 {
			randReversal(r, chars, aimed, arms)
		}
		k := camCase{Kind: "hit", Stage: randStage(r), Chars: chars}
		k.Stage.View, k.Stage.AutoZoom, k.Stage.ZoomActive = 0, false, false // a stage the fighting view runs on, no zoom
		one := encF(1)
		k.Stage.Ztopscale, k.Stage.Startzoom, k.Stage.Zoomin, k.Stage.Zoomout = one, one, one, one
		res := emit(k)
		if i >= 15000 {
			for j, s := range strings.Split(res, " | ") {
				if strings.Contains(s, "mc 2 -1 ") {
					arms["reversed"]++
					if chars[j-1].Hit.Res.RevAttr > 0 {
						arms["reversed, a ReversalDef itself"]++
					}
				}
			}
		} else if strings.Contains(res, "mc 0 -1 ") || strings.Contains(res, "mc 1 -1 ") {
			hitReached++
		}
		if strings.Contains(res, "mc 1 -1 ") {
			arms["a guarded hit"]++
		}
		if slotTook.MatchString(res) {
			arms["a hit a slot took"]++
		}
		n++
	}
	keys := sortedKeys(arms)
	fmt.Printf("hit: %d of 15000 cases land a hit (3000 aimed at two attacks); inputs by arm:", hitReached)
	for _, key := range keys {
		fmt.Printf(" %s %d;", key, arms[key])
	}
	fmt.Println()
	fmt.Print("reversals, 8000 cases, inputs and results by arm:")
	printArms(reversals)
	fmt.Println()
	fmt.Printf("push, aimed: %d of 4000 cases push; of those, %d with the first two weights unequal, %d with a y gap "+
		"about the height (that player pushed), %d with the player at its limit pushed, %d with three or four players\n",
		tally[0], tally[1], tally[2], tally[3], tally[4])
	n += genKo(r, emit)
	done()
	fmt.Printf("%d camera cases\n", n)
}

// randHitProps draws a player's hit detection inputs (hitProps), and counts each input's arm in arms.
func randHitProps(r *rand.Rand, j int, arms map[string]int, aimed bool) *hitProps {
	h := &hitProps{Teamside: 1 + j, Affectteam: []int32{1, 1, 1, 1, -1, 0}[r.Intn(6)]}
	pick := func(name string, opts ...string) string {
		o := opts[r.Intn(len(opts))]
		arms[name+"="+o]++
		return o
	}
	if aimed || (j == 0 && r.Intn(5) != 0) || (j == 1 && r.Intn(2) == 0) { // mostly the first attacks; the second half the time
		h.Attr = []int32{1, 2, 4}[r.Intn(3)] | []int32{64, 512, 4096, 128, 1024, 8192}[r.Intn(6)]
		h.Atktmp = 1
	}
	arms[fmt.Sprintf("attacks P%d=%t", j+1, h.Attr != 0)]++
	if r.Intn(10) == 0 {
		h.Atktmp = int8([]int{0, -1}[r.Intn(2)])
	}
	flags := []struct {
		name string
		bit  int32
	}{{"H", 1}, {"L", 2}, {"A", 4}, {"D", 8}, {"F", 16}, {"-", 64}, {"+", 128}}
	for _, f := range flags {
		on := r.Intn(4) != 0
		if f.bit >= 64 {
			on = r.Intn(6) == 0
		}
		if on {
			h.Hitflag |= f.bit
		}
		arms[fmt.Sprintf("hitflag %s=%t", f.name, on)]++
	}
	h.Hitonce = int32([]int{0, 0, 1, -1}[r.Intn(4)])
	throw := h.Attr&(128|1024|8192) != 0 && r.Intn(2) == 0 // a throw as finalizeParams leaves it: hitonce 1, unhittable
	if throw {
		h.Hitonce = 1
	}
	arms[fmt.Sprintf("throw=%t", throw)]++
	arms[fmt.Sprintf("hitonce=%d", h.Hitonce)]++
	h.Priority = []int32{3, 4, 4, 4, 5, 1, 7}[r.Intn(7)]
	h.Prioritytype = r.Intn(3)
	arms[fmt.Sprintf("prioritytype=%d", h.Prioritytype)]++
	h.Chainid = -1
	if r.Intn(4) == 0 {
		h.Chainid = int32(r.Intn(4))
	}
	arms[fmt.Sprintf("chainid set=%t", h.Chainid >= 0)]++
	h.Nochainid = [8]int32{-1, -1, -1, -1, -1, -1, -1, -1}
	if r.Intn(4) == 0 {
		h.Nochainid[r.Intn(2)] = int32(r.Intn(4))
		arms["nochainid set=true"]++
	} else {
		arms["nochainid set=false"]++
	}
	h.Unhittabletime = [2]int32{-1, -1}
	if throw || r.Intn(10) == 0 {
		h.Unhittabletime = [2]int32{3, 3}
	}
	if r.Intn(8) == 0 {
		h.Unhittabletime[0] = 0 // the attacker's own unhittable time cleared by its hit
	}
	h.GuardDistX = [2]string{encF([]float32{0, 60, 160}[r.Intn(3)]), encF([]float32{0, 0, 20}[r.Intn(3)])}
	h.GuardDistY = [2]string{encF(0), encF(0)}
	h.Hittmp = int8(r.Intn(3))
	h.Juggle = int32(r.Intn(6))
	h.Airjuggle = []int32{15, 2}[r.Intn(2)]
	h.Ikemen = r.Intn(6) == 0
	arms[fmt.Sprintf("ikemen=%t", h.Ikemen)]++
	h.UnhittableTime = []int32{0, 0, 0, 0, 0, 0, 1, 2}[r.Intn(8)]
	arms[fmt.Sprintf("unhittable=%d", h.UnhittableTime)]++
	h.StateType = pick("statetype", "S", "S", "C", "A", "L")
	h.StateNo = []int32{0, 0, 0, 130, 150, 5000}[r.Intn(6)]
	for s := r.Intn(4) - 1; s > 0; s-- {
		slot := hitBySlot{Flag: []int32{1, 2, 4, 7}[r.Intn(4)] | []int32{64, 512, 4096, 128, 0x3fc0}[r.Intn(5)],
			Time: int32(1 + r.Intn(3)), Not: r.Intn(2) == 0, Stack: r.Intn(5) == 0}
		h.Hitby = append(h.Hitby, slot)
		arms[fmt.Sprintf("hitby not=%t", slot.Not)]++
	}
	other := int32(57 - j)
	if r.Intn(8) == 0 {
		h.HitdefTargets = []int32{other}
		arms["hitdeftarget=true"]++
	}
	if r.Intn(6) == 0 {
		h.Targets = []int32{other}
		arms["target=true"]++
	}
	if aimed { // the getter's gates open: every hitflag but - and +, no chain, no HitBy slot, unhittable never
		h.Hitflag, h.Chainid, h.Hitby, h.UnhittableTime, h.Hittmp, h.StateType = 31, -1, nil, 0, 0, "S"
		h.Priority = []int32{4, 4, 5, 3}[r.Intn(4)]
		h.Prioritytype = []int{0, 0, 1, 2}[r.Intn(4)]
		h.Affectteam, h.HitdefTargets = 1, nil
		if h.Hitonce < 0 {
			h.Hitonce = 0
		}
	}
	h.GhvHitid = int32(r.Intn(5) - 1)
	h.GhvPlayerid = []int32{-1, other, int32(56 + j)}[r.Intn(3)]
	if r.Intn(3) == 0 {
		h.GhvTargetedBy = [][2]int32{{other, int32(r.Intn(16))}}
	}
	if r.Intn(4) == 0 {
		h.GhvShake = int32(1 + r.Intn(3))
	}
	return h
}

// randHitRes draws what the hit's result reads (hitResProps), inside the ported domain, and counts each arm
func randHitRes(r *rand.Rand, arms map[string]int) hitResProps {
	pick := func(name string, opts ...int32) int32 {
		o := opts[r.Intn(len(opts))]
		arms[fmt.Sprintf("%s=%d", name, o)]++
		return o
	}
	x := hitResProps{GroundType: pick("groundtype", 1, 1, 1, 2, 2, 0), Animtype: pick("animtype", 0, 1, 2, 3, 4, 5),
		Damage: pick("damage", 0, 1, 10, 50, 120), Hittime: pick("hittime", 0, 10, 14, -1),
		Slidetime: int32(r.Intn(12)), Pausetime: [2]int32{int32(r.Intn(13)), int32(r.Intn(13))},
		Hitsound:       [][2]int32{{-1, 0}, {0, 0}, {5, 3}}[r.Intn(3)],
		GroundVelocity: [2]string{encF([]float32{-3, -5, 0, 2.5}[r.Intn(4)]), encF([]float32{0, 0, -4, -6, 3}[r.Intn(5)])},
		P1facing:       pick("p1facing", 0, 0, 0, -1, 1), P2facing: pick("p2facing", 0, 0, 1, -1),
		P1getp2facing: pick("p1getp2facing", 0, 0, 0, 1, -1), Forcestand: pick("forcestand", 0, 0, 1),
		Forcecrouch: pick("forcecrouch", 0, 0, 1), Numhits: pick("numhits", 1, 1, 2), Sparkno: pick("sparkno", -1, -1, 0, 2),
		Id: pick("id", 0, 0, 9), Getpower: []int32{0, 35, -5}[r.Intn(3)], Givepower: []int32{0, 30, 7}[r.Intn(3)],
		P1sprpriority: []int32{IErr, 2}[r.Intn(2)], P2sprpriority: []int32{0, -1}[r.Intn(2)],
		Guardflag: []int32{0, 1, 2, 7}[r.Intn(4)], P1stateno: -1, Unhittable1: pick("unhittable1", -1, -1, 0, 5),
		Cornerpush: encF([]float32{0, -7.5, 3}[r.Intn(3)]), Mindist: encF(float32(math.NaN())),
		Kill: r.Intn(4) != 0, Life: pick("life", 1000, 1000, 60, 60, 0), Defence: pick("defence", 100, 100, 150, 50),
		Attack: pick("attack", 100, 100, 80, 130, 30), Mugen10: r.Intn(3) != 0, Changing: r.Intn(10) == 0,
		GetHit: r.Intn(10) == 0, GhvHitcount: int32(r.Intn(3)), More: randHitMore(r, arms),
		SparkOwn: r.Intn(2) == 0, GroundFall: r.Intn(4) == 0} // a fall and a y velocity, ported in step 1c.2, drawn as any other value
	for i, o := range [7][]float32{{0.66, 0.66, 1, 0.3}, {-2.5, -2.5, 0, 1.7}, {-2, -2, 0, 3}, {-6, -6, -3, 1}, {-2.5, -2.5, 0.7},
		{-2, -2, 1.5}, {-3, -3, -7}} { // the defaults, and values of a character's own
		x.KoVel[i] = encF(o[r.Intn(len(o))])
	}
	if x.Life == 0 && r.Intn(4) != 0 || r.Intn(20) == 0 {
		x.Ko = true
		arms["KO'd before"]++
	}
	if r.Intn(8) == 0 {
		x.GhvDamage = []int32{20, 60, 1000}[r.Intn(3)] // held damage: 1000 alone reaches a life
	}
	if r.Intn(5) == 0 {
		x.Mindist = encF([]float32{20, -10}[r.Intn(2)])
		arms["mindist=set"]++
	}
	x.Guarding, x.Unguardable = r.Intn(2) == 0, r.Intn(8) == 0
	x.GhvGuarded = r.Intn(3) == 0 // the hit before was guarded: on this tick (GetHit) or an earlier one
	if !x.Kill {
		arms["kill=false"]++
	}
	return x
}

// randBind draws what a hit reads and writes of a bind: the attacker's snap time and its snap on each axis, and whether the
// character is held by the other already, on which axes and for how long
func randBind(r *rand.Rand, cc *camChar, other int, arms map[string]int) {
	x := &cc.Hit.Res
	if r.Intn(3) == 0 {
		x.Snaptime = []int32{1, 5, -1, -7}[r.Intn(4)]
		arms["snaptime"]++
	}
	if r.Intn(3) == 0 {
		x.Mindist = encF([]float32{20, -10, 35.5}[r.Intn(3)])
		if x.More.Floats == nil {
			x.More.Floats = map[string]string{}
		}
		x.More.Floats["maxdist0"] = x.Mindist
		if y := encF([]float32{-12.25, 0, 30}[r.Intn(3)]); r.Intn(2) == 0 {
			x.More.Floats["mindist1"], x.More.Floats["maxdist1"] = y, y
		}
	}
	if r.Intn(4) == 0 {
		cc.BindTo, cc.BindTime = other, []int32{0, 1, 4, -1}[r.Intn(4)]
		if r.Intn(4) == 0 {
			cc.BindTo = 2 // by a third character, which the case does not hold
		}
		for i := range cc.BindPos {
			cc.BindPos[i], cc.BindAdd[i] = encF(float32(r.Intn(121)-60)*0.35), encF(float32(r.Intn(3)-1)*4.1)
			if r.Intn(3) == 0 {
				cc.BindPos[i] = noPlace[i]
			}
		}
		arms["held before"]++
	}
}

// randReversal gives one of the two, or both, a ReversalDef: alone or with a HitDef's attr, of every attribute or of some; and draws
// what it reads of the two: the one reversed marked so already, its type None in the air, the y of the spark, a target of the HitDef. One that
// is aimed mostly takes every attribute, with nothing before it in the way. A HitDef may be spent, and one of the two at another scale
func randReversal(r *rand.Rand, chars []camChar, aimed bool, arms map[string]int) {
	who := []int{1, 1, 2, 2, 3}[r.Intn(5)]
	for j := range chars {
		h := chars[j].Hit
		x := &h.Res
		if x.More.Ints == nil {
			x.More.Ints = map[string]int32{}
		}
		if x.More.Floats == nil {
			x.More.Floats = map[string]string{}
		}
		x.More.Floats["sparkxy1"] = encF([]float32{0, -12.5, 7}[r.Intn(3)])
		x.FallTime = int32(r.Intn(3)) * 4
		if r.Intn(4) == 0 {
			x.More.Ints["air_type"] = 0
			arms["air type None"]++
		}
		if r.Intn(6) == 0 {
			h.Hittmp = -1
			arms["hittmp -1"]++
		}
		if r.Intn(10) == 0 { // reversed by the other before, or having hit it
			h.HitdefTargets = []int32{int32(57 - j)}
			arms["a target of its HitDef"]++
		}
		if r.Intn(8) == 0 { // the two at two local scales
			chars[j].Push.Localcoord, chars[j].Localscl = 640, encF(0.5)
			arms["at 640"]++
		}
		if who&(1<<j) == 0 {
			if h.Attr == 0 && r.Intn(4) != 0 { // the other mostly attacks
				h.Attr, h.Atktmp = []int32{1, 2, 4}[r.Intn(3)]|[]int32{64, 512, 4096, 128}[r.Intn(4)], 1
			}
			continue
		}
		x.RevAttr = []int32{7, 7, 7, 1, 2, 6}[r.Intn(6)] | []int32{0x3fc0, 0x3fc0, 64, 576, 4096}[r.Intn(5)]
		if r.Intn(20) == 0 {
			x.RevAttr = IErr // one that is spent
		}
		if aimed && r.Intn(4) != 0 {
			x.RevAttr, x.Changing, h.HitdefTargets, h.Atktmp = 7|0x3fc0, false, nil, 1
			chars[1-j].Hit.Res.Changing, chars[1-j].Hit.HitdefTargets = false, nil
		}
		if r.Intn(4) != 0 {
			h.Attr = 0
		} else {
			arms["with a HitDef's attr"]++
		}
		if h.Atktmp == 0 && r.Intn(8) != 0 { // Char.update's: a ReversalDef is active in any move type
			h.Atktmp = 1
		}
		if r.Intn(6) == 0 {
			x.P1stateno = 300
		}
	}
	for j := range chars {
		if h := chars[j].Hit; h.Attr > 0 && r.Intn(8) == 0 { // a HitDef that is spent keeps its attribute under the sign (updateStateType)
			h.Attr |= IErr
			arms["a spent HitDef"]++
		}
		if r.Intn(4) == 0 { // an earlier contact, one that was reversed among them, whose HitDef may have no end to its hits now
			chars[j].Hit.Contact = [2]int32{int32(r.Intn(4)), int32(r.Intn(5))}
			if chars[j].Hit.Contact[0] == int32(MC_Reversed) && r.Intn(2) == 0 {
				chars[j].Hit.Hitonce = 0
			}
			arms["an earlier contact"]++
		}
		if r.Intn(4) == 0 { // one its HitDef has met before, who is no longer there
			chars[j].Hit.HitdefTargets = append(append([]int32{}, chars[j].Hit.HitdefTargets...), 90)
		}
	}
	arms[fmt.Sprintf("by %s", []string{"", "P1", "P2", "both"}[who])]++
}

// bindOf: a character's bind, as camera_adapter.gd's _bind writes it
func bindOf(c *Char) string {
	s := fmt.Sprintf(" bind %d %d", c.bindToId, c.bindTime)
	for i := range c.bindPos {
		s += " " + encF(c.bindPos[i]) + "+" + encF(c.bindPosAdd[i])
	}
	return s
}

// setHitOut sets the one parameter outside the ported domain a case may hold (its stop's name), on both characters
func setHitOut(cc *camChar, out string, j int) {
	x := &cc.Hit.Res
	x.Out = out
	switch out {
	case "score":
		x.Score = true
	case "p1stateno":
		x.P1stateno = 300
	}
}

// hitDiag: VG_HITDIAG set, the hit cases are drawn without keeping to one parameter outside the domain, and the
// oracle names every stop IKEMEN GO's code met (a diagnostic of where the two sides' domains end; not a check)
var hitDiag = os.Getenv("VG_HITDIAG") != ""

// hitOutReached: whether the run reached the case's parameter outside the domain, read from what IKEMEN GO's own code
// left
func hitOutReached(out string, chars []*Char) bool {
	names := map[string]string{"score": "a score"}
	for _, n := range vgHitStop {
		if n == names[out] {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]int) []string {
	var keys []string
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func printArms(m map[string]int) {
	for _, key := range sortedKeys(m) {
		fmt.Printf(" %s %d;", key, m[key])
	}
	fmt.Println()
}
