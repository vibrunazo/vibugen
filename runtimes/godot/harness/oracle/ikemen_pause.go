// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, src/system.go and src/bytecode.go, at the lines named before each
// part, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): the pauses, from whoever asks for one to what counts
// it down, what a pause holds, and HitAdd. The pause cases (pause_cases.go) run them in random order on three characters. The
// runtime ports them (vibugen_runtime/core/entity.gd, world.gd's step_pauses and update_tick, and state_runner.gd's
// action_prepare).

package main

import "math"

// char.go 1253-1255: HitBy.clear
func (hb *HitBy) clear() {
	*hb = HitBy{}
}

// char.go 6035-6044: Char.pauseTimeTrigger
func (c *Char) pauseTimeTrigger() int32 {
	var p int32
	if sys.supertime > 0 && c.prevSuperMovetime == 0 {
		p = sys.supertime
	}
	if sys.pausetime > 0 && c.prevPauseMovetime == 0 && p < sys.pausetime {
		p = sys.pausetime
	}
	return p
}

// char.go 7521-7553: Char.hitAdd
func (c *Char) hitAdd(h int32) {
	if h == 0 {
		return
	}

	// Add to char-side counters
	c.hitCount += h
	c.uniqHitCount += h

	// Add to enemy so it's reflected in the combo total
	if len(c.targets) > 0 {
		// Increase hits in the most recent target only
		// Previously, Ikemen increased hits in every target, but Mugen doesn't do this correction and we can't assume that's what the user wants
		for _, tid := range c.targets {
			if t := sys.playerID(tid); t != nil {
				t.receivedHits += h
				sys.fightScreen.addComboHits(c.teamside, h)
				break
			}
		}
	} else if c.teamside != -1 {
		// In Mugen, HitAdd can increase combo count even without targets
		for i, p := range sys.chars {
			if len(p) > 0 && c.teamside == ^i&1 {
				// This is a bit of a workaround for backward compatibility only
				if p[0].receivedHits != 0 || p[0].ss.moveType == MT_H {
					p[0].receivedHits += h
					sys.fightScreen.addComboHits(c.teamside, h)
				}
			}
		}
	}
}

// char.go 9155-9171: Char.setPauseTime
func (c *Char) setPauseTime(pausetime, movetime int32) {
	// Buffer a new Pause only if its timer is higher than the current one or the same player is overriding their own pause
	// This method is more complex but also fairer than Mugen, where only the last triggered pause matters
	if ^pausetime < sys.pausetimebuffer || sys.pauseplayerno == c.playerNo || c.playerNo != c.ss.sb.playerNo {
		sys.pausetimebuffer = ^pausetime
		sys.pauseplayerno = c.playerNo
		if sys.pauseendcmdbuftime < 0 || sys.pauseendcmdbuftime > pausetime {
			sys.pauseendcmdbuftime = 0
		}
	}
	c.pauseMovetime = Max(0, movetime)
	if c.pauseMovetime > pausetime {
		c.pauseMovetime = 0
	} else if sys.pausetime > 0 && c.pauseMovetime > 0 {
		c.pauseMovetime--
	}
}

// char.go 9173-9213: Char.setSuperPauseTime
func (c *Char) setSuperPauseTime(pausetime, movetime int32, unhittable bool, p2defmul float32) {
	// See setPauseTime
	if ^pausetime < sys.supertimebuffer || sys.superplayerno == c.playerNo || c.playerNo != c.ss.sb.playerNo {
		sys.supertimebuffer = ^pausetime
		sys.superplayerno = c.playerNo
		if sys.superendcmdbuftime < 0 || sys.superendcmdbuftime > pausetime {
			sys.superendcmdbuftime = 0
		}

	}

	c.superMovetime = Max(0, movetime)

	if c.superMovetime > pausetime {
		c.superMovetime = 0
	} else if sys.supertime > 0 && c.superMovetime > 0 {
		c.superMovetime--
	}

	// Because the pause will only happen in the next frame, we'll extend this timer by 1
	if unhittable {
		c.unhittableTime = pausetime + Btoi(pausetime > 0)
	}

	// Same with this timer
	c.ignoreDarkenTime = pausetime + Btoi(pausetime > 0)
	c.propagateIgnoreDarkenTime()

	// Apply superp2defmul to other teams
	// Having this here makes it stack when partners initiate a double pause. Mugen does the same
	if p2defmul != 1 {
		for i := range sys.chars {
			for j := range sys.chars[i] {
				e := sys.chars[i][j]
				if e != nil && e.teamside != c.teamside {
					e.superDefenseMulBuffer *= p2defmul
				}
			}
		}
	}
}

// char.go 9217-9253: Char.propagateIgnoreDarkenTime
func (c *Char) propagateIgnoreDarkenTime() {
	value := c.ignoreDarkenTime
	top := c

	// Find the top of the tree
	// Mugen doesn't do this. If the current helper has no ownpal, both it and its parent will darken
	if !c.ownpal {
		for {
			parent := top.parent(false)
			if parent == nil {
				break
			}
			top = parent
			if top.ownpal {
				break
			}
		}
	}

	top.ignoreDarkenTime = value

	// Propagate down the tree
	stack := []*Char{top}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, childID := range node.children {
			child := sys.playerID(childID)
			if child == nil || child.ownpal {
				continue
			}
			child.ignoreDarkenTime = value
			stack = append(stack, child)
		}
	}
}
// end of copy

// stepPauses: System.action's part for the pauses, before the characters run
func (s *System) stepPauses() {
// system.go 2836-2864: action, the two timers and the flags
		// Step pause timers
		if s.supertime > 0 {
			s.supertime--
		} else if s.pausetime > 0 {
			s.pausetime--
		}

		// Start pause timers
		// In Mugen, this seems to happen in the same frame the pause is called, after all chars run
		// Explod pausing behavior backs it up, since they pause immediately in the same frame
		// But the screen darkening only happens in the next frame and thus lasts 1 frame shorter than expected
		// Ikemen's way is a bit more consistent, but causes https://github.com/ikemen-engine/Ikemen-GO/issues/3889
		if s.supertimebuffer < 0 {
			s.supertimebuffer = ^s.supertimebuffer
			s.supertime = s.supertimebuffer
		}
		if s.pausetimebuffer < 0 {
			s.pausetimebuffer = ^s.pausetimebuffer
			s.pausetime = s.pausetimebuffer
		}

		// In Mugen 1.1, few global AssertSpecial flags persist during pauses. Seemingly only TimerFreeze
		if s.supertime <= 0 && s.pausetime <= 0 {
			s.specialFlag = 0
		} else {
			// These flags persist even during pauses
			// "NoKOSlow" added to facilitate custom slowdown. In Mugen that flag only needs to be asserted in first frame of KO slowdown
			s.specialFlag = (s.specialFlag&GSF_nokoslow | s.specialFlag&GSF_timerfreeze)
		}
// end of copy
}

// preparePause: actionPrepare's part for the pauses
func (c *Char) preparePause() {
// char.go 11722-11736: actionPrepare, whether a pause holds it
	c.pauseBool = false
	// Removing this c.cmd check makes a basic helper init incorrectly during a pause
	// TODO: Confirm why it uses c.cmd specifically
	if c.cmd != nil {
		if sys.supertime > 0 {
			c.pauseBool = c.superMovetime == 0
		} else if sys.pausetime > 0 && c.pauseMovetime == 0 {
			c.pauseBool = true
		}
	}
	// Due to the nature of how pauses are processed, these are needed to fix an "off by 1" error in the PauseTime trigger
	c.prevSuperMovetime = c.superMovetime
	c.prevPauseMovetime = c.pauseMovetime

	c.acttmp = -int8(Btoi(c.pauseBool)) * 2
// end of copy
	if !c.pauseBool && !c.hitPause() {
// char.go 11803-11810: actionPrepare, the HitBy timers
			for i := range c.hitby {
				if c.hitby[i].time > 0 {
					c.hitby[i].time--
					if c.hitby[i].time == 0 {
						c.hitby[i].clear()
					}
				}
			}
// end of copy
// char.go 11811-11820: actionPrepare, the HitOverride timers
			// HitOverride timers
			// In Mugen they decrease even during hitpause. However no issues have arised from not doing that yet
			for i := range c.hover {
				if c.hover[i].time > 0 {
					c.hover[i].time--
					if c.hover[i].time == 0 {
						c.hover[i].clear()
					}
				}
			}
// end of copy
// char.go 11827-11833: actionPrepare, its move time
			if sys.supertime > 0 {
				if c.superMovetime > 0 {
					c.superMovetime--
				}
			} else if sys.pausetime > 0 && c.pauseMovetime > 0 {
				c.pauseMovetime--
			}
// end of copy
	}
// char.go 11904-11915: actionPrepare, in a pause too
	if c.ignoreDarkenTime > 0 {
		c.ignoreDarkenTime--
	}

	// Decrease unhittable timer
	// This used to be in tick(), but Mugen Clsn display suggests it happens sooner than that
	// This also used to be CharGlobalInfo, but that made root and helpers share the same timer
	// In Mugen this timer won't decrease unless the char has a Clsn box (of any type)
	if c.unhittableTime > 0 {
		c.unhittableTime--
	}
	c.dropTargets()
// end of copy
}

// updateHurt: Char.update's part for a character in move type H, and its defence, in the frame that begins a tick
func (c *Char) updateHurt() {
// char.go 12331-12331: update, what only one that acts does
		if c.acttmp > 0 {
// char.go 12338-12351: update, the hit's offsets
			if c.ss.moveType == MT_H {
				if c.ghv.xoff != 0 {
					c.setPosX(c.pos[0]+c.ghv.xoff, false)
					c.ghv.xoff = 0
				}
				if c.ghv.yoff != 0 {
					c.setPosY(c.pos[1]+c.ghv.yoff, false)
					c.ghv.yoff = 0
				}
				if c.ghv.zoff != 0 {
					c.setPosZ(c.pos[2]+c.ghv.zoff, false)
					c.ghv.zoff = 0
				}
			}
// char.go 12364-12364: update
		}
// char.go 12366-12428: update, from move type H to the final defence
		if c.ss.moveType == MT_H {
			// Set opposing team's First Attack flag
			if sys.firstAttack[2] == 0 && (c.teamside == 0 || c.teamside == 1) {
				if sys.firstAttack[1-c.teamside] < 0 && c.ghv.playerno >= 0 && c.ghv.guarded == false {
					sys.firstAttack[1-c.teamside] = c.ghv.playerno
				}
			}
			// Cancel pause move times
			if sys.supertime <= 0 && sys.pausetime <= 0 {
				c.superMovetime, c.pauseMovetime = 0, 0
			}
			// Fall mechanics
			c.hittmp = int8(Btoi(c.ghv.fallflag)) + 1
			if c.acttmp > 0 && (c.ss.no == 5070 || c.ss.no == 5100) && c.ss.time == 1 {
				if !c.asf(ASF_nofalldefenceup) {
					c.fallDefenseMul *= c.gi().data.fall.defence_mul
				}
				if !c.asf(ASF_nofallcount) {
					c.ghv.fallcount++
				}
				// Mugen does not actually require the "fallcount" condition here
				// But that makes characters always invulnerable if their lie down time constant is <= 10
				if c.ghv.fallcount > 1 && c.ss.no == 5100 {
					if c.ghv.down_recovertime > 0 {
						c.ghv.down_recovertime = int32(math.Floor(float64(c.ghv.down_recovertime) / 2))
					}
					//if c.ghv.fallcount > 3 || c.ghv.down_recovertime <= 0 {
					if c.ghv.down_recovertime <= 10 {
						c.hitby[0].flag = ^int32(ST_SCA)
						c.hitby[0].time = 180 // Mugen uses infinite time here
					}
				}
			}
		}
		// Remove self from target lists of other players
		// In Mugen, this seems to happen only after hit detection and even if the players are paused
		// This placement makes more sense but this difference seems partially responsible for the test case in issue #1891 not working currently
		// Also https://github.com/ikemen-engine/Ikemen-GO/issues/1592
		if c.ss.moveType != MT_H || c.ss.no == 5150 {
			c.exitTarget()
		}
		c.platformPosY = 0
		c.groundAngle = 0
		// Hit detection should happen even during hitpause
		// https://github.com/ikemen-engine/Ikemen-GO/issues/1660
		c.atktmp = int8(Btoi(c.ss.moveType != MT_I || c.hitdef.reversal_attr > 0))
		c.hoverIdx = -1
		c.hoverKeepState = false
		// Apply buffered SuperPause p2defmul
		if c.superDefenseMulBuffer != 1 {
			// But only if the player was already hit
			// https://github.com/ikemen-engine/Ikemen-GO/issues/3814
			if c.ss.moveType == MT_H {
				c.superDefenseMul *= c.superDefenseMulBuffer
			}
			c.superDefenseMulBuffer = 1
		}
		// Update final defense
		var customDefense float32 = 1
		if !c.defenseMulDelay || c.ss.moveType == MT_H {
			customDefense = c.customDefense
		}
		c.finalDefense = float64(((float32(c.gi().defenceBase) * customDefense * c.superDefenseMul * c.fallDefenseMul) / 100))
// end of copy
}

// superPauseEnd: superPause.Run once its parameters are read
func (crun *Char) superPauseEnd(c *Char, fx_anim int32, fx_ffx string, fx_pos [3]float32, t, mt int32, uh bool, p2defmul float32) {
// bytecode.go 10534-10551: superPause.Run, its explod and its time
	// Add super FX
	if fx_anim >= 0 {
		if e, i := c.spawnExplod(); e != nil {
			e.animNo = fx_anim
			e.anim_ffx = fx_ffx
			e.layerno = 1
			e.ownpal = true
			e.removetime = -2
			e.pausemovetime = -1
			e.supermovetime = -1
			e.postype = PT_P1
			e.relativePos = [3]float32{fx_pos[0], fx_pos[1], fx_pos[2]}
			e.setPos(c)
			c.commitExplod(i)
		}
	}

	crun.setSuperPauseTime(t, mt, uh, p2defmul)
// end of copy
}

// pauseCommands: what CharList.commandUpdate works out for Command.Step, of one character: whether its commands' buffer times
// are held, and the ticks more a command completed now is read
func (c *Char) pauseCommands() (bool, int32) {
// char.go 13255-13260: commandUpdate, whether a pause will hold it
				act := true
				if sys.supertime > 0 {
					act = c.superMovetime != 0
				} else if sys.pausetime > 0 && c.pauseMovetime == 0 {
					act = false
				}
// char.go 13286-13307: commandUpdate, the buffering
					hpbuf := false
					pausebuf := false
					winbuf := false
					// Buffer during hitpause
					if c.hitPause() && c.gi().constants["input.pauseonhitpause"] != 0 { // TODO: Deprecated constant
						hpbuf = true
						// In Winmugen, commands were buffered for one extra frame after hitpause (but not after Pause/SuperPause)
						// This was fixed in Mugen 1.0
						if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 && c.stWgi().mugenver[0] != 1 {
							winbuf = true
						}
					}
					// Buffer during Pause and SuperPause
					if sys.supertime > 0 {
						if !act && sys.supertime <= sys.superendcmdbuftime {
							pausebuf = true
						}
					} else if sys.pausetime > 0 {
						if !act && sys.pausetime <= sys.pauseendcmdbuftime {
							pausebuf = true
						}
					}
// end of copy
// char.go 13310-13310: commandUpdate, Step's extratime
						extratime := Btoi(hpbuf || pausebuf) + Btoi(winbuf)
// end of copy
	return hpbuf || pausebuf, extratime
}
