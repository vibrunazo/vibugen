# Probe 2: does the replay's seed decide every random draw, and can another seed's draws be predicted?

The gate (plan section 11): "A changed seed gives the predicted different `Random` result in a traced field, and two
runs with the same seed are identical."

## Set-up

As probe 1, with the same inputs (`p1.input`, seed 12345) and `p2b.input` (the same inputs, seed 54321).

The traced field is each Bola's `var(3)`. Bola's `[Statedef -2]` runs `VarRandom` with `v = 3, range = 100` and
`trigger1 = 1`, so every tick each Bola draws once: `RandI(0, 100)` (bytecode.go, `varRandom.Run`), values 0 to 100.
Bola's intro state 190 also draws, once, at `Time = 0`: `191 + floor(random * .002)`, so `random` (`Rand(0, 999)`)
picks intro 191 or 192.

The generator, read in common.go: `Srand(seed)` at the fight's start (probe 1); `Random()` is the minimal standard
generator (`seed = 16807 * seed mod (2^31 - 1)`, Schrage's method); `Rand(min, max) = min + Random() / (IMax /
(max - min + 1) + 1)`. `oracle/driver/rng` is a port of it.

Stock Lua cannot read the generator's state: `getRandom()` draws, and nothing sets the seed. So the state is
not traced, and the plan's "the trace carries the generator's state" waits for the observation patch.

## Expected, written before the runs

1. **Two runs with seed 12345 give identical traces**, byte for byte. Every draw comes from `sys.randseed`,
   which the replay sets. Nothing else in the trace depends on the wall clock: `gameTime` comes from the replay's
   prematch time. (Read.)
2. **Every `var(3)` in the seed-12345 trace is a draw from the stream that seed gives.** `vgrng -fit` finds, for
   each value in tick order (P1 then P2 within a tick), the index of the draw it came from. I expect a regular
   pattern: two draws per tick, P1's then P2's, plus the two intro draws on tick 0. That would make the draw
   indices 2t+3 and 2t+4 if the intro draws come first. Who draws first within a tick depends on the entities' turn
   order (plan 7.1), which this probe does not check. The exact offsets are a guess.
3. **Seed 54321 is predicted, not just different.** `vgrng -seed 54321 -draws <indices from run 2>` gives the
   expected `var(3)` columns, written to `p2-predicted.txt` before the seed-54321 run. The run then matches on
   every tick, unless a draw count depends on an earlier random result. The intro branch (191 or 192) is the
   candidate: if the two intros draw differently, the prediction holds up to the first tick where the branches
   differ.

## Result (run 2026-12-10)

**1 held.** Two runs with seed 12345 gave byte-identical traces (180 ticks).

**2 held in substance, and my guess at the pattern was wrong.** Every `var(3)` in the seed-12345 run is a draw from
that seed's stream, but there are 8 draws per tick, not 2. Searching for a constant number of draws per tick
explained 122 of 178 ticks with 8 draws per tick, P1's draw at index 10 + 8t (0-based) and P2's four draws later.
Fitting each tick on its own, requiring P1's value and P2's four draws later to match together (a 1 in 10,000 chance
of a false match), placed every tick. On ticks 2 and 58 there is one more draw between P1's and P2's, and two more
in the tick. Those are the ticks where both Bolas' states reach time 2: intro state 191 from tick 0, and state 0
from tick 56. On them Bola's second `VarRandom` (`var(4)`, `trigger1 = time = 2`) draws after its `var(3)`. The
fitted draws (`p2-draws.txt`, 1-based) reproduce all 179 ticks. Tick 0 shows `var(3) = 0` for both players: no
draw had been stored by the time the tracer ran. What makes the other 6 draws per tick was not identified: Bola's own
`random` triggers in states -2 and -3 are candidates, and so is the engine.

**3 held exactly.** `p2-predicted.txt`, the values the fitted draws give seed 54321, was committed before the
seed-54321 run (commit d6fdb49). The run matched it on all 179 ticks, and it read `seed=54321`. Both intros went to
state 191 again, so the intro branch was not tested.

So the replay's seed decides every draw these traced fields show, and another seed's results can be predicted.
What the trace cannot yet carry is the generator's state itself: that needs the observation patch.

One mistake along the way: the first prediction file used 0-based draw indices where `vgrng -draws` counts from 1.
The self-check (the fitted draws must reproduce the seed-12345 run) caught it before the seed-54321 run.

## The seed in the trace's header (run 2026-12-10, stock and headless)

The gate asks that the trace carry the seed. `run.sh` now passes the seed the replay tool reports, and the tracer
writes it as `# seed <n>` under the pin. Rerun under the pin (`rerun-pin.md`: the second seed is 54328 there):

- Seed 12345, twice on stock: identical in full, header included (`# seed 12345`). On stock and on the headless
  build, every `T`, `E`, `P` and `V` line is the stored `traces/p1.trace`'s.
- Seed 54328, on stock and headless: `# seed 54328` in the header; both players' `var(3)` match
  `p2-predicted-pin.txt` on all 179 ticks, and on the headless build so does the generator's state (`G`). `var(3)`
  differs from the seed-12345 run's on 179 of 180 ticks.

