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
		var got []string
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "N ") {
				got = strings.Fields(l)
			}
		}
		if code != 0 || !slices.Equal(got, want) {
			t.Errorf("%s: exit %d, %v, not IKEMEN GO's %v\n%s", form, code, got, want, tail(log, 12))
			continue
		}
		t.Log(fmt.Sprintf("%s: %d values as IKEMEN GO's", form, 2*len(read)))
	}
}

// TestQuietReads: every trigger and redirect the backend writes is either in quietReads or one of those named here, which
// change something when read; so a trigger ported later is never skipped until someone has looked.
func TestQuietReads(t *testing.T) {
	names := map[string]bool{"mugenversion": true, "Const240p": true, "AuthorName": true, "Command": true, "HitDefAttr": true,
		"Random": true, "P2Name": true, "p2": true, "helper": true, "target": true}
	add := func(key string) { names[strings.SplitN(key, " ", 2)[0]] = true }
	for k := range trigs {
		add(k)
	}
	for k := range flagTrigs {
		add(k)
	}
	for k := range p2Trigs {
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
