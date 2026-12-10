# Spike S1: translating IKEMEN GO's behaviour code to GDScript by machine, the result

Plan section 11, Milestone 0: "Take one subsystem of the cut IKEMEN GO behaviour code (the expression operators and
one controller family), translate it to GDScript mechanically, and compare the result with a hand port for
correctness and readability." Run on 2026-12-10 under the orchestrator's ruling on the proposal. The harness, both
ports and the translator are in `spikes/s1/` (its README has the layout, the stubs, the value rule, the licences and
how to run it all). This page is the record the plan asks for; the decision is the owner's. Every number below was
taken on the translator as committed with this page.

**Moved on.** The support file, the hand port of the values and the harness now live in the runtime, `runtimes/godot`
(Milestone 1a, step 3), where the operator cases and the math sample were rerun with the same results (0 of 811,638;
0 float32 differences in 10 million). The rest of `spikes/s1/` no longer runs at the repository's head: **the spike
runs as it was at commit 1d460f9**, the last before the move.

## Licences: what a game has to carry

In plain words, for a game shipped with a runtime made either way:

- **A runtime ported from IKEMEN GO's source, by machine or by hand, is a port of IKEMEN GO.** The game has to carry
  IKEMEN GO's MIT notice: its copyright line and its permission paragraph, in the game's licence or credits file. The
  MIT licence asks for nothing else: no source to publish, no restriction on selling.
- **If the runtime keeps the support file's Go sine and cosine** (ported from Go's `math` package), the game also
  carries Go's BSD notice (copyright, the three conditions and the disclaimer). Using Godot's built-in `sin` and `cos`
  instead drops it; that choice is below, under "The math functions".
- vibugen's own code (MIT No Attribution) needs nothing in the game; Godot's own MIT notice is needed by any Godot
  game anyway. The tools that only ran on the developer's machine (the oracle, the translator, the probes, including
  the port of beep's resampler in `oracle/probes`) ship nothing.
- A character's own files (sprites, sounds, its states) are under the character author's terms, whatever the runtime;
  S1 does not change that.

## What was compared

- **The subsystem**: IKEMEN GO v1.0.0's `BytecodeValue` and the 34 of its 44 operator functions (`bytecode.go`
  1346-1893) that MUGEN documents, and the controllers PosSet, PosAdd, VelSet, VelAdd and VelMul with the `Char`
  methods they call: about 840 lines of Go, copied verbatim into the oracle, which links them as they are. Left out,
  as IKEMEN GO's own: `max`, `min`, `random`, `round`, `clamp`, `atan2`, `sign`, `rad`, `deg`, `lerp`. (The proposal
  said 37 operators; it miscounted.)
- **The cases**: 811,700 for the operators (every pair of 47 edge values per operator, 20,000 seeded random cases
  each, both of `pow`'s bit orders, the same object on both sides of every binary operator, the four range forms) and
  12,000 for the family and for `vgCopies`, a synthetic function of ours in which Go copies an array and a struct on
  assignment and when passing them. Equal means equal bits: a value's type and float64 bits, a character's fields as
  float32 bits.
- **The hand port**: written first, from the Go alone, before any result (520 lines of GDScript).
- **The machine port**: `spikes/s1/translate`, a deterministic translator built on go/packages and go/types, which
  refuses by construct and line what it cannot translate exactly: 2,001 lines of Go, 1,832 without blank and
  comment-only lines, larger than the hand port it replaces here (520 lines, 376 counted the same way). An earlier
  version of this page said 1,750: an estimate from an earlier version of the file, not a count. Its output for the subsystem is 844 lines with no refusal, never edited by hand.
- Both share `godot/support.gd`: Go's int32 and float32 arithmetic in GDScript, and Go's sine and cosine, ported.

## Correctness

| | Hand port | Machine port |
|---|---|---|
| First run, operators | **96,567 of 811,638 differ** | 0 of 811,638, on the support file as fixed on day 1 |
| First run, family and copies | 0 of 12,000 | 0 of 12,000 |
| The machine port on day 1's first-run support file and Godot's own math | | **96,567 of 811,638: its results are byte for byte the hand port's first run** |
| Fixes to reach zero | 5 functions, and `i32_of` in the support file | none to the output |
| Final (`run.sh`, from a clean folder) | 0 and 0 | 0 and 0 |

Left out of every count: 62 cases on which IKEMEN GO's own `div` panics (a none-typed value divided by a float between
-1 and 1 takes the int path and divides by 0), probably unreachable.

The four causes of the hand port's first run:

| Cause | Cases |
|---|---|
| An undefined value's NaN bits: Go's `math.NaN()` is `0x7ff8000000000001`, Godot's `NAN` `0x7ff8000000000000` | 55,502 |
| Godot's `asin` and `acos` clamp the argument to [-1, 1]; Go's give NaN, which IKEMEN GO makes undefined | 29,612 |
| `int32(f)` of a float64 outside int32: Go on amd64 gives MinInt32; the port took the low 32 bits | 10,130 |
| `sin` and `cos` of 2^29 or more: Go's own argument reduction and Godot's C library disagree (about 30 % of such cases; none below 2^29 in 34,000) | 1,323 |

**Every first-run error was in the boundary between Go and Godot** (a constant's bits, a library function's domain,
an implementation-defined conversion, a library's argument reduction), not in IKEMEN GO's logic, and every one sits in
the shared support file or in the translator's table mapping Go's `math` onto it, written once. With the boundary
right, the translated functions were right the first time. For the plan's risk of porting 12,000 to 28,000 lines by
hand: the hand port's first run was wrong on 12 % of operator cases, nothing an ordinary test would show, three of the
four causes only on edge values; plain float32 arithmetic and field writes (the family) were right the first time.

**Where a full runtime meets the four causes again**, so that the support file's rules are listed once:

| Cause | Where the runtime meets it | The rule |
|---|---|---|
| An undefined value's NaN bits | Every undefined value: a division or modulus by zero, an invalid logarithm, every trigger or redirect that gives none, every `SetF` of a NaN. As read, a character never sees the bits (a variable keeps `ToI` or `ToF` of it, 0), but a bit-exact comparison of values does | One constant: `S.GO_NAN` wherever Go makes `math.NaN()` |
| A float converted to an int | Every `int32(...)` of a float in the runtime: `ToI` of every value, `floor`, `ceil`, every controller parameter read as an int from a float expression, positions and times rounded to ints | `S.i32_of` (and `S.i64_of`) for every Go conversion, never GDScript's `int()` alone |
| A library function's domain | `asin`, `acos`; any other math function whose Godot version treats an argument outside its domain otherwise than Go's | The translator's math table: a function is mapped only once a run shows Godot's gives Go's results, otherwise refused |
| A library function's algorithm | `sin` and `cos` everywhere: the triggers, angles, rotations, PalFX's sine colour cycle, circular motions | The same table: Godot's or Go's ported function, chosen once (below) |

And for all arithmetic: float32 rounded after each `+ - * /`, int32 wrapped after each `+ - * <<` (the table under
"Cost" says where it is provably not needed).

**Read, not run**: `i32_of` gives what Go compiles on amd64 (CVTTSD2SL: MinInt32 outside the range). Go on arm64
converts with saturation, as I read its code generation, so IKEMEN GO itself would give other results there for such
values. The oracle is the amd64 Windows release.

## What the translator gets wrong, or could

Found on the way and fixed, none of them shown by the harness:
- **Operator precedence.** Go ranks `& | ^ << >>` with `* +`, GDScript below them; every nested binary expression is
  now parenthesised. Found by reading the HitDef output. The subsystem never wrote such a mix without parentheses,
  and neither generalisation target has one.
- **Fields and methods of an embedded struct** were written as the outer class's own: now refused. Found by the first
  HitDef run.
- **Found by review of the translator's code, now refused or fixed**: a conversion that changes the representation
  (`string(i)`, `[]byte(s)`) passed its argument through (refused); indexing a string gives a GDScript character, not
  Go's byte (refused); a closure reading a local the function assigns after the closure is made, or in a loop around
  it, would keep the old value (refused); `range` over an array did not copy it first as Go does (copies); and the
  `math` table mapped `Sqrt`, `Atan2` and `Trunc` with no case running them, `Trunc` onto a support function that did
  not exist (the table now holds only what the harness runs; anything else is refused).
- Two harness bugs: an empty list written by Go as `null` stopped a family run, and the alias cases first compared
  values with GDScript's `==`, which takes -0.0 for 0.0.

Accepted and not checked by any run (only the subsystem has a harness):
- Go's `int` and `int64` arithmetic is GDScript's int64, wrap included; an integer division by zero panics in Go and
  is an error in GDScript that the script survives.
- Slices share their elements as Go's do, but `append`, `make` and re-slicing are refused; a map's missing key gives
  the zero value through `get`; values of interface type pass through untyped.
- Everything the generalisation targets translated without a refusal.

## Value semantics

The translator's rule: Go copies a struct or an array on assignment, on passing it by value, on receiving it by value
and on ranging over it, and the output copies at the same points, except where the copy cannot be told apart: a fresh
value (a call's result or a literal); a parameter the callee never writes while writing no other value of its type
through a pointer; a receiver or range variable the function never writes. A struct literal assigned through a pointer
is written field by field, every value computed first. The hand port follows the same rule by hand, and shares the
operators' `v2`, which they read before writing `v1`. The checks: the same object passed as both operands of every
binary operator, and `vgCopies`. With the hand port's two copies in `copies` dropped, all 2,000 `vgCopies` cases fail
(a GDScript `PackedFloat32Array` is shared on assignment).

## Review and upkeep

- The machine output maps one to one onto the Go: one static function per Go function, named `T_M`, with the Go
  function named above it; `spikes/s1/port-map.md`, written by the translator, gives each one's Go span (75
  functions). Its noise is the emulation, which the hand port has too (`S.f32(...)`, `S.i32(...)`), the receiver
  passed first, and the parentheses.
- Re-translation after two synthetic upstream edits (a default for a parameter's value in VelSet, an added case in
  PosSet): **8 lines changed in the Go, 7 in the GDScript, in two places, in those two functions only.** Three runs
  on the same input give the same bytes.
- My own timing, weak evidence as ruled, estimated and not measured: writing the hand port took in the order of half
  an hour and finding its five fixes with the harness about an hour; reading the machine output of a function against
  its Go took minutes; the translator took most of a day.

## Cost

Ten operators, 200,000 evaluations each, half on floats and half on ints, values prebuilt, the loop itself subtracted,
best of five rounds, Godot 4.7.2 headless on this machine; ns an evaluation, from the last of two runs (the first gave
the same ratios within 0.01):

| Operator | Machine | Machine, copying `v2` | Hand | Plain GDScript numbers, no emulation |
|---|---|---|---|---|
| add | 1,491 | 2,278 | 1,283 | 964 |
| sub | 1,499 | 2,400 | 1,292 | 1,000 |
| mul | 1,536 | 2,449 | 1,316 | 1,020 |
| div | 1,931 | 2,728 | 1,632 | 1,178 |
| gt | 1,444 | 2,405 | 1,189 | 966 |
| eq | 1,476 | 2,359 | 1,164 | 966 |
| and | 1,172 | 2,093 | 1,003 | 829 |
| bland | 1,101 | 2,002 | 824 | 796 |
| neg | 574 | 595 | 493 | 397 |
| abs | 803 | 801 | 626 | 515 |
| **All ten** | **13,026** | **20,111** | **10,821** | **8,631** |
| Against the hand port | 1.20 | **1.86** | 1 | 0.80 |

- **As first measured, the machine port cost 2.01 times the hand port, past the proposal's limit of 2.** Two general
  rules, added after that measurement, brought it to 1.20: a struct literal assigned through a pointer is written
  field by field instead of made and copied, and IKEMEN GO's `Min` and `Max` of two ints become Godot's `mini` and
  `maxi` (not of floats, where `minf` treats NaN otherwise). The harness still gives 0 and 0.
- **The 1.20 leaves out the translator's own copy rule.** The benchmark calls the operators from hand-written code.
  A translated caller (the interpreter) passes `v2` by value to an operator that writes `v1` through a pointer, so the
  rule copies `v2` on every binary operator: **1.86 times the hand port**, close to the limit. Removing that copy needs
  a finer rule (every read of `v2` comes before the first write through `v1`), not built.
- **The price of bit-exactness is 24 to 25 % on these operators** (hand against plain; 21 to 29 % over all runs),
  **against a boxed call**: every column goes through a value object and a function call per operation, about 960 ns
  an add even with no emulation, which dilutes the ratio.

The plan's generated code (6.2) works on plain numbers, so the same costs in that shape: a tight loop of 2 million
operations on typed values, best of five rounds (`godot/inline.gd`, three runs within 1.5 ns):

| Operation | ns |
|---|---|
| float `a + b` | 19.1 |
| the same, rounded to float32 through `S.f32(...)` | 107.5 |
| the same, rounded through a local float32 scratch (`f[0] = a + b; x = f[0]`) | 28.8 |
| the same, stored into a `PackedFloat32Array` (which rounds) | 16.6 |
| int `a + b` | 19.0 |
| the same, wrapped to int32 through `S.i32(...)` | 100.7 |
| the same, wrapped inline (`((a + b + 2^31) & 0xFFFFFFFF) - 2^31`) | 25.7 |

**One float32 rounding costs about 10 ns written inline, and nothing where the value lands in float32 storage; one
int32 wrap about 7 ns inline. Through a function call each costs 80 to 90 ns**, four to five times the operation, so
generated code should round and wrap inline and keep float32 values in float32 storage.

Which operations need the emulation:

| Operation | Needs it | Why |
|---|---|---|
| float32 `+ - * /` | yes | a double result differs from Go's float32 one; rounding once after the double operation is exact for these four (a double has more than twice float32's precision) |
| `float32(x)` of a float64, `ToF` of an int value | yes | |
| comparisons of float32 or int32 values | **no** | the operands are already exact in a double or an int64 |
| float32 negation, `abs` | **no** | a sign change is exact |
| int32 `+ - *`, `<<` | yes | they can overflow |
| int32 `/` | only for MinInt32 / -1 | |
| int32 `%`, `& \| ^`, `~`, `>>` by less than 32 | **no** | the result stays in range |
| `int32(f)` of a float64, `floor`, `ceil` | yes | Go's conversion on amd64 (MinInt32 outside the range) |
| `exp`, `log`, `tan`, `atan`, `pow` | the float32 rounding of the result only | Godot's functions gave Go's results on every case run here; no proof for all inputs |
| `sin`, `cos` | Go's own functions | above |
| `asin`, `acos` | a domain guard | above |

## Generalisation

The translator on code it was not built for, in spike S2's headless tree (the whole package, type-checked): nothing
ported, every construct counted. It is unchanged since its first run on these targets except for the refusals that
run and the review above led to (embedded structs; conversions, string indexing, stale captures, the `math` table);
all three targets were run again on the final translator, and the refusals are counted in its output. `HitDef.clear`
does not exist in v1.0.0: `HitDef.reset` and `HitDef.finalizeParams`, where the defaults are set, stand in.

| | HitDef: `hitDef.Run`, `runSub`, `HitDef.reset`, `finalizeParams`, `Char.hitResultCheck` | All 147 controller `Run` methods | VarSet family: `varSet`, `varRangeSet`, `varRandom` |
|---|---|---|---|
| Functions with no refusal | 1 of 5 (`hitDef.Run`; `runSub` 2 refusals, `reset` 4, `finalizeParams` 44, `hitResultCheck` 41) | 48 of 147 | 0 of 3 |
| Refusals | 91 | 258 | 3 |
| **Pointers to a scalar or an element** | **49**: 42 `ifierrset(&hd.field, default)` or `ifnanset`, how `finalizeParams` sets HitDef's defaults; 2 `*dst = src`; 5 in `hitResultCheck` (`&c.attackMul`, `&getter.pos[0]`, `&...targetedBy[i][1]`) | 7 | |
| **Embedded struct fields** | **35** (`Char`'s embedded `CharSystemVar`: `bindPos`, `envShake`, `sizeWidth`...) | **137** | |
| **Closures assigning to a local** (Go shares it; a GDScript lambda captures by value) | | **79** | 3 |
| Closures reading a local assigned later | | 5 | |
| Slices and maps: `append`, `make`, re-slicing, range over a map | 2 + 0 + 2 + 0 | 2 + 9 + 0 + 2 | |
| Interface method calls | | 3 | |
| Go's library (`fmt`, `strings`, `os`, `gob`, `filepath`, `math.Min`) | 2 | 8 | |
| Other assignment forms | | 4 | |
| `defer` | 1 (S2's own observer hook, not IKEMEN GO's) | 2 | |
| Handled where met: struct copies, arrays as values, pointers to structs, indexing, closures that only read, multiple returns, globals through `sys` | yes | yes | |
| Labels and goto; unsigned and 64-bit ints | none met | none met | none met |

Of the 99 `Run` methods with a refusal, **83 are refused only for closures assigning to a local or for embedded
fields**. Both have a mechanical rule, not built: a local a closure assigns to becomes a one-element box shared by the
closure, and an embedded struct's fields are laid into the class that embeds it. HitDef's largest gap is the pointer
to a scalar: its defaults are set through `ifierrset(&field, value)`, which a rule could pass as a container and a
key; `hitResultCheck` also takes `&getter.pos[0]`, a pointer to an array element, and `append`s to slices other code
holds.

## The math functions

Godot's built-ins against Go's `math` package, on 10 million seeded float32 arguments (8 million in ±10^4, 1 million
in ±2π, 1 million small angles in ±10^-3; `ln` given |x|), the arguments a character produces: `oracle -math` and
`godot/mathcheck.gd`. On Windows 11, x86_64, with the official Godot 4.7.2 Windows build, whose built-ins are the C
library that build links. Each result compared before and after IKEMEN GO rounds it to float32:

| Function | Route | float64 results differing from Go's | float32 results differing | ns a call |
|---|---|---|---|---|
| sin | Godot's built-in | 2,590,674 | **0** | 40 |
| sin | `S.go_sin`, Go's ported | 0 | 0 | 754 |
| cos | Godot's built-in | 2,827,472 | **0** | 38 |
| cos | `S.go_cos`, Go's ported | 0 | 0 | 708 |
| tan | Godot's built-in | 3,012,527 | **0** | 21 |
| atan | Godot's built-in | 2,438,492 | **0** | 15 |
| exp | Godot's built-in | 211,338 | **0** | 15 |
| ln | Godot's built-in | 191,073 | **0** | 39 |

The two libraries differ underneath on a fifth to a third of calls (by the last bit, as far as the float32 results
show), and the float32 rounding hid every one of those differences here. It cannot hide them all: a difference shows
when the double results straddle a float32 rounding boundary, about one in 2^28 of the differing calls (a double's
53 bits against a float32's 24, either side of the boundary), so of the order of one call in a billion for `sin` and
`cos` in this range; none in these 10 million. Above 2^29 the two disagree
outright (day 1: about 30 % of such arguments). The choice, which is the owner's:

- **Godot's built-ins**: about 40 ns a call, no Go notice to carry, and a rare difference left in the trace (the
  estimate above), plus the large arguments, which the support file can still send to Go's functions (a check of the
  argument's size per call).
- **Go's functions, ported**: the same bits as IKEMEN GO on every argument, at 18 times the cost (about 0.7 µs a
  call), and Go's BSD notice in the game.

`tan`, `atan`, `exp` and `ln` have no Go port in the support file; the same estimate applies to them.

## Against the proposal's "no" results

| Result that says no | Measured |
|---|---|
| After fix-ups the machine port still mismatches, or reaching zero took hand edits in more than 1 function in 5 | **Not met**: 0 mismatches, no hand edit to the output |
| The translator is larger than the hand port it replaces, with no sign it generalises | **Larger** (1,832 lines of Go without blank and comment-only lines, against 376 of GDScript counted the same way). Signs it generalises: 48 of 147 `Run` methods with no refusal, and 83 of the other 99 refused only for two constructs with known rules. Against it: HitDef needs a third rule (pointers to scalars) and `append` |
| The machine output is slower than the hand port by more than 2 times on the operator benchmark | **Met as first measured (2.01).** 1.20 after two general rules added since; **1.86 with the copy a translated caller makes** |
| A function takes longer to review than to hand-port (weak, does not decide alone) | Estimated, not measured: review minutes a function; the hand port of the subsystem in the order of half an hour; the translator most of a day |

## Not settled by S1

- **S1 ported only easy code.** Neither route touched hit resolution, where the translator has 41 refusals and a hand
  port meets the same copy-against-reference traps with no harness, so S1 gives no error rate there for either.
- The rules for closures assigning to locals, embedded structs, pointers to scalars and the operators' `v2` copy are
  named, not built or run.
- The constructs the generalisation accepted were not run; only the subsystem has a harness.
- The benchmark covers operators only, on one machine; the plan's Milestone 1a benchmark is the place for the
  runtime as a whole.
- Godot's math built-ins matched Go's after float32 rounding on every one of 10 million arguments, while differing
  underneath on up to a third of them: a sample and an estimate, not a proof, and on one platform.
