// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, src/system.go, src/anim.go, src/common.go and src/bytecode.go, at the lines
// named before each part, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports them
// (vibugen_runtime/core/explod.gd, anim_clock.gd, entity.gd and world.gd); the oracle links them as they are. A function copied in
// parts leaves out what only IKEMEN GO's own parameters reach (the sync, the shaders, the interpolation, the shadows), and says so.

package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// char.go 142-152, 154-160, 162-168: PosType, Space and Projection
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

// char.go 1597-1680: Explod
type Explod struct {
	id                  int32
	playerno            int
	ownerId             int32
	time                int32
	postype             PosType
	space               Space
	bindId              int32
	bindtime            int32
	pos                 [3]float32
	relativePos         [3]float32
	offset              [3]float32
	relativef           float32
	facing              float32
	vfacing             float32
	scale               [2]float32
	removeongethit      bool
	removeonchangestate bool
	hidewithbars        bool
	removetime          int32
	velocity            [3]float32
	friction            [3]float32
	accel               [3]float32
	sprpriority         int32
	layerno             int32
	shadow              [3]int32
	reflection          int32
	supermovetime       int32
	pausemovetime       int32
	anim                *Animation
	animNo              int32
	anim_ffx            string
	animPN              int
	spritePN            int
	animelem            int32
	animelemtime        int32
	animfreeze          bool
	ontop               bool // Legacy compatibility
	under               bool
	trans               TransType
	alpha               [2]int32
	ownpal              bool
	remappal            [2]int32
	ignorehitpause      bool
	rot                 Rotation
	anglerot            [3]float32
	xshear              float32
	projection          Projection
	fLength             float32
	oldPos              [3]float32
	newPos              [3]float32
	interPos            [3]float32
	palfx               *PalFX
	palfxdef            PalFXDef
	window              [4]float32
	syncParams          bool
	syncLayer           int32
	syncId              int32
	aimg                *AfterImage
	//lockSpriteFacing     bool
	localscl   float32
	localcoord float32
	//blendmode            int32
	start_animelem       int32
	start_scale          [2]float32
	start_rot            [3]float32
	start_alpha          [2]int32
	start_fLength        float32
	start_xshear         float32
	interpolate          bool
	interpolate_time     [2]int32
	interpolate_animelem [3]int32
	interpolate_scale    [4]float32
	interpolate_alpha    [4]int32
	interpolate_pos      [6]float32
	interpolate_angle    [6]float32
	interpolate_fLength  [2]float32
	interpolate_xshear   [2]float32
	timestamp            int32 // Determines run order
	sortindex            int   // For faster run order sorting
	pauseBool            bool

	customShader CustomShader
}

// char.go 1682-1737: newExplod, clear and initFromChar
func newExplod() *Explod {
	return &Explod{}
}

func (e *Explod) clear() {
	*e = Explod{}
}

// Set default values according to char who creates the explod
func (e *Explod) initFromChar(c *Char) *Explod {
	*e = Explod{
		id:                -1,
		playerno:          c.playerNo,
		ownerId:           c.id,
		animPN:            c.playerNo,
		spritePN:          c.playerNo,
		layerno:           c.layerNo,
		palfx:             c.getPalfx(),   // Safeguard. Overridden later
		palfxdef:          *newPalFXDef(), // Actual PalFX handled later
		bindtime:          1,              // Not documented but confirmed
		scale:             [2]float32{1, 1},
		removetime:        -2,
		postype:           PT_P1,
		space:             Space_none,
		relativef:         1,
		facing:            1,
		vfacing:           1,
		localscl:          c.localscl,
		localcoord:        c.localcoord,
		projection:        Projection_Orthographic,
		window:            [4]float32{0, 0, 0, 0},
		animelem:          1,
		animelemtime:      0,
		trans:             TT_default,
		alpha:             [2]int32{-1, 0},
		bindId:            -2,
		syncId:            -1,
		syncParams:        true,
		syncLayer:         0,
		ignorehitpause:    true,
		interpolate_scale: [4]float32{1, 1, 0, 0},
		friction:          [3]float32{1, 1, 1},
		remappal:          [2]int32{-1, 0},
		timestamp:         sys.matchTime,
		reflection:        -1,
		//aimg:              *newAfterImage(),
	}

	// Backward compatibility
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 &&
		c.stWgi().mugenver[0] == 1 && c.stWgi().mugenver[1] == 1 {
		e.projection = Projection_Perspective
	}

	return e
}

// char.go 1739-1764: root, parent, setAllPos and setBind
func (e *Explod) root() *Char {
	return sys.chars[e.playerno][0]
}

func (e *Explod) parent() *Char {
	return sys.playerID(e.ownerId)
}

func (e *Explod) setAllPosX(x float32) {
	e.pos[0], e.oldPos[0], e.newPos[0] = x, x, x
}

func (e *Explod) setAllPosY(y float32) {
	e.pos[1], e.oldPos[1], e.newPos[1] = y, y, y
}

func (e *Explod) setAllPosZ(z float32) {
	e.pos[2], e.oldPos[2], e.newPos[2] = z, z, z
}

func (e *Explod) setBind(bId int32) {
	if e.space == Space_screen && (e.postype == PT_P1 || e.postype == PT_P2) {
		return
	}
	e.bindId = bId
}

// char.go 1766-1851: setPos and matchId
// Set explod position based on postype and space
func (e *Explod) setPos(c *Char) {
	pPos := func(c *Char) {
		e.bindId, e.facing = c.id, c.facing

		e.relativePos[0] *= c.facing

		posX := (c.pos[0] + c.offsetX()) * c.localscl / e.localscl
		posY := (c.pos[1] + c.offsetY()) * c.localscl / e.localscl
		posZ := c.pos[2] * c.localscl / e.localscl

		if e.space == Space_screen {
			e.offset[0] = posX
			e.offset[1] = sys.cam.GroundLevel()*e.localscl + posY
			e.offset[2] = 0 // posZ? Technically screen has no depth
		} else {
			e.setAllPosX(posX)
			e.setAllPosY(posY)
			e.setAllPosZ(posZ)
		}
	}
	lPos := func() {
		if e.space == Space_screen {
			e.offset[0] = -(float32(sys.gameWidth) / e.localscl / 2)
		} else {
			e.offset[0] = sys.cam.ScreenPos[0] / e.localscl
		}
	}
	rPos := func() {
		if e.space == Space_screen {
			e.offset[0] = float32(sys.gameWidth) / e.localscl / 2
		} else {
			e.offset[0] = sys.cam.ScreenPos[0] / e.localscl
		}
	}
	// Set space based on postype in case it's missing
	if e.space == Space_none {
		switch e.postype {
		case PT_Front, PT_Back, PT_Left, PT_Right:
			e.space = Space_screen
		default:
			e.space = Space_stage
		}
	}
	switch e.postype {
	case PT_P1:
		pPos(c)
	case PT_P2:
		if p2 := c.p2(); p2 != nil {
			pPos(p2)
		}
	case PT_Front, PT_Back:
		if e.postype == PT_Back {
			e.facing = c.facing
		}
		// Convert back and front types to left and right
		if c.facing > 0 && e.postype == PT_Front || c.facing < 0 && e.postype == PT_Back {
			if e.postype == PT_Back {
				e.relativePos[0] *= -1
			}
			e.postype = PT_Right
			rPos()
		} else {
			// postype = front does not cause pos to invert based on the character's facing
			//if e.postype == PT_Front && c.gi().mugenver[0] != 1 {
			// In older versions, front does not reflect the character's facing direction
			// It seems that even in version 1.1, it is not reflected
			//	e.facing = e.relativef
			//}
			e.postype = PT_Left
			lPos()
		}
	case PT_Left:
		lPos()
	case PT_Right:
		rPos()
	case PT_None:
		if e.space == Space_screen {
			e.offset[0] = -(float32(sys.gameWidth) / e.localscl / 2)
		}
	}
}

func (e *Explod) matchId(eid, pid int32) bool {
	return e.id >= 0 && e.ownerId == pid && (eid < 0 || e.id == eid)
}

// char.go 1853-1934: setAnim, setAnimElem and pauseStatus
func (e *Explod) setAnim() {
	c := e.parent()
	if c == nil {
		return
	}

	// Validate AnimPlayerNo
	if e.animPN < 0 {
		e.animPN = c.playerNo
	} else if e.animPN >= len(sys.chars) || len(sys.chars[e.animPN]) == 0 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Invalid Explod animPlayerNo: %v", e.animPN+1))
		return
	}

	// Validate SpritePlayerNo
	if e.spritePN < 0 {
		e.spritePN = c.playerNo
	} else if e.spritePN >= len(sys.chars) || len(sys.chars[e.spritePN]) == 0 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Invalid Explod spritePlayerNo: %v", e.spritePN+1))
		return
	}

	// Get animation with sprite owner context
	a := c.getAnimSprite(e.animNo, e.animPN, e.spritePN, e.anim_ffx, e.ownpal)
	if a == nil {
		if e.id < 0 {
			sys.appendToConsole(c.warn() + fmt.Sprintf("system explod called invalid action %v%v", strings.ToUpper(e.anim_ffx), e.animNo))
		} else {
			sys.appendToConsole(c.warn() + fmt.Sprintf("explod with ID %v called invalid action %v%v", e.id, strings.ToUpper(e.anim_ffx), e.animNo))
		}
	}
	e.anim = a

	// For common FX, mark owner as undefined for triggers
	if e.anim_ffx != "" && e.anim_ffx != "s" {
		e.animPN = -1
		e.spritePN = -1
	}
}

func (e *Explod) setAnimElem() {
	if e.anim != nil {
		// Validate animelem just in case
		if e.animelem < 1 || int(e.animelem) > len(e.anim.frames) {
			e.animelem = 1
		}
		// Validate animelemtime just in case
		if e.animelemtime != 0 {
			frametime := e.anim.frames[e.animelem-1].Time
			if e.animelemtime < 0 || (frametime != -1 && e.animelemtime >= frametime) {
				e.animelemtime = 0
			}
		}
		// Set them
		e.anim.SetAnimElem(e.animelem, e.animelemtime)
	}
}

func (e *Explod) pauseStatus() bool {
	// Check system pauses
	// There's a difference here in how Ikemen and Mugen handle pauses
	// In Mugen, explods will be paused in the same frame the pause is called
	// In Ikemen, they still move during that frame like characters do, which arguably makes more sense
	paused := false
	if sys.supertime > 0 {
		paused = (e.supermovetime >= 0 && e.time >= e.supermovetime) || e.supermovetime < -2
	} else if sys.pausetime > 0 {
		paused = (e.pausemovetime >= 0 && e.time >= e.pausemovetime) || e.pausemovetime < -2
	}

	act := !paused

	// Check ignorehitpause
	// Unlike projectiles, an explod's hitpause seems to act the same as a full pause
	if act && !e.ignorehitpause {
		if parent := e.parent(); parent != nil {
			act = parent.acttmp%2 >= 0
		}
	}

	return !act
}

// char.go 1936-1939: flagForRemoval
func (e *Explod) flagForRemoval() {
	e.id = IErr
	e.anim = nil
}

// char.go 1941-2007, 2056-2078, 2099-2132, 2146-2155: Explod.update, without the sync and the shaders
func (e *Explod) update() {
	if e.id == IErr || e.anim == nil {
		e.flagForRemoval()
		return
	}

	if e.root().scf(SCF_disabled) {
		return
	}

	// Remove time
	// Using tickNextFrame() makes explods created when "numexplod=0" with "removetime=1" never have visible gaps in slow game speeds
	// Which is inconsistent with normal game speeds and Mugen itself
	// Note: e.update() runs on sys.tickNextFrame(), so sys.tickFrame() can only be true starting from the explod's second frame
	if sys.tickFrame() {
		if e.removetime >= 0 && e.time >= e.removetime ||
			e.removetime <= -2 && e.anim.loopend {
			e.flagForRemoval()
			return
		}
	}

	// Remove on get hit
	// Parent() should only be fetched once per function. It's a more expensive operation than root()
	if sys.tickNextFrame() {
		if e.removeongethit {
			if parent := e.parent(); parent != nil {
				if parent.csf(CSF_gethit) && !parent.inGuardState() {
					e.flagForRemoval()
					return
				}
			}
		}
	}

	// Update the paused state
	// This used to be checked on every function call, which meant the same frame could have two values
	if sys.tickNextFrame() {
		e.pauseBool = e.pauseStatus()
	}

	oldVer := e.root().gi().mugenver[0] != 1 || e.root().gi().mugenver[1] != 1

	if !e.pauseBool {
		// Bind explod to player
		// In Mugen, this only happens while the explod is not paused
		if e.bindtime != 0 &&
			(e.space == Space_stage || (e.space == Space_screen && (e.postype <= PT_P2 || oldVer))) {
			if bindchar := sys.playerID(e.bindId); bindchar != nil {
				e.pos[0] = bindchar.interPos[0]*bindchar.localscl/e.localscl + bindchar.offsetX()*bindchar.localscl/e.localscl
				e.pos[1] = bindchar.interPos[1]*bindchar.localscl/e.localscl + bindchar.offsetY()*bindchar.localscl/e.localscl
				e.pos[2] = bindchar.interPos[2] * bindchar.localscl / e.localscl
			} else {
				// Doesn't seem necessary to do this, since MUGEN 1.1 seems to carry bindtime even if
				// you change bindId to something that doesn't point to any character
				// e.bindtime = 0
				// e.setAllPosX(e.pos[0])
				// e.setAllPosY(e.pos[1])
			}
		} else {
			// Interpolate position
			spd := sys.tickInterpolation()
			for i := range e.pos {
				e.pos[i] = e.newPos[i] - (e.newPos[i]-e.oldPos[i])*(1-spd)
			}
		}
	}

	off := e.relativePos
	// Left and right pos types change relative position depending on stage camera zoom and game width
	if e.space == Space_stage {
		if e.postype == PT_Left {
			off[0] = off[0] / sys.cam.Scale
		} else if e.postype == PT_Right {
			off[0] = (off[0] + float32(sys.gameWidth)) / sys.cam.Scale
		}
	}

	// TODO: Gating UpdateSprite() during pauses makes it go out of sync with the animation data
	// This is also oddly one of the few updates that happen in tickFrame(), which may be wrong. But chars and projectiles do the same
	if !e.pauseBool && sys.tickFrame() {
		e.anim.UpdateSprite()
	}

	// Interpolated position
	// With z-axis it's important that we don't use localscl here yet
	e.interPos = [3]float32{
		e.pos[0] + e.offset[0] + off[0] + e.interpolate_pos[0],
		e.pos[1] + e.offset[1] + off[1] + e.interpolate_pos[1],
		e.pos[2] + e.offset[2] + off[2] + e.interpolate_pos[2],
	}

	if !e.pauseBool {
		if sys.tickNextFrame() {
			// Step timers
			// Stepping in tickFrame() instead makes them act funny during slow game speeds
			e.time++
			// In Mugen, bindTime uses a regular stepping timer, while movetime uses "e.time" comparison
			if e.bindtime > 0 {
				e.bindtime--
			}

			// Update PalFX
			if e.palfx != nil && e.ownpal {
				e.palfx.step()
			}

			e.oldPos = e.pos
			e.newPos[0] = e.pos[0] + e.velocity[0]*e.facing
			e.newPos[1] = e.pos[1] + e.velocity[1]
			e.newPos[2] = e.pos[2] + e.velocity[2]

			for i := range e.velocity {
				e.velocity[i] *= e.friction[i]
				e.velocity[i] += e.accel[i]
				if Abs(e.velocity[i]) < 0.1 && Abs(e.friction[i]) < 1 {
					e.velocity[i] = 0
				}
			}

			eleminterpolate := e.interpolate && e.interpolate_time[1] > 0 && e.interpolate_animelem[1] >= 0
			if e.animfreeze || eleminterpolate {
				e.setAnimElem()
			} else {
				e.anim.Action()
			}

		}
	}

	// Freeze position while paused
	if e.pauseBool && sys.tickNextFrame() {
		e.setAllPosX(e.pos[0])
		e.setAllPosY(e.pos[1])
		e.setAllPosZ(e.pos[2])
	}
}

// char.go 2157-2183, 2189-2264, 2289-2290: Explod.cueDraw, without the interpolation, the shaders, the sync, the afterimage and the shadow
func (e *Explod) cueDraw() {
	if e.anim == nil {
		return
	}
	if e.root().scf(SCF_disabled) {
		return
	}
	if e.hidewithbars && sys.shouldHideWithBars() {
		return
	}

	parent := e.parent()

	var pfx *PalFX
	if e.palfx != nil && (!e.anim.isCommonFX() || e.ownpal) {
		pfx = e.palfx
	} else {
		pfx = &PalFX{}
		*pfx = *e.palfx
		pfx.remap = nil
	}

	alp := e.alpha
	anglerot := e.anglerot
	fLength := e.fLength
	scale := e.scale
	xshear := e.xshear

	if alp[0] < 0 {
		alp[0] = -1
	}

	facing := e.trueFacing()
	//if e.lockSpriteFacing {
	//	facing = -1
	//}
	if (facing < 0) != (e.vfacing < 0) {
		anglerot[0] *= -1
		anglerot[2] *= -1
	}

	if fLength <= 0 {
		fLength = 2048
	}
	fLength = fLength * e.localscl

	rot := e.rot
	rot.angle = anglerot[0]
	rot.xangle = anglerot[1]
	rot.yangle = anglerot[2]

	// Set drawing position
	drawpos := [2]float32{e.interPos[0] * e.localscl, e.interPos[1] * e.localscl}

	// Init z-scale. Explods only need a local variable for this
	// TODO: ExplodVar zscale?
	zscale := float32(1.0)

	// Apply Z axis perspective
	if e.space == Space_stage && sys.zEnabled() {
		zscale = sys.updateZScale(e.interPos[2], e.localscl)
		drawpos = sys.drawposXYfromZ(drawpos, e.localscl, e.interPos[2], zscale)
	}

	// Calculate base scale
	// Mugen uses "e.localscl" instead of "320 / e.localcoord" but that makes the scale jump in custom states of different localcoord
	basescale := [2]float32{
		(320 / e.localcoord) * zscale * facing,
		(320 / e.localcoord) * zscale * e.vfacing, // Just for consistency with horizontal facing
	}

	// Calculate draw scale
	drawscale := [2]float32{
		basescale[0] * scale[0],
		basescale[1] * scale[1],
	}

	// Calculate window scale
	ewin := [4]float32{
		e.window[0] * basescale[0],
		e.window[1] * basescale[1],
		e.window[2] * basescale[0],
		e.window[3] * basescale[1],
	}

	// Prepare sprite data
	sd := newSpriteData()
	sd.anim = e.anim
	sd.pfx = pfx
	sd.pos = drawpos
	sd.scl = drawscale
	sd.trans = e.trans
	sd.alpha = alp
	sd.layerno = e.layerno
	sd.priority = e.sprpriority + int32(e.interPos[2]*e.localscl)
	sd.under = e.under
	sd.rot = rot
	sd.screen = e.space == Space_screen
	sd.undarken = parent != nil && parent.ignoreDarkenTime > 0
	sd.facing = facing
	sd.projection = int32(e.projection)
	sd.fLength = fLength
	sd.window = ewin
	sd.xshear = xshear

	// Add sprite to the appropriate layer's drawlist
	sys.spriteList.add(sd)
// end of copy
}

// char.go 2396-2398: trueFacing
func (e *Explod) trueFacing() float32 {
	return e.facing * e.relativef
}

// char.go 5687-5697: numExplod
func (c *Char) numExplod(eid BytecodeValue) BytecodeValue {
	if eid.IsUndefined() {
		return BytecodeUndefined()
	}

	id := eid.ToI()
	expls := c.getMultipleExplods(id, -1, false)
	total := int32(len(expls))

	return BytecodeInt(total)
}

// char.go 7011-7059: spawnExplod and getMultipleExplods
func (c *Char) spawnExplod() (*Explod, int) {
	playerExplods := &sys.explods[c.playerNo]

	// Do nothing if explod limit reached
	if len(*playerExplods) >= sys.cfg.Config.ExplodMax {
		return nil, -1
	}

	// Recover a ghosted explod or make a new one
	e := RecoverOrAppend(playerExplods, func(e *Explod) { e.clear() }, newExplod)

	idx := len(*playerExplods) - 1

	e.initFromChar(c)
	return e, idx
}

// Get multiple explods for ModifyExplod, etc
func (c *Char) getMultipleExplods(id int32, idx int, log bool) (expls []*Explod) {
	// No use searching if index is impossible
	if len(sys.explods[c.playerNo]) > 0 && idx < len(sys.explods[c.playerNo]) {
		// Filter explods with the specified ID
		matchCount := 0
		for _, e := range sys.explods[c.playerNo] {
			if e.matchId(id, c.id) {
				if idx >= 0 {
					// Count the matches but only return one
					if matchCount == idx {
						return []*Explod{e}
					}
				} else {
					// Append all matches
					expls = append(expls, e)
				}
				matchCount++
			}
		}

		if len(expls) > 0 {
			return expls
		}
	}

	// No valid explods found
	if log {
		sys.appendToConsole(c.warn() + fmt.Sprintf("found no explod with ID %v and index %v", id, idx))
	}
	return nil
}

// char.go 7086-7163: commitExplod
// Run final setup before explod goes live
func (c *Char) commitExplod(i int) {
	e := sys.explods[c.playerNo][i]

	// Init animation
	e.setAnim()
	e.setAnimElem()

	// If invalid animation, whole explod becomes invalid
	// Note: If animation is not specified, it defaults to 0. If it is specified but invalid, explod is invalid
	if e.anim == nil {
		e.id = IErr
		return
	}

	// Set up interpolation
	e.start_animelem = e.animelem
	e.start_fLength = e.fLength
	e.start_xshear = e.xshear

	for j := 0; j < 3; j++ {
		if j < 2 {
			e.start_scale[j] = e.scale[j]
			e.start_alpha[j] = e.alpha[j]
		}
		e.start_rot[j] = e.anglerot[j]
	}

	if e.interpolate {
		e.fLength = 0
		for j := 0; j < 3; j++ {
			if e.ownpal {
				e.palfxdef.mul[j] = 256
				e.palfxdef.add[j] = 0
			}
			if j < 2 {
				e.scale[j] = 1
				//if e.blendmode == 1 {
				//if e.trans == TT_add { // Any add?
				e.alpha[j] = 255
				//}
			}
			e.anglerot[j] = 0
		}
		if e.ownpal {
			e.palfxdef.color = 1
			e.palfxdef.hue = 0
		}
	}

	// Init "ownpal" PalFX and RemapPal
	// Note: Must be placed after setting up interpolation
	if e.ownpal {
		// Give the explod its own independent PalFX
		e.palfx = newPalFX()

		// Load the sctrl parameters into it
		e.palfx.PalFXDef = e.palfxdef

		// Handle RemapPal
		if e.anim.isCommonFX() {
			e.palfx.remap = nil
		} else {
			// Keep parent's remapped palette while resetting PalFX
			parentRemap := make([]int, len(c.getPalfx().remap))
			copy(parentRemap, c.getPalfx().remap)
			e.palfx.remap = parentRemap
			c.forceRemapPal(e.palfx, e.remappal)
		}

		// Update the PalFX immediately without advancing timers
		// https://github.com/ikemen-engine/Ikemen-GO/issues/1693
		e.palfx.refresh()
	}

	// Explod ready
	e.anim.UpdateSprite()
}

// char.go 7174-7199: removeExplod
// Marks matching explods invalid and prunes the slice immediately
func (c *Char) removeExplod(id, idx int32) {
	playerExplods := &sys.explods[c.playerNo]
	removedAny := false
	n := int32(0)

	// Mark matching explods as invalid
	for _, e := range *playerExplods {
		if e.matchId(id, c.id) {
			if idx < 0 || idx == n {
				e.id = IErr

				removedAny = true
				if idx == n {
					break
				}
			}
			n++
		}
	}

	// Remove invalid explods right away
	if removedAny {
		sys.explodPrune(c.playerNo)
	}
}

// char.go 9314-9341: makeDust
func (c *Char) makeDust(x, y, z float32, spacing int) {
	if c.asf(ASF_nomakedust) {
		return
	}

	if spacing < 1 {
		sys.appendToConsole(c.warn() + "invalid MakeDust spacing")
		spacing = 1
	}

	if c.makeDustSpacing >= spacing {
		c.makeDustSpacing = 0
	} else {
		return
	}

	if e, i := c.spawnExplod(); e != nil {
		e.animNo = 120
		e.anim_ffx = "f"
		e.sprpriority = math.MaxInt32
		e.layerno = c.layerNo
		e.ownpal = true
		e.postype = PT_P1
		e.relativePos = [...]float32{x, y, z}
		e.setPos(c)
		c.commitExplod(i)
	}
}

// system.go 3048-3067: explodUpdate
func (s *System) explodUpdate() {
	// Checking for pause here fixes explods travelling too far while game is paused
	// https://github.com/ikemen-engine/Ikemen-GO/issues/1729
	// Update: this fix is no longer necessary after the sys.action()/sys.uiAction() refactor
	//if s.paused && !s.frameStepFlag {
	//	return
	//}

	// Update each explod in storage order
	for i := range s.explods {
		for _, e := range s.explods[i] {
			e.update()
		}
	}

	// Cleanup
	for i := range s.explods {
		s.explodPrune(i)
	}
}

// system.go 3069-3136: explodCueDraw and explodPrune
// Sort explods by age, ontop, etc before queuing them for drawing
func (s *System) explodCueDraw() {
	// Reset sorting list
	s.explodDrawOrder = s.explodDrawOrder[:0]

	// Flatten all explods into the sorting list
	// Using this list makes the drawing order fairer instead of prioritizing player 1
	// Mugen probably just used a single array for explods instead of organizing them by player, so it skipped this issue
	// https://github.com/ikemen-engine/Ikemen-GO/issues/1099
	count := 0
	for i := range s.explods {
		for j := range s.explods[i] {
			e := s.explods[i][j]
			e.sortindex = count // Unique reference for this frame
			s.explodDrawOrder = append(s.explodDrawOrder, e)
			count++
		}
	}

	// Sort explods by age
	// For the sake of backward compatibility we must also open exceptions for the ontop parameter
	// The sortindex variable saves us from needing the more expensive SliceStable
	sort.Slice(s.explodDrawOrder, func(i, j int) bool {
		a, b := s.explodDrawOrder[i], s.explodDrawOrder[j]

		// All ontop explods come before the rest
		if a.ontop != b.ontop {
			return a.ontop
		}
		// If both are ontop, the normal logic is inverted in order to emulate Mugen's memory layout
		// However, it's impossible to cover all of Mugen's quirks without making our layout worse
		// https://github.com/ikemen-engine/Ikemen-GO/issues/3737
		// https://github.com/ikemen-engine/Ikemen-GO/issues/3749
		if a.ontop && b.ontop {
			if a.timestamp != b.timestamp {
				return a.timestamp >= b.timestamp
			}
			return a.sortindex >= b.sortindex
		}
		// Normal case: older timestamps come first
		if a.timestamp != b.timestamp {
			return a.timestamp < b.timestamp
		}
		// Same timestamp: keep original order
		return a.sortindex < b.sortindex
	})

	// Queue in the sorted order
	for _, e := range s.explodDrawOrder {
		e.cueDraw()
	}
}

// Remove a player's inactive explods
func (s *System) explodPrune(pn int) {
	playerExplods := s.explods[pn]
	writeIdx := 0

	for j := 0; j < len(playerExplods); j++ {
		// Keep only valid explods
		if playerExplods[j].id != IErr {
			playerExplods[writeIdx], playerExplods[j] = playerExplods[j], playerExplods[writeIdx]
			writeIdx++
		}
	}

	s.explods[pn] = playerExplods[:writeIdx]
}

// anim.go 485-502: AnimTime and AnimElemTime
func (a *Animation) AnimTime() int32 {
	return a.curtime - a.totaltime
}

func (a *Animation) AnimElemTime(elem int32) int32 {
	if int(elem) > len(a.frames) {
		t := a.AnimTime()
		if t > 0 {
			t = 0
		}
		return t
	}
	e, t := Max(0, elem)-1, a.curtime
	for i := int32(0); i < e; i++ {
		t -= Max(0, a.frames[i].Time)
	}
	return t
}

// anim.go 569-571: curFrame
func (a *Animation) curFrame() *AnimFrame {
	return &a.frames[a.curelem]
}

// anim.go 587-647: SetAnimElem and animSeek
func (a *Animation) SetAnimElem(elem, elemtime int32) {
	a.curelem = Max(0, elem-1)
	// If trying to set an element higher than the last one in the animation
	if int(a.curelem) >= len(a.frames) {
		//if a.totaltime == -1 {
		//	a.current = int32(len(a.frames)) - 1
		//} else if int32(len(a.frames))-a.loopstart > 0 { // Prevent division by zero crash
		//	a.current = a.loopstart +
		//		(a.current-a.loopstart)%(int32(len(a.frames))-a.loopstart)
		//}
		// Mugen merely sets the element to 1
		a.curelem = 0
	}
	a.drawidx = a.curelem

	// Shortcut the most common elemtime
	// Out of range elemtime is also set to 0, as with elem
	if elemtime != 0 {
		frametime := a.frames[a.curelem].Time
		if elemtime < 0 || (frametime != -1 && elemtime >= frametime) {
			elemtime = 0
		}
	}
	a.curelemtime = elemtime

	a.newframe = true
	a.loopend = false
	a.UpdateSprite()

	a.curtime = 0 // Used within AnimElemTime, so must be set to 0 first
	a.curtime = -a.AnimElemTime(a.curelem+1) + a.curelemtime
}

func (a *Animation) animSeek(elem int32) {
	if elem < 0 {
		elem = 0
	}
	foo := true
	for {
		a.curelem = elem
		for int(a.curelem) < len(a.frames) && a.curFrame().Time <= 0 {
			if int(a.curelem) == len(a.frames)-1 && a.curFrame().Time == -1 {
				break
			}
			a.curelem++
		}
		if int(a.curelem) < len(a.frames) {
			break
		}
		foo = !foo
		if foo {
			a.curelem = int32(len(a.frames) - 1)
			break
		}
	}
	if a.curelem < 0 {
		a.curelem = 0
	} else if int(a.curelem) >= len(a.frames) {
		a.curelem = int32(len(a.frames) - 1)
	}
}

// anim.go 649-672: UpdateSprite, its clock
func (a *Animation) UpdateSprite() {
	if len(a.frames) == 0 {
		return
	}

	// Handle frame timing and looping
	if a.totaltime > 0 {
		// Change into the loop start frame when animation ends
		if a.curtime >= a.totaltime {
			a.curelemtime, a.newframe, a.curelem = 0, true, a.loopstart
		}

		a.animSeek(a.curelem)

		// Handle negative prelooptime
		if a.prelooptime < 0 && a.curtime >= a.totaltime+a.prelooptime &&
			a.curtime >= a.totaltime-a.looptime &&
			(a.curtime == a.totaltime+a.prelooptime ||
				a.curtime == a.totaltime-a.looptime) {
			a.curelemtime = 0
			a.newframe = true
			a.curelem = 0
		}
	}
// end of copy
	a.vgShown = a.curelem // whose sprite it takes now (674-692)
}

// anim.go 784-828: Action
func (a *Animation) Action() {
	// Ignore invalid animation instead of crashing engine
	if a == nil || a.frames == nil {
		return
	}
	if len(a.frames) == 0 {
		a.loopend = true
		return
	}
	a.UpdateSprite()
	next := func() {
		if a.totaltime != -1 || int(a.curelem) < len(a.frames)-1 {
			a.curelemtime = 0
			a.newframe = true
			for {
				a.curelem++
				if a.totaltime == -1 && int(a.curelem) == len(a.frames)-1 ||
					int(a.curelem) >= len(a.frames) || a.curFrame().Time > 0 {
					break
				}
			}
		}
	}
	if a.curFrame().Time <= 0 {
		next()
	}
	if int(a.curelem) < len(a.frames) {
		a.curelemtime++
		if a.curelemtime >= a.curFrame().Time {
			next()
			if int(a.curelem) >= len(a.frames) {
				a.curelem = a.loopstart
			}
		}
	} else {
		a.curelem = a.loopstart
	}
	if a.totaltime != -1 && a.curtime >= a.totaltime {
		a.curtime = a.totaltime - a.looptime
	}
	a.curtime++
	if a.totaltime != -1 && a.curtime >= a.totaltime {
		a.loopend = true
	}
}

// anim.go 1316-1390: DrawList: what is drawn, and in which order
type DrawList []*SpriteData

func (dl *DrawList) add(sd *SpriteData) {
	// Ignore if skipping the frame or adding a blank sprite
	if sys.frameSkip || sd == nil || sd.isBlank() {
		return
	}

	// Save current index so we can use sort.Slice later
	sd.sortindex = len(*dl)

	// Just append. We will sort everything later in one go
	*dl = append(*dl, sd)
}

func (dl DrawList) draw(layerno int32, under bool, cameraX, cameraY, cameraScl float32) {
	if len(dl) == 0 {
		return
	}

	// Filter the sprites matching this specific pass
	sortList := make([]int, 0, len(dl))
	for i, s := range dl {
		if s.layerno != layerno {
			continue
		}
		// Under flag only matters in layer 0
		if layerno == 0 && s.under != under {
			continue
		}
		sortList = append(sortList, i)
	}

	// Nothing to draw
	if len(sortList) == 0 {
		return
	}

	// Assign a number to each group of syncId's
	for i, curIdx := range sortList {
		s := dl[curIdx]
		// Default to own index
		s.syncGroup = i
		// If using syncId, find the first sprite with the same syncId and copy its group
		if s.syncId > 0 {
			for j := 0; j < i; j++ {
				prevIdx := sortList[j]
				if dl[prevIdx].syncId == s.syncId {
					s.syncGroup = dl[prevIdx].syncGroup
					break
				}
			}
		}
	}

	// Sort the filtered items in order to determine how to layer the sprites
	sort.Slice(sortList, func(i, j int) bool {
		a, b := dl[sortList[i]], dl[sortList[j]]
		// Sort by ascending sprpriority
		if a.priority != b.priority {
			return a.priority < b.priority
		}
		// Separate sync groups from each other
		if a.syncGroup != b.syncGroup {
			return a.syncGroup > b.syncGroup
		}
		// Order the same sync group by syncLayer
		if a.syncId > 0 && a.syncId == b.syncId {
			if a.syncLayer != b.syncLayer {
				return a.syncLayer < b.syncLayer
			}
		}
		// Place newer sprites first
		return a.sortindex > b.sortindex
	})
// end of copy
	vgDrawn = sortList
}

func (a *Animation) vgTotals() {
// anim.go 413-435: ReadAnimation, the times of an action's end and loop
	if len(a.frames) == 0 {
	} else if a.frames[len(a.frames)-1].Time == -1 {
		a.totaltime = -1
	} else {
		tmp := int32(0)
		for i, f := range a.frames {
			if f.Time == -1 {
				a.totaltime = 0
				a.looptime = -tmp
				a.prelooptime = 0
			}
			a.totaltime += f.Time
			if i < int(a.loopstart) {
				a.prelooptime += f.Time
				tmp += f.Time
			} else {
				a.looptime += f.Time
			}
		}
		if a.totaltime == -1 {
			a.prelooptime = 0
		}
	}
// end of copy
}

// common.go 1771-1793: RecoverOrAppend
func RecoverOrAppend[T any](slicePtr *[]*T, clearFunc func(*T), newFunc func() *T) *T {
	slice := *slicePtr

	// Try to recover ghost
	if len(slice) < cap(slice) {
		ghost := slice[:len(slice)+1][len(slice)]

		if ghost != nil {
			// Found a valid ghost. Reslice to recover it
			*slicePtr = slice[:len(slice)+1]

			// Clean it up for reuse
			clearFunc(ghost)

			return ghost
		}
	}

	// Create new one and append
	item := newFunc()
	*slicePtr = append(*slicePtr, item)
	return item
}
// end of copy

func (c *Char) vgFallShake(crun *Char) {
// bytecode.go 11116-11132: fallEnvShake.Run, its one parameter
			if crun.ghv.fall_envshake_time > 0 {
				sys.envShake = EnvShake{
					time:   crun.ghv.fall_envshake_time,
					freq:   crun.ghv.fall_envshake_freq,
					phase:  crun.ghv.fall_envshake_phase,
					ampl:   float32(crun.ghv.fall_envshake_ampl) * c.localscl,
					mul:    crun.ghv.fall_envshake_mul,
					dir:    crun.ghv.fall_envshake_dir,
					diradd: crun.ghv.fall_envshake_diradd,
					decay:  crun.ghv.fall_envshake_decay,
				}
				sys.envShake.setDefaultPhase()
				sys.envShake.restart()
				// Consume variable to prevent retriggering
				// https://github.com/ikemen-engine/Ikemen-GO/issues/583
				crun.ghv.fall_envshake_time = 0
			}
// end of copy
}

func (c *Char) vgFallAmpl(oc *Char) int32 {
	sys := &struct{ bcStack vgPushed }{}
// bytecode.go 3151-3151: GetHitVar(fall.envshake.ampl)
		sys.bcStack.PushI(int32(float32(c.ghv.fall_envshake_ampl) * (c.localscl / oc.localscl)))
// end of copy
	return sys.bcStack.i
}
