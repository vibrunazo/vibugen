# Probe 5: Lua's getRandom() advances the generator, so it cannot observe it

Three reviewers read `getRandom()` as advancing the generator and returning the new state: script.go 4017-4022 in
their copy (`l.Push(lua.LNumber(Random()))`), and common.go 30-37 (`Random()` updates `sys.randseed` and returns
it). The plan needs the generator's state in every trace record, so this decides whether stock Lua can give it.

## Set-up

Probe 2's run (`p1.input`, seed 12345, Bola against Bola), traced with the full tracer. The run with `-vgdraw 100`
adds one call: after tick 100's line, the tracer calls `getRandom()` once and writes `R 100 <value>`.

From probe 2 (`p2-draws.txt`): P1's and P2's `var(3)` draws are 811 and 815 on tick 100, and 819 and 823 on
tick 101 (1-based, counted from the fight's `Srand`). So the tracer runs after draw 815 and before draw 819, and
three draws in between (816 to 818) belong to ticks 100 or 101 in some order.

## Expected, written before the runs

1. **The full tracer draws nothing.** Without `-vgdraw`, the `var(3)` of both players on every tick is what probe
   2 recorded for seed 12345. That probe's tracer called only `roundTime`, `player`, `stateNo`, `command` and
   `var`; this one also calls `stateOwner`, `playerIndex`, `projVar`, `getHitVar` and the rest, none of which
   reads the generator in the source.
2. **`getRandom()` returns a state of the generator, not a scaled value:** an integer from 1 to 2^31 - 2, equal to
   the k-th state of seed 12345's stream for one k from 816 to 819.
3. **It advances the generator:** from tick 101 on, every `var(3)` is the value of the draw one place later than
   in probe 2 (P1's on tick 101 from draw 820, not 819). Ticks up to 100 are unchanged.

## Result (run 2026-12-10)

**All three held.**

1. Without `-vgdraw`, both players' `var(3)` equal probe 2's on all 179 ticks: the full tracer draws nothing.
2. `getRandom()` returned 2098788097: state 816 of seed 12345's stream, the raw state, not a scaled value.
3. Ticks 1 to 100 are unchanged. From tick 101, every `var(3)` is the value of the draw one place later than in
   probe 2.

So `getRandom()` advances the generator and returns its new state. The tracer must not call it, except in this
probe. Stock Lua has no way to read or set the state without drawing, so the trace's generator state has to come
from somewhere else: spike S2.

The value also places the tracer in the stream. It ran right after draw 815 (P2's `var(3)` on tick 100), so tick
100 made no draw after P2's `var(3)`. The three draws before P1's `var(3)` on tick 101 belong to tick 101. Each
tick is therefore: three draws, P1's `var(3)`, three draws, P2's `var(3)`. That suggests each Bola makes three
other draws in its own turn, before its `VarRandom`. This is inferred from the order, not shown.
