//go:build go1.22

package godot

import (
	"strconv"
	"strings"

	"vibugen/compiler/ir"
)

// helperParams are Helper's parameters the backend writes. A helper's name is a text nobody reads. Not written: remappal; the rest are
// IKEMEN GO's own, refused by the scope check.
var helperParams = map[string]bool{"helpertype": true, "name": true, "postype": true, "ownpal": true, "stateno": true, "keyctrl": true,
	"id": true, "pos": true, "facing": true, "pausemovetime": true, "supermovetime": true, "size_xscale": true, "size_yscale": true,
	"size_ground_back": true, "size_ground_front": true, "size_air_back": true, "size_air_front": true, "size_height": true,
	"size_proj_doscale": true, "size_head_pos": true, "size_mid_pos": true, "size_shadowoffset": true}

// helperRefusal is why the backend cannot write one of Helper's accepted parameters as given, or ""
func helperRefusal(p *ir.Param) string {
	switch p.Name {
	case "helpertype":
		if x := p.Values[0].Expr; x == nil || x.Kind != "Int" || x.Int != 1 {
			return "helpertype other than normal"
		}
	case "postype":
		if n := oneFlag(p, 0); !posTypes[n] || n == "None" {
			return "postype " + strconv.Quote(n)
		}
	}
	return ""
}

// helper writes helper.Run (bytecode.go 5612-5745): one more helper, unless there are too many, its parameters in stored order, then its
// place and its first state.
func (f *fn) helper(c *ir.Controller, fallback bool) {
	const at, made = "e.helper.", "e.helper.entity."
	f.w.line("if e.helper_begin():")
	f.w.ind++
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "helpertype", "name":
			done()
		case "postype":
			f.w.line(at+"postype = %q", oneFlag(p, 0))
			done()
		case "ownpal":
			f.list(p, fallback, "b", []string{made + "own_palette = %s"}, done)
		case "stateno":
			f.list(p, fallback, "i", []string{at + "state_no = %s"}, done)
		case "facing":
			f.list(p, fallback, "i", []string{at + "facing = %s"}, done)
		case "id":
			f.list(p, fallback, "i", []string{made + "helper_id = %s"}, done)
		case "pausemovetime":
			f.list(p, fallback, "i", []string{made + "pause_move_time = %s"}, done)
		case "supermovetime":
			f.list(p, fallback, "i", []string{made + "super_move_time = %s"}, done)
		case "pos":
			f.list(p, fallback, "fff", []string{at + "pos.x = %s", at + "pos.y = %s", at + "pos.z = %s"}, done)
		case "keyctrl":
			key := at + "key_control(%s)"
			f.list(p, fallback, "iii", []string{key, key, key}, done)
		case "size_head_pos", "size_mid_pos":
			name := sizeName(p.Name)
			f.list(p, fallback, "ff", []string{at + `size("` + name + `.x", %s)`, at + `size("` + name + `.y", %s)`}, done)
		case "size_proj_doscale":
			f.list(p, fallback, "i", []string{at + `size("size.proj.doscale", %s)`}, done)
		default:
			f.list(p, fallback, "f", []string{at + `size("` + sizeName(p.Name) + `", %s)`}, done)
		}
	}, func() { f.w.line("e.helper_end()") })
	f.w.ind--
}

// sizeName is const()'s name for a size, from the parameter's
func sizeName(param string) string { return strings.ReplaceAll(param, "_", ".") }

// bindTo writes bindToParent.Run and bindToRoot.Run (bytecode.go 11429-11518)
func (f *fn) bindTo(c *ir.Controller, fallback bool) {
	f.w.line("e.tg_begin()")
	f.params(c, fallback, func(p *ir.Param, done func()) {
		switch p.Name {
		case "time":
			f.list(p, fallback, "i", []string{"e.tg_time = %s"}, done)
		case "facing":
			f.list(p, fallback, "i", []string{"e.set_bind_facing(%s)"}, done)
		case "pos":
			f.list(p, fallback, "fff", []string{"e.tg_pos.x = %s", "e.tg_pos.y = %s", "e.tg_pos.z = %s"}, done)
		}
	}, func() {
		f.w.line("e.%s()", map[string]string{"BindToParent": "bind_to_parent", "BindToRoot": "bind_to_root"}[c.Type])
	})
}

// notKept writes DisplayToClipboard, AppendToClipboard, ClearClipboard and ForceFeedback: a debug text and a gamepad's shake, neither of which
// vibugen keeps (docs/vibugen-vs-ikemen.md). What working out one of its values changes is changed all the same.
func (f *fn) notKept(c *ir.Controller, fallback bool) {
	var left []*ir.Node
	for _, p := range c.Params {
		for _, v := range p.Values {
			if leavesTrace(v.Expr) {
				left = append(left, v.Expr)
			}
		}
	}
	if len(left) == 0 {
		f.w.line("pass")
		return
	}
	var next func(int)
	next = func(i int) {
		if i == len(left) {
			return
		}
		f.value(left[i], fallback, func(v val, fb string) {
			f.release(v)
			next(i + 1)
		})
	}
	next(0)
}
