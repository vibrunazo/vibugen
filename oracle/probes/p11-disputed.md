# Probe 11: the disputed readings (redirect before abs and ifelse, AnimElem on a missing element) and the undefined cases

Milestone 0 step 3b, before the IR depends on them. Section 13 of the plan: "With the undefined guard dropped, which
`AnimElem` comparisons differ? Does a redirect before `abs` or `ifelse` read the caller?" Section 6.2: the three
undefined cases, `enemy(1), life + 1`, `enemy(1), life = [0,10]`, `!(enemy(1), life)`. The plan's own example,
`enemy(1), life = 0`, is added.

## Set-up

`tests/synthetic-fixtures/fx`, a character of vibugen's with no sprite file. Its one animation has two blank
elements of 10 ticks each (sprite -1,-1), so `AnimElem 5` does not exist. It is fx against fx on vibugen's stage,
both human slots, no input. Once round state 2 begins, each fx enters its state 1000:
- it moves forward at 3 a tick as P1 (team side 1) and at 1 as P2;
- every tick it stores each expression as `v` and `!v`.

Storing undefined stores 0 (`VarSet` takes `evalI`, and `ToI` of undefined is 0), and `!` keeps undefined. So:

| `v`, `!v` | Means |
|---|---|
| 1, 0 (or n, 0) | true (or the number n) |
| 0, 1 | false |
| 0, 0 | undefined |

The decoder (`compiler/cns`) shows the trees the fixture compiles to:
- the redirect cases are `(enemy 0 => (rdreset (abs vel_x)))` and `(enemy 0 => (rdreset (ifelse 1 vel_x 0)))`;
- each AnimElem case is `(jsf8 (animelemtime 5) (<op> _ 0))`;
- the undefined cases redirect through `enemy 1`.

Variables, read on a tick after both fx are in state 1000:

| Variables | Expression |
|---|---|
| `var(10)`, `var(11)` | `enemy(1), life + 1` |
| `var(12)`, `var(13)` | `enemy(1), life = [0,10]` |
| `var(14)`, `var(15)` | `!(enemy(1), life)` |
| `var(16)`, `var(17)` | `enemy(1), life = 0` |
| `var(18)`, `var(19)` | control: `enemy(0), life + 1` |
| `var(20..25)`, `var(40..45)` | `AnimElem = 5, <op> 0` for `=`, `!=`, `<`, `>`, `<=`, `>=` |
| `var(26)`, `var(46)` | control: `AnimElem = 2, >= 0` |
| `fvar(30)` | `enemy, abs(vel x)` |
| `fvar(31)`, `fvar(32)` | controls: `abs(vel x)`, `enemy, vel x` |
| `fvar(33)` | `enemy, ifelse(1, vel x, 0)` |
| `fvar(34)` | control: `ifelse(1, vel x, 0)` |

The command, from the repository's root, with Go on `PATH` and `<release>` the IKEMEN GO v1.0.0 release folder (stock:
leave out `VG_ENGINE`):

```bash
VG_CHARS=tests/synthetic-fixtures/fx VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p11.input <out folder> \
  -p1 fx/fx.def -p2 fx/fx.def \
  -vgvars 10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,40,41,42,43,44,45,46,f30,f31,f32,f33,f34
```

## Expected, written before the run

All read in IKEMEN GO's source at v1.0.0 (bytecode.go):
- An invalid redirect (`enemy(1)` in a two-player match) pushes undefined.
- `add` and `eq` take the integer path when neither side is a float. `VT_Undefined` (4) sorts above `VT_Int` (2),
  so `Min` of the two gives `VT_Int`, and `ToI` of undefined is 0.
- The range check returns undefined if any operand is undefined. `blnot` (`!`) and `abs` return an undefined
  operand unchanged.
- `animElemTime` of an element past the animation's end returns undefined. `jsf8` then skips the comparison and
  leaves the undefined value on the stack.
- In the run loop a redirect applies to the next opcode only, and `rdreset` is a no-op that uses it up.

**The undefined cases** (P1 and P2 alike):

| Expression | Predicted `v`, `!v` | That is |
|---|---|---|
| `enemy(1), life + 1` | 1, 0 | undefined read as 0, plus 1 |
| `enemy(1), life = [0,10]` | 0, 0 | undefined |
| `!(enemy(1), life)` | 0, 0 | undefined |
| `enemy(1), life = 0` | 1, 0 | true: undefined read as 0 equals 0 (Elecbyte's rule would give false) |
| control `enemy(0), life + 1` | 1001, 0 | the enemy's life (1000) plus 1 |

**AnimElem on element 5**, with the guard IKEMEN GO compiles: all six comparisons undefined, so `v, !v` = 0, 0 for
`=`, `!=`, `<`, `>`, `<=` and `>=`. A tree without the guard, the spike's, would read undefined as 0 and give true
for `=`, `<=` and `>=`, and false for `!=`, `<` and `>`. Three reviewers predicted the first. The fourth read `=`,
`>` and `>=` as agreeing between the two and the rest as differing. Only what IKEMEN GO returns matters for the IR.
The control, `AnimElem = 2, >= 0`, should alternate 10 ticks true and 10 false with the loop.

**The redirect** (P1 moves at 3, P2 at 1, each forward):

| Variable | Reading A: the caller (`rdreset` uses up the redirect) | Reading B: the enemy |
|---|---|---|
| P1's `fvar(30)`, `enemy, abs(vel x)` | 3 | 1 |
| P2's `fvar(30)` | 1 | 3 |
| P1's `fvar(33)`, `enemy, ifelse(1, vel x, 0)` | 3 | 1 |
| P2's `fvar(33)` | 1 | 3 |

My prediction is **A**, from the run loop. The controls should read: own `abs(vel x)` 3 (P1) and 1 (P2); `enemy, vel x`
1 (P1) and 3 (P2); own `ifelse` 3 (P1) and 1 (P2).

Both engines should agree: the headless trace's `V` lines equal stock's.

## Result (run 2026-12-10, headless build and stock, identical)

The fixture loaded with no sprite file and entered state 1000 on tick 140. Read on tick 160, the same for P1 and P2
except where noted. Stock's `T`, `E`, `P` and `V` lines equal the headless run's.

**Every prediction held.**

| Expression | `v`, `!v` | Reading |
|---|---|---|
| `enemy(1), life + 1` | 1, 0 | undefined read as 0, plus 1 |
| `enemy(1), life = [0,10]` | 0, 0 | undefined |
| `!(enemy(1), life)` | 0, 0 | undefined |
| `enemy(1), life = 0` | 1, 0 | **true**: IKEMEN GO differs from Elecbyte's rule, where it is false |
| control `enemy(0), life + 1` | 1001, 0 | as expected |
| `AnimElem = 5, =` / `!=` / `<` / `>` / `<=` / `>=` `0` | 0, 0 for all six | **all undefined**: the comparison is skipped |

**The redirect: reading A, the caller.** P1, moving at 3, reads `enemy, abs(vel x)` = 3 and
`enemy, ifelse(1, vel x, 0)` = 3. P2, moving at 1, reads 1 and 1. The controls read as expected: own `abs(vel x)` 3
and 1, `enemy, vel x` 1 and 3, own `ifelse` 3 and 1. So for the functions IKEMEN GO compiles with `rdreset`, the
redirect does not reach the function's operands, which are evaluated in the caller.

**One control did not come out as I wrote:** `AnimElem = 2, >= 0` alternates 11 ticks true and 9 false, not 10 and
10. Element 2's time stays 0 or more on one more tick than its 10 ticks: around the loop back to element 1, as the
animation steps before the states run. This is not one of the disputed readings, and was not looked into further.
The runtime's `AnimElemTime` has to match it, and a fixture of its own belongs in step 4.

What follows for the IR (step 3c):
- An `AnimElem` comparison on a missing element is undefined, not false. The undefined guard is a node kind.
- `!`, range checks and `abs` keep undefined. Arithmetic and `=` read it as 0.
- A redirect before `abs` or `ifelse` reads the caller.
These are run, for these cases.
