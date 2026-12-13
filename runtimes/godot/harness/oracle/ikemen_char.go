// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, src/system.go and src/common.go, at the lines named before each
// part, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these; the oracle
// links them as they are.

package main

import (
	"fmt"
	"math"
	"sort"
)

// char.go 5100-5120: Char.enemy
func (c *Char) enemy(n int32) *Char {
	if n < 0 {
		sys.appendToConsole(c.warn() + fmt.Sprintf("has no enemy with index %v", n))
		return nil
	}

	// Iterate until nth enemy
	var count int32
	for _, e := range sys.chars {
		if len(e) > 0 && e[0] != nil && c.isEnemyOf(e[0]) {
			if count == n {
				return e[0]
			}
			count++
		}
	}

	// No enemy found
	sys.appendToConsole(c.warn() + fmt.Sprintf("has no enemy with index %v", n))
	return nil
}

// char.go 5178-5198: Char.isEnemyOf
func (c *Char) isEnemyOf(e *Char) bool {
	// Disabled players
	if e.scf(SCF_disabled) {
		return false
	}
	// Neutral players or partners
	if e.teamside < 0 || e.teamside == c.teamside {
		return false
	}
	// Standby enemies
	if e.scf(SCF_standby) {
		return false
	}
	// KO special ignore flag
	// TODO: This flag is obsolete in Tag. For Simul, we could either re-enable it or tag out KO players via ZSS
	//if sys.roundState() == 2 && e.scf(SCF_over_ko) && c.gi().constants["default.ignoredefeatedenemies"] != 0 {
	//	return false
	//}
	// Else a valid enemy
	return true
}

// char.go 5573-5575: Char.isPlayerType
func (c *Char) isPlayerType() bool {
	return c.helperIndex == 0 || c.helperType == 2
}

// char.go 7467-7483: Char.setPosX
func (c *Char) setPosX(x float32, all bool) {
	// We do this because Mugen is very sensitive to enemy position changes
	// Perhaps what it does is only calculate who "enemynear" is when the trigger is called?
	// "P2" enemy reference is less sensitive than this however, and seems to update only once per frame
	if c.pos[0] != x {
		if c.isPlayerType() {
			sys.charList.enemyNearChanged = true
		} else {
			c.enemyNearP2Clear()
		}
		c.pos[0] = x
	}

	if all {
		c.oldPos[0], c.interPos[0] = x, x
	}
}

// char.go 7485-7491: Char.setPosY
func (c *Char) setPosY(y float32, all bool) { // This function mostly exists right now so we don't forget to use the other two
	c.pos[1] = y

	if all {
		c.oldPos[1], c.interPos[1] = y, y
	}
}

// char.go 7493-7507: Char.setPosZ
func (c *Char) setPosZ(z float32, all bool) {
	// Z distance is also factored into enemy near lists
	if c.pos[2] != z {
		if c.isPlayerType() {
			sys.charList.enemyNearChanged = true
		} else {
			c.enemyNearP2Clear()
		}
		c.pos[2] = z
	}

	if all {
		c.oldPos[2], c.interPos[2] = z, z
	}
}

// char.go 9718-9790: Char.checkCornerPush
func (c *Char) checkCornerPush() (pushDist float32, pushMul float32) {
	// Default to no change
	pushDist = 0
	pushMul = 1

	// In Mugen cornerpush is disabled during a superpause (but not during a regular pause)
	if c.mhv.cornerpush_veloff == 0 || sys.supertime != 0 {
		return
	}

	// Find a valid reference char for the cornerpush
	// We check helpers as well because player type helpers can trigger cornerpush
	// Loop backwards so we use the last valid target as reference, as is usually the case
	var anyFound bool
	for i := len(sys.charList.runOrder) - 1; i >= 0; i-- {
		getter := sys.charList.runOrder[i]

		// Must be player type and hit physically by this char
		if !getter.isPlayerType() || getter.ss.moveType != MT_H || getter.ghv.playerid != c.id || getter.ghv.projid >= 0 {
			continue
		}

		// At least one valid player was already found, even if not cornered
		anyFound = true

		// Most fighting games indirectly check hitshaketime here
		// Mugen doesn't so for instance during a trade the cornerpush will be applied immediately
		// TODO: Maybe this version check is overzealous considering the rest of the code is already a bit different from Mugen anyway
		if (c.stWgi().ikemenver[0] != 0 || c.stWgi().ikemenver[1] != 0) && getter.ghv.hitshaketime > 0 {
			continue
		}

		// Determine friction based on enemy
		// Mugen characters use hardcoded friction while Ikemen characters use the target's friction
		if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
			pushMul = 0.7
		} else {
			if getter.ss.stateType == ST_C || getter.ss.stateType == ST_L {
				pushMul = getter.getCrouchFriction()
			} else {
				pushMul = getter.getStandFriction()
			}
		}

		// Apply cornerpush only if the target is cornered and actually confined to the screen
		// In WinMugen, the threshold for corner push to happen is 4 pixels from the corner
		// In Mugen 1.0 and 1.1 this threshold is bugged, varying with game resolution
		// In Ikemen, this threshold is obsolete
		getterNextPos := (getter.pos[0] + getter.vel[0]*getter.facing) * getter.localscl
		getterCornered := getterNextPos <= sys.xmin || getterNextPos >= sys.xmax

		if !getterCornered || !getter.trackableByCamera() || !getter.csf(CSF_screenbound) {
			continue
		}

		// Determine distance based on current MoveHitVar value
		// NoCornerPush only disables the effect of cornerpush. The variable still persists and friction is still applied to it
		if !c.asf(ASF_nocornerpush) {
			pushDist = c.mhv.cornerpush_veloff
		}

		// All checks passed so end the loop
		return
	}

	// Signal a reset if no target was found at all
	if !anyFound {
		pushDist = 0
		pushMul = 0
	}

	return
}

// char.go 9793-9867: Char.posUpdate
func (c *Char) posUpdate() {
	// Check cornerpush
	pushDist, pushMul := c.checkCornerPush()

	// Check if character is bound
	nobind := [3]bool{c.bindTime == 0 || math.IsNaN(float64(c.bindPos[0])),
		c.bindTime == 0 || math.IsNaN(float64(c.bindPos[1])),
		c.bindTime == 0 || math.IsNaN(float64(c.bindPos[2]))}
	for i := range nobind {
		if nobind[i] {
			c.oldPos[i], c.interPos[i] = c.pos[i], c.pos[i]
		}
	}

	// Offset position when character is hit off the ground
	// This used to be in actionPrepare(), which would be ideal, but that caused https://github.com/ikemen-engine/Ikemen-GO/issues/2188
	if c.downHitOffset {
		if nobind[0] {
			c.addX(c.gi().movement.down.gethit.offset[0] * (320 / c.localcoord) / c.localscl * c.facing)
		}
		if nobind[1] {
			c.addY(c.gi().movement.down.gethit.offset[1] * (320 / c.localcoord) / c.localscl)
		}
		c.downHitOffset = false
	}

	// Apply velocity
	if c.csf(CSF_posfreeze) {
		if nobind[0] {
			c.setPosX(c.oldPos[0]+pushDist, false) // PosFreeze does not disable cornerpush in Mugen
		}
	} else {
		if nobind[0] {
			c.setPosX(c.oldPos[0]+c.vel[0]*c.facing+pushDist, false)
		}
		if nobind[1] {
			c.setPosY(c.oldPos[1]+c.vel[1], false)
		}
		if nobind[2] {
			c.setPosZ(c.oldPos[2]+c.vel[2], false)
		}
	}

	originLs := c.localscl * (320 / float32(sys.gameWidth))

	// Apply physics types
	switch c.ss.physics {
	case ST_S:
		friction := c.getStandFriction()
		c.vel[0] *= friction
		if Abs(c.vel[0]) < 1/originLs { // TODO: These probably shouldn't be hardcoded
			c.vel[0] = 0
		}
		c.vel[2] *= friction
		if Abs(c.vel[2]) < 1/originLs {
			c.vel[2] = 0
		}
	case ST_C:
		friction := c.getCrouchFriction()
		c.vel[0] *= friction
		c.vel[2] *= friction
	case ST_A:
		c.gravity()
	}

	// Apply friction to corner push only after positions are updated
	if c.mhv.cornerpush_veloff != 0 {
		c.mhv.cornerpush_veloff *= pushMul
		if Abs(c.mhv.cornerpush_veloff) < 1/originLs { // In Mugen 1.1 this is actually 0.3333, but that would be different from normal friction
			c.mhv.cornerpush_veloff = 0
		}
	}

	c.bindPosAdd = [...]float32{0, 0, 0}
}

// char.go 13322-13374: CharList.updateRunOrder
func (cl *CharList) updateRunOrder() {
	// Decide priority of each player
	getPriority := func(c *Char) int {
		// Any character with runfirst flag
		if c.asf(ASF_runfirst) && !c.asf(ASF_runlast) {
			return 100
		}
		// Any character with runlast flag
		if c.asf(ASF_runlast) && !c.asf(ASF_runfirst) {
			return -100
		}
		// Attacking players and helpers
		if c.ss.moveType == MT_A {
			return 5
		}
		// Players
		if c.helperIndex == 0 {
			// Idle players
			if c.ss.moveType == MT_I {
				return 4
			}
			// Remaining players
			return 3
		}
		// Idle helpers
		if c.ss.moveType == MT_I {
			return 2
		}
		// Remaining helpers
		return 1
	}

	// Sort by priority
	sort.Slice(cl.runOrder, func(i, j int) bool {
		chari := cl.runOrder[i]
		charj := cl.runOrder[j]
		pri := getPriority(chari)
		prj := getPriority(charj)
		// If priorities are different, sort by priority
		if pri != prj {
			return pri > prj
		}
		// Otherwise run lower ID first
		// This makes the order more predictable
		// The fact we have ID's to fall back on also means we don't need SliceStable
		return chari.id < charj.id
	})

	// Reset priority flags as they are only needed during this function
	for _, c := range cl.runOrder {
		c.unsetASF(ASF_runfirst | ASF_runlast)
	}
}

// char.go 3613-3616: Char.enemyNearP2Clear
func (c *Char) enemyNearP2Clear() {
	c.enemyNearList = c.enemyNearList[:0]
	c.p2EnemyList = c.p2EnemyList[:0]
}

// char.go 5136-5146: Char.p2
func (c *Char) p2() *Char {
	p := sys.charList.enemyNear(c, 0, true)

	// Cache the last valid P2 enemy ID
	// Mugen seems to do this for the sake of auto turning before win poses
	if p != nil {
		c.p2EnemyBackup = p.id
	}

	return p
}

// char.go 6534-6559: Char.shouldFaceP2
func (c *Char) shouldFaceP2() bool {
	// Face P2 normally
	e := c.p2()

	// If P2 was not found, fall back to the last valid one
	// Maybe this should only happen during win poses?
	if e == nil {
		e = sys.playerID(c.p2EnemyBackup)
	}

	if e != nil && !e.asf(ASF_noturntarget) {
		distX := c.rdDistX(e, c).ToF()
		if sys.zEnabled() {
			// Use a z position tie breaker when the x positions are the same
			if distX < 0 ||
				distX == 0 && (c.rdDistZ(e, c).ToF() < 0) == (c.pos[0]*c.facing > 0) {
				return true
			}
		} else {
			if distX < 0 {
				return true
			}
		}
	}
	return false
}

// char.go 8977-8998: Char.distX
func (c *Char) distX(opp *Char, oc *Char) float32 {
	cpos := c.pos[0] * c.localscl
	opos := opp.pos[0] * opp.localscl
	// Update distance while bound. Mugen chars only
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		if c.bindToId > 0 && !math.IsNaN(float64(c.bindPos[0])) {
			if bt := sys.playerID(c.bindToId); bt != nil {
				f := bt.facing
				// We only need to correct for target binds (and snaps)
				if Abs(c.bindFacing) == 2 {
					f = c.bindFacing / 2
				}
				cpos = bt.pos[0]*bt.localscl + f*(c.bindPos[0]+c.bindPosAdd[0])*c.localscl
			}
		}
	}
	dist := (opos - cpos) / oc.localscl
	if Abs(dist) < 0.0001 {
		dist = 0
	}
	return dist
}

// char.go 9089-9101: Char.rdDistX
func (c *Char) rdDistX(rd *Char, oc *Char) BytecodeValue {
	if rd == nil {
		return BytecodeUndefined()
	}
	dist := c.facing * c.distX(rd, oc)

	// Before Mugen 1.0, rounding down to the nearest whole number was performed.
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 && c.stWgi().mugenver[0] != 1 {
		dist = float32(int32(dist))
	}

	return BytecodeFloat(dist)
}

// char.go 9699-9701: Char.gravity
func (c *Char) gravity() {
	c.vel[1] += c.gi().movement.yaccel * ((320 / c.localcoord) / c.localscl)
}

// char.go 9703-9708: Char.getStandFriction
func (c *Char) getStandFriction() float32 {
	if c.ss.moveType == MT_H && !math.IsNaN(float64(c.ghv.standfriction)) {
		return c.ghv.standfriction
	}
	return c.gi().movement.stand.friction
}

// char.go 9710-9715: Char.getCrouchFriction
func (c *Char) getCrouchFriction() float32 {
	if c.ss.moveType == MT_H && !math.IsNaN(float64(c.ghv.standfriction)) {
		return c.ghv.crouchfriction
	}
	return c.gi().movement.crouch.friction
}

// char.go 14247-14340: CharList.enemyNear
func (cl *CharList) enemyNear(c *Char, n int32, p2list bool) *Char {
	// Invalid index
	if n < 0 {
		return nil
	}

	// Clear every player's lists if something changed
	if cl.enemyNearChanged {
		for _, char := range cl.runOrder {
			char.enemyNearP2Clear()
		}
		cl.enemyNearChanged = false
	}

	// Select EnemyNear or P2 cache
	var cache *[]int32
	if p2list { // List for P2 redirects as well as P4, P6 and P8 triggers
		cache = &c.p2EnemyList
	} else {
		cache = &c.enemyNearList
	}

	// If we already have the Nth enemy cached, then return it via ID lookup
	if int(n) < len(*cache) {
		return sys.playerID((*cache)[n])
	}

	// Local struct for sorting
	type enemyDist struct {
		id   int32
		dist float32
	}
	pairs := make([]enemyDist, 0, MaxPlayerNo)

	// Gather all valid enemies and calculate distances
	for _, e := range cl.runOrder {
		if e.isPlayerType() && c.isEnemyOf(e) {
			valid := false
			// P2 checks for alive enemies even if they are player type helpers
			// Checking for e.alive() here would be a bit more practical, but less consistent with Mugen and the rest of our code
			if p2list && !e.scf(SCF_standby) && !e.scf(SCF_over_ko) {
				valid = true
			}
			// EnemyNear checks for dead or alive root players
			if !p2list && e.helperIndex == 0 {
				valid = true
			}

			if valid {
				// Factor x distance first
				distX := c.distX(e, c) * c.facing
				dist := distX
				// If an enemy is behind the player, an extra distance buffer is added for the "P2" list
				if p2list && distX < 0 {
					dist -= 30.0
				}
				// Factor z distance if applicable
				if sys.zEnabled() {
					distZ := c.distZ(e, c) * 4.0
					if p2list {
						distZ *= 4.0
					}
					dist = float32(math.Hypot(float64(distX), float64(distZ)))
				}
				// Append this enemy and their distance
				pairs = append(pairs, enemyDist{id: e.id, dist: dist})
			}
		}
	}

	// Sort enemies by shortest absolute distance
	sort.Slice(pairs, func(i, j int) bool {
		di, dj := Abs(pairs[i].dist), Abs(pairs[j].dist)
		if di != dj {
			return di < dj
		}
		// Use player ID as tiebreaker (replaces sort.SliceStable)
		return pairs[i].id < pairs[j].id
	})

	// Rebuild the cache
	*cache = (*cache)[:0]
	for _, p := range pairs {
		*cache = append(*cache, p.id)
	}

	// Bounds check
	if int(n) >= len(*cache) {
		return nil
	}

	// Return Nth enemy
	return sys.playerID((*cache)[n])
}

// system.go 1646-1664: System.playerID
func (s *System) playerID(id int32) *Char {
	if id < 0 {
		return nil
	}

	// Invalid ID
	c, ok := s.charList.idMap[id]
	if !ok {
		return nil
	}

	// Mugen skips destroyed helpers and disabled players here
	// Note: This will also make them be skipped in the engine's internal ID lookups
	if c.csf(CSF_destroy) || c.scf(SCF_disabled) {
		return nil
	}

	return c
}

// system.go 2062-2064: System.zEnabled
func (s *System) zEnabled() bool {
	return s.zmin != s.zmax
}

// char.go 6490-6504: Char.autoTurn
func (c *Char) autoTurn() {
	if c.helperIndex == 0 && !c.asf(ASF_noautoturn) && sys.stage.autoturn && c.shouldFaceP2() {
		switch c.ss.stateType {
		case ST_S:
			if c.animNo != 5 {
				c.changeAnim(5, c.playerNo, -1, "")
			}
		case ST_C:
			if c.animNo != 6 {
				c.changeAnim(6, c.playerNo, -1, "")
			}
		}
		c.setFacing(-c.facing)
	}
}

// char.go 8263-8270: Char.setFacing
func (c *Char) setFacing(f float32) {
	if f != 0 {
		if (c.facing < 0) != (f < 0) {
			c.facing *= -1
			c.vel[0] *= -1
		}
	}
}

// char.go 9694-9697: Char.inGuardState
func (c *Char) inGuardState() bool {
	return c.ss.no == 120 || (c.ss.no >= 130 && c.ss.no <= 132) ||
		c.ss.no == 140 || (c.ss.no >= 150 && c.ss.no <= 155)
}

// char.go 9000-9012: distY
func (c *Char) distY(opp *Char, oc *Char) float32 {
	cpos := c.pos[1] * c.localscl
	opos := opp.pos[1] * opp.localscl
	// Update distance while bound. Mugen chars only
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		if c.bindToId > 0 && !math.IsNaN(float64(c.bindPos[0])) {
			if bt := sys.playerID(c.bindToId); bt != nil {
				cpos = bt.pos[1]*bt.localscl + (c.bindPos[1]+c.bindPosAdd[1])*c.localscl
			}
		}
	}
	return (opos - cpos) / oc.localscl
}

// char.go 9103-9115: rdDistY
func (c *Char) rdDistY(rd *Char, oc *Char) BytecodeValue {
	if rd == nil {
		return BytecodeUndefined()
	}
	dist := c.distY(rd, oc)

	// Before Mugen 1.0, rounding down to the nearest whole number was performed.
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 && c.stWgi().mugenver[0] != 1 {
		dist = float32(int32(dist))
	}

	return BytecodeFloat(dist)
}

// char.go 9021-9050: bodyDistX
func (c *Char) bodyDistX(opp *Char, oc *Char) float32 {
	var cw, oppw float32
	dist := c.distX(opp, oc)

	// Get size boxes
	cbox := c.getAnySizeBox()
	oppbox := opp.getAnySizeBox()

	// Normally this can only happen with OverrideClsn
	// TODO: Decide whether to return NaN (accurate) or use distance to center axis (forgiving)
	if cbox == nil || oppbox == nil {
		return float32(math.NaN())
	}

	// Char reference
	// The player reference is always the front width but the enemy reference varies
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2432
	cw = cbox[2] * c.facing * (c.localscl / oc.localscl)

	// Enemy reference
	if ((dist * c.facing) >= 0) == (c.facing != opp.facing) {
		// Use front width
		oppw = oppbox[2] * opp.facing * (opp.localscl / oc.localscl)
	} else {
		// Use back width
		oppw = oppbox[0] * opp.facing * (opp.localscl / oc.localscl)
	}

	return dist - cw + oppw
}

// char.go 9125-9135: p2BodyDistX
func (c *Char) p2BodyDistX(oc *Char) BytecodeValue {
	if p2 := c.p2(); p2 == nil {
		return BytecodeUndefined()
	} else {
		dist := c.facing * c.bodyDistX(p2, oc)
		if c.stWgi().mugenver[0] != 1 {
			dist = float32(int32(dist)) // In the old version, decimal truncation was used
		}
		return BytecodeFloat(dist)
	}
}

// char.go 9137-9145: p2BodyDistY
func (c *Char) p2BodyDistY(oc *Char) BytecodeValue {
	if p2 := c.p2(); p2 == nil {
		return BytecodeUndefined()
	} else if oc.stWgi().ikemenver[0] == 0 && oc.stWgi().ikemenver[1] == 0 {
		return c.rdDistY(c.p2(), oc) // In Mugen, P2BodyDist Y simply does the same as P2Dist Y
	} else {
		return BytecodeFloat(c.bodyDistY(p2, oc))
	}
}

// char.go 10185-10199: sizeToBox
func (c *Char) sizeToBox() [4]float32 {
	back := -c.sizeWidth[1]
	front := c.sizeWidth[0]
	if back > front {
		back, front = front, back
	}

	top := -c.sizeHeight[0]
	bottom := c.sizeHeight[1]
	if top > bottom {
		top, bottom = bottom, top
	}

	return [4]float32{back, top, front, bottom}
}

// char.go 10202-10208: getAnySizeBox
func (c *Char) getAnySizeBox() *[4]float32 {
	boxes := c.getClsn(3)
	if len(boxes) == 0 {
		return nil
	}
	return &boxes[0]
}

// char.go 7724-7735: baseWidthFront
func (c *Char) baseWidthFront() float32 {
	switch c.ss.stateType {
	case ST_C:
		return float32(c.size.crouchbox[2])
	case ST_A:
		return float32(c.size.airbox[2])
	case ST_L:
		return float32(c.size.downbox[2])
	default:
		return float32(c.size.standbox[2])
	}
}

// char.go 7738-7749: baseWidthBack
func (c *Char) baseWidthBack() float32 {
	switch c.ss.stateType {
	case ST_C:
		return -float32(c.size.crouchbox[0])
	case ST_A:
		return -float32(c.size.airbox[0])
	case ST_L:
		return -float32(c.size.downbox[0])
	default:
		return -float32(c.size.standbox[0])
	}
}

// char.go 7752-7763: baseHeightTop
func (c *Char) baseHeightTop() float32 {
	switch c.ss.stateType {
	case ST_C:
		return -float32(c.size.crouchbox[1])
	case ST_A:
		return -float32(c.size.airbox[1])
	case ST_L:
		return -float32(c.size.downbox[1])
	default:
		return -float32(c.size.standbox[1])
	}
}

// char.go 7765-7776: baseHeightBottom
func (c *Char) baseHeightBottom() float32 {
	switch c.ss.stateType {
	case ST_C:
		return float32(c.size.crouchbox[3])
	case ST_A:
		return float32(c.size.airbox[3])
	case ST_L:
		return float32(c.size.downbox[3])
	default:
		return float32(c.size.standbox[3])
	}
}

// char.go 5497-5499: getPower
func (c *Char) getPower() int32 {
	return c.powerOwner().power
}

// char.go 5486-5495: powerOwner
func (c *Char) powerOwner() *Char {
	if sys.cfg.Options.Team.PowerShare && (c.teamside == 0 || c.teamside == 1) {
		return sys.chars[c.teamside][0]
		// TODO: If we ever expand on teamside switching, this could loop over sys.chars and return the first one on the player's side
		// But currently this method is just slightly more efficient
	}

	// Default to root
	return sys.chars[c.playerNo][0]
}

// char.go 8796-8807: setPower
func (c *Char) setPower(pow int32) {
	// In Mugen, power cannot be changed at all after the round ends
	// TODO: This is probably too restrictive
	if sys.intro < 0 {
		return
	}
	if sys.maxPowerMode {
		c.power = c.powerMax
	} else {
		c.power = Clamp(pow, 0, c.powerMax)
	}
}

// char.go 8809-8816: powerAdd
func (c *Char) powerAdd(add int32) {
	if add == 0 {
		return
	}
	// Safely convert from float64 back to int32 after all calculations are done
	int := F64toI32(float64(c.getPower()) + math.Round(float64(add)))
	c.powerOwner().setPower(int)
}

// char.go 8819-8821: powerSet
func (c *Char) powerSet(pow int32) {
	c.powerOwner().setPower(pow)
}

// common.go 334-342: F64toI32
func F64toI32(f float64) int32 {
	if f >= float64(math.MaxInt32) {
		return math.MaxInt32
	}
	if f <= float64(math.MinInt32) {
		return math.MinInt32
	}
	return int32(f)
}
