//go:build go1.22

package godot

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestProjectileProbe: probe 78 (oracle/probes/p78-projectile.md) on the runtime in the three forms, an IKEMEN GO character and a MUGEN
// one of different localcoords, each as the one that fires (p78, p78x): every projectile kept on every tick, whose it is, what became of
// it, where it is and how long a hit holds it, what it does to the one it hits, and the contact's times as the triggers give them (in the
// variables). p78k: projectiles in the air as a round ends, and none of them in the next.
func TestProjectileProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vgshot", "vgshota.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vgshota", "vgshotb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p78": {"vgshota", "vgshotb"}, "p78x": {"vgshotb", "vgshota"}, "p78k": {"vgshota", "vgshotb"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestProjectileProbesFirst: the two probes that first read a projectile, on the runtime in the three forms: 19 (oracle/probes/
// p19-clean-projectile.md), one that hits, is held by its hit and goes, and 22 (p22-projectile-trade-edge.md), two that take each other
// away and one that leaves the screen.
func TestProjectileProbesFirst(t *testing.T) {
	needGodot(t)
	for run, name := range map[string]string{"p19": "vgproj", "p22": "vgtrade"} {
		t.Run(run, func(t *testing.T) {
			ch, bc, err := compileChild(t, withCommon(t, name, name+".def"))
			if err != nil {
				t.Fatal(err)
			}
			probeScenario(t, run, []string{name, name}, map[string]*pushChar{name: {ch: ch, bc: bc, skip: commonSkip(t, ch)}}, -1)
		})
	}
}

// shotSetProbe runs the fixture vgshotset's state 1000 in one form for two ticks, in a world of its own: its variables set, then what the
// two projectiles of the first tick hold; then every variable another value and as many projectiles as a character may have, and
// the same two again, with how many there are.
const shotSetProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const Projectile = preload("res://vibugen_runtime/core/projectile.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")


func show(world: World) -> void:
	print("N %d" % world.projectiles.size())
	for i in 3:
		var p: Projectile = world.projectiles[i]
		print("S %d id %d anim %d scale %s,%s remove %d time %d hits %d miss %d priority %d sprpriority %d edge %d stage %d height %d,%d shadow %d,%d,%d offset %s,%s,%s velocity %s,%s,%s postype %s damage %d,%d" % [
			i, p.id, p.anim_no, p.scale.x, p.scale.y, int(p.remove), p.remove_time, p.hits, p.miss_time, p.priority, p.sprpriority,
			p.edge_bound, p.stage_bound, p.height_bound.x, p.height_bound.y, p.shadow.x, p.shadow.y, p.shadow.z, p.offset.x, p.offset.y,
			p.offset.z, p.velocity.x, p.velocity.y, p.velocity.z, p.postype, p.hitdef.hitdamage, p.hitdef.guarddamage])


func _initialize() -> void:
	var consts = load("res://chars/vgshotset/constants.gd")
	var states: Dictionary
	if "vm" in OS.get_cmdline_user_args():
		states = CharVM.states_from("res://chars/vgshotset/bytecode.json")
	else:
		states = load("res://chars/vgshotset/states/index.gd").STATES
	var data := CharData.new("vgshotset", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.anims = load("res://chars/vgshotset/data/animations.tres")
	var world := World.new()
	for i in 2: # the second side stands by, disabled: a side with nobody is a KO
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.id = 56 + i
		e.player_no = i
		e.team_side = 1 + i
		e.state_no = 1000
		e.physics = "N"
		e.life = 1000
		e.minus = 3
		e.disabled = i == 1
		world.add_player(e)
	var e: Entity = world.players[0]
	var ints := [21, 3, 1, 44, 5, 6, 7, 8, 900, 1000, -1100, 1200, 13, 14, 15, 160, 17]
	var floats := [1.125, 2.25, 30.5, -40.5, 50.5, 6.5, -7.5, 8.5]
	for i in ints.size():
		e.vars[i + 1] = ints[i]
	for i in floats.size():
		e.fvars[i + 1] = floats[i]
	world.tick()
	show(world)
	for i in ints.size():
		e.vars[i + 1] = 1 - ints[i]
	for i in floats.size():
		e.fvars[i + 1] = floats[i] + 0.25
	while world.projectiles.size() < Entity.PROJECTILE_MAX:
		world.add_projectile(Projectile.new(e))
	world.tick()
	show(world)
	if world.halt_reason != "":
		print("S the world stopped: " + world.halt_reason)
	world.leave(e)
	print("N %d" % world.projectiles.size())
	world.free()
	quit()
`

// TestProjectileParams: every parameter of Projectile the backend writes goes into its own field, in the three forms, as constants and
// out of variables, and none is written, into the last one made, when the character has as many as it may; one with no parameter has the
// first values. What each holds is read from the fixture (tests/synthetic-fixtures/vgshotset), written before the first run; the tick
// itself takes one off projremovetime. Then its owner leaves, and they go with it.
func TestProjectileParams(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgshotset", "vgshotset.def"))
	if err != nil {
		t.Fatal(err)
	}
	all := func(time0, time1 string) string {
		return "S 0 id 7 anim 3 scale 1.5,0.75 remove 0 time " + time0 + " hits 3 miss 4 priority 5 sprpriority 6 edge 710 stage 720 height -310,12 " +
			"shadow 1,2,3 offset 11.0,-22.0,33.0 velocity 1.25,-2.5,0.5 postype Left damage 21,4\n" +
			"S 1 id 21 anim 3 scale 1.125,2.25 remove 1 time " + time1 + " hits 5 miss 6 priority 7 sprpriority 8 edge 900 stage 1000 height -1100,1200 " +
			"shadow 13,14,15 offset 30.5,-40.5,50.5 velocity 6.5,-7.5,8.5 postype Back damage 160,17\n" +
			// Projectile.initFromChar (char.go 2491-2554), at a localcoord of 320
			"S 2 id 0 anim 0 scale 1.0,1.0 remove 1 time -1 hits 1 miss 0 priority 1 sprpriority 3 edge 40 stage 40 height -240,1 " +
			"shadow 0,0,0 offset 0.0,0.0,0.0 velocity 0.0,0.0,0.0 postype P1 damage 0,0"
	}
	want := "N 3\n" + all("39", "43") + "\nN 256\n" + all("38", "42") + "\nN 0"
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		out, err := Emit(ch, "vgshotset", Options{Fallback: form == "fallback"})
		if err != nil {
			t.Fatalf("%s: %v %v", form, err, out.Refusals)
		}
		files := out.Files
		var args []string
		if form == "interpreter" {
			files = map[string][]byte{"chars/vgshotset/constants.gd": out.Files["chars/vgshotset/constants.gd"], "chars/vgshotset/bytecode.json": bc}
			args = []string{"vm"}
		}
		files["probe.gd"] = []byte(shotSetProbe)
		log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", form, code, tail(log, 20))
		}
		var got []string
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "S ") || strings.HasPrefix(l, "N ") {
				got = append(got, l)
			}
		}
		if g := strings.Join(got, "\n"); g != want {
			t.Errorf("%s form:\n%s\nwant\n%s", form, g, want)
		}
	}
}

// storedProbe runs the fixture vgstored's state 1000 in one form for a tick, in a world of its own, and prints what the explods, the HitDef, the target controllers, the sounds
// and the variables hold.
const storedProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const CharVM = preload("res://vibugen_runtime/vm/char_vm.gd")


func _initialize() -> void:
	var consts = load("res://chars/vgstored/constants.gd")
	var states: Dictionary
	if "vm" in OS.get_cmdline_user_args():
		states = CharVM.states_from("res://chars/vgstored/bytecode.json")
	else:
		states = load("res://chars/vgstored/states/index.gd").STATES
	var data := CharData.new("vgstored", states, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	data.anims = load("res://chars/vgstored/data/animations.tres")
	var world := World.new()
	world.common_anims = data.anims
	for i in 3: # the second side stands by, disabled: a side with nobody is a KO; so does the third, the first's partner
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.id = 56 + i
		e.player_no = i
		e.team_side = 1 + (i & 1)
		e.state_no = 1000
		e.physics = "N"
		e.life = 1000 - i
		e.minus = 3
		e.disabled = i != 0
		world.add_player(e)
	var e: Entity = world.players[0]
	e.vars = {2: 2, 3: 0, 4: -7, 5: -3}
	e.fvars = {1: 30.5, 2: -40.5, 3: 50.0}
	e.tg_id = 5
	e.tg_time = 9
	e.counter_hit = true
	world.tick()
	for x in e.explods:
		var at := "%s,%s" % [x.relative.x, x.relative.y]
		if x.anim_no == 0: # by chance: which of the two, and no further than half of what was asked for
			at = "%s,%s" % [x.relative.x + 3.0 != 0.0, x.relative.y - 4.0 != 0.0]
			assert(absf(x.relative.x + 3.0) <= 25.0 and absf(x.relative.y - 4.0) <= 15.0)
		print("S explod %d anim %s%d layer %d at %s" % [x.id, x.anim_ffx, x.anim_no, x.layer, at])
	print("S guard distance %s" % e.hitdef.guard_dist_x[0])
	print("S target %d for %d, a counter %s" % [e.tg_id, e.tg_time, e.counter_hit])
	for s in world.sound_events:
		print("S sound %d,%d volume %d loop %s low %s pan %s %s" % [s.group, s.number, s.volume, s.loop, s.low_priority, s.pan, s.abs_pan])
	print("S var(10) %d fvar(11) %s var(12) %d" % [e.vars.get(10, 0), e.fvars.get(11, 0.0), e.vars.get(12, 0)])
	if world.halt_reason != "":
		print("S the world stopped: " + world.halt_reason)
	world.free()
	quit()
`

// TestStoredParams: what probes 88 and 89's traces do not hold, in the three forms: where GameMakeAnim's explods go, on which layer and
// out of which actions; that AttackDist goes no lower than 0; that a sound keeps nothing of the one before, in its loop, low priority, pan and volume; that
// ForceFeedback's values are worked out; Const720p of a variable, and a partner asked for by a number below 0. What each holds is read from the
// fixture (tests/synthetic-fixtures/vgstored) and IKEMEN GO's source, written before the first run.
func TestStoredParams(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgstored", "vgstored.def"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"S explod 0 anim f1 layer 0 at 8.0,-18.0", "S explod 0 anim s3 layer 1 at 27.5,-36.5", // less the draw offset, 3 and -4
		"S explod 0 anim f0 layer 1 at false,true", "S explod 0 anim f0 layer 1 at true,false",
		"S guard distance 0.0", "S target -1 for 1, a counter false",
		"S sound 1,0 volume 40 loop true low true pan 6.0 false", "S sound 1,1 volume 88 loop false low false pan 0.0 false",
		"S sound 1,2 volume 100 loop true low false pan 0.0 false", // a MUGEN character's loop is never quieter, nor louder
		"S sound 1,3 volume 100 loop false low false pan 0.0 true", // a SuperPause's is given no place (run: probe 90)
		"S var(10) 7 fvar(11) 1.0 var(12) 998"}, "\n")              // 2 * 640 / 1280; the partner is the third
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		out, err := Emit(ch, "vgstored", Options{Fallback: form == "fallback"})
		if err != nil {
			t.Fatalf("%s: %v %v", form, err, out.Refusals)
		}
		files := out.Files
		var args []string
		if form == "interpreter" {
			files = map[string][]byte{"chars/vgstored/constants.gd": out.Files["chars/vgstored/constants.gd"], "chars/vgstored/bytecode.json": bc}
			args = []string{"vm"}
		}
		files["probe.gd"] = []byte(storedProbe)
		log, code := runGodot(t, project(t, files), "probe.gd", 120*time.Second, args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", form, code, tail(log, 20))
		}
		var got []string
		for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
			if strings.HasPrefix(l, "S ") {
				got = append(got, l)
			}
		}
		if s := strings.Join(got, "\n"); s != want {
			t.Errorf("%s: got\n%s\nwant\n%s", form, s, want)
		}
	}
}
