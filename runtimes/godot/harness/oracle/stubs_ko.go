// What the KO's copied code (ikemen_ko.go) needs beside it: IKEMEN GO's constants, copied as they are at the lines
// named, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file), and stubs. The ko cases run single
// matches with no life sharing, no red life and no AI, as the pin does.

package main

// MaxSimul: system.go 28-32
const MaxSimul = 4

// TeamMode: system.go 208-214
type TeamMode int32

const (
	TM_Single TeamMode = iota
	TM_Simul
	TM_Turns
	TM_Tag
	TM_LAST = TM_Tag
)

// fightRoundStub: the fight screen's round times roundEnded and roundNoDamage read, and the clutch's percentage
type fightRoundStub struct{ over_hittime, over_waittime, clutch_threshold int32 }

func (c *Char) redLifeEnabled() bool { return false } // the pin's: no red life

// updateZScale: z is off, and nothing compared reads the scale
func (s *System) updateZScale(float32, float32) float32 { return 1 }

// step: the ko cases' characters have no palette effect
func (pf *PalFX) step() { panic("outside the cases' domain: a palette effect in a ko case") }
