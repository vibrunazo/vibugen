# Spike S1: translating IKEMEN GO's behaviour code to GDScript by machine, the result

Plan section 11, Milestone 0: "Take one subsystem of the cut IKEMEN GO behaviour code (the expression operators and
one controller family), translate it to GDScript mechanically, and compare the result with a hand port for
correctness and readability." Run on 2026-12-10 and 2026-12-11 under the orchestrator's ruling on the proposal. The
harness, both ports and the translator are in `spikes/s1/` (its README has the layout, the stubs, the value rule and
the licences). This page is the record the plan asks for; the decision is the owner's.

## What was compared

- **The subsystem**: IKEMEN GO v1.0.0's `BytecodeValue` and its 34 operators and functions MUGEN documents, and the
  controllers PosSet, PosAdd, VelSet, VelAdd and VelMul with the `Char` methods they call: about 840 lines of Go,
  copied verbatim into the oracle, which links them as they are.
- **The cases**: 811,700 for the operators (every pair of 47 edge values per operator, 20,000 seeded random cases
  each, both of `pow`'s bit orders, the same object on both sides of every binary operator, the four range forms) and
  12,000 for the family and for `vgCopies`, a synthetic function of ours in which Go copies an array and a struct on
  assignment and when passing them. Equal means equal bits: a value's type and float64 bits, a character's fields as
  float32 bits.
- **The hand port**: written first, from the Go alone, before any result (520 lines of GDScript).
- **The machine port**: `spikes/s1/translate`, a deterministic translator built on go/packages and go/types, which
  refuses by construct and line what it cannot translate exactly (1,750 lines of Go). Its output for the subsystem is
  847 lines, with no refusal; it was never edited by hand.
- Both share `godot/support.gd`: Go's int32 and float32 arithmetic in GDScript, and Go's sine and cosine, ported.

## Correctness

| | Hand port | Machine port |
|---|---|---|
| First run, operators | **96,567 of 811,638 differ** | 0 of 811,638, on the support file as fixed on day 1 |
| First run, family and copies | 0 of 12,000 | 0 of 12,000 |
| The machine port on day 1's first-run support and Godot's math | | **96,567 of 811,638**: the same cases, the same four causes |
| Fixes to reach zero | 5 functions, and `i32_of` in the support file | none to the output |
| Final | 0 and 0 | 0 and 0 |

Left out of every count: 62 cases on which IKEMEN GO's own `div` panics (a none-typed value divided by a float between
-1 and 1 takes the int path and divides by 0), probably unreachable.

The four causes of the hand port's first run, and the machine port's on the same footing:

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

Changes to the translator during day 2, none needed for the harness to pass:
- named constants keep their names (readability);
- fields and methods reached through an embedded struct are refused (found by the generalisation, which would
  otherwise have translated them wrongly without a refusal);
- every nested binary expression is parenthesised (found by reading the HitDef output: Go ranks `& | ^ << >>` with
  `* +`, GDScript below them; the subsystem never wrote such a mix without parentheses, so the harness could not show
  it, and neither generalisation target has one);
- declarations are ordered by file and line, and the Go line spans moved from the output into a port map
  (`spikes/s1/port-map.md`), for determinism and a local diff;
- two cost rules (below).

Two harness bugs were also found and fixed on the way: an empty list written as `null` by Go stopped a family run, and
the alias cases first compared values with GDScript's `==`, which takes -0.0 for 0.0.

## Value semantics

The rule (the translator's, and the hand port's): copy where Go copies, except where the copy cannot be told apart (a
fresh value; a parameter, receiver or range variable the function never writes while writing no other value of its
type through a pointer). Struct literal assigned through a pointer: written field by field, every value computed
first. The checks: the same object passed as both operands of every binary operator, and `vgCopies`. With the hand
port's two copies in `copies` dropped, all 2,000 `vgCopies` cases fail (a GDScript `PackedFloat32Array` is shared on
assignment).

## Review and upkeep

- The machine output maps one to one onto the Go: one static function per Go function, named `T_M`, with the Go
  function named above it; `port-map.md` gives each one's Go span (76 functions). Its noise is the emulation, which
  the hand port has too (`S.f32(...)`, `S.i32(...)`), the receiver passed first, and the parentheses.
- Re-translation after two synthetic upstream edits (a default for a parameter's value in VelSet, an added case in
  PosSet): **8 lines changed in the Go, 7 in the GDScript, in those two functions only.** Three runs on the same input
  give the same bytes.
- My own timing, weak evidence as ruled, and not measured, only estimated: writing the hand port of the subsystem
  took in the order of half an hour and finding its five fixes with the harness about an hour; reading the machine
  output of a function against its Go took minutes; the translator took most of a day.

## Cost

The same 2,000,000 operator evaluations (ten operators, half on floats, half on ints, values prebuilt), in ns an
evaluation, the loop itself subtracted, best of five rounds, Godot 4.7.2 headless on this machine:

| | Machine, as first measured | Machine, with two rules | Hand | Plain GDScript numbers, no emulation |
|---|---|---|---|---|
| Ten operators, summed | 20,956 | 12,592 | 10,420 to 10,702 | 8,301 to 8,577 |
| Against plain | 2.44 | 1.52 | 1.21 to 1.29 | 1 |

**As first measured, the machine port was 2.01 times the hand port's cost, past the proposal's limit of 2.** Two
general rules brought it to 1.18: a struct literal assigned through a pointer is written field by field instead of
being made and copied, and IKEMEN GO's `Min` and `Max` of two ints become Godot's `mini` and `maxi` (not of floats,
where `minf` treats NaN otherwise). Both were added after the measurement; the harness still gives 0 and 0.

**The price of bit-exactness is 21 to 29 % on these operators** (hand against plain). Which operations need the
emulation:

| Operation | Needs it | Why |
|---|---|---|
| float32 `+ - * /` | yes | a double result differs from Go's float32 one; rounding once after the double operation is exact for these four (the double has more than twice float32's precision) |
| `float32(x)` of a float64, `ToF` of an int value | yes | |
| comparisons of float32 or int32 values | **no** | the operands are already exact in a double or an int64 |
| float32 negation, `abs` | **no** | a sign change is exact |
| int32 `+ - *`, `<<` | yes | they can overflow |
| int32 `/` | only for MinInt32 / -1 | |
| int32 `%`, `& \| ^`, `~`, `>>` by less than 32 | **no** | the result stays in range |
| `int32(f)` of a float64, `floor`, `ceil` | yes | Go's conversion on amd64 (MinInt32 outside the range) |
| `exp`, `log`, `tan`, `atan`, `pow`, `sqrt` | the float32 rounding of the result only | Godot's functions gave Go's results on every case here |
| `sin`, `cos` | Go's own functions | above |
| `asin`, `acos` | a domain guard | above |

## Generalisation

The translator, unchanged, on code it was not built for, in spike S2's headless tree (whole package, type-checked):
nothing ported, every construct counted. "Met" counts uses; a refusal is the output's `S.refused(...)` at that point.

| Construct | HitDef (`hitDef.Run`, `runSub`, `HitDef.reset`, `finalizeParams`; `Char.hitResultCheck`) | All 147 controller `Run` methods | VarSet family |
|---|---|---|---|
| Functions | 5 (1,099 lines out) | 147 (2,996 lines out) | 3 |
| Functions with no refusal | 1 (`hitDef.Run`) | 48 | 0 |
| Struct values copied on assignment and when passed | 1, handled | 5, handled | |
| Arrays as values | 9, handled | 6, handled | |
| Pointers to structs | handled (a reference) | handled | |
| **Pointers to a scalar or an element** | **49 refused**: 42 of them `ifierrset(&hd.field, default)` or `ifnanset`, how `finalizeParams` sets HitDef's defaults | 7 refused | |
| Slices and maps: indexing | 168, handled | 258, handled | |
| Slices and maps: `append`, `make`, re-slicing, range over a map | 2 + 0 + 2 + 0 refused | 2 + 9 + 0 + 2 refused | |
| Interfaces | none | 3 interface method calls refused | |
| **Closures** | 56, handled | 161; **79 refused: they assign to a local of the function around them** (Go shares it; a GDScript lambda captures by value) | 3, all refused for that |
| Multiple returns | 1, handled | 6, handled | |
| Labels and goto | none | none | none |
| Unsigned and 64-bit ints | none | none | none |
| **Embedded structs** | **35 refused** (`Char`'s embedded `CharSystemVar`: `bindPos`, `envShake`, `sizeWidth`...) | **137 refused** | |
| Globals reached through `sys` | 4, handled | 56, handled | |
| Go's library (`fmt`, `strings`, `os`, `gob`, `filepath`, `math.Min`) | 2 refused | 8 refused | |
| `defer` | 1 (S2's own observer hook, not IKEMEN GO's) | 2 | |
| Operator precedence differences | none | | |

Of the 99 `Run` methods with a refusal, **90 are refused only for closures assigning to a local or for embedded
fields**. Both have a mechanical rule, not built in the two days: a local a closure assigns to becomes a one-element
box shared by the closure, and an embedded struct's fields are laid into the class that embeds it (a use of the
embedded struct as a whole then refused). HitDef's largest gap is the pointer to a scalar: its defaults are set
through `ifierrset(&field, value)` and `ifnanset`, which a rule could pass as a container and a key; `hitResultCheck`
also takes `&getter.pos[0]`, a pointer to an array element, and `append`s to slices other code holds. What the
translator accepted in these targets was read, not run: no harness compares them.

## Against the proposal's "no" results

| Result that says no | Measured |
|---|---|
| After fix-ups the machine port still mismatches, or reaching zero took hand edits in more than 1 function in 5 | **Not met**: 0 mismatches, no hand edit to the output |
| The translator is larger than the hand port it replaces, with no sign it generalises | **Larger** (1,750 lines of Go against 520 of GDScript for this subsystem). Signs it generalises: 48 of 147 `Run` methods with no refusal, and 90 of the other 99 refused only for two constructs with known rules. Against it: HitDef needs a third rule (pointers to scalars) and its `append`s |
| The machine output is slower than the hand port by more than 2 times on the operator benchmark | **Met as first measured (2.01)**; 1.18 after two general rules added since |
| A function takes longer to review than to hand-port (weak, does not decide alone) | Estimated, not measured: review minutes a function; the hand port of the subsystem in the order of half an hour; the translator most of a day |

## Not settled by S1

- The rules for closures assigning to locals, embedded structs and pointers to scalars are named, not built or run.
- The constructs the generalisation accepted were not run; only the subsystem has a harness.
- The benchmark covers operators only, on one machine; the plan's Milestone 1a benchmark is the place for the
  runtime as a whole.
- Go's `math` functions other than sine and cosine matched Godot's on every case here; that is not a proof for all
  inputs.
