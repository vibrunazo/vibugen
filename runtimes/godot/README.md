# The Godot runtime

`vibugen_runtime/` is the runtime a compiled character runs on: pure GDScript, emitted into a game at
`res://vibugen_runtime/` (plan 7.3, 7.4). It is ported from IKEMEN GO v1.0.0 by hand, function by function, and each
ported function has its row in [docs/port-map.md](../../docs/port-map.md). This folder is also a Godot project of its
own, where the differential harness runs: there `res://vibugen_runtime/` is the runtime itself.

## Layout

| Path | What |
|---|---|
| `vibugen_runtime/core/support.gd` | Go's float32 rounding, int32 wrapping and conversions, written once for every ported function; Go's sine and cosine, ported |
| `vibugen_runtime/core/value.gd` | IKEMEN GO's `BytecodeValue` and its operators: the generated code's fallback where a value may be undefined or its type is known only at run time |
| `vibugen_runtime/core/entity.gd`, `world.gd`, `state_runner.gd` | An entity, the world that owns the tick, and the runner of an entity's states |
| `vibugen_runtime/LICENCE-IKEMEN-GO.txt`, `LICENCE-Go.txt` | The notices the runtime carries into every game built with it |
| `harness/oracle/` | The oracle, a Go program: IKEMEN GO's functions copied verbatim by line range (with IKEMEN GO's notice beside them), the stubs they reach, the seeded cases, and the bit-for-bit comparison |
| `harness/runner.gd`, `harness/value_adapter.gd` | Run a port on the oracle's cases in headless Godot and write its results in the oracle's format |
| `harness/run.sh` | All of it: `runtimes/godot/harness/run.sh <work folder> [ops\|math]` |
| `harness/mathcheck.gd` | Godot's math functions and the ported Go sine and cosine against Go's, on the 10 million arguments `oracle -math` writes |
| `harness/inline.gd` | The cost of a float32 rounding and an int32 wrap in each form generated code can take, after checking that a store into a `PackedInt32Array` wraps as Go's int32 arithmetic does |
| `harness/unscanned.sh`, `harness/load_all.gd` | Every runtime script loaded in a project the editor has never scanned |

Go (cgo off) and Godot 4.7 (`godot` on `PATH`, or `GODOT`) run them.

The oracle still writes the cases of the PosSet family (`ikemen_family.go`), which spike S1 ported. The family's
port moves into the runtime when a fixture needs it, and its cases run again then; `run.sh` does not run them now.

## Rules

- **Names.** The runtime names its own scripts, and generated code names the runtime, through `preload` constants,
  never through a global class name. Godot learns global class names only from the editor's scan of a project, and a
  compiled character must run in a project the editor has not scanned: `harness/unscanned.sh` checks it. The
  runtime's types keep a `class_name` with the `Vibugen` prefix for people who open the project in the editor.
- **Arithmetic.** Every float operation of a ported function rounds to float32 and every int operation that can
  overflow wraps to int32, through `support.gd` or inline, as spike S1 settled (`docs/spike-s1.md`).
- **Licences.** The runtime is a port of IKEMEN GO's code and carries IKEMEN GO's MIT notice; `support.gd`'s sine and
  cosine are a port of Go's and carry Go's BSD notice. The oracle's copied code carries IKEMEN GO's notice beside it.
  The rest, the harness's own code included, is vibugen's.

## Stubs

What the oracle's copied code reaches outside itself (`harness/oracle/stubs.go`). Each stub, and why it cannot change
a result the harness compares, or which field of a case varies it where it can.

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
