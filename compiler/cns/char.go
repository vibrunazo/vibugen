package main

import (
	"fmt"
)

// Flags set by AssertSpecial. They are reset together every frame
type AssertSpecialFlag uint64

const (
	// Mugen flags
	ASF_invisible AssertSpecialFlag = 1 << iota
	ASF_noairguard
	ASF_noautoturn
	ASF_nocrouchguard
	ASF_nojugglecheck
	ASF_noko
	ASF_noshadow
	ASF_nostandguard
	ASF_nowalk
	ASF_unguardable
	// Ikemen flags
	ASF_animatehitpause
	ASF_animfreeze
	ASF_autoguard
	ASF_drawunder
	ASF_noaibuttonjam
	ASF_noaicheat
	ASF_noailevel
	ASF_noairjump
	ASF_nobrake
	ASF_nocombodisplay
	ASF_nocornerpush
	ASF_nocrouch
	ASF_nodizzypointsdamage
	ASF_nofacedisplay
	ASF_nofacep2
	ASF_nofallcount
	ASF_nofalldefenceup
	ASF_nofallhitflag
	ASF_nofastrecoverfromliedown
	ASF_nogetupfromliedown
	ASF_noguardbardisplay
	ASF_noguarddamage
	ASF_noguardko
	ASF_noguardpointsdamage
	ASF_nohardcodedkeys
	ASF_nohitdamage
	ASF_noinput
	ASF_nointroreset
	ASF_nojump
	ASF_nokofall // In Mugen this seems hardcoded into Training mode
	ASF_nokovelocity
	ASF_nolifebaraction
	ASF_nolifebardisplay
	ASF_nomakedust
	ASF_nonamedisplay
	ASF_nopowerbardisplay
	ASF_noredlifedamage
	ASF_noscore
	ASF_nostand
	ASF_nostunbardisplay
	ASF_noturntarget
	ASF_nowinicondisplay
	ASF_postroundinput
	ASF_projtypecollision // TODO: Make this a parameter for normal projectiles as well?
	ASF_runfirst
	ASF_runlast
	ASF_sizepushonly
	ASF_nodestroyself
)

type GlobalSpecialFlag uint32

const (
	// Mugen flags
	GSF_globalnoko GlobalSpecialFlag = 1 << iota
	GSF_globalnoshadow
	GSF_intro
	GSF_nobardisplay
	GSF_nobg
	GSF_nofg
	GSF_nokoslow
	GSF_nokosnd
	GSF_nomusic
	GSF_roundnotover
	GSF_timerfreeze
	// Ikemen flags
	GSF_camerafreeze
	GSF_notimedisplay
	GSF_roundfreeze
	GSF_roundnotskip
	GSF_skipfightdisplay
	GSF_skipkodisplay
	GSF_skiprounddisplay
	GSF_skipwindisplay
)

type PosType int32

const (
	PT_P1 PosType = iota
	PT_P2
	PT_Front
	PT_Back
	PT_Left
	PT_Right
	PT_None
)

type Space int32

const (
	Space_none Space = iota
	Space_stage
	Space_screen
)

type Projection int32

const (
	Projection_Orthographic Projection = iota
	Projection_Perspective
	Projection_Perspective2
)

type Reaction int32

const (
	RA_Light   Reaction = 0
	RA_Medium  Reaction = 1
	RA_Hard    Reaction = 2
	RA_Back    Reaction = 3
	RA_Up      Reaction = 4
	RA_Diagup  Reaction = 5
	RA_Unknown Reaction = -1
)

type HitType int32

const (
	HT_None    HitType = 0
	HT_High    HitType = 1
	HT_Low     HitType = 2
	HT_Trip    HitType = 3
	HT_Unknown HitType = -1
)

type TradeType int32

const (
	TT_Hit TradeType = iota
	TT_Miss
	TT_Dodge
)

/*
type aimgImage struct {
	anim       *Animation
	pos        [2]float32
	scl        [2]float32
	priority   int32
	rot        Rotation
	projection int32
	fLength    float32
}
*/

type CharGlobalInfo struct {
	name                    string
	sff                     *Sff
	snd                     *Snd
	ikemenver               [3]uint16
	mugenver                [2]uint16
	callFuncs               map[string]BytecodeFunction
	hitPauseToggleFlagCount int32
	canMutateStage          bool // Determines if the stage should be included in save states
}

// StateState contains the state variables like stateNo, prevStateNo, time, stateType, moveType, and physics of the current state.
type StateState struct {
	no, prevno int32
	time       int32
	//hitPauseExecutionToggleFlags [MaxPlayerNo][]bool // Flags if an sctrl runs during a hit pause on the current tick.
}

/*
// Resets all hitPauseExecutionToggleFlags to false.
// This ensures that all state controllers are set to execute on the next eligible tick.
func (ss *StateState) clearHitPauseExecutionToggleFlags() {
	for _, v := range ss.hitPauseExecutionToggleFlags {
		for i := range v {
			v[i] = false
		}
	}
}
*/

type HMF int32

const (
	HMF_H HMF = iota
	HMF_M
	HMF_F
)

type CharSystemVar struct {
}

type Char struct {
	name        string
	cmd         []CommandList
	ss          StateState
	controller  int
	playerNo    int // Location in sys.chars[]
	helperIndex int // Location in sys.chars[][]
	id          int32
	helperId    int32
	parentId    int32
	keyctrl     [4]bool
	animNo      int32
	life        int32
	power       int32
	dizzyPoints int32
	guardPoints int32
	redLife     int32
	localcoord  float32 // Char localcoord[0] scaled to game resolution
	localscl    float32 // Ratio between 320 and the localcoord of the current state
	mctime      int32
	targets     []int32
	pos         [3]float32
	vel         [3]float32
	facing      float32
	cnsvar      map[int32]int32
	cnsfvar     map[int32]float32
	CharSystemVar
	mapArray map[string]float32
	preserve bool
	//soundChannels        SoundChannels // Moved to system
}

func (c *Char) warn() string {
	return fmt.Sprintf("%v: WARNING: %v (%v) in state %v: ", sys.tickCount, c.name, c.id, c.ss.no)
}

/*
// We're just appending at the end now so this function became useless
func (c *Char) addChild(ch *Char) {
	for i, chi := range c.children {
		if chi == nil {
			c.children[i] = ch
			return
		}
	}
	c.children = append(c.children, ch)
}
*/

// Only one place used this
/*
func (c *Char) clearHitDef() {
	c.hitdef.reset(c, nil)
}
*/

/*
func (c *Char) validatePlayerNo(pn int, pname, scname string) bool {
	valid := pn >= 0 && pn < len(sys.chars) &&
		len(sys.chars[pn]) > 0 && sys.chars[pn][0] != nil
	if !valid {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Invalid %s for %s: %v", pname, scname, pn+1))
		return false
	}
	return true
}
*/

/*
func (c *Char) getPlayerID(pn int) int32 {
	if pn >= 1 && pn <= len(sys.chars) && len(sys.chars[pn-1]) > 0 {
		return sys.chars[pn-1][0].id
	}
	return 0
}
*/

/*
// Convert size variables to a Clsn-like box
// This box will replace width and height values in some other parts of the code
func (c *Char) updateSizeBox() {
	// Correct left/right and top/bottom
	// Same behavior as Clsn boxes
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2008
	back := -c.sizeWidth[1]
	front := c.sizeWidth[0]
	if back > front {
		back, front = front, back
	}
	top := -c.sizeHeight[0]
	bottom := c.sizeHeight[1]
	if top > bottom { // Negative sign
		top, bottom = bottom, top
	}
	c.sizeBox = [4]float32{back, top, front, bottom}
}
*/

/*
// Returns the size box in the same format as Clsn boxes
func (c *Char) sizeBoxToClsn() [][4]float32 {
	return [][4]float32{c.sizeBox}
}
*/

// Remove player from P2 references if it becomes invalid (standby etc)
// This function was added to selectively update every player's "P2 enemy" list instead of just clearing them,
// But because the lists are already being cleared essentially every frame anyway, the performance gain of doing this is lost
//func (cl *CharList) p2enemyDelete(c *Char) {
//	for _, e := range cl.runOrder {
//		for i, p2cl := range e.p2EnemyList {
//			if p2cl == c {
//				e.p2EnemyList = append(e.p2EnemyList[:i], e.p2EnemyList[i+1:]...)
//				break
//			}
//		}
//	}
//}
