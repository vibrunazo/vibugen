//go:build go1.22

package godot

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// placedByProbe runs each state of the fixture vgplace for one tick, in surroundings that write down who is named (VibugenEnvironment.placed_by), and that he
// sets a y that is nobody's (places_itself), and, asked to, put him on that one's ground. Where he is is read right after his own turn, before anyone is pushed.
const placedByProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")


class Grounds extends "res://vibugen_runtime/core/fight_environment.gd":
	var follows := false
	var named := []
	var at := ""

	func placed_by(e, other) -> float:
		named.append("%d by %d" % [e.id, other.id])
		if not follows:
			return super(e, other)
		e.ground_y = other.ground_y
		return other.ground_y

	func places_itself(e) -> void:
		named.append("%d itself" % e.id)

	func moved(e) -> void:
		if e.id == 56:
			at = "%s,%s" % [e.pos.x, e.pos.y]


func _initialize() -> void:
	var consts = load("res://chars/vgplace/constants.gd")
	var states: Dictionary
	if "vm" in OS.get_cmdline_user_args():
		states = CharVM.states_from("res://chars/vgplace/bytecode.json")
	else:
		states = load("res://chars/vgplace/states/index.gd").STATES
	var data := CharData.new("vgplace", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.anims = load("res://chars/vgplace/data/animations.tres")
	for follows: bool in [true, false]:
		for one: Array in [[1001, 0], [1002, 0], [1003, 0], [1004, 0], [1005, 0], [1006, 0], [1007, 0], [1008, 0], [1009, 0], [1010, 0], [1011, 0], [1012, 0], [1012, 1], [1013, 0], [1014, 0],
				[1015, 0], [1016, 0], [1001, 16]]: # the last with his own ground 16 lower, in a fight alone
			var lower: int = one[1] if one[0] == 1001 else 0
			if follows and lower != 0:
				continue
			var world := World.new()
			var around := Grounds.new()
			around.follows = follows
			world.environment = around
			for i in 3: # he, and two others against him
				var e := Entity.new()
				e.char_data = data
				e.state_owner = data
				e.constants = data.constants
				e.id = 56 + i
				e.player_no = [0, 1, 3][i]
				e.team_side = 1 if i == 0 else 2
				e.state_no = one[0] if i == 0 else 1000
				e.physics = "N"
				e.life = 1000
				e.minus = 3
				world.add_player(e)
				e.ground_y = [float(lower), -64.0, 32.0][i]
				e.pos = [Vector3(7, -3, 0), Vector3(40, -100.5, 0), Vector3(90, -20, 0)][i]
			var he: Entity = world.players[0]
			he.targets = [57]
			world.players[1].move_type = "H" # or he lets it go before his turn
			he.vars[0] = 57
			he.vars[1] = 56
			he.vars[2] = one[1]
			world.tick()
			print("P %s %d %d: %s; at %s%s" % ["level" if follows else "fight", one[0], one[1], around.named, around.at,
				" STOP " + world.halt_reason if world.halt_reason != "" else ""])
			world.free()
	quit()
`

// TestPlacedBy: a PosSet whose x reads another's Pos x and whose y reads another's Pos y names that one to the surroundings before he moves, in the
// three forms, however the offset is written; no other does, and any other y says that it is his own. Where he then is follows from the surroundings' answer alone: from the other's
// ground, or from his own in a fight, which is posSet.Run's place (bytecode.go 5786-5816). What each case gives is worked out in
// spikes/platformer/README.md, "A place taken from another's", written before this ran.
func TestPlacedBy(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgplace", "vgplace.def"))
	if err != nil {
		t.Fatal(err)
	}
	const first, second, nobody, itself = `["56 by 57"]`, `["56 by 58"]`, `[]`, `["56 itself"]`
	var want []string
	for _, w := range []struct{ state, named, level, fight string }{
		{"1001 0", first, "40.0,-100.5", "40.0,-36.5"},
		{"1002 0", first, "45.0,-150.5", "45.0,-86.5"},
		{"1003 0", first, "56.0,-84.5", "56.0,-20.5"},
		{"1004 0", first, "40.0,-120.0", "40.0,-56.0"},
		{"1005 0", first, "40.0,-100.5", "40.0,-36.5"},
		{"1006 0", itself, "7.0,-36.5", "7.0,-36.5"},
		{"1007 0", nobody, "40.0,-3.0", "40.0,-3.0"},
		{"1008 0", itself, "0.0,0.0", "0.0,0.0"},
		{"1009 0", itself, "7.0,-3.0", "7.0,-3.0"},
		{"1010 0", second, "90.0,-56.5", "90.0,-88.5"},
		{"1011 0", second, "40.0,-56.5", "40.0,-88.5"},
		{"1012 0", itself, "40.0,5.0", "40.0,5.0"},
		{"1012 1", first, "40.0,-100.5", "40.0,-36.5"},
		{"1013 0", itself, "0.0,-36.5", "0.0,-36.5"},
		{"1014 0", itself, "7.0,-36.5", "7.0,-36.5"},
		{"1015 0", first, "40.0,-103.5", "40.0,-39.5"},
		{"1016 0", `["56 by 58", "56 itself"]`, "40.0,37.0", "40.0,5.0"},
	} {
		want = append(want, "P level "+w.state+": "+w.named+"; at "+w.level, "P fight "+w.state+": "+w.named+"; at "+w.fight)
	}
	want = append(want, "P fight 1001 16: "+first+"; at 40.0,-20.5")
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		out, err := Emit(ch, "vgplace", Options{Fallback: form == "fallback"})
		if err != nil {
			t.Fatalf("%s: %v %v", form, err, out.Refusals)
		}
		files := out.Files
		var args []string
		if form == "interpreter" {
			files = map[string][]byte{"chars/vgplace/constants.gd": out.Files["chars/vgplace/constants.gd"], "chars/vgplace/bytecode.json": bc}
			args = []string{"vm"}
		}
		files["probe.gd"] = []byte(placedByProbe)
		log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", form, code, tail(log, 20))
		}
		got := map[string]bool{}
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "P ") {
				got[l] = true
			}
		}
		for _, w := range want {
			if !got[w] {
				t.Errorf("%s form: no %q", form, w)
			}
		}
		if len(got) != len(want) || t.Failed() {
			t.Errorf("%s form: %d lines, want %d:\n%s", form, len(got), len(want), tail(log, 30))
		}
	}
}
