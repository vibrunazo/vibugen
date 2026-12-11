// Copied verbatim from IKEMEN GO v1.0.0, src/input.go and src/common.go, at the lines named before each part, under
// IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file): the input buffer and the command matcher, and
// what compiles a command definition. The runtime ports the matcher; the oracle links these as they are.
//
// This module is go 1.24, where a range loop's variable is new in each iteration; IKEMEN GO v1.0.0's go.mod is go
// 1.20, where one variable serves them all. `go build -gcflags=-d=loopvar=2 .` lists one loop here whose semantics
// that changes: input.go's `for _, part := range keyParts` (input.go 2067). Its closures (getChar, nextChar,
// parseChargeTime) read and write part only in the iteration that made them; nothing keeps them, runs them later or
// takes part's address. So the two semantics give the same results there (read).

package main

import (
	"fmt"
	"math"
	"strings"
)

// input.go 15-68: the command key and its kinds
// CommandList > Command > CommandStep > CommandStepKey
type CommandStepKey struct {
	key        CommandKey
	slash      bool
	tilde      bool
	dollar     bool
	chargetime int32
}

type CommandKey byte

const (
	CK_U CommandKey = iota
	CK_D
	CK_B
	CK_F
	CK_L
	CK_R
	CK_UB
	CK_UF
	CK_DB
	CK_DF
	CK_UL
	CK_UR
	CK_DL
	CK_DR
	CK_N
	CK_a
	CK_b
	CK_c
	CK_x
	CK_y
	CK_z
	CK_s
	CK_d
	CK_w
	CK_m
)

func (ck CommandStepKey) IsDirectionPress() bool {
	return !ck.tilde && ck.key >= CK_U && ck.key <= CK_N
}

func (ck CommandStepKey) IsDirectionRelease() bool {
	return ck.tilde && ck.key >= CK_U && ck.key <= CK_N
}

func (ck CommandStepKey) IsButtonPress() bool {
	return !ck.tilde && ck.key >= CK_a && ck.key <= CK_m
}

func (ck CommandStepKey) IsButtonRelease() bool {
	return ck.tilde && ck.key >= CK_a && ck.key <= CK_m
}

// input.go 418-438: the key remap and the input reader
type CommandKeyRemap struct {
	a, b, c, x, y, z, s, d, w, m CommandKey
}

func NewCommandKeyRemap() *CommandKeyRemap {
	return &CommandKeyRemap{CK_a, CK_b, CK_c, CK_x, CK_y, CK_z, CK_s, CK_d, CK_w, CK_m}
}

type InputReader struct {
	SocdAllow          [4]bool // Up, down, back, forward
	SocdFirst          [4]bool
	ButtonAssistBuffer [9]bool
}

func NewInputReader() *InputReader {
	return &InputReader{}
}

func (ir *InputReader) Reset() {
	*ir = InputReader{}
}

// input.go 497-631: InputReader.SocdResolution
func (ir *InputReader) SocdResolution(U, D, B, F bool) (bool, bool, bool, bool) {
	method := sys.cfg.Input.SOCDResolution

	// Resolve U and D conflicts based on SOCD resolution config
	resolveUD := func(U, D bool) (bool, bool) {
		// Check first direction held
		if method == 1 || method == 3 {
			if U || D {
				if !U {
					ir.SocdFirst[0] = false
				}
				if !D {
					ir.SocdFirst[1] = false
				}
				if !ir.SocdFirst[0] && !ir.SocdFirst[1] {
					if D {
						ir.SocdFirst[1] = true
					} else {
						ir.SocdFirst[0] = true
					}
				}
			} else {
				ir.SocdFirst[0] = false
				ir.SocdFirst[1] = false
			}
		}
		// Apply SOCD resolution according to config
		if D && U {
			switch method {
			case 0: // Allow both directions (no resolution)
				ir.SocdAllow[0] = true
				ir.SocdAllow[1] = true
			case 1: // Last direction priority
				if ir.SocdFirst[0] {
					ir.SocdAllow[0] = false
					ir.SocdAllow[1] = true
				} else {
					ir.SocdAllow[0] = true
					ir.SocdAllow[1] = false
				}
			case 2: // Absolute priority (offense over defense)
				ir.SocdAllow[0] = true
				ir.SocdAllow[1] = false
			case 3: // First direction priority
				if ir.SocdFirst[0] {
					ir.SocdAllow[0] = true
					ir.SocdAllow[1] = false
				} else {
					ir.SocdAllow[0] = false
					ir.SocdAllow[1] = true
				}
			default: // Deny either direction (neutral resolution)
				ir.SocdAllow[0] = false
				ir.SocdAllow[1] = false
			}
		} else {
			ir.SocdAllow[0] = true
			ir.SocdAllow[1] = true
		}

		return U, D
	}

	// Resolve B and F conflicts based on SOCD resolution config
	resolveBF := func(B, F bool) (bool, bool) {
		// Check first direction held
		if method == 1 || method == 3 {
			if B || F {
				if !B {
					ir.SocdFirst[2] = false
				}
				if !F {
					ir.SocdFirst[3] = false
				}
				if !ir.SocdFirst[2] && !ir.SocdFirst[3] {
					if B {
						ir.SocdFirst[2] = true
					} else {
						ir.SocdFirst[3] = true
					}
				}
			} else {
				ir.SocdFirst[2] = false
				ir.SocdFirst[3] = false
			}
		}
		// Apply SOCD resolution according to config
		if B && F {
			switch method {
			case 0: // Allow both directions (no resolution)
				ir.SocdAllow[2] = true
				ir.SocdAllow[3] = true
			case 1: // Last direction priority
				if ir.SocdFirst[3] {
					ir.SocdAllow[2] = true
					ir.SocdAllow[3] = false
				} else {
					ir.SocdAllow[2] = false
					ir.SocdAllow[3] = true
				}
			case 2: // Absolute priority (offense over defense)
				ir.SocdAllow[2] = false
				ir.SocdAllow[3] = true
			case 3: // First direction priority
				if ir.SocdFirst[3] {
					ir.SocdAllow[2] = false
					ir.SocdAllow[3] = true
				} else {
					ir.SocdAllow[2] = true
					ir.SocdAllow[3] = false
				}
			default: // Deny either direction (neutral resolution)
				ir.SocdAllow[2] = false
				ir.SocdAllow[3] = false
			}
		} else {
			ir.SocdAllow[2] = true
			ir.SocdAllow[3] = true
		}

		return B, F
	}

	// Resolve up and down
	U, D = resolveUD(U, D)
	// Resolve back and forward
	B, F = resolveBF(B, F)
	// Apply resulting resolution
	U = U && ir.SocdAllow[0]
	D = D && ir.SocdAllow[1]
	B = B && ir.SocdAllow[2]
	F = F && ir.SocdAllow[3]

	return U, D, B, F
}

// input.go 673-1861: InputBuffer: its update, State, StateCharge; Command.GreaterCheckFail
type InputBuffer struct {
	InputReader                            *InputReader
	Bb, Db, Fb, Ub, Lb, Rb, Nb             int32 // Current state of buffer
	ab, bb, cb, xb, yb, zb, sb, db, wb, mb int32
	Bp, Dp, Fp, Up, Lp, Rp, Np             int32 // Previous state of buffer
	ap, bp, cp, xp, yp, zp, sp, dp, wp, mp int32
}

func NewInputBuffer() *InputBuffer {
	return &InputBuffer{
		InputReader: NewInputReader(),
	}
}

func (ib *InputBuffer) Reset() {
	ir := ib.InputReader
	*ib = InputBuffer{
		InputReader: ir,
	}
	ib.InputReader.Reset()
}

// Updates how long ago a char pressed or released a button
func (ib *InputBuffer) updateInputTime(U, D, L, R, B, F, a, b, c, x, y, z, s, d, w, m bool) {
	// Save previous buffer state before updating
	ib.Up = ib.Ub
	ib.Dp = ib.Db
	ib.Lp = ib.Lb
	ib.Rp = ib.Rb
	ib.Bp = ib.Bb
	ib.Fp = ib.Fb
	ib.Np = ib.Nb
	ib.ap = ib.ab
	ib.bp = ib.bb
	ib.cp = ib.cb
	ib.xp = ib.xb
	ib.yp = ib.yb
	ib.zp = ib.zb
	ib.sp = ib.sb
	ib.dp = ib.db
	ib.wp = ib.wb
	ib.mp = ib.mb

	// Function to update current buffer state of each key
	update := func(held bool, buffer *int32) {
		// Detect change
		if held != (*buffer > 0) {
			if held {
				*buffer = 1
			} else {
				*buffer = -1
			}
			return
		}

		// Advance buffer timer
		if held {
			*buffer += 1
		} else {
			*buffer -= 1
		}
	}

	// Directions
	update(U, &ib.Ub)
	update(D, &ib.Db)
	update(L, &ib.Lb)
	update(R, &ib.Rb)
	update(B, &ib.Bb)
	update(F, &ib.Fb)

	// Neutral
	nodir := !(U || D || L || R || B || F)
	update(nodir, &ib.Nb)

	// Buttons
	update(a, &ib.ab)
	update(b, &ib.bb)
	update(c, &ib.cb)
	update(x, &ib.xb)
	update(y, &ib.yb)
	update(z, &ib.zb)
	update(s, &ib.sb)
	update(d, &ib.db)
	update(w, &ib.wb)
	update(m, &ib.mb)
}

// Get the state of any symbol/key combination
// An attempt was made to cache these states in a map, but computing them every time is already faster than looking up a map
func (__ *InputBuffer) State(ck CommandStepKey) int32 {

	// Hold simple directions
	if !ck.tilde && !ck.dollar {
		switch ck.key {

		case CK_U:
			conflict := -Max(__.Bb, Max(__.Db, __.Fb))
			intended := __.Ub
			return Min(conflict, intended)

		case CK_D:
			conflict := -Max(__.Bb, Max(__.Ub, __.Fb))
			intended := __.Db
			return Min(conflict, intended)

		case CK_B:
			conflict := -Max(__.Db, Max(__.Ub, __.Fb))
			intended := __.Bb
			return Min(conflict, intended)

		case CK_F:
			conflict := -Max(__.Db, Max(__.Ub, __.Bb))
			intended := __.Fb
			return Min(conflict, intended)

		case CK_L:
			conflict := -Max(__.Db, Max(__.Ub, __.Rb))
			intended := __.Lb
			return Min(conflict, intended)

		case CK_R:
			conflict := -Max(__.Db, Max(__.Ub, __.Lb))
			intended := __.Rb
			return Min(conflict, intended)

		case CK_UF:
			conflict := -Max(__.Db, __.Bb)
			intended := Min(__.Ub, __.Fb)
			return Min(conflict, intended)

		case CK_UB:
			conflict := -Max(__.Db, __.Fb)
			intended := Min(__.Ub, __.Bb)
			return Min(conflict, intended)

		case CK_DF:
			conflict := -Max(__.Ub, __.Bb)
			intended := Min(__.Db, __.Fb)
			return Min(conflict, intended)

		case CK_DB:
			conflict := -Max(__.Ub, __.Fb)
			intended := Min(__.Db, __.Bb)
			return Min(conflict, intended)

		case CK_UL:
			conflict := -Max(__.Db, __.Rb)
			intended := Min(__.Ub, __.Lb)
			return Min(conflict, intended)

		case CK_UR:
			conflict := -Max(__.Db, __.Lb)
			intended := Min(__.Ub, __.Rb)
			return Min(conflict, intended)

		case CK_DL:
			conflict := -Max(__.Ub, __.Rb)
			intended := Min(__.Db, __.Lb)
			return Min(conflict, intended)

		case CK_DR:
			conflict := -Max(__.Ub, __.Lb)
			intended := Min(__.Db, __.Rb)
			return Min(conflict, intended)

		case CK_N:
			return __.Nb

		}
	}

	// This would be the proper way to do it but it breaks some legacy characters
	// TODO: Add new symbol with this behavior
	/*
		// Hold dollar directions
		if !ck.tilde && ck.dollar {
			switch ck.key {

			case CK_U:
				return __.Ub

			case CK_D:
				return __.Db

			case CK_B:
				return __.Bb

			case CK_F:
				return __.Fb

			case CK_L:
				return __.Lb

			case CK_R:
				return __.Rb

			// What '$' seems to do in Mugen is ignore conflicting directions
			// So it also works on diagonals. For instance, $DB is true even if you also press U or F, but DB isn't
			case CK_UB:
				return Min(__.Ub, __.Bb)

			case CK_UF:
				return Min(__.Ub, __.Fb)

			case CK_DB:
				return Min(__.Db, __.Bb)

			case CK_DF:
				return Min(__.Db, __.Fb)

			case CK_UL:
				return Min(__.Ub, __.Lb)

			case CK_UR:
				return Min(__.Ub, __.Rb)

			case CK_DL:
				return Min(__.Db, __.Lb)

			case CK_DR:
				return Min(__.Db, __.Rb)

			}
		}
	*/

	// Hold dollar directions
	// The backward compatible way
	if !ck.tilde && ck.dollar {
		switch ck.key {

		case CK_U:
			if __.Ub > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_D:
			if __.Db > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_B:
			if __.Bb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_F:
			if __.Fb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_L:
			if __.Lb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		case CK_R:
			if __.Rb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		// What '$' seems to do in Mugen is ignore conflicting directions
		// So it also works on diagonals. For instance, $DB is true even if you also press U or F, but DB isn't
		case CK_UB:
			if __.Ub > 0 && __.Bb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_UF:
			if __.Ub > 0 && __.Fb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_DB:
			if __.Db > 0 && __.Bb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_DF:
			if __.Db > 0 && __.Fb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_UL:
			if __.Ub > 0 && __.Lb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		case CK_UR:
			if __.Ub > 0 && __.Rb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		case CK_DL:
			if __.Db > 0 && __.Lb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		case CK_DR:
			if __.Db > 0 && __.Rb > 0 {
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb), Abs(__.Rb))
			}

		}
	}

	// Release simple directions
	if ck.tilde && !ck.dollar {
		switch ck.key {
		case CK_U:
			// If already not held or still held in the previous frame. Prevents for instance UF from trigger ~U
			// https://github.com/ikemen-engine/Ikemen-GO/issues/2626
			if __.Ub < 0 || __.Up > 0 {
				conflict := -Max(__.Bb, Max(__.Db, __.Fb))
				intended := __.Ub
				return -Min(conflict, intended)
			}

		case CK_D:
			if __.Db < 0 || __.Dp > 0 {
				conflict := -Max(__.Bb, Max(__.Ub, __.Fb))
				intended := __.Db
				return -Min(conflict, intended)
			}

		case CK_B:
			if __.Bb < 0 || __.Bp > 0 {
				conflict := -Max(__.Db, Max(__.Ub, __.Fb))
				intended := __.Bb
				return -Min(conflict, intended)
			}

		case CK_F:
			if __.Fb < 0 || __.Fp > 0 {
				conflict := -Max(__.Db, Max(__.Ub, __.Bb))
				intended := __.Fb
				return -Min(conflict, intended)
			}

		case CK_L:
			if __.Lb < 0 || __.Lp > 0 {
				conflict := -Max(__.Db, Max(__.Ub, __.Rb))
				intended := __.Lb
				return -Min(conflict, intended)
			}

		case CK_R:
			if __.Rb < 0 || __.Rp > 0 {
				conflict := -Max(__.Db, Max(__.Ub, __.Lb))
				intended := __.Rb
				return -Min(conflict, intended)
			}

		case CK_UF:
			if (__.Ub < 0 || __.Up > 0) && (__.Fb < 0 || __.Fp > 0) {
				conflict := -Max(__.Db, __.Bb)
				intended := Min(__.Ub, __.Fb)
				return -Min(conflict, intended)
			}

		case CK_UB:
			if (__.Ub < 0 || __.Up > 0) && (__.Bb < 0 || __.Bp > 0) {
				conflict := -Max(__.Db, __.Fb)
				intended := Min(__.Ub, __.Bb)
				return -Min(conflict, intended)
			}

		case CK_DF:
			if (__.Db < 0 || __.Dp > 0) && (__.Fb < 0 || __.Fp > 0) {
				conflict := -Max(__.Ub, __.Bb)
				intended := Min(__.Db, __.Fb)
				return -Min(conflict, intended)
			}

		case CK_DB:
			if (__.Db < 0 || __.Dp > 0) && (__.Bb < 0 || __.Bp > 0) {
				conflict := -Max(__.Ub, __.Fb)
				intended := Min(__.Db, __.Bb)
				return -Min(conflict, intended)
			}

		case CK_UL:
			if (__.Ub < 0 || __.Up > 0) && (__.Lb < 0 || __.Lp > 0) {
				conflict := -Max(__.Db, __.Rb)
				intended := Min(__.Ub, __.Lb)
				return -Min(conflict, intended)
			}

		case CK_UR:
			if (__.Ub < 0 || __.Up > 0) && (__.Rb < 0 || __.Rp > 0) {
				conflict := -Max(__.Db, __.Lb)
				intended := Min(__.Ub, __.Rb)
				return -Min(conflict, intended)
			}

		case CK_DL:
			if (__.Db < 0 || __.Dp > 0) && (__.Lb < 0 || __.Lp > 0) {
				conflict := -Max(__.Ub, __.Rb)
				intended := Min(__.Db, __.Lb)
				return -Min(conflict, intended)
			}

		case CK_DR:
			if (__.Db < 0 || __.Dp > 0) && (__.Rb < 0 || __.Rp > 0) {
				conflict := -Max(__.Ub, __.Lb)
				intended := Min(__.Db, __.Rb)
				return -Min(conflict, intended)
			}

		case CK_N:
			return -__.Nb

		}
	}

	// This would be the proper way to do it but it breaks some legacy characters
	// TODO: Add new symbol with this behavior
	/*
		// Release dollar directions
		if ck.tilde && ck.dollar {
			switch ck.key {
			case CK_U:
				if __.Ub < 0 || __.Up > 0 {
					return -__.Ub
				}

			case CK_D:
				if __.Db < 0 || __.Dp > 0 {
					return -__.Db
				}

			case CK_B:
				if __.Bb < 0 || __.Bp > 0 {
					return -__.Bb
				}

			case CK_F:
				if __.Fb < 0 || __.Fp > 0 {
					return -__.Fb
				}

			case CK_L:
				if __.Lb < 0 || __.Lp > 0 {
					return -__.Lb
				}

			case CK_R:
				if __.Rb < 0 || __.Rp > 0 {
					return -__.Rb
				}

			case CK_UB:
				if (__.Ub < 0 || __.Up > 0) && (__.Bb < 0 || __.Bp > 0) {
					return -Min(__.Ub, __.Bb)
				}

			case CK_UF:
				if (__.Ub < 0 || __.Up > 0) && (__.Fb < 0 || __.Fp > 0) {
					return -Min(__.Ub, __.Fb)
				}

			case CK_DB:
				if (__.Db < 0 || __.Dp > 0) && (__.Bb < 0 || __.Bp > 0) {
					return -Min(__.Db, __.Bb)
				}

			case CK_DF:
				if (__.Db < 0 || __.Dp > 0) && (__.Fb < 0 || __.Fp > 0) {
					return -Min(__.Db, __.Fb)
				}

			case CK_UL:
				if (__.Ub < 0 || __.Up > 0) && (__.Lb < 0 || __.Lp > 0) {
					return -Min(__.Ub, __.Lb)
				}

			case CK_UR:
				if (__.Ub < 0 || __.Up > 0) && (__.Rb < 0 || __.Rp > 0) {
					return -Min(__.Ub, __.Rb)
				}

			case CK_DL:
				if (__.Db < 0 || __.Dp > 0) && (__.Lb < 0 || __.Lp > 0) {
					return -Min(__.Db, __.Lb)
				}

			case CK_DR:
				if (__.Db < 0 || __.Dp > 0) && (__.Rb < 0 || __.Rp > 0) {
					return -Min(__.Db, __.Rb)
				}
			}
		}
	*/

	// Release dollar directions
	// The backward compatible way
	if ck.tilde && ck.dollar {
		switch ck.key {

		case CK_U:
			if __.Ub < 0 || __.Up > 0 {
				if __.Ub < 0 {
					return -__.Ub
				}
				return Min(Abs(__.Db), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_D:
			if __.Db < 0 || __.Dp > 0 {
				if __.Db < 0 {
					return -__.Db
				}
				return Min(Abs(__.Ub), Abs(__.Bb), Abs(__.Fb))
			}

		case CK_B:
			if __.Bb < 0 || __.Bp > 0 {
				if __.Bb < 0 {
					return -__.Bb
				}
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Fb))
			}

		case CK_F:
			if __.Fb < 0 || __.Fp > 0 {
				if __.Fb < 0 {
					return -__.Fb
				}
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb))
			}

		case CK_L:
			if __.Lb < 0 || __.Lp > 0 {
				if __.Lb < 0 {
					return -__.Lb
				}
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Rb))
			}

		case CK_R:
			if __.Rb < 0 || __.Rp > 0 {
				if __.Rb < 0 {
					return -__.Rb
				}
				return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Lb))
			}

		case CK_UB:
			if (__.Ub < 0 || __.Up > 0) && (__.Bb < 0 || __.Bp > 0) {
				if __.Ub < 0 || __.Bb < 0 {
					return -Min(__.Ub, __.Bb)
				}
				return Min(Abs(__.Db), Abs(__.Fb))
			}

		case CK_UF:
			if (__.Ub < 0 || __.Up > 0) && (__.Fb < 0 || __.Fp > 0) {
				if __.Ub < 0 || __.Fb < 0 {
					return -Min(__.Ub, __.Fb)
				}
				return Min(Abs(__.Db), Abs(__.Bb))
			}

		case CK_DB:
			if (__.Db < 0 || __.Dp > 0) && (__.Bb < 0 || __.Bp > 0) {
				if __.Db < 0 || __.Bb < 0 {
					return -Min(__.Db, __.Bb)
				}
				return Min(Abs(__.Ub), Abs(__.Fb))
			}

		case CK_DF:
			if (__.Db < 0 || __.Dp > 0) && (__.Fb < 0 || __.Fp > 0) {
				if __.Db < 0 || __.Fb < 0 {
					return -Min(__.Db, __.Fb)
				}
				return Min(Abs(__.Ub), Abs(__.Bb))
			}

		case CK_UL:
			if (__.Ub < 0 || __.Up > 0) && (__.Lb < 0 || __.Lp > 0) {
				if __.Ub < 0 || __.Lb < 0 {
					return -Min(__.Ub, __.Lb)
				}
				return Min(Abs(__.Db), Abs(__.Rb))
			}

		case CK_UR:
			if (__.Ub < 0 || __.Up > 0) && (__.Rb < 0 || __.Rp > 0) {
				if __.Ub < 0 || __.Rb < 0 {
					return -Min(__.Ub, __.Rb)
				}
				return Min(Abs(__.Db), Abs(__.Rb))
			}

		case CK_DL:
			if (__.Db < 0 || __.Dp > 0) && (__.Lb < 0 || __.Lp > 0) {
				if __.Db < 0 || __.Lb < 0 {
					return -Min(__.Db, __.Lb)
				}
				return Min(Abs(__.Ub), Abs(__.Rb))
			}

		case CK_DR:
			if (__.Db < 0 || __.Dp > 0) && (__.Rb < 0 || __.Rp > 0) {
				if __.Db < 0 || __.Rb < 0 {
					return -Min(__.Db, __.Rb)
				}
				return Min(Abs(__.Ub), Abs(__.Rb))
			}
		}

	}

	// Hold buttons
	if !ck.tilde {
		switch ck.key {

		case CK_a:
			return __.ab

		case CK_b:
			return __.bb

		case CK_c:
			return __.cb

		case CK_x:
			return __.xb

		case CK_y:
			return __.yb

		case CK_z:
			return __.zb

		case CK_s:
			return __.sb

		case CK_d:
			return __.db

		case CK_w:
			return __.wb

		case CK_m:
			return __.mb

		}
	}

	// Release buttons
	if ck.tilde {
		switch ck.key {
		case CK_a:
			if __.ab < 0 || __.ap > 0 {
				return -__.ab
			}

		case CK_b:
			if __.bb < 0 || __.bp > 0 {
				return -__.bb
			}

		case CK_c:
			if __.cb < 0 || __.cp > 0 {
				return -__.cb
			}

		case CK_x:
			if __.xb < 0 || __.xp > 0 {
				return -__.xb
			}

		case CK_y:
			if __.yb < 0 || __.yp > 0 {
				return -__.yb
			}

		case CK_z:
			if __.zb < 0 || __.zp > 0 {
				return -__.zb
			}

		case CK_s:
			if __.sb < 0 || __.sp > 0 {
				return -__.sb
			}

		case CK_d:
			if __.db < 0 || __.dp > 0 {
				return -__.db
			}

		case CK_w:
			if __.wb < 0 || __.wp > 0 {
				return -__.wb
			}

		case CK_m:
			if __.mb < 0 || __.mp > 0 {
				return -__.mb
			}
		}
	}

	// Special $N (and ~$N) case
	// This one somehow returns "any change" in Mugen. Since "any neutral" is useless anyway we'll just add support for that
	if ck.dollar && ck.key == CK_N {
		return Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb), Abs(__.ab), Abs(__.bb), Abs(__.cb), Abs(__.xb), Abs(__.yb), Abs(__.zb), Abs(__.sb), Abs(__.db), Abs(__.wb))
	}

	return 0
}

// Return charge time of a key
func (ib *InputBuffer) StateCharge(ck CommandStepKey) int32 {
	// Ignore a direction that was just pressed
	// Fixes an issue where charge for a strict direction release (e.g. ~B) will be overridden if you press a different direction in the next frame
	// This is a consequence of imagining charge as "release" like Elecbyte did. Of course, Mugen has that same issue
	ignoreRecent := func(buf int32) int32 {
		if buf == 1 {
			return math.MinInt32
		}
		return buf
	}

	// Hold dollar directions
	if !ck.tilde && ck.dollar {
		switch ck.key {

		case CK_U:
			return ib.Ub

		case CK_D:
			return ib.Db

		case CK_B:
			return ib.Bb

		case CK_F:
			return ib.Fb

		case CK_L:
			return ib.Lb

		case CK_R:
			return ib.Rb

		}
	}

	// Release dollar directions
	if ck.tilde && ck.dollar {
		switch ck.key {

		case CK_U:
			return ib.Up // Check previous buffer state instead

		case CK_D:
			return ib.Dp

		case CK_B:
			return ib.Bp

		case CK_F:
			return ib.Fp

		case CK_L:
			return ib.Lp

		case CK_R:
			return ib.Rp

		}
	}

	// Hold simple directions
	// Mugen doesn't use "hold charge" but we could in the future
	if !ck.tilde && !ck.dollar {
		switch ck.key {

		case CK_U:
			conflict := -Max(ib.Db, Max(ib.Bb, ib.Fb))
			strict := Min(conflict, ib.Ub)
			return Max(0, strict)

		case CK_D:
			conflict := -Max(ib.Ub, Max(ib.Bb, ib.Fb))
			strict := Min(conflict, ib.Db)
			return Max(0, strict)

		case CK_B:
			conflict := -Max(ib.Ub, Max(ib.Db, ib.Fb))
			strict := Min(conflict, ib.Bb)
			return Max(0, strict)

		case CK_F:
			conflict := -Max(ib.Ub, Max(ib.Db, ib.Bb))
			strict := Min(conflict, ib.Fb)
			return Max(0, strict)

		case CK_L:
			conflict := -Max(ib.Ub, Max(ib.Db, ib.Rb))
			strict := Min(conflict, ib.Lb)
			return Max(0, strict)

		case CK_R:
			conflict := -Max(ib.Ub, Max(ib.Db, ib.Lb))
			strict := Min(conflict, ib.Rb)
			return Max(0, strict)

		case CK_UF:
			conflict := -Max(ib.Db, ib.Bb) // Just in case of SOCD funny business
			strict := Min(conflict, Min(ib.Ub, ib.Fb))
			return Max(0, strict)

		case CK_UB:
			conflict := -Max(ib.Db, ib.Fb)
			strict := Min(conflict, Min(ib.Ub, ib.Bb))
			return Max(0, strict)

		case CK_DF:
			conflict := -Max(ib.Ub, ib.Bb)
			strict := Min(conflict, Min(ib.Db, ib.Fb))
			return Max(0, strict)

		case CK_DB:
			conflict := -Max(ib.Ub, ib.Fb)
			strict := Min(conflict, Min(ib.Db, ib.Bb))
			return Max(0, strict)

		case CK_UL:
			conflict := -Max(ib.Db, ib.Rb)
			strict := Min(conflict, Min(ib.Ub, ib.Lb))
			return Max(0, strict)

		case CK_UR:
			conflict := -Max(ib.Db, ib.Lb)
			strict := Min(conflict, Min(ib.Ub, ib.Rb))
			return Max(0, strict)

		case CK_DL:
			conflict := -Max(ib.Ub, ib.Rb)
			strict := Min(conflict, Min(ib.Db, ib.Lb))
			return Max(0, strict)

		case CK_DR:
			conflict := -Max(ib.Ub, ib.Lb)
			strict := Min(conflict, Min(ib.Db, ib.Rb))
			return Max(0, strict)

		case CK_N: // CK_Ns, CK_N: // TODO: Mugen's bugged $N
			return ib.Nb
		}
	}

	// Release simple directions
	if ck.tilde && !ck.dollar {
		switch ck.key {

		case CK_U:
			B := ignoreRecent(ib.Bb)
			D := ignoreRecent(ib.Db)
			F := ignoreRecent(ib.Fb)
			conflict := -Max(B, Max(D, F))
			strict := Min(conflict, ib.Up)
			return Max(0, strict)

		case CK_D:
			U := ignoreRecent(ib.Ub)
			B := ignoreRecent(ib.Bb)
			F := ignoreRecent(ib.Fb)
			conflict := -Max(U, Max(B, F))
			strict := Min(conflict, ib.Dp)
			return Max(0, strict)

		case CK_B:
			U := ignoreRecent(ib.Ub)
			D := ignoreRecent(ib.Db)
			F := ignoreRecent(ib.Fb)
			conflict := -Max(U, Max(D, F))
			strict := Min(conflict, ib.Bp)
			return Max(0, strict)

		case CK_F:
			U := ignoreRecent(ib.Ub)
			D := ignoreRecent(ib.Db)
			B := ignoreRecent(ib.Bb)
			conflict := -Max(U, Max(D, B))
			strict := Min(conflict, ib.Fp)
			return Max(0, strict)

		case CK_L:
			U := ignoreRecent(ib.Ub)
			D := ignoreRecent(ib.Db)
			R := ignoreRecent(ib.Rb)
			conflict := -Max(U, Max(D, R))
			strict := Min(conflict, ib.Lp)
			return Max(0, strict)

		case CK_R:
			U := ignoreRecent(ib.Ub)
			D := ignoreRecent(ib.Db)
			L := ignoreRecent(ib.Lb)
			conflict := -Max(U, Max(D, L))
			strict := Min(conflict, ib.Rp)
			return Max(0, strict)

		case CK_UF:
			D := ignoreRecent(ib.Db)
			B := ignoreRecent(ib.Bb)
			conflict := -Max(D, B)
			strict := Min(conflict, Min(ib.Up, ib.Fp))
			return Max(0, strict)

		case CK_UB:
			D := ignoreRecent(ib.Db)
			F := ignoreRecent(ib.Fb)
			conflict := -Max(D, F)
			strict := Min(conflict, Min(ib.Up, ib.Bp))
			return Max(0, strict)

		case CK_DB:
			U := ignoreRecent(ib.Ub)
			F := ignoreRecent(ib.Fb)
			conflict := -Max(U, F)
			strict := Min(conflict, Min(ib.Dp, ib.Bp))
			return Max(0, strict)

		case CK_DF:
			U := ignoreRecent(ib.Ub)
			B := ignoreRecent(ib.Bb)
			conflict := -Max(U, B)
			strict := Min(conflict, Min(ib.Dp, ib.Fp))
			return Max(0, strict)

		case CK_UL:
			D := ignoreRecent(ib.Db)
			R := ignoreRecent(ib.Rb)
			conflict := -Max(D, R)
			strict := Min(conflict, Min(ib.Up, ib.Lp))
			return Max(0, strict)

		case CK_UR:
			D := ignoreRecent(ib.Db)
			L := ignoreRecent(ib.Lb)
			conflict := -Max(D, L)
			strict := Min(conflict, Min(ib.Up, ib.Rp))
			return Max(0, strict)

		case CK_DL:
			U := ignoreRecent(ib.Ub)
			R := ignoreRecent(ib.Rb)
			conflict := -Max(U, R)
			strict := Min(conflict, Min(ib.Dp, ib.Lp))
			return Max(0, strict)

		case CK_DR:
			U := ignoreRecent(ib.Ub)
			L := ignoreRecent(ib.Lb)
			conflict := -Max(U, L)
			strict := Min(conflict, Min(ib.Dp, ib.Rp))
			return Max(0, strict)

		case CK_N:
			return ib.Np
		}
	}

	// Hold sign diagonals
	// These allow conflicts. Not very useful but is consistent with Mugen's "$" symbol
	if !ck.tilde && ck.dollar {
		switch ck.key {

		case CK_UF:
			return Min(ib.Ub, ib.Fb)

		case CK_UB:
			return Min(ib.Ub, ib.Bb)

		case CK_DF:
			return Min(ib.Db, ib.Fb)

		case CK_DB:
			return Min(ib.Db, ib.Bb)

		case CK_UL:
			return Min(ib.Ub, ib.Lb)

		case CK_UR:
			return Min(ib.Ub, ib.Rb)

		case CK_DL:
			return Min(ib.Db, ib.Lb)

		case CK_DR:
			return Min(ib.Db, ib.Rb)
		}
	}

	// Release sign diagonals
	if ck.tilde && ck.dollar {
		switch ck.key {

		case CK_UF:
			return Min(ib.Up, ib.Fp)

		case CK_UB:
			return Min(ib.Up, ib.Bp)

		case CK_DF:
			return Min(ib.Dp, ib.Fp)

		case CK_DB:
			return Min(ib.Dp, ib.Bp)

		case CK_UL:
			return Min(ib.Up, ib.Lp)

		case CK_UR:
			return Min(ib.Up, ib.Rp)

		case CK_DL:
			return Min(ib.Dp, ib.Lp)

		case CK_DR:
			return Min(ib.Dp, ib.Rp)
		}
	}

	// Hold buttons
	if !ck.tilde {
		switch ck.key {
		case CK_a:
			return ib.ab

		case CK_b:
			return ib.bb

		case CK_c:
			return ib.cb

		case CK_x:
			return ib.xb

		case CK_y:
			return ib.yb

		case CK_z:
			return ib.zb

		case CK_s:
			return ib.sb

		case CK_d:
			return ib.db

		case CK_w:
			return ib.wb

		case CK_m:
			return ib.mb
		}
	}

	// Release buttons
	if ck.tilde {
		switch ck.key {
		case CK_a:
			return ib.ap

		case CK_b:
			return ib.bp

		case CK_c:
			return ib.cp

		case CK_x:
			return ib.xp

		case CK_y:
			return ib.yp

		case CK_z:
			return ib.zp

		case CK_s:
			return ib.sp

		case CK_d:
			return ib.dp

		case CK_w:
			return ib.wp

		case CK_m:
			return ib.mp
		}
	}

	return 0
}

/*
// Time since last change of any key. Used for ">" type commands
func (__ *InputBuffer) LastChangeTime() int32 {
	dir := Min(Abs(__.Ub), Abs(__.Db), Abs(__.Bb), Abs(__.Fb), Abs(__.Lb), Abs(__.Rb))
	btn := Min(Abs(__.ab), Abs(__.bb), Abs(__.cb), Abs(__.xb), Abs(__.yb), Abs(__.zb), Abs(__.sb), Abs(__.db), Abs(__.wb), Abs(__.mb))

	return Min(dir, btn)
}
*/

// Check if any recently changed key invalidates a ">" step
// TODO: Make this work with the new $ replacement symbol
func (c *Command) GreaterCheckFail(i int, ibuf *InputBuffer) bool {
	// Determine which directional groups to check
	// Otherwise B/F presses can invalidate L/R and vice-versa
	var useLR bool
	for _, sk := range c.steps[i].keys {
		switch sk.key {
		case CK_L, CK_R, CK_UL, CK_UR, CK_DL, CK_DR:
			useLR = true
		}
	}

	// Check each recent key to see if they belong in the step
	checkKey := func(k CommandKey) bool {
		// Press
		if ibuf.State(CommandStepKey{key: k, tilde: false}) == 1 {
			allowed := false
			for _, sk := range c.steps[i].keys {
				if sk.key == k && !sk.tilde {
					allowed = true
					break
				}
			}
			if !allowed {
				return true
			}
			return false
		}
		// Release
		if ibuf.State(CommandStepKey{key: k, tilde: true}) == 1 {
			allowed := false
			for _, sk := range c.steps[i].keys {
				if sk.key == k && sk.tilde {
					allowed = true
					break
				}
			}
			if !allowed {
				return true
			}
		}
		return false
	}

	// Directions
	for _, k := range [2]CommandKey{CK_U, CK_D} {
		if checkKey(k) {
			return true
		}
	}
	if useLR {
		for _, k := range [6]CommandKey{CK_L, CK_R, CK_UL, CK_UR, CK_DL, CK_DR} {
			if checkKey(k) {
				return true
			}
		}
	} else {
		for _, k := range [6]CommandKey{CK_B, CK_F, CK_UF, CK_UB, CK_DF, CK_DB} {
			if checkKey(k) {
				return true
			}
		}
	}

	// Buttons
	for _, k := range [10]CommandKey{CK_a, CK_b, CK_c, CK_x, CK_y, CK_z, CK_s, CK_d, CK_w, CK_m} {
		if checkKey(k) {
			return true
		}
	}

	return false
}

// input.go 1939-2601: CommandStep, Command: compiling a definition, Clear, Step
type CommandStep struct {
	keys    []CommandStepKey
	greater bool
	orLogic bool
}

// Used to detect consecutive directions
func (cs *CommandStep) IsSingleDirection() bool {
	// Released directions are not taken into account here
	return len(cs.keys) == 1 && (cs.keys[0].IsDirectionPress() || cs.keys[0].IsDirectionRelease())
}

// Check if two command elements can be checked in the same frame
// This logic seems more complex in Mugen because of variable input delay
func (cs *CommandStep) IsDirToButton(next CommandStep) bool {
	// Not if second step must be held
	for _, k := range next.keys {
		if k.slash {
			return false
		}
	}
	// Not if first step includes button press or release
	for _, k := range cs.keys {
		if k.IsButtonPress() || k.IsButtonRelease() {
			return false
		}
	}
	// Not if both steps share keys
	for _, k := range cs.keys {
		for _, n := range next.keys {
			if k.key == n.key {
				return false
			}
		}
	}
	// Yes if second step includes a button press
	for _, n := range next.keys {
		if n.IsButtonPress() {
			return true
		}
	}
	// Yes if release direction then not release direction (includes buttons)
	for _, k := range cs.keys {
		if k.IsDirectionRelease() {
			for _, n := range next.keys {
				if !n.IsDirectionRelease() {
					return true
				}
			}
		}
	}
	return false
}

// Check if two steps are idential. For ">" expansion
func (cs CommandStep) EqualSteps(n CommandStep) bool {
	if cs.greater != n.greater {
		return false
	}
	if len(cs.keys) != len(n.keys) {
		return false
	}
	for i := range cs.keys {
		if cs.keys[i] != n.keys[i] {
			return false
		}
	}
	return true
}

// Command refers to each individual command from the CMD file
type Command struct {
	name                     string
	steps                    []CommandStep
	maxtime, curtime         int32
	maxbuftime, curbuftime   int32
	maxsteptime, cursteptime int32
	autogreater              bool
	buffer_hitpause          bool
	buffer_pauseend          bool
	buffer_shared            bool
	completeframe            bool
	completed                []bool
	stepTimers               []int32
	loopOrder                []int
}

func newCommand() *Command {
	return &Command{maxtime: 1, maxbuftime: 1}
}

// This is used to first compile the commands
func (c *Command) ReadCommandSymbols(cmdstr string, kr *CommandKeyRemap) (err error) {
	// Empty steps case
	if strings.TrimSpace(cmdstr) == "" {
		c.steps = nil
		return
	}

	steps := strings.Split(cmdstr, ",")

	for i, stepkeys := range steps {
		// Add new step
		c.steps = append(c.steps, CommandStep{})
		cs := &c.steps[len(c.steps)-1]
		stepkeys = strings.TrimSpace(stepkeys)

		// The first step is allowed to be blank so that blank commands can be defined
		if i > 0 && len(stepkeys) == 0 {
			err = Error(fmt.Sprintf("Empty command step found"))
			continue
		}

		// Check if using AND or OR logic then split accordingly
		var keyParts []string

		if strings.Contains(stepkeys, "+") && strings.Contains(stepkeys, "|") {
			err = Error("Cannot use both '+' and '|' in the same command step")
			continue
		} else if strings.Contains(stepkeys, "|") {
			cs.orLogic = true
			keyParts = strings.Split(stepkeys, "|")
		} else {
			cs.orLogic = false
			keyParts = strings.Split(stepkeys, "+")
		}

		// Process each of the parts
		for _, part := range keyParts {
			part = strings.TrimSpace(part)
			if len(part) == 0 {
				err = Error("Unexpected '+' with no key")
				continue
			}

			// Check if there's exactly 1 key in each "+" section
			keyCount := 0
			i := 0
			for i < len(part) {
				c0 := part[i]
				// Handle diagonals as a single key
				if (c0 == 'U' || c0 == 'D') && i+1 < len(part) {
					c1 := part[i+1]
					if c1 == 'B' || c1 == 'F' || c1 == 'L' || c1 == 'R' {
						keyCount++
						i += 2
						continue
					}
				}
				// Regular direction or button
				if c0 == 'U' || c0 == 'D' || c0 == 'B' || c0 == 'F' ||
					c0 == 'L' || c0 == 'R' || c0 == 'N' ||
					c0 == 'a' || c0 == 'b' || c0 == 'c' ||
					c0 == 'x' || c0 == 'y' || c0 == 'z' ||
					c0 == 's' || c0 == 'd' || c0 == 'w' || c0 == 'm' {
					keyCount++
				}
				i++
			}
			if keyCount < 1 {
				err = Error("No keys found in command step")
			} else if keyCount > 1 {
				err = Error("Multiple keys found without '+' separator")
			}

			// Parse prefix symbols
			var slash, tilde, dollar bool
			var chargetime int32

			getChar := func() rune {
				if len(part) > 0 {
					return rune(part[0])
				}
				return rune(-1)
			}

			nextChar := func() rune {
				if len(part) > 0 {
					part = strings.TrimSpace(part[1:])
				}
				return getChar()
			}

			parseChargeTime := func() int32 {
				n := int32(0)
				for {
					r := getChar()
					if r >= '0' && r <= '9' {
						n = n*10 + int32(r-'0')
						nextChar()
					} else {
						break
					}
				}
				return n
			}

			// Get prefix symbols first
			for len(part) > 0 {
				switch getChar() {
				case '>':
					if cs.greater {
						err = Error("Duplicate '>' symbol found")
					}
					cs.greater = true // Save to whole step
					nextChar()
				case '~':
					if tilde {
						err = Error("Duplicate '~' symbol found")
					}
					tilde = true
					nextChar()
					n := parseChargeTime()
					if n > 0 {
						chargetime = n
					}
				case '/':
					if slash {
						err = Error("Duplicate '/' symbol found")
					}
					slash = true
					nextChar()
					n := parseChargeTime()
					if n > 0 {
						chargetime = n
					}
				case '$':
					if dollar {
						err = Error("Duplicate '$' symbol found")
					}
					dollar = true
					nextChar()
				default:
					goto ParseKey // Break out of prefix loop
				}
			}

		ParseKey:
			// Get keys
			c0 := getChar()
			switch c0 {
			case 'B', 'D', 'F', 'L', 'R', 'U', 'N':
				var k CommandKey
				switch c0 {
				case 'U':
					k = CK_U
				case 'D':
					k = CK_D
				case 'B':
					k = CK_B
				case 'F':
					k = CK_F
				case 'L':
					k = CK_L
				case 'R':
					k = CK_R
				case 'N':
					k = CK_N
				}
				// Handle diagonals
				if len(part) > 1 {
					c1 := part[1]
					if (c0 == 'U' || c0 == 'D') && (c1 == 'B' || c1 == 'F' || c1 == 'L' || c1 == 'R') {
						switch c1 {
						case 'B':
							if c0 == 'U' {
								k = CK_UB
							} else if c0 == 'D' {
								k = CK_DB
							}
						case 'F':
							if c0 == 'U' {
								k = CK_UF
							} else if c0 == 'D' {
								k = CK_DF
							}
						case 'L':
							if c0 == 'U' {
								k = CK_UL
							} else if c0 == 'D' {
								k = CK_DL
							}
						case 'R':
							if c0 == 'U' {
								k = CK_UR
							} else if c0 == 'D' {
								k = CK_DR
							}
						}
						nextChar()
					}
				}
				cs.keys = append(cs.keys, CommandStepKey{key: k, slash: slash, tilde: tilde, dollar: dollar, chargetime: chargetime})
				nextChar()
			case 'a', 'b', 'c', 'x', 'y', 'z', 's', 'd', 'w', 'm':
				// Maybe too restrictive. Will make people blame poor module code on IkemenVersion characters
				//if dollar {
				//	err = Error("'$' symbol not supported for buttons")
				//}
				// Compile buttons according to remaps
				var k CommandKey
				switch c0 {
				case 'a':
					k = kr.a
				case 'b':
					k = kr.b
				case 'c':
					k = kr.c
				case 'x':
					k = kr.x
				case 'y':
					k = kr.y
				case 'z':
					k = kr.z
				case 's':
					k = kr.s
				case 'd':
					k = kr.d
				case 'w':
					k = kr.w
				case 'm':
					k = kr.m
				}
				cs.keys = append(cs.keys, CommandStepKey{key: k, slash: slash, tilde: tilde, dollar: false, chargetime: chargetime})
				nextChar()
			default:
				err = Error(fmt.Sprintf("Invalid symbol '%c' found", c0))
				nextChar()
			}
		}
	}

	// Expand duplicate directions if applicable
	c.AutoGreaterExpand()

	// Prepare step completion trackers
	c.completed = make([]bool, len(c.steps))
	c.stepTimers = make([]int32, len(c.steps))

	// Determine order in which command steps will be evaluated later
	// Using a reverse order prevents one input from completing two consecutive steps
	// The exception is "IsDirToButton" steps, which are checked forwards precisely so they can be checked in the same frame
	// This reversal of the loop order is the most robust method tried so far
	c.loopOrder = c.loopOrder[:0] // Clear just in case
	for i := len(c.steps) - 1; i >= 0; {
		if i > 0 && c.steps[i-1].IsDirToButton(c.steps[i]) {
			// Forward order for an entire "IsDirToButton" sequence
			start := i - 1
			end := i
			for start > 0 && c.steps[start-1].IsDirToButton(c.steps[start]) {
				start--
			}
			for j := start; j <= end; j++ {
				c.loopOrder = append(c.loopOrder, j)
			}
			i = start - 1
		} else {
			// Reverse order for the rest
			c.loopOrder = append(c.loopOrder, i)
			i--
		}
	}

	return err
}

// Expand consecutive identical directions into "X, >~X, >X"
// This was implemented to try fixing a bug with ">" inputs
// The fix didn't work but maybe this is still worth keeping since Mugen's documentation explicitly mentions doing this
func (c *Command) AutoGreaterExpand() {
	if !c.autogreater || len(c.steps) < 2 {
		return
	}

	// Check if expansion is needed before doing all the work
	needExpansion := false
	for i := 1; i < len(c.steps); i++ {
		if c.steps[i-1].IsSingleDirection() && c.steps[i].IsSingleDirection() && c.steps[i-1].EqualSteps(c.steps[i]) {
			needExpansion = true
			break
		}
	}
	if !needExpansion {
		return
	}

	// Replace command with new expanded command
	// Keep the first step, expand each additional identical step into ">~X, >X"
	newCmd := make([]CommandStep, 0, len(c.steps)*2) // Overestimate new capacity
	newCmd = append(newCmd, c.steps[0])

	for i := 1; i < len(c.steps); i++ {
		prev := c.steps[i-1]
		curr := c.steps[i]

		if prev.IsSingleDirection() && curr.IsSingleDirection() && prev.EqualSteps(curr) {
			// Expand repeat into ">~X, >X"
			newCmd = append(newCmd,
				CommandStep{
					greater: true,
					keys: []CommandStepKey{{
						key:    curr.keys[0].key,
						tilde:  !curr.keys[0].tilde,
						dollar: curr.keys[0].dollar,
					}},
				},
				CommandStep{
					greater: true,
					keys:    curr.keys,
				},
			)
		} else {
			// No expansion, just copy
			newCmd = append(newCmd, curr)
		}
	}

	c.steps = newCmd
}

// Regress some Ikemen features that may break legacy characters
// To keep branching to a minimum, we ought to only fix cases that prevent a move from coming out at all
func (c *Command) ApplyBackwardCompatibility(pn int) {
	// Helper to log any changes
	doPrint := func(msg string) {
		fullMsg := fmt.Sprintf("WARNING: Player %s: command '%s' compatibility: ", sys.cgi[pn].name, c.name) + msg
		// Print to both places because these characters tend to flood the console with other bugs
		sys.appendToConsole(fullMsg)
		LogMessage(fullMsg)
	}

	// Expand '/' to all elements in the same step ("/x+y" becomes "/x+/y")
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2922
	slashModified := false
	for i := range c.steps {
		step := &c.steps[i]
		if step.orLogic {
			continue // Didn't exist in Mugen
		}
		hasSlash := false
		for _, k := range step.keys {
			if k.slash {
				hasSlash = true
				break
			}
		}
		if hasSlash {
			for j := range step.keys {
				if !step.keys[j].slash {
					step.keys[j].slash = true
					slashModified = true
				}
			}
		}
	}
	if slashModified {
		doPrint("slash propagated to whole step")
	}

	// Force buffer time of 1 for "hold-only commands"
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2235
	if len(c.steps) > 0 {
		holdOnly := true
		for _, step := range c.steps {
			for _, k := range step.keys {
				if !k.slash {
					holdOnly = false
					break
				}
			}
			if !holdOnly {
				break
			}
		}
		if holdOnly && c.maxbuftime != 1 {
			c.maxbuftime = 1
			doPrint("buffer time forced to 1")
		}
	}
}

func (c *Command) Clear(bufreset bool) {
	c.curtime = 0
	c.cursteptime = 0
	if bufreset {
		c.curbuftime = 0
	}
	for i := range c.completed {
		c.completed[i] = false
	}
	for i := range c.stepTimers {
		c.stepTimers[i] = 0
	}
}

// Update an individual command
func (c *Command) Step(ibuf *InputBuffer, ai, isHelper, hpbuf, pausebuf bool, extratime int32) {
	// Skip hitpause buffering
	if !c.buffer_hitpause {
		hpbuf = false
		extratime = 0
	}

	// Skip Pause/SuperPause buffering
	if !c.buffer_pauseend {
		pausebuf = false
		extratime = 0
	}

	// Decrease current buffer timer if not paused
	if c.curbuftime > 0 && !hpbuf && !pausebuf {
		c.curbuftime--
	}

	// Skip blank input commands
	if len(c.steps) == 0 {
		return
	}

	// Update timers and reset expired completed steps
	anydone := false
	for i := range c.steps {
		if c.completed[i] {
			c.stepTimers[i]++
			if c.maxsteptime > 0 && c.stepTimers[i] > c.maxsteptime {
				c.completed[i] = false
				c.stepTimers[i] = 0
				continue // Don't flag "anydone"
			}
			anydone = true
		}
	}

	// Advance overall command timer only if any step is complete
	// Otherwise reset the command
	if anydone {
		c.curtime++
	} else if c.curtime > 0 {
		c.Clear(false)
	}

	// Match inputs to command steps
	// Process steps in the predetermined iteration order
	for _, i := range c.loopOrder {
		// Skip if previous step is not complete
		if i > 0 && !c.completed[i-1] {
			continue
		}

		var inputMatched bool

		// MUGEN's internal AI can't use commands without the "/" symbol on helpers
		if ai && isHelper {
			hasSlash := false
			for _, k := range c.steps[i].keys {
				if k.slash {
					hasSlash = true
				}
			}
			if !hasSlash {
				return
			}
		}

		// Match current inputs to each key of the current command step
		// Ikemen's parser makes /B+a mean "press a while holding B" which seems consistent
		// This does not work in Mugen. For instance "/B+a" and "/a+B" can both be completed by just holding B
		if c.steps[i].orLogic {
			// OR logic: any key matches
			inputMatched = false
			for _, k := range c.steps[i].keys {
				t := ibuf.State(k)
				keyOk := false

				if k.slash {
					keyOk = t > 0
				} else {
					keyOk = t == 1
				}

				// Check if charge is defined and enough charge is stored
				if keyOk && k.chargetime > 1 && ibuf.StateCharge(k) < k.chargetime {
					keyOk = false
				}

				if keyOk {
					inputMatched = true // OR logic already satisfied
					break
				}
			}
		} else {
			// AND logic: all keys match
			inputMatched = true
			for _, k := range c.steps[i].keys {
				t := ibuf.State(k)
				keyOk := false

				if k.slash {
					keyOk = t > 0
				} else {
					keyOk = t == 1
				}

				if keyOk && k.chargetime > 1 && ibuf.StateCharge(k) < k.chargetime {
					keyOk = false
				}

				if !keyOk {
					inputMatched = false // AND logic already failed
					break
				}
			}
		}

		// Check ">" steps
		if c.steps[i].greater && i > 0 && len(c.steps) >= 2 && c.completed[i-1] && !c.completed[i] {
			if c.GreaterCheckFail(i, ibuf) {
				inputMatched = false
				c.completed[i-1] = false
				c.stepTimers[i-1] = 0
			}
		}

		if inputMatched {
			// Mark as completed and reset timer
			c.completed[i] = true
			c.stepTimers[i] = 0

			// Clear previous step to prevent refreshing the current one
			if i > 0 {
				c.completed[i-1] = false
				c.stepTimers[i-1] = 0
			}

			// Reset global timer when first step completes (start the window)
			if i == 0 {
				c.curtime = 0
			}
		}
	}

	// Command is complete if last step is completed
	c.completeframe = len(c.completed) > 0 && c.completed[len(c.completed)-1]

	if !c.completeframe {
		// AI ignores timers
		// TODO: Maybe this isn't necessary since the AI already cheats anyway
		if ai {
			return
		}
		// If still within allowed overall time, keep going
		if c.curtime < c.maxtime { // Using <= makes maxtime of 0 or 1 act the same
			return
		}
	}

	// Clear command if complete or timers expired
	c.Clear(false)

	if c.completeframe {
		c.curbuftime = Max(c.curbuftime, c.maxbuftime+extratime)
	}
}

// input.go 2605-2630: CommandList, NewCommandList
type CommandList struct {
	Buffer                *InputBuffer
	Names                 map[string]int
	Commands              [][]Command // [name][commands]
	DefaultTime           int32
	DefaultStepTime       int32
	DefaultAutoGreater    bool
	DefaultBufferTime     int32
	DefaultBufferHitpause bool
	DefaultBufferPauseEnd bool
	DefaultBufferShared   bool
}

func NewCommandList(cb *InputBuffer) *CommandList {
	return &CommandList{
		Buffer:                cb,
		Names:                 make(map[string]int),
		DefaultTime:           15,
		DefaultStepTime:       -1, // Undefined. Later defaults to same as time
		DefaultAutoGreater:    true,
		DefaultBufferTime:     1,
		DefaultBufferHitpause: true,
		DefaultBufferPauseEnd: true,
		DefaultBufferShared:   true,
	}
}

// input.go 2873-2967: CommandList.ClearName, Step, BufReset, Add, At, Get, GetState
func (cl *CommandList) ClearName(name string) {
	i, ok := cl.Names[name]
	if !ok {
		return
	}
	for j := range cl.Commands[i] {
		cmd := &cl.Commands[i][j]
		if !cmd.completeframe && cmd.buffer_shared && cmd.name == name { // Name check should be redundant but works as safeguard
			cmd.Clear(false) // Keep their buffer time. Mugen doesn't do this but it seems like the right thing to do
		}
	}
}

// Used when updating commands in each frame
func (cl *CommandList) Step(ai, isHelper, hpbuf, pausebuf bool, extratime int32) {
	if cl.Buffer == nil {
		return
	}

	completed := make(map[string]bool)

	for i := range cl.Commands {
		for j := range cl.Commands[i] {
			cl.Commands[i][j].Step(cl.Buffer, ai, isHelper, hpbuf, pausebuf, extratime)
			if cl.Commands[i][j].completeframe {
				cl.Commands[i][j].Clear(false)           // Clear this specific command
				completed[cl.Commands[i][j].name] = true // Track completed names
				cl.Commands[i][j].completeframe = false
			}
		}
	}

	// Clear duplicates of completed ones
	for name := range completed {
		cl.ClearName(name)
	}
}

func (cl *CommandList) BufReset() {
	if cl.Buffer != nil {
		cl.Buffer.Reset()
	}
	for i := range cl.Commands {
		for j := range cl.Commands[i] {
			cl.Commands[i][j].Clear(true)
		}
	}
}

// Used when compiling commands
func (cl *CommandList) Add(c Command) {
	i, ok := cl.Names[c.name]
	if !ok || i < 0 || i >= len(cl.Commands) {
		i = len(cl.Commands)
		cl.Commands = append(cl.Commands, nil)
	}
	cl.Commands[i] = append(cl.Commands[i], c)
	cl.Names[c.name] = i

	// We won't be needing this fix if the input refactor works out
	/*
		generatedCmd := autoGenerateExtendedCommand(&c)
		if generatedCmd != nil {
			cl.Commands[i] = append(cl.Commands[i], *generatedCmd)
		}
	*/

}

// Used for command trigger
func (cl *CommandList) At(i int) []Command {
	if i < 0 || i >= len(cl.Commands) {
		return nil
	}
	return cl.Commands[i]
}

// Used in Lua scripts
func (cl *CommandList) Get(name string) []Command {
	i, ok := cl.Names[name]
	if !ok {
		return nil
	}
	return cl.At(i)
}

// Used in Lua scripts
func (cl *CommandList) GetState(name string) bool {
	for _, c := range cl.Get(name) {
		if c.curbuftime > 0 {
			return true
		}
	}
	return false
}

// common.go 77-84: Max
func Max[T int | int32 | int64 | float32 | float64](args ...T) (max T) {
	for i, x := range args {
		if i == 0 || x > max {
			max = x
		}
	}
	return
}
