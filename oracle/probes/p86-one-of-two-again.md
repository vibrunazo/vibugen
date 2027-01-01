# Probe 86: a value that is one of two, again

Probe 85 mended three forms and missed two. The review found them (2026-12-31) by writing out the characters beside the repository: `VelAdd` and `VelMul`, whose operator is itself filled into the form, so that reading the forms for a `+` or a `*` did not show it. 60 lines in 15 characters, none of them Bola's.

    e.vel.y = Support.f32(e.vel.y + FLOAT_0_48 if e.vars.get(12, 0) != 0 else FLOAT_0_53)

Looking for a way that no form can forget them, one more was read: **one of two in the first place of one of two**. `ifelse(c2, ifelse(c1, 10, 20), 30)` comes out as `10 if c1 else 20 if c2 else 30`, and GDScript takes that as `10 if c1 else (20 if c2 else 30)` (tried, all cases): 10 instead of 30 where c1 is true and c2 is not. In the second place the same grouping is the right one.

## The fixture

`vgvel` in `tests/synthetic-fixtures/vgsum`, against itself. One state, entered at game time 201. Each of its ticks 1 to 10 sets the velocity to (2, -3), adds to it or multiplies it, and keeps the result in variables of its own. Ticks 0 to 3 go through the four cases of two conditions, c1 (an odd tick) and c2 (ticks 2 and 3).

## Expected

`p86-check.py` holds it; everything is read at the last tick. Written before any run.

| Ticks | What | The velocity after: odd tick, even tick |
|---|---|---|
| 1, 2 | `VelAdd` of 0.5 or 0.25, and of -1.5 or 0.75 | (2.5, -4.5), (2.25, -2.25) |
| 3, 4 | of 1 or 5, and of -4 or 3 | (3, -7), (7, 0) |
| 5, 6 | of `var(1)` or `var(2)`, 6 and -7, and of `fvar(38)` or `fvar(39)`, 1.25 and -2.5 | (8, -1.75), (-5, -5.5) |
| 7, 8 | `VelMul` by 0.5 or 0.25, and by 1.5 or 0.75 | (1, -4.5), (0.5, -2.25) |
| 9, 10 | by 3 or 5, and by -2 or 4 | (6, 6), (10, -12) |

| `ifelse` with one inside | Ticks 0, 1, 2, 3 |
|---|---|
| in the first place: 10 or 20, if c2; else 30. The same by `cond` | 30, 30, 20, 10 |
| in the second place | 20, 10, 30, 30 |
| as the condition | 7, 8, 8, 7 |
| in the first place, of variables (6, -7, 40) | 40, 40, -7, 6 |
| in the first place, 0.5 or 0.25, else 2.5 | 2.5, 2.5, 0.25, 0.5 |
| `var(1) + 1` or `var(2) * 2` | -14, 7, -14, 7 |
| `50 - ifelse(c1, 1, 2) * 3 + ifelse(c2, 100, 200)` | 244, 247, 144, 147 |

## Run (2026-12-31)

IKEMEN GO is as expected: 104 checks, 0 differ; stock equal on 720 lines. `TestSumProbe` against the written code as it was: the fallback form and the interpreter 0 differ, the plain form 1,210 values, the nested ones among them. With the brackets put by the writer itself: 0 in all three.

Bola's two versions have the nested case once, in the picture of his jump (`48`, `42` or `43`). It was harmless there: read either way it gives the same picture while his forward jump's speed is above 0.
