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
	chars := compileAll(t, "vghshot", "vghshota", "vghshotb", "vghshotc")
	for run, players := range map[string][]string{"p84": {"vghshota", "vghshotb"}, "p84x": {"vghshotb", "vghshota"}, "p84k": {"vghshota", "vghshotb"},
		"p87": {"vghshotc", "vghshotc"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestTeamProbe: probe 88 (oracle/probes/p88-teams.md) from the round's start, in the three forms: who else is in the match (NumEnemy, the
// names, partner, TeamMode, AILevel), PowerMax, constants and the distances to a helper's player and maker, in two against two, in turns,
// and with both played by the engine: that one from the tick before the case, since until then the engine presses keys of its own, which the
// runtime leaves to the game. p91 (oracle/probes/p91-who-is-left.md): two against two again, of whom one begins with more power than he may
// have alone, and one dies.
func TestTeamProbe(t *testing.T) {
	needGodot(t)
	chars := compileAll(t, "vgteam", "vgteama", "vgteamb", "vgteamc", "vgteamd")
	for run, c := range map[string]struct {
		players, options []string
		seed             int
	}{
		"p88":  {[]string{"vgteama", "vgteamb", "vgteamc", "vgteamd"}, []string{"teams=1,1"}, -1},
		"p88t": {[]string{"vgteama", "vgteamb"}, []string{"teams=0,2"}, -1},
		"p91":  {[]string{"vgteama", "vgteamb", "vgteamc", "vgteamd"}, []string{"teams=1,1", "life=-1,-1,-1,1", "power=-1,3500"}, -1},
		"p88a": {[]string{"vgteama", "vgteamc"}, []string{"ai=2.9,5.7"}, 149}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenarioWith(t, run, c.players, chars, c.seed, "", c.options, nil)
		})
	}
}

// TestSmallProbe: probe 89 (oracle/probes/p89-small.md), the same way: GameMakeAnim, all that is asked of a sound, AttackDist, MoveHitReset,
// BindToTarget, TargetVelSet and a Statedef's velset with a third value of 0, each way about.
func TestSmallProbe(t *testing.T) {
	needGodot(t)
	chars := compileAll(t, "vgsmall", "vgsmalla", "vgsmallb")
	for run, players := range map[string][]string{"p89": {"vgsmalla", "vgsmallb"}, "p89x": {"vgsmallb", "vgsmalla"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestBlowAtShotProbe: probe 92 (oracle/probes/p92-blow-at-a-shot.md), each way about: a blow with P in its hitflag meets a projectile.
func TestBlowAtShotProbe(t *testing.T) {
	needGodot(t)
	chars := compileAll(t, "vgpblow", "vgpblowa", "vgpblowb")
	for run, players := range map[string][]string{"p92": {"vgpblowa", "vgpblowb"}, "p92x": {"vgpblowb", "vgpblowa"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// TestPictureProbe: probes 93 and 94 (oracle/probes/p93-pictures.md, p94-modifyexplod.md): AngleSet, AngleAdd, AngleDraw, Trans, EnvColor,
// ModifyExplod and an Explod's space, for a character of MUGEN 1.1, one from before 1.0 and one of IKEMEN GO's.
func TestPictureProbe(t *testing.T) {
	needGodot(t)
	chars := compileAll(t, "vgpic", "vgpica", "vgpicb", "vgpicc")
	for run, players := range map[string][]string{"p93": {"vgpica", "vgpicb"}, "p93x": {"vgpicb", "vgpica"}, "p93c": {"vgpicc", "vgpica"}} {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			probeScenario(t, run, players, chars, -1)
		})
	}
}

// compileAll compiles the characters of one fixture, with the common states, each by its name.
func compileAll(t *testing.T, fixture string, names ...string) map[string]*pushChar {
	t.Helper()
	dir := filepath.Dir(withCommon(t, fixture, names[0]+".def"))
	chars := map[string]*pushChar{}
	for _, name := range names {
		ch, bc, err := compileChild(t, filepath.Join(dir, name+".def"))
		if err != nil {
			t.Fatal(err)
		}
		chars[name] = &pushChar{ch: ch, bc: bc, skip: commonSkip(t, ch)}
	}
	return chars
}
