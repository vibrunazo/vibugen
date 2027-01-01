//go:build go1.22

package godot

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/ir"
)

// nearestProbe runs vgnear's state 1100 (probe 76) as the oracle did: P1 against a simul team of two, at the ids, places and
// facings of the trace, from the clock's first tick on; then P1's var(10) to var(19) and var(30) to var(39).
const nearestProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")


func _initialize() -> void:
	var consts = load("res://chars/vgnear/constants.gd")
	var states: Dictionary
	if "vm" in OS.get_cmdline_user_args():
		states = CharVM.states_from("res://chars/vgnear/bytecode.json")
	else:
		states = load("res://chars/vgnear/states/index.gd").STATES
	var data := CharData.new("vgnear", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.name_low = "vgnear"
	var world := World.new()
	world.team_mode[1] = 1 # simul
	world.num_simul[1] = 2
	for p in [[56, 0, 1, 0.0, 1.0], [57, 1, 2, -60.0, 1.0], [58, 3, 2, 70.0, -1.0]]:
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.id = p[0]
		e.player_no = p[1]
		e.team_side = p[2]
		e.pos.x = p[3]
		e.facing = p[4]
		e.state_no = 1100
		e.physics = "N"
		e.life = 1000
		e.life_max = 1000
		e.local_scale = 1.0
		e.minus = 3
		world.add_player(e)
	for t in 110:
		world.tick()
		if world.halt_reason != "":
			print("STOP %d %s" % [t, world.halt_reason])
			break
	var line := "N"
	for i in 10:
		line += " %d,%d" % [world.players[0].vars.get(10 + i, 0), world.players[0].vars.get(30 + i, 0)]
	print(line)
	world.free()
	quit()
`

// TestNearestProbe holds the three forms to what IKEMEN GO gave in probe 76, one player against two: a read of P2 that
// decides nothing still settles which enemy a read after a turn gives. The two lists are oracle/probes/p76-check.py's.
func TestNearestProbe(t *testing.T) {
	needGodot(t)
	check, err := os.ReadFile(filepath.Join("..", "..", "oracle", "probes", "p76-check.py"))
	if err != nil {
		t.Fatal(err)
	}
	list := func(name string) []string {
		m := regexp.MustCompile(`(?m)^` + name + ` = \[(.*)\]`).FindSubmatch(check)
		if m == nil {
			t.Fatalf("p76-check.py has no %s", name)
		}
		return strings.Split(string(m[1]), ", ")
	}
	read, thrown := list("READ"), list("THROWN")
	want := []string{"N"}
	for i := range read {
		want = append(want, read[i]+","+thrown[i])
	}
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgnear", "vgnear.def"))
	if err != nil {
		t.Fatal(err)
	}
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		if got := nearestRun(t, ch, bc, form); !slices.Equal(got, want) {
			t.Errorf("%s: %v, not IKEMEN GO's %v", form, got, want)
			continue
		}
		t.Log(fmt.Sprintf("%s: %d values as IKEMEN GO's", form, 2*len(read)))
	}
}

// nearestRun gives nearestProbe's line for a character's state 1100, in one of the three forms.
func nearestRun(t *testing.T, ch *ir.Character, bc []byte, form string) []string {
	t.Helper()
	out, err := Emit(ch, "vgnear", Options{Fallback: form == "fallback"})
	if err != nil {
		t.Fatalf("%s: %v %v", form, err, out.Refusals)
	}
	if form == "plain" && out.Fallback != 0 {
		t.Errorf("%d controllers are in the fallback form: each must be checked in the plain one", out.Fallback)
	}
	files := out.Files
	var args []string
	if form == "interpreter" {
		files = map[string][]byte{"chars/vgnear/constants.gd": out.Files["chars/vgnear/constants.gd"],
			"chars/vgnear/bytecode.json": bc}
		args = []string{"vm"}
	}
	files["probe.gd"] = []byte(nearestProbe)
	log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
	if code == 0 {
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "N ") {
				return strings.Fields(l)
			}
		}
	}
	t.Errorf("%s: exit %d\n%s", form, code, tail(log, 12))
	return nil
}

// movedState moves P1 in one parameter and reads P2 in a later one, when its trigger has found P2 already: a move can
// change who P2 is, so what the trigger found is not what the parameter finds.
const movedState = `[Statedef 1100]
type = S
physics = N

[State 1100, the enemy in front has less life]
type = LifeSet
trigger1 = Time = 0 && ID = 58
value = 900

[State 1100, P2 before the move]
type = VarSet
trigger1 = Time = 1
var(10) = P2Life

[State 1100, moves by x, then reads P2 for y]
type = PosAdd
trigger1 = Time = 1 && P2Life > 0
x = -40
y = P2Life

[State 1100, P2 as y found it]
type = VarSet
trigger1 = Time = 1
var(11) = floor(Pos Y)
`

// TestSearchAfterMove holds the plain form and the interpreter to the fallback form on movedState. That the parameters take
// effect one after the other is read in IKEMEN GO's source (posAdd.Run, bytecode.go), not run there.
func TestSearchAfterMove(t *testing.T) {
	needGodot(t)
	ch, bc := compileText(t, movedState)
	want := nearestRun(t, ch, bc, "fallback")
	if len(want) < 3 || want[1] == want[2] || want[1] == "0,0" || want[2] == "0,0" {
		t.Fatalf("P2 before the move and after it: %v, not two enemies", want)
	}
	t.Logf("P2 before the move %s, after it %s", want[1], want[2])
	for _, form := range []string{"plain", "interpreter"} {
		if got := nearestRun(t, ch, bc, form); !slices.Equal(got, want) {
			t.Errorf("%s: %v, not the fallback form's %v", form, got, want)
		}
	}
}

// TestQuietReads: every trigger and redirect the backend writes is either in quietReads or one of those named here, which
// change something when read; so a trigger ported later is never skipped until someone has looked.
func TestQuietReads(t *testing.T) {
	names := map[string]bool{"mugenversion": true, "TeamMode": true, "Name": true, "AuthorName": true, "Command": true, "HitDefAttr": true,
		"Random": true, "p2": true, "helper": true, "target": true, "parent": true, "root": true}
	add := func(key string) { names[strings.SplitN(key, " ", 2)[0]] = true }
	for k := range trigs {
		add(k)
	}
	for k := range flagTrigs {
		add(k)
	}
	for k := range distTrigs {
		add(k)
	}
	for k := range nameTrigs {
		add(k)
	}
	for k := range screenConsts {
		add(k)
	}
	for k := range ocTrigs {
		add(k)
	}
	for k := range argTrigs {
		add(k)
	}
	for k := range mathFns {
		add(k)
	}
	for k := range redirectNames {
		add(k)
	}
	var changing []string
	for n := range names {
		if !quietReads[n] {
			changing = append(changing, n)
		}
	}
	slices.Sort(changing)
	if !slices.Equal(changing, changingReads) {
		t.Errorf("not in quietReads: %v, not %v", changing, changingReads)
	}
	for n := range quietReads {
		if !names[n] {
			t.Errorf("quietReads names %s, which the backend does not write", n)
		}
	}
}
