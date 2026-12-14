// Copied verbatim from IKEMEN GO v1.0.0, src/char.go, at the lines named before each part, under IKEMEN GO's MIT
// licence (LICENCE-IKEMEN-GO.txt, beside this file). The runtime ports these (vibugen_runtime/core/entity.gd's
// front_edge_dist, back_edge_dist, their body distances, screen_pos_x_of, screen_pos_y_of, game_width, set_width,
// set_width_edge and reset_size); the oracle links them as they are.

package main

// char.go 5292-5318
func (c *Char) backEdge() float32 {
	if c.facing < 0 {
		return c.rightEdge()
	}
	return c.leftEdge()
}

func (c *Char) backEdgeBodyDist() float32 {
	// In Mugen, edge body distance is changed when the character is in statetype A or L
	// This is undocumented and doesn't seem to offer any benefit
	offset := float32(0)
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		if c.ss.stateType == ST_A {
			offset = 0.5 / c.localscl
		} else if c.ss.stateType == ST_L {
			offset = 1.0 / c.localscl
		}
	}
	return c.backEdgeDist() - c.edgeWidth[1] - offset
}

func (c *Char) backEdgeDist() float32 {
	if c.facing < 0 {
		return sys.xmax/c.localscl - c.pos[0]
	}
	return c.pos[0] - sys.xmin/c.localscl
}

// char.go 5431-5456
func (c *Char) frontEdge() float32 {
	if c.facing > 0 {
		return c.rightEdge()
	}
	return c.leftEdge()
}

func (c *Char) frontEdgeBodyDist() float32 {
	// See BackEdgeBodyDist
	offset := float32(0)
	if c.stWgi().ikemenver[0] == 0 && c.stWgi().ikemenver[1] == 0 {
		if c.ss.stateType == ST_A {
			offset = 0.5 / c.localscl
		} else if c.ss.stateType == ST_L {
			offset = 1.0 / c.localscl
		}
	}
	return c.frontEdgeDist() - c.edgeWidth[0] - offset
}

func (c *Char) frontEdgeDist() float32 {
	if c.facing > 0 {
		return sys.xmax/c.localscl - c.pos[0]
	}
	return c.pos[0] - sys.xmin/c.localscl
}

// char.go 5462-5464
func (c *Char) gameWidth() float32 {
	return c.screenWidth() / sys.cam.Scale
}

// char.go 5620-5622
func (c *Char) leftEdge() float32 {
	return sys.cam.ScreenPos[0] / c.localscl
}

// char.go 6091-6093
func (c *Char) rightEdge() float32 {
	return sys.cam.ScreenPos[0]/c.localscl + c.gameWidth()
}

// char.go 6119-6125
func (c *Char) screenPosX() float32 {
	return (c.pos[0]*c.localscl - sys.cam.ScreenPos[0]) // * sys.cam.Scale
}

func (c *Char) screenPosY() float32 {
	return (c.pos[1]*c.localscl - sys.cam.ScreenPos[1]) // * sys.cam.Scale
}

// char.go 6141-6143
func (c *Char) screenWidth() float32 {
	return float32(c.stOgi().localcoord[0])
}

// char.go 7786-7794
func (c *Char) setWidth(fw, bw float32) {
	coordRatio := (320 / c.localcoord) / c.localscl

	c.sizeWidth[0] = c.baseWidthFront()*coordRatio + fw
	c.sizeWidth[1] = c.baseWidthBack()*coordRatio + bw

	//c.updateSizeBox()
	c.setCSF(CSF_width)
}

// char.go 7815-7819
func (c *Char) setWidthEdge(fe, be float32) {
	// TODO: confirm if these don't need "coordRatio"
	c.edgeWidth = [2]float32{fe, be}
	c.setCSF(CSF_widthedge)
}
// end of copy

// actionRun's reset of the widths (the part Width's flags guard), in a function of vibugen's
func (c *Char) resetWidths() {
// char.go 11999-12006
	if !c.hitPause() {
		coordRatio := ((320 / c.localcoord) / c.localscl)
		if !c.csf(CSF_width) {
			c.sizeWidth = [2]float32{c.baseWidthFront() * coordRatio, c.baseWidthBack() * coordRatio}
		}
		if !c.csf(CSF_widthedge) {
			c.edgeWidth = [2]float32{0, 0}
		}
// end of copy
	}
}
