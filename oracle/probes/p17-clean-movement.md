# Probe 17: the basic movement clean-room fixture

Milestone 0 step 4, the movement fixture: `tests/synthetic-fixtures/vgmove`, with the shared art of
`compiler/fixtures`. It has no states of its own: it walks and jumps through IKEMEN GO's common states
(`data/common1.cns.zss`, read to understand them) and the engine's own keys, on its own `holdfwd` and `holdback`
(the configuration's are blank) and its animations: jump start (40) 3 ticks, landing (47) 2 ticks.

## Set-up

`vgmove` against `vgmove` on vibugen's stage under the pin. `p17.input`: P1 holds forward (`R`) on records 150 to 169,
presses up (`U`) on record 190, and holds back (`L`) on records 250 to 259. P2 has no input. Ticks are the trace's;
record k is the input of tick k (tick-spec section 6).

```bash
VG_CHARS=tests/synthetic-fixtures/vgmove bash oracle/run.sh <release> <run folder> oracle/probes/p17.input <out> \
  -p1 vgmove/vgmove.def -p2 vgmove/vgmove.def
```

## Expected, written before the run

Read in IKEMEN GO's source (char.go `actionPrepare`, `actionRun`, `posUpdate`, `changeStateEx`; anim.go) and its
common states 0, 20, 40, 50 and 52. World x is the trace's `camx` plus `posx`. Values are float32, computed before
the run; positions are compared to 1e-3 (the trace's sum of two rounded values).

1. **Control.** P1 has control from tick 140, as `vghelper` did in probe 16: the same intro, the same common states.
2. **Walking forward.** On tick 150 the engine's keys (in `actionPrepare`, before the turn) change P1 to state 20,
   which runs in that tick's turn: it sets x velocity 2.4 (`holdfwd`), the position moves by it, and stand friction
   then multiplies the velocity by 0.85. So on ticks 150 to 169: state 20, world x = -70 + 2.4 (k + 1) for tick 150 + k
   (-67.6 on 150, -22.0 on 169), `velx` 2.04.
3. **Stopping.** On tick 170, nothing held, the brake changes P1 to state 0. Its velocity, 2.04, is not under the
   stand friction threshold (2), so state 0 keeps it: x moves once more, to -19.96, and `velx` is 1.734. On tick 171 it
   is under 2: state 0 sets it to 0, and x stays -19.96.
4. **The jump start.** On tick 190 the up key changes P1 to state 40, with animation 40 (3 ticks). Its `animTime` is
   -3, -2, -1 on ticks 190 to 192: state 40 on those ticks, still on the ground.
5. **Airborne.** On tick 193 `animTime` is 0: state 40 sets velocity (0, -8.4) and changes to 50, which runs at once.
   The position update then moves y by the velocity and gravity adds 0.44 to it. y on tick 193 is -8.4 (`vely` -7.96),
   on 194 -16.36, on 195 -23.88; the highest point is -84.4 on tick 212; the last tick in the air is 231 (y -1.56).
   x stays -19.96: a neutral jump.
6. **Landing.** On tick 232 y reaches the ground with the velocity downward: the engine changes P1 to state 52 after the
   position update, and state 52 runs at once (`c.minus` is 0 there): its time 0 sets y and y velocity to 0. So on
   tick 232: state 52, y 0, `vely` 0. Animation 47 (2 ticks) ends on tick 234: state 0, with control.
7. **Walking back.** On ticks 250 to 259 P1 holds back, with no enemy attacking (not in guard distance): state 20,
   x velocity -2.2 (`holdback`), world x = -19.96 - 2.2 (k + 1) for tick 250 + k (-41.96 on 259), `velx` -1.87.
8. **Stopping again.** On tick 260 the brake gives state 0, and -1.87 is under the threshold: state 0 sets the velocity
   to 0 at once. x stays -41.96: no slide, unlike item 3.
9. **P2** stays in state 0 at world x 70 throughout, from tick 140.

## Result (run 2026-12-10, stock IKEMEN GO v1.0.0, pin `3d745cc7a8baccdb`)

**All nine held**, every position and velocity to the float32 value computed before the run (`vely` and y to 1e-4,
x to 1e-3 as said). P1 had control from tick 140; walked in state 20 on ticks 150 to 169 from -67.6 to -22.0 with
`velx` 2.04; slid once to -19.96 on tick 170 (`velx` 1.734) and stopped on 171; was in state 40 on ticks 190 to 192
and in the air from 193 (y -8.4) to 231 (y -1.56), highest -84.4 on 212; landed in state 52 on 232 with y and `vely`
0, and was in state 0 with control on 234; walked back on 250 to 259 to -41.96 (`velx` -1.87) and stopped on 260 with
no slide. P2 stood at 70. The camera did not move: the walk stayed inside its bounds.

`p17-check.py` checks a trace against this page: `python oracle/probes/p17-check.py <out>/p17.trace`.
