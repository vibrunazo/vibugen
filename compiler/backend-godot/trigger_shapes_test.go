//go:build go1.22

package godot

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"vibugen/compiler/ir"
)

// shapesProbe runs every expression of the two files on eight set-ups of three players, and compares what each run
// gives, stores, draws and leaves in the enemy lists.
const shapesProbe = `extends SceneTree

const World = preload("res://vibugen_runtime/core/world.gd")
const Entity = preload("res://vibugen_runtime/core/entity.gd")
const CharData = preload("res://vibugen_runtime/core/char_data.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")

const VALUES := [[0, 0, 0], [1, 0, 0], [0, 1, 0], [0, 0, 1], [1, 1, 0], [2, 0, 1], [0, 3, 2], [4, 1, 5]]

var world := World.new()


func _set_up(si: int, data: CharData) -> void:
	world.players.clear()
	world.run_order.clear()
	for p in [[56, 0, 1, 0.0, 1.0], [57, 1, 2, -60.0, 1.0], [58, 3, 2, 70.0, -1.0]]:
		if si % 4 == 3 and p[0] != 56: # no enemy: P2 and enemynear find no one
			continue
		var e := Entity.new()
		e.char_data = data
		e.state_owner = data
		e.constants = data.constants
		e.id = p[0]
		e.player_no = p[1]
		e.team_side = p[2]
		e.pos.x = p[3]
		e.facing = p[4]
		e.life = 1000 - e.player_no
		e.life_max = 1000
		e.local_scale = 1.0
		world.add_player(e)
		for i in 60:
			e.vars[i] = VALUES[si][i % 3]
			e.fvars[i] = 0.5 * VALUES[si][(i + 1) % 3]


func _run(script: GDScript, i: int, si: int, data: CharData, holds: bool) -> String:
	_set_up(si, data)
	world.randseed = 1000 + 77 * si + i
	world.enemy_near_changed = true
	Unported.reason = ""
	var r: Array = script.call("x_%d" % i, world.players[0])
	var held := int(r[0]) != 4 and float(r[1]) != 0.0
	var line := ("%s " % held) if holds else ("%s %s " % r)
	line += "%d %s " % [world.randseed, Unported.reason]
	for p in world.players:
		line += "%s %s %d " % [p.p2_enemy_list, p.enemy_near_list, p.p2_enemy_backup]
	return line + "%s %s" % [world.players[0].vars, world.players[0].fvars]


func _initialize() -> void:
	var consts = load("res://chars/x/constants.gd")
	var data := CharData.new("x", {}, consts.VALUES, consts.LOCALCOORD)
	data.table = consts.TABLE
	var fallback: GDScript = load("res://fallback.gd")
	var trigger: GDScript = load("res://trigger.gd")
	var plain: GDScript = load("res://plain.gd")
	var held := 0
	var undefined := 0
	var bad := {"trigger": 0, "plain": 0}
	var n := int(OS.get_cmdline_user_args()[0])
	for i in n:
		for si in VALUES.size():
			var want := _run(fallback, i, si, data, false)
			held += int(not want.begins_with("4 ") and want.split(" ")[1].to_float() != 0.0)
			undefined += int(want.begins_with("4 "))
			for arm in ["trigger", "plain"]:
				var got := _run(trigger if arm == "trigger" else plain, i, si, data, arm == "trigger")
				var ask := _run(fallback, i, si, data, arm == "trigger")
				if got != ask:
					bad[arm] += 1
					if bad[arm] <= 3:
						print("DIFF %s x_%d set-up %d: %s\n   not %s" % [arm, i, si, got.left(200), ask.left(200)])
	print("SHAPES %d runs, %d hold, %d undefined; trigger %d differ, plain %d differ" % [n * VALUES.size(), held, undefined,
			bad["trigger"], bad["plain"]])
	world.free()
	quit()
`

// shapes are n random trees (and a few more: two of p2, three for each read that changes something) of !, &&, ||, ^^,
// cond, and_then and or_else over leaves, with a ! wherever one can stand: a character's own triggers have and_then and
// or_else only on the outside, where no ! asks for the value of the side that decided.
func shapes(leaves []*ir.Node, n int) []*ir.Node {
	rng := rand.New(rand.NewSource(76))
	num := func(i int) *ir.Node { return &ir.Node{Kind: "Int", Int: int64(i)} }
	variable := func() *ir.Node { return &ir.Node{Kind: "Var", Kids: []*ir.Node{num(rng.Intn(3))}} }
	loud, names := map[string][]*ir.Node{}, []string{} // by what they do: the reads that change something, and assignments
	for _, l := range leaves {
		if name := firstLoud(l); name != "" {
			if loud[name] == nil {
				names = append(names, name)
			}
			loud[name] = append(loud[name], l)
		}
	}
	leaf := func() *ir.Node {
		if rng.Intn(3) == 0 {
			of := loud[names[rng.Intn(len(names))]]
			return of[rng.Intn(len(of))]
		}
		return leaves[rng.Intn(len(leaves))]
	}
	var tree func(depth int) *ir.Node
	tree = func(depth int) *ir.Node {
		if depth == 0 || rng.Intn(5) == 0 {
			switch rng.Intn(9) {
			case 7, 8:
				return &ir.Node{Kind: []string{"Eq", "Ne", "Lt", "Le", "Gt", "Ge"}[rng.Intn(6)], Kids: []*ir.Node{variable(), num(rng.Intn(2))}}
			case 5:
				return &ir.Node{Kind: "Redirect", Name: "p2", Body: &ir.Node{Kind: "Trigger", Name: "Life"}}
			case 6:
				return &ir.Node{Kind: "Trigger", Name: []string{"HitShakeOver", "HitOver"}[rng.Intn(2)]}
			case 0:
				if rng.Intn(3) == 0 { // a float's truth: 0.0 in some set-ups, and 0.5
					return &ir.Node{Kind: "FVar", Kids: []*ir.Node{num(rng.Intn(3))}}
				}
				return variable()
			case 1: // undefined where the variable is 0
				return &ir.Node{Kind: "Div", Kids: []*ir.Node{num(rng.Intn(3)), variable()}}
			case 2:
				return &ir.Node{Kind: "Gt", Kids: []*ir.Node{leaf(), num([]int{0, 1, 500}[rng.Intn(3)])}}
			}
			return leaf()
		}
		kind := []string{"Not", "And", "Or", "AndThen", "OrElse", "And", "Or", "AndThen", "OrElse", "Xor", "Cond"}[rng.Intn(11)]
		switch kind {
		case "Not":
			return &ir.Node{Kind: kind, Kids: []*ir.Node{tree(depth - 1)}}
		case "Cond": // its arms constants or parts
			arm := func() *ir.Node {
				if rng.Intn(2) == 0 {
					return num(rng.Intn(2))
				}
				return tree(depth - 1)
			}
			return &ir.Node{Kind: kind, Kids: []*ir.Node{tree(depth - 1), arm(), arm()}}
		}
		return &ir.Node{Kind: kind, Kids: []*ir.Node{tree(depth - 1), tree(depth - 1)}}
	}
	out := make([]*ir.Node, n)
	for i := range out {
		out[i] = tree(1 + i%4)
	}
	draw := func(over int) *ir.Node {
		return &ir.Node{Kind: "Gt", Kids: []*ir.Node{{Kind: "Trigger", Name: "Random"}, num(over)}}
	}
	// two trigger lines that read p2, the second in an if of its own for its draw (all but never 0): that the first held says
	// there is a P2, that it did not hold says nothing
	for _, kind := range []string{"AndThen", "OrElse"} {
		life := func(n int) *ir.Node {
			of := &ir.Node{Kind: "Redirect", Name: "p2", Body: &ir.Node{Kind: "Trigger", Name: "Life"}}
			return &ir.Node{Kind: "Gt", Kids: []*ir.Node{of, num(n)}}
		}
		out = append(out, &ir.Node{Kind: kind, Kids: []*ir.Node{life(998), {Kind: "And", Kids: []*ir.Node{draw(0), life(500)}}}})
	}
	// each of those reads right of a && and of a || whose left side decides and is itself no one expression; and read again
	// after a part that reads it on one of its paths only
	for _, name := range names {
		for _, l := range loud[name] {
			for _, kind := range []string{"And", "Or"} {
				left := &ir.Node{Kind: "AndThen", Kids: []*ir.Node{variable(), draw(499)}}
				out = append(out, &ir.Node{Kind: kind, Kids: []*ir.Node{left, l}})
			}
			once := &ir.Node{Kind: "Not", Kids: []*ir.Node{{Kind: "OrElse", Kids: []*ir.Node{variable(), l}}}}
			out = append(out, &ir.Node{Kind: "OrElse", Kids: []*ir.Node{once, l}})
		}
	}
	return out
}

// fixedTriggers are written out, each for something that the random ones reach seldom or not at all.
var fixedTriggers = []string{
	// a read that changes something, in the body of a redirect that changes nothing
	"var(1) && (enemy, p2dist x > 0)",
	"var(1) || (enemynear, random > 499)",
	// a statement of the right side stands before the whole condition, where nothing says yet that there is an enemy
	"(enemynear, life > 0) && (enemynear, life * life * var(1)) > 900",
	"(enemynear, life > 0) && (enemynear, random > 499)",
	// a draw while a condition of two arms still reads the one before
	"cond(random > 499, 1, 0) && random > 300",
	"cond(random > 499, var(1), var(2)) && random > 300",
	// the order of two draws
	"random > 499 || random > 100",
	"random > 499 && random > 100",
}

// compileText compiles a character that is this .cns alone.
func compileText(t *testing.T, cns string) (*ir.Character, []byte) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"vgtext.def": "[Info]\nname = \"vgtext\"\ndisplayname = \"vgtext\"\nmugenversion = 1.0\n" +
			"[Files]\ncmd = vgtext.cmd\ncns = vgtext.cns\nst = vgtext.cns\n",
		"vgtext.cmd": "[Command]\nname = \"x\"\ncommand = x\n[Statedef -1]\n",
		"vgtext.cns": cns,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ch, bc, err := compileChild(t, filepath.Join(dir, "vgtext.def"))
	if err != nil {
		t.Fatal(err)
	}
	return ch, bc
}

// changingReads are the reads that change something, named here once more: taken from quietReads, one marked quiet by
// mistake would leave the shapes that show it.
var changingReads = []string{"P2BodyDist", "P2Dist", "P2Name", "P4Name", "Random", "enemynear", "p2"}

// firstLoud names the first read or assignment in n that changes something.
func firstLoud(n *ir.Node) string {
	if n == nil {
		return ""
	}
	for _, k := range append([]*ir.Node{n.Body}, n.Kids...) {
		if name := firstLoud(k); name != "" {
			return name
		}
	}
	if n.Kind == "Assign" || (n.Kind == "Trigger" || n.Kind == "Redirect") && slices.Contains(changingReads, n.Name) {
		return n.Kind + n.Name
	}
	return ""
}

// leavesOf gives the largest parts of n that are not !, &&, || or a joint between trigger lines.
func leavesOf(n *ir.Node, add func(*ir.Node)) {
	switch {
	case n == nil:
	case n.Kind == "Not" || n.Kind == "And" || n.Kind == "Or" || n.Kind == "AndThen" || n.Kind == "OrElse":
		for _, k := range n.Kids {
			leavesOf(k, add)
		}
	default:
		add(n)
	}
}

// TestTriggerShapes holds a trigger written as what it is asked, and the plain form, to the fallback form on random trees
// whose leaves are vgnear's and vgslots' own: reads of P2 and EnemyNear, draws, assignments, redirects that find no one,
// divisions by 0; and on fixedTriggers. The fallback form's operators are held to IKEMEN GO's by TestExprsFourWay.
func TestTriggerShapes(t *testing.T) {
	needGodot(t)
	var leaves []*ir.Node
	var facts charFacts
	var constants []byte
	for _, def := range []string{filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgnear", "vgnear.def"),
		filepath.Join("testdata", "vgslots", "vgslots.def")} {
		ch, _, err := compileChild(t, def)
		if err != nil {
			t.Fatal(err)
		}
		out, err := Emit(ch, "x", Options{})
		if err != nil {
			t.Fatal(err)
		}
		facts, constants = factsOf(ch), out.Files["chars/x/constants.gd"]
		add := func(n *ir.Node) {
			if _, forms, _, err := ExprFuncs([]*ir.Node{n}, facts, ExprFallback); err == nil && forms[0] != ExprRefused {
				leaves = append(leaves, n)
			}
		}
		for i := range ch.States {
			for _, c := range ch.States[i].Controllers {
				leavesOf(c.Trigger, add)
				for _, p := range c.Params {
					for _, v := range p.Values {
						leavesOf(v.Expr, add)
					}
				}
			}
		}
	}
	xs := shapes(leaves, 2000)
	text := "[Statedef 1]\n"
	for _, s := range fixedTriggers {
		text += "[State 1]\ntype = Null\ntrigger1 = " + s + "\n"
	}
	ch, _ := compileText(t, text)
	fixed := 0
	for i := range ch.States {
		for _, c := range ch.States[i].Controllers {
			xs = append(xs, c.Trigger)
			fixed++
		}
	}
	if fixed != len(fixedTriggers) {
		t.Fatalf("%d fixed triggers compiled, not %d", fixed, len(fixedTriggers))
	}
	files := map[string][]byte{"chars/x/constants.gd": constants, "probe.gd": []byte(shapesProbe)}
	counts := map[string]int{}
	for _, form := range []ExprForm{ExprPlain, ExprTrigger, ExprFallback} {
		b, forms, why, err := ExprFuncs(xs, facts, form)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range forms {
			if f == ExprRefused {
				t.Fatalf("%s: %s", form, why[i])
			}
			counts[fmt.Sprintf("%s as %s", form, f)]++
		}
		files[string(form)+".gd"] = b
	}
	if counts["trigger as trigger"] < 1600 {
		t.Errorf("too few are written as conditions: %v", counts)
	}
	log, code := runGodot(t, project(t, files), "probe.gd", 180*time.Second, fmt.Sprint(len(xs)))
	line := ""
	for _, l := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\n") {
		if strings.Contains(l, "SHAPES ") {
			line = l
		}
	}
	if code != 0 || !strings.HasSuffix(line, "trigger 0 differ, plain 0 differ") {
		t.Fatalf("exit %d: %s\n%s", code, line, tail(log, 30))
	}
	t.Logf("%d leaves, %v; %s", len(leaves), counts, line)
}
