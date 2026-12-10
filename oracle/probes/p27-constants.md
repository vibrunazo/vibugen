# Probe 27: the constants the IR holds, against const() in IKEMEN GO

The IR holds a character's constants as the loaded character holds them (`docs/ir-spec.md` section 2): each value
`const(name)` reads, without the read-time factor, and the constants table. This probe checks every one of them
against what `const()` gives in a match on stock IKEMEN GO v1.0.0, bit for bit, read by the character itself and by
its enemy.

## The fixture

`tests/synthetic-fixtures/vgconst`, written by `compiler/cns/vg_constants_test.go` (`VG_WRITE_FIXTURE=1 go test -run
TestConstFixture`; `TestConstFixture` checks the committed files are what it writes). Its `reader.st` holds one
`[Statedef -2]`: every tick, for each of the 136 character constants of `vgCharConsts` and 18 names of the constants
table (the engine's 15 defaults, two of the fixture's own, and `movement.jump.changeanim.threshold`), it stores `const(name)` in `var(100 + k)` for an int and
`fvar(100 + k)` for a float, and `enemy, const(name)` at `1000 + k`. `vgconst.vars` is the `-vgvars` list of all of
them. The defs differ in their cns file, their localcoord and their version:

| .def | cns | localcoord | mugenversion |
|---|---|---|---|
| `vgconst.def` | `full.cns`: every key `Char.load` reads, each with its own value, some written to try the reader | 640, 480 | 1.0 |
| `vgconst-empty.def` | `empty.cns`: none | (320, 240) | 1.0 |
| `vgconst-empty640.def` | `empty.cns` | 640, 480 | 1.0 |
| `vgconst-old.def` | `empty.cns` | (320, 240) | 04,14,2001 |
| `vgconst-bola.def` | `bola.cns`: Bola's `[Data]`, `[Size]`, `[Velocity]` and `[Movement]`, copied from its cns file | (320, 240) | 04,14,2001 |
| `vgconst-lang.def` | `[Files]`: `empty.cns`, `reader.st`; `[en.Files]`: `full.cns`, `langonly.st` | `[en.Info]` only: 640, 480 | 1.0 |

Four matches, each side recording its own constants and its enemy's: a, `vgconst` against `vgconst-empty`; b,
`vgconst-empty640` against `vgconst-old`; c, `vgconst-bola` against `vgconst-empty`; d, `vgconst-lang` against
`vgconst-empty`.

## Expected, written before the run

Read in IKEMEN GO v1.0.0 (`char.go`: `Char.load`, `Char.initConstants`, `CharSize.init`, `CharVelocity.init`,
`CharMovement.init`, `CharData.init`; `bytecode.go`: `BytecodeExp.run_const`; `compiler.go`: `const()`'s default
case):

1. **A character reading its own constants reads the IR's values, bit for bit.** `run_const` multiplies a scaled one
   by `(320 / c.localcoord) / oc.localscl`, and when `c` is `oc` that is `(320 / c.localcoord)` over the same quotient
   stored at load as `c.localscl`: exactly 1.
2. **The engine's defaults are scaled at load** by `localcoord[0] / 320` where `Char.initConstants` scales them (most
   size, movement, KO and recover values), and **written values are not**: so `vgconst-empty640` reads twice
   `vgconst-empty`'s scaled defaults and the same unscaled ones (`movement.stand.friction`, `velocity.walk.fwd.x`),
   and `vgconst` reads what `full.cns` writes. `TestConstantsLoaded` pins 16 of these from the reading, under the
   checks' own configuration.
3. **Run and air jumps default to the jump velocities** `[Velocity]` writes, when it does not write their own.
4. **The version changes nothing here:** neither `Char.load` nor `Char.initConstants` reads `mugenver` or `ikemenver`,
   so `vgconst-old` reads what `vgconst-empty` reads.
5. **An enemy's scaled constant is multiplied by the owner's scale over the reader's.** At the pin's game width (1280,
   IKEMEN GO's default) that is exactly 0.5 for a 320 reader of a 640 owner and 2 for a 640 reader of a 320 owner; an
   int or an unscaled float reads as the owner's.
6. **The table:** the engine's defaults, then the release's `data/common.const` (under the pin it sets
   `Default.LegacyGameDistanceSpec` to 1), then the character's `[Constants]`, so `vgconst` reads `vg.pin.common` 7 and
   `default.attack.lifetopowermul` 0.25. A name the table lacks reads 0 (`run_const` reads a map). `const(name)` with no
   opcode of its own compiles to a run-time lookup in the owner's table (`OC_const_constants`), so `enemy, const(name)`
   reads the enemy's table.

Added after the first run, when `TestConstAudit` found that MUGEN's `const(movement.jump.changeanim.threshold)` is no
character constant (read before the second run):

7. **`const(movement.jump.changeanim.threshold)` reads the table, not `[Movement]`:** `Char.load` reads no
   `jump.changeanim.threshold` and `const()` has no case for it, so `vgconst`, which writes it in `[Movement]`, reads 0
   (`docs/ikemen-vs-mugen.md`).

Added for a `.def`'s language sections, read before their run (`char.go`: `Char.load`'s `info` and `files` cases;
`compiler.go`: `CharCompiler.Compile`'s):

8. **`[<language>.Files]` and `[<language>.Info]` are taken over the plain ones by `Char.load`, and not by the
   compiler.** The configured language is `en` (IKEMEN GO's default; the pin does not set it). `vgconst-lang.def`'s
   `[Files]` names `empty.cns` and `reader.st`, its `[en.Files]` names `full.cns` and `langonly.st`, and its `[en.Info]`
   gives `localcoord = 640, 480`. So its constants are `full.cns`'s at localcoord 640, as `vgconst`'s, and its enemy
   reads them through the factor 0.5. `CharCompiler.Compile` reads only the first plain `[Files]` for the command and
   state files, so its states are `reader.st`'s, and `langonly.st` (which sets `var(99)` to 1 every tick) is not
   compiled: `var(99)` stays 0.

## How it is run

```bash
VG_CHARS=tests/synthetic-fixtures/vgconst bash oracle/run.sh <release> <run folder> oracle/probes/p27a.input <out> \
  -p1 vgconst/vgconst.def -p2 vgconst/vgconst-empty.def -vgvars "$(tr -d '\n' < tests/synthetic-fixtures/vgconst/vgconst.vars)"
# p27b.input: -p1 vgconst/vgconst-empty640.def -p2 vgconst/vgconst-old.def
# p27c.input: -p1 vgconst/vgconst-bola.def -p2 vgconst/vgconst-empty.def
# p27d.input: -p1 vgconst/vgconst-lang.def -p2 vgconst/vgconst-empty.def
cd compiler && VG_ORACLE_RUN=<run folder> VG_CONST_TRACES=<out> go test -vet=off -count=1 -run TestConstantsAgainstOracle -v ./cns
```

The test compiles each side under the run folder (the release's data, the pin's configuration) and compares the
trace's last `V` line of each slot with the IR: own values as the IR holds them, the enemy's through the factor of
expectation 5, computed in float32 as `run_const` computes it, floats as bit patterns (the tracer writes `%.9g`,
enough for a float32).

## Result

*Run* on stock IKEMEN GO v1.0.0 under the pin (pin `6858b517bd873cd7`, four matches), 70 frames each, every tick recorded: the last
`V` line of each slot (0 is P1, 1 is P2) compared with the IR of each side compiled under the run folder.

- **Every expectation held: 2,464 of 2,464 values equal, floats bit for bit**: 4 matches, 2 sides, 136 constants and
  18 table names, each read by the character itself and by its enemy.
- 1 and 2: own reads equal the IR exactly, `vgconst-empty640`'s scaled defaults twice `vgconst-empty`'s, written
  values as written (`full.cns`'s `air.back = -.5` reads -0.5, `attack = 101.9` reads 101).
- 3: `velocity.runjump.fwd.x` and `velocity.airjump.back.x` read `full.cns`'s jump velocities.
- 4: `vgconst-old` (04,14,2001) reads what `vgconst-empty` (1.0) reads; `vgconst-bola` reads Bola's sections under its
  own version.
- 5: the enemy's scaled constants read at 0.5 and 2 times the owner's, its ints and unscaled floats as the owner's.
- 6: `vgconst` reads `vg.pin.common` 7 and `default.attack.lifetopowermul` 0.25, every side reads
  `default.legacygamedistancespec` 1 (the release's `common.const`), and a name the table lacks (`vg.own` on the
  empty sides) reads 0, its enemy's table included.
- 7: `vgconst` reads `movement.jump.changeanim.threshold` 0 though its `[Movement]` writes 5.
- 8: `vgconst-lang` reads `full.cns`'s constants at localcoord 640 (`[en.Files]`, `[en.Info]`), its enemy reads them at
  0.5, and `var(99)` is 0 on both sides: `langonly.st` was not compiled.

Not reached by the fixture: 260 keys the table holds under the pin (of 275 for a character with no `[Constants]`), all
from the release's `common.const` (IKEMEN GO's own `anim*`, `state*`, `fx*`, `msg*`, `bit*` and `tag*` numbers, and
five `default.enable.*`); they are read by the same lookup in the same map. The fixture reads IKEMEN GO's own `const()` names on purpose, so it is outside the
scope and compiles with scope uses, as `ops` and `ord` do.
