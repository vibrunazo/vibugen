// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, at the lines named before each part, under IKEMEN GO's MIT
// licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these; the oracle links them as they are.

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
