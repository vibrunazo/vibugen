//go:build go1.22

package godot

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// logicProbe ticks the fixture vglogic's state 1000 in one form: a player in a world of its own, its inputs set each
// tick by a seeded generator (zeros, -0.0 and unset variables among them) and its outputs cleared, then one tick, then
// every output and store printed: "T <tick> var(7) var(9) var(10) var(15) var(16) var(20) .. var(28) <fvar(4)'s bits>".
const logicProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")

var seed := 20261211


func pick(values: Array):
	seed = (seed * 1103515245 + 12345) & 0x7fffffff
	return values[(seed >> 8) % values.size()]


func _initialize() -> void:
	var vm := "vm" in OS.get_cmdline_user_args()
	var consts = load("res://chars/vglogic/constants.gd")
	var states: Dictionary
	if vm:
		states = CharVM.states_from("res://chars/vglogic/bytecode.json")
	else:
		states = load("res://chars/vglogic/states/index.gd").STATES
	var data := CharData.new("vglogic", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	if vm:
		data.pool = CharVM.pool_from("res://chars/vglogic/bytecode.json")
	var world := World.new()
	var e := Entity.new()
	e.char_data = data
	e.state_owner = data
	e.constants = data.constants
	e.id = 56
	e.team_side = 1
	e.state_no = 1000
	e.physics = "N"
	e.life = 1000
	e.local_scale = Support.f32(320.0 / data.localcoord.x)
	e.minus = 3
	world.add_player(e) # a new world is a round under way: round state 2
	# a second side, disabled, as a stand-in: a side with no player is a KO in IKEMEN GO (roundEndDecision), which
	# stops the run, and a disabled player takes no turn but stays alive
	var p2 := Entity.new()
	p2.char_data = data
	p2.state_owner = data
	p2.constants = data.constants
	p2.id = 57
	p2.player_no = 1
	p2.team_side = 2
	p2.life = 1000
	p2.local_scale = e.local_scale
	p2.disabled = true
	world.add_player(p2)
	var ints := [0, 0, 1, -1, 2, 3, 7, "unset"]
	var floats := [0.0, -0.0, 1.5, -1.0, 2.0, "unset"]
	for t in 400:
		for i in [1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 17, 18, 19]:
			var v = pick(ints)
			if v is String:
				e.vars.erase(i)
			else:
				e.vars[i] = v
		for i in [1, 2, 3, 5]:
			var v = pick(floats)
			if v is String:
				e.fvars.erase(i)
			else:
				e.fvars[i] = v
		for i in [9, 10, 15, 16, 20, 21, 22, 23, 24, 25, 26, 27, 28]:
			e.vars[i] = 0
		var v7: int = e.vars.get(7, 0)
		e.fvars[4] = 0.0
		world.tick()
		if world.halt_reason != "":
			print("STOP %d %s" % [t, world.halt_reason])
			break
		var line := "T %d %d" % [t, e.vars.get(7, 0) - v7]
		for i in [9, 10, 15, 16, 20, 21, 22, 23, 24, 25, 26, 27, 28]:
			line += " %d" % e.vars.get(i, 0)
		print(line + " " + PackedFloat32Array([e.fvars.get(4, 0.0)]).to_byte_array().hex_encode())
	world.free()
	quit()
`

// TestLogicForms: the early stops of a folded trigger at the level of the controller, which the four-way check, run
// on expressions alone, never reaches: whether each controller of vglogic's state 1000 fires, and whether the store on
// its right side runs, tick by tick, in the plain form, the fallback form and the interpreter, which must agree. The
// interpreter runs IKEMEN GO's own bytes and is held to IKEMEN GO's interpreter by the four-way check; the fallback
// form shares no code with the plain one's paths. Written down before the first run: the three agree on all 400
// ticks, and every output fires on some ticks and not on others, every store runs on some and not on others.
func TestLogicForms(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vglogic", "vglogic.def"))
	if err != nil {
		t.Fatal(err)
	}
	runs := map[string][]string{}
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		out, err := Emit(ch, "vglogic", Options{Fallback: form == "fallback"})
		if err != nil {
			t.Fatalf("%s: %v %v", form, err, out.Refusals)
		}
		if form == "plain" && (out.Plain != 12 || out.Fallback != 0) {
			t.Errorf("plain: %d controllers in the plain form, %d in the fallback form, not 12 and 0", out.Plain, out.Fallback)
		}
		files := out.Files
		var args []string
		if form == "interpreter" {
			files = map[string][]byte{"chars/vglogic/constants.gd": out.Files["chars/vglogic/constants.gd"],
				"chars/vglogic/bytecode.json": bc}
			args = []string{"vm"}
		}
		files["probe.gd"] = []byte(logicProbe)
		log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", form, code, tail(log, 20))
		}
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "T ") || strings.HasPrefix(l, "STOP ") {
				runs[form] = append(runs[form], l)
			}
		}
		if len(runs[form]) != 400 {
			t.Fatalf("%s: %d ticks, not 400\n%s", form, len(runs[form]), tail(log, 20))
		}
	}
	for _, form := range []string{"fallback", "interpreter"} {
		n := 0
		for i, l := range runs[form] {
			if l != runs["plain"][i] {
				if n < 5 {
					t.Errorf("tick %d: plain %q, %s %q", i, runs["plain"][i], form, l)
				}
				n++
			}
		}
		t.Logf("%s: %d of %d ticks differ from the plain form", form, n, len(runs[form]))
	}
	// each field (var(7)'s step, the stores, the outputs, fvar(4)) must take more than one value over the run
	names := []string{"var(7)+", "var(9)", "var(10)", "var(15)", "var(16)", "var(20)", "var(21)", "var(22)", "var(23)",
		"var(24)", "var(25)", "var(26)", "var(27)", "var(28)", "fvar(4)"}
	seen := make([]map[string]bool, len(names))
	for _, l := range runs["plain"] {
		f := strings.Fields(l)[2:]
		for i := range names {
			if seen[i] == nil {
				seen[i] = map[string]bool{}
			}
			seen[i][f[i]] = true
		}
	}
	var one []string
	for i, n := range names {
		if len(seen[i]) < 2 {
			one = append(one, n)
		}
	}
	if len(one) > 0 {
		t.Errorf("the same on every tick, so the run cannot tell the forms apart there: %s", strings.Join(one, ", "))
	}
	t.Log(fmt.Sprintf("%d ticks; every field takes two values or more", len(runs["plain"])))
}
