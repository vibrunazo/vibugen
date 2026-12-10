# vibugen initial plan: record of the reviews

This file is the history of `docs/vibugen-initial-plan.md`: what each round of reviews said, what is taken, what isn't,
and why. It is not needed to carry out the plan. Section numbers such as 6.3 refer to the plan; D1 to D5 are the
decisions of its section 13; M0 to M6 are the milestones of its section 11.

The review files themselves are not kept in the working tree. They were removed on 2026-12-10 so that nobody
takes them for current instructions, and they are in git. Round one's nine reviews are at commit `b33ba7e`, which
reviewed the plan at `a0313e5`. Round two's seven are at commit `294b93a`, which reviewed the plan at `5174aba`;
the Carbon and Neon files there still hold round one's text. Read one with
`git show 294b93a:docs/claude-opus-5.5-review.md`. A new round writes its review files into `docs/` again. In section 1, the tables of 1.1 to 1.9 cite the plan as reviewed; 1.11 cites it as revised, where
section 13 holds D1 to D9.

---

## 1. Round one (2026-12-09)

**State: taken on 2026-12-09.** The user answered the four decisions of 1.9 and then took this session's changed
recommendations on the language and on decision 3 (1.10). The tables of 1.3 to 1.9 are kept as they were proposed;
1.11 says where each went in the plan and which rows the answers changed.

Nine reviews of the plan at commit `a0313e5` were written to `docs/` (now in git: see the top of this file):

| Review | From | Note |
|---|---|---|
| `claude-opus-5.5-review.md` | Agent tool, Opus 5.5, high effort | 177 lines. Every source cite this session opened was right. |
| `claude-fable-5.2-review.md` | Agent tool, Fable 5.2, high effort | 232 lines. Every source cite this session opened was right. |
| `deepseek-flash-review.md` | Hermes, OpenRouter, reasoning max, $0.31 | 193 lines. Two findings state as settled what it could only infer from the shipped Lua scripts: one did not hold (1.7), one is open (1.8, first row). |
| `gpt-6.2-sol-review.md` | Hermes, OpenRouter, reasoning medium, $0.48 | 81 dense lines. Quotes nothing from the plan (it cites plan lines), so the quote check had nothing to test. The most careful about what the sources do not establish. |
| `minimax-m4-review.md` | Hermes, OpenRouter, reasoning xhigh, $1.34 | 464 lines, over the 400 asked. Several line numbers are a few lines off (`config.ini` 21, 391, 402 for 17, 392, 399; `mugen.log` 22, 89 for 20, 83). One search result was wrong (1.7). The only review that opened MUGEN's own `data/player.lua`, `indexed.frag` and `mugen.log`. |
| `gemini-4-carbon-review.md` | Hermes, Google's API, reasoning high, $2.62 | 186 lines. Written last, 18 and 26 minutes after Neon's and Hydrogen's files were on disk, and it shares coined names with them (`VibugenVictimProxy` and `vibugen-sim` with Neon, `ground_ref_y` with Hydrogen, the same `main.lua` 1166 and 3986 cite as Neon). Hermes keeps no transcript, so whether it read their files can't be told. On those proposals the three Gemini reviews count as one voice. |
| `muse-wonder-review.md` | Muse Code, reasoning high | 104 lines, written in about three minutes. Few source reads; it weighs as reasoning about the plan more than as a check of it. |
| `gemini-4-hydrogen-review.md` | Antigravity, started in the folder that holds the repos, xhigh | 102 lines. Could run no shell command, so nothing was counted or searched. |
| `gemini-4-neon-review.md` | Antigravity, started in the folder that holds the repos, xhigh | 149 lines. Same limit as Hydrogen. |

No reviewer could read the GitHub projects of 2.2 or IKEMEN GO's Go source, and all were told not to go to the web.
This session checked both on GitHub (1.3). Nothing was built or run by anyone, this session included. The sibling
folders were unchanged after the round. The paid reviewers cost $4.75; the two Claude agents used about 426k tokens.

**Status** in the tables below: **C** checked in source by this session on 2026-12-09; **R(n)** read in source by n
reviewers, not rechecked; **V** to verify, by the step or spike named. Everything the reviewers say about how Godot
behaves is marked inferred in their own reviews, however many say it, and is V here.

Paths: `M/` is `../engines/mugen-1.1b1/mugen-1.1b1/`, `I/` is `../engines/ikemen-go/`. "IKEMEN source" is
`ikemen-engine/Ikemen-GO` on GitHub at tag `v1.0.0`.

### 1.1 The user's question

Asked of all nine, in the user's words: "find issues in architecture choices, offer suggestions. Are these the best
choices to achieve our goals?"

Their answer: the outer shape is right (an offline compiler, standalone pure-GDScript output, a faithful MUGEN core
behind a Godot-facing API, indexed sprites with palette lookup, fighting first). Three choices under it are not yet
the best ones for goals 2, 3 and 6: where MUGEN's behaviour lives, what parity is measured against, and who owns the
tick and the world in Godot.

| Decision | Keep | Change in part | Change |
|---|---|---|---|
| **D1** Rust | Opus, Fable, Sol, MiniMax, Carbon, Hydrogen, Neon. Opus, Fable, Sol and MiniMax: for other reasons than the plan gives | Deepseek (Rust, plus a small Go fork of the oracle), Muse (choose after a semantics prototype) | none |
| **D2** `.tres` data + generated `.gd` | MiniMax (measure it first) | Opus, Fable, Deepseek, Sol, Carbon, Neon: keep generated code, change its shape. Muse: ship states as data first, generate code later | Hydrogen (a bytecode interpreter in GDScript) |
| **D3** Shared runtime, auto-created world, `bundled` | none | Opus, Fable, Deepseek, Sol, Carbon, Muse, Hydrogen, Neon | MiniMax (register an Autoload from `compile`) |
| **D4** Analytical boxes + `Area2D` bridge | Opus, MiniMax, Carbon, each with a correction | Fable, Deepseek, Sol, Muse, Hydrogen, Neon | none |
| **D5** Fighting arena first | Deepseek, MiniMax, Muse, Hydrogen | Opus, Fable, Sol, Carbon, Neon: fighting first, plus a small platformer spike in or right after M1 | none |

No verdict is Go (Deepseek would prefer it only if one language had to do everything), the pure-`Area2D` alternative of D4, or platformer first.

### 1.2 What the reviewers agree on

| Theme | Raised by |
|---|---|
| The per-engine runtime (controllers, triggers, hit resolution, tick order) is the bulk of the work and of the parity risk, and 3.1 counts it as the 25% side. They differ on the remedy (1.9, decision 3) | all nine |
| IKEMEN GO is not MUGEN by its own README, and 6.3 does not say how inputs, random numbers and configuration are controlled | all nine |
| The exit gates of M0 to M4 can pass with their goal unmet, and M5 and M6 have none | all nine |
| Analytical box checks must be the only hit authority between vibugen characters in every profile | all nine |
| The palette design is too simple: palettes are per sprite, `RemapPal` is a table, blend modes need more than one material, index textures need fixed import settings | all nine, each in part; MiniMax only on import settings and the index-0 rule |
| The platformer `Pos Y` rule is under-specified and breaks real characters | all nine |
| MUGEN's third value type, `bottom`, is missing; the plan's "invalid redirects evaluate to 0" is wrong | all but Muse |
| The trace of 6.3 records too little to notice most of goal 2: no variables, no per-helper state, no sounds or palette effects | Opus, Fable, Sol, Muse, Hydrogen, Neon; Deepseek for rendering |
| Generated files are overwritten on recompile and the plan has no rule for user edits | Opus, Fable, Deepseek, Sol, MiniMax, Muse, Hydrogen |
| One world must own the 60 Hz tick; a clock per character cannot keep MUGEN's order across players | Opus, Fable, Deepseek, Sol, Carbon, Neon. Hydrogen and MiniMax keep the 60 Hz accumulator as written and don't raise who owns it |
| No speed budget; "no VM overhead" is asserted, not measured | Opus, Fable, Deepseek, Sol, MiniMax, Muse |
| A generated state must take the character it runs on as an argument, because a thrown player runs the thrower's states | Opus, Fable, Deepseek, Sol, Carbon, Neon |
| D1 should not rest on the Rust MUGEN crates | all nine |

### 1.3 Facts the plan had wrong, or didn't know

| The plan said | What was found | From | Status |
|---|---|---|---|
| 6.2: invalid redirects "evaluate to `0`" | They return `bottom`, and bottom anywhere makes the whole expression bottom; only a condition then reads it as 0. The plan's own example `enemy(1), life = 0` is false with no second enemy, not true. Division and `%` by zero also give bottom | Opus, Fable, Deepseek, Sol, MiniMax, Carbon, Hydrogen, Neon | C (`M/docs/cns.html:1291-1299, 1335-1340, 1681-1699`; `trigger.html:321`) |
| 6.2: chained redirects "including nested redirects" | MUGEN 1.1: "recursive redirection (e.g., "root,target,time") is not supported". Whether IKEMEN accepts them is V (a fixture) | Fable, Sol, MiniMax, Carbon, Hydrogen, Neon | C (`cns.html:1683`) |
| 6.2: only floats are called 32-bit | Ints are 32-bit too; int/int division truncates | Opus, Fable, Sol, MiniMax, Hydrogen, Carbon | C (`cns.html:1288-1293, 1330-1335`) |
| 6.2: "preserving exact left-to-right short-circuit evaluation order" inside an expression | The docs describe short-circuit only between trigger lines. Inside one expression it is open (1.8) | Opus, Fable, Deepseek, Sol | C for the docs (`cns.html:1859-1870`) |
| 6.2: "MUGEN 1.1's `cond`" | `Cond` was added in 1.0 RC6 | Fable | C (`M/docs/history.html:606-612`) |
| 6.2: "Even official Elecbyte `kfm.cns`" has duplicate keys and typo parameters | kfm has none of the three typos. All are Bola's: `lenght` at `bola-v1.1/PROG/normal.sts:210`, `type = Sn` at `:1856`, `qsgivepower` at `bola-v1.0/PROG/normal.sts:1748`. That kfm has no duplicate `movetime` either: R(1), Opus | Opus, Fable, Sol, Carbon | C for the typos (search of `M/chars`) |
| 2.1: SFFv2 listed as a 1.1b1 feature | SFF v2 arrived in 1.0. 1.1 added the true-colour PNG formats: R(2), Neon and Carbon at `history.html:299-305` | Sol, Neon, Carbon | C (`M/docs/upgrading.html:300-303`) |
| "~100+ controllers", "~150+ triggers" | The 1.1 docs list 89 controllers and 127 triggers | Opus, Deepseek, MiniMax, Muse, Neon | C (heading count in `sctrls.html`, `trigger.html`) |
| 2.1: IKEMEN GO has "full MUGEN 1.0/1.1 + WinMUGEN compatibility" and is the "reference specification" | Its README: compatibility "on par with M.U.G.E.N version 1.1 Beta", then "This does not mean bug-for-bug emulation" | all nine | C (`I/README.md:11-13`) |
| 6.3: the oracle is treated as MUGEN-default | The release's config loads nine ZSS files into every character (`config.ini:17`); `system.zss` adds global `-4` and `+1` states, and the `+1` state calls `makeDust` on grounded get-hit; that this changes `numexplod`, a field the plan diffs, is Carbon's and Neon's inference, not run; `ButtonAssist = 1` (392); `SOCDResolution = 4` where 0 is marked "(Mugen)" (394-399); `RedLife = 1` (54); 1280x720 (206-207) | Opus, Fable, MiniMax, Carbon, Neon | C (`I/save/config.ini`, `I/data/system.zss:1-40`) |
| 6.3 and 7.2: the oracle and the compiler both run `common1.cns` | `I/data` holds only `common1.cns.zss`, a rewrite. IKEMEN source loads a real `common1.cns` when one is found beside the character, in the motif folder or in `data/`, and falls back to the `.zss` file only when none is (`src/compiler.go` 6744-6766) | Opus, Fable, Deepseek, MiniMax; the fallback by this session | C, read not run. V by M0 that the oracle then runs Elecbyte's common states |
| 6.3: "a tiny Lua state-dumper" can log the trace fields | A per-frame `loop()` hook exists (`config.ini:24`, `I/external/script/debug.lua:229-232`). IKEMEN source registers `posX`, `posY`, `velX`, `velY`, `facing`, `numHelper`, `numExplod`, `numProj`, `var`, `fVar`, `sysVar`, `hitPauseTime`, `moveHit`, `stateNo`, `gameTime` as Lua functions (`src/script.go`). `posX` reads the debug-selected character minus the camera, so reading every entity, world X, and one call per simulation tick are V | Opus, Fable, MiniMax for the hook; the function names by this session | C for the names. V by M0 for the rest |
| 6.3: "Feed identical deterministic frame-by-frame input scripts" | No Lua function that writes a player's input, in the shipped scripts or among the 553 names IKEMEN source registers (a search by name: `getInput`, `remapInput`, `commandAdd`, no setter). What exists: the ZSS `assertInput` controller in a common state (`I/data/training.zss:106-114`), replays, and quick-match flags. In quick-match mode `main.lua` exits at 1166 before `external/mods` and `Modules` load at 3987-3997, unless `-loadmotif` is passed | Opus, Fable, Deepseek, Sol, Carbon, Neon | C for the searches and line numbers. V by M0 for a working route |
| The plan never mentions random numbers | `Random` is a trigger. IKEMEN's generator is engine-owned and `math.randomseed` is a no-op (`main.lua:31-35`); no seed setter among the Lua names and no `-seed` flag in `src/main.go` or `src/script.go` (a search of those two files). MUGEN logs its seeds (`M/mugen.log:20, 83`). `kfm` and `common1.cns` never call `Random`; the other benchmark characters do: R(1), Fable's count of 1,432 uses | Opus, Fable, Sol, MiniMax, Carbon, Muse, Hydrogen, Neon | C for the cites. V by M0 |
| 6.3: "Diff the two frame-by-frame traces automatically in CI!" | The oracle opened an OpenGL 3.3 context on a GPU when it ran here; no headless option found by search | Opus, Fable, Carbon, Neon | C (`I/smoke.err.txt:3`, `config.ini:200`). Software GL is V |
| 3: dialects are handled by a parse-time "Compatibility Normalizer" | `mugenversion` changes behaviour at run time: HitDef `pausetime` is one tick different, `PlaySnd` `volume` against `volumescale`, `AssertSpecial` flags that need `ignorehitpause` added, z parameters. The corpus mixes them: kfm `1.0`, Bola `04,14,2001`, Axel blank | Opus, Sol, Carbon, Hydrogen, Neon | C (`M/docs/upgrading.html:207-233`; the `.def` files) |
| 7.2, 7.3: `common1.cns` is compiled "once in shared runtime" | `stcommon` is per character (`skfm03/skfm.def:24` names `prog/common.cns`). The engine also treats states 40, 120-155, 5070, 5100, 5110, 5120, 5200 and 5210 specially whatever their CNS says | Opus, Fable, Sol, Muse, Carbon, Neon | C (`M/data/common1.cns:16-27`) |
| 7.1: tick order "-3, -2, -1, active state" for everything | Right for players. Helpers have no -3 or -2, and -1 only with keyboard input enabled; -3 is skipped while a player runs another player's states. The order across players is not in these docs | Opus, Fable, Deepseek, Sol, Muse, Hydrogen, Neon | C (`cns.html:335-337, 352-356`) |
| 5, 7.3, 9: common states, FightFX and kfm ship in the runtime and examples | Elecbyte's sample content, `data/` and kfm included, is Creative Commons Noncommercial, and the MUGEN Environment "may not be used for commercial purposes in whole or in part, altered or unaltered". That a compiled copy carries the restriction is the reviewers' reading, not settled | Opus, Fable, Carbon | C for the text (`M/docs/readme.txt:535-560, 571-614`; `M/chars/kfm/readme.txt:14-16`) |
| 6.2 item 5: shared assets are found by scanning for the `F` prefix | HitDef `sparkno`, `guard.sparkno`, `hitsound` and `guardsound` use the common files with no prefix; `S` selects the character's own. The scan misses most of the dependency | Opus, Sol, Deepseek | C (`M/docs/sctrls.html:1531-1558`) |
| 6.1: one 256x1 lookup per palette file and one `palette_index` | `RemapPal` redraws every sprite that uses a source palette with a destination palette, up to 8 mappings at once, and source -1 means all. Palettes per sprite in SFFv2: R(4), not rechecked | Opus, Fable, Deepseek, Carbon, Hydrogen, Neon | C (`sctrls.html:2603-2628`) |
| 6.1: index 0 is the transparent mask | Elecbyte's own shader has the index-0 discard commented out and discards on a palette entry's alpha of 0. Its PalFX step is `(rgb + add) * mul` | MiniMax, Carbon | C (`M/data/indexed.frag:82, 103-120`) |
| 8.2: the manifest example for Bola | EarthQuake (1600) is air-only (`statetype = A`, `pos y < -20`), but the example says `"air_ok": true` and lists 1600 as an enemy attack state. State 200 does `damage = 10`; the example's 23 is near its `poweradd = 22` | MiniMax, Carbon, Neon | C (`bola-v1.1/PROG/bola.cmd:870-878`; `normal.sts` state 200) |
| 12.10: "only `localcoord` scaling" is needed | Vectors between characters scale by the ratio of coordinate-space widths, and a thrown character runs states written in the thrower's space. kfm is 320x240, kfm720 is 1280x720, Bola declares none | Sol, MiniMax, Carbon, Hydrogen, Neon | C for the `.def` files. R(4) for `M/docs/coordspace.html:198-208` |
| 6.3: the benchmark character `vegettob2` | Its definition file is `vegetto.def` | Hydrogen | C |
| 2.2: `rugen-dev/rugen-engine` and `reu/rugen` as one Rust engine, dual-licensed | Two unrelated projects. `rugen-engine`: MIT OR Apache-2.0, `crates/formats` and `crates/cns` as the plan describes, 6 stars. `reu/rugen`: four format crates at version 0.0.1 (`mugen-air`, `-def`, `-sff`, `-snd`), MIT only, no CNS parser, 5 stars. `ultimate-mugen`: MIT, crates as described, 5 stars | this session | C (GitHub, 2026-12-09) |
| 2.2: IKEMEN GO's licence, version and file names | MIT; v1.0.0 released 2026-09-12; 1,724 stars; `src/compiler.go`, `bytecode.go`, `state.go`, `char.go`, `image.go`, `anim.go`, `sound.go` all exist on the default branch | this session | C (GitHub, 2026-12-09; `I/LICENSES.txt`) |
| 9: `KFCheems/Fury-Fist` as a beat 'em up base | Archived, 0 stars. The Quiver template is MIT with 134 stars, but describes itself as for Godot 4.0 and was last pushed 2024-03. Brackeys' project is Unlicense, last pushed 2024-05 | this session | C (GitHub) |
| 4.2: "Godot 4.7+ stable" | Godot's latest stable is 4.7.2, released 2026-08-18 | this session | C (GitHub) |
| Nothing on driving a character by commands | IKEMEN's own training script asserts raw inputs for WinMUGEN characters, "because asserting commands directly may trigger their AI activation codes". This bears on the command-driven control taken in 1.4 | this session, while checking | C (`I/data/training.zss:107`) |
| 12.8: MUGEN 1.0 and 1.1 broke `freqmul` | The 1.1 docs describe `freqmul` with no caveat. What 1.1b1 does is V (run it) | Opus, Fable, Sol | R(3) for the docs |

### 1.4 Recommended: take

These need no decision from the user. Each is a change to the plan's text or to a milestone's list.

| Change | From |
|---|---|
| 6.2, 3.1: a value model of `Int32`, `Float32` and `Bottom` in the expression IR: what produces bottom, how it spreads, `IfElse` and `Cond` as the two forms that contain it, a fast path where analysis proves bottom can't occur. Ints wrap and floats round to 32 bits on every store, by default. Drop `approx_eq` and the "strict parity mode" | Opus, Fable, Deepseek, Sol, MiniMax, Carbon, Hydrogen, Neon |
| 6.2: nested redirects are stated as unsupported in MUGEN 1.1 and gated by dialect once the fixture of 1.8 answers | Fable, Sol, MiniMax, Carbon, Hydrogen, Neon |
| 6.2, 3.1: the expression grammar is specified before the parser is built: MUGEN's own precedence (`:=` binds tighter than `&&`), the old-style trigger clauses (`AnimElem = 5 + 4`), `:=` inside controller parameters and Statedef headers. `:=` stays inline; it is not hoisted into statements before the expression | Opus, Carbon, Hydrogen, Neon |
| 3.1: drop "dead-state elimination" (states are entered by computed numbers and by other players). Constant folding uses the value model above and never folds `const(size.*)`, which helpers change per instance | Fable, Deepseek, Sol, Muse, Carbon |
| 3, 6.2: `mugenversion`, blank included, is carried into the character IR, and `ir-spec.md` holds the table of rules that depend on it at run time | Opus, Sol, Carbon, Hydrogen, Neon |
| 7.1, 7.4: the world owns the one 60 Hz tick and runs each phase over all entities in a fixed order. Characters never tick themselves. The tick specification includes the helper and custom-state exceptions and same-tick re-entry after `ChangeState`; the order across players is taken from oracle fixtures | Opus, Fable, Deepseek, Sol, Carbon, Neon |
| 7.2: generated state functions are static and take the executing entity and the state's owner; per-character scripts declare no `class_name` | Opus, Fable, Deepseek, Sol, Carbon, Neon |
| 7.2: generated files are marked generated and always rewritten. User changes go in the facade script and in override files the compiler never writes, and `compile` refuses to overwrite a generated file that was edited unless forced | Opus, Fable, Deepseek, Sol, MiniMax, Muse |
| 7.2: animation and box data go in packed arrays, not one sub-resource per frame. Scripts are split by Statedef with a registry keyed by state number, since kfm keeps constants and states in one file (R(1), MiniMax) and `cvsgouki.cns` is 18,000 lines (R(1), Carbon). That large text resources load slowly in Godot is inferred: measured in M1 | Fable, Carbon, MiniMax, Muse |
| 7.4: each character records the runtime version it was generated for. `compile` refuses to replace a runtime that existing characters don't match, and offers to re-emit them | all nine |
| 3, 7.5: compiled output is the same for every genre, and `--profile` only picks the adapter written into the scene. The "Genre Profile Planner" leaves Tier 2 and the `godot_interface` block leaves the shared analyzer | Fable, Deepseek, Carbon, Hydrogen, Neon |
| 7.5: one environment interface that the core calls for floor, bounds, screen rectangle, opponents, round state, pause scope and damage sink, with one implementation per profile. Each profile ships a table of every trigger and controller whose meaning it changes (`RoundState`, edge distances, `ScreenPos`, camera, `SuperPause` scope) | Opus, Fable, Deepseek, Sol, Muse, Hydrogen |
| D4: analytical boxes are the only hit authority between vibugen entities in every profile. The bridge ignores vibugen entities. A written damage contract covers both directions, including what `GetHitVar` returns after `apply_external_damage` | all nine |
| 7.1, 8.2: one control surface, the command. `execute_move` asserts the move's command and the character's own State -1 decides; the manifest gives each move its command and preconditions; forcing a state stays as a named escape hatch. The external AI mode no longer suppresses State -1. Added by this session from one comment in IKEMEN's training script (1.3): for WinMUGEN characters the raw inputs are asserted, not the command | Opus, Fable, Sol, Carbon; Neon in a variant; the WinMUGEN clause by this session |
| 6.1: a palette id per sprite, one palette-bank texture per character, `RemapPal` as a table of up to 8 mappings, AfterImage's own colour maths, emitted `.import` files with nearest sampling, no mipmaps and lossless storage, gutters in the atlas, lookups at texel centres. Index-0 transparency is checked against real sprite files before the baker encodes it | all nine |
| 6.2 item 5: the dependency scan covers HitDef and ReversalDef defaults with no prefix. The fallback pack keeps Elecbyte's action and sound numbers. Every substitution is listed in the compile report and the manifest | Opus, Fable, Deepseek, Sol, Muse, Neon |
| 7.2, 7.3: common states are resolved per character (its `stcommon`, then its overrides) and shared between characters by content hash. The engine's special handling by state number still applies to an overriding state | Opus, Fable, Sol, Muse, Carbon |
| 7.3: helpers, explods and projectiles live under the world, not under the character's node. Their state is held by the simulation; nodes only show it | Fable, Sol, Carbon, Neon |
| 6.3: the oracle runs from a pinned config kept in the repo and recorded with every trace (`ButtonAssist` 0, `SOCDResolution` 0, `RedLife` 0, Elecbyte's `common1.cns` supplied so it is the one loaded). Which of the nine ZSS files stay is settled in M0: Carbon and Neon strip them, Opus keeps `system.zss` and `functions.zss`, and `system.zss` can't simply go, since it does the get-hit x acceleration "for backward compatibility" (C: `I/data/system.zss:4-12`). A trace is one record per entity with a hash of all variables, hitpause, move and state type and targets, plus an event log (sounds, explods, palette effects, hits). Comparison starts from a normalised point. Golden traces are stored and compared in CI; the live oracle runs on a local machine | all nine, each in part |
| 11: the exit gates are rewritten. M0: scripted inputs in and a trace out; two runs identical for a fixture that uses `Random`; a deliberately changed input gives the expected first difference; the questions of 1.8 answered. M1: trace equality for kfm against kfm and kfm against kfm720 on scripted scenarios, a speed measurement, the platformer spike. M2: no unexplained difference on the benchmark characters, a matrix at parameter level seeded from the 89 and 127 documented entries, exceptions listed by name, and the work split by family (expressions, hit resolution, helpers and explods, global effects, audio). M3: scripted scenarios per profile, hero and enemy roles. M4: an in-game check that the character damages, is damaged and dies, over several games and runs. M5 and M6 get gates | all nine |
| 11 M0: an SFF and SND writer (or a named tool) so synthetic fixtures can exist | Fable |
| 11 M1: a measured speed budget: milliseconds per tick for kfm and for the heaviest benchmark character, on desktop and in a web export, at 1, 2 and 6 instances | Opus, Fable, Deepseek, Sol, MiniMax, Muse |
| D5: fighting stays first. A thin platformer spike is added at the end of M1: kfm walks off a ledge, lands at two heights, hits and throws a plain Godot body, with the project at 30, 60 and 120 physics ticks. It settles the `Pos Y` model and the Godot questions of 1.8 before M2 builds on them | Opus, Fable, Sol, Carbon, Neon |
| D1: Rust stays. Its reasons become the typed IR and the single binary. "Crate synergy" and "adapt IKEMEN's parsers almost verbatim" are removed as arguments; parsers are budgeted as vibugen's own work and the three Rust projects are reference reading | seven keep Rust; the facts by this session |
| 2.2: the `rugen` row is corrected. 9: Fury-Fist is dropped; each example is a thin harness vibugen owns, with a template fork as an optional extra | this session; Sol, Hydrogen |
| 4.2: one Godot version is named as the floor, and only the floor and the latest are tested | Opus, Sol |
| 10: the Unreal and Verse details are marked as not binding on the IR. The "component/entity-oriented" constraint and the mapping of triggers onto Verse's failable expressions are removed | Fable, Deepseek, Sol, MiniMax, Carbon, Neon |
| 8.2: every manifest value says whether it was measured or guessed, with a confidence. Nothing the code generator emits depends on the move classifier. The example's wrong numbers are fixed. The MCP server waits until an agent workflow needs it | Fable, Deepseek, Sol, MiniMax, Muse, Hydrogen, Neon |
| 6.2 item 1: the text encoding is decided per character package and reported per file, with an override flag. Command names and identifiers are compared as bytes | Opus, Fable, Deepseek, Sol, Carbon |
| 7.3, 12.8: the audio pool is specified at world level: channel 0 stops when the player is hit, `StopSnd -1` stops everyone's sounds, and panning has a stated mapping | Opus, Deepseek, Hydrogen, Neon |
| 12.10: positions are simulated in one game space and expressions evaluated in the state owner's `localcoord`, with a kfm against kfm720 fixture | Sol, MiniMax, Carbon, Hydrogen, Neon |
| 8.1, 6.2: `compile` has a dry run that returns the file plan with hashes. Archive reading can't leave the character's folder. Compiling twice gives the same bytes | Deepseek, Sol |

### 1.5 Recommended: take in part

| Suggestion | From | What to take |
|---|---|---|
| Make MUGEN 1.1b1 the primary oracle | MiniMax | MUGEN 1.1b1 as the tie-breaker for a named list of questions, with fixtures that need no injected input. Not the primary: its shipped Lua has no per-tick hook, and no input or seed control was found, which MiniMax says itself. Its field list is real (C: `M/data/player.lua` has `pos`, `vel`, `facing`, `var`, `numhelper` and the rest). Feasibility is in 1.8 |
| Drop `--runtime-mode bundled` | Opus, Carbon; Fable and Neon would drop or restrict it; Sol defers it. Muse, MiniMax and Hydrogen keep it | Defer it out of M1 to M4. If it comes back, it is documented as "this character is alone in its world". This removes a flag the plan listed |
| An explicit world node; no lazily created global | Fable, Deepseek, Sol, Muse, Opus, Hydrogen, Carbon | A world node the level author places is preferred and found by walking up from the character. With none, a fallback world is created under the current scene, with a defined lifetime. No fixed name under the root. Muse's "fail loudly with none" is not taken (1.6) |
| Replace the outgoing `Area2D` bridge with direct shape queries | Fable, Hydrogen, Neon, Opus | Hits on non-vibugen bodies are decided inside the world tick; an `Area2D` stays only as the character's own hurtbox for foreign hitboxes. The Godot mechanism is chosen in the M1 spike |
| A latched ground reference for platformer `Pos Y` | Opus, Hydrogen, Carbon, Neon; Deepseek a floor frame; MiniMax keep `Pos Y` real | The plan states the constraints, not the model: world Y for every query between characters, a reference held while airborne, an explicit ledge-fall transition, MUGEN's integrator producing the motion and Godot resolving it. The M1 spike picks the model |
| A victim proxy that runs the attacker's custom states on a plain Godot body | Neon, Carbon, Hydrogen; Sol prefers an opt-in capability contract that rejects what it can't do | The fallback contract must cover ordinary HitDef hits (MiniMax) and custom-state throws. Proxy against capability contract is chosen in M3's design, with kfm's throw and Bola's Demi as the test cases. Demi doing its damage inside the victim's state: R(2), Carbon and Sol |
| Adopt IKEMEN's native Z axis for the beat 'em up | Opus; Deepseek and Sol: an ordinary character has no Z data | Optional `pos z`, `vel z` and `depth` in the core, so a `kfm_zaxis` trace can be compared. Lane behaviour for ordinary characters is a lane profile with defaults in the manifest |
| Unknown controllers and parameters are errors by default | Deepseek | An unknown or unimplemented controller type is an error unless a permissive flag is given. Unknown parameters keep warn-and-continue, which is what IKEMEN does and what Bola needs. The manifest lists everything ignored |
| Settle duplicate keys by experiment | MiniMax, Deepseek, Muse | A written table per case. Duplicate states, sprites and actions: the first is kept (C: `I/smoke.err.txt:4-6, 83`). Duplicate parameter: 1.8 |
| Require 60 physics ticks per second | Deepseek, Muse | Input is latched once per simulation tick. The spike tests 30, 60 and 120; a rate that can't be made to match is declared unsupported for parity |
| Measure frame data by running the character | Hydrogen, Carbon, Neon, Deepseek | The manifest marks what is measured. What does the measuring depends on decision 3 of 1.9 |
| Emit a Godot 4.3 or 4.4 text-format subset | Carbon, Neon | Only the "one floor, test floor and latest" of 1.4. Which floor is not chosen here |

### 1.6 Recommended: not take

| Suggestion | From | Why not |
|---|---|---|
| `compile` registers the world as an Autoload in `project.godot` | MiniMax | It edits the user's project settings and makes a global of something that belongs to a level. The explicit world node of 1.5 gives the same discoverability. `init-godot` stays optional, as planned |
| A character with no world node fails at ready | Muse | It breaks "instantiate the `.tscn`" for the one-character case, which is goal 4's plainest promise. The fallback world covers it |
| Compile common states from IKEMEN's `common1.cns.zss`, as it is MIT | Carbon | It needs the ZSS frontend the plan defers, it is a rewrite with states Elecbyte's file lacks, and its licence is not established: the README says the engine is MIT and the bundled screenpack is Creative Commons, and Fable read `LICENSES.txt` as not naming `data/*.zss` |
| Go as the single language, or a Go fork of the oracle as a requirement now | Deepseek | The fork was argued from two things: Lua not exposing the trace fields, which did not hold (1.7), and no input injection or tick-level hook, which is open (1.8). The M0 spike decides, and a fork is its last fallback, not its starting point |
| Genre as a compile-time choice that emits different code | Muse | Five reviewers and the plan's own 7.5 go the other way. One compiled character keeps assets and states identical, and the differences Muse points at are carried by the environment interface and the per-profile table of 1.4 |
| Put the runtime under `res://addons/vibugen/` | Opus | No functional difference, and `addons/` suggests a plugin to enable, which goal 4 rules out |
| Render sprites through a SubViewport for arbitrary alpha pairs | Deepseek | Opus, Carbon and Neon describe a premultiplied-alpha material that covers the source and destination pair in one pass. Both are inferred; the golden-image test of 1.8 decides, and the cheaper one is tried first |
| A fixed cap of about 50 states per generated file | Carbon | The concern is taken (1.4 splits by Statedef); the number is not, until load time is measured in M1 |

### 1.7 Reviewer claims that did not hold

| Claim | From | What the source shows |
|---|---|---|
| IKEMEN's Lua cannot read position, velocity, facing, helper count or explod count, so the dumper needs a patched engine | Deepseek, MiniMax; both said it was inferred from the shipped scripts | True of the shipped scripts by their own searches (R(2), not rechecked). IKEMEN source at v1.0.0 registers `posX`, `posY`, `velX`, `velY`, `facing`, `numHelper` and `numExplod` in `src/script.go` |
| "`type = Sn` — not found anywhere in `chars/` or `data/`" | MiniMax | `bola-v1.1/PROG/normal.sts:1856` and `bola-v1.0/PROG/normal.sts:1774` |
| IKEMEN's Go file names in 2.2 are "likely inaccurate/outdated" | Neon | All seven exist under `src/` on the default branch (listed 2026-12-09) |
| The plan wrongly calls `cvsguile`, `cvsgouki` and `Axel` external, since they are in the engine's `chars/` | Hydrogen | Those are copies. The originals are in `../community-chars`, outside the repo, as the plan says |

### 1.8 Disagreements a test decides

No vote settles these. Each names what to run.

| Question | Positions | Decided by |
|---|---|---|
| Do `&&` and `||` short-circuit inside one CNS expression? It decides which `:=` run and how many random numbers are drawn | The plan: yes. Deepseek: no, both sides are evaluated. Opus, Fable, Sol: not documented. IKEMEN source compiles `&&` two ways, one evaluating both operands and one with a jump; this session did not trace which one CNS takes | M0 fixture: `0 && (var(1) := 2)`, then read `var(1)`, in MUGEN 1.1b1 and in IKEMEN |
| Can stock IKEMEN take scripted inputs for both players on exact ticks, with fixed random numbers, and give one record per tick for every entity? | The plan: yes, from Lua. Deepseek: only a Go fork can. Fable, Carbon, Neon: a ZSS `assertInput` driver in a common state. Sol: unproven, so make it the first experiment | M0 spike, two probes (Sol's): a recognisable input pattern through an active tick and a hitpause; a helper spawn with a change of state owner. Rerun for identical output; change one input for the expected first difference. If it fails: recorded replays, then a pinned instrumented build |
| Is MUGEN 1.1b1 usable as an oracle at all? | MiniMax: make it primary. No other review considered it | M0: an observer character that writes state out every tick through the clipboard controllers, AI against AI, seeds read from `mugen.log` |
| Generated GDScript or a data interpreter in GDScript: speed, and which is easier to diff and debug | The plan and six reviewers (Opus, Fable, Sol, MiniMax, Carbon, Neon): generated code. Deepseek, a variant: thin generated triggers over shared controller code. Hydrogen: an interpreter. Muse: an interpreter first. MUGEN's log sizes kfm at 3,012 expressions, 979 on trigger lines (C: `M/mugen.log:112`) | M1 benchmark: the same kfm states both ways, milliseconds per tick at 1, 2 and 6 instances with 20 helpers, desktop and web |
| Which value wins when a controller repeats a parameter? | The plan: "depends on version". The oracle's log warns but doesn't say | A fixture shaped like Bola's state 3000 (`movetime = 32`, then `0`; R(1), Sol), in both engines |
| Can one canvas shader cover MUGEN's blend modes, and do index textures survive Godot's import? | All inferred. Opus, Carbon, Neon: two materials, premultiplied alpha plus subtract. Deepseek: not expressible in one pass | M1 golden-image test on a non-black background, with overlapping effects |
| How do `move_and_slide` and `Area2D` overlaps behave when the simulation ticks 0 or 2 times per physics frame? | All inferred. Carbon, Neon: `move_and_slide` scales by the project's delta. Fable, Deepseek, Muse: stutter or missed input | The M1 platformer spike at 30, 60 and 120 |
| Does IKEMEN accept nested redirects, and does `freqmul` change pitch in MUGEN 1.1b1? | The plan assumes yes and no | One fixture each |
| With Elecbyte's `common1.cns` supplied, does the oracle run it and not the ZSS rewrite? | Deepseek inferred it; this session read the fallback in IKEMEN source | M0: load kfm both ways and compare a common state's trace |

### 1.9 Decisions for the user

Each changes a goal, a non-goal or the cost of the project, so none is taken here.

| # | Question | For | This session's recommendation |
|---|---|---|---|
| 1 | What is goal 2's "100% MUGEN parity" measured against? (a) MUGEN: the Elecbyte 1.1 docs first, MUGEN 1.1b1's observed behaviour where they are silent, and IKEMEN GO v1.0.0 under a pinned MUGEN-like config as the automated reference, with a written list of every place vibugen follows IKEMEN against MUGEN. (b) Rename the goal "IKEMEN GO v1.0.0 parity" | All nine say the plan must choose. (a): Muse, Sol, Hydrogen, MiniMax. (b) offered by Fable and Deepseek | (b), changed from (a) on 2026-12-09 after the user asked whether IKEMEN parity is easier; this is still a recommendation, not their answer. The target is IKEMEN GO v1.0.0 under a pinned configuration, running each character under its own declared `mugenversion`. The Elecbyte docs stay the reading aid, and a difference from the docs or from MUGEN 1.1b1 is listed when found, not hunted. Reasons: automation ran on IKEMEN under (a) too, so the options differ only in which side wins a conflict and in whether 1.1b1 is ever run; (b) makes "100%" a claim a trace diff can test; and every difference this session checked is configuration, bundled data, or behaviour IKEMEN switches on the character's declared version. It costs: characters that depend on MUGEN bugs IKEMEN fixed are out of the promise, and a runtime ported from IKEMEN's source carries its MIT notice. If taken, 1.5's 1.1b1 tie-breaker row and the 1.1b1 half of the 1.8 fixtures become optional |
| 2 | Does the 100% promise cover the fighting profile only? The platformer and beat 'em up change what `Pos Y`, `enemynear`, edge distances and round state mean for the same character code | Fable, Muse, Sol, Opus, Deepseek | Yes. Parity is claimed for fighting. The other profiles are documented adaptations, each with the table of changed triggers (1.4) and a per-character report. Goals 2 and 3 are reworded |
| 3 | Is MUGEN's behaviour written once outside Godot? (a) A headless reference interpreter over the IR in the Rust core, never shipped as a player: Fable, Sol, and Neon, Carbon and Hydrogen as one voice. (b) The deterministic core written in a runtime description and emitted for each engine: Opus, who argues (a) adds a second hand-written copy. (c) As planned, one hand-written runtime per engine checked against a shared test corpus: Muse, Deepseek, MiniMax | all nine raise the problem | (a), grown in steps: the expression evaluator and state pass in M1, then one family at a time in M2. It gives CI with no GPU, an exact check for the Godot runtime, something to compare the non-fighting profiles with, the measured manifest data, and a second consumer of the IR five milestones before M6. It costs writing the semantics twice for the first engine, and non-goal 1.3 is reworded to "no screenpack, no menus, no player app" |
| 4 | Elecbyte's `common1.cns`, FightFX, `common.snd` and kfm are non-commercial. Does vibugen ship its own clean-room common states (written as CNS in this repo and checked against the oracle) and its own FightFX, read Elecbyte's only from a path the user supplies, and keep kfm out of the repo and the examples? | Opus, Fable, Carbon | Yes. The user ships games, and output that carries a non-commercial file would limit every game built with it. It costs writing about 50 common states, and CI runs on synthetic fixtures while the kfm gates run locally |

### 1.10 The user's answers (2026-12-09)

In the user's words:

1. "Rename goal as Ikemen Go as the target, not Mugen. But at first only for the parts of Ikemen that are Mugen
   compatible not the newer Ikemen only stuff (we can add that as a long term Todo)"
2. "Your recommendation, parity for fighting genre only. Others are adaptations."
3. "Your recommendation"
4. "Our own following Ikemen"

What each changes: 1 renames goal 2 and makes IKEMEN GO v1.0.0, for its MUGEN-compatible part, the thing parity
is measured against; MUGEN 1.1b1 is no longer run. 2 limits the parity promise to the fighting profile. 4 is read
as: vibugen ships its own common states and FightFX, written to behave as IKEMEN's do and checked against it;
Elecbyte's files and kfm stay out of the repo and the examples.

With the answers the user asked: "Since Ikemen Go is the target maybe our own language would be better as Go for
easy reuse of code or is Go to Rust trivial anyway?" That reopened D1 and decision 3. This session answered that
decision 1 changes two of its recommendations: the language is decided by a spike on IKEMEN's compiler (Go if it
passes, Rust if not), and the Rust reference interpreter of decision 3 is deferred, with IKEMEN itself as the
reference. It then listed what it would fold, with those two changes in the list and the reading of answer 4
above, and asked whether to fold. The user: "Yes".

So answer 3 ("Your recommendation") was given for the reference interpreter and is superseded by that "Yes": what
is taken for decision 3 is the deferred interpreter, not option (a).

What this session checked for the language question, in IKEMEN source at tag `v1.0.0` (C, 2026-12-09):

| Fact | Where |
|---|---|
| Every file under `src/` is `package main`, and the module needs OpenGL, Vulkan and SDL. Nothing can be imported as a library; reuse means copying files and cutting | `src/*.go`, `go.mod` |
| The CNS compiler is 15,527 lines (`compiler.go` 8,390, `compiler_functions.go` 7,137) with 113 references to the global `sys` and 4 to rendering | counted |
| It emits bytecode directly (`out *BytecodeExp` on every expression function, 635 emit sites) and builds no syntax tree | `compiler.go:1272, 5692, 5818` |
| The behaviour is 29,929 lines (`char.go` 14,358, `bytecode.go` 15,571) with 1,962 references to `sys` and 240 to rendering | counted |
| The format readers are 6,115 lines (`image.go`, `anim.go`, `sound.go`) with 215 references to `sys` | counted |
| `data/common1.cns.zss` and the other eight ZSS files are in the repository whose `LICENCE.txt` is MIT, with no notice of their own. Whether the file was translated from Elecbyte's is not known | repo listing, file header |
| Go is not installed on this machine; Rust (cargo 1.99.1) is | `go version`, `cargo --version` |

### 1.11 Where it went in the document

Written from the plan as revised on 2026-12-09 (v0.2). Sections are the plan's.

| What | Now in |
|---|---|
| Answer 1: IKEMEN GO v1.0.0, MUGEN-compatible part, as the target | Goal 2 (1.1), the IKEMEN row and the dialect paragraph of 2.1, 6.3, 12 items 12 and 13, 13 D6. IKEMEN-only features: 1.2 and the end of 11 |
| Answer 2: parity for the fighting profile only | Goal 3 (1.1), the opening of 7.5, 13 D7 |
| Decision 3 as taken (interpreter deferred) | 3.1 "Where the work is", 1.2, 13 D8 |
| Answer 4: vibugen's own common states and FightFX | 1.3, 6.2 item 5, 6.3 "Common states on both sides", 7.2 "Common states", section 9 "What the examples ship with", 12 item 9, 13 D9 |
| The language by spike (1.10) | 4.1, Milestone 0, 13 D1 and the open-questions table |
| 1.3: `bottom`, 32-bit ints, `Cond`'s version, short-circuit | 6.2 item 4, each stated as Elecbyte's documentation with IKEMEN GO as the authority |
| 1.3: the kfm typos | 6.2 intro and item 3 (all Bola's) |
| 1.3: SFF v2 history; 89 and 127 | 2.1; 2.2 takeaway, 3.1, 6.3, Milestone 2 |
| 1.3: IKEMEN is not MUGEN; its config; its `common1`; the Lua names; no input or seed setter; the GPU | 2.1, 6.3, 12 items 11 to 13 |
| 1.3: `mugenversion` at run time | 2.1 dialect paragraph, the Tier 1 box of section 3, the IR row of 3.1 |
| 1.3: `stcommon` per character; special state numbers | 7.2 "Common states" |
| 1.3: tick-order exceptions | 7.1 |
| 1.3: Elecbyte's licence | 1.3, 12 item 9 |
| 1.3: un-prefixed HitDef defaults | 6.2 item 5, 3.1, 12 item 2 |
| 1.3: `RemapPal`, index 0, the PalFX formula | 6.1 |
| 1.3: the manifest example | 8.2 (damage 10, `air_only`, 1600 no longer a suggested attack) |
| 1.3: `localcoord` | 12 item 10 |
| 1.3: `vegetto.def`; the `rugen` row; IKEMEN's facts; Fury-Fist; Godot 4.7.2 | 6.3, 2.2, section 9, 4.2 |
| 1.3: the training-script comment on asserting commands | 6.3 "Inputs", 7.1 `execute_move` |
| 1.3: `freqmul` | 2.1 (claims removed), 12 item 8, Milestone 0 |
| 1.4: value model; grammar; `:=` inline | 6.2 item 4, 3.1 |
| 1.4: no dead-state elimination; folding rules | 3.1 codegen row |
| 1.4: the world owns the tick | 7.1, 7.4 |
| 1.4: static state functions, no `class_name` | 7.2 |
| 1.4: generated files and overrides | 7.2 "Who owns which file", 7.3 |
| 1.4: packed arrays; split by Statedef | 7.2 |
| 1.4: runtime version check | 7.4 item 5 |
| 1.4: one compiled output for every genre; the planner leaves Tier 2; the binding leaves the manifest | section 3 (line removed, paragraph added), 7.5, 8.2 |
| 1.4: environment interface and per-profile tables | 7.5, `docs/profile-tables.md` in section 5 |
| 1.4: D4, the single hit authority and the damage contract | 7.5 collision row, 7.1 `apply_external_damage`, 13 D4 |
| 1.4: one control surface, the command | 7.1, 12 item 7 |
| 1.4: the palette design | 6.1 |
| 1.4: helpers, explods and projectiles under the world | 7.3, 7.4 item 4 |
| 1.4: the oracle's pinned config, trace and golden traces | 6.3 |
| 1.4: the exit gates | section 11, all seven milestones |
| 1.4: SFF and SND writer; speed budget; platformer spike | Milestone 0; Milestone 1 |
| 1.4: `rugen` row; thin harnesses; one Godot floor | 2.2; section 9; 4.2 |
| 1.4: Unreal and Verse not binding | 10 (note and 10.3), 4.2 |
| 1.4: manifest values measured or guessed; MCP waits | 8.2; 8.4, 1.2 |
| 1.4: encoding; audio pool; `localcoord`; dry run, archive reading, same bytes | 6.2 item 1; 7.3 and 12 item 8; 12 item 10; 8.1 and 6.2 item 2 |
| 1.5: `bundled` deferred | 7.4 item 7, 1.2 |
| 1.5: explicit world node with a fallback | 7.4 items 2 and 3 |
| 1.5: shape queries for outgoing hits | 7.5 collision row; mechanism in the Milestone 1 spike |
| 1.5: `Pos Y` constraints | 7.5 row, 12 item 5, Milestone 1 spike |
| 1.5: victim proxy or capability contract | 7.5 last row, Milestone 3 |
| 1.5: unknown controller types are errors | 6.2 item 3 |
| 1.5: duplicate keys | 6.2 item 3, Milestone 0 |
| 1.5: physics rate | 7.1, 12 item 1 |
| 1.5: measured frame data | 8.2 |
| 1.8: the tests | Milestone 0 and 1 lists, the second table of 13 |

Rows of 1.4, 1.5 and 1.8 that the answers changed, so the plan differs from the row as written:

| Row | As folded |
|---|---|
| 1.4, D1: "Rust stays" | The language is decided by spike S0 (4.1) |
| 1.4, oracle config: "Elecbyte's `common1.cns` supplied" | vibugen's own `common1.cns` is supplied (6.3) |
| 1.4, nested redirects: "stated as unsupported in MUGEN 1.1 and gated by dialect" | vibugen does what IKEMEN GO does; a Milestone 0 fixture finds out what that is |
| 1.5: MUGEN 1.1b1 as a tie-breaker | Not taken. MUGEN 1.1b1 is not run |
| 1.5: optional `pos z`, `vel z` and depth in the core | Moved to the long-term list (1.2). The lane profile stays in 7.5 |
| 1.5: measured frame data "depends on decision 3" | Measured by running the compiled character in headless Godot |
| 1.8: fixtures "in MUGEN 1.1b1 and in IKEMEN"; "Is MUGEN 1.1b1 usable as an oracle" | IKEMEN GO only; the 1.1b1 question is dropped |
| 1.9 decision 3: non-goal 1.3 reworded | Not reworded; no player or interpreter is built |
| 1.6: not compiling common states from IKEMEN's `common1.cns.zss` (Carbon) | Still not taken, but two of its three reasons moved with 1.10: if S0 passes, the ZSS reader comes with IKEMEN's compiler, and the file sits in IKEMEN's MIT repository with no notice of its own. What remains: it uses IKEMEN-only features, and whether it was translated from Elecbyte's file is not known. Milestone 0 looks at it again (6.3, "IKEMEN-only code on the oracle's side") |
| 1.6: `init-godot` "stays optional, as planned" | It stays optional but no longer registers an Autoload; it can add a `VibugenWorld` to a scene (7.4 item 6) |

Settled by this session while folding, each a proposal the user can change:

- **What "the MUGEN-compatible part" means** (goal 2): characters in the Elecbyte formats that use the 89 controllers and 127 triggers of the MUGEN 1.1 documentation, each run under its own `mugenversion`. Goal 3's "Tag" became "Turns", since Tag is IKEMEN's.
- **Spike S0's four pass criteria and its two-day time box** (4.1). The third criterion, expressions as trees with file and line, is there because IKEMEN's compiler builds no syntax tree and 7.2 promises readable code with source comments.
- **A second comparison for the common states** (6.3): the same character inside IKEMEN GO with our file and with its stock ZSS. Trace equality with our file on both sides would not show that our common states follow IKEMEN's.
- **What the examples ship with** (section 9): an original character made for the project. The kfm gates run locally, CI runs on synthetic fixtures and that character, and traces of kfm are not stored in the repository.
- **Where measured manifest values come from** (8.2): `vibugen analyze --measure`, running the compiled character in headless Godot.
- **The order of oracle routes** (6.3): stock IKEMEN GO with an `assertInput` driver, then replays, then a patched build.
- **The repository layout** (section 5): `compiler/` as one workspace of a few packages, `oracle/`, `common/`, and the new documents `tick-spec.md`, `ikemen-vs-mugen.md` and `profile-tables.md`. The MCP package is gone.
- **Names**: `--permissive`, `force_state`, `<char>.godot.json`, `<char>/overrides/`, `VibugenWorld.tscn`. The fallback world is created under the current scene and freed with it.
- **Gates for Milestones 4, 5 and 6** (section 11): three games and three runs each for the agent test; golden images against IKEMEN GO screenshots for stages; no IR type change and the same stored traces for the second engine.
- **Pinning** (12 item 12): a newer IKEMEN GO release is adopted on purpose, by regenerating traces.
- **Section 13** is now a table of settled decisions, D1 to D9, and a table of questions a named test decides.
- **4.1's comparison table** lost its TypeScript and Python columns and its MCP row; both languages are rejected in a sentence.
- **An open problem no review raised** (6.3, Milestone 0, the second table of 13): traces can only be equal if what
  the oracle runs also runs in Godot, and three things on IKEMEN's side are outside goal 2's scope: the ZSS files
  kept in the pinned config, the `mugenVersion` branches of IKEMEN's common states, and the FightFX pack the oracle
  loads. The plan leaves all three to Milestone 0 and does not settle them.
- **The project's own character** is made in Milestone 1, first version, and grows through Milestones 2 and 3.
- **More names and flags**: `VibugenEntity` and `VibugenCharData` in the state-function signature (7.2); `--strict`
  now turns warnings into errors (6.2 item 3).

Checked by this session while folding (C, 2026-12-09), each now stated in the plan:

| Fact | Where |
|---|---|
| `mugenversion` is not a trigger of MUGEN 1.1 (IKEMEN's common states branch on `mugenVersion(major)` six times) | no hit in `M/docs/trigger.html`; `I/data/common1.cns.zss:721-946` |
| IKEMEN's `system.zss` uses maps (`map(_iksys_...)`), an IKEMEN-only feature | `I/data/system.zss` |
| IKEMEN's release ships its own `fightfx.air`, `fightfx.sff` and `common.snd` | `I/data/` |
| Bola's state 3000 sets `movetime = 32` and then `movetime = 0` (was R(1), Sol) | `M/chars/bola-v1.1/PROG/hiper.sts:27, 31` |
| kfm's constants and states are one file (was R(1), MiniMax) | `M/chars/kfm/kfm.def:18-19` |
| `cvsgouki.cns` is 18,293 lines (was R(1), Carbon) | line count |

Still read by reviewers only and stated so in the plan: that each SFF v2 sprite names its palette (R(4)).

---

## 2. Round two (2026-12-09)

**State: taken on 2026-12-09.** The user answered both decisions of 2.9 (2.10). The tables of 2.2 to 2.9 are kept as proposed; 2.11 says where each went in the plan, now v0.4.

Round two reviewed the plan at commit `5174aba` (v0.3): what changed since round one, which is the first revision
(1.11) and then the result of spike S0, which this record did not hold before. The reviewers had IKEMEN GO's source
at tag `v1.0.0` on disk for the first time, in `../engines/ikemen-go-src`, and were asked to look hardest at four
things: the IR lifted from IKEMEN GO's bytecode, what the Godot runtime has to carry over, how the oracle can be
driven, and the exit gates. The user asked for all nine reviewers. Seven reviews came in:

| Review | From | Note |
|---|---|---|
| `claude-opus-5.5-review.md` | Agent tool, Opus 5.5, high effort | 253 lines, 358k tokens. Every cite this session opened was right, bar one (2.7). Found three losses in the spike's lifter and dump. |
| `claude-fable-5.2-review.md` | Agent tool, Fable 5.2, high effort | 196 lines, 376k tokens. Every cite this session opened was right. Found the `rdreset` loss no one else saw. |
| `gpt-6.2-sol-review.md` | Hermes, OpenRouter, reasoning medium, $1.45 | 76 dense lines. Quotes nothing from the plan, so the quote check had nothing to test. |
| `gemini-4-hydrogen-review.md` | Hermes, Google's API, reasoning high, $3.65 | 80 lines. Run through Hermes on Google's API this round, not through Antigravity. One claim did not hold (2.7). |
| `deepseek-flash-review.md` | Hermes, OpenRouter, reasoning max, $0.67 | 113 lines, 193 calls. One claim did not hold (2.7). |
| `minimax-m4-review.md` | Hermes, OpenRouter, reasoning xhigh, $4.82 | 384 lines, 180 calls, 44.7M tokens in: the dearest review of either round. It finished 95 minutes in, after this section was first written, and read the section as part of reading the record; it says so itself. So it is not a separate voice on anything the section already said, and its new points are taken one by one. One of them did not hold (2.7); two differ from the other reviewers and go to 2.8. |
| `muse-wonder-review.md` | Muse Code, reasoning high | 91 lines. Two of its claims about the oracle did not hold (2.7) and a third is disputed (2.8); its points on gates and on the IR stand. Its links held local paths, which this session replaced before anything was committed. |

Two reviews are missing. Gemini Carbon and Gemini Neon were stopped by a billing error from the provider after
20 and 29 calls, with three Gemini runs in flight at once; neither wrote anything, and the user chose to skip them. `gemini-4-carbon-review.md` and
`gemini-4-neon-review.md` still hold round one's text. "All six" in the tables below means the six reviews written
before this section existed; MiniMax agrees with every row of 2.1.

Nothing was built or run by any reviewer. The sibling folders were unchanged after the round. With the Go source in reach each
reviewer held more per step than in round one (Sol 2.7 times as much, Deepseek 1.6 times), and the paid reviews cost
more: Sol three times its round-one cost, Deepseek 2.2 times.

**Status** as in section 1: **C** checked in source by this session on 2026-12-09; **R(n)** read in source by n
reviewers, not rechecked; **V** to verify, by the step named. Paths: `S/` is `../engines/ikemen-go-src/src/`, `I/`
is `../engines/ikemen-go/`, `M/` is `../engines/mugen-1.1b1/mugen-1.1b1/`, `s0/` is `spikes/s0/`.

### 2.1 What the reviewers agree on

| Theme | Raised by |
|---|---|
| The value model of 6.2 is Elecbyte's, not IKEMEN GO's. Undefined reads as 0 in arithmetic, comparisons and logic, so the plan's own example `enemy(1), life = 0` is true in IKEMEN GO with no second enemy; floats round to 32 bits after every operation; a value's type is a run-time tag | all six |
| The spike's lifter and dump lose meaning that the bytecode holds, and "every expression reduces to one value" cannot see it | all six; each loss in 2.2 |
| IKEMEN GO's opcode set and packed parameters are a sound parse and a poor IR to keep across versions and engines | all six |
| The Godot runtime is several times the "3,000–5,000 lines" of 7.4, and Milestone 1's `kfm` gate needs most of it, with a camera, stage values and round flow the plan has in Milestone 5 or nowhere | all six |
| The oracle is more drivable than 6.3 says: a replay file that vibugen writes gives scripted inputs and a fixed seed on stock IKEMEN GO. `assertInput` is the weakest route, not the first | Opus, Fable, Sol, Hydrogen, Deepseek; Muse disagrees on the replay (2.8) |
| The tick of 7.1 is not IKEMEN GO's: the order across entities is re-sorted every tick, each entity runs its states and its position update in its own turn, and states -4 and +1 exist | Opus, Fable, Sol, Deepseek, Muse |
| The pinned configuration is wider than three switches and nine ZSS files | Opus, Fable, Sol, Hydrogen, Deepseek |
| Every exit gate of section 11 can still pass with its goal unmet | all six |

### 2.2 Facts the plan had wrong, or didn't know

| The plan said | What was found | From | Status |
|---|---|---|---|
| 6.2: `enemy(1), life = 0` "is **false** when there is no second enemy"; bottom spreads | In IKEMEN GO it is true. The spreading code is commented out in the arithmetic, comparison and logic operators, and undefined reads as 0. `!`, range checks, `abs` and the trig functions keep undefined; `max`, `min`, `clamp`, `round`, `atan2` and `lerp` make it. A condition reads it as false. Round one's rows 1.3 (first) and 1.4 (value model) were right for MUGEN and are wrong for the target chosen after them | all six | C for `eq`, `add` and `ToI` (`S/bytecode.go:1107-1112, 1465-1471, 1584-1594`). R(5) for the per-operator list. V by a Milestone 0 fixture |
| 6.2: "rounds to 32 bits on every store" | Each operator converts its operands with `ToF() float32` and stores with `SetF(float32)`: the rounding is per operation. `a + b + c` rounds twice | Opus, Fable, Sol, Hydrogen, Muse | C for `add`. R(4) for the rest |
| 3.1: a "strongly-typed expression tree" | A value is a tag and a `float64`; `ifelse` returns whichever branch's tag; the next operator picks int or float from the tags. Static types need an inference pass and a result-type table per opcode, which `gen` does not make | Opus, Fable, Sol, Deepseek | R(4) |
| 4.1: "All 67,584 expressions were lifted", every controller dumped | `type = null` controllers are left out of a block's controller list by the compiler, the dump walks that list, so their triggers, where the `:=` side effects are, are never lifted. Bola has 30 in its source and 0 in its dump | Opus | C (`S/compiler.go:7099-7102`; the eight dumps hold no null controller) |
| 4.1: the lifted trees hold what the bytecode did | The lifter skips `jsf8`, the guard that leaves an `AnimElem` comparison undefined when the element does not exist. With IKEMEN GO's own `eq`, the tree makes `AnimElem = N` true on every tick of an animation with fewer than N elements. It also drops `rdreset`: `enemy, abs(vel x)` and `enemy, ifelse(...)` read the caller's values in IKEMEN GO, and the tree says the enemy's | `jsf8`: Opus, Fable, Sol, Hydrogen, Deepseek. `rdreset`: Fable | C for each step (`S/bytecode.go:1899-1908, 2027-2028, 2393`; `S/compiler.go:1193-1204, 4017`; `s0/driver/s0_lift.go`). The wrong result is derived from the steps, not run |
| 4.1: parameters dumped by name | A controller's parameters are evaluated in the order the compiler stores them, and `:=` and `Random` make the order visible. The dump keeps them in a map. Each controller's persistent index, which the engine keys counters and a hitpause rule on, is not dumped; nor are a command's buffer and step times; a 64-bit immediate is written as the text "i64" | Opus, Sol, Deepseek, Hydrogen | C for the map and the "i64" (`s0/driver`). R(2) for the persistent index |
| 6.2: "A `[Statedef]` header is the exception: there `&&` and `||` do short-circuit" | Only until the compiler has seen its first controller: the switch is set at the first `[State]` and never reset while CNS is compiled. The spike's test put its case in the first Statedef | Opus; Sol in passing | C (`S/compiler.go:5693, 6867, 7981`: the only two assignments) |
| 6.2: `Cond` "returns the second option" on an undefined condition | It returns the third argument, the false branch | Opus, Fable, Hydrogen, Sol | R(4) |
| 7.2: "A parameter's default is not in the compiled form at all" | Some are: a Statedef gets its three persist defaults, and transparency gets alpha defaults, at compile time. The IR cannot tell an omitted parameter from a written one | Deepseek, Sol | C for the Statedef ones (every dumped Statedef has them) |
| 7.1: "runs every phase over all entities in a fixed order"; physics after the state passes | The order is re-sorted every tick (attackers first, then by kind and id). Commands and preparation run for everyone; then each entity runs -4, -3, -2, -1, its state, +1 **and its position update** before the next one starts, so a later entity sees an earlier one's new position. Helpers created during the tick run in it. A helper of type player runs -3 and -2. Round one's row 1.4 on the tick was taken wrongly | Opus, Fable, Sol, Deepseek, Muse | C for the loop and the state order (`S/char.go:11926-11949, 13376-13400`). R(4) for the sort key and the position update |
| 7.4: "the ~3,000–5,000-line MUGEN runtime" | 4.1 of the same plan counts 30,000 lines of behaviour. The reviewers size the GDScript port at 12,000 to 28,000 lines (inferred). `kfm` with the common states uses 46 of the 89 controller types | all six | C for the contradiction. R(2) for the 46 |
| 4.1: the behaviour is `char.go` and `bytecode.go` | Fighting parity also needs the command buffer and matcher (`input.go`), the camera (`Pos X` is camera-relative and every character is clamped to camera-derived limits each tick), stage bounds and start positions, the round state machine with the fight screen's timings, the engine constants of `common.const`, and transitions hard-coded in the engine that are neither controller nor trigger (guard into 120, landing into 52, 5110 to 5120) | Opus, Fable, Sol, Hydrogen, Deepseek, Muse | R(6) |
| 6.3: three routes, `assertInput` first; the seed unsolved | A replay file is a small, documented-in-source format that carries the seed and one input record per controller per frame; playback calls `Srand(seed)`; Lua can start it. So stock IKEMEN GO takes scripted inputs and a fixed seed with no patch. `assertInput` lands one tick late, cannot assert during Pause or SuperPause, and fixes no seed | Opus, Fable, Sol, Hydrogen, Deepseek | C for the seed and the input read (`S/netplay.go:1143-1158`; `S/input.go:2686-2688`; `S/script.go:2537`). R(5) for the latency. V by Milestone 0 for header acceptance and which tick the first record lands on |
| 6.3, 12 item 13: whether Lua can trace every entity once per tick | The `[Common] Lua` line runs once per logic tick, after that tick's states and collision. Lua can move its cursor to any player or helper, and can read projectiles and explods by id and index. It cannot list projectile or explod ids it does not know, cannot see events (a sound played, a hit landed), and cannot run headless | Opus, Fable, Sol, Deepseek; the limits by Deepseek, Fable, Sol | C for the hook and the function names (`S/system.go:2981-3008, 2622-2624`; `S/script.go:8638, 10199`). The gate that lets the hook run is also true during a debug pause and in motif menus, and where the hook falls against collision is read three ways (Fable, Sol, Hydrogen): V by Milestone 0. R(3) for the limits |
| 6.3: random numbers are a trigger | The engine also draws from the same generator outside triggers (which side wins a simultaneous throw, lie-down recovery, an AI player's input every tick). The Godot side must make the same draws in the same order, and both players must be scripted | Opus, Fable, Sol | R(3) |
| 6.3: the pin is `ButtonAssist`, `SOCDResolution`, `RedLife` and the ZSS list | `[Common]` also loads `common.air`, `common.cmd` (commands added to every character), `common.const` (power gain, input buffering in hitpause) and a second effects pack. The motif's `fight.def` names the FightFX files and sets the round timings. A stage is part of it, and so are the engine's caps on helpers, explods and projectiles | Opus, Fable, Sol, Hydrogen, Deepseek | C for the `[Common]` lines (`I/save/config.ini:9-24`). R(3) for `fight.def` |
| 6.3: IKEMEN GO's common states use a trigger outside the 127 (`mugenVersion`) | It reads the version of the entity that is running. vibugen knows a character's version at compile time, so a variant of its common states per dialect needs no trigger outside the 127; a content hash then has to include the dialect | Opus, Fable, Sol, Deepseek; Hydrogen would let vibugen's own states use the trigger | R(3) |
| 1.10: whether `common1.cns.zss` was translated from Elecbyte's file "is not known" | 51 of the 80 distinct comment lines of Elecbyte's `common1.cns` appear word for word in IKEMEN GO's file, by Fable's count. By this session's count, with another rule for what a comment line is, 42 of the 66 distinct comment lines of IKEMEN GO's file are word for word in Elecbyte's. That it is a translation is an inference from either count | Fable; recounted by this session | C for the overlap |
| 6.1: "`AfterImage` has its own colour maths and does not reuse `PalFX`'s" | The controller is declared from `palFX` and writes the same effect fields, so it uses the same evaluator. This was a round-one take | Deepseek | C for the declaration (`S/bytecode.go:7277`). R(1) for the evaluator |
| 6.1: `RemapPal` "up to 8", index 0, the PalFX order | IKEMEN GO has no cap of eight. Its shader tests no index: transparency is the palette entry's alpha, which the readers set to 0 for entry 0 in most formats. PalFX is invert, colour, add, then multiply, and for true-colour sprites the add is scaled by alpha. Each SFF v2 sprite header carries its palette index | Sol; Opus, Fable, Hydrogen, Deepseek | R(1) for the cap. R(3) or more for the rest |
| 3.1: the IR holds a "command DFA" | IKEMEN GO matches commands with its own step matcher and buffering rules, with fix-ups applied at compile time. A DFA would be a second implementation of what decides whether a move comes out | Fable | R(1) |
| 6.2 item 3: structured warnings; `--permissive` | The compiler reports unknown and repeated parameters only as text, at 21 sites. An unknown controller type ends the compile in IKEMEN GO, so there is no reference behaviour for a permissive mode | Fable | R(1) |
| 4.1: the report of controllers and triggers outside the 89 and 127 | It cannot be read from the lifted form: `AnimElem` arrives as `animelemtime` and `ProjHit` as `projhittime`, IKEMEN GO adds parameters to MUGEN's own controllers, and nothing in the compiled form is tagged with a scope. It needs a hand-built scope table, taken at the token | Fable, Muse | R(2) |
| 4.1, 7.3: IKEMEN GO's MIT notice "ships with the tool" | The Godot runtime is ported from the same source, so the notice belongs in `res://vibugen_runtime/` too, and every game built with it carries it | Fable, Hydrogen | inferred, a licence reading |
| 11 M6: "the same stored traces for the `kfm` scenarios" | 6.3 says traces of `kfm` are not stored in the repository | Deepseek, Opus | C (the plan) |
| 7.4: a character with no world "creates one under the current scene" and finds its world "by walking up" | A world made under the scene is a sibling, not an ancestor, and two orphans would each make one | Sol, Deepseek | inferred (Godot) |
| 6.2: "An invalid redirect gives bottom" | It also skips the redirect's body: the interpreter pushes undefined and jumps over the block, so a `:=` or `Random` inside it does not run. The lifted tree keeps the body with nothing that says so | MiniMax | C (`S/bytecode.go:1929-1938`) |
| 3.1: "variable slots (`var`/`fvar`/`sysvar`/`sysfvar`)" | They are unbounded maps: any non-negative index is legal and an unset one reads 0. A runtime with 60 slots diverges for a character that uses a higher index. It also means Lua cannot list them, so 6.3's "hash of all variables" needs the observation patch; and Lua reads a character's own palette effect but not the global ones | MiniMax; Fable for the maps | R(2) for the maps. R(1) for the rest |
| 4.1: the driver differs from the engine in three ways | A fourth: the list of effect-pack prefixes is empty in the driver, so only the one-letter prefixes `f`, `s` and `m` are recognised; and the error-tolerance switch the compiler branches on 49 times is inherited from a default the cut happens to keep | MiniMax | R(1) |
| 4.1: "four small patches" | `patch.py` makes three; its own header says three and the spike's README says four | MiniMax | C |
| 11 M2: "the 89 state controllers and 127 triggers" | That is the documented set. The compiler's own table has 91 entries in its MUGEN group and 159 in all, and 258 trigger names. A character that uses an IKEMEN-only one compiles and runs in the oracle | MiniMax | R(1) |
| The M0 facts the plan left to fixtures | Settled by reading: the first of a repeated parameter is kept and the second never reaches the bytecode; `root,target,life` is the life of the root's target, and arguments inside a redirect are evaluated in the caller; `freqmul` is clamped to 0.01 to 5 and applied by resampling; a supplied `common1.cns` is found beside the character, in the working folder, in the motif folder, then in `data/`, before any `.zss` | Opus, Fable, Sol, Hydrogen, Deepseek | C for the repeated parameter (`S/compiler.go:5998-6005`). R(3) or more for the rest. Each keeps its fixture |

### 2.3 Recommended: take

| Change | From |
|---|---|
| 6.2 item 4: the value model is rewritten from IKEMEN GO's operators: a table with a row per operator (reads undefined as 0, keeps it, or makes it), 32-bit rounding per operation, int wrap, run-time tags with a result type per opcode. The `enemy(1)` example is corrected and goes into `ikemen-vs-mugen.md`. The first Milestone 0 fixtures are three that tell the behaviours apart | all six |
| 4.1: the spike's result is restated. Criteria 1 and 4 held. Criteria 2 and 3 held for what was dumped, with five known losses: null controllers, `jsf8`, `rdreset`, parameter order, the persistent index. **D1 stands, and no reviewer reopened it.** All five losses are in vibugen's driver and lifter, not in what IKEMEN GO's compiler emits: the null controller's block is still appended (`S/compiler.go:7102`), both opcodes are in the bytecode, the parameters are stored in order, and the index is a field of the block (C) | Opus, Fable, Sol, Hydrogen, Deepseek; the last sentence by this session |
| 3.1, 4.1, 5: the IR gets its own grammar in `ir-spec.md`, with vibugen's own node kinds and trigger names. The lifter maps IKEMEN GO's opcodes onto it through a generated, reviewed table and keeps the opcode only as provenance. Three node kinds are explicit: a redirect applied to one trigger, evaluate-in-caller, and an undefined guard. Parameters are an ordered list with a present-in-source bit. Nothing after `compiler/cns` sees an opcode, a packed flag or a pool index | all six |
| 4.1, 7.2: a per-controller schema table generated from IKEMEN GO's `Run` methods the way parameter names already are: defaults, evaluation order, which parameters are read conditionally, how packed flags decode. Both the Godot runtime and a later engine read it | Opus; Deepseek and Hydrogen for the flags |
| 7.2: the patch that records a controller's file and line also records the line and text of each trigger and parameter, so generated code can show the author's own lines | Opus, Fable, Sol, Deepseek, Muse |
| 3.1: "command DFA" becomes IKEMEN GO's compiled command steps, and the runtime ports its matcher | Fable |
| 7.1 and `tick-spec.md`: rewritten from source: the per-tick sort, the phases that run for everyone, the per-entity turn with its position update, -4 and +1, same-tick re-entry, helpers created mid-tick, player-type helpers. An ordering fixture joins Milestone 0's five | Opus, Fable, Sol, Deepseek, Muse |
| 7.4: the runtime's size is stated from the source, by subsystem, and the stale figure goes. A port map (runtime function, IKEMEN GO function, line span at v1.0.0) is kept from the first file, so a newer IKEMEN GO can be adopted by diff and not by rereading | all six; the port map by Fable |
| 11: Milestone 1 is split into gated steps, each with its own traces: expressions, the state runner and the command matcher on a synthetic character; movement, camera and bounds; hit resolution and guard; targets, throws, pauses and effects. It gains the camera, the stage values the oracle's stage sets, and round flow, as numbers and logic only. The codegen-against-interpreter benchmark runs in the first step, before the combat controllers are written twice | Fable, Hydrogen, Muse, Opus, Sol, Deepseek |
| 6.3: the routes are reordered: a replay file vibugen writes, played on stock IKEMEN GO from an entry script of its own, with a Lua trace; then a pinned observation patch for what Lua cannot give. `assertInput` is dropped as a driver. Both players are scripted | Opus, Fable, Sol, Hydrogen, Deepseek |
| 6.3: the trace says where in the tick it is taken, compares floats as 32-bit patterns, records the oracle's OS and architecture, and carries the generator's state. The runtime ports IKEMEN GO's generator and makes the engine's own draws at the same points | Opus, Fable, Sol, Deepseek |
| 6.3: the pin is a folder, hashed into every trace: `config.ini`, the `common.*` files, the motif's `fight.def`, one simple stage, the entry script, the engine caps, with game speed held at 1. A sibling to `ikemen-vs-mugen.md` lists what the pin turns off against a stock install | Opus, Fable, Sol, Hydrogen, Deepseek |
| 7.2, 6.3: vibugen's common states come in a variant per dialect, picked by the running entity's `mugenversion`; the content hash includes it. The rule table of `ir-spec.md` says, for each rule, whose version it reads | Opus, Fable, Sol, Deepseek |
| 6.3, 11: the ours-against-stock comparison of the common states uses the trace machinery and names the states that must match to the tick (get-hit, guard, jump and land). An accepted difference there is a named exception to goal 2 | Muse, Deepseek, Hydrogen |
| 11: the gates are tightened. M0: the lifter round trip at zero differences with null controllers counted; the seed in the trace; inputs through hitpause, SuperPause and KO slowdown; a helper and a projectile in the trace; a changed input differing at a named tick. M1: a budget stated before measuring and met; a reference image that is not Godot's own; a coverage line; stored traces in CI for the project's own character and Bola; the common-state comparison in the gate. M2: every controller and trigger exercised in a compared trace; zero differences on synthetic fixtures; exceptions counted; the engine behaviours that are neither controller nor trigger listed with fixtures; long seeded random-input runs; Simul and Turns scenarios. M3: expected values named; the fighting traces still equal; Bola's Demi. M4: a threshold; the host game's own health observed; not through `force_state`. M5: a camera and time path. M6: a threshold on IR changes; traces the repository holds; the second runtime's size and porting time reported. Every later milestone reruns the stored fighting traces | all six |
| 11: `tick-spec.md`, `ir-spec.md` and the scope table are Milestone 0 deliverables with an owner | Deepseek, Muse |
| 4.1, 6.2 item 3: a controller or trigger outside the scope is not only reported. The frontend emits an explicit unsupported node that raises at run time, or fails the compile, so the difference is loud and local | MiniMax |
| 3.1, 7.2: variables are maps with no upper index, as in IKEMEN GO. 4.1: the driver sets the effect-pack prefixes and the error-tolerance switch explicitly. 6.3: the trace is keyed on the tick count, not the frame count, and the observation patch also covers the variable maps and the global palette effects. `ir-spec.md` says a failed redirect skips its body | MiniMax |
| 1.1 goal 6, section 3: what a second engine reuses is said plainly: parsing and assets, the tick specification, the schema table, the traces and the port map, not the behaviour | Fable, Deepseek, Muse |
| 7.2, 6.2: bit-exact 32-bit floats are needed in the hand-written runtime as well as in generated code. One rounding helper, a lint against a bare float operator in the core, and the cost measured in the Milestone 1 benchmark | Opus, Fable |
| 4.1, 7.3: IKEMEN GO's MIT notice is shown in `res://vibugen_runtime/` and stated as shipping with every game | Fable, Hydrogen |
| 7.4: the fallback world holds a direct reference to its character, and the rule for a second orphan is written | Sol, Deepseek |
| 7.3: the `Hurtbox` follows the current frame's `Clsn2`. 8.1: `--role` is defined or removed. 7.2: `constants.tres` covers `[Constants]` and `common.const`. 6.1: one PalFX evaluator, with the alpha split between indexed and true-colour sprites | Deepseek |
| 8.2: every measured manifest value carries the runtime version that produced it | Muse |
| 7.5: `profile-tables.md` lists branches in the core, not only triggers and controllers, since `Pos Y`, the scope of `SuperPause` and throws on plain bodies change the simulation itself | Muse |
| 4.1: `compiler/cns` is committed as ordinary Go once cut, with the cut recipe kept beside it; the compiler writes global state, so one compile per process | Hydrogen; Fable |

### 2.4 Recommended: take in part

| Suggestion | From | What to take |
|---|---|---|
| A byte-for-byte round trip of the lifter | Opus, Fable, Hydrogen, Muse; Sol and Deepseek: bytes test the decoder, not the meaning | Both halves. The decoder round-trips bytes in Milestone 0's gate. The trees are checked by evaluation against IKEMEN GO on adversarial cases once a runner exists |
| A port of IKEMEN GO's own bytecode interpreter as the other arm of the D2 benchmark | Opus | Yes, as that arm: it is faithful by construction and gives the trees something to be checked against. D2 is not reopened |
| Make the patched build the Milestone 0 plan | Hydrogen, Muse; Sol: a pinned observation patch beside stock replay | Stock replay first for inputs and seed. The patch is for observation only: events, projectile and explod lists, the generator's state |
| A headless IKEMEN GO cut from the engine with the S0 tool | Fable | As a time-boxed spike beside the stock route (2.9, decision 2). It is the only way the oracle could run in CI |
| Machine translation of the cut Go behaviour into GDScript | Opus | As a time-boxed spike before Milestone 1 (2.9, decision 2) |
| Emit typed nodes straight from the copied compiler's functions | Hydrogen | Not now: it edits 635 emit sites. The normalising pass and the trigger-line patch of 2.3 get most of it |
| External AI mode must switch the character's own AI off | Hydrogen | A way to hold the detected legacy AI variable and `AILevel` at 0 while State -1 stays live. The detection is a guess, so the manifest says when it could not |
| Let vibugen's own common states use `mugenVersion` | Hydrogen | The per-dialect variants of 2.3 need no such trigger. Kept as the fallback if a state is entered by a character of another dialect |

### 2.5 Recommended: not take

| Suggestion | From | Why not |
|---|---|---|
| Narrow goal 3 to 1v1 until gates exist | Fable, as one of two options | The other option is taken: Simul and Turns scenarios in Milestone 2 |
| Use Lua's `getRandom()` as a per-tick checkpoint of the generator | Opus | It draws, so both sides would have to mirror a draw every tick. Sol and Deepseek say an observer must not draw. The observation patch reads the state without drawing (2.8) |

### 2.6 Round-one rows this round overturns

| Row | Now |
|---|---|
| 1.3, first row; 1.4, value model: bottom spreads and `enemy(1), life = 0` is false | True of MUGEN. Not of IKEMEN GO, the target chosen afterwards (2.2) |
| 1.4: "runs each phase over all entities in a fixed order" | The order is re-sorted every tick and the state pass is per entity (2.2) |
| 1.4: "Ints wrap and floats round to 32 bits on every store" | Per operation (2.2) |
| 1.4: AfterImage's own colour maths | In doubt: Deepseek reads it as PalFX's evaluator (2.2), on one reading |
| 1.6: a Go fork of the oracle, not taken | One premise is now closed against stock: no headless mode and no events. Fable's cut build is that proposal at a lower cost (2.4) |
| 1.6: compiling IKEMEN GO's `common1.cns.zss`, not taken | Still not taken, and Fable's comment-line count is a new reason (2.9, decision 1) |

### 2.7 Reviewer claims that did not hold

| Claim | From | What the source shows |
|---|---|---|
| "nothing on the Go side calls a Lua `loop` once per simulation tick" | Muse | The `[Common] Lua` line is executed in `uiAction`, which returns at once unless `uiTick()` holds (`S/system.go:2981-3008`) |
| Lua has no projectile or explod objects, only counts | Muse, Hydrogen | `projVar` and `explodVar` are registered (`S/script.go:10199, 8638`). Deepseek's narrower point stands: they read by id and index, and unknown ids cannot be listed |
| A supplied `common1.cns` is loaded "only if the configuration names it", so vibugen's file has to go into `States` | MiniMax | A character's own `stcommon = common1.cns` is compiled through the same search: beside the character, the working folder, the motif folder, `data/` (`S/compiler.go:8361-8365`), as Opus, Fable, Sol and Deepseek read it |
| "there is no palfx getter among the registered Lua names" | Opus | `palFxVar` is registered (`S/script.go:9968`) |
| `[Statedef]` headers short-circuit, so 6.2 is right | Deepseek | Only before the first controller of the compile (`S/compiler.go:5693, 6867`), as Opus says. Hydrogen states the condition and not the consequence |

### 2.8 Disagreements a test decides

| Question | Positions | Decided by |
|---|---|---|
| With the guard dropped, which `AnimElem` comparisons come out wrong? | Opus, Fable, Hydrogen: `AnimElem = N` becomes true when the element does not exist, since undefined reads as 0 and `0 = 0`. MiniMax: `=`, `>` and `>=` agree in a trigger, and `!=`, `<` and `<=` invert. Both are derived, not run | A fixture: an animation with fewer elements than N, each of the six comparisons |
| Is dropping `rdreset` a loss of meaning? | Fable: yes. A redirect applies to the next opcode only, and `rdreset` uses it up, so what follows is read in the caller; the tree says the other character. MiniMax: no, it is a no-op, and only a marker is lost. The three steps of Fable's reading are C (`S/bytecode.go:1929-1938, 2027-2028, 2393`) | A fixture: `enemy, abs(vel x)` with different velocities on the two characters |
| Can `system.zss` be left out of the pin? | Fable: its get-hit x acceleration reads a parameter MUGEN's HitDef does not have, so it adds nothing for characters in scope; what goes is dust, z velocity and Turns recovery. Sol, Deepseek, Hydrogen: it changes behaviour a legacy character can see, so its policies must be ported | Milestone 0: the `kfm` scenarios with it and with an empty `States` list, traces compared |
| Can a replay file that was written, not recorded, drive stock IKEMEN GO? Which tick does its first record land on, is its header accepted, and what happens in KO slowdown? | Opus, Fable, Sol, Hydrogen, Deepseek: the format is in source and playback sets the seed from the file, so yes. Muse: a replay presupposes a recording, so the seed needs a patch. Opus, Fable, Sol: alignment and header acceptance are not visible in the code read | Milestone 0 probes, with game speed pinned at 1 |
| Is world X recoverable exactly from Lua's camera-relative `posX`? | Opus: yes in practice. Fable: no, compare both fields | A fixture near the stage edge |
| How is the generator's state observed without drawing? | Opus: mirror a draw. Sol, Deepseek: never draw | The observation patch, or a state derived from the seed and a count of draws |
| What does bit-exact float32 cost in GDScript, in generated code and in the integrator? | Opus, Fable: unknown; Hydrogen: it can turn generated code into helper calls | The Milestone 1 benchmark |
| Can the cut Go behaviour be machine-translated to GDScript, and can the engine be cut to a headless build? | Opus; Fable. Neither attempted | The two spikes of 2.9, decision 2 |
| Does IKEMEN GO really have no cap of eight on `RemapPal`? | Sol | Read `S/char.go:9377-9496` when the palette code is written |

### 2.9 Decisions for the user

| # | Question | For | This session's recommendation |
|---|---|---|---|
| 1 | What does "our own" common states mean in practice? Fable found that 51 of the 80 distinct comment lines of Elecbyte's non-commercial `common1.cns` appear word for word in IKEMEN GO's `common1.cns.zss`, which points to a translation. (a) Clean-room: vibugen's states are written from Elecbyte's documentation and from trace comparison against IKEMEN GO. Either file may be read to learn what a state does, as this record already did for the `mugenVersion` branches; no text or structure is copied from either. (b) Translate IKEMEN GO's ZSS into CNS, which is quicker and carries the same origin question | Fable | (a). The user ships games, and (b) would rest D9 on a file whose origin is in doubt. It costs more: the get-hit states have to be found by experiment |
| 2 | Add two time-boxed spikes before Milestone 1? One tries machine translation of the cut Go behaviour code into GDScript (Opus), since hand-porting about 20,000 lines twice, once per engine, is the largest cost in the plan. The other tries a headless IKEMEN GO cut from the engine with the S0 tool (Fable), the only way the oracle could run in CI and give events | Opus; Fable | Yes, two working days each, in that order. Neither changes a decision already made; a pass on the first would change how the runtime is produced, and that would come back as its own decision |

### 2.10 The user's answers (2026-12-09)

Decision 1, in the user's words: "I don't understand clean-room by trying to follow Elecbyte docs when our goal is
to follow Ikemen, not Mugen. What I was thinking was similar to clean room, but trying to mimic functionality of
Ikemen, we can use Ikemen source files as our Oracle, but I'd imagine we'd have slightly different use cases (since
for example we are not using all of Ikemen and might even choose a different language) so I thought instead of
copy/pasting from Ikemen source we would create our new file and try to make that behave like Ikemen."

What it changes: option (a) is taken with its basis corrected. vibugen's common states are new files written to
behave as IKEMEN GO does, and IKEMEN GO's behaviour is the test. Elecbyte's documentation is only a description of
what each state number is for; where it and IKEMEN GO differ, IKEMEN GO wins, as decision 1 of round one already
says. IKEMEN GO's files may be read to understand a state. The one thing ruled out is converting
`common1.cns.zss` into ours line by line, because that file's text appears to come from Elecbyte's (2.2). This
caution covers that file and the FightFX assets only: IKEMEN GO's Go source is its authors' own work under MIT and
is copied and ported freely, with its notice.

Decision 2, in the user's words: "2 extra spikes are fine. But not by yourself. You should be an orchestrator.
I'll start an Opus coding session that will actually implement the plan. You will advise that session."

What it changes: both spikes go into Milestone 0, each with a time box of two working days, and they are carried
out by a separate coding session, as is the rest of the plan. This session reviews and advises.

### 2.11 Where it went in the document

Written from the plan as revised on 2026-12-09 (v0.4). Sections are the plan's.

| What | Now in |
|---|---|
| Decision 1: common states written new, to behave as IKEMEN GO does | 7.2 "Common states", 6.3 "Common states on both sides", 13 D9 |
| Decision 2: spikes S1 and S2 | Milestone 0, 7.4 "How big the runtime is", 6.3 "Where it runs", the second table of 13 |
| 2.2: the value model, per-operation rounding, run-time tags | 6.2 item 4 (rewritten), the IR row of 3.1, 7.2 |
| 2.2: the spike's five losses; D1 stands | 4.1 (criteria table and "The decision stands"), `spikes/s0/README.md` |
| 2.2: the `[Statedef]` header, `Cond`, the repeated parameter, nested redirects, a failed redirect skipping its body | 6.2 items 3 and 4 |
| 2.2: parameter defaults in the compiled form | 7.2 "What IKEMEN GO's compiled form gives the generator" |
| 2.2: the tick | 7.1 (rewritten) |
| 2.2: the runtime's size and what else parity needs | 7.4 "How big the runtime is", the runtime row of 3.1, Milestone 1, 12 item 15 |
| 2.2: the replay route, what Lua can and cannot read, draws outside triggers | 6.3 "Driving it", "Reading the trace", "Random numbers"; 12 item 11 |
| 2.2: the pin | 6.3 "The reference is a pinned folder", `oracle/config/` in section 5 |
| 2.2: the dialect variants of the common states | 6.3, 7.2 |
| 2.2: AfterImage, `RemapPal`, index 0, the PalFX order | 6.1 |
| 2.2: the command DFA; variables as maps | The IR row of 3.1, 6.2 item 4, 7.2 `commands.tres` |
| 2.2: structured warnings, `--permissive`, the scope report | 6.2 item 3 |
| 2.2: the MIT notice | Goal 4, 7.3, 12 item 14 |
| 2.2: the fallback world | 7.4 item 3 |
| 2.2: the `kfm` traces and Milestone 6 | Milestone 6's gate, 6.3 "Where it runs" |
| 2.3: the IR's own grammar, node kinds, ordered parameters | The IR row of 3.1, 4.1 "What Milestone 0 has to close", Milestone 0 |
| 2.3: the controller schema table | 3.1, 7.2, the `ir/` line of section 5, Milestone 0 |
| 2.3: trigger and parameter lines recorded | 4.1, 7.2 |
| 2.3: the port map; `pin-vs-stock.md`; the scope table | 7.4, section 5, 6.3, 6.2 item 3 |
| 2.3: Milestone 1 split; the benchmark first | Milestone 1 (1a to 1d), 7.2 |
| 2.3: routes reordered; the trace's contents | 6.3 |
| 2.3: the tightened gates | Section 11, every milestone |
| 2.3: goal 6 said plainly | Goal 6 |
| 2.3: 32-bit floats in the runtime; the lint | 6.2 item 4 "Floating-Point Precision" |
| 2.3: the Hurtbox, `--role`, `constants.tres`, one PalFX evaluator | 7.3, 8.1, 7.2, 6.1 |
| 2.3: measured values carry the runtime version | 8.2 |
| 2.3: core branches in the profile tables | 7.5, Milestone 3 |
| 2.3: `compiler/cns` committed; one compile per process | 4.1, section 5 |
| 2.3: out-of-scope uses fail loudly; variables as maps; the driver's switches | 6.2 items 3 and 4, 4.1 |
| 2.4: both checks of the lifter | 4.1, Milestone 0's gate |
| 2.4: IKEMEN GO's bytecode interpreter as the benchmark's other arm | 7.2, 13 D8 |
| 2.4: the observation patch | 6.3 "Reading the trace" |
| 2.4: holding the character's own AI off | 12 item 7 |
| 2.8: the tests | The second table of 13; Milestone 0's fixtures |

Settled by this session while folding, each a proposal the user can change:

- **The Milestone 1 steps** are named 1a to 1d, and the asset pipeline, the backend and the project's own character sit in 1a. No review placed them.
- **Milestone 4's threshold** is 8 of 9 runs. Hydrogen suggested it; the others only asked for one.
- **Milestone 6's threshold** is zero IR changes or "a small number named in advance". The reviewers asked for a threshold without giving one.
- **Spike S1's subject** is the expression operators and one controller family. Opus proposed the spike, not its scope.
- **The runtime's size** is given as the reviewers' range, 12,000 to 28,000 lines, with a table of IKEMEN GO's line counts taken from Fable's review. Nobody has measured it.
- **An unknown controller type** now ends the compile and `--permissive` is gone, because IKEMEN GO has no behaviour for it. A use outside goal 2's scope fails the compile unless a flag turns it into a node that raises; the flag has no name yet.
- **A scenario starts at round start** on both sides (6.3). Fable argued for it; it replaces round one's "a normalised point".
- **The `Cond` note for `ikemen-vs-mugen.md`** stays, on IKEMEN GO's own source comment.
- **Added on 2026-12-10 at the user's request, after the fold:** a character loads only the controller scripts it
  uses (7.4 item 8, Milestone 1a). The user asked whether the whole runtime is needed by every character; the
  benchmark characters use 32 to 66 of the 89 controller types. No review raised it. How Godot loads scripts is
  inferred, and the saving is measured in Milestone 1a.
- **Corrected on 2026-12-10 by the first step of Milestone 0:** Bola has 27 null controllers in the files it loads, not the
  30 of 2.2, which counted a file its `.def` never names. The plan (v0.5) also takes that step's result and its two
  further losses into 4.1.
- **Not folded, left as open rows in 13:** whether `system.zss` stays, the two disputed readings, the cap on `RemapPal`, AfterImage's evaluator.
