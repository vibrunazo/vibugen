# Probe 22: a projectile cancelled by another, and one that leaves the screen

Open after probe 19 (`p19-clean-projectile.md`) and in `docs/tick-spec.md` section 9: on which tick each stops having
`P` lines, and when the engine removes it (the headless observer's `J` lines).

## Set-up

`tests/synthetic-fixtures/vgtrade` against itself on vibugen's stage under the pin, no input, on the headless build.
On its first tick with control in round state 2 (A), each player enters state 250 and fires projectile 1, 30 in front
and 40 up, at 4 a tick, one hit, toward the other; P1 also fires projectile 2, 150 up, over P2's head (P2's box reaches
64 up). The players stand still, so the camera rests at the stage's centre.

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vgtrade bash oracle/run.sh <release> \
  <run folder> oracle/probes/p22.input <out> -p1 vgtrade/vgtrade.def -p2 vgtrade/vgtrade.def
```

## Expected, written before the run

Read in IKEMEN GO's source: char.go `Projectile.tradeDetection` and `cancelHits` (two projectiles whose `Clsn2`
boxes overlap trade; at equal priority each loses its hit and, with none left, is flagged cancelled, with no
hitpause), `Projectile.update` (an active projectile starts its removal when, before it moves, its x is past the
screen's edge plus `edgebound`, 40; the screen's right edge is the camera's left edge plus the width, -160 + 320 = 160;
the stage-bound test, the camera's `XMax` 260 plus 40, comes later), and the removal that drops a projectile whose
animation never ends (its one element has time -1) in the same update, so that the prune after the updates takes it
out of the list (probe 19's hit did the same).

1. **A is tick 140** for both players.
2. **The two projectiles 1**, in the same tick's projectile update as they are made: P1's at x = -36 + 4k, P2's at
   x = 36 - 4k, y -40, on tick A + k, k = 0 to 7.
3. **They trade on tick A + 8.** Their boxes (-6 to 6 around each) first overlap at x -4 and 4: the collision pass
   cancels both. So neither has a `P` line from tick A + 8 (stock Lua lists active projectiles only); their `J` lines on
   A + 8 say `cancel`, hitpause 0, x -4 and 4.
4. **From tick A + 9** neither is in the engine's list: the next update gives each its cancel animation (none) and
   drops it. No `J` line for them.
5. **P1's projectile 2**: x = -36 + 4k, y -150, on tick A + k for k = 0 to 60 (x 204 on A + 60). On tick A + 61 its
   update finds its x, 204, past 200 before it moves: it starts its removal and is dropped in the same update. No `P`
   and no `J` line for it from tick A + 61.
6. **Nobody is hit**: both players' life stays 1000.

## Result (run 2026-12-10, stock and headless)

**All six held.** Stock and the headless build gave the same `T`, `E` and `P` lines (260, 520 and 77 lines); the `J`
lines are the headless build's.

1. A is tick 140 for both players.
2. The two projectiles 1 were at x -36 + 4k and 36 - 4k, y -40, from tick 140 to 147.
3. On tick 148 neither has a `P` line; their `J` lines say `cancel`, hitpause 0, x -4 and 4.
4. From tick 149 neither has a `J` line.
5. Projectile 2's last `P` and `J` lines are on tick 200, x 204, y -150 (61 `P` lines); none from tick 201.
6. Both players' life was 1000 on every tick.

So, for `docs/tick-spec.md`: a projectile cancelled by another is cancelled in the collision pass of the tick its box
first overlaps the other's, and is out of the engine's list by the next tick's prune; one past the screen's edge plus
`edgebound` at the start of its update is removed and out of the list in that same tick. Neither has a `P` line from
the tick its status leaves active.

The trace `traces/p22-tev.trace` is the headless run's, whole: `TestProjectileProbesFirst` holds the runtime against it, in three forms.
