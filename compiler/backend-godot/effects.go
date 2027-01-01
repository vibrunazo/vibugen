//go:build go1.22

package godot

import (
	"math"
	"strconv"
	"strings"

	"vibugen/compiler/ir"
)

// The controllers of the effects: Explod, RemoveExplod, MakeDust, FallEnvShake, PalFX, AllPalFX, BGPalFX, AfterImage, AfterImageTime and
// EnvShake.

// explodParams are Explod's parameters the backend writes. angle, yangle, xangle, bindid, space, remappal and the palfx.
// and afterimage. families are in MUGEN 1.1's documentation or IKEMEN GO's alone, and no known character writes them.
var explodParams = map[string]bool{"id": true, "postype": true, "facing": true, "vfacing": true, "pos": true, "random": true,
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
	case "Explod postype":
		if n := oneFlag(p, 0); !posTypes[n] {
			return "Explod's postype " + strconv.Quote(n)
		}
	case "Explod trans", "AfterImage trans":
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
		case "postype":
			f.w.line("e.explod.postype = %q", oneFlag(p, 0))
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

// trans writes a parameter trans of an Explod or an AfterImage into at: its two alphas and its kind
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
