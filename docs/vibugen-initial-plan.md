# vibugen — Initial Architecture & Implementation Plan

> **Document Status:** Standalone Architecture & Planning Proposal (v0.7, revised 2026-12-10 after two review rounds, spike S0, Milestone 0 and the first three steps of Milestone 1a; the history of what changed and why is in `vibugen-initial-plan-reviews.md`, which is not needed to carry out this plan)  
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
4. **Fully Standalone Output (Zero Runtime Plugin Required):** Compiled output consists purely of native Godot 4.x scenes, resources, shaders, and GDScript. No GDExtension, no C# runtime, no mandatory EditorPlugin installation. Users compile a character into their Godot project and instantiate its `.tscn`. The runtime is ported from IKEMEN GO's source, so it carries IKEMEN GO's MIT notice, and so does every game built with it.
5. **AI-Agent Friendly by Design:** Because no static compiler can predict every bespoke game's health system, enemy AI, or damage interface, `vibugen` ships first-class agent tooling (JSON semantic move manifests, deterministic CLI, Agent Skill `SKILL.md`, headless Godot verification harness; an MCP server only once an agent workflow needs one) so a user can prompt: *"Use vibugen to take character ABC and add it as an enemy in my game XYZ."*
6. **Multi-Engine Scalable Core:** Strict compiler separation between an **engine-agnostic Frontend + Canonical IR + Asset Pipeline** and isolated **Target Engine Backends**, preventing Godot-specific assumptions from creating technical debt when adding UE 5.9 PaperZD and UE6 Verse. This boundary is first *tested* at Milestone 6, when a second backend is built; until then it is a rule the IR is reviewed against. The runtime (controllers, triggers, hit resolution, tick order) is the larger part of the work and is written once per engine (3.1). What a second engine reuses is parsing and assets, the IR with its controller schema, the tick specification, the stored traces and the port map (7.4). The behaviour itself is ported again.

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
                                       │ Compiled states (IKEMEN GO's bytecode) + decoded assets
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

**Where the work is.** The frontend, IR and asset pipeline are shared between engines, and they are the smaller part. The runtime — the controllers, the triggers, hit resolution and the tick order — is the larger part, holds most of the parity risk, and is written once per engine. Five things keep the engines' runtimes the same: one written tick specification (7.1), a per-controller schema table generated from IKEMEN GO's source (7.2), the per-profile tables (7.5), a port map from each runtime function to the IKEMEN GO function it came from (7.4), and the same stored IKEMEN GO traces (6.3), which every engine's runtime must reproduce.

A headless reference interpreter over the IR was considered as a place to write the behaviour once, and is **deferred**. With IKEMEN GO as the target it would be a third copy of behaviour that IKEMEN GO's source already defines (IKEMEN GO, the interpreter, the Godot runtime). It is built only if the trace loop against IKEMEN GO proves too slow or too coarse to find where a runtime goes wrong. The cost of deferring it: nothing consumes the IR a second time before Milestone 6.

| Layer | Shared Core | Engine-Specific Backend |
|---|---|---|
| **Parsing & Decoding** | 100% shared: DEF, SFFv1/v2 (PCX/RLE8/RLE5/LZ5/PNG), ACT palettes, AIR + CLSN, SND/WAV, FNT, CMD, CNS/STS expression parser (IKEMEN GO's own, 4.1), permissive linter. | 0% |
| **Canonical IR** | 100% shared, with a grammar of its own in `ir-spec.md`: `vibugen`'s own node kinds and trigger names, mapped from IKEMEN GO's opcodes through a generated, reviewed table, with the opcode kept only as provenance. Values carry run-time tags (6.2). A redirect applied to one trigger, evaluate-in-caller and an undefined guard are explicit node kinds. A controller's parameters are an ordered list, each with a present-in-source bit, and the controller keeps IKEMEN GO's persistent index. Variables are maps with no upper index. Also: the character's `mugenversion`, IKEMEN GO's compiled command steps with their buffer and step times, the animation timeline with CLSN rectangles, stage BG layers. No opcode, packed flag or pool index leaves `compiler/cns`. | 0% |
| **Static Analysis & AI Manifest** | 100% shared: Move classification (idle/walk/jump/light/heavy/special/hyper/throw/projectile/win; a guess, marked as one), frame data and damage ranges (each value marked measured or estimated, 8.2), `var(59)` AI detection, the common-asset dependency list (`F`-prefixed references and un-prefixed HitDef defaults, 6.2 item 5). | None inside the shared manifest. The backend writes its own binding file (scene path, signals) beside it. |
| **Asset Baking** | 90% shared: Decompressing sprites, deduplicating linked sprites, packing sprite atlases, generating 8-bit index maps + one palette-bank texture per character, extracting WAVs, resolving case-insensitive paths. | 10% engine-specific: Writing `.import` hints / `.tres` `AtlasTexture` & `VibugenAnimSet` (Godot) vs Paper2D `UPaperSprite`/`UPaperFlipbook` descriptors & Unreal MCP import scripts (UE5.9). |
| **State Machine Codegen** | Shared IR lowering. IKEMEN GO's compiler has already folded constants when the IR is built (it leaves `const(size.*)` for run time, which helpers change per instance); no further folding is added. No dead-state elimination: states are entered by computed numbers and by other players. `:=` stays inline, in evaluation order. | 100% target syntax emission: `GDScriptEmitter` -> `.gd`, future `CppEmitter` -> `.h/.cpp`, future `VerseEmitter` -> `.verse`. |
| **Engine Runtime Library** | The tick specification, the controller schema table (defaults, evaluation order, which parameters are read conditionally, how packed flags decode), the per-profile tables, the port map and the stored IKEMEN GO traces. | Engine-native runtime implementation of the 89 controllers and 127 triggers, hit resolution, the command matcher, the camera and bounds, round flow, the engine's constants and its hard-coded state transitions, the palette shader, the audio channel pool, and Genre Adapters. This is the larger part of the work (7.4 sizes it). |

### 3.2 Backend Trait Contract (Preventing Engine Leakage)
In the compiler core, every engine backend implements one interface, and no Godot type is allowed in the IR:

```go
type TargetBackend interface {
	ID() string // "godot4", "ue5_paperzd", "ue6_verse"
	Capabilities() BackendCapabilities
	// opts: scale, output paths, the profile and the role, which only pick the adapter and scene defaults (7.5, 8.1)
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

**Spike S0 settled it on 2026-12-09: Go.** The test was to build, from a copy of IKEMEN GO v1.0.0's source, a command-line program that meets four criteria inside two working days. It was built in one session; the code is in `spikes/s0/`. The second review round then read the spike against IKEMEN GO's source and found what its dump leaves out. The table gives both.

| Criterion | Result |
|---|---|
| 1. Builds and runs with no window, no GPU and no audio device | Held. Built with cgo disabled on a machine with no C compiler: a 7 MB executable, run from a terminal |
| 2. Writes out every state, every controller with its parameters, every expression, and the decoded animation, command, sprite and sound data | Held for what was dumped, across eight benchmark characters (`kfm`, `kfm720`, Bola, Candy Vegetto, `apelao`, `cvsguile`, `cvsgouki`, `Axel`): 1,235 states, 11,400 controllers, 67,584 expressions, 680 commands, 1,828 animations with their boxes, 4,384 sprites with decoded pixels, 303 sounds. **Left out:** `type = null` controllers and their triggers (Bola has 27 in the files it loads), the order of a controller's parameters, each controller's persistent index, and a command's buffer and step times |
| 3. Each expression as a tree, with the source file and line of every controller | Every dumped expression was lifted into a tree, and every dumped controller carries the file and line of its `[State ...]` header. **Two opcodes are dropped and change meaning:** the guard that keeps an `AnimElem` comparison undefined when the element does not exist, and the marker that ends a redirect before the operands of `abs`, `ifelse` and similar functions. A check that every expression reduces to one value cannot see either |
| 4. A stated list of copied files that build without the renderers | Held. 18 files and 25,244 lines of IKEMEN GO's, with three small patches and two third-party modules (WAV decoding and Shift-JIS text) |

**The decision stands.** Every one of these losses is in `vibugen`'s driver and lifter, not in what IKEMEN GO's compiler emits: the null controller's block is still in the compiled state, both opcodes are in the bytecode, the parameters are stored in order, and the index is a field of the block.

**Milestone 0's first step has since closed them.** `compiler/cns` holds the cut and a decoder that turns IKEMEN GO's compiled states into trees and back. Over the eight characters it carries 11,526 controllers, 126 of them null, and re-encodes 833,091 bytes with no difference. A second check breaks one thing at a time, about 260,000 breakages in all, among them both dropped opcodes, swapped parameters and dropped null controllers, and every one is caught. (Run by the implementing session on all eight; three were rerun in review.) The step also found two losses the review had not: the stray pop of a constant-false trigger line and the jump that ends a constant-true trigger group. What this proves is that the trees hold every byte. It does not prove they mean the right thing: stack effects are checked only by balance until the trees are evaluated against IKEMEN GO's interpreter. The eight characters contain no redirect reset, no `cond`, no 32-bit jump and no two-value sub-expression, so those shapes rest on a synthetic fixture alone.

How it was done, since it is what `compiler/` starts from:

- **The cut is made by a tool, not by hand.** It type-checks IKEMEN GO's package, keeps what the compiler and the asset readers reach, and drops the rest, down to struct fields nothing reads. The engine's controller and interpreter bodies are kept as signatures only. Once cut, `compiler/cns` is committed as ordinary Go, with the recipe beside it for the next IKEMEN GO version.
- **The tables are generated from IKEMEN GO's source.** The stack effect of each of its 956 opcodes is read off the interpreter's own code (the eight characters use 197 of them), and the names of 1,067 controller parameters come from its constants. A lifter of about 300 lines turns the stack bytecode back into trees with them.

What is IKEMEN GO's code and what is not: states, expressions, commands, animations, sprites, palettes and sounds are read by IKEMEN GO's own code. The `[Files]` lookup in the `.def` and the character's constants are read by the engine outside its compiler, so `vibugen` reads those two itself.

What Milestone 0 closed, and what it left for Milestone 1. All of it was run by the implementing session; in review the round trips, the driver, the scope check and the test suite were rerun on Bola, `kfm` and the synthetic fixtures, and the other benchmark characters were not.

- **The IR exists.** `compiler/ir` is a Go package written out as JSON, and the lifter targets its node kinds (`ir-spec.md`). A character goes from compiled states to the IR and back to the same bytes without reading the opcodes kept as provenance, over twelve characters (the eight benchmarks and four synthetic ones). A second check breaks one thing at a time in the IR, and every breakage is caught. A names test fixes the IR name of every MUGEN trigger form, controller section, Statedef key and flag value, so a MUGEN spelling is never marked as IKEMEN GO's own. Packed flags are named. Commands are in the IR with named keys. Every state, controller and command carries its file, line and origin (the character, the configuration or an overlay), and parameters and command settings carry the written bit.
- **Still to do: the lifter's second check.** The trees are evaluated against IKEMEN GO's own interpreter once something can run them: the interpreter arm of the Milestone 1a benchmark (7.2).
- **The driver gives the compiler what the engine gives it.** Its configuration is the oracle's pin: IKEMEN GO's built-in defaults under `oracle/config/config.ini`, with the release's common files read by path and checked by hash. The frontend compiles CNS only, so under the pin alone it refuses, naming the ZSS file. A run names an overlay that drops each ZSS state file and gives a CNS stand-in for the common states, and every result prints its overlay. Until `vibugen`'s own common states exist (7.2), the frontend cannot compile the common states the oracle runs. What still differs from the engine is listed in `compiler/cns/README.md`.
- **What the configuration adds to every character.** `common.cmd` adds 18 commands: 16 are blank and never match, and two use keys MUGEN does not have. The compiler refuses a command trigger that names an undefined command. `common.const` changes run-time constants. The constants are read as the engine reads them and are not in the IR yet: Milestone 1a.
- **Source lines.** Each trigger and parameter line is recorded with its file, line and text, so generated code can show the author's own lines. Unknown-key warnings are made from these records, not from a patch at IKEMEN GO's reporting sites.
- **Scope.** The check runs at the token, on the character's own files only; what the configuration or an overlay adds is never refused. A key outside the scope fails the compile with its file and line (6.2 item 3, D11). Since Milestone 1a it also sees flag values inside triggers, the `[Defaults]` and `[Remap]` sections the compiler applied from the character's `.cmd`, and IKEMEN GO's own constant keys. Not yet seen: extra components in a documented parameter.
- **The generated tables.** `docs/controller-schema.md` with its JSON in `compiler/ir/schema/` (defaults, order, flag tables), `docs/scope-table.md`, and `docs/version-rules.md` (73 run-time and 8 compile-time rules that depend on `mugenversion`, each saying whose version it reads) come from one generator over IKEMEN GO's source. They are regenerated, never edited.
- **A wrong name with the right bits (found in Milestone 1a).** `AssertSpecial`'s per-character and global flags have overlapping values, and the decoder named both from one table, so every global flag came out under a character flag's name: Bola's `flag = Intro` was recorded as `noautoturn`. The byte round trip cannot see this, because a wrong name packs back to the same bits. Now each parameter has its own flag table; a table is a set, named by its single members, or an enum; and the generator refuses a table in which two names share a value. Two tests go from the written text through the compiler to the IR's name, for every flag value MUGEN documents: 151 in controllers and 29 in triggers. Audits from the decoder's side check that no opcode carries a number the IR has not named.
- **Flags in triggers are named** (`StateType`, `MoveType`, `HitDefAttr`, `TeamMode` and IKEMEN GO's own): 18 opcodes, 1,284 uses over the twelve characters, none left as a number.
- **The character's constants are in the IR:** its `localcoord`, the 136 values `const()` can read, as the loaded character holds them (defaults already scaled by the `localcoord`, written values not; the factor applied when one character reads another's belongs to the runtime), and the constants table. They were compared with `const()` in stock IKEMEN GO on a fixture built for it, 2,464 of 2,464 equal with floats as bit patterns (probe 27; not rerun in review).
- The compiler writes global state, so one compile per process. `compiler/cns` is an importable package and the program is `compiler/cmd/vibugen` (Milestone 1a). `Compile` refuses a second call in one process, and the binary re-runs itself per character. It has been built and run on Windows, and cross-compiled, not run, for Linux and macOS.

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
│   ├── scope-table.md                 # Which of IKEMEN GO's controllers, triggers and parameters are inside goal 2 (generated)
│   ├── controller-schema.md           # Every controller's parameters, defaults, order and flag tables (generated)
│   ├── version-rules.md               # The rules that depend on mugenversion, and whose version each reads (generated)
│   ├── vibugen-vs-ikemen.md           # Where vibugen differs from IKEMEN GO on purpose
│   ├── spike-s1.md                    # Spike S1's result: porting IKEMEN GO's behaviour code to GDScript
│   ├── port-map.md                    # Each runtime function, the IKEMEN GO function it came from, and its lines at v1.0.0
│   ├── pin-vs-stock.md                # What the pinned oracle configuration turns off against a stock IKEMEN GO install
│   ├── godot-runtime-guide.md         # Generated scenes, the world node, the damage contract, adapters
│   └── multi-engine-roadmap.md        # UE 5.9 PaperZD & UE6 Verse sketches (not binding)
├── compiler/                          # One Go module (4.1). A few packages at first; split when a second backend needs it
│   ├── formats/                       # SFFv1/v2, PCX, ACT, AIR, SND, FNT, DEF, legacy encodings, case-insensitive VFS
│   ├── cns/                           # IKEMEN GO's compiler, cut out of the engine and committed as ordinary Go, and the lifter that turns its bytecode into the IR (package `cns`)
│   ├── ir/                            # Engine-neutral IR (CharacterIR, StageIR, ExprIR, CtrlOp); the generated controller schema is in ir/schema/
│   ├── fixtures/                      # The SFF v2 and SND writer that makes the synthetic fixtures' sprites and sounds
│   ├── assets/                        # Indexed atlas packer, palette bank, audio, Godot .import files
│   ├── analyzer/                      # Dependency scan, move classifier, frame data, AI detector, .vibugen.json manifest
│   ├── backend-godot/                 # Godot 4.x emitter: GDScript codegen, .tscn/.tres emitters, runtime copier
│   └── cmd/vibugen/                   # The `vibugen` program (compile, inspect, lint, analyze, verify)
├── oracle/
│   ├── config/                        # The pinned folder: config.ini, the common.* files, the motif's fight.def, one stage, the entry script. Hashed into every trace
│   ├── driver/                        # The replay writer and the Lua tracer (6.3)
│   ├── probes/                        # Milestone 0's probes: each one's page, input, checker and stored trace
│   └── traces/                        # Stored golden traces that CI compares against
├── common/                            # vibugen's own common states (written as CNS) and FightFX pack (sprites, animations, sounds)
├── spikes/
│   ├── s0/                            # The spike that settled 4.1: the cutting tool, the table generator, the lifter, a test character
│   ├── s1/                            # The differential harness against IKEMEN GO's own functions, a hand port, a machine translator (7.4)
│   └── s2/                            # The headless IKEMEN GO build and its observer (6.3)
├── chars/                             # The author's own MUGEN characters, used as benchmarks (Bola)
├── runtimes/
│   └── godot/
│       ├── harness/                   # Checks of the runtime: against IKEMEN GO's own functions, against stored traces, the statement-deletion sweep
│       └── vibugen_runtime/           # Pure-GDScript 2.0 runtime library (embedded into the CLI binary & emitted to projects)
│           ├── core/                  # VibugenWorld (owns the tick), VibugenCharacter, VibugenEntity, expression helpers
│           ├── controllers/           # Modular implementations of the controllers (HitDef, Helper, Explod, PalFX, etc.)
│           ├── collision/             # Analytical CLSN solver (the hit authority); foreign bodies meet it through their stand-ins (7.5)
│           ├── rendering/             # VibugenSpriteRenderer + palette_palfx.gdshader + blend materials + AfterImage pool
│           ├── audio/                 # World-level audio pool (channels, lowpriority, pan, freqmul pitch_scale)
│           ├── common/                # Compiled from vibugen's own common states + its FightFX pack
│           └── adapters/              # One environment interface, one implementation per profile:
│               ├── fighting_adapter.gd
│               ├── beatemup_adapter.gd
│               ├── platformer_adapter.gd
│               ├── vibugen_victim.gd            # The node a game puts on a foreign body; its stand-in in the world (7.5)
│               └── enemy_ai_adapter.gd          # Wraps a character as a game enemy/boss
├── skills/
│   └── vibugen-integrate/             # Portable Agent Skill (`SKILL.md` + scripts/templates) for integrating compiled chars
├── examples/                          # Thin harnesses vibugen owns; they ship with Bola v1.1, the project's own character (section 9)
│   ├── godot-fighting-arena/          # Example 1: trace harness first, then a 1v1 arena with hitbox overlay
│   ├── godot-platformer-demo/         # Example 2: tilemap level with a character as hero & as enemy
│   └── godot-beatemup-demo/           # Example 3: lanes and waves of plain Godot enemies
└── tests/
    └── synthetic-fixtures/            # Clean-room synthetic characters per controller & trigger family
```

---

## 6. Deep Dive: Character Frontend & Parity Strategy

Achieving *"every single MUGEN char function works"* requires solving both the documented specification and the messy reality of 25 years of community content.

### 6.1 Asset Formats & Critical Rendering Insight (Palettes & PalFX)
A naive compiler that bakes SFF sprites directly into flat RGBA PNGs **breaks two core MUGEN features**: runtime palette selection (`pal1`–`pal12`, `RemapPal`) and dynamic palette effects (`PalFX`, `BGPalFX`, `AllPalFX`, `AfterImage` color transforms).

**Solution — Dual-Path Sprite Pipeline:**
1. **Indexed Sprites (SFFv1 8-bit PCX & SFFv2 8-bit indexed):**
   - Store the sprite pixels as a lossless **8-bit index PNG** (pixel value `0..255` = palette index), packed into texture atlases with gutters between sprites and the exact MUGEN axis offsets preserved. The baker tests no index: in IKEMEN GO transparency is the palette entry's alpha, which its readers set to 0 for entry 0 in most formats, so alpha is baked per palette entry.
   - **A palette id per sprite.** Palettes belong to sprites, not to the character as a whole (in SFF v2 each sprite header carries its palette index). All of a character's palettes (`.act` files, SFFv1 shared palettes, SFFv2 palette groups) go into **one palette-bank texture per character**, one row per palette.
   - **`RemapPal` is a table**, not an index: several source-to-destination mappings at once (Elecbyte documents up to 8; IKEMEN GO appears to set no cap, to confirm when this code is written), applied to palette ids at draw time, where source -1 means every palette. The facade's `palette_index` picks among the character's selectable palettes through the same table.
   - The compiler emits the `.import` files for index and palette textures itself: nearest sampling, no mipmaps, lossless storage. The shader samples at texel centres. Without fixed import settings Godot may filter or compress an index texture and corrupt every colour.
   - Render with a standalone Godot `CanvasItem` shader (`palette_palfx.gdshader`) that performs the palette lookup and the `PalFX` math in IKEMEN GO's order: hue, `invertall`, `color` (a grey mix), `add`, then `mul`, which is `(rgb + add) * mul` as in Elecbyte's shader. For true-colour sprites the add is scaled by the pixel's alpha; for indexed sprites it is not. There is **one** evaluator: `AfterImage` is declared from `PalFX` in IKEMEN GO and is read as using the same maths with its own parameters (one reviewer's reading, to confirm when it is ported).
   - **`Trans` blending (`Add`, `Add1`, `AddAlpha`, `Sub`) needs more than one material.** The candidate is a premultiplied-alpha material for the source and destination pairs plus a subtract material. Which Godot mechanism covers every mode is decided by a golden-image test in Milestone 1, on a non-black background with overlapping effects.
2. **True-Color Sprites (SFFv2 24-bit/32-bit PNG):**
   - Store as standard RGBA PNG atlases; the same shader bypasses the lookup (`use_palette = false`) and applies `PalFX` + `Trans` directly on RGBA.

### 6.2 Real-World CNS/AIR/DEF Edge Cases (Lessons Learned From Real Characters)
Testing real vintage MUGEN characters (such as 2001–2004 DOS/WinMUGEN characters like `Bola` and `Candy Vegetto`) immediately exposes quirks that a naive parser will choke on:
1. **Legacy Text Encodings:** Many `.cns`/`.sts`/`.cmd`/`.def` files use **Windows-1252 / Latin-1** (Portuguese/Spanish/European accents in comments) or **Shift-JIS** (Japanese comments and file paths). The frontend must decode UTF-8 with graceful fallback to Shift-JIS / CP1252 without crashing. The encoding is decided per character package, reported per file, and can be overridden with a flag. Command names and identifiers are compared as bytes.
2. **Case-Insensitive Path Resolution:** DOS/Windows `.def` files routinely write `sprite = dados/bola.sff` while the folder on disk is `DADOS/bola.sff`. The frontend uses a case-insensitive Virtual Filesystem (VFS) over the character directory (and `.zip` archives directly!). Archive reading never leaves the character's folder.
3. **Permissive Parsing (Warn-and-Match-IKEMEN by Default):** Community characters contain:
   - Duplicate keys in a single controller block (Bola's state 3000 has `movetime = 32` followed by `movetime = 0`). IKEMEN GO's compiler keeps the first value and warns; the second never reaches the compiled form. Duplicate states, sprite keys and action IDs keep the first, as IKEMEN GO's log reports.
   - Typo and unknown controller parameters (in Bola: `lenght = 1`, `qsgivepower = 0`, `type = Sn`).
   - Duplicate sprite keys in `.sff` and duplicate action IDs in `.air`.
   - A second definition of a negative state, such as another `[Statedef -2]` in a later state file, is compiled and then not stored: the first definition is the one that runs (seen in the decoder's test character, on the compile side).
   - An unknown **parameter** is a warning and is ignored, which is what IKEMEN GO does. IKEMEN GO reports these only as text, so `vibugen` makes its structured warnings from the key lines it records (4.1). An unknown controller **type** ends the compile, as it does in IKEMEN GO: there is no permissive mode for it, because there is no reference behaviour to be permissive about. Everything ignored is listed in the compile report and the manifest. `--strict` turns the warnings into errors for character authors who want to clean up.
   - **Scope is enforced, not only reported.** IKEMEN GO's compiler accepts what only IKEMEN GO has: its table holds 159 controller names where MUGEN documents 89, and it adds parameters to MUGEN's own controllers. `docs/scope-table.md` maps IKEMEN GO's controllers, triggers and parameters onto the 89 and 127. The check is made at the token, because the compiled form no longer shows it (`AnimElem` arrives as another opcode). Flag values are the exception: they are checked on the names the decoder gives them, which is sound because no two names of a flag table share a value (4.1). A use outside the scope fails the compile, or with a flag becomes a node that raises at run time, so the difference is loud and local. The check reads the character's own files only. **Accepted beyond the documentation (D11):** the features that the benchmark characters write and IKEMEN GO applies. `scope-table.md` lists them: 17 keys by name (HitDef's parameters on a ReversalDef, `sysvar(n) = ...` and `sysfvar(n) = ...` on the VarSet family, Explod's `velocity` and `under`, `sprpriority` on HitDef and ReversalDef, `z` on VelSet and VelMul, `F` in a guardflag, `P` in a hitflag) and 7 more by family. A feature is accepted wherever MUGEN's documentation gives it the same form: on a controller documented as taking another's parameters (Projectile from HitDef, ModifyExplod from Explod), and in every parameter that reads the same flag table. A word that only sets documented values is a spelling and always in scope: `AA`, `AT`, `AP` (MUGEN's own NotHitBy example writes `AP`), and `N`, `S`, `H` or `A` alone as an attack type. Everything else IKEMEN GO adds stays outside, `animatehitpause` included: no benchmark character writes it. IKEMEN GO's own constant keys (34, and the `[Constants]` section) only warn for now: none of the eight characters writes one, and they are ruled when Milestone 1c reads what each changes under the pin.
4. **Tricky CNS Expression Semantics:**
   - **The value model is IKEMEN GO's, not Elecbyte's.** A value is a run-time tag (none, float, int, bool, undefined) and a number. *Undefined* is IKEMEN GO's name for what Elecbyte calls bottom, but it does not spread the way Elecbyte describes. Read from IKEMEN GO's operators and then run (probe 12, on the `ops` fixture; `ir-spec.md` has a row per operator):
     - `+`, `-`, `*`, `**`, comparisons, bitwise and logical operators read undefined as 0. `/` and `%` read an undefined left side as 0, and give undefined when the right side is undefined. So `enemy(1), life = 0` is **true** in IKEMEN GO when there is no second enemy, where Elecbyte's rule gives false. It is the first entry of `ikemen-vs-mugen.md`.
     - `!`, a range check and every function keep undefined, apart from `ifelse` and `cond` (below).
     - It is produced by an invalid redirect, a division or `%` by zero, `ln` or `log` of a non-positive number, a float result that is NaN, and `AnimElemTime` of an element that does not exist. A constant divided by zero is folded by the compiler into a NaN constant.
     - A condition reads undefined as false, and storing it stores 0.
     - Int or float is chosen per operation from the tags of its operands, and `ifelse` returns the chosen branch with that branch's tag. Floats are rounded to 32 bits after **every operation**, not on store, and ints wrap at 32 bits. Bitwise operators and `%` always give an int, and `&&` and `||` in a controller give 1 or 0.

     So the IR carries no single `Bottom` that spreads. `ir-spec.md` holds a table with a row per operator (reads undefined as 0, keeps it, or makes it) and a result type per opcode, and generated code uses plain numbers except at the few places that produce or keep undefined. **The generator's rule:** plain GDScript operators, and full names for triggers, flags and parameters, wherever the compiler can prove the result equals IKEMEN GO's with the type known at compile time; a helper only where it cannot (a value that may be undefined, a type known only at run time). The 32-bit rounding and wrapping are written inline (below). The first Milestone 0 fixtures are three that tell the behaviours apart: `enemy(1), life + 1`, `enemy(1), life = [0,10]` and `!(enemy(1), life)`.
   - **Variables are maps with no upper index.** Any non-negative index is legal and an unset one reads 0. A runtime with 60 `var` slots would diverge.
   - **The expression grammar is written down** in `ir-spec.md`, although the parser is IKEMEN GO's own (4.1), so that the runtime's authors can read it: MUGEN's own precedence, where `:=` binds tighter than `&&` and its right side ends at `&`, `&&` or a comparison's end; the old-style trigger clauses (`AnimElem = 5 + 4`); `:=` inside controller parameters and Statedef headers.
   - **Inline assignment inside triggers:** e.g. `triggerall = (var(30) := (command = "QCF_b" || var(2) = 1221)) + 1`. GDScript does *not* allow assignment inside `if (...)`, so `:=` is lowered to a helper call that returns the assigned value (`_set_var(30, ...)`), in place and in evaluation order. **`&&` and `||` do not short-circuit inside a controller's triggers and parameters.** IKEMEN GO compiles them there to operators that evaluate both sides, so `0 && (var(1) := 2)` does assign `var(1)`. This was read in its compiler and seen in the compiled form of eight characters: 12,466 early-exit nodes, every one of them between trigger lines and none inside an expression. Between trigger lines evaluation does stop early, because IKEMEN GO folds a controller's `triggerall` and `triggerN` lines into one expression that does. A `[Statedef]` header short-circuits only while the compiler has not yet seen a controller, which in practice means the first header of the first state file; every later header evaluates both sides.
   - **Redirects:** `parent,`, `root,`, `helper(id),`, `target(id),`, `enemy(n),`, `enemynear(n),`, `partner,`, `playerID(id),`. A redirect applies to **one** trigger. Its arguments, and the right side of a `:=` inside it, are evaluated in the caller. An invalid redirect gives undefined and **skips what it applies to**, so a `:=` or `Random` there does not run. Nested redirects chain left to right: `root,target,life` is the life of the root's target (MUGEN 1.1's documentation does not support them; IKEMEN GO compiles them). For `abs`, `ifelse` and the other functions IKEMEN GO compiles with a reset marker, the redirect is used up before the function's operands, so `enemy, abs(vel x)` reads the caller's velocity (run, probe 11). `cond` is the exception: under a redirect it runs in the target (run, probe 12). Inside it the target is also the reader, so `enemy, cond(1, vel x, 0)` takes no `localcoord` factor where `enemy, vel x` does (run, with a second `localcoord` on one side). A missing target makes the whole term undefined even when the function would read the caller.
   - **`ifelse(c, a, b)` vs `cond(c, a, b)`:** `ifelse` evaluates **both** branches (so a `:=` in each branch runs), whereas `cond`, added in MUGEN 1.0, evaluates only the chosen one. With an undefined condition both take the false branch, the third argument; IKEMEN GO's own source notes that `Cond` ought to return undefined there.
   - **Range Operators:** `x = [a, b]`, `x = (a, b]`, `x != [a, b]` — lowered to inclusive/exclusive range checks, which keep undefined.
   - **Floating-Point Precision:** IKEMEN GO rounds to 32 bits after every operation and keeps positions and velocities in 32 bits; GDScript's `float` is 64-bit. Trace equality needs bit-exact 32-bit arithmetic in generated code **and in the hand-written runtime**: one rounding form (spike S1's support file, 7.4), a lint that fails on a bare float operator in the runtime's core, floats compared as 32-bit patterns in traces, and the oracle's operating system and CPU architecture recorded with each trace. Spike S1 measured the pieces, in Godot 4.7.2 on one machine: a rounding written inline costs about 10 ns and a wrap about 7 ns, against 80 to 90 ns through a function call, and comparisons, negation and most bitwise operators need neither. So generated code rounds and wraps inline and keeps 32-bit values in 32-bit storage; `spike-s1.md` has the table of which operation needs what. What this costs for a whole character is still the Milestone 1a benchmark's to measure. **Non-finite floats (probe 28: run on stock and on the headless build by the implementing session, the headless run repeated in review).** In IKEMEN GO an infinity is a float like any other. A NaN that an operator produces becomes undefined, which the next operator reads as 0, so `inf - inf` carries on as 0 there and as NaN in plain GDScript. `VarAdd` on a float variable is the exception: it adds without that step, so the variable holds the NaN itself, and an expression that reads the variable gets undefined. On the probe the interpreter form equals IKEMEN GO on every value; the fallback form equals it on every row it generates (the generator does not take `VarAdd` yet); the plain form equals it on the row that is an infinity and differs on the rows where a NaN arises. So the plain form is equal only where no NaN arises. **Open:** whether the plain form must guard it (13). Until that is decided the trace runner stops, naming the place, when a non-finite float is stored.
5. **Common Assets (FightFX and Common Sounds):**
   - Characters reference shared engine assets with the `F` prefix: e.g., `PlaySnd value = F5, 4`, `Explod anim = F3`.
   - `HitDef` and `ReversalDef` use the common files with **no prefix** for `sparkno`, `guard.sparkno`, `hitsound` and `guardsound` (`S` selects the character's own). The dependency scan covers these defaults too; scanning for `F` alone misses most of the dependency. An omitted spark number is read from the character's `[Data]` section, and an omitted sound means no sound (one reviewer's reading).
   - `vibugen` ships **its own FightFX pack** (sprites, animations, sounds made for the project and licensed for shipped games), keeping Elecbyte's action and sound numbers so references resolve. Elecbyte's pack is non-commercial (1.3) and is read only when the user passes `--fightfx <path>`. Every substitution is listed in the compile report and the manifest.
6. **Legacy AI Hacks (`var(59)` / `var(55)` Impossible Commands vs `AILevel`):**
   - Pre-1.0 characters detect CPU control via impossible `.cmd` sequences (e.g., pressing the same button twice in 1 tick) and latch an internal AI variable (`var(55)` or `var(59)`). MUGEN 1.0+ uses `AILevel`. The analyzer heuristically detects legacy AI activation patterns so the Godot `EnemyAIAdapter` can cleanly toggle or override built-in AI! The detection is a guess and the manifest marks it as one.

### 6.3 Differential Oracle Verification (Parity as a Test)
Hand-testing 89 controllers and 127 triggers is error-prone, and under goal 2 the comparison *is* the definition of done: equal traces.

**The reference is a pinned folder, not three switches.** IKEMEN GO v1.0.0 is run from `oracle/config/`, and a hash of every file in it goes into every trace:

- `config.ini`, with `ButtonAssist = 0`, `SOCDResolution = 0`, `RedLife = 0`, game speed held at 1, and the engine's caps on helpers, explods, projectiles and afterimages, which the Godot runtime must share.
- The `[Common]` files IKEMEN GO loads into every character: `common.air`, `common.cmd` (commands added to every character), `common.const` (power gain, input buffering in hitpause, and more), the effect packs, and the list of common state files.
- The motif's `fight.def`, which names the FightFX files and sets the round timings.
- One simple stage, whose camera, player and bound values the Godot side reads as numbers.
- The entry script that starts a match from a replay.

`docs/pin-vs-stock.md` lists what this pin turns off against a stock install, because a user comparing a compiled character with their own IKEMEN GO will see those differences.

**Which of IKEMEN GO's nine ZSS state files stay was decided by runs.** The pin loads only `system.zss`. Its Turns life recovery is something a character's `Life` reads (run, probe 23), and it makes the dust of a sliding ground hit and of a landing, an explod no trigger counts (run, probe 24). The other eight are turned off: they act only with options the pin has off, only in their own modes, or only on screen, and `pin-vs-stock.md` names each. A throw, a long blocked string and a long combo gave identical traces under the stock nine and under `system.zss` alone. What stays needs a counterpart in the Godot runtime, written as CNS with the common states (7.2).

**Common states on both sides.** `vibugen`'s own common states (7.2) are supplied to IKEMEN GO, so the same file runs in the oracle and in Godot. A character names its common states with `stcommon`, and IKEMEN GO looks for that file beside the character, in the working folder, in the motif folder and then in `data/`, before it falls back to its own ZSS rewrite; this was read in its source and confirmed by a run in Milestone 0. IKEMEN GO's own common states branch on the running entity's `mugenversion`, which no MUGEN trigger can read; `vibugen` knows a character's version at compile time, so it keeps a variant of its common states per dialect and supplies the matching one.

Equal traces with our file on both sides prove the runtime. They do not prove that our common states behave as IKEMEN GO's do, and since every stored trace is then a trace of IKEMEN GO with our common states, **the comparison of ours against stock is what carries goal 2 for the get-hit and movement backbone of every character.** It runs inside IKEMEN GO with the same trace machinery: the same character and inputs, once with our file and once with its stock ZSS. The states that must match to the tick are named (get-hit, guard, jump and land), and any difference accepted there is a named exception to goal 2.

**FightFX.** The oracle is given `vibugen`'s FightFX pack through the pinned `fight.def`, with the same scale setting as the Godot side, since sparks occupy explod slots and their animation lengths decide how long they live.

**Driving it: a replay file that `vibugen` writes.** Read in IKEMEN GO's source:

- A replay file is a small format: a header, then a sync marker that carries the **random seed**, then one input record per controller per frame. Playing it sets the generator from that seed, and a player's input is then read from the file. Lua can start a replay, and the configuration can name an entry script of our own, so no menu is needed.
- So stock IKEMEN GO takes scripted inputs and a fixed seed with no patch. `oracle/driver/` writes replay files from input scripts.
- Both players have to be scripted. An AI-controlled player draws from the same generator every tick.
- The `assertInput` controller is not used as a driver: an input asserted in one tick is seen a tick later, it cannot stand in for a raw sample, and it fixes no seed.

Milestone 0 ran what reading could not settle (probes 1, 3 and 8; `tick-spec.md` section 6). Stock IKEMEN GO accepts a file that was written and never recorded. Record k is read on tick k. The replay has to be opened before the engine's `main.lua` runs. In KO slowdown the engine consumes records per frame, so a record that falls on a frame with no tick is lost. The engine also rewrites the configuration file it is given, so the pin holds only its overrides of the built-in defaults.

**Reading the trace: Lua first, then the headless build's observer.** The line `[Common] Lua` runs once per logic tick (and also while the game is debug-paused or a motif menu is open, which is why records are keyed on the tick count), and Lua can move its cursor to any player or helper and read position, velocity, state, variables by index, hitpause, targets, and projectiles and explods by id and index. What stock Lua cannot give: a list of projectile and explod ids it was not told, all of a character's variables (they are unbounded maps), the global palette effects, events such as a sound played or a hit landed, and the generator's state without drawing from it. Milestone 0 did not patch stock for these. Spike S2's headless build carries an observer that writes them as extra trace lines (the generator, world position and every variable, projectiles, explods, palette effects, events). The lines both programs can write (tick, entity, projectile, variable hash) must be identical between stock and the headless build, and that is checked after every change to it.

**Random numbers.** `Random` is a trigger, and the engine also draws from the same generator outside triggers: which side wins a simultaneous throw, how a button press shortens lie-down time, which target is kept. The Godot runtime ports IKEMEN GO's generator and makes each of those draws at the same point of the tick. The seed is in every trace's header and the generator's state is in the headless build's trace on every tick, so an extra draw shows on the tick it happens and not hundreds of ticks later. `tick-spec.md` section 8 places each of the engine's draws by tick (run); a simultaneous throw is decided by one draw.

**Inputs are raw inputs per tick, not commands.** IKEMEN GO's own training script asserts raw inputs for WinMUGEN-era characters, because asserted commands can trigger their AI activation codes.

**The trace.** One record per entity per tick, for players, helpers and projectiles: position, velocity, state number, state owner, state and move type, animation and element, life, power, control, facing, hitpause, targets and a hash of all variables. A projectile has a record only while it is active. The headless build adds the generator's state and an event log: sounds, explods, palette effects, hits. The trace is taken at the end of its tick, after the states, collision, the camera, the screen bounds and the explods (`tick-spec.md` section 7). It is keyed on the tick count and not the frame count, compares floats as 32-bit patterns, and records the oracle's operating system and CPU architecture. A scenario starts at round start on both sides, so the Godot side runs the round flow too; any later starting point hides state that the intro states set.

**Where it runs.** Stock IKEMEN GO needs a window and a GPU and runs on a developer machine. Every oracle run is made with sound off, which changes no trace line (run). It produces golden traces stored in `oracle/traces/`. CI runs the compiled characters in `godot --headless` and compares them with the stored traces. CI covers the synthetic fixtures and Bola, the project's own character; traces for `kfm` and community characters are produced and compared locally (1.3, 12.9), and the repository records which corpus produced which traces. Spike S2 built a headless IKEMEN GO, cut from the engine with the S0 tool (`spikes/s2`): no window, GPU or audio device, and a reproducible binary whose hash goes into each trace's pin. On every probe run on both, it is identical to stock on the lines both write. **Stock stays the reference and the headless build is the instrument**, rechecked against stock after every change to it. It still needs the release's files, which the repository cannot hold, and it has been built for Linux and not run there, so whether the oracle itself runs in CI is still open.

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
   - **One `VibugenWorld` (7.4) owns the single 60Hz tick**, as a fixed-step accumulator inside its `_physics_process(delta)`, independent of monitor refresh rate. Characters never tick themselves. Input is latched once per simulation tick, before any state runs.
   - **The tick is IKEMEN GO's, read from its source.** Once per tick: round state, stage, pause timers; then the entities are **re-sorted** (those in an attack first, then by kind and id); commands are updated for everyone; every entity is prepared; then each entity takes its **turn**; then everyone is finished; then the character and projectile update, hit and push detection for everyone, the camera, screen bounds and explods.
   - **An entity's turn** is its whole state pass and its movement: state -4, then -3, -2 and -1 each under its own condition, a buffered state change, the current state, the guard check, state +1, the transitions the engine hard-codes (landing, guard, lie-down), and its position update. A later entity therefore sees an earlier one's new position in the same tick. A helper created during the tick takes its turn in it. A `ChangeState` in the current state runs the new state at once; one from a negative state is applied before the current state runs.
   - States -4 and +1 are IKEMEN GO's own and hold only what the pinned configuration loads (6.3). A helper of type player runs -3 and -2, unlike Elecbyte's rule. -3 and -1 are skipped while a character runs another player's states.
   - `docs/tick-spec.md` states all of this in full and marks each statement as read or run. Milestone 0 ran the ordering fixture (two helpers of different priority, a state change from -2, and a redirected read of a position changed earlier in the same tick), the first tick of a round, and a hit. A hit lands in the collision pass on the attack's first tick; the attacker's hitpause is `pausetime` + 1 for a 1.0 character; damage and power show on the next turn. The page ends with what it does not yet cover (the inside of hit detection, the camera's movement), which Milestones 1b and 1c read and run as they port it.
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
     - `execute_move(move_name: StringName)` (e.g., `char.execute_move(&"kamehameha")`). **One control surface, the command:** it asserts the move's command (for WinMUGEN-era characters, its raw inputs), and the character's own `Statedef -1` decides whether the move comes out. The manifest gives each move its command and preconditions. Inputs are injected where IKEMEN GO reads them, and the contract says on which tick a move asserted now can start.
     - `force_state(state_no: int)`: the named escape hatch that bypasses the character's own logic. Parity does not cover what happens after it.
     - `set_movement_intent(direction: Vector2, jump: bool)`
     - `set_target(target_node: Node2D)`
     - `apply_external_hit(request)`: a foreign attack goes through the character's own rules (its invincibility and `HitOverride`, its guard, the real get-hit states and `GetHitVar`), and answers hit, guarded or missed (`docs/damage-contract-design.md`). `apply_external_damage(amount: int, knockback: Vector2, hitstun_ticks: int)` remains as the blunt tool; its contract (which get-hit state is entered, what `GetHitVar` returns afterwards) is written in `godot-runtime-guide.md` and is still owed.

### 7.2 Data-Driven Resources vs. Per-Character `.gd` Scripts: **Recommended Hybrid**

**Question:** *Should we go full data-driven (Resources + generic VM) or generate per-character `.gd` scripts?*

| Approach | Pros | Cons |
|---|---|---|
| **Option A: Pure Data-Driven (Bytecode/AST `.tres` + GDScript VM)** | Tiny per-char code footprint; runtime-loadable data; zero generated code to maintain. | A second interpreter running inside GDScript's own, evaluating hundreds of trigger nodes × 20 helpers at 60Hz, with unmeasured speed; opaque to humans & AI agents trying to tweak a single move; poor debugger stack traces in Godot. |
| **Option B: Pure AOT Codegen (Everything in `.gd`)** | Fast execution; readable code. | Embedding thousands of sprite frames, CLSN boxes, and sound tables as GDScript arrays bloats scripts, slows Godot script parsing, and breaks Inspector editing. |
| **Option C: Hybrid — Data-Driven Assets (`.tres`) + AOT-Compiled Modular `.gd` State Scripts (RECOMMENDED)** | **One interpreter, not two** (GDScript's own; speed is measured in Milestone 1, not assumed). **Inspectable & Editable** (assets tweakable in Godot Inspector; state logic readable by humans & AI agents with comments mapping back to original `.sts` lines; changes go in override files, below). **Debugger-friendly** (set Godot breakpoints inside `state_3020()`!). **Multi-engine aligned** (exact same IR → codegen pattern works for UE5 C++ and UE6 Verse!). | Slightly larger `.gd` file count per character (scripts are split by Statedef, and compiled common states are shared between characters by content hash). |

The choice is checked, not assumed. A benchmark in the first step of Milestone 1, before any combat controller is written twice, runs the same states both ways: as generated code, and through a port of IKEMEN GO's own bytecode interpreter, which is faithful by construction and also gives the lifted trees something to be checked against. It records milliseconds per tick at 1, 2 and 6 instances with 20 helpers, on desktop and in a web export, including the cost of 32-bit rounding per operation, against a budget stated before measuring. **The budget, set on 2026-12-10 before any timing:** the world tick for 6 players and 20 helpers takes at most 4 ms on desktop and 8 ms in a web export, on the development machine; half of it is for controllers. Bola's IR gives 232 controllers a tick for a player and 21 for a helper, 1,812 in all, so a controller has 1.10 µs on desktop and 2.21 µs on web. Step 4 of Milestone 1a times three arms (plain, fallback, interpreter) on the operator fixture only, which does not decide D2: helpers, several instances and a real character wait for step 1b. Generated code stays unless it misses the budget and the interpreter meets it.

**Concrete Split Under Option C:**
- **Godot Resources (`.tres` / `.png` / `.wav`):**
  - `constants.tres` (`VibugenConstants` — `[Data]`, `[Size]`, `[Velocity]`, `[Movement]`, the character's `[Constants]` and the engine's `common.const` values, editable in Inspector)
  - `animations.tres` (`VibugenAnimSet` — all AIR actions, frames, durations, offsets, flips, blend modes, `Loopstart`, `Clsn1`/`Clsn2` rects), stored as **packed arrays**, not one sub-resource per frame
  - `commands.tres` (`VibugenCommandSet` — IKEMEN GO's compiled command steps with their charge, buffer and step times; the runtime ports IKEMEN GO's matcher)
  - `sounds.tres` (`VibugenSoundBank` — `(group, index) -> AudioStream` map)
  - `assets/atlas_*.png` + `assets/palette_bank.png` (8-bit indexed atlases + the palette bank of 6.1)
- **Generated `.gd` Scripts (under `<char>/states/`):**
  - **Split by Statedef**, with a registry keyed by state number, and grouped into files by the source file each state came from. A file per source file is not enough on its own: `kfm` keeps constants and states in one file, and `cvsgouki.cns` is 18,293 lines. The size of a group is set after load time is measured in Milestone 1.
  - **Each state is a static function that takes the entity it runs on and the state's owner**, e.g. `static func state_3020(e: Entity, owner: CharData) -> bool`, which returns true when a `ChangeState` ends the state. A thrown player runs the thrower's states and a helper runs its root's, so a state cannot be a method of the character. Per-character scripts declare no `class_name`. Generated code and the runtime name every script and every type through `preload` constants at the top of the file, signatures included, so a state file loads exactly the controllers it calls (7.4). A global class name in a signature does not parse in a project the editor has never scanned (run, Godot 4.7.2). The runtime's scripts keep a `class_name` with the `Vibugen` prefix only for people working in the editor. Every comparison runs in a project assembled fresh and never scanned, so this is checked each time.
  - Expressions follow the value model of 6.2 and its generator's rule: plain GDScript wherever the result provably equals IKEMEN GO's, and full names. Where parity and readability still pull apart, parity wins, and the author's lines in the comments carry the rest. The project owner reads generated states in Milestone 1a, as a review point and not a gate. The owner read the first one on 2026-12-10 and accepted it for now, to be made better later.
  - **The forms as built** (run in Godot 4.7.2; `runtimes/godot/README.md` has the rules). Rounding to 32 bits and wrapping are stores into one-slot typed arrays, one statement per operation that needs it: `round_f32[0] = a + b`, `wrap_i32[0] = a + 1`. A float is written as a literal only when Godot reads its decimal back exactly; any other is a file-level value made from its bits and named after its decimal (`FLOAT_0_2`), because Godot misreads some of them by a bit (365 of 3,000 in the review's own run). Negative zero is never a literal. An int becomes a float with `float(i)` only while its range stays within 2^24. An expression with too many run-time cases, and `**`, use a fallback form: IKEMEN GO's own value type, ported and checked on 811,638 cases. Every controller can also be emitted in the fallback form, and both forms are compared with the same trace. The generator refuses, by name, anything not yet ported: nothing is approximated.
  - Each generated state function includes source-origin comments (e.g., `# Source: prog/hiper.sts:252 [Statedef 3020] — DEMI`) so humans and AI agents can find a move. Above each controller it prints the author's own trigger and parameter lines, which the frontend records (4.1).
  - **What IKEMEN GO's compiled form gives the generator, and what it does not.** Trigger lines arrive folded into one expression, with constants already folded; the recorded source lines are what keeps the output readable. Flags, attributes and state types arrive as packed integers, and parameters by numeric id; the IR names them. **Most parameter defaults are not in the compiled form**: the engine's controller code applies them. A few are (a Statedef's persist flags, transparency alphas), which is why the IR marks each parameter as written or not. The controller schema table (3.1), generated from IKEMEN GO's controller code, holds each controller's defaults, evaluation order and flag decoding in one place for every runtime.
- **Who owns which file.** Generated files are marked as generated and are **always rewritten** by `compile`. User changes go in the facade script (`<char>.gd`) and in override files under `<char>/overrides/`, which the compiler never writes. `compile` refuses to overwrite a generated file that was edited, unless `--force` is given.
- **Common states.** They are resolved per character: its `stcommon` file, then its own overrides. Where a character names Elecbyte's `common1.cns`, `vibugen`'s own common states stand in, unless the user supplies Elecbyte's file. They are **new files, written to behave as IKEMEN GO does**, with IKEMEN GO's behaviour as the test (6.3). IKEMEN GO's files may be read to understand a state; its `common1.cns.zss` is not converted into ours line by line, because that file's text appears to come from Elecbyte's non-commercial one. They come in a variant per dialect, picked by the running entity's `mugenversion`, and compiled common states are shared between characters by a content hash that includes the dialect. The engine's special handling of certain state numbers (jump start, guard, get-hit and lie-down states) still applies to a character's state that overrides one of them. There are 51 states to write, and the comparison against stock for each get-hit path is the larger part of the work. They are needed before any Milestone 1b comparison that enters a common state, and they include a CNS counterpart of what the pin keeps from `system.zss` (6.3), written with what it serves: the dust with the get-hit states in 1c, the Turns life recovery with round flow (section 11).

### 7.3 Godot Scene Hierarchy & Output Directory Layout

```text
res://
├── vibugen_runtime/                  # Shared pure-GDScript runtime (emitted once, idempotent, zero plugin needed!)
│   ├── version.txt                   # Runtime version; each character records the one it was generated for (7.4)
│   ├── VibugenWorld.tscn             # The world node a level instances once (7.4)
│   ├── LICENCE-IKEMEN-GO.txt         # The runtime is ported from IKEMEN GO's source; its MIT notice ships with every game
│   ├── core/...
│   ├── controllers/...               # One script per controller type; a character loads only the ones it uses (7.4)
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
├── Hurtbox (Area2D)                             # Hurt geometry offered to foreign attacks, which arrive through `apply_external_hit` (7.5); follows the current frame's Clsn2; ignores vibugen entities
└── GenreAdapter (Node)                          # Swappable adapter: FightingAdapter | BeatEmUpAdapter | PlatformerAdapter
```

**Helpers, explods and projectiles are not children of the character.** Their state is held by the simulation in `VibugenWorld`, and their nodes live in the world's own containers and only show that state. A helper is hit, targeted and ticked like any other entity, in the world's order. The audio pool is at world level for the same reason: channel 0 stops when the player is hit, `StopSnd -1` stops everyone's sounds, and panning has a stated mapping (`tick-spec.md`).

### 7.4 Standalone vs. Multi-Character Shared Runtime (Solving the Autoload Question)

**Question:** *What should be shared across multiple compiled chars in the same Godot project? Should we use a Godot Autoload?*

**Analysis:**
- Duplicating the runtime into every single character folder causes massive bloat and `class_name` collisions when a project imports 10 characters. The runtime is large: see "How big the runtime is" below.
- Conversely, *requiring* a user to manually configure a Godot Autoload in `Project Settings -> Globals` before they can even drag `bola.tscn` into a scene violates the "zero-friction drop-in" goal.

**Recommendation — Shared Runtime, an Explicit World, No Autoload:**
1. **One shared runtime.** `vibugen compile` writes the runtime to `res://vibugen_runtime/` and the character to `res://chars/<name>/`. No plugin, no Autoload and no fixed global node name.
2. **The world is a node the level author places.** The compiler emits `VibugenWorld.tscn`; a level, the arena and the examples instance it once. A character finds its world by walking up from itself. Characters under the same world fight each other.
3. **A fallback for the one-character case.** With no world above it, a character creates one under the current scene (not under the root) and holds a direct reference to it, since a world made there is a sibling and cannot be found by walking up. A second character with no world in the same scene joins that fallback world; it does not make its own. The fallback is freed with the scene. Dragging a single `bola.tscn` into a scene still works with no setup.
4. **What the world owns.** The tick (7.1) and everything match-global: `SuperPause`, `Pause`, `BGPalFX`, `AllPalFX`, `EnvShake`, `EnvColor`, the entity registry behind `enemynear`/`p2dist`/`NumHelper`/`PlayerID`, `GameTime`, hit resolution, helpers, explods and projectiles, and the audio pool.
5. **Runtime versions.** Each character records the runtime version it was generated for. `compile` refuses to replace a runtime that existing characters do not match, and offers to re-emit them.
6. `vibugen init-godot` stays optional. It can add a `VibugenWorld` to a scene for the user. It never edits `project.godot`.
7. **`--runtime-mode bundled` is deferred past Milestone 4.** Two copies of the runtime in one project are two worlds and two sets of script classes, so their characters could not interact. If it returns, it is documented as "this character is alone in its world".
8. **A character loads only the controllers it uses.** Each controller type is its own script in `controllers/`. The compiler knows which types a character's states and its common states call, and writes that list into the character. The character loads exactly those scripts when it enters the scene, not on first use, so nothing is loaded in the middle of a match. Of the 89 controller types, Bola uses 58, `kfm` 44 and `apelao` 32. The runtime stays one shared folder, and the core (tick, hit resolution, command matcher, expression rules) is always loaded. How Godot loads and caches scripts is inferred here, and the saving in load time is measured in Milestone 1a.

**How big the runtime is.** What has to be carried over from IKEMEN GO for MUGEN-format characters, counted in its source at v1.0.0:

| Piece | Size in IKEMEN GO |
|---|---|
| Controller code, where every parameter default lives | about 10,600 lines, 148 `Run` methods (IKEMEN-only ones included) |
| Expression interpreter: one case per trigger | about 2,500 lines |
| Hit resolution, hit detection and push | about 1,800 lines |
| The character's tick | about 1,200 lines |
| Command input: buffer and step matcher | about 1,300 lines |
| Round flow, camera, system tick | about 600 lines |
| Animation stepping, sound channels | part of 3,800 lines |

A port of the in-scope part is estimated at 12,000 to 28,000 lines of GDScript (the reviewers' range; nobody has measured it). That is what script load time, web export size and the Milestone 1 schedule have to be judged against. `docs/port-map.md` is kept from the first file: each runtime function, the IKEMEN GO function it came from, and its line span at v1.0.0. It is what lets a newer IKEMEN GO be adopted by diff.

**How the runtime is written (D10, decided after spike S1).** By hand, function by function, each checked against IKEMEN GO's own function with S1's differential harness (`spikes/s1`): it links IKEMEN GO's Go code, runs the same generated cases through the GDScript, and compares bit patterns. What S1 found (`docs/spike-s1.md`; its harness was rerun in review, its benchmark and its 10-million-argument comparison were not):

- It ported the expression operators and the position and velocity controllers twice, by hand and by a translator. Both ports reached zero differences over 811,638 operator cases and 12,000 controller cases.
- Every first-run error, in either port, was at the boundary between Go and Godot and not in the ported logic: NaN bits, `asin` and `acos` outside their domain, a float converted to an int, `sin` and `cos` of large arguments. Those rules now live in one shared support file, which every ported function uses.
- The translator worked on that subsystem, but it is larger than the hand port it replaced (1,832 lines against 376), translates 48 of the 147 controller `Run` methods without refusing a construct, and refuses most of hit resolution. It stays in the spike and is not developed further now. What it would have given, taking a newer IKEMEN GO cheaply, is what the port map is for.
- S1 ported only easy code. It gives no error rate for hit resolution on either route.
- **Math functions.** Godot's built-ins, which gave Go's result after rounding to 32 bits on every one of 10 million arguments. Above 2^29 Godot's `sin` and `cos` disagree outright with Go's (about 845,000 of a million arguments measured there). A port of Go's own was written for that range and is removed: the owner changed the rule on 2026-12-10. **A built-in that differs from IKEMEN GO's gets a ported replacement only where a real character can reach the difference**, which means a benchmark character does or an ordinary character plausibly would. Otherwise the runtime uses the built-in, and `docs/vibugen-vs-ikemen.md` records what differs, for which inputs, how it was measured and why no character reaches it. The 32-bit rounding and wrapping and the float-to-int conversions stay ported, because characters reach them. `asin` and `acos` outside their domain go to the built-ins too, by the owner's decision of 2026-12-11: a census of 22 benchmark characters found no use of `asin`, `acos`, `tan`, `ln`, `log` or `exp` at all, and `sin` only on arguments that grow with the clock. NaN handling is undecided (13). The estimate for the rest is one differing call in the order of a billion, on one platform; a function that ever shows a difference in a trace moves to Go's port.

### 7.5 Multi-Genre Output Design: Shared vs. Genre-Specific Code

**Question:** *For Fighting, Beat 'em Up, and 2D Platformer outputs — how much Godot code is shared vs. unique?*

The compiled character (assets, data, states) is **identical for every genre**: `--profile` only picks the adapter written into the scene. Genre differences live behind **one environment interface** that the core calls for floor, bounds, screen rectangle, opponents, round state, pause scope and damage sink, with one implementation per profile. Parity (goal 2) is promised for `fighting` only. Each other profile ships a table of every trigger and controller whose meaning it changes (`RoundState`, edge distances, `ScreenPos`, camera, `SuperPause` scope, `Pos Y`, `enemynear`) in `docs/profile-tables.md`, and the compile report lists which of a character's states use them. Some adaptations are not questions the core can ask an adapter but branches in the core itself: `Pos Y` in the platformer, the scope of `SuperPause`, a throw on a body that has no state machine. `profile-tables.md` lists those core branches too.

| Concern | Fighting Game Profile (`fighting`) | 2.5D Beat 'em Up Profile (`beatemup`) | 2D Platformer Profile (`platformer`) |
|---|---|---|---|
| **Coordinate & Physics Model** | Flat 2D stage (`floor_y = 0`), stage left/right walls, pushbox separation, corner pushback, auto-facing opponent. | **2.5D X/Z ground plane + Y jump altitude** (inspired by OpenBOR). `z_index` Y-sorting; walkable lane min/max Z bounds; manual facing (no auto-turn). An ordinary character has no depth data, so lane behaviour comes from a lane profile with defaults in the manifest. | **Godot `CharacterBody2D` (`move_and_slide()`)** against `TileMapLayer` / `StaticBody2D` geometry, slopes, and one-way platforms. Manual left/right facing. |
| **How MUGEN `Pos Y` Works** | Exact MUGEN world Y (`0` = ground, `< 0` = air). | Altitude above entity's Z-lane ground (`0` = grounded on lane, `< 0` = airborne). | **Constraints, not yet a model.** World Y for every query between characters. A ground reference that is held while airborne, so jumping between heights or walking off a ledge does not snap `Pos Y`. An explicit ledge-fall transition into the character's own fall states. MUGEN's integrator produces the motion and Godot resolves it against geometry. The plain rule "altitude above the floor, `0` whenever `is_on_floor()`" breaks real characters. The Milestone 1 spike picks the model. |
| **Collision & Hit Detection** | Analytical 60Hz `Clsn1`/`Clsn2` AABB checks inside `VibugenWorld`, with HitDef priority/clash rules. **Between vibugen entities this is the only hit authority, in every profile.** | The same analytical checks, gated by **Z-depth tolerance** (`abs(attacker.z - defender.z) <= z_hit_band`). Non-vibugen bodies as in the platformer column. | The same analytical checks between vibugen entities. A **non-vibugen body** that can hit or be hit has a **stand-in** in the world: a whole entity with synthetic character data, so the same analytical checks decide the hit inside the world tick and no hit is resolved twice (`docs/damage-contract-design.md`). How the body's shape becomes the stand-in's boxes is chosen in the Milestone 1 spike. |
| **Target Resolution (`enemynear`, `p2dist`)** | Opponent fighter(s) in match. | Nearest hostile entity within lane/aggro radius (auto-updated as enemies die/spawn). | Nearest hostile node in configured Godot group (e.g., `"enemies"` or `"player"`). If none in range, safe virtual far-distance fallback so triggers don't misfire. |
| **Input Mapping** | Full 6-button MUGEN `.cmd` buffer (motion inputs relative to opponent facing). | Directional 8-way walk/run + simplified 2–3 button combo chains + optional 1-button special shortcuts mapped from Semantic Manifest. | Standard platformer controls (Left/Right/Jump + Attack/Special bindings), optional variable jump height & coyote time, **OR driven by `EnemyAIAdapter`** (patrol/chase/attack) when used as an enemy/boss! |
| **Hits and Custom Throws on Non-MUGEN Victims** | Full native custom-state execution (`p2stateno`, `ChangeAnim2`, `TargetBind`). A match has no stand-ins. | **A stand-in for every foreign body** (`docs/damage-contract-design.md`, decided 2026-12-11): the body's `VibugenVictim` node says what it allows, in three levels. *Takes damage*: ordinary hits land with their damage. *Can be pushed*: also knockback and hitstun, and custom reactions that bind nothing. *Can be held*: also binds, throws and `TargetState`, the attacker's custom states running on the stand-in. A capture on a body that cannot be held misses at contact, as against a throw-immune opponent. The game is asked at the hit (refuse, guard, or accept with a resistance) and told at each life change, which says what it is (a hit, fall damage, a signed add, an absolute set). One life factor for the whole game, with a reference life per body as the override. No guessing at run time: the node is added and filled in by a person or an agent. | The same. The platformer spike settles what the design leaves open: whether the stand-in or the game's physics moves the body, the floor and walls under a throw, and the test for "this HitDef is a capture", with `kfm`'s throw and Bola's `Demi` as the cases. |

> **Important Architectural Win:** Because the genre behavior lives in a swappable `GenreAdapter` component, a single compiled character can even switch profiles or have its adapter swapped without recompiling all its sprites and states!

---

## 8. Making `vibugen` AI-Agent Friendly

To make prompts like *"use vibugen to take character ABC and put it as one of the enemies in my game XYZ"* work reliably across coding agents (Antigravity, Claude Code, Codex, Cursor, Gemini CLI), we combine **four complementary layers** rather than relying on docs alone (a fifth, an MCP server, is deferred: 8.4):

### 8.1 Pillar 1 — Deterministic, JSON-First CLI (`vibugen`)
Every command supports `--json` machine-readable output and clear exit codes:
- `vibugen inspect <char.def> --json` — Prints metadata, MUGEN version, palettes, sprite/sound counts, compatibility warnings, FightFX dependencies, and detected AI mechanism.
- `vibugen analyze <char.def> --json` — Performs static analysis of `.cmd`/`.cns`/`.air` and outputs the full Semantic Character Manifest.
- `vibugen compile <char.def> --target godot4 --profile platformer --role enemy --out <godot_proj>/chars/<name> --json` — Compiles the character and emits exact paths, signals, and integration instructions. `--role` (player, enemy, boss) only picks defaults written into the scene: what drives the character's input and whether `EnemyAIAdapter` is attached.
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

Every value says where it came from. **Measured** values come from running the compiled character in headless Godot (`vibugen analyze --measure`, which needs a Godot binary), and each carries the runtime version that produced it, so a stale measurement can be told from a current one. **Estimated** values are read statically from the CNS and AIR and carry a confidence. Move names and classes are guesses and are marked as such, and nothing the code generator emits depends on the move classifier. The numbers in the example are illustrative.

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

**What the examples ship with.** No Elecbyte content and no third-party character. The committed examples use Bola v1.1 (`chars/bola-v1.1`), the owner's own character and the project's own (decided by the owner, 2026-12-11), and the synthetic fixtures. Bola's licence is its author's statement in `Help/pf.html`: asked whether its sprites or code may be taken and used, "Meu char é seu char .. faça o que quiser" (my character is your character, do what you want). Bola draws on the engine's FightFX, so the examples still need vibugen's own FightFX pack (6.3). `kfm` and community characters are loaded from a local folder outside the repository for the gates that name them.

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

The stored fighting traces are rerun as part of every gate from Milestone 2 on, so a later milestone cannot break the one profile that has a parity promise.

### Milestone 0 — Oracle, Frontend & Specifications (done, 2026-12-10)
The list below is the milestone as it was planned; its result follows the exit gate.
- **Spike S0, the language (4.1): done.** The compiler is Go, on IKEMEN GO's own compiler.
- **Step 1, the decoder: done.** `compiler/cns` re-encodes all eight benchmark characters with zero differences, null controllers counted (4.1).
- **The frontend.** Start `compiler/` as a Go module from `spikes/s0`, and close what 4.1 lists: the five losses, the lifter targeting the IR grammar, the decoder's byte round trip, the driver's five differences from the engine, the patch that records trigger and parameter lines, the scope table with its loud failure.
- **The oracle (6.3).** Build the pinned folder. Write a replay file from an input script and play it on stock IKEMEN GO from an entry script of our own. Write the Lua tracer and the observation patch. Run the `kfm` scenarios with `system.zss` and without it.
- **The specifications, written from IKEMEN GO's source before any runtime:** `ir-spec.md` (the IR grammar, the value-model table with a row per operator, the result type per opcode, and the table of `mugenversion`-dependent rules, each saying whose version it reads), `tick-spec.md` (7.1), `scope-table.md`, and the generated controller schema table.
- **Fixtures, each run in IKEMEN GO with its expected answer written down first:** the three undefined cases of 6.2; `&&` with an assignment on its right, in a controller and in a Statedef header that is not the first; a nested redirect with different values in three entities; `enemy, abs(vel x)`; the six `AnimElem` comparisons on an element that does not exist; a repeated parameter; a character whose `stcommon` is supplied beside it; the tick-ordering fixture of 7.1. `freqmul` is an audio test, since a trace cannot hear pitch.
- Build an SFF and SND writer (or name an existing tool) so synthetic fixtures can exist, and create 5 clean-room fixtures covering basic movement, HitDef, Projectile, Helper, and PalFX.
- **Spike S1, two working days: translating the behaviour by machine.** Take one subsystem of the cut IKEMEN GO behaviour code (the expression operators and one controller family), translate it to GDScript mechanically, and compare the result with a hand port for correctness and readability. Porting the runtime by hand, once per engine, is the largest cost in this plan. A pass changes how the runtime is produced and comes back to the project owner as a decision.
- **Spike S2, two working days: a headless oracle.** With the S0 tool, cut IKEMEN GO down to a program that runs the match loop with the renderer, audio and window stubbed, and check it against stock through the Lua trace on a few scenarios. It is the only way the oracle itself could run in CI and report events.
- **Exit Gate:**
  - The decoder's round trip shows zero differences over the eight benchmark characters, with null controllers counted.
  - A replay file that `vibugen` wrote drives both players in stock IKEMEN GO, and the trace has one record per tick for both players, a helper and a projectile.
  - The trace carries the seed and the generator's state. A changed seed gives the predicted different `Random` result in a traced field, and two runs with the same seed are identical.
  - A changed input first differs at the tick named in advance, through a hitpause, a SuperPause and a KO slowdown.
  - Every fixture above has its answer recorded with the source line or the run that gave it.
  - `ir-spec.md`, `tick-spec.md` and `scope-table.md` exist. S1 and S2 each have a recorded result.

**Result: the gate is met.** The work was done in the order decoder, oracle, S2, specifications, fixtures, S1, on the implementing session's runs. In review the cheap checks were rerun: the round trips on Bola and `kfm`, the test suite, the generated tables, a dozen of the probes on a headless build made from the commit, and S1's harness both ways. Stock IKEMEN GO itself was mostly not rerun in review, nor were the other six benchmark characters.

| Gate item | Result | Where |
|---|---|---|
| Decoder round trip | Zero differences over the eight characters, and again through the IR over eleven | 4.1 |
| A written replay drives both players, with a record per tick for players, a helper and a projectile | Held. A projectile has a record only while it is active | `oracle/probes/`, `tick-spec.md` |
| Seed and generator state | The seed is in each trace's header, and the generator's state is on every tick of the headless build's trace. A changed seed gave the predicted `Random` result, and equal seeds gave identical traces | `oracle/probes/p2-seed.md`, `draws.md` |
| A changed input first differs at the named tick | Held through a hitpause, a SuperPause, a Pause and a KO slowdown | `oracle/probes/` |
| Every fixture's answer recorded | Each probe's page gives the expected answer, written first, and then the run | `oracle/probes/` |
| Specifications and spikes | `ir-spec.md`, `tick-spec.md`, `scope-table.md`, `controller-schema.md`, `version-rules.md`; S1 in `spike-s1.md` (7.4), S2 in `spikes/s2/README.md` (6.3) | `docs/` |

What differs from the list above: no observation patch was written, because S2's observer took its place (6.3); the SFF and SND writer is `compiler/fixtures`, and there are thirteen synthetic fixtures; no trace made from `kfm` or on the release's stage is stored.

**Carried into Milestone 1 and later:**
- 1a: the lifter's second check, against IKEMEN GO's interpreter (4.1); `compiler/cns` as an importable package in one binary; the character's constants in the IR; the scope check for `[Defaults]` and `[Remap]`.
- Before any 1b comparison that enters a common state: `vibugen`'s own common states (7.2). The CNS counterpart of `system.zss` was due with them and was moved on 2026-12-13: during movement it only makes the landing dust in state 52 and sets two maps, and no line the Godot comparison reads shows either. The dust is an explod with id -1, which `NumExplod` and the trace's explod count leave out (read: char.go 1691-1693 and 1849-1851; run: a stored trace holds such an explod on a tick whose count is 0), and the maps are not traced. So the dust is written in 1c, with `Explod` and the get-hit states it mostly serves, and the Turns life recovery with 1b's round flow. With the common states and the counterpart both in place the frontend needs no ZSS decoder, which stays long-term (1.2).
- Milestone 2, with its Turns scenarios: a replay writer for more than one fight. Probe 23's trace stops when the next character comes in.
- Open: the headless build run on Linux, and the oracle in CI (6.3).

### Milestone 1 — Vertical Slice in Four Gated Steps (Fighting Profile)
`kfm` with the common states uses 46 of the 89 controller types and every engine system, so this milestone is most of the runtime. It is split so that a failure can be placed. Each step has its own traces, stored and run in CI for Bola, the project's own character, and run locally for `kfm`.

- **1a. Expressions, the state runner and the command matcher**, on a synthetic character with no opponent. Its first task is the owner's scope decision as data (D11). The runtime is ported by hand against spike S1's harness and support file (7.4, D10), and `port-map.md` is kept from the first function. This step also builds the asset pipeline (atlas and palette-bank baker with emitted `.import` files, `palette_palfx.gdshader`), what Milestone 0 left for the frontend (the lifter's second check, the constants in the IR), the Godot backend emitting a scene, resources and static state functions, the world-owned tick, and the first version of the project's own character (sprites and sounds licensed for shipped games). It runs the benchmark of 7.2 against a budget stated before measuring, measures script load time with a character loading only the controllers it uses (7.4), and the golden-image test, whose reference is an IKEMEN GO screenshot and not Godot's own render. `compiler/cns` becomes an importable package here, and the CLI is built around it as one binary. The project owner reads generated states as a review point (7.2): the operator fixture's first, Bola's once it compiles.
  - **1a so far (2026-12-10; steps 1 to 3 of `AGENTS.md`, each reviewed with its cheap checks rerun).** The scope decision is data (6.2 item 3). The frontend is finished: flag names fixed and tested from the written text, trigger flags named, the constants in the IR, one `vibugen` program (4.1). **The first parity result:** the operator fixture's generated states, on the Godot runtime under a world-owned tick with two players, equal IKEMEN GO on every compared value of 30 ticks, in the plain and the fallback form; planted errors are caught, and the stored IKEMEN GO trace was regenerated byte for byte in review from a fresh headless build.
  - **What that result is, exactly.** 590 distinct values a tick, of which 572 change on the tick the character enters its state and 6 change after it. 16 of the fixture's 155 rows are left out, for triggers not ported, and are listed on every run. Common states, the round state, the camera, collision, commands, pauses, animation and `localcoord` scaling are absent or stood in for. A sweep that changed one line of the new runtime at a time found 107 of 168 changes that no test catches, most of them code the fixture never exercises; `docs/port-map.md` marks each such row "unchecked" until a fixture reads it. Bola does not generate yet: the generator refuses it 505 times, each naming something not ported, which is the map for step 1b.
  - **Step 4 so far (2026-12-11; reviewed, the timings not rerun in review).** IKEMEN GO's bytecode interpreter is ported to GDScript and runs IKEMEN GO's own compiled bytes. The same states run three ways (plain, fallback, interpreter) and each is compared with the others and with IKEMEN GO's own interpreter, on about 1,080 expressions; a swap check rewires each operator, bound and table entry to a sibling in each form and counts only what a check of behaviour catches. Every Godot launch goes through the owner's kit, vendored at `runtimes/godot/addons/godot_kit`. **The benchmark** (`docs/benchmark.md`, its budget and method committed before each timing): on the operator fixture, a controller costs the plain form 0.8 to 0.9 µs in a desktop release export and about 1.1 to 1.4 µs in a web export (those cells void by the page's own 15% rule), against budgets of 1.10 and 2.21 µs; the fallback form costs about five times the plain form and the interpreter thirty to forty times. So by 7.2's rule generated code stays. The fixture's controllers are VarSets whose triggers are all true, with two players and no helpers: the figures say nothing yet about a real character, and D2 stays with step 1b. **Found on the way:** a release export reports no GDScript error (an index out of bounds passes silently, a call on null crashes), so a release run is trusted only through a debug export's run of the same work and a comparison of hashes; and `Unported.stop` only prints in a shipped build and the game goes on. What a game does at a branch not ported is not decided.
  - **Step 5 (2026-12-11; reviewed, with planted errors of the reviewer's own).** IKEMEN GO's input buffer and command matcher are ported (`vibugen_runtime/input`). The port equals IKEMEN GO's own code, copied verbatim into the harness, on 20,076 random pairs of command definitions and input streams, the whole matcher state compared after every tick. A character's commands are generated data with the step order IKEMEN GO's compiler computes. In a match (probe 30, fixture `vgcmd`, 26 commands, both players, the second facing left) the three forms equal the engine's trace on ticks 141 to 1,199. Not ported, each a stop by name: buffering through a hit pause or a pause, the automatic turn, the reset after the round, AI input, helpers' command lists, and the keys the scope refuses. Unchecked: the `Command` trigger under `keyctrl` off, which no fixture reaches. Recorded in `docs/ikemen-vs-mugen.md`: IKEMEN GO's `>` counts the release of a diagonal the motion itself makes, so `~D, DF, >F, c` never completes there [run on IKEMEN GO; MUGEN's side read only]. Which SOCD method a game ships with is the owner's, open.
  - **Step 6 (2026-12-11; reviewed, with a planted error of the reviewer's own).** The baker writes a character's sprites as 8-bit index atlases (at most 2048 a side, a one-pixel gutter repeating each sprite's edge), its palettes as one RGBA bank with a row per palette in the order a match draws from, the `.import` files with fixed settings and uids hashed from the path, and the sprite records and commands as `.tres`. Read back, the baked files equal IKEMEN GO's own decode on Bola, the fixtures and, counts only, the local benchmark characters; Godot's import rewrites and adds nothing. `palette_palfx.gdshader` is ported from IKEMEN GO's sprite shader, and its blending from `alphaToBlend` and `renderWithBlending`. **The golden images** (probes 31 to 33): a shot from stock IKEMEN GO, proved by pixels to hold only the fixture's art and its own stage, against Godot's render of the same tick. Forward+ is exact on every pixel of both fixtures; Compatibility is exact except in two-pass blends, where it is one level a channel off, a difference in Godot's renderer, recorded and accepted (`docs/vibugen-vs-ikemen.md`). One machine's images. **Not checked by any image:** the shader's PalFX math (until 1d; only the uniforms' values are checked, through the harness), scaled or rotated draws, true-colour sprites (recorded, not baked), 67 of the 256 palette entries, and placement as the runtime will do it: the golden draws are placed by the harness from a prediction, since animation and draw code is not ported. Found on the way: Milestone 0's fixture art held one palette twice (fixed, with a test); vibugen's own Go files now say `go1.22` so a loop variable is per iteration, while IKEMEN GO's copied files keep go 1.20's.
  - **Step 7, and the end of 1a's steps (2026-12-11; reviewed).** The project's own character is Bola v1.1, so no character was made. Done on Bola within 1a's reach: `AndThen` and `OrElse` in both generated forms; the triggers the runtime could already answer (`Time`, `IsHelper`, ten velocity constants, and three counts read from real, empty lists); and **Bola's commands against the engine** (probe 34): stock IKEMEN GO, asked for all 105 command names on every tick of a replay of Bola's moves, equals IKEMEN GO's own matcher fed the run's facing, and the runtime's matcher equals that on Bola's 99 names. The prediction written before the run failed on 17 names, because a dash carried Bola past its opponent and the engine turned it; the failed prediction is kept, marked. **Bola does not compile yet**, and was not expected to: 344 refusals, 199 of its 859 controllers with none, no state of its 77 with none; the backend writes 4 of the 89 controller types and about 27 of the 127 triggers. `testdata/bola-refusals.md` holds every reason by count, and a test fails when one rises. Not checked: the runtime's command update inside a world with Bola, which halts at the automatic turn until 1b. **Decided on the way, by the owner:** a construct a character writes that the runtime has not ported is refused at compile, from a table generated from the runtime's own stops; a branch the engine reaches by the game's state halts the world on that tick with a signal, in release builds too. The shipped default for opposite directions held together is IKEMEN GO's own, neither. And `docs/damage-contract-design.md` is the design for hits on a game's own enemies, after two review rounds: it replaces the fallback of 7.5 and the `apply_external_damage` contract of 7.1 when those sections are next revised, asks step 1c to keep the victim one whole entity, and gives the platformer spike its fixture and its questions.
- **1b. Movement, the camera and bounds, round flow.** The camera, the stage values the oracle's stage sets, and the round state machine are ported as numbers and logic only, with no backgrounds. The engine's constants are read. The first common states are written: stand, walk, jump, land, and the run and the hop back (states 100, 105 and 106), which Bola's commands reach (added on 2026-12-13). No stock state up to 115 tests the character's version (read: the release's `common1.cns.zss`, first test in state 5081), so there is one file until the first state that branches, in 1c.
  - **The common states so far (2026-12-14; reviewed).** `common/vibugen-common.cns` holds states 0 to 106, 190, 191 and 5900. Run in IKEMEN GO in place of the release's common states, it writes the same lines as they do: with Bola (probe 41), and with a synthetic character that writes none of these states (probe 42) at localcoord 320 (7,875 lines) and at 640 (7,902). The Godot runtime's three forms equal those runs on ticks 140 to 859. No run checks: state 51, which nothing enters; eight controllers whose removal changes no line (named in `oracle/probes/p42-common.md` and marked in the port map); in the runtime, state 106's dust and state 5900's controllers, which wait for `Explod` and round flow; and `noautoturn` set alone at 640, where the walk that tests it stops short of P2. The owner accepted the file as written on 2026-12-14; for 1c's longer states a short description of the behaviour is written first.
  - **Bola in a world (decided 2026-12-14).** Bola's states -1, -2 and -3 run on every tick and read `MoveContact`, `MoveHit`, `MoveGuarded`, `NumProj` and `NumPartner`, and 27 of the ChangeStates that start its attacks sit behind `MoveContact`. So these reads are ported in 1b, each checked against IKEMEN GO's own function on values the check sets, and what sets them in a match stays in 1c. The controllers the backend cannot compile yet are left out of a run by a list that is measured, not argued: taken out of a copy of Bola, they change no line of the same run in IKEMEN GO.
  - **Probe 43, the run the world follows (2026-12-14; both sides run and reviewed).** Bola crosses P2 twice by a jump and then gives the 14 of probe 34's commands whose states the world can run. In IKEMEN GO both turns come on the ticks predicted (506, and 710 with a direction held across it), and the command states equal the prediction on all 105 names on every tick. The commands left out, and what brings each back: the attack commands (states 200 to 440, 1000, 1100 and 1220) in 1c, because the world halts on the first tick an entity is in move type A; state 1210's in 1d, with `Projectile`; state 1700's in step 6 of 1b, because `PosSet`'s x reads the camera. The measurement lets 115 of Bola's units be left out and finds 20 that cannot be. Of those 20, Bola's movement reaches the random draws of states -2 and -3, made on every tick, and state -3's `PlaySnd`, whose channel parameter assigns a variable. So the random generator, `VarRandom`, `Random` and `PlaySnd`'s parameters are ported in 1b, before the runtime follows probe 43. Player push needs a P2 with Clsn2 boxes to be seen at all, and is step 6's.
  - **Bola in the runtime's world: step 5's result (2026-12-14; reviewed).** Bola against vgcmd, seeded from tick 312 of the IKEMEN GO run and compared on every tick from 313 to 1359, equals IKEMEN GO in the plain, fallback and interpreter forms: 25,128 entity values, 45,346 position and variable values, the random generator on all 1,047 ticks, the 8 sounds played, and both players' command states for Bola's own names, with no stop. The unmodified release, run windowed to its end, writes the same entity and command lines as the headless build. What this covers and what it does not:
    - Since step 7's first result (below) the run starts at the round's start, tick 0, and the world steps its own round state, which is compared with the trace's on every tick.
    - Bola's build leaves out 353 units: 94 measured in IKEMEN GO to change no compared line (the list only shrinks), 258 in states the run never enters, and one `MakeDust`. The left-out states are named in the build, and entering one halts the world by name. This is scaffolding for the comparison: a real build leaves out nothing, and the list, the option and the runtime's check go when Bola compiles whole.
    - Since step 8 (2026-12-16) the tests' stand-in configuration defines every command name the release's does (five were added, `TagShiftBack` and `TagShiftFwd` among them, copied under IKEMEN GO's MIT licence), so all 105 of Bola's names are compared.
    - Unchecked, because no run reaches them: `RandI`'s reversed bounds and 64-bit path, `VarRandom` with two bounds, with no range and with a negative index, `PlaySnd` with no channel, and `freqmul`'s clamp. `VarRandom` with no range and `PlaySnd` with no channel are ordinary in real characters, and get a fixture in step 6.
    - A redirected `Const240p` now reads the redirect target's state owner at run time, as IKEMEN GO does; the fold remains for the unredirected one.
    - The interpreter reads a text (a command's or `P2Name`'s) from the string pool of the entity's state owner, where IKEMEN GO reads the running state's. The two differ in a state -2 run under another character's custom state, and inside a `Cond` under a redirect. Read, not run; the generated forms hold the text itself. Settled with custom states in 1c.
  - **The camera and the screen's edges: step 6's first result (2026-12-14; reviewed).** IKEMEN GO's camera in the fighting view, the players' x limits, `ScreenBound`, `PosSet x` and `Pos x` are ported. The port equals IKEMEN GO's own `camera.go` on 17,000 generated cases, and the runtime equals IKEMEN GO in all three forms on probe 45's two-sided run at localcoord 320 and 640 and on probe 46 (Bola's state 1700, five times), the camera's hidden fields included. Stock and headless IKEMEN GO write the same lines on those runs. Bola's refusals fell from 348 to 331.
    - The headless build writes a camera line each tick (the scale, the y target, the zoom-in delay, the snap and the previous trackers). The scale leaves 1 by float rounding even on a stage with no zoom and is carried from tick to tick, so a seed takes it from that line.
    - The window's height, which IKEMEN GO's camera reads in its y smoothing, is a world setting at the pin's value (3) and is never read from the window; the logic speed and the zoom switch likewise (`docs/vibugen-vs-ikemen.md`; the orchestrator's decision, the owner told).
    - A stage is loaded in Go when it is built, by IKEMEN GO's own `loadStage` code copied verbatim for the groups the camera reads (`compiler/stage`); the runtime receives the converted numbers and holds no reader of a stage's `.def`. Background controllers and the `Scaling` group are refused by name. Milestone 5's stage compiler grows from this package.
    - A stage that zooms stops by name until a probe runs one; the Follow and Free views stop.
    - Not reached by any case or probe: the y tension, `autocenter` and `lowestcap`, the correction for a stage taller than the screen, and `ScreenBound` with one `movecamera` value. The camera's y steps when it is more than 5.5 from its target, and the edge player's velocity when it faces left, are checked by the generated cases only. Push, and the camera's lagged position after a push (probe 44g, run in IKEMEN GO only so far), come with the push port.
    - The full run now includes the camera's and the push's generated cases, and the compiler's tests have an explicit time limit (the review's first run had neither).
  - **Player push: step 6's second result (2026-12-14; reviewed).** IKEMEN GO's push detection, the Clsn2 boxes in the baked animations and `PlayerPush` are ported. The runtime equals IKEMEN GO in all three forms on probe 44's ten two-sided runs (walking into a standing player, both walking, a corner, a 640 character, a `PosAdd` after a push, `ScreenBound` with parts left out), and the port equals IKEMEN GO's own function on 4,000 generated cases. Stock and headless IKEMEN GO write the same lines on all ten.
    - After a push the camera tracks the player's position as `posUpdate` begins, after the state's own controllers (probe 44h).
    - The fixtures have equal weights and never overlap at a centre distance of 0, so the split by weight, the tie-breaks, the check of the y overlap, the pushed player's own clamp and the order of the getters are checked by the generated cases only, each by a few tens of cases. `PlayerPush`'s `priority` and `affectteam` are IKEMEN GO's own parameters and are refused by the build.
    - Clsn1 boxes are baked with hits, in 1c.
    - The census after these ports, over 97 benchmark files of which 93 compile (the other 4 fail in IKEMEN GO's own compiler): the edge and screen triggers and `Width` are used by about half the characters, and are ported next in step 6 (`FrontEdgeDist`, `BackEdgeDist`, the two body distances, `ScreenPos`, `GameWidth`, `Width`). `GetHitVar(isbound)` waits for hits.
  - **The edge and screen triggers and `Width`: step 6's third result (2026-12-14; reviewed). Step 6 is done.** `FrontEdgeDist`, `BackEdgeDist`, the two body distances, `ScreenPos x` and `y`, `GameWidth` and the `Width` controller (edge, player, value; no redirect) are ported. The runtime equals IKEMEN GO in all three forms on probe 48's eight two-sided runs (a 640 character on either side, state types A and L, Width's three parts, a jump over a standing player) and on probe 47 (`VarRandom` with no range); the port equals IKEMEN GO's own functions on 4,000 generated edge cases, and the four-way check now carries the camera's limits. Stock and headless IKEMEN GO write the same lines on all nine runs.
    - What the probe's page had read wrong, each corrected from the run: the four distances are truncated to integers; `ScreenPos` is in the reader's units; `GameWidth` is the screen's width for a mugenversion 1.0 character, because the release's `common.const` sets `Default.LegacyGameDistanceSpec` to 1; state -2 reads the facing after the automatic turn. The check script committed with the expectation failed on these and was corrected after the runs; it fails again with each formula planted wrong.
    - The push's generated cases were doubled with aimed ones (unequal weights, a raised player, a player at its limit, three or four players), and probe 48h is the trace in which only the y overlap keeps a pair apart.
    - Checked by generated cases only, no trace: the size of the L offset of the body distances (truncation hides it at the probe's whole-number positions; the A offset's size may be hidden the same way), `GameWidth` for other versions, the distances under a redirect. Truncation of a negative distance is seen by the four-way check and the generated cases, by no trace. The counts for the aimed push cases are the coding session's, not rerun in review. Not covered: `Width`'s redirect (the runtime stops in a state of another localcoord). Added on 2026-12-15 (reviewed): probe 48i shows the sizes of the A and L offsets in a trace and probe 48j `Width` after a state type change in the same tick (it takes the box of the type just set); Elecbyte's documentation is compared in `docs/ikemen-vs-mugen.md`; the census was rerun over 99 files (94 compile) and refuses none of these.
    - Bola's refusals are 325.
  - **The round's start: step 7's first result (2026-12-15; reviewed).** A match's first round is ported from tick 0: the players' ids, life and power, `resetRound` for round 1, the countdown (`stepRoundState` before the round ends, and the round and fight calls as far as they hold it), the position reset, control and state 0 when it ends, the round's timer, the global `AssertSpecial` flags `intro` and `timerfreeze`, `VarRangeSet`, `RoundNo`, `RoundsExisted`, `AuthorName` and `PalNo`. The runtime equals IKEMEN GO in all three forms on probe 49's three runs and probe 50 from tick 0, and Bola against Bola (probes 43 and 46) now runs from tick 0 through states 5900 and 190. In review: stock and the headless build wrote the same lines on the four new runs, the stored slices are in them, the full run passed, and nine of eleven planted errors failed a trace (the two that passed remove what a new world already holds: control off and the command buffers' reset).
    - The countdown reads the `intro` flag of the tick before (probe 49: round state 2 from tick 211, not 210). The model script committed before the runs predicted every stored slice's first tick of round state 2.
    - **Decisions (the orchestrator's; the owner can overturn them).** The round's timings (`start.waittime` 30, `round.time` 0, `callfight.time` 60, `ctrl.time` 50, `over.waittime` 45, and the timer's 99 counts of 60 ticks) are World settings at the pin's values, not read from a screenpack's `fight.def` (`docs/vibugen-vs-ikemen.md`). Turns life recovery leaves 1b: it comes with the Turns scenarios and KO, in 1c at the earliest. `RemapPal` is ported with the palette drawing, against a golden image; until then the common state 5900's `RemapPal` is skipped by name (identity under the pin: read) and a character's own is refused. The drawing's global flags (`nobardisplay`, `nobg`, `nofg`, `nomusic`, in 24 to 54 of the benchmark characters) are World flags that nothing in vibugen reads yet; a test reads them, no trace can.
    - Stops by name: a round after the first, the round's end (time over, the countdown below 0), the intro skip (a button held while `intro` holds the countdown), any other global flag.
    - The engine stand-in's `data/common.cmd` gained the release's four blank hold commands, without which a character with none of its own does not compile the common states; no stored slice changed.
    - Checked by nothing yet (the coding session's sweep and swap check, not rerun in review): 72 of 183 mutated lines and 7 of 36 swaps. The round's timer and `timerfreeze` (no compared line or ported trigger reads the timer), the stops past the round, `RoundsExisted` by side, three `VarRangeSet` branches (the default last index, a range of one, the whole-map clear), `PalNo`'s default, `posReset` with no team and its y and z, the first animation when a character has no action 0. Velocity at the position reset is read, not run.
  - **The round's end by time over: step 7's second result (2026-12-15; reviewed).** Ported: the countdown below 0 (`stepRoundState` after the round), `roundEndDecision` for a time over (the lives compared to a thousandth, the guard that keeps a full bar from tying, the perfect and clutch win types, the finish, the winning side, each side's effective loss), the wins and draws, the wait for round state 4 on a player not ready, control taken, the win, lose and draw poses (180, 170, 175), `inputWait`, the jump refused after the round, power and life frozen after it, `LifeAdd` and `LifeSet`, the triggers `Win`, `Lose`, `DrawGame`, `WinKO`, `LoseKO`, `WinTime`, `LoseTime`, `WinPerfect`, `MatchOver` and `MatchNo`, and each player's palette as the quick match chooses it. The runtime equals IKEMEN GO in all three forms on probe 51's five runs from tick 0 to the stop by name on each run's last tick (the fade-out; the win poses' skip on the fifth). In review: stock and the headless build wrote the same lines on the five runs and probe 50's longer run, every stored slice is in them in order (probe 50's but for its pin line, which names the headless build before the O line), the model script committed before the runs predicted every field of every tick, the full run passed, and fourteen of fifteen planted errors failed a trace, each of the five runs failing alone for the reason it was built for (the perfect guard, a heal made absolute, the frozen timer, the player not ready, the wins a match needs). The one that passed removes `inputWait`'s second condition, which a time over never reaches alone.
    - **The O line.** The headless observer writes the round's state each tick (the countdown, the timer, the finish, the winning side and win types, the pose and wait timers, the wins, draws, effective losses, the fade-out, the palettes) and the run's settings (the round time, the wins and draws a match allows, the palettes asked for). The harness takes the settings from it and compares the rest. These rest on the headless build alone, stock writing nothing that shows them: the countdown beyond the round state it gives, the pose and wait timers, the effective losses, the fade-out, the draws, the wins (except through `MatchOver` on the fifth run), and the clutch and non-perfect win types. Slices older than probe 51 store no O line; three were regenerated in their pin line only.
    - **Short rounds.** Probe 51's runs are given `-time 2` (a 120-tick round), one of them `-rounds 1`, and all `-p1.color 1 -p2.color 2`; the harness now gives each player the run's palette (before, every player had palette 1).
    - **Decisions (the orchestrator's; the owner can overturn them).** `NotHitBy` in vibugen's common 170 and 175 is skipped by name in probe builds until hits are ported (1c). `WinSpecial`, `WinHyper` and `WinClutch` are refused by name. Two copies of one character with no palette asked for get 1 and 2 in player order, where IKEMEN GO's order is not fixed (`docs/vibugen-vs-ikemen.md`). A single-player test world gains a disabled second player, since a side with no player is a KO.
    - Stops by name: a KO (a side with no player alive, life 0), the win poses skipped, the round's fade-out and all after it (a second round, the match's end).
    - Checked by nothing yet (the coding session's sweep and swap check, not rerun in review; counts as reported): 63 of 186 mutated lines and 9 of 60 swaps. The jump's block after the round and `inputWait`, which hide each other (removed together by hand once, probe 51's first run failed). The clutch threshold met exactly, the poses sent once only, a draw's pose 175 against 170, the timer after the round, the over flag's clear in `actionFinish`, the palette fallback branches, `LifeAdd`'s value 0, its minimum damage and its wrap guard. `WinKO` and `LoseKO` are read true only in the four-way's KO scenarios. The line numbers cited in the new port-map rows were not rechecked against the source.
    - **`LifeSet`, step 8's first item (2026-12-16; reviewed).** Probe 52, a sixth run of the same fixture: an ordinary value, a value above the maximum (clamped), a value after the time over that turns the round into a draw while it is decided, and a value in the no-damage time (ignored). The runtime equals IKEMEN GO in all three forms from tick 0. In review: stock and the headless build wrote the same lines, the stored slice is in them, the model predicted every field, the full run passed, and three planted errors failed (the clamp one short, the interpreter's value off by one failing its form alone, the no-damage time shortened). Still checked by nothing in `LifeAdd`: its minimum damage of 1, its wrap guard, the reset of its `absolute` and `kill`.
    - **Bola against Bola, movement only: step 8's result (2026-12-16; reviewed).** Probe 53, two runs from the round's start on vgbolagold's stage. Run a (1,540 ticks): a crossover by a jump with pushes in the air and on landing, both players walking back on the same ticks, each screen edge with the camera at its bound, a run, hops back, two jumps on one tick, a crouch. Run b (800 ticks, a 120-tick round, P2 starting on 500 life): P1 wins by time over and both take Bola's own poses. The runtime equals IKEMEN GO on every tick of both in the plain, fallback and interpreter forms, with all 105 command names. In review: the full run passed with no skip; stock and the headless build wrote the same T and E lines and the same command states on fresh runs of both, and the stored slices are in them; the inputs regenerate byte for byte; six planted errors were each caught (the turn's whole-pixel rule by one value of run a; the round's hold, in the interpreter alone and in all forms; the start life given to the wrong player; the screen edge a pixel out, which probe 43 does not see; a command name dropped).
      - **Walk-in contact is left out.** A Bola walking or running into the other throws (its state 800), which is a hit and step 1c's. The inputs' generator runs a model of both players and writes nothing if forward is held on the ground within 15 pixels; contact here is the jump's and the edges'.
      - **Ported for it:** `AssertSpecial`'s `RoundNotOver` (system.go 3377 and 3486: Bola's win pose holds the round before its fade-out) and a player's start life (`World.start_life`, a run's `-pN.life`). Bola's refusals fell from 303 to 301.
      - **Four predictions missed** and stay recorded as missed in `oracle/probes/p53-movement.md`: the intro flag lasts one tick longer; a character older than MUGEN 1.0 turns only once P2 is a whole pixel behind (`rdDistX`); the crouch's animation; run b's time over a tick later. The first two are now in `docs/tick-spec.md`.
      - **Decisions the orchestrator made, the owner's to overturn.** Bola's `NotHitBy` in its poses 170 and 182 is skipped by name until hits (the skip list's one allowed growth, 83 to 85). The background's palette flash on Bola's win (`BGPalFX`, `ss.sts` 1556) stays skipped until the PalFX family (1d): measured again in review, it changes 369 lines of run b in IKEMEN GO, all of the background's palette effect (F), and the check now fails on a line of any other letter. On vgbolagold the screen's edge with the camera at its bound is "the edge"; probes 47 and 48 hold the stage's own bounds.
      - **Not compared in these runs:** the palette-effect lines (F and L) and the explods' lines (X, 108 in run a), which wait for 1d. **Checked by nothing yet:** the start life's clamp, the per-tick clear of the `RoundNotOver` flag, the win poses skipped while it holds (a stop by name), run b's fade-out (probe 51 has that stop). Positions, the camera and the round state rest on the headless build alone, as before; stock writes only the T and E lines here.
      - **The coverage line** is written by the test from the interpreter's run and compared with a stored one: run a enters 12 of Bola's states and runs 12 of the 89 controllers; 47 of the 132 triggers are named in a controller it reached (named, not necessarily evaluated). Vibugen's own common states are not counted. As reported, not rerun in review: the sweep (35 of 43 caught) and the swaps (6 of 7).
    - The mutation scripts gained two opt-in flags, timeouts judged alone and the first failing lines of every failing check (an outside contribution, validated on 114 mutants with the same caught-or-not in every mode; measured gain 1.12 to 1.43 times, `runtimes/godot/README.md`).
  - **1b's gate (2026-12-16; reviewed, claimed locally).** Every 1b scenario equals IKEMEN GO in the plain, fallback and interpreter forms in the full run with skips turned into failures, rerun in review. The coverage line is written by a test as the union of Bola's four world runs (probes 43, 46, 53a, 53b): 15 states entered; 15 of the 89 controllers run in Bola's own states; 48 of the 132 triggers named in a controller reached. Each run's line is checked by its own test against what the interpreter ran (a controller not recorded fails that run's test), and the union is made from the four stored lines and fails when a run is dropped. Vibugen's common states and the synthetic fixtures' probes are not counted.
    - **What 1b is not.** Round flow is one round, to the start of its fade-out: a later round, the fade-out and what follows, and the win poses skipped stop the run by name, and are owed in 1c with KO. Walk-in contact between two Bolas is left out (its throw). Palette-effect and explod lines are recorded and not compared until 1d. Also stops by name: a stage that zooms, the Follow and Free camera views, buffering through a pause.
    - **Unchecked or thin**, each named in `docs/port-map.md` (73 rows carry a list): camera y tension and a stage taller than the screen; push's weight split and tie-breaks beyond generated cases; several branches of `VarRandom`, `PlaySnd`, `VarRangeSet` and `LifeAdd`; at the round's end the jump block and the command wait, which hide each other; the start life's clamp; the pre-1.0 turn rule, which rests on one value. Positions, the camera's hidden fields, variables, random draws, sounds and the round state are compared with the headless build's lines only; stock IKEMEN GO writes the entity and command lines.
    - "Stored traces for Bola pass in CI" stays Milestone 1's item: there is no CI yet (6.3).
- **1c. Hit resolution, guard and get-hit.** `HitDef`, guard, the round's end by KO with the fade-out, the next round and the match's end (left by 1b) (since D12 of 2026-12-16 the KO up to the loser's state is character logic and stays tick for tick; the fade-out, the next round and the match's end are match shell, built to work and compared as an order of events), the get-hit and lie-down common states, and the ours-against-stock comparison for those states (6.3). The hit code is first read in full into `docs/tick-spec.md`, each statement marked read or run. The victim is one whole entity and the hit code never reaches a concrete character behind it (`docs/damage-contract-design.md`, "What step 1c is asked"). Hit sparks are explods: they are skipped by name here, and the first FightFX pack moves to 1d with `Explod` (2026-12-16); hit and guard sounds are compared as events. Custom states reopen `Const240p`: the generated forms fold it with the compiled character's localcoord width, which is right only while that character owns the state it is in, and a character's own states -2 and -4 run while it is in another's state. (A redirected `Const240p` is no longer folded: since step 5 of 1b it reads the target's state owner at run time.) Custom states also settle which string pool the interpreter reads a text from (1b, step 5's result).
  - **The hit code read: 1c's first step (2026-12-16; reviewed).** `docs/tick-spec.md` section 10 holds the hit pass in order, read and not run: where it sits in the tick (after push, before the camera), who wins when two attacks meet, what a hit writes on the victim, and the change into the get-hit states. `HitDef`'s parameters are listed by the sub-step that ports each (`oracle/probes/p55-hit-draft.md`); `HitOverride`, `ReversalDef` and a throw's random draw wait for later steps and are refused by name. Red life, dizzy and guard points are off under the pin. The KO's slow motion changes how many frames make a tick, not what a tick does; the KO step decides how the harness follows it.
    - **The turn rule has its own probe (54).** A character older than MUGEN 1.0 does not turn with the opponent 0.5 behind and turns at 1.5; a 1.0 character, the control, turns at 0.5. Stock and headless agree; the runtime equals both runs in three forms; the rule dropped fails one run and the rule applied to every version fails the other (the second planted in review).
- **1d. Targets, throws, pauses and effects.** `TargetBind`/`TargetState`, `SuperPause`/`Pause`, `Explod` with the first FightFX pack and the hit sparks, `AfterImage`, `PalFX`; walk-in contact between two Bolas, which is Bola's throw; then `kfm` against `kfm` and `kfm` against `kfm720`.
- **Platformer spike at the end:** `kfm` walks off a ledge, lands at two heights, and hits and throws a plain Godot body, with the project at 30, 60 and 120 physics ticks. It settles the `Pos Y` model, the shape-query mechanism and the Godot floor version before Milestone 2 builds on them.
- **Exit Gate:**
  - Each step: trace equality with IKEMEN GO on that step's scenarios, and a coverage line with them (states entered, and controllers and triggers exercised out of the 89 controllers and the 132 triggers `docs/scope-table.md` lists; the 127 this plan says elsewhere is an earlier count).
  - Trace equality for `kfm` against `kfm` and against `kfm720` on scripted scenarios (movement, normals, specials, supers, guard, knockdown, throw, and one built to reach the engine's own random draws), run locally.
  - Stored traces for Bola, the project's own character, pass in CI.
  - The speed budget is met, or the benchmark's result is put to the project owner.
  - The golden-image test passes against its IKEMEN GO reference.
  - The common-state comparison passes for the states named in 6.3.
  - The platformer spike names a configuration that works, or it blocks the work that depends on it.

### Milestone 2 — Full Controller & Trigger Coverage, Oracle Parity
- Complete the 89 state controllers and 127 triggers at parameter level, in families: expressions and redirects; hit resolution (`HitDef`, `ReversalDef`, `HitOverride`, guard, juggle, targets); helpers, explods and projectiles; global effects (`SuperPause`/`Pause`, `PalFX`/`BGPalFX`/`AllPalFX`, `AfterImage`, `EnvShake`, `AngleDraw`/`Trans`); audio (`PlaySnd` with `freqmul`, channels).
- List and test the engine behaviours that are neither controller nor trigger: command matching, run order, push, auto-turn, guard entry, get-hit entry, round flow, the camera.
- Complete `vibugen`'s own common states, in every dialect variant, and its FightFX pack.
- Add Simul and Turns scenarios, and long runs of seeded random raw inputs for both players over tens of thousands of ticks, which the replay route makes cheap.
- Run the differential oracle suite across the synthetic fixtures and, locally, the benchmark characters (`kfm`, `kfm720`, `bola-v1.1`, `vegetto`, `apelao`, `cvsguile`, `cvsgouki`, `Axel`).
- **Exit Gate:**
  - Every one of the 89 controllers, with a non-default value of each parameter, and every one of the 127 triggers is exercised in a compared trace. The count is reported, and each row of the parity matrix names the fixture behind it.
  - Zero differences on the synthetic fixtures.
  - On the benchmark characters, including Bola's recursive `Demi` helpers and `xPAUSE` time freeze and Candy Vegetto's trigonometric flight, differences are counted per character and each remaining one is a named exception with its reason.
  - The ours-against-stock comparison enters every common state and every `HitDef` animation type and ground type.
  - The random-input runs pass.

### Milestone 3 — Multi-Genre Profiles (Platformer & Beat 'em Up) + Example Games
- Implement the environment interface for the platformer (`CharacterBody2D` physics, the `Pos Y` model from the spike, shape queries and hurtbox for foreign bodies, `EnemyAIAdapter`) and for the beat 'em up (2.5D X/Z ground plane + Y jump altitude, Z-hit tolerance band, Y-sorting, multi-enemy targeting, the lane profile).
- Build the stand-in and the `VibugenVictim` node for non-vibugen bodies as designed (`docs/damage-contract-design.md`, 7.5), against `kfm`'s throw and Bola's `Demi`, whose victim runs an animation change and has its life set from inside the throw. Before it: the design's census told apart into the three kinds of custom state.
- Publish `docs/profile-tables.md`, core branches included, and list in the compile report which of a character's states use a changed trigger or controller.
- Build `examples/godot-platformer-demo` and `examples/godot-beatemup-demo` as thin harnesses (section 9).
- **Exit Gate:**
  - Scripted scenarios pass for each profile, with the character as hero and as enemy, against expected values written down beforehand: ledge fall, landing at two heights, a slope, a moving and a one-way surface, a hit and a throw on a plain body with damage both ways and each hit counted once, the lane hit band, a wave of enemies.
  - Each trigger and core branch named in the profile tables has at least one assertion.
  - Bola's `Demi` works against a plain body, or is rejected whole, with a separate supported throw shown to work.
  - The same compiled character (states, data and assets, identical by content hash) is used by all three examples; only the adapter written into its scene differs.

### Milestone 4 — AI-Agent Integration Stack & Developer Polish
- Finalize the manifest schema with measured and estimated values (8.2), the move classifier, and the per-char `AGENTS.md`.
- Ship `skills/vibugen-integrate/SKILL.md` and `vibugen verify` with its in-game check. No MCP server (8.4).
- End-to-end benchmark: give a fresh AI coding agent a Godot game and a character, prompt *"use vibugen to add this character as an enemy"*, and check the result. The games, the agent and the model are named before the runs, and one character with a legacy AI is among them.
- **Exit Gate:** In at least 8 of 9 runs (three games, three runs each) the agent completes the integration with zero manual edits and `vibugen verify` passes. In each, the host game's own health value is observed changing, outside `vibugen`'s signals, from damage dealt by the character's own `HitDef`, not through `force_state` or `apply_external_damage`.

### Milestone 5 — MUGEN Scenarios / Stages (Godot 4.x)
- Implement `StageIR` (`BGdef`, `BG`, `BGCtrl`, perspective `parallax` shader, animated tiles, camera bounds/zoom, BGM).
- Test against stages with multi-layer vertical scrolling and a perspective floor.
- **Exit Gate:** For a set of test stages and a tolerance both named beforehand, renders taken at several ticks along a camera path match IKEMEN GO screenshots, so that `BGCtrl` timing, tile velocity and oscillation are seen; camera bounds match; music loops where IKEMEN GO loops it. This gate runs locally, like every comparison against the live oracle.

### Milestone 6 — Second Engine Backend: Unreal Engine 5.9 (PaperZD) & UE6 Verse Prep
- Implement a second backend (`compiler/backend-ue5-paperzd/`) and its runtime.
- Follow up with a Verse backend once UE6 Early Access lands.
- **Exit Gate:** The second backend consumes the same IR with no change to it, or with a small number of changes named in advance, each a fix to the IR and none a leak from the first engine; changes of meaning count, not only edits to types. Its runtime reproduces the traces the repository holds (the synthetic controller-family fixtures and Bola, the project's own character), and the `kfm` traces locally. The second runtime's size and porting time are reported against the first: that is the measure of what was reused, and the first real test of goal 6.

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
7. **Legacy `var(59)` / `var(55)` AI vs. External Enemy AI:** When dropping an old MUGEN character into a game as an enemy, its built-in `.cmd` AI might fight the game's enemy AI or refuse to activate because MUGEN 1.0's `AILevel` isn't checked. `EnemyAIAdapter` should offer two modes: (a) **External AI Mode** (the game's behavior script asserts commands through `execute_move`, and the character's own `Statedef -1` still decides; it is not suppressed. The character's own AI is held off by keeping the detected legacy AI variable and `AILevel` at 0. The detection is a guess, so the manifest says when that could not be done), and (b) **Native MUGEN AI Mode** (drive `AILevel` and/or auto-detected legacy AI variable).
8. **Audio `freqmul` Pitch Scaling & Channel Interrupts:** `PlaySnd` supports `channel`, `lowpriority`, `freqmul`, `loop`, and `pan`. Godot's `AudioStreamPlayer.pitch_scale` maps to `freqmul`. IKEMEN GO clamps `freqmul` to the range 0.01 to 5 and applies it by resampling, so pitch and length change together (read in its source, then measured on IKEMEN GO's own mixer output, probe 21). Stock also cuts a sound short by up to 513 source samples, depending on timing; `vibugen` plays it to its resampled end, the first entry of `docs/vibugen-vs-ikemen.md`. Whether Godot's `pitch_scale` covers the top of that range is still to check, when the audio pool is written. The pool is at world level, with channel 0 stopping when the player is hit and `StopSnd -1` stopping everyone's sounds (7.3).
9. **Copyright & Legal Hygiene for `vibugen`:** Never commit ripped Capcom/SNK/DBZ/Nintendo community characters into the `vibugen` git repository. Keep the repo's CI suite 100% clean-room (synthetic MIT/CC0 characters + explicitly permitted original characters), and load community regression characters from a local out-of-repo directory (`VIBUGEN_TEST_CORPUS=<a folder outside the repo>`). Elecbyte's own files (`data/`, `kfm`) are licensed non-commercial and stay out of the repository and the examples as well (1.3).
10. **Godot Coordinate & Scale Normalization:** MUGEN uses pixel coordinates relative to `localcoord` (typically `320×240`, `640×480`, or `1280×720`) with Y-down in screen space and negative Y = upward velocity/position — which **matches Godot's Y-down 2D axis!** (unlike Unreal, where Z is up). Scaling is more than one factor: positions are simulated in one game space and expressions are evaluated in the state owner's `localcoord`, because vectors between characters scale by the ratio of coordinate-space widths and a thrown character runs states written in the thrower's space. `kfm` (320×240) against `kfm720` (1280×720) is the fixture..
11. **Random Numbers:** `Random` is a trigger, and the engine draws from the same generator outside triggers as well. A trace only compares with the oracle when the seed is the same and every draw is made at the same point of the tick. The seed comes from the replay file, both players are scripted, and the generator's state is on every tick of the headless build's trace (6.3).
12. **The Target Is a Pinned Version:** Parity is with IKEMEN GO v1.0.0 under the pinned configuration. A newer IKEMEN GO release is adopted on purpose, by regenerating the traces and reviewing every change, never by drift.
13. **Things Read but Not Yet Run:** Milestone 0 ran what 6.2, 6.3 and 7.1 had only read, and settled the five readings that were disputed or open (section 13). The specifications mark each statement as read or run, and `tick-spec.md` ends with what is still only read: the inside of hit detection above all. Everything this plan says about how Godot behaves (import of index textures, physics at other tick rates, blend modes) is inferred and has a named check in Milestone 1. The cost of 32-bit rounding is measured per operation (6.2) and not yet for a whole character.
14. **IKEMEN GO's Licence Notice Ships in Games:** The compiler is built from IKEMEN GO's code and the runtime is ported from it, both under MIT. The notice goes into `res://vibugen_runtime/` and stays there in every game built with `vibugen` (7.3). Nothing in the runtime is ported from Go's own source since the port of its `sin` and `cos` was removed (7.4), so Go's BSD notice does not ship; it returns with any later port from Go. So the runtime cannot be offered without attribution, whatever licence `vibugen`'s own code has.
15. **The Runtime Is the Project:** It is estimated at 12,000 to 28,000 lines of GDScript (7.4), it is ported again for every engine, and a newer IKEMEN GO changes code that was ported by hand. The port map and spike S1's harness exist because of this (7.4).

---

## 13. Architectural Decisions

The five decisions this plan first left open, as settled on 2026-12-09 after a review by nine models, followed by four more that the review raised and two the project owner took on 2026-12-10 at the end of Milestone 0, and one more on 2026-12-16 (D12).

| # | Decision | Settled As | Alternative Not Taken |
|---|---|---|---|
| **D1** | **Compiler Core Language** | **Go, on IKEMEN GO's own compiler** (4.1). Spike S0 passed its four criteria on 2026-12-09 | Rust with its own frontend; TypeScript; Python |
| **D2** | **State Logic Execution in Godot** | **Hybrid kept:** `.tres` data + generated `.gd` states, each a static function over the executing entity; generated files always rewritten, user changes in override files (7.2). Checked by the Milestone 1a benchmark | A data interpreter in GDScript, unless the benchmark shows generated code loses |
| **D3** | **Godot Shared Runtime Packaging** | **Shared `res://vibugen_runtime/`**, a `VibugenWorld` node the level author places, a fallback world for the one-character case, a runtime version check (7.4). Generated files reach the runtime through `preload`, not through global class names (7.2) | A mandatory Autoload or EditorPlugin; a world created lazily under the root; `--runtime-mode bundled` (deferred) |
| **D4** | **Collision Strategy Across Genres** | **Analytical CLSN checks are the only hit authority** between vibugen entities in every profile; a non-vibugen body meets them through a stand-in character in the world, with the two-call damage contract of `docs/damage-contract-design.md` (7.5; designed 2026-12-11 after two review rounds and the owner's decisions) | Pure `Area2D` everywhere; a two-way `Area2D` bridge |
| **D5** | **First Consumer Example Order** | **Fighting arena first** (as a trace harness), with a thin platformer spike at the end of Milestone 1; platformer and beat 'em up examples in Milestone 3 | Platformer first |
| **D6** | **What Parity Is Measured Against** | **IKEMEN GO v1.0.0** under a pinned configuration, for its MUGEN-compatible part (goal 2). MUGEN 1.1b1 is not run | MUGEN itself (Elecbyte's documentation first, MUGEN 1.1b1 second, IKEMEN GO third) |
| **D7** | **Which Profiles the Promise Covers** | **Fighting only.** Platformer and beat 'em up are documented adaptations (7.5) | Parity claimed in every profile |
| **D8** | **Where the Behaviour Is Written** | **Once per engine**, held together by the tick specification, the controller schema table, the profile tables, the port map and the stored traces (3.1). A reference interpreter over the IR is deferred; a port of IKEMEN GO's own bytecode interpreter serves as the benchmark's other arm (7.2) | A reference interpreter in the compiler core now; one runtime description emitted per engine |
| **D9** | **Common States and FightFX** | **`vibugen`'s own**: new files written to behave as IKEMEN GO does, with IKEMEN GO's behaviour as the test (6.3, 7.2). Its `common1.cns.zss` may be read to understand a state and is not converted line by line. Elecbyte's files and `kfm` stay out of the repository and the examples | Shipping Elecbyte's non-commercial files; compiling or translating IKEMEN GO's ZSS rewrite |
| **D10** | **How the Runtime Is Produced** | **By hand, function by function**, each checked against IKEMEN GO's own function with spike S1's harness and shared support file. Godot's built-ins; a difference from IKEMEN GO's gets a ported replacement only where a real character can reach it, and is otherwise documented in `docs/vibugen-vs-ikemen.md` (changed by the owner on 2026-12-10, when the port of Go's `sin` and `cos` above 2^29 was removed; 7.4) | Developing the machine translator further now; Go's math functions ported throughout |
| **D11** | **Scope Beyond MUGEN 1.1's Documentation** | **Accepted:** each feature that the benchmark characters write and IKEMEN GO applies, wherever MUGEN's documentation gives it the same form: 17 keys by name and 7 by family, in `scope-table.md`. Everything else IKEMEN GO adds fails the compile; its own constant keys only warn until Milestone 1c (6.2 item 3) | The documentation alone; everything IKEMEN GO compiles |
| **D12** | **Where Tick-Exact Parity Is Required** | **The character's own logic only** (the owner, 2026-12-16; most uses will be adapted genres, which replace the match around the character). States, expressions, commands, animation, physics, hits, damage, get-hit and guard, and every value a character's triggers read, stay tick for tick against IKEMEN GO. The **match shell** is built to work and is checked by the order of its events, not tick for tick: the round's intro, timer, fade-out, the next round, the match's end and the win count; the KO's slow motion and the win poses' timing; the camera and what the screen shows. It still gives the triggers a character reads (`RoundState`, `RoundNo`, `Win`, `Lose`, `MatchOver` and the like) their values in IKEMEN GO's order. A shell value a character's logic depends on at a tick (the screen edge in the corner push, `ScreenPos`, `BackEdgeDist`) counts as character logic. What is already ported and compared stays as it is | Tick-exact parity for the whole match |

**Settled in Milestone 0:**

| Question | Answer |
|---|---|
| Is a replay file that `vibugen` wrote accepted by stock IKEMEN GO, and on which tick does its first record land? | Yes. Record k is read on tick k (6.3) |
| Does `system.zss` change anything a MUGEN character can see? | Yes: Turns life recovery, which `Life` reads. The pin keeps it and drops the other eight (6.3) |
| Which `AnimElem` comparisons differ on an element that does not exist? Does a redirect before `abs` or `ifelse` read the caller? | All six comparisons are undefined. The redirect reads the caller, `cond` excepted (6.2) |
| Where in the tick does the Lua hook fall? | At the end of the tick, after collision: read in the source, and seen in a run where a projectile's first record and its target's get-hit state share a tick (6.3) |
| The per-operator table for undefined, both sides of `&&` in a controller, a nested redirect, a repeated parameter | As 6.2 now states them; the table is in `ir-spec.md` |
| How is the generator's state observed without drawing from it, and is world X exact through Lua? | Both are written directly by the headless build's observer (6.3) |
| Can the behaviour code be translated to GDScript by machine? Can IKEMEN GO be cut to a headless oracle? | S1: on easy code yes, but the runtime is ported by hand (D10). S2: yes, identical to stock on the shared trace lines (6.3) |

**Still open, each decided by a named test and not by a vote:**

| Question | Decided By |
|---|---|
| Generated GDScript or the bytecode interpreter, and what 32-bit rounding costs for a whole character | The benchmark of 7.2 against its stated budget: three arms on the operator fixture in Milestone 1a, the deciding run with helpers and a real character in 1b |
| Must the plain form guard a NaN? Probe 28 showed what IKEMEN GO does with one, and that the plain form differs wherever one arises (6.2) | Decided when a compared character first produces one, and before Milestone 1c's gate at the latest; until then the trace runner's stop finds it |
| Do the lifted trees mean what IKEMEN GO's interpreter computes? | The four-way expression check of Milestone 1a step 4 (4.1): the expressions of the fixtures and Bola whose opcodes are ported give the same results in IKEMEN GO's own interpreter and in the three Godot forms. In review of its first form, `>=` made to act as `>` passed every behaviour check in each form. A swap check followed: each operator, range bound, jump sense and variable family is rewired to a sibling in each form, 147 swaps, and each one fails a check of behaviour, the golden text not counted; in review the `>=` swaps were repeated and are caught. Closed for the opcodes ported so far; each opcode ported later joins the swap check |
| Does Godot's `sin` or `cos` ever differ from Go's in a trace? | The random-input runs of Milestone 2 (7.4) |
| Does the headless build run on Linux, and can the oracle run in CI? | A run on Linux; open (6.3) |
| Which Godot mechanism covers the blend modes, and do index textures survive import? | Milestone 1a golden-image test (6.1) |
| The platformer `Pos Y` model, the shape-query mechanism, and behaviour at 30/60/120 physics ticks | Milestone 1 platformer spike |
| Does IKEMEN GO cap `RemapPal` mappings? Does `AfterImage` share `PalFX`'s evaluator? | Read when that code is ported (6.1) |
| A proxy or a capability contract for throws on plain Godot bodies | Milestone 3 design (7.5) |