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
		Type   string `json:"type"` // hitDef, pause or superPause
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
		if ctl.Type != "hitDef" {
			for _, line := range vgPauseLines(c, ctl.Type, StateControllerBase(raw)) {
				fmt.Fprintf(w, "%d %s\n", ctl.State, line)
			}
			continue
		}
		hitDef(StateControllerBase(raw)).Run(c, nil)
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

// vgHDFields is every field of the HitDef but palfx (PalFX's, refused) as "name value", by name.
func vgHDFields(hd *HitDef) []string {
	v := reflect.ValueOf(hd).Elem()
	t := v.Type()
	var out []string
	for i := 0; i < t.NumField(); i++ {
		name := vgHDSnake(t.Field(i).Name)
		if name == "palfx" {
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
