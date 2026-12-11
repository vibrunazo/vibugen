//go:build go1.22

package cns

// The constants fixture (tests/synthetic-fixtures/vgconst, probe 27) and the checks of the constants the IR holds.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

var vgConstDir = filepath.Join("..", "..", "tests", "synthetic-fixtures", "vgconst")

// The constants table keys the reader reads: the engine's defaults (Char.initConstants) and the full fixture's own.
var vgConstTableKeys = []string{"default.attack.lifetopowermul", "super.attack.lifetopowermul",
	"default.gethit.lifetopowermul", "super.gethit.lifetopowermul", "super.targetdefencemul",
	"default.lifetoguardpointsmul", "super.lifetoguardpointsmul", "default.lifetodizzypointsmul",
	"super.lifetodizzypointsmul", "default.lifetoredlifemul", "super.lifetoredlifemul",
	"default.legacygamedistancespec", "default.legacyfallyvelyaccel", "input.pauseonhitpause",
	"input.fbflipenemydistance", "vg.pin.common", "vg.own",
	// MUGEN documents it as [Movement]'s jump.changeanim.threshold; IKEMEN GO has no field for it, so const() looks it
	// up in the table
	"movement.jump.changeanim.threshold"}

// vgConstRow is one value the reader stores every tick: const(name) of the character itself at index Own, and of its
// enemy at index Enemy, in var() for an int and fvar() for a float.
type vgConstRow struct {
	Name       string
	Int, Table bool
	Own, Enemy int
}

func vgConstRows() []vgConstRow {
	var rows []vgConstRow
	ni, nf := 0, 0
	add := func(name string, isInt, table bool) {
		k := &nf
		if isInt {
			k = &ni
		}
		rows = append(rows, vgConstRow{name, isInt, table, 100 + *k, 1000 + *k})
		*k++
	}
	for _, cc := range vgCharConsts {
		add(cc.name, cc.kind == "int", false)
	}
	for _, k := range vgConstTableKeys {
		add(k, false, true)
	}
	return rows
}

// The full fixture's constants: every key Char.load reads, each with its own value, some written to try the reader
// (a leading point, a negative air.back, many digits, a float where an int is read).
const vgConstFull = `; Every constant key IKEMEN GO's Char.load reads, each with its own value (probe 27).
[Data]
life = 1234
power = 2345
dizzypoints = 1111
guardpoints = 1212
attack = 101.9
defence = 102
fall.defence_up = 37
liedown.time = 61
airjuggle = 16
sparkno = 3
guard.sparkno = 41
hitsound.channel = 5
guardsound.channel = 6
KO.echo = 1
volume = 20
IntPersistIndex = 7
FloatPersistIndex = 9

[Size]
xscale = 1.25
yscale = .875
ground.back = 17.5
ground.front = 18.25
air.back = -.5
air.front = 13
height = 61.125
crouch.sizebox = -19, -50, 19, 0
attack.dist = 161.5
attack.dist.height = 900, 950
proj.attack.dist = 91
proj.attack.dist.depth = 3, 4
proj.doscale = 1
head.pos = -6.5, -91.25
mid.pos = -4, -59.75
shadowoffset = 3
draw.offset = 1.5, -2
depth = 5, 6
attack.depth = 7.25, 8
weight = 150
pushfactor = .6

[Velocity]
walk.fwd = 2.45
walk.back = -2.15
run.fwd = 4.65, .1
run.back = -4.55, -3.85
jump.neu = .1, -8.45
jump.back = -2.6
jump.fwd = 2.55
runjump.back = -2.65, -8.15
airjump.neu = .05, -8.05
air.gethit.groundrecover = -.16, -3.6
air.gethit.airrecover.mul = .55, .25
air.gethit.airrecover.add = .1, -4.4
air.gethit.airrecover.back = -1.1
air.gethit.airrecover.fwd = .1
air.gethit.airrecover.up = -2.1
air.gethit.airrecover.down = 1.6
air.gethit.ko.add = -2.6, -2.1
air.gethit.ko.ymin = -3.1
ground.gethit.ko.xmul = .67
ground.gethit.ko.add = -2.4, -1.9
ground.gethit.ko.ymin = -6.1
walk.up = 1.123456789, 2, 3

[Movement]
airjump.num = 2
airjump.height = 36.5
yaccel = .45
stand.friction = .86
stand.friction.threshold = 2.1
crouch.friction = .83
crouch.friction.threshold = .1
air.gethit.groundlevel = 26
air.gethit.groundrecover.ground.threshold = -21
air.gethit.groundrecover.groundlevel = 11
air.gethit.airrecover.threshold = -1.5
air.gethit.airrecover.yaccel = .36
air.gethit.trip.groundlevel = 16
down.bounce.offset = 1, 21
down.bounce.yaccel = .41
down.bounce.groundlevel = 13
down.friction.threshold = .06
down.gethit.offset = 2, 3
jump.changeanim.threshold = 5

[Constants]
vg.pin.common = 7
default.attack.lifetopowermul = .25
vg.own = 1.23456789
`

// vgConstFixture is every file of the fixture, by name.
func vgConstFixture(t *testing.T) map[string]string {
	t.Helper()
	rows := vgConstRows()
	var st, vars strings.Builder
	st.WriteString("; Written by vg_constants_test.go (probe 27): change the test, not this file. Every tick, each constant\n" +
		"; const() reads from a character, of the character itself and of its enemy, in var() for an int and fvar() for a float.\n" +
		"[Statedef -2]\n")
	var vs []string
	for _, r := range rows {
		k := "fv"
		if r.Int {
			k = "v"
		}
		for _, who := range []struct {
			pre string
			idx int
		}{{"", r.Own}, {"enemy, ", r.Enemy}} {
			fmt.Fprintf(&st, "\n[State -2, %s%s]\ntype = VarSet\ntrigger1 = 1\nignorehitpause = 1\n%s = %d\nvalue = %sconst(%s)\n",
				who.pre, r.Name, k, who.idx, who.pre, r.Name)
			if r.Int {
				vs = append(vs, strconv.Itoa(who.idx))
			} else {
				vs = append(vs, "f"+strconv.Itoa(who.idx))
			}
		}
	}
	// var(99): langonly.st's, which no compile should take (vgconst-lang.def)
	vs = append(vs, "99")
	vars.WriteString(strings.Join(vs, ","))
	// Bola's [Data], [Size], [Velocity] and [Movement], as its cns file writes them
	b, err := os.ReadFile(filepath.Join("..", "..", "chars", "bola-v1.1", "prog", "bola.cns"))
	if err != nil {
		t.Fatal(err)
	}
	var bola strings.Builder
	bola.WriteString("; Bola's [Data], [Size], [Velocity] and [Movement], copied from chars/bola-v1.1/prog/bola.cns by\n" +
		"; vg_constants_test.go (probe 27).\n")
	keep := false
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if m := regexp.MustCompile(`^\s*\[([^\]]*)\]`).FindStringSubmatch(l); m != nil {
			switch strings.ToLower(strings.TrimSpace(m[1])) {
			case "data", "size", "velocity", "movement":
				keep = true
			default:
				keep = false
			}
		}
		if keep {
			bola.WriteString(l + "\n")
		}
	}
	def := func(name, cns, localcoord, version string) string {
		lc := ""
		if localcoord != "" {
			lc = "localcoord = " + localcoord + "\n"
		}
		return "; A synthetic fixture for probe 27, written for vibugen: " + name + ".\n[Info]\nname = \"vgconst\"\n" +
			"displayname = \"vgconst\"\nmugenversion = " + version + "\nauthor = \"vibugen\"\n" + lc +
			"\n[Files]\ncmd = vgconst.cmd\ncns = " + cns + "\nst = reader.st\nstcommon = common1.cns\nsprite = clean.sff\n" +
			"anim = vgconst.air\nsound = clean.snd\n"
	}
	return map[string]string{
		"reader.st":            st.String(),
		"vgconst.vars":         vars.String() + "\n",
		"full.cns":             vgConstFull,
		"empty.cns":            "; No constants: the engine's defaults (probe 27).\n",
		"bola.cns":             bola.String(),
		"vgconst.cmd":          "; A synthetic fixture for probe 27, written for vibugen.\n[Command]\nname = \"x\"\ncommand = x\ntime = 1\n\n[Statedef -1]\n",
		"vgconst.air":          "; A synthetic fixture for probe 27, written for vibugen. Sprite -1,-1 draws nothing.\n[Begin Action 0]\n-1,-1, 0,0, 10\n",
		"vgconst.def":          def("every key written, localcoord 640, 480, version 1.0", "full.cns", "640, 480", "1.0"),
		"vgconst-empty.def":    def("no key written, localcoord 320, 240, version 1.0", "empty.cns", "", "1.0"),
		"vgconst-empty640.def": def("no key written, localcoord 640, 480, version 1.0", "empty.cns", "640, 480", "1.0"),
		"vgconst-old.def":      def("no key written, localcoord 320, 240, version 04,14,2001", "empty.cns", "", "04,14,2001"),
		"vgconst-bola.def":     def("Bola's constants and version", "bola.cns", "", "04,14,2001"),
		"vgconst-lang.def": "; A synthetic fixture for probe 27, written for vibugen: [Files] and [en.Files] name different\n" +
			"; files, and only [en.Info] gives a localcoord.\n[Info]\nname = \"vgconst\"\ndisplayname = \"vgconst\"\n" +
			"mugenversion = 1.0\nauthor = \"vibugen\"\n\n[en.Info]\nlocalcoord = 640, 480\n\n" +
			"[Files]\ncmd = vgconst.cmd\ncns = empty.cns\nst = reader.st\nstcommon = common1.cns\nsprite = clean.sff\n" +
			"anim = vgconst.air\nsound = clean.snd\n\n" +
			"[en.Files]\ncmd = vgconst.cmd\ncns = full.cns\nst = langonly.st\nstcommon = common1.cns\nsprite = clean.sff\n" +
			"anim = vgconst.air\nsound = clean.snd\n",
		"langonly.st": "; A synthetic fixture for probe 27, written for vibugen: a state file only [en.Files] names, which\n" +
			"; IKEMEN GO's compiler does not read. It sets var(99) every tick.\n[Statedef -2]\n\n" +
			"[State -2, langonly]\ntype = VarSet\ntrigger1 = 1\nignorehitpause = 1\nv = 99\nvalue = 1\n",
	}
}

// TestConstFixture: the committed fixture is what vgConstFixture writes (VG_WRITE_FIXTURE=1 writes it).
func TestConstFixture(t *testing.T) {
	files := vgConstFixture(t)
	dir := vgConstDir
	write := os.Getenv("VG_WRITE_FIXTURE") != ""
	for n, want := range files {
		p := filepath.Join(dir, n)
		if write {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			t.Errorf("%s is not what vgConstFixture writes (VG_WRITE_FIXTURE=1 go test -run TestConstFixture)", n)
		}
	}
}

// vgIRConsts compiles a fixture .def under the checks' configuration and gives its IR constants by name.
func vgIRConsts(t *testing.T, def string, env ...string) (*ir.Constants, map[string]ir.Constant) {
	t.Helper()
	r, stderr, err := vgCompileIn(t, "testdata", def, env...)
	if err != nil {
		t.Fatalf("%s: %v\n%s", def, err, stderr)
	}
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	if irc.Constants == nil {
		t.Fatalf("%s: no constants in the IR", def)
	}
	by := map[string]ir.Constant{}
	for _, c := range irc.Constants.Values {
		by[c.Name] = c
	}
	return irc.Constants, by
}

func vgConstValue(c ir.Constant) float64 {
	if c.Int != nil {
		return float64(*c.Int)
	}
	return float64(*c.Float)
}

// TestConstantsLoaded: what the IR holds for the fixture, against what was read in IKEMEN GO v1.0.0 (Char.load,
// Char.initConstants, CharSize.init, CharVelocity.init, CharMovement.init) before the run. Under the checks'
// configuration the common constant file is testdata's, which sets vg.pin.common to 5.
func TestConstantsLoaded(t *testing.T) {
	env := vgPinEnv(t)
	at := func(def string) (*ir.Constants, map[string]ir.Constant) {
		return vgIRConsts(t, filepath.Join("..", vgConstDir, def), env...)
	}
	empty, e320 := at("vgconst-empty.def")
	_, e640 := at("vgconst-empty640.def")
	full, f640 := at("vgconst.def")
	_, old := at("vgconst-old.def")
	f32 := func(x float64) float64 { return float64(float32(x)) }
	expect := []struct {
		what  string
		got   ir.Constant
		want  float64
		scale bool
	}{
		// defaults, at 320 and scaled to 640 at load (Char.initConstants)
		{"empty320 size.ground.front", e320["size.ground.front"], 16, true},
		{"empty640 size.ground.front", e640["size.ground.front"], 32, true},
		{"empty320 size.ground.back", e320["size.ground.back"], 16, true},
		{"empty640 size.height", e640["size.height"], 120, true},
		{"empty640 movement.yaccel", e640["movement.yaccel"], f32(f32(0.44) * 2), true},
		{"empty640 velocity.air.gethit.groundrecover.y", e640["velocity.air.gethit.groundrecover.y"], -7, true},
		// a default the load does not scale
		{"empty640 movement.stand.friction", e640["movement.stand.friction"], f32(0.85), false},
		{"empty640 velocity.walk.fwd.x", e640["velocity.walk.fwd.x"], 0, true},
		{"empty320 data.life", e320["data.life"], 1000, false},
		{"empty320 data.fall.defence_mul", e320["data.fall.defence_mul"], f32(1 / f32(1.5)), false},
		// written values are not scaled
		{"full640 size.ground.front", f640["size.ground.front"], 18.25, true},
		{"full640 size.air.back", f640["size.air.back"], -0.5, true},
		{"full640 movement.yaccel", f640["movement.yaccel"], f32(0.45), true},
		{"full640 data.volume", f640["data.volume"], 20/2 + 256, false},
		// run and air jumps default to the jump velocities just read
		{"full640 velocity.runjump.fwd.x", f640["velocity.runjump.fwd.x"], f32(2.55), true},
		{"full640 velocity.airjump.back.x", f640["velocity.airjump.back.x"], f32(-2.6), true},
	}
	for _, x := range expect {
		if x.got.Name == "" {
			t.Errorf("%s: not in the IR", x.what)
			continue
		}
		if g := vgConstValue(x.got); math.Float64bits(g) != math.Float64bits(x.want) || x.got.Scaled != x.scale {
			t.Errorf("%s = %v (scaled %v), want %v (scaled %v)", x.what, g, x.got.Scaled, x.want, x.scale)
		}
	}
	// the character's [Constants] over the common file's, over the engine's defaults
	for k, want := range map[string]float32{"vg.pin.common": 7, "default.attack.lifetopowermul": 0.25, "super.attack.lifetopowermul": 0} {
		if got, ok := full.Table[k]; !ok || float32(got) != want {
			t.Errorf("full table %s = %v, want %v", k, got, want)
		}
	}
	if got := empty.Table["vg.pin.common"]; got != 5 {
		t.Errorf("empty table vg.pin.common = %v, want the common file's 5", got)
	}
	if full.Localcoord != [2]int32{640, 480} || empty.Localcoord != [2]int32{320, 240} {
		t.Errorf("localcoord %v and %v", full.Localcoord, empty.Localcoord)
	}
	// no rule of the version changes them
	for n, c := range e320 {
		if o := old[n]; vgConstValue(o) != vgConstValue(c) {
			t.Errorf("%s: %v under 1.0, %v under 04,14,2001", n, vgConstValue(c), vgConstValue(o))
		}
	}
	// a .def's language sections: Char.load takes [en.Info] and [en.Files], the compiler only the plain [Files]
	langConsts, lang := at("vgconst-lang.def")
	if langConsts.Localcoord != [2]int32{640, 480} || vgConstValue(lang["data.life"]) != 1234 {
		t.Errorf("vgconst-lang: localcoord %v, data.life %v; want [en.Info]'s 640 and [en.Files]' full.cns's 1234",
			langConsts.Localcoord, vgConstValue(lang["data.life"]))
	}
	r, stderr, err := vgCompileIn(t, "testdata", filepath.Join("..", vgConstDir, "vgconst-lang.def"), env...)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	for _, s := range r.Character.States {
		if strings.HasSuffix(s.File, "langonly.st") {
			t.Errorf("vgconst-lang: state %d compiled from langonly.st, which only [en.Files] names", s.No)
		}
	}
	if len(e320) != len(vgCharConsts) {
		t.Errorf("%d constants in the IR, %d in vgCharConsts", len(e320), len(vgCharConsts))
	}
}

// vgTraceVars reads a trace's last V line of a slot: index -> its value as written ("i" for var, "fi" for fvar).
func vgTraceVars(t *testing.T, trace string, slot int) map[string]string {
	t.Helper()
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	var last []string
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) > 3 && f[0] == "V" && f[2] == strconv.Itoa(slot) {
			last = f[3:]
		}
	}
	out := map[string]string{}
	for _, kv := range last {
		if i := strings.IndexByte(kv, '='); i > 0 {
			out[kv[:i]] = kv[i+1:]
		}
	}
	return out
}

// TestConstantsAgainstOracle compares the IR's constants with what const() gave in IKEMEN GO v1.0.0 (probe 27):
// VG_ORACLE_RUN names the run folder the traces were made under (the pin), VG_CONST_TRACES the folder holding them.
// Each side's own constants are the IR's; its enemy's are the enemy's IR value times the read-time factor for a
// scaled one, computed in float32 as run_const computes it under the pin's game width.
func TestConstantsAgainstOracle(t *testing.T) {
	run, traces := os.Getenv("VG_ORACLE_RUN"), os.Getenv("VG_CONST_TRACES")
	if run == "" || traces == "" {
		skipOrFail(t, "VG_ORACLE_RUN and VG_CONST_TRACES: probe 27's run folder and traces (oracle/probes/p27-constants.md)")
	}
	// the run folder is the engine's, under the pin; the states' stand-in is the tests' own (states do not change
	// the constants)
	abs := func(p string) string {
		a, err := filepath.Abs(p)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	env := []string{"VG_TEST_ENGINE=" + run, "VG_TEST_CONFIG=" + abs("../../oracle/config/config.ini"),
		"VG_TEST_DROP=data/system.zss", "VG_TEST_STCOMMON=" + abs("testdata/stcommon/common1.cns")}
	gameWidth := float32(1280) // the pin's: IKEMEN GO's default, not overridden by oracle/config/config.ini
	matches := []struct{ trace, p1, p2 string }{
		{"p27a.trace", "vgconst.def", "vgconst-empty.def"},
		{"p27b.trace", "vgconst-empty640.def", "vgconst-old.def"},
		{"p27c.trace", "vgconst-bola.def", "vgconst-empty.def"},
		{"p27d.trace", "vgconst-lang.def", "vgconst-empty.def"},
	}
	rows := vgConstRows()
	checked := 0
	for _, m := range matches {
		var consts [2]*ir.Constants
		for i, d := range []string{m.p1, m.p2} {
			consts[i], _ = vgIRConsts(t, filepath.Join(run, "chars", "vgconst", d), env...)
		}
		localscl := func(c *ir.Constants) float32 {
			lc := float32(c.Localcoord[0]) / (gameWidth / 320)
			return 320 / lc
		}
		for slot := 0; slot <= 1; slot++ { // the trace's slots: 0 is P1, 1 is P2
			own, enemy := consts[slot], consts[1-slot]
			vars := vgTraceVars(t, filepath.Join(traces, m.trace), slot)
			if vars["99"] != "0" {
				t.Errorf("%s slot %d: var(99) = %s: langonly.st was compiled", m.trace, slot, vars["99"])
			}
			byName := map[string]ir.Constant{}
			for _, c := range own.Values {
				byName["own "+c.Name] = c
			}
			for _, c := range enemy.Values {
				byName["enemy "+c.Name] = c
			}
			for _, r := range rows {
				for _, who := range []struct {
					w   string
					idx int
					c   *ir.Constants
				}{{"own", r.Own, own}, {"enemy", r.Enemy, enemy}} {
					key := strconv.Itoa(who.idx)
					if !r.Int {
						key = "f" + key
					}
					got, ok := vars[key]
					if !ok {
						t.Errorf("%s slot %d: no %s in the trace", m.trace, slot, key)
						continue
					}
					var want float64
					if r.Table {
						v, ok := who.c.Table[r.Name]
						if !ok {
							want = 0 // not in the table: IKEMEN GO's lookup gives 0
						} else {
							want = float64(v)
						}
					} else {
						c := byName[who.w+" "+r.Name]
						want = vgConstValue(c)
						if c.Scaled && who.w == "enemy" {
							// (320 / c.localcoord) / oc.localscl, c the owner, oc the reader
							lc := float32(who.c.Localcoord[0]) / (gameWidth / 320)
							want = float64(float32(want) * ((320 / lc) / localscl(own)))
						}
					}
					if r.Int {
						if g, err := strconv.ParseInt(got, 10, 64); err != nil || float64(g) != want {
							t.Errorf("%s slot %d %s const(%s) = %s, the IR gives %v", m.trace, slot, who.w, r.Name, got, want)
						}
					} else {
						g, err := strconv.ParseFloat(got, 64)
						if err != nil || math.Float32bits(float32(g)) != math.Float32bits(float32(want)) {
							t.Errorf("%s slot %d %s const(%s) = %s, the IR gives %v", m.trace, slot, who.w, r.Name, got, float32(want))
						}
					}
					checked++
				}
			}
		}
	}
	t.Logf("constants compared with IKEMEN GO's run: %d", checked)
}

// TestConstAudit: every const() opcode is a character constant (vgCharConsts, from run_const) or one of the kinds
// listed here, which read something else; and every const() name MUGEN documents is a character constant or a table
// lookup listed here. A character constant run_const reads in a way charConsts does not take (as TeamMode's flag was
// missed by the first trigger audit) fails here.
func TestConstAudit(t *testing.T) {
	notChar := map[string]string{
		"const_constants": "the constants table (Constants.Table)", "const_stage_constants": "the stage's",
		"const_gameoption": "the game's options", "const_motifvar": "the motif's",
		"const_name": "the character's name, a string", "const_displayname": "the character's name, a string",
		"const_authorname": "the author's name, a string",
	}
	tableOnly := map[string]string{
		"movement.jump.changeanim.threshold": "no field in IKEMEN GO: const() looks it up in the table (docs/ikemen-vs-mugen.md)",
	}
	have := map[string]bool{}
	for _, c := range vgCharConsts {
		have[c.name] = true
	}
	for op, n := range vgTrigNames {
		if !strings.HasPrefix(op, "const_") || have[n.arg] || notChar[op] != "" ||
			strings.HasPrefix(op, "const_stagevar_") || regexp.MustCompile(`^const_p[2-8]name$`).MatchString(op) {
			continue
		}
		t.Errorf("%s (const(%s)) is neither a character constant nor a known other kind", op, n.arg)
	}
	for _, a := range vgMugenTrigs["Const"] {
		if !have[a] && tableOnly[a] == "" {
			t.Errorf("MUGEN's const(%s) is not a character constant", a)
		}
	}
}

// skipOrFail skips a check whose input is not here, or fails it under VG_REQUIRE=1: a full local run must not read a
// check that could not run as a pass.
func skipOrFail(t *testing.T, why string) {
	t.Helper()
	if os.Getenv("VG_REQUIRE") == "1" {
		t.Fatalf("VG_REQUIRE=1, and this check cannot run: %s", why)
	}
	t.Skip(why)
}
