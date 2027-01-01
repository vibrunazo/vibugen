//go:build go1.22

package godot

import (
	"path/filepath"
	"testing"
)

// TestHelperProbe: probe 80 (oracle/probes/p80-helper.md) on the runtime in the three forms, an IKEMEN GO character and a MUGEN one of
// different localcoords, each as the one that has helpers (p80, p80x): every helper on every tick from the one it is made in to the one it
// ends in, with its variables, and with them where it is put, what it is held to, which states and keys it has, what a pause and its
// maker's end do to it, whose its explods and its palette effect are, and what the triggers and the redirects of all of them give. p80k: a
// round that ends with helpers there, and the next without them.
func TestHelperProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vghelp", "vghelpa.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vghelpa", "vghelpb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p80": {"vghelpa", "vghelpb"}, "p80x": {"vghelpb", "vghelpa"}, "p80k": {"vghelpa", "vghelpb"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestHelperProbeFirst: the probe that first read a helper, on the runtime in the three forms: 16 (oracle/probes/p16-clean-helper.md), one
// that walks for thirty ticks and ends.
func TestHelperProbeFirst(t *testing.T) {
	needGodot(t)
	ch, bc, err := compileChild(t, withCommon(t, "vghelper", "vghelper.def"))
	if err != nil {
		t.Fatal(err)
	}
	probeScenario(t, "p16", []string{"vghelper", "vghelper"}, map[string]*pushChar{"vghelper": {ch: ch, bc: bc, skip: commonSkip(t, ch)}}, -1)
}

// TestHelperHitProbe: probe 82 (oracle/probes/p82-helper-hits.md) on the runtime in the three forms, each of the pair as the one that has
// helpers (p82, p82x): what a helper hits, whose the hit, its power and its targets are, two blows on one tick, a helper that is hit, falls,
// dies, guards, is thrown, reverses and is reversed, a projectile that meets helpers, and one made in another's states. p82k: a round that
// a helper's blow ends. p82g: his player's blow and its on one tick, guarded, three times: the last two leave no life together.
func TestHelperHitProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vghblow", "vghblowa.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vghblowa", "vghblowb"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p82": {"vghblowa", "vghblowb"}, "p82x": {"vghblowb", "vghblowa"}, "p82k": {"vghblowa", "vghblowb"}, "p82g": {"vghblowa", "vghblowb"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestHelperShotProbe: probe 84 (oracle/probes/p84-helper-shots.md) on the runtime in the three forms, each of the pair as the one that has
// helpers (p84, p84x): whose a helper's projectile is and what it has of the helper, affectteam B and F of a blow and of a projectile,
// nojugglecheck, and what HitVel, PlayerIDExist, IsHomeTeam and GetHitVar(recovertime) say on every tick. p84k: a round that a blow of the
// loser's own helper ends. p87 (oracle/probes/p87-nothing-and-no-cost.md): PlayerIDExist of nothing, and that a blow with nojugglecheck
// leaves no cost for the next one.
func TestHelperShotProbe(t *testing.T) {
	needGodot(t)
	dir := filepath.Dir(withCommon(t, "vghshot", "vghshota.def"))
	chars := map[string]*pushChar{}
	for _, name := range []string{"vghshota", "vghshotb", "vghshotc"} {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	for run, players := range map[string][]string{"p84": {"vghshota", "vghshotb"}, "p84x": {"vghshotb", "vghshota"}, "p84k": {"vghshota", "vghshotb"},
		"p87": {"vghshotc", "vghshotc"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}
