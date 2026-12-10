package main

// What the copied IKEMEN GO code reaches outside itself, as small as it can be, written for vibugen. Each stub and why
// it cannot change an output the harness compares, or which case field varies it where it can, is listed in
// runtimes/godot/README.md ("Stubs").

// UndefinedFormatter: ToAny's return for an undefined value (only for printing).
type UndefinedFormatter struct{}

// OpCode: only rangeCheck's four range opcodes are compared, by identity.
type OpCode byte

const (
	OC_range_ii OpCode = iota
	OC_range_ie
	OC_range_ei
	OC_range_ee
)

// BytecodeExp: the operators are methods of it and take no state from it; the family evaluates its parameters with
// evalF, whose value is the case's.
type BytecodeExp struct{ f float32 }

func (be BytecodeExp) evalF(c *Char) float32 { return be.f }

// Char: the fields the family reads and writes.
type Char struct {
	id                    int32
	localscl              float32
	pos, oldPos, interPos [3]float32
	vel                   [3]float32
	facing                float32
	groundLevel           float32
	platformPosY          float32
	bindToId              int32
	bindPos, bindPosAdd   [3]float32
	playerType            bool
	nearClears            int   // enemyNearP2Clear calls
	redirect              *Char // getRedirectedChar's answer when the case redirects
	redirectMissing       bool  // the case's redirect finds no one
}

func (c *Char) isPlayerType() bool { return c.playerType }
func (c *Char) enemyNearP2Clear()  { c.nearClears++ }

type cgiVersions struct {
	ikemenver [3]uint16
	mugenver  [2]uint16
}

type System struct {
	cgi      [2]cgiVersions
	cam      struct{ Pos [3]float32 }
	charList struct{ enemyNearChanged bool }
	players  map[int32]*Char
}

var sys System

// printBytecodeError prints in IKEMEN GO; nothing compared reads it.
func (s *System) printBytecodeError(string) {}

func (s *System) playerID(id int32) *Char { return s.players[id] }

// StateControllerBase: the parameters as IKEMEN GO's compiled controller stores them, in stored order.
type scParam struct {
	id  byte
	exp []BytecodeExp
}

type StateControllerBase []scParam

func (scb StateControllerBase) run(c *Char, f func(byte, []BytecodeExp) bool) {
	for _, p := range scb {
		if !f(p.id, p.exp) {
			return
		}
	}
}

// getRedirectedChar: the case says whether the controller has a redirectid and whom it finds.
func getRedirectedChar(c *Char, sc StateControllerBase, rid byte, name string) *Char {
	if c.redirectMissing {
		return nil
	}
	if c.redirect != nil {
		return c.redirect
	}
	return c
}

// vgCopies is synthetic, written for spike S1: a Go array and a Go struct copied on assignment and when passed. A
// port that turns either copy into a reference gives other results.
func vgCopies(c *Char, v BytecodeValue) BytecodeValue {
	saved := c.pos
	c.pos[0] += 1
	c.oldPos = saved
	w := v
	w.SetI(7)
	vgBump(v)
	c.vel[2] = float32(w.value)
	return v
}

func vgBump(v BytecodeValue) {
	v.SetI(99)
}
