# Probe 26: two throws on the same tick

The engine's one draw site probe 25 did not reach (`draws.md`): when two throws of the same priority meet in one
collision pass, IKEMEN GO picks the one that lands with a draw.

## Set-up

`tests/synthetic-fixtures/vgthrow` against itself on vibugen's stage under the pin, seed 12345, no input, on the
headless build (for `G`) and on stock. On their first tick with control in round state 2 (A), both players enter state
280, move to 25 from the centre on their own sides (50 apart, so no push), and throw (`attr = S, NT`, no hitpause,
`p1stateno` 281, `p2stateno` 282), each throw's box reaching the other.

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vgthrow bash oracle/run.sh <release> \
  <run folder> oracle/probes/p26.input <out> -p1 vgthrow/vgthrow.def -p2 vgthrow/vgthrow.def
VG_CHARS=tests/synthetic-fixtures/vgthrow bash oracle/run.sh <release> <run folder> oracle/probes/p26.input <out stock> \
  -p1 vgthrow/vgthrow.def -p2 vgthrow/vgthrow.def
python oracle/probes/draw-count.py <out>/p26.trace 12345 140:1
```

`p26b.input` (seed 100000) runs the same way.

## Expected, written before the run

Read in IKEMEN GO's source: char.go `collisionDetection` (the getters in order of HitDef, then id: P1 first),
`hitDetectionPlayer`, `hittableByChar` (two HitDefs of the same priority, type Hit: a throw, whose `unhittabletime`
defaults to `pausetime` + 1 for a throw, against a HitDef with `hitonce`, which a throw has by default, sets the
getter's `atktmp` to -1 and lands if the attacker's `atktmp` is already -1, or else by `Rand(0, 1) == 1`), common.go
`Rand`, and `hitResultCheck` (`p1stateno`).

1. **A is tick 140**, and nothing draws before it: `G` reads 12345 through tick 139.
2. **Tick 140, 1 draw.** P1 is checked first, against P2's throw: P2's `atktmp` is still 1, so `Rand(0, 1)` is drawn.
   From 12345 the first draw is 207482415, below 2^30, so it gives 0: P2's throw does not land. Then P2 is checked
   against P1's throw: P1's `atktmp` is now -1, so it lands without a draw.
3. **P1's throw wins**: on tick 140, P1 is in state 281 and P2 in 282, move type H.
4. **No other draw** in the run: 1 in all. Stock's `T`, `E` and `P` lines are the same as the headless build's.

`python oracle/probes/draw-count.py <out>/p26.trace 12345 140:1` checks items 1, 2 and 4's count.

## Result (run 2026-12-10, headless and stock)

**All four held.** `G` read 12345 through 139; tick 140 made 1 draw and no other tick made any. On 140 P1 was in
state 281 (move type A) at x -25 and P2 in 282 (move type H) at 25. Stock and the headless build gave the same `T`, `E`
and `P` lines.

So the winner of two throws on one tick is the generator's: the first getter in the collision order (P1 here) wins
when the draw gives 0, which for a compiled character means the draw has to be made at this point of the collision
pass, in this order, for the same character to win.

## The other outcome: written before its run

`p26b.input` is the same with seed 100000, whose first draw is 1680700000, 2^30 or more, so `Rand(0, 1)` gives 1.

5. **Tick 140, 1 draw**, and P2's throw lands: P1, checked first, is hittable by P2's throw. Then P2 is checked
   against P1's throw: P2 has P1 as a target of its HitDef, so `hittableByChar` returns at once, without a draw, and
   `hitResultCheck` refuses P1's throw because P1 has been hit (`p1stateno` with the attacker hit). On tick 140 P2 is
   in 281 and P1 in 282, move type H. No other draw: `G` reads 100000 through 139.

`python oracle/probes/draw-count.py <out>/p26b.trace 100000 140:1`.

## The other outcome: result (run 2026-12-10, headless and stock)

**Held.** One draw, on tick 140; on 140 P2 was in 281 (move type A) and P1 in 282 (move type H). Stock and the headless
build gave the same `T`, `E` and `P` lines. So both branches of the trade ran: the draw decides which throw lands.
