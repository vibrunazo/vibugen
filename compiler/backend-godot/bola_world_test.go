//go:build go1.22

package godot

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

// Probe 43 (oracle/probes/p43-turns.md) in the runtime's world: Bola (P1) and vgcmd (P2), each with vibugen's common
// states beside it, in the three forms, from the round's start (World.start_match) with the replay's keys, compared on
// every tick from 0 to 1359 against the stored ours slice: the round state, the E fields and W lines compareTrace
// reads, the generator (G), the sounds played (Z snd), the explods (X) and both players' command states (p43/p43.cmds). Bola leaves
// out the units of testdata/bola-skips.txt (measured in IKEMEN GO), the units refused in states the compared ticks
// never enter, and 5900's RemapPal (p49-round.md). The
// command states compared are all 105 names', as TestBolaCommandProbe compares them.

var (
	p43Trace = filepath.Join("..", "..", "oracle", "probes", "traces", "p43-tev.trace")
	p43Cmds  = filepath.Join("..", "..", "oracle", "probes", "p43", "p43.cmds")
	p34Names = filepath.Join("..", "..", "oracle", "probes", "p34-names.txt")
	skipList = filepath.Join("testdata", "bola-skips.txt")
)

// bolaRun is one probe Bola's world runs: its stored ours slice, its command states (none: not compared), its replay,
// the ticks compared, whether P2 is Bola too (else vgcmd), and the run's own inputs to the harness (life=...).
type bolaRun struct {
	name, trace, cmds, input string
	seed, last               int
	bolaP2                   bool
	opts                     []string
}

var (
	p43Run = bolaRun{"probe 43", p43Trace, p43Cmds, "p43.input", -1, p43Last, false, nil}
	// Probe 46 (oracle/probes/p46-1700.md), its third run: Bola's state 1700 five times, with the camera, the screen
	// bound and PosSet's x it reads; no command overlay
	p46Run = bolaRun{"probe 46", filepath.Join("..", "..", "oracle", "probes", "traces", "p46-tev.trace"), "",
		"p46.input", -1, 1449, false, nil}
	// Probe 53 (oracle/probes/p53-movement.md): Bola against Bola, movement only. Run a: the crossover, both edges and
	// the camera's bounds, a run, hops, jumps, a crouch; run b: a time over with P2 started at life 500 (-p2.life 500)
	p53aRun = bolaRun{"probe 53a", filepath.Join("..", "..", "oracle", "probes", "traces", "p53a-tev.trace"),
		filepath.Join("..", "..", "oracle", "probes", "p53", "p53a.cmds"), "p53a.input", -1, 1539, true, nil}
	p53bRun = bolaRun{"probe 53b", filepath.Join("..", "..", "oracle", "probes", "traces", "p53b-tev.trace"),
		filepath.Join("..", "..", "oracle", "probes", "p53", "p53b.cmds"), "p53b.input", -1, 799, true,
		[]string{"life=-1,500"}}
	// Probe 65 (oracle/probes/p65-bola-throw.md): Bola throws Bola. Run a: the hold run out, broken by the thrown one's
	// buttons, followed by x and y, by b, and one by P2; run b: P2, started at life 20, killed in the hold, and the next
	// round (its ticks count on from the first round's last)
	p65aRun = bolaRun{"probe 65a", filepath.Join("..", "..", "oracle", "probes", "traces", "p65a-tev.trace"), "",
		"p65a.input", -1, 1329, true, nil}
	p65bRun = bolaRun{"probe 65b", filepath.Join("..", "..", "oracle", "probes", "traces", "p65b-tev.trace"), "",
		"p65b.input", -1, 943, true, []string{"life=-1,20"}}
	// Probe 68 (oracle/probes/p68-bola-supers.md): Bola's supers from the hold, both players with 3000 power. Run a: 814,
	// 816 and 817 by P1, then 815 by P2, which kills P1, started at life 140; run b: 815 whole by P1, then 814 by P2
	p68aRun = bolaRun{"probe 68a", filepath.Join("..", "..", "oracle", "probes", "traces", "p68a-tev.trace"), "",
		"p68a.input", -1, 1263, true, []string{"life=140,-1", "power=3000,3000"}}
	p68bRun = bolaRun{"probe 68b", filepath.Join("..", "..", "oracle", "probes", "traces", "p68b-tev.trace"), "",
		"p68b.input", -1, 1199, true, []string{"power=3000,3000"}}
	// Probe 74 (oracle/probes/p74-bola-fights.md): four generated fights, Bola against Bola, by keys nobody chose
	p74aRun = p74("a", 2399)
	p74bRun = p74("b", 2399, "power=3000,3000")
	p74cRun = p74("c", 2313, "life=120,120")
	p74dRun = p74("d", 2313, "power=3000,3000", "life=120,120")
	// Probe 79 (oracle/probes/p79-bola-projectiles.md): Bola's states with a projectile, both players with 3000 power. Run a: 3000, 3010,
	// 1600, player 2's 3000 on one in the air, and 1210; run b: the same against a guard; run c: both at once, the two beams
	// cancelling each other. a and b end with 1210's helper, the mask 1212 on player 2
	p79aRun = p79("a", 1399)
	p79bRun = p79("b", 1349)
	p79cRun = p79("c", 999)
	// Probe 81 (oracle/probes/p81-bola-levels.md): Bola's 3200 with its helper and the electrons it leaves with him, and 1200, both players
	// with 3000 power. Runs a and b by keys chosen for them; c and d are generated fights.
	p81aRun = p81("a", 1249)
	p81bRun = p81("b", 999)
	p81cRun = p81("c", 2399)
	p81dRun = p81("d", 2399)
	// Probe 83 (oracle/probes/p83-bola-demi.md): Bola's 3020, whose fifth helper hits. Runs a to c by keys chosen for it; d and e are
	// generated fights with it pressed.
	p83aRun = p83("a", 1099)
	p83bRun = p83("b", 699)
	p83cRun = p83("c", 1199)
	p83dRun = p83("d", 2399)
	p83eRun = p83("e", 2399)
)

func p79(run string, last int) bolaRun {
	return bolaRun{"probe 79" + run, filepath.Join("..", "..", "oracle", "probes", "traces", "p79"+run+"-tev.trace"), "",
		"p79" + run + ".input", -1, last, true, []string{"power=3000,3000"}}
}

func p81(run string, last int) bolaRun {
	return bolaRun{"probe 81" + run, filepath.Join("..", "..", "oracle", "probes", "traces", "p81"+run+"-tev.trace"), "",
		"p81" + run + ".input", -1, last, true, []string{"power=3000,3000"}}
}

func p83(run string, last int) bolaRun {
	return bolaRun{"probe 83" + run, filepath.Join("..", "..", "oracle", "probes", "traces", "p83"+run+"-tev.trace"), "",
		"p83" + run + ".input", -1, last, true, []string{"power=3000,3000"}}
}

func p74(run string, last int, opts ...string) bolaRun {
	return bolaRun{"probe 74" + run, filepath.Join("..", "..", "oracle", "probes", "traces", "p74"+run+"-tev.trace"), "",
		"p74" + run + ".input", -1, last, true, opts}
}

const (
	p43Seed = 312
	p43Last = 1359
	// bolaSkipsHeld is how many units testdata/bola-skips.txt holds: the list only shrinks. Step 1c.1 ported HitBy and
	// NotHitBy, and four left it: Bola's own NotHitBy in its poses 170 and 182 (held by name from step 8), the
	// NotHitBy of state 1700 (especial.sts:860) and state -2's HitBy (ss.sts:1614). Then the hit's result ported the
	// triggers GetHitVar and HitCount, and nine left it: ss.sts:747 (GetHitVar hittime), 817, 831, 878, 894 and 909
	// (GetHitVar hitcount), 848 and 868 (HitCount), and 1751 (GetHitVar damage). The hit spark let ten HitDefs leave it
	// (states 200, 210, 230, 240, 430, 440, 1000, 1100's two and 1220). The guard ported Const(size.attack.dist), and
	// three left it: its own guards of state -2 (ss.sts:615, 630 and 644), which only its computer player starts. Custom
	// states ported Const(size.yscale), and one left it: a run's jump speed in state 40 (over.sts:72). The pauses let three
	// leave it: state -2's own Pause and its two SuperPauses (ss.sts:1785, 1871 and 1884). The palette effects and
	// the afterimages let five: three AfterImages (especial.sts:593, over.sts:121, ss.sts:1936) and state -2's PalFX and BGPalFX
	// (ss.sts:1896 and 1904). The projectiles' times let six: 1210's VarAdd (especial.sts:401) and state -2's ss.sts:1196, 1219, 1242,
	// 1280 and 1724. The helpers let 29 more: the three Helpers of state -2 (ss.sts:1375, 1411 and 1448) with its AttackMulSet
	// (ss.sts:1356), and its clipboard's (ss.sts:67 to 225)
	bolaSkipsHeld = 5
)

// readSkipList gives the units of testdata/bola-skips.txt, in order.
func readSkipList(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(skipList)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		unit, _, _ := strings.Cut(l, "\t")
		out = append(out, unit)
	}
	return out
}

// TestBolaSkipList: every unit of the list is still one the build refuses (a unit ported since must leave the list),
// and the list's length only falls.
func TestBolaSkipList(t *testing.T) {
	ch, _, err := compileChild(t, filepath.Join("..", "..", "chars", "bola-v1.1", "bola.def"))
	if err != nil {
		t.Fatal(err)
	}
	census := censusReasons(ch)
	units := readSkipList(t)
	for _, u := range units {
		if len(census[u]) == 0 {
			t.Errorf("%s: listed, but the build refuses it no longer: take it out of %s", u, skipList)
		}
	}
	switch {
	case len(units) > bolaSkipsHeld:
		t.Errorf("the list rose to %d units, from %d: it only shrinks", len(units), bolaSkipsHeld)
	case len(units) < bolaSkipsHeld:
		t.Errorf("the list fell to %d units: lower bolaSkipsHeld to it", len(units))
	}
	t.Logf("%d units listed, each still refused", len(units))
}

// bolaWorldFixture copies Bola into a folder of its own with vibugen's common states beside it as common1.cns, the
// name its .def's stcommon gives, and gives the .def's path there.
func bolaWorldFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join("..", "..", "chars", "bola-v1.1")
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "common", "vibugen-common.cns"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "common1.cns"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "bola.def")
}

// enteredStates gives the states P1 (and P2, when it is Bola too) is in on the run's E lines from the seed tick on, and
// from the round's start the two it passes through on tick 0: the states the compared ticks run.
func enteredStates(t *testing.T, r bolaRun) map[int32]bool {
	t.Helper()
	b, err := os.ReadFile(r.trace)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int32]bool{}
	if r.seed < 0 { // from the round's start: 5900 and 190 run on tick 0 before 191, which no E line shows (tick-spec 5)
		out[5900], out[190] = true, true
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) > 7 && f[0] == "E" && (f[2] == "0" || r.bolaP2 && f[2] == "1") {
			if n, _ := strconv.Atoi(f[1]); n >= r.seed {
				st, _ := strconv.Atoi(f[7])
				out[int32(st)] = true
			}
		}
	}
	return out
}

// bolaWorldSkip gives what Bola's build leaves out, by the backend's keys, and the units the run would need that it
// cannot leave out.
func bolaWorldSkip(t *testing.T, ch *ir.Character, r bolaRun) (map[string]string, []string, map[int32]string) {
	t.Helper()
	listed := map[string]bool{}
	for _, u := range readSkipList(t) {
		listed[u] = true
	}
	entered := enteredStates(t, r)
	stateOf := map[string]int32{}
	typeOf := map[string]string{}
	for _, st := range ch.States {
		if st.Origin != "character" {
			continue
		}
		stateOf[fmt.Sprintf("%s:%d the Statedef", filepath.Base(st.File), st.Line)] = st.No
		for _, c := range st.Controllers {
			u := fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)
			stateOf[u], typeOf[u] = st.No, c.Type
		}
	}
	skip := map[string]string{}
	leftOut := map[int32]string{} // the states whose units are left out because the run does not enter them
	var cannot []string
	for u, rs := range censusReasons(ch) {
		if len(rs) == 0 {
			continue
		}
		st, known := stateOf[u]
		switch {
		case listed[u]:
			skip[u] = "measured in IKEMEN GO to change no line the runtime compares (oracle/probes/p34-skips.md)"
		case known && st >= 0 && !entered[st]:
			// a state not entered: all its Statedef's parameters, by the header's own key, as for a controller
			skip[strings.TrimSuffix(u, " the Statedef")] = "in a state the compared ticks do not enter"
			leftOut[st] = r.name + "'s run does not enter it"
		case strings.HasPrefix(u, "common1.cns:") && st == 5900 && typeOf[u] == "RemapPal":
			skip[u] = "RemapPal, the palette's remap: identity under the pin, ported with the drawing (p49-round.md)"
		default:
			cannot = append(cannot, u)
		}
	}
	sort.Strings(cannot)
	return skip, cannot, leftOut
}

// extras are what a stored slice holds beside its entities, by tick, as the runtime's trace writes it: the generator, the sounds
// played, the explods as "slot id owner action", in the order they are kept, and the palette effects, each player's (L) and the
// match's two (F), as "whose field value"; and the projectiles: "J slot id owner status hitpause x y" of each one still kept, whatever
// became of it, and "P owner index id vx vy action" of the live ones (its place is J's, and its time has no reader but ProjVar's).
type extras struct {
	gen                          map[int]string
	snd, explods, palette, shots map[int][]string
}

// paletteFields reads an observer's palette effect, "enable false time 0 cycle [0 0 0 0] ...", into "whose field value" as the
// runtime's trace has them: of the four sine periods and phases the first, sinadd's, for the others and hue are IKEMEN GO's own.
func paletteFields(whose string, f []string) []string {
	var out []string
	for i := 0; i < len(f); {
		name, v := f[i], []string{}
		for i++; i < len(f); i++ {
			v = append(v, strings.Trim(f[i], "[]"))
			if len(v) == 1 && !strings.HasPrefix(f[i], "[") || strings.HasSuffix(f[i], "]") {
				i++
				break
			}
		}
		switch name {
		case "hue", "ehue":
			continue
		case "cycle", "sintime":
			v = v[:1]
		case "color", "ecolor":
			v[0] = f32Pattern(v[0])
		}
		out = append(out, whose+" "+name+" "+strings.Join(v, ","))
	}
	return out
}

// worldExtra reads a stored slice's extras.
func worldExtra(t *testing.T, trace string) extras {
	t.Helper()
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	x := extras{map[int]string{}, map[int][]string{}, map[int][]string{}, map[int][]string{}, map[int][]string{}}
	cur, keys := -1, newTickKeys()
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) == 0:
		case f[0] == "T":
			n, _ := strconv.Atoi(f[1])
			cur = keys.next(n)
		case f[0] == "G" && len(f) == 2:
			x.gen[cur] = f[1]
		case f[0] == "X": // X <player> <id> <owner> anim <action>
			x.explods[cur] = append(x.explods[cur], strings.Join([]string{f[1], f[2], f[3], f[5]}, " "))
		case f[0] == "J" && len(f) == 12: // J <player> <id> <owner> status <s> hitpause <n> x <f> y <f>
			x.shots[cur] = append(x.shots[cur], strings.Join([]string{"J", f[1], f[2], f[3], f[5], f[7], f32Pattern(f[9]), f32Pattern(f[11])}, " "))
		case f[0] == "P" && len(f) == 11: // P <tick> <owner> <index> <id> <x> <y> <vx> <vy> <action> <time>
			x.shots[cur] = append(x.shots[cur], strings.Join([]string{"P", f[2], f[3], f[4], f32Pattern(f[7]), f32Pattern(f[8]), f[9]}, " "))
		case f[0] == "L" && len(f) > 3:
			x.palette[cur] = append(x.palette[cur], paletteFields("L "+f[1], f[2:])...)
		case f[0] == "F" && len(f) > 3: // F all ... | bg ...
			for _, of := range strings.Split(strings.TrimPrefix(l, "F "), " | ") {
				g := strings.Fields(of)
				x.palette[cur] = append(x.palette[cur], paletteFields("F "+g[0], g[1:])...)
			}
		case f[0] == "Z" && len(f) == 8 && f[1] == "snd": // Z snd <id> <ffx><group>,<number> ch <channel> freqmul <f>
			x.snd[cur] = append(x.snd[cur], fmt.Sprintf("%s %s ch %s freqmul %s", f[2], f[3], f[5], f32Pattern(f[7])))
		}
	}
	return x
}

// readCommands reads a probe's command states (p43/p43.cmds): by tick, by player, the names' bits; none without a file.
func readCommands(t *testing.T, path string) map[int]map[string]string {
	t.Helper()
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int]map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		if len(f) == 4 && f[0] == "C" {
			n, _ := strconv.Atoi(f[1])
			if out[n] == nil {
				out[n] = map[string]string{}
			}
			out[n][f[2]] = f[3]
		}
	}
	return out
}

// compareWorldExtra compares the runtime's G, Z, X, J, P, L, F and C lines with the oracle's on ticks seed+1 to last, all but C where
// the slice holds them.
// Every name of the command states is compared, the configuration's included (the stand-in engine's data/common.cmd
// defines each name the release's adds to Bola's).
func compareWorldExtra(c *comparison, got string, want extras,
	cmds map[int]map[string]string, seed, last int) {
	diff := func(format string, a ...any) { c.diffs = append(c.diffs, fmt.Sprintf(format, a...)) }
	gGen, gSnd, gExp, gCmd := map[int]string{}, map[int][]string{}, map[int][]string{}, map[int]map[string]string{}
	gPal, gShots := map[int]map[string]string{}, map[int][]string{}
	for _, l := range strings.Split(got, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		m := kvs(f[1:])
		n, _ := strconv.Atoi(m["t"])
		switch f[0] {
		case "G":
			gGen[n] = m["seed"]
		case "Z":
			gSnd[n] = append(gSnd[n], fmt.Sprintf("%s %s%s,%s ch %s freqmul %s", m["id"], m["ffx"], m["group"],
				m["number"], m["channel"], m["freqmul"]))
		case "X":
			gExp[n] = append(gExp[n], strings.Join([]string{m["slot"], m["id"], m["owner"], m["anim"]}, " "))
		case "J":
			gShots[n] = append(gShots[n], strings.Join([]string{"J", m["slot"], m["id"], m["owner"], m["status"], m["hitpause"], m["x"], m["y"]}, " "))
		case "P":
			gShots[n] = append(gShots[n], strings.Join([]string{"P", m["owner"], m["index"], m["id"], m["vx"], m["vy"], m["anim"]}, " "))
		case "L", "F":
			if gPal[n] == nil {
				gPal[n] = map[string]string{}
			}
			for name, v := range m {
				gPal[n][f[0]+" "+m["id"]+m["of"]+" "+name] = v
			}
		case "C":
			if gCmd[n] == nil {
				gCmd[n] = map[string]string{}
			}
			gCmd[n][m["player"]] = m["bits"]
		}
	}
	for n := seed + 1; n <= last; n++ {
		// a slice holds every line from its tick 139 only (its T, E and V lines from 0): the generator, the sounds and the
		// explods are compared on the ticks it holds them
		if _, held := want.gen[n]; held {
			c.compared["G"]++
			if gGen[n] != want.gen[n] {
				diff("tick %d G: oracle %s, runtime %s", n, want.gen[n], gGen[n])
			}
			c.compared["Z"] += len(want.snd[n])
			if a, b := strings.Join(want.snd[n], "; "), strings.Join(gSnd[n], "; "); a != b {
				diff("tick %d Z: oracle [%s], runtime [%s]", n, a, b)
			}
			c.compared["X"] += len(want.explods[n])
			if a, b := strings.Join(want.explods[n], "; "), strings.Join(gExp[n], "; "); a != b {
				diff("tick %d X: oracle [%s], runtime [%s]", n, a, b)
			}
			for _, kind := range []string{"J", "P"} {
				of := func(lines []string) string {
					return strings.Join(slices.DeleteFunc(slices.Clone(lines), func(l string) bool { return l[:1] != kind }), "; ")
				}
				a, b := of(want.shots[n]), of(gShots[n])
				if a != "" {
					c.compared[kind] += strings.Count(a, ";") + 1
				}
				if a != b {
					diff("tick %d %s: oracle [%s], runtime [%s]", n, kind, a, b)
				}
			}
			for _, l := range want.palette[n] {
				i := strings.LastIndex(l, " ")
				c.compared[l[:1]]++
				if have := gPal[n][l[:i]]; have != l[i+1:] {
					diff("tick %d %s: oracle %s, runtime %s", n, l[:i], l[i+1:], have)
				}
			}
		}
		for p, bits := range cmds[n] {
			c.compared["C"] += len(bits)
			if gCmd[n][p] != bits {
				diff("tick %d C player %s: oracle %s, runtime %s", n, p, bits, gCmd[n][p])
			}
		}
	}
}

// TestBolaWorld: probe 43 in the runtime's world, in the three forms.
func TestBolaWorld(t *testing.T) { bolaWorld(t, p43Run) }

// TestBolaWorld46: probe 46 in the runtime's world, in the three forms: state 1700's PosSet from the camera, its
// ScreenBound clearing the bound and the camera's tracking, the camera following P1 and P1 clamped when the bound
// comes back; and its PlaySnd with no channel, on the Z lines.
func TestBolaWorld46(t *testing.T) { bolaWorld(t, p46Run) }

// TestBolaWorld53a and TestBolaWorld53b: probe 53's two runs in the runtime's world, Bola against Bola, from the
// round's start, in the three forms, with all 105 command names of each player compared.
func TestBolaWorld53a(t *testing.T) { bolaWorld(t, p53aRun) }

func TestBolaWorld53b(t *testing.T) { bolaWorld(t, p53bRun) }

// TestBolaWorld65a and TestBolaWorld65b: probe 65's two runs, Bola's throw (states 800, 810 to 813 and 801, and its 820
// and 821 on the one thrown), against Bola, in the three forms.
func TestBolaWorld65a(t *testing.T) { bolaWorld(t, p65aRun) }

func TestBolaWorld65b(t *testing.T) { bolaWorld(t, p65bRun) }

// TestBolaWorld68a and b: Bola's supers from the hold (probe 68), their effects among what is compared.
func TestBolaWorld68a(t *testing.T) { bolaWorld(t, p68aRun) }

func TestBolaWorld68b(t *testing.T) { bolaWorld(t, p68bRun) }

// TestBolaWorld74a to d: generated fights (probe 74), two of them with a KO and the next round.
func TestBolaWorld74a(t *testing.T) { bolaWorld(t, p74aRun) }

func TestBolaWorld74b(t *testing.T) { bolaWorld(t, p74bRun) }

func TestBolaWorld74c(t *testing.T) { bolaWorld(t, p74cRun) }

func TestBolaWorld74d(t *testing.T) { bolaWorld(t, p74dRun) }

// TestBolaWorld79a to c: probe 79's three runs, the states with a projectile
func TestBolaWorld79a(t *testing.T) { bolaWorld(t, p79aRun) }

func TestBolaWorld79b(t *testing.T) { bolaWorld(t, p79bRun) }

func TestBolaWorld79c(t *testing.T) { bolaWorld(t, p79cRun) }

// Probe 81: each fight whole, Bola's 3200 and 1200 in it, and every helper of his on every tick
func TestBolaWorld81a(t *testing.T) { bolaWorld(t, p81aRun) }

func TestBolaWorld81b(t *testing.T) { bolaWorld(t, p81bRun) }

func TestBolaWorld81c(t *testing.T) { bolaWorld(t, p81cRun) }

func TestBolaWorld81d(t *testing.T) { bolaWorld(t, p81dRun) }
func TestBolaWorld83a(t *testing.T) { bolaWorld(t, p83aRun) }
func TestBolaWorld83b(t *testing.T) { bolaWorld(t, p83bRun) }
func TestBolaWorld83c(t *testing.T) { bolaWorld(t, p83cRun) }
func TestBolaWorld83d(t *testing.T) { bolaWorld(t, p83dRun) }
func TestBolaWorld83e(t *testing.T) { bolaWorld(t, p83eRun) }

// bolaWorld runs a probe in Bola's world in the three forms and compares every tick after its seed.
func bolaWorld(t *testing.T, r bolaRun) {
	needGodot(t)
	bola, bolaBC, err := compileChild(t, bolaWorldFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	// vgcmd with vibugen's common states, as the oracle's ours arm ran it: from the round's start it enters 5900; none
	// when P2 is Bola too
	var vgcmd *ir.Character
	var vgcmdBC []byte
	var vgcmdSkip map[string]string
	if !r.bolaP2 {
		vgcmd, vgcmdBC, err = compileChild(t, withCommon(t, "vgcmd", "vgcmd.def"))
		if err != nil {
			t.Fatal(err)
		}
		vgcmdSkip = commonSkip(t, vgcmd)
	}
	chars := "bola,vgcmd"
	if r.bolaP2 {
		chars = "bola"
	}
	skip, cannot, leftOut := bolaWorldSkip(t, bola, r)
	if len(cannot) > 0 {
		t.Fatalf("units the run reaches that the build refuses and the list does not hold: %v", cannot)
	}
	ctrlSkip := map[string]string{} // the interpreter's bytes leave out controllers; a skipped Statedef's state is not entered
	for u, why := range skip {
		if !strings.HasSuffix(u, " the Statedef") {
			ctrlSkip[u] = why
		}
	}
	oracle := readOracle(t, r.trace)
	extra := worldExtra(t, r.trace)
	cmds := readCommands(t, r.cmds)
	inputs := keysByFrame(t, replayKeys(t, r.input), oracle)
	names, err := filepath.Abs(p34Names)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p34Names)
	if err != nil {
		t.Fatal(err)
	}
	defined := map[string]bool{}
	for _, c := range bola.Commands {
		defined[string(c.Name)] = true
	}
	count := 0
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			if !defined[l] {
				t.Errorf("command %q: the slice names it, the build does not define it", l)
			}
			count++
		}
	}
	if count != 105 {
		t.Fatalf("%d names in %s, 105 expected", count, p34Names)
	}
	for _, form := range []string{"plain", "fallback", "interpreter"} {
		t.Run(form, func(t *testing.T) {
			bo, err := Emit(bola, "bola", Options{Skip: skip, LeftOutStates: leftOut, Fallback: form == "fallback"})
			if err != nil {
				t.Fatalf("%v: %v", err, bo.Refusals)
			}
			vo := &Output{}
			if !r.bolaP2 {
				vo, err = Emit(vgcmd, "vgcmd", Options{Skip: vgcmdSkip, Fallback: form == "fallback"})
				if err != nil {
					t.Fatalf("%v: %v", err, vo.Refusals)
				}
			}
			files := map[string][]byte{}
			for p, b := range bo.Files {
				files[p] = b
			}
			for p, b := range vo.Files {
				files[p] = b
			}
			opts := append([]string{"inputs=" + inputs, "history", stageOption(t, bolaStage)}, r.opts...)
			if r.cmds != "" {
				opts = append(opts, "names="+names)
			}
			if form == "interpreter" {
				files = map[string][]byte{}
				for _, c := range []struct {
					name string
					out  *Output
					bc   []byte
					skip map[string]string
				}{{"bola", bo, bolaBC, ctrlSkip}, {"vgcmd", vo, vgcmdBC, vgcmdSkip}} {
					if c.name == "vgcmd" && r.bolaP2 {
						continue
					}
					files["chars/"+c.name+"/constants.gd"] = c.out.Files["chars/"+c.name+"/constants.gd"]
					files["chars/"+c.name+"/bytecode.json"] = c.bc
					if len(c.skip) > 0 {
						files["chars/"+c.name+"/bytecode.json"] = skipBytecode(t, c.bc, c.skip)
					}
					files["chars/"+c.name+"/data/commands.tres"] = c.out.Files["chars/"+c.name+"/data/commands.tres"]
				}
				opts = append(opts, "vm", "coverage")
			}
			got, log, scriptError := runTrace(t, project(t, files), r.trace, chars, r.seed, r.last, opts...)
			c := compareTrace(oracle, got, nil, r.seed, r.last)
			compareWorldExtra(&c, got, extra, cmds, r.seed, r.last)
			if c.stop != "" {
				t.Errorf("the run stopped: %s", c.stop)
			}
			if scriptError {
				t.Errorf("Godot reported errors:\n%s", log)
			}
			t.Logf("%s form: %s", form, c)
			for i, d := range c.diffs {
				if i == 15 {
					t.Errorf("... and %d more", len(c.diffs)-15)
					break
				}
				t.Error(d)
			}
		})
	}
}

// TestBolaWorldLeftOut: entering a state whose units the build left out halts the world by name. Planted: probe 43's
// plain form with state 20, which P1 enters on tick 400 (the first walk), named as left out too; the run must stop on
// tick 400 with state 20 named, and match the trace before it.
func TestBolaWorldLeftOut(t *testing.T) {
	needGodot(t)
	bola, _, err := compileChild(t, bolaWorldFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	vgcmd, _, err := compileChild(t, filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgcmd", "vgcmd.def"))
	if err != nil {
		t.Fatal(err)
	}
	skip, _, leftOut := bolaWorldSkip(t, bola, p43Run)
	leftOut[20] = "planted: a state the run does enter"
	bo, err := Emit(bola, "bola", Options{Skip: skip, LeftOutStates: leftOut})
	if err != nil {
		t.Fatalf("%v: %v", err, bo.Refusals)
	}
	vo, err := Emit(vgcmd, "vgcmd", Options{})
	if err != nil {
		t.Fatalf("%v: %v", err, vo.Refusals)
	}
	files := map[string][]byte{}
	for _, o := range []*Output{bo, vo} {
		for p, b := range o.Files {
			files[p] = b
		}
	}
	got, _, _ := runTrace(t, project(t, files), p43Trace, "bola,vgcmd", p43Seed, p43Last,
		"inputs="+replayKeys(t, "p43.input"), "history", stageOption(t, bolaStage))
	c := compareTrace(readOracle(t, p43Trace), got, nil, p43Seed, 399)
	if !strings.HasPrefix(c.stop, "400 ") || !strings.Contains(c.stop, "state 20 of bola") {
		t.Errorf("the run's stop: %q, not tick 400 naming state 20", c.stop)
	}
	if len(c.diffs) > 0 {
		t.Errorf("before the stop, %d values differ: %v", len(c.diffs), c.diffs[0])
	}
	t.Logf("stop: %s; ticks 313 to 399: %s", c.stop, c)
}
