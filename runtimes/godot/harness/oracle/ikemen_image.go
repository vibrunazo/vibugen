// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, at the lines named before each part, under IKEMEN GO's MIT licence
// (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports them (vibugen_runtime/rendering/after_image.gd and entity.gd); the
// oracle links them as they are. A function copied in parts leaves out what only IKEMEN GO's own parameters reach, the depth, the
// shadows and the palettes a picture keeps, and says so.

package main

import "fmt"

// char.go 1299-1318: AfterImage
type AfterImage struct {
	time           int32
	length         int32
	postbright     [3]int32
	add            [3]int32
	mul            [3]float32
	timegap        int32
	framegap       int32
	trans          TransType
	alpha          [2]int32
	palfx          []*PalFX
	imgs           []SpriteData // []aimgImage
	imgidx         int32
	restgap        int32
	reccount       int32
	timecount      int32
	priority       int32
	ignorehitpause bool
	needsetup      bool
}

// char.go 1320-1361: newAfterImage
func newAfterImage() *AfterImage {
	ai := &AfterImage{}

	// Defaults
	ai.time = 0
	ai.length = 20
	ai.postbright = [3]int32{}
	ai.add = [...]int32{10, 10, 25}
	ai.mul = [...]float32{0.65, 0.65, 0.75}
	ai.timegap = 1
	ai.framegap = 4
	ai.trans = TT_default
	ai.alpha = [2]int32{-1, 0}
	ai.imgidx = 0
	ai.restgap = 0
	ai.reccount = 0
	ai.timecount = 0
	ai.ignorehitpause = true

	// Allocate slices with maximum capacity but length 1
	ai.palfx = make([]*PalFX, 1, MaxAimgLength)
	ai.imgs = make([]SpriteData, 1, MaxAimgLength)

	// Initialize PalFX
	for i := range ai.palfx {
		ai.palfx[i] = newPalFX()
		ai.palfx[i].enable = true
		ai.palfx[i].allowNeg = true
	}

	// PalFX defaults
	if len(ai.palfx) > 0 && ai.palfx[0] != nil {
		ai.palfx[0].eColor = 1
		ai.palfx[0].eHue = 0
		ai.palfx[0].eInvertall = false
		ai.palfx[0].eInvertblend = 0
		ai.palfx[0].eAdd = [...]int32{30, 30, 30}
		ai.palfx[0].eMul = [...]int32{120, 120, 220}
	}

	return ai
}

// char.go 1363-1421: its palette parameters
func (ai *AfterImage) setPalColor(color int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eColor = float32(Clamp(color, 0, 256)) / 256
	}
}

func (ai *AfterImage) setPalHueShift(huesh int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eHue = (float32(Clamp(huesh, -256, 256)) / 512)
	}
}

func (ai *AfterImage) setPalInvertall(invertall bool) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eInvertall = invertall
	}
}

func (ai *AfterImage) setPalInvertblend(invertblend int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].invertblend = invertblend
	}
}

func (ai *AfterImage) setPalBrightR(addr int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eAdd[0] = addr
	}
}

func (ai *AfterImage) setPalBrightG(addg int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eAdd[1] = addg
	}
}

func (ai *AfterImage) setPalBrightB(addb int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eAdd[2] = addb
	}
}

func (ai *AfterImage) setPalContrastR(mulr int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eMul[0] = mulr
	}
}

func (ai *AfterImage) setPalContrastG(mulg int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eMul[1] = mulg
	}
}

func (ai *AfterImage) setPalContrastB(mulb int32) {
	if len(ai.palfx) > 0 {
		ai.palfx[0].eMul[2] = mulb
	}
}

// char.go 1423-1486: setup
// Set up every frame in advance
func (ai *AfterImage) setup(c *Char) {
	// Check if length is allowed
	if ai.length < 0 {
		sys.appendToConsole(c.warn() + "AfterImage length must be positive")
		ai.length = 0
	}
	if ai.length > MaxAimgLength {
		sys.appendToConsole(c.warn() + fmt.Sprintf("AfterImage length exceeds the maximum of %v", MaxAimgLength))
		ai.length = MaxAimgLength
	}

	need := int(ai.length)
	if need <= 0 {
		return
	}

	// Resize image buffer
	if len(ai.imgs) < need {
		ai.imgs = append(ai.imgs, make([]SpriteData, need-len(ai.imgs))...)
	} else {
		ai.imgs = ai.imgs[:need]
	}

	// Clamp imgidx in case AfterImage was modified while live
	// Only ModifyExplod/Projectile can this. Char always rebuilds afterimages
	ai.imgidx = Clamp(ai.imgidx, 0, int32(len(ai.imgs))-1)

	// Resize PalFX buffer
	if len(ai.palfx) < need {
		base := ai.palfx[0]
		for len(ai.palfx) < need {
			p := *base
			ai.palfx = append(ai.palfx, &p)
		}
	} else {
		ai.palfx = ai.palfx[:need]
	}

	// Setup PalFX
	pb := ai.postbright

	if ai.palfx[0].invertblend <= -2 && ai.palfx[0].eInvertall {
		ai.palfx[0].eInvertblend = 3
	} else {
		ai.palfx[0].eInvertblend = ai.palfx[0].invertblend
	}

	// Start from index 1, because index 0 contains the starting parameters
	for i := 1; i < len(ai.palfx); i++ {
		ai.palfx[i].eColor = ai.palfx[i-1].eColor
		ai.palfx[i].eHue = ai.palfx[i-1].eHue
		ai.palfx[i].eInvertall = ai.palfx[i-1].eInvertall
		ai.palfx[i].eInvertblend = ai.palfx[i-1].eInvertblend

		for j := range pb {
			ai.palfx[i].eAdd[j] = ai.palfx[i-1].eAdd[j] + ai.add[j] + pb[j]
			ai.palfx[i].eMul[j] = int32(float32(ai.palfx[i-1].eMul[j]) * ai.mul[j])
		}
		pb = [3]int32{}
	}

	ai.needsetup = false
}

// char.go 1488-1506, 1522-1536: recAfterImg, without the palette the picture keeps
func (ai *AfterImage) recAfterImg(sd *SpriteData, hitpause bool) {
	if ai.time == 0 {
		ai.reccount, ai.timegap = 0, 0
		return
	}

	if ai.restgap <= 0 {
		img := &ai.imgs[ai.imgidx]

		// Start from a shallow copy
		*img = *sd

		// Clear sync parameters so the sprite won't try to sync with the present
		img.syncId = 0

		// Deep copy the animation
		if sd.anim != nil {
			img.anim = &Animation{}
			*img.anim = *sd.anim

		} else {
			img.anim = nil
		}

		// Apply AfterImage specific overrides
		img.priority = sd.priority - 2 // Starting afterimage sprpriority offset

		ai.imgidx = (ai.imgidx + 1) % int32(len(ai.imgs))
		ai.reccount++
		ai.restgap = ai.timegap
	}

	ai.restgap--
	ai.timecount++
}

// char.go 1538-1545: isActive
func (ai *AfterImage) isActive() bool {
	if ai.time == 0 || (ai.timecount >= ai.timegap*ai.length+ai.time-1 && ai.time > 0) ||
		ai.timegap < 1 || ai.timegap > 32767 ||
		ai.framegap < 1 || ai.framegap > 32767 {
		return false
	}
	return true
}

// char.go 1547-1595: recAndCue
func (ai *AfterImage) recAndCue(sd *SpriteData, playerNo int, rec bool, hitpause bool) {
	end := (Min(Min(ai.reccount, int32(len(ai.imgs))), ai.length) / ai.framegap) * ai.framegap

	for i := ai.framegap; i <= end; i += ai.framegap {
		// Respect AfterImageMax
		if sys.afterImageCount[playerNo] >= sys.cfg.Config.AfterImageMax {
			break
		}

		// Retrieve history
		ringsize := int32(len(ai.imgs))
		img := &ai.imgs[(ai.imgidx-i+ringsize)%ringsize]

		// Avoid layering the afterimage on top of the char
		if img.priority >= sd.priority {
			img.priority = sd.priority - 2
		}

		if ai.time < 0 || (ai.timecount/ai.timegap-i) < (ai.time-2)/ai.timegap+1 {
			step := i/ai.framegap - 1
			if step < 0 || step >= int32(len(ai.palfx)) {
				continue
			}

			ai.palfx[step].remap = sd.pfx.remap

			// Prepare AfterImage sprite data
			imgsd := *img

			// Apply the dynamic effects
			imgsd.pfx = ai.palfx[step]
			imgsd.trans = ai.trans
			imgsd.alpha = ai.alpha
			imgsd.priority = img.priority - step // Afterimages decrease in sprpriority over time

			// Add to list
			sys.spriteList.add(&imgsd)

			// Track number of afterimage sprites used by this player
			sys.afterImageCount[playerNo]++

			// Note: Afterimages don't cast shadows or reflections
		}
	}

	if rec || hitpause && ai.ignorehitpause {
		ai.recAfterImg(sd, hitpause)
	}
}
// end of copy

func (c *Char) cueDraw() {
// char.go 12885-12901, 12915-12915, 12922-12925, 12927-12933, 12935-12935, 12963-12966, 12968-12981, 13001-13018: Char.cueDraw, the picture and the afterimages
	// Add char sprite
	if c.anim != nil {
		pos := [2]float32{c.interPos[0]*c.localscl + c.offsetX()*c.localscl,
			c.interPos[1]*c.localscl + c.offsetY()*c.localscl}

		// Calculate base scale
		// The scale that exists even in a blank slate character
		basescale := [2]float32{
			(320 / c.localcoord) * c.zScale * c.facing,
			(320 / c.localcoord) * c.zScale,
		}

		// Calculate draw scale
		drawscale := [2]float32{
			basescale[0] * c.size.xscale * c.angleDrawScale[0],
			basescale[1] * c.size.yscale * c.angleDrawScale[1],
		}

		anglerot := c.anglerot

		if c.facing < 0 {
			anglerot[0] *= -1
			anglerot[2] *= -1
		}

		rot := c.rot

		if c.csf(CSF_angledraw) {
			rot.angle = anglerot[0]
			rot.xangle = anglerot[1]
			rot.yangle = anglerot[2]
		}

		rec := sys.tickNextFrame() && c.acttmp > 0

		anim := c.anim
		if c.animNo >= 0 && c.anim.spr == nil && c.animBackup != nil {
			anim = c.animBackup
		}

		// Prepare sprite data
		charSD := newSpriteData()
		charSD.anim = anim
		charSD.pfx = c.getPalfx()
		charSD.pos = pos
		charSD.scl = drawscale
		charSD.trans = c.trans
		charSD.alpha = c.alpha
		charSD.layerno = c.layerNo
		charSD.priority = c.sprPriority + int32(c.pos[2]*c.localscl)
		charSD.under = c.asf(ASF_drawunder)
		charSD.rot = rot
		charSD.undarken = c.ignoreDarkenTime > 0
		charSD.facing = c.facing

		// Record afterimage
		if c.aimg != nil {
			if c.aimg.isActive() {
				c.aimg.recAndCue(charSD, c.playerNo, rec, sys.tickNextFrame() && c.hitPause())
			} else {
				c.aimg = nil
			}
		}

		// Hitshake effect
		if c.ghv.hitshaketime > 0 && c.ss.time&1 != 0 {
			charSD.pos[0] -= c.facing
		}

		if !c.asf(ASF_invisible) {

			// Add sprite to the appropriate layer's drawlist
			sys.spriteList.add(charSD)
// end of copy
		}
	}
}
