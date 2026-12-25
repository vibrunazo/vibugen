// Copied verbatim from IKEMEN GO v1.0.0, src/char.go and src/common.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): what the hit cases run of hit detection. The
// runtime ports these (vibugen_runtime/core/world.gd's hit_detection_player, entity.gd's hittable_by_char, attr_check,
// _check_hitby_slot, _check_hitby_all_slots, has_target, has_target_of_hitdef, GetHitVar.get_juggle); the oracle links them.
// hitDetectionPlayer is copied whole (char.go 13432-13656); it calls the hit's result (ikemen_hitresult.go).

package main

// char.go 1214-1221
func (ghv GetHitVar) getJuggle(id, defaultJuggle int32) int32 {
	for _, v := range ghv.targetedBy {
		if v[0] == id {
			return v[1]
		}
	}
	return defaultJuggle
}

// char.go 1232-1236
func (ghv *GetHitVar) addId(id, juggle int32) {
	juggle = ghv.getJuggle(id, juggle)
	ghv.dropPlayerId(id)
	ghv.targetedBy = append(ghv.targetedBy, [...]int32{id, juggle})
}

// char.go 9875-9891
func (c *Char) hasTarget(id int32) bool {
	for _, tid := range c.targets {
		if tid == id {
			return true
		}
	}
	return false
}

func (c *Char) hasTargetOfHitdef(id int32) bool {
	for _, tid := range c.hitdefTargets {
		if tid == id {
			return true
		}
	}
	return false
}

// char.go 10536-10790
func (c *Char) checkHitBySlot(hb HitBy, getterno int, getterid, ghdattr, attrsca int32) bool {
	// Attribute
	// Note: State type and attack attributes must be checked individually
	attrCheck := hb.flag >= 0
	scaMatch := hb.flag&attrsca != 0
	atkMatch := hb.flag&ghdattr&^int32(ST_MASK) != 0

	// Player number
	pnoCheck := hb.playerno >= 0
	pnoMatch := hb.playerno == getterno

	// Player ID
	pidCheck := hb.playerid >= 0
	pidMatch := hb.playerid == getterid

	// For NotHitBy the hit is allowed only if no defined parameter matches
	if hb.not {
		anyMatch := (attrCheck && (scaMatch || atkMatch)) || (pnoCheck && pnoMatch) || (pidCheck && pidMatch)
		return !anyMatch
	}

	// For HitBy the hit is allowed only if all defined parameters match
	allMatch := (!attrCheck || (scaMatch && atkMatch)) && (!pnoCheck || pnoMatch) && (!pidCheck || pidMatch)
	return allMatch
}

// checkHitByAllSlots evaluates all of the character's HitBy/NotHitBy slots
// to determine if the character is vulnerable to the current attack.
func (c *Char) checkHitByAllSlots(getterno int, getterid, ghdattr, attrsca int32) bool {
	stackHit := false
	hasStackSlot := false
	nonStackHit := true

	for _, hb := range c.hitby {
		// Skip inactive slots
		if hb.time == 0 {
			continue
		}

		if hb.stack {
			// OR logic: If vulnerable in any of the stack slots, the attack will hit
			hasStackSlot = true
			if c.checkHitBySlot(hb, getterno, getterid, ghdattr, attrsca) {
				stackHit = true
			}
		} else {
			// AND logic: If there is even one slot without vulnerability, the attack will miss
			if !c.checkHitBySlot(hb, getterno, getterid, ghdattr, attrsca) {
				nonStackHit = false
			}
		}
	}

	// Combine OR (stack) and AND (non-stack)
	if hasStackSlot {
		return stackHit && nonStackHit
	}

	// Was vulnerable in all non-stack slots
	return nonStackHit
}

// Check if HitDef attributes can hit a player
func (c *Char) attrCheck(getter *Char, ghd *HitDef, gstyp StateType) bool {
	// Unhittable time invalidates anything
	if c.unhittableTime > 0 {
		return false
	}

	// Invalid attributes
	if ghd.attr <= 0 && ghd.reversal_attr <= 0 {
		return false
	}

	// ChainID check
	// In Mugen, chainID can chain from ID's set by other players. But nochainID from other players is ignored
	// TODO: Perhaps Ikemen chars should pick one behavior and stick with it instead of being inconsistent
	if ghd.chainid >= 0 && c.ghv.hitid != ghd.chainid { // && ghd.nochainid[0] == -1 {
		return false
	}

	// NoChainID check
	// TODO: In Mugen, if chainID and nochainID are the same, the attack will hit. Currently not reproduced in Ikemen
	if (len(c.ghv.targetedBy) > 0 && c.ghv.targetedBy[len(c.ghv.targetedBy)-1][0] == getter.id) || c.ghv.hitshaketime > 0 { // https://github.com/ikemen-engine/Ikemen-GO/issues/320
		for _, nci := range ghd.nochainid {
			if nci >= 0 && c.ghv.hitid == nci && c.ghv.playerid == ghd.playerid {
				return false
			}
		}
	}

	// https://github.com/ikemen-engine/Ikemen-GO/issues/308
	//if ghd.chainid < 0 {

	// ReversalDef vs HitDef attributes check
	if ghd.reversal_attr > 0 {
		if c.hitdef.IgnoreReversalDef > 0 {
			return false
		}
		// Check HitDef validity
		if c.hitdef.attr <= 0 || c.atktmp == 0 {
			return false
		}

		// Check attributes
		if (c.hitdef.attr&ghd.reversal_attr&int32(ST_MASK)) == 0 ||
			(c.hitdef.attr&ghd.reversal_attr&^int32(ST_MASK)) == 0 {
			return false
		}

		// Check guardflag
		if ghd.reversal_guardflag != IErr &&
			(ghd.reversal_guardflag&c.hitdef.guardflag == 0 || c.asf(ASF_unguardable)) {
			return false
		}

		// Check guardflag.not
		if ghd.reversal_guardflag_not != IErr &&
			(ghd.reversal_guardflag_not&c.hitdef.guardflag != 0 && !c.asf(ASF_unguardable)) {
			return false
		}

		return true
	}

	// Main hitflag checks
	if ghd.hitflag&int32(HF_H) == 0 && c.ss.stateType == ST_S ||
		ghd.hitflag&int32(HF_L) == 0 && c.ss.stateType == ST_C ||
		ghd.hitflag&int32(HF_A) == 0 && c.ss.stateType == ST_A ||
		ghd.hitflag&int32(HF_D) == 0 && c.ss.stateType == ST_L {
		return false
	}

	// "F" hitflag check
	if (ghd.hitflag&int32(HF_F) == 0 || getter.asf(ASF_nofallhitflag)) && c.hittmp >= 2 {
		return false
	}

	// "-" hitflag check
	if ghd.hitflag&int32(HF_MNS) != 0 && c.hittmp > 0 {
		return false
	}

	// "+" hitflag check
	if ghd.hitflag&int32(HF_PLS) != 0 && (c.hittmp <= 0 || c.inGuardState()) {
		return false
	}

	// Get state type (SCA) from among the Hitdef attributes
	attrsca := ghd.attr & int32(ST_MASK)
	// Note: In Mugen, invincibility is checked against the enemy's actual statetype instead of the Hitdef's SCA attribute
	// Exception for projectiles, where it respects the SCA attribute
	// Ikemen characters work as documented. Invincibility only cares about the HitDef's SCA attribute
	if getter.stWgi().ikemenver[0] == 0 && getter.stWgi().ikemenver[1] == 0 {
		if gstyp == ST_N { // Projectiles mostly
			attrsca = ghd.attr & int32(ST_MASK)
		} else {
			attrsca = int32(gstyp)
		}
	}

	// HitBy and NotHitBy checks
	if !c.checkHitByAllSlots(getter.playerNo, getter.id, ghd.attr, attrsca) {
		return false
	}

	return true
}

// Check if the enemy's (c) HitDef should lose to the player's (getter), if applicable
func (c *Char) hittableByChar(getter *Char, ghd *HitDef, gst StateType, proj bool) bool {

	// Enemy (c) always wins if they can't be hit by the player's (getter) HitDef attributes at all
	if !c.attrCheck(getter, ghd, gst) {
		return false
	}

	// Enemy (c) always loses if their HitDef already hit the player (getter)
	if c.hasTargetOfHitdef(getter.id) {
		return true
	}

	// Enemy (c) always loses if they have an invalid HitDef or ReversalDef
	if c.atktmp == 0 || (c.hitdef.attr <= 0 || c.ss.stateType == ST_L) && c.hitdef.reversal_attr <= 0 {
		return true
	}

	// Check if the enemy (c) can also hit the player (getter)
	// Used to check for instance if a lower priority exchanges with a higher priority but the higher priority Clsn1 misses
	// This could probably be a function that both players access instead of being handled like this
	countercheck := func(hd *HitDef) bool {
		if proj {
			return false
		} else {
			return (getter.atktmp >= 0 || !c.hasTarget(getter.id)) &&
				!getter.hasTargetOfHitdef(c.id) &&
				getter.attrCheck(c, hd, c.ss.stateType) &&
				c.clsnCheck(getter, 1, c.hitdef.p2clsncheck, true) &&
				sys.zAxisOverlap(c.pos[2], c.hitdef.attack_depth[0], c.hitdef.attack_depth[1], c.localscl,
					getter.pos[2], getter.sizeDepth[0], getter.sizeDepth[1], getter.localscl)
		}
	}

	// Enemy (c) ReversalDef check
	if c.hitdef.reversal_attr > 0 {
		if ghd.reversal_attr > 0 { // ReversalDef vs ReversalDef
			if countercheck(&c.hitdef) {
				c.atktmp = -1
				return getter.atktmp < 0
			}
			return true
		}
		return !countercheck(&c.hitdef)
	}

	// Enemy (c) loses if player (getter) has ReversalDef
	if ghd.reversal_attr > 0 {
		return true
	}

	// Enemy (c) loses if their HitDef has lower priority
	if c.hitdef.priority < ghd.priority {
		return true
	}

	// Enemy (c) HitDef has higher priority. Run counter check
	if c.hitdef.priority > ghd.priority {
		return !countercheck(&c.hitdef)
	}

	// Both HitDefs have same priority. Check trade types
	if ghd.priority == c.hitdef.priority {
		switch {
		case c.hitdef.prioritytype == TT_Dodge:
			return !countercheck(&c.hitdef)
		case ghd.prioritytype == TT_Dodge:
			return !countercheck(&c.hitdef)
		case ghd.prioritytype == TT_Miss:
			return !countercheck(&c.hitdef)
		case c.hitdef.prioritytype == TT_Hit:
			// if (c.hitdef.p1stateno >= 0 || c.hitdef.attr&int32(AT_AT) != 0 && ghd.hitonce != 0) && countercheck(&c.hitdef) {
			// Since the unhittabletime is what's behind needing to randomize throws, we will check it instead
			if (c.hitdef.unhittabletime[0] > 0 && ghd.hitonce != 0) && countercheck(&c.hitdef) {
				c.atktmp = -1
				return getter.atktmp < 0 || Rand(0, 1) == 1
			}
			return true
		default:
			return true
		}
	}

	// Other cases
	return true
}

// char.go 13432-13656
func (cl *CharList) hitDetectionPlayer(getter *Char) {

	// Stop outer loop if enemy is disabled
	if getter.scf(SCF_standby) || getter.scf(SCF_disabled) {
		return
	}

	getter.unsetCSF(CSF_gethit)

	// This forces an enemy list cache reset every frame
	// Has a perfomance impact and is probably not necessary in the current state of the code
	//getter.enemyNearP2Clear()

	for _, c := range cl.runOrder {
		// Stop current iteration if this char is disabled
		if c.scf(SCF_standby) || c.scf(SCF_disabled) {
			continue
		}

		if c.atktmp != 0 && c.id != getter.id &&
			(c.hitdef.affectteam == 0 || (getter.teamside != c.hitdef.teamside) == (c.hitdef.affectteam > 0)) {

			// Guard distance check
			// Mugen uses < checks so that 0 does not trigger proximity guard at 0 distance
			// Localcoord conversion is already built into the dist functions, so it will be skipped
			if c.ss.moveType == MT_A {
				var inguardx, inguardy, inguardz bool

				// Get distances
				distX := c.distX(getter, c) * c.facing
				distY := c.distY(getter, c)
				distZ := c.distZ(getter, c)

				// Check X distance
				inguardx = distX < c.hitdef.guard_dist_x[0] && distX > -c.hitdef.guard_dist_x[1]

				// Check Y distance
				if distY == 0 { // Compatibility safeguard
					inguardy = true
				} else {
					inguardy = distY > -c.hitdef.guard_dist_y[0] && distY < c.hitdef.guard_dist_y[1]
				}

				// Check Z distance
				if distZ == 0 { // Compatibility safeguard
					inguardz = true
				} else {
					inguardz = distZ > -c.hitdef.guard_dist_z[0] && distZ < c.hitdef.guard_dist_z[1]
				}

				// Set flag
				if inguardx && inguardy && inguardz {
					getter.inguarddist = true
				}
			}

			if c.helperIndex != 0 {
				// Inherit parent's or root's juggle points
				if c.inheritJuggle == 1 && c.parent(false) != nil {
					for _, v := range getter.ghv.targetedBy {
						if v[0] == c.parent(false).id {
							getter.ghv.addId(c.id, v[1])
							break
						}
					}
				} else if c.inheritJuggle == 2 && c.root(false) != nil {
					for _, v := range getter.ghv.targetedBy {
						if v[0] == c.root(false).id {
							getter.ghv.addId(c.id, v[1])
							break
						}
					}
				}
			}

			// In Mugen, you can no longer hit a standing target if you don't have enough points
			// In Mugen, you can juggle any enemy if they're not your target yet
			// If IkemenVersion, the rules are a little more consistent
			canjuggle := false
			if c.asf(ASF_nojugglecheck) ||
				c.juggle <= getter.ghv.getJuggle(c.id, c.gi().data.airjuggle) ||
				(c.gi().ikemenver[0] != 0 || c.gi().ikemenver[1] != 0) && getter.hittmp < 2 ||
				(c.gi().ikemenver[0] == 0 && c.gi().ikemenver[1] == 0 && !c.hasTarget(getter.id)) {
				canjuggle = true
			}

			// If getter can be hit by this Hitdef
			if canjuggle && c.hitdef.hitonce >= 0 && !c.hasTargetOfHitdef(getter.id) &&
				(c.hitdef.reversal_attr <= 0 || !getter.hasTargetOfHitdef(c.id)) &&
				getter.hittableByChar(c, &c.hitdef, c.ss.stateType, false) {

				// Z axis check
				// ReversalDef checks attack depth vs attack depth
				zok := true
				if c.hitdef.reversal_attr > 0 {
					zok = sys.zAxisOverlap(c.pos[2], c.hitdef.attack_depth[0], c.hitdef.attack_depth[1], c.localscl,
						getter.pos[2], getter.hitdef.attack_depth[0], getter.hitdef.attack_depth[1], getter.localscl)
				} else {
					zok = sys.zAxisOverlap(c.pos[2], c.hitdef.attack_depth[0], c.hitdef.attack_depth[1], c.localscl,
						getter.pos[2], getter.sizeDepth[0], getter.sizeDepth[1], getter.localscl)
				}

				// If collision OK then get the hit type and act accordingly
				if zok && c.clsnCheck(getter, 1, c.hitdef.p2clsncheck, true) {
					if hitResult := c.hitResultCheck(getter, nil); hitResult != 0 {
						// Check if MoveContact should be updated
						// Hit type None should also set MoveHit here
						mvc := hitResult >= -1 || c.hitdef.reversal_attr > 0

						// Attacker hitpauses were off by 1 frame in WinMugen. Mugen 1.0 fixed it
						// The way this should actually happen is that WinMugen chars have 1 subtracted from their hitpause in bytecode.go
						// But because of the order that events happen in in Ikemen, it must be fixed the other way around
						hpfix := c.gi().ikemenver[0] != 0 || c.gi().ikemenver[1] != 0 || c.gi().mugenver[0] == 1

						if Abs(hitResult) == 1 {
							if mvc {
								c.mctype = MC_Hit
								c.mctime = -1
							}
							// Successful ReversalDef
							if c.hitdef.reversal_attr > 0 {
								c.mhv.power += c.hitdef.hitgetpower

								// Precompute localcoord conversion factor
								scaleratio := c.localscl / getter.localscl

								// ReversalDef seems to set an arbitrary collection of get hit variables in Mugen
								getter.hitdef.hitflag = 0
								getter.mctype = MC_Reversed
								getter.mctime = -1
								getter.hitdefContact = true
								getter.mhv.frame = true
								getter.mhv.playerid = c.id
								getter.mhv.playerno = c.playerNo
								getter.hitdef.hitonce = -1 // Neutralize Hitdef

								if c.hitdef.unhittabletime[1] >= 0 {
									getter.unhittableTime = c.hitdef.unhittabletime[1] // 1
								}

								// Clear GetHitVars while stacking those that need it
								getter.ghv.selectiveReset(getter)

								getter.ghv.attr = c.hitdef.attr
								getter.ghv.hitid = c.hitdef.id
								getter.ghv.playerno = c.playerNo
								getter.ghv.playerid = c.id
								getter.ghv.teamside = c.hitdef.teamside
								getter.fallTime = 0

								// Fall flag
								if c.hitdef.forcenofall {
									getter.ghv.fallflag = false
								} else if !getter.ghv.fallflag {
									if getter.ss.stateType == ST_A {
										getter.ghv.fallflag = c.hitdef.air_fall != 0
									} else {
										getter.ghv.fallflag = c.hitdef.ground_fall
									}
								}

								// Fall group
								getter.ghv.fall_animtype = c.hitdef.fall_animtype
								getter.ghv.fall_xvelocity = c.hitdef.fall_xvelocity * scaleratio
								getter.ghv.fall_yvelocity = c.hitdef.fall_yvelocity * scaleratio
								getter.ghv.fall_zvelocity = c.hitdef.fall_zvelocity * scaleratio
								getter.ghv.fall_recover = c.hitdef.fall_recover
								getter.ghv.fall_recovertime = c.hitdef.fall_recovertime
								getter.ghv.fall_damage = c.hitdef.fall_damage
								getter.ghv.fall_kill = c.hitdef.fall_kill
								getter.ghv.fall_envshake_time = c.hitdef.fall_envshake_time
								getter.ghv.fall_envshake_freq = c.hitdef.fall_envshake_freq
								getter.ghv.fall_envshake_ampl = int32(float32(c.hitdef.fall_envshake_ampl) * scaleratio)
								getter.ghv.fall_envshake_phase = c.hitdef.fall_envshake_phase
								getter.ghv.fall_envshake_mul = c.hitdef.fall_envshake_mul
								getter.ghv.fall_envshake_dir = c.hitdef.fall_envshake_dir

								getter.ghv.down_recover = c.hitdef.down_recover
								if c.hitdef.down_recovertime < 0 {
									getter.ghv.down_recovertime = getter.gi().data.liedown.time
								} else {
									getter.ghv.down_recovertime = c.hitdef.down_recovertime
								}

								getter.hitdefTargetsBuffer = append(getter.hitdefTargetsBuffer, c.id)
								if getter.hittmp == 0 {
									getter.hittmp = -1
								}
								if !getter.csf(CSF_gethit) {
									getter.hitPauseTime = Max(1, c.hitdef.pausetime[1]+Btoi(hpfix))
								}
							}
							if !c.csf(CSF_gethit) && (getter.ss.stateType == ST_A && c.hitdef.air_type != HT_None ||
								getter.ss.stateType != ST_A && c.hitdef.ground_type != HT_None) {
								c.hitPauseTime = Max(1, c.hitdef.pausetime[0]+Btoi(hpfix))
								// In Mugen, the hitpause only actually takes effect in the next frame
								// In Mugen, despite hit type None being supposed to apply hitpause, that doesn't happen
								// Curiously, if a HitOverride is used the hitpause will be restored
							}
							c.uniqHitCount++
						} else {
							if mvc {
								c.mctype = MC_Guarded
								c.mctime = -1
							}
							if !c.csf(CSF_gethit) {
								c.hitPauseTime = Max(1, c.hitdef.guard_pausetime[0]+Btoi(hpfix))
							}
						}
						if c.hitdef.hitonce > 0 {
							c.hitdef.hitonce = -1
						}
						c.hitdefContact = true
						c.mhv.frame = true
						c.mhv.playerid = getter.id
						c.mhv.playerno = getter.playerNo
						if c.hitdef.unhittabletime[0] >= 0 {
							c.unhittableTime = c.hitdef.unhittabletime[0]
						}
					}
				}
			}
		}
	}
}

// common.go 30-37, 43-45: Random and Rand
func Random() int32 {
	w := sys.randseed / 127773
	sys.randseed = (sys.randseed-w*127773)*16807 - w*2836
	if sys.randseed <= 0 {
		sys.randseed += IMax - Btoi(sys.randseed == 0)
	}
	return sys.randseed
}

func Rand(min, max int32) int32 {
	return min + Random()/(IMax/(max-min+1)+1)
}

// system.go 2082-2090
func (s *System) zAxisOverlap(posz1, top1, bot1, localscl1, posz2, top2, bot2, localscl2 float32) bool {
	if s.zEnabled() {
		if (posz1+bot1)*localscl1 < (posz2-top2)*localscl2 ||
			(posz1-top1)*localscl1 > (posz2+bot2)*localscl2 {
			return false
		}
	}
	return true
}

// char.go 5667-5672
func (c *Char) moveReversed() int32 {
	if c.mctype == MC_Reversed {
		return Abs(c.mctime)
	}
	return 0
}

// end of copy

// tickContact: the part of Char.tick on what the tick's hits left
func (c *Char) tickContact() {
// char.go 12537-12559
	if c.hitdefContact {
		if c.hitdef.hitonce != 0 || c.moveReversed() != 0 {
			c.hitdef.updateStateType(c.ss.stateType)
		}
		c.hitdefContact = false
	} else if c.hitdef.ltypehit {
		c.hitdef.attr = c.hitdef.attr&^int32(ST_MASK) | int32(c.ss.stateType)
		c.hitdef.ltypehit = false
	}
	// Get Hitdef targets from the buffer. Using a buffer mitigates processing order errors
	// https://github.com/ikemen-engine/Ikemen-GO/issues/1798
	if len(c.hitdefTargetsBuffer) > 0 {
		c.hitdefTargets = append(c.hitdefTargets, c.hitdefTargetsBuffer...)
		c.hitdefTargetsBuffer = c.hitdefTargetsBuffer[:0]
	}
	if c.mctime < 0 {
		c.mctime = 1
		if c.mctype == MC_Hit {
			c.hitCount += c.hitdef.numhits
		} else if c.mctype == MC_Guarded {
			c.guardCount += c.hitdef.numhits
		}
	}
// end of copy
}
