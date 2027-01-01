# IR specification

Milestone 0 step 3c. What the frontend hands every backend: a character's states, controllers and expressions, in
vibugen's own terms, with the value model they run under. It is written from IKEMEN GO v1.0.0's source. A rule marked
*run* was checked on stock IKEMEN GO and the headless build by the probe named. Every other rule was read, not run.

Four generated tables belong to this specification. Each is written by `compiler/cns/cut/gen` from IKEMEN GO's
source, and none is edited by hand:

| Table | What |
|---|---|
| `docs/scope-table.md` | IKEMEN GO's controllers, parameters and triggers against MUGEN 1.1's, with each trigger's opcodes and result type |
| `docs/controller-schema.md` (as JSON: `compiler/ir/schema/controllers.json`) | Each controller's parameters in stored order, and what its Run function has when one is absent |
| `docs/version-rules.md` | Every rule that reads a character's `mugenversion` or `ikemenversion`, and whose |
| `compiler/cns/vg_optable.go` | Each opcode's stack effect and each parameter's name (the decoder's) |

## 1. Where the IR sits

IKEMEN GO's own compiler, cut out of the engine (`compiler/cns`), compiles a character to bytecode. The decoder lifts
that bytecode into trees that keep IKEMEN GO's opcode names, and re-encodes them to the same bytes. The round trip has
zero differences over the eight benchmark characters (plan 4.1).

The IR is what leaves `compiler/cns`: the Go package `vibugen/compiler/ir`, written by `vibugen -ir` as JSON. It
uses vibugen's node kinds and MUGEN's names. An opcode appears in it only as provenance (`From`), and no pool index or
packed flag appears at all: a packed flag value is a *Flags* node naming its flags (section 5).

`compiler/cns/vg_ir.go` lifts the decoder's trees to the IR, and lowers the IR back. **The check:** every decode lifts
the character, writes the IR as JSON and reads it back, lowers it, and encodes the result. The bytes must equal the
compiled ones. Lowering takes each opcode from the IR's names alone (the trigger's name and argument, the node's kind,
the range's form, the redirect's keyword, the controller's name, the parameter's name, the state's letters), and reads
the provenance only where the names cannot tell. Every such read is counted.
- *Run* over twelve characters, the eight benchmark characters and four synthetic ones (`rt`, `ops`, `fx`, `ord`):
  zero differences, and zero reads of the provenance.
- A second check changes one thing the IR says at a time, and requires the bytes to change (`vibugen -irmutate`).
  It made 239,823 changes over the same twelve characters and caught all of them.
- `go test` runs both on its test characters, and fails when one trigger's name in the generated table is changed.

The round trip shows the IR loses nothing; a name table that is one to one passes it, right or wrong. **The names test**
(`TestMugenNames`) shows the names are right. It compiles synthetic source written from MUGEN 1.1's documented names
(`vgMugenTrigs` and `vgMugenParams` in `vg_names.go`). That source holds:
- every trigger, with each documented argument, and each redirect keyword: 262 forms;
- every controller, with each documented parameter in sections that respect the parameters a controller takes one at a
  time, and VarSet's alternate syntax: 108 sections;
- the `[Statedef]`'s 13 documented keys.

It requires the IR to name each trigger by MUGEN's name and not as IKEMEN GO's, each controller likewise, and every key
read. *Run:* all of them pass. It fails when one opcode is given IKEMEN GO's spelling back. What it cannot cover:
- forms of a trigger beyond the one it writes (`AnimElem = n, >= v`: probe 11 runs those);
- the values a parameter takes (the flag tables);
- what IKEMEN GO compiles that MUGEN does not document. The scope table lists those.

## 2. Character

- **Version:** `mugenversion` as written in the `.def`, blank included, and `ikemenversion`. Rules that depend on
  them are listed in section 9.
- **Name** (`Name`, added in Milestone 1b step 5): the `.def`'s name as `Char.load` reads it (char.go 3833-3838,
  `vg_compile.go`'s `vgDefName`): the `name` key of the first `[Info]` section, as written: case kept, its enclosing
  double quotes taken off when it has both (`getText`), the value kept whole when it has not, and empty when the
  section or the key is missing. The bytes are the file's, not converted. IKEMEN GO lowercases it at load
  (`gi.nameLow`, `strings.ToLower`, char.go 3851) for `P2Name` and the like to compare; the IR keeps it as written,
  and the backend lowercases it with the same `strings.ToLower` into constants.gd's `NAME_LOW`, which the runtime
  reads as it is (`CharData.name_low`). Run: Bola's `Name="bola"` and vgcmd's `name = "vgcmd"` come out
  as `bola` and `vgcmd` (quotes off), and the four-way's `P2Name` rows compare names given in either case. Read only:
  a name with no quotes, a missing key, and the reading of a .def whose name is outside ASCII (no character run has
  one; the four-way gives such names directly, lowercased by Go on both sides, and compares P2Name against them).
- **Constants** (`Constants`): the character's constants as the loaded character holds them. vibugen loads them
  itself, not through IKEMEN GO's compiler (plan 4.1), as `Char.load` does (`vg_constants.go`, ported): the `.def`'s
  `[Info]` `localcoord` (320, 240 when it gives none); the engine's defaults (`Char.initConstants`, IKEMEN GO's own,
  kept by the cut), of which most of the size, movement and some velocity defaults are scaled at load to
  `localcoord[0] / 320`; the configuration's common constant files; then the first `[Data]`, `[Size]`, `[Velocity]`
  and `[Movement]` of the cns file as written (`ground.back`, `air.back` and `height` stored negated, run and air
  jumps defaulting to the jump velocities just read), and its first `[Constants]`. Under the pin the common file is
  the release's `data/common.const`, which sets `Default.LegacyGameDistanceSpec` to 1 (the engine's default is 0) and
  the `Default.Enable.*` values, among others. No rule of the character's version changes them (*read*: neither
  `Char.load` nor `Char.initConstants` reads `mugenver` or `ikemenver`).
  - `Values`: each value `const(name)` reads from the character, by IKEMEN GO's run code (`BytecodeExp.run_const`,
    read by gen into `vgCharConsts`: 136 names, "Character constants" in `controller-schema.md`), an int or a float as
    the opcode pushes it, with `Scaled` where `const()` multiplies it by `(320 / c.localcoord) / oc.localscl`. **The
    IR holds them without that factor**, as the loaded character holds them, because the factor is the owner's scale
    over the reader's: 1 when a character reads its own constants, and under a redirect a ratio of two characters'
    `localcoord` that depends on the game's width. The runtime's `const()` applies it.
  - `Table`: the constants table, the very map the compiler is given; a `const(name)` with no opcode of its own reads
    it at run time.
  - `Localcoord`: as written.
- **States**, **commands** (IKEMEN GO's compiled steps, with their time, buffer time and step time), **animations**
  (timeline and CLSN boxes), **sprites**, **palettes** and **sounds**, as the decoder carries them (`compiler/cns/README.md`).

## 3. States and controllers

**A state** has:
- its number, state type, move type and physics;
- the file and line of its `[Statedef]` header (for a negative state that more than one file adds to, the last), and
  whose the file is, its *origin*: `character` (a file the character's `.def` names: its state files, command file
  and `stcommon`), `configuration` (a common state file the engine's configuration names) or `overlay` (the run's
  stand-in for the character's `stcommon`, `compiler/cns/README.md`);
- its header line, `[Statedef ...]`, trimmed as IKEMEN GO reads every line (`SplitAndTrim`);
- the number of persist counters it has;
- its `[Statedef]` parameters, as an ordered list of parameters (below);
- the key lines of its `[Statedef]` section;
- its controllers, in order.

**A controller** is one `[State]` section:

| Field | What |
|---|---|
| `type` | The controller's MUGEN name (`scope-table.md`), or *null* for `type = null`. Provenance: IKEMEN GO's Run type |
| `file`, `line` | The `[State]` header |
| `header` | The `[State ...]` line, trimmed as IKEMEN GO reads it |
| `origin` | Whose the file is, as the state's. A negative state can hold controllers of more than one origin |
| `persistent` | As compiled: the key's number up to 128, 1 above 128, `MaxInt32` for 0 or less |
| `persistent_index` | IKEMEN GO's index of the persist counter it uses. It restarts at each file section of a state merged from several files |
| `ignorehitpause` | As compiled: -2, or -1 when the key is nonzero (a ChangeState may replace -1 with an index), and the key's flag |
| `trigger` | One expression: IKEMEN GO folds `triggerall` and the `triggerN` lines into it (section 4) |
| `params` | The stored parameters, in stored order (below) |
| `source` | Every key line of the section, in source order (below) |

**Parameters are an ordered list, in stored order,** which is the order the Run function evaluates them. That is the
order of the compile function's calls, not the order of the source file. *Run:* a ChangeState written with its keys in
reverse was decoded in the compile function's order, each with its own source line. Where a compile function branches
(VarSet's two syntaxes, say), a controller stores the parameters of the branch it takes. Over the eight benchmark
characters, every controller's stored order is a subsequence of the schema's rows; the same check fails when the rows
are reversed. Each parameter has:
- its name (the schema's);
- its values, each an expression, or raw text for the parameters IKEMEN GO stores as text;
- the key it was read from and that key's line. A parameter with no key was stored by the compiler itself, and was not
  written. A `[Statedef]`'s persist flags are such values. This is the *written* bit.
  - Some readers only set a variable, and their compile function stores it after the reader returns: ReversalDef's
    `reversal.attr`, and VarSet's value, index and type, which come from `value` and from `v`, `fv`, `sysv` or `sysfv`.
    gen lists them (`vgStoredAfter`), and the IR takes the key the section wrote.
  - A reader may read another key and store its value with its own: `trans` reads `alpha`. The parameter names it in
    `Also`, with its line.
  - The names test requires every key it writes to be some parameter's key or `Also`, and fails when the list is
    emptied.

**Header lines.** A state keeps its `[Statedef ...]` line and a controller its `[State ...]` line, trimmed as IKEMEN GO
reads them: the name the author gave the section, which generated code prints above it. *Run*: every header of Bola
and of the synthetic fixtures is its file's line at its line number (`vgCheckHeaders`); planted, a header taken from
the line after fails it.

**Source lines.** Each key line of a section is kept with its key, line, text, and two flags:
- *kept* is false for a repeated key. IKEMEN GO keeps the first one; *run*: a repeated key decodes with the first line's
  value.
- *read* is false for a key no reader looked up. That is an unknown parameter, or one of the keys every section has
  (`type`, `persistent`, `ignorehitpause`, the triggers). These are the structured warnings of plan 6.2.

**Packed flags** are named in the IR (section 5). gen reads which value of a parameter each reader packs (its store
of a variable the reader's switches set, of a flag method's result, or of a flag constant: `vgFlagValues` in
`vg_names.go`, and `flag_values` in `controllers.json`), and which constants are that parameter's: where a case stores
a constant itself (`sc.add(assertSpecial_flag_g, ...GSF_intro...)`), only that parameter takes it, so AssertSpecial's
one switch gives two specs, the character's flags (`flag`) and the match's (`flag_g`). A spec is a *set* or an *enum*
by how IKEMEN GO declares its constants: one-bit members (`1 << iota`) make a set, plain values (`iota`, literals) an
enum. A constant declared as a union of others (`AT_AA = AT_NA | AT_SA | AT_HA`) is a set's spelling, listed apart
(`scope-table.md`, "Other spellings"), and never a name. gen fails when a spec mixes the two kinds, when a set's member
is not one bit, when a spelling is not a union of members, or when two names of a spec share a value. Lifting names
an enum's literal by its one constant and a set's by its members; lowering packs the names again, and the round trip
checks it. *Run:* every packed parameter value of the twelve characters is named (4,261), none is left packed, and
changing one flag's name changes the bytes every time.

**Trigger flags** are named the same way. gen reads expValue's switch on the trigger token: in each case, every
opcode emitted with an operand and every literal pushed, followed back to flag constants (any typed constant that is
not an opcode), through a variable the case
sets, a reader that returns flags as an integer (`trgAttr`, the closure `flagSub`), a shift (MoveType's immediate is
`MT_x >> 15`) or a complement (ProjVar's `!=` writes `^flags`). Where the opcode is a variable, it is the values the
inner cases give it together with the guard the emission depends on (`isFlag`). The list is `trigger_flags` in
`controllers.json` and "Trigger flags" in `controller-schema.md`, with, for each type a controller's flag spec uses,
the opcodes that pack it or none: 18 opcodes, 15 of them immediates (StateType, MoveType, HitDefAttr and TeamMode,
an enum, among MUGEN's triggers; PrevStateType, PrevMoveType, Physics, HitByAttr, ReversalDefAttr, GetHitVar's `attr` and `guardflag`,
HitDefVar's `hitflag` and `guardflag`, and IsAsserted's two among IKEMEN GO's) and ProjVar's three literals. The IR
names an immediate in the trigger's `Flags`, and a literal last argument as a *Flags* node; IsAsserted takes no `Arg`
(it was given the first flag word of its switch), and lowering tells its character and match opcodes apart by which
spec holds the flags; gen fails if a name is in two specs one trigger name covers, or in two specs one parameter's
reader fills (AssertSpecial's `flag` and `flag_g`, all 76 names).

What a trigger's *Flags* mean, as IKEMEN GO's run code tests them (*read*: `bytecode.go`, `char.go`):

| Trigger (opcode) | True when |
|---|---|
| StateType, P2StateType (`statetype`); PrevStateType, Physics | the state type (or the previous one, or the physics) equals the one letter: an enum test on one member |
| MoveType, P2MoveType (`movetype`); PrevMoveType | the move type equals the one letter (`moveType == imm << 15`) |
| HitDefAttr (`hitdefattr`) | the move type is A, and the current HitDef's `attr`, masked by the flags, keeps at least one state-type member (S, C, A) *and* at least one attack member (NA ... HP): not any one member of the list |
| ReversalDefAttr; GetHitVar(attr) | the same two-part test, on the ReversalDef's `reversal.attr`, or on the attr of the hit received |
| HitByAttr | the character can be hit by those attributes, by its HitBy and NotHitBy slots |
| TeamMode (`teammode`) | the team mode equals the one value (an enum; with no team side, Single) |
| IsAsserted | the one flag is asserted, a character flag or a match flag |
| GetHitVar(guardflag); HitDefVar(hitflag), HitDefVar(guardflag) | the flags share at least one member with the stored ones |
| ProjVar(attr, hitflag, guardflag) | as ProjVar compares its literal (IKEMEN GO's, outside the scope) |

*Run:* over the twelve characters 1,284 trigger flags are named and none is left packed, the
round trip has zero differences and zero reads of the provenance, and changing one trigger flag's name changes the
bytes every time (1,284 of 1,284). `TestMugenTrigFlagValues` writes every value MUGEN documents for StateType,
P2StateType, MoveType, P2MoveType, HitDefAttr and TeamMode as a trigger and checks that it comes back as its name (29
of 29). `TestTrigFlagAudit` checks the audit from the other side: every opcode the decoder reads a number immediate
for is a trigger flag or a literal, a jump or a local variable's index. That check found TeamMode, an enum no
controller uses, which the audit first missed.

The round trip cannot see a wrong name that packs to the same bits: until the specs were split, AssertSpecial's two
parameters shared one table in which each match flag had a character flag of the same value, and `intro` came back as
`noautoturn` with the bytes intact. Two tests read names from source text through IKEMEN GO's compiler instead. The
names test writes each documented flag parameter once and checks that its text comes back as the names it stands for
(41 of 41). `TestMugenFlagValues` writes every value MUGEN documents in every documented flag table (25 tables) and
checks that each comes back as its name, in its parameter (151 of 151); with the merged table it fails every match
flag. `TestBola` checks three of Bola's own (`intro`, `roundnotover`, `nomusic`).

**Defaults, evaluation details and flag decoding** are in the controller schema table, not in the IR. Most defaults
are not in the compiled form at all: the engine's controller code applies them (plan 7.2). The schema's flag tables
give, for each reader that packs a parameter's text (`attr`, `hitflag` and `guardflag`, `animtype`, `ground.type`,
`postype`, `trans`, AssertSpecial's flags, the `[Statedef]`'s `type`, `movetype` and `physics`, ...), the text each case
matches and the constants it sets, with their values.

**Variables are maps.** `var`, `fvar`, `sysvar` and `sysfvar` take any non-negative index, and an unset one reads 0.
*Run:* probe 12 stored to `var(100)` through `var(304)`.

## 4. Expression grammar

The parser is IKEMEN GO's own. This section is for the runtime's authors. From highest precedence to lowest:

| Level | Operators | IKEMEN GO's function | Groups |
|---|---|---|---|
| 1 | unary `-`, `~`, `!`; literals, triggers, parentheses, redirects | `expValue` | right to left |
| 2 | postfix `!` (CNS only, a MUGEN tolerance) | `expPostNot` | |
| 3 | `**` | `expPow` | left to right |
| 4 | `*`, `/`, `%` | `expMldv` | left to right |
| 5 | `+`, `-` | `expAdsb` | left to right |
| 6 | `>`, `>=`, `<`, `<=` | `expGrls` | left to right |
| 7 | `=`, `!=`, and the ranges `= [a,b]` ... `!= (a,b)` | `expEqne`, `expRange` | left to right |
| 8 | `&` | `expAnd` | left to right |
| 9 | `^` | `expXor` | left to right |
| 10 | `\|` | `expOr` | left to right |
| 11 | `&&` | `expBoolAnd` | left to right |
| 12 | `^^` | `expBoolXor` | left to right |
| 13 | `\|\|` | `expBoolOr` | left to right |

This is MUGEN's table (`docs/cns.html`, "Precedence and associativity of operators"). Both group `**` left to right.

- **`:=`** has a variable on its left: `var(n)`, `fvar(n)`, `sysvar(n)` or `sysfvar(n)`. Its right side is one level-7
  expression. So `var(1) := a = b` stores `a = b`, and `var(1) := a & b` stores `a`, then applies `& b`. Its value is
  the value stored. It may appear in triggers, in controller parameters and in `[Statedef]` headers.
- **`-` before a digit** is part of the number: `-1` is a literal.
- **A range** stands only on the right of `=` or `!=`. `x != [a,b]` compiles to `!` applied to the range check.
- **`&&`, `||` and `^^` inside one expression** (a trigger line, a parameter) evaluate both sides and give 1 or 0
  (*run*: probe 12, rows 130 to 135 and 208 to 211). **Between trigger lines** evaluation stops early: the folded
  trigger is a chain of *AndThen* and *OrElse* (section 5). In ZSS, which a MUGEN character cannot write, `&&` and `||`
  stop early and give an operand (read). A `[Statedef]` header stops early, and gives an operand, only before the
  compiler has seen a controller (plan 6.2; *run*: the fixture `vglogic`, whose first `[Statedef]` gives *AndThen* and
  *OrElse* and whose second, after the controllers, *And*, and whose expressions the four-way check runs through IKEMEN
  GO's own interpreter).
- **A redirect** is `keyword, term` or `keyword(id), term`, and applies to one term (section 7). IKEMEN GO refuses a
  unary operator or a parenthesis directly after a redirect, as a compile error (read).
- **Old-style clauses**, such as `AnimElem = n[, op v]`, `TimeMod = m, n` and `ProjHit<id> = v[, op t]`, are parsed by
  IKEMEN GO's helpers (`parseOldAnimElemStyle`, `evaluateComparison`) into ordinary nodes and the undefined guard
  (read; `AnimElem` *run* in probe 11).

## 5. Node kinds

The IR's own kinds. Provenance names IKEMEN GO's opcodes and the lifter's shapes (`vgNode` in
`compiler/cns/vg_lift.go`). A trigger's opcodes are in `scope-table.md`.

| Kind | Children | From | Meaning |
|---|---|---|---|
| *Int*, *Float*, *Undefined* | | `int8`, `int`, `int64`, `float` | A literal. A constant folded at compile time is also a literal, and may be undefined: a NaN float constant lifts to *Undefined* (a constant divided by 0, read). An *Int*'s width is the one IKEMEN GO's `appendValue` picks for its value; a wider one is provenance. A *Float* always carries `float`, -0 included (written `-0.0`, which every JSON reader reads as a float); one without it is refused. Before it did, a -0 in a controller's parameters failed the IR's byte round trip on real characters, in a HitDef's or a helper's parameters [run] |
| *Var*, *FVar*, *SysVar*, *SysFVar* | index | `var`, `fvar`, `sysvar`, `sysfvar` | A variable (section 3) |
| *Assign* | index, value; `Name` is the variable's kind | `st_var`, `st_fvar`, `st_sysvar`, `st_sysfvar` | `:=`: stores the value and gives it |
| *Neg*, *BitNot*, *Not* | operand | `neg`, `not`, `blnot` | Unary `-`, `~`, `!` |
| *Add*, *Sub*, *Mul*, *Div*, *Mod*, *Pow* | left, right | `add` ... `pow` | Arithmetic |
| *Eq*, *Ne*, *Lt*, *Le*, *Gt*, *Ge* | left, right | `eq` ... `ge` | Comparisons |
| *BitAnd*, *BitOr*, *BitXor* | left, right | `and`, `or`, `xor` | Bitwise |
| *And*, *Or*, *Xor* | left, right | `bland`, `blor`, `blxor` | Logical; both sides are evaluated |
| *Range* | value, low, high, and the form (`[]`, `[)`, `(]`, `()`) | `range_ii`, `range_ie`, `range_ei`, `range_ee` | A range check |
| *IfElse* | condition, a, b | `ifelse` | All three are evaluated, then a or b is chosen |
| *Cond* | condition, a, b | the lifter's `cond` (jumps) | Only the chosen branch is evaluated |
| *AndThen*, *OrElse* | left, right | the lifter's `and_then`, `or_else` (jumps) | Stop early. The value is the left operand when it decides, else the right one |
| *Trigger* | its arguments; `Name`, `Arg`, the immediates `Text` and `Imm`, and `Flags` | the trigger's opcode | A trigger whose operand packs flags names them in `Flags`, not `Imm` (`statetype = S` is *StateType* `S`; IsAsserted's flag is its `Flags`, not an `Arg`), or, where the flags are a literal last argument (ProjVar), names them in a *Flags* node there, of form `~` when complemented: "Packed flags" below. A trigger, by MUGEN's name (`scope-table.md`), or IKEMEN GO's token for its own (`IkemenOnly`). An opcode MUGEN's spelling compiles to takes MUGEN's name and is in scope, whatever other spelling compiles to it (`statetime` lifts as *Time*; the scope table lists IKEMEN GO's other spellings). A keyword argument (`GetHitVar(animtype)`, `Pos x`) is `Arg`. The math functions are triggers too (*Abs*, *Exp*, ...), as MUGEN documents them. `P2Life` and the like lift as a *Redirect* to `p2` of *Life*, as IKEMEN GO compiles them; the old `AnimElem = n` lifts as *AnimElemTime* under the guard |
| *Redirect* | the id's arguments; `Body` is the term; `Name` the keyword | `parent` ... `helperindex`, and the body after them | The term in the target. A target that does not exist gives undefined and skips the term (section 7) |
| *InCaller* | term | `rdreset` at a redirect body's start | Under a redirect: check the target, then evaluate the term in the caller |
| *RunIn* | expression | `run` | Under a redirect: evaluate the whole expression in the target (`cond`) |
| *CallerArgs* | expression | `nordrun` | Under a redirect: a trigger's arguments, or the right side of `:=`, are evaluated in the caller |
| *UndefinedGuard* | value, comparison | `jsf8` | If the value is undefined, the comparison is skipped and the result is undefined (`AnimElem` on an element that does not exist) |
| *Flags* | `Flags`, the names | a packed flag value | A parameter value a reader packs from flags: `attr = S, NA` is *Flags* `S`, `NA`; `animtype = Light` is `Light`; an empty `reversal.attr` is *Flags* with none. The names are IKEMEN GO's constants without their prefix (`ST_S` is `S`, `RA_Light` is `Light`): an enum's value by its one constant, a set's by its one-bit members, never by a spelling (`attr = SCA, AT` is `S`, `C`, `A`, `NT`, `ST`, `HT`). Lowering packs them again |
| *Flags*, form `~` | the names | a packed flag value, complemented | Only as ProjVar's literal last argument, where `!=` compiles the complement of the flags written (`^flags`). The names are the set as written, not its complement; the form says the value is its complement. ProjVar is IKEMEN GO's, outside the scope, so no backend reads it: the form keeps the IR lossless |
| *Hole* | | the lifter's `_` | Inside an *UndefinedGuard*'s comparison: the value it tested |
| *Discard* | x, y | the lifter's `pop` | x is evaluated and its value dropped, then y (a trigger line that is constant false) |

Provenance (`From`) holds what the IR drops: the opcode of a trigger or redirect (for reading only), the form of each
jump of a shape (`J`), a jump to the end that follows a node (`Jump`), a literal written wider than it needs (`Width`),
and the NaN of an undefined literal that is not IKEMEN GO's usual one (`Bits`).

**Names in the IR.** A controller is named by MUGEN's name, or IKEMEN GO's for its own. VarSet, VarAdd, ParentVarSet
and ParentVarAdd share one Run type and are told apart by the `sctrltype` IKEMEN GO stores; IKEMEN GO's MapSet family,
which no stored value tells apart, keeps its Run type's name. A parameter is named as the schema names it. Where two
types of a controller's chain have a name for two different ids, the name is qualified by the type that defines it:
Projectile's `palfx.time` and `afterimage.time`. A state's type, move type and physics are the letters written for
them (`S`, `I`, `N`, ...).

## 6. Value model

**A value** is a tag and a number. The tags are IKEMEN GO's (`VT_` in `bytecode.go`): none 0, float 1, int 2, bool 3,
undefined 4. An undefined value's number is NaN. *Undefined* is IKEMEN GO's name for what Elecbyte calls bottom, and it
does not spread as Elecbyte describes (`docs/ikemen-vs-mugen.md`).

**Conversions.** Undefined reads as 0 as an int or a float, and as false as a condition. Storing undefined stores 0
(`VarSet` reads with `ToI` or `ToF`). Any operation that makes NaN stores undefined (`SetF`).

**Types.** `+`, `-`, `*` and `/` take the float path when the smaller of their operands' tags is float. Otherwise
they take the int path: int, bool and undefined operands give an int. `**` takes the float path for a float operand or a
negative exponent. `%` and the bitwise operators `&`, `|` and `^` always take the int path: they convert both operands
with `ToI`, so `5.7 & 3` is the int 1 (bytecode.go, `mod`, `and`, `or`, `xor`). Comparisons and logical operators give a
bool. `ifelse` and `cond` give the chosen branch with its own tag (*run*: row 198). A trigger's type is in
`scope-table.md`.

**Width.** Each float operation computes in float32 and keeps a float32, so a chain with no store in between rounds
as the same sum built through stores (*run*: rows 201 to 203). The trigonometric functions, `exp`, `ln` and `log`
compute in float64 from the operand's float32 value, then round to float32. Ints are int32 and wrap: `2147483647 + 1`
is `-2147483648` (*run*: row 207). `/` on two ints truncates towards zero, and `%` keeps the dividend's sign (Go's
operators, read).

**Non-finite floats** (*read*, not run). IKEMEN GO turns a NaN into undefined wherever a float value is made: `SetF`
(bytecode.go 1138) and `BytecodeFloat`. So with operands known only at run time, `inf - inf` or `0 * inf` gives
undefined, which the next operator reads as 0, where plain float arithmetic gives NaN. The Godot backend's plain form
(`compiler/backend-godot/lower.go`) is therefore equal to IKEMEN GO's for finite values only. Nothing here is decided:
a probe with its answers written first is owed (a row that stores +inf, then `inf - inf`, then `(inf - inf) + 1`,
and a VarAdd that adds infinities), run in both the plain and the fallback form. One trigger gives a NaN by itself, `P2Dist y` of a
character held on x alone (`docs/vibugen-vs-ikemen.md`, "A distance that is no number") [run: probe 66].

**Each operator with an undefined operand.** *Run* rows are probe 12's (`oracle/probes/p12-operators.md`), with 5 on the
other side. Probe 11 ran `+`, `=`, a range, `!` and `abs`.

| Operator | Undefined on the left (or only) | Undefined on the right | Result type | Run |
|---|---|---|---|---|
| `+`, `-`, `*` | read as 0 | read as 0 | int, or float with a float | rows 100 to 105, 139 |
| `/` | read as 0 | **undefined** (division by 0) | int for two ints, else float | rows 106, 107, 140 |
| `%` | read as 0 | **undefined** (modulus by 0) | int | rows 108, 109 |
| `**` | read as 0: `U ** 5` is 0 | read as 0: `5 ** U` is 1 | int for an int base and an exponent of 0 or more, else float | rows 110, 111, 199, 200 |
| `=`, `!=`, `<`, `>`, `<=`, `>=` | read as 0 | read as 0 | bool | rows 112 to 123 |
| `&`, `\|`, `^` | read as 0 | read as 0 | int | rows 124 to 129 |
| `&&`, `\|\|`, `^^` | read as false | read as false | bool | rows 130 to 135 |
| unary `-` | read as 0: gives the int 0 | | int, or float for a float | row 136 |
| `~` | read as 0: gives -1 | | int | row 137 |
| `!` | **kept** | | bool | row 138 |
| ranges, with `=` or `!=` | **kept**, in any of the three places | | bool | rows 141 to 164 (controls 165 to 176) |
| `abs` | **kept** | | the operand's | row 177 |
| `acos`, `asin`, `atan`, `cos`, `sin`, `tan` | **kept** | | float | rows 178 to 187 |
| `exp`, `ln` | **kept** (computed on NaN) | | float | rows 178 to 187 |
| `floor`, `ceil` | **kept** | | int | rows 178 to 187 |
| `log(a, b)` | **kept** | **kept** | float | rows 188, 189 |
| `ifelse(c, a, b)` | `c` reads as false: gives `b` | `a` or `b` undefined gives undefined when chosen | the chosen branch's | rows 190 to 192 |
| `cond(c, a, b)` | as `ifelse` | as `ifelse` | the chosen branch's | rows 193 to 195 |

**Where undefined comes from:**
- a redirect to a target that does not exist (*run*: probe 11);
- `/` or `%` by 0 (*run*: rows 107, 109);
- `ln` or `log` of a number of 0 or less, or any NaN result (read);
- `AnimElemTime` of an element that does not exist (*run*: probe 11);
- a helper or target id that is not found (read);
- a constant divided by 0, folded at compile time (read). A folded `cond` with an undefined condition gives undefined,
  where the run-time `cond` gives its third argument (IKEMEN GO's own comment, read).

**Evaluation.** `ifelse` evaluates all three arguments, so an assignment in its unused branch runs. `cond` evaluates
only the branch it takes (*run*: rows 196, 197).

## 7. Redirects

- **A redirect applies to one term.** The term runs in the target. Anything after the term runs in the caller:
  `enemy(1), life + 1` adds 1 to undefined and gives 1 (*run*: probe 11).
- **A target that does not exist** gives undefined, and the term is skipped with its side effects (`:=`, `Random`).
  This holds even when the function inside reads the caller: `enemy(1), abs(vel x)` and `enemy(1), cond(...)` are
  undefined (*run*: rows 227, 228).
- **The functions compiled with the reset marker** (*InCaller*) read their arguments in the caller: `abs`, `acos`,
  `asin`, `atan`, `ceil`, `cos`, `exp`, `floor`, `ln`, `log`, `sin`, `tan` and `ifelse` (*run*: rows 212 to 224).
  IKEMEN GO's own `max`, `min`, `randomrange`, `round`, `clamp`, `atan2`, `lerp` and `zoomvar` have the marker too
  (read).
- **`cond` is the exception** (*RunIn*): its whole body runs in the target, so `enemy, cond(1, vel x, 0)` reads the
  enemy's velocity (*run*: row 225).
- **A trigger's arguments, and the right side of a `:=`**, under a redirect run in the caller (*CallerArgs*, read).
- **Nested redirects chain** from left to right (plan 6.2, read).

## 8. Result types per opcode

The operators' result types are in section 6. Each trigger's type is the *Result* column of `scope-table.md`, and
each keyword argument's is in its *Arguments* table. They are generated from the interpreter's own pushes, followed
through the functions a value is pushed from. *Undefined* marks a trigger that can give it. A few are written by hand,
and say so: `IfElse` and `Cond` (the chosen branch's), `Pi` and `E` (literals), and the old-syntax `ProjContact`,
`ProjGuarded` and `ProjHit`. A run checks a type for each trigger the generator could not type at first, and for one
argument of each type of each trigger keyed by an argument (probe 12, the added rows).

## 9. Rules that depend on a character's version

`docs/version-rules.md` lists every place IKEMEN GO's character code reads a `mugenversion` or an `ikemenversion`:
73 at run time and 8 at compile time. **Whose version** each one reads matters as much as the rule:

- **own**: the entity's own player. A helper has its root's.
- **state owner**: the player whose state the entity runs. That is the thrower's in a custom state.
- **code owner**: the player whose code is running. It is the entity's own in a negative state and the state owner's
  otherwise (`stWgi`). IKEMEN GO's comment explains it: the engine version must be checked "in the player that owns the
  code". 48 of the run-time rules read it.
- **of** another entity: the same records, read from a redirect's target, the entity hit, the caller before a redirect,
  or a new helper.

**The compile-time rules** are applied by IKEMEN GO's own compiler, which is vibugen's frontend, so the IR receives
their result. Among them:
- a second negative statedef in a later file is compiled and not stored, for a character with no `ikemenversion`;
- the command backward compatibility;
- the default source alpha of `trans = sub`.

**The run-time rules** are the runtime's. Among them, all read and none run:
- the old integer path of `**` for characters with no `ikemenversion` and a `mugenversion` other than 1.x. It walks the
  exponent's bits in another order: `2 ** 5` gives 64;
- `Explod`'s `postype` defaults to *None* for a MUGEN 1.1 character;
- `invertblend` is -2 by default for MUGEN 1.1 characters in HitDef, PalFX, Explod, AfterImage and helpers;
- distance triggers (`P2BodyDist`, and redirected distances) are truncated to an int when the `mugenversion` is not 1.x;
- a state's persist counters reset when a hitpause ends after a ChangeState made during it, for characters with no
  `ikemenversion`.

The table is the list to port. The runtime reads the record the table names for each rule.

## 10. Commands

A command is one `[Command]` section of the command file, or of a common command file the configuration names, as
the compiler leaves it. The IR holds what the engine reads, and nothing it derives:

- **Name.** Commands that share a name are one command with several ways to do it. The IR groups them by name, in the
  order each name first appears, as the compiler's command list does; the `command` trigger names a command by its
  text, so the order moves no bytes.
- **Steps**, each a list of keys pressed together (`+`) or, IKEMEN GO's, any one of them (`|`, `or`), and `>`
  (`greater`): nothing else pressed or released since the step before. An empty command has no steps. A step can be
  left without keys by a symbol the compiler tolerated in a MUGEN character (`a,,b`, `a+b|c`, an unknown letter).
- **Keys**, by the symbol a command writes: the directions `U`, `D`, `B`, `F`, `UB`, `UF`, `DB`, `DF` and the buttons
  `a`, `b`, `c`, `x`, `y`, `z`, `s`, which MUGEN documents, and IKEMEN GO's own `L`, `R`, `UL`, `UR`, `DL`, `DR`, `N`,
  `d`, `w`, `m`. The table of symbols is generated from IKEMEN GO's key constants (`vgCmdKeys`). Each key carries
  `hold` (`/`), `release` (`~`), `four_way` (`$`) and `charge`, the ticks given after `~`, or, IKEMEN GO's, after `/`.
  The IKEMEN-only keys, `|` and a charge after `/` are marked `ikemen_only`.
- **Times:** `time`, `buffer.time` (at least 1) and IKEMEN GO's `steptime` (the time, unless written), and IKEMEN GO's
  settings `autogreater`, `buffer.hitpause`, `buffer.pauseend` and `buffer.shared`. A command that does not write
  them has the `[Defaults]` section's, or IKEMEN GO's own: 15, 1, the time, and on for all four. Which were written
  is in the command's source lines, and the `[Defaults]` that gave the rest is in the character's `CommandSettings`
  (section 12).

What the compiler has already done, and the IR shows as done:

- a button is the one `[Remap]` maps it to. A blank `[Remap]` entry leaves the button as it was
  (`docs/ikemen-vs-mugen.md`);
- with `autogreater` on, a repeated single direction is expanded: `F, F` is `F, >~F, >F`, as MUGEN documents;
- `$` is dropped from a button;
- for a MUGEN character, a step's `/` is spread to every key of the step (`/x+y` is `/x+/y`), and a command that only
  holds keys has `buffer.time` 1, as MUGEN documents.

Not carried: the order the engine evaluates a command's steps in, which lowering and the Godot backend derive from the
steps as the compiler does (backwards, except a run of steps that each go from a direction to a button; `cns.LoopOrder`,
which `TestLoopOrderOfCompiled` holds to the compiled command's own on 20,000 random definitions); and the command list's
defaults, which nothing but the compiler reads.

**Where each comes from.** A command has the file and line of its `[Command]` header, the key lines of its section
(each with its line and text, whether it is the first of its key, which the compiler keeps, and whether the compiler
reads it), and its origin: `character` for the command file the character's `.def` names, `configuration` for the
configuration's common command files. The compiler joins those files into one text before it reads them; the patch
(edit 6) records where each file starts, so each line is the file's own. A setting is written if its key line is
there: `steptime`, `autogreater` and `buffer.*` are told apart from IKEMEN GO's defaults that way. Under the pin the
release's `data/common.cmd` adds 18 commands to every character: 12 more ways to names a character usually has, and 6
names of its own. 16 of them are blank, which never match (probe 15) but make their names exist for the `command`
trigger; `TagShiftBack` and `TagShiftFwd` are on IKEMEN GO's keys `d` and `w`. They are the
configuration's: the scope of a character is checked on its own files only (section 12).

**Checks.** The decoder rebuilds IKEMEN GO's command list from its commands and compares it whole with the compiled
one; the IR's commands are lowered, rebuilt and compared the same way. The mutation check changes one name, time,
setting, `>`, `|`, step, key symbol, modifier or charge time at a time, and requires the rebuilt list to change.
`vg_commands_test.go` writes the documented syntax, every key, a `[Remap]`, the tolerated errors and IKEMEN GO's own
forms in synthetic command files, and requires the IR to give back what was written, in the same syntax.

## 11. Read and run

Run, on stock IKEMEN GO and the headless build:
- probe 11: the undefined cases, `AnimElem` on a missing element, the redirect before `abs` and `ifelse`;
- probe 12: every operator and function with an undefined operand, types and width, the redirect before each MUGEN
  function.

Run in the decoder: the stored order of parameters, a repeated key, the written bit (step 3c).

Read, not run: everything else in this file, in particular:
- the ZSS form of `&&`;
- the `[Statedef]` header's early stop;
- *CallerArgs*;
- nested redirects;
- the old `**` path;
- every version rule.

## 12. Open

- **Scope decisions.** No key is open: the owner accepted the 17 keys `scope-table.md` lists (plan D11), and the
  eight benchmark characters compile with no use outside the scope. The loud failure on a use outside the scope
  (plan 6.2 item 3) is built (`compiler/cns/vg_scope.go`):
  each use, in the character's own files (origin `character`), of what the IR marks `IkemenOnly`, of a parameter a
  MUGEN controller's key lines write beyond MUGEN's, of IKEMEN GO's `p2,` redirect, or of a command setting beyond
  MUGEN's, gets a key whose state is data (`scope-table.md`, "Scope states"). An open key is a warning with file
  and line; a key with no state fails the compile. What the configuration adds (origin `configuration`) and the
  run's stand-in (`overlay`) are vibugen's to answer for and are not checked; IKEMEN GO's keys in the
  configuration's commands stay marked as IKEMEN GO's in the IR. It also checks flag values against those MUGEN
  documents, `[Statedef]` keys and a third value of `velset` that is not 0, and the names of constants. Flag values are checked on
  the names the decoder gives the compiled bits (`vgUnpackFlags`), not on the tokens written. For a word that sets
  one member that is enough, because no two names of a flag spec share a value (gen fails otherwise): an IKEMEN
  GO-only flag cannot decode to one of MUGEN's names. A word that sets several members is a spelling (`scope-table.md`,
  "Other spellings"), and the rule for one is: a word is in scope when every member it sets is in scope for that
  parameter, and a word that sets any member outside it is reported by that member. A spelling adds no behaviour of
  its own, and reading it is IKEMEN GO's parser being lenient, which vibugen follows by construction (plan 6.2 item
  3). So `M`, `AA`, `AT` and `AP` are in scope, and so are `N`, `S`, `H` and `A` alone as an attack type
  (`attr = S, N`), IKEMEN GO's own. The check sees only the members, which is all this rule needs. A MUGEN
  trigger's flag value is checked the same way (`trig:<trigger>.<value>` for one MUGEN does not document): TeamMode's
  `tag` is IKEMEN GO's own and is reported; IKEMEN GO's parser takes no other for StateType, MoveType or HitDefAttr.
  The applied `[Defaults]` and `[Remap]` of the character's command file (the IR's `CommandSettings`, recorded by the
  command patch, edit 6; the compiler applies the first of each) are checked too: a default beyond MUGEN's
  `command.time` and `command.buffer.time` is the setting it gives every command (`cmdset:<setting>`, as in a
  `[Command]`), and IKEMEN GO's buttons `d`, `w` and `m`, remapped or remapped to, are `cmdkey:<symbol>`. A command's
  keys are checked after the `[Remap]`, so a remap can move a button's report: a MUGEN button remapped to one of IKEMEN
  GO's is reported at the remap line. The constant keys of the character's cns file are checked in the sections
  `Char.load` applied (the IR's `Constants.Sections`): a key `Char.load` reads that MUGEN 1.1 does not document
  (`constkey:<section>.<key>`, from Const's parameters in `trigger.html`, `tutorial3.html` and `upgrading.html`) and a
  `[Constants]` section (`constkey:constants`) are open, a warning, until the owner rules; none of the eight benchmark
  characters writes one. Not checked: components beyond MUGEN's in a parameter MUGEN documents (a third `pos` value),
  except `velset`'s.
- **IKEMEN GO's MapSet lowers only with provenance.** Its Run type is not one-to-one with its name, so the IR's
  lowering takes it from provenance ("controller run types"). MapSet is IKEMEN GO's own, outside the scope, so this is
  a known exception and not a gap in the IR of a MUGEN character; the `vgscope` fixture uses RedLifeAdd instead.
- **Constants** are in the IR (section 2). Checked against IKEMEN GO's run: probe 27 (`oracle/probes/p27-constants.md`).
