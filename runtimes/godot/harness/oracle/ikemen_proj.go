// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, src/system.go and src/anim.go, at the lines named before each part, under IKEMEN
// GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports them (vibugen_runtime/core/projectile.gd, entity.gd and
// world.gd); the oracle links them as they are. A function copied in parts leaves out what only IKEMEN GO's own parameters reach, and
// says so.

package main

import (
	"fmt"
	"math"
	"strings"
)

// char.go 2400-2407: ProjStatus
type ProjStatus int32

const (
	ProjActive ProjStatus = iota
	ProjHit               // Note: Only happens after all hits connect
	ProjCancel
	ProjRem
)

// char.go 3061-3067: ProjContact
type ProjContact int32

const (
	PC_Hit ProjContact = iota
	PC_Guarded
	PC_Cancel
)

// char.go 2409-2487: Projectile, newProjectile and clear
type Projectile struct {
	playerno        int
	ownerId         int32
	id              int32
	status          ProjStatus
	hitdef          HitDef
	animNo          int32
	anim_ffx        string
	hitanim         int32
	hitanim_ffx     string
	remanim         int32
	remanim_ffx     string
	cancelanim      int32
	cancelanim_ffx  string
	scale           [2]float32
	anglerot        [3]float32
	rot             Rotation
	projection      Projection
	fLength         float32
	clsnScale       [2]float32
	clsnAngle       float32
	zScale          float32
	remove          bool
	removetime      int32
	velocity        [3]float32
	remvelocity     [3]float32
	accel           [3]float32
	velmul          [3]float32
	hits            int32
	totalhits       int32
	misstime        int32
	priority        int32
	priorityPoints  int32
	sprpriority     int32
	layerno         int32
	edgebound       int32
	stagebound      int32
	heightbound     [2]int32
	depthbound      int32
	pos             [3]float32
	interPos        [3]float32
	facing          float32
	removefacing    float32
	shadow          [3]int32
	reflection      int32
	supermovetime   int32
	pausemovetime   int32
	anim            *Animation
	curmisstime     int32
	hitpause        int32
	oldPos          [3]float32
	newPos          [3]float32
	aimg            *AfterImage
	palfx           *PalFX
	window          [4]float32
	xshear          float32
	localscl        float32
	localcoord      float32
	parentAttackMul [4]float32
	platform        bool
	platformWidth   [2]float32
	platformHeight  [2]float32
	platformAngle   float32
	platformFence   bool
	freezeflag      bool
	contactflag     bool
	time            int32
	removeDone      bool
	customShader    CustomShader
	pauseBool       bool
}

func newProjectile() *Projectile {
	return &Projectile{}
}

func (p *Projectile) clear() {
	*p = Projectile{}
}

// char.go 2491-2574: initFromChar, setAllPos, isActive and pauseStatus
func (p *Projectile) initFromChar(c *Char) *Projectile {
	// Local scale exception
	localscl := c.localscl
	if c.minus == -2 || c.minus == -4 {
		localscl = 320 / c.localcoord
	}

	*p = Projectile{
		id:              0,
		status:          ProjActive,
		playerno:        c.playerNo,
		hitanim:         -1,
		remanim:         IErr,
		cancelanim:      IErr,
		scale:           [2]float32{1, 1},
		clsnScale:       [2]float32{1, 1},
		clsnAngle:       0,
		remove:          true,
		localscl:        localscl,
		localcoord:      c.localcoord,
		layerno:         c.layerNo,
		palfx:           c.getPalfx(),
		parentAttackMul: c.attackMul, // Projectile attackmul is decided upon its creation only
		removetime:      -1,
		velmul:          [3]float32{1, 1, 1},
		hits:            1,
		totalhits:       1,
		priority:        1,
		priorityPoints:  1,
		sprpriority:     3,
		edgebound:       int32(40 / localscl), // TODO: These probably need "originLocalscl"
		stagebound:      int32(40 / localscl),
		heightbound:     [2]int32{int32(-240 / localscl), int32(1 / localscl)},
		depthbound:      math.MaxInt32,
		facing:          1,
		//aimg:            *newAfterImage(),
		projection:    Projection_Orthographic,
		platformFence: true,
		reflection:    -1,
	}

	// Backward compatibility
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 &&
		c.stWgi().mugenver[0] == 1 && c.stWgi().mugenver[1] == 1 {
		p.projection = Projection_Perspective
	}

	// Determine ownership
	if c.canOwnProjectiles() {
		p.ownerId = c.id
	} else {
		p.ownerId = sys.chars[c.playerNo][0].id
	}

	// Initialize projectile Hitdef. Must be placed after its localscl is determined
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2087
	p.hitdef.reset(c, p)

	return p
}

func (p *Projectile) setAllPos(pos [3]float32) {
	p.pos = pos
	p.oldPos = pos
	p.newPos = pos
	p.interPos = pos
}

func (p *Projectile) isActive() bool {
	return p.status == ProjActive
}

func (p *Projectile) pauseStatus() bool {
	if sys.supertime > 0 {
		if p.supermovetime == 0 || p.supermovetime < -1 {
			return true
		}
	} else if sys.pausetime > 0 {
		if p.pausemovetime == 0 || p.pausemovetime < -1 {
			return true
		}
	}
	return false
}

// char.go 2576-2706: Projectile.update
func (p *Projectile) update() {
	if p.root().scf(SCF_disabled) {
		return
	}

	// Update the paused state
	// This used to be checked on every function call, which meant the same frame could have two values
	if sys.tickNextFrame() {
		p.pauseBool = p.pauseStatus()
	}

	// Check projectile removal conditions
	if sys.tickFrame() && !p.pauseBool && p.hitpause == 0 {
		// Check if timer has expired or boundaries were reached
		if p.status == ProjActive {
			if p.removetime == 0 ||
				p.removetime <= -2 && (p.anim == nil || p.anim.loopend) ||
				p.pos[0] < (sys.xmin-sys.screenleft())/p.localscl-float32(p.edgebound) ||
				p.pos[0] > (sys.xmax+sys.screenright())/p.localscl+float32(p.edgebound) ||
				p.velocity[0]*p.facing < 0 && p.pos[0] < sys.cam.XMin/p.localscl-float32(p.stagebound) ||
				p.velocity[0]*p.facing > 0 && p.pos[0] > sys.cam.XMax/p.localscl+float32(p.stagebound) ||
				p.velocity[1] > 0 && p.pos[1] > float32(p.heightbound[1]) ||
				p.velocity[1] < 0 && p.pos[1] < float32(p.heightbound[0]) ||
				p.pos[2] < (sys.zmin/p.localscl-float32(p.depthbound)) ||
				p.pos[2] > (sys.zmax/p.localscl+float32(p.depthbound)) {
				p.status = ProjRem
			}
		}

		// Handle active to removing transition
		if !p.removeDone {
			remove := true
			switch p.status {
			case ProjActive:
				remove = false
			case ProjHit:
				if p.hitanim != p.animNo || p.hitanim_ffx != p.anim_ffx {
					if p.hitanim == -1 {
						// Forcefully clear instead of reaching the fallback where invalid animation does nothing
						p.anim = nil
					} else if a := p.root().getSelfAnimSprite(p.hitanim, p.hitanim_ffx, true); a != nil {
						p.anim = a
					} else {
						sys.appendToConsole(p.warnChar().warn() + fmt.Sprintf("projectile with ID %v called invalid action %v%v", p.id, strings.ToUpper(p.hitanim_ffx), p.hitanim))
					}
				}
			case ProjCancel:
				if p.cancelanim != p.animNo || p.cancelanim_ffx != p.anim_ffx {
					if p.cancelanim == -1 {
						p.anim = nil
					} else if a := p.root().getSelfAnimSprite(p.cancelanim, p.cancelanim_ffx, true); a != nil {
						p.anim = a
					} else {
						sys.appendToConsole(p.warnChar().warn() + fmt.Sprintf("projectile with ID %v called invalid action %v%v", p.id, strings.ToUpper(p.cancelanim_ffx), p.cancelanim))
					}
				}
			case ProjRem:
				if p.remanim != p.animNo || p.remanim_ffx != p.anim_ffx {
					if p.remanim == -1 {
						p.anim = nil
					} else if a := p.root().getSelfAnimSprite(p.remanim, p.remanim_ffx, true); a != nil {
						p.anim = a
					} else {
						// In Mugen, if remanim is invalid the projectile will keep the current one
						// https://github.com/ikemen-engine/Ikemen-GO/issues/2584
						sys.appendToConsole(p.warnChar().warn() + fmt.Sprintf("projectile with ID %v called invalid action %v%v", p.id, strings.ToUpper(p.remanim_ffx), p.remanim))
					}
				}
			}

			// Active to removing transition
			if remove {
				p.removeDone = true
				if p.anim != nil {
					p.anim.UpdateSprite()
				}
				p.velocity = p.remvelocity
				p.accel = [3]float32{0, 0, 0}
				p.velmul = [3]float32{1, 1, 1}
				if p.facing != p.removefacing {
					p.velocity[0] *= -1
				}
				//p.animNo = -1 // Doesn't seem necessary now
				// In Mugen, projectiles can hit even after their removetime expires
				// https://github.com/ikemen-engine/Ikemen-GO/issues/1362
				//if p.hits >= 0 {
				//	p.hits = -1
				//}
			}
		}

		// Remove projectile once animation allows it
		if p.status != ProjActive {
			if p.anim != nil && (p.anim.totaltime <= 0 || p.anim.AnimTime() == 0) {
				p.anim = nil
			}
			if p.anim == nil { // && p.id >= 0 {
				p.id = IErr // ^p.id
			}
		}
	}

	if p.pauseBool || p.hitpause > 0 || p.freezeflag {
		p.setAllPos(p.pos)
		// There's a minor issue here where a projectile will lag behind one frame relative to Mugen if created during a pause
	} else {
		if sys.tickFrame() {
			p.pos = [...]float32{p.pos[0] + p.velocity[0]*p.facing, p.pos[1] + p.velocity[1], p.pos[2] + p.velocity[2]}
			p.interPos = [...]float32{p.pos[0], p.pos[1], p.pos[2]}
		}
		spd := sys.tickInterpolation()
		for i := 0; i < 3; i++ {
			p.interPos[i] = p.pos[i] - (p.pos[i]-p.oldPos[i])*(1-spd)
		}
		if sys.tickNextFrame() {
			p.oldPos = p.pos
			for i := range p.velocity {
				p.velocity[i] += p.accel[i]
				p.velocity[i] *= p.velmul[i]
			}
			if p.velocity[0] < 0 && p.animNo != -1 {
				p.facing *= -1
				p.velocity[0] *= -1
				p.accel[0] *= -1
			}
		}
	}

	// Update Z scale
	p.zScale = sys.updateZScale(p.pos[2], p.localscl)
}

// char.go 2708-2739: flagProjCancel and cancelHits
// Flag a projectile as cancelled
func (p *Projectile) flagProjCancel() {
	//p.hits = -2
	p.status = ProjCancel
	owner := p.owner()
	if owner != nil {
		owner.pctype = PC_Cancel
		owner.pctime = 0
		owner.pcid = p.id
	}
}

// This subtracts projectile hits when two projectiles clash
func (p *Projectile) cancelHits(opp *Projectile) {
	// Check priority
	if p.priorityPoints > opp.priorityPoints {
		p.priorityPoints--
	} else {
		p.hits--
	}
	// Flag as cancelled
	if p.hits <= 0 {
		p.flagProjCancel()
	}
	// Set hitpause
	// The surviving projectile has hitpause while the cancelled one doesn't
	if p.hits > 0 {
		p.hitpause = Max(0, p.hitdef.pausetime[0]) // -Btoi(c.gi().mugenver[0] == 0))
	} else {
		p.hitpause = 0
	}
}

// char.go 2741-2823: tradeDetection
// This function only checks if a projectile hits another projectile
func (p *Projectile) tradeDetection(playerNo, index int) {

	// Skip if this projectile can't trade at all
	// Projectiles can trade even if they are spawned with 0 hits
	if p.hits < 0 || !p.isActive() {
		return
	}

	// Skip if this projectile can't run a collision check at all
	if p.anim == nil || len(p.anim.frames) == 0 || p.anim.CurrentFrame().Clsn2 == nil {
		return
	}

	// Loop through all players starting from the current one
	// Previous players are skipped to prevent checking the same projectile pairs twice
	for i := playerNo; i < len(sys.chars) && p.hits >= 0; i++ {
		if len(sys.chars[i]) == 0 {
			continue
		}

		// If at parent's index, skip self and previously checked pairs
		// In Mugen, projectiles just never hit other projectiles from the same player
		startj := 0
		if i == playerNo {
			startj = index + 1
		}

		// Loop through their projectiles
		for j := startj; j < len(sys.projs[i]); j++ {
			pr := sys.projs[i][j]

			// Skip if other projectile can't trade
			if !pr.isActive() || pr.hits < 0 || pr.id < 0 {
				continue
			}

			// Skip if other projectile can't run collision check
			if pr.anim == nil || len(pr.anim.frames) == 0 || pr.anim.CurrentFrame().Clsn2 == nil {
				continue
			}

			// Teamside check for both projectiles
			if p.hitdef.affectteam != 0 && pr.hitdef.affectteam != 0 {
				friendly := p.hitdef.teamside == pr.hitdef.teamside
				if (p.hitdef.affectteam > 0 && pr.hitdef.affectteam > 0 && friendly) ||
					(p.hitdef.affectteam < 0 && pr.hitdef.affectteam < 0 && !friendly) {
					continue
				}
			}

			// Run Z axis check
			if !sys.zAxisOverlap(p.pos[2], p.hitdef.attack_depth[0], p.hitdef.attack_depth[1], p.localscl,
				pr.pos[2], pr.hitdef.attack_depth[0], pr.hitdef.attack_depth[1], pr.localscl) {
				continue
			}

			// Run Clsn check
			clsn1 := p.anim.CurrentFrame().Clsn2 // Projectiles trade with their Clsn2 only
			clsn2 := pr.anim.CurrentFrame().Clsn2
			if clsn1 != nil && clsn2 != nil {
				if sys.clsnOverlap(clsn1,
					[...]float32{p.clsnScale[0] * p.localscl, p.clsnScale[1] * p.localscl},
					[...]float32{p.pos[0] * p.localscl, p.pos[1] * p.localscl},
					p.facing,
					p.clsnAngle,
					clsn2,
					[...]float32{pr.clsnScale[0] * pr.localscl, pr.clsnScale[1] * pr.localscl},
					[...]float32{pr.pos[0] * pr.localscl, pr.pos[1] * pr.localscl},
					pr.facing,
					pr.clsnAngle) {
					// Subtract projectile hits from each other
					p.cancelHits(pr)
					pr.cancelHits(p)
					// Stop entire loop when out of projectile hits
					if p.hits < 0 {
						break
					}
				}
			}
		}
	}
}

// char.go 2825-2860, 2872-2878: Projectile.tick, without the shaders
func (p *Projectile) tick() {
	if p.root().scf(SCF_disabled) {
		return
	}

	if p.contactflag {
		p.contactflag = false
		// Projectile hitpause should maybe be set in this place instead of using "(p.hitpause <= 0 || p.contactflag)" for hit checking
		p.curmisstime = Max(0, p.misstime)
		if p.hits >= 0 {
			p.hits--
			// Disabling projRemove blocks this state transition
			// The projectile will still be considered active for all effects and purposes
			if p.hits <= 0 && p.remove {
				p.status = ProjHit
				//p.hitpause = 0 // This doesn't seem accurate to Mugen
			}
		}
		p.hitdef.air_juggle = 0
	}

	if !p.pauseBool {
		if p.hitpause <= 0 {
			p.time++ // Only used in ProjVar currently
			if p.removetime > 0 {
				p.removetime--
			}
			if p.curmisstime > 0 {
				p.curmisstime--
			}
			if p.supermovetime > 0 {
				p.supermovetime--
			}
			if p.pausemovetime > 0 {
				p.pausemovetime--
			}

			p.freezeflag = false
		} else {
			p.hitpause--
			p.freezeflag = true // This flag makes projectiles halt in place between multiple hits
		}
	}
}

// char.go 2880-2895, 2915-2938, 2964-2976, 2978-2979, 2993-2994: Projectile.cueDraw, without the boxes shown, the rotation and the window, the shaders, the afterimage and the shadow
func (p *Projectile) cueDraw() {
	// Nothing to draw here. Not even debug
	if p.anim == nil {
		return
	}
	if p.root().scf(SCF_disabled) {
		return
	}

	isPaused := p.hitpause > 0 || p.pauseBool

	// TODO: Gating UpdateSprite() during pauses makes it go out of sync with the animation data
	// In the case of projectiles this can be seen with Clsn display
	if !isPaused && sys.tickFrame() {
		p.anim.UpdateSprite()
	}

	if sys.tickNextFrame() && !isPaused {
		p.anim.Action() // TODO: Placing this in cueDraw is a bit unusual. Confirm if it's right
	}

	// Set position
	pos := [2]float32{p.interPos[0] * p.localscl, p.interPos[1] * p.localscl}

	// Calculate base scale
	// Mugen uses "p.localscl" instead of "320 / p.localcoord" but that makes the scale jump in custom states of different localcoord
	basescale := [2]float32{
		(320 / p.localcoord) * p.zScale * p.facing,
		(320 / p.localcoord) * p.zScale,
	}

	// Calculate draw scale
	drawscale := [2]float32{
		basescale[0] * p.scale[0],
		basescale[1] * p.scale[1],
	}

	// Apply Z axis perspective
	if sys.zEnabled() {
		pos = sys.drawposXYfromZ(pos, p.localscl, p.interPos[2], p.zScale)
	}

	// Fetch owner once
	owner := p.owner()

	// Prepare sprite data
	sd := newSpriteData()
	sd.anim = p.anim
	sd.pfx = p.palfx
	sd.pos = pos
	sd.scl = drawscale
	sd.trans = TT_default
	sd.alpha = [2]int32{-1, 0}
	sd.layerno = p.layerno
	sd.priority = p.sprpriority + int32(p.pos[2]*p.localscl)

	sd.undarken = owner != nil && owner.ignoreDarkenTime > 0
	sd.facing = p.facing

	// Add sprite to the appropriate layer's drawlist
	sys.spriteList.add(sd)
// end of copy
}

// char.go 3036-3051: root, owner and warnChar
func (p *Projectile) root() *Char {
	return sys.chars[p.playerno][0]
}

// Not "parent()" because a projectile is not always owned by the char that spawned it
func (p *Projectile) owner() *Char {
	return sys.playerID(p.ownerId)
}

// Used to print an error message from the owner if possible, or the root otherwise
func (p *Projectile) warnChar() *Char {
	if c := p.owner(); c != nil {
		return c
	}
	return p.root()
}

// char.go 5943-5966: numProj and numProjID
func (c *Char) numProj() int32 {
	projs := c.getMultipleProjs(-1, -1, false)
	total := int32(len(projs))

	return total
}

func (c *Char) numProjID(pid BytecodeValue) BytecodeValue {
	if pid.IsUndefined() {
		return BytecodeUndefined()
	}

	// Validate ID
	id := pid.ToI()
	if id < 0 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("negative projID %v clamped to 0", id))
		id = 0
	}

	projs := c.getMultipleProjs(id, -1, false)
	total := int32(len(projs))

	return BytecodeInt(total)
}

// char.go 6046-6085: canOwnProjectiles and the triggers of the contact times
func (c *Char) canOwnProjectiles() bool {
	return c.helperIndex == 0 || c.ownProjectile
}

func (c *Char) projTimeTrigger(pid BytecodeValue, match func(ProjContact) bool) BytecodeValue {
	if pid.IsUndefined() {
		return BytecodeUndefined()
	}
	id := pid.ToI()

	if !c.canOwnProjectiles() || (id > 0 && id != c.pcid) || !match(c.pctype) {
		return BytecodeInt(-1)
	}

	return BytecodeInt(c.pctime)
}

func (c *Char) projCancelTime(pid BytecodeValue) BytecodeValue {
	return c.projTimeTrigger(pid, func(pc ProjContact) bool {
		return pc == PC_Cancel
	})
}

func (c *Char) projContactTime(pid BytecodeValue) BytecodeValue {
	return c.projTimeTrigger(pid, func(pc ProjContact) bool {
		return pc != PC_Cancel
	})
}

func (c *Char) projGuardedTime(pid BytecodeValue) BytecodeValue {
	return c.projTimeTrigger(pid, func(pc ProjContact) bool {
		return pc == PC_Guarded
	})
}

func (c *Char) projHitTime(pid BytecodeValue) BytecodeValue {
	return c.projTimeTrigger(pid, func(pc ProjContact) bool {
		return pc == PC_Hit
	})
}

// char.go 6951-7008: helperPos
func (c *Char) helperPos(pt PosType, pos [3]float32, facing int32,
	dstFacing *float32, localscl float32, isProj bool) (p [3]float32) {
	if facing < 0 {
		*dstFacing *= -1
	}
	switch pt {
	case PT_P1:
		p[0] = c.pos[0]*(c.localscl/localscl) + pos[0]*c.facing
		p[1] = c.pos[1]*(c.localscl/localscl) + pos[1]
		p[2] = c.pos[2]*(c.localscl/localscl) + pos[2]
		*dstFacing *= c.facing
	case PT_P2:
		if p2 := c.p2(); p2 != nil {
			p[0] = p2.pos[0]*(p2.localscl/localscl) + pos[0]*p2.facing
			p[1] = p2.pos[1]*(p2.localscl/localscl) + pos[1]
			p[2] = p2.pos[2]*(p2.localscl/localscl) + pos[2]
			if isProj {
				*dstFacing *= c.facing
			} else {
				*dstFacing *= p2.facing
			}
		}
	case PT_Front, PT_Back:
		if c.facing > 0 && pt == PT_Front || c.facing < 0 && pt == PT_Back {
			p[0] = c.rightEdge() * (c.localscl / localscl)
		} else {
			p[0] = c.leftEdge() * (c.localscl / localscl)
		}
		if c.facing > 0 {
			p[0] += pos[0]
		} else {
			p[0] -= pos[0]
		}
		p[1] = pos[1]
		p[2] = pos[2]
		*dstFacing *= c.facing
	case PT_Left:
		p[0] = c.leftEdge()*(c.localscl/localscl) + pos[0]
		p[1] = pos[1]
		if isProj {
			*dstFacing *= c.facing
		}
		p[2] = pos[2]
	case PT_Right:
		p[0] = c.rightEdge()*(c.localscl/localscl) + pos[0]
		p[1] = pos[1]
		if isProj {
			*dstFacing *= c.facing
		}
		p[2] = pos[2]
	case PT_None:
		p = [3]float32{pos[0], pos[1], pos[2]}
		if isProj {
			*dstFacing *= c.facing
		}
	}
	return
}

// char.go 7299-7303: getSelfAnimSprite
func (c *Char) getSelfAnimSprite(animNo int32, ffx string, ownpal bool) *Animation {
	a := c.getAnimSprite(animNo, c.playerNo, c.playerNo, ffx, ownpal)

	return a
}

// char.go 7555-7654: spawnProjectile and commitProjectile
// Always appends to preserve insertion order
func (c *Char) spawnProjectile() *Projectile {
	playerProjs := &sys.projs[c.playerNo]

	// Check projectile limit
	if len(*playerProjs) >= sys.cfg.Config.ProjectileMax {
		root := sys.chars[c.playerNo][0]
		sys.appendToConsole(root.warn() + fmt.Sprintf("Reached limit of %v projectiles. New projectile creation skipped", sys.cfg.Config.ProjectileMax))
		return nil
	}

	// Recover a ghosted projectile or make a new one
	p := RecoverOrAppend(playerProjs, func(p *Projectile) { p.clear() }, newProjectile)

	p.initFromChar(c)

	return p
}

// Run final setup before projectile goes live
func (c *Char) commitProjectile(p *Projectile, pt PosType, offx, offy, offz float32,
	op bool, rpg, rpn int32, clsnscale bool) {
	// Validate projID
	if p.id < 0 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("negative projID %v clamped to 0", p.id))
		p.id = 0
	}

	// Set starting position
	pos := c.helperPos(pt, [3]float32{offx, offy, offz}, 1, &p.facing, p.localscl, true)
	p.setAllPos([3]float32{pos[0], pos[1], pos[2]})

	// Clamp negative animations
	if p.animNo < -2 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Illegal projanim: %v", p.animNo))
		p.animNo = 0
	}
	if p.hitanim < -2 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Illegal projhitanim: %v", p.hitanim))
		p.hitanim = 0
	}
	if p.remanim < -2 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Illegal projremanim: %v", p.remanim))
		p.remanim = 0
	}
	if p.cancelanim < -2 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("Illegal projcancelanim: %v", p.cancelanim))
		p.cancelanim = 0
	}

	// Get animation with sprite context
	p.anim = c.getSelfAnimSprite(p.animNo, p.anim_ffx, true)

	if p.anim == nil && c.anim != nil {
		// TODO: If Ikemenversion, the invalid animation probably ought to make the projectile disappear
		sys.appendToConsole(p.warnChar().warn() + fmt.Sprintf("projectile with ID %v called invalid action %v%v", p.id, strings.ToUpper(p.anim_ffx), p.animNo))
		// The Mugen fallback is to copy the character's current animation
		p.anim = &Animation{}
		*p.anim = *c.anim
		p.anim.SetAnimElem(1, 0)
		p.animNo = c.animNo
	}

	// Save total hits for later use
	p.totalhits = p.hits

	// Use "doscale" if applicable
	if c.size.proj.doscale != 0 {
		p.scale[0] *= c.size.xscale
		p.scale[1] *= c.size.yscale
	}

	// Default Clsn scale
	if !clsnscale {
		p.clsnScale = c.clsnBaseScale
	}

	// Backward compatibility
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		p.hitdef.chainid = -1
		p.hitdef.nochainid = [8]int32{-1, -1, -1, -1, -1, -1, -1, -1}
	}

	// Facing handling
	p.removefacing = c.facing
	if p.velocity[0] < 0 {
		p.facing *= -1
		p.velocity[0] *= -1
		p.accel[0] *= -1
	}

	// Ownpal
	if op {
		remap := make([]int, len(p.palfx.remap))
		copy(remap, p.palfx.remap)
		p.palfx = newPalFX()
		p.palfx.remap = remap
		c.forceRemapPal(p.palfx, [...]int32{rpg, rpn})
	}
}

// char.go 7663-7704: getMultipleProjs
// Get multiple projectiles for ModifyProjectile, etc
func (c *Char) getMultipleProjs(id int32, idx int, log bool) (projs []*Projectile) {
	// Fast path for helpers that cannot own projectiles
	if !c.canOwnProjectiles() {
		return nil
	}

	// No use searching if index is impossible
	if len(sys.projs[c.playerNo]) > 0 && idx < len(sys.projs[c.playerNo]) {
		// Filter projectiles with the specified ID
		matchCount := 0
		for _, p := range sys.projs[c.playerNo] {
			// Filter by owner ID
			if p.ownerId != c.id {
				continue
			}
			if (id < 0 || p.id == id) && p.isActive() {
				if idx >= 0 {
					// Count the matches but only return one
					if matchCount == idx {
						return []*Projectile{p}
					}
				} else {
					// Append all matches
					projs = append(projs, p)
				}
				matchCount++
			}
		}

		// Return all matches
		if len(projs) > 0 {
			return projs
		}
	}

	// No valid projectiles found
	if log {
		sys.appendToConsole(c.warn() + fmt.Sprintf("found no projectile with ID %v and index %v", id, idx))
	}
	return nil
}

// char.go 10293-10384: projClsnCheck and projClsnCheckSingle
func (c *Char) projClsnCheck(p *Projectile, cbox, pbox int32) bool {
	// Safety checks
	if p.anim == nil || c.curFrame == nil || c.scf(SCF_standby) || c.scf(SCF_disabled) {
		return false
	}

	// Clsnproxies do not hit nor get hit themselves. They act as extensions of their parent's clsn boxes.
	if c.isclsnproxy {
		return false
	}

	// Get char and its proxies
	var charTotal []*Char
	if cbox == 3 {
		charTotal = []*Char{c} // Except if size box
	} else {
		charTotal = c.flattenClsnProxies()
	}

	// Loop through all characters and check collision
	for _, charSingle := range charTotal {
		if charSingle.projClsnCheckSingle(p, cbox, pbox) {
			return true
		}
	}

	return false
}

func (c *Char) projClsnCheckSingle(p *Projectile, cbox, pbox int32) bool {
	// Safety checks
	if p.anim == nil || c.scf(SCF_standby) || c.scf(SCF_disabled) {
		return false
	}

	// Get projectile animation frame
	frm := p.anim.CurrentFrame()
	if frm == nil {
		return false
	}

	// Projectiles trade with their Clsn2 only
	if c.asf(ASF_projtypecollision) {
		cbox, pbox = 2, 2
	}

	// Required boxes not found
	reqtype := p.hitdef.p2clsnrequire
	if reqtype > 0 {
		if (reqtype == 1 || reqtype == 2) && len(c.getClsn(reqtype)) == 0 {
			return false
		}
	}

	// Fetch projectile boxes
	var clsn1 [][4]float32

	if pbox == 2 {
		clsn1 = frm.Clsn2
	} else {
		clsn1 = frm.Clsn1
	}

	// Fetch character boxes
	clsn2 := c.getClsn(cbox)

	if len(clsn1) == 0 || len(clsn2) == 0 {
		return false
	}

	// Exceptions for size boxes as they don't rescale or rotate
	charscale := c.clsnScale
	charangle := c.clsnAngle
	if cbox == 3 {
		charscale = [2]float32{c.localscl, c.localscl}
		charangle = 0
	}

	return sys.clsnOverlap(
		clsn1,
		[...]float32{p.clsnScale[0] * p.localscl * p.zScale, p.clsnScale[1] * p.localscl * p.zScale},
		[...]float32{p.pos[0] * p.localscl, p.pos[1] * p.localscl},
		p.facing,
		p.clsnAngle,
		clsn2,
		charscale,
		[...]float32{c.pos[0]*c.localscl + c.offsetX()*c.localscl,
			c.pos[1]*c.localscl + c.offsetY()*c.localscl},
		c.facing,
		charangle,
	)
}

// char.go 13658-13844: hitDetectionProjectile
// Check projectile vs player hits
func (cl *CharList) hitDetectionProjectile(getter *Char) {

	// Stop outer loop if enemy is disabled
	if getter.scf(SCF_standby) || getter.scf(SCF_disabled) {
		return
	}

	for i := range sys.projs {
		// Skip if this player number has no projectiles
		if len(sys.projs[i]) == 0 {
			continue
		}

		ap_projhit := false

		// Save root's atktmp var so we can temporarily modify it
		// Maybe this is no longer necessary
		//orgatktmp := c.atktmp
		//c.atktmp = -1

		for j := range sys.projs[i] {
			p := sys.projs[i][j]

			// Skip if projectile can't hit
			if p.hits <= 0 {
				continue
			}

			c := p.owner()

			// Skip if owner has been destroyed
			// In this case the projectile still travels and interacts with other projectiles, but can't interact with players
			if c == nil {
				continue
			}

			// In Mugen, projectiles couldn't hit their root even with the proper affectteam
			if i == getter.playerNo && getter.helperIndex == 0 &&
				(getter.teamside == p.hitdef.teamside) && !p.platform {
				continue
			}

			// Teamside check
			// Since the teamside parameter is new to Ikemen, we can make that one allow the projectile to hit the root
			if p.hitdef.affectteam != 0 &&
				((getter.teamside != p.hitdef.teamside) != (p.hitdef.affectteam > 0) ||
					(getter.teamside == p.hitdef.teamside) != (p.hitdef.affectteam < 0)) {
				continue
			}

			// Projectile guard distance check
			distX := (getter.pos[0]*getter.localscl - (p.pos[0])*p.localscl) * p.facing
			distY := (getter.pos[1]*getter.localscl - (p.pos[1])*p.localscl)
			distZ := (getter.pos[2]*getter.localscl - (p.pos[2])*p.localscl)

			if !p.platform && p.hitdef.attr > 0 { // https://github.com/ikemen-engine/Ikemen-GO/issues/1445
				var inguardx, inguardy, inguardz bool

				// Check X distance
				inguardx = distX < p.hitdef.guard_dist_x[0]*p.localscl &&
					distX > -p.hitdef.guard_dist_x[1]*p.localscl

				// Check Y distance
				if distY == 0 { // Compatibility safeguard
					inguardy = true
				} else {
					inguardy = distY > -p.hitdef.guard_dist_y[0]*p.localscl &&
						distY < p.hitdef.guard_dist_y[1]*p.localscl
				}

				// Check Z distance
				if distZ == 0 { // Compatibility safeguard
					inguardz = true
				} else {
					inguardz = distZ > -p.hitdef.guard_dist_z[0]*p.localscl &&
						distZ < p.hitdef.guard_dist_z[1]*p.localscl
				}

				// Set flag
				if inguardx && inguardy && inguardz {
					getter.inguarddist = true
				}
			}

			if p.platform {
				// Check if the character is above the platform's surface
				if getter.pos[1]*getter.localscl-getter.vel[1]*getter.localscl <= (p.pos[1]+p.platformHeight[1])*p.localscl &&
					getter.platformPosY*getter.localscl >= (p.pos[1]+p.platformHeight[0])*p.localscl {
					angleSinValue := float32(math.Sin(float64(p.platformAngle) / 180 * math.Pi))
					angleCosValue := float32(math.Cos(float64(p.platformAngle) / 180 * math.Pi))
					oldDistX := (getter.oldPos[0]*getter.localscl - (p.pos[0])*p.localscl) * p.facing
					onPlatform := func(protrude bool) {
						getter.platformPosY = ((p.pos[1]+p.platformHeight[0]+p.velocity[1])*p.localscl - angleSinValue*(oldDistX/angleCosValue)) / getter.localscl
						getter.groundAngle = p.platformAngle
						// Condition when the character is on the platform
						if getter.ss.stateType != ST_A {
							getter.pos[0] += p.velocity[0] * p.facing * (p.localscl / getter.localscl)
							getter.pos[1] += p.velocity[1] * (p.localscl / getter.localscl)
							if protrude {
								if p.facing > 0 {
									getter.xPlatformBound((p.pos[0]+p.velocity[0]*2*p.facing+p.platformWidth[0]*angleCosValue*p.facing)*p.localscl, (p.pos[0]-p.velocity[0]*2*p.facing+p.platformWidth[1]*angleCosValue*p.facing)*p.localscl)
								} else {
									getter.xPlatformBound((p.pos[0]-p.velocity[0]*2*p.facing+p.platformWidth[1]*angleCosValue*p.facing)*p.localscl, (p.pos[0]+p.velocity[0]*2*p.facing+p.platformWidth[0]*angleCosValue*p.facing)*p.localscl)
								}
							}
						}
					}
					if distX >= (p.platformWidth[0]*angleCosValue)*p.localscl && distX <= (p.platformWidth[1]*angleCosValue)*p.localscl {
						onPlatform(false)
					} else if p.platformFence && oldDistX >= (p.platformWidth[0]*angleCosValue)*p.localscl &&
						oldDistX <= (p.platformWidth[1]*angleCosValue)*p.localscl {
						onPlatform(true)
					}
				}
			}

			// Cancel a projectile with hitflag P
			if getter.atktmp != 0 && (getter.hitdef.affectteam == 0 ||
				(p.hitdef.teamside != getter.teamside) == (getter.hitdef.affectteam > 0)) &&
				getter.hitdef.hitflag&int32(HF_P) != 0 &&
				getter.projClsnCheck(p, 1, 2) &&
				sys.zAxisOverlap(getter.pos[2], getter.hitdef.attack_depth[0], getter.hitdef.attack_depth[1], getter.localscl,
					p.pos[2], p.hitdef.attack_depth[0], p.hitdef.attack_depth[1], p.localscl) {
				if getter.hitdef.p1stateno >= 0 && getter.stateChange1(getter.hitdef.p1stateno, getter.hitdef.statePN) {
					getter.setCtrl(false)
				}
				p.flagProjCancel()
				getter.hitdefContact = true
				//getter.mhv.frame = true // Doesn't make sense to flag it when cancelling a projectile
				continue
			}

			// Projectile juggling is a little different from player juggling
			// In Mugen, they check juggle points even if the enemy is not yet a target or even falling at all
			// IkemenVersion once again makes the logic more consistent
			canjuggle := false
			if c.asf(ASF_nojugglecheck) ||
				(c.gi().ikemenver[0] != 0 || c.gi().ikemenver[1] != 0) && getter.hittmp < 2 ||
				p.hitdef.air_juggle <= getter.ghv.getJuggle(c.id, c.gi().data.airjuggle) {
				canjuggle = true
			}

			if canjuggle && !(getter.stchtmp && (getter.csf(CSF_gethit) || getter.acttmp > 0)) &&
				(!ap_projhit || p.hitdef.attr&int32(AT_AP) == 0) &&
				(p.hitpause <= 0 || p.contactflag) && p.curmisstime <= 0 && p.hitdef.hitonce >= 0 &&
				getter.hittableByChar(c, &p.hitdef, ST_N, true) {

				// Save enemy's hittmp var so we can temporarily modify it
				// Maybe this is no longer necessary
				//orghittmp := getter.hittmp
				//if getter.csf(CSF_gethit) {
				//	getter.hittmp = int8(Btoi(getter.ghv.fallflag)) + 1
				//}

				if getter.projClsnCheck(p, p.hitdef.p2clsncheck, 1) &&
					sys.zAxisOverlap(p.pos[2], p.hitdef.attack_depth[0], p.hitdef.attack_depth[1], p.localscl,
						getter.pos[2], getter.sizeDepth[0], getter.sizeDepth[1], getter.localscl) {

					if hitResult := c.hitResultCheck(getter, p); hitResult != 0 {

						p.contactflag = true
						if Abs(hitResult) == 1 {
							c.pctype = PC_Hit
							p.hitpause = Max(0, p.hitdef.pausetime[0]-Btoi(c.gi().mugenver[0] == 0)) // Winmugen projectiles are 1 frame short on hitpauses
						} else {
							c.pctype = PC_Guarded
							p.hitpause = Max(0, p.hitdef.guard_pausetime[0]-Btoi(c.gi().mugenver[0] == 0))
						}
						c.pctime = 0
						c.pcid = p.id
					}
					// This flag prevents multiple projectiles from the same player from hitting in the same frame
					// In Mugen, projectiles (sctrl) give 1F of projectile invincibility to the getter instead. This timer persists during (super)pause
					if p.hitdef.attr&int32(AT_AP) != 0 {
						ap_projhit = true
					}
				}
				// Restore enemy's hittmp var
				//getter.hittmp = orghittmp
			}
		}

		// Restore root's atktmp var
		//c.atktmp = orgatktmp
	}
}

// system.go 3011-3045: projectileUpdate and projectilePrune
// Update all projectiles for all players
func (s *System) projectileUpdate() {
	// Because sys.projs has actual values rather than pointers like sys.chars does, it's important to not copy its contents with range
	// https://github.com/ikemen-engine/Ikemen-GO/discussions/1707
	// Update: Projectiles now work based on pointers, so we can go back to old loop format
	for i := range s.projs {
		for _, p := range s.projs[i] {
			p.update()
		}
	}

	// Cleanup
	for i := range s.projs {
		s.projectilePrune(i)
	}
}

// Remove a player's inactive projectiles
// This method avoids pointer duplication bugs caused by the old "tempSlice" method
func (s *System) projectilePrune(pn int) {
	playerProjs := s.projs[pn]
	writeIdx := 0

	for j := 0; j < len(playerProjs); j++ {
		// Keep only valid projectiles
		if playerProjs[j].id >= 0 {
			// Stable swap. Move live projectiles forward while respecting the original order
			playerProjs[writeIdx], playerProjs[j] = playerProjs[j], playerProjs[writeIdx]
			writeIdx++
		}
	}

	// Shrink the slice to the new length
	s.projs[pn] = playerProjs[:writeIdx]
}

// anim.go 573-578: CurrentFrame
func (a *Animation) CurrentFrame() *AnimFrame {
	if len(a.frames) == 0 {
		return nil
	}
	return a.curFrame()
}
