package main

// The ko cases, written for vibugen: players' life set, the end of each one's action and the round's decision, through
// IKEMEN GO's own lifeSet, actionFinish and roundEndDecision (ikemen_ko.go); harness/camera_adapter.gd's _run_ko runs
// the runtime's port on the same case and writes the result the same way. Not compared: the win triggers
// (roundEndDecision's last part), which only the refused WinSpecial and WinHyper read, and lastHitter and the red life,
// which the runtime does not keep.

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// koRound is what the KO's functions read of the round
type koRound struct {
	Intro, Time, Clutch, Draws int32
	MaxDraws, WinType          [2]int32
	Finish                     int32
	WinTeam                    int
	NoKoSnd                    bool
}

// koProps is what they read of a player
type koProps struct {
	Life, LifeMax, To, StateNo, Echo, GhvAttr int32
	Teamside, GhvPlayerno                     int
	MoveType                                  string
	Set, Ko, OverKo, OverAlive, Ctrl          bool
	Changing, Pause, HitPause, GuardKo, Fall  bool
}

func runKo(k camCase) string {
	r := k.Round
	sys.intro, sys.curRoundTime, sys.draws, sys.maxDraws = r.Intro, r.Time, r.Draws, r.MaxDraws
	sys.fightScreen.round = fightRoundStub{over_hittime: 10, over_waittime: 45, clutch_threshold: r.Clutch}
	sys.finishType, sys.winTeam = FinishType(r.Finish), r.WinTeam
	sys.winType = [2]WinType{WinType(r.WinType[0]), WinType(r.WinType[1])}
	sys.winTrigger, sys.effectiveLoss = [2]WinType{}, [2]bool{}
	sys.specialFlag = 0
	if r.NoKoSnd {
		sys.specialFlag = GSF_nokosnd
	}
	var chars []*Char
	sys.chars = make([][]*Char, MaxSimul*2)
	for i, cc := range k.Chars {
		p := cc.Ko
		c := makeChar(cc, int32(56+i))
		c.localscl, c.minus, c.playerNo, c.teamside = 1, 1, i, p.Teamside
		c.ss.sb.playerNo = i
		c.life, c.lifeMax = p.Life, p.LifeMax
		c.systemFlag = 0
		for _, f := range []struct {
			on bool
			f  SystemCharFlag
		}{{p.Ko, SCF_ko}, {p.OverKo, SCF_over_ko}, {p.OverAlive, SCF_over_alive}, {p.Ctrl, SCF_ctrl}} {
			if f.on {
				c.systemFlag |= f.f
			}
		}
		c.ss.no, c.ss.time = p.StateNo, 7
		c.ss.moveType = map[string]MoveType{"I": MT_I, "A": MT_A, "H": MT_H}[p.MoveType]
		c.stchtmp, c.pauseBool, c.hitPauseOn = p.Changing, p.Pause, p.HitPause
		c.global.data.ko.echo = p.Echo
		c.ghv.playerno, c.ghv.attr, c.ghv.guardko, c.ghv.fallflag = p.GhvPlayerno, p.GhvAttr, p.GuardKo, p.Fall
		c.ghv.frame, c.mhv.frame, c.inguarddist = true, true, true
		chars = append(chars, c)
		sys.chars[i] = []*Char{c}
	}
	sys.charList.enemyNearChanged = false
	for i, c := range chars {
		if p := k.Chars[i].Ko; p.Set {
			c.lifeSet(p.To)
		}
	}
	for _, c := range chars {
		c.actionFinish()
	}
	var out []string
	for _, c := range chars {
		snd := ""
		for _, v := range c.vgSounds {
			snd += fmt.Sprintf("%d:%d:%d:%d,", v[0], v[1], v[2], v[3])
		}
		out = append(out, fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %d %d %s", c.life, Btoi(c.scf(SCF_ko)),
			Btoi(c.scf(SCF_over_ko)), Btoi(c.scf(SCF_over_alive)), Btoi(c.scf(SCF_ctrl)), c.ss.no, c.ss.time, c.koEchoTimer,
			Btoi(c.ghv.fallflag), Btoi(c.prevfallflag), Btoi(c.ghv.frame), Btoi(c.mhv.frame), Btoi(c.inguarddist), snd))
	}
	near := Btoi(sys.charList.enemyNearChanged)
	ended := Btoi(sys.roundEndDecision())
	out = append(out, fmt.Sprintf("%d %d %d %d %d %d %d %d", near, ended, sys.finishType, sys.winTeam, sys.winType[0],
		sys.winType[1], Btoi(sys.effectiveLoss[0]), Btoi(sys.effectiveLoss[1])))
	sys.chars, sys.specialFlag = nil, 0
	return strings.Join(out, " | ")
}

// genKo draws 8,000 ko cases of two players, or now and then three or four, and prints how many reach each outcome
func genKo(r *rand.Rand, emit func(camCase) string) int {
	pick := func(opts ...int32) int32 { return opts[r.Intn(len(opts))] }
	const total = 8000
	reached := map[string]int{}
	for i := 0; i < total; i++ {
		k := camCase{Kind: "ko", Stage: randStage(r), Round: &koRound{
			// the countdown about each comparison: before the round's end, its first two ticks, over.hittime, over.waittime
			Intro: pick(3, 0, 0, 0, 0, -1, -1, -2, -9, -10, -11, -44, -45, -46), Time: pick(0, 1, 5940, 5940),
			Clutch: pick(10, 10, 25), Draws: pick(0, 1, 2), MaxDraws: [2]int32{pick(1, 0, -1), pick(1, 2)},
			WinType: [2]int32{pick(0, 0, 2, 11, 25), pick(0, 0, 6, 8, 19)}, Finish: pick(0, 0, 1, 2, 3, 4),
			WinTeam: int(pick(-1, 0, 1)), NoKoSnd: r.Intn(6) == 0}}
		n := []int{2, 2, 2, 2, 2, 3, 4}[r.Intn(7)]
		for j := 0; j < n; j++ {
			p := &koProps{LifeMax: pick(1000, 1000, 1000, 777), StateNo: pick(0, 200, 5030, 5110, 5150, 5150),
				Echo: pick(0, 1), GhvAttr: pick(1<<6, 1<<7, 1<<8, 1<<9, 1<<10, 1<<11, 1<<12, 1<<13, 1<<14),
				Teamside: j & 1, GhvPlayerno: int(pick(-1, 0, 1, 1, 0, 2, 3)), MoveType: []string{"I", "A", "H", "H"}[r.Intn(4)],
				Set: r.Intn(3) != 0, Ko: r.Intn(4) == 0, OverKo: r.Intn(5) == 0, OverAlive: r.Intn(5) == 0, Ctrl: r.Intn(2) == 0,
				Changing: r.Intn(6) == 0, Pause: r.Intn(8) == 0, HitPause: r.Intn(8) == 0, GuardKo: r.Intn(6) == 0,
				Fall: r.Intn(2) == 0}
			if r.Intn(25) == 0 {
				p.Teamside = -1
			}
			// a full life, about the clutch's limits, about none, and one point apart from the other side's
			lives := []int32{p.LifeMax, p.LifeMax, p.LifeMax - 1, p.LifeMax / 10, p.LifeMax/10 + 1, p.LifeMax / 4, p.LifeMax/4 + 1, 500,
				501, 0, 0, 0}
			p.Life = lives[r.Intn(len(lives))]
			p.To = append(lives, -5, p.LifeMax+5)[r.Intn(len(lives)+2)]
			cc := randCamChar(r)
			cc.Ko = p
			k.Chars = append(k.Chars, cc)
		}
		emit(k)
		reached[fmt.Sprintf("finish %d", sys.finishType)]++
		reached[fmt.Sprintf("win type %d", sys.winType[0])]++
	}
	var keys []string
	for key := range reached {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fmt.Printf("ko: %d cases;", total)
	for _, key := range keys {
		fmt.Printf(" %s: %d;", key, reached[key])
	}
	fmt.Println()
	return total
}
