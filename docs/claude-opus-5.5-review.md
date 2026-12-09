Round one, 2026-12-09

Reviewer: Claude Opus 5.5. Path shorthand: `plan:N` = docs/vibugen-initial-plan.md line N; `M/` = ../engines/mugen-1.1b1/mugen-1.1b1/; `IK/` = ../engines/ikemen-go/. Labels: **[read]** = checked in that source file; **[inferred]** = reasoning or outside knowledge that these folders cannot settle. HTML docs are cited by their .html line.

---

## 0. The user's question: "find issues in architecture choices, offer suggestions. Are these the best choices to achieve our goals?"

Short answer: the compiler-side choices (Rust, a typed IR, per-character code generation, dev-time output) are sound. The plan's weight sits in the wrong place, though. It treats the compiler as the shared ~75% and the per-engine runtime as the ~25% (plan:110). For goal 2 (100% parity) it is the other way round. Every controller, trigger, hit-resolution rule and pause rule lives in a hand-written runtime, and that runtime has to be rewritten for every engine (plan:117). Parity is then checked against an oracle whose input feed, RNG and common states the plan has not accounted for (finding 2). Fix those two things first. The rest is detail.

### Verdicts on D1–D5 (plan:568-574)

| # | Verdict | Reason (evidence in the numbered findings) | What I would pick |
|---|---|---|---|
| **D1** Rust | **Keep, change the reasons** | Rust suits a multi-backend compiler: sum types, a single binary, a WASM option. But two of the plan's arguments do not hold. The Rust crates can't be verified (F17). And plan:159's point for Go, that Ikemen-GO's parsers "could be adapted almost verbatim", is weak, because no Go source is available here and IKEMEN's compiler targets its own bytecode VM [inferred]. Parsers are the cheap part either way. | Rust. Write the parsers yourself, with no dependency on unverified crates. Choose the language for where the reference semantics will live (F1). |
| **D2** Hybrid: `.tres` data + AOT `.gd` states | **Keep, change in part** | Generating per-character code is right. Three things are missing. Custom states (TargetState) run the attacker's code on the victim, so generated states must be free functions over a context, not methods (F7). The value model needs `bottom`, int32 and float32 (F4). And edits to generated code are lost on recompile (F7). | Option C, plus a context-parameter calling convention, plus an explicit value model, plus a user-override layer that recompiles never touch. |
| **D3** Shared `res://vibugen_runtime/` + `bundled` mode | **Change in part** | Keep one shared runtime. Drop `bundled`: two copies of the runtime in one project give two worlds and two class identities, so their characters cannot interact (F8). The lazy root-node world and per-character clocks break MUGEN's global tick order (F6). Version skew between characters is unhandled. | One shared runtime under `res://addons/vibugen/` (the usual Godot place; no plugin needs enabling). A single world driver owns the 60 Hz tick. A runtime ABI version is checked at load, and the CLI refuses mixed versions or recompiles all characters. |
| **D4** Analytical CLSN + Area2D bridge | **Keep, restate** | The analytical check has to be the *only* hit authority between vibugen characters in every profile, platformer included. plan:404 promises "full MUGEN-to-MUGEN combat" there but does not say which mechanism decides the hit. Area2D is an outward notification channel only. Its stated reason, "1-frame lag", is the weakest one. The real reasons are HitDef priority/clash, hit-once rules, and inner ticks that outpace physics frames (F9). | Analytical everywhere. The bridge queries Godot shapes once per inner tick instead of relying on Area2D signals, and gets a written damage contract for non-vibugen entities. |
| **D5** Fighting first | **Change in part** | Fighting first is right: it is the only profile with an oracle (F2, F10). But the decisions that make or break the platformer and beat 'em up (coordinate frames, world clock, victim fallback) would set only at M3, after the runtime has hardened around fighting assumptions (F10, F11). | Fighting first, plus a throwaway platformer spike inside M1 (kfm on a tilemap: ledge walk-off, landing on a higher platform, two vibugen characters at different floor heights). |

### Architecture choices the plan made without listing them as decisions

| Choice (plan section) | Verdict | Finding |
|---|---|---|
| Hand-written per-engine runtime holding all MUGEN semantics; "75% shared" (3.1) | **Change** | F1 |
| IKEMEN GO v1.0.0 as the oracle and the definition of parity (2.1, 6.3) | **Change in part**: keep IKEMEN, but pin its config, run it AI-vs-AI or by replay, and add a second, deterministic comparison | F2 |
| Parity measured by a controller/trigger coverage matrix (11 M2) | **Change** | F3 |
| Float handling via `approx_eq` "when strict mode is enabled" (6.2.4) | **Change** | F4 |
| Compatibility handled in a Tier-1 parse-time normalizer (3, 6.2) | **Change in part**: version-gated *runtime* semantics are needed too | F5 |
| Each character runs its own 60 Hz accumulator in `_physics_process` (7.1, 12.1) | **Change** | F6 |
| `common1.cns` compiled once into the shared runtime (7.2, 7.3) | **Change** | F12 |
| ZSS as an "optional future frontend" (2.1) | **Change in part**: the oracle's own common states are ZSS | F2, F12 |
| Genre behaviour as a swappable adapter node; "80–85% identical" (7.5) | **Change in part**: make it an environment-query interface the core calls | F10 |
| Platformer `Pos Y` = altitude above the current floor (7.5, 12.5) | **Change**: under-specified, and it breaks coordinate consistency | F11 |
| Beat 'em up Z as an adapter-invented `z_hit_band` (7.5) | **Change**: adopt IKEMEN's native Z model, which the oracle can test | F13 |
| One palette shader doing lookup + PalFX + all Trans modes, "~40 lines" (6.1, 12.4) | **Change in part** | F14 |
| F-prefix detection as the FightFX dependency scan (6.2.5, 12.2) | **Change**: HitDefs use common assets with *no* prefix | F15 |
| `execute_move` semantic API (7.1) | **Change in part**: drive the move through synthetic commands, not a state jump | F16 |
| Shipping compiled common1 / FightFX / kfm in output, examples and CI (5, 7.4, 11) | **Change**: licences forbid parts of it | F12, F18 |
| CLI-first + thin MCP facade + SKILL + manifest (8) | **Keep** | none (the M4 gate is in F3) |
| Godot "4.7+, compatible down to 4.4" (4.2) | **Change in part**: pick one minimum and test only that and the newest | F19 |
| Pure typed GDScript output, no GDExtension/C# (4.2) | **Keep**: goal 4 forces it. Add a measured per-tick budget, because helper-heavy characters run in GDScript | F3 (M2) |
| Dual layer: deterministic core + idiomatic facade (7.1) | **Keep**, with the world owning the clock and generated states taking a context | F6, F7 |
| Warn-and-match permissive parsing + `--strict` (6.2.3) | **Keep**, and record IKEMEN's observed rules per case: first duplicate state wins, later duplicate sprites are ignored, duplicate-parameter winner still unknown | section 2 |
| Semantic manifest + heuristic move classifier (8.2) | **Keep**, but add the command name per move and licence provenance | F16, F18 |
| Backend trait shape (3.2) | **Keep, extend**: add runtime-library emission and versioning to the contract | F1 |

---

## 1. Findings, most important first

### F1. The shared/engine-specific boundary puts the hard part on the engine side (plan §3.1, §1.1 goals 2 and 6, §1.3)
- Plan:117 assigns "Engine-native runtime implementation of the ~100 controllers, ~150 triggers, CLSN collision, HitDef resolution, palette shader, audio channel pool, and Genre Adapters" to each backend. Plan:110 calls the shared core ~75% of the effort. For a goal of 100% parity that is inverted. The parsers and the IR are well specified by the docs. The execution semantics are where the bugs, the undocumented behaviour and the oracle work concentrate: tick order, hitpause, SuperPause, bottom, custom states, helpers, hit resolution. Under this split each new engine (UE C++, Verse) re-derives all of that from scratch. That fails goal 6 ("preventing Godot-specific assumptions from creating technical debt", plan:25) and plan:11's "without architectural rewrites" in practice, even if no IR type changes. [inferred]
- The number to keep low is **how many independently hand-written copies of the semantics must each reach parity**. The plan has one per engine. Options:
  1. **As planned.** N hand-written runtimes, each diffed against IKEMEN.
  2. **Single-source the deterministic core.** Write the controllers, expression evaluation, hit resolution and the tick loop once, in a restricted runtime description in the shared layer (a "runtime IR"). Emit the runtime library per engine through the same emitters that emit character code. Hand-write only the engine glue: rendering, audio, node lifecycle, adapters. A small Rust interpreter of that same runtime IR then becomes one more emit target, cheap to run in CI and able to take any scripted input. Cost: designing that description up front, and an emitted runtime that reads less idiomatically.
  3. **Add a hand-written Rust reference simulator** beside the hand-written GDScript runtime. This gives cheap deterministic CI, but it adds a second hand-written implementation of our own, so the count goes up. I would not choose it.
- Recommendation: option 2 for the deterministic core. It keeps goal 4 intact, because the output is still plain GDScript. It also exercises a second backend (the interpreter) from M1 instead of M6.
- On non-goal 1.3 ("Not a runtime MUGEN engine", plan:33): the plan already builds a MUGEN runtime per engine (the "Inner Layer", plan:281-283). Option 2 does not cross that line any further than the plan does. Reword 1.3 to what it means: no screenpack, no match/menu flow, no player app.
- Extend the §3.2 trait. The runtime library is a backend output with a version, so add `emit_runtime(&RuntimeIR, out) -> RuntimeVersion`. [inferred]

### F2. §6.3's oracle has gaps that make "diff in CI" fail as written (plan §6.3, §2.1)
- **IKEMEN is not MUGEN.** IK/README.md:13: "This does not mean bug-for-bug emulation. Behavior may intentionally differ…" [read]. Goal 2 says "MUGEN parity"; the oracle measures IKEMEN parity. State which one is the target.
- **IKEMEN's common states differ from Elecbyte's.** IK/save/config.ini:17 loads `functions, action, demo, dizzy, guardbreak, score, system, tag, training` .zss on every character [read]. IK/data/system.zss:4-21 is a global `[StateDef -4]`, "not halted by Pause/SuperPause". It implements MUGEN-compatible get-hit x acceleration and the keepstate hitshake pause in script, not in the engine [read]. `[StateDef +1]` (system.zss:23) adds ground dust [read]. IK/data/common1.cns.zss is a ZSS rewrite with states 110 and 115 (lines 220, 238), which M/data/common1.cns does not have [read]. IK/save/config.ini:54 has `RedLife = 1` [read]. Any Godot runtime compiled from Elecbyte's common1 will diverge from these traces wherever the two differ. Pin an oracle config: keep `system.zss` and `functions.zss`, because they carry MUGEN-compatibility behaviour, drop `demo/score/tag/training/dizzy/guardbreak/action` once checked, and turn RedLife, Dizzy and GuardBreak off (config.ini:50-54). and decide which common1 the Godot side compiles (F12).
- **Input feeding is not shown to be possible.** Per-tick dumping is feasible: config.ini:23-24 runs Lua `loop()` every frame, debug.lua:229-231 runs hooks from it, and debug.lua:196-223 reads `stateNo()`, `anim()`, `animElemNo`, `ctrl()`, `time()` per player [read]. But I found no Lua function in IK/external/script that injects controller input [read; grep only]. Whether the Go engine exposes one is unknown without source [inferred]. What exists: quick-vs launch flags `-pN.ai`, `-pN.input`, `-pN.color` (main.lua:941-996) [read], replays (`save/replays`, `replayRecord` at main.lua:3153) whose format is unknown [read/inferred], and `saveState`/`loadState`/`frameStep` debug hotkeys (debug.lua:43-48) [read]. Plan step 2 ("Feed identical deterministic … inputs.json", plan:261) is an unproven assumption, and it sits under the M0 gate.
- **RNG.** main.lua:31-34 keeps "deterministic engine RNG authoritative" and ignores `math.randomseed` [read]. The Godot runtime must reproduce IKEMEN's generator bit-exactly and seed it identically, or every character using `Random` (and all AI) diverges at once. No seed control is visible in Lua [read; grep]. The plan does not mention RNG at all.
- **Environment.** Edge distances, `ScreenPos`, camera, stage bounds, round start and intro states all feed triggers. The Godot arena must reproduce IKEMEN's stage width, camera and round flow, or the traces diverge for reasons that are not character bugs. Start runs from a pinned round-start state. [inferred]
- **"In CI".** IK/smoke.err.txt:3 shows the oracle on a desktop GPU OpenGL 3.3 context [read]. A headless CI runner needs a GPU or software GL [inferred]. Plan:264's "in CI" should be "on a local oracle box", with CI diffing stored golden traces.
- **Trace fields are too thin to localize bugs.** Plan:262's field list has no vars/fvars, no per-helper rows keyed by ID, no hitpause/movecontact, no target list, and no "which controller fired". IKEMEN cannot report that last one, so plan:264's promise to flag "the exact … controller" cannot be kept from the oracle side [inferred]. Add vars, helper rows and pause counters. Have the Godot side log controller IDs so a divergence can be bisected locally.
- **No source.** The "ground-truth semantic reference for every undocumented … edge case" (plan:57) needs the Go source, which is not among these folders. The file names `src/compiler.go`, `src/char.go` etc. are unverified [inferred].

### F3. The exit gates can pass while the goals fail (plan §11)
- **M0** (plan:511): "IKEMEN GO oracle produces deterministic JSON frame traces for kfm". An idle kfm run with no input is deterministic and passes. *Fix:* the gate needs a scripted-input run that lands a hit, two runs byte-identical, and the Godot harness reading the same schema.
- **M1** (plan:518): "plays a full 1v1 match … round win/loss". Checked by eye, with no trace comparison. Round/lifebar flow is also screenpack-adjacent (non-goal 1.3). *Fix:* kfm-vs-kfm traces match the oracle for K scripts × T ticks. Rounds are a test harness only.
- **M2** (plan:523): "≥99% controller/trigger coverage matrix passing" and "run accurately … without crashes or softlocks". A name-level matrix says nothing about parameters or interactions. 99% of the documented set (89 controllers, 127 triggers; see section 2) still leaves 2–3 features missing against a goal of 100%. "Accurately" is undefined, and the oracle is not in the gate at all. *Fix:* per-character trace parity on the named corpus, a written list of allowed divergences (each with a reason), and a performance budget, e.g. Bola's Demi with all helpers active under X ms per tick on a Web export (GDScript cost is unmeasured) [inferred].
- **M3** (plan:529): "One CLI switch … immediately playable across all three example Godot games". "Playable" is undefined. There is no oracle for platformer/beat 'em up, and kfm alone passes. *Fix:* scripted scenario assertions (walk off a ledge, land on a higher platform, throw a non-MUGEN enemy with Bola's Demi, two vibugen characters at different floor heights), and kfm_zaxis against the IKEMEN oracle for the beat 'em up (F13).
- **M4** (plan:535): "Autonomous agent completes end-to-end integration + passes `vibugen verify`". That is one non-deterministic run, and `verify` only checks script errors and 180 ticks (plan:468). A character that never damages the player passes. *Fix:* N runs × several games, with functional assertions (deals damage, takes damage, dies, is removed, no orphan nodes).
- **M5** (plan:537-539) has no exit gate. **M6** (plan:541-543) has none either. Its aim, "proving zero IR refactors", rewards hiding refactors and arrives far too late to protect goal 6. *Fix:* F1's second emit target from M1, with "no `godot` identifiers in vibugen-ir" as a CI lint.

### F4. The value model is wrong in three places that codegen must get right (plan §6.2.4)
- **Bottom, not 0.** Plan:248 says invalid redirects "evaluate to `0` and log a warning". M/docs/trigger.html:321 says they return *bottom* [read]. M/docs/cns.html:1299 says bottom "zeros out any expression that it appears in" [read]. So `!(enemy(1), life = 0)` is 0, not 1. cns.html:1692 adds that bottom makes "the whole expression's value" bottom. IfElse/Cond isolate bottom from the branch they do not return (cns.html:1716-1728) [read]. Division or `%` by zero also produces bottom (cns.html:1335, 1340) [read]. GDScript integer division by zero raises an error rather than giving a sentinel [inferred]. The IR needs bottom as a real value, and the emitter needs a cheap way to short-circuit a whole expression to 0.
- **32-bit types.** cns.html:1290-1293: "32-bit integers, 32-bit floats" [read]. GDScript `int` and `float` are 64-bit [inferred]. "approx_eq … when strict MUGEN parity mode is enabled" (plan:251) is the wrong tool: parity needs *rounding on store*, not looser comparison. Keep fvars, pos and vel in `PackedFloat32Array`, which rounds every write, and wrap ints to int32 on store. This should be the default, not a mode. [inferred]
- **Short-circuit scope.** cns.html:1867-1875 documents short-circuiting *between trigger lines* [read]. Whether `&&`/`||` short-circuit *inside* a CNS expression is not documented. IK/data/common1.cns.zss:5 stresses that in ZSS "&& and || are short-circuit evaluations" [read], which hints CNS may differ [inferred]. Plan:247 promises "exact left-to-right short-circuit evaluation order" for `:=`. Settle it with an oracle fixture before codegen depends on it. Also, `:=` appears in controller *parameters*, not only triggers: M/chars/Axel/Brain/attacks.cns:30, 32 (`sparkno = -1 * (var(10):=7000)**0`) [read].
- `ifelse` eager vs `cond` lazy (plan:249) is **confirmed**: trigger.html:895-904, 1803-1808; Cond was added as "a short-circuiting version of ifelse", history.html:612 [read].

### F5. `mugenversion` changes runtime semantics, not just parsing (plan §2.1, §3 Tier 1)
- M/docs/upgrading.html:209-210: some behaviour applies "only if a character's mugenversion is updated to 1.0" [read]. Examples: HitDef `pausetime` off by one, "due to a bug fix in 1.0" (upgrading.html:222), `volume` vs `volumescale` (224), AssertSpecial flags needing `ignorehitpause` (230), and z parameters dropped in 1.0 (229-233) [read]. The corpus mixes dialects: kfm `1.0` (kfm.def:9), skfm `04,14,2001` (skfm03/skfm.def:12), cvsguile `06,14,2003` (cvsguile.def:5) [read]. A parse-time "Compatibility Normalizer" (plan:81) cannot express rules that apply per tick. Carry `mugenversion` into `CharacterIR` and let controller lowering and the runtime branch on it. Write the table of version-gated rules into ir-spec.md.

### F6. The world tick must be global and owned by one driver (plan §7.1, §7.4, §12.1)
- Plan:282 runs the 60 Hz accumulator inside each character's `_physics_process`. MUGEN semantics need a global order across players: every player's state processing, then hit detection across all players, then helpers/explods. Pause and SuperPause freeze others selectively [inferred from controller semantics; the exact cross-player order is not in these docs]. Per-node accumulators in Godot tree order cannot guarantee that, and P1/P2 order matters.
- Plan:283 omits the documented exceptions. Helpers skip states -3 and -2, and skip -1 unless keyboard-enabled (cns.html:353-356). State -3 is skipped while the player uses another player's state data (cns.html:335-337) [read].
- Lazily creating `__VibugenWorld` under `get_tree().root` (plan:388) during scene setup hits Godot's "parent busy setting up children" restriction, so it must be deferred, and then the first tick has no world [inferred].
- *Fix:* `VibugenWorld` is the only clock. It steps all registered characters in a fixed order. Find it through a static registry, which needs GDScript static vars [inferred], with a deferred auto-create as fallback.

### F7. Generated state code: calling convention, readability and edit ownership (plan §7.2, D2)
- TargetState/`p2stateno` puts the victim into the attacker's states. The victim then runs the attacker's code with its own vars and constants (cns.html:335-337 "using another player's state data") [read]. Generated states must be `static func state_3020(c: VibugenChar)` over a context, not methods on `bola.gd`. Plan:306's `state_3020()` example implies methods.
- "Readable and editable" (plan:306) weakens once bottom propagation, int32 wrap and `_set_var` lowering are emitted faithfully (F4). Keep the source-origin comments, but don't oversell the readability.
- Recompiling overwrites user edits. *Fix:* a per-character `overrides/` folder (state number → user function) that codegen never writes, plus an explicit `--eject` for full ownership.
- Generated per-character scripts must not declare `class_name`. Edits and versions of one character (bola-v1.0 and bola-v1.1 sit side by side in M/chars) would collide on a name derived from the character [inferred].

### F8. Runtime packaging and versioning (plan §7.4, D3)
- `--runtime-mode bundled` (plan:391-392) puts a second, separately loaded copy of the runtime in the project. `is VibugenCharacter` checks fail across copies, and each copy has its own world. Two bundled characters then cannot hit, throw or `enemynear` each other [inferred]. Drop the mode, or document it as "isolated, cannot interact".
- `version.txt` "idempotently checked" (plan:387): when character B is compiled with a newer vibugen, the shared runtime is upgraded and character A, compiled against the old ABI, can break. The CLI needs a project-wide manifest of compiled characters and must refuse or recompile on ABI change.
- Location: `res://addons/vibugen/` is where Godot users expect third-party code, and it needs no plugin to be enabled [inferred].

### F9. Collision: analytical authority, bridge as notification (plan §7.5, D4)
- Area2D overlap state updates once per physics frame. With physics at 30 Hz, two inner ticks pass per frame and hits are missed. It also cannot express HitDef priority/clash, `hitonce`, or juggle points [inferred]. Plan:404 already keeps MUGEN-vs-MUGEN analytical in the platformer. Make that universal and state it.
- The bridge needs a written contract in both directions. Outward: which group/method a non-vibugen victim exposes (the `NonMugenVictimFallback`, plan:407). Inward: how a Godot enemy damages a vibugen character (`apply_external_damage`, plan:296), including which MUGEN get-hit state it enters and what `GetHitVar` returns. Without that, `gethitvar(...)` in the character's get-hit states reads garbage [inferred].

### F10. Genre behaviour is a world-query problem, not an adapter node (plan §7.5, §1.1 goal 3)
- Triggers read the world: `P2Dist`, `EnemyNear`, `FrontEdgeDist`/`BackEdgeDist`, `ScreenPos`, `Pos Y`, `GameWidth`. Controllers write it: `ScreenBound`, `PosSet`, `TargetBind`, `EnvShake`. A swappable adapter *node* (plan:374, 398) is the wrong shape. The core should call an environment interface (`MugenEnv`: edges, camera, targets, floor, bounds) with three implementations. The 80–85% figure (plan:398) is unmeasured [inferred].
- `ScreenBound` (sctrls.html TOC line 248) pins characters to the camera view [read: controller exists]. In a free-camera platformer that is undefined, and the plan does not say what edges mean there.
- Plan:409's "switch profiles … without recompiling" contradicts `--profile` being a compile option (plan:16) whose input mapping and manifest differ per genre (plan:406). Pick one.
- Parity can only be tested in the fighting profile, because no oracle exists for the other two (except Z, F13). Goal 3's "first-class" profiles therefore rest only on the scenario tests proposed in F3.

### F11. Platformer `Pos Y` remap is under-specified (plan §7.5, §12.5)
- "0 when `is_on_floor()`, negative while airborne" (plan:403). Airborne relative to *which* floor? Jump onto a higher platform and the altitude jumps discontinuously in mid-air. Walk off a ledge in state 0/20 (physics S) and the character is neither "grounded" nor in an air state. MUGEN has no fall-off transition, so the adapter must force one [inferred].
- The remap must cover every use of Y, not just the trigger: `PosSet y`, `PosAdd`, Explod/Helper/Projectile `pos` + `postype`, `BindToTarget`, `TargetBind`, `P2Dist Y`. With two vibugen characters on different floors, per-character "relative" Y makes `P2Dist Y` and binds inconsistent [inferred].
- Position has two owners: the MUGEN velocity integrator (`yaccel`, physics A) and `move_and_slide()`.
- *Fix:* define a per-character ground reference, snapshotted at the last grounded tick and held while airborne. Use world Y for all cross-character queries. Make the MUGEN integrator produce the motion and `move_and_slide` resolve it. Make "left the floor while not in an air state" a configured transition. Prove it in the M1 spike.

### F12. `common1.cns`: per character, two variants, and a licence problem (plan §7.2, §7.3, §7.4)
- Plan:306 and plan:332 compile common1 "once in shared runtime". `stcommon` is per character: M/chars/skfm03/skfm.def:24 `stcommon = prog/common.cns` [read]. cvsguile adds `st1=cvs_common.cns` (cvsguile.def:13) [read]. Compile the resolved stcommon per character and deduplicate by content hash.
- The oracle's common1 is IKEMEN's ZSS port (F2). Supporting ZSS (plan:51, "optional future") is therefore needed to compile what the oracle runs, or to diff against it.
- Licence: M/readme.txt:571-573 defines the licensed "M.U.G.E.N Environment" as the executable "and other associated data files provided by Elecbyte". Usage is "free of charge for non-commercial purposes" (578-579), and redistributed works "must be provided free of charge" (589-590). Restriction 1 says the Environment "may not be used for commercial purposes in whole or in part, altered or unaltered" (612-614). Character files that do not contain "any significant portion" of the Environment are exempt (602-605) [read]. Compiling `data/common1.cns`, `fightfx.*` and `common.snd` into a user's shipped game very likely falls under that [inferred; I am not giving legal advice]. Plan:35 and plan:559 only cover third-party characters. *Fix:* ship a clean-room common1 and FightFX (plan:254 already wants clean-room FightFX), and read Elecbyte's from a user-supplied MUGEN path only for non-commercial or parity use.

### F13. Beat 'em up: adopt IKEMEN's native Z model (plan §7.5, §9)
- IKEMEN models Z in the character itself: IK/chars/kfm_zaxis/kfm.const:42 `depth = 3, 3`, :65-70 `walk.up/down`, `run.up/down`, `jump.up/down` with z components; kfm.zss:85-86 `vel z` / `velSet{z:}`; system.zss:11 `getHitVar(zAccel)` [read]. WinMUGEN-era characters can also carry z parameters, which MUGEN 1.0 told authors to remove (upgrading.html:229-233) [read].
- Put `pos z`, `vel z` and `depth` into the IR and the runtime core, and let the beat 'em up `MugenEnv` map Z to screen. That replaces the invented `z_hit_band` (plan:404) with oracle-testable semantics via kfm_zaxis.

### F14. Rendering: one shader cannot do all Trans modes; palettes are per sprite (plan §6.1, §12.4)
- Trans allows arbitrary `alpha = src, dst` for add types, plus `sub` (M/docs/sctrls.html Trans section, from line 3020) [read]. Godot canvas blend modes are fixed per shader `render_mode`, so "the same shader" cannot switch them at runtime. Use two variants: `blend_premul_alpha` with `COLOR.rgb = src*S`, `COLOR.a = 1-D` covers none/add/add1/addalpha, and `blend_sub` covers sub. Swap materials per tick [inferred].
- RemapPal remaps a source palette to a dest palette for "all … sprites that use the source palette", with up to 8 mappings in 1.1 (sctrls.html RemapPal, from line 2599) [read]. So the shader needs a per-sprite palette ID plus a remap table (a palette *array* texture), not one `palette_lut` uniform. Sprites whose own palette is not 1,1 must keep it.
- Index textures must be sampled with nearest filtering. Any smooth scaling (`scale_multiplier`, camera zoom, AngleDraw) needs manual post-LUT filtering in the shader [inferred]. AfterImage applies `paladd`/`palmul` cumulatively per ghost (sctrls.html:324) [read], so each ghost needs an iteration count.
- "Solves this completely in ~40 lines" (plan:554) is an overclaim. BGPalFX/AllPalFX/EnvColor affect the host game's background and screen, which vibugen does not own. Define what they do in a non-MUGEN scene.

### F15. FightFX dependency is mostly prefix-less (plan §6.2.5, §12.2)
- HitDef `sparkno`/`guard.sparkno` default to the common fightfx, and only an `S` prefix selects the character's own AIR. `hitsound`/`guardsound` default to common.snd, with `S` for the character's own (sctrls.html:1531-1560) [read]. Defaults also come from player variables. Scanning for `F`-prefixed references (plan:254) therefore misses most of the dependency. The analyzer must treat every HitDef/ReversalDef without an `S` prefix as a common-asset dependency.

### F16. `execute_move` must go through commands (plan §7.1, §8.2)
- Bola's state -1 runs side effects inside triggers before the ChangeState: `triggerall = (var(30):=1)` at M/chars/bola-v1.1/PROG/bola.cmd:942 [read]. Its AI gating reads `!var(55) || var(2) = 1001` (bola.cmd:940) [read]. A semantic `execute_move` that jumps straight to state 1000 skips those writes, and the move behaves differently [inferred]. Implement it as "inject the move's command into the command buffer for one tick" and let state -1 fire. The manifest then needs the command name, not just a state number.

### F17. Prior-art and version claims that cannot be checked here (plan §2.2, §4, §9, §10)
These are inferred or unverified; treat them as doubtful until checked: `rugen-dev/rugen-engine`, `reu/rugen`, `juninmd/ultimate-mugen` and their crate layouts (plan:58-59); `rmcp` maturity (plan:156); IKEMEN `src/*.go` file names (plan:57); IKEMEN "~1.7k stars"; `KFCheems/Fury-Fist` "Godot 4.6" and quiver "134 stars" (plan:480); "Godot 4.7+" (plan:162); "UE 5.9 Preview … Unreal MCP" (plan:491); UE6 EA "late 2027" (plan:30, 498); "MUGEN 1.0 … SDL_mixer (broke `freqmul`)" (plan:49, 558). On the last one, the 1.1 docs document `freqmul` with no caveat (sctrls.html:2318-2321) [read]. If 1.1 really ignores it, "fixing" it (plan:558) is a divergence from the parity target, not a fix. Decide per target.
- None of D1's argument should depend on the Rust crates existing.

### F18. Test corpus and examples vs licences (plan §5, §9, §11, §12.9)
- KFM is "Creative Commons Noncommercial" (M/chars/kfm/readme.txt:14-16, kfm720/readme.txt:14-16) [read]. The M0–M2 gates (plan:511, 518, 522) rely on kfm and community characters that the plan itself keeps out of the repo (plan:559). Those gates can then only run on a local box. Say so, and give CI a clean-room fixture set that exercises the same paths.
- The user ships games: put licence and readme provenance (and an "unknown licence" flag) into `<char>.vibugen.json`, so an agent integrating "character ABC" into "game XYZ" can surface it [inferred].

### F19. Smaller points (plan §4.2, §6.2.1-2, §7.3)
- Godot range "4.7+, down to 4.4" (plan:162) means a CI matrix over four minor versions. Pick one floor and test only the floor and the latest [inferred].
- `inspect`/`analyze` should report which encoding was detected per file. cvsguile.def:20 has Shift-JIS comments after `pal1=act004.act;` [read: bytes non-UTF-8], and its readme file name is Japanese (`注意書き等々.txt`), which zip VFS paths must handle [read].
- `st3=config.txt` (cvsguile.def:15) shows that state files need not end in .cns/.st [read].
- Channel 0 voices "are stopped when the player is hit" (sctrls.html:2309-2310) [read]. Add this to the audio pool spec (plan:371).

---

## 2. Plan statements these folders settle

| Plan claim | Verdict | Source |
|---|---|---|
| IKEMEN GO v1.0.0, MIT (plan:51, 57) | **Confirmed** | IK/smoke.err.txt:2; IK/LICENSES.txt:5-7; IK/README.md:51 |
| IKEMEN = "full MUGEN 1.0/1.1 + WinMUGEN compatibility" (plan:51) | **Overstated**: aims at 1.1 parity, not bug-for-bug | IK/README.md:11-13 |
| `ifelse` eager, `cond` lazy (plan:249) | **Confirmed** | M/docs/trigger.html:895-904, 1803-1808; history.html:612 |
| Invalid redirect → 0 (plan:248) | **Wrong**: bottom, which zeros the whole expression | trigger.html:321; cns.html:1299, 1757 |
| MUGEN floats are 32-bit (plan:251) | **Confirmed**, and ints are 32-bit too | cns.html:1290-1293 |
| Special state order −3, −2, −1, then current (plan:283) | **Confirmed**, minus the helper and custom-state exceptions | cns.html:338-341, 335-337, 353-356 |
| "Even official Elecbyte `kfm.cns` and beloved community characters contain" duplicate `movetime`, `lenght`, `qsgivepower`, `type = Sn` (plan:241-243) | **None of the named examples is in kfm; all are Bola's**: kfm has no such keys (kfm.cns:202, 212 have only `removetime`). They are Bola's: bola-v1.0/PROG/hiper.sts:27/31, bola-v1.1/PROG/normal.sts:210 (`lenght`), :1856 (`Sn`), bola-v1.0/PROG/normal.sts:1748 (`qsgivepower`). IKEMEN's load log lists no kfm warnings (it shows only that none were logged) | direct greps; IK/smoke.err.txt:4-25 |
| Duplicate keys: "last-write-wins or first-write … match IKEMEN" (plan:242) | **Partly settled**: IKEMEN keeps the first duplicate state ("Skipping duplicate") and ignores later duplicate sprites. Which duplicate *parameter* wins is not shown | IK/smoke.err.txt:83, 4-5, 12 |
| Controller/trigger counts "~100+" / "~150+" (plan:117, 521) | **Overstated** for the MUGEN 1.1 docs: 89 controllers and 127 triggers in their tables of contents. IKEMEN adds more | M/docs/sctrls.html:185-273; trigger.html:184-310 (TOC entries, headers excluded) |
| AIR scale/angle are 1.1 features (plan:50) | **Confirmed** | M/docs/air.html:331-340 |
| `localcoord`, `AILevel` arrive with 1.0 (plan:49) | **Confirmed** | upgrading.html:216, 227 |
| Bola uses `var(55)` AI with impossible commands (plan:256, 432) | **Confirmed** | bola-v1.1/PROG/bola.cmd:101-146 (`ia`…`ia10`), 940, 648-666 |
| Bola `freqmul` sounds, Vegetto trig flight (plan:523) | **Confirmed** | bola-v1.0/PROG/especial.sts:49-769; vegettob2/prog/especial.sts:60-61 |
| Benchmark characters available locally (plan:260) | **Confirmed** in both M/chars and IK/chars (plus kfm_zss, kfm_zaxis in IK) | directory listings |
| A "tiny Lua state-dumper" can log per tick (plan:262) | **Confirmed for dumping**; **input feeding not shown** | IK/save/config.ini:23-24; IK/external/script/debug.lua:196-231; F2 |
