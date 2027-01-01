# Probe 85: a value that is one of two, added or scaled

Bola v1.0, one of the four characters of which the build refuses nothing, was played against IKEMEN GO on 2026-12-31 in generated fights, for the first time. The interpreter and the fallback form were equal. The plain form was not, in one variable: where his `VarAdd` adds `floor(ifelse(10 + gethitvar(damage) * 5 < 200, 10 + gethitvar(damage) * 5, 200))` to 123, IKEMEN GO had 323 and the written code 200. It said

    e.vars[25] = Support.i32(e.vars.get(25, 0) + wrap_i32[1] if wrap_i32[0] < 200 else 200)

with no brackets round what is one of two, and GDScript adds before it chooses. Bola v1.1 has the same line, in state -3: the counter that ends a long combo on him (`var(25)`). No run of his had met a hit of 38 and more there. No check had a sum of this kind: the expressions' own (`TestExprsFourWay`) read each value alone.

**Where else**, by reading every form of the backend that writes a value beside an operator: `VarAdd` and `ParentVarAdd`, of an int and of a float, and `Offset`, which multiplies by the character's scale. `X if value else Y`, in `Explod`'s `supermove` and `SuperPause`'s `darken`, comes out the same without the brackets (tried in GDScript, all eight cases).

## The fixture

`tests/synthetic-fixtures/vgsum` against itself, localcoord 640, where the scale is a half. Everything goes by game time.

## Expected

`p85-check.py` holds it. Written before any run.

| Ticks | What | Expected |
|---|---|---|
| 204 to 223 | `var(1)` plus 7 on an odd tick, 100 on an even one; `var(2)` plus `var(1)` or 3; `fvar(1)` plus 0.5 or 100.25; `fvar(2)` plus `fvar(1)` or 0.25 | each tick's sum; `var(1)` ends at 1,070, `fvar(1)` at 1,007.5 |
| 204 to 223 | `var(3)` plus 10 and five times 30, 31 and so on, but 200 at most: Bola's own form | 200 a tick from the ninth on |
| 235 to 244 | a helper adds 7 or 100 to its player's `var(5)`, 0.5 or 100.25 to his `fvar(5)` | 535 and 503.75 at the end |
| 260 | player 1 strikes with an `Offset` of 20 or 0, which is 20; his box ends 28 short of player 2 | no hit. Unscaled it would be 40, and one |
| 320 | the same with 40 or 0 | player 2 loses 10 |

## Run (2026-12-31)

IKEMEN GO is as expected: 250 checks, 0 differ; stock equal on 1,120 lines. `TestSumProbe` against the written code as it was: the fallback form and the interpreter 0 differ, the plain form 2,382 values. With the brackets: 0 in all three. Three planted errors, each leaving out one pair of brackets, are caught.

The mended build changes one written line of each Bola, the one above, and none of `kfm`'s or `kfm720`'s.
