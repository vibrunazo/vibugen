# vibugen — Initial Architecture & Implementation Plan

> **Document Status:** Standalone Architecture & Planning Proposal (v0.3, revised 2026-12-09 after review round one and spike S0; the history of what changed and why is in `vibugen-initial-plan-reviews.md`, which is not needed to carry out this plan)  
> **Target Audience:** Human engineers and autonomous AI agents evaluating, refining, and executing the implementation of `vibugen`.  
> **Context Requirement:** None. This document is self-contained and assumes no prior conversation history.

---

## 1. Executive Summary & Vision

**vibugen** is an offline, dev-time compiler and asset pipeline that transforms legacy **M.U.G.E.N** characters (and, in later phases, stages/scenarios) into **native, standalone, editable game-engine assets and source code** — starting with **Godot 4.x** (pure `.tscn` scenes, `.tres` resources, `.gdshader` shaders, and typed GDScript `.gd` files), and architected from day one to scale to **Unreal Engine 5.9 (C++ / Blueprints / PaperZD)**, **Unreal Engine 6 (Scene Graph / Verse)**, and other modern engines (Unity, Defold, Web/Canvas) with the frontend, IR and asset pipeline reused as they are.

For over 25 years, the M.U.G.E.N community created tens of thousands of intricate 2D characters, movesets, VFX, sound banks, and stages. Today those assets are trapped inside MUGEN-specific fighting-game runtimes. `vibugen` unlocks that entire constellation of community creations so developers — and AI coding agents — can drop them directly into **modern games of any genre**.

### 1.1 Primary Goals (Milestone 1–4 Scope: Godot 4.x)
1. **Dev-Time Offline Compiler:** `vibugen` runs at development time (`vibugen compile <char.def> --target godot --profile <genre> --out <dir>`), emitting human-readable and engine-native files into an existing Godot project.
2. **100% Character Function Parity with IKEMEN GO (Fighting Profile):** The reference is **IKEMEN GO v1.0.0** run from a pinned configuration (6.3), for its MUGEN-compatible part: characters written in the Elecbyte formats (DEF, CNS/STS, CMD, AIR, SFF v1/v2, SND, ACT) that use the 89 state controllers and 127 triggers of Elecbyte's MUGEN 1.1 documentation, each character run under its own declared `mugenversion`. Inside that scope every capability must behave as it does in IKEMEN GO — all state controllers (`HitDef`, `Helper`, `Explod`, `Projectile`, `TargetState`, `BindToTarget`, `SuperPause`, `PalFX`, `AfterImage`, `PlaySnd` with `freqmul`, etc.), all triggers and redirects (`parent,`, `root,`, `helper(id),`, `target,`, `enemynear,`), inline expression assignments (`var(x) := expr`), `Statedef -1/-2/-3`, common-state overrides, SFF v1/v2 sprites & palette swaps, AIR animations/CLSN boxes, and SND audio. **Parity is a test, not an impression:** in the fighting profile, the compiled character's per-tick trace equals IKEMEN GO's for the same inputs and random seed. Where IKEMEN GO differs from Elecbyte's documentation or from MUGEN 1.1b1, `vibugen` follows IKEMEN GO and lists the difference in `docs/ikemen-vs-mugen.md` when it is found; MUGEN 1.1b1 itself is not run. What IKEMEN GO adds to MUGEN is a long-term item (1.2).
3. **Multi-Genre Flexibility:** Three profiles. Parity (goal 2) is promised for the first; the other two are **documented adaptations** of the same compiled character, each with a published table of every trigger and controller whose meaning it changes (7.5):
   - **Fighting Games** (1v1 / Simul / Turns, the ruleset parity is measured in)
   - **2.5D Beat 'em Ups** (Streets of Rage / Final Fight / OpenBOR-style X/Z ground plane + Y jump altitude)
   - **2D Side-Scrolling Platformers** (Mario / Sonic-style tilemaps, slopes, ledges, one-way platforms, free camera; playable hero *or* enemy/boss)
   - Plus clean idiomatic Godot surfaces so humans or AI agents can adapt output characters into *any* arbitrary Godot game (Metroidvania, roguelike, boss rush, RPG).
4. **Fully Standalone Output (Zero Runtime Plugin Required):** Compiled output consists purely of native Godot 4.x scenes, resources, shaders, and GDScript. No GDExtension, no C# runtime, no mandatory EditorPlugin installation. Users compile a character into their Godot project and instantiate its `.tscn`.
5. **AI-Agent Friendly by Design:** Because no static compiler can predict every bespoke game's health system, enemy AI, or damage interface, `vibugen` ships first-class agent tooling (JSON semantic move manifests, deterministic CLI, Agent Skill `SKILL.md`, headless Godot verification harness; an MCP server only once an agent workflow needs one) so a user can prompt: *"Use vibugen to take character ABC and add it as an enemy in my game XYZ."*
6. **Multi-Engine Scalable Core:** Strict compiler separation between an **engine-agnostic Frontend + Canonical IR + Asset Pipeline** and isolated **Target Engine Backends**, preventing Godot-specific assumptions from creating technical debt when adding UE 5.9 PaperZD and UE6 Verse. This boundary is first *tested* at Milestone 6, when a second backend is built; until then it is a rule the IR is reviewed against. The runtime (controllers, triggers, hit resolution, tick order) is the larger part of the work and is written once per engine (3.1).

### 1.2 Longer-Term Goals (Post-Godot Milestones)
- **MUGEN Scenarios / Stages:** Compiling stage `.def`/`.sff`/parallax/`BGCtrl`/BGM into Godot `Parallax2D`/`Node2D` scenes (and UE equivalents).
- **Unreal Engine 5.9 Export:** Emitting C++ state-machine classes, Paper2D/PaperZD flipbooks/sprites, and PaperZD AnimBP/Blueprint wiring (leveraging UE 5.9's Editor Python & Unreal MCP).
- **Unreal Engine 6 Export:** Emitting **Verse** gameplay modules and **Scene Graph** entities/components once UE6 reaches Early Access (currently targeted by Epic for late 2027).
- **IKEMEN-Only Features:** ZSS state files, the controllers and triggers IKEMEN GO adds to MUGEN's, its native Z axis (`kfm_zaxis`, with optional `pos z` / `vel z` / depth in the core), and Tag mode.
- **Deferred Until Needed:** `--runtime-mode bundled` (7.4), an MCP server (8.4), and a headless reference interpreter over the IR (3.1).

### 1.3 Explicit Non-Goals (For Initial Scope)
- Not a runtime MUGEN engine or MUGEN screenpack/motif replacement (use **IKEMEN GO** for playing MUGEN natively).
- Not supporting WinMUGEN raw memory-corruption exploits ("null/arbitrary code execution cheapies" that exploit x86 memory layout). Standard "cheap" characters built with legal CNS controllers (e.g., unblockable full-screen attacks, 1-hit KOs, custom states) *are* supported.
- Not bundling copyrighted third-party MUGEN characters or commercial ripped sprites inside the `vibugen` repository.
- Not bug-for-bug MUGEN. A character that depends on a MUGEN behaviour IKEMEN GO changed on purpose behaves as it does in IKEMEN GO.
- Not shipping Elecbyte's files. Elecbyte's `common1.cns`, FightFX (`fightfx.sff`/`.air`, `common.snd`) and Kung Fu Man are licensed for non-commercial use, and a game built with `vibugen` may be sold. `vibugen` ships its own common states and effects (6.2 item 5, 7.2) and reads Elecbyte's only from a path the user supplies. `kfm` is used for local tests and is never committed or put in the examples.

---

## 2. MUGEN Ecosystem Context & Prior Art Analysis

Understanding the existing open-source MUGEN ecosystem prevents reinventing solved problems and establishes an objective correctness oracle.

### 2.1 MUGEN Engine Compatibility Baseline
Legacy community characters span four major dialects that `vibugen` must handle cleanly:
| Era / Engine | Key Characteristics | Compatibility Implication for `vibugen` |
|---|---|---|
| **DOS MUGEN (`04.14.2001`)** | 320×240, SFFv1 (PCX + 256-color palettes), Allegro audio, permissive CNS parser, Latin-1/Shift-JIS files | Many classic characters declare `MugenVersion = 04,14,2001`, contain minor CNS typos/duplicate keys, omit optional params (like `time = 1` on `NotHitBy`), and rely on `PlaySnd` `freqmul`. |
| **WinMUGEN / WinMUGEN Plus** | Leaked 2003 Windows beta + community patches; huge 2003–2010 character library; `var(59)` impossible-command AI hacks | Most legacy characters use WinMUGEN idioms and custom AI activation tricks in `.cmd`. |
| **MUGEN 1.0 (2011)** | Official Elecbyte release; SFF v2, `Cond`, `localcoord`, `AILevel` trigger, stricter CNS syntax checks, SDL_mixer | Introduces `localcoord` scaling and `VictoryQuote`; stricter parameter validation. |
| **MUGEN 1.1b1 (2013)** | Final official Elecbyte release; OpenGL renderer, true-colour PNG sprite formats added to SFF v2 (PNG8/24/32 with alpha), stage zoom, AIR scale/angle/interpolation | Peak official MUGEN format specification. Its documentation lists the controllers and triggers in scope (89 and 127); `vibugen` must decode both SFFv1 and SFFv2 fully. |
| **IKEMEN GO (Active, v1.0.0 released 2026-09-12)** | MIT-licensed open-source Go engine. Its README aims for compatibility "on par with M.U.G.E.N version 1.1 Beta" and adds: "This does not mean bug-for-bug emulation." Also has rollback netcode, Lua, ZSS, 3D stages and a Z axis (`kfm_zaxis`) | **The parity target** (goal 2) for its MUGEN-compatible part, and the source `vibugen`'s behaviour is read from. Its shipped configuration is not MUGEN-like and has to be pinned (6.3). ZSS and its other additions are long-term (1.2). |

**Dialect is a run-time matter, not only a parse-time one.** A character's `mugenversion` changes behaviour while it runs. Elecbyte's upgrade notes list a HitDef `pausetime` that differs by one tick, `PlaySnd` `volume` against `volumescale`, and `AssertSpecial` flags that need `ignorehitpause`; IKEMEN GO's own common states branch on `mugenVersion(major)`. The benchmark characters mix dialects (`kfm` declares `1.0`, Bola `04,14,2001`, Axel leaves it blank). So `mugenversion`, blank included, is carried into the character IR, and `docs/ir-spec.md` holds the table of rules that depend on it, each confirmed against IKEMEN GO.

### 2.2 Open-Source Projects Reviewed & Strategic Value

| Project | Language & License | What It Does | How `vibugen` Should Use It |
|---|---|---|---|
| **[ikemen-engine/Ikemen-GO](https://github.com/ikemen-engine/Ikemen-GO)** | Go · MIT | The most complete open-source MUGEN-compatible engine (1,724 stars, `v1.0.0` released 2026-09-12). CNS compiler (`src/compiler.go`, `src/compiler_functions.go`, about 15,500 lines; it writes bytecode directly and builds no syntax tree), behaviour (`src/char.go`, `src/bytecode.go`, about 30,000 lines, bound to the engine's global state), SFFv1/v2 (`src/image.go`), AIR (`src/anim.go`), SND (`src/sound.go`). Every file under `src/` is `package main` and the module needs OpenGL, Vulkan and SDL, so nothing can be imported as a library. | **1) The parity target**, and the source every behaviour is read from. **2) The differential oracle** (6.3). **3) A candidate source of the frontend itself**: its compiler can be copied under the MIT licence, with its notice, as spike S0 showed (4.1). |
| **[rugen-dev/rugen-engine](https://github.com/rugen-dev/rugen-engine)** | Rust · MIT OR Apache-2.0 | A Rust MUGEN engine with `crates/formats` (`act`, `air`, `def`, `fnt`, `sff`, `snd`, `wav`) and `crates/cns` (`lexer`, `parser`, `cmd`, `state`, `trigger`, `value`). 6 stars (2026-12). | Reference reading only. The compiler is Go, on IKEMEN GO's own code (4.1). |
| **[reu/rugen](https://github.com/reu/rugen)** | Rust · MIT | An unrelated project: four format crates at version 0.0.1 (`mugen-air`, `mugen-def`, `mugen-sff`, `mugen-snd`) and no CNS parser. 5 stars (2026-12). | Reference reading for the formats only. |
| **[juninmd/ultimate-mugen](https://github.com/juninmd/ultimate-mugen)** | Rust · MIT | Rust/WGPU MUGEN engine, 5 stars (2026-12) (`crates/formats` + `crates/engine` covering `sff`, `pcx`, `png`, `air`, `snd`, `cns`, `sctrl`, `triggers`, `hitdef`, `zss`). | **Reference reading** for SFFv1/v2 decoding, CNS controllers, and `common1.cns` edge cases. |
| **[jefersondaniel/godot-mugen](https://github.com/jefersondaniel/godot-mugen)** | GDScript + Rust GDNative · BSD-3-Clause | Runtime MUGEN clone inside Godot 3.5 using Rust GDNative for SFF/SND/FNT/expressions. | **Anti-pattern lesson + rendering reference:** Confirms that runtime GDNative binding locks you to a specific Godot version and breaks standalone portability — validating `vibugen`'s dev-time compilation approach. Still useful to study Godot palette/sprite rendering patterns. |
| **OpenBOR / ChronoCrash** (e.g., *O Ilusionista*'s beat 'em ups) | C · BSD-like | Premier 2.5D beat 'em up engine (X/Y/Z lanes). No auto-converter from MUGEN exists; creators manually rip `.sff` sprites and rewrite entities for Z-axis lanes. | **Domain design reference** for `vibugen`'s Beat 'em Up profile: teaches exact lane-depth mechanics (Z-axis movement, Z-hit tolerance band, Y-sort depth, simplified brawler combo mapping, and why manual sprite-ripping is painful). |
| **xnaMugen / JMugen / OpenMUGEN / Paintown** | C# / Java / C++ | Older partial/experimental clones or converters (Paintown's `mugen.py` is incomplete). | Low reuse value compared to IKEMEN GO. |

> **Key Takeaway:** MUGEN's 89 documented state controllers and 127 triggers do not have to be reverse-engineered. Elecbyte's MUGEN 1.1 documentation describes them, and IKEMEN GO's MIT source is both the behaviour `vibugen` must match and readable line by line. The small Rust projects are reading material; none is mature enough to depend on.

---

## 3. High-Level Compiler Architecture (Multi-Engine Scalable)

To avoid technical debt when expanding from Godot 4.x to UE 5.9 (PaperZD C++/BP), UE6 (Verse), Unity, or Web, `vibugen` uses a classic **LLVM-inspired 3-Tier Compiler Architecture**:

```
                     MUGEN Character / Stage Source Folder
           (.def, .cns, .sts, .cmd, .air, .sff, .snd, .act, .fnt)
                                       │
                                       ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│ TIER 1: ENGINE-AGNOSTIC FRONTEND                                             │
│  • Case-insensitive VFS & Legacy Encoding Decoder (UTF-8 / CP1252 / Shift-JIS)│
│  • Permissive Parsers (DEF, AIR, CMD, CNS/STS, SFFv1/v2, SND, ACT, FNT)      │
│  • Dialect tagging (mugenversion carried into the IR) & parse warnings       │
└──────────────────────────────────────┬───────────────────────────────────────┘
                                       │ Raw MUGEN AST + Raw Decoded Assets
                                       ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│ TIER 2: ENGINE-AGNOSTIC MIDDLE-END (CANONICAL IR & ASSET PIPELINE)           │
│  • Typed MUGEN IR (StateMachineIR, ExprIR, ControllerIR, CommandIR, AnimIR)  │
│  • Common-state resolver (per character: its stcommon + overrides)           │
│  • Semantic Analyzer (Move Classifier, Frame Data Extractor, AI Detector,    │
│    Var/Helper/TargetState Dependency Graph, Compatibility Diagnostics)       │
│  • Canonical Asset Baker (Indexed Atlas + Palette Bank, RGBA PNGs,           │
│    Normalized WAV/OGG Audio, vibugen's own FightFX pack)                     │
│  • Semantic Manifest Emitter (<char>.vibugen.json for AI Agents & Tools)     │
└──────────┬───────────────────────────┬───────────────────────────┬───────────┘
           │                           │                           │
           ▼                           ▼                           ▼
┌─────────────────────┐   ┌─────────────────────────┐   ┌──────────────────────┐
│ TIER 3A: GODOT 4.x  │   │ TIER 3B: UE 5.9 (Future)│   │ TIER 3C: UE6 (Future)│
│  • GDScript 2.0 AOT │   │  • C++ StateMachine Gen │   │  • Verse Module Gen  │
│  • .tscn / .tres    │   │  • PaperZD Flipbook/Anim│   │  • Scene Graph Entity│
│  • Palette Shader   │   │  • Unreal MCP / Py Import│  │  • Verse Runtime Lib │
│  • Shared GDScript  │   │  • Genre Adapter Comps  │   │  • Genre Adapter Comp│
│    Runtime          │   │                         │   │                      │
└─────────────────────┘   └─────────────────────────┘   └──────────────────────┘
```

The genre is not an input to Tier 2. Compiled output is the same for every genre, and `--profile` only picks the adapter written into the scene (7.5).

### 3.1 Strict Shared vs. Engine-Specific Boundary

**Where the work is.** The frontend, IR and asset pipeline are shared between engines, and they are the smaller part. The runtime — the controllers, the triggers, hit resolution and the tick order — is the larger part, holds most of the parity risk, and is written once per engine. Three things keep the engines' runtimes the same: one written tick specification (7.1), the per-profile tables (7.5), and the same stored IKEMEN GO traces (6.3), which every engine's runtime must reproduce.

A headless reference interpreter over the IR was considered as a place to write the behaviour once, and is **deferred**. With IKEMEN GO as the target it would be a third copy of behaviour that IKEMEN GO's source already defines (IKEMEN GO, the interpreter, the Godot runtime). It is built only if the trace loop against IKEMEN GO proves too slow or too coarse to find where a runtime goes wrong. The cost of deferring it: nothing consumes the IR a second time before Milestone 6.

| Layer | Shared Core | Engine-Specific Backend |
|---|---|---|
| **Parsing & Decoding** | 100% shared: DEF, SFFv1/v2 (PCX/RLE8/RLE5/LZ5/PNG), ACT palettes, AIR + CLSN, SND/WAV, FNT, CMD, CNS/STS expression parser (IKEMEN GO's own, 4.1), permissive linter. | 0% |
| **Canonical IR** | 100% shared: Strongly-typed expression tree (`ExprIR`) over a value model of `Int32`, `Float32` and `Bottom` (6.2), typed controller ops (`CtrlOp`), redirect chains, variable slots (`var`/`fvar`/`sysvar`/`sysfvar`), the character's `mugenversion`, command DFA, animation timeline with CLSN rectangles, stage BG layers. | 0% |
| **Static Analysis & AI Manifest** | 100% shared: Move classification (idle/walk/jump/light/heavy/special/hyper/throw/projectile/win; a guess, marked as one), frame data and damage ranges (each value marked measured or estimated, 8.2), `var(59)` AI detection, the common-asset dependency list (`F`-prefixed references and un-prefixed HitDef defaults, 6.2 item 5). | None inside the shared manifest. The backend writes its own binding file (scene path, signals) beside it. |
| **Asset Baking** | 90% shared: Decompressing sprites, deduplicating linked sprites, packing sprite atlases, generating 8-bit index maps + one palette-bank texture per character, extracting WAVs, resolving case-insensitive paths. | 10% engine-specific: Writing `.import` hints / `.tres` `AtlasTexture` & `VibugenAnimSet` (Godot) vs Paper2D `UPaperSprite`/`UPaperFlipbook` descriptors & Unreal MCP import scripts (UE5.9). |
| **State Machine Codegen** | Shared IR lowering. IKEMEN GO's compiler has already folded constants when the IR is built (it leaves `const(size.*)` for run time, which helpers change per instance); no further folding is added. No dead-state elimination: states are entered by computed numbers and by other players. `:=` stays inline, in evaluation order. | 100% target syntax emission: `GDScriptEmitter` -> `.gd`, future `CppEmitter` -> `.h/.cpp`, future `VerseEmitter` -> `.verse`. |
| **Engine Runtime Library** | The tick specification, the per-profile tables and the stored IKEMEN GO traces. | Engine-native runtime implementation of the 89 controllers, 127 triggers, CLSN collision, HitDef resolution, palette shader, audio channel pool, and Genre Adapters. This is the larger part of the work. |

### 3.2 Backend Trait Contract (Preventing Engine Leakage)
In the compiler core, every engine backend implements one interface, and no Godot type is allowed in the IR:

```go
type TargetBackend interface {
	ID() string // "godot4", "ue5_paperzd", "ue6_verse"
	Capabilities() BackendCapabilities
	// opts: scale, output paths, and the profile, which only picks the adapter (7.5)
	EmitCharacter(ir *CharacterIR, assets *BakedAssetBundle, analysis *SemanticAnalysis,
		opts CompileOptions, outDir string) (EmitReport, error)
	EmitStage(ir *StageIR, assets *BakedAssetBundle, opts CompileOptions, outDir string) (EmitReport, error)
}
```

---

## 4. Language & Technology Stack Recommendations

### 4.1 Compiler Core & CLI Language: **Go, on IKEMEN GO's Own Compiler**

With IKEMEN GO as the parity target, the language question was how much of IKEMEN GO's own code the compiler can reuse. What its source shows at tag `v1.0.0`:

- **Nothing can be imported.** Every file under `src/` is `package main`, and the module needs OpenGL, Vulkan and SDL. Reuse means copying files under the MIT licence, keeping its notice, and cutting the engine out of them.
- **The compiler is the separable part:** about 15,500 lines with about 120 references to the engine's global state and renderer. It writes bytecode directly and builds no syntax tree.
- **The behaviour is not separable:** about 30,000 lines with about 2,200 such references. It has to be rewritten in GDScript whatever the compiler is written in, so the language choice does not touch the largest part of the work.
- **The format readers** are about 6,100 lines with about 250 such references.

| Criterion | **Go, on IKEMEN GO's compiler (chosen)** | **Rust, with its own frontend** |
|---|---|---|
| **Parsing parity** | By construction: the same code as the target, including its tolerance for typos and duplicate keys | Re-derived by reading 15,500 lines of Go; every rule is a place to drift, caught only by fixtures |
| **IR** | Lifted from IKEMEN GO's bytecode and shaped by it; Go has no sum types, so a missed controller is caught by tests, not by the compiler | Its own typed IR; `enum`s and exhaustive `match` catch a missed controller at compile time |
| **IKEMEN-only features later (1.2)** | IKEMEN GO's ZSS reader is part of the same compiler and is in the cut (not run yet) | A second frontend |
| **Distribution** | Single static binary | Single static binary |
| **Costs** | Tied to the pinned IKEMEN GO version; its MIT notice ships with the tool | Writing and testing every parser |

**Spike S0 settled it on 2026-12-09.** The test was to build, from a copy of IKEMEN GO v1.0.0's source, a command-line program that meets four criteria inside two working days. It met them in one session. The code is in `spikes/s0/`.

| Criterion | Result |
|---|---|
| 1. Builds and runs with no window, no GPU and no audio device | Built with cgo disabled on a machine with no C compiler: a 7 MB executable, run from a terminal |
| 2. Writes out every state, every controller with its parameters, every expression, and the decoded animation, command, sprite and sound data | Done for eight benchmark characters (`kfm`, `kfm720`, Bola, Candy Vegetto, `apelao`, `cvsguile`, `cvsgouki`, `Axel`): 1,235 states, 11,400 controllers, 67,584 expressions, 680 commands, 1,828 animations with their boxes, 4,384 sprites with decoded pixels, 303 sounds |
| 3. Each expression as a tree, with the source file and line of every controller | All 67,584 expressions were lifted from IKEMEN GO's bytecode into trees, and every controller carries the file and line of its `[State ...]` header |
| 4. A stated list of copied files that build without the renderers | 18 files and 25,244 lines of IKEMEN GO's, with four small patches and two third-party modules (WAV decoding and Shift-JIS text) |

How it was done, since it is what `compiler/` starts from:

- **The cut is made by a tool, not by hand.** It type-checks IKEMEN GO's package, keeps what the compiler and the asset readers reach, and drops the rest, down to struct fields nothing reads. The engine's controller and interpreter bodies are kept as signatures only.
- **The tables are generated from IKEMEN GO's source.** The stack effect of each of its 956 opcodes is read off the interpreter's own code (the eight characters use 197 of them), and the names of 1,073 controller parameters come from its constants. A lifter of about 300 lines turns the stack bytecode back into trees with them.
- Running both again on a newer IKEMEN GO is one command.

What is IKEMEN GO's code and what is not: states, expressions, commands, animations, sprites, palettes and sounds are read by IKEMEN GO's own code. The `[Files]` lookup in the `.def` and the character's constants are read by the engine outside its compiler, so `vibugen` reads those two itself.

Limits of what the spike showed, each a task for Milestone 0:

- The trees were checked by reading samples against their source lines, and by every expression reducing to exactly one value under stack effects taken from the interpreter. There is no automatic check yet that a tree holds everything its bytecode did.
- The driver gives the compiler what the engine gives it, with three differences: an empty constants table, no common command or state files from the configuration, and `data/` looked up in the working folder.
- IKEMEN GO's compiler also accepts what only IKEMEN GO has. The frontend has to report every controller and trigger outside the 89 and 127 of goal 2.
- It was built and run on Windows only.

Rust stays the answer to a different question: a frontend written from scratch. TypeScript and Python were rejected earlier: both need a runtime installed, and both are slow at pixel and palette work without native extensions.

### 4.2 Target Runtime & Generated Code Languages
- **Godot 4.x Backend (Immediate Target).** One Godot version is named as the floor in Milestone 1 (4.4 is the candidate), and only the floor and the latest stable (4.7.2 at the time of writing) are tested:
  - **100% Typed GDScript 2.0** (`.gd`) + **Godot Shading Language** (`.gdshader` for indexed palettes & `PalFX`/`AfterImage`) + standard text-serialized `.tscn` and `.tres` files.
  - *Why NOT C# or GDExtension for output?* The primary requirement is **fully standalone, zero-plugin, drop-in usability** in any Godot project (including standard non-.NET Godot builds and HTML5/Web/Mobile exports). Pure GDScript works out of the box everywhere and is maximally readable/editable by both Godot developers and AI agents.
- **Future UE 5.9 Backend:** Generated **C++ (`UCLASS`/`USTRUCT`)** for the deterministic state machine + **Unreal Editor Python / Unreal MCP scripts** to generate native `PaperZD` Flipbooks, AnimSequences, and AnimBPs. A sketch that does not bind the IR (section 10).
- **Future UE6 Backend:** Generated **Verse** modules + **Scene Graph** component/prefab descriptors. Also a sketch.

---

## 5. Project & Repository Organization

```text
vibugen/
├── AGENTS.md                          # Top-level instructions for AI agents working on vibugen
├── docs/
│   ├── vibugen-initial-plan.md        # This standalone plan
│   ├── vibugen-initial-plan-reviews.md # History of this plan's reviews (not needed to carry it out)
│   ├── ir-spec.md                     # IR, value model, expression grammar, table of mugenversion-dependent rules
│   ├── tick-spec.md                   # The world tick: phases, order, exceptions, audio rules (7.1)
│   ├── parity-matrix.md               # The 89 controllers & 127 triggers at parameter level, exceptions by name
│   ├── ikemen-vs-mugen.md             # Where IKEMEN GO differs from Elecbyte's docs or MUGEN 1.1b1, listed as found
│   ├── profile-tables.md              # Per profile: every trigger and controller whose meaning it changes (7.5)
│   ├── godot-runtime-guide.md         # Generated scenes, the world node, the damage contract, adapters
│   └── multi-engine-roadmap.md        # UE 5.9 PaperZD & UE6 Verse sketches (not binding)
├── compiler/                          # One Go module (4.1). A few packages at first; split when a second backend needs it
│   ├── formats/                       # SFFv1/v2, PCX, ACT, AIR, SND, FNT, DEF, legacy encodings, case-insensitive VFS
│   ├── cns/                           # IKEMEN GO's compiler, cut out of the engine, and the lifter that turns its bytecode into the IR
│   ├── ir/                            # Engine-neutral IR (CharacterIR, StageIR, ExprIR, CtrlOp)
│   ├── assets/                        # Indexed atlas packer, palette bank, audio, Godot .import files
│   ├── analyzer/                      # Dependency scan, move classifier, frame data, AI detector, .vibugen.json manifest
│   ├── backend-godot/                 # Godot 4.x emitter: GDScript codegen, .tscn/.tres emitters, runtime copier
│   └── cli/                           # `vibugen` CLI (compile, inspect, lint, analyze, verify)
├── oracle/
│   ├── config/                        # The pinned IKEMEN GO configuration, recorded with every trace
│   ├── driver/                        # Input scripts, the trace dumper, and patches to IKEMEN GO only if stock can't be driven (6.3)
│   └── traces/                        # Stored golden traces that CI compares against
├── common/                            # vibugen's own common states (written as CNS) and FightFX pack (sprites, animations, sounds)
├── spikes/
│   └── s0/                            # The spike that settled 4.1: the cutting tool, the table generator, the lifter, a test character
├── chars/                             # The author's own MUGEN characters, used as benchmarks (Bola)
├── runtimes/
│   └── godot/
│       └── vibugen_runtime/           # Pure-GDScript 2.0 runtime library (embedded into the CLI binary & emitted to projects)
│           ├── core/                  # VibugenWorld (owns the tick), VibugenCharacter, VibugenEntity, expression helpers
│           ├── controllers/           # Modular implementations of the controllers (HitDef, Helper, Explod, PalFX, etc.)
│           ├── collision/             # Analytical CLSN solver (the hit authority) + queries and hurtbox for non-vibugen bodies
│           ├── rendering/             # VibugenSpriteRenderer + palette_palfx.gdshader + blend materials + AfterImage pool
│           ├── audio/                 # World-level audio pool (channels, lowpriority, pan, freqmul pitch_scale)
│           ├── common/                # Compiled from vibugen's own common states + its FightFX pack
│           └── adapters/              # One environment interface, one implementation per profile:
│               ├── fighting_adapter.gd
│               ├── beatemup_adapter.gd
│               ├── platformer_adapter.gd
│               ├── victim_fallback_adapter.gd   # Hits and throws on non-vibugen bodies (7.5)
│               └── enemy_ai_adapter.gd          # Wraps a character as a game enemy/boss
├── skills/
│   └── vibugen-integrate/             # Portable Agent Skill (`SKILL.md` + scripts/templates) for integrating compiled chars
├── examples/                          # Thin harnesses vibugen owns; they ship with the project's own character (section 9)
│   ├── godot-fighting-arena/          # Example 1: trace harness first, then a 1v1 arena with hitbox overlay
│   ├── godot-platformer-demo/         # Example 2: tilemap level with a character as hero & as enemy
│   └── godot-beatemup-demo/           # Example 3: lanes and waves of plain Godot enemies
└── tests/
    └── synthetic-fixtures/            # Clean-room synthetic characters per controller & trigger family, and the SFF/SND writer that makes them
```

---

## 6. Deep Dive: Character Frontend & Parity Strategy

Achieving *"every single MUGEN char function works"* requires solving both the documented specification and the messy reality of 25 years of community content.

### 6.1 Asset Formats & Critical Rendering Insight (Palettes & PalFX)
A naive compiler that bakes SFF sprites directly into flat RGBA PNGs **breaks two core MUGEN features**: runtime palette selection (`pal1`–`pal12`, `RemapPal`) and dynamic palette effects (`PalFX`, `BGPalFX`, `AllPalFX`, `AfterImage` color transforms).

**Solution — Dual-Path Sprite Pipeline:**
1. **Indexed Sprites (SFFv1 8-bit PCX & SFFv2 8-bit indexed):**
   - Store the sprite pixels as a lossless **8-bit index PNG** (pixel value `0..255` = palette index), packed into texture atlases with gutters between sprites and the exact MUGEN axis offsets preserved. Whether index 0 is always the transparent colour is checked against real sprite files before the baker encodes it: Elecbyte's own shader discards on a palette entry's alpha of 0, not on index 0.
   - **A palette id per sprite.** Palettes belong to sprites, not to the character as a whole (in SFF v2 each sprite names its palette; confirmed against the format when the decoder is written). All of a character's palettes (`.act` files, SFFv1 shared palettes, SFFv2 palette groups) go into **one palette-bank texture per character**, one row per palette.
   - **`RemapPal` is a table**, not an index: up to 8 source-to-destination mappings at once, applied to palette ids at draw time, where source -1 means every palette. The facade's `palette_index` picks among the character's selectable palettes through the same table.
   - The compiler emits the `.import` files for index and palette textures itself: nearest sampling, no mipmaps, lossless storage. The shader samples at texel centres. Without fixed import settings Godot may filter or compress an index texture and corrupt every colour.
   - Render with a standalone Godot `CanvasItem` shader (`palette_palfx.gdshader`) that performs the palette lookup and the `PalFX` math (`color` saturation, `invertall`, `add`, `mul`, `sinadd` phase oscillation; Elecbyte's shader computes `(rgb + add) * mul`, and IKEMEN GO's order is confirmed from its source). `AfterImage` has its own colour maths and does not reuse `PalFX`'s.
   - **`Trans` blending (`Add`, `Add1`, `AddAlpha`, `Sub`) needs more than one material.** The candidate is a premultiplied-alpha material for the source and destination pairs plus a subtract material. Which Godot mechanism covers every mode is decided by a golden-image test in Milestone 1, on a non-black background with overlapping effects.
2. **True-Color Sprites (SFFv2 24-bit/32-bit PNG):**
   - Store as standard RGBA PNG atlases; the same shader bypasses the lookup (`use_palette = false`) and applies `PalFX` + `Trans` directly on RGBA.

### 6.2 Real-World CNS/AIR/DEF Edge Cases (Lessons Learned From Real Characters)
Testing real vintage MUGEN characters (such as 2001–2004 DOS/WinMUGEN characters like `Bola` and `Candy Vegetto`) immediately exposes quirks that a naive parser will choke on:
1. **Legacy Text Encodings:** Many `.cns`/`.sts`/`.cmd`/`.def` files use **Windows-1252 / Latin-1** (Portuguese/Spanish/European accents in comments) or **Shift-JIS** (Japanese comments and file paths). The frontend must decode UTF-8 with graceful fallback to Shift-JIS / CP1252 without crashing. The encoding is decided per character package, reported per file, and can be overridden with a flag. Command names and identifiers are compared as bytes.
2. **Case-Insensitive Path Resolution:** DOS/Windows `.def` files routinely write `sprite = dados/bola.sff` while the folder on disk is `DADOS/bola.sff`. The frontend uses a case-insensitive Virtual Filesystem (VFS) over the character directory (and `.zip` archives directly!). Archive reading never leaves the character's folder.
3. **Permissive Parsing (Warn-and-Match-IKEMEN by Default):** Community characters contain:
   - Duplicate keys in a single controller block (Bola's state 3000 has `movetime = 32` followed by `movetime = 0`). IKEMEN GO's compiler keeps the first value and warns, as the spike's test character shows; Milestone 0 confirms it at run time. Duplicate states, sprite keys and action IDs keep the first, as IKEMEN GO's log reports.
   - Typo and unknown controller parameters (in Bola: `lenght = 1`, `qsgivepower = 0`, `type = Sn`).
   - Duplicate sprite keys in `.sff` and duplicate action IDs in `.air`.
   - An unknown **parameter** is a structured warning and is ignored, which is what IKEMEN GO does. An unknown or unimplemented controller **type** is an error unless `--permissive` is given. Everything ignored is listed in the compile report and the manifest. `--strict` turns the warnings into errors for character authors who want to clean up.
   - IKEMEN GO's compiler also accepts the controllers and triggers that only IKEMEN GO has. The compile report lists every use of one outside the 89 and 127, since goal 2's promise does not cover them.
4. **Tricky CNS Expression Semantics:**
   - **The value model.** Elecbyte's documentation describes three kinds of value: 32-bit ints (int/int division truncates), 32-bit floats, and `bottom`, the error value. An invalid redirect and a division or `%` by zero give bottom; bottom anywhere makes the whole expression bottom; a condition reads bottom as false. So `enemy(1), life = 0` is **false** when there is no second enemy, not true. The expression IR carries `Int32`, `Float32` and `Bottom`: what produces bottom, how it spreads, and a fast path where analysis proves it cannot occur. Ints wrap and floats round to 32 bits on every store, always; there is no separate strict mode. IKEMEN GO is the authority here: each rule is confirmed from its source or by a fixture before it is fixed in `ir-spec.md`. Read so far in IKEMEN GO's source: it has this third value under the name *undefined*, an invalid redirect pushes it, and its addition works in 32-bit floats. Its addition does **not** spread undefined: the value reads as 0 there, and the code that would spread it is commented out. So Elecbyte's rule that bottom anywhere makes the whole expression bottom does not hold in IKEMEN GO as written, and each operator has to be read before `ir-spec.md` fixes its rule. A constant divided by zero is folded by the compiler into a NaN constant, which the engine treats as undefined.
   - **The expression grammar is written down** in `ir-spec.md`, although the parser is IKEMEN GO's own (4.1), so that the runtime's authors can read it: MUGEN's own precedence, where `:=` binds tighter than `&&`; the old-style trigger clauses (`AnimElem = 5 + 4`); `:=` inside controller parameters and Statedef headers.
   - **Inline assignment inside triggers:** e.g. `triggerall = (var(30) := (command = "QCF_b" || var(2) = 1221)) + 1`. GDScript does *not* allow assignment inside `if (...)`, so `:=` is lowered to a helper call that returns the assigned value (`_set_var(30, ...)`), in place and in evaluation order. It is not hoisted into statements before the expression. **`&&` and `||` do not short-circuit inside a controller's triggers and parameters.** IKEMEN GO compiles them there to operators that evaluate both sides, so `0 && (var(1) := 2)` does assign `var(1)`. This was read in its compiler and seen in the compiled form of eight characters: 12,466 early-exit nodes, every one of them between trigger lines and none inside an expression. Between trigger lines evaluation does stop early, because IKEMEN GO folds a controller's `triggerall` and `triggerN` lines into one expression that does. A `[Statedef]` header is the exception: there `&&` and `||` do short-circuit. A Milestone 0 fixture confirms all of it at run time.
   - **Redirects:** `parent,`, `root,`, `helper(id),`, `target(id),`, `enemy(n),`, `enemynear(n),`, `partner,`, `playerID(id),`. An invalid redirect gives bottom (above). Nested redirects such as `root,target,time` are not supported by MUGEN 1.1 according to its documentation. IKEMEN GO's compiler accepts them (`root,target,life` compiles), so `vibugen` does too; what they evaluate to is confirmed by a Milestone 0 fixture.
   - **`ifelse(c, a, b)` vs `cond(c, a, b)`:** `ifelse` evaluates **both** branches (so a `:=` in each branch runs), whereas `cond`, added in MUGEN 1.0, evaluates only the chosen one. These are the two forms that can hold a bottom without becoming one. The IR keeps them apart as an eager node and a lazy one. IKEMEN GO's own source notes that its `Cond` returns the second option when the condition is undefined, where it should return undefined: one for `ikemen-vs-mugen.md`.
   - **Range Operators:** `x = [a, b]`, `x = (a, b]`, `x != [a, b]` — lowered cleanly to inclusive/exclusive range checks.
   - **Floating-Point Precision:** Elecbyte's documentation gives 32-bit floats and GDScript's `float` is 64-bit, so `0.2 + 0.2 + 0.2 + 0.2 + 0.2 == 1.0` can differ. Generated code rounds to 32 bits on every store (the value model above), once IKEMEN GO's own float width is confirmed from its source.
5. **Common Assets (FightFX and Common Sounds):**
   - Characters reference shared engine assets with the `F` prefix: e.g., `PlaySnd value = F5, 4`, `Explod anim = F3`.
   - `HitDef` and `ReversalDef` use the common files with **no prefix** for `sparkno`, `guard.sparkno`, `hitsound` and `guardsound` (`S` selects the character's own). The dependency scan covers these defaults too; scanning for `F` alone misses most of the dependency.
   - `vibugen` ships **its own FightFX pack** (sprites, animations, sounds made for the project and licensed for shipped games), keeping Elecbyte's action and sound numbers so references resolve. Elecbyte's pack is non-commercial (1.3) and is read only when the user passes `--fightfx <path>`. Every substitution is listed in the compile report and the manifest.
6. **Legacy AI Hacks (`var(59)` / `var(55)` Impossible Commands vs `AILevel`):**
   - Pre-1.0 characters detect CPU control via impossible `.cmd` sequences (e.g., pressing the same button twice in 1 tick) and latch an internal AI variable (`var(55)` or `var(59)`). MUGEN 1.0+ uses `AILevel`. The analyzer heuristically detects legacy AI activation patterns so the Godot `EnemyAIAdapter` can cleanly toggle or override built-in AI! The detection is a guess and the manifest marks it as one.

### 6.3 Differential Oracle Verification (Parity as a Test)
Hand-testing 89 controllers and 127 triggers is error-prone, and under goal 2 the comparison *is* the definition of done: equal traces.

**The reference.** IKEMEN GO v1.0.0, run from a configuration pinned in `oracle/config/` and recorded with every trace. Its shipped configuration is not MUGEN-like. It loads nine ZSS files into every character (one adds global states and get-hit dust effects), adds a frame of input lag (`ButtonAssist = 1`), resolves opposing directions its own way (`SOCDResolution = 4`, where 0 is the MUGEN setting) and turns on red life (`RedLife = 1`). The pinned configuration sets `ButtonAssist = 0`, `SOCDResolution = 0` and `RedLife = 0`. Which of the nine ZSS files stay is settled in Milestone 0: `system.zss` cannot simply be dropped, because it does the get-hit x acceleration "for backward compatibility".

**Common states on both sides.** `vibugen`'s own `common1.cns` (7.2) is supplied to IKEMEN GO, so the same common states run in the oracle and in Godot. IKEMEN GO's source loads a `common1.cns` found beside the character, in the motif folder or in `data/` before it falls back to its own ZSS rewrite; this is read in its source and not yet run, and Milestone 0 confirms it. Equal traces with our file on both sides prove the runtime. They do not prove that our common states behave as IKEMEN GO's do. That is a second comparison, inside IKEMEN GO: the same character and inputs, once with our file and once with its stock ZSS, with every difference listed and either fixed or accepted with a reason.

**IKEMEN-only code on the oracle's side is an open problem.** Traces can only be equal if whatever the oracle runs also runs in Godot, and three things on IKEMEN GO's side are outside the scope of goal 2. (1) Any of the nine ZSS files that stays in the pinned configuration: `system.zss`, for one, uses IKEMEN-only features such as maps. (2) IKEMEN GO's own common states branch on `mugenVersion(major)`, which is not one of the 127 triggers, so a CNS file limited to those triggers cannot follow the same branches. (3) The FightFX pack the oracle loads, whose animation lengths decide how long hit sparks live. Milestone 0 settles each one. A ZSS file that stays needs a counterpart in the Godot runtime: ported by hand, or compiled directly, since IKEMEN GO's ZSS reader comes with its compiler (4.1; it is in the cut but has not been run). Each IKEMEN-only trigger our common states need becomes either a named exception to the scope or an accepted difference. The oracle is given `vibugen`'s FightFX pack as well, or the pack keeps the same action lengths.

**Driving it is unproven, and is Milestone 0's first experiment after S0.** What IKEMEN GO v1.0.0 offers:
- A per-frame Lua hook, and Lua functions that read position, velocity, facing, helper, explod and projectile counts, variables, hitpause and state number. Some of them read only the debug-selected character, in camera space.
- No Lua function that sets a player's input, no seed setter and no `-seed` flag. Its random generator is owned by the engine.
- A ZSS `assertInput` controller, replays, and quick-match command-line flags.
- It opened an OpenGL 3.3 context when run on a developer machine; no headless option was found.

So Milestone 0 tries, in this order: (1) stock IKEMEN GO driven by an input-driver state that uses `assertInput`; (2) recorded replays; (3) a pinned, patched build that takes an input script and a seed and writes a trace every tick. The patch is the last resort, and it is Go work whatever language the compiler is written in. Each route is tested with two probes: a recognisable input pattern through an active tick and through a hitpause, and a helper spawn with a change of state owner. A route passes when a rerun gives identical output and one changed input gives the expected first difference.

**Inputs are raw inputs per tick, not commands.** IKEMEN GO's own training script asserts raw inputs for WinMUGEN-era characters, because asserted commands can trigger their AI activation codes.

**Random numbers.** `Random` is a trigger, and most of the benchmark characters call it. Traces can only be compared with the oracle's seed fixed.

**The trace.** One record per entity per tick, for players, helpers and projectiles: position, velocity, state number, state owner, state and move type, animation and element, life, power, control, facing, hitpause, targets, and a hash of all variables. Beside it an event log: sounds, explods, palette effects, hits. Comparison starts from a normalised point (both sides in the same state at tick 0 of the scenario).

**Where it runs.** The live oracle needs a GPU and runs on a developer machine. It produces golden traces stored in `oracle/traces/`. CI runs the compiled characters in `godot --headless` and compares them with the stored traces. CI covers the synthetic fixtures, the project's own character and Bola; traces for `kfm` and community characters are produced and compared locally (1.3, 12.9).

**The corpus.** Synthetic test characters, one per controller and trigger family, plus real benchmark characters. `bola-v1.1` is the author's own and is in the repository under `chars/`. The rest are loaded from outside it: `kfm`, `kfm720`, Candy Vegetto (`vegetto.def`), `apelao`, and community characters such as Warusaki3's `cvsguile`/`cvsgouki` and Buckus's `Axel`.

---

## 7. Godot 4.x Target Design (Answering Key Architectural Questions)

This section directly resolves the core Godot design questions, presenting the recommended choice alongside alternatives and tradeoffs so future agents can review and lock decisions.

### 7.1 State Machine Paradigm: Faithful MUGEN Core + Idiomatic Godot Facade (Dual-Layer)

**Question:** *Should Godot emulate MUGEN's state machine mentality or convert into something Godot developers are more familiar with?*

**Analysis:**
- Trying to refactor arbitrary MUGEN `.cns` logic into idiomatic Godot `AnimationTree` + hand-crafted state nodes **cannot keep every character function working**. Complex characters routinely use `Statedef -2/-3` global frame hooks, `ignorehitpause`, `persistent` counters, dynamic `ChangeState value = 1000 + var(30)*10`, recursive self-spawning Helpers, and `TargetState` / `ChangeAnim2` hijacking an opponent's state machine.
- Conversely, exposing raw MUGEN internals (`var(20)`, `Statedef 3020`, `Clsn1` arrays) directly to a Godot game developer makes integration miserable in non-fighting games.

**Recommendation — Dual-Layer Architecture:**
1. **Inner Layer (Deterministic 60Hz Execution Core, Owned by the World):**
   - **One `VibugenWorld` (7.4) owns the single 60Hz tick**, as a fixed-step accumulator inside its `_physics_process(delta)`, independent of monitor refresh rate. Characters never tick themselves: the tick order runs across all players, and a clock per character cannot keep it. Input is latched once per simulation tick.
   - Each tick the world runs every phase over all entities in a fixed order. For a player: `Statedef -3` → `Statedef -2` → `Statedef -1` (CMD) → active `Statedef N`, then physics/velocity, animation/CLSN advance, HitDef/collision resolution, and helper/explod/projectile updates.
   - `docs/tick-spec.md` states the order in full, with its exceptions. Elecbyte's documentation gives these: helpers have no `-3` or `-2`, and `-1` only with keyboard input enabled; `-3` is skipped while a player runs another player's states. Same-tick re-entry after `ChangeState` and the order across players are not in that documentation; they are taken from IKEMEN GO's source and from oracle fixtures.
   - The project's physics rate is tested at 30, 60 and 120 in the Milestone 1 spike. A rate that cannot be made to match is declared unsupported for parity.
2. **Outer Layer (Idiomatic Godot Facade & Pluggable Genre Adapter):**
   - Exposes standard Godot `@export` inspector settings (`profile`, `palette_index`, `scale_multiplier`, `ai_enabled`, `max_health`, `collision_layer`, `collision_mask`).
   - Emits standard Godot signals:
     - `hit_landed(target: Node, hit_info: VibugenHitInfo)`
     - `damage_taken(amount: int, attacker: Node, hit_info: VibugenHitInfo)`
     - `state_changed(old_state: int, new_state: int, semantic_tag: StringName)`
     - `projectile_spawned(projectile: Node2D)`
     - `ko_triggered()`
   - Exposes high-level semantic APIs for external scripts and AI agents:
     - `execute_move(move_name: StringName)` (e.g., `char.execute_move(&"kamehameha")`). **One control surface, the command:** it asserts the move's command (for WinMUGEN-era characters, its raw inputs), and the character's own `Statedef -1` decides whether the move comes out. The manifest gives each move its command and preconditions.
     - `force_state(state_no: int)`: the named escape hatch that bypasses the character's own logic. Parity does not cover what happens after it.
     - `set_movement_intent(direction: Vector2, jump: bool)`
     - `set_target(target_node: Node2D)`
     - `apply_external_damage(amount: int, knockback: Vector2, hitstun_ticks: int)` Its contract is written down in `godot-runtime-guide.md`: which get-hit state is entered and what `GetHitVar` returns afterwards.

### 7.2 Data-Driven Resources vs. Per-Character `.gd` Scripts: **Recommended Hybrid**

**Question:** *Should we go full data-driven (Resources + generic VM) or generate per-character `.gd` scripts?*

| Approach | Pros | Cons |
|---|---|---|
| **Option A: Pure Data-Driven (Bytecode/AST `.tres` + GDScript VM)** | Tiny per-char code footprint; runtime-loadable data; zero generated code to maintain. | A second interpreter running inside GDScript's own, evaluating hundreds of trigger nodes × 20 helpers at 60Hz, with unmeasured speed; opaque to humans & AI agents trying to tweak a single move; poor debugger stack traces in Godot. |
| **Option B: Pure AOT Codegen (Everything in `.gd`)** | Fast execution; readable code. | Embedding thousands of sprite frames, CLSN boxes, and sound tables as GDScript arrays bloats scripts, slows Godot script parsing, and breaks Inspector editing. |
| **Option C: Hybrid — Data-Driven Assets (`.tres`) + AOT-Compiled Modular `.gd` State Scripts (RECOMMENDED)** | **One interpreter, not two** (GDScript's own; speed is measured in Milestone 1, not assumed). **Inspectable & Editable** (assets tweakable in Godot Inspector; state logic readable by humans & AI agents with comments mapping back to original `.sts` lines; changes go in override files, below). **Debugger-friendly** (set Godot breakpoints inside `state_3020()`!). **Multi-engine aligned** (exact same IR → codegen pattern works for UE5 C++ and UE6 Verse!). | Slightly larger `.gd` file count per character (scripts are split by Statedef, and compiled common states are shared between characters by content hash). |

The choice is checked, not assumed. A Milestone 1 benchmark runs the same `kfm` states both ways, as generated code and through a data interpreter in GDScript, and records milliseconds per tick at 1, 2 and 6 instances with 20 helpers, on desktop and in a web export. Generated code stays unless it loses.

**Concrete Split Under Option C:**
- **Godot Resources (`.tres` / `.png` / `.wav`):**
  - `constants.tres` (`VibugenConstants` — `[Data]`, `[Size]`, `[Velocity]`, `[Movement]` editable in Inspector)
  - `animations.tres` (`VibugenAnimSet` — all AIR actions, frames, durations, offsets, flips, blend modes, `Loopstart`, `Clsn1`/`Clsn2` rects), stored as **packed arrays**, not one sub-resource per frame
  - `commands.tres` (`VibugenCommandSet` — parsed `.cmd` motions, charge times, buffer times)
  - `sounds.tres` (`VibugenSoundBank` — `(group, index) -> AudioStream` map)
  - `assets/atlas_*.png` + `assets/palette_bank.png` (8-bit indexed atlases + the palette bank of 6.1)
- **Generated `.gd` Scripts (under `<char>/states/`):**
  - **Split by Statedef**, with a registry keyed by state number, and grouped into files by the source file each state came from. A file per source file is not enough on its own: `kfm` keeps constants and states in one file, and `cvsgouki.cns` is 18,293 lines. The size of a group is set after load time is measured in Milestone 1.
  - **Each state is a static function that takes the entity it runs on and the state's owner**, e.g. `static func state_3020(e: VibugenEntity, owner: VibugenCharData) -> void`. A thrown player runs the thrower's states and a helper runs its root's, so a state cannot be a method of the character. Per-character scripts declare no `class_name`.
  - Expressions follow the value model of 6.2 (32-bit rounding, bottom). Where parity and readability pull apart, parity wins, and readability comes from the comments.
  - Each generated state function includes source-origin comments (e.g., `# Source: prog/hiper.sts:252 [Statedef 3020] — DEMI`) so humans and AI agents can find a move.
  - **What IKEMEN GO's compiled form gives the generator, and what it does not.** The source comment points at the controller's `[State ...]` header line; its trigger lines arrive folded into one expression, with constants already folded. Flags, attributes and state types arrive as packed integers, and parameters by numeric id, named through a table generated from IKEMEN GO's source. **A parameter's default is not in the compiled form at all**: the engine's controller code applies it, so each default has to be read from IKEMEN GO's controller code when the runtime is written.
- **Who owns which file.** Generated files are marked as generated and are **always rewritten** by `compile`. User changes go in the facade script (`<char>.gd`) and in override files under `<char>/overrides/`, which the compiler never writes. `compile` refuses to overwrite a generated file that was edited, unless `--force` is given.
- **Common states.** They are resolved per character: its `stcommon` file, then its own overrides. Where a character names Elecbyte's `common1.cns`, `vibugen`'s own common states stand in (written as CNS in `common/`, to behave as IKEMEN GO's do: 6.3), unless the user supplies Elecbyte's file. Compiled common states are shared between characters by content hash. The engine's special handling of certain state numbers (jump start, guard, get-hit and lie-down states) still applies to a character's state that overrides one of them. Writing them is about 50 states of work.

### 7.3 Godot Scene Hierarchy & Output Directory Layout

```text
res://
├── vibugen_runtime/                  # Shared pure-GDScript runtime (emitted once, idempotent, zero plugin needed!)
│   ├── version.txt                   # Runtime version; each character records the one it was generated for (7.4)
│   ├── VibugenWorld.tscn             # The world node a level instances once (7.4)
│   ├── core/...
│   ├── controllers/...
│   ├── collision/...
│   ├── rendering/palette_palfx.gdshader
│   ├── audio/...
│   ├── common/...                    # vibugen's own compiled common states + its FightFX pack
│   └── adapters/...
└── chars/
    └── bola/                         # One self-contained folder per compiled character
        ├── bola.tscn                 # Ready-to-instantiate Godot scene!
        ├── bola.gd                   # Idiomatic Godot Facade (extends VibugenCharacter)
        ├── bola.vibugen.json         # Machine-readable semantic manifest (moves, frame data, AI hooks)
        ├── bola.godot.json           # Backend binding: scene path, signals, suggested attack states
        ├── AGENTS.md                 # Concise integration guide tailored to this character
        ├── data/
        │   ├── constants.tres
        │   ├── animations.tres
        │   ├── commands.tres
        │   └── sounds.tres
        ├── states/                   # GENERATED, always rewritten by compile (7.2)
        │   ├── state_registry.gd     # Maps statedef IDs -> static state functions
        │   ├── cmd.gd                # Statedef -1
        │   ├── negative.gd           # Statedef -2 and -3
        │   └── normal.gd, especial.gd, hiper.gd, ...   # One per state file the .def names, split further by Statedef when large
        ├── overrides/                # User-owned; the compiler never writes here
        └── assets/
            ├── sprites/atlas_0.png ...
            ├── palette_bank.png      # One row per palette (6.1); its .import file is emitted too
            └── audio/snd_0_0.wav ...
```

**Godot Scene Tree (`bola.tscn`):**
```text
Bola (CharacterBody2D)  [script: bola.gd -> VibugenCharacter]
├── VisualRoot (Node2D)
│   ├── ShadowSprite (Sprite2D)                  # Optional MUGEN ground shadow / 2.5D Z shadow
│   ├── AfterImageLayer (Node2D)                 # Pooled ghost sprites for AfterImage controller
│   └── MainSprite (Sprite2D)                    # ShaderMaterial: palette_palfx.gdshader
├── PhysicsBodyShape (CollisionShape2D)          # Active in Platformer / Beat 'em Up profiles (disabled in pure Fighting pushbox mode)
├── Hurtbox (Area2D)                             # Only for hits FROM non-vibugen bodies; ignores vibugen entities (7.5)
└── GenreAdapter (Node)                          # Swappable adapter: FightingAdapter | BeatEmUpAdapter | PlatformerAdapter
```

**Helpers, explods and projectiles are not children of the character.** Their state is held by the simulation in `VibugenWorld`, and their nodes live in the world's own containers and only show that state. A helper is hit, targeted and ticked like any other entity, in the world's order. The audio pool is at world level for the same reason: channel 0 stops when the player is hit, `StopSnd -1` stops everyone's sounds, and panning has a stated mapping (`tick-spec.md`).

### 7.4 Standalone vs. Multi-Character Shared Runtime (Solving the Autoload Question)

**Question:** *What should be shared across multiple compiled chars in the same Godot project? Should we use a Godot Autoload?*

**Analysis:**
- Duplicating the ~3,000–5,000-line MUGEN runtime into every single character folder causes massive bloat and `class_name` collisions when a project imports 10 characters.
- Conversely, *requiring* a user to manually configure a Godot Autoload in `Project Settings -> Globals` before they can even drag `bola.tscn` into a scene violates the "zero-friction drop-in" goal.

**Recommendation — Shared Runtime, an Explicit World, No Autoload:**
1. **One shared runtime.** `vibugen compile` writes the runtime to `res://vibugen_runtime/` and the character to `res://chars/<name>/`. No plugin, no Autoload and no fixed global node name.
2. **The world is a node the level author places.** The compiler emits `VibugenWorld.tscn`; a level, the arena and the examples instance it once. A character finds its world by walking up from itself. Characters under the same world fight each other.
3. **A fallback for the one-character case.** With no world above it, a character creates one under the current scene (not under the root), and it is freed with that scene. Dragging a single `bola.tscn` into a scene still works with no setup.
4. **What the world owns.** The tick (7.1) and everything match-global: `SuperPause`, `Pause`, `BGPalFX`, `AllPalFX`, `EnvShake`, `EnvColor`, the entity registry behind `enemynear`/`p2dist`/`NumHelper`/`PlayerID`, `GameTime`, hit resolution, helpers, explods and projectiles, and the audio pool.
5. **Runtime versions.** Each character records the runtime version it was generated for. `compile` refuses to replace a runtime that existing characters do not match, and offers to re-emit them.
6. `vibugen init-godot` stays optional. It can add a `VibugenWorld` to a scene for the user. It never edits `project.godot`.
7. **`--runtime-mode bundled` is deferred past Milestone 4.** Two copies of the runtime in one project are two worlds and two sets of script classes, so their characters could not interact. If it returns, it is documented as "this character is alone in its world".

### 7.5 Multi-Genre Output Design: Shared vs. Genre-Specific Code

**Question:** *For Fighting, Beat 'em Up, and 2D Platformer outputs — how much Godot code is shared vs. unique?*

The compiled character (assets, data, states) is **identical for every genre**: `--profile` only picks the adapter written into the scene. Genre differences live behind **one environment interface** that the core calls for floor, bounds, screen rectangle, opponents, round state, pause scope and damage sink, with one implementation per profile. Parity (goal 2) is promised for `fighting` only. Each other profile ships a table of every trigger and controller whose meaning it changes (`RoundState`, edge distances, `ScreenPos`, camera, `SuperPause` scope, `Pos Y`, `enemynear`) in `docs/profile-tables.md`, and the compile report lists which of a character's states use them.

| Concern | Fighting Game Profile (`fighting`) | 2.5D Beat 'em Up Profile (`beatemup`) | 2D Platformer Profile (`platformer`) |
|---|---|---|---|
| **Coordinate & Physics Model** | Flat 2D stage (`floor_y = 0`), stage left/right walls, pushbox separation, corner pushback, auto-facing opponent. | **2.5D X/Z ground plane + Y jump altitude** (inspired by OpenBOR). `z_index` Y-sorting; walkable lane min/max Z bounds; manual facing (no auto-turn). An ordinary character has no depth data, so lane behaviour comes from a lane profile with defaults in the manifest. | **Godot `CharacterBody2D` (`move_and_slide()`)** against `TileMapLayer` / `StaticBody2D` geometry, slopes, and one-way platforms. Manual left/right facing. |
| **How MUGEN `Pos Y` Works** | Exact MUGEN world Y (`0` = ground, `< 0` = air). | Altitude above entity's Z-lane ground (`0` = grounded on lane, `< 0` = airborne). | **Constraints, not yet a model.** World Y for every query between characters. A ground reference that is held while airborne, so jumping between heights or walking off a ledge does not snap `Pos Y`. An explicit ledge-fall transition into the character's own fall states. MUGEN's integrator produces the motion and Godot resolves it against geometry. The plain rule "altitude above the floor, `0` whenever `is_on_floor()`" breaks real characters. The Milestone 1 spike picks the model. |
| **Collision & Hit Detection** | Analytical 60Hz `Clsn1`/`Clsn2` AABB checks inside `VibugenWorld`, with HitDef priority/clash rules. **Between vibugen entities this is the only hit authority, in every profile.** | The same analytical checks, gated by **Z-depth tolerance** (`abs(attacker.z - defender.z) <= z_hit_band`). Non-vibugen bodies as in the platformer column. | The same analytical checks between vibugen entities. Against **non-vibugen bodies**, a hit is decided inside the world tick by a direct shape query (the Godot mechanism is chosen in the Milestone 1 spike) and delivered through a written damage contract. The character's `Hurtbox` `Area2D` only receives hits from foreign hitboxes and ignores vibugen entities, so no hit is resolved twice. |
| **Target Resolution (`enemynear`, `p2dist`)** | Opponent fighter(s) in match. | Nearest hostile entity within lane/aggro radius (auto-updated as enemies die/spawn). | Nearest hostile node in configured Godot group (e.g., `"enemies"` or `"player"`). If none in range, safe virtual far-distance fallback so triggers don't misfire. |
| **Input Mapping** | Full 6-button MUGEN `.cmd` buffer (motion inputs relative to opponent facing). | Directional 8-way walk/run + simplified 2–3 button combo chains + optional 1-button special shortcuts mapped from Semantic Manifest. | Standard platformer controls (Left/Right/Jump + Attack/Special bindings), optional variable jump height & coyote time, **OR driven by `EnemyAIAdapter`** (patrol/chase/attack) when used as an enemy/boss! |
| **Hits and Custom Throws on Non-MUGEN Victims** | Full native custom-state execution (`p2stateno`, `ChangeAnim2`, `TargetBind`). | **`NonMugenVictimFallback`:** if the target is a plain Godot body, the contract covers **ordinary HitDef hits** first (damage, knockback, hitstun: the common case), then throws: `TargetBind` (moves the body to the bind offset), `TargetLifeAdd`/`LifeSet` (damage through the Godot interface), `TargetVelSet` (knockback), and a clean release when the throw ends. | The same fallback. Whether a throw on a plain body is done by a proxy that runs the attacker's custom states for the victim, or by an opt-in capability contract that rejects what a body cannot do, is chosen in Milestone 3's design, with `kfm`'s throw and Bola's `Demi` as the test cases. |

> **Important Architectural Win:** Because the genre behavior lives in a swappable `GenreAdapter` component, a single compiled character can even switch profiles or have its adapter swapped without recompiling all its sprites and states!

---

## 8. Making `vibugen` AI-Agent Friendly

To make prompts like *"use vibugen to take character ABC and put it as one of the enemies in my game XYZ"* work reliably across coding agents (Antigravity, Claude Code, Codex, Cursor, Gemini CLI), we combine **four complementary layers** rather than relying on docs alone (a fifth, an MCP server, is deferred: 8.4):

### 8.1 Pillar 1 — Deterministic, JSON-First CLI (`vibugen`)
Every command supports `--json` machine-readable output and clear exit codes:
- `vibugen inspect <char.def> --json` — Prints metadata, MUGEN version, palettes, sprite/sound counts, compatibility warnings, FightFX dependencies, and detected AI mechanism.
- `vibugen analyze <char.def> --json` — Performs static analysis of `.cmd`/`.cns`/`.air` and outputs the full Semantic Character Manifest.
- `vibugen compile <char.def> --target godot4 --profile platformer --role enemy --out <godot_proj>/chars/<name> --json` — Compiles the character and emits exact paths, signals, and integration instructions.
- `vibugen compile ... --dry-run --json` — Returns the file plan with content hashes and writes nothing. Compiling the same input twice gives the same bytes.
- `vibugen verify <godot_proj> --char <name> --godot-bin <path> --json` — Runs a headless Godot smoke test verifying zero script compile errors, clean instantiation, animation playback, move execution, and hitbox/signal firing. It ends with an in-game check: the character deals damage, takes damage and dies.

### 8.2 Pillar 2 — Auto-Generated Semantic Character Manifest (`<char>.vibugen.json`)
A raw MUGEN character can have 5,000+ lines of `.cns` with cryptic state numbers (`1000`, `1210`, `3020`). An AI agent integrating that character as an enemy shouldn't have to reverse-engineer state IDs from scratch.

The analyzer automatically emits `<char>.vibugen.json`:
```json
{
  "schema_version": "1.0",
  "character": { "name": "Bola", "author": "vib", "mugen_version": "04,14,2001", "localcoord": [320, 240] },
  "ai_detection": { "uses_ailevel": false, "legacy_ai_var": 55, "has_builtin_ai": true },
  "semantic_moves": {
    "idle": [0],
    "walk_fwd": [20],
    "jump": [40, 50],
    "normals": [
      { "state": 200, "name": "Stand Light Punch", "name_source": "guess", "startup": 4, "active": 3, "recovery": 8, "damage": 10, "range_px": 55, "source": "measured" }
    ],
    "specials": [
      { "state": 1600, "name": "EarthQuake", "name_source": "guess", "cmd": "down+b", "air_only": true, "range_px": 180, "tags": ["aoe", "knockdown"], "source": "estimated", "confidence": 0.6 }
    ],
    "hypers": [
      { "state": 3020, "name": "Demi", "cmd": "down+a+b", "power_cost": 2000, "spawns_helper": true, "uses_target_state": true }
    ]
  }
}
```

Every value says where it came from. **Measured** values come from running the compiled character in headless Godot (`vibugen analyze --measure`, which needs a Godot binary). **Estimated** values are read statically from the CNS and AIR and carry a confidence. Move names and classes are guesses and are marked as such, and nothing the code generator emits depends on the move classifier. The numbers in the example are illustrative.

The Godot binding (scene path, signals, suggested attack states) is written by the Godot backend to `<char>.godot.json`. It is not part of the shared manifest.

### 8.3 Pillar 3 — Portable Agent Skill (`skills/vibugen-integrate/SKILL.md`) + Generated `AGENTS.md`
- **Skill (`SKILL.md`):** Ships in the `vibugen` repo (and installable into any agent's skill directory). Gives agents an exact step-by-step playbook:
  1. Inspect the user's existing Godot project (detect player/enemy base classes, health/damage conventions, collision layers, physics scale, tile size).
  2. Run `vibugen inspect` & `vibugen analyze` on the MUGEN character.
  3. Choose the matching `--profile` (`fighting`, `beatemup`, `platformer`) and `--role` (`player`, `enemy`, `boss`).
  4. Compile into the project, generate a thin game-specific glue script connecting `hit_landed` / `damage_taken` / `ko_triggered` to the game's native health/score/camera system, and tune `scale_multiplier` to match the game's sprite proportions.
  5. Run `vibugen verify` (`godot --headless`) to confirm zero parse/runtime errors.
- **Per-Character `AGENTS.md`:** Generated right alongside `<char>.tscn` so any agent opening the Godot project later immediately knows how to control or customize that character.

### 8.4 Pillar 4 — MCP Server (Deferred)
Not built in Milestones 0–4. The CLI's JSON output already serves agents that work in a terminal. An MCP server would be a thin wrapper over the same commands (`inspect`, `analyze`, `compile`, `verify`), and it is added when an agent workflow actually needs one.

### 8.5 Pillar 5 — Headless Godot Verification Harness
Agents make mistakes when wiring collision layers or signal signatures blindly. `vibugen verify` invokes `godot --headless` with a generated verification script that instantiates the character inside the target project, steps 180 ticks, triggers sample moves from the manifest, checks for Godot script errors/warnings, and prints a structured JSON pass/fail report. The report includes the in-game check of 8.1: the character deals damage, is damaged and dies.

---

## 9. Example Consumer Godot Games (Validation & Showcase Suite)

Building and maintaining three concrete Godot 4.x consumer games validates every profile and provides copy-pasteable integration patterns for both humans and AI agents:

| # | Example Game | Recommended Base / Approach | License | What It Proves |
|---|---|---|---|---|
| **1** | **Fighting Arena (`examples/godot-fighting-arena`)** | **A test harness first, a game second.** In Milestone 1 it is the trace harness: two characters, scripted inputs, a live CLSN1/CLSN2 hitbox overlay, a trace out. Round manager, lifebars, powerbars, camera zoom/bounds and SuperPause darkening come later and do not compete with Milestone 1's compiler work. Study [panthavma/castagne](https://github.com/panthavma/castagne) for Godot fighting-game UX patterns, but keep the example zero-dependency. | MIT (ours) | Fighting-profile parity with IKEMEN GO; runs compiled characters against the stored oracle traces; validates complex chars locally (`kfm`, `kfm720`, `bola`, `vegetto`, `cvsguile`, `cvsgouki`). |
| **2** | **2D Platformer (`examples/godot-platformer-demo`)** | **A thin harness `vibugen` owns:** a tilemap level with ledges at two heights, slopes, a moving platform and a plain Godot enemy. As an optional extra, a fork of [Brackeys/first-game-in-godot](https://github.com/Brackeys/first-game-in-godot) (**The Unlicense** + CC0 pixel art, last pushed 2024-05) or Godot's official [`godot-demo-projects/2d/platformer`](https://github.com/godotengine/godot-demo-projects) (**MIT**) shows a drop-in into an existing game. | MIT (ours); Unlicense / CC0 or MIT for the fork | Proves both **playable hero** (running/jumping/fighting on tilemaps with the `Pos Y` model of 7.5) AND **character as a platformer enemy/boss** (using `EnemyAIAdapter` + `NonMugenVictimFallback`). |
| **3** | **2.5D Beat 'em Up (`examples/godot-beatemup-demo`)** | **A thin harness `vibugen` owns:** lanes, a wave of plain Godot enemies, Y-sorting. [quiver-dev/template-beat-em-up](https://github.com/quiver-dev/template-beat-em-up) ("Downtown Beatdown", 134 stars, **MIT**, lanes, combos, enemy waves) is an optional extra and not the base: it was written for Godot 4.0 and last pushed in 2024-03. | MIT (ours); MIT for the template | Proves 2.5D X/Z lane movement, Z-depth hit bands, Y-sorting, multi-enemy wave combat, and dropping a brawler character into a Streets of Rage-style Godot game. The costs specific to this profile are lanes for characters that have no depth data and throws on plain Godot bodies (7.5). |

**What the examples ship with.** No Elecbyte content and no third-party character. The committed examples use an original character made for the project (sprites, sounds and states, licensed for shipped games) and the synthetic fixtures. `kfm` and community characters are loaded from a local folder outside the repository for the gates that name them.

---

## 10. Longer-Term Roadmap: Scenarios/Stages, UE 5.9 PaperZD, and UE6 Verse

> The Unreal and Verse details in this section are a sketch. They do not bind the IR, and nothing in Milestones 0–5 is decided by them. Engine versions and dates are as stated by their vendors in late 2026 and are not verified here.

### 10.1 MUGEN Scenarios / Stages (Post-Milestone 4)
- **Shared Frontend & IR (`StageIR`):** Parse stage `.def` (`[Info]`, `[Camera]`, `[PlayerInfo]`, `[Bound]`, `[StageInfo]`, `[Shadow]`, `[Reflection]`, `[Music]`, `[BGdef]`, `[BG ...]`, `[BGCtrlDef]`, `[BGCtrl]`), supporting static sprites, animated backgrounds, `delta` parallax factors, `velocity`, `tile`/`tilespacing`, `sinx`/`siny` oscillation, floor **parallax** (`type = parallax`, `xscale` / `width` perspective skew — e.g., classic SF2 floors!), stage zoom (`zoffset`, `zoomin`/`zoomout`), and BGM tracks.
- **Godot 4.x Stage Backend:** Emits a standalone `<stage>.tscn` using `Node2D` + `Parallax2D` (or custom camera-driven parallax script + perspective-floor `CanvasItem` shader for true SF2-style trapezoidal `type = parallax` floors!), `AudioStreamPlayer` BGM, camera bounds metadata, and optional collision floor/wall generators so MUGEN stages can even serve as backgrounds or arenas for Beat 'em Up / Platformer levels!

### 10.2 Unreal Engine 5.9 Backend (C++ + Blueprints + PaperZD)
> *Ecosystem note (late 2026):* UE 5.9 Preview introduces native AI-assisted editor workflows (**Unreal MCP**, Unreal Assistant) alongside Unreal's established Editor Python API; **PaperZD** remains the standard 2D animation & AnimBP plugin for UE5.
- **Why our IR scales cleanly:**
  - `CharacterIR` → **Generated C++ (`UVibugenCharacterComponent` / `AVibugenCharacter` subclasses)** implementing the compiled state functions at native C++ speed, zero Blueprint spaghetti!
  - `BakedAssetBundle` → Exports sprites, the palette bank, and `.wav` files + generates an **Unreal Editor Python / Unreal MCP import manifest** that creates `UPaperSprite`, `UPaperFlipbook`, `UPaperZDAnimSequence`, `UMaterialInstanceConstant` (palette + `PalFX` shader), and `USoundWave` assets automatically inside Unreal Editor (never reverse-engineering proprietary binary `.uasset` files!).
  - **PaperZD Integration:** Maps MUGEN Actions to PaperZD Animation Sequences + notifies (synced to frame ticks for sound/VFX/CLSN notifies), exposing Blueprint-callable events (`OnHitLanded`, `OnDamageTaken`, `ExecuteMove`) and Blueprint-swappable Genre Adapters (`Fighting`, `BeatEmUp` 2.5D Paper2D, `Platformer` `UCharacterMovementComponent`).

### 10.3 Unreal Engine 6 Backend (Scene Graph + Verse)
> *Ecosystem note (late 2026):* Epic's UE6 roadmap (Early Access targeted late 2027) unifies UE and UEFN around **Scene Graph** and **Verse**, moving away from legacy Actors and traditional Blueprints.
- **Architectural Preparation Today:**
  - Keep the IR free of Godot types and of node-tree assumptions. Anything more specific waits for Milestone 6.

---

## 11. Phased Implementation Milestones & Acceptance Criteria

### Milestone 0 — Spikes, Oracle & Synthetic Test Corpus
- **Spike S0, the language (4.1): done.** The compiler is Go, on IKEMEN GO's own compiler.
- **Oracle drivability (6.3):** try stock IKEMEN GO with an `assertInput` driver, then replays, then a patched build, each with the two probes.
- Pin the oracle configuration in `oracle/config/` and decide which of IKEMEN GO's nine ZSS files stay. For each file that stays, for each IKEMEN-only trigger the common states need, and for the FightFX pack the oracle loads, record how the Godot side matches it (6.3).
- Answer the open questions with one fixture each, run in IKEMEN GO: whether `&&` and `||` short-circuit inside an expression; whether nested redirects are accepted; which value wins when a controller repeats a parameter; that a supplied `common1.cns` is the one that runs; what `freqmul` does to pitch. The compile-side answers to the first three are in 6.2; these fixtures confirm them at run time.
- Build an SFF and SND writer (or name an existing tool) so synthetic fixtures can exist, and create 5 clean-room fixtures covering basic movement, HitDef, Projectile, Helper, and PalFX.
- Start `compiler/` as a Go module from `spikes/s0`: the cut, the generated tables and the lifter. Close the spike's limits (4.1): an automatic check that a tree holds everything its bytecode did, the character's constants and `[Files]` lookup, the configuration's common files, and a report of IKEMEN-only controllers and triggers.
- **Exit Gate:** S0 has a recorded result. Scripted inputs go into IKEMEN GO and a trace comes out. Two runs are identical for a fixture that uses `Random`. A deliberately changed input gives the expected first difference. Every question above has a recorded answer in `ir-spec.md` or `ikemen-vs-mugen.md`.

### Milestone 1 — Vertical Slice: `kfm` Compiled & Playable in Godot 4.x (Fighting Profile)
- Frontend: SFFv1 + SFFv2 decoders, `.act` palettes, AIR + CLSN, SND, DEF/CMD/CNS (core subset).
- `CharacterIR` with the value model of 6.2, the indexed atlas + palette-bank baker with emitted `.import` files, and `palette_palfx.gdshader`, checked by a golden-image test for blend modes and index-texture import.
- Godot 4.x backend emitting `kfm.tscn`, `.tres` resources, static state functions, and `res://vibugen_runtime/` with the world-owned tick and `FightingAdapter`.
- The first of `vibugen`'s own common states, enough for `kfm`'s scenarios, with the ours-against-stock comparison inside IKEMEN GO (6.3).
- The project's own character, first version (movement, a few normals, one special, one throw; sprites and sounds licensed for shipped games), for CI and the examples. It grows through Milestones 2 and 3.
- `examples/godot-fighting-arena` as a trace harness (two characters, scripted inputs, hitbox overlay).
- Benchmarks: the same `kfm` states as generated code and through a data interpreter (7.2); milliseconds per tick for `kfm` and for the heaviest benchmark character, on desktop and in a web export, at 1, 2 and 6 instances, against a stated budget.
- **Platformer spike at the end:** `kfm` walks off a ledge, lands at two heights, and hits and throws a plain Godot body, with the project at 30, 60 and 120 physics ticks. It settles the `Pos Y` model, the shape-query mechanism and the Godot floor version before Milestone 2 builds on them.
- **Exit Gate:** Trace equality with IKEMEN GO for `kfm` against `kfm` and `kfm` against `kfm720` on scripted scenarios (movement, normals, specials, supers, guard, knockdown, throw), run locally. The speed measurements are recorded against the budget. The golden-image test passes. The platformer spike has a written result.

### Milestone 2 — Full Controller & Trigger Coverage, Oracle Parity
- Complete the 89 state controllers and 127 triggers at parameter level, in families: expressions and redirects; hit resolution (`HitDef`, `ReversalDef`, `HitOverride`, guard, juggle, targets); helpers, explods and projectiles; global effects (`SuperPause`/`Pause`, `PalFX`/`BGPalFX`/`AllPalFX`, `AfterImage`, `EnvShake`, `AngleDraw`/`Trans`); audio (`PlaySnd` with `freqmul`, channels).
- Complete `vibugen`'s own common states and FightFX pack.
- Run the differential oracle suite across the synthetic fixtures and, locally, the benchmark characters (`kfm`, `kfm720`, `bola-v1.1`, `vegetto`, `apelao`, `cvsguile`, `cvsgouki`, `Axel`).
- **Exit Gate:** No unexplained trace difference on the benchmark characters, including Bola's recursive `Demi` helpers and `xPAUSE` time freeze and Candy Vegetto's trigonometric flight. The parity matrix is complete at parameter level, seeded from the 89 and 127 documented entries, with every exception listed by name and reason. The differences between our common states and IKEMEN GO's are listed and each is closed or accepted.

### Milestone 3 — Multi-Genre Profiles (Platformer & Beat 'em Up) + Example Games
- Implement the environment interface for the platformer (`CharacterBody2D` physics, the `Pos Y` model from the spike, shape queries and hurtbox for foreign bodies, `EnemyAIAdapter`) and for the beat 'em up (2.5D X/Z ground plane + Y jump altitude, Z-hit tolerance band, Y-sorting, multi-enemy targeting, the lane profile).
- Design the victim contract for non-vibugen bodies (proxy or capability contract, 7.5) against `kfm`'s throw and Bola's `Demi`.
- Publish `docs/profile-tables.md`, and list in the compile report which of a character's states use a changed trigger or controller.
- Build `examples/godot-platformer-demo` and `examples/godot-beatemup-demo` as thin harnesses (section 9).
- **Exit Gate:** Scripted scenarios pass for each profile, with the character as hero and as enemy: ledge fall, landing at two heights, a hit and a throw on a plain body, the lane hit band, a wave of enemies. The profile tables are published. The same compiled character (states, data and assets, identical by content hash) is used by all three examples; only the adapter written into its scene differs.

### Milestone 4 — AI-Agent Integration Stack & Developer Polish
- Finalize the manifest schema with measured and estimated values (8.2), the move classifier, and the per-char `AGENTS.md`.
- Ship `skills/vibugen-integrate/SKILL.md` and `vibugen verify` with its in-game check. No MCP server (8.4).
- End-to-end benchmark: give a fresh AI coding agent a Godot game and a character, prompt *"use vibugen to add this character as an enemy"*, and check the result.
- **Exit Gate:** The agent completes the integration with zero manual edits and `vibugen verify` passes, including the in-game check that the character deals damage, is damaged and dies. Repeated over at least three different small games and three runs each, with the success rate reported.

### Milestone 5 — MUGEN Scenarios / Stages (Godot 4.x)
- Implement `StageIR` (`BGdef`, `BG`, `BGCtrl`, perspective `parallax` shader, animated tiles, camera bounds/zoom, BGM).
- Test against stages with multi-layer vertical scrolling and a perspective floor.
- **Exit Gate:** For a named set of test stages, renders at fixed camera positions match IKEMEN GO screenshots within a stated tolerance (golden images), and camera bounds match.

### Milestone 6 — Second Engine Backend: Unreal Engine 5.9 (PaperZD) & UE6 Verse Prep
- Implement a second backend (`compiler/backend-ue5-paperzd/`) and its runtime.
- Follow up with a Verse backend once UE6 Early Access lands.
- **Exit Gate:** The second backend is built without changing an IR type (any change is counted and listed), and its runtime reproduces the same stored traces for the `kfm` scenarios. This is the first real test of goal 6.

### Long-Term, After the Milestones
- IKEMEN-only features: ZSS, IKEMEN GO's added controllers and triggers, its Z axis, Tag mode (1.2).
- Only if needed: `--runtime-mode bundled`, an MCP server, a reference interpreter over the IR.

---

## 12. Blind Spots, Risks & Technical Pitfalls to Watch Out For

Future agents and maintainers should explicitly account for these non-obvious pitfalls:

1. **Fixed 60Hz Sub-Stepping vs. High-Refresh Monitors:** MUGEN physics, animation frame counts, `Time`, `AnimTime`, `SuperPause`, and hitstun are hardcoded to **60 ticks/sec**. If a Godot project runs physics at 120Hz or 30Hz, compiled characters will run at 2× or 0.5× speed unless `VibugenWorld` drives the simulation with a deterministic 60Hz fixed-step accumulator (interpolating visual position smoothly if needed). How `move_and_slide` and shape queries behave when the simulation ticks 0 or 2 times in one physics frame is not known; the Milestone 1 spike tests 30, 60 and 120.
2. **Common-Asset Dependency in Standalone Characters:** Many characters trigger `PlaySnd value = F5,4` or `Explod anim = F3`, and every `HitDef` uses the common sparks and sounds by default with no prefix at all (6.2 item 5). Without `vibugen`'s own FightFX pack in `vibugen_runtime/common/`, standalone characters silently lose hit sparks, guard sparks, and common sound effects.
3. **`TargetState` & `ChangeAnim2` Against Non-MUGEN Enemies:** In fighting mode, throws/hypers put P2 into a custom state owned by P1 (`p2stateno`). In a platformer or beat 'em up, the victim is likely a standard Godot `CharacterBody2D` enemy (e.g., a slime or thug) with no MUGEN state machine. **`NonMugenVictimFallback`** is mandatory — otherwise throws/command grabs either do nothing or crash trying to set `target.stateno`. The fallback has to cover ordinary `HitDef` hits too, which are the common case, not only throws (7.5).
4. **Palette & `PalFX` Accuracy Without Runtime SFF Loading:** Baking RGBA sprites kills palette swaps and `PalFX`/`AfterImage`. 8-bit index atlases + a palette bank + `palette_palfx.gdshader` are the approach (6.1). Per-sprite palettes, `RemapPal`, the blend modes and Godot's import settings are where it can go wrong, and the Milestone 1 golden-image test is the check.
5. **`Pos Y` Coordinate Trap in Platformers:** MUGEN states assume `Pos Y == 0` means grounded and `Pos Y < 0` means airborne. On a Godot platformer ledge at `global_position.y = -350`, raw Y breaks every jump, landing, and aerial special trigger. The plain fix, altitude above the floor with `0.0` whenever `is_on_floor()`, breaks real characters too; 7.5 states the constraints and the Milestone 1 spike picks the model.
6. **Permissive Legacy Parsing & Encoding Diversity:** Never assume UTF-8 or valid strict CNS syntax. Real characters mix CP1252, Shift-JIS, uppercase/lowercase Windows paths, duplicate keys, typos (`lenght`, `type = Sn`), and unguarded `enemy(1)` triggers. Match IKEMEN GO's permissive recovery and emit lint warnings.
7. **Legacy `var(59)` / `var(55)` AI vs. External Enemy AI:** When dropping an old MUGEN character into a game as an enemy, its built-in `.cmd` AI might fight the game's enemy AI or refuse to activate because MUGEN 1.0's `AILevel` isn't checked. `EnemyAIAdapter` should offer two modes: (a) **External AI Mode** (the game's behavior script asserts commands through `execute_move`, and the character's own `Statedef -1` still decides; it is not suppressed), and (b) **Native MUGEN AI Mode** (drive `AILevel` and/or auto-detected legacy AI variable).
8. **Audio `freqmul` Pitch Scaling & Channel Interrupts:** `PlaySnd` supports `channel`, `lowpriority`, `freqmul`, `loop`, and `pan`. Godot's `AudioStreamPlayer.pitch_scale` maps to `freqmul`. Elecbyte's 1.1 documentation describes `freqmul` with no caveat; what IKEMEN GO does with it is a Milestone 0 fixture. The pool is at world level, with channel 0 stopping when the player is hit and `StopSnd -1` stopping everyone's sounds (7.3).
9. **Copyright & Legal Hygiene for `vibugen`:** Never commit ripped Capcom/SNK/DBZ/Nintendo community characters into the `vibugen` git repository. Keep the repo's CI suite 100% clean-room (synthetic MIT/CC0 characters + explicitly permitted original characters), and load community regression characters from a local out-of-repo directory (`VIBUGEN_TEST_CORPUS=<a folder outside the repo>`). Elecbyte's own files (`data/`, `kfm`) are licensed non-commercial and stay out of the repository and the examples as well (1.3).
10. **Godot Coordinate & Scale Normalization:** MUGEN uses pixel coordinates relative to `localcoord` (typically `320×240`, `640×480`, or `1280×720`) with Y-down in screen space and negative Y = upward velocity/position — which **matches Godot's Y-down 2D axis!** (unlike Unreal, where Z is up). Scaling is more than one factor: positions are simulated in one game space and expressions are evaluated in the state owner's `localcoord`, because vectors between characters scale by the ratio of coordinate-space widths and a thrown character runs states written in the thrower's space. `kfm` (320×240) against `kfm720` (1280×720) is the fixture..
11. **Random Numbers:** `Random` is a trigger and most benchmark characters call it. A trace only compares with the oracle when the seed is fixed on both sides, and stock IKEMEN GO has no seed setter (6.3).
12. **The Target Is a Pinned Version:** Parity is with IKEMEN GO v1.0.0 under the pinned configuration. A newer IKEMEN GO release is adopted on purpose, by regenerating the traces and reviewing every change, never by drift.
13. **Things Read but Not Yet Run:** That IKEMEN GO loads a supplied `common1.cns`, how its Lua trace functions behave for entities other than the selected player, and everything this plan says about how Godot behaves (import of index textures, physics at other tick rates, blend modes) are read or inferred. Each has a named check in Milestone 0 or 1. The same goes for what spike S0 read on the compile side (6.2): which side of `&&` is evaluated, that nested redirects compile, that the first of a repeated parameter is kept.

---

## 13. Architectural Decisions

The five decisions this plan first left open, as settled on 2026-12-09 after a review by nine models, followed by four more that the review raised.

| # | Decision | Settled As | Alternative Not Taken |
|---|---|---|---|
| **D1** | **Compiler Core Language** | **Go, on IKEMEN GO's own compiler** (4.1). Spike S0 passed its four criteria on 2026-12-09 | Rust with its own frontend; TypeScript; Python |
| **D2** | **State Logic Execution in Godot** | **Hybrid kept:** `.tres` data + generated `.gd` states, each a static function over the executing entity; generated files always rewritten, user changes in override files (7.2). Checked by the Milestone 1 benchmark | A data interpreter in GDScript, unless the benchmark shows generated code loses |
| **D3** | **Godot Shared Runtime Packaging** | **Shared `res://vibugen_runtime/`**, a `VibugenWorld` node the level author places, a fallback world for the one-character case, a runtime version check (7.4) | A mandatory Autoload or EditorPlugin; a world created lazily under the root; `--runtime-mode bundled` (deferred) |
| **D4** | **Collision Strategy Across Genres** | **Analytical CLSN checks are the only hit authority** between vibugen entities in every profile; shape queries and a hurtbox for non-vibugen bodies, with a written damage contract (7.5) | Pure `Area2D` everywhere; a two-way `Area2D` bridge |
| **D5** | **First Consumer Example Order** | **Fighting arena first** (as a trace harness), with a thin platformer spike at the end of Milestone 1; platformer and beat 'em up examples in Milestone 3 | Platformer first |
| **D6** | **What Parity Is Measured Against** | **IKEMEN GO v1.0.0** under a pinned configuration, for its MUGEN-compatible part (goal 2). MUGEN 1.1b1 is not run | MUGEN itself (Elecbyte's documentation first, MUGEN 1.1b1 second, IKEMEN GO third) |
| **D7** | **Which Profiles the Promise Covers** | **Fighting only.** Platformer and beat 'em up are documented adaptations (7.5) | Parity claimed in every profile |
| **D8** | **Where the Behaviour Is Written** | **Once per engine**, held together by the tick specification, the profile tables and the stored traces (3.1). A reference interpreter over the IR is deferred | A reference interpreter in the compiler core now; one runtime description emitted per engine |
| **D9** | **Common States and FightFX** | **`vibugen`'s own**, written to behave as IKEMEN GO's do and compared with them (6.3, 7.2). Elecbyte's files and `kfm` stay out of the repository and the examples | Shipping Elecbyte's non-commercial files; compiling IKEMEN GO's ZSS rewrite |

**Still open, each decided by a named test and not by a vote:**

| Question | Decided By |
|---|---|
| Can stock IKEMEN GO be driven with scripted inputs and a fixed seed, or does it need a patch? | Milestone 0 probes (6.3) |
| At run time: that `&&` and `||` evaluate both sides inside a controller, what a nested redirect evaluates to, that the first of a repeated parameter wins, what `freqmul` does | One fixture each in IKEMEN GO, Milestone 0. The compile-side answers are in 6.2 |
| Which of IKEMEN GO's nine ZSS files stay in the pinned configuration? | Milestone 0 |
| What matches IKEMEN GO's kept ZSS files, its `mugenVersion` branches and its FightFX pack on the Godot side? | Milestone 0 (6.3) |
| Generated GDScript or a data interpreter | Milestone 1 benchmark (7.2) |
| Which Godot mechanism covers the blend modes, and do index textures survive import? | Milestone 1 golden-image test (6.1) |
| The platformer `Pos Y` model, the shape-query mechanism, and behaviour at 30/60/120 physics ticks | Milestone 1 platformer spike |
| A proxy or a capability contract for throws on plain Godot bodies | Milestone 3 design (7.5) |