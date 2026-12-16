//go:build go1.22

package cns

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"vibugen/compiler/fixtures"
	"vibugen/compiler/ir"
)

// IKEMEN GO's compiler keeps global state, so each character is compiled in a child process: the test
// binary runs itself with VG_TEST_DEF set, and compiles through the package's API (ReadEngine, Compile). With
// VG_TEST_TWICE it then compiles again, which Compile must refuse.
func TestMain(m *testing.M) {
	if def := os.Getenv("VG_TEST_DEF"); def != "" {
		// VG_TEST_STRICT: errors the engine tolerates are refused until the driver sets the engine's setting
		if os.Getenv("VG_TEST_STRICT") != "" {
			sys.ignoreMostErrors = false
		}
		var drop []string
		if d := os.Getenv("VG_TEST_DROP"); d != "" {
			drop = strings.Split(d, ",")
		}
		engine, err := ReadEngine(os.Getenv("VG_TEST_ENGINE"), os.Getenv("VG_TEST_CONFIG"), os.Getenv("VG_TEST_HASHES"),
			drop, os.Getenv("VG_TEST_STCOMMON"))
		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(3)
		}
		res, err := Compile(def, engine, true)
		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(3)
		}
		if os.Getenv("VG_TEST_TWICE") != "" {
			_, err := Compile(def, engine, false)
			if err == nil || !strings.Contains(err.Error(), "one compile per process") {
				os.Stderr.WriteString(fmt.Sprintf("a second compile in one process: %v\n", err))
				os.Exit(4)
			}
		}
		r, eng := res.r, engine.e
		if dir := os.Getenv("VG_TEST_ASSETS"); dir != "" {
			WriteAssets(def, dir, engine)
		}
		c := vgChildOut{Overlay: eng.Overlay(), Character: r.Character, Stats: r.Stats, Diffs: r.Diffs, Compared: r.Compared, Tally: r.Tally,
			IRDiffs: r.IRDiffs, IRCompared: r.IRCompared, IRStats: r.IRStats, IR: r.IR, Scope: r.Scope}
		if r.IRErr != nil {
			c.IRErr = r.IRErr.Error()
		} else {
			var irc ir.Character
			if err := json.Unmarshal(r.IR, &irc); err != nil {
				os.Stderr.WriteString(err.Error() + "\n")
				os.Exit(3)
			}
			pool := make([]string, len(r.Character.StringPool))
			for i, x := range r.Character.StringPool {
				pool[i] = string(x)
			}
			c.IRTally = vgIRMutate(&irc, pool)
		}
		out, _ := json.Marshal(c)
		os.Stdout.Write(out)
		os.Exit(0)
	}
	vgInitOnce.Do(vgInitParams)
	os.Exit(m.Run())
}

type vgChildOut struct {
	Overlay    string
	Character  *vgCharacter
	Stats      vgStats
	Diffs      []string
	Compared   int
	Tally      map[string]*vgTally
	IRDiffs    []string
	IRCompared int
	IRErr      string
	IRStats    *vgLowerStats
	IRTally    map[string]*vgIRTally
	IR         json.RawMessage
	Scope      []ScopeUse
}

// vgPinEnv is the configuration the checks run under: the oracle's pin (oracle/config/config.ini) over IKEMEN GO's
// defaults, in an engine folder of ours that holds synthetic files where the release keeps its common files, checked
// by their hashes; and the overlay, which removes the pin's ZSS States entry and names our stand-in for the common
// states a character's stcommon names.
func vgPinEnv(t *testing.T) []string {
	t.Helper()
	abs := func(p string) string {
		a, err := filepath.Abs(p)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	return []string{"VG_TEST_ENGINE=" + abs("testdata/driver/engine"), "VG_TEST_CONFIG=" + abs("../../oracle/config/config.ini"),
		"VG_TEST_HASHES=" + abs("testdata/driver/engine/release.sha256"), "VG_TEST_DROP=data/system.zss",
		"VG_TEST_STCOMMON=" + abs("testdata/stcommon/common1.cns")}
}

// vgCompile runs the decoder on one character under the checks' configuration (vgPinEnv).
func vgCompile(t *testing.T, def string) *vgChildOut {
	t.Helper()
	r, stderr, err := vgCompileIn(t, "testdata", def, vgPinEnv(t)...)
	if err != nil {
		t.Fatalf("%s: %v\n%s", def, err, stderr)
	}
	return r
}

// vgCompileIn runs the decoder in a child process from the working folder dir, with the environment's
// VG_TEST_ENGINE, VG_TEST_CONFIG, VG_TEST_HASHES, VG_TEST_DROP, VG_TEST_STCOMMON, VG_TEST_STRICT and VG_TEST_ASSETS
// (a folder to write the assets to) given as key=value pairs, and checks what every compile must hold. A compile that fails returns its error and what it wrote.
func vgCompileIn(t *testing.T, dir, def string, env ...string) (*vgChildOut, string, error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^$")
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "VG_TEST_DEF="+def), env...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, stderr.String(), err
	}
	var r vgChildOut
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%s: %v", def, err)
	}
	for _, d := range r.Diffs {
		t.Errorf("round trip: %s", d)
	}
	if r.Compared == 0 {
		t.Errorf("no bytes compared")
	}
	for kind, n := range r.Tally {
		if n.Caught != n.Applied {
			t.Errorf("mutation %q: %d of %d caught", kind, n.Caught, n.Applied)
		}
	}
	// the IR: the same bytes from its names alone, and every change to what it says caught
	if r.IRErr != "" {
		t.Errorf("ir: %s", r.IRErr)
	}
	for _, d := range r.IRDiffs {
		t.Errorf("ir round trip: %s", d)
	}
	if r.IRCompared != r.Compared {
		t.Errorf("ir compared %d bytes, the decoder %d", r.IRCompared, r.Compared)
	}
	if st := r.IRStats; st != nil && (len(st.OpByProvenance) > 0 || st.Widths+st.Bits+st.CtrlByRunType+st.Unlettered > 0) {
		t.Errorf("ir lowering took from provenance: %s", st)
	}
	for kind, n := range r.IRTally {
		if n.Caught != n.Tried || n.Tried == 0 {
			t.Errorf("ir mutation %q: %d of %d caught", kind, n.Caught, n.Tried)
		}
	}
	if len(r.IRTally) == 0 && r.IRErr == "" {
		t.Errorf("no ir mutations tried")
	}
	return &r, stderr.String(), nil
}

func vgStateOf(t *testing.T, ch *vgCharacter, no int32) *vgState {
	t.Helper()
	for k := range ch.States {
		if ch.States[k].No == no {
			return &ch.States[k]
		}
	}
	t.Fatalf("no state %d", no)
	return nil
}

func vgParamOf(t *testing.T, ps []vgParam, name string) string {
	t.Helper()
	for _, p := range ps {
		if p.Name == name {
			var s []string
			for _, v := range p.Values {
				if v.Text != nil {
					s = append(s, string(*v.Text))
				} else {
					s = append(s, v.Expr.String())
				}
			}
			return strings.Join(s, ", ")
		}
	}
	t.Fatalf("no parameter %s", name)
	return ""
}

// The fixture holds one controller per shape the benchmark characters lack. The expected trees were
// written from reading IKEMEN GO's compiler before the fixture was first run.
func TestFixtureRT(t *testing.T) {
	r := vgCompile(t, filepath.Join("chars", "rt", "rt.def"))
	st := r.Stats
	if st.States != 4 || st.Controllers != 16 || st.Null != 2 || st.IndexGaps != 1 || st.IndexShared != 0 {
		t.Errorf("stats %+v", st)
	}
	// every loss the decoder closes occurs in the fixture, and the round trip catches each one
	for _, kind := range []string{"jsf8 dropped", "rdreset dropped", "rdreset added", "cond branches swapped",
		"sub-expression value lost", "dropped value lost", "jmp dropped", "jump form", "constant form",
		"null controller dropped", "parameters swapped", "persistent index", "string pool text"} {
		if n := r.Tally[kind]; n == nil || n.Applied == 0 {
			t.Errorf("mutation %q never applied", kind)
		}
	}
	// the fixture's command, then the thirteen of the configuration's common command file
	if cs := r.Character.Commands; len(cs) != 14 || string(cs[1].Name) != "vg common" {
		t.Errorf("%d commands", len(cs))
	}
	s := vgStateOf(t, r.Character, 200)
	if got := vgParamOf(t, s.Def, "ctrl"); got != "(and_then/8 1 (st_var 10 3))" {
		t.Errorf("first statedef header, ctrl = %s", got)
	}
	if len(s.Controllers) != 13 {
		t.Fatalf("state 200 has %d controllers", len(s.Controllers))
	}
	c := s.Controllers
	want := []struct {
		k       int
		trigger string
	}{
		{0, "(blor (st_var 1 5) 1)"},
		{1, "(or_else/end (jsf8/8 (animelemtime 2) (eq _ 0)) (or_else/end (jsf8/8 (animelemtime 2) (ge _ 1)) " +
			"(or_else/end (jsf8/8 (animelemtime 2) (lt _ 3)) (or_else/end (jsf8/8 (animelemtime 2) (ne _ 0)) " +
			"(or_else/end (jsf8/8 (animelemtime 2) (gt _ 0)) (jsf8/8 (animelemtime 2) (le _ 4)))))))"},
		{2, "(or_else/end (gt (enemy 0 => (rdreset (abs vel_x))) 0) (enemy 0 => (rdreset (ifelse (gt vel_x 0) 1 2))))"},
		{3, "(gt (root => (helper (nordrun 5 1) => life)) 0)"},
		{6, "(or_else/end (range_ii (var 1) 2 5) (blnot (range_ei (var 1) 2 5)))"},
		{8, "(cond/8/8 (gt (var 1) 2) (var 3) 4)"},
		{9, "(ex_isassertedchar #68719476736)"},
		{10, "(or_else/end (pop (st_var 1 1) 0) (var 2))"},
		{11, "(and_then/end (var 1) (jmp/end 1))"},
	}
	for _, w := range want {
		if got := c[w.k].Trigger.String(); got != w.trigger {
			t.Errorf("controller %d trigger\n got %s\nwant %s", w.k, got, w.trigger)
		}
	}
	if c[0].Type != "null" {
		t.Errorf("controller 0 is %s", c[0].Type)
	}
	if got := vgParamOf(t, c[2].Params, "value"); got != "(enemy 0 => (run (cond/8/8 (gt vel_x 0) 1 2)))" {
		t.Errorf("redirect reset value = %s", got)
	}
	if got := vgParamOf(t, c[3].Params, "value"); got != "(root => (target (nordrun 7 2) => (var (nordrun 3))))" {
		t.Errorf("two arguments value = %s", got)
	}
	if len(c[4].Params) < 2 || c[4].Params[0].Name != "x" || c[4].Params[1].Name != "y" ||
		vgParamOf(t, c[4].Params, "x") != "(st_var 20 1)" || vgParamOf(t, c[4].Params, "y") != "(st_var 21 2)" {
		t.Errorf("PosSet parameters %+v", c[4].Params)
	}
	if c[5].Persistent != 3 || c[5].PersistentIndex != 5 || c[5].IgnoreHitPause != -1 || !c[5].CtrlsIgnoreHitPause {
		t.Errorf("persistent controller %+v", c[5].vgBlock)
	}
	if s.Block.IgnoreHitPause != -1 {
		t.Errorf("state 200 block ignorehitpause %d", s.Block.IgnoreHitPause)
	}
	if got := vgParamOf(t, c[6].Params, "value"); got != "(range_ie (var 1) 2 5)" {
		t.Errorf("range value = %s", got)
	}
	if got := c[7].Trigger.String(); !strings.HasPrefix(got, "(and_then/32 (var 1) (add (add ") {
		t.Errorf("long group trigger = %.60s", got)
	}
	if got := vgParamOf(t, c[8].Params, "value"); !strings.HasPrefix(got, "(cond/32/32 (var 1) (add ") {
		t.Errorf("long cond value = %.60s", got)
	}
	if got := vgParamOf(t, c[9].Params, "flag"); got != "68719476736_int64" {
		t.Errorf("AssertSpecial flag = %s", got)
	}
	// the never-true controller took index 12 and was dropped
	if c[12].Persistent != 2147483647 || c[12].PersistentIndex != 13 {
		t.Errorf("persistent 0 controller %+v", c[12].vgBlock)
	}

	s = vgStateOf(t, r.Character, 201)
	if got := vgParamOf(t, s.Def, "ctrl"); got != "(bland 0 (st_var 9 2))" {
		t.Errorf("later statedef header, ctrl = %s", got)
	}
	if len(s.Controllers) != 1 || s.Controllers[0].Type != "null" || s.Controllers[0].Trigger != nil {
		t.Errorf("state 201 %+v", s.Controllers)
	}
	// a MUGEN character's second definition of a negative state, in a later file, is not kept
	s = vgStateOf(t, r.Character, -2)
	if len(s.Controllers) != 1 || vgParamOf(t, s.Controllers[0].Params, "index") != "40" {
		t.Errorf("state -2 %+v", s.Controllers)
	}
	s = vgStateOf(t, r.Character, -1)
	if len(s.Controllers) != 1 || s.Controllers[0].Trigger.String() != `(and_then/end (command "a") ctrl)` {
		t.Errorf("state -1 trigger %s", s.Controllers[0].Trigger)
	}
}

// Bola, with a stand-in for Elecbyte's common1.cns. The files bola.def names hold 27 null controllers
// (its folder holds 3 more, in items.sts, which bola.def does not load); the compiler drops one
// (trigger1 = 0, especial.sts state 1100), and the stand-in adds one. Nothing is outside the scope: Bola's seven
// uses beyond MUGEN 1.1's documentation (Explod's velocity, VarSet's sysvar(n) = ..., P in a Projectile's hitflag)
// are of keys the owner accepted (plan D11). Its AssertSpecial global flags are named as written, in the match's flag
// parameter: a name taken from the character flag with the same bit packs to the same bytes, so the round trip
// cannot see it.
func TestBola(t *testing.T) {
	r := vgCompile(t, filepath.Join("..", "..", "..", "chars", "bola-v1.1", "bola.def"))
	if r.Stats.Null != 27 || r.Stats.Unnamed != 0 {
		t.Errorf("stats %+v", r.Stats)
	}
	for _, u := range r.Scope {
		t.Errorf("scope: %s %s", u.State, u)
	}
	var irc ir.Character
	if err := json.Unmarshal(r.IR, &irc); err != nil {
		t.Fatal(err)
	}
	vgCheckHeaders(t, &irc)
	want := map[string]string{"intro.sts:56": "intro", "win.sts:49": "roundnotover", "win.sts:95": "nomusic"}
	for _, st := range irc.States {
		for _, c := range st.Controllers {
			for _, p := range c.Params {
				at := strings.ToLower(filepath.Base(c.File)) + ":" + strconv.Itoa(p.Line)
				n, ok := want[at]
				if !ok || c.Type != "AssertSpecial" {
					continue
				}
				delete(want, at)
				if v := p.Values; p.Name != "flag_g" || len(v) != 1 || v[0].Expr == nil || len(v[0].Expr.Flags) != 1 ||
					v[0].Expr.Flags[0] != n {
					b, _ := json.Marshal(p)
					t.Errorf("%s: want %s in flag_g, got %s", at, n, b)
				}
			}
		}
	}
	for at := range want {
		t.Errorf("%s: no AssertSpecial flag there", at)
	}
}

// ---- the lifter on hand-built bytecode

func vgAsm(t *testing.T, parts ...interface{}) []byte {
	t.Helper()
	var b []byte
	for _, p := range parts {
		switch p := p.(type) {
		case string:
			b = append(b, vgOpcode(p))
		case int:
			b = append(b, byte(p))
		case []byte:
			b = append(b, p...)
		default:
			t.Fatalf("asm %T", p)
		}
	}
	return b
}

func TestLiftShapes(t *testing.T) {
	i64 := make([]byte, 8)
	binary.LittleEndian.PutUint64(i64, 1<<40)
	nan := make([]byte, 4)
	binary.LittleEndian.PutUint32(nan, 0x7fc00001)
	cases := []struct {
		code []byte
		want string
	}{
		{vgAsm(t, "int8", 1, "jz8", 3, "pop", "int8", 2), "(and_then/8 1 2)"},
		{vgAsm(t, "int8", 1, "jnz8", 0, "pop", "int8", 2), "(or_else/end 1 2)"},
		{vgAsm(t, "int8", 1, "jz8", 5, "pop", "int8", 2, "jmp8", 3, "pop", "int8", 3), "(cond/8/8 1 2 3)"},
		{vgAsm(t, "int8", 2, "animelemtime", "jsf8", 3, "int8", 0, "eq"), "(jsf8/8 (animelemtime 2) (eq _ 0))"},
		{vgAsm(t, "int8", 1, "pop", "int8", 0), "(pop 1 0)"},
		{vgAsm(t, "int8", 1, "jmp8", 0), "(jmp/end 1)"},
		{vgAsm(t, "int64", i64), "1099511627776_int64"},
		{vgAsm(t, "float", nan), "nan_0x7fc00001"},
		{vgAsm(t, "int8", 0, "enemy", []byte{1, 0, 0, 0}, "vel_x"), "(enemy 0 => vel_x)"},
	}
	for _, c := range cases {
		n, err := vgLift(c.code, nil)
		if err != nil {
			t.Errorf("%v: %v", c.code, err)
			continue
		}
		if n.String() != c.want {
			t.Errorf("%v: got %s, want %s", c.code, n, c.want)
		}
		b, err := vgEncode(n)
		if err != nil || string(b) != string(c.code) {
			t.Errorf("%s: encoded %v (%v), compiled %v", c.want, b, err, c.code)
		}
	}
}

func TestTables(t *testing.T) {
	if bad := vgCheckFixes(); len(bad) > 0 {
		t.Errorf("hand fixes naming no opcode: %v", bad)
	}
	// IKEMEN GO ends some ranges of parameter ids with <type>_last, which shares the last parameter's value: it must not
	// name that parameter (AfterImage's ignorehitpause was decoded as "last"). VarRangeSet's last is a parameter.
	vgInitParams()
	for typ, ps := range vgParams {
		for id, name := range ps {
			if name == "last" && typ != "varRangeSet" {
				t.Errorf("%s parameter %d is named last", typ, id)
			}
		}
	}
}

// Shapes the lifter must refuse rather than guess at.
func TestLiftRefuses(t *testing.T) {
	for _, code := range [][]byte{
		vgAsm(t, "int8", 1, "jz8", 2, "int8", 2),                  // a conditional jump with no pop after it
		vgAsm(t, "int8", 1, "jz8", 9, "pop", "int8", 2),           // a jump past its range
		vgAsm(t, "int8", 1, "dup", "add"),                         // dup is never emitted
		vgAsm(t, "int8", 1, "rdreset"),                            // rdreset outside a redirect body's start
		vgAsm(t, "int8", 1, "int8", 2),                            // two values left
		vgAsm(t, "int8", 2, "animelemtime", "jsf8", 2, "int8", 0), // what jsf8 skips does not use the value
	} {
		if n, err := vgLift(code, nil); err == nil {
			t.Errorf("%v lifted as %s", code, n)
		}
	}
}

// vgAttach must refuse records that do not match the stored parameters one for one.
func TestAttachRefuses(t *testing.T) {
	ps := []vgParam{{ID: 1, Name: "a"}, {ID: 2, Name: "b"}}
	keys := []vgKeyLine{{name: "a", line: 3, kept: true}}
	if _, err := vgAttach(ps, []vgParamSrc{{id: 1, key: "a"}}, keys); err == nil {
		t.Error("one record for two parameters was accepted")
	}
	if _, err := vgAttach(ps, []vgParamSrc{{id: 2, key: "a"}, {id: 1}}, keys); err == nil {
		t.Error("records in another order were accepted")
	}
	src, err := vgAttach(ps, []vgParamSrc{{id: 1, key: "a"}, {id: 2}}, keys)
	if err != nil || ps[0].Key != "a" || ps[0].Line != 3 || ps[1].Key != "" || len(src) != 1 {
		t.Errorf("matching records: %v, %+v, %v", err, ps, src)
	}
}

// The oracle's synthetic fixture characters (tests/synthetic-fixtures), every .def of each folder, compile under the
// checks' configuration with the round trip, the IR's round trip and every mutation caught. ord supplies its own
// stcommon beside it. Each uses nothing outside the scope but the keys compiler/fixtures' ScopeAllowed lists for it,
// and uses each exact key listed, so the list holds what the fixtures use.
func TestSyntheticFixtures(t *testing.T) {
	defs, err := filepath.Glob(filepath.Join("..", "..", "tests", "synthetic-fixtures", "*", "*.def"))
	if err != nil || len(defs) == 0 {
		t.Fatalf("no fixtures (%v)", err)
	}
	listed := map[string]bool{}
	for _, def := range defs {
		name := filepath.Base(def)
		if name == "stage.def" { // the oracle's stage (tests/synthetic-fixtures/stage), not a character
			continue
		}
		listed[name] = true
		t.Run(name, func(t *testing.T) {
			r := vgCompile(t, filepath.Join("..", def))
			if len(r.Character.States) == 0 {
				t.Errorf("no states")
			}
			var irc ir.Character
			if err := json.Unmarshal(r.IR, &irc); err != nil {
				t.Fatal(err)
			}
			vgCheckHeaders(t, &irc)
			used := map[string]bool{}
			for _, u := range r.Scope {
				if u.State != "out" {
					continue
				}
				used[u.Key] = true
				if !fixtures.ScopeAllows(name, u.Key) {
					t.Errorf("scope: %s is outside the scope, and compiler/fixtures' ScopeAllowed does not list it", u)
				}
			}
			for _, k := range fixtures.ScopeAllowed[name] {
				if !strings.HasSuffix(k, "*") && !used[k] {
					t.Errorf("scope: ScopeAllowed lists %s, which this fixture no longer uses", k)
				}
			}
		})
	}
	for name := range fixtures.ScopeAllowed {
		if !listed[name] {
			t.Errorf("ScopeAllowed lists %s, which is no fixture", name)
		}
	}
}

// TestCompileOncePerProcess: a second Compile in one process is refused, since IKEMEN GO's compiler keeps global state
// (the plan's 4.1): the child compiles fx, then must be refused.
func TestCompileOncePerProcess(t *testing.T) {
	def := filepath.Join("..", "..", "..", "tests", "synthetic-fixtures", "fx", "fx.def")
	if _, stderr, err := vgCompileIn(t, "testdata", def, append(vgPinEnv(t), "VG_TEST_TWICE=1")...); err != nil {
		t.Errorf("%v\n%s", err, stderr)
	}
}

// vgCheckHeaders checks that each state's and controller's header in the IR is its file's line at its line number,
// trimmed as IKEMEN GO trims every line (SplitAndTrim): the [Statedef] or [State] line the frontend recorded. The IR's file paths are relative to the engine's
// folder, found here as the one folder they all resolve from.
func vgCheckHeaders(t *testing.T, ch *ir.Character) {
	t.Helper()
	dir := ""
	for _, d := range []string{"testdata", filepath.Join("testdata", "driver"), filepath.Join("testdata", "driver", "engine")} {
		all := true
		for _, st := range ch.States {
			if _, err := os.Stat(filepath.Join(d, st.File)); err != nil {
				all = false
				break
			}
		}
		if all {
			dir = d
			break
		}
	}
	if dir == "" {
		t.Fatalf("no folder all the IR's state files resolve from")
	}
	files := map[string][]string{}
	line := func(f string, n int) string {
		ls, ok := files[f]
		if !ok {
			b, err := os.ReadFile(filepath.Join(dir, f))
			if err != nil {
				t.Fatal(err)
			}
			ls = strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
			files[f] = ls
		}
		if n < 1 || n > len(ls) {
			return ""
		}
		return strings.TrimSpace(ls[n-1])
	}
	n := 0
	for _, st := range ch.States {
		if got, want := string(st.Header), line(st.File, st.Line); got != want {
			t.Errorf("state %d (%s:%d): header %q, the file has %q", st.No, st.File, st.Line, got, want)
		}
		for _, c := range st.Controllers {
			if got, want := string(c.Header), line(c.File, c.Line); got != want {
				t.Errorf("%s:%d: header %q, the file has %q", c.File, c.Line, got, want)
			}
			n++
		}
	}
	if n == 0 {
		t.Errorf("no controller to check")
	}
}

// TestIRFloatBits: the bytecode tells the two zeros apart, and so must the IR's JSON between the lift and the
// lowering back: each float, -0 among them, comes back with its bits.
func TestIRFloatBits(t *testing.T) {
	lower := newVgLowerer(nil)
	for _, bits := range []int64{0, 0x80000000, 1, 0x80000001, 0x3f800000, 0x7f800000, 0xff800000} {
		x, err := vgLiftNode(&vgNode{Op: "float", Imm: []int64{bits}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(x)
		if err != nil {
			t.Fatal(err)
		}
		var got ir.Node
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		n, err := lower.node(&got)
		if err != nil {
			t.Fatal(err)
		}
		if n.Op != "float" || len(n.Imm) != 1 || n.Imm[0] != bits {
			t.Errorf("%08x via %s became %s %x", bits, data, n.Op, n.Imm)
		}
	}
}
