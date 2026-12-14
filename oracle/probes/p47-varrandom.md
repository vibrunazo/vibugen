# Probe 47: VarRandom with no range

Milestone 1b step 6, stop B's item e. Written before any IKEMEN GO run. The port of `VarRandom` (docs/port-map.md) has
been run only with a range of one value (Bola's state -2, `range = 100`, probe 43). The plan's section 11 lists
`VarRandom` with no range as ordinary in real characters and unchecked. This probe runs it.

## What IKEMEN GO does, read

- **The compiler** (`varRandom`, compiler_functions.go 4158-4175) stores `range` only when it is written.
- **The run** (`varRandom.Run`, bytecode.go 11373-11395) starts with `min, max = 0, 1000`. A written range replaces
  them. Then `Char.varSet(v, RandI(min, max))`.
- **The draw.** `RandI(0, 1000)` is `Rand(0, 1000)` (common.go 51-62: the bounds are in order and their difference is
  small). That is `0 + Random() / (IMax / 1001 + 1)`, a value from 0 to 1000 inclusive, and one step of the generator.
- **The index** `v` is an expression evaluated like any other: `v = var(1) + 12`, with var(1) 0, sets var(12).

## Set-up and runs

- **The fixture.** vgrand (`tests/synthetic-fixtures/vgrand`) is vgcommon with one state of its own. Command x enters
  state 1100, which stands for 60 ticks (time 0 to 59). On every tick it runs `VarRandom v = 10` with no range. On its
  tick 5 it runs a second, `v = var(1) + 12`, after the first. var(1) stays 0. The compiler folds a constant index
  such as `10 + 2` to a literal, so this one is computed when it runs.
- **The input.** `p47.input`: vgrand on both sides, both pressing x on frame 400, seed 12345.
- **The runs.** Stock, ours (`VG_STCOMMON=common/vibugen-common.cns`) and the headless build, as in probe 44.

```bash
V=VG_CHARS=tests/synthetic-fixtures/vgrand
env $V bash oracle/run.sh <release> <run> oracle/probes/p47.input <out> -p1 vgrand/vgrand.def -p2 vgrand/vgrand.def
(ours and headless as in probe 44)
```

## Expected, written before the run

1. **Both players enter state 1100 on the same tick** (frame 400's input, read on that tick, both standing with
   control), and stay 60 ticks. Each W line's var(10) takes a new draw on each of those ticks, to a value from 0 to
   1000. var(12) is set once, on the state's tick 5, and stays.
2. **The draws are consecutive in the generator's stream, in run order.** `oracle/driver/rng` (`vgrng -seed 12345
   -fit`, with max 1000) places the 122 values at consecutive draws:
   - on each tick, P1's var(10), then P2's;
   - on tick 5, P1's var(12) right after P1's var(10) and before P2's var(10), then P2's var(12) after P2's var(10).

   So nothing else draws on those ticks: neither vgcommon's states nor the common states draw while standing. The fit
   with max 999 fails on some value (the swap the port map lists, the default range not written, gives `RandI(0, 0)`
   and fails on every value).
3. **The G line** (the generator's state after the tick) advances by exactly 2 draws a tick, and 4 on tick 5.
4. Stock, ours and headless write the same T, E and V lines (and the headless build's W and G lines are what the
   runtime is compared on later).

If any of these fails, the page says so and why before the runtime is compared on it.

## Results

Run on 2026-12-14, after the page, the input and the fixture were committed. Pins: stock `07045b67124ba0ec`, ours
`d79302feb31ff505`, headless `b75dd112900cb6e1`.

1. **Held.** Both players are in state 1100 from tick 400. The E lines show 1100 on ticks 400 to 458; on 459, its time
   59, the ChangeState after the draw makes it 0. var(10) takes a new draw on each of the 60 ticks 400 to 459, from 0
   to 1000. var(12) is set on tick 405 and stays.
2. **Held.** `vgrng -seed 12345 -max 1000 -fit` places the 122 values at draws 1 to 122, consecutive, in the order the
   page gives: on each tick P1's var(10) and then P2's, and on tick 405 each player's var(12) right after its var(10).
   So no draw comes before tick 400 in the round, and none besides these on ticks 400 to 459. With `-max 999` the fit
   places them, but not consecutively (121 breaks).
3. **Held.** The G line moves 2 steps of the generator on each of ticks 400 to 459, except 4 on tick 405, and 0 on
   every other tick of the run (539 ticks).
4. **Held.** Stock, ours and headless write the same T, E, P and V lines (1,800 each).

The runtime follows it (`TestVarRandomProbe`): the three forms, from tick 139 to 599, 0 values differ (E 11,040, K
4,600, W 3,550).
