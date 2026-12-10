# Spike S1: translating IKEMEN GO's behaviour code to GDScript by machine

Plan section 11 and the proposal the orchestrator ruled on: take one subsystem of IKEMEN GO's behaviour code, the
expression operators and one controller family, translate it to GDScript by machine, port it by hand, and compare the
two on correctness (bit for bit against IKEMEN GO's own code), review, upkeep and cost. Two working days.

## The subsystem

- **The operators**: IKEMEN GO v1.0.0's `BytecodeValue` and the 34 operators and functions MUGEN documents
  (`src/bytecode.go` 75-83, 1086-1186, 1346-1788; `Min`, `Abs`, `Pow`, `Btoi` from `src/common.go`).
- **The family**: PosSet, PosAdd, VelSet, VelAdd and VelMul (`src/bytecode.go` 5777-5924) and the `Char` methods they
  call (`src/char.go` 7467-7519).
- **Copies**: `vgCopies` (`oracle/stubs.go`), a synthetic function of ours in which Go copies an array and a struct
  on assignment and when passing them, which the family alone does not exercise.

## Layout and running it

| Path | What |
|---|---|
| `oracle/ikemen_ops.go`, `oracle/ikemen_family.go` | IKEMEN GO's code, copied verbatim by line range, which the oracle links as it is |
| `oracle/stubs.go` | What that code reaches outside itself (below), and `vgCopies` |
| `oracle/main.go` | Writes seeded cases and the results IKEMEN GO's code gives for them; compares a port's results, bit for bit |
| `godot/support.gd` | Go's int32 and float32 arithmetic in GDScript, written once and shared by both ports; and Go's `math.Sin` and `math.Cos`, ported |
| `godot/hand/` | The hand port, and its adapter for the runner |
| `translate/` | The translator (below); `translate/header.txt` heads every file it writes |
| `godot/machine/ikemen.gd` | The translator's output for the subsystem, never edited by hand; `godot/machine/adapter.gd` is harness |
| `port-map.md` | Each translated function and its Go source span, written by the translator |
| `godot/bench.gd` | The cost benchmark: machine, hand, and plain GDScript numbers |
| `godot/inline.gd` | The cost of one float32 rounding and one int32 wrap on plain numbers, in each form |
| `godot/runner.gd` | Reads the cases, runs one port, writes its results in the oracle's format, times the run |
| `run.sh` | All of it: `spikes/s1/run.sh <work folder> hand` (or `machine`) |
| `godot/hand-first/` | The hand port as it first ran, with the support file it ran with (below) |
| `firstrun.sh` | Both ports on that first-run footing: `spikes/s1/firstrun.sh <work folder>` |
| `godot/mathcheck.gd` | Godot's math built-ins and the ported Go functions against Go's, on the 10 million arguments `oracle -math <folder>` writes: `godot --headless --path spikes/s1/godot -s mathcheck.gd -- <folder>` |

The cases: 811,700 for the operators (every pair of a table of 47 edge values, int, float, bool, none and undefined,
for each operator; 20,000 seeded random cases each; for `pow` both bit orders; the same value on both sides of every
binary operator; four range forms), and 12,000 for the family and the copies (2,000 each). A result is the value's type
and its float64 bits, or a character's fields as float32 bits; equal means equal bits.

## Licences

The copied Go in `oracle/` is IKEMEN GO's, under its MIT licence (`LICENCE-IKEMEN-GO.txt`). **GDScript translated or
ported from IKEMEN GO's source is a port of it and carries IKEMEN GO's notice**, by hand or by machine: the hand port's
files say so, and so must every file the translator writes. The same would hold for a whole runtime made this way.
`support.gd`'s `go_sin` and `go_cos` are a port of Go's `math` package and carry Go's BSD notice
(`LICENCE-Go.txt`). The rest of `support.gd`, the oracle's own code, the runner and the adapters are vibugen's.

## Stubs

Each stub, and why it cannot change a result the harness compares, or which field of a case varies it where it can.

| Stub | Stands for | Why it cannot hide a difference |
|---|---|---|
| `UndefinedFormatter` | `ToAny`'s value for an undefined value | Only for printing; nothing here calls `ToAny` |
| `OpCode`, `OC_range_*` | the range opcodes | `rangeCheck` only compares them by identity; the cases use all four |
| `BytecodeExp.evalF` | evaluating a parameter's expression | Returns the case's value: the evaluator is outside the subsystem, and the value is varied (signed zeros, NaN, 1/3, 2^31 - 1, random) |
| `Char` | the fields the family reads and writes | Every field is set from the case and compared after: positions, velocities, facing (±1), `localscl` (five values), ground level, platform y, binding |
| `isPlayerType`, `enemyNearP2Clear` | the character's kind; the enemy cache | Varied (`playertype`); the clears are counted and compared (`nearclears`) |
| `sys.cgi[pn]` | the character's versions, read by `pow` | Varied: each `pow` case runs with and without the old bit order |
| `sys.cam.Pos[0]` | the camera's x, read by PosSet | Varied (`camx`) |
| `sys.charList.enemyNearChanged` | the flag `setPosX` raises | Compared |
| `sys.playerID` | whether the bound-to player exists | Varied (`players`, `bindtoid` 0 to 3) |
| `sys.printBytecodeError` | an error message | Prints only; changes no state |
| `StateControllerBase.run` | the compiled controller's parameter loop | Runs the case's parameters in the case's order: x, y and z in random subsets and orders |
| `getRedirectedChar` | `redirectid` | The case picks the character itself, another (with its own `localscl`), or none |

## Go's value semantics

Go copies a struct or an array when it assigns one or passes one by value; a GDScript object, `Array` and
`PackedFloat32Array` are shared. The rule both ports follow: **copy where Go copies** (`copy()` for a value,
`duplicate()` for an array), except a value passed by value that the callee never writes (the operators' `v2` and
`v3`), which may be shared. The cases that check it: the same value on both sides of every binary operator, and
`vgCopies`. Dropping the two copies in the hand port's `copies` made all 2,000 of those cases fail.

## Results

### Day 1: the hand port

Written from the Go alone, before any result. **First run: 96,567 of 811,638 operator cases differed; 0 of 12,000
family and copy cases.** By cause:

| Cause | Cases | Fixed in |
|---|---|---|
| An undefined value's NaN: Go's `math.NaN()` is `0x7ff8000000000001`, Godot's `NAN` `0x7ff8000000000000` | 55,502 | `BV.set_undefined` |
| Godot's `asin` and `acos` clamp their argument to [-1, 1]; Go's give NaN, which IKEMEN GO makes undefined | 29,612 | `asin_`, `acos_` |
| `int32(f)` of a float64 outside int32: Go on amd64 gives MinInt32 (CVTTSD2SL); the port took the low 32 bits | 10,130, over every int operator | `support.gd`'s `i32_of` |
| `sin` and `cos` of 2^29 or more: Go reduces the argument its own way (Payne-Hanek); Godot's C library differs in about 30 % of such cases. Below 2^29, none of 34,000 differ | 1,323 | `sin_`, `cos_`, with Go's functions ported into `support.gd` |

After the fixes (five functions and `i32_of`; Go's sine and cosine added to the support file): **0 of 811,638 and 0
of 12,000**. Left out: 62 cases on which IKEMEN GO's own code panics (`div` of a none-typed value by a float
between -1 and 1: the int path truncates the divisor to 0); GDScript reports a division by zero on them.

### First runs

`godot/hand-first/` is the hand port as it first ran, rebuilt from the fixed one by undoing its five marked fixes, with
the support file as it was then; its results are byte for byte the first run's (checked against that run's output,
kept outside the repository), 96,567 of 811,638 operator cases differing. `firstrun.sh` runs it, and runs the
translator's output with the boundary as day 1 first had it (the low-32-bit `i32_of`, Godot's own `sin`, `cos`,
`asin`, `acos` and `NAN`): the same 96,567, and the same bytes as the hand port's. The translator's literal first
output was not kept: it wrote named constants as their values and no parentheses, and gave 0 and 0 on the fixed
support file, as every later output has.

### The translator

```bash
cd spikes/s1/translate && go build -o translate .
./translate -dir ../oracle -files ikemen_ops.go,ikemen_family.go,stubs.go -out ../godot/machine/ikemen.gd \
  -header header.txt -portmap ../port-map.md [-report report.md]
./translate -dir <a package> -funcs T.M,F,... -out <file.gd> -report report.md    # a selection, for the counts
```

Its rules are in the comment at the head of `translate/main.go`: a struct is an inner class and every function a
static function of the module (`T_M` for a method); Go's copies are made where Go makes them, except where they cannot
be told apart; sized ints wrap and float32 rounds after each operation; Go's `math` maps onto Godot's where the two
agree and onto `support.gd` where they do not; every nested binary expression is parenthesised; what it cannot
translate exactly it refuses, by construct and line. The same input gives the same bytes.

### Day 2: the machine port, and the rest

The result, with every number, is `docs/spike-s1.md`. In short: the machine port matched every case on its first run,
with no edit to its output; run on day 1's first-run support file, its results are byte for byte the hand port's first
run, so every first-run error was in the boundary between Go and Godot, written once. Two upstream edits changed 7
lines of the output, in the two functions edited. As first measured it cost 2.01 times the hand port; two general rules
brought that to 1.20, and 1.86 counting the copy of `v2` a translated caller makes. The translator on all 147
controller `Run` methods: 48 translate with no refusal, and 83 of the other 99 are refused only for closures assigning
to a local or for embedded struct fields.
