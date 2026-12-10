# Spike S0: IKEMEN GO's compiler as vibugen's frontend

The question, from section 4.1 of the plan: can IKEMEN GO's own character compiler be lifted out of the engine and
used as vibugen's frontend? It can. `s0dump` is IKEMEN GO v1.0.0's compiler and asset readers, cut out of the
engine, built with no C compiler and run with no window, GPU or audio device. It writes one character as JSON.

The dump is not complete, and two things in its trees are wrong. A later review read the spike against IKEMEN GO's
source and found five losses, listed under "What the dump leaves out". All five are in this folder's driver and
lifter, not in what IKEMEN GO's compiler emits. The spike is kept as it was run; `compiler/` fixes them.

## Run it

Needs Go (built with 1.27.4; older versions are untested), Python 3, and a clone of IKEMEN GO at tag `v1.0.0`.
The first build fetches IKEMEN GO's whole dependency set into Go's module cache (about 430 MB); the cut itself
needs two of those modules.

```bash
. ./env.sh
./build.sh <path to ikemen-go-src> <a scratch folder>
# run from the folder that holds data/
./dump/s0dump.exe -out kfm.json -assets kfm-assets <path to>/chars/kfm/kfm.def
./dump/s0dump.exe -selfcheck          # looks for ways the generated tables could mislabel something
( cd fixture && ../dump/s0dump.exe -out t.json chars/t/t.def )   # the test character
```

`-out` writes states, controllers, parameters and expression trees. `-assets` writes every animation frame with
its boxes, every sprite's decoded pixels, every palette and every sound's samples.

`build.sh` copies the source to the scratch folder, applies `patch.py`, runs `gen` and `shake`, and builds the
result in `dump/`. Nothing in `dump/` or `driver/s0_optable.go` is kept in git: both are rebuilt from the clone.

## What is here

| Path | What |
|---|---|
| `shake/` | Cuts a Go package down to what `main` reaches, using Go's type checker. Drops unreachable declarations and struct fields nobody reads; functions named by `STUB` keep their signature and lose their body |
| `gen/` | Reads IKEMEN GO's interpreter and compiler and writes `driver/s0_optable.go`: the stack effect of each of its 956 opcodes, the names of 1,073 controller parameters, and which parameters hold raw text |
| `patch.py` | The three edits made to IKEMEN GO's source before the cut: a controller remembers its file and line; decoded sprite pixels stay in memory; a linked sprite shares its target's pixels |
| `driver/s0_main.go`, `s0_assets.go` | Call the compiler and the SFF, AIR and SND readers, and write the JSON and the asset files |
| `fixture/chars/t/` | A test character of our own: `cond`, `&&` with an assignment on its right, nested redirects, a repeated parameter, division by zero |
| `driver/s0_lift.go` | Turns IKEMEN GO's stack bytecode back into expression trees |
| `env.sh` | Which function bodies are cut and which structs keep every field |

## Result (2026-12-09, Windows, Go 1.27.4)

The cut keeps 25,244 lines from 18 of IKEMEN GO's files, and needs two third-party modules (`gopxl/beep` for WAV,
`golang.org/x/text` for Shift-JIS). The executable is 7 MB.

| Character | States | Controllers | Expressions | Lifted to trees | Commands | Animations | Sprites | Sounds |
|---|---|---|---|---|---|---|---|---|
| kfm | 108 | 628 | 3,375 | 3,375 | 37 | 117 | 281 | 12 |
| kfm720 | 108 | 628 | 3,375 | 3,375 | 37 | 117 | 281 | 12 |
| bola-v1.1 | 119 | 1,077 | 5,459 | 5,459 | 101 | 169 | 277 | 12 |
| vegetto | 89 | 606 | 2,746 | 2,746 | 65 | 96 | 142 | 18 |
| apelao | 57 | 286 | 995 | 995 | 37 | 69 | 75 | 12 |
| cvsguile | 243 | 2,902 | 18,975 | 18,975 | 87 | 468 | 1,141 | 82 |
| cvsgouki | 316 | 3,702 | 23,082 | 23,082 | 158 | 564 | 1,578 | 104 |
| Axel | 195 | 1,571 | 9,577 | 9,577 | 158 | 228 | 609 | 51 |

Every one of the 11,400 dumped controllers carries the file and line of its `[State ...]` header, every parameter
has a name, and every sprite has its decoded pixels. "Lifted" means the expression reduced to one tree; it does not
mean the tree is right (see below).

## What the dump leaves out

Found by reading the spike against IKEMEN GO's source, after it was run:

- **Null controllers.** IKEMEN GO keeps a `type = null` controller's block and trigger but leaves the controller out
  of the block's list, and the dump walks that list. Their triggers, where `:=` side effects often live, are never
  lifted. Bola has 27 in the files it loads and none in its dump, so the controller and expression counts above are short.
- **The undefined guard (`jsf8`).** The lifter skips it. In IKEMEN GO it leaves an `AnimElem` comparison undefined
  when the animation has no such element; the tree compares anyway.
- **The redirect reset (`rdreset`).** The lifter drops it. In IKEMEN GO a redirect applies to the next opcode only,
  and this marker uses it up before the operands of `abs`, `ifelse` and similar functions, so `enemy, abs(vel x)`
  reads the caller's velocity. The tree says the enemy's. One reviewer disputes this reading.
- **Parameter order.** Parameters are written to a JSON object, and IKEMEN GO evaluates them in stored order, which
  an assignment or `Random` inside a parameter makes visible.
- **Other fields.** Each controller's persistent index, a command's buffer and step times, and the value of a
  64-bit immediate (written as the text `i64`).

A failed redirect also skips what it applies to, which the tree does not say.

The eight characters use 197 of IKEMEN GO's 956 opcodes. Their stack effects fall into six plain shapes (push one
value, replace the top, pop one or two and replace the top, redirect, and the sixteen handled by hand).

## What IKEMEN GO's compiler does, read from its output

From the eight characters and the test character. These are what the compiler emits, not yet what the engine
does at run time.

- **`&&` and `||` evaluate both sides** inside a controller's triggers and parameters: `0 && (var(1) := 2)`
  compiles to a plain `and` over both operands. The eight characters hold 12,466 early-exit nodes, all of them
  between trigger lines and none inside an expression. A `[Statedef]` header short-circuits only if the compiler
  has not yet seen a controller, which in practice is the first header of the first state file; the test
  character's case sits in exactly that header.
- **Trigger lines are folded** into one expression per controller: every `triggerall`, and then any `triggerN`
  group, with early exit between lines.
- **Nested redirects compile**: `root,target,life` and `enemy,enemy,var(3)` are accepted.
- **The first of a repeated parameter is kept**, with a warning: `movetime = 32` then `movetime = 0` stores 32.
- **A constant divided by zero** is folded into a NaN constant.
- **Constants are folded** at compile time; `const(...)` lookups are left for run time.

## Limits

- The trees were compared with the source text by eye on samples, and every expression reduces to exactly one
  value. There is no automatic check yet that a tree holds everything its bytecode did (re-encoding the tree and
  comparing bytes would be one).
- Eight derived controller types reuse one parameter id of the type they are declared from: the base's
  `redirectid` slot, which the derived type replaces with its own first parameter. The lookup tries the type's own
  names first, which labels them correctly; `-selfcheck` lists them.
- IKEMEN GO reads a character's constants and the `[Files]` section of its `.def` outside its compiler, in code
  the cut leaves out. The driver reads `[Files]` with a few lines of its own and passes an empty constants table,
  so a `[Statedef]` header that uses `const(...)` would fail. None of the eight characters has one.
- The driver loads no common command or state files from IKEMEN GO's configuration, and looks up `data/` in the
  working folder.
- IKEMEN GO's ZSS reader is in the cut and was not run.
- Built and run on Windows only.
- The cut is made from v1.0.0. A newer IKEMEN GO means running the tools again and reviewing what changed.

## Licence

`dump/` is built from IKEMEN GO's source, which is under the MIT licence; `build.sh` copies its `LICENCE.txt`
beside the cut files. The tools and the driver in this folder are vibugen's.
