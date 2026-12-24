//go:build go1.22

package godot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"vibugen/compiler/cns"
	"vibugen/compiler/fixtures"
	"vibugen/compiler/ir"
)

// ops, compiled once for the package's tests: IKEMEN GO's compiler keeps global state, so a process compiles one
// character. The engine, configuration and overlay are the cns package's tests' (vgPinEnv).
var (
	opsIR  *ir.Character
	opsBC  []byte // ops's states as IKEMEN GO's compiler emitted them (cns.Result.Bytecode)
	opsErr error
)

// testChild is the variable every child of this package's tests carries (childCmd). A child runs the one piece of
// work its other variables name and nothing else, and refuses to start a child of its own: no test can make children
// recurse (TestChildStartsNoChild). The kit's own test is the one child that runs a test, which starts Godot, not a
// child of this binary.
const testChild = "VG_TEST_CHILD"

// childCmd is this test binary as a child, running the tests run names (a -test.run pattern, "^$" for none) with env
// added to its environment. A child that calls it panics: a child of the tests starts no child.
func childCmd(run string, env ...string) *exec.Cmd {
	if os.Getenv(testChild) != "" {
		panic("a child of the backend's tests may not start a child of its own: " + strings.Join(env, " "))
	}
	cmd := exec.Command(os.Args[0], "-test.run="+run)
	common, err := filepath.Abs(filepath.Join("..", "..", "common", "vibugen-common.cns"))
	if err != nil {
		panic(err)
	}
	// vibugen's common file, the one whose states the scope check lets read MugenVersion
	cmd.Env = append(append(os.Environ(), testChild+"=1", "VG_VIBUGEN_COMMON="+common), env...)
	return cmd
}

func TestMain(m *testing.M) {
	if os.Getenv(testChild) != "" {
		switch {
		case os.Getenv("VG_EXPRS_CHILD") != "": // a compile, for compileChild
			os.Exit(exprsChild(os.Getenv("VG_EXPRS_CHILD"), os.Getenv("VG_EXPRS_OUT")))
		case os.Getenv("VG_BAKE_ONE") != "": // a benchmark character's bake, for TestBakeBenchmarkChars
			os.Exit(bakeOneChild(os.Getenv("VG_BAKE_ONE"), os.Getenv("VG_BAKE_OUT")))
		case os.Getenv("VG_ASSETS_CHILD") != "": // the cut's -assets writer, for TestBakeBenchmarkChars
			os.Exit(assetsChild(os.Getenv("VG_ASSETS_CHILD"), os.Getenv("VG_ASSETS_OUT")))
		case os.Getenv("VG_CHILD_TRIES_CHILD") != "": // TestChildStartsNoChild's child: it tries to start one
			_ = childCmd("^$").Run()
			os.Exit(0)
		case os.Getenv("VG_KIT_CHILD") != "": // TestKitCallerKilled's child runs that test, below
		default:
			fmt.Fprintln(os.Stderr, "a child of the backend's tests with no work named")
			os.Exit(2)
		}
	}
	opsIR, opsBC, _, opsErr = compile(filepath.Join("..", "..", "tests", "synthetic-fixtures", "ops", "ops.def"))
	if opsErr == nil {
		var anims []byte
		if anims, opsErr = bakeAnimations(filepath.Join("..", "..", "tests", "synthetic-fixtures", "ops", "ops.def")); anims != nil {
			bakedAnimations["ops"] = anims
		}
	}
	os.Exit(m.Run())
}

// bakedAnimations are the characters' animations as the baker writes them (EmitAnimations), by character name: a
// compile's child bakes them beside its IR (exprsChild), and project adds them to a project that holds the character,
// as the vibugen program writes them beside its code.
var (
	bakedAnimations   = map[string][]byte{}
	bakedAnimationsMu sync.Mutex
)

// bakeAnimations decodes def's animations as the program does (cns.DecodeAssets) and bakes them, or gives nil for a
// character with none.
func bakeAnimations(def string) ([]byte, error) {
	eng, err := engineForAssets()
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(def)
	if err != nil {
		return nil, err
	}
	a, err := cns.DecodeAssets(abs, eng)
	if err != nil {
		return nil, err
	}
	if len(a.Anims) == 0 {
		return nil, nil
	}
	return EmitAnimations(a.Anims, charName(def)), nil
}

// charName is the name the program gives a character: its .def's name, lower case.
func charName(def string) string {
	return strings.ToLower(strings.TrimSuffix(filepath.Base(def), filepath.Ext(def)))
}

// compile compiles def and gives its IR, its compiled bytes (cns.Result.Bytecode) and the decoded character
// (cns.Result.JSON), whose commands carry the order IKEMEN GO's compiler gave their steps.
func compile(def string) (*ir.Character, []byte, []byte, error) {
	abs := func(p string) string {
		a, err := filepath.Abs(p)
		if err != nil {
			panic(err)
		}
		return a
	}
	cnsData := filepath.Join("..", "cns", "testdata")
	eng, err := cns.ReadEngine(abs(filepath.Join(cnsData, "driver", "engine")),
		abs(filepath.Join("..", "..", "oracle", "config", "config.ini")),
		abs(filepath.Join(cnsData, "driver", "engine", "release.sha256")), []string{"data/system.zss"},
		abs(filepath.Join(cnsData, "stcommon", "common1.cns")))
	if err != nil {
		return nil, nil, nil, err
	}
	r, err := cns.Compile(abs(def), eng, false)
	if err != nil {
		return nil, nil, nil, err
	}
	if r.Failed() {
		return nil, nil, nil, fmt.Errorf("%s: the compile's checks failed", def)
	}
	// a use outside the scope fails the compile, as the vibugen program fails it, but where compiler/fixtures lists it
	for _, u := range r.Scope {
		if u.State == "out" && !fixtures.ScopeAllows(filepath.Base(def), u.Key) {
			return nil, nil, nil, fmt.Errorf("%s: %s is outside the scope (docs/scope-table.md), and compiler/fixtures' "+
				"ScopeAllowed does not list it for this fixture", def, u)
		}
	}
	var ch ir.Character
	if err := json.Unmarshal(r.IR, &ch); err != nil {
		return nil, nil, nil, err
	}
	return &ch, r.Bytecode, r.JSON, nil
}

func ops(t *testing.T) *ir.Character {
	t.Helper()
	if opsErr != nil {
		t.Fatal(opsErr)
	}
	return opsIR
}

// opsLeftOut are probe 12's rows whose trigger the runtime does not port yet, and why: their 14 controllers (each
// row's fvar and its ! twin) are left out of the comparison, and named here so the count cannot change unseen. Row
// 246, Pos x, joined the comparison with the camera (step 6), row 249, ScreenPos x, with the screen's triggers
// (step 6 stop C), rows 243 to 245, GetHitVar animtype, xveladd and guarded, with the hit's result (step 1c.1), and row
// 250, CameraPos x, with the pauses, whose fixture places its characters by it.
var opsLeftOut = map[int]string{
	235: "ProjContactTime", 236: "ProjGuardedTime", 237: "ProjHitTime", 238: "ProjCancelTime", 248: "HitVel x",
	252: "RootDist x", 253: "ParentDist x",
}

var rowHeader = regexp.MustCompile(`^\[State 1000, row (\d+)( not)?\]$`)

// opsSkip gives Options.Skip for the left-out rows, by the "file:line" Emit names a controller by.
func opsSkip(t *testing.T, ch *ir.Character) map[string]string {
	t.Helper()
	skip := map[string]string{}
	for _, st := range ch.States {
		for _, c := range st.Controllers {
			m := rowHeader.FindStringSubmatch(string(c.Header))
			if m == nil {
				continue
			}
			row, _ := strconv.Atoi(m[1])
			if why, ok := opsLeftOut[row]; ok {
				skip[fmt.Sprintf("%s:%d", filepath.Base(c.File), c.Line)] = "the trigger " + why + " is not ported yet"
			}
		}
	}
	if len(skip) != 2*len(opsLeftOut) {
		t.Fatalf("%d controllers found for the %d left-out rows, not %d", len(skip), len(opsLeftOut), 2*len(opsLeftOut))
	}
	return skip
}

// TestOpsRefusals: the backend refuses exactly the left-out rows' controllers, each for its trigger, and nothing
// else in ops.
func TestOpsRefusals(t *testing.T) {
	ch := ops(t)
	out, err := Emit(ch, "ops", Options{})
	if err != ErrRefused {
		t.Fatalf("Emit: %v, want ErrRefused", err)
	}
	skip := opsSkip(t, ch)
	got := map[string]bool{}
	for _, r := range out.Refusals {
		for _, l := range strings.Split(r, "\n") {
			at := strings.Fields(l)[0]
			why, ok := skip[at]
			if !ok {
				t.Errorf("refused, and not a left-out row: %s", l)
				continue
			}
			trig := strings.TrimSuffix(strings.TrimPrefix(why, "the trigger "), " is not ported yet")
			if !strings.Contains(l, "the trigger "+trig+", not ported yet") {
				t.Errorf("%s: refused for another reason than %s: %s", at, trig, l)
			}
			got[at] = true
		}
	}
	for at := range skip {
		if !got[at] {
			t.Errorf("%s: a left-out row's controller was not refused", at)
		}
	}
}

// TestOpsGolden writes ops's states with the left-out rows skipped, in the plain form (the golden files under
// testdata/ops) and in the fallback form, and lists the rows left out. VG_UPDATE_GOLDEN=1 rewrites the golden files.
func TestOpsGolden(t *testing.T) {
	ch := ops(t)
	skip := opsSkip(t, ch)
	var rows []int
	for r := range opsLeftOut {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	for _, r := range rows {
		t.Logf("left out: row %d (%s)", r, opsLeftOut[r])
	}
	out, err := Emit(ch, "ops", Options{Skip: skip})
	if err != nil {
		t.Fatalf("Emit: %v\n%s", err, strings.Join(out.Refusals, "\n"))
	}
	if len(out.Skipped) != len(skip) {
		t.Errorf("%d controllers skipped, want %d", len(out.Skipped), len(skip))
	}
	t.Logf("plain form: %d controllers; fallback form: %d", out.Plain, out.Fallback)
	golden(t, filepath.Join("testdata", "ops"), out.Files)
	noStale(t, filepath.Join("testdata", "ops"), out.Files)
	fb, err := Emit(ch, "ops", Options{Skip: skip, Fallback: true})
	if err != nil {
		t.Fatalf("Emit, fallback: %v\n%s", err, strings.Join(fb.Refusals, "\n"))
	}
	if fb.Plain != 0 || fb.Fallback != out.Plain+out.Fallback {
		t.Errorf("fallback form: %d plain and %d fallback controllers", fb.Plain, fb.Fallback)
	}
	if dir := os.Getenv("VG_EMIT_DIR"); dir != "" { // both forms, for a run outside the test
		for form, files := range map[string]map[string][]byte{"plain": out.Files, "fallback": fb.Files} {
			for p, b := range files {
				g := filepath.Join(dir, form, filepath.FromSlash(p))
				if err := os.MkdirAll(filepath.Dir(g), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(g, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func golden(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	update := os.Getenv("VG_UPDATE_GOLDEN") == "1"
	for p, b := range files {
		g := filepath.Join(dir, filepath.FromSlash(p))
		if update {
			if err := os.MkdirAll(filepath.Dir(g), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(g, b, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(g)
		if err != nil {
			t.Errorf("%s: %v (VG_UPDATE_GOLDEN=1 writes it)", p, err)
			continue
		}
		if !bytes.Equal(b, want) {
			t.Errorf("%s differs from its golden file %s", p, g)
		}
	}
}

// noStale fails on a file in dir, a folder of golden files only, that files does not hold: a golden file the backend
// no longer writes. VG_UPDATE_GOLDEN=1 removes it.
func noStale(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	update := os.Getenv("VG_UPDATE_GOLDEN") == "1"
	filepath.WalkDir(dir, func(g string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, g)
		if _, ok := files[filepath.ToSlash(rel)]; ok {
			return nil
		}
		if update {
			return os.Remove(g)
		}
		t.Errorf("%s: a golden file the backend no longer writes (VG_UPDATE_GOLDEN=1 removes it)", g)
		return nil
	})
}

// TestFloatLiterals: a folded float is written so that GDScript reads back exactly the float32 IKEMEN GO's fold
// gave. All the literals sit in one function, 0.0 and negative zero among them (GDScript keeps one constant for 0.0
// and -0.0 in a function), and each one's double bits are compared in Godot (through the kit, kit_test.go), in a
// project with the runtime copied in.
func TestFloatLiterals(t *testing.T) {
	vals := []float32{0.1, 1e-45, 16777217, 0.2, 0.3, 1.0 / 3, 3.4028235e38, -2.5, 5.6, 1e-4, 9.99999e15, 1e16,
		float32(math.Copysign(0, -1)), 0, 1e-38, 1.17549435e-38, float32(math.Inf(1)), float32(math.Inf(-1)), 0.0009765625,
		1024.75, -16777216, 9.100000381469727, -0.1, 7e14, 2e15, 1.5e-30}
	var body strings.Builder
	body.WriteString("func _initialize() -> void:\n\tfor x in [")
	for i, v := range vals {
		lit := floatLit(v)
		switch {
		case strings.HasPrefix(lit, "FLOAT_"):
			if f, err := floatOfName(lit); err != nil || math.Float32bits(f) != math.Float32bits(v) {
				t.Errorf("%v: named %s, which reads back as %v (%v)", v, lit, f, err)
			}
		case lit != "Support.NEG_ZERO":
			got, err := strconv.ParseFloat(strings.ReplaceAll(lit, "INF", "Inf"), 64)
			if err != nil || math.Float64bits(got) != math.Float64bits(float64(v)) {
				t.Errorf("%v: literal %s reads back as %v in Go", v, lit, got)
			}
		}
		if i > 0 {
			body.WriteString(", ")
		}
		body.WriteString(lit)
	}
	body.WriteString("]:\n\t\tprint(\"bits \", PackedFloat64Array([x]).to_byte_array().decode_u64(0))\n\tquit()\n")
	floats, err := floatVars(body.String())
	if err != nil {
		t.Fatal(err)
	}
	var gd strings.Builder
	gd.WriteString("extends SceneTree\n\nconst Support = preload(\"res://vibugen_runtime/core/support.gd\")\n\n" + floats +
		"\n" + body.String())
	t.Logf("written as: %v", func() (ls []string) {
		for _, v := range vals {
			ls = append(ls, floatLit(v))
		}
		return
	}())
	needGodot(t)
	dir := t.TempDir()
	if _, err := CopyRuntime(filepath.Join("..", "..", "runtimes", "godot", "vibugen_runtime"),
		filepath.Join(dir, "vibugen_runtime")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "project.godot"), []byte("config_version=5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lits.gd"), []byte(gd.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	b, code := runGodot(t, dir, "lits.gd", time.Minute)
	if code != 0 {
		t.Fatalf("godot: exit %d\n%s", code, b)
	}
	var got []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "bits ") {
			got = append(got, strings.TrimPrefix(l, "bits "))
		}
	}
	if len(got) != len(vals) {
		t.Fatalf("godot printed %d values for %d literals:\n%s", len(got), len(vals), b)
	}
	for i, v := range vals {
		u, _ := strconv.ParseInt(got[i], 10, 64)
		if uint64(u) != math.Float64bits(float64(v)) {
			t.Errorf("%v: GDScript reads %s as bits %016x, want %016x", v, floatLit(v), uint64(u),
				math.Float64bits(float64(v)))
		}
	}
}

// TestTriggerTypes: each ported trigger has the type scope-table.md gives it, and is not one that can be undefined.
func TestTriggerTypes(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "scope-table.md"))
	if err != nil {
		t.Fatal(err)
	}
	result := map[string]string{}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Split(l, "|")
		if len(f) < 5 {
			continue
		}
		name, second, third := strings.TrimSpace(f[1]), strings.TrimSpace(f[2]), strings.TrimSpace(f[3])
		if _, ok := result[name]; !ok {
			result[name] = third // the triggers table: | MUGEN | Opcodes | Result |
		}
		result[name+" "+second] = third // the arguments table: | Trigger | Argument | Result |
	}
	names := map[kind]string{kInt: "int", kFloat: "float", kBool: "bool"}
	for name := range flagTrigs {
		if result[name] != "bool" {
			t.Errorf("%s: scope-table.md gives %q, the backend bool", name, result[name])
		}
	}
	for key := range p2Trigs {
		if result[key] != "float, undefined" {
			t.Errorf("%s: scope-table.md gives %q, the backend float, undefined", key, result[key])
		}
	}
	for key, tr := range trigs {
		r, ok := result[key]
		if !ok {
			r, ok = result[strings.SplitN(key, " ", 2)[0]]
		}
		if !ok {
			t.Errorf("%s: not in scope-table.md", key)
			continue
		}
		if r != names[tr.k] {
			t.Errorf("%s: scope-table.md gives %q, the backend %s", key, r, names[tr.k])
		}
	}
	for key, a := range argTrigs {
		want := map[kind]string{kInt: "int", kBool: "bool"}[a.k]
		if a.undef || a.defined != "" { // undefined for an undefined argument, or where the entity's method says
			want += ", undefined"
		}
		if r := result[key]; r != want {
			t.Errorf("%s: scope-table.md gives %q, the backend %q", key, r, want)
		}
	}
}

// TestCopyRuntime: the runtime copied into a project is the same bytes, file for file.
func TestCopyRuntime(t *testing.T) {
	src := filepath.Join("..", "..", "runtimes", "godot", "vibugen_runtime")
	dst := t.TempDir()
	files, err := CopyRuntime(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("nothing copied")
	}
	uids := 0
	for _, f := range files {
		b, err2 := os.ReadFile(filepath.Join(dst, filepath.FromSlash(f)))
		if strings.HasSuffix(f, ".uid") { // written, not copied: the uid of the script's path in a project
			uids++
			if want := uidFile(runtimeRoot + strings.TrimSuffix(f, ".uid")); err2 != nil || !bytes.Equal(b, want) {
				t.Errorf("%s: %q, not %q (%v)", f, b, want, err2)
			}
			continue
		}
		a, err1 := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
			t.Errorf("%s: not the same bytes (%v, %v)", f, err1, err2)
		}
		if bytes.Contains(a, []byte("\r\n")) {
			t.Errorf("%s: CRLF in the runtime; .gitattributes keeps runtimes/ LF", f)
		}
	}
	if uids == 0 || uids != len(files)-uids-countNonScripts(files) {
		t.Errorf("%d uid files for %d files written", uids, len(files))
	}
	t.Logf("%d files written, %d of them uid files", len(files), uids)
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

// TestVMTables: the interpreter's table of opcodes and parameter ids is what the cut compiler's tables give.
// VG_UPDATE_GOLDEN=1 rewrites it.
func TestVMTables(t *testing.T) {
	golden(t, filepath.Join("..", "..", "runtimes", "godot", "vibugen_runtime"), map[string][]byte{"vm/opcodes.gd": VMTables()})
}

// countNonScripts counts the files of a copied runtime that are neither scripts nor shaders nor uid files.
func countNonScripts(files []string) int {
	n := 0
	for _, f := range files {
		if !needsUID(f) && !strings.HasSuffix(f, ".uid") {
			n++
		}
	}
	return n
}
