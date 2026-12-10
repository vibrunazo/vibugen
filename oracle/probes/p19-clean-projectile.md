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

## Result

To be written after the run.
