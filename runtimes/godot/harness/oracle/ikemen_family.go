// Copied verbatim from IKEMEN GO v1.0.0, src/bytecode.go and src/char.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these; the oracle links them
// as they are.

package main

import "math"

// bytecode.go 5777-5924
type posSet StateControllerBase

const (
	posSet_x byte = iota
	posSet_y
	posSet_z
	posSet_redirectid
)

func (sc posSet) Run(c *Char, _ []int32) bool {
	crun := getRedirectedChar(c, StateControllerBase(sc), posSet_redirectid, "PosSet")
	if crun == nil {
		return false
	}

	redirscale := c.localscl / crun.localscl

	StateControllerBase(sc).run(c, func(paramID byte, exp []BytecodeExp) bool {
		switch paramID {
		case posSet_x:
			x := sys.cam.Pos[0]/crun.localscl + exp[0].evalF(c)*redirscale
			crun.setPosX(x, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = x
			}
		case posSet_y:
			y := exp[0].evalF(c)*redirscale + crun.groundLevel + crun.platformPosY
			crun.setPosY(y, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[1])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[1] = y
			}
		case posSet_z:
			z := exp[0].evalF(c) * redirscale
			crun.setPosZ(z, true)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[2])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[2] = z
			}
		}
		return true
	})
	return false
}

type posAdd posSet

func (sc posAdd) Run(c *Char, _ []int32) bool {
	crun := getRedirectedChar(c, StateControllerBase(sc), posSet_redirectid, "PosAdd")
	if crun == nil {
		return false
	}

	redirscale := c.localscl / crun.localscl

	StateControllerBase(sc).run(c, func(paramID byte, exp []BytecodeExp) bool {
		switch paramID {
		case posSet_x:
			x := exp[0].evalF(c) * redirscale
			crun.addX(x)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = x
			}
		case posSet_y:
			y := exp[0].evalF(c) * redirscale
			crun.addY(y)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[1])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[1] = y
			}
		case posSet_z:
			z := exp[0].evalF(c) * redirscale
			crun.addZ(z)
			if crun.bindToId > 0 && !math.IsNaN(float64(crun.bindPos[0])) && sys.playerID(crun.bindToId) != nil {
				crun.bindPosAdd[0] = z
			}
		}
		return true
	})
	return false
}

type velSet posSet

func (sc velSet) Run(c *Char, _ []int32) bool {
	crun := getRedirectedChar(c, StateControllerBase(sc), posSet_redirectid, "VelSet")
	if crun == nil {
		return false
	}

	redirscale := c.localscl / crun.localscl

	StateControllerBase(sc).run(c, func(paramID byte, exp []BytecodeExp) bool {
		switch paramID {
		case posSet_x:
			crun.vel[0] = exp[0].evalF(c) * redirscale
		case posSet_y:
			crun.vel[1] = exp[0].evalF(c) * redirscale
		case posSet_z:
			crun.vel[2] = exp[0].evalF(c) * redirscale
		}
		return true
	})
	return false
}

type velAdd posSet

func (sc velAdd) Run(c *Char, _ []int32) bool {
	crun := getRedirectedChar(c, StateControllerBase(sc), posSet_redirectid, "VelAdd")
	if crun == nil {
		return false
	}

	redirscale := c.localscl / crun.localscl

	StateControllerBase(sc).run(c, func(paramID byte, exp []BytecodeExp) bool {
		switch paramID {
		case posSet_x:
			crun.vel[0] += exp[0].evalF(c) * redirscale
		case posSet_y:
			crun.vel[1] += exp[0].evalF(c) * redirscale
		case posSet_z:
			crun.vel[2] += exp[0].evalF(c) * redirscale
		}
		return true
	})
	return false
}

type velMul posSet

func (sc velMul) Run(c *Char, _ []int32) bool {
	crun := getRedirectedChar(c, StateControllerBase(sc), posSet_redirectid, "VelMul")
	if crun == nil {
		return false
	}

	StateControllerBase(sc).run(c, func(paramID byte, exp []BytecodeExp) bool {
		switch paramID {
		case posSet_x:
			crun.vel[0] *= exp[0].evalF(c)
		case posSet_y:
			crun.vel[1] *= exp[0].evalF(c)
		case posSet_z:
			crun.vel[2] *= exp[0].evalF(c)
		}
		return true
	})
	return false
}

// char.go 7467-7519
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

func (c *Char) setPosY(y float32, all bool) { // This function mostly exists right now so we don't forget to use the other two
	c.pos[1] = y

	if all {
		c.oldPos[1], c.interPos[1] = y, y
	}
}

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

func (c *Char) addX(x float32) {
	c.setPosX(c.pos[0]+x*c.facing, true)
}

func (c *Char) addY(y float32) {
	c.setPosY(c.pos[1]+y, true)
}

func (c *Char) addZ(z float32) {
	c.setPosZ(c.pos[2]+z, false)
}
