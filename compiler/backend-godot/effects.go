//go:build go1.22

package godot

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"vibugen/compiler/ir"
)

// The controllers of the effects: Explod, RemoveExplod, MakeDust, FallEnvShake, PalFX, AllPalFX, BGPalFX, AfterImage, AfterImageTime and
// EnvShake.

// explodParams are Explod's and ModifyExplod's parameters the backend writes. angle, yangle, xangle, bindid, remappal and the palfx.
// and afterimage. families are in MUGEN 1.1's documentation or IKEMEN GO's alone, and no known character writes them.
var explodParams = map[string]bool{"id": true, "postype": true, "space": true, "facing": true, "vfacing": true, "pos": true, "random": true,
	"velocity": true, "accel": true, "scale": true, "bindtime": true, "removetime": true, "supermove": true,
	"supermovetime": true, "pausemovetime": true, "sprpriority": true, "ontop": true, "under": true, "shadow": true,
	"removeongethit": true, "trans": true, "ownpal": true, "anim": true, "ignorehitpause": true}

// palfxParams are the parameters of a palette effect: PalFX's, AllPalFX's and BGPalFX's, and a HitDef's after palfx. The rest are IKEMEN
// GO's own (docs/scope-table.md).
var palfxParams = map[string]bool{"time": true, "color": true, "add": true, "mul": true, "sinadd": true, "invertall": true}

// afterImageParams are AfterImage's. palinvertall is written for the MUGEN 1.1 characters that ask for it.
var afterImageParams = map[string]bool{"afterimage.time": true, "length": true, "timegap": true, "framegap": true, "trans": true, "palcolor": true,
	"palinvertall": true, "palbright": true, "palcontrast": true, "palpostbright": true, "paladd": true, "palmul": true,
	"ignorehitpause": true}

// posTypes are an Explod's and a Projectile's postypes, by the runtime's names for them (Explod.place, Projectile.place)
var posTypes = map[string]bool{"P1": true, "P2": true, "Front": true, "Back": true, "Left": true, "Right": true, "None": true}

// spaces are an Explod's spaces, by the runtime's names for them
var spaces = map[string]bool{"stage": true, "screen": true}

// afterPostype are ModifyExplod's parameters that count for nothing in the state of a MUGEN character without a postype before them
// (modifyExplod.Run's paramLock, bytecode.go 6608-6612)
var afterPostype = map[string]bool{"space": true, "facing": true, "vfacing": true, "pos": true, "random": true, "velocity": true, "accel": true}

// transNames are the kinds of transparency, by the runtime's names for them; SubAdd is not ported (rendering/blend.gd)
var transNames = map[string]bool{"default": true, "none": true, "add": true, "sub": true}

// oneFlag is the parameter's value of index i when it is one named flag, or ""
func oneFlag(p *ir.Param, i int) string {
	if i >= len(p.Values) || p.Values[i].Expr == nil || p.Values[i].Expr.Kind != "Flags" || len(p.Values[i].Expr.Flags) != 1 {
		return ""
	}
	return p.Values[i].Expr.Flags[0]
}

// effectRefusal is why the backend cannot write one of these controllers' accepted parameters as given, or ""
func effectRefusal(c *ir.Controller, p *ir.Param) string {
	switch c.Type + " " + p.Name {
	case "Explod postype", "ModifyExplod postype":
		if n := oneFlag(p, 0); !posTypes[n] {
			return c.Type + "'s postype " + strconv.Quote(n)
		}
	case "Explod space", "ModifyExplod space":
		if n := oneFlag(p, 0); !spaces[n] {
			return c.Type + "'s space " + strconv.Quote(n)
		}
	case "Explod trans", "ModifyExplod trans", "AfterImage trans", "Trans trans":
		if n := oneFlag(p, 2); !transNames[n] {
			return c.Type + "'s trans " + strconv.Quote(n) + ", not ported yet"
		}
	case "PalFX sinadd", "AllPalFX sinadd", "BGPalFX sinadd", "HitDef sinadd", "ReversalDef sinadd", "Projectile sinadd":
		if len(p.Values) > 3 && leavesTrace(p.Values[3].Expr) { // IKEMEN GO works it out twice, and first
			return c.Type + "'s sinadd with a period that draws a random or assigns"
		}
	case "MakeDust pos2":
		for _, v := range p.Values {
			if leavesTrace(v.Expr) {
				return "MakeDust's pos2 with a value that draws a random or assigns"
			}
		}
	}
	return ""
}

// constantIn is whether an expression is a constant int from lo to hi
func constantIn(n *ir.Node, lo, hi int64) bool {
	return n != nil && n.Kind == "Int" && n.Int >= lo && n.Int <= hi
}

// leavesTrace is whether working an expression out does more than give its value: it takes from the random generator, or assigns to a variable (:=)
func leavesTrace(n *ir.Node) bool {
	if n == nil {
		return false
	}
	if n.Kind == "Trigger" && n.Name == "Random" || n.Kind == "Assign" || leavesTrace(n.Body) {
		return true
	}
	for _, k := range n.Kids {
		if leavesTrace(k) {
			return true
		}
	}
	return false
}

// explod writes explod.Run (bytecode.go 6186-6502): one more explod, unless there are too many, its parameters in stored
// order, then its place and its action. shadow is kept for whoever draws; nothing does yet.
func (f *fn) explod(c *ir.Controller, fallback bool) {
	ints := map[string]string{"id": "id = maxi(0, %s)", "bindtime": "bind_time = %s", "removetime": "remove_time = %s",
		"supermovetime": "super_move_time = %s", "pausemovetime": "pause_move_time = %s", "sprpriority": "sprpriority = %s",
		"facing": "set_facing(%s)", "vfacing": "set_vfacing(%s)"}
	bools := map[string]string{"supermove": "super_move_time = -1 if %s else 0", "ontop": "set_ontop(%s)", "under": "under = %s",
		"removeongethit": "remove_on_get_hit = %s", "ownpal": "own_pal = %s", "ignorehitpause": "ignore_hit_pause = %s"}
	vectors := map[string]string{"pos": "relative", "velocity": "velocity", "accel": "accel", "scale": "scale"}
	if id := param(c, "id"); id != nil && constantIn(id.Values[0].Expr, 0, math.MaxInt32) {
		ints["id"] = "id = %s"
	}
	f.w.line("if e.explod_begin():")
	f.w.ind++
	f.params(c, fallback, func(p *ir.Param, done func()) {
		if form, ok := ints[p.Name]; ok {
			f.list(p, fallback, "i", []string{"e.explod." + form}, done)
			return
		}
		if form, ok := bools[p.Name]; ok {
			f.list(p, fallback, "b", []string{"e.explod." + form}, done)
			return
		}
		if field, ok := vectors[p.Name]; ok {
			at := "e.explod." + field
			f.list(p, fallback, "fff", []string{at + ".x = %s", at + ".y = %s", at + ".z = %s"}, done)
			return
		}
		switch p.Name {
		case "postype", "space":
			f.w.line("e.explod.%s = %q", p.Name, oneFlag(p, 0))
			done()
		case "random":
			f.list(p, fallback, "fff", []string{"e.explod_random(0, %s)", "e.explod_random(1, %s)", "e.explod_random(2, %s)"}, done)
		case "shadow":
			f.list(p, fallback, "iii", []string{"e.explod.shadow.x = %s", "e.explod.shadow.y = %s", "e.explod.shadow.z = %s"}, done)
		case "trans":
			f.trans(p, fallback, "e.explod", done)
		case "anim":
			f.intParam(p.Values[1].Expr, fallback, func(code string) {
				f.w.line("e.explod.set_anim(%s, %s)", textLit(prefixOf(p)), code)
				done()
			})
		default:
			panic("Explod's parameter " + p.Name + " past the refusal")
		}
	}, func() { f.w.line("e.explod_end()") })
	f.w.ind--
}

// modifyExplod writes modifyExplod.Run (bytecode.go 6588-7198): each parameter, in stored order, into every explod of the id, then the place
// again when a postype is given. Each value is worked out once: in the loop over the explods where working it out leaves no trace, which
// gives the same, else before a loop of its own. Some of it is otherwise for a MUGEN character than for an IKEMEN GO one: what counts is whose
// code it is (stWgi), which is the character written for. anim changes nothing for a MUGEN character, and ownpal for none.
func (f *fn) modifyExplod(c *ir.Controller, fallback bool) {
	var params []*ir.Param
	var ignored []string
	placed, traced := false, false
	id := "-1"
	for i := range c.Params {
		p := &c.Params[i]
		placed = placed || p.Name == "postype"
		switch {
		case p.Name == "id" || p.Name == "ownpal":
		case f.ch.mugen && (p.Name == "anim" || !placed && afterPostype[p.Name]):
			ignored = append(ignored, p.Name)
		default:
			params = append(params, p)
			traced = traced || p.Name == "random"
			for _, v := range p.Values {
				traced = traced || leavesTrace(v.Expr)
			}
		}
	}
	if len(ignored) > 0 {
		f.w.line("# for a MUGEN character%s, this changes nothing: %s", map[bool]string{true: "", false: ", without a postype"}[placed],
			strings.Join(ignored, ", "))
	}
	found := ""
	// set writes one change of the explods, form, in which x is each of them and %s the value
	set := func(form, code string) {
		if !traced {
			if code == "" {
				f.w.line("%s", form)
			} else {
				f.w.line(form, code)
			}
			return
		}
		if code != "" {
			f.loops++
			value := fmt.Sprintf("value_%d", f.loops)
			f.w.line("var %s := %s", value, code)
			form = fmt.Sprintf(form, value)
		}
		f.w.line("for x in %s:", found)
		f.w.line("\t%s", form)
	}
	// either writes one change in the form of a MUGEN character, or in that of an IKEMEN GO one
	either := func(mugens, ikemens, code string) {
		if f.ch.mugen {
			set(mugens, code)
		} else {
			set(ikemens, code)
		}
	}
	plain := map[string]string{"scale": "scale", "pos": "relative", "velocity": "velocity", "accel": "accel"}
	write := func(p *ir.Param, done func()) {
		one := func(kind byte, put func(code string)) {
			f.each(p, fallback, string(kind), func(_ int, code string) { put(code) }, done)
		}
		switch p.Name {
		case "postype":
			n := oneFlag(p, 0)
			either(fmt.Sprintf("x.start_over(%q)", n), fmt.Sprintf("x.postype = %q", n), "")
			done()
		case "space":
			set(fmt.Sprintf("x.space = %q", oneFlag(p, 0)), "")
			done()
		case "facing":
			one('f', func(code string) { either("x.turn_if_right(%s)", "x.relative_facing = %s", code) })
		case "vfacing":
			one('f', func(code string) { either("x.turn_if_upright(%s)", "x.vfacing = %s", code) })
		case "pos", "velocity", "accel", "scale":
			f.each(p, fallback, "fff", func(i int, code string) { set("x."+plain[p.Name]+"."+"xyz"[i:i+1]+" = %s", code) }, done)
		case "random":
			f.each(p, fallback, "fff", func(i int, code string) {
				set("x.relative."+"xyz"[i:i+1]+" += %s", "e.random_part("+code+")")
			}, done)
		case "bindtime":
			one('i', func(code string) { either("x.bind_for(%s)", "x.bind_for(x.from_now(%s))", code) })
		case "removetime", "supermovetime", "pausemovetime":
			at := "x." + map[string]string{"removetime": "remove_time", "supermovetime": "super_move_time", "pausemovetime": "pause_move_time"}[p.Name]
			one('i', func(code string) { either(at+" = %s", at+" = x.from_now(%s)", code) })
		case "supermove":
			one('b', func(code string) { set("x.super_move_time = -1 if %s else 0", code) })
		case "sprpriority":
			one('i', func(code string) { set("x.sprpriority = %s", code) })
		case "ontop":
			one('b', func(code string) { set("x.set_ontop(%s)", code) })
		case "under":
			one('b', func(code string) { set("x.under = x.under or %s", code) })
		case "removeongethit":
			one('b', func(code string) { set("x.remove_on_get_hit = %s", code) })
		case "ignorehitpause":
			one('b', func(code string) { set("x.ignore_hit_pause = %s", code) })
		case "shadow":
			f.each(p, fallback, "iii", func(i int, code string) { set("x.shadow."+"xyz"[i:i+1]+" = %s", code) }, done)
		case "trans":
			alphas := *p
			alphas.Values = p.Values[:2]
			f.each(&alphas, fallback, "ii", func(i int, code string) {
				if !constantIn(p.Values[i].Expr, 0, 255) {
					code = "clampi(" + code + ", 0, 255)"
				}
				set("x.alpha."+"xy"[i:i+1]+" = %s", code)
			}, func() {
				set(fmt.Sprintf("x.trans = %q", oneFlag(p, 2)), "")
				done()
			})
		case "anim":
			panic(refusal("ModifyExplod's anim of an IKEMEN GO character, not ported yet"))
		default:
			panic("ModifyExplod's parameter " + p.Name + " past the refusal")
		}
	}
	body := func() {
		f.w.ind++
		placed = false
		var next func(int)
		next = func(i int) {
			if i == len(params) {
				if placed {
					set("x.place(e)", "")
				}
				return
			}
			placed = placed || params[i].Name == "postype"
			write(params[i], func() { next(i + 1) })
		}
		next(0)
		f.w.ind--
	}
	with := func(id string) {
		switch {
		case len(params) == 0:
			f.w.line("e.explods_with_id(%s)", id)
		case traced:
			f.loops++
			found = fmt.Sprintf("found_%d", f.loops)
			f.w.line("var %s := e.explods_with_id(%s)", found, id)
			f.w.line("if not %s.is_empty():", found)
			body()
		default:
			f.w.line("for x in e.explods_with_id(%s):", id)
			body()
		}
	}
	if p := param(c, "id"); p != nil {
		f.intParam(p.Values[0].Expr, fallback, with)
		return
	}
	with(id)
}

// angle writes angleSet.Run, angleAdd.Run and angleDraw.Run (bytecode.go 10675-10764). How a picture is turned, scaled and blended is read
// by whoever draws it, and by nothing else
func (f *fn) angle(c *ir.Controller, fallback bool) {
	if c.Type == "AngleSet" && param(c, "value") == nil {
		f.w.line("e.angle = 0.0")
		return
	}
	f.params(c, fallback, func(p *ir.Param, done func()) {
		form := "e.angle = %s"
		switch {
		case p.Name == "scale":
			f.list(p, fallback, "ff", []string{"e.angle_draw_scale.x *= %s", "e.angle_draw_scale.y *= %s"}, done)
			return
		case c.Type == "AngleAdd":
			form = "e.angle = Support.f32(e.angle + %s)"
		}
		f.list(p, fallback, "f", []string{form}, done)
	}, func() {
		if c.Type == "AngleDraw" {
			f.w.line("e.angle_draw = true")
		}
	})
}

// envColor writes envColor.Run (bytecode.go 10809-10829)
func (f *fn) envColor(c *ir.Controller, fallback bool) {
	const at = "e.world.env_color."
	f.w.line(at + "begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "value":
			f.colour(p, fallback, at+"value", done)
		case "time":
			f.list(p, fallback, "i", []string{at + "time = %s"}, done)
		case "under":
			f.list(p, fallback, "b", []string{at + "under = %s"}, done)
		}
	}, func() {})
}

// gameMakeAnim writes gameMakeAnim.Run (bytecode.go 7214-7275): one more explod, unless there are too many, its parameters in stored
// order, then its place and its action, a common one unless the character's own is asked for
func (f *fn) gameMakeAnim(c *ir.Controller, fallback bool) {
	f.w.line("if e.game_anim_begin():")
	f.w.ind++
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "pos":
			f.list(p, fallback, "fff", []string{"e.explod.relative.x = %s", "e.explod.relative.y = %s", "e.explod.relative.z = %s"}, done)
		case "random":
			f.list(p, fallback, "fff", []string{"e.explod_random(0, %s)", "e.explod_random(1, %s)", "e.explod_random(2, %s)"}, done)
		case "under":
			f.list(p, fallback, "b", []string{"e.explod.layer = 0 if %s else 1"}, done)
		case "anim":
			f.intParam(p.Values[1].Expr, fallback, func(code string) {
				f.w.line("e.explod.set_anim(%s, %s)", textLit(prefixOf(p)), code)
				done()
			})
		}
	}, func() { f.w.line("e.game_anim_end()") })
	f.w.ind--
}

// pan writes the pan or the abspan of a PlaySnd or a SndPan
func (f *fn) pan(p *ir.Param, fallback bool, done func()) {
	f.list(p, fallback, "f", []string{map[string]string{"pan": "e.snd_pan = %s", "abspan": "e.snd_set_abs_pan(%s)"}[p.Name]}, done)
}

// trans writes a parameter trans of an Explod, an AfterImage or a Trans into at: its two alphas and its kind
func (f *fn) trans(p *ir.Param, fallback bool, at string, done func()) {
	alphas := *p
	alphas.Values = p.Values[:2]
	forms := []string{at + ".alpha.x = clampi(%s, 0, 255)", at + ".alpha.y = clampi(%s, 0, 255)"}
	for i := range forms {
		if constantIn(p.Values[i].Expr, 0, 255) {
			forms[i] = strings.Replace(forms[i], "clampi(%s, 0, 255)", "%s", 1)
		}
	}
	f.list(&alphas, fallback, "ii", forms, func() {
		f.w.line("%s.trans = %q", at, oneFlag(p, 2))
		done()
	})
}

// colour writes a red, a green and a blue, those the parameter has, into the vector at; in one line when all three are constants
func (f *fn) colour(p *ir.Param, fallback bool, at string, done func()) {
	three := *p
	if len(three.Values) > 3 {
		three.Values = three.Values[:3]
	}
	constant := len(three.Values) == 3
	for _, v := range three.Values {
		constant = constant && constantIn(v.Expr, math.MinInt32, math.MaxInt32)
	}
	if constant && !fallback {
		f.w.line("%s = Vector3i(%d, %d, %d)", at, three.Values[0].Expr.Int, three.Values[1].Expr.Int, three.Values[2].Expr.Int)
		done()
		return
	}
	f.list(&three, fallback, "iii", []string{at + ".x = %s", at + ".y = %s", at + ".z = %s"}, done)
}

// palfxParam writes one parameter of a palette effect, name, into fx (palFX.runSub, bytecode.go 5948-6017)
func (f *fn) palfxParam(p *ir.Param, name, fx string, fallback bool, done func()) {
	switch name {
	case "time":
		f.list(p, fallback, "i", []string{fx + ".time = %s"}, done)
	case "color":
		f.list(p, fallback, "f", []string{fx + ".set_color(%s)"}, done)
	case "invertall":
		f.list(p, fallback, "b", []string{fx + ".invertall = %s"}, done)
	case "add", "mul":
		f.colour(p, fallback, fx+"."+name, done)
	case "sinadd":
		f.colour(p, fallback, fx+".sinadd", func() {
			period := *p
			period.Values = p.Values[3:]
			f.list(&period, fallback, "i", []string{fx + ".set_sin_period(%s)"}, done)
		})
	default:
		panic("the palette effect's parameter " + name + " past the refusal")
	}
}

// palfx writes palFX.Run, allPalFX.Run and bgPalFX.Run (bytecode.go 6019-6111): the effect set anew, on the character, on everything or on
// the stage. A helper that shows its maker's effect cannot set it
func (f *fn) palfx(c *ir.Controller, fallback bool) {
	if c.Type == "PalFX" {
		f.w.line("if e.own_palette:")
		f.w.ind++
		defer func() { f.w.ind-- }()
	}
	fx := map[string]string{"PalFX": "e.palfx", "AllPalFX": "e.world.all_palfx", "BGPalFX": "e.world.bg_palfx"}[c.Type]
	f.w.line("%s.%s", fx, map[string]string{"PalFX": "begin(e.st_wgi())", "AllPalFX": "clear()", "BGPalFX": "begin_stage()"}[c.Type])
	f.params(c, fallback, func(p *ir.Param, done func()) { f.palfxParam(p, p.Name, fx, fallback, done) }, func() {})
}

// afterImage writes afterImage.Run (bytecode.go 7385-7413)
func (f *fn) afterImage(c *ir.Controller, fallback bool) {
	const at = "e.after_image."
	f.w.line("e.after_image_begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "afterimage.time":
			f.list(p, fallback, "i", []string{at + "time = %s"}, done)
		case "length", "framegap":
			f.list(p, fallback, "i", []string{at + p.Name + " = %s"}, done)
		case "timegap":
			form := at + "timegap = maxi(1, %s)"
			if constantIn(p.Values[0].Expr, 1, math.MaxInt32) {
				form = at + "timegap = %s"
			}
			f.list(p, fallback, "i", []string{form}, done)
		case "trans":
			f.trans(p, fallback, "e.after_image", done)
		case "palcolor":
			f.list(p, fallback, "i", []string{at + "set_color(%s)"}, done)
		case "palinvertall":
			f.list(p, fallback, "b", []string{at + "pal_invert = %s"}, done)
		case "ignorehitpause":
			f.list(p, fallback, "b", []string{at + "ignore_hit_pause = %s"}, done)
		case "palbright", "palcontrast", "palpostbright", "paladd":
			f.colour(p, fallback, at+"pal_"+p.Name[len("pal"):], done)
		case "palmul":
			f.list(p, fallback, "fff", []string{at + "pal_mul.x = %s", at + "pal_mul.y = %s", at + "pal_mul.z = %s"}, done)
		default:
			panic("AfterImage's parameter " + p.Name + " past the refusal")
		}
	}, func() { f.w.line("e.after_image.setup()") })
}

// envShake writes envShake.Run (bytecode.go 10302-10337)
func (f *fn) envShake(c *ir.Controller, fallback bool) {
	const at = "e.world.env_shake."
	f.w.line(at + "clear()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		kind, form := "f", ""
		switch p.Name {
		case "time":
			kind, form = "i", "time = %s"
		case "ampl":
			kind, form = "i", "set_ampl(%s, e.local_scale)"
		case "freq":
			form = "freq = maxf(0.0, %s)"
		case "phase":
			form = "phase = clampf(%s, -180.0, 180.0)"
		default:
			panic("EnvShake's parameter " + p.Name + " past the refusal")
		}
		f.list(p, fallback, kind, []string{at + form}, done)
	}, func() { f.w.line(at + "start()") })
}

// makeDust writes makeDust.Run (bytecode.go 10916-10967)
func (f *fn) makeDust(c *ir.Controller, fallback bool) {
	f.w.line("e.dust_begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "spacing":
			f.list(p, fallback, "i", []string{"e.dust_every = %s"}, done)
		case "pos":
			f.list(p, fallback, "fff", []string{"e.dust_pos.x = %s", "e.dust_pos.y = %s", "e.dust_pos.z = %s"}, done)
		case "pos2":
			f.w.line("# pos2 makes no dust in IKEMEN GO: the count of ticks has just gone back to 0")
			done()
		}
	}, func() { f.w.line("e.dust_end()") })
}
