# Probe 57: vibugen's get-hit states 5000, 5001, 5010 and 5011 against IKEMEN GO's

Milestone 1c step 1, item b of the orchestrator's review of the first stop. vibugen's own states 5000 (standing,
shaking), 5001 (standing, knocked back), 5010 and 5011 (crouching), written new in `common/vibugen-common.cns` from
the description the orchestrator accepted, run in IKEMEN GO against the release's own (`data/common1.cns.zss`
464-546), before the runtime runs them. As probes 41 and 42: ours against stock, inside IKEMEN GO. Written before
any run.

## The fixture

`tests/synthetic-fixtures/vggh`: vghit's constants; P1's state -2 sends it, on game time 180 + 60k for k = 0 to 11,
into state 200 + k: move type A, a HitDef on its time 0 whose box reaches across the stage, then state 0 with control
on its time 30. The twelve HitDefs, all `attr = S, NA`, `damage = 20`, no fall, no y velocity:

| k | animtype | ground.type | slidetime | hittime | velocity | pausetime |
|---|---|---|---|---|---|---|
| 0, 6 | light | high | 6 | 10 | -3 | 8, 10 |
| 1, 7 | medium | high | 4 | 14 | -5 | 8, 6 |
| 2, 8 | hard | low | 8 | 12 | -2 | 8, 10 |
| 3, 9 | back | high | 5 | 10 | -4 | 8, 10 |
| 4, 10 | up | high | 5 | 10 | -4 | 8, 10 |
| 5, 11 | diagup | low | 5 | 10 | -4 | 8, 10 |

P2 holds down from tick 530 to the end (`p57a.input`, `p57b.input`): it stands for hits 0 to 5 and crouches for 6
to 11. Every get-hit action lasts two elements of 2 ticks, so AnimTime reaches 0 inside the knock-back states.
`vggh51` is the same character with the actions 5051 and 5052 added.

- **Run a**: vggh against vggh.
- **Run b**: vggh against vggh51 (P2 has 5051 and 5052).

Each run in four arms, as probe 42: stock and ours (`VG_STCOMMON=common/vibugen-common.cns`), each in stock IKEMEN GO
and in the headless build.

    VG_CHARS=tests/synthetic-fixtures/vggh [VG_STCOMMON=common/vibugen-common.cns] \
      [VG_ENGINE=spikes/s2/headless/headless.exe] bash oracle/run.sh <release> <run> oracle/probes/p57a.input <out> \
      -p1 vggh/vggh.def -p2 vggh/vggh.def        # run b: -p2 vggh/vggh51.def, p57b.input

## Expected, written before the run

Read in IKEMEN GO's `data/common1.cns.zss` 464-546 (to know what the states do; ours are written from the accepted
description, not converted) and probe 18's results (a hit lands in the collision pass, the same tick's `tick()` puts
the target in 5000, its shake counts down from the next tick, 5001 on the tick it reads 0).

**Predicted exactly:**
1. **Ours equals stock on every line**, in each of the four pairs (two runs, stock IKEMEN GO and headless), and stock
   IKEMEN GO equals the headless build on the T, E, P and V lines in each arm. Any difference becomes a named
   exception only through the orchestrator.
2. **Every attack hits**, on its tick 180 + 60k: P2 in 5000 (hits 0 to 5) or 5010 (6 to 11), move type H, on that
   tick; then 5001 or 5011; then back in state 0 (standing) or 11 (crouching) with control before the next attack.
   *Stock lines (E).*
3. **The animations P2 shows** in each hit (*stock lines, E*), the shaking one first and the knock-back one after:
   - standing: light 5000 then 5005; medium 5001 then 5006; hard, low 5012 then 5017; back 5030 then 5008; up 5030
     (run a) or 5051 (run b) then 5009; diagup, low 5030 (run a) or 5052 (run b) then 5020;
   - crouching: light 5020 then 5025; medium 5021 then 5026; hard 5022 then 5027; back 5030 then 5028; up 5030 or
     5051 then 5029; diagup 5030 or 5052 then 5030.
4. **P2's knock-back** (*headless lines, W*): on 5001's or 5011's first tick its x velocity is the HitDef's
   `ground.velocity`, times 0.6 a tick from the slide time on, 0 when the hit time is over.

**Recorded only:** the tick of each change of animation and of the end of each knock-back; DefenceMulSet's effect
(no traced line is known to read the defence multiplier).

**Plants**, each made in our file alone and run in the ours arm, headless; caught when any line differs from the ours
arm's reference. Predicted caught: 5000's base animation for a high hit swapped with a low one's; the 5051 branch
removed (run b only); 5001's HitVelSet removed; the knock-back's 0.6 made 0.5; the slide time compared with `>`, not
`>=`; 5001's +10 for a low hit removed; 5010's base 5020 made 5010; 5011's end in 11 made 0. Predicted to survive,
and so unchecked: the change of state type to A, and the shaking state's end in 5030 (no hit has a fall or a y
velocity: they belong to the falls). Recorded either way: DefenceMulSet removed; the shaking states' ChangeAnim to
their own animation after time 0 removed. Then the controller-deletion sweep of the four states over both runs.

**What the run settles:** that the four states vibugen writes do what IKEMEN GO's do for a hit with no fall, across
the six animation types, high and low, standing and crouching, with and without 5051 and 5052.

## Results

Run on 2026-12-16, after the page, the fixture and the inputs were committed (969f741), and after our four states
were written.

**1 held.** Ours equals stock on every line in all four pairs: stock IKEMEN GO 2,700 lines and headless 10,491 lines
in each run, 0 differ. Stock IKEMEN GO equals headless on the T, E, P and V lines in all four arms.

**2 held.** Every attack hit on its tick 180 + 60k. P2 was in 5000 or 5010 on that tick, then 5001 or 5011 on the
tick after the shake (10 ticks of shake, or 6 for the medium hits), and back in 0 or 11 with control before the next
attack.

**3 failed as written, against both arms alike**: on the ground, the back, up and diagup hits show the hard
animations (standing high 5002 then 5007; standing low 5012 then 5017; crouching 5022 then 5027), in both runs, with
or without 5051 and 5052. My reading missed `Char.gethitAnimtype` (char.go 7879-7891): GetHitVar(animtype) is the
HitDef's ground animation type, made hard (2) when that type is back or above and the hit has no y velocity. So
5000's and 5010's branches for 5030 and for 5051 and 5052 are reached only by a hit with a y velocity, which belongs
to the falls. Light, medium and hard held as predicted, standing and crouching.

**4 is headless and was compared between the arms only** (W lines, 0 differ).

**Plants** (`oracle/probes/stcommon-check.py`, probes p57a and p57b), each in our file alone, the ours arm headless:
- caught as predicted: 5000's high and low bases swapped (80 lines), 5001's HitVelSet removed (8,106), 0.6 made 0.5
  (3,060), the slide time with `>` (7,503), 5001's +10 for a low hit removed (16), 5010's base made 5010 (80), 5011's
  end made 0 (24);
- survived as predicted: the change to state type A, the shake's end always 5001 (no hit has a fall or a y velocity);
- the 5051 branch removed (run b) survived. The page predicted it caught; the reason is `gethitAnimtype`, above;
- recorded: DefenceMulSet removed survives (no traced line reads the defence multiplier); the ChangeAnim that holds
  the shaking animation after time 0, removed, is caught (94 lines): the animation runs on while the shake lasts and
  restarts each tick under that controller.

**The controller-deletion sweep** of every state each run enters. The four get-hit states, identical in both runs:
caught, every controller but these, which survive:
- 5000's and 5010's ChangeAnims for back, up and diagup: not reachable on the ground without a y velocity
  (`gethitAnimtype`);
- 5000's and 5010's airborne StateTypeSet: no fall, no y velocity;
- 5001's and 5011's DefenceMulSet: no traced line reads the multiplier;
- 5001's VelSet at HitOver: state 0, entered on the same tick, stops an x velocity under the stand friction
  threshold (3), and every standing knock-back has decayed under it by then. 5011's VelSet is caught: state 11 does
  not stop it at once.

These stay **unchecked** until a run reaches them (the falls, for the first two; a trace of the defence multiplier;
a standing hit whose hit time ends before its slide has slowed under 3).

## On the runtime, 2026-12-26

Both runs were made again with vibugen's common states as they are now, for probe 77, and stored whole as
`traces/p57a-tev.trace` and `p57b-tev.trace`. `TestGetHitProbe` plays them in the three forms from the round's start: 0
values differ. 5000's and 5010's second and third ChangeAnims, for back, up and diagup, run in neither, as the sweep above
says; the falls' runs have the second since, and the third, for a character with 5051 or 5052 of its own that is hit into the
air, has run nowhere (`docs/coverage.md`).
