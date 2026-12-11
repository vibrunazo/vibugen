package cns

import (
	"fmt"
	"math"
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

type CharData struct {
	life        int32
	power       int32
	dizzypoints int32
	guardpoints int32
	attack      int32
	defence     int32
	fall        struct {
		defence_up  int32
		defence_mul float32
	}
	liedown struct {
		time int32
	}
	airjuggle int32
	sparkno   int32
	guard     struct {
		sparkno int32
	}
	hitsound_channel   int32
	guardsound_channel int32
	ko                 struct {
		echo int32
	}
	volume            int32
	intpersistindex   int32
	floatpersistindex int32
}

func (cd *CharData) init() {
	*cd = CharData{}
	cd.life = 1000
	cd.power = 3000
	cd.dizzypoints = 1000
	cd.guardpoints = 1000
	cd.attack = 100
	cd.defence = 100
	cd.fall.defence_up = 50
	cd.fall.defence_mul = 1.5
	cd.liedown.time = 60
	cd.airjuggle = 15
	cd.sparkno = 2
	cd.guard.sparkno = 40
	cd.hitsound_channel = -1
	cd.guardsound_channel = -1
	cd.ko.echo = 0
	cd.volume = 256
	cd.intpersistindex = math.MaxInt32
	cd.floatpersistindex = math.MaxInt32
}

type CharSize struct {
	xscale    float32
	yscale    float32
	standbox  [4]float32 // Replaces ground.front, ground.back and height
	crouchbox [4]float32
	airbox    [4]float32 // Replaces air.front and air.back
	downbox   [4]float32
	attack    struct {
		dist struct {
			width  [2]float32
			height [2]float32
			depth  [2]float32
		}
		depth [2]float32
	}
	proj struct {
		attack struct {
			dist struct {
				width  [2]float32
				height [2]float32
				depth  [2]float32
			}
		}
		doscale int32
	}
	head struct {
		pos [2]float32
	}
	mid struct {
		pos [2]float32
	}
	shadowoffset float32
	draw         struct {
		offset [2]float32
	}
	depth      [2]float32 // Called z.width in Mugen 2000.01.01
	weight     int32
	pushfactor float32
}

func (cs *CharSize) init() {
	*cs = CharSize{}
	cs.xscale = 1
	cs.yscale = 1
	cs.standbox = [4]float32{-16, -60, 16, 0}
	cs.crouchbox = [4]float32{-16, -60, 16, 0}
	cs.airbox = [4]float32{-12, -60, 12, 0}
	cs.downbox = [4]float32{-16, -60, 16, 0}
	cs.attack.dist.width = [...]float32{160, 0}
	cs.attack.dist.height = [...]float32{1000, 1000}
	cs.attack.dist.depth = [...]float32{4, 4}
	cs.proj.attack.dist.width = [...]float32{90, 0}
	cs.proj.attack.dist.height = [...]float32{1000, 1000}
	cs.proj.attack.dist.depth = [...]float32{10, 10}
	cs.proj.doscale = 0
	cs.head.pos = [...]float32{-5, -90}
	cs.mid.pos = [...]float32{-5, -60}
	cs.shadowoffset = 0
	cs.draw.offset = [...]float32{0, 0}
	cs.depth = [...]float32{3, 3}
	cs.attack.depth = [...]float32{4, 4}
	cs.weight = 100
	cs.pushfactor = 1
}

type CharVelocity struct {
	walk struct {
		fwd  float32
		back float32
		up   [3]float32
		down [3]float32
	}
	run struct {
		fwd  [2]float32
		back [2]float32
		up   [3]float32
		down [3]float32
	}
	jump struct {
		neu  [2]float32
		back float32
		fwd  float32
		up   [3]float32
		down [3]float32
	}
	runjump struct {
		back [2]float32
		fwd  [2]float32
		up   [3]float32
		down [3]float32
	}
	airjump struct {
		neu  [2]float32
		back float32
		fwd  float32
		up   [3]float32
		down [3]float32
	}
	air struct {
		gethit struct {
			groundrecover [2]float32
			airrecover    struct {
				mul  [2]float32
				add  [2]float32
				back float32
				fwd  float32
				up   float32
				down float32
			}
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

func (cv *CharVelocity) init() {
	*cv = CharVelocity{}
	cv.air.gethit.groundrecover = [...]float32{-0.15, -3.5}
	cv.air.gethit.airrecover.mul = [...]float32{0.5, 0.2}
	cv.air.gethit.airrecover.add = [...]float32{0.0, -4.5}
	cv.air.gethit.airrecover.back = -1.0
	cv.air.gethit.airrecover.fwd = 0.0
	cv.air.gethit.airrecover.up = -2.0
	cv.air.gethit.airrecover.down = 1.5
	cv.air.gethit.ko.add = [...]float32{-2.5, -2}
	cv.air.gethit.ko.ymin = -3
	cv.ground.gethit.ko.xmul = 0.66
	cv.ground.gethit.ko.add = [...]float32{-2.5, -2}
	cv.ground.gethit.ko.ymin = -6
}

type CharMovement struct {
	airjump struct {
		num    int32
		height float32
	}
	yaccel float32
	stand  struct {
		friction           float32
		friction_threshold float32
	}
	crouch struct {
		friction           float32
		friction_threshold float32
	}
	air struct {
		gethit struct {
			groundlevel   float32
			groundrecover struct {
				ground struct {
					threshold float32
				}
				groundlevel float32
			}
			airrecover struct {
				threshold float32
				yaccel    float32
			}
			trip struct {
				groundlevel float32
			}
		}
	}
	down struct {
		bounce struct {
			offset      [2]float32
			yaccel      float32
			groundlevel float32
		}
		gethit struct {
			offset [2]float32
		}
		friction_threshold float32
	}
}

func (cm *CharMovement) init() {
	*cm = CharMovement{}
	cm.yaccel = 0.44
	cm.stand.friction = 0.85
	cm.stand.friction_threshold = 2.0
	cm.crouch.friction = 0.82
	cm.crouch.friction_threshold = 0.0
	cm.air.gethit.groundlevel = 25.0
	cm.air.gethit.groundrecover.ground.threshold = -20.0
	cm.air.gethit.groundrecover.groundlevel = 10.0
	cm.air.gethit.airrecover.threshold = -1.0
	cm.air.gethit.airrecover.yaccel = 0.35
	cm.air.gethit.trip.groundlevel = 15.0
	cm.down.bounce.offset = [...]float32{0, 20}
	cm.down.bounce.yaccel = 0.4
	cm.down.bounce.groundlevel = 12.0
	cm.down.gethit.offset = [...]float32{0, 15}
	cm.down.friction_threshold = 0.05
}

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

type PalInfo struct {
	keyMap     int32
	filename   string
	exists     bool
	selectable bool
}

type CharGlobalInfo struct {
	def                     string
	name                    string
	sff                     *Sff
	palettedata             *Palette
	snd                     *Snd
	palInfo                 map[int]PalInfo
	palno                   int32
	ikemenver               [3]uint16
	mugenver                [2]uint16
	data                    CharData
	velocity                CharVelocity
	movement                CharMovement
	callFuncs               map[string]BytecodeFunction
	hitPauseToggleFlagCount int32
	constants               map[string]float32
	remappedpal             [2]int32
	localcoord              [2]int32
	attackBase              int32
	defenceBase             int32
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
	name           string
	cmd            []CommandList
	ss             StateState
	controller     int
	playerNo       int // Location in sys.chars[]
	helperIndex    int // Location in sys.chars[][]
	id             int32
	helperId       int32
	parentId       int32
	keyctrl        [4]bool
	animNo         int32
	life           int32
	lifeMax        int32
	power          int32
	powerMax       int32
	dizzyPoints    int32
	dizzyPointsMax int32
	guardPoints    int32
	guardPointsMax int32
	redLife        int32
	localcoord     float32 // Char localcoord[0] scaled to game resolution
	localscl       float32 // Ratio between 320 and the localcoord of the current state
	size           CharSize
	mctime         int32
	targets        []int32
	pos            [3]float32
	vel            [3]float32
	facing         float32
	cnsvar         map[int32]int32
	cnsfvar        map[int32]float32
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

// Return Char Global Info normally
func (c *Char) gi() *CharGlobalInfo {
	return &sys.cgi[c.playerNo]
}

// Loads all of the character's palettes. Selectable or not
func (c *Char) loadPalettes() {
	gi := c.gi()
	maxPal := sys.cfg.Config.PaletteMax

	readAct := func(palPtr *PalInfo) ([]uint32, bool) {
		var pl []uint32
		var success bool
		LoadFile(&palPtr.filename, []string{gi.def, "", "data/"}, "", func(file string) error {
			var err error
			pl, err = readActPalette(file)
			if err == nil {
				success = true
			}
			return err
		})
		return pl, success
	}

	if gi.sff.header.Version[0] == 1 {
		// SFFv1 logic
		gi.palettedata.palList.ResetRemap()
		tmp := 0

		// Append ACT palettes instead of overwriting
		for i := 0; i < maxPal; i++ {
			pal := gi.palInfo[i]
			if pl, ok := readAct(&pal); ok {
				targetIdx := len(gi.palettedata.palList.palettes)

				// Allocate space if necessary
				gi.palettedata.palList.SetSource(targetIdx, pl)
				gi.palettedata.palList.PalTable[[2]uint16{1, uint16(i + 1)}] = targetIdx
				gi.palettedata.palList.numcols[[2]uint16{1, uint16(i + 1)}] = 256 // ACT files are always 256 colors

				// Redirect index 0 without destroying the unique SFFv1 palette at physical index 0
				if tmp == 0 && i > 0 {
					gi.palettedata.palList.Remap(0, targetIdx)
				}
				pal.exists = true

				gi.palettedata.palList.PalTex[targetIdx] = NewTextureFromPalette(pl)
				tmp = i + 1
			} else {
				// If the ACT file doesn't exist, mark it as invalid
				pal.exists = false
				// Clean up the PalTable mapping so the engine doesn't try to use a ghost palette
				if i > 0 {
					delete(gi.palettedata.palList.PalTable, [...]uint16{1, uint16(i + 1)})
				}
			}
			gi.palInfo[i] = pal
		}

		if tmp > 0 {
			// Ensure [1, 1] exists so RemapPal can use the SFFv1 base palette as source.
			if _, ok := gi.palettedata.palList.PalTable[[...]uint16{1, 1}]; !ok {
				gi.palettedata.palList.PalTable[[...]uint16{1, 1}] = 0
			}
		} else {
			// If no ACT files were successfully loaded, remove the default [1, 1] mapping.
			delete(gi.palettedata.palList.PalTable, [...]uint16{1, 1})
		}
	} else {
		// SFFv2 logic
		numPals := int(gi.sff.header.NumberOfPalettes)

		// Ensure textures are ready for all internal SFFv2 palettes
		for i := 0; i < numPals; i++ {
			if pData := gi.sff.palList.Get(i); pData != nil {
				// SetSource ensures allocation exists
				gi.palettedata.palList.SetSource(i, pData)
				gi.palettedata.palList.PalTex[i] = NewTextureFromPalette(pData)
			}
		}

		// Copy duplicate palette mappings from the SFFv2.
		plist := &gi.palettedata.palList
		plist.duplicatePals = make(map[int][]int)

		for physical, duplicates := range gi.sff.palList.duplicatePals {
			plist.duplicatePals[physical] = append([]int(nil), duplicates...)
		}

		// Overwrite SFF palettes with ACT palettes
		for i := 0; i < maxPal; i++ {
			pal := gi.palInfo[i]
			pIdx, existsInSff := gi.palettedata.palList.PalTable[[...]uint16{1, uint16(i + 1)}]

			if pl, ok := readAct(&pal); ok {
				// Determine index where ACT file should go
				var targetIdx int
				if existsInSff && pIdx >= 0 {
					// Overwrite existing SFFv2 slot with ACT data
					targetIdx = pIdx
				} else {
					// Add a new slot
					targetIdx = len(gi.palettedata.palList.palettes)
				}

				// Assign the new palette
				gi.palettedata.palList.SetSource(targetIdx, pl)
				gi.palettedata.palList.PalTex[targetIdx] = NewTextureFromPalette(pl)
				gi.palettedata.palList.PalTable[[2]uint16{1, uint16(i + 1)}] = targetIdx
				gi.palettedata.palList.numcols[[2]uint16{1, uint16(i + 1)}] = 256 // ACT files are always 256 colors

				pal.exists = true
			} else {
				// If no external ACT file is found, fallback to whether the palette natively exists inside the SFF
				pal.exists = existsInSff
			}
			gi.palInfo[i] = pal
		}
	}

	// Resets selectable
	for k, pal := range gi.palInfo {
		pal.selectable = false
		gi.palInfo[k] = pal
	}

	// Fill selectable based on keymap
	for i := 0; i < maxPal; i++ {
		pal := gi.palInfo[i]
		startj := int(pal.keyMap)
		if p, ok := gi.palInfo[startj]; !ok || !p.exists {
			continue
		}
		j := startj
		for {
			if p, ok := gi.palInfo[j]; ok && p.exists {
				p.selectable = true
				gi.palInfo[j] = p
				break
			}
			j++
			if j >= maxPal {
				j = 0
			}
			if j == startj {
				break
			}
		}
	}

	// Validate palno
	palIdx := gi.palno - 1
	if palIdx < 0 {
		palIdx = 0
	}

	// If the requested palette doesn't exist, roll over to the first available one
	if p, ok := gi.palInfo[int(palIdx)]; !ok || !p.exists {
		found := false
		for i := 0; i < maxPal; i++ {
			if p, ok := gi.palInfo[i]; ok && p.exists {
				gi.palno = int32(i + 1)
				found = true
				break
			}
		}
		// If no palettes are valid, force a fallback to palette 1
		if !found {
			gi.palno = 1
			gi.palInfo[0] = PalInfo{exists: true, selectable: true}
		}
	}

	// Update RemapPal to selected palette
	// TODO: Confirm if this is true for all characters in Mugen. Defaulting to color 1 would be useless, regardless
	gi.remappedpal = [2]int32{1, gi.palno}
}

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

func (c *Char) initConstants() {
	gi := c.gi()
	gi.data.init()
	gi.attackBase = 100
	gi.defenceBase = 100

	c.size.init()
	gi.velocity.init()
	gi.movement.init()

	// Scale defaults to the character's own localcoord
	coordRatio := float32(c.gi().localcoord[0]) / 320

	if coordRatio != 1 {
		// Size
		for i := 0; i < 4; i++ {
			c.size.standbox[i] *= coordRatio
			c.size.crouchbox[i] *= coordRatio
			c.size.airbox[i] *= coordRatio
			c.size.downbox[i] *= coordRatio
		}
		c.size.attack.dist.width[0] *= coordRatio
		c.size.attack.dist.width[1] *= coordRatio
		c.size.attack.dist.height[0] *= coordRatio
		c.size.attack.dist.height[1] *= coordRatio
		c.size.attack.dist.depth[0] *= coordRatio
		c.size.attack.dist.depth[1] *= coordRatio
		c.size.proj.attack.dist.width[0] *= coordRatio
		c.size.proj.attack.dist.width[1] *= coordRatio
		c.size.proj.attack.dist.height[0] *= coordRatio
		c.size.proj.attack.dist.height[1] *= coordRatio
		c.size.proj.attack.dist.depth[0] *= coordRatio
		c.size.proj.attack.dist.depth[1] *= coordRatio
		c.size.head.pos[0] *= coordRatio
		c.size.head.pos[1] *= coordRatio
		c.size.mid.pos[0] *= coordRatio
		c.size.mid.pos[1] *= coordRatio
		c.size.shadowoffset *= coordRatio
		c.size.draw.offset[0] *= coordRatio
		c.size.draw.offset[1] *= coordRatio
		c.size.depth[0] *= coordRatio
		c.size.depth[1] *= coordRatio
		c.size.attack.depth[0] *= coordRatio
		c.size.attack.depth[1] *= coordRatio

		// Velocity
		gi.velocity.air.gethit.groundrecover[0] *= coordRatio
		gi.velocity.air.gethit.groundrecover[1] *= coordRatio
		gi.velocity.air.gethit.airrecover.add[0] *= coordRatio
		gi.velocity.air.gethit.airrecover.add[1] *= coordRatio
		gi.velocity.air.gethit.airrecover.back *= coordRatio
		gi.velocity.air.gethit.airrecover.fwd *= coordRatio
		gi.velocity.air.gethit.airrecover.up *= coordRatio
		gi.velocity.air.gethit.airrecover.down *= coordRatio

		gi.velocity.airjump.neu[0] *= coordRatio
		gi.velocity.airjump.neu[1] *= coordRatio
		gi.velocity.airjump.back *= coordRatio
		gi.velocity.airjump.fwd *= coordRatio

		gi.velocity.air.gethit.ko.add[0] *= coordRatio
		gi.velocity.air.gethit.ko.add[1] *= coordRatio
		gi.velocity.air.gethit.ko.ymin *= coordRatio
		gi.velocity.ground.gethit.ko.add[0] *= coordRatio
		gi.velocity.ground.gethit.ko.add[1] *= coordRatio
		gi.velocity.ground.gethit.ko.ymin *= coordRatio

		// Movement
		gi.movement.airjump.height *= coordRatio
		gi.movement.yaccel *= coordRatio
		gi.movement.stand.friction_threshold *= coordRatio
		gi.movement.crouch.friction_threshold *= coordRatio
		gi.movement.air.gethit.groundlevel *= coordRatio
		gi.movement.air.gethit.groundrecover.ground.threshold *= coordRatio
		gi.movement.air.gethit.groundrecover.groundlevel *= coordRatio
		gi.movement.air.gethit.airrecover.threshold *= coordRatio
		gi.movement.air.gethit.airrecover.yaccel *= coordRatio
		gi.movement.air.gethit.trip.groundlevel *= coordRatio
		gi.movement.down.bounce.offset[0] *= coordRatio
		gi.movement.down.bounce.offset[1] *= coordRatio
		gi.movement.down.bounce.yaccel *= coordRatio
		gi.movement.down.bounce.groundlevel *= coordRatio
		gi.movement.down.gethit.offset[0] *= coordRatio
		gi.movement.down.gethit.offset[1] *= coordRatio
		gi.movement.down.friction_threshold *= coordRatio
	}

	// Init the required custom constants with default values
	gi.constants["default.attack.lifetopowermul"] = 0.7
	gi.constants["super.attack.lifetopowermul"] = 0
	gi.constants["default.gethit.lifetopowermul"] = 0.6
	gi.constants["super.gethit.lifetopowermul"] = 0.6
	gi.constants["super.targetdefencemul"] = 1.5
	gi.constants["default.lifetoguardpointsmul"] = 1.5
	gi.constants["super.lifetoguardpointsmul"] = -0.33
	gi.constants["default.lifetodizzypointsmul"] = 1.8
	gi.constants["super.lifetodizzypointsmul"] = 0
	gi.constants["default.lifetoredlifemul"] = 0.75
	gi.constants["super.lifetoredlifemul"] = 0.75
	gi.constants["default.legacygamedistancespec"] = 0
	gi.constants["default.legacyfallyvelyaccel"] = 0
	//gi.constants["default.ignoredefeatedenemies"] = 0
	gi.constants["input.pauseonhitpause"] = 1
	gi.constants["input.fbflipenemydistance"] = -1
}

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
