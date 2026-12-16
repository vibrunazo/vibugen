//go:build go1.22

package godot

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// flagsProbe ticks the fixture vgflags's state 1000 in one form: before each tick, var(1) names the flag or flags
// state 1000 asserts that tick (the list in the fixture's cns), and after it the world's six global flags are printed:
// "T <tick> <var(1)> <intro><timerfreeze><nobardisplay><nobg><nofg><nomusic>", each 1 or 0.
const flagsProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")
const Support = preload("res://vibugen_runtime/core/support.gd")


func _initialize() -> void:
	var vm := "vm" in OS.get_cmdline_user_args()
	var consts = load("res://chars/vgflags/constants.gd")
	var states: Dictionary
	if vm:
		states = CharVM.states_from("res://chars/vgflags/bytecode.json")
	else:
		states = load("res://chars/vgflags/states/index.gd").STATES
	var data := CharData.new("vgflags", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	if vm:
		data.pool = CharVM.pool_from("res://chars/vgflags/bytecode.json")
	var world := World.new() # a round under way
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
	world.add_player(e)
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
	var t := 0
	for v in [%s]:
		e.vars[1] = v
		world.tick()
		if world.halt_reason != "":
			print("STOP %%d %%s" %% [t, world.halt_reason])
			break
		var bits := ""
		for f in [world.assert_intro, world.assert_timer_freeze, world.assert_no_bar_display, world.assert_no_bg,
				world.assert_no_fg, world.assert_no_music]:
			bits += "1" if f else "0"
		print("T %%d %%d %%s" %% [t, v, bits])
		t += 1
	world.free()
	quit()
`

// TestGlobalFlags: each of AssertSpecial's global flags the runtime ports is set on the world on a tick its
// controller asserts it, and clear on the tick after, in the plain form, the fallback form and the interpreter, one
// flag at a time and three in one controller. Nothing in vibugen reads the drawing's four, and the trace cannot see
// any global flag, so this is the check that reads them (docs/vibugen-vs-ikemen.md). Written down before the first
// run: on a tick of var(1) k, the flags k names and no other; on a tick of 0, none.
func TestGlobalFlags(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgflags", "vgflags.def"))
	if err != nil {
		t.Fatal(err)
	}
	seq := []int{0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0, 6, 0, 7, 0, 8, 0, 1, 1, 2, 3, 0}
	names := map[int]string{0: "000000", 1: "100000", 2: "010000", 3: "001000", 4: "000100", 5: "000010",
		6: "000001", 7: "100101", 8: "011010"}
	var want []string
	var list []string
	for i, v := range seq {
		want = append(want, fmt.Sprintf("T %d %d %s", i, v, names[v]))
		list = append(list, fmt.Sprint(v))
	}
	probe := fmt.Sprintf(flagsProbe, strings.Join(list, ", "))
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		out, err := Emit(ch, "vgflags", Options{Fallback: form == "fallback"})
		if err != nil {
			t.Fatalf("%s: %v %v", form, err, out.Refusals)
		}
		files := out.Files
		var args []string
		if form == "interpreter" {
			files = map[string][]byte{"chars/vgflags/constants.gd": out.Files["chars/vgflags/constants.gd"],
				"chars/vgflags/bytecode.json": bc}
			args = []string{"vm"}
		}
		files["probe.gd"] = []byte(probe)
		log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", form, code, tail(log, 20))
		}
		var got []string
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "T ") || strings.HasPrefix(l, "STOP ") {
				got = append(got, l)
			}
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n got %v\nwant %v", form, got, want)
		}
	}
}
