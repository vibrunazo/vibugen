# Probe 23: a Turns match, with and without `system.zss`

Open since probe 6 (`p6-common-states.md`): the pin keeps `data/system.zss` because its Turns life recovery is
MUGEN's behaviour and a character's `Life` reads it. That was read, not run.

## Set-up

`tests/synthetic-fixtures/vghit` (probe 18) on both sides; P2's side is a Turns team of two (`-tmode2 2`, P2 and P4,
both `vghit`). P1 starts with life 500, P2 with life 1. No input. Run twice on stock: as pinned, and with no common
states (`VG_STATES=`).

```bash
VG_CHARS=tests/synthetic-fixtures/vghit bash oracle/run.sh <release> <run folder> oracle/probes/p23.input <out> \
  -p1 vghit/vghit.def -p2 vghit/vghit.def -p4 vghit/vghit.def -tmode2 2 -p1.life 500 -p2.life 1
```

## Expected, written before the run

Read in IKEMEN GO's source: `data/system.zss` (the Turns life recovery), system.go (`timeRemaining`,
`timeElapsed`, the round timer counting only while `intro` is 0, and round setup, which gives a new Turns character
its starting life and leaves the winner's), `defaultConfig.ini` (`Turns.Recovery.Base` 0, `Turns.Recovery.Bonus`
27.5; round time 99 counts of 60 ticks, 5940), and char.go `lifeAdd` (healing is always absolute).

1. **Round 1.** P1 starts with life 500, P2 with 1. P1's attack hits P2 on tick 140 (as in probe 18) and KOs it.
2. **With `system.zss`, the recovery.** On the first tick of round state 4, P1, the winner, works out once
   V = round(1000 x 27.5 / 100 x R / 5940), where R is the time remaining, 5940 less the n ticks the timer ran before
   the KO stopped it: V is 275 if n is 10 or less, 274 if n is 11 to 32. From that tick its life rises by 3 a tick (the
   last step smaller), so the first round-state-4 tick shows 503 and the life reaches 500 + V after ceil(V / 3) ticks
   (92 for 275 or 274), then stays.
3. **Turn 2** starts with P1's life at 500 + V, not 1000: the winner keeps its life in Turns. P2's second character
   (P4) comes in with 1000.
4. **Without `system.zss`**, P1's life stays 500 through round state 4 and into turn 2. Everything else in round 1 up
   to round state 4 is the same as with it.

## Result (run 2026-12-10, stock)

**All four held.**

1. Round state 2 began on tick 140; P1's attack hit there, and round state 3 began on tick 142. The timer ran 2 ticks
   (n = 2), so V = 275.
2. With `system.zss`: round state 4 began on tick 1042 with P1 at 503, and its life rose by 3 a tick to 775 on tick
   1133 (92 ticks, the last step 2), then stayed.
3. Turn 2's first tick: P1 (id 56) at 775; P2's second character (id 58, in the tracer's player 2) at 1000.
4. Without `system.zss`: P1 stayed at 500 through round state 4 and began turn 2 at 500. Round 1 up to round state 4
   gave the same `T`, `E` and `P` lines in both runs. Round 2 began on frame 1432 in both, so the recovery fitted
   within the round's own wait at its end and did not lengthen it here.

**Seen on the way: a written replay covers one fight.** Both traces end on turn 2's first tick (frame 1432 of
1500): stderr says `Replay synchronization failed: replay sync marker not found from offset 91587`. Each `fight()`
calls `synchronize()` (system.go ~4018), which looks for a new sync marker with its seed (netplay.go 1143), and a
Turns team's next character starts a new fight. `oracle/driver/replay` writes one marker, so the oracle stops at the
end of the first fight. A Turns match traced past its first turn needs the writer to put a marker after the first
fight's last record, which means knowing where that fight ends (open.md).
