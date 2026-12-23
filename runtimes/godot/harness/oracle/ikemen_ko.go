// Copied verbatim from IKEMEN GO v1.0.0, at the lines named before each part, under IKEMEN GO's MIT licence
// (LICENCE-IKEMEN-GO.txt, beside this file): a KO, as the ko cases run it. The runtime ports these
// (vibugen_runtime/core/entity.gd's life_set; world.gd's action_finish, round_end_decision, win_type_add, round_ended,
// round_no_damage and max_draws_reached); the oracle links them. What they reach outside themselves is in stubs_ko.go.

package main

import "math"

// fightscreen.go 12-64: FinishType and WinType
type FinishType int32

const (
	FT_NotYet FinishType = iota
	FT_KO
	FT_DKO
	FT_TO
	FT_TODraw
)

type WinType int32

const (
	WT_Normal WinType = iota
	WT_Special
	WT_Hyper
	WT_Cheese
	WT_Time
	WT_Throw
	WT_Suicide
	WT_Teammate
	WT_Perfect
	WT_Clutch
	WT_NumTypes
	WT_PNormal
	WT_PSpecial
	WT_PHyper
	WT_PCheese
	WT_PTime
	WT_PThrow
	WT_PSuicide
	WT_PTeammate
	WT_CNormal
	WT_CSpecial
	WT_CHyper
	WT_CCheese
	WT_CTime
	WT_CThrow
	WT_CSuicide
	WT_CTeammate
)

func (wt *WinType) SetPerfect() {
	if *wt >= WT_Normal && *wt < WT_Perfect {
		*wt += WT_PNormal - WT_Normal
	}
}

func (wt *WinType) SetClutch() {
	if *wt >= WT_Normal && *wt < WT_Perfect {
		*wt += WT_CNormal - WT_Normal
	}
}

// system.go 1796-1803: roundEnded and roundNoDamage
func (s *System) roundEnded() bool {
	return s.intro < -s.fightScreen.round.over_hittime
}

// Characters cannot hurt each other between fight screen timers over.hittime and over.waittime
func (s *System) roundNoDamage() bool {
	return sys.intro < 0 && sys.intro <= -sys.fightScreen.round.over_hittime && sys.intro >= -sys.fightScreen.round.over_waittime
}

// system.go 1904-1907: maxDrawsReached
func (s *System) maxDrawsReached(team int) bool {
	limit := s.maxDraws[team]
	return limit >= 0 && s.draws >= limit
}

// char.go 4813-4827: setSCF and unsetSCF
func (c *Char) setSCF(scf SystemCharFlag) {
	c.systemFlag |= scf
	// Clear enemy lists if changing flags that affect them
	if c.isPlayerType() && (scf == SCF_disabled || scf == SCF_over_ko || scf == SCF_standby) {
		sys.charList.enemyNearChanged = true
	}
}

func (c *Char) unsetSCF(scf SystemCharFlag) {
	c.systemFlag &^= scf
	// Clear enemy lists if changing flags that affect them
	if c.isPlayerType() && (scf == SCF_disabled || scf == SCF_over_ko || scf == SCF_standby) {
		sys.charList.enemyNearChanged = true
	}
}

// char.go 8738-8794: lifeSet
func (c *Char) lifeSet(life int32) {
	if c.alive() && sys.roundNoDamage() {
		return
	}

	c.life = Clamp(life, 0, c.lifeMax)

	if c.life == 0 {
		// Check win type
		if c.isPlayerType() && c.teamside != -1 {
			if c.alive() && c.helperIndex == 0 {
				if c.ss.moveType != MT_H {
					if c.playerNo == c.ss.sb.playerNo {
						sys.winType[^c.playerNo&1] = WT_Suicide
					} else if c.playerNo&1 == c.ss.sb.playerNo&1 {
						sys.winType[^c.playerNo&1] = WT_Teammate
					}
				} else if c.playerNo == c.ghv.playerno {
					sys.winType[^c.playerNo&1] = WT_Suicide
				} else if c.ghv.playerno >= 0 && c.playerNo&1 == c.ghv.playerno&1 {
					sys.winType[^c.playerNo&1] = WT_Teammate
				} else if c.ghv.guardko {
					sys.winType[^c.playerNo&1] = WT_Cheese
				} else if c.ghv.attr&int32(AT_AH) != 0 {
					sys.winType[^c.playerNo&1] = WT_Hyper
				} else if c.ghv.attr&int32(AT_AS) != 0 {
					sys.winType[^c.playerNo&1] = WT_Special
				} else if c.ghv.attr&int32(AT_AT) != 0 {
					sys.winType[^c.playerNo&1] = WT_Throw
				} else {
					sys.winType[^c.playerNo&1] = WT_Normal
				}
			}
		} else if c.immortal { // in mugen even non-player helpers can die
			c.life = 1
		}
		c.redLife = 0
	}

	if c.teamside != c.ghv.playerno&1 && c.teamside != -1 && c.ghv.playerno < MaxSimul*2 { // attacker and receiver from opposite teams
		sys.lastHitter[^c.playerNo&1] = c.ghv.playerno
	}

	// Disable red life. Placing this here makes it never lag behind life
	if !c.redLifeEnabled() {
		c.redLife = c.life
	}

	// Update life sharing
	if c.helperIndex == 0 && sys.cfg.Options.Team.LifeShare {
		for _, p := range sys.chars {
			if len(p) > 0 && p[0].teamside == c.teamside {
				p[0].life = c.life
			}
		}
	}
}

// char.go 12194-12255: actionFinish
func (c *Char) actionFinish() {
	if c.minus < 1 || c.csf(CSF_destroy) || c.scf(SCF_disabled) {
		return
	}

	if !c.pauseBool {
		if c.palfx != nil && c.ownpal {
			c.palfx.step()
		}
		// Placing these two in Finish instead of Run makes them less susceptible to processing order inconsistency
		c.ghv.frame = false
		c.mhv.frame = false
	}

	// Reset inguarddist flag before running hit detection (where it will be updated)
	// https://github.com/ikemen-engine/Ikemen-GO/issues/2328
	c.inguarddist = false

	// Save current HitFall value before hit detection
	c.prevfallflag = c.ghv.fallflag

	// Update Z scale
	// Must be placed after posUpdate()
	c.zScale = sys.updateZScale(c.pos[2], c.localscl)

	// KO behavior
	if !c.hitPause() && !c.pauseBool {
		if c.alive() && c.life <= 0 && !sys.gsf(GSF_globalnoko) && !c.asf(ASF_noko) && (!c.ghv.guarded || !c.asf(ASF_noguardko)) {
			// KO sound
			if !sys.gsf(GSF_nokosnd) {
				params := newPlaySndParams()
				params.group = 11
				params.localScale = c.localscl
				params.xPos = &c.pos[0]
				c.playSound(params)
				// Start echo timer
				if c.gi().data.ko.echo != 0 {
					c.koEchoTimer = 1
				}
			}
			// Set KO flag and force KO states if necessary
			c.setSCF(SCF_ko)
			c.unsetSCF(SCF_ctrl) // This can be seen in Mugen when you F1 a character with ctrl && movetype = H
			if !c.stchtmp && c.helperIndex == 0 && c.ss.moveType != MT_H {
				c.ghv.fallflag = true
				c.selfState(5030, -1, -1, 0, "")
				c.ss.time = 1
			}
		}
	}

	// Over flags (char is finished for the round)
	if c.alive() && c.life > 0 && !sys.roundEnded() {
		c.unsetSCF(SCF_over_alive | SCF_over_ko)
	}
	if c.ss.no == 5150 && !c.scf(SCF_over_ko) { // Actual KO is not required in Mugen
		c.setSCF(SCF_over_ko)
	}

	// Signal that "actionFinish" has finished
	c.minus = 2
}

// system.go 3495-3633: roundEndDecision
func (s *System) roundEndDecision() bool {
	checkPerfect := func(team int) bool {
		for i := team; i < MaxSimul*2; i += 2 {
			if len(s.chars[i]) > 0 &&
				s.chars[i][0].teamside != -1 &&
				s.chars[i][0].life < s.chars[i][0].lifeMax {
				return false
			}
		}
		return true
	}
	if s.intro > 0 {
		return false
	}

	checkClutch := func(team int) bool {
		clutchRatio := float32(s.fightScreen.round.clutch_threshold) / 100.0
		for i := team; i < MaxSimul*2; i += 2 {
			if len(s.chars[i]) > 0 {
				char := s.chars[i][0]
				if char.teamside != -1 && float32(char.life) > float32(char.lifeMax)*clutchRatio {
					return false
				}
			}
		}
		return true
	}

	// KO check
	ko := [2]bool{true, true}
	for loser := range ko {
		// Check if all players or leader on one side are KO
		for i := loser; i < MaxSimul*2; i += 2 {
			if len(s.chars[i]) > 0 && s.chars[i][0].teamside != -1 {
				if s.chars[i][0].alive() {
					ko[loser] = false
				} else if (s.tmode[i&1] == TM_Simul && s.cfg.Options.Simul.LoseOnKO && s.aiLevel[i] == 0) ||
					(s.tmode[i&1] == TM_Tag && s.cfg.Options.Tag.LoseOnKO) {
					ko[loser] = true
					break
				}
			}
		}
		if ko[loser] {
			if checkPerfect(loser ^ 1) {
				s.winType[loser^1].SetPerfect()
			} else if checkClutch(loser ^ 1) {
				s.winType[loser^1].SetClutch()
			}
		}
	}

	// Time over
	ft := s.finishType
	if s.curRoundTime == 0 {
		s.winType[0], s.winType[1] = WT_Time, WT_Time
		l := [2]float32{}
		for i := 0; i < 2; i++ { // Check life percentage of each team
			for j := i; j < MaxSimul*2; j += 2 {
				if len(s.chars[j]) > 0 {
					if s.chars[j][0].teamside == -1 {
						continue
					}
					if s.tmode[i] == TM_Simul || s.tmode[i] == TM_Tag {
						l[i] += (float32(s.chars[j][0].life) / float32(s.numSimul[i])) / float32(s.chars[j][0].lifeMax)
					} else {
						l[i] += float32(s.chars[j][0].life) / float32(s.chars[j][0].lifeMax)
					}
				}
			}
		}
		// Some other methods were considered to make the winner decision more fair, like a minimum % difference
		// But ultimately a direct comparison seems to be the fairest method
		if math.Round(float64(l[0]*1000)) != math.Round(float64(l[1]*1000)) || // Convert back to 1000 life points scale then round it to reduce calculation errors
			((l[0] >= float32(1.0)) != (l[1] >= float32(1.0))) { // But make sure the rounding doesn't turn a perfect into a draw game
			winner := 0
			if l[0] < l[1] {
				winner = 1
			}
			if checkPerfect(winner) {
				s.winType[winner].SetPerfect()
			} else if checkClutch(winner) {
				s.winType[winner].SetClutch()
			}
			s.finishType = FT_TO
			s.winTeam = winner
		} else { // Draw game
			s.finishType = FT_TODraw
			s.winTeam = -1
		}
	}

	// KO
	if s.intro >= -1 && (ko[0] || ko[1]) {
		if ko[0] && ko[1] {
			s.finishType = FT_DKO
			s.winTeam = -1
		} else {
			s.finishType = FT_KO
			s.winTeam = int(Btoi(ko[0]))
		}
	}

	// Effective loss check
	// Accounts for max draws unlike plain win/lose logic. Used for round progression
	if s.winTeam < 0 {
		// TODO: Turns mode could have special handling for balancing team sizes here
		// For instance only allow draws if both teams are the same size
		// In the meantime treating everything the same is the most impartial
		for i := 0; i < 2; i++ {
			s.effectiveLoss[i] = s.maxDrawsReached(i)
		}
	} else {
		for i := range s.effectiveLoss {
			s.effectiveLoss[i] = s.winTeam != i
		}
	}

	// Update win triggers if finish type was changed
	if ft != s.finishType {
		for i, p := range s.chars {
			if len(p) > 0 && p[0].teamside != -1 && ko[^i&1] {
				for _, h := range p {
					for _, tid := range h.targets {
						if t := s.playerID(tid); t != nil {
							if t.ghv.attr&int32(AT_AH) != 0 {
								s.winTrigger[i&1] = WT_Hyper
							} else if t.ghv.attr&int32(AT_AS) != 0 && s.winTrigger[i&1] == WT_Normal {
								s.winTrigger[i&1] = WT_Special
							}
						}
					}
				}
			}
		}
	}

	return ko[0] || ko[1] || s.curRoundTime == 0
}
