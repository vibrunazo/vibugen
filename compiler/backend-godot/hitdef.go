//go:build go1.22

package godot

import (
	"fmt"
	"strings"

	"vibugen/compiler/cns"
	"vibugen/compiler/ir"
)

// hitDef writes hitDef.Run (bytecode.go 7966-8002) for the parameters step 1c.1 ports: the HitDef reset (e.hd_begin),
// each parameter in stored order as runSub stores it (bytecode.go 7577-7964), then finalizeParams (e.hd_finish). The
// HitDef is the entity's (vibugen_runtime/core/hit_def.gd), named as IKEMEN GO names its fields.
func (f *fn) hitDef(c *ir.Controller, fallback bool) {
	f.w.line("e.hd_begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) { f.hitDefParam(p, "e.hitdef.", "e.hd_palfx()", fallback, done) },
		func() { f.w.line("e.hd_finish()") })
}

// hitDefParam writes one of hitDef.runSub's parameters into the HitDef at (its dot included), a character's or a projectile's, whose
// palette effect palfx begins.
func (f *fn) hitDefParam(p *ir.Param, at, palfx string, fallback bool, done func()) {
	list := func(p *ir.Param, kinds string, forms []string, done func()) {
		full := make([]string, len(forms))
		for i, form := range forms {
			full[i] = at + form
		}
		f.list(p, fallback, kinds, full, done)
	}
	if konst, ok := hitDefFlagParams[p.Name]; ok {
		v, _ := cns.ParamFlags(konst, p.Values[0].Expr.Flags)
		f.w.line("%s%s = %d", at, p.Name, v)
		done()
		return
	}
	switch p.Name {
	case "affectteam": // E, B and F: 1, 0 and -1
		f.w.line("%saffectteam = %d", at, p.Values[0].Expr.Int)
		done()
	case "damage":
		list(p, "ii", []string{"hitdamage = %s", "guarddamage = %s"}, done)
	case "getpower":
		list(p, "ii", []string{"hitgetpower = maxi(-2147483647, %s)",
			"guardgetpower = maxi(-2147483647, %s)"}, done)
	case "givepower":
		list(p, "ii", []string{"hitgivepower = maxi(-2147483647, %s)",
			"guardgivepower = maxi(-2147483647, %s)"}, done)
	case "numhits", "ground_hittime", "ground_slidetime", "chainid", "p1facing", "p1getp2facing", "p2facing",
		"p1sprpriority", "p2sprpriority":
		list(p, "i", []string{p.Name + " = %s"}, done)
	case "p1stateno":
		list(p, "i", []string{"p1stateno = %s"}, done)
	case "p2stateno": // the getter goes into the attacker's states, unless a p2getp1state after it says otherwise (7664-7668)
		list(p, "i", []string{"p2stateno = %s"}, func() {
			f.w.line("%sp2getp1state = true", at)
			done()
		})
	case "p2getp1state":
		list(p, "b", []string{"p2getp1state = %s"}, done)
	case "id":
		list(p, "i", []string{"id = maxi(0, %s)"}, done)
	case "pausetime", "guard_pausetime":
		list(p, "ii", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
	case "guard_dist_x": // one value sets the back distance to 0 (bytecode.go 7767-7780)
		list(p, "ff", []string{"set_guard_dist(0, %s)", "set_guard_dist(1, %s)"}, func() {
			if len(p.Values) == 1 {
				f.w.line("%sset_guard_dist(1, 0.0)", at)
			}
			done()
		})
	case "ground_velocity_x":
		list(p, "f", []string{"ground_velocity[0] = %s"}, done)
	case "ground_velocity_y":
		list(p, "f", []string{"ground_velocity[1] = %s"}, done)
	case "ground_cornerpush_veloff", "yaccel", "air_cornerpush_veloff", "down_cornerpush_veloff", "fall_xvelocity",
		"fall_yvelocity", "guard_cornerpush_veloff", "airguard_cornerpush_veloff":
		list(p, "f", []string{p.Name + " = %s"}, done)
	// the falls' parameters (hitDef.runSub, bytecode.go 7587-7594, 7622-7623, 7679-7692, 7708-7709, 7743-7762,
	// 7815-7819)
	case "air_hittime", "air_juggle", "down_hittime", "fall_damage", "fall_recovertime",
		"guard_hittime", "guard_slidetime", "guard_ctrltime", "airguard_ctrltime":
		list(p, "i", []string{p.Name + " = %s"}, done)
	case "fall":
		list(p, "b", []string{"ground_fall = %s"}, done)
	case "air_fall":
		list(p, "b", []string{"air_fall = int(%s)"}, done)
	case "fall_recover", "fall_kill", "down_bounce", "forcenofall":
		list(p, "b", []string{p.Name + " = %s"}, done)
	case "envshake_time", "envshake_ampl", "fall_envshake_time", "fall_envshake_ampl": // the shakes' (hitDef.runSub, bytecode.go 7865-7888)
		list(p, "i", []string{p.Name + " = %s"}, done)
	case "envshake_freq", "fall_envshake_freq":
		list(p, "f", []string{p.Name + " = maxf(%s, 0.0)"}, done)
	case "envshake_phase", "fall_envshake_phase":
		list(p, "f", []string{p.Name + " = %s"}, done)
	case "air_velocity", "down_velocity":
		list(p, "ff", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
	case "hitsound", "guardsound", "sparkno", "guard_sparkno":
		var ffx ir.Text
		if p.Values[0].Text != nil {
			ffx = *p.Values[0].Text
		}
		f.w.line("%s%s_ffx = %s", at, p.Name, textLit(ffx))
		rest := &ir.Param{Name: p.Name, Values: p.Values[1:]}
		if p.Name == "hitsound" || p.Name == "guardsound" {
			list(rest, "ii", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
		} else {
			list(rest, "i", []string{p.Name + " = %s"}, done)
		}
	case "nochainid":
		var forms []string
		for i := 0; i < 8; i++ {
			forms = append(forms, fmt.Sprintf("nochainid[%d] = %%s", i))
		}
		list(p, "iiiiiiii", forms, done)
	case "hitonce":
		list(p, "b", []string{"hitonce = int(%s)"}, done)
	case "forcestand":
		list(p, "b", []string{"forcestand = int(%s)"}, done)
	case "kill", "guard_kill":
		list(p, "b", []string{p.Name + " = %s"}, done)
	case "priority":
		typ := int64(0)
		if len(p.Values) > 1 {
			typ, _ = cns.ParamFlags("hitDef_priority", p.Values[1].Expr.Flags)
		}
		first := &ir.Param{Name: p.Name, Values: p.Values[:1]}
		list(first, "i", []string{"priority = %s"}, func() {
			f.w.line("%sprioritytype = %d", at, typ)
			done()
		})
	case "mindist", "maxdist", "guard_velocity", "airguard_velocity":
		list(p, "fff", []string{p.Name + "[0] = %s", p.Name + "[1] = %s", p.Name + "[2] = %s"}, done)
	case "snap":
		list(p, "fffi", []string{"snap[0] = %s", "snap[1] = %s", "snap[2] = %s", "snaptime = %s"}, done)
	case "sparkxy":
		list(p, "ff", []string{"sparkxy[0] = %s", "sparkxy[1] = %s"}, done)
	default:
		if name := strings.TrimPrefix(p.Name, "palfx."); palfxParams[name] { // the IR names palfx's first in full, the rest without it
			f.palfxParam(p, name, palfx, fallback, done)
			return
		}
		panic("HitDef's parameter " + p.Name + " past the refusal")
	}
}

// list evaluates a parameter's values in order, as many as it has and forms holds, each as kinds says ('i' int, 'f'
// float, 'b' bool), and writes each one's form as soon as it is evaluated, as IKEMEN GO's Run callbacks do; then done.
func (f *fn) list(p *ir.Param, fallback bool, kinds string, forms []string, done func()) {
	f.each(p, fallback, kinds[:min(len(kinds), len(forms))], func(i int, code string) { f.w.line(forms[i], code) }, done)
}

// each works out a parameter's values in turn, as many as kinds has, and has write put each in place before the next
func (f *fn) each(p *ir.Param, fallback bool, kinds string, write func(i int, code string), done func()) {
	var next func(int)
	next = func(i int) {
		if i == len(p.Values) || i == len(kinds) {
			done()
			return
		}
		f.value(p.Values[i].Expr, fallback, func(v val, fb string) {
			var code string
			switch {
			case fb != "":
				code = fb + map[byte]string{'f': ".to_f()", 'i': ".to_i()", 'b': ".to_b()"}[kinds[i]]
			case kinds[i] == 'f':
				code = f.floatOf(v)
			case kinds[i] == 'i':
				code = f.intOf(v).code
			default:
				code = boolOf(v).code
			}
			write(i, code)
			f.release(v)
			next(i + 1)
		})
	}
	next(0)
}
