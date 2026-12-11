//go:build go1.22

package cns

// The driver's five differences from the engine (plan 4.1), each with a check that fails without the driver's
// change. The fixtures are in testdata/driver: an engine folder of ours (engine), a working folder that is not the
// engine's (elsewhere) and synthetic characters (chars). The expected answers were written from IKEMEN GO's source
// before the checks were first run.

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"vibugen/compiler/ir"
)

const vgDrv = "testdata/driver"

func vgHasState(ch *vgCharacter, no int32) bool {
	for k := range ch.States {
		if ch.States[k].No == no {
			return true
		}
	}
	return false
}

// vgDriverRun compiles a fixture character from the engine folder, with the configuration named (none if empty).
func vgDriverRun(t *testing.T, dir, def, config string, env ...string) (*vgChildOut, string, error) {
	t.Helper()
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	env = append(env, "VG_TEST_ENGINE="+filepath.Join(dir, "engine"))
	if !filepath.IsAbs(config) {
		config = filepath.Join(dir, "engine", config)
	}
	env = append(env, "VG_TEST_CONFIG="+config)
	return vgCompileIn(t, filepath.Join(dir, "elsewhere"), filepath.Join(dir, "chars", def), env...)
}

func vgMustCompile(t *testing.T, dir, def, config string, env ...string) *vgCharacter {
	t.Helper()
	r, stderr, err := vgDriverRun(t, dir, def, config, env...)
	if err != nil {
		t.Fatalf("%s with %q: %v\n%s", def, config, err, stderr)
	}
	reAbs := regexp.MustCompile(`^([A-Za-z]:)?[/\\]`)
	for _, s := range r.Character.States {
		for _, c := range s.Controllers {
			if reAbs.MatchString(c.File) {
				t.Errorf("state %d: an absolute path is recorded: %s", s.No, c.File)
			}
		}
	}
	return r.Character
}

// vgOrigins gives each state's and each command's origin in the IR, as "state 100" or "command name".
func vgOrigins(t *testing.T, r *vgChildOut) map[string]string {
	t.Helper()
	var c ir.Character
	if err := json.Unmarshal(r.IR, &c); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, s := range c.States {
		out[fmt.Sprintf("state %d", s.No)] = s.Origin
		for _, k := range s.Controllers {
			if k.Origin != s.Origin && s.No >= 0 {
				t.Errorf("state %d: a controller from %s, the state from %s", s.No, k.Origin, s.Origin)
			}
		}
	}
	for _, m := range c.Commands {
		out["command "+string(m.Name)] = m.Origin
	}
	return out
}

func vgMustFail(t *testing.T, dir, def, config, want, notWant string, env ...string) {
	t.Helper()
	_, stderr, err := vgDriverRun(t, dir, def, config, env...)
	if err == nil {
		t.Fatalf("%s with %q compiled; want a failure naming %q", def, config, want)
	}
	if !strings.Contains(stderr, want) {
		t.Errorf("%s with %q: the failure does not say %q:\n%s", def, config, want, stderr)
	}
	if notWant != "" && strings.Contains(stderr, notWant) {
		t.Errorf("%s with %q: the failure says %q:\n%s", def, config, notWant, stderr)
	}
}

// The constants table: a [Statedef] numbered by a constant takes it from the character's [Constants] and from the
// configuration's common constants file, in any case.
func TestDriverConstants(t *testing.T) {
	ch := vgMustCompile(t, vgDrv, "kc/kc.def", "config-common.ini")
	for _, no := range []int32{1234, 4321} {
		if !vgHasState(ch, no) {
			t.Errorf("no state %d", no)
		}
	}
	vgMustFail(t, vgDrv, "kc/kc.def", "config-empty.ini", "StateDef constant not found: vg.common", "")
}

// The common files: the configuration's state and command files are compiled with the character; a ZSS state file
// is refused by name, whether the configuration names it or stcommon falls back to one.
func TestDriverCommonFiles(t *testing.T) {
	hasCmd := func(ch *vgCharacter, name string) bool {
		for _, c := range ch.Commands {
			if string(c.Name) == name {
				return true
			}
		}
		return false
	}
	r, stderr, err := vgDriverRun(t, vgDrv, "pc/pc.def", "config-common.ini")
	if err != nil {
		t.Fatalf("pc: %v\n%s", err, stderr)
	}
	// whose each file is: the configuration's common state and command files, the character's own
	o := vgOrigins(t, r)
	for k, want := range map[string]string{"state 9100": "configuration", "command vgcommon": "configuration",
		"state 100": "character"} {
		if o[k] != want {
			t.Errorf("%s: origin %q, want %q", k, o[k], want)
		}
	}
	ch := vgMustCompile(t, vgDrv, "pc/pc.def", "config-common.ini")
	if !vgHasState(ch, 9100) || !hasCmd(ch, "vgcommon") {
		t.Errorf("with the configuration: state 9100 %v, command vgcommon %v; want both", vgHasState(ch, 9100), hasCmd(ch, "vgcommon"))
	}
	ch = vgMustCompile(t, vgDrv, "pc/pc.def", "config-empty.ini")
	if vgHasState(ch, 9100) || hasCmd(ch, "vgcommon") {
		t.Errorf("with the lists emptied: state 9100 %v, command vgcommon %v; want neither", vgHasState(ch, 9100), hasCmd(ch, "vgcommon"))
	}
	vgMustFail(t, vgDrv, "pc/pc.def", "config-zss.ini",
		"data/vgcommon.zss is a ZSS file: the frontend compiles CNS state files only", "")
	vgMustFail(t, vgDrv, "pc/pc.def", "config-missing.ini", "data/missing.zss", "is a ZSS file")
	// the configuration as IKEMEN GO reads it (config.go; read, not run in the engine): the first value of a repeated
	// key, and keys that differ in case are two keys
	if ch := vgMustCompile(t, vgDrv, "pc/pc.def", "config-repeat.ini"); !vgHasState(ch, 9100) {
		t.Errorf("a repeated States key: the first value is not the one compiled")
	}
	vgMustFail(t, vgDrv, "pc/pc.def", "config-case.ini", "data/vgcommon.zss is a ZSS file", "")
	vgMustFail(t, vgDrv, "zc/zc.def", "config-empty.ini", "data/vgonly.cns.zss is a ZSS file", "")
}

// The lookup order of stcommon: beside the character, the engine's working folder, the motif's folder, the
// engine's data/; never the data/ of the folder the driver is run from. Each copy is removed in turn.
func TestDriverLookupOrder(t *testing.T) {
	dir := t.TempDir()
	if err := filepath.WalkDir(vgDrv, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(vgDrv, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
	copies := []struct {
		no   int32
		file string
	}{
		{9001, "chars/stc/vgstc.cns"},
		{9002, "engine/vgstc.cns"},
		{9003, "engine/data/vgmotif/vgstc.cns"},
		{9004, "engine/data/vgstc.cns"},
	}
	for _, c := range copies {
		ch := vgMustCompile(t, dir, "stc/stc.def", "config-common.ini")
		for _, o := range append(copies, struct {
			no   int32
			file string
		}{9009, "elsewhere/data/vgstc.cns"}) {
			if got := vgHasState(ch, o.no); got != (o.no == c.no) {
				t.Errorf("with %s the nearest copy: state %d is there: %v", c.file, o.no, got)
			}
		}
		if err := os.Remove(filepath.Join(dir, c.file)); err != nil {
			t.Fatal(err)
		}
	}
	vgMustFail(t, dir, "stc/stc.def", "config-common.ini", "vgstc.cns", "")
}

// The effect-pack prefixes: anim and sparkno take the character's own pack's prefix and the configuration's.
func TestDriverEffectPrefixes(t *testing.T) {
	ch := vgMustCompile(t, vgDrv, "fxc/fxc.def", "config-common.ini")
	s := vgStateOf(t, ch, 100)
	// each parameter that takes a prefix, as "name prefix value"
	var got []string
	for _, c := range s.Controllers {
		for _, p := range c.Params {
			if p.Name != "anim" && !strings.HasSuffix(p.Name, "sparkno") {
				continue
			}
			var text, expr string
			for _, v := range p.Values {
				if v.Text != nil {
					text = string(*v.Text)
				} else {
					expr = v.Expr.String()
				}
			}
			got = append(got, p.Name+" "+text+" "+expr)
		}
	}
	want := regexp.MustCompile(`^anim vq \S*100\S*; anim vr \S*101\S*; anim  \S*102\S*; sparkno vq \S*5\S*; ` +
		`guard.sparkno vr \S*6\S*; sparkno f \S*7\S*$`)
	if g := strings.Join(got, "; "); !want.MatchString(g) {
		t.Errorf("prefixes: %s", g)
	}
	vgMustFail(t, vgDrv, "fxc/fxc.def", "config-empty.ini", "Invalid data: vr101", "")
}

// The error tolerance: the engine's setting, which tolerates a second [Statedef] of a state in one file by
// skipping it. The child sets it off first, so only the driver's own setting lets the compile through.
func TestDriverErrorTolerance(t *testing.T) {
	ch := vgMustCompile(t, vgDrv, "dup/dup.def", "config-empty.ini", "VG_TEST_STRICT=1")
	if s := vgStateOf(t, ch, 9500); len(s.Controllers) != 1 {
		t.Errorf("state 9500 has %d controllers; want the first definition's one", len(s.Controllers))
	}
}

// The pin: the oracle's configuration, in an engine folder of ours that holds synthetic files where the release keeps
// its own. With no overlay its ZSS States entry is refused by name; the overlay removes it, and only a ZSS entry; a
// character's stcommon that ends at a ZSS file is refused unless the overlay names a CNS stand-in, which is used only
// there; the common files must match their hashes.
func TestDriverPin(t *testing.T) {
	pin, err := filepath.Abs("../../oracle/config/config.ini")
	if err != nil {
		t.Fatal(err)
	}
	stand, err := filepath.Abs(vgDrv + "/standin/vgstandin.cns")
	if err != nil {
		t.Fatal(err)
	}
	hashes := func(n string) string {
		a, err := filepath.Abs(vgDrv + "/engine/" + n)
		if err != nil {
			t.Fatal(err)
		}
		return "VG_TEST_HASHES=" + a
	}
	drop := "VG_TEST_DROP=data/system.zss"
	vgMustFail(t, vgDrv, "pc/pc.def", pin, "data/system.zss is a ZSS file: the frontend compiles CNS state files only", "")
	// a stand-in stands in for stcommon only, never for a States entry
	vgMustFail(t, vgDrv, "pc/pc.def", pin, "data/system.zss is a ZSS file", "", "VG_TEST_STCOMMON="+stand)
	assets := t.TempDir()
	r, stderr, err := vgDriverRun(t, vgDrv, "pc/pc.def", pin, drop, hashes("release.sha256"), "VG_TEST_ASSETS="+assets)
	if err != nil {
		t.Fatalf("pc under the pin, system.zss removed: %v\n%s", err, stderr)
	}
	// the configuration's common animations are merged into the character's (pc has none of its own)
	if b, err := os.ReadFile(filepath.Join(assets, "animations.json")); err != nil || !strings.Contains(string(b), `"no":9990`) {
		t.Errorf("assets: the common animation 9990 is not there (%v): %.200s", err, b)
	}
	if !strings.Contains(r.Overlay, "removed from States data/system.zss") {
		t.Errorf("the run does not name its overlay: %s", r.Overlay)
	}
	found := false
	for _, c := range r.Character.Commands {
		found = found || string(c.Name) == "vg common"
	}
	if !found {
		t.Errorf("the pin's common command file gave no command")
	}
	vgMustFail(t, vgDrv, "pc/pc.def", pin, "not in the configuration's States", "", "VG_TEST_DROP=data/missing.zss")
	vgMustFail(t, vgDrv, "pc/pc.def", pin, "not a ZSS file", "", "VG_TEST_DROP=data/common.cmd")
	vgMustFail(t, vgDrv, "pc/pc.def", pin, "data/common.cmd has SHA-256", "", drop, hashes("release-bad.sha256"))
	vgMustFail(t, vgDrv, "zc/zc.def", pin, "data/vgonly.cns.zss is a ZSS file", "", drop)
	r, stderr, err = vgDriverRun(t, vgDrv, "zc/zc.def", pin, drop, "VG_TEST_STCOMMON="+stand)
	if err != nil {
		t.Fatalf("zc with a stand-in: %v\n%s", err, stderr)
	}
	if !vgHasState(r.Character, 9300) || !strings.Contains(r.Overlay, "stood in for data/vgonly.cns.zss") {
		t.Errorf("zc with a stand-in: state 9300 %v; overlay %s", vgHasState(r.Character, 9300), r.Overlay)
	}
	if o := vgOrigins(t, r); o["state 9300"] != "overlay" || o["state 100"] != "character" || o["command vg common"] != "configuration" {
		t.Errorf("zc with a stand-in: origins of state 9300 %q, state 100 %q, command vg common %q",
			o["state 9300"], o["state 100"], o["command vg common"])
	}
	r, stderr, err = vgDriverRun(t, vgDrv, "stc/stc.def", pin, drop, "VG_TEST_STCOMMON="+stand)
	if err != nil {
		t.Fatalf("stc with a stand-in: %v\n%s", err, stderr)
	}
	if !vgHasState(r.Character, 9001) || vgHasState(r.Character, 9300) || !strings.Contains(r.Overlay, "not used") {
		t.Errorf("stc, whose stcommon is found as CNS: state 9001 %v, 9300 %v; overlay %s",
			vgHasState(r.Character, 9001), vgHasState(r.Character, 9300), r.Overlay)
	}
}

// The layering against the engine's own. IKEMEN GO rewrites the configuration file it runs with, with every setting
// as it merged them (oracle/run.sh). VG_ORACLE_RUN names an oracle run folder under the pin; the motif and the
// [Common] lists the driver reads from the pin over IKEMEN GO's defaults must be those the engine wrote, read from the
// engine's file alone. The run folder is not part of the repository, so without it the test is skipped.
func TestDriverLayeringAgainstOracle(t *testing.T) {
	run := os.Getenv("VG_ORACLE_RUN")
	if run == "" {
		skipOrFail(t, "VG_ORACLE_RUN: an oracle run folder made under the pin by oracle/run.sh")
	}
	pin, err := filepath.Abs("../../oracle/config/config.ini")
	if err != nil {
		t.Fatal(err)
	}
	ours, err := vgReadEngine("", pin, "", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(run, "vibugen", "config.ini"))
	if err != nil {
		t.Fatal(err)
	}
	engine := vgEngineFrom(vgIni(string(b)))
	for _, f := range []struct {
		name      string
		got, want any
	}{
		{"Motif", ours.Motif, engine.Motif}, {"States", ours.States, engine.States}, {"Cmd", ours.Cmd, engine.Cmd},
		{"Const", ours.Const, engine.Const}, {"Air", ours.Air, engine.Air}, {"Fx", ours.Fx, engine.Fx},
		{"Language", ours.Language, engine.Language},
	} {
		if !reflect.DeepEqual(f.got, f.want) {
			t.Errorf("%s: the driver reads %q, the engine wrote %q", f.name, f.got, f.want)
		}
	}
	t.Logf("Motif %s; States %v; Cmd %v; Const %v; Air %v; Fx %v", engine.Motif, engine.States, engine.Cmd,
		engine.Const, engine.Air, engine.Fx)
}
