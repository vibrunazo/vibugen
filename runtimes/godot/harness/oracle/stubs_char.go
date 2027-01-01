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
	ST_SCA  = ST_S | ST_C | ST_A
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
	SCF_ko    // the hit cases set it: a getter KO'd before
	SCF_dizzy // the hit cases: never set (IKEMEN GO's own)
	SCF_guard // the hit cases set it: the getter's guard flag
	SCF_ctrl
	SCF_over_alive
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
	ASF_invisible
	ASF_drawunder
	// the hit's result reads these too: AssertSpecial refuses them all, so never set
	ASF_noko
	ASF_noguardko
	ASF_autoguard
	ASF_nohitdamage
	ASF_noguarddamage
	ASF_noredlifedamage
	ASF_nodizzypointsdamage
	ASF_noguardpointsdamage
	ASF_nokofall
	ASF_nokovelocity
	ASF_nomakedust
	ASF_noscore
	ASF_nofacep2        // a change of state in a character's own code reads it: refused too
	ASF_nofalldefenceup // Char.update reads these two: refused too
	ASF_nofallcount
)

type charGlobal struct {
	data struct { // the hit cases set airjuggle and liedown.time; the sparks' and sounds' defaults go unread
		airjuggle, sparkno, hitsound_channel, guardsound_channel int32
		ko                                                       struct{ echo int32 } // the ko cases set it
		liedown                                                  struct{ time int32 }
		guard                                                    struct{ sparkno int32 }
		fall                                                     struct{ defence_mul float32 } // the pause cases set it
	}
	defenceBase int32    // the pause cases set it ([Data]'s defence)
	attackBase  int32    // the hit cases set it ([Data]'s attack)
	velocity    struct { // the KO's added velocity: the hit cases set it
		air struct {
			gethit struct {
				ko struct {
					add  [2]float32
					ymin float32
				}
			}
		}
		ground struct {
			gethit struct {
				ko struct {
					xmul float32
					add  [2]float32
					ymin float32
				}
			}
		}
	}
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

// HMF: the part of a target that BindToTarget names (char.go 3243-3249).
type HMF int32

const (
	HMF_H HMF = iota
	HMF_M
	HMF_F
)

// Char: the fields the copied functions read and write.
type Char struct {
	id, helperIndex, helperType int32
	teamside                    int
	ss                          stateStateStub
	animNo                      int32
	playerNo                    int
	size                        struct {
		standbox, crouchbox, airbox, downbox [4]float32
		weight                               int32   // the push cases set them ([Size], IKEMEN GO's own keys: 100 and 1
		pushfactor                           float32 // for a MUGEN character)
		draw                                 struct{ offset [2]float32 }
		head, mid                            struct{ pos [2]float32 } // the bind cases set them
		xscale, yscale                       float32                  // the image cases set them
		attack                               struct {
			dist  struct{ width, height, depth [2]float32 }
			depth [2]float32
		}
		proj struct {
			attack struct {
				dist struct{ width, height, depth [2]float32 }
			}
			doscale int32
		}
	}
	// sizeWidth and sizeHeight, as actionRun's reset leaves them (the body cases set them as it does)
	sizeWidth, sizeHeight                      [2]float32
	power, powerMax                            int32
	mhv                                        MoveHitVar
	ghv                                        GetHitVar
	bindTime                                   int32
	bindPos, bindPosAdd, pos, oldPos, interPos [3]float32
	vel                                        [3]float32
	downHitOffset                              bool
	localcoord, localscl, facing               float32
	systemFlag                                 SystemCharFlag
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
	// the projectile cases set these
	clsnBaseScale [2]float32
	curFrame      *AnimFrame // not nil: the character shows a frame
	ownProjectile bool       // a helper's: IKEMEN GO's own parameter
	pctype        ProjContact
	pctime, pcid  int32
	clsnAngle     float32
	clsn1, clsn2  [][4]float32
	anim          *Animation // not nil: the character has an animation
	isclsnproxy   bool
	hitdef        HitDef
	// the hit cases set these: the attack and hit temporaries, the juggle points the attacker's state costs, the
	// unhittable timer, the HitBy slots, the targets, guard distance, and the helper's juggle inheritance (none)
	atktmp, hittmp         int8
	juggle, unhittableTime int32
	hitby                  [8]HitBy
	hitdefTargets, targets []int32
	inguarddist            bool
	inheritJuggle          int32
	// the hit's result reads and writes these (ikemen_hitresult.go): the hit cases set life, finalDefense, the
	// attack multipliers and the version; the rest start as a new character's
	life, mctime, hitPauseTime, sprPriority, fallTime, uniqHitCount, receivedHits int32
	superMovetime, pauseMovetime                                                  int32
	// the pause cases set these
	hitCount, guardCount, ignoreDarkenTime, prevSuperMovetime, prevPauseMovetime int32
	superDefenseMul, superDefenseMulBuffer, fallDefenseMul                       float32
	cmd                                                                          *struct{} // not nil: it has commands, as a player has
	children                                                                     []int32   // none: no helper in the cases
	platformPosY, groundAngle                                                    float32   // written, never compared
	hoverIdx                                                                     int
	stchtmp, hoverKeepState, hitdefContact, prevfallflag, kovelocity, counterHit bool
	mctype                                                                       MoveContact
	hover                                                                        [8]HitOverride
	hitdefTargetsBuffer                                                          []int32
	attackMul                                                                    [4]float32
	finalDefense                                                                 float64
	customDefense                                                                float32
	defenseMulDelay                                                              bool
	receivedDmg                                                                  int32
	palfx                                                                        *PalFX
	p1facing                                                                     float32
	vgSounds                                                                     string
	makeDustSpacing                                                              int
	layerNo                                                                      int32 // 0: IKEMEN GO's own parameter
	// the ko cases set these
	lifeMax, redLife, koEchoTimer int32
	pauseBool, ownpal, immortal   bool
	minus                         int8
	zScale                        float32
	// the image cases set these, but for trans, alpha and angleDrawScale: Trans and AngleDraw are not ported
	aimg           *AfterImage
	animBackup     *Animation
	trans          TransType
	alpha          [2]int32
	angleDrawScale [2]float32
	// a change of state reads or writes these (ikemen_state.go), with the ghv's fields and the units above
	name                                 string
	edgeDepth                            [2]float32
	hitStateChangeIdx, currentSctrlIndex int32
	vgCtrl                               bool
}

// StateState: the fields the copied code reads (char.go 3175-3195), with changeStateType and changeMoveType
type stateStateStub struct {
	no, prevno, time       int32
	moveType, prevMoveType MoveType
	storeMoveType          bool
	stateType, physics     StateType
	sb                     StateBytecode // stubs_state.go
}

func (ss *stateStateStub) changeStateType(t StateType) { ss.stateType = t }
func (ss *stateStateStub) changeMoveType(t MoveType)   { ss.moveType = t }

// HitBy: char.go 1244-1251
type HitBy struct {
	flag     int32
	time     int32
	not      bool
	playerid int32
	playerno int
	stack    bool
}

// parent and root: only a helper's juggle inheritance reaches them (no helper in the cases)
func (c *Char) parent(bool) *Char { panic("outside the cases' domain: a helper") }
func (c *Char) root(bool) *Char   { panic("outside the cases' domain: a helper") }

func (c *Char) scf(f SystemCharFlag) bool    { return c.systemFlag&f != 0 }
func (c *Char) csf(f CharSpecialFlag) bool   { return c.csfFlags&f != 0 }
func (c *Char) asf(f AssertSpecialFlag) bool { return c.asfFlags&f != 0 }
func (c *Char) unsetASF(f AssertSpecialFlag) { c.asfFlags &^= f }
func (c *Char) setASF(f AssertSpecialFlag)   { c.asfFlags |= f }
func (c *Char) warn() string                 { return "" }
func (c *Char) gi() *charGlobal              { return &c.global }
func (c *Char) stOgi() *charGlobal           { return c.stateOwner().gi() } // char.go 3669-3671
func (c *Char) setCSF(f CharSpecialFlag)     { c.csfFlags |= f }
func (c *Char) unsetCSF(f CharSpecialFlag)   { c.csfFlags &^= f }

// stWgi: char.go 3679-3685
func (c *Char) stWgi() *charGlobal {
	if c.minus == 0 {
		return c.stOgi()
	}
	return c.gi()
}

// hitPause: char.go 9281-9283, or as a case of a kind that has no hit pause time sets it
func (c *Char) hitPause() bool { return c.hitPauseOn || sys.vgOwners && c.hitPauseTime > 0 }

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

func (c *Char) xPlatformBound(float32, float32) { panic("outside the cases' domain: a platform") }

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
