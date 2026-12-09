# vibugen — Initial Architecture & Implementation Plan

> **Document Status:** Standalone Architecture & Planning Proposal (v0.1)  
> **Target Audience:** Human engineers and autonomous AI agents evaluating, refining, and executing the implementation of `vibugen`.  
> **Context Requirement:** None. This document is self-contained and assumes no prior conversation history.

---

## 1. Executive Summary & Vision

**vibugen** is an offline, dev-time compiler and asset pipeline that transforms legacy **M.U.G.E.N** characters (and, in later phases, stages/scenarios) into **native, standalone, editable game-engine assets and source code** — starting with **Godot 4.x** (pure `.tscn` scenes, `.tres` resources, `.gdshader` shaders, and typed GDScript `.gd` files), and architected from day one to scale to **Unreal Engine 5.9 (C++ / Blueprints / PaperZD)**, **Unreal Engine 6 (Scene Graph / Verse)**, and other modern engines (Unity, Defold, Web/Canvas) without architectural rewrites.

For over 25 years, the M.U.G.E.N community created tens of thousands of intricate 2D characters, movesets, VFX, sound banks, and stages. Today those assets are trapped inside MUGEN-specific fighting-game runtimes. `vibugen` unlocks that entire constellation of community creations so developers — and AI coding agents — can drop them directly into **modern games of any genre**.

### 1.1 Primary Goals (Milestone 1–4 Scope: Godot 4.x)
1. **Dev-Time Offline Compiler:** `vibugen` runs at development time (`vibugen compile <char.def> --target godot --profile <genre> --out <dir>`), emitting human-readable and engine-native files into an existing Godot project.
2. **100% MUGEN Character Function Parity:** Every valid MUGEN character capability must work — all state controllers (`HitDef`, `Helper`, `Explod`, `Projectile`, `TargetState`, `BindToTarget`, `SuperPause`, `PalFX`, `AfterImage`, `PlaySnd` with `freqmul`, etc.), all triggers and redirects (`parent,`, `root,`, `helper(id),`, `target,`, `enemynear,`), inline expression assignments (`var(x) := expr`), `Statedef -1/-2/-3`, `common1.cns` overrides, SFF v1/v2 sprites & palette swaps, AIR animations/CLSN boxes, and SND audio.
3. **Multi-Genre Flexibility:** Official first-class compiler profiles for:
   - **Fighting Games** (1v1 / Simul / Tag, faithful MUGEN ruleset)
   - **2.5D Beat 'em Ups** (Streets of Rage / Final Fight / OpenBOR-style X/Z ground plane + Y jump altitude)
   - **2D Side-Scrolling Platformers** (Mario / Sonic-style tilemaps, slopes, ledges, one-way platforms, free camera; playable hero *or* enemy/boss)
   - Plus clean idiomatic Godot surfaces so humans or AI agents can adapt output characters into *any* arbitrary Godot game (Metroidvania, roguelike, boss rush, RPG).
4. **Fully Standalone Output (Zero Runtime Plugin Required):** Compiled output consists purely of native Godot 4.x scenes, resources, shaders, and GDScript. No GDExtension, no C# runtime, no mandatory EditorPlugin installation. Users compile a character into their Godot project and instantiate its `.tscn`.
5. **AI-Agent Friendly by Design:** Because no static compiler can predict every bespoke game's health system, enemy AI, or damage interface, `vibugen` ships first-class agent tooling (JSON semantic move manifests, deterministic CLI, Agent Skill `SKILL.md`, optional MCP server, headless Godot verification harness) so a user can prompt: *"Use vibugen to take character ABC and add it as an enemy in my game XYZ."*
6. **Multi-Engine Scalable Core:** Strict compiler separation between an **engine-agnostic Frontend + Canonical IR + Asset Pipeline** and isolated **Target Engine Backends**, preventing Godot-specific assumptions from creating technical debt when adding UE 5.9 PaperZD and UE6 Verse.

### 1.2 Longer-Term Goals (Post-Godot Milestones)
- **MUGEN Scenarios / Stages:** Compiling stage `.def`/`.sff`/parallax/`BGCtrl`/BGM into Godot `Parallax2D`/`Node2D` scenes (and UE equivalents).
- **Unreal Engine 5.9 Export:** Emitting C++ state-machine classes, Paper2D/PaperZD flipbooks/sprites, and PaperZD AnimBP/Blueprint wiring (leveraging UE 5.9's Editor Python & Unreal MCP).
- **Unreal Engine 6 Export:** Emitting **Verse** gameplay modules and **Scene Graph** entities/components once UE6 reaches Early Access (currently targeted by Epic for late 2027).

### 1.3 Explicit Non-Goals (For Initial Scope)
- Not a runtime MUGEN engine or MUGEN screenpack/motif replacement (use **IKEMEN GO** for playing MUGEN natively).
- Not supporting WinMUGEN raw memory-corruption exploits ("null/arbitrary code execution cheapies" that exploit x86 memory layout). Standard "cheap" characters built with legal CNS controllers (e.g., unblockable full-screen attacks, 1-hit KOs, custom states) *are* supported.
- Not bundling copyrighted third-party MUGEN characters or commercial ripped sprites inside the `vibugen` repository.

---

## 2. MUGEN Ecosystem Context & Prior Art Analysis

Understanding the existing open-source MUGEN ecosystem prevents reinventing solved problems and establishes an objective correctness oracle.

### 2.1 MUGEN Engine Compatibility Baseline
Legacy community characters span four major dialects that `vibugen` must handle cleanly:
| Era / Engine | Key Characteristics | Compatibility Implication for `vibugen` |
|---|---|---|
| **DOS MUGEN (`04.14.2001`)** | 320×240, SFFv1 (PCX + 256-color palettes), Allegro audio (`freqmul` worked), permissive CNS parser, Latin-1/Shift-JIS files | Many classic characters declare `MugenVersion = 04,14,2001`, contain minor CNS typos/duplicate keys, omit optional params (like `time = 1` on `NotHitBy`), and rely on `PlaySnd` `freqmul`. |
| **WinMUGEN / WinMUGEN Plus** | Leaked 2003 Windows beta + community patches; huge 2003–2010 character library; `var(59)` impossible-command AI hacks | Most legacy characters use WinMUGEN idioms and custom AI activation tricks in `.cmd`. |
| **MUGEN 1.0 (2011)** | Official Elecbyte release; `localcoord`, `AILevel` trigger, stricter CNS syntax checks, SDL_mixer (broke `freqmul`) | Introduces `localcoord` scaling and `VictoryQuote`; stricter parameter validation. |
| **MUGEN 1.1b1 (2013)** | Final official Elecbyte release; OpenGL renderer, SFFv2 (RLE8/RLE5/LZ5/PNG8/24/32 with true alpha), stage zoom, AIR scale/angle/interpolation | Peak official MUGEN format specification; `vibugen` must decode both SFFv1 and SFFv2 fully. |
| **IKEMEN GO (Active, v1.0.0 in 2026)** | MIT-licensed open-source Go successor; full MUGEN 1.0/1.1 + WinMUGEN compatibility, rollback netcode, Lua, ZSS, 3D stages, Z-axis (`kfm_zaxis`) | **Primary behavioral oracle and reference specification** for `vibugen`. ZSS support is an optional future frontend extension. |

### 2.2 Open-Source Projects Reviewed & Strategic Value

| Project | Language & License | What It Does | How `vibugen` Should Use It |
|---|---|---|---|
| **[ikemen-engine/Ikemen-GO](https://github.com/ikemen-engine/Ikemen-GO)** | Go · MIT | Most complete open-source MUGEN implementation (~1.7k stars, `v1.0.0` released 2026). Full CNS compiler (`src/compiler.go`, `src/bytecode.go`), state controllers (`src/state.go`, `src/char.go`), SFFv1/v2 (`src/image.go`), AIR (`src/anim.go`), SND (`src/sound.go`). | **1) Ground-truth semantic reference** for every undocumented trigger/controller edge case. **2) Automated differential testing oracle** (run identical matches in IKEMEN GO and Godot, compare per-frame state traces). |
| **[rugen-dev/rugen-engine](https://github.com/rugen-dev/rugen-engine)** & **[reu/rugen](https://github.com/reu/rugen)** | Rust · Dual MIT / Apache-2.0 | Active Rust MUGEN 1.1 / IKEMEN GO engine with cleanly factored crates: `crates/formats` (`act`, `air`, `def`, `fnt`, `sff`, `snd`, `wav`) and `crates/cns` (`lexer`, `parser`, `cmd`, `state`, `trigger`, `value`). | **Direct architectural inspiration and candidate reference/porting source** for `vibugen`'s Rust binary format decoders and CNS Pratt expression parser. |
| **[juninmd/ultimate-mugen](https://github.com/juninmd/ultimate-mugen)** | Rust · MIT | Active Rust/WGPU MUGEN engine (`crates/formats` + `crates/engine` covering `sff`, `pcx`, `png`, `air`, `snd`, `cns`, `sctrl`, `triggers`, `hitdef`, `zss`). | **Secondary MIT Rust reference** for SFFv1/v2 decoding, CNS controllers, and `common1.cns` edge cases. |
| **[jefersondaniel/godot-mugen](https://github.com/jefersondaniel/godot-mugen)** | GDScript + Rust GDNative · BSD-3-Clause | Runtime MUGEN clone inside Godot 3.5 using Rust GDNative for SFF/SND/FNT/expressions. | **Anti-pattern lesson + rendering reference:** Confirms that runtime GDNative binding locks you to a specific Godot version and breaks standalone portability — validating `vibugen`'s dev-time compilation approach. Still useful to study Godot palette/sprite rendering patterns. |
| **OpenBOR / ChronoCrash** (e.g., *O Ilusionista*'s beat 'em ups) | C · BSD-like | Premier 2.5D beat 'em up engine (X/Y/Z lanes). No auto-converter from MUGEN exists; creators manually rip `.sff` sprites and rewrite entities for Z-axis lanes. | **Domain design reference** for `vibugen`'s Beat 'em Up profile: teaches exact lane-depth mechanics (Z-axis movement, Z-hit tolerance band, Y-sort depth, simplified brawler combo mapping, and why manual sprite-ripping is painful). |
| **xnaMugen / JMugen / OpenMUGEN / Paintown** | C# / Java / C++ | Older partial/experimental clones or converters (Paintown's `mugen.py` is incomplete). | Low reuse value compared to IKEMEN GO, `rugen-engine`, and `ultimate-mugen`. |

> **Key Takeaway:** We do **not** need to reverse-engineer MUGEN's 100+ state controllers and 150+ triggers from scratch. Between Elecbyte's official MUGEN 1.1 docs, **IKEMEN GO** (MIT Go oracle), and **rugen-engine / ultimate-mugen** (MIT/Apache-2.0 Rust crates), every binary format and runtime edge case is already open-source and verifiable.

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
│  • Compatibility Normalizer (DOS / WinMUGEN / 1.0 / 1.1 quirks & warnings)   │
└──────────────────────────────────────┬───────────────────────────────────────┘
                                       │ Raw MUGEN AST + Raw Decoded Assets
                                       ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│ TIER 2: ENGINE-AGNOSTIC MIDDLE-END (CANONICAL IR & ASSET PIPELINE)           │
│  • Typed MUGEN IR (StateMachineIR, ExprIR, ControllerIR, CommandIR, AnimIR)  │
│  • Common1.cns Merger & Override Resolver                                    │
│  • Semantic Analyzer (Move Classifier, Frame Data Extractor, AI Detector,    │
│    Var/Helper/TargetState Dependency Graph, Compatibility Diagnostics)       │
│  • Canonical Asset Baker (Indexed Atlas + 256×1 Palette LUTs, RGBA PNGs,     │
│    Normalized WAV/OGG Audio, FightFX Common Fallback Pack)                   │
│  • Genre Profile Planner (Fighting | BeatEmUp | Platformer | Custom)         │
│  • Semantic Manifest Emitter (<char>.vibugen.json for AI Agents & Tools)     │
└──────────┬───────────────────────────┬───────────────────────────┬───────────┘
           │                           │                           │
           ▼                           ▼                           ▼
┌─────────────────────┐   ┌─────────────────────────┐   ┌──────────────────────┐
│ TIER 3A: GODOT 4.x  │   │ TIER 3B: UE 5.9 (Future)│   │ TIER 3C: UE6 (Future)│
│  • GDScript 2.0 AOT │   │  • C++ StateMachine Gen │   │  • Verse Module Gen  │
│  • .tscn / .tres    │   │  • PaperZD Flipbook/Anim│   │  • Scene Graph Entity│
│  • Palette Shader   │   │  • Unreal MCP / Py Import│  │  • Verse Runtime Lib │
│  • Shared/Bundled   │   │  • Genre Adapter Comps  │   │  • Genre Adapter Comp│
│    GDScript Runtime │   │                         │   │                      │
└─────────────────────┘   └─────────────────────────┘   └──────────────────────┘
```

### 3.1 Strict Shared vs. Engine-Specific Boundary

| Layer | Shared Core (~75% of compiler effort) | Engine-Specific Backend (~25% per engine) |
|---|---|---|
| **Parsing & Decoding** | 100% shared: DEF, SFFv1/v2 (PCX/RLE8/RLE5/LZ5/PNG), ACT palettes, AIR + CLSN, SND/WAV, FNT, CMD, CNS/STS Pratt expression parser, permissive linter. | 0% |
| **Canonical IR** | 100% shared: Strongly-typed expression AST (`ExprIR`), typed controller ops (`CtrlOp`), redirect chains, variable slots (`var`/`fvar`/`sysvar`/`sysfvar`), command DFA, animation timeline with CLSN rectangles, stage BG layers. | 0% |
| **Static Analysis & AI Manifest** | 100% shared: Move classification (idle/walk/jump/light/heavy/special/hyper/throw/projectile/win), frame data, damage ranges, `var(59)` AI detection, FightFX dependency list (`F5,4`, `F0..F3`). | Small engine-specific binding snippet inside manifest (e.g., Godot node paths/signals vs UE component names). |
| **Asset Baking** | 90% shared: Decompressing sprites, deduplicating linked sprites, packing sprite atlases, generating 8-bit index maps + 256×1 RGBA palette LUTs, extracting WAVs, resolving case-insensitive paths. | 10% engine-specific: Writing `.import` hints / `.tres` `AtlasTexture` & `VibugenAnimSet` (Godot) vs Paper2D `UPaperSprite`/`UPaperFlipbook` descriptors & Unreal MCP import scripts (UE5.9). |
| **State Machine Codegen** | Shared IR lowering & optimization (constant folding, dead-state elimination, inline `:=` desugaring into statement-safe temp bindings, short-circuit normalization). | 100% target syntax emission: `GDScriptEmitter` -> `.gd`, future `CppEmitter` -> `.h/.cpp`, future `VerseEmitter` -> `.verse`. |
| **Engine Runtime Library** | Shared specification & differential oracle test suite (JSON test cases + IKEMEN GO traces). | Engine-native runtime implementation of the ~100 controllers, ~150 triggers, CLSN collision, HitDef resolution, palette shader, audio channel pool, and Genre Adapters. |

### 3.2 Backend Trait Contract (Preventing Engine Leakage)
In the compiler core, every engine backend implements a clean trait interface with zero Godot types allowed in `vibugen-ir`:

```rust
pub trait TargetBackend {
    fn id(&self) -> &'static str; // "godot4", "ue5_paperzd", "ue6_verse"
    fn capabilities(&self) -> BackendCapabilities;
    fn emit_character(
        &self,
        char_ir: &CharacterIR,
        assets: &BakedAssetBundle,
        analysis: &SemanticAnalysis,
        options: &CompileOptions, // genre profile, runtime mode, scale, etc.
        out_dir: &Path,
    ) -> Result<EmitReport, CompileError>;
    fn emit_stage(
        &self,
        stage_ir: &StageIR,
        assets: &BakedAssetBundle,
        options: &CompileOptions,
        out_dir: &Path,
    ) -> Result<EmitReport, CompileError>;
}
```

---

## 4. Language & Technology Stack Recommendations

### 4.1 Compiler Core & CLI Language: **Rust (Recommended)**

| Criterion | **Rust (Recommended)** | Go | TypeScript (Node/Bun) | Python |
|---|---|---|---|---|
| **Distribution for Game Devs & Agents** | Single static binary (`vibugen.exe` / `vibugen`), zero runtime install, instant startup (~5ms) | Single static binary, zero runtime install | Requires Node/Bun or heavy packaged binary | Requires Python + native wheels (Pillow/numpy) |
| **Binary Parsing & Atlas Baking Speed** | Native speed for SFFv1/v2 PCX/LZ5/RLE5/PNG decoding & texture packing | Fast, GC overhead on bulk image buffers | Slower for heavy pixel/palette bit-twiddling | Slow without C extensions |
| **Compiler AST / IR Ergonomics** | Algebraic `enum`s + exhaustive `match` make handling 100+ controllers & 150+ triggers bug-resistant | Weak sum types (interfaces/type switches are error-prone for large ASTs) | Good discriminated unions | Dynamic typing risky for compiler IR |
| **Ecosystem Synergy** | Direct synergy with MIT/Apache-2.0 Rust MUGEN crates (`rugen-engine`, `ultimate-mugen`, `reu/rugen`); easy WASM compilation later (browser preview tool!) | Direct synergy with `Ikemen-GO` codebase | Great MCP SDK, easy scripting | Rapid prototyping, weak long-term compiler ergonomics |
| **MCP Server Support** | Official/mature Rust MCP crates (`rmcp`) over stdio in the exact same binary (`vibugen mcp`) | Good MCP libraries | Best-in-class MCP SDK | Good MCP SDK |

**Recommendation:** Write the entire `vibugen` compiler, asset baker, analyzer, CLI, and stdio MCP server in **Rust** (single Cargo workspace producing one `vibugen` executable).
- *Alternative if Go is strongly preferred:* Go is a strong #2 choice because `Ikemen-GO`'s parsers (`src/compiler.go`, `src/image.go`, `src/anim.go`) could be adapted almost verbatim; however, Rust's exhaustive algebraic types and existing MIT Rust format crates (`rugen-engine`, `ultimate-mugen`) provide cleaner long-term maintainability for a multi-backend compiler.

### 4.2 Target Runtime & Generated Code Languages
- **Godot 4.x Backend (Immediate Target — targeting Godot 4.7+ stable, compatible down to Godot 4.4+):**
  - **100% Typed GDScript 2.0** (`.gd`) + **Godot Shading Language** (`.gdshader` for indexed palettes & `PalFX`/`AfterImage`) + standard text-serialized `.tscn` and `.tres` files.
  - *Why NOT C# or GDExtension for output?* The primary requirement is **fully standalone, zero-plugin, drop-in usability** in any Godot project (including standard non-.NET Godot builds and HTML5/Web/Mobile exports). Pure GDScript works out of the box everywhere and is maximally readable/editable by both Godot developers and AI agents.
- **Future UE 5.9 Backend:** Generated **C++ (`UCLASS`/`USTRUCT`)** for the deterministic state machine + **Unreal Editor Python / Unreal MCP scripts** to generate native `PaperZD` Flipbooks, AnimSequences, and AnimBPs.
- **Future UE6 Backend:** Generated **Verse** modules + **Scene Graph** component/prefab descriptors.

---

## 5. Project & Repository Organization

```text
vibugen/
├── Cargo.toml                         # Rust workspace root
├── AGENTS.md                          # Top-level instructions for AI agents working on vibugen
├── docs/
│   ├── vibugen-initial-plan.md        # This standalone plan
│   ├── ir-spec.md                     # Canonical MUGEN IR specification
│   ├── mugen-parity-matrix.md         # Live checklist of all ~100 controllers & ~150 triggers
│   ├── godot-runtime-guide.md         # Architecture of generated Godot scenes & adapters
│   └── multi-engine-roadmap.md        # UE 5.9 PaperZD & UE6 Verse backend contracts
├── crates/
│   ├── vibugen-formats/               # SFFv1/v2, PCX, ACT, AIR, SND, FNT, DEF, legacy encodings, case-insensitive VFS
│   ├── vibugen-cns/                   # Permissive CNS/STS/CMD lexer, Pratt expr parser, compatibility linter
│   ├── vibugen-ir/                    # Canonical engine-agnostic IR (CharacterIR, StageIR, ExprIR, CtrlOp)
│   ├── vibugen-assets/                # Indexed atlas packer, 256x1 LUT generator, WAV normalizer, FightFX pack
│   ├── vibugen-analyzer/              # Semantic move classifier, frame data, AI detector, .vibugen.json manifest
│   ├── vibugen-backend-godot/         # Godot 4.x emitter: GDScript AOT codegen, .tscn/.tres emitters, runtime bundler
│   ├── vibugen-cli/                   # `vibugen` CLI (compile, inspect, lint, analyze, verify, mcp)
│   └── vibugen-mcp/                   # Stdio MCP server exposing vibugen tools to AI agents
├── runtimes/
│   └── godot/
│       └── vibugen_runtime/           # Canonical pure-GDScript 2.0 runtime library (embedded into CLI binary & emitted to projects)
│           ├── core/                  # VibugenFighter, VibugenStateMachine, VibugenRuntimeState, VibugenExprHelpers
│           ├── controllers/           # Modular implementations of MUGEN controllers (HitDef, Helper, Explod, PalFX, etc.)
│           ├── collision/             # Analytical CLSN AABB solver + Godot Area2D bridge
│           ├── rendering/             # VibugenSpriteRenderer + palette_palfx.gdshader + AfterImage pool
│           ├── audio/                 # VibugenAudioPool (MUGEN channels, lowpriority, pan, freqmul pitch_scale)
│           ├── common/                # Compiled common1.cns + FightFX fallback sprites/sounds
│           └── adapters/              # Pluggable Genre Adapters:
│               ├── fighting_adapter.gd
│               ├── beatemup_adapter.gd
│               ├── platformer_adapter.gd
│               ├── victim_fallback_adapter.gd   # Handles TargetState/BindToTarget on non-MUGEN enemies!
│               └── enemy_ai_adapter.gd          # Wraps MUGEN char as a game enemy/boss
├── skills/
│   └── vibugen-integrate/             # Portable Agent Skill (`SKILL.md` + scripts/templates) for integrating compiled chars
├── examples/
│   ├── godot-fighting-arena/          # Example 1: Clean 1v1 fighting game + hitbox overlay + parity testbed
│   ├── godot-platformer-demo/         # Example 2: Brackeys / Official Godot 2D Platformer with MUGEN char as hero & boss
│   └── godot-beatemup-demo/           # Example 3: Quiver Downtown Beatdown / Fury-Fist 2.5D beat 'em up with MUGEN chars
└── tests/
    ├── synthetic-fixtures/            # Clean-room, MIT/CC0 synthetic MUGEN chars testing every controller & trigger
    └── oracle/                        # Differential test harness comparing IKEMEN GO traces vs headless Godot traces
```

---

## 6. Deep Dive: MUGEN Frontend & 100% Parity Strategy

Achieving *"every single MUGEN char function works"* requires solving both the documented specification and the messy reality of 25 years of community content.

### 6.1 Asset Formats & Critical Rendering Insight (Palettes & PalFX)
A naive compiler that bakes SFF sprites directly into flat RGBA PNGs **breaks two core MUGEN features**: runtime palette selection (`pal1`–`pal12`, `RemapPal`) and dynamic palette effects (`PalFX`, `BGPalFX`, `AllPalFX`, `AfterImage` color transforms).

**Solution — Dual-Path Sprite Pipeline:**
1. **Indexed Sprites (SFFv1 8-bit PCX & SFFv2 8-bit indexed):**
   - Store the sprite pixels as a lossless **8-bit grayscale index PNG** (pixel value `0..255` = palette index, `0` = transparent mask), packed into texture atlases with exact MUGEN axis pivot offsets preserved.
   - Store each `.act` / SFFv2 palette bank as a tiny **256×1 RGBA PNG LUT** texture.
   - Render with a tiny, standalone Godot `CanvasItem` shader (`palette_palfx.gdshader`) that performs:
     1. Palette lookup (`texture(palette_lut, vec2(idx, 0.5))`)
     2. MUGEN `PalFX` math (`color` saturation, `invertall`, `add`, `mul`, `sinadd` phase oscillation)
     3. MUGEN `Trans` blending (`Add`, `Add1`, `AddAlpha`, `Sub`).
2. **True-Color Sprites (SFFv2 24-bit/32-bit PNG):**
   - Store as standard RGBA PNG atlases; the same `palette_palfx.gdshader` bypasses LUT lookup (`use_palette = false`) and applies `PalFX` + `Trans` directly on RGBA!

### 6.2 Real-World CNS/AIR/DEF Edge Cases (Lessons Learned From Real Characters)
Testing real vintage MUGEN characters (such as 2001–2004 DOS/WinMUGEN characters like `Bola`, `Candy Vegetto`, and even Elecbyte's own `Kung Fu Man`) immediately exposes quirks that a naive parser will choke on:
1. **Legacy Text Encodings:** Many `.cns`/`.sts`/`.cmd`/`.def` files use **Windows-1252 / Latin-1** (Portuguese/Spanish/European accents in comments) or **Shift-JIS** (Japanese comments and file paths). `vibugen-formats` must decode UTF-8 with graceful fallback to Shift-JIS / CP1252 without crashing.
2. **Case-Insensitive Path Resolution:** DOS/Windows `.def` files routinely write `sprite = dados/bola.sff` while the folder on disk is `DADOS/bola.sff`. The frontend uses a case-insensitive Virtual Filesystem (VFS) over the character directory (and `.zip` archives directly!).
3. **Permissive Parsing (Warn-and-Match-MUGEN by Default):** Even official Elecbyte `kfm.cns` and beloved community characters contain:
   - Duplicate keys in a single controller block (e.g., `movetime = 32` followed by `movetime = 0` — MUGEN uses last-write-wins or first-write depending on version; match IKEMEN GO!).
   - Typo/unknown controller parameters (e.g., `lenght = 1`, `qsgivepower = 0`, `offset = 0` on `EnvShake`, `value = 0` on `DestroySelf`, `type = Sn`).
   - Duplicate sprite keys in `.sff` and duplicate action IDs in `.air`.
   - `vibugen` must emit structured warnings (not fatal errors) and preserve IKEMEN GO's exact fallback behavior, with a `--strict` flag for character authors who want to lint and clean up characters.
4. **Tricky CNS Expression Semantics:**
   - **Inline assignment inside triggers:** e.g. `triggerall = (var(30) := (command = "QCF_b" || var(2) = 1221)) + 1`. Because GDScript does *not* allow assignment expressions inside `if (...)`, `vibugen-ir` lowers inline `:=` into explicit helper calls (`_set_var(30, ...)` returning the assigned value) or pre-statement bindings, preserving exact left-to-right short-circuit evaluation order!
   - **Chained Redirects:** `parent,`, `root,`, `helper(id),`, `target(id),`, `enemy(n),`, `enemynear(n),`, `partner,`, `playerID(id),` — including nested redirects and safe null-handling when the target doesn't exist (in MUGEN, invalid redirects evaluate to `0` and log a warning rather than crashing — critical when 1v1 matches evaluate `enemy(1), life = 0`!).
   - **`ifelse(c, a, b)` vs `cond(c, a, b)`:** In MUGEN, `ifelse` evaluates **both** branches eagerly (so side-effect `:=` in both branches execute!), whereas MUGEN 1.1's `cond` short-circuits lazily. Our IR distinguishes `Expr::IfElseEager` from `Expr::CondLazy`!
   - **Range Operators:** `x = [a, b]`, `x = (a, b]`, `x != [a, b]` — lowered cleanly to inclusive/exclusive range checks.
   - **Floating-Point Precision:** Recursive calculations like `0.2 + 0.2 + 0.2 + 0.2 + 0.2 == 1.0` can behave differently between 32-bit float (MUGEN) and 64-bit float (GDScript `float`). `vibugen` provides float32-compatible comparison helpers (`approx_eq` / `f32`) when strict MUGEN parity mode is enabled.
5. **Common FightFX Assets (`F` Prefix):**
   - Characters frequently reference shared engine assets via the `F` prefix: e.g., `PlaySnd value = F5, 4`, `Explod anim = F3`, `HitDef sparkno = 0..3` (or `S...` vs non-`S` FightFX sparks).
   - For truly **standalone** compilation, `vibugen` must detect all `F`-prefixed sound/spark references during static analysis and bundle clean-room (CC0/MIT) FightFX fallback assets (or let the user point `--fightfx <path>` to custom sparks/sounds).
6. **Legacy AI Hacks (`var(59)` / `var(55)` Impossible Commands vs `AILevel`):**
   - Pre-1.0 characters detect CPU control via impossible `.cmd` sequences (e.g., pressing the same button twice in 1 tick) and latch an internal AI variable (`var(55)` or `var(59)`). MUGEN 1.0+ uses `AILevel`. `vibugen-analyzer` heuristically detects legacy AI activation patterns so the Godot `EnemyAIAdapter` can cleanly toggle or override built-in AI!

### 6.3 Differential Oracle Verification (The Secret to 100% Fidelity)
Hand-testing 100+ controllers and 150+ triggers is error-prone. Instead, `vibugen` builds an **automated differential oracle harness** (`tests/oracle/`):
1. Maintain a corpus of synthetic test characters (one per controller/trigger family) + real benchmark characters (`kfm`, `kfm720`, `bola-v1.1`, `vegettob2`, `apelao`, plus external local community chars like Warusaki3's `cvsguile`/`cvsgouki` and Buckus's `Axel`).
2. Feed identical deterministic frame-by-frame input scripts (`inputs.json`) into:
   - **Reference Oracle:** `Ikemen_GO` (with a tiny Lua state-dumper module logging `(frame, pos_x, pos_y, vel_x, vel_y, stateno, anim, animelem, life, power, ctrl, facing, numhelper, numexplod)` every tick).
   - **System Under Test:** Compiled Godot character running in `godot --headless` inside the Fighting Arena test runner.
3. Diff the two frame-by-frame traces automatically in CI! Any divergence flags the exact tick, state, and controller where behavior differed.

---

## 7. Godot 4.x Target Design (Answering Key Architectural Questions)

This section directly resolves the core Godot design questions, presenting the recommended choice alongside alternatives and tradeoffs so future agents can review and lock decisions.

### 7.1 State Machine Paradigm: Faithful MUGEN Core + Idiomatic Godot Facade (Dual-Layer)

**Question:** *Should Godot emulate MUGEN's state machine mentality or convert into something Godot developers are more familiar with?*

**Analysis:**
- Trying to refactor arbitrary MUGEN `.cns` logic into idiomatic Godot `AnimationTree` + hand-crafted state nodes **cannot achieve 100% MUGEN function support**. Complex characters routinely use `Statedef -2/-3` global frame hooks, `ignorehitpause`, `persistent` counters, dynamic `ChangeState value = 1000 + var(30)*10`, recursive self-spawning Helpers, and `TargetState` / `ChangeAnim2` hijacking an opponent's state machine.
- Conversely, exposing raw MUGEN internals (`var(20)`, `Statedef 3020`, `Clsn1` arrays) directly to a Godot game developer makes integration miserable in non-fighting games.

**Recommendation — Dual-Layer Architecture:**
1. **Inner Layer (Deterministic 60Hz MUGEN Execution Core):**
   - Runs on a fixed 60Hz accumulator inside `_physics_process(delta)` (independent of monitor refresh rate or Godot's project physics TPS!).
   - Executes `Statedef -3` → `Statedef -2` → `Statedef -1` (CMD) → Active `Statedef N` → Physics/Velocity → Animation/CLSN advance → HitDef/Collision resolution → Helper/Explod/Projectile updates in **exact MUGEN tick order**.
2. **Outer Layer (Idiomatic Godot Facade & Pluggable Genre Adapter):**
   - Exposes standard Godot `@export` inspector settings (`profile`, `palette_index`, `scale_multiplier`, `ai_enabled`, `max_health`, `collision_layer`, `collision_mask`).
   - Emits standard Godot signals:
     - `hit_landed(target: Node, hit_info: VibugenHitInfo)`
     - `damage_taken(amount: int, attacker: Node, hit_info: VibugenHitInfo)`
     - `state_changed(old_state: int, new_state: int, semantic_tag: StringName)`
     - `projectile_spawned(projectile: Node2D)`
     - `ko_triggered()`
   - Exposes high-level semantic APIs for external scripts and AI agents:
     - `execute_move(move_name: StringName)` (e.g., `char.execute_move(&"kamehameha")` or `char.execute_move(&"light_punch")`)
     - `set_movement_intent(direction: Vector2, jump: bool)`
     - `set_target(target_node: Node2D)`
     - `apply_external_damage(amount: int, knockback: Vector2, hitstun_ticks: int)`

### 7.2 Data-Driven Resources vs. Per-Character `.gd` Scripts: **Recommended Hybrid**

**Question:** *Should we go full data-driven (Resources + generic VM) or generate per-character `.gd` scripts?*

| Approach | Pros | Cons |
|---|---|---|
| **Option A: Pure Data-Driven (Bytecode/AST `.tres` + GDScript VM)** | Tiny per-char code footprint; runtime-loadable data; zero generated code to maintain. | GDScript interpreter loop evaluating hundreds of trigger AST nodes × 20 helpers at 60Hz is slow; opaque to humans & AI agents trying to tweak a single move; poor debugger stack traces in Godot. |
| **Option B: Pure AOT Codegen (Everything in `.gd`)** | Fast execution; readable code. | Embedding thousands of sprite frames, CLSN boxes, and sound tables as GDScript arrays bloats scripts, slows Godot script parsing, and breaks Inspector editing. |
| **Option C: Hybrid — Data-Driven Assets (`.tres`) + AOT-Compiled Modular `.gd` State Scripts (RECOMMENDED)** | **Fast** (native GDScript evaluation, no VM overhead). **Inspectable & Editable** (assets tweakable in Godot Inspector; state logic readable/modifiable by humans & AI agents with comments mapping back to original `.sts` lines!). **Debugger-friendly** (set Godot breakpoints inside `state_3020()`!). **Multi-engine aligned** (exact same IR → codegen pattern works for UE5 C++ and UE6 Verse!). | Slightly larger `.gd` file count per character (mitigated by splitting scripts cleanly by original `.sts` file and compiling `common1.cns` once in shared runtime!). |

**Concrete Split Under Option C:**
- **Godot Resources (`.tres` / `.png` / `.wav`):**
  - `constants.tres` (`VibugenConstants` — `[Data]`, `[Size]`, `[Velocity]`, `[Movement]` editable in Inspector)
  - `animations.tres` (`VibugenAnimSet` — all AIR actions, frames, durations, offsets, flips, blend modes, `Loopstart`, `Clsn1`/`Clsn2` rects)
  - `commands.tres` (`VibugenCommandSet` — parsed `.cmd` motions, charge times, buffer times)
  - `sounds.tres` (`VibugenSoundBank` — `(group, index) -> AudioStream` map)
  - `assets/atlas_*.png` + `assets/palettes/*.png` (8-bit indexed atlases + 256×1 palette LUTs)
- **AOT-Compiled Modular `.gd` Scripts (under `<char>/states/`):**
  - `states/cmd.gd` (`Statedef -1` command transitions)
  - `states/negative.gd` (`Statedef -2` and `-3`)
  - `states/normals.gd`, `states/specials.gd`, `states/hypers.gd`, `states/overrides.gd`, etc. (preserving the author's original `.sts` file grouping so scripts stay clean and modular!)
  - Each generated state function includes source-origin comments (e.g., `# Source: prog/hiper.sts:252 [Statedef 3020] — DEMI`) so humans and AI agents can immediately locate and customize moves!

### 7.3 Godot Scene Hierarchy & Output Directory Layout

```text
res://
├── vibugen_runtime/                  # Shared pure-GDScript runtime (emitted once, idempotent, zero plugin needed!)
│   ├── version.txt                   # Runtime schema version for safe upgrades
│   ├── core/...
│   ├── controllers/...
│   ├── collision/...
│   ├── rendering/palette_palfx.gdshader
│   ├── audio/...
│   ├── common/common1_states.gd      # Shared compiled common1.cns + FightFX fallbacks
│   └── adapters/...
└── chars/
    └── bola/                         # One self-contained folder per compiled character
        ├── bola.tscn                 # Ready-to-instantiate Godot scene!
        ├── bola.gd                   # Idiomatic Godot Facade (extends VibugenCharacter)
        ├── bola.vibugen.json         # Machine-readable semantic manifest (moves, frame data, AI hooks)
        ├── AGENTS.md                 # Concise integration guide tailored to this character
        ├── data/
        │   ├── constants.tres
        │   ├── animations.tres
        │   ├── commands.tres
        │   └── sounds.tres
        ├── states/
        │   ├── state_registry.gd     # Maps statedef IDs -> compiled state callables
        │   ├── cmd.gd
        │   ├── negative.gd
        │   ├── normal.gd
        │   ├── especial.gd
        │   ├── hiper.gd
        │   ├── intro.gd
        │   └── win.gd
        └── assets/
            ├── sprites/atlas_0.png ...
            ├── palettes/pal_01_bola1.png ... pal_12_rad.png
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
├── ClsnBridge (Node2D)                          # Optional Area2D Hitbox/Hurtbox bridge for non-MUGEN Godot games
│   ├── HitboxArea (Area2D)                      # Synced to active Clsn1 rects
│   └── HurtboxArea (Area2D)                     # Synced to active Clsn2 rects
├── AudioPool (Node)                             # Multi-channel AudioStreamPlayer pool (supports MUGEN channel IDs, lowpriority, freqmul -> pitch_scale)
├── HelperContainer (Node2D)                     # Spawned MUGEN Helpers (each shares the same compiled state_registry!)
├── ExplodContainer (Node2D)                     # Spawned MUGEN Explods (local or world-space via TopLevel)
└── GenreAdapter (Node)                          # Swappable adapter: FightingAdapter | BeatEmUpAdapter | PlatformerAdapter
```

### 7.4 Standalone vs. Multi-Character Shared Runtime (Solving the Autoload Question)

**Question:** *What should be shared across multiple compiled chars in the same Godot project? Should we use a Godot Autoload?*

**Analysis:**
- Duplicating the ~3,000–5,000-line MUGEN runtime into every single character folder causes massive bloat and `class_name` collisions when a project imports 10 characters.
- Conversely, *requiring* a user to manually configure a Godot Autoload in `Project Settings -> Globals` before they can even drag `bola.tscn` into a scene violates the "zero-friction drop-in" goal.

**Recommendation — Auto-Bootstrapping Shared Runtime (Zero Mandatory Autoload):**
1. **Default Mode (`--runtime-mode shared`):**
   - `vibugen compile` writes the shared runtime to `res://vibugen_runtime/` (idempotently checked via `version.txt`) and writes the character to `res://chars/<name>/`.
   - **Zero Plugin / Zero Manual Autoload Setup Required:** Every `VibugenCharacter` automatically locates or lazily creates a lightweight scene-tree coordinator (`VibugenWorld`) via `get_tree().root.get_node_or_null("__VibugenWorld")` (or binds to an explicit `VibugenWorld` node if the user placed one in their level!).
   - `VibugenWorld` coordinates multi-character features (`SuperPause`, `Pause`, `BGPalFX`, `AllPalFX`, `EnvShake`, `EnvColor`, active fighter registry for `enemynear`/`p2dist`/`NumHelper`/`PlayerID`, global `GameTime`, and analytical CLSN collision resolution).
   - If the user *wants* `VibugenWorld` as a visible Autoload in Project Settings (e.g., to configure global rules in the editor), `vibugen init-godot` can register it optionally — but characters work even if you never touch `project.godot`!
2. **Self-Contained Mode (`--runtime-mode bundled`):**
   - For dropping a single character into a project without creating `res://vibugen_runtime/`, bundles the runtime inside `<char>/_runtime/` using relative `preload()` (no global `class_name` pollution).

### 7.5 Multi-Genre Output Design: Shared vs. Genre-Specific Code

**Question:** *For Fighting, Beat 'em Up, and 2D Platformer outputs — how much Godot code is shared vs. unique?*

Approximately **80–85% of the character code and 100% of its baked assets are identical across all three genres**. Genre differences are strictly encapsulated inside a swappable `VibugenGenreAdapter` (~15–20%):

| Concern | Fighting Game Profile (`fighting`) | 2.5D Beat 'em Up Profile (`beatemup`) | 2D Platformer Profile (`platformer`) |
|---|---|---|---|
| **Coordinate & Physics Model** | Flat 2D stage (`floor_y = 0`), stage left/right walls, pushbox separation, corner pushback, auto-facing opponent. | **2.5D X/Z ground plane + Y jump altitude** (inspired by OpenBOR & IKEMEN `kfm_zaxis`). `z_index` Y-sorting; walkable lane min/max Z bounds; manual facing (no auto-turn). | **Godot `CharacterBody2D` (`move_and_slide()`)** against `TileMapLayer` / `StaticBody2D` geometry, slopes, and one-way platforms. Manual left/right facing. |
| **How MUGEN `Pos Y` Works** | Exact MUGEN world Y (`0` = ground, `< 0` = air). | Altitude above entity's Z-lane ground (`0` = grounded on lane, `< 0` = airborne). | **Critical Remapping:** MUGEN `Pos Y` evaluates to **relative altitude above current floor** (`0` when `is_on_floor()`, negative while airborne!). This keeps MUGEN aerial triggers (`Pos Y < -30`, landing at `Pos Y >= 0`, `EarthQuake`) working seamlessly on elevated platforms at any world Y! |
| **Collision & Hit Detection** | Analytical 60Hz `Clsn1`/`Clsn2` AABB checks inside `VibugenWorld` for frame-exact fighting determinism & HitDef priority/clash rules. | Analytical CLSN checks gated by **Z-depth tolerance** (`abs(attacker.z - defender.z) <= z_hit_band`) + optional `Area2D` bridge for non-MUGEN enemies/props. | **Godot `Area2D` Hitbox/Hurtbox Bridge** synced to active `Clsn1`/`Clsn2` boxes (emitting standard Godot damage signals/method calls to any enemy or player node) + full MUGEN-to-MUGEN combat if two vibugen chars fight! |
| **Target Resolution (`enemynear`, `p2dist`)** | Opponent fighter(s) in match. | Nearest hostile entity within lane/aggro radius (auto-updated as enemies die/spawn). | Nearest hostile node in configured Godot group (e.g., `"enemies"` or `"player"`). If none in range, safe virtual far-distance fallback so triggers don't misfire. |
| **Input Mapping** | Full 6-button MUGEN `.cmd` buffer (motion inputs relative to opponent facing). | Directional 8-way walk/run + simplified 2–3 button combo chains + optional 1-button special shortcuts mapped from Semantic Manifest. | Standard platformer controls (Left/Right/Jump + Attack/Special bindings), optional variable jump height & coyote time, **OR driven by `EnemyAIAdapter`** (patrol/chase/attack) when used as an enemy/boss! |
| **`TargetState` / Custom Throws on Non-MUGEN Victims** | Full native MUGEN custom-state execution (`p2stateno`, `ChangeAnim2`, `TargetBind`). | **`NonMugenVictimFallback`:** If target is a plain Godot enemy (not a `VibugenCharacter`), intercepts `TargetBind` (moves enemy to bind offset), `TargetLifeAdd`/`LifeSet` (deals damage via Godot interface), `TargetVelSet` (applies knockback), and releases enemy cleanly when throw ends! | Same `NonMugenVictimFallback` so MUGEN throws, grabs, and custom-state hypers (like Bola's `Demi`) work cleanly against ordinary Godot platformer enemies/players without crashing or softlocking! |

> **Important Architectural Win:** Because the genre behavior lives in a swappable `GenreAdapter` component, a single compiled character can even switch profiles or have its adapter swapped without recompiling all its sprites and states!

---

## 8. Making `vibugen` AI-Agent Friendly

To make prompts like *"use vibugen to take character ABC and put it as one of the enemies in my game XYZ"* work reliably across coding agents (Antigravity, Claude Code, Codex, Cursor, Gemini CLI), we combine **five complementary layers** rather than relying on docs alone:

### 8.1 Pillar 1 — Deterministic, JSON-First CLI (`vibugen`)
Every command supports `--json` machine-readable output and clear exit codes:
- `vibugen inspect <char.def> --json` — Prints metadata, MUGEN version, palettes, sprite/sound counts, compatibility warnings, FightFX dependencies, and detected AI mechanism.
- `vibugen analyze <char.def> --json` — Performs static analysis of `.cmd`/`.cns`/`.air` and outputs the full Semantic Character Manifest.
- `vibugen compile <char.def> --target godot4 --profile platformer --role enemy --out <godot_proj>/chars/<name> --json` — Compiles the character and emits exact paths, signals, and integration instructions.
- `vibugen verify <godot_proj> --char <name> --godot-bin <path> --json` — Runs a headless Godot smoke test verifying zero script compile errors, clean instantiation, animation playback, move execution, and hitbox/signal firing.

### 8.2 Pillar 2 — Auto-Generated Semantic Character Manifest (`<char>.vibugen.json`)
A raw MUGEN character can have 5,000+ lines of `.cns` with cryptic state numbers (`1000`, `1210`, `3020`). An AI agent integrating that character as an enemy shouldn't have to reverse-engineer state IDs from scratch.

`vibugen-analyzer` automatically emits `<char>.vibugen.json`:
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
      { "state": 200, "name": "Stand Light Punch", "startup": 4, "active": 3, "recovery": 8, "damage": 23, "range_px": 55 }
    ],
    "specials": [
      { "state": 1600, "name": "EarthQuake", "cmd": "down+b", "air_ok": true, "range_px": 180, "tags": ["aoe", "knockdown"] }
    ],
    "hypers": [
      { "state": 3020, "name": "Demi", "cmd": "down+a+b", "power_cost": 2000, "spawns_helper": true, "uses_target_state": true }
    ]
  },
  "godot_interface": {
    "scene_path": "res://chars/bola/bola.tscn",
    "signals": ["hit_landed", "damage_taken", "state_changed", "ko_triggered"],
    "suggested_enemy_attack_states": [200, 210, 1000, 1600]
  }
}
```

### 8.3 Pillar 3 — Portable Agent Skill (`skills/vibugen-integrate/SKILL.md`) + Generated `AGENTS.md`
- **Skill (`SKILL.md`):** Ships in the `vibugen` repo (and installable into any agent's skill directory). Gives agents an exact step-by-step playbook:
  1. Inspect the user's existing Godot project (detect player/enemy base classes, health/damage conventions, collision layers, physics scale, tile size).
  2. Run `vibugen inspect` & `vibugen analyze` on the MUGEN character.
  3. Choose the matching `--profile` (`fighting`, `beatemup`, `platformer`) and `--role` (`player`, `enemy`, `boss`).
  4. Compile into the project, generate a thin game-specific glue script connecting `hit_landed` / `damage_taken` / `ko_triggered` to the game's native health/score/camera system, and tune `scale_multiplier` to match the game's sprite proportions.
  5. Run `vibugen verify` (`godot --headless`) to confirm zero parse/runtime errors.
- **Per-Character `AGENTS.md`:** Generated right alongside `<char>.tscn` so any agent opening the Godot project later immediately knows how to control or customize that character.

### 8.4 Pillar 4 — Optional Stdio MCP Server (`vibugen mcp`)
A lightweight thin wrapper over the exact same Rust crates exposing MCP tools (`inspect_mugen_char`, `analyze_moveset`, `compile_mugen_char`, `list_fightfx_deps`, `verify_godot_char`) for MCP-native IDE/agent workflows. Keeping CLI primary and MCP as a thin facade ensures compatibility with both terminal-first and MCP-first agents.

### 8.5 Pillar 5 — Headless Godot Verification Harness
Agents make mistakes when wiring collision layers or signal signatures blindly. `vibugen verify` invokes `godot --headless` with a generated verification script that instantiates the character inside the target project, steps 180 ticks, triggers sample moves from the manifest, checks for Godot script errors/warnings, and prints a structured JSON pass/fail report.

---

## 9. Example Consumer Godot Games (Validation & Showcase Suite)

Building and maintaining three concrete Godot 4.x consumer games validates every profile and provides copy-pasteable integration patterns for both humans and AI agents:

| # | Example Game | Recommended Base / Approach | License | What It Proves |
|---|---|---|---|---|
| **1** | **Fighting Arena (`examples/godot-fighting-arena`)** | **Build custom minimal Godot 4.x fighting arena** (2-player local + AI-vs-AI + Training Mode with live CLSN1/CLSN2 hitbox visualizer, round manager, lifebars, powerbars, camera zoom/bounds, SuperPause darkening). Study [panthavma/castagne](https://github.com/panthavma/castagne) for Godot fighting-game UX patterns, but keep the example zero-dependency. | MIT (ours) | 100% MUGEN fighting parity; hosts the automated differential oracle runner against IKEMEN GO; validates complex chars (`kfm`, `kfm720`, `bola`, `vegetto`, `cvsguile`, `cvsgouki`). |
| **2** | **2D Platformer (`examples/godot-platformer-demo`)** | **Adapt [Brackeys/first-game-in-godot](https://github.com/Brackeys/first-game-in-godot)** (the most recognizable Godot 4 beginner platformer tutorial in the world — **The Unlicense / Public Domain** + CC0 pixel art!) OR **Godot's official [`godot-demo-projects/2d/platformer`](https://github.com/godotengine/godot-demo-projects)** (**MIT**). | Unlicense / CC0 or MIT | Proves both **playable MUGEN hero** (running/jumping/fighting on tilemaps, slopes, moving platforms with remapped `Pos Y`) AND **MUGEN char as a platformer enemy/boss** (using `EnemyAIAdapter` + `NonMugenVictimFallback`). |
| **3** | **2.5D Beat 'em Up (`examples/godot-beatemup-demo`)** | **Reuse an open-source Godot 4 beat 'em up template** — no need to build from scratch! Top candidates: **[quiver-dev/template-beat-em-up](https://github.com/quiver-dev/template-beat-em-up)** ("Downtown Beatdown", 134 stars, **MIT**, Streets of Rage-style with lanes, combos, enemy waves, debug overlays) or **[KFCheems/Fury-Fist](https://github.com/KFCheems/Fury-Fist)** (**MIT**, Godot 4.6, pseudo-3D lane movement, grapples/throws, 2v2/4-player scuffle). | MIT | Proves 2.5D X/Z lane movement, Z-depth hit bands, Y-sorting, multi-enemy wave combat, and dropping iconic brawler MUGEN chars (like Streets of Rage's Axel or Kung Fu Man) directly into a Streets of Rage-style Godot game! |

---

## 10. Longer-Term Roadmap: Scenarios/Stages, UE 5.9 PaperZD, and UE6 Verse

### 10.1 MUGEN Scenarios / Stages (Post-Milestone 4)
- **Shared Frontend & IR (`StageIR`):** Parse stage `.def` (`[Info]`, `[Camera]`, `[PlayerInfo]`, `[Bound]`, `[StageInfo]`, `[Shadow]`, `[Reflection]`, `[Music]`, `[BGdef]`, `[BG ...]`, `[BGCtrlDef]`, `[BGCtrl]`), supporting static sprites, animated backgrounds, `delta` parallax factors, `velocity`, `tile`/`tilespacing`, `sinx`/`siny` oscillation, floor **parallax** (`type = parallax`, `xscale` / `width` perspective skew — e.g., classic SF2 floors!), stage zoom (`zoffset`, `zoomin`/`zoomout`), and BGM tracks.
- **Godot 4.x Stage Backend:** Emits a standalone `<stage>.tscn` using `Node2D` + `Parallax2D` (or custom camera-driven parallax script + perspective-floor `CanvasItem` shader for true SF2-style trapezoidal `type = parallax` floors!), `AudioStreamPlayer` BGM, camera bounds metadata, and optional collision floor/wall generators so MUGEN stages can even serve as backgrounds or arenas for Beat 'em Up / Platformer levels!

### 10.2 Unreal Engine 5.9 Backend (C++ + Blueprints + PaperZD)
> *Ecosystem note (late 2026):* UE 5.9 Preview introduces native AI-assisted editor workflows (**Unreal MCP**, Unreal Assistant) alongside Unreal's established Editor Python API; **PaperZD** remains the standard 2D animation & AnimBP plugin for UE5.
- **Why our IR scales cleanly:**
  - `CharacterIR` → **Generated C++ (`UVibugenCharacterComponent` / `AVibugenCharacter` subclasses)** implementing the compiled state functions at native C++ speed, zero Blueprint spaghetti!
  - `BakedAssetBundle` → Exports sprites, palette LUTs, and `.wav` files + generates an **Unreal Editor Python / Unreal MCP import manifest** that creates `UPaperSprite`, `UPaperFlipbook`, `UPaperZDAnimSequence`, `UMaterialInstanceConstant` (palette + `PalFX` shader), and `USoundWave` assets automatically inside Unreal Editor (never reverse-engineering proprietary binary `.uasset` files!).
  - **PaperZD Integration:** Maps MUGEN Actions to PaperZD Animation Sequences + notifies (synced to frame ticks for sound/VFX/CLSN notifies), exposing Blueprint-callable events (`OnHitLanded`, `OnDamageTaken`, `ExecuteMove`) and Blueprint-swappable Genre Adapters (`Fighting`, `BeatEmUp` 2.5D Paper2D, `Platformer` `UCharacterMovementComponent`).

### 10.3 Unreal Engine 6 Backend (Scene Graph + Verse)
> *Ecosystem note (late 2026):* Epic's UE6 roadmap (Early Access targeted late 2027) unifies UE and UEFN around **Scene Graph** and **Verse**, moving away from legacy Actors and traditional Blueprints.
- **Architectural Preparation Today:**
  - Keep `vibugen-ir` strictly **component/entity-oriented** (no assumptions of single-inheritance OOP Actor hierarchies or Godot-specific Node trees).
  - Model MUGEN expressions cleanly without relying on untyped dynamic reflection so a future `VerseEmitter` can emit strongly-typed **Verse** modules (mapping MUGEN trigger chains cleanly onto Verse's failable expressions / `if` failure contexts, and character/helper lifecycles onto Scene Graph entities & components).

---

## 11. Phased Implementation Milestones & Acceptance Criteria

### Milestone 0 — Repository Bootstrap, Oracle Setup & Synthetic Test Corpus
- Initialize Rust Cargo workspace (`vibugen-formats`, `vibugen-cns`, `vibugen-ir`, `vibugen-assets`, `vibugen-analyzer`, `vibugen-backend-godot`, `vibugen-cli`).
- Set up local IKEMEN GO v1.0.0 oracle harness (`tests/oracle/`) with a Lua frame-state dumper.
- Create 5 clean-room synthetic MUGEN test fixtures covering basic movement, HitDef, Projectile, Helper, and PalFX.
- **Exit Gate:** `cargo test` green; IKEMEN GO oracle produces deterministic JSON frame traces for `kfm` and synthetic fixtures.

### Milestone 1 — Vertical Slice: `kfm` Compiled & Playable in Godot 4.x (Fighting Profile)
- Implement SFFv1 + SFFv2 decoders, `.act` palettes, AIR + CLSN parser, SND WAV extractor, DEF/CMD/CNS parser (core subset).
- Implement `CharacterIR`, indexed atlas + 256×1 palette LUT baker, and `palette_palfx.gdshader`.
- Implement Godot 4.x backend emitting `kfm.tscn`, `.tres` resources, modular AOT `.gd` state scripts, and `res://vibugen_runtime/` (with `FightingAdapter`).
- Build minimal `examples/godot-fighting-arena` (2-player + hitbox overlay).
- **Exit Gate:** Elecbyte's `kfm` compiles with a single CLI command and plays a full 1v1 match (`kfm` vs `kfm`) in Godot 4.x with working movement, normals, specials (Kung Fu Palm/Upper/Knee), supers, hitsparks, blocking, knockdowns, and round win/loss.

### Milestone 2 — 100% MUGEN Character Function Coverage & Oracle Parity
- Complete all ~100+ MUGEN state controllers and ~150+ triggers (including chained redirects, inline `:=`, `ifelse`/`cond`, `TargetState`/`ChangeAnim2`/`TargetBind`, recursive `Helper`s, `Explod`/`ModifyExplod`, `AfterImage`, `PalFX`/`BGPalFX`/`AllPalFX`, `SuperPause`/`Pause`, `EnvShake`, `PlaySnd` `freqmul`, `ReversalDef`, `HitOverride`, `AngleDraw`/`Trans`, SFFv2 32-bit PNG/alpha, `localcoord`, `F`-prefix FightFX fallbacks, permissive legacy compatibility).
- Run differential oracle suite across synthetic tests + real complex benchmark characters (`kfm`, `kfm720`, `bola-v1.1`, `vegettob2`, `apelao`, and external community chars like `cvsguile`, `cvsgouki`, `Axel`).
- **Exit Gate:** ≥99% controller/trigger coverage matrix passing; real-world stress-test characters (including Bola's recursive `Demi` helpers, `xPAUSE` time freeze, musical `freqmul` winpose, and Candy Vegetto's trigonometric flight) run accurately in Godot without crashes or softlocks.

### Milestone 3 — Multi-Genre Profiles (Platformer & Beat 'em Up) + Example Games
- Implement `PlatformerAdapter` (`CharacterBody2D` physics, `Pos Y` floor-altitude remapping, `Area2D` hitbox/hurtbox bridge, `NonMugenVictimFallback`, `EnemyAIAdapter`).
- Implement `BeatEmUpAdapter` (2.5D X/Z ground plane + Y jump altitude, Z-hit tolerance band, Y-sorting, multi-enemy targeting, simplified brawler controls).
- Integrate into `examples/godot-platformer-demo` (Brackeys / Official Godot Platformer with MUGEN char as both playable hero and boss enemy) and `examples/godot-beatemup-demo` (Quiver Downtown Beatdown / Fury-Fist with MUGEN chars in 2.5D lanes).
- **Exit Gate:** One CLI switch (`--profile fighting|beatemup|platformer`) makes the same MUGEN character immediately playable across all three example Godot games.

### Milestone 4 — AI-Agent Integration Stack & Developer Polish
- Finalize `vibugen-analyzer` semantic move classifier + `<char>.vibugen.json` schema + per-char `AGENTS.md`.
- Ship `skills/vibugen-integrate/SKILL.md`, `vibugen mcp` stdio server, and `vibugen verify` headless Godot smoke tester.
- End-to-end benchmark: give a fresh AI coding agent a brand-new Godot game and a MUGEN character zip, prompt *"use vibugen to add this character as an enemy"*, and verify autonomous completion.
- **Exit Gate:** Autonomous agent completes end-to-end integration + passes `vibugen verify` cleanly with zero manual edits.

### Milestone 5 — MUGEN Scenarios / Stages (Godot 4.x)
- Implement `StageIR` (`BGdef`, `BG`, `BGCtrl`, perspective `parallax` shader, animated tiles, camera bounds/zoom, BGM).
- Test against classic SF2/SFA3 stages (including multi-layer vertical scrolling and perspective floor parallax).

### Milestone 6 — Second Engine Backend: Unreal Engine 5.9 (PaperZD) & UE6 Verse Prep
- Implement `crates/vibugen-backend-ue5-paperzd/` proving zero IR refactors are needed for a second engine.
- Follow up with `crates/vibugen-backend-ue6-verse/` once UE6 Early Access lands.

---

## 12. Blind Spots, Risks & Technical Pitfalls to Watch Out For

Future agents and maintainers should explicitly account for these non-obvious pitfalls:

1. **Fixed 60Hz Sub-Stepping vs. High-Refresh Monitors:** MUGEN physics, animation frame counts, `Time`, `AnimTime`, `SuperPause`, and hitstun are hardcoded to **60 ticks/sec**. If a Godot project runs physics at 120Hz or 30Hz, compiled characters will run at 2× or 0.5× speed unless `VibugenCharacter` drives its inner state machine via a deterministic 60Hz fixed-step accumulator (interpolating visual position smoothly if needed).
2. **`F`-Prefix FightFX Dependency in Standalone Characters:** Many characters trigger `PlaySnd value = F5,4` or `Explod anim = F3` (expecting the MUGEN engine's shared `fight.snd` / `fightfx.sff` / `fightfx.air`). Without a bundled CC0/MIT FightFX fallback pack in `vibugen_runtime/common/`, standalone characters will silently lose hit sparks, guard sparks, and common sound effects.
3. **`TargetState` & `ChangeAnim2` Against Non-MUGEN Enemies:** In fighting mode, throws/hypers put P2 into a custom state owned by P1 (`p2stateno`). In a platformer or beat 'em up, the victim is likely a standard Godot `CharacterBody2D` enemy (e.g., a slime or thug) with no MUGEN state machine. **`NonMugenVictimFallback`** is mandatory — otherwise throws/command grabs either do nothing or crash trying to set `target.stateno`.
4. **Palette & `PalFX` Accuracy Without Runtime SFF Loading:** Baking RGBA sprites kills palette swaps and `PalFX`/`AfterImage`. Using 8-bit index PNG atlases + 256×1 palette LUT textures + `palette_palfx.gdshader` solves this completely in ~40 lines of GLSL with virtually zero GPU cost.
5. **`Pos Y` Coordinate Trap in Platformers:** MUGEN states assume `Pos Y == 0` means grounded and `Pos Y < 0` means airborne. On a Godot platformer ledge at `global_position.y = -350`, raw Y breaks every jump, landing, and aerial special trigger. Always virtualize MUGEN `Pos Y` in `PlatformerAdapter` as signed altitude relative to the floor plane (with `0.0` whenever `is_on_floor()`).
6. **Permissive Legacy Parsing & Encoding Diversity:** Never assume UTF-8 or valid strict CNS syntax. Real characters mix CP1252, Shift-JIS, uppercase/lowercase Windows paths, duplicate keys, typos (`lenght`, `type = Sn`), and unguarded `enemy(1)` triggers. Match IKEMEN GO's permissive recovery and emit lint warnings.
7. **Legacy `var(59)` / `var(55)` AI vs. External Enemy AI:** When dropping an old MUGEN character into a game as an enemy, its built-in `.cmd` AI might fight the game's enemy AI or refuse to activate because MUGEN 1.0's `AILevel` isn't checked. `EnemyAIAdapter` should offer two modes: (a) **External AI Mode** (suppress character's internal CMD/AI triggers and invoke semantic moves directly from a clean Godot behavior/patrol script), and (b) **Native MUGEN AI Mode** (drive `AILevel` and/or auto-detected legacy AI variable).
8. **Audio `freqmul` Pitch Scaling & Channel Interrupts:** MUGEN `PlaySnd` supports `channel`, `lowpriority`, `freqmul`, `loop`, and `pan`. Godot's `AudioStreamPlayer.pitch_scale` maps cleanly to `freqmul` — fixing even the classic MUGEN 1.0/1.1 SDL_mixer `freqmul` bug!
9. **Copyright & Legal Hygiene for `vibugen`:** Never commit ripped Capcom/SNK/DBZ/Nintendo community characters into the `vibugen` git repository. Keep the repo's CI suite 100% clean-room (synthetic MIT/CC0 characters + explicitly permitted original characters), and load community regression characters from a local out-of-repo directory (`VIBUGEN_TEST_CORPUS=<a folder outside the repo>`).
10. **Godot Coordinate & Scale Normalization:** MUGEN uses pixel coordinates relative to `localcoord` (typically `320×240`, `640×480`, or `1280×720`) with Y-down in screen space and negative Y = upward velocity/position — which **matches Godot's Y-down 2D axis!** (Huge win — only `localcoord` scaling and `xscale`/`yscale` normalization are needed; unlike Unreal where Z is up!).

---

## 13. Open Architectural Decisions for Review

Before beginning Milestone 1 implementation, reviewing agents and the project owner should explicitly confirm or override these five decisions:

| # | Decision | Default Recommendation in This Plan | Viable Alternative(s) |
|---|---|---|---|
| **D1** | **Compiler Core Language** | **Rust** (single static binary, algebraic IR enums, MIT Rust MUGEN crate synergy) | **Go** (closest to `Ikemen-GO` codebase for porting state-controller logic directly) |
| **D2** | **State Logic Execution in Godot** | **Hybrid:** `.tres` asset resources + modular AOT-compiled readable `.gd` state scripts | **Pure Data-Driven VM:** bytecode/AST in `.tres` executed by a generic GDScript interpreter |
| **D3** | **Godot Shared Runtime Packaging** | **Shared `res://vibugen_runtime/`** (auto-bootstrapping, zero manual Autoload) + `--runtime-mode bundled` flag | Require explicit Godot Autoload / EditorPlugin addon |
| **D4** | **Collision Strategy Across Genres** | **Dual:** Analytical 60Hz CLSN AABB in Fighting/Beat'emUp + `Area2D` Hitbox/Hurtbox bridge for non-MUGEN Godot entities | Pure `Area2D` everywhere (simpler, but risks 1-frame Godot physics lag in strict fighting games) |
| **D5** | **First Consumer Example Order** | Build **Fighting Arena** (Milestone 1–2) → **Brackeys 2D Platformer** & **Quiver/Fury-Fist Beat 'em Up** (Milestone 3) | Start with Platformer immediately after minimal movement/animation compiler |
