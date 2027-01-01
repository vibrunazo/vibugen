// What a trace cannot get through stock Lua, read straight from the headless engine (spike S2). vgObserve is
// registered as a Lua function; the tracer calls it once per tick when it exists, so stock traces are unchanged.

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/gopxl/beep/v2"
	lua "github.com/yuin/gopher-lua"
)

// Events since the last vgObserve call, in the order they happened. Filled by the two hooks patch.py adds.
var vgEvents []string

// vgSoundEvent is called first thing in Char.playSound.
func vgSoundEvent(c *Char, p *PlaySndParams) {
	vgEvents = append(vgEvents, fmt.Sprintf("snd %d %s%d,%d ch %d freqmul %s vol %d low %d loop %d pan %s abs %d", c.id, p.ffx, p.group,
		p.number, p.channel, vgF(p.freqMul), p.volume, Btoi(p.lowPriority), p.loopCount, vgF(p.pan), Btoi(p.xPos == nil)))
}

// vgStopEvent is called in stopSnd.Run, for the channel it stops.
func vgStopEvent(c *Char, channel int32) {
	vgEvents = append(vgEvents, fmt.Sprintf("stop %d %d", c.id, channel))
}

// vgPanEvent is called in sndPan.Run, before it moves the sounds of a channel.
func vgPanEvent(c *Char, channel int32, pan float32, abs bool) {
	vgEvents = append(vgEvents, fmt.Sprintf("pan %d %d %s abs %d", c.id, channel, vgF(pan), Btoi(abs)))
}

// vgHitEvent is deferred at the top of Char.hitResultCheck: c's attack against getter, and its result.
func vgHitEvent(c, getter *Char, proj *Projectile, result int32) {
	if result == 0 {
		return
	}
	what, pid := "char", int32(-1)
	if proj != nil {
		what, pid = "proj", proj.id
	}
	vgEvents = append(vgEvents, fmt.Sprintf("hit %d %d %s %d result %d", c.id, getter.id, what, pid, result))
}

// vgAsked is the palette the command line asked for player n, as main.lua reads it (-pn.color, else -pn.pal), or 0.
func vgAsked(n int) string {
	for _, k := range []string{".color", ".pal"} {
		if v, ok := sys.cmdFlags[fmt.Sprintf("-p%d%s", n, k)]; ok && v != "" {
			return v
		}
	}
	return "0"
}

func vgF(v float32) string { return strconv.FormatFloat(float64(v), 'g', 9, 32) }

// vgXY is the first two of a place's or a size's numbers.
func vgXY(v []float32) string { return vgF(v[0]) + " " + vgF(v[1]) }

func vgMapI(m map[int32]int32) string {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%d=%d", k, m[int32(k)])
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func vgMapF(m map[int32]float32) string {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%d=%s", k, vgF(m[int32(k)]))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// vgOwnPal writes a character's own palette effect: its definition, then the effective values its last step set.
func vgOwnPal(p *PalFX) string {
	if p == nil {
		return "none"
	}
	return fmt.Sprintf("enable %v time %d cycle %v sintime %v add %v mul %v sinadd %v color %s hue %s invertall %v "+
		"eadd %v emul %v ecolor %s ehue %s einvertall %v", p.enable, p.time, p.cycletime, p.sintime, p.add, p.mul,
		p.sinadd, vgF(p.color), vgF(p.hue), p.invertall, p.eAdd, p.eMul, vgF(p.eColor), vgF(p.eHue), p.eInvertall)
}

var vgProjStatus = map[ProjStatus]string{ProjActive: "active", ProjHit: "hit", ProjCancel: "cancel", ProjRem: "removing"}

// The sound the speaker would play: with -vgaudio <file>, each observer call pulls one tick's samples (the output
// rate over 60) from the same chain IKEMEN GO hands its speaker (system.go: speaker.Play(NewNormalizer(soundMixer))),
// and appends them to the file as 32-bit float, little-endian, left then right. The mixer's output, before
// IKEMEN GO's normalizer (an adaptive filter with memory), goes to <file>.mix the same way: the resampled sounds as
// the mixer sums them.
var (
	vgAudioFile, vgMixFile *os.File
	vgAudioSrc             beep.Streamer
)

// vgTee passes the mixer's samples on and keeps a copy of the last ones.
type vgTee struct {
	s    beep.Streamer
	last [][2]float64
}

func (t *vgTee) Stream(samples [][2]float64) (int, bool) {
	n, ok := t.s.Stream(samples)
	t.last = append(t.last[:0], samples[:n]...)
	return n, ok
}

func (t *vgTee) Err() error { return nil }

var vgMixTee *vgTee

func vgWriteF32(f *os.File, buf [][2]float64, n int) {
	out := make([]byte, 8*len(buf))
	for i := 0; i < len(buf); i++ {
		var l, r float64
		if i < n {
			l, r = buf[i][0], buf[i][1]
		}
		binary.LittleEndian.PutUint32(out[8*i:], math.Float32bits(float32(l)))
		binary.LittleEndian.PutUint32(out[8*i+4:], math.Float32bits(float32(r)))
	}
	if _, err := f.Write(out); err != nil {
		panic(err)
	}
}

func vgPullAudio() {
	path := sys.cmdFlags["-vgaudio"]
	if path == "" {
		return
	}
	if vgAudioFile == nil {
		f, err := os.Create(path)
		if err != nil {
			panic(err)
		}
		m, err := os.Create(path + ".mix")
		if err != nil {
			panic(err)
		}
		vgMixTee = &vgTee{s: sys.soundMixer}
		vgAudioFile, vgMixFile, vgAudioSrc = f, m, NewNormalizer(vgMixTee)
	}
	buf := make([][2]float64, int(sys.cfg.Sound.SampleRate)/60)
	n, _ := vgAudioSrc.Stream(buf)
	vgWriteF32(vgAudioFile, buf, n)
	vgWriteF32(vgMixFile, vgMixTee.last, len(vgMixTee.last))
}

func vgPal(name string, p *PalFX) string {
	if p == nil {
		return name + " none"
	}
	return fmt.Sprintf("%s enable %v time %d color %s add %v mul %v", name, p.enable, p.time, vgF(p.color), p.add, p.mul)
}

// vgObserveLua writes, per tick:
//
//	G <generator state>
//	K scale <s> ywb <y target> zidt <zoom-in delay left> snap <0|1> prev <leftest> <rightest> <highest> <lowest>
//	  the camera's fields a seed needs that the T line does not show (oracle/probes/p45-camera.md)
//	O intro <n> time <left> finish <type> winteam <side> wintype <p1> <p2> winpose <n> winwait <n> wins <p1> <p2>
//	  draws <n> effloss <p1> <p2> fade <0|1> pal <p1> <p2> | maxtime <n> matchwins <p1> <p2> maxdraws <p1> <p2>
//	  asked <p1> <p2>
//	  the round's state the T line does not show (oracle/probes/p51-timeover.md): the countdown, the round's timer,
//	  the finish, the winning side, each side's win type, the win-pose and forced-win timers, the wins, the draws,
//	  each side's effective loss, whether the round's fade-out runs, and the palette each of the first two players
//	  has; after the bar, the settings the run gave: the round's time, the wins and draws a side may reach, and the
//	  palette each player was asked for (-p1.color or -p1.pal, 0 for none)
//	W <id> x <world x> y <world y> vars {...} fvars {...} sysvars {...} sysfvars {...}   per player and helper
//	L <id> <own palette effect>                                                          per player and helper
//	J <playerno> <id> <owner id> status <s> hitpause <n> x <x> y <y>                      per projectile in the list
//	X <playerno> <id> <owner id> anim <n>                                                per live explod
//	D <id> angle <draw> <a> <x> <y> scale <x> <y> trans <t> <src> <dst>                  per player and helper whose picture is turned, sized or
//	  blended by a controller: what AngleDraw, AngleSet, AngleAdd and Trans leave (oracle/probes/p93-pictures.md)
//	Q <playerno> <id> <owner id> at <x> <y> rel <x> <y> off <x> <y> vel <x> <y> acc <x> <y> face <facing> <relative> <v>
//	  scale <x> <y> angle <a> trans <t> <src> <dst> post <postype> space <s> bind <id> <time> time <n> rem <n> super <n> pause <n>
//	  pri <n> layer <n> top <b> under <b> hit <b> hold <b> shadow <r> <g> <b>             per live explod, after its X
//	F all ... | F bg ...                                                                 global palette effects
//	N <r> <g> <b> time <n> under <b>                                                     while EnvColor lasts
//	Z <event>                                                                            sounds and hits this tick
func vgObserveLua(l *lua.LState) int {
	var sb strings.Builder
	fmt.Fprintf(&sb, "G %d\n", sys.randseed)
	cm := &sys.cam
	fmt.Fprintf(&sb, "K scale %s ywb %s zidt %s snap %d prev %s %s %s %s\n", vgF(cm.Scale), vgF(cm.ywithoutbound),
		vgF(cm.zoomindelaytime), Btoi(cm.snapToTarget), vgF(cm.prevLeftest), vgF(cm.prevRightest), vgF(cm.prevHighest),
		vgF(cm.prevLowest))
	fade := 0
	if sys.fightScreen.round != nil && sys.fightScreen.round.fadeOut.isActive() {
		fade = 1
	}
	fmt.Fprintf(&sb, "O intro %d time %d finish %d winteam %d wintype %d %d winpose %d winwait %d wins %d %d draws %d "+
		"effloss %d %d fade %d pal %d %d | maxtime %d matchwins %d %d maxdraws %d %d asked %s %s\n",
		sys.intro, sys.curRoundTime, sys.finishType, sys.winTeam, sys.winType[0], sys.winType[1], sys.winposetime,
		sys.winwaittime, sys.wins[0], sys.wins[1], sys.draws, Btoi(sys.effectiveLoss[0]), Btoi(sys.effectiveLoss[1]),
		fade, sys.cgi[0].palno, sys.cgi[1].palno, sys.maxRoundTime, sys.matchWins[0], sys.matchWins[1], sys.maxDraws[0],
		sys.maxDraws[1], vgAsked(1), vgAsked(2))
	for _, c := range sys.charList.creationOrder {
		if c == nil || c.csf(CSF_destroy) {
			continue
		}
		fmt.Fprintf(&sb, "W %d x %s y %s vars %s fvars %s sysvars %s sysfvars %s\n", c.id, vgF(c.pos[0]), vgF(c.pos[1]),
			vgMapI(c.cnsvar), vgMapF(c.cnsfvar), vgMapI(c.cnssysvar), vgMapF(c.cnssysfvar))
	}
	for _, c := range sys.charList.creationOrder {
		if c == nil || c.csf(CSF_destroy) {
			continue
		}
		fmt.Fprintf(&sb, "L %d %s\n", c.id, vgOwnPal(c.palfx))
		if c.csf(CSF_angledraw) || c.anglerot != [3]float32{} || c.angleDrawScale != [2]float32{1, 1} || c.trans != TT_default {
			fmt.Fprintf(&sb, "D %d angle %d %s %s %s scale %s trans %d %d %d\n", c.id, Btoi(c.csf(CSF_angledraw)), vgF(c.anglerot[0]),
				vgF(c.anglerot[1]), vgF(c.anglerot[2]), vgXY(c.angleDrawScale[:]), c.trans, c.alpha[0], c.alpha[1])
		}
	}
	for pn := range sys.projs {
		for _, p := range sys.projs[pn] {
			fmt.Fprintf(&sb, "J %d %d %d status %s hitpause %d x %s y %s\n", pn, p.id, p.ownerId, vgProjStatus[p.status],
				p.hitpause, vgF(p.pos[0]), vgF(p.pos[1]))
		}
	}
	for pn := range sys.explods {
		for _, e := range sys.explods[pn] {
			fmt.Fprintf(&sb, "X %d %d %d anim %d\n", pn, e.id, e.ownerId, e.animNo)
			fmt.Fprintf(&sb, "Q %d %d %d at %s rel %s off %s vel %s acc %s face %s %s %s scale %s angle %s trans %d %d %d post %d space %d "+
				"bind %d %d time %d rem %d super %d pause %d pri %d layer %d top %d under %d hit %d hold %d shadow %d %d %d\n", pn, e.id, e.ownerId,
				vgXY(e.interPos[:]), vgXY(e.relativePos[:]), vgXY(e.offset[:]), vgXY(e.velocity[:]), vgXY(e.accel[:]), vgF(e.facing),
				vgF(e.relativef), vgF(e.vfacing), vgXY(e.scale[:]), vgF(e.anglerot[0]), e.trans, e.alpha[0], e.alpha[1], e.postype, e.space,
				e.bindId, e.bindtime, e.time, e.removetime, e.supermovetime, e.pausemovetime, e.sprpriority, e.layerno, Btoi(e.ontop),
				Btoi(e.under), Btoi(e.removeongethit), Btoi(!e.ignorehitpause), e.shadow[0], e.shadow[1], e.shadow[2])
		}
	}
	fmt.Fprintf(&sb, "F %s | %s\n", vgPal("all", sys.allPalFX), vgPal("bg", sys.bgPalFX))
	if sys.envcol_time != 0 {
		fmt.Fprintf(&sb, "N %d %d %d time %d under %d\n", sys.envcol[0], sys.envcol[1], sys.envcol[2], sys.envcol_time, Btoi(sys.envcol_under))
	}
	for _, e := range vgEvents {
		sb.WriteString("Z " + e + "\n")
	}
	vgEvents = vgEvents[:0]
	vgPullAudio()
	l.Push(lua.LString(sb.String()))
	return 1
}
