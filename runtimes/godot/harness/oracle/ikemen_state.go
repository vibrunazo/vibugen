// Copied verbatim from IKEMEN GO v1.0.0, src/char.go and src/bytecode.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): the change of state, into another character's states
// too, the get-hit part of Char.tick, and the targets let go at the start of a tick. The hit cases run the first inside
// hitResultCheck (p1stateno and p2stateno); the change, gethit and targets cases (own_cases.go) run each alone. The runtime ports them (vibugen_runtime/core/state_runner.gd's
// state_change_1, change_state and tick, entity.gd's change_scale and drop_targets). What the copied code reads outside itself is in
// stubs_state.go.

package main

import (
	"fmt"
	"math"
)

// char.go 6561-6676: Char.stateChange1
func (c *Char) stateChange1(no int32, pn int) bool {
	if sys.changeStateNest >= MaxLoop {
		sys.appendToConsole(c.warn() + fmt.Sprintf("state machine stuck in loop (stopped after %v loops): %v -> %v -> %v", sys.changeStateNest, c.ss.prevno, c.ss.no, no))
		LogMessage("Maximum ChangeState loops: %v, %v, %v -> %v -> %v", sys.changeStateNest, c.name, c.ss.prevno, c.ss.no, no)
		return false
	}

	c.ss.prevno = c.ss.no
	c.ss.no = Max(0, no)
	c.ss.time = 0

	// Local scale updates
	// If the new state uses a different localcoord, some values need to be updated in the same frame
	if newLs := 320 / sys.chars[pn][0].localcoord; c.localscl != newLs {
		lsRatio := c.localscl / newLs
		c.pos[0] *= lsRatio
		c.pos[1] *= lsRatio
		c.pos[2] *= lsRatio
		c.oldPos = c.pos
		c.interPos = c.pos

		c.vel[0] *= lsRatio
		c.vel[1] *= lsRatio
		c.vel[2] *= lsRatio

		c.ghv.xvel *= lsRatio
		c.ghv.yvel *= lsRatio
		c.ghv.zvel *= lsRatio
		c.ghv.fall_xvelocity *= lsRatio
		c.ghv.fall_yvelocity *= lsRatio
		c.ghv.fall_zvelocity *= lsRatio
		c.ghv.xaccel *= lsRatio
		c.ghv.yaccel *= lsRatio
		c.ghv.zaccel *= lsRatio

		c.sizeWidth[0] *= lsRatio
		c.sizeWidth[1] *= lsRatio
		c.sizeHeight[0] *= lsRatio
		c.sizeHeight[1] *= lsRatio
		//c.updateSizeBox()

		c.sizeDepth[0] *= lsRatio
		c.sizeDepth[1] *= lsRatio

		c.edgeWidth[0] *= lsRatio
		c.edgeWidth[1] *= lsRatio
		c.edgeDepth[0] *= lsRatio
		c.edgeDepth[1] *= lsRatio

		c.bindPos[0] *= lsRatio
		c.bindPos[1] *= lsRatio

		c.localscl = newLs
	}

	// Check if player is trying to change to a negative state.
	if no < 0 {
		sys.appendToConsole(c.warn() + "attempted to change to negative state")
		if !sys.ignoreMostErrors {
			LogMessage("Attempted to change to negative state: P%v:%v", pn+1, no)
		}
	}
	// Check if player is trying to change to a state number that exceeds the limit
	if no >= math.MaxInt32 {
		sys.appendToConsole(c.warn() + "changed to out of bounds state number")
		if !sys.ignoreMostErrors {
			LogMessage("Changed to out of bounds state number: P%v:%v", pn+1, no)
		}
	}

	// If in hitpause, back up the current state's persistent.
	var ctrlsps_backup []int32
	if c.hitPause() {
		ctrlsps_backup = make([]int32, len(c.ss.sb.ctrlsps))
		copy(ctrlsps_backup, c.ss.sb.ctrlsps)
	}

	// Always attempt to change to the state we set to.
	var ok bool
	if c.ss.sb, ok = sys.cgi[pn].states[c.ss.no]; !ok {
		sys.appendToConsole(c.warn() + fmt.Sprintf("changed to invalid state %v (from state %v)", no, c.ss.prevno))
		if !sys.ignoreMostErrors {
			LogMessage("Invalid state: P%v:%v", pn+1, no)
		}
		c.ss.sb = *newStateBytecode(pn)
		c.ss.sb.stateType, c.ss.sb.moveType, c.ss.sb.physics = ST_U, MT_U, ST_U
	}

	// Reset persistent counters for this state (Ikemen chars)
	// This used to belong to (*StateBytecode).init(), but was moved outside there
	// due to a MUGEN 1.1 problem where persistent was not getting reset until the end
	// of a hitpause when attempting to change state during the hitpause.
	// Ikemenver chars aren't affected by this.
	if c.stWgi().ikemenver[0] != 0 || c.stWgi().ikemenver[1] != 0 {
		c.ss.sb.ctrlsps = make([]int32, len(c.ss.sb.ctrlsps))
	} else {
		// Reset persistent counters for this state (MUGEN chars)
		if c.hitPause() && ctrlsps_backup != nil {
			// If changing state during hitpause, restore (carry over) persistent from the before state
			c.ss.sb.ctrlsps = make([]int32, len(c.ss.sb.ctrlsps))
			copy(c.ss.sb.ctrlsps, ctrlsps_backup)
			// Apply special persistent counter behavior for state changes during hitpause
			c.persistentChangeStateHitpauseCorrection(&c.ss.sb)

			// Get the index of the currently executing SCTRL block
			c.hitStateChangeIdx = c.currentSctrlIndex
		} else {
			// If not in hitpause, reset persistent
			c.ss.sb.ctrlsps = make([]int32, len(c.ss.sb.ctrlsps))
			c.hitStateChangeIdx = -1
		}
	}

	c.stchtmp = true
	return true
}

// char.go 6680-6702: Char.persistentChangeStateHitpauseCorrection
func (c *Char) persistentChangeStateHitpauseCorrection(sbc *StateBytecode) {
	// Nested structures do not need to be considered
	for _, sctrl := range sbc.block.ctrls {
		if sctrlBlock, ok := sctrl.(StateBlock); ok {
			idx := sctrlBlock.persistentIndex
			if idx >= 0 && int(idx) < len(sbc.ctrlsps) {
				// If the destination SCTRL is persistent=0 (run-once)
				if sctrlBlock.persistent == math.MaxInt32 {
					// If the carried-over counter is > 1 (waiting),it is considered "already executed" and locked
					if sbc.ctrlsps[idx] > 1 {
						sbc.ctrlsps[idx] = math.MaxInt32
					}
				} else { // If the destination SCTRL is persistent > 0
					// If the carried-over counter was from a p=0 SCTRL and was already executed (locked state)
					// reset the counter with the new persistent value, making it executable again
					if sbc.ctrlsps[idx] == math.MaxInt32 {
						sbc.ctrlsps[idx] = sctrlBlock.persistent
					}
				}
			}
		}
	}
}

// char.go 10088-10110: Char.dropTargets
func (c *Char) dropTargets() {
	if c.hitdef.reversal_attr == 0 || c.hitdef.reversal_attr == -1<<31 {
		i := 0
		for i < len(c.targets) {
			if i >= len(c.targets) {
				break
			}
			if t := sys.playerID(c.targets[i]); t != nil {
				if t.ss.moveType != MT_H && !t.stchtmp {
					c.targets[i] = c.targets[len(c.targets)-1]
					c.targets = c.targets[:len(c.targets)-1]
					if t.ghv._type != 0 { // https://github.com/ikemen-engine/Ikemen-GO/issues/1268
						t.ghv.hitid = -1
					}
				} else {
					i++
				}
				continue
			}
			i++
		}
	}
}

// bytecode.go 15516-15525: newStateBytecode
func newStateBytecode(pn int) *StateBytecode {
	sb := &StateBytecode{
		stateType: ST_S,
		moveType:  MT_I,
		physics:   ST_N,
		playerNo:  pn,
		block:     *newStateBlock(),
	}
	return sb
}

// bytecode.go 4571-4573: newStateBlock
func newStateBlock() *StateBlock {
	return &StateBlock{persistent: 1, persistentIndex: -1, ignorehitpause: -2}
}

// char.go 6727-6756: Char.changeStateEx
func (c *Char) changeStateEx(no int32, pn int, anim, ctrl int32, ffx string) {
	// This is a very specific and undocumented Mugen behavior that was probably superseded by "facep2"
	// It serves very little purpose while negatively affecting some new Ikemen features like NoTurnTarget
	// https://github.com/ikemen-engine/Ikemen-GO/issues/1755
	// It doesn't work with ikemenversion
	if c.minus <= 0 && c.scf(SCF_ctrl) && sys.roundState() <= 2 && c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 &&
		(c.ss.stateType == ST_S || c.ss.stateType == ST_C) && !c.asf(ASF_nofacep2) {
		c.autoTurn()
	}

	// "anim = -1" in this case means no change
	if anim != -1 {
		c.changeAnim(anim, c.playerNo, -1, ffx)
	}

	if ctrl >= 0 {
		c.setCtrl(ctrl != 0)
	}

	if c.stateChange1(no, pn) && sys.changeStateNest == 0 && c.minus == 0 {
		for c.stchtmp && sys.changeStateNest < MaxLoop {
			c.stateChange2()
			sys.changeStateNest++
			if !c.ss.sb.run(c) {
				break
			}
		}
		sys.changeStateNest = 0
	}
}
// end of copy

// tickGetHit: the part of Char.tick that takes a character hit this tick into its next state
func (c *Char) tickGetHit() {
// char.go 12560-12631: Char.tick, the get-hit states
	// Change to get hit states
	if c.csf(CSF_gethit) && !c.hoverKeepState && !c.ghv.keepstate {
		// This flag prevents prevMoveType from being changed twice
		c.ss.storeMoveType = true
		c.ss.changeMoveType(MT_H)
		//if c.hitPauseTime > 0 {
		//	c.ss.clearHitPauseExecutionToggleFlags()
		//}
		c.hitPauseTime = 0
		//c.targetDrop(-1, false) // GitHub #1148
		pn := c.playerNo
		if c.ghv.p2getp1state && !c.ghv.guarded {
			pn = c.ghv.playerno
		}
		if c.stchtmp {
			// For Mugen compatibility, PrevStateNo returns these values if the character is hit into a custom state
			// https://github.com/ikemen-engine/Ikemen-GO/issues/765
			// This could maybe be disabled if the state owner is an Ikemen character
			// Maybe what actually happens in Mugen is P2StateNo is handled later like HitOverride
			if c.ss.stateType == ST_L && c.pos[1] == 0 {
				c.ss.prevno = 5080
			} else if c.ghv._type == HT_Trip {
				c.ss.prevno = 5070
			} else if c.ss.stateType == ST_S {
				c.ss.prevno = 5000
			} else if c.ss.stateType == ST_C {
				c.ss.prevno = 5010
			} else {
				c.ss.prevno = 5020
			}
		} else if c.ghv.guarded &&
			(c.ghv.damage < c.life || sys.gsf(GSF_globalnoko) || c.asf(ASF_noko) || c.asf(ASF_noguardko)) {
			switch c.ss.stateType {
			// All of these state changes remove ctrl from the char
			// Guarding is not affected by P2getP1state
			case ST_S:
				c.selfState(150, -1, -1, 0, "")
			case ST_C:
				c.selfState(152, -1, -1, 0, "")
			default:
				c.selfState(154, -1, -1, 0, "")
			}
		} else if c.ss.stateType == ST_L && c.pos[1] == 0 {
			c.changeStateEx(5080, pn, -1, 0, "")
		} else if c.ghv._type == HT_Trip {
			c.changeStateEx(5070, pn, -1, 0, "")
		} else {
			if c.ghv.forcestand && c.ss.stateType == ST_C {
				c.ss.changeStateType(ST_S)
			} else if c.ghv.forcecrouch && c.ss.stateType == ST_S {
				c.ss.changeStateType(ST_C)
			}
			switch c.ss.stateType {
			case ST_S:
				c.changeStateEx(5000, pn, -1, 0, "")
			case ST_C:
				// Go to standing on KO
				// Mugen does this, but does it really need to be hardcoded?
				if c.ghv.damage >= c.life && !sys.gsf(GSF_globalnoko) && !c.asf(ASF_noko) {
					c.changeStateEx(5000, pn, -1, 0, "")
				} else {
					c.changeStateEx(5010, pn, -1, 0, "")
				}
			default:
				c.changeStateEx(5020, pn, -1, 0, "")
			}
		}
		// Prepare down get hit offset
		if c.ss.stateType == ST_L && c.pos[1] == 0 && c.ghv.yvel != 0 {
			c.downHitOffset = true
		}
	}
// end of copy
// char.go 12632-12639: Char.tick, the HitOverride's state
	// Change to HitOverride state
	// This doesn't actually require getting hit
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2262
	if c.hoverIdx >= 0 && c.hoverIdx < len(c.hover) && !c.hoverKeepState {
		if c.hover[c.hoverIdx].stateno >= 0 {
			c.stateChange1(c.hover[c.hoverIdx].stateno, c.hover[c.hoverIdx].playerNo)
		}
	}
// end of copy
}

// char.go 8698-8736: Char.lifeAdd
func (c *Char) lifeAdd(add float64, kill, absolute bool) {
	if add == 0 {
		return
	}
	if !absolute {
		add /= c.finalDefense
	}
	// In Mugen, an extremely high defense or low attack still results in at least 1 damage. Not true when healing
	if add > -1 && add < 0 {
		add = -1
	}

	add_i64 := int64(math.Round(add))
	prev_life := c.life
	new_life_i64 := int64(prev_life) + add_i64
	new_life_i32 := int32(new_life_i64)

	// MUGEN Overflow/Underflow damage compatibility
	// For healing (positive add), if it overflows and becomes negative, it's a KO.
	// For damage (negative add), if it underflows and becomes positive, it's also a KO.
	if (add_i64 > 0 && new_life_i32 < prev_life) || (add_i64 < 0 && new_life_i32 > prev_life) {
		new_life_i32 = 0 // Overflow/Underflow results in KO.
	}

	// Limit value if kill is false
	if !kill && new_life_i32 <= 0 {
		if c.life > 0 || (c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0) {
			new_life_i32 = 1
		} else {
			new_life_i32 = 0
		}
	}
	if add_i64 < 0 {
		c.receivedDmg += Min(c.life, int32(-add_i64))
	}
	c.lifeSet(new_life_i32)
	// Using LifeAdd currently does not touch the red life value
	// This could be expanded in the future, as with TargetLifeAdd
}
// end of copy

// lifeAddRun: the parts of lifeAdd.Run after its parameters are read, on no redirect
func (c *Char) lifeAddRun(v int32, kill, abs bool) {
	crun := c
// bytecode.go 10097-10102: lifeAdd.Run, the value
			// Mugen forces absolute parameter when healing characters
			if v > 0 && c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
				abs = true
			}
			crun.lifeAdd(float64(v), kill, abs)
			crun.ghv.kill = kill // The kill GetHitVar must currently be set here because c.lifeAdd is also used internally
// end of copy
}

// defenceMulSetRun: defenceMulSet.Run with value given alone, as a MUGEN character's is
func (c *Char) defenceMulSetRun(v float32) {
	crun := c
// bytecode.go 11065-11073: defenceMulSet.Run, the defaults
	var val float32 = 1
	var onHit bool = false
	var mulType int32 = 1

	// Change default behavior for Mugen chars
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		onHit = true
		mulType = 0
	}
// end of copy
	val = v
// bytecode.go 11087-11095: defenceMulSet.Run, the value applied
	// Apply "value" according to "mulType"
	if mulType != 0 {
		crun.customDefense = val
	} else {
		crun.customDefense = 1.0 / val
	}

	// Apply "onHit"
	crun.defenseMulDelay = onHit
// end of copy
}
