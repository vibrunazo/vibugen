package main

// What the copied Char code (ikemen_char.go) reaches outside itself, as small as it can be, written for vibugen. Each
// stub and why it cannot change an output the harness compares is listed in runtimes/godot/README.md ("Stubs"). The
// ones only a case outside the cases' domain would reach panic, so a case that reaches one is the generator's mistake
// and stops the oracle.

type StateType int32

const (
	ST_S StateType = 1 << iota
	ST_C
	ST_A
	ST_L
	ST_N
	ST_U
	ST_MASK = 1<<iota - 1
)

// IErr: an int parameter not given (common.go)
const IErr = ^IMax

type HitFlag int32

// bytecode.go 61-73
const (
	HF_H HitFlag = 1 << iota
	HF_L
	HF_A
	HF_D
	HF_F
	HF_P
	HF_MNS
	HF_PLS
	HF_M = HF_H | HF_L
)

type MoveType int32

const (
	MT_I MoveType = 1 << (iota + 15)
	MT_H
	MT_A
	MT_U
)

type SystemCharFlag uint32

const (
	SCF_disabled SystemCharFlag = 1 << iota
	SCF_standby
	SCF_over_ko
)

type CharSpecialFlag uint32

const (
	CSF_posfreeze CharSpecialFlag = 1 << iota
	CSF_screenbound
	CSF_destroy
	CSF_movecamera_x
	CSF_movecamera_y
	CSF_stagebound
	CSF_playerpush
	CSF_width
	CSF_widthedge
	CSF_gethit
)

type AssertSpecialFlag uint64

const (
	ASF_runfirst AssertSpecialFlag = 1 << iota
	ASF_runlast
	ASF_nocornerpush
	ASF_noturntarget
	ASF_noautoturn
	ASF_sizepushonly
	ASF_projtypecollision
	ASF_unguardable
	ASF_nofallhitflag
	ASF_nojugglecheck
)

type charGlobal struct {
	data       struct{ airjuggle int32 } // the hit cases set it ([Data]'s airjuggle)
	ikemenver  [3]uint16
	mugenver   [2]uint16
	localcoord [2]int32           // the edge cases set it (screenWidth)
	constants  map[string]float32 // the edge cases set default.legacygamedistancespec
	movement   struct {
		yaccel float32
		stand  struct{ friction float32 }
		crouch struct{ friction float32 }
		down   struct {
			gethit struct{ offset [2]float32 }
		}
	}
}

// Char: the fields the copied functions read and write.
type Char struct {
	id, helperIndex, helperType int32
	teamside                    int
	ss                          struct {
		no                 int32
		moveType           MoveType
		stateType, physics StateType
	}
	animNo   int32
	playerNo int
	size     struct {
		standbox, crouchbox, airbox, downbox [4]float32
		weight                               int32   // the push cases set them ([Size], IKEMEN GO's own keys: 100 and 1
		pushfactor                           float32 // for a MUGEN character)
		draw                                 struct{ offset [2]float32 }
	}
	// sizeWidth and sizeHeight, as actionRun's reset leaves them (the body cases set them as it does)
	sizeWidth, sizeHeight                      [2]float32
	power, powerMax                            int32
	mhv                                        struct{ cornerpush_veloff float32 }
	ghv                                        GetHitVar
	bindTime                                   int32
	bindPos, bindPosAdd, pos, oldPos, interPos [3]float32
	vel                                        [3]float32
	downHitOffset                              bool
	localcoord, localscl, facing               float32
	scfFlags                                   SystemCharFlag
	csfFlags                                   CharSpecialFlag
	asfFlags                                   AssertSpecialFlag
	enemyNearList, p2EnemyList                 []int32
	p2EnemyBackup, bindToId                    int32
	bindFacing                                 float32
	global                                     charGlobal
	edgeWidth                                  [2]float32 // the camera cases set it (Width's edge)
	acttmp                                     int8       // the camera cases set it above 0 or not (hitpause)
	pushed                                     bool       // the camera cases set it (a push on the tick before)
	hitPauseOn                                 bool       // the edge cases set it: actionRun's reset is skipped
	// the push cases set these: the push's priority and team (PlayerPush; IKEMEN GO's own parameters), the depth
	// (z is off), the offset (an IKEMEN GO controller's), the Clsn scale and angle, and the Clsn2 boxes getClsn gives
	pushPriority, pushAffectTeam int32
	sizeDepth, offset, clsnScale [2]float32
	clsnAngle                    float32
	clsn1, clsn2                 [][4]float32
	anim                         *struct{} // not nil: the character has an animation
	isclsnproxy                  bool
	hitdef                       HitDef
	// the hit cases set these: the attack and hit temporaries, the juggle points the attacker's state costs, the
	// unhittable timer, the HitBy slots, the targets, guard distance, and the helper's juggle inheritance (none)
	atktmp, hittmp         int8
	juggle, unhittableTime int32
	hitby                  [8]HitBy
	hitdefTargets, targets []int32
	inguarddist            bool
	inheritJuggle          int32
}

// GetHitVar: the get-hit values the copied code reads (char.go 1028-1110), named as IKEMEN GO names them
type GetHitVar struct {
	playerid, projid, hitshaketime, hitid int32
	standfriction, crouchfriction         float32
	targetedBy                            [][2]int32
}

// dropPlayerId: only addId calls it, which only a helper's juggle inheritance reaches (no helper in the cases)
func (ghv *GetHitVar) dropPlayerId(int32) {
	panic("outside the cases' domain: a helper's juggle inheritance")
}

// HitDef: the fields of IKEMEN GO's HitDef (char.go 549-683) the copied code reads, named as it names them
type HitDef struct {
	attr, reversal_attr, hitflag, guardflag, affectteam              int32
	reversal_guardflag, reversal_guardflag_not, hitonce, priority    int32
	chainid, playerid, p2clsncheck, p2clsnrequire, IgnoreReversalDef int32
	teamside                                                         int
	prioritytype                                                     TradeType
	nochainid                                                        [8]int32
	unhittabletime                                                   [2]int32
	guard_dist_x, guard_dist_y, guard_dist_z, attack_depth           [2]float32
}

// HitBy: char.go 1244-1251
type HitBy struct {
	flag     int32
	time     int32
	not      bool
	playerid int32
	playerno int
	stack    bool
}

type TradeType int32

const (
	TT_Hit TradeType = iota
	TT_Miss
	TT_Dodge
)

// parent and root: only a helper's juggle inheritance reaches them (no helper in the cases)
func (c *Char) parent(bool) *Char { panic("outside the cases' domain: a helper") }
func (c *Char) root(bool) *Char   { panic("outside the cases' domain: a helper") }

func (c *Char) scf(f SystemCharFlag) bool    { return c.scfFlags&f != 0 }
func (c *Char) csf(f CharSpecialFlag) bool   { return c.csfFlags&f != 0 }
func (c *Char) asf(f AssertSpecialFlag) bool { return c.asfFlags&f != 0 }
func (c *Char) unsetASF(f AssertSpecialFlag) { c.asfFlags &^= f }
func (c *Char) warn() string                 { return "" }
func (c *Char) gi() *charGlobal              { return &c.global }
func (c *Char) stWgi() *charGlobal           { return &c.global }
func (c *Char) stOgi() *charGlobal           { return &c.global } // the cases' characters run their own states
func (c *Char) setCSF(f CharSpecialFlag)     { c.csfFlags |= f }
func (c *Char) unsetCSF(f CharSpecialFlag)   { c.csfFlags &^= f }
func (c *Char) hitPause() bool               { return c.hitPauseOn }

func (c *Char) addX(float32) { panic("outside the cases' domain: hit off the ground") }
func (c *Char) addY(float32) { panic("outside the cases' domain: hit off the ground") }

// changeAnim: the cases give the character actions 5 and 6, which autoTurn changes to, so the change only sets the
// number (the runtime's change_anim does the same for an action that exists)
func (c *Char) changeAnim(n int32, _ int, _ int32, _ string) { c.animNo = n }

// getClsn: group 3, the size box, and groups 1 and 2, the boxes the push and clsn cases give (the frame's, which the
// runtime reads from its animation set: the trace tests check that choice), with no ClsnOverride (not ported: never
// set)
func (c *Char) getClsn(group int32) [][4]float32 {
	switch group {
	case 1:
		return c.clsn1
	case 2:
		return c.clsn2
	case 3:
		return [][4]float32{c.sizeToBox()}
	}
	panic("outside the cases' domain: a Clsn group other than 1, 2 or 3")
}

// flattenClsnProxies: no ClsnProxy (Helper's clsnproxy is IKEMEN GO's own), so the character alone
func (c *Char) flattenClsnProxies() []*Char { return []*Char{c} }

func (c *Char) zDepthBound() { panic("outside the cases' domain: z") }

func RectIntersect(x1, y1, w1, h1, x2, y2, w2, h2, cx1, cy1, cx2, cy2, angle1, angle2 float32) bool {
	panic("outside the cases' domain: a Clsn angle (AngleDraw)")
}

func Rad(f float32) float32 { panic("outside the cases' domain: a Clsn angle (AngleDraw)") }

func (c *Char) bodyDistY(*Char, *Char) float32 {
	panic("outside the cases' domain: an IKEMEN GO character")
}

// distZ (char.go 9014-9018), as IKEMEN GO computes it: every case's z is 0, so it is 0
func (c *Char) distZ(opp *Char, oc *Char) float32 {
	cpos := c.pos[2] * c.localscl
	opos := opp.pos[2] * opp.localscl
	return (opos - cpos) / oc.localscl
}
func (c *Char) rdDistZ(*Char, *Char) BytecodeValue { panic("outside the cases' domain: z") }

type CharList struct {
	runOrder         []*Char
	enemyNearChanged bool
	idMap            map[int32]*Char
}

func (s *System) appendToConsole(string) {}

// MaxPlayerNo (system.go 28-32: MaxSimul 4, MaxAttachedChar 4): only the capacity enemyNear gives its list, which
// changes no result.
const MaxPlayerNo = 4*2 + 4
