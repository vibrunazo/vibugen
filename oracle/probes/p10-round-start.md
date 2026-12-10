# Probe 10: on the first tick, the states draw before state 5900 clears the variables

`draws.md` left one thing that did not fit: tick 0's states draw from the generator, yet the trace shows
`var(3) = 0` on tick 0. The orchestrator's reading is that common state 5900 runs at round start and resets the
variables. If so, "tick 0's states draw, then 5900 clears" is a fact about the first tick that the Godot runtime
has to copy.

## Set-up

The pin, vibugen's stage, `p1.input` (seed 12345), traced with `-vgvars 3,8`: a `V` line after each entity's `E`
line, with `var(3)` and `var(8)`. Bola's state -3 sets `var(8) = random` on every tick (`ss.sts:1945`, no trigger),
its first draw in a turn. Its state -2 then draws `var(3)` three times (`draws.md`).

## Expected, written before the run

Read in IKEMEN GO's `data/common1.cns.zss`, state 5900: `if roundsExisted = 0 { varRangeSet{value: 0};
varRangeSet{fvalue: 0} }`, then `changeState{value: 190}` in round 1. Each character starts the round in 5900. In a
character's turn the negative states run before the current state (char.go `actionRun`). A `ChangeState` in the
current state runs the new state at once.

So in each Bola's turn on tick 0:
1. state -3 draws `var(8)`;
2. state -2 draws `var(3)` three times;
3. state 5900 sets every variable to 0;
4. state 190 draws once for the intro (`191 + floor(random * .002)`).
P1 makes draws 1 to 5 and P2 draws 6 to 10.

1. **Tick 0: `var(3)` and `var(8)` are 0 for both players.**
2. **Tick 1: P1's `var(8)` is 333 and P2's is 983.** They are `Rand(0, 999)` of draws 11 and 15 of seed 12345's
   stream (`oracle/driver/rng`'s generator), the first draw of each turn.

Already seen, and consistent with the same order, so not a prediction: on vibugen's stage the intro draws are draw
5 (`Rand(0, 999)` = 11, so intro 191) for P1 and draw 10 (783, so 192) for P2. That matches the runs. On the
release's stage the music draw shifts both by one (51 and 333, both 191), which also matches.

## Result (run 2026-12-10)

1. **Held:** on tick 0, `var(3)` and `var(8)` are 0 for both players.
2. **Failed, through my misreading:** `var(8)` stays 0 on ticks 1 and 2. The controller at `ss.sts:1945` is
   `fv = 8`, so it sets the float variable `fvar(8)`. The decoder's listing said `varType = 1` and I read it as
   `var`. The draw it makes is the same.

**Follow-up, written before its run:** traced with `-vgvars 3,8,f8`, `fvar(8)` should be 0 on tick 0, and 333 (P1)
and 983 (P2) on tick 1. Those are expectation 2's numbers, now for the right variable.

**The follow-up held exactly.** `fvar(8)` is 0 for both players on tick 0, and 333 (P1) and 983 (P2) on tick 1. On
tick 2 it is 266 (P1, draw 19) and 238 (P2, draw 24). P2's draw is 24, not 23, because P1's `var(4)` draw on that
tick (state time 2) comes in between, as `draws.md` places it.

So on the first tick of a round, each character's negative states draw and set their variables. Then its current
state, 5900, sets every variable to 0 (`roundsExisted = 0`), and state 190 draws again for the intro. That is why
`var(3)` reads 0 on tick 0. The Godot runtime has to keep that order: the round-start reset comes after the negative
states of the same tick, not before the tick. (Read in common1.cns.zss and char.go; the draw counts and values are
run.)
