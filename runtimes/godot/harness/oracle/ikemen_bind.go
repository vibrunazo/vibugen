// Copied verbatim from IKEMEN GO v1.0.0, src/char.go and src/bytecode.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): a target's bind, from whoever sets it to what ends it, and the
// five controllers of a target. The bind cases (own_cases.go) run them in random order on three characters. The runtime ports
// them (vibugen_runtime/core/entity.gd, and state_runner.gd's tick).

package main

import "math"

// char.go 7893-7895: Char.isTargetBound
func (c *Char) isTargetBound() bool {
	return c.ghv.idMatch(c.bindToId)
}

// char.go 8338-8364: Char.getTarget
func (c *Char) getTarget(id int32, idx int) []int32 {
	// If ID and index are negative, just return all targets
	// In Mugen the ID must be specifically -1
	if id < 0 && idx < 0 {
		return c.targets
	}

	// Filter targets with the specified ID
	var filteredTargets []int32
	for _, tid := range c.targets {
		if t := sys.playerID(tid); t != nil && (id < 0 || t.ghv.hitid == id) {
			filteredTargets = append(filteredTargets, tid)
		}
		// Target found at requested index
		if idx >= 0 && len(filteredTargets) == idx+1 {
			return []int32{filteredTargets[idx]}
		}
	}

	// If index is negative, return all targets with specified ID
	if idx < 0 {
		return filteredTargets
	}

	// No valid target found
	return nil
}

// char.go 8366-8379: Char.targetFacing
func (c *Char) targetFacing(tar []int32, f int32) {
	if f == 0 {
		return
	}
	tf := c.facing
	if f < 0 {
		tf *= -1
	}
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil {
			t.setFacing(tf)
		}
	}
}

// char.go 8381-8393: Char.targetBind
func (c *Char) targetBind(tar []int32, time int32, x, y, z float32) {
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil {
			t.setBindToId(c, true)
			t.setBindTime(time)
			t.bindFacing = 0
			x *= c.localscl / t.localscl
			y *= c.localscl / t.localscl
			z *= c.localscl / t.localscl
			t.bindPos = [...]float32{x, y, z}
		}
	}
}

// char.go 8395-8427: Char.bindToTarget
func (c *Char) bindToTarget(tar []int32, time int32, x, y, z float32, hmf HMF) {
	if len(tar) > 0 {
		if t := sys.playerID(tar[0]); t != nil {
			// Add head/mid/foot offset
			switch hmf {
			case HMF_H:
				x += t.size.head.pos[0] * ((320 / t.localcoord) / c.localscl)
				y += t.size.head.pos[1] * ((320 / t.localcoord) / c.localscl)
			case HMF_M:
				x += t.size.mid.pos[0] * ((320 / t.localcoord) / c.localscl)
				y += t.size.mid.pos[1] * ((320 / t.localcoord) / c.localscl)
			case HMF_F:
				// Do nothing. Feet are 0,0
			}

			if !math.IsNaN(float64(x)) {
				c.setPosX(t.pos[0]*(t.localscl/c.localscl)+x*t.facing, true)
			}
			if !math.IsNaN(float64(y)) {
				c.setPosY(t.pos[1]*(t.localscl/c.localscl)+y, true)
			}
			if !math.IsNaN(float64(z)) {
				c.setPosZ(t.pos[2]*(t.localscl/c.localscl)+z, true)
			}

			// Binding to a target in reality also binds that target
			c.targetBind(tar[:1], time,
				c.facing*c.distX(t, c),
				(t.pos[1]*(t.localscl/c.localscl))-(c.pos[1]*(c.localscl/t.localscl)),
				(t.pos[2]*(t.localscl/c.localscl))-(c.pos[2]*(c.localscl/t.localscl)))
		}
	}
}

// char.go 8531-8538: Char.targetVelSetX
func (c *Char) targetVelSetX(tar []int32, x float32) {
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil {
			x *= c.localscl / t.localscl
			t.vel[0] = x
		}
	}
}

// char.go 8540-8547: Char.targetVelSetY
func (c *Char) targetVelSetY(tar []int32, y float32) {
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil {
			y *= c.localscl / t.localscl
			t.vel[1] = y
		}
	}
}

// char.go 8429-8459: Char.targetLifeAdd
func (c *Char) targetLifeAdd(tar []int32, add int32, kill, absolute, dizzy, redlife bool) {
	if add == 0 {
		return
	}
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil {
			// We flip the sign of "add" so that it operates under the same logic as Hitdef damage
			// Note: LifeAdd and similar state controllers always ignore the attack multiplier
			dmg := float64(t.computeDamage(-float64(add), kill, absolute, 1, c, true))
			// Subtract life
			t.lifeAdd(-dmg, true, true)
			// Subtract red life
			if redlife {
				if t.ghv.attr&int32(AT_AH) != 0 {
					t.redLifeAdd(-dmg*float64(c.gi().constants["super.lifetoredlifemul"]), true)
				} else {
					t.redLifeAdd(-dmg*float64(c.gi().constants["default.lifetoredlifemul"]), true)
				}
			}
			// Subtract dizzy points
			if dizzy && !t.scf(SCF_dizzy) && !t.asf(ASF_nodizzypointsdamage) {
				if t.ghv.attr&int32(AT_AH) != 0 {
					t.dizzyPointsAdd(-dmg*float64(c.gi().constants["super.lifetodizzypointsmul"]), true)
				} else {
					t.dizzyPointsAdd(-dmg*float64(c.gi().constants["default.lifetodizzypointsmul"]), true)
				}
			}
			t.ghv.kill = kill
		}
	}
}

// char.go 8461-8470: Char.targetPowerAdd
func (c *Char) targetPowerAdd(tar []int32, power int32) {
	if power == 0 {
		return
	}
	for _, tid := range tar {
		if t := sys.playerID(tid); t != nil && t.isPlayerType() {
			t.powerAdd(power)
		}
	}
}

// char.go 8516-8529: Char.targetState
func (c *Char) targetState(tar []int32, state int32) {
	if len(tar) > 0 && state >= 0 {
		pn := c.ss.sb.playerNo
		if c.minus == -2 || c.minus == -4 {
			pn = c.playerNo
		}
		for _, tid := range tar {
			if t := sys.playerID(tid); t != nil {
				t.setCtrl(false)
				t.stateChange1(state, pn)
			}
		}
	}
}

// char.go 9277-9279: Char.pause
func (c *Char) pause() bool {
	return c.acttmp <= -2
}

// char.go 7509-7519: Char.addX, addY and addZ
func (c *Char) addX(x float32) {
	c.setPosX(c.pos[0]+x*c.facing, true)
}

func (c *Char) addY(y float32) {
	c.setPosY(c.pos[1]+y, true)
}

func (c *Char) addZ(z float32) {
	c.setPosZ(c.pos[2]+z, false)
}

// char.go 9909-10025: Char.setBindTime, resetBind, setBindToId, updateBinding and bindToPlayer
func (c *Char) setBindTime(time int32) {
	if time == 0 {
		c.resetBind()
		return
	}
	c.bindTime = time
}

func (c *Char) resetBind() {
	c.bindTime = 0
	c.bindToId = -1
	c.bindFacing = 0
}

func (c *Char) setBindToId(to *Char, isTargetBind bool) {
	c.bindToId = to.id

	// Target binds are all we need to correct with this logic.
	// By the time this gets to the updateBinding() method, it's going to
	// default to setting the facing to the same as the "bindTo"
	// facing at that point. So as weird as it may be to default
	// to 0 here, this behavior does seem to be what MUGEN
	// actually does for helpers.
	if c.bindFacing == 0 && isTargetBind {
		c.bindFacing = to.facing * 2
	}

	// Prevent mutual binding
	if to.bindToId == c.id {
		to.resetBind()
	}
}

func (c *Char) updateBinding() {
	// Clear leftover bindToId
	// This clears TargetBind and thus getHitVar(isbound)
	// https://github.com/ikemen-engine/Ikemen-GO/issues/3882
	// TODO: Maybe there's a way to merge all the bind code instead of treating helper and target binds so differently
	if c.bindTime == 0 && c.bindToId > 0 {
		c.resetBind()
	}

	// If no bind is active
	if c.bindToId < 0 || c.bindTime == 0 {
		return
	}

	bt := sys.playerID(c.bindToId)

	if bt == nil {
		c.resetBind()
		return
	}

	// Copy velocity if this is a target bind
	if bt.hasTarget(c.id) {
		if !math.IsNaN(float64(c.bindPos[0])) {
			c.vel[0] = c.facing * bt.facing * bt.vel[0]
		}
		if !math.IsNaN(float64(c.bindPos[1])) {
			c.vel[1] = bt.vel[1]
		}
		if !math.IsNaN(float64(c.bindPos[2])) {
			c.vel[2] = bt.vel[2]
		}
	}

	// Do the actual binding
	c.bindToPlayer(bt)
}

// Does the actual position binding. Extracted so it can run twice in the same frame if necessary
func (c *Char) bindToPlayer(bt *Char) {
	// X
	if !math.IsNaN(float64(c.bindPos[0])) {
		f := bt.facing
		// We only need to correct for target binds (and snaps)
		if Abs(c.bindFacing) == 2 {
			f = c.bindFacing / 2
		}
		newX := bt.pos[0]*bt.localscl/c.localscl + f*(c.bindPos[0]+c.bindPosAdd[0])
		c.setPosX(newX, true)
		c.interPos[0] += bt.interPos[0] - bt.pos[0]
		c.oldPos[0] += bt.oldPos[0] - bt.pos[0]
		c.pushed = c.pushed || bt.pushed
		c.ghv.xoff = 0
	}

	// Y
	if !math.IsNaN(float64(c.bindPos[1])) {
		newY := bt.pos[1]*bt.localscl/c.localscl + (c.bindPos[1] + c.bindPosAdd[1])
		c.setPosY(newY, true)
		c.interPos[1] += bt.interPos[1] - bt.pos[1]
		c.oldPos[1] += bt.oldPos[1] - bt.pos[1]
		//c.pushed = c.pushed || bt.pushed // No pushing happens on y-axis
		c.ghv.yoff = 0
	}

	// Z
	if !math.IsNaN(float64(c.bindPos[2])) {
		newZ := bt.pos[2]*bt.localscl/c.localscl + (c.bindPos[2] + c.bindPosAdd[2])
		c.setPosZ(newZ, true)
		c.interPos[2] += bt.interPos[2] - bt.pos[2]
		c.oldPos[2] += bt.oldPos[2] - bt.pos[2]
		c.pushed = c.pushed || bt.pushed
		c.ghv.zoff = 0
	}

	// Facing
	if Abs(c.bindFacing) == 1 {
		if c.bindFacing > 0 {
			c.setFacing(bt.facing)
		} else {
			c.setFacing(-bt.facing)
		}
	}
}

// char.go 10081-10085: Char.gethitBindClear
func (c *Char) gethitBindClear() {
	if c.isTargetBound() {
		c.resetBind()
	}
}

// char.go 10112-10139: Char.removeTarget and exitTarget
// Remove a target from the char's own list
func (c *Char) removeTarget(pid int32) {
	for i, t := range c.targets {
		if t == pid {
			c.targets = SliceDelete(c.targets, i)
			return
		}
	}
}

// Remove self from the target lists of other players
func (c *Char) exitTarget() {
	if c.hittmp >= 0 { // If not being hit by ReversalDef
		for _, hb := range c.ghv.targetedBy {
			if e := sys.playerID(hb[0]); e != nil {
				if e.hitdef.reversal_attr == 0 || e.hitdef.reversal_attr == -1<<31 {
					e.removeTarget(c.id)
				} else {
					c.ghv.hitid = c.ghv.hitid >> 31
				}
			}
		}
		c.gethitBindClear()
		// This line used to be outside the "c.hittmp >= 0" condition, but this happened
		// https://github.com/ikemen-engine/Ikemen-GO/issues/2581
		c.ghv.targetedBy = c.ghv.targetedBy[:0]
	}
}
// end of copy

// placeHeld: the end of Char.actionRun, outside a pause, for the targets it holds
func (c *Char) placeHeld() {
// char.go 12182-12186: actionRun, those bound to it
		for _, tid := range c.targets {
			if t := sys.playerID(tid); t != nil && t.bindToId == c.id {
				t.updateBinding()
			}
		}
// end of copy
}

// tickBind: the bind's part of Char.tick
func (c *Char) tickBind() {
// char.go 12497-12522: tick, the time of the bind
	// Step bindTime
	if c.bindTime > 0 {
		if c.isTargetBound() {
			bt := sys.playerID(c.bindToId)
			if bt == nil || bt.csf(CSF_gethit) {
				// SelfState if binder is missing or got hit. Destroyed case handled in destroy()
				// https://github.com/ikemen-engine/Ikemen-GO/issues/2347
				c.selfState(5050, -1, -1, -1, "")
				c.gethitBindClear()
			} else if !bt.pause() {
				// We step the timer but don't clear the bind yet, because that makes getHitVar(isbound) clear too soon
				// https://github.com/ikemen-engine/Ikemen-GO/issues/3882
				c.bindTime--
			}
		} else {
			if !c.pause() {
				c.bindTime--
				// Unlike TargetBind, we clear this one immediately
				// Fixes BindToRoot/BindToParent of 1 immediately after PosSets (MUGEN 1.0/1.1 behavior)
				// This must not run for target binds so that they end the same time as MUGEN's do.
				if c.bindTime == 0 {
					c.resetBind()
				}
			}
		}
	}
// end of copy
}

// posSetAxis: posSet.Run for one axis, its value already in the units and place it sets
func (crun *Char) posSetAxis(axis int, x, y, z float32) {
	switch axis {
	case 0:
// bytecode.go 5798-5801: posSet.Run, x
			crun.setPosX(x, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = x
			}
// end of copy
	case 1:
// bytecode.go 5804-5807: posSet.Run, y
			crun.setPosY(y, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[1])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[1] = y
			}
// end of copy
	case 2:
// bytecode.go 5810-5813: posSet.Run, z
			crun.setPosZ(z, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[2])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[2] = z
			}
// end of copy
	}
}

// posAddAxis: posAdd.Run for one axis, its value already in the units it adds
func (crun *Char) posAddAxis(axis int, x, y, z float32) {
	switch axis {
	case 0:
// bytecode.go 5834-5837: posAdd.Run, x
			crun.addX(x)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = x
			}
// end of copy
	case 1:
// bytecode.go 5840-5843: posAdd.Run, y
			crun.addY(y)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[1])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[1] = y
			}
// end of copy
	case 2:
// bytecode.go 5846-5849: posAdd.Run, z
			crun.addZ(z)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = z
			}
// end of copy
	}
}
