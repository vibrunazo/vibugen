# Probe 12: each operator and function with an undefined operand, types and width, and the redirect before each function

Milestone 0, before step 3c fixes the IR's value-model table. Probe 11 ran `+`, `=`, a range check, `!` and `abs` with
an undefined operand. This probe covers everything a MUGEN character can write in an expression:
- the arithmetic, comparison, bitwise and logical operators;
- unary minus, `~` and `!`, `**` and `%`;
- the range forms;
- the functions of MUGEN 1.1: `abs`, `acos`, `asin`, `atan`, `ceil`, `cos`, `exp`, `floor`, `ln`, `log`, `sin`,
  `tan`, `ifelse` and `cond`.

Each takes an undefined operand in each position. Three groups of rows are about types and width, not undefined:
- the type of `ifelse`'s result;
- rounding per operation in a float chain;
- an int that wraps.

The last group puts a redirect before each function, to find which functions read the caller.

## Set-up

`tests/synthetic-fixtures/ops` is a character of vibugen's with no sprite file, like probe 11's `fx`. It is ops against
ops on vibugen's stage, with no input. Once round state 2 begins, each ops enters its state 1000:
- P1 (team side 1) moves forward at 3 a tick, and P2 at 1;
- every tick it stores its rows.

`rows.py` beside the fixture holds the rows with their expected values. It writes `ops.cns`, the `-vgvars` list and
the table below, and it checks a trace against the table. Row `i` stores its expression `e` as `fvar(i) = e` and
`var(i) = !e`, so a fractional result is not cut to an int. Storing undefined stores 0, and `!` keeps undefined:

| `fvar(i)`, `var(i)` | Means |
|---|---|
| x, 0 (x not 0) | the value x |
| 0, 1 | the value 0 (or false) |
| 0, 0 | undefined |

The undefined operand `U` is `(enemy(1), life)`: there is no `enemy(1)` in a two-player match. Variables run from 100
to 228, past MUGEN's 60 and 40; IKEMEN GO's variables are maps with no upper index (`varGet`, `varSet`). Set-up
controllers store `fvar(300) = 16777216.0`, `fvar(301) = 0.1` and `var(302) = 2147483647` before the rows. They also
set `var(303)` and `var(304)` to 0.

**Before the run, the decoder** (`compiler/cns`, `-text`) showed that no row was folded at compile time. Every row
compiles to a tree that runs. It also showed:
- `&&`, `||` and `^^` in a CNS controller compile to `bland`, `blor` and `blxor`, not to jumps (`expBoolAnd`,
  `expBoolOr`: `c.block` is set inside a state controller);
- `x != [a,b]` compiles to `blnot` of the range check;
- `cond` compiles to its jump shape;
- after a redirect, `cond` is wrapped in `run`, and the other functions start with `rdreset`.

The command, from the repository's root, with Go on `PATH` and `<release>` the IKEMEN GO v1.0.0 release folder (stock:
leave out `VG_ENGINE`):

```bash
python tests/synthetic-fixtures/ops/rows.py write
VG_CHARS=tests/synthetic-fixtures/ops VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p12.input <out folder> \
  -p1 ops/ops.def -p2 ops/ops.def -vgvars "$(python tests/synthetic-fixtures/ops/rows.py vars)"
python tests/synthetic-fixtures/ops/rows.py check <out folder>/<trace>
```

`check` compares every tick on which both players are in state 1000 and were on the tick before.

## Expected, written before the run

All read in IKEMEN GO's source at v1.0.0 (`bytecode.go`, `compiler.go`).

**The value model.**
- `ToI` and `ToF` of undefined give 0, and `ToB` gives false.
- A binary operator takes the float path when the smaller of its two types is `VT_Float`. `VT_Undefined` (4) sorts
  above `VT_Int` (2), so undefined against an int takes the int path, and undefined against a float the float path.
- `SetF` of NaN stores undefined. An undefined value's number is NaN (`BytecodeUndefined`).

**Each group of rows.**
1. **Binary operators**, undefined on each side and 5 on the other:
   - arithmetic, comparisons and bitwise operators read undefined as 0;
   - `/` and `%` with undefined as the divisor take the division-by-0 branch and give undefined, and with undefined as
     the dividend they give 0;
   - `**` takes the integer path, so `U ** 5` is 0 and `5 ** U` is 1;
   - `&&`, `||` and `^^` read undefined as false.
2. **Unary operators.** `neg` and `~` have no guard: `-U` is the int 0, and `~U` is `^0`, which is -1. `!` keeps
   undefined.
3. **Undefined beside a float** gives a float: `U + 0.5` is 0.5. Beside an int it gives an int, so `(U + 1) / 2` is 0,
   not 0.5.
4. **Range checks**: undefined in any of the three places gives undefined (`rangeCheck`), and `!=` keeps it (`blnot`).
   The controls put 5 on the lower bound and 10 on the upper, so each bracket form can come out true and false.
5. **Functions** return undefined unchanged. `abs`, the trigonometric functions, `floor` and `ceil` check for it.
   `exp`, `ln` and `log` have the check commented out or absent, and compute on NaN instead. A NaN result is stored as
   undefined, so `exp(U)` is undefined, not 1. `ifelse` and the run-time `cond` read an undefined condition as false
   and give the third argument.
6. **Evaluation**: `ifelse` evaluates all three arguments before it chooses, because they are compiled in line before
   `OC_ifelse`. So `var(303)` reads 9. `cond` jumps over the branch it does not take, so `var(304)` stays 0.
7. **Types and width.**
   - The result of `ifelse` has the type of the branch taken. P1 takes the int 3, and `3 / 2` is 1; P2 takes 5.0, and
     `5.0 / 2` is 2.5. Under one type for both branches, P1 would read 1.5.
   - `**` with a positive int exponent stays an int, and a negative exponent takes the float path.
   - Each float operation rounds to float32: `add` adds two float32 values, and `SetF` keeps a float32. So
     `16777216 + 1 + 1` with no store in between gives 16777216, as the same sum through two stores does. Carried in
     float64 to the store, it would give 16777218.
   - `0.1 + 0.2 + 0.3` was the example asked for. It cannot tell the two readings apart: the float64 sum rounded once
     at the store gives the same float32.
   - `2147483647 + 1` wraps to -2147483648 (int32 addition in Go), and `/ 2` gives -1073741824. Without the wrap, it
     would give 1073741824.
8. **Logical operators** in a CNS controller give 1 or 0, not an operand: `life && 7` is 1, not 7.
9. **A redirect before a function.**
   - `abs`, `exp`, `ln`, `cos`, `sin`, `tan`, `acos`, `asin`, `atan`, `floor` and `ceil` (all through `mathFunc`),
     `log` and `ifelse` start with `rdreset`. It uses up the redirect, so their arguments are read in the caller.
   - `cond` is wrapped in `OC_run`, which runs its whole body in the redirect's target, so it reads the enemy.
   - Each argument begins with `vel x`, so without the reset the function would read the enemy. P1 moves at 3 and its
     enemy at 1; P2 the reverse.
   - The target is still checked: with no `enemy(1)` the redirected block is skipped and gives undefined, even though
     the function inside reads the caller.

**Read only, not run here:**
- **`**` has a second integer path** for characters with no `ikemenversion` whose `mugenversion` is not 1.x (`pow`,
  `oldVersion`). It walks the exponent's bits in another order: `2 ** 5` would give 64 there. Both fixtures are
  `mugenversion = 1.0`.
- **`&&` and `||` outside a state controller**, as in ZSS, compile to jumps that leave an operand: `3 && 7` would be 7.
  That is not something a MUGEN character can write.
- **IKEMEN GO's own functions** compiled with `rdreset`: `max`, `min`, `randomrange`, `round`, `clamp`, `atan2`,
  `lerp` and `zoomvar`.
- **Unary `-`, `~`, `!` or a parenthesis directly after a redirect** is a compile error in IKEMEN GO (`expValue`).

Both engines should agree: the headless trace's `T`, `E`, `P` and `V` lines equal stock's.

| Row | Group | Expression | P1 | P2 (if not the same) |
|---|---|---|---|---|
| 100 | binary | `(enemy(1), life) + 5` | 5 |  |
| 101 | binary | `5 + (enemy(1), life)` | 5 |  |
| 102 | binary | `(enemy(1), life) - 5` | -5 |  |
| 103 | binary | `5 - (enemy(1), life)` | 5 |  |
| 104 | binary | `(enemy(1), life) * 5` | 0 |  |
| 105 | binary | `5 * (enemy(1), life)` | 0 |  |
| 106 | binary | `(enemy(1), life) / 5` | 0 |  |
| 107 | binary | `5 / (enemy(1), life)` | undefined |  |
| 108 | binary | `(enemy(1), life) % 5` | 0 |  |
| 109 | binary | `5 % (enemy(1), life)` | undefined |  |
| 110 | binary | `(enemy(1), life) ** 5` | 0 |  |
| 111 | binary | `5 ** (enemy(1), life)` | 1 |  |
| 112 | binary | `(enemy(1), life) = 5` | 0 |  |
| 113 | binary | `5 = (enemy(1), life)` | 0 |  |
| 114 | binary | `(enemy(1), life) != 5` | 1 |  |
| 115 | binary | `5 != (enemy(1), life)` | 1 |  |
| 116 | binary | `(enemy(1), life) < 5` | 1 |  |
| 117 | binary | `5 < (enemy(1), life)` | 0 |  |
| 118 | binary | `(enemy(1), life) > 5` | 0 |  |
| 119 | binary | `5 > (enemy(1), life)` | 1 |  |
| 120 | binary | `(enemy(1), life) <= 5` | 1 |  |
| 121 | binary | `5 <= (enemy(1), life)` | 0 |  |
| 122 | binary | `(enemy(1), life) >= 5` | 0 |  |
| 123 | binary | `5 >= (enemy(1), life)` | 1 |  |
| 124 | binary | `(enemy(1), life) & 5` | 0 |  |
| 125 | binary | `5 & (enemy(1), life)` | 0 |  |
| 126 | binary | `(enemy(1), life) \| 5` | 5 |  |
| 127 | binary | `5 \| (enemy(1), life)` | 5 |  |
| 128 | binary | `(enemy(1), life) ^ 5` | 5 |  |
| 129 | binary | `5 ^ (enemy(1), life)` | 5 |  |
| 130 | binary | `(enemy(1), life) && 5` | 0 |  |
| 131 | binary | `5 && (enemy(1), life)` | 0 |  |
| 132 | binary | `(enemy(1), life) \|\| 5` | 1 |  |
| 133 | binary | `5 \|\| (enemy(1), life)` | 1 |  |
| 134 | binary | `(enemy(1), life) ^^ 5` | 1 |  |
| 135 | binary | `5 ^^ (enemy(1), life)` | 1 |  |
| 136 | unary | `-(enemy(1), life)` | 0 |  |
| 137 | unary | `~(enemy(1), life)` | -1 |  |
| 138 | unary | `!(enemy(1), life)` | undefined |  |
| 139 | undefined and type | `(enemy(1), life) + 0.5` | 0.5 |  |
| 140 | undefined and type | `((enemy(1), life) + 1) / 2` | 0 |  |
| 141 | range | `(enemy(1), life) = [0,10]` | undefined |  |
| 142 | range | `5 = [(enemy(1), life),10]` | undefined |  |
| 143 | range | `5 = [0,(enemy(1), life)]` | undefined |  |
| 144 | range | `(enemy(1), life) = [0,10)` | undefined |  |
| 145 | range | `5 = [(enemy(1), life),10)` | undefined |  |
| 146 | range | `5 = [0,(enemy(1), life))` | undefined |  |
| 147 | range | `(enemy(1), life) = (0,10]` | undefined |  |
| 148 | range | `5 = ((enemy(1), life),10]` | undefined |  |
| 149 | range | `5 = (0,(enemy(1), life)]` | undefined |  |
| 150 | range | `(enemy(1), life) = (0,10)` | undefined |  |
| 151 | range | `5 = ((enemy(1), life),10)` | undefined |  |
| 152 | range | `5 = (0,(enemy(1), life))` | undefined |  |
| 153 | range | `(enemy(1), life) != [0,10]` | undefined |  |
| 154 | range | `5 != [(enemy(1), life),10]` | undefined |  |
| 155 | range | `5 != [0,(enemy(1), life)]` | undefined |  |
| 156 | range | `(enemy(1), life) != [0,10)` | undefined |  |
| 157 | range | `5 != [(enemy(1), life),10)` | undefined |  |
| 158 | range | `5 != [0,(enemy(1), life))` | undefined |  |
| 159 | range | `(enemy(1), life) != (0,10]` | undefined |  |
| 160 | range | `5 != ((enemy(1), life),10]` | undefined |  |
| 161 | range | `5 != (0,(enemy(1), life)]` | undefined |  |
| 162 | range | `(enemy(1), life) != (0,10)` | undefined |  |
| 163 | range | `5 != ((enemy(1), life),10)` | undefined |  |
| 164 | range | `5 != (0,(enemy(1), life))` | undefined |  |
| 165 | range control | `life / 200 = [5,10]` | 1 |  |
| 166 | range control | `life / 200 = [5,10)` | 1 |  |
| 167 | range control | `life / 200 = (5,10]` | 0 |  |
| 168 | range control | `life / 200 = (5,10)` | 0 |  |
| 169 | range control | `life / 200 != [5,10]` | 0 |  |
| 170 | range control | `life / 200 != [5,10)` | 0 |  |
| 171 | range control | `life / 200 != (5,10]` | 1 |  |
| 172 | range control | `life / 200 != (5,10)` | 1 |  |
| 173 | range control | `life / 100 = [5,10]` | 1 |  |
| 174 | range control | `life / 100 = [5,10)` | 0 |  |
| 175 | range control | `life / 100 = (5,10]` | 1 |  |
| 176 | range control | `life / 100 = (5,10)` | 0 |  |
| 177 | function | `abs((enemy(1), life))` | undefined |  |
| 178 | function | `acos((enemy(1), life))` | undefined |  |
| 179 | function | `asin((enemy(1), life))` | undefined |  |
| 180 | function | `atan((enemy(1), life))` | undefined |  |
| 181 | function | `ceil((enemy(1), life))` | undefined |  |
| 182 | function | `cos((enemy(1), life))` | undefined |  |
| 183 | function | `exp((enemy(1), life))` | undefined |  |
| 184 | function | `floor((enemy(1), life))` | undefined |  |
| 185 | function | `ln((enemy(1), life))` | undefined |  |
| 186 | function | `sin((enemy(1), life))` | undefined |  |
| 187 | function | `tan((enemy(1), life))` | undefined |  |
| 188 | function | `log((enemy(1), life), 16)` | undefined |  |
| 189 | function | `log(2, (enemy(1), life))` | undefined |  |
| 190 | function | `ifelse((enemy(1), life), 5, 7)` | 7 |  |
| 191 | function | `ifelse(1, (enemy(1), life), 7)` | undefined |  |
| 192 | function | `ifelse(0, 5, (enemy(1), life))` | undefined |  |
| 193 | function | `cond((enemy(1), life), 5, 7)` | 7 |  |
| 194 | function | `cond(1, (enemy(1), life), 7)` | undefined |  |
| 195 | function | `cond(0, 5, (enemy(1), life))` | undefined |  |
| 196 | evaluation | `ifelse(1, 5, var(303) := 9)` | 5 |  |
| 197 | evaluation | `cond(1, 5, var(304) := 9)` | 5 |  |
| 198 | type | `ifelse(teamside = 1, 3, 5.0) / 2` | 1 | 2.5 |
| 199 | type | `(life / 500) ** 5` | 32 |  |
| 200 | type | `(life / 500) ** -1` | 0.5 |  |
| 201 | type | `fvar(300) + 1.0 + 1.0` | 16777216 |  |
| 202 | type | `fvar(300) + 1.0` | 16777216 |  |
| 203 | type | `fvar(202) + 1.0` | 16777216 |  |
| 204 | type | `fvar(301) + 0.2 + 0.3` | 0.600000024 |  |
| 205 | type | `fvar(301) + 0.2` | 0.300000012 |  |
| 206 | type | `fvar(205) + 0.3` | 0.600000024 |  |
| 207 | type | `(var(302) + 1) / 2` | -1073741824 |  |
| 208 | logical | `life && 7` | 1 |  |
| 209 | logical | `life \|\| 7` | 1 |  |
| 210 | logical | `(life - 1000) && 7` | 0 |  |
| 211 | logical | `(life - 1000) \|\| 7` | 1 |  |
| 212 | redirect | `enemy, abs(vel x)` | 3 | 1 |
| 213 | redirect | `enemy, exp(vel x)` | 20.085537 | 2.71828175 |
| 214 | redirect | `enemy, ln(vel x + 1)` | 1.38629436 | 0.693147182 |
| 215 | redirect | `enemy, cos(vel x)` | -0.989992499 | 0.540302277 |
| 216 | redirect | `enemy, sin(vel x)` | 0.141120002 | 0.841470957 |
| 217 | redirect | `enemy, tan(vel x)` | -0.142546549 | 1.55740774 |
| 218 | redirect | `enemy, acos(vel x / 4)` | 0.722734272 | 1.31811607 |
| 219 | redirect | `enemy, asin(vel x / 4)` | 0.848062098 | 0.252680242 |
| 220 | redirect | `enemy, atan(vel x)` | 1.24904573 | 0.785398185 |
| 221 | redirect | `enemy, floor(vel x * 1.5)` | 4 | 1 |
| 222 | redirect | `enemy, ceil(vel x * 1.5)` | 5 | 2 |
| 223 | redirect | `enemy, log(vel x + 1, 16)` | 2 | 4 |
| 224 | redirect | `enemy, ifelse(1, vel x, 0)` | 3 | 1 |
| 225 | redirect | `enemy, cond(1, vel x, 0)` | 1 | 3 |
| 226 | redirect control | `enemy, vel x` | 1 | 3 |
| 227 | redirect | `enemy(1), abs(vel x)` | undefined |  |
| 228 | redirect | `enemy(1), cond(1, vel x, 0)` | undefined |  |
| | set-up | `fvar(300)` | 16777216 | |
| | set-up | `fvar(301)` | 0.100000001 | |
| | set-up | `var(302)` | 2147483647 | |
| | set-up | `var(303)` | 9 | |
| | set-up | `var(304)` | 0 | |

## Result (run 2026-12-10, headless build and stock, identical)

The fixture loaded with no sprite file. Both players were in state 1000 from tick 140, and `check` compared ticks 141
to 169.

**Every row held, on both engines: 129 rows and 5 set-up variables, for P1 and P2, on all 29 ticks.** Stock's `T`,
`E`, `P` and `V` lines equal the headless run's. The pins were `e5bce10ed22060cc` (headless) and `38fee0f2a1c05447`
(stock). The trace is not stored: its `V` lines are 1,200 characters wide, and the table above is its content.

`check` was itself checked: with three expectations changed it reported all three. The changes were `U + 5` = 6,
`ifelse` under one type (P1 1.5), and `var(303)` = 0 (a lazy `ifelse`).

Some values, P1 / P2 on tick 160, from the trace:

| Row | Expression | `fvar`, `var` |
|---|---|---|
| 106, 107 | `U / 5`, `5 / U` | 0, 1 (the value 0); 0, 0 (undefined) |
| 110, 111 | `U ** 5`, `5 ** U` | 0, 1; 1, 0 |
| 136, 137 | `-U`, `~U` | 0, 1; -1, 0 |
| 198 | `ifelse(teamside = 1, 3, 5.0) / 2` | 1 / 2.5 |
| 207 | `(var(302) + 1) / 2` | -1073741824 |
| 213 | `enemy, exp(vel x)` | 20.085537 / 2.71828175: the caller's |
| 225 | `enemy, cond(1, vel x, 0)` | 1 / 3: the enemy's |
| `var(303)`, `var(304)` | after `ifelse(1, 5, var(303) := 9)` and `cond(1, 5, var(304) := 9)` | 9, 0 |

What follows for the IR (step 3c), run for these cases:
- Every operator and function a MUGEN character can write has its undefined rule settled by a run:
  - read as 0 (or false) by `+ - * / % **` (as dividend and base), the comparisons, `& | ^`, and `&& || ^^` in a CNS
    controller;
  - `-U` is 0 and `~U` is -1;
  - kept by range checks, `!` and every function;
  - created by `/` and `%` with an undefined divisor.
- A result's type follows the types of its operands, and for `ifelse` the type of the branch taken. Each float
  operation rounds to float32. Int addition wraps at 32 bits.
- `ifelse` evaluates every argument. `cond` evaluates only the branch it takes, and an undefined condition takes the
  third argument in both.
- After a redirect, every MUGEN function but `cond` reads its arguments in the caller. `cond` reads them in the
  redirect's target. Either way, a target that does not exist makes the whole redirected term undefined.

## Added rows, expected before their run

Added after the review of step 3c, as rows 229 to 253 of the same fixture, with the same command. All read in IKEMEN GO's
source at v1.0.0.

- **The bitwise operators always take the int path** (`and`, `or`, `xor` are `SetI(ToI op ToI)`). `(fvar(301) + 5.6)
  & 3` is `5 & 3` = 1, and dividing it by 2 divides ints: 0, where a float would give 0.5.
- **Result types.** `(T * 0 + 1) / 2` is 0.5 when `T` is a float, and 0 when it is an int, a bool or undefined (the int
  path). There is one row for each trigger the generator could not type at first: the four variables, the four
  `Proj*Time` and `P2BodyDist`. There is also one row for each type of argument of each trigger keyed by an argument:
  `Const`, `GetHitVar`, the positions, velocities and distances. The types are the interpreter's pushes, as
  `scope-table.md` gives them:
  - `var` and `sysvar` are ints; `fvar` and `sysfvar` are floats;
  - `ProjContactTime` and the like are ints, or undefined;
  - `P2BodyDist x` and `y` are floats here, because P2 exists;
  - `Const(data.life)` is an int and `Const(data.fall.defence_mul)` a float;
  - `GetHitVar(animtype)` is an int, `(xveladd)` a float and `(guarded)` a bool;
  - `Pos`, `Vel`, `HitVel`, `ScreenPos`, `CameraPos` and `P2Dist x` are floats.
- **`RootDist x` and `ParentDist x`** are undefined for a player that is not a helper (`root()` and `parent()` give
  nil). So their rows give 0 and show only that; their float type needs a helper, which this fixture does not have.

The decoder shows all 25 rows compiled to trees that run, none folded.

| Row | Group | Expression | P1 | P2 (if not the same) |
|---|---|---|---|---|
| 229 | bitwise type | `(fvar(301) + 5.6) & 3` | 1 |  |
| 230 | bitwise type | `((fvar(301) + 5.6) & 3) / 2` | 0 |  |
| 231 | result type | `(var(302) * 0 + 1) / 2` | 0 |  |
| 232 | result type | `(fvar(300) * 0 + 1) / 2` | 0.5 |  |
| 233 | result type | `(sysvar(0) * 0 + 1) / 2` | 0 |  |
| 234 | result type | `(sysfvar(0) * 0 + 1) / 2` | 0.5 |  |
| 235 | result type | `(projcontacttime(0) * 0 + 1) / 2` | 0 |  |
| 236 | result type | `(projguardedtime(0) * 0 + 1) / 2` | 0 |  |
| 237 | result type | `(projhittime(0) * 0 + 1) / 2` | 0 |  |
| 238 | result type | `(projcanceltime(0) * 0 + 1) / 2` | 0 |  |
| 239 | result type | `(p2bodydist x * 0 + 1) / 2` | 0.5 |  |
| 240 | result type | `(p2bodydist y * 0 + 1) / 2` | 0.5 |  |
| 241 | result type | `(const(data.life) * 0 + 1) / 2` | 0 |  |
| 242 | result type | `(const(data.fall.defence_mul) * 0 + 1) / 2` | 0.5 |  |
| 243 | result type | `(gethitvar(animtype) * 0 + 1) / 2` | 0 |  |
| 244 | result type | `(gethitvar(xveladd) * 0 + 1) / 2` | 0.5 |  |
| 245 | result type | `(gethitvar(guarded) * 0 + 1) / 2` | 0 |  |
| 246 | result type | `(pos x * 0 + 1) / 2` | 0.5 |  |
| 247 | result type | `(vel x * 0 + 1) / 2` | 0.5 |  |
| 248 | result type | `(hitvel x * 0 + 1) / 2` | 0.5 |  |
| 249 | result type | `(screenpos x * 0 + 1) / 2` | 0.5 |  |
| 250 | result type | `(camerapos x * 0 + 1) / 2` | 0.5 |  |
| 251 | result type | `(p2dist x * 0 + 1) / 2` | 0.5 |  |
| 252 | result type | `(rootdist x * 0 + 1) / 2` | 0 |  |
| 253 | result type | `(parentdist x * 0 + 1) / 2` | 0 |  |

## Result of the added rows (run 2026-12-11, headless build and stock, identical)

**Every row held: 154 rows and 5 set-up variables, for P1 and P2, on all 29 ticks**, on both engines. Stock's `T`, `E`,
`P` and `V` lines equal the headless run's. The pins were `91583fc93b711259` (headless) and `1ddf6f7594c8bdef` (stock).
They differ from the first run's for two reasons: the fixture has more rows, and it is now LF in every checkout
(`.gitattributes`), where the first run hashed CRLF copies.

So, run:
- `&`, `|` and `^` take the int path even with a float operand (rows 229, 230);
- each trigger the generator could not type at first has the type `scope-table.md` gives it (rows 231 to 240);
- each argument type of `Const`, `GetHitVar` and the positions, velocities and distances has the type the table gives
  (rows 241 to 251);
- `RootDist` and `ParentDist` gave undefined, as expected for a player (rows 252, 253). Their float type is still read
  only.

## Added for Milestone 1a step 3, expected before their run

Two additions, both for the Godot backend's commitments (compiler/backend-godot), read in IKEMEN GO v1.0.0 and written
before the runs:

1. **Row 254, `var(302) - 2130706430`.** The sum is the int 16777217. Its store to `fvar(254)` reads it with `ToF`,
   which is `float32(int)`, and a float32 cannot hold 16777217: the store gives **16777216** on both sides, and
   `var(254) = !e` gives 0. The backend writes an int whose range passes 2^24 through a float32 store
   (`round_f32`) and a smaller one as `float(i)`; this row would read 16777217 if a large int were stored as a
   double.
2. **A second localcoord: `ops640.def`** (the same files, `localcoord = 640, 480`, so a local scale of 0.5) as P2,
   against `ops` as P1.
   - Row 226, `enemy, vel x`: `OC_vel_x` pushes `c.vel[0] * (c.localscl / oc.localscl)`, with c the enemy and oc the
     caller (bytecode.go 2365-2366). P1 reads P2's velocity of 1 as 1 × 0.5 / 1 = **0.5**; P2 reads P1's 3 as
     3 × 1 / 0.5 = **6**. Against ops they were 1 and 3.
   - Row 225, `enemy, cond(1, vel x, 0)`: `cond` is wrapped in `OC_run`, which calls `run(c)` with the enemy, and
     `run` begins `oc := c` (bytecode.go 1894-1895, 2029-2031), so the factor is 1: **1 and 3**, as against ops.
   - Every other row as against ops: no other row reads the enemy's scale (the left-out rows that read positions and
     distances multiply them by 0).
   - `rows.py check TRACE --p2-localcoord 640` holds these values. The Godot side of this variant waits for local
     scales to be ported.

## Result of the Milestone 1a additions (run 2026-12-12, headless build and stock, identical)

**Every expectation held, on both engines.**
- ops against ops, 155 rows and 5 set-up variables, P1 and P2, ticks 141 to 169: every row as expected, row 254 at
  16777216. Pins `cad8c4313d0a4267` (headless) and `965eb07b9dbf75d6` (stock): the fixture's files changed (row 254,
  and `ops640.def` beside them).
- ops against ops640: row 226 is 0.5 for P1 and 6 for P2, row 225 is 1 and 3, every other row as against ops. Checked
  without the variant's values, the same trace differs on row 226 alone (P1 0.5 against 1, P2 6 against 3), so the
  run tells the two readings apart: a redirect's term scales by the target's local scale over the caller's, and
  `cond`, run from the target, does not.
- Stock's `T`, `E`, `P` and `V` lines equal the headless run's, in both matches.

`oracle/probes/traces/p12-ticks139-169.trace` is ticks 139 to 169 of the headless run against ops, the reference of
step 3's comparison.

Rerun on 2026-12-10 under the release list that no longer names the roster, the screenpack's own files, the stages and
the videos (`oracle/README.md`): every line of the stored slice but its pin is the same; pins `71a3365103c33091` (headless) and
`d2573053a6744fdd` (stock), whose `T`, `E`, `P` and `V` lines are the same as the headless run's.
