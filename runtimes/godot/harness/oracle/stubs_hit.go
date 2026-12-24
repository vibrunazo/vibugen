// What a hit's result needs beside the copied code (ikemen_hitresult.go): IKEMEN GO's constants, copied as they are
// at the lines named, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file), and stubs. A stub that
// only a case outside the cases' domain reaches records its name in vgHitStop: the case reports it, and the runtime
// must have stopped by a name of the same thing.

package main

import "fmt"

// bytecode.go 30-50
type AttackType int32

const (
	AT_NA AttackType = 1 << (iota + 6)
	AT_NT
	AT_NP
	AT_SA
	AT_ST
	AT_SP
	AT_HA
	AT_HT
	AT_HP
	AT_AA  = AT_NA | AT_SA | AT_HA
	AT_AT  = AT_NT | AT_ST | AT_HT
	AT_AP  = AT_NP | AT_SP | AT_HP
	AT_ALL = AT_AA | AT_AT | AT_AP
	AT_AN  = AT_NA | AT_NT | AT_NP
	AT_AS  = AT_SA | AT_ST | AT_SP
	AT_AH  = AT_HA | AT_HT | AT_HP
)

// char.go 540-546
type TradeType int32

const (
	TT_Hit TradeType = iota
	TT_Miss
	TT_Dodge
)

// char.go 3053-3059: MoveContact
type MoveContact int32

const (
	MC_Hit MoveContact = iota
	MC_Guarded
	MC_Reversed
)

// vgHitStop: the names of what the case reached outside the domain, in order
var vgHitStop []string

func vgStopAt(name string) { vgHitStop = append(vgHitStop, name) }

// common.go 26: IMax, Random's
const IMax = int32(^uint32(0) >> 1)

type Projectile struct {
	hitdef          HitDef
	playerno        int
	id              int32
	parentAttackMul [4]float32
	pos             [3]float32
	localscl        float32
	facing          float32
}

// HitOverride: a slot, its fields as IKEMEN GO's (char.go 1257-1267)
type HitOverride struct {
	attr, guardflag, guardflag_not, stateno, time int32
	playerNo                                      int
	keepState, forceair, forceguard               bool
}

// char.go 1269-1271: HitOverride.clear
func (ho *HitOverride) clear() {
	*ho = HitOverride{stateno: -1, playerNo: -1}
}

// end of copy

type fightScreenStub struct{ round fightRoundStub }

func (fs *fightScreenStub) addComboHits(int, int32) {} // the fight screen's combo count is not ported

type PlaySndParams struct {
	ffx                    string
	group, number, channel int32
	volume                 int32
	freqMul                float32
	localScale             float32
	xPos                   *float32
	log                    bool
}

// newPlaySndParams (sound.go 1374-1382)
func newPlaySndParams() PlaySndParams {
	return PlaySndParams{group: -1, channel: -1, volume: 100, freqMul: 1, localScale: 1}
}

// playSound: the hit sound, recorded as the runtime records it (its world's sound event)
func (c *Char) playSound(p PlaySndParams) {
	c.vgSounds += fmt.Sprintf("%d:%d:%d:%d:%d:%s,", p.group, p.number, p.channel, len(p.ffx), p.volume, encF(p.freqMul))
}

// SoundChannel: what a hit stops of a character's sounds, recorded among those it plays
type SoundChannel struct {
	stopOnGetHit bool
	owner        *Char
}

func (sc *SoundChannel) Reset() { sc.owner.vgSounds += "stop," }

// getOwnChannels: one sound that stops on a get-hit, as a PlaySnd on channel 0 leaves it, always playing
func (c *Char) getOwnChannels(int) []*SoundChannel {
	return []*SoundChannel{{stopOnGetHit: true, owner: c}}
}

func (c *Char) selfState(no, anim, _, ctrl int32, ffx string) {
	if sys.vgOwners { // the gethit and bind cases' (char.go 6762-6770, with no readplayerid)
		c.changeStateEx(no, c.playerNo, anim, ctrl, ffx)
		return
	}
	if no == 5030 { // the KO of a character not in a get-hit state (actionFinish): the change's own checks are the traces'
		c.ss.no, c.ss.time, c.vgCtrl = no, 0, ctrl != 0
		return
	}
	panic("outside the cases' domain: a character's own state")
}
func (c *Char) setCtrl(b bool)   { c.vgCtrl = b }
func (c *Char) scoreAdd(float32) { vgStopAt("a score") }

// IKEMEN GO's own bars, which the runtime does not keep
func (c *Char) redLifeAdd(float64, bool)     {}
func (c *Char) dizzyPointsAdd(float64, bool) {}

// common.go 112-119, 1746-1754
func Sign[T int | int32 | int64 | float32 | float64](val T) (sig T) {
	if val < 0 {
		return -1
	} else if val > 0 {
		return 1
	}
	return 0
}

func SliceDelete[T any](slice []T, i int) []T {
	if i < 0 || i >= len(slice) {
		return slice
	}
	copy(slice[i:], slice[i+1:])
	var zero T
	slice[len(slice)-1] = zero // This only matters for pointers
	return slice[:len(slice)-1]
}

// char.go 5225-5227
func (c *Char) alive() bool {
	return !c.scf(SCF_ko)
}

// the state finalizeParams reads its player from (sys.workingState): the hit cases set it to the attacker's
type workingStateStub struct{ playerNo int }

func (p *Projectile) owner() *Char { panic("outside the cases' domain: a projectile") }
