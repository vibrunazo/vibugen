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
	f.params(c, fallback, func(p *ir.Param, done func()) {
		if field, ok := hitDefFlagParams[p.Name]; ok {
			v, _ := cns.ParamFlags("hitDef_"+p.Name, p.Values[0].Expr.Flags)
			f.w.line("e.hitdef.%s = %d", field, v)
			done()
			return
		}
		switch p.Name {
		case "affectteam":
			f.w.line("e.hitdef.affectteam = 1")
			done()
		case "damage":
			f.hdList(p, fallback, "ii", []string{"hitdamage = %s", "guarddamage = %s"}, done)
		case "getpower":
			f.hdList(p, fallback, "ii", []string{"hitgetpower = maxi(-2147483647, %s)",
				"guardgetpower = maxi(-2147483647, %s)"}, done)
		case "givepower":
			f.hdList(p, fallback, "ii", []string{"hitgivepower = maxi(-2147483647, %s)",
				"guardgivepower = maxi(-2147483647, %s)"}, done)
		case "numhits", "ground_hittime", "ground_slidetime", "chainid", "p1facing", "p1getp2facing", "p2facing",
			"p1sprpriority", "p2sprpriority":
			f.hdList(p, fallback, "i", []string{p.Name + " = %s"}, done)
		case "p1stateno":
			f.hdList(p, fallback, "i", []string{"p1stateno = %s"}, done)
		case "p2stateno": // the getter goes into the attacker's states, unless a p2getp1state after it says otherwise (7664-7668)
			f.hdList(p, fallback, "i", []string{"p2stateno = %s"}, func() {
				f.w.line("e.hitdef.p2getp1state = true")
				done()
			})
		case "p2getp1state":
			f.hdList(p, fallback, "b", []string{"p2getp1state = %s"}, done)
		case "id":
			f.hdList(p, fallback, "i", []string{"id = maxi(0, %s)"}, done)
		case "pausetime", "guard_pausetime":
			f.hdList(p, fallback, "ii", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
		case "guard_dist_x": // one value sets the back distance to 0 (bytecode.go 7767-7780)
			f.hdList(p, fallback, "ff", []string{"set_guard_dist(0, %s)", "set_guard_dist(1, %s)"}, func() {
				if len(p.Values) == 1 {
					f.w.line("e.hitdef.set_guard_dist(1, 0.0)")
				}
				done()
			})
		case "ground_velocity_x":
			f.hdList(p, fallback, "f", []string{"ground_velocity[0] = %s"}, done)
		case "ground_velocity_y":
			f.hdList(p, fallback, "f", []string{"ground_velocity[1] = %s"}, done)
		case "ground_cornerpush_veloff", "yaccel", "air_cornerpush_veloff", "down_cornerpush_veloff", "fall_xvelocity",
			"fall_yvelocity", "guard_cornerpush_veloff", "airguard_cornerpush_veloff":
			f.hdList(p, fallback, "f", []string{p.Name + " = %s"}, done)
		// the falls' parameters (hitDef.runSub, bytecode.go 7587-7594, 7622-7623, 7679-7692, 7708-7709, 7743-7762,
		// 7815-7819)
		case "air_hittime", "air_juggle", "down_hittime", "fall_damage", "fall_recovertime",
			"guard_hittime", "guard_slidetime", "guard_ctrltime", "airguard_ctrltime":
			f.hdList(p, fallback, "i", []string{p.Name + " = %s"}, done)
		case "fall":
			f.hdList(p, fallback, "b", []string{"ground_fall = %s"}, done)
		case "air_fall":
			f.hdList(p, fallback, "b", []string{"air_fall = int(%s)"}, done)
		case "fall_recover", "fall_kill", "down_bounce", "forcenofall":
			f.hdList(p, fallback, "b", []string{p.Name + " = %s"}, done)
		case "envshake_time", "envshake_ampl", "fall_envshake_time", "fall_envshake_ampl": // the shakes' (hitDef.runSub, bytecode.go 7865-7888)
			f.hdList(p, fallback, "i", []string{p.Name + " = %s"}, done)
		case "envshake_freq", "fall_envshake_freq":
			f.hdList(p, fallback, "f", []string{p.Name + " = maxf(%s, 0.0)"}, done)
		case "envshake_phase", "fall_envshake_phase":
			f.hdList(p, fallback, "f", []string{p.Name + " = %s"}, done)
		case "air_velocity", "down_velocity":
			f.hdList(p, fallback, "ff", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
		case "hitsound", "guardsound", "sparkno", "guard_sparkno":
			var ffx ir.Text
			if p.Values[0].Text != nil {
				ffx = *p.Values[0].Text
			}
			f.w.line("e.hitdef.%s_ffx = %s", p.Name, textLit(ffx))
			rest := &ir.Param{Name: p.Name, Values: p.Values[1:]}
			if p.Name == "hitsound" || p.Name == "guardsound" {
				f.hdList(rest, fallback, "ii", []string{p.Name + "[0] = %s", p.Name + "[1] = %s"}, done)
			} else {
				f.hdList(rest, fallback, "i", []string{p.Name + " = %s"}, done)
			}
		case "nochainid":
			var forms []string
			for i := 0; i < 8; i++ {
				forms = append(forms, fmt.Sprintf("nochainid[%d] = %%s", i))
			}
			f.hdList(p, fallback, "iiiiiiii", forms, done)
		case "hitonce":
			f.hdList(p, fallback, "b", []string{"hitonce = int(%s)"}, done)
		case "forcestand":
			f.hdList(p, fallback, "b", []string{"forcestand = int(%s)"}, done)
		case "kill", "guard_kill":
			f.hdList(p, fallback, "b", []string{p.Name + " = %s"}, done)
		case "priority":
			typ := int64(0)
			if len(p.Values) > 1 {
				typ, _ = cns.ParamFlags("hitDef_priority", p.Values[1].Expr.Flags)
			}
			first := &ir.Param{Name: p.Name, Values: p.Values[:1]}
			f.hdList(first, fallback, "i", []string{"priority = %s"}, func() {
				f.w.line("e.hitdef.prioritytype = %d", typ)
				done()
			})
		case "mindist", "maxdist", "guard_velocity", "airguard_velocity":
			f.hdList(p, fallback, "fff", []string{p.Name + "[0] = %s", p.Name + "[1] = %s", p.Name + "[2] = %s"}, done)
		case "snap":
			f.hdList(p, fallback, "fffi", []string{"snap[0] = %s", "snap[1] = %s", "snap[2] = %s", "snaptime = %s"}, done)
		case "sparkxy":
			f.hdList(p, fallback, "ff", []string{"sparkxy[0] = %s", "sparkxy[1] = %s"}, done)
		default:
			if name := strings.TrimPrefix(p.Name, "palfx."); palfxParams[name] { // the IR names palfx's first in full, the rest without it
				f.palfxParam(p, name, "e.hd_palfx()", fallback, done)
				return
			}
			panic("HitDef's parameter " + p.Name + " past the refusal")
		}
	}, func() { f.w.line("e.hd_finish()") })
}

// hdList is list for the HitDef's fields: it writes e.hitdef.<form>.
func (f *fn) hdList(p *ir.Param, fallback bool, kinds string, forms []string, done func()) {
	var full []string
	for _, form := range forms {
		full = append(full, "e.hitdef."+form)
	}
	f.list(p, fallback, kinds, full, done)
}

// list evaluates a parameter's values in order, as many as it has and forms holds, each as kinds says ('i' int, 'f'
// float, 'b' bool), and writes each one's form as soon as it is evaluated, as IKEMEN GO's Run callbacks do; then done.
func (f *fn) list(p *ir.Param, fallback bool, kinds string, forms []string, done func()) {
	var next func(int)
	next = func(i int) {
		if i == len(p.Values) || i == len(forms) {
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
			f.w.line(forms[i], code)
			f.release(v)
			next(i + 1)
		})
	}
	next(0)
}
