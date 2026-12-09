# vibugen initial plan: record of the reviews

This file is the history of `docs/vibugen-initial-plan.md`: what each round of reviews said, what is taken, what isn't,
and why. It is not needed to carry out the plan. Section numbers such as 6.3 refer to the plan; D1 to D5 are the
decisions of its section 13; M0 to M6 are the milestones of its section 11.

The review files in `docs/` are overwritten by each round. Round one reviewed the plan at commit `a0313e5`. Round
one's review files, this record and the revised plan (v0.2) went into git together in the commit after it, so
round one's texts stay readable there once a later round overwrites the files. In section 1, the tables of 1.1 to 1.9 cite the plan as reviewed; 1.11 cites it as revised, where
section 13 holds D1 to D9.

---

## 1. Round one (2026-12-09)

**State: taken on 2026-12-09.** The user answered the four decisions of 1.9 and then took this session's changed
recommendations on the language and on decision 3 (1.10). The tables of 1.3 to 1.9 are kept as they were proposed;
1.11 says where each went in the plan and which rows the answers changed.

Nine reviews of the plan at commit `a0313e5` are in `docs/`:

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
