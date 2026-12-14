// Copied verbatim from IKEMEN GO v1.0.0, src/char.go and src/system.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these
// (vibugen_runtime/core/world.gd's push_detection, clsn_check and clsn_overlap, entity.gd's offset_x and offset_y); the
// oracle links them as they are.

package main

// char.go 13846-14142
func (cl *CharList) pushDetection(getter *Char) {
	// Stop outer loop if getter won't push
	if !getter.csf(CSF_playerpush) || getter.scf(SCF_standby) || getter.scf(SCF_disabled) {
		return
	}

	for _, c := range cl.runOrder {
		// Stop current iteration if char won't ever push
		if !c.csf(CSF_playerpush) || c.scf(SCF_standby) || c.scf(SCF_disabled) {
			continue
		}

		// AffectTeam check
		// The logic here needs to be a bit uneven because the default state (pushing enemies only) also is
		if c.teamside == getter.teamside {
			// Partners are permissive: skip only if both are in "enemy" mode
			if c.pushAffectTeam > 0 && getter.pushAffectTeam > 0 {
				continue
			}
		} else {
			// Enemies are strict: skip if either one is in "friendly" mode
			if c.pushAffectTeam < 0 || getter.pushAffectTeam < 0 {
				continue
			}
		}

		// Get size box
		// We wil check overlap for the first boxes only
		// TODO: Either check all here, or allow only one size box to exist at a time
		cbox := c.getAnySizeBox()
		gbox := getter.getAnySizeBox()

		if cbox == nil || gbox == nil {
			continue
		}

		// Y-axis check
		// Run it first because it's the fastest one
		cytop := (c.pos[1] + cbox[1]) * c.localscl
		cybot := (c.pos[1] + cbox[3]) * c.localscl
		gytop := (getter.pos[1] + gbox[1]) * getter.localscl
		gybot := (getter.pos[1] + gbox[3]) * getter.localscl

		overlapY := Min(cybot, gybot) - Max(cytop, gytop)

		// For the y-axis, an overlap of exactly 0 is also valid for pushing characters away from each other, hence '<'
		// We don't need a "zero-height case" because the y-overlap is only used as a filter, not to calculate the push distance
		if overlapY < 0 {
			continue
		}

		// X-axis check
		cposx := c.pos[0] * c.localscl
		cxleft := cbox[0] * c.localscl
		cxright := cbox[2] * c.localscl
		if c.facing < 0 {
			cxleft, cxright = -cxright, -cxleft
		}
		cxleft += cposx
		cxright += cposx

		gposx := getter.pos[0] * getter.localscl
		gxleft := gbox[0] * getter.localscl
		gxright := gbox[2] * getter.localscl
		if getter.facing < 0 {
			gxleft, gxright = -gxright, -gxleft
		}
		gxleft += gposx
		gxright += gposx

		overlapX := Min(gxright, cxright) - Max(gxleft, cxleft)

		// Zero width case
		// These can also push in Mugen
		// https://github.com/ikemen-engine/Ikemen-GO/issues/3164
		if overlapX == 0 && (cxleft == cxright || gxleft == gxright) {
			cHalfW := (cxright - cxleft) * 0.5
			gHalfW := (gxright - gxleft) * 0.5
			cCenterX := (cxright + cxleft) * 0.5
			gCenterX := (gxright + gxleft) * 0.5

			overlapX = (cHalfW + gHalfW) - Abs(cCenterX-gCenterX)
		}

		/*
			// In addition to the normal width check, Mugen also checks overlap between an undocumented "internal width" of 5 pixels
			// The normal and fallback width checks are not mixed with each other
			// Update: The addition of the zero width case makes this seemingly unnecessary
			if overlapX <= 0 {
				// We will only do it for Mugen characters because it defeats the purpose of lowering width
				cIsOld := c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0
				gIsOld := getter.stWgi().ikemenver[0] == 0 && getter.stWgi().ikemenver[1] == 0
				if cIsOld || gIsOld {
					if cIsOld {
						minwidth := 5.0 / c.localscl
						cxleft = cposx - minwidth
						cxright = cposx + minwidth
					}
					if gIsOld {
						minwidth := 5.0 / getter.localscl
						gxleft = gposx - minwidth
						gxright = gposx + minwidth
					}
					overlapX = Min(gxright, cxright) - Max(gxleft, cxleft)
				}
			}
		*/

		// X-axis fail
		// An overlap of exactly 0 is still valid because pushing may happen along the z-axis
		if overlapX < 0 {
			continue
		}

		// Z-axis check
		// We don't use the zAxisCheck function because we need the actual overlap amount
		// We'll also declare all the vars upfront but only use them if z-axis is enabled
		var overlapZ float32
		var cposz, cztop, czbot, gposz, gztop, gzbot float32

		if sys.zEnabled() {
			cposz = c.pos[2] * c.localscl
			cztop = cposz - c.sizeDepth[0]*c.localscl
			czbot = cposz + c.sizeDepth[1]*c.localscl

			gposz = getter.pos[2] * getter.localscl
			gztop = gposz - getter.sizeDepth[0]*getter.localscl
			gzbot = gposz + getter.sizeDepth[1]*getter.localscl

			overlapZ = Min(gzbot, czbot) - Max(gztop, cztop)

			// Zero depth case
			if overlapZ == 0 && (cztop == czbot || gztop == gzbot) {
				cHalfD := (czbot - cztop) * 0.5
				gHalfD := (gzbot - gztop) * 0.5
				cCenterZ := (czbot + cztop) * 0.5
				gCenterZ := (gzbot + gztop) * 0.5

				overlapZ = (cHalfD + gHalfD) - Abs(cCenterZ-gCenterZ)
			}
		}

		// Z-axis fail
		// An overlap of exactly 0 is still valid because pushing may happen along the x-axis
		if overlapZ < 0 {
			continue
		}

		// If players are barely touching but the pushing distance will be 0, just skip the no-op math
		if overlapX == 0 && overlapZ == 0 {
			continue
		}

		// Push characters away from each other
		if c.asf(ASF_sizepushonly) || getter.clsnCheck(c, 2, 2, false) {

			c.pushed, getter.pushed = true, true

			// Determine who gets pushed and the multipliers
			var cFactor, gFactor float32
			switch {
			case c.pushPriority > getter.pushPriority:
				cFactor = 0
				gFactor = getter.size.pushfactor // Maybe use other character's constant?
			case c.pushPriority < getter.pushPriority:
				cFactor = c.size.pushfactor
				gFactor = 0
			default:
				// Compare player weights and apply pushing factors
				// Weight determines which player is pushed more. Factor determines how fast the player overlap is resolved
				// We use the average factor so that the constant affects resolution speed without affecting who wins the struggle
				averageFactor := (c.size.pushfactor + getter.size.pushfactor) / 2
				totalWeight := float32(c.size.weight + getter.size.weight)
				cFactor = averageFactor * float32(getter.size.weight) / totalWeight
				gFactor = averageFactor * float32(c.size.weight) / totalWeight
			}

			// Determine in which axes to push the players
			// This needs to check both if the players have velocity or if their positions have changed
			var pushx, pushz bool
			if sys.zEnabled() && gposz != cposz { // If tied on Z axis we fall back to X pushing
				// Get distances in both axes
				distx := Abs(gposx - cposx)
				distz := Abs(gposz - cposz)

				// Check how much each axis should weigh on the decision
				// Adjust z-distance to same scale as x-distance, since character depths are usually smaller than widths
				xtotal := Abs(gxleft-gxright) + Abs(cxleft-cxright)
				ztotal := Abs(gztop-gzbot) + Abs(cztop-czbot)
				distzadj := distz
				if ztotal != 0 {
					distzadj = (xtotal / ztotal) * distz
				}

				// Push farthest axis or both if distances are similar
				similar := float32(0.75) // Ratio at which distances are considered similar. Arbitrary number. Maybe there's a better way
				if distzadj != 0 && Abs(distx/distzadj) > similar && Abs(distx/distzadj) < (1/similar) {
					pushx = true
					pushz = true
				} else if distx >= distzadj {
					pushx = true
				} else {
					pushz = true
				}
			} else {
				pushx = true
			}

			if pushx {
				tmp := getter.distX(c, getter)
				if tmp == 0 {
					// Decide direction in which to push each player in case of a tie in position
					// This also decides who gets to stay in the corner
					// Some of these checks are similar to char run order, but this approach allows better tie break control
					// https://github.com/ikemen-engine/Ikemen-GO/issues/1426
					if c.pushPriority > getter.pushPriority {
						if c.pos[0] >= 0 {
							tmp = 1
						} else {
							tmp = -1
						}
					} else if c.pushPriority < getter.pushPriority {
						if getter.pos[0] >= 0 {
							tmp = -1
						} else {
							tmp = 1
						}
					} else if c.ss.moveType == MT_H && getter.ss.moveType != MT_H {
						tmp = -c.facing
					} else if c.ss.moveType != MT_H && getter.ss.moveType == MT_H {
						tmp = getter.facing
					} else if c.ss.moveType == MT_A && getter.ss.moveType != MT_A {
						tmp = getter.facing
					} else if c.ss.moveType != MT_A && getter.ss.moveType == MT_A {
						tmp = -c.facing
					} else if c.pos[1]*c.localscl < getter.pos[1]*getter.localscl {
						tmp = getter.facing
					} else {
						tmp = -c.facing
					}
				}

				if tmp > 0 {
					if c.pushPriority >= getter.pushPriority {
						getter.pos[0] -= overlapX * gFactor / getter.localscl
					}
					if c.pushPriority <= getter.pushPriority {
						c.pos[0] += overlapX * cFactor / c.localscl
					}
				} else {
					if c.pushPriority >= getter.pushPriority {
						getter.pos[0] += overlapX * gFactor / getter.localscl
					}
					if c.pushPriority <= getter.pushPriority {
						c.pos[0] -= overlapX * cFactor / c.localscl
					}
				}

				// Clamp X positions
				c.xScreenBound()
				getter.xScreenBound()

				// Update position interpolation
				// TODO: Interpolation still looks wrong when framerate is above 60fps
				c.setPosX(c.pos[0], true)
				getter.setPosX(getter.pos[0], true)
			}

			// TODO: Z axis push might need some decision for who stays in the corner, like X axis
			if pushz {
				if gposz < cposz {
					if c.pushPriority >= getter.pushPriority {
						getter.pos[2] -= overlapZ * gFactor / getter.localscl
					}
					if c.pushPriority <= getter.pushPriority {
						c.pos[2] += overlapZ * cFactor / c.localscl
					}
				} else if gposz > cposz {
					if c.pushPriority >= getter.pushPriority {
						getter.pos[2] += overlapZ * gFactor / getter.localscl
					}
					if c.pushPriority <= getter.pushPriority {
						c.pos[2] -= overlapZ * cFactor / c.localscl
					}
				}

				// Clamp Z positions
				c.zDepthBound()
				getter.zDepthBound()

				// Update position interpolation
				c.setPosZ(c.pos[2], true)
				getter.setPosZ(getter.pos[2], true)
			}
		}
	}
}

// char.go 10141-10147
func (c *Char) offsetX() float32 {
	return float32(c.size.draw.offset[0])*c.facing + c.offset[0]/c.localscl
}

func (c *Char) offsetY() float32 {
	return float32(c.size.draw.offset[1]) + c.offset[1]/c.localscl
}

// char.go 10417-10520
func (c *Char) clsnCheck(getter *Char, charbox, getterbox int32, reqcheck bool) bool {
	// Safety checks
	if c == nil || getter == nil || c.anim == nil || getter.anim == nil {
		return false
	}

	// Clsnproxies do not hit nor get hit themselves. They act as extensions of their parent's clsn boxes.
	if c.isclsnproxy || getter.isclsnproxy {
		return false
	}

	// Determine which characters to check
	var charTotal []*Char
	if charbox == 3 {
		// Only base character for size box
		charTotal = []*Char{c}
	} else {
		// Otherwise include all proxies
		charTotal = c.flattenClsnProxies()
	}

	var getterTotal []*Char
	if getterbox == 3 {
		getterTotal = []*Char{getter}
	} else {
		getterTotal = getter.flattenClsnProxies()
	}

	// Check collision for all combinations
	for _, charSingle := range charTotal {
		for _, getterSingle := range getterTotal {
			if charSingle.clsnCheckSingle(getterSingle, charbox, getterbox, reqcheck) {
				return true
			}
		}
	}

	return false
}

func (c *Char) clsnCheckSingle(getter *Char, charbox, getterbox int32, reqcheck bool) bool {
	// Safety checks
	if c == nil || getter == nil || c.anim == nil || getter.anim == nil {
		return false
	}

	// Standby or disabled check
	if c.scf(SCF_standby) || getter.scf(SCF_standby) || c.scf(SCF_disabled) || getter.scf(SCF_disabled) {
		return false
	}

	// Projectiles trade with their Clsn2 only
	if c.asf(ASF_projtypecollision) && getter.asf(ASF_projtypecollision) {
		charbox = 2
		getterbox = 2
	}

	// Required boxes not found
	// Only Hitdef and Reversaldef do this check
	reqtype := c.hitdef.p2clsnrequire
	if reqtype > 0 {
		if (reqtype == 1 || reqtype == 2) && len(getter.getClsn(reqtype)) == 0 {
			return false
		}
	}

	// Fetch the box types that should collide
	clsn1 := c.getClsn(charbox)
	clsn2 := getter.getClsn(getterbox)

	if len(clsn1) == 0 || len(clsn2) == 0 {
		return false
	}

	// Exceptions for size boxes as they don't rescale or rotate
	charscale := c.clsnScale
	charangle := c.clsnAngle
	if charbox == 3 {
		charscale = [2]float32{c.localscl, c.localscl}
		charangle = 0
	}

	getterscale := getter.clsnScale
	getterangle := getter.clsnAngle
	if getterbox == 3 {
		getterscale = [2]float32{getter.localscl, getter.localscl}
		getterangle = 0
	}

	return sys.clsnOverlap(
		clsn1,
		charscale,
		[...]float32{c.pos[0]*c.localscl + c.offsetX()*c.localscl,
			c.pos[1]*c.localscl + c.offsetY()*c.localscl},
		c.facing,
		charangle,
		clsn2, // Getter
		getterscale,
		[...]float32{getter.pos[0]*getter.localscl + getter.offsetX()*getter.localscl,
			getter.pos[1]*getter.localscl + getter.offsetY()*getter.localscl},
		getter.facing,
		getterangle,
	)
}

// system.go 2092-2157
func (s *System) clsnOverlap(clsn1 [][4]float32, scl1, pos1 [2]float32, facing1 float32, angle1 float32,
	clsn2 [][4]float32, scl2, pos2 [2]float32, facing2 float32, angle2 float32) bool {

	// Skip function if any boxes are missing
	if clsn1 == nil || clsn2 == nil {
		return false
	}
	anface1 := facing1
	anface2 := facing2

	// Flip boxes if scale < 0
	if scl1[0] < 0 {
		facing1 *= -1
		scl1[0] *= -1
	}
	if scl2[0] < 0 {
		facing2 *= -1
		scl2[0] *= -1
	}

	// Loop through first set of boxes
	for i := 0; i < len(clsn1); i++ {
		// Calculate positions
		l1 := clsn1[i][0]
		r1 := clsn1[i][2]
		if facing1 < 0 {
			l1, r1 = -r1, -l1
		}
		left1 := l1 * scl1[0]
		right1 := r1 * scl1[0]
		top1 := clsn1[i][1] * scl1[1]
		bottom1 := clsn1[i][3] * scl1[1]

		// Loop through second set of boxes
		for j := 0; j < len(clsn2); j++ {
			// Calculate positions
			l2 := clsn2[j][0]
			r2 := clsn2[j][2]
			if facing2 < 0 {
				l2, r2 = -r2, -l2
			}
			left2 := l2 * scl2[0]
			right2 := r2 * scl2[0]
			top2 := clsn2[j][1] * scl2[1]
			bottom2 := clsn2[j][3] * scl2[1]

			// Check for overlap
			if angle1 != 0 || angle2 != 0 {
				if RectIntersect(left1+pos1[0], top1+pos1[1], right1-left1, bottom1-top1,
					left2+pos2[0], top2+pos2[1], right2-left2, bottom2-top2, pos1[0], pos1[1], pos2[0], pos2[1],
					-Rad(angle1*anface1), -Rad(angle2*anface2)) {
					return true
				}
			} else {
				if left1+pos1[0] <= right2+pos2[0] &&
					left2+pos2[0] <= right1+pos1[0] &&
					top1+pos1[1] <= bottom2+pos2[1] &&
					top2+pos2[1] <= bottom1+pos1[1] {
					return true
				}
			}
		}
	}

	return false
}
