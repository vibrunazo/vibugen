//go:build vgexprs

// The HitDef storage driver of Milestone 1c step 1: IKEMEN GO's own hitDef.Run on each HitDef controller its
// compiler emitted for a character, each on a fresh character, and the HitDef it leaves, field by field. Written for
// vibugen (MIT No Attribution); the code it calls is IKEMEN GO's, in the headless cut (spikes/s2). build.sh builds it
// into exprs.exe beside the expression driver; the headless build is never rebuilt.
//
//	exprs.exe -hitdef <hitdef.json> <out>
//
// hitdef.json holds the character's versions, the constants HitDef.reset and finalizeParams read, and each HitDef
// controller's state number and packed parameters (bytecode.json's). Each line of out is one field of one controller's
// HitDef: the state number, the field's name in snake case (as vibugen_runtime/core/hit_def.gd names it) and its value:
// an int in decimal, a bool as true or false, a float32 as its 8 hex digits or nan, a string quoted, an array its
// elements joined by commas.
//
// A Pause or a SuperPause (step 1d.2a) runs the same way, with an enemy beside the character, and its lines are what it
// wrote: on the two characters, on sys and, for a SuperPause, its spark. What it is to set again when it is not given holds another value before.
//
// An Explod or a MakeDust (step 1d.2b) runs the same way too, and its lines are the explod it made; and a PalFX, an AllPalFX, a BGPalFX, an
// AfterImage, an AfterImageTime or an EnvShake, whose lines are all that any of them writes. A HitOverride's (step 1d.3) are the eight slots; a
// ReversalDef's the HitDef it leaves.

package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"sort"
	"strings"
	"unicode"
)

type vgHDFile struct {
	MugenVersion  [2]uint16          `json:"mugenversion"`
	IkemenVersion [3]uint16          `json:"ikemenversion"`
	LocalCoord    int32              `json:"localcoord"`
	Constants     map[string]float32 `json:"constants"` // gi().constants: the common constants table
	Data          map[string]int32   `json:"data"`      // data.sparkno, data.guard.sparkno, the sound channels
	AttackDepth   [2]float32         `json:"attack_depth"`
	Controllers   []struct {
		State  int32  `json:"state"`
		Type   string `json:"type"` // hitDef, pause, superPause, explod, makeDust, palFX, allPalFX, bgPalFX, afterImage, afterImageTime, envShake, hitOverride or reversalDef
		Params string `json:"params"`
	} `json:"controllers"`
}

func vgHitDefs(inPath, outPath string) error {
	b, err := os.ReadFile(inPath)
	if err != nil {
		return err
	}
	var hf vgHDFile
	if err := json.Unmarshal(b, &hf); err != nil {
		return fmt.Errorf("%s: %v", inPath, err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	sys.ignoreMostErrors = true
	sys.gameWidth = 320
	for _, ctl := range hf.Controllers {
		raw, err := base64.StdEncoding.DecodeString(ctl.Params)
		if err != nil {
			return err
		}
		c := vgHDSetUp(&hf)
		if ctl.Type == "explod" || ctl.Type == "makeDust" {
			for _, line := range vgExplodLines(c, ctl.Type, StateControllerBase(raw)) {
				fmt.Fprintf(w, "%d %s\n", ctl.State, line)
			}
			continue
		}
		if effect := vgEffects(ctl.Type, StateControllerBase(raw)); effect != nil {
			for _, line := range vgEffectLines(c, effect) {
				fmt.Fprintf(w, "%d %s\n", ctl.State, line)
			}
			continue
		}
		if ctl.Type == "hitOverride" {
			for _, line := range vgOverrideLines(c, hitOverride(raw)) {
				fmt.Fprintf(w, "%d %s\n", ctl.State, line)
			}
			continue
		}
		if ctl.Type != "hitDef" && ctl.Type != "reversalDef" {
			for _, line := range vgPauseLines(c, ctl.Type, StateControllerBase(raw)) {
				fmt.Fprintf(w, "%d %s\n", ctl.State, line)
			}
			continue
		}
		sys.chars[1] = []*Char{newChar(1, 0)}
		vgInAnothers(c)
		if ctl.Type == "reversalDef" {
			reversalDef(raw).Run(c, nil)
		} else {
			hitDef(StateControllerBase(raw)).Run(c, nil)
		}
		for _, line := range vgHDFields(&c.hitdef) {
			fmt.Fprintf(w, "%d %s\n", ctl.State, line)
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return f.Close()
}

// vgHDSetUp is P1, slot 0, team side 1, alone, running its own state, with what reset and finalizeParams read.
func vgHDSetUp(hf *vgHDFile) *Char {
	for i := range sys.chars {
		sys.chars[i] = nil
	}
	c := newChar(0, 0)
	c.id = 56
	c.teamside = 0 // IKEMEN GO's teamside is 0 for side 1 (the runtime's team_side 1)
	c.localcoord = float32(hf.LocalCoord)
	c.localscl = 320 / float32(hf.LocalCoord)
	gi := &sys.cgi[0]
	gi.mugenver, gi.ikemenver = hf.MugenVersion, hf.IkemenVersion
	gi.constants = hf.Constants
	gi.data.sparkno = hf.Data["data.sparkno"]
	gi.data.guard.sparkno = hf.Data["data.guard.sparkno"]
	gi.data.hitsound_channel = hf.Data["data.hitsound.channel"]
	gi.data.guardsound_channel = hf.Data["data.guardsound.channel"]
	c.size.attack.depth = hf.AttackDepth
	// the guard distances an earlier HitDef of the state may have left: a HitDef keeps what it does not set
	c.hitdef.guard_dist_x = [2]float32{160, 30}
	c.hitdef.guard_dist_y = [2]float32{1000, 900}
	c.hitdef.guard_dist_z = [2]float32{4, 5}
	c.ss.sb.playerNo = 0
	sys.chars[0] = []*Char{c}
	return c
}

// vgPauseLines runs a Pause or a SuperPause of c's and gives what it wrote, by name.
func vgPauseLines(c *Char, typ string, sc StateControllerBase) []string {
	e := newChar(1, 0)
	e.id, e.teamside, e.superDefenseMulBuffer = 57, 1, 1 // as a round begins (Char.clear)
	sys.chars[1] = []*Char{e}
	sys.cfg.Config.ExplodMax = 16
	sys.explods[0] = nil
	sys.supertime, sys.supertimebuffer, sys.superplayerno = 0, 0, 1
	sys.pausetime, sys.pausetimebuffer, sys.pauseplayerno = 0, 0, 1
	sys.superpausebg, sys.superendcmdbuftime, sys.superbrightness = false, 3, 0.25
	sys.pausebg, sys.pauseendcmdbuftime = false, 3
	c.powerMax = 3000
	if typ == "pause" {
		pause(sc).Run(c, nil)
	} else {
		superPause(sc).Run(c, nil)
	}
	f := func(x float32) string { return vgHDValue(reflect.ValueOf(x)) }
	out := []string{
		fmt.Sprintf("super.time %d", sys.supertimebuffer), fmt.Sprintf("super.player %d", sys.superplayerno),
		fmt.Sprintf("super.endcmdbuftime %d", sys.superendcmdbuftime), fmt.Sprintf("super.bg %v", sys.superpausebg),
		"super.brightness " + f(sys.superbrightness),
		fmt.Sprintf("pause.time %d", sys.pausetimebuffer), fmt.Sprintf("pause.player %d", sys.pauseplayerno),
		fmt.Sprintf("pause.endcmdbuftime %d", sys.pauseendcmdbuftime), fmt.Sprintf("pause.bg %v", sys.pausebg),
		fmt.Sprintf("movetime %d,%d", c.superMovetime, c.pauseMovetime), fmt.Sprintf("unhittable %d", c.unhittableTime),
		fmt.Sprintf("power %d", c.power), "p2defmul " + f(e.superDefenseMulBuffer)}
	for i, x := range sys.explods[0] {
		out = append(out, fmt.Sprintf("spark%d %d %q %s,%s %d", i, x.animNo, x.anim_ffx, f(x.relativePos[0]), f(x.relativePos[1]), x.sprpriority))
	}
	sort.Strings(out)
	return out
}

// vgOverrideLines runs a HitOverride of c's, whose slots each hold something else before, and gives the eight
func vgOverrideLines(c *Char, sc hitOverride) []string {
	for i := range c.hover {
		c.hover[i] = HitOverride{attr: 9, stateno: 8, time: 7, forceair: true, guardflag: IErr, guardflag_not: IErr}
	}
	sys.randseed = 12345
	sc.Run(c, nil)
	out := []string{fmt.Sprintf("randseed %d", sys.randseed)}
	for i, ho := range c.hover {
		out = append(out, fmt.Sprintf("slot%d %d %d %d %v", i, ho.attr, ho.stateno, ho.time, ho.forceair))
	}
	return out
}

// vgEffects is a palette effect's, an afterimage's or a shake's controller, or nil
func vgEffects(typ string, sc StateControllerBase) StateController {
	switch typ {
	case "palFX":
		return palFX(sc)
	case "allPalFX":
		return allPalFX(sc)
	case "bgPalFX":
		return bgPalFX(sc)
	case "afterImage":
		return afterImage(sc)
	case "afterImageTime":
		return afterImageTime(sc)
	case "envShake":
		return envShake(sc)
	case "assertSpecial":
		return assertSpecial(sc)
	}
	return nil
}

// vgPalfxDef is what was asked of a palette effect; one without a time is read by nothing
func vgPalfxDef(d *PalFXDef) string {
	if d.time == 0 {
		return "none"
	}
	return fmt.Sprintf("%d color %s add %v mul %v sinadd %v %d invert %v %d", d.time, vgHDValue(reflect.ValueOf(d.color)), d.add, d.mul,
		d.sinadd, d.cycletime[0], d.invertall, d.invertblend)
}

// vgEffectLines runs a controller of c's, once with afterimages under way and, for what that changes, once without, and gives all that the
// six controllers write. Before it runs each holds something else.
func vgEffectLines(c *Char, sc StateController) []string {
	before := PalFXDef{time: 7, color: 0.5, add: [3]int32{1, 2, 3}, mul: [3]int32{4, 5, 6}, sinadd: [3]int32{7, 8, 9}, cycletime: [4]int32{10}}
	c.palfx, sys.allPalFX, sys.bgPalFX = newPalFX(), newPalFX(), newPalFX()
	for _, p := range []*PalFX{c.palfx, sys.allPalFX, sys.bgPalFX} {
		p.PalFXDef, p.sintime[0] = before, 3
	}
	c.ownpal, c.localscl = true, 0.75
	sys.chars[1] = []*Char{newChar(1, 0)}
	vgInAnothers(c)
	sys.envShake = EnvShake{time: 5, freq: 6, ampl: 7, phase: 8, mul: 9, dir: 10, diradd: 11, decay: 12, curTime: 4, curOffset: [2]float32{13, 14}}
	c.aimg = newAfterImage()
	c.aimg.time, c.aimg.length, c.aimg.timecount = 5, 2, 4
	c.aimg.setup(c)
	sys.randseed = 12345
	sc.Run(c, nil)
	f := func(v interface{}) string { return vgHDValue(reflect.ValueOf(v)) }
	fx := func(p *PalFX) string {
		return fmt.Sprintf("%s neg %v sintime %d", vgPalfxDef(&p.PalFXDef), p.allowNeg, p.sintime[0])
	}
	ai, es := c.aimg, &sys.envShake
	out := []string{fmt.Sprintf("randseed %d", sys.randseed), fmt.Sprintf("invisible %v", c.asf(ASF_invisible)), "palfx " + fx(c.palfx), "all_palfx " + fx(sys.allPalFX), "bg_palfx " + fx(sys.bgPalFX),
		fmt.Sprintf("image.times %d %d", ai.time, ai.timecount), fmt.Sprintf("image.length %d gaps %d %d", ai.length, ai.timegap, ai.framegap),
		"image.trans " + []string{"none", "add", "sub", "subadd", "default"}[ai.trans] + fmt.Sprintf(" %d,%d", ai.alpha[0], ai.alpha[1]),
		fmt.Sprintf("image.ignorehitpause %v", ai.ignorehitpause), fmt.Sprintf("image.places %d", len(ai.imgs)),
		fmt.Sprintf("shake.time %d %d", es.time, es.curTime), "shake.wave " + f([]float32{es.freq, es.ampl, es.phase}),
		"shake.more " + f([]float32{es.mul, es.dir, es.diradd, es.decay}), "shake.offset " + f(es.curOffset)}
	for i, p := range ai.palfx {
		if int32(i) < ai.length {
			out = append(out, fmt.Sprintf("image.step%d %s add %v mul %v invert %v %d %d neg %v", i, f(p.eColor), p.eAdd, p.eMul, p.eInvertall,
				p.eInvertblend, p.invertblend, p.eAllowNeg))
		}
	}
	if t, ok := sc.(afterImageTime); ok { // without afterimages its value is not even worked out
		c.aimg = nil
		t.Run(c, nil)
		out = append(out, fmt.Sprintf("without %v %d", c.aimg == nil, sys.randseed))
	}
	sort.Strings(out)
	return out
}

// vgInAnothers puts c in a state of the other character's, whose version is the one asked for: c's own is the other of MUGEN 1.0 and 1.1
func vgInAnothers(c *Char) {
	sys.cgi[1].mugenver, sys.cgi[1].ikemenver = sys.cgi[0].mugenver, sys.cgi[0].ikemenver
	sys.cgi[0].mugenver[1] = 1 - sys.cgi[0].mugenver[1]
	c.ss.sb.playerNo, c.minus = 1, 0
}

// vgExplodLines runs an Explod of c's, or a MakeDust 2 ticks after the last, 3 in a state of version 1.1, and gives the explod, by name. c has the actions 5 and 6, and the common
// ones are 2 and 120.
func vgExplodLines(c *Char, typ string, sc StateControllerBase) []string {
	e := newChar(1, 0)
	sys.charList.clear() // which takes the ids of those there are
	c.id, e.id, e.teamside = 56, 57, 1
	c.pos, c.facing, c.offset = [3]float32{10.1, 0.3, 0}, 1, [2]float32{2, 3}
	e.pos, e.facing = [3]float32{60.7, -5.2, 0}, -1
	sys.chars[1] = []*Char{e}
	sys.charList.add(c)
	sys.charList.add(e)
	sys.cfg.Config.ExplodMax = 16
	sys.explods[0] = nil
	vgInAnothers(c)
	e.localcoord, e.localscl, e.ghv.fall_envshake_ampl = 640, 0.5, 9
	sys.randseed = 12345
	sys.matchTime = 9
	sys.cgi[0].sff, sys.cgi[0].palettedata = newSff(), newPaldata()
	sys.cgi[0].localcoord = [2]int32{int32(c.localcoord), 240}
	action := func() *Animation {
		a := newAnimation(sys.cgi[0].sff, &sys.cgi[0].palettedata.palList)
		a.frames = []AnimFrame{*newAnimFrame()}
		return a
	}
	sys.cgi[0].animTable = NewAnimationTable()
	sys.cgi[0].animTable.anims[5], sys.cgi[0].animTable.anims[6] = action(), action()
	sys.ffx = map[string]*FightFx{"f": newFightFx()}
	sys.ffx["f"].animTable = NewAnimationTable()
	sys.ffx["f"].animTable.anims[2], sys.ffx["f"].animTable.anims[120] = action(), action()
	c.size.draw.offset, e.size.draw.offset = [2]float32{1.5, 2.25}, [2]float32{1.5, 2.25}
	c.makeDustSpacing = 2 + int(sys.cgi[1].mugenver[1])
	c.palfx = newPalFX()
	if typ == "makeDust" {
		makeDust(sc).Run(c, nil)
	} else {
		explod(sc).Run(c, nil)
	}
	if len(sys.explods[0]) == 0 {
		return []string{"explods 0", fmt.Sprintf("dust %d", c.makeDustSpacing), fmt.Sprintf("palfx.invertblend %d", c.palfx.invertblend)}
	}
	x := sys.explods[0][0]
	f := func(v interface{}) string { return vgHDValue(reflect.ValueOf(v)) }
	out := []string{
		fmt.Sprintf("palfx.invertblend %d", c.palfx.invertblend), fmt.Sprintf("explods %d", len(sys.explods[0])), fmt.Sprintf("dust %d", c.makeDustSpacing), fmt.Sprintf("randseed %d", sys.randseed),
		fmt.Sprintf("explod.id %d", x.id), fmt.Sprintf("explod.of %d at %d", x.ownerId, x.timestamp),
		fmt.Sprintf("explod.anim %q %d", x.anim_ffx, x.animNo),
		"explod.postype " + []string{"P1", "P2", "Front", "Back", "Left", "Right", "None"}[x.postype],
		fmt.Sprintf("explod.on_screen %v", x.space == Space_screen),
		"explod.relative " + f(x.relativePos), "explod.offset " + f(x.offset), "explod.pos " + f(x.pos) + " " + f(x.oldPos) + " " + f(x.newPos),
		"explod.velocity " + f(x.velocity), "explod.accel " + f(x.accel), "explod.scale " + f(x.scale),
		"explod.facing " + f(x.facing) + " " + f(x.relativef) + " " + f(x.vfacing), fmt.Sprintf("explod.bind %d %d", x.bindId, x.bindtime),
		fmt.Sprintf("explod.times %d %d %d", x.removetime, x.supermovetime, x.pausemovetime),
		fmt.Sprintf("explod.sprpriority %d", x.sprpriority), fmt.Sprintf("explod.layer %d", x.layerno),
		fmt.Sprintf("explod.ontop %v", x.ontop), fmt.Sprintf("explod.under %v", x.under),
		"explod.trans " + []string{"none", "add", "sub", "subadd", "default"}[x.trans] + " " + f(x.alpha),
		fmt.Sprintf("explod.ownpal %v", x.ownpal), "explod.shadow " + f(x.shadow),
		fmt.Sprintf("explod.removeongethit %v", x.removeongethit), fmt.Sprintf("explod.ignorehitpause %v", x.ignorehitpause)}
	sort.Strings(out)
	return out
}

// vgHDFields is every field of the HitDef as "name value", by name.
func vgHDFields(hd *HitDef) []string {
	v := reflect.ValueOf(hd).Elem()
	t := v.Type()
	var out []string
	for i := 0; i < t.NumField(); i++ {
		name := vgHDSnake(t.Field(i).Name)
		if name == "palfx" {
			out = append(out, "palfx "+vgPalfxDef(&hd.palfx))
			continue
		}
		out = append(out, name+" "+vgHDValue(v.Field(i)))
	}
	sort.Strings(out)
	return out
}

func vgHDSnake(s string) string {
	if s == "statePN" {
		return "state_pn"
	}
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func vgHDValue(f reflect.Value) string {
	switch f.Kind() {
	case reflect.Bool:
		return fmt.Sprint(f.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprint(f.Int())
	case reflect.Float32, reflect.Float64:
		x := float32(f.Float())
		if math.IsNaN(float64(x)) {
			return "nan"
		}
		return fmt.Sprintf("%08x", math.Float32bits(x))
	case reflect.String:
		return fmt.Sprintf("%q", f.String())
	case reflect.Array, reflect.Slice:
		var parts []string
		for i := 0; i < f.Len(); i++ {
			parts = append(parts, vgHDValue(f.Index(i)))
		}
		return strings.Join(parts, ",")
	}
	return "?" + f.Kind().String()
}
