package main

type FightFx struct {
	sff *Sff
	snd *Snd
}

/*
// Check if current round animation can be skipped
// This prevents cutting an animation after it's already running
func (ro *FightScreenRound) canSkipPhase(phase int) bool {
	if phase < len(ro.waitTimer) && phase < len(ro.waitSoundTimer) && phase < len(ro.drawTimer) {
		return ro.waitTimer[phase] >= 0 && ro.waitSoundTimer[phase] >= 0 && ro.drawTimer[phase] <= 0
	}
	return false
}
*/

type FightScreen struct {
	def string
}
