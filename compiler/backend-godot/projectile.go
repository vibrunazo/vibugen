//go:build go1.22

package godot

import (
	"maps"
	"math"
	"strconv"

	"vibugen/compiler/ir"
)

// projParams are Projectile's parameters the backend writes: its own, and every one of HitDef's, which its Run hands on to its own
// HitDef. Not ported yet: projhitanim, projremanim, projcancelanim, accel, velmul, remvelocity, supermovetime, pausemovetime, ownpal,
// remappal and the afterimage. family
var projParams = func() map[string]bool {
	params := maps.Clone(hitDefParams)
	for _, name := range []string{"projid", "projanim", "postype", "offset", "velocity", "projscale", "projremove", "projremovetime",
		"projhits", "projmisstime", "projpriority", "projsprpriority", "projedgebound", "projstagebound", "projheightbound", "projshadow"} {
		params[name] = true
	}
	return params
}()

// projectile writes projectile.Run (bytecode.go 8098-8421): one more projectile, unless there are too many, its parameters in stored
// order, then its HitDef's defaults, its place and its action. projshadow is kept for whoever draws; nothing does yet.
func (f *fn) projectile(c *ir.Controller, fallback bool) {
	const at = "e.projectile."
	ints := map[string][]string{"projid": {"id"}, "projremovetime": {"remove_time"}, "projhits": {"hits"}, "projmisstime": {"miss_time"},
		"projpriority": {"priority"}, "projsprpriority": {"sprpriority"}, "projedgebound": {"edge_bound"}, "projstagebound": {"stage_bound"},
		"projheightbound": {"height_bound.x", "height_bound.y"}, "projshadow": {"shadow.x", "shadow.y", "shadow.z"}}
	floats := map[string][]string{"velocity": {"velocity.x", "velocity.y", "velocity.z"}, "offset": {"offset.x", "offset.y", "offset.z"},
		"projscale": {"scale.x", "scale.y"}}
	list := func(p *ir.Param, kinds string, fields []string, done func()) {
		var forms []string
		for _, field := range fields {
			forms = append(forms, at+field+" = %s")
		}
		f.list(p, fallback, kinds, forms, done)
	}
	f.w.line("if e.proj_begin():")
	f.w.ind++
	f.params(c, fallback, func(p *ir.Param, done func()) {
		if fields, ok := ints[p.Name]; ok {
			list(p, "iii", fields, done)
			return
		}
		if fields, ok := floats[p.Name]; ok {
			list(p, "fff", fields, done)
			return
		}
		switch p.Name {
		case "projremove":
			list(p, "b", []string{"remove"}, done)
		case "postype":
			f.w.line(at+"postype = %q", oneFlag(p, 0))
			done()
		case "projanim":
			f.intParam(p.Values[1].Expr, fallback, func(code string) {
				f.w.line(at+"set_anim(%s, %s)", textLit(prefixOf(p)), code)
				done()
			})
		default:
			f.hitDefParam(p, at+"hitdef.", "e.hd_palfx(e.projectile.hitdef)", fallback, done)
		}
	}, func() { f.w.line("e.proj_end()") })
	f.w.ind--
}

// projRefusal is why the backend cannot write one of Projectile's accepted parameters as given, or ""
func projRefusal(p *ir.Param) string {
	if p.Name == "postype" {
		if n := oneFlag(p, 0); !posTypes[n] {
			return "postype " + strconv.Quote(n)
		}
	}
	if p.Name == "affectteam" && constantIn(p.Values[0].Expr, -1, 1) { // B and F too: World.hit_detection_projectile takes them
		return ""
	}
	if p.Name == "projedgebound" || p.Name == "projstagebound" || p.Name == "projheightbound" {
		for _, v := range p.Values { // IKEMEN GO takes a bound through a float32
			if v.Expr != nil && v.Expr.Kind == "Int" && math.Abs(float64(v.Expr.Int)) > 1<<24 {
				return p.Name + " beyond 16777216"
			}
		}
	}
	return hitDefRefusal(p)
}
