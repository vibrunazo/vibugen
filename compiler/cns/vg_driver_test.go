package main

// The driver's five differences from the engine (plan 4.1), each with a check that fails without the driver's
// change. The fixtures are in testdata/driver: an engine folder of ours (engine), a working folder that is not the
// engine's (elsewhere) and synthetic characters (chars). The expected answers were written from IKEMEN GO's source
// before the checks were first run.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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
	if config != "" {
		env = append(env, "VG_TEST_CONFIG="+filepath.Join(dir, "engine", config))
	}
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
	vgMustFail(t, vgDrv, "kc/kc.def", "", "StateDef constant not found: vg.common", "")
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
	ch := vgMustCompile(t, vgDrv, "pc/pc.def", "config-common.ini")
	if !vgHasState(ch, 9100) || !hasCmd(ch, "vgcommon") {
		t.Errorf("with the configuration: state 9100 %v, command vgcommon %v; want both", vgHasState(ch, 9100), hasCmd(ch, "vgcommon"))
	}
	ch = vgMustCompile(t, vgDrv, "pc/pc.def", "")
	if vgHasState(ch, 9100) || hasCmd(ch, "vgcommon") {
		t.Errorf("with no configuration: state 9100 %v, command vgcommon %v; want neither", vgHasState(ch, 9100), hasCmd(ch, "vgcommon"))
	}
	vgMustFail(t, vgDrv, "pc/pc.def", "config-zss.ini",
		"data/vgcommon.zss is a ZSS file: the frontend compiles CNS state files only", "")
	vgMustFail(t, vgDrv, "pc/pc.def", "config-missing.ini", "data/missing.zss", "is a ZSS file")
	vgMustFail(t, vgDrv, "zc/zc.def", "", "data/vgonly.cns.zss is a ZSS file", "")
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
	vgMustFail(t, vgDrv, "fxc/fxc.def", "", "Invalid data: vr101", "")
}

// The error tolerance: the engine's setting, which tolerates a second [Statedef] of a state in one file by
// skipping it. The child sets it off first, so only the driver's own setting lets the compile through.
func TestDriverErrorTolerance(t *testing.T) {
	ch := vgMustCompile(t, vgDrv, "dup/dup.def", "", "VG_TEST_STRICT=1")
	if s := vgStateOf(t, ch, 9500); len(s.Controllers) != 1 {
		t.Errorf("state 9500 has %d controllers; want the first definition's one", len(s.Controllers))
	}
}
