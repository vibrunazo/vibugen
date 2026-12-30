# Probe 19: the Projectile clean-room fixture

Milestone 0 step 4, the Projectile fixture: `tests/synthetic-fixtures/vgproj`, with the shared art of
`compiler/fixtures` and IKEMEN GO's own common states.

## Set-up

`vgproj` against `vgproj` on vibugen's stage under the pin, no input. On the first tick P1 has control in round state
2 (A), its state -2 takes it into state 210, which fires projectile 5 (animation 1000, the 12x12 disc, hit box -6..6
around its axis) 30 in front and 40 up, at 4 a tick, one hit: damage 40, `pausetime` 6, 8, `ground.hittime` 10,
`animtype` light, high, no spark, its own sound 0,0. P1 goes back to state 0 at time 40. P2 stands in IKEMEN GO's state
0, 140 away, and does not guard.

```bash
VG_CHARS=tests/synthetic-fixtures/vgproj bash oracle/run.sh <release> <run folder> oracle/probes/p19.input <out> \
  -p1 vgproj/vgproj.def -p2 vgproj/vgproj.def
```

## Expected, written before the run

Read in IKEMEN GO's source: system.go (each tick: every character's turn, then `charUpdate`, which moves every
projectile, then the collision pass, then each character's and projectile's `tick()`; the trace after them); char.go
`Projectile.update`, `Projectile.tick`, `projClsnCheckSingle`, `System.clsnOverlap` (boxes that only touch overlap:
`<=`), the projectile hit (around line 13822) and `Char.tick`; `data/common1.cns.zss` state 5000. Positions are world
x; the camera does not move (nobody walks).

1. **A is tick 140**, as in probes 16 to 18.
2. **The projectile.** Made in P1's turn on A at P1's x plus 30 (-40), it moves 4 in that same tick's projectile
   update: its `P` line on tick A + k has x = -36 + 4k and y -40.
3. **Contact on tick A + 22.** Its right edge (x + 6) first reaches P2's left edge (70 - 12 = 58) when x is 52, after
   the move on A + 22; the collision pass then finds the overlap.
4. **On tick A + 22, the trace shows:** the projectile at 52; P2 in state 5000, move type H, shake time 8
   (`pausetime[1]`), life still 1000; P1 with no hitpause (a projectile's hit does not pause its owner).
5. **The projectile after the hit.** The hit sets its own hitpause to `pausetime[0]`, 6 (no -1 for a `mugenversion`
   1.0 character), and its `tick()` on the same tick counts it to 5 and counts its one hit off. While its hitpause
   lasts it does not move, and the removal checks wait for it: x stays 52 on ticks A + 22 to A + 27. On A + 28 its
   hitpause is 0, its hit animation (none given) removes it: no `P` line from A + 28.
6. **On tick A + 23** P2's life is 960 (the held damage, in its turn). P2's power rises by 24 (0.6 x 40) and P1's,
   the owner's, by 28 (0.7 x 40), in the same turns.
7. **P2's shake time** is 8 - k on tick A + 22 + k, and P2 is in state 5001 from A + 31 (the tick after it reads 0).
8. **P1** has no hitpause throughout, and is in state 0 with control on tick A + 40: its state's time is not held.

## Result (run 2026-12-10, stock IKEMEN GO v1.0.0, pin `db9ce63576cfbb4c`)

**Two expectations failed, both on what the stock trace can see of a projectile after its hit; everything about the
hit itself held** (`p19-check.py`: 6 of 8 checks).

Held:
- A was tick 140. The projectile's `P` line was x = -36 + 4k, y -40, on ticks 140 to 161.
- The hit landed on tick 162, A + 22, as computed from the boxes: P2 in state 5000, move type H, shake time 8, life
  1000; P1 with no hitpause.
- On 163 P2's life was 960, its power 24 and P1's 28. P2's shake time ran 8 to 0, and it was in 5001 from 171. P1 was
  in state 0 with control on 180, A + 40, never in hitpause.

**Failed: items 4 and 5, "the projectile at 52 on A + 22, frozen there to A + 27, gone from A + 28".** The trace has
no `P` line from tick 162: the last one is on 161, at 48. The reason is the observer, not (as far as this run can tell)
the engine: the tracer lists projectiles with Lua's `numProj` and `projVar`, and IKEMEN GO's `numProj` counts only
active ones (char.go `getMultipleProjs`, `p.isActive()`). The projectile's `tick()` on the contact tick turns it from
active to hit, so the stock trace loses it on the tick it hits. Whether it then stays frozen at 52 for its 6 ticks of
hitpause, as read, is beyond stock Lua. The headless build's observer lists live projectiles by id (its `J` lines);
item 5 is to be checked there, with the PalFX observer work, which rebuilds it.

`python oracle/probes/p19-check.py <out>/p19.trace` checks a trace; it fails items 4 and 5 on stock's trace.

**Item 5 on the headless build** (`spikes/s2`, its observer's `J` lines now list every projectile in the engine's
list with its state, remaining hitpause and position; the same run's `T`, `E`, `P` and `V` lines are identical to
stock's): **held**. Tick 161: active, x 48. Tick 162, the contact tick: `hit`, hitpause 5 (6 counted down once in that
tick's `tick()`), x 52. Ticks 163 to 167: `hit`, hitpause 4 to 0, x 52, frozen. From tick 168, A + 28: no `J` line.
The prediction as written held; only stock's trace could not show it.

**Open, for a fixture that can show them** (this one fires one projectile, at a target it hits, so it cannot without
changing what this run is): the tick a projectile cancelled by another stops having `P` lines, and the tick one that
leaves the screen does. The rule they would test is in `docs/tick-spec.md` section 9. Settled by probe 22
(`p22-projectile-trade-edge.md`), which held.

The trace `traces/p19-tev.trace` is the headless run's, whole: `TestProjectileProbesFirst` holds the runtime against it, in three forms.
