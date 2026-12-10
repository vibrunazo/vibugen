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
)

type CharSpecialFlag uint32

const (
	CSF_posfreeze CharSpecialFlag = 1 << iota
	CSF_screenbound
)

type AssertSpecialFlag uint64

const (
	ASF_runfirst AssertSpecialFlag = 1 << iota
	ASF_runlast
	ASF_nocornerpush
)

type charGlobal struct {
	ikemenver [3]uint16
	movement  struct {
		down struct {
			gethit struct{ offset [2]float32 }
		}
	}
}

// Char: the fields the copied functions read and write.
type Char struct {
	id, helperIndex, helperType int32
	teamside                    int
	ss                          struct {
		moveType           MoveType
		stateType, physics StateType
	}
	mhv struct{ cornerpush_veloff float32 }
	ghv struct {
		playerid, projid, hitshaketime int32
	}
	bindTime                                   int32
	bindPos, bindPosAdd, pos, oldPos, interPos [3]float32
	vel                                        [3]float32
	downHitOffset                              bool
	localcoord, localscl, facing               float32
	scfFlags                                   SystemCharFlag
	csfFlags                                   CharSpecialFlag
	asfFlags                                   AssertSpecialFlag
	nearClears                                 int // enemyNearP2Clear calls
	global                                     charGlobal
}

func (c *Char) scf(f SystemCharFlag) bool    { return c.scfFlags&f != 0 }
func (c *Char) csf(f CharSpecialFlag) bool   { return c.csfFlags&f != 0 }
func (c *Char) asf(f AssertSpecialFlag) bool { return c.asfFlags&f != 0 }
func (c *Char) unsetASF(f AssertSpecialFlag) { c.asfFlags &^= f }
func (c *Char) warn() string                 { return "" }
func (c *Char) enemyNearP2Clear()            { c.nearClears++ }
func (c *Char) gi() *charGlobal              { return &c.global }
func (c *Char) stWgi() *charGlobal           { return &c.global }

func (c *Char) getStandFriction() float32  { panic("outside the cases' domain: physics S") }
func (c *Char) getCrouchFriction() float32 { panic("outside the cases' domain: physics C") }
func (c *Char) gravity()                   { panic("outside the cases' domain: physics A") }
func (c *Char) addX(float32)               { panic("outside the cases' domain: hit off the ground") }
func (c *Char) addY(float32)               { panic("outside the cases' domain: hit off the ground") }
func (c *Char) trackableByCamera() bool    { panic("outside the cases' domain: a corner push") }

type CharList struct {
	runOrder         []*Char
	enemyNearChanged bool
}

func (s *System) appendToConsole(string) {}
