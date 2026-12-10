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

## Result

Not run yet.
