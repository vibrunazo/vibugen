Round one, 2026-12-09

# Review of docs/vibugen-initial-plan.md

## 0. Answer to the user's question

**"Find issues in architecture choices, offer suggestions. Are these the best choices to achieve our goals?"**

The plan's shape is right — dev-time compiler, standalone output, dual-layer Godot runtime,
indexed-palette shader, genre adapters. The load-bearing choices are not. Three are wrong enough to
sink the project, and they are the three the plan leans on hardest.

1. **The oracle (§6.3) cannot do its job.** IKEMEN GO v1.0.0 is not a MUGEN oracle: its README
   disclaims bug-for-bug emulation; it ships no `common1.cns` at all (a ZSS rewrite instead); it runs
   non-MUGEN input and mechanic defaults. Meanwhile **MUGEN 1.1b1 itself is present, runs, logs its
   RNG seeds, and exposes a per-player Lua API with exactly the fields the plan wants to trace.** The
   plan picks the derived engine as ground truth and never mentions the reference engine in the same
   folder. Biggest finding.
2. **"100% parity" (§1.1.2) is contradicted by the plan's own IR.** MUGEN expressions have a third
   data type, `bottom`, with special propagation rules. The plan never mentions it — not once.
3. **The Godot target (§7) has a shared-runtime and tick-order design that will not hold up**, and
   §11's gates are written so they can pass while the goals fail.

Verdicts on D1–D5 and the unlisted choices follow, most important first.

---

## 1. D3 — shared runtime packaging: **change**

§7.4 / §13 D3 recommends `res://vibugen_runtime/` auto-bootstrapped, with a lazily created
`VibugenWorld` found via `get_tree().root.get_node_or_null("__VibugenWorld")`.

**1a — the lazy global coordinator is the wrong mechanism and fights goal 1.1.4.** §7.4 makes
`VibugenWorld` coordinate `SuperPause`, `Pause`, `BGPalFX`, `AllPalFX`, `EnvShake`, `EnvColor`, the
fighter registry for `enemynear`/`p2dist`/`NumHelper`/`PlayerID`, global `GameTime`, *and*
analytical CLSN resolution. That is a match-level singleton. Creating it implicitly from whichever
character `_ready`s first means load order decides who creates it (two characters in one frame
race), and a user who never learns it exists gets fighting-game globals — screen shake, global
pause, palette flash — applied to their whole tree from a character dropped in as an enemy. In the
platformer and beat-em-up profiles that is actively wrong: `SuperPause` freezing "the match" is
meaningless with no match, and `EnvColor`/`BGPalFX` have no stage to act on. §7.5 says the adapter is
swappable, but §7.4 puts these effects in the *shared* coordinator, outside the adapter. Unresolved.

**1b — "zero mandatory Autoload" is a goal, not a requirement, and costs more than it buys.** An
Autoload is one line in `project.godot`, visible and inspectable. Auto-bootstrap buys "works without
touching `project.godot`" at the price of an implicit global that agents (goal 1.1.5) cannot
discover by reading `project.godot`. `vibugen compile` already writes into the project, so it can
register the Autoload in the same step — a compiler step, not manual setup. **Pick: `vibugen
compile` registers a `VibugenWorld` Autoload in `project.godot` (idempotent) and emits it as a
normal `.gd`.** Keep `--runtime-mode bundled` for read-only/foreign projects. Drop lazy root-node
creation.

**1c — `version.txt` is too weak a compatibility contract.** The runtime is a 3,000–5,000-line
library (§7.4) that generated per-character `.gd` files call into. A character compiled against
schema N plus a runtime upgraded to N+1 breaks silently at a call site while `version.txt` says
"fine". Need a per-character recorded runtime ABI version with a loud load-time check, or
regeneration on upgrade. As written, "idempotent, checked via version.txt" prevents *rewriting*,
not *incompatibility*.

---

## 2. §6.3 oracle — **change the oracle, keep the technique**

The differential-trace idea is the best in the plan. The choice of reference is wrong.

**2a — IKEMEN GO explicitly disclaims the role assigned to it.** `../engines/ikemen-go/README.md:11-13`:
*"Ikemen GO aims for backwards-compatibility on par with M.U.G.E.N version 1.1 Beta... This does not
mean bug-for-bug emulation. Behavior may intentionally differ when matching M.U.G.E.N would mean
preserving bugs, quirks, or unnecessarily limiting the engine."* The plan calls it the **"Primary
behavioral oracle and reference specification"** (§2.1) and **"Ground-truth semantic reference for
every undocumented trigger/controller edge case"** (§2.2). Its own README says it is not that. Where
the two disagree, the plan's rule ("match IKEMEN GO", §6.2 items 3 and 6, §12.6) silently converts
MUGEN parity into IKEMEN parity — not goal 1.1.2.

**2b — IKEMEN GO does not run MUGEN's `common1.cns`, so the oracle cannot validate the plan's own
`common/` layer.** The plan compiles `common1.cns` once into the shared runtime (§7.2 Option C,
§7.3 `common/common1_states.gd`, §3.1 "Common1.cns Merger & Override Resolver"). The IKEMEN release
has **no `data/common1.cns`**; `data/` holds `common1.cns.zss`, and `save/config.ini:21` sets
`States = data/functions.zss, data/action.zss, data/demo.zss, data/dizzy.zss, data/guardbreak.zss,
data/score.zss, data/system.zss, data/tag.zss, data/training.zss`. Characters' `.def` files still say
`stcommon=common1.cns` (`chars/kfm/kfm.def:20`, `chars/bola-v1.1/bola.def:14`,
`chars/Axel/axel.def:18`), so IKEMEN resolves that name to its own ZSS implementation. Read in
source. The oracle therefore exercises a *rewrite* of stand/walk/jump/guard/get-hit/5000–5210/5900
while the system under test runs Elecbyte's CNS. Every diff on those states is a diff between two
implementations, and §11 M2's "≥99% coverage" would measure agreement with the rewrite.

**2c — IKEMEN's defaults are not MUGEN's, and the harness does not normalise them.**
`save/config.ini`: `SOCDResolution = 4` (line 402), with lines 396–402 stating value 0 is "(Mugen)"
and 4 is "Ikemen default" — opposing directions are *denied*, changing `command` evaluation and
therefore `Statedef -1`; `ButtonAssist = 1` (391) adds a frame of input lag; `RollbackNetcode = 1`
(361) with `Rollback.FrameDelay = 2`; `RedLife = 1` (54). Plus `data/common.const:8-12` sets
`Default.Enable.Action/Dizzy/GuardBreak/Score/Tag = 1` and `:204-208` defines dizzy states at
6565300+. Read in source. Feeding "identical deterministic input scripts" without pinning all of
these is not comparing like with like.

**2d — the plan's trace-field list is not available from IKEMEN's Lua surface.** §6.3 wants
`(frame, pos_x, pos_y, vel_x, vel_y, stateno, anim, animelem, life, power, ctrl, facing, numhelper,
numexplod)`. I enumerated every engine function called across `external/script/*.lua` (552 distinct
names). Present: `stateNo(`, `anim(`, `animElemNo(`, `ctrl(`, `life(`, `power(`, `time(`,
`physics(`, `moveType(`, `playerNo(`, `id(`, `playerId(`, `lifeMax(`. **Absent: `posX`, `posY`,
`velX`, `velY`, `facing`, `numHelper`, `numExplod`.** Read in source for the shipped scripts; the Go
binary is not inspectable, so the engine *may* expose more — inferred-but-strong. Timing is
solvable: `save/config.ini:24` `Lua = loop()` and `external/script/debug.lua:229-232` give a
per-frame hook. Field coverage is the gap.

**2e — MUGEN 1.1b1 is present, is the actual reference, and is a better oracle.**
`../engines/mugen-1.1b1/mugen-1.1b1/` has `mugen.exe` and a `mugen.log` from a real run: line 7
`-p1 -p2 -p1.ai -p2.ai -rounds`; line 22 `Session RNG seed is 1796781037`; line 89 `Match RNG seed:
583844746`. Its Lua player interface (`data/player.lua:1-80`) exposes exactly the missing fields —
`pos`, `vel`, `facing`, `numhelper`, `numexplod`, `stateno`, `prevstateno`, `anim`, `animelemno`,
`animelemtime`, `life`, `power`, `ctrl`, `var`, `fvar`, `sysvar`, `sysfvar`, `numproj`, `numtarget`,
`hitpausetime`, `movehit`, `movecontact`, `inguarddist`, `gethitvar`, `const` — plus
`player.player_iter()` (`data/player.lua:230-246`) for helpers. Read in source.

Caveat, plainly: MUGEN's Lua has **no per-tick callback** in the shipped files (`data/mugen.lua`,
`data/player.lua`, `data/init.lua` contain no `loop`/`frame`/`tick` hook; entry points are
`mugen.keybind*`, `mugen.gamemode`, `mugen.log`, and the debug helpers at `data/mugen.lua:115-176`).
The dumper must therefore be driven from CNS: a synthetic observer whose `Statedef -3` calls
`DisplayToClipboard`/`AppendToClipboard` (`docs/sctrls.html`, both documented) every tick. More work
than a Lua one-liner; that is the honest cost of using the real reference.

**Suggestion.** Make **MUGEN 1.1b1 the primary oracle** and **IKEMEN GO the secondary cross-check**
— useful precisely because it is divergent (a bug both agree on is likely yours). Pin IKEMEN's
config explicitly in the harness. Drive both from one `inputs.json`. §2.1 already calls MUGEN 1.1b1
the "Peak official MUGEN format specification"; it should also be the behavioural one. This also
removes the awkwardness of treating an MIT engine's *divergences* as spec.

**2f — determinism is assumed, not established, in either engine.** MUGEN logs its seeds but I found
no seed *input* in `data/mugen.cfg` or `docs/` (searched; no match — inferred that seeding is not
user-controllable). IKEMEN makes `math.randomseed` a no-op (`external/script/main.lua:32-35`:
*"intentionally ignored because math.random uses getRandom()"*). MUGEN's `Random` trigger and
`VarRandom` exist (`docs/trigger.html` id `random`; `docs/sctrls.html` id `varrandom`). Any trace
containing a random draw is not reproducible unless the harness replays the *observed* seed. §11 M0
asserts "deterministic" traces with no mechanism. Add seed capture, seed replay, and a rule that a
divergence inside a random-dependent tick is re-run N times before it is called a bug.

**2g — the M0 gate can pass with a useless oracle.** §11 M0: *"IKEMEN GO oracle produces deterministic
JSON frame traces for kfm and synthetic fixtures."* Satisfied by a dumper emitting eleven fields and
`null` for seven, from a ZSS-based engine with non-MUGEN input handling. Gate should be: **the oracle
reproduces a recorded MUGEN 1.1b1 trace of `kfm` vs `kfm` bit-for-bit on a fixed input script, with a
complete schema (no nulls).**

---

## 3. §6.2 / §3.1 — `bottom` is missing from the IR: **change (blocking for 1.1.2)**

`docs/cns.html:1291-1293`: *"MUGEN uses three data types: 32-bit integers, 32-bit floats, and a
special null value, 'bottom'."* The IR is a *"Strongly-typed expression AST (`ExprIR`)"* (§3.1) and
§6.2 item 4 covers int/float and float32-vs-float64. **The word `bottom` appears nowhere in the
plan** (verified by search). Read in source.

The semantics are not "error → 0", which is what a naive lowering produces:

- `docs/cns.html:1691-1698` — bottom anywhere makes the whole expression bottom: `5 + bottom` is
  bottom, not 5.
- `docs/cns.html:1699-1709` — *"Condition-type triggers consider bottom to be 0."* A bottom *trigger*
  is false; a bottom *parameter* is not silently 0.
- `docs/cns.html:1717-1742` (**Special Forms**) — `IfElse` and `Cond` do *not* propagate bottom from
  the branch they do not return: `IfElse(time > 0, 1.0/time, 2)` returns 2 at `time = 0` even though
  the unused branch divides by zero. §6.2 item 4 distinguishes `Expr::IfElseEager` from
  `Expr::CondLazy` — that captures eager-vs-lazy but **misses the bottom-isolation rule**, which is
  the part that changes results.
- `docs/cns.html:1335,1340,1350,1370,1374,1380,1385` — division by 0, modulo by 0, invalid
  exponentiation, and bitwise ops on floats each produce bottom: distinct runtime conditions, not
  compile-time ones.
- `docs/cns.html:1681-1683` — invalid redirect → bottom, *and* **"recursive redirection (e.g.,
  `root,target,time`) is not supported."**

**Two direct errors follow.** §6.2 item 4 says *"invalid redirects evaluate to `0` and log a
warning"* — wrong: they evaluate to **bottom**, which is 0 only in condition position and is
contagious in value position, so `var(3) := 5 + (helper(9), life)` stores bottom, not 5. And §6.2
item 4 lists *"Chained Redirects ... **including nested redirects**"* — MUGEN 1.1 does not support
nested redirection. There, matching MUGEN means *rejecting* input.

**Suggestion.** Add `Bottom` as a first-class `ExprIR` value with a propagator; model `IfElse`/`Cond`
as special forms that trap bottom in the unreturned branch; implement the six producers above;
reject nested redirects with a diagnostic. Without this, 1.1.2 is unreachable and the oracle will
report diffs nobody can explain.

---

## 4. D4 — collision strategy: **keep, with one correction**

Analytical 60 Hz CLSN for Fighting and Beat'emUp is right. `docs/air.html` documents `Clsn1`/`Clsn2`
as per-element rectangles plus `Clsn2Default`; `chars/bola-v1.1/DADOS/bola.air:1304-1316` uses them
exactly that way (action 200: `Clsn2Default: 1`, then `Clsn1` on the third element only).
Frame-exact determinism cannot come from `Area2D` overlap callbacks deferred to Godot's physics step.
The plan's stated reason ("risks 1-frame Godot physics lag") is correct. Read in source.

**Correction.** §7.5's Platformer column says *"Godot `Area2D` Hitbox/Hurtbox Bridge ... + full
MUGEN-to-MUGEN combat if two vibugen chars fight!"* — in tension. If two compiled characters meet,
they must resolve hits analytically or the platformer profile is inconsistent with the other two.
Specify: analytical CLSN whenever **both** parties are `VibugenCharacter`; `Area2D` bridge only when
one is foreign. Also, `HitDef` is a 40-plus-parameter contract (guard flags, priority, `p2stateno`,
juggle, `fall.*`, `gethitvar`) that a foreign `CharacterBody2D` cannot honour. §12.3's
`NonMugenVictimFallback` handles `TargetBind`/`TargetLifeAdd`/`LifeSet`/`TargetVelSet` — but
**`HitDef` itself is not in that list**, and `HitDef` is what fires on every ordinary hit, not just
throws. The fallback is missing the common case.

---

## 5. D1 — Rust: **keep, but the stated reasons are the wrong ones**

Rust is defensible and I would not fight it. Two of §4.1's three reasons do not survive the goals.

- *"Direct synergy with MIT/Apache-2.0 Rust MUGEN crates (`rugen-engine`, `ultimate-mugen`,
  `reu/rugen`)"* — not checkable from these folders. **Inferred, and I doubt it.** §2.2 claims these
  cover "every binary format and runtime edge case", which would make `vibugen-formats` mostly a
  re-export. If true, format work is not where the risk is and the synergy is convenience, not
  justification; if not, the plan under-estimates format work. Either way it needs an owner and a
  licence audit — §1.3 forbids bundling third-party characters; say the same about vendoring
  third-party engine code.
- Go's *"parsers could be adapted almost verbatim"* is listed as Go's *downside*. Given finding 2
  that is backwards: if IKEMEN were the oracle, sharing its parser would be the strongest argument
  for Go. Since MUGEN 1.1b1 should be the oracle, the argument evaporates.
- The real reason — and the plan should say it — is that the hard part is a semantics-preserving IR,
  not a parser. Algebraic types earn their keep there. The two reasons that hold are the single
  static binary for the agent-facing CLI (§8.1, §1.1.5) and exhaustive `match` over 89 controllers ×
  127 triggers.

**Counting correction.** The plan says "~100+ state controllers and ~150+ triggers" (§3.1, §11 M2,
§12.4). `docs/sctrls.html` documents **89** controller sections; `docs/trigger.html` documents
**127** trigger sections (counted in source). Seed `docs/mugen-parity-matrix.md` (§5) from the doc
IDs, not a round number — and IKEMEN's extra controllers are *its* extensions, not MUGEN's, so
counting them inflates the matrix.

---

## 6. D2 — hybrid `.tres` + AOT `.gd`: **keep, with a scope correction**

Option C is right. §7.1's argument against `AnimationTree` refactoring is correct — `Statedef -2/-3`,
`ignorehitpause`, `persistent`, computed `ChangeState value = 1000 + var(30)*10`, recursive helpers,
`TargetState`/`ChangeAnim2` are all verified present in the benchmark characters. §7.2's "opaque to
humans & AI agents" objection to a pure VM directly contradicts goal 1.1.5. Breakpoints in
`state_3020()` are a real benefit for a 5,000-line `.cns`.

**6a — "zero VM overhead" is not true, and it is the wrong axis.** GDScript is itself interpreted; AOT
`.gd` removes a *second* layer, not interpretation. MUGEN's own log sizes it: `mugen.log` reports
`kfm` = **3012 expressions (979 on trigger lines)** and `apelao` = **864 (464)**. With 20 helpers at
60 Hz, 979 trigger-line expressions per tick is ~1.2 M evaluations/second — fine for a Rust
tree-walker, plausibly fine in GDScript, but §7.2 asserts Option A is "slow" with no number. Measure
kfm before committing.

**6b — generated `.gd` is write-once, and the editability story has a hole.** §7.2 promises scripts
*"readable/modifiable by humans & AI agents"* with source-origin comments, and §7.3 emits per-character
`AGENTS.md`. Recompiling overwrites them, and no rule covers user edits. Decide now: either generated
files are immutable and marked so (with an `overrides/` directory the compiler reads back), or the
compiler refuses to overwrite a modified file without `--force`. It changes the file layout.

**6c — splitting by original `.sts` file is right, but `.sts` is not the only state source.**
`chars/bola-v1.1/bola.def:16-22` declares eight state files (`st`…`st7`); `vegetto.def:21-26` declares
six. `kfm.def:20-21` has `st = kfm.cns` — the *same* file as `cns`, so constants and states share a
file and the split must be by `[Statedef]`, not by file. And `bola-v1.1/PROG/items.sts` and
`pokebola.cns` exist but are **not referenced by `bola.def`** (verified) — unreferenced files must be
ignored, not compiled. §7.3's output listing (`normal.gd, especial.gd, hiper.gd, intro.gd, win.gd`)
omits `ele.sts`, `over.sts`, `ss.sts` (the `-2`/`-3` file) while having a separate `negative.gd`.
Reconcile.

---

## 7. D5 — example order: **keep**

Fighting Arena first is right. §11 M1's gate names kfm movement/normals/specials/supers/hitsparks/
blocking/knockdowns/round flow, all present in `kfm.cns` (58 statedefs, verified) — a tractable
vertical slice. A platformer first would exercise the two least-settled parts of §7.5 (`Pos Y`
remapping, `NonMugenVictimFallback`) before the core is proven. D5's alternative is a trap.

**But §11 M3's gate is too weak:** *"One CLI switch makes the same MUGEN character immediately
playable across all three example Godot games."* "Playable" is not "correct". In the platformer
profile the character is `CharacterBody2D` + `move_and_slide()` while its CNS still sets
`VelSet`/`Gravity`/`PosAdd` and reads `Pos Y` — two physics models in one node. The gate passes the
moment it moves and jumps; it says nothing about whether `Pos Y < -30` still means "in the air",
which is the entire point of §7.5's remapping. Replace with a behavioural gate: a recorded jump
trace from the fighting profile replayed in the platformer profile must produce the same state
sequence.

---

## 8. Unlisted architecture choices — verdicts

**8a. §6.1 indexed-PNG + 256×1 LUT + shader: keep. Best decision in the plan.** MUGEN's own
`data/indexed.frag` confirms the approach and gives the exact PalFX math: `apply_colorbal` uses luma
weights `.3125/.4375/.25`; `apply_invertall` is `1.0 - rgb`; then
`color.rgb = (color.rgb + add) * mul`; and **`color = clamp(color,0,1)` is deliberately commented
out** (`data/indexed.frag:83`). §6.1's "color saturation, `invertall`, `add`, `mul`, `sinadd` phase
oscillation" — the first four match source; the `sinadd` phase term and the *absence* of clamping are
what a reimplementation gets wrong. Also `data/indexed.frag:104` shows the `mask && idx == 0.0`
discard is **commented out**, transparency instead coming from the palette entry's alpha
(`:118-119`, `if (color.a == 0.0) discard;`). §6.1 says index `0` is the transparent mask — that is
the older convention, still true for animated BG sprites (`docs/bg-tut.html:396`) but **not** what
the 1.1 shader does for character sprites. Verify against real SFF data before encoding it in the
baker.

**8b. §6.1 "8-bit grayscale index PNG": change in part.** A grayscale PNG is a reasonable container,
but Godot's importer filters and mipmaps by default, and any linear filtering of an index map yields
*wrong palette indices* at sprite edges — a silent, ugly bug. Specify nearest-neighbour and no
mipmaps in the emitted `.import` settings (§3.1 mentions "`.import` hints" — make this the primary
requirement, not a detail). And atlasing introduces edge bleeding between neighbours while MUGEN
sprites have exact axis offsets and no padding concept: add a 1px gutter of index 0.

**8c. §12.10 "MUGEN's Y-down matches Godot, huge win": keep the conclusion, fix the reasoning.**
`docs/coordspace.html:201`: the scaling factor is *"the ratio of the target coordinate space's width
and the source coordinate space's width"* — a 320×240 character is scaled ×4 into 1280×720. So it is
a *uniform scalar by width*, driven by `mugen.cfg`'s `GameWidth`/`GameHeight`
(`docs/coordspace.html:200`), not by the character alone. §12.10's "only `localcoord` scaling and
`xscale`/`yscale` normalization are needed" omits that the *target* space is a compiler input.
`kfm.def:12` has `localcoord = 320,240`; `bola.def` has **no `localcoord` at all** (verified), so it
inherits a default. And `docs/cns.html` documents `Const240p`/`Const480p`/`Const720p` as *triggers*
precisely because expressions are written in a specific space — `data/common1.cns:1536,1653` uses
`Const720p(20)`. Expressions must be evaluated in local space while positions are simulated in game
space; the IR does not distinguish the two. A real gap, not a nit.

**8d. §3.1 "100% shared parsing / 0% engine-specific": keep, but it understates the risk.** The
"Engine Runtime Library" row correctly puts the ~89 controllers and ~127 triggers in the
engine-specific backend. That is the honest split, and it means the "shared 75%" figure measures
compiler LOC, not risk — the semantics (tick order, `bottom`, hit resolution, `HitDef` priority) are
where bugs live, and they are duplicated per engine. Note §7.1's inner-layer tick order matches
source: `docs/cns.html:339-347` confirms `-3`, then `-2`, then `-1`, then the current state, top to
bottom, with `ChangeState` aborting the remainder. Good.

**8e. §7.1 fixed 60 Hz accumulator in `_physics_process`: keep.** `docs/trigger.html` has
`tickspersecond`; §12.1 is right that everything is tick-counted. One addition: `Time`, `AnimTime`,
`StateTime`, `GameTime` are integer tick counters, so the accumulator must advance *state* in whole
ticks and interpolate only the *visual* transform — §12.1 says this, but §7.3's `MainSprite` under
`VisualRoot` should be the interpolation point, not the `CharacterBody2D`.

**8f. §7.5 Platformer `Pos Y` remapping: change.** The intent is right and §12.5 identifies the trap.
But remapping `Pos Y` to "altitude above current floor" breaks every expression mixing `Pos Y` with
game-space quantities: `p2dist y` (used at `bola-v1.1/PROG/hiper.sts:296,305` as
`(p2dist y)*const(size.yscale)`), `ScreenPos Y`, `CameraPos`, `FrontEdge`/`BackEdge`, `p2bodydist`,
and `Pos Y` inside `Explod`/`Helper` `postype = p1` offsets. Virtualise `Pos Y` but not `p2dist y`
and Bola's Demi hyper positions its helper wrongly. Either virtualise the whole position family
consistently, or keep `Pos Y` real and virtualise the *floor* concept instead. The plan does neither.

**8g. §6.2 item 3 "duplicate keys — last-write-wins or first-write depending on version; match IKEMEN
GO!": change.** The plan punts on the thing that matters and hands it to the wrong authority (2a). It
is also checkable here: `smoke.err.txt:12,14,15,19,23,30-42` reports `Duplicate 'movetime'`,
`Duplicate 'priority'`, `Duplicate 'darken'`, `Duplicate 'scale'`; `bola-v1.1/PROG/hiper.sts:266,269`
really does have `movetime = 0` twice in one `SuperPause`, and `bola.cmd:474-476` vs `495-497`
defines `name = "xy"` twice. Settle it by experiment against MUGEN 1.1b1 and record the answer in
`docs/mugen-parity-matrix.md`. Do not delegate to the oracle.

**8h. §6.2 item 3 typo examples: partially verified, one is wrong.** `lenght = 1` — verified,
`bola-v1.1/PROG/normal.sts:210`, warned at `smoke.err.txt:8`. `qsgivepower = 0` — verified, but only
in **`bola-v1.0/PROG/normal.sts:1748`**, not `bola-v1.1`. `offset = 0` on `EnvShake` — verified at
`normal.sts:79`; `EnvShake`'s documented parameters are only `time`, `freq`, `ampl`, `phase`
(`docs/sctrls.html` id `envshake`), so `offset` is genuinely unknown. **`type = Sn` — not found
anywhere in `chars/` or `data/`** (searched), yet cited twice (§6.2 item 3, §12.6). `value = 0` on
`DestroySelf` — verified at `normal.sts:225`. The real unknown-parameter set is larger and more
interesting: `smoke.err.txt` reports `fall.velocity`, `air.slidetime`, `projscreenbound`, `elemno`,
`autoturn`, `hittime`, `ctrl`, `bindtime`, `alpha`, `scale`, `sprpriority`, `turn`. Most are
genuinely absent from `docs/sctrls.html` (I checked: `fall.velocity`, `air.slidetime`,
`projscreenbound`, `elemno` have zero matches; `autoturn` matches only `noautoturn`). But
`sprpriority` **is** documented for `Explod` while absent from `Helper`'s parameter list — and IKEMEN
flags it on Axel's *Helper* blocks (`smoke.err.txt:66-78`), correctly. So "match IKEMEN GO" is
*mostly* safe here. Mostly is not 1.1.2.

**8i. §8.2 manifest example: the Bola numbers are wrong in a checkable way.** The example JSON says
state 200 is `"startup": 4, "active": 3, "recovery": 8, "damage": 23, "range_px": 55`. Source:
`bola-v1.1/PROG/normal.sts:98-138` sets `poweradd = 22` and **`damage = 10, 0`** — not 23 (22 is the
*power* add). `bola.air:1304-1316` gives action 200 five frames of duration 2,2,4,5,6 with `Clsn1`
on the third element only, so startup 4, active 4, recovery 11 — not 3 and 8. `Clsn1[0] =
24,-77,89,-46` is a 65px box, not `range_px: 55`. Also `"cmd": "down+b"` for state 1600 is close but
the real trigger is `command = "b"` **and** `command = "holddown"` **and** `pos y < -20` **and**
`statetype = A` (`bola.cmd:874-878`) — an *air-only* move, which `"air_ok": true` understates. And
`"legacy_ai_var": 55` is correct (`bola-v1.1/PROG/ss.sts:31`, `;var(55) = IA funcionando`, plus 20+
uses). Presented as analyzer output, with three of six numbers wrong — exactly what an agent will
trust.

**8j. §6.2 item 6 / §12.7 legacy AI detection: keep, and note the real mechanism.** `var(55)` is
Bola's latch (verified above); `var(59)` is the community convention. The activation mechanism is
visible in `bola.cmd:1-100`: twenty `[Command]` blocks named `ia`…`ia20`, each
`command = a+b+c+x+y+z,a,b,c,x,y,z,U,F,B,D,U,U,B,B,D,D,F,U,B,D,a,b,c,x,y,z` — an *impossible* input
sequence. Make the detector concrete: flag `[Command]` blocks whose `command` string is unreachable
within its `time` window. Also `kfm.def:24` has `ai = kfm.ai ;AI hints data (not used)` and **no
`kfm.ai` exists** in either engine's `chars/kfm/` (verified), yet MUGEN's log prints `Loading learned
AI kfm.ai...OK` (`mugen.log`) — a declared-but-absent `.ai` must be tolerated. The plan never
mentions the `ai =` key.

**8k. §3.2 `TargetBackend` trait: keep, but too narrow for the stated scope.** It has
`emit_character` and `emit_stage` only, while §1.2/§10 promise scenarios and §10.1 lists `BGCtrl`,
perspective floors, stage zoom — none fitting `StageIR` without a `ScenarioIR`. More importantly it
takes `&BakedAssetBundle` and `&SemanticAnalysis` but has **no way to express "this backend cannot
represent X"** beyond `capabilities()`. For UE6 Verse (§10.3), where the plan itself notes failable
expressions and Scene Graph entities differ structurally from Godot nodes, a capability *query* is not
a substitute for a lowering that fails cleanly. Add an explicit unsupported-feature channel that
produces a diagnostic rather than silently emitting wrong code.

**8l. §10.3 "keep `vibugen-ir` component/entity-oriented" for UE6: keep the intent, drop the
constraints.** §10.3 says UE6 EA is "targeted by Epic for late 2027". A backend for an unreleased
engine with a moving target is not a decision. **Keep `vibugen-ir` engine-agnostic (cheap, correct);
drop the UE6-specific IR constraints ("no single-inheritance OOP Actor hierarchies", "no untyped
dynamic reflection") until a real Verse emitter exists to test them.** Over-constraining now risks
making the Godot backend worse for an unverifiable benefit. Also the document has two "now"s: §2.1
says IKEMEN GO v1.0.0 is "in 2026" and §10.2 says "late 2026", while §10.3's heading says "Ecosystem
note (late 2026)" about a late-2027 target.

**8m. §2.2 / §4.1 / §9 external-project claims: inferred, several load-bearing.** Uncheckable here;
the ones I doubt: `rugen-engine` / `reu/rugen` / `ultimate-mugen` crate names and licences (§2.2,
§4.1) — the whole Rust-vs-Go argument leans on them; `godot-mugen` as "GDScript + Rust GDNative ·
BSD-3-Clause" and its "anti-pattern lesson" (§2.2), used to justify the dev-time approach;
`castagne`, `Brackeys/first-game-in-godot` (Unlicense), `godot-demo-projects/2d/platformer` (MIT),
`quiver-dev/template-beat-em-up` ("134 stars, MIT"), `KFCheems/Fury-Fist` ("MIT, Godot 4.6") in §9 —
these are the M3 acceptance vehicles, so licences and Godot-version compatibility must be confirmed
before M3 is planned; `rmcp` as a "mature Rust MCP crate" (§4.1); Godot "4.7+ stable, compatible down
to 4.4+" (§4.2) — emitted `.tscn`/`.tres` format and `class_name` behaviour differ across those
versions, and the plan gives no version-detection or format-pinning strategy; UE 5.9 Preview / Unreal
MCP / PaperZD (§10.2); Rust crate versions throughout §4.1. **Mark each unverified in the plan until
checked**, because §11's gates depend on several.

**8n. §12.9 / §1.3 copyright hygiene: keep, and strengthen.** The non-goal and local-corpus path are
right. But §9's example games would *ship* MUGEN characters inside `examples/`, and §6.3's corpus
names `cvsguile`/`cvsgouki` (Capcom rips) and `Axel` (Streets of Rage rip). Keep those strictly
out-of-repo behind `VIBUGEN_TEST_CORPUS` — make it a CI gate, not a convention, and make the M2 gate
degrade gracefully when the corpus is absent, or CI will either fail or silently skip the stress
tests.

---

## 9. Where a milestone gate can pass while its goal fails

- **M0 (§11)** — "IKEMEN GO oracle produces deterministic JSON frame traces". Passes with a partial
  schema (2d), a non-MUGEN common-state implementation (2b), non-MUGEN input defaults (2c), unseeded
  RNG (2f). Goal served: the foundation of 1.1.2. **Fails.**
- **M1 (§11)** — "kfm compiles and plays a full 1v1 match with working movement, normals, specials,
  supers, hitsparks, blocking, knockdowns, round win/loss". All present in `kfm.cns` (58 statedefs,
  verified). Passes with no `bottom` handling (3), no float32 discipline (§6.2 item 4), no verified
  tick order. A visual gate, not a parity gate. **Fails 1.1.2 while passing.**
- **M2 (§11)** — "≥99% controller/trigger coverage matrix passing" plus "stress characters run
  accurately without crashes or softlocks". "Coverage matrix passing" is undefined — 99% of *what*,
  measured how? If it means "implemented and does not crash", 89/89 passes with every one subtly
  wrong. "Without crashes or softlocks" is liveness, not correctness. And the oracle is 2a–2d.
  **Fails 1.1.2 while passing.**
- **M3 (§11)** — "one CLI switch makes the same character immediately playable across all three
  games". See 7: "playable" ≠ correct, and the `Pos Y` question (8f) is exactly what it cannot
  detect. **Fails 1.1.3 while passing.**
- **M4 (§11)** — "autonomous agent completes end-to-end integration + passes `vibugen verify` cleanly
  with zero manual edits". §8.5 defines `verify` as instantiate, step **180 ticks**, trigger sample
  moves, check for script errors. 180 ticks is 3 seconds of a character whose states run for
  thousands; a hyper that softlocks at tick 400 passes. And sample moves come from the manifest whose
  example numbers are wrong (8i). **Fails 1.1.5 while passing.**
- **M5/M6 (§11)** — no exit gates at all. M6's stated purpose is "proving zero IR refactors are
  needed for a second engine" — the entire justification for §3's 3-tier architecture and goal
  1.1.6, and the one milestone with no acceptance criterion. **A 75/25 shared/engine split (§3.1)
  that is never measured is an assertion.**

**Suggested rewrites.** M0: oracle reproduces a recorded MUGEN 1.1b1 trace bit-for-bit, schema
complete, seeds pinned. M1: kfm-vs-kfm trace matches MUGEN 1.1b1 on a fixed input script for N ticks,
zero diffs, including a `bottom`-producing expression. M2: every one of the 89 controllers and 127
triggers has a fixture whose trace matches MUGEN 1.1b1 — the matrix counts *matching*, not
*implemented*. M3: cross-profile trace equivalence on a recorded input script. M4: `verify` runs a
full match to KO plus a softlock detector (no state unchanged for >N ticks), and manifest frame data
is checked against a hand-verified fixture. M6: an explicit "IR diff = 0 lines" check.

---

## 10. What I could not check

Everything in §2.2, §4.1, §4.2, §9, §10 naming a GitHub project, star count, licence, crate, or
Godot/Unreal/Rust version — see 8m. Also: IKEMEN GO's Go source (absent, so 2d's absence claim is
inferred from its shipped Lua and 2c's config reading is from `config.ini`, not engine code); whether
IKEMEN's binary exposes Lua bindings beyond those its bundled scripts call; and whether `mugen.exe`
runs without a display (`mugen.log` shows a successful `1280x720x32` OpenGL init, so I assume a
window is required and the harness will need one).
