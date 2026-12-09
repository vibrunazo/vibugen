Round one, 2026-12-09

Reviewer: Claude Fable 5.2. Reviewed: `docs/vibugen-initial-plan.md` as it is today ("plan L282" = line 282 of it).

Conventions used below:
- `M/` = `../engines/mugen-1.1b1/mugen-1.1b1/`, `I/` = `../engines/ikemen-go/`.
- **[read]** = I read it at the file and line given. **[inferred]** = from general knowledge of Godot, MUGEN or IKEMEN GO; nothing in these folders can confirm it.
- Nothing was built or run. No web lookups. No other review file was read.

---

## 1. The user's question

> "find issues in architecture choices, offer suggestions. Are these the best choices to achieve our goals?"

**Short answer.** The outer shape is right for goals 1, 4 and 5: an offline compiler, indexed sprites with palette lookup, generated GDScript, analytical hit detection, fighting profile first. The choices are not yet the best ones for goals 2, 3 and 6, because three things the plan stands on are either left open or decided the wrong way:

1. **Where MUGEN's behaviour lives.** The plan puts it in a hand-written runtime per engine (plan L117). That is the largest and hardest part of the work, it is the part goal 2 depends on, and it is the part goal 6 says should not be redone. See F1.
2. **What parity is measured against.** The oracle of section 6.3 is not MUGEN, runs code the compiled character will not have, has no stated control of random numbers or inputs, and records too little to notice most of goal 2. See F2.
3. **Who owns the tick and the world.** Section 7.1 lets each character tick itself; section 7.4 gives the shared work to a world node. Both cannot be true, and the genre boundary of section 7.5 has no defined interface. See F3 and F4.

### 1.1 Verdicts on D1 to D5

| # | Verdict | Reason | What I would pick |
|---|---|---|---|
| **D1** Rust | **Keep**, for different reasons | The compiler language only touches parsers, bakers and emitters. What must be taken from IKEMEN GO is runtime behaviour, and that lands in GDScript whatever the compiler is written in, so "closest to `Ikemen-GO` codebase" (plan L570) argues little for Go. The Rust-crate argument cannot be checked here (section 5) and should carry no weight. Rust's enums and exhaustive `match` do fit a typed IR. | Rust, with parsers budgeted as our own work, not as ports. Rust becomes clearly right if F1's reference interpreter is adopted: it needs exact `f32` and wrapping `i32`, which Rust has natively. |
| **D2** Hybrid `.tres` + generated `.gd` | **Change in part** | Generating state code is right: a second interpreter on top of GDScript would be slow [inferred]. But four things are missing. (a) The expression rules of F7 (bottom, 32-bit ints, float32, operator evaluation) have to be in the generated code, which makes it less readable than section 7.2 promises; the plan should say parity wins and readability comes from comments. (b) A state function must take the executing character as an argument, because a thrown player runs the thrower's states (`M/docs/cns.html:335-337` [read]). (c) No rule says what happens to hand edits when the character is compiled again. (d) No speed budget (F10). | Generated `.gd` for states; data in a few resources holding packed arrays instead of one sub-resource per frame or box [inferred: large text `.tres` files load slowly]; generated files always overwritten, user changes only in the facade file and in override files the compiler never touches. |
| **D3** Shared runtime, auto-bootstrap, plus `bundled` | **Change in part** | Shared folder and no mandatory autoload: keep. `bundled` is a second code shape ("no global `class_name` pollution", plan L392), so every typed reference in generated code has two forms and both need testing. Two bundled characters have two runtimes and two worlds, which breaks "full MUGEN-to-MUGEN combat if two vibugen chars fight" (plan L404). `version.txt` does not say what happens to character A, compiled for runtime v1, when compiling B installs v2. | One code shape. Each character records the runtime version it was generated for; `compile` refuses to replace a runtime that existing characters do not match, and offers to re-emit them (keep the IR beside the character for that). If `bundled` stays, document it as "this character is alone in its world". Prefer an explicit world node per level; lazy creation only as fallback (F3). |
| **D4** Analytical CLSN + `Area2D` bridge | **Change in part** | Analytical boxes for vibugen-against-vibugen in every profile: keep. The `Area2D` bridge for outgoing hits is the weak half: overlap signals arrive on Godot's physics step, not on the MUGEN tick [inferred], and a HitDef hits once per target until re-armed [inferred], which overlap events do not model. | From the world tick, query the physics space directly with the active Clsn1 rectangles against the game's hurtbox layers (synchronous, no lag) [inferred: `PhysicsDirectSpaceState2D.intersect_shape`]. Keep an `Area2D` only as the character's own hurtbox, so foreign hitboxes can find it and call `apply_external_damage`. |
| **D5** Fighting arena first | **Keep, change in part** | Fighting is the only profile with an oracle, so it must come first. But goal 3 first meets real code at Milestone 3, after the runtime core is finished, and the environment interface of F4 shapes that core. | Fighting first. Add a thin platformer spike at the end of Milestone 1 (`kfm` walks, jumps, lands on a tilemap at two heights, hits a non-MUGEN dummy). Move the first evidence for goal 6 from Milestone 6 to Milestone 1 or 2 (F1). |

### 1.2 Choices the plan made without listing them

| # | Choice (plan section) | Verdict | Reason and alternative |
|---|---|---|---|
| U1 | Runtime behaviour hand-written once per engine (3.1, last row) | **Change** | F1. Write the semantics once in the core as an interpreter over the IR; engines are checked against it. |
| U2 | IKEMEN GO v1.0.0 as the only oracle and as the definition of parity (2.1, 6.3) | **Change in part** | F2. Keep IKEMEN GO, but pin its configuration, name the target as "IKEMEN GO v1.0.0 behaviour", and fix RNG, inputs, trace content and environment. |
| U3 | Each character runs its own 60 Hz accumulator (7.1) | **Change** | F3. One world tick runs every phase over all entities in a fixed order. |
| U4 | Genre is both a compile-time planner (3, Tier 2) and a runtime-swappable adapter (7.5) | **Change** | F4. Make it runtime only; define one environment interface; say which profile carries the parity promise. |
| U5 | Control by forcing states: `execute_move`, and an AI mode that suppresses State -1 (7.1, 12.7) | **Change** | F5. Control by asserting commands; let the character's own State -1 decide. |
| U6 | Expression lowering rules (6.2 item 4, 3.1) | **Change** | F7. Bottom is not 0; ints are 32-bit; operator evaluation order is not established; float32 by default. |
| U7 | `common1.cns` compiled once into the shared runtime (7.2, 7.3) | **Change in part** | F6. Clean-room common states, per-character lookup first, and the oracle must run the same ones. |
| U8 | One LUT per palette file, one shader for everything (6.1) | **Change in part** | F8. Palettes are per sprite in SFFv2; AfterImage has its own maths; blend modes need several materials. |
| U9 | Pure GDScript output, Godot "4.4+", no GDExtension (4.2) | **Keep** | Goal 4 requires it. Add a speed gate (F10). Version claims not checkable (section 5). |
| U10 | "Dead-state elimination" in the shared lowering (3.1) | **Change: drop it** | F9. States are entered by computed numbers and by other players. |
| U11 | IR shaped today for UE 5.9 and UE6 Verse (10.2, 10.3) | **Change** | Neither engine can be tested, and neither version claim can be checked here. "Keep `vibugen-ir` strictly **component/entity-oriented**" (plan L500) has no meaning for an IR that is a typed CNS tree. Test the boundary with a second consumer you can run now (F1). |
| U12 | `TargetBackend` trait as the guard against leakage (3.2) | **Keep, but it is not the boundary** | The trait only passes five arguments. The real boundary is the runtime's behaviour, which the trait does not mention. |
| U13 | Semantic manifest from heuristics (8.2) | **Keep as advice only** | State numbers 200/1000/3000 are conventions, not rules [inferred]. Nothing the code generator emits may depend on the classifier. Add `confidence` per entry. |
| U14 | Clean-room FightFX pack (6.2 item 5) | **Keep** | Note it must keep Elecbyte's action and sound numbers, since characters refer to them by number [inferred]. The same reasoning must be applied to common states (F6), which the plan does not do. |
| U15 | Synthetic fixtures as the core of the test corpus (6.3, M0) | **Keep, add a missing tool** | Fixtures need sprite and sound files the oracle can load. The plan lists only decoders (plan L514). Add an SFF/SND writer to `vibugen-formats`, or state the tool used. |
| U16 | Fixed 60 Hz logic independent of project physics rate (7.1, 12.1) | **Keep in fighting; unproven elsewhere** | Calling `move_and_slide()` zero or two times per physics frame when the project runs at another rate is likely to stutter or mis-collide [inferred]. Needs the Milestone 1 spike. |
| U17 | Encoding fallback UTF-8 → Shift-JIS / CP1252 (6.2 item 1) | **Keep** | Need confirmed: `M/chars/cvsgouki/cvsgouki.def:20-31` has non-UTF-8 bytes after `;` [read]. Compare identifiers and command names as bytes; decode only for display. |

---

## 2. Findings, most important first

### F1. The part that decides parity is the part the plan does not share (sections 3.1, 3.2, 7.4, 10, M6)

- The plan claims "Shared Core (~75% of compiler effort)" (plan L110), yet its own last row gives each engine the "Engine-native runtime implementation of the ~100 controllers, ~150 triggers, CLSN collision, HitDef resolution, palette shader, audio channel pool, and Genre Adapters" (plan L117). Parsers and bakers are the small, well-specified part. The runtime is where every hard question of goal 2 sits.
- Evidence that behaviour lives in the engine and not in CNS, so not in the IR:
  - `M/data/common1.cns:16-27` lists the states the engine itself treats specially, whatever their CNS says: 40, 120-155, 5070, 5100, 5110, 5120, 5200, 5210 [read].
  - `M/data/common1.cns:233-264`: states 50 and 51 contain no transition to the landing state 52; landing is done by the engine for `physics = A` [read the states; the engine rule itself is inferred].
  - `M/docs/cns.html:331-356`: which special states run, for whom, and when, is engine behaviour [read].
- Consequence for goal 6: a UE or Verse backend would re-derive all of this from GDScript by hand, with IKEMEN GO as the only check. "proving zero IR refactors are needed for a second engine" (plan L542) can be true while the second engine costs as much as the first.
- The size "~3,000–5,000-line MUGEN runtime" (plan L382) has no basis in the plan [inferred: too small by a wide margin for 100+ controllers plus hit resolution].
- **Suggestion (preferred): a reference interpreter over the IR inside the Rust core**, headless, exact `f32`/`i32`, no rendering, no screenpack. What it buys:
  - It is the written-once statement of MUGEN behaviour (goal 6).
  - It is a second consumer of the IR from Milestone 1, so the shared/specific boundary is tested five milestones earlier than M6.
  - It splits the parity problem in two. IKEMEN GO against the interpreter: a small number of semantic questions, needs the GPU executable, run locally. Interpreter against Godot: translation bugs only, must match exactly, runs anywhere including CI.
  - It gives the non-fighting profiles something to be compared with, which IKEMEN GO cannot do.
  - Cost: the runtime is written twice for the first engine. Tension with section 1.3 ("Not a runtime MUGEN engine"): it is a test instrument, never shipped as a player; the plan should say so explicitly.
- **Cheaper alternative** if that cost is refused: keep per-engine runtimes, but generate from the core everything that is a table (controller parameter lists and defaults, trigger signatures, HitDef defaults, physics constants), so only the executor is hand-written per engine. This helps goal 6 less and goal 2 not at all.

### F2. The oracle of section 6.3 does not yet define parity (sections 2.1, 6.3, M0, M2)

a. **It is not MUGEN.** IKEMEN GO's README says it does not emulate MUGEN's bugs and that it differs on purpose where matching would keep a bug or a limit (`I/README.md:11-13` [read]). Goal 2 says "100% MUGEN Character Function Parity". The plan must name the target: IKEMEN GO v1.0.0 with a pinned configuration, plus a named list of accepted differences from MUGEN 1.1.

b. **The oracle's characters run code the compiled character will not have.**
  - `I/save/config.ini:17` loads nine ZSS files as common states for every character [read].
  - They add global states: `[StateDef -4]` (`I/data/action.zss:2-4`), `[Statedef +1]` (`I/data/demo.zss:2-4`), a `[StateDef -2]` (`I/data/dizzy.zss:184`) [read]. `I/data/common.const:8-12` enables Action, Dizzy, GuardBreak, Score and Tag by default; `I/save/config.ini:50-54` sets GuardBreak 0, Dizzy 0, RedLife 1 [read].
  - `I/data/` holds no `common1.cns`, only `common1.cns.zss`, a rewrite using locals, functions and new triggers (`I/data/common1.cns.zss:114, 151, 273` [read]). `M/chars/kfm/kfm.def:20` asks for `common1.cns` [read]. The plan defers ZSS: "ZSS support is an optional future frontend extension." (plan L51).
  - So either the compiler reads ZSS from the start, or the oracle is reconfigured to run the same common states the compiler ships (F6). Whether IKEMEN GO accepts that cannot be confirmed without its source.

c. **Random numbers are not mentioned anywhere in the plan** (searched for random, rng, seed: no hit).
  - `Random` is a trigger (`M/docs/trigger.html:2960-2972` [read]). The characters in `M/chars` use the word 1,432 times across 34 state and command files (Axel, Bola, cvsgouki, cvsguile, vegettob2 among them); `kfm`, `kfm720`, `apelao` and `M/data/common1.cns` use it zero times [read: counted with a text search, comments included].
  - IKEMEN GO's generator is engine-owned: the scripts route `math.random` through it and turn `math.randomseed` into a no-op (`I/external/script/main.lua:6-35` [read]). No other way to set a seed appears in the shipped scripts; whether the engine has one cannot be told without its source.
  - Matching traces needs the same generator, the same seed and the same number of calls in the same order. Call order depends on F7 (eager `ifelse`, operator evaluation).

d. **Input injection is unproven.** In the shipped scripts the only ways to drive inputs are the `assertInput` controller in ZSS (`I/data/training.zss:110-128, 176-257`) and replay playback (`I/external/script/main.lua:3114`) [read]. A per-frame Lua hook does exist (`I/save/config.ini:23-24`, `I/external/script/debug.lua:229-232` [read]). So the "tiny Lua state-dumper" (plan L262) is plausible for output, but input probably needs a custom ZSS common state. This is the first thing Milestone 0 must prove.

e. **The trace cannot see most of goal 2.** The tuple is "`(frame, pos_x, pos_y, vel_x, vel_y, stateno, anim, animelem, life, power, ctrl, facing, numhelper, numexplod)`" (plan L262).
  - No `var`/`fvar`/`sysvar`: a wrong variable is noticed only when it changes a state number, possibly hundreds of ticks later, far from the cause.
  - No helper, explod or projectile state, only counts.
  - No record at all of `PalFX`, `AfterImage`, `PlaySnd` with `freqmul`, `Explod` parameters, which goal 2 names. These can never fail the diff.
  - Suggest: one record per entity (root and each helper by id), a hash of all variables, hitpause, movetype/statetype, targets, and an event log (sound group/index/channel/freqmul, explod created with parameters, palette effect set, hit landed with damage).
  - Accessors for position, velocity, facing and helper counts do not appear in any shipped Lua script; `debug.lua:184, 216, 223` shows life, power, anim, element, state, ctrl [read]. Not confirmable without Go source, not shown absent.

f. **"Diff the two frame-by-frame traces automatically in CI!" (plan L264).** The oracle opened an OpenGL context on a GPU when it ran here (`I/smoke.err.txt:3` [read]); no headless option appears in the scripts. Plan for golden traces recorded locally and compared in CI [inferred that hosted CI has no usable GPU].

g. **The environment must match from tick 0.** Characters read round state, screen edges, camera and stage through triggers (`M/docs/trigger.html` sections at 732, 773, 3077, 3104, 3261 [read]). Section 1.3 excludes screenpacks, yet the arena has to reproduce round start, intro timing, life and power settings and stage bounds exactly, or traces differ before the first input. Start comparison from a normalised point (both players in state 0 with control, fixed stage, fixed positions).

h. **Float comparison.** MUGEN floats are 32-bit (`M/docs/cns.html:1290-1295` [read]); GDScript floats are 64-bit [inferred]. Exact trace equality needs rounding to float32 at every store, or a stated tolerance and a rule for when a tolerated difference flips a comparison.

### F3. Two owners of the tick (section 7.1 against 7.4)

- Section 7.1 puts the loop in each character: "Runs on a fixed 60Hz accumulator inside `_physics_process(delta)`" (plan L282), then lists the whole tick down to hit resolution (plan L283). Section 7.4 says "`VibugenWorld` coordinates multi-character features" including "analytical CLSN collision resolution" (plan L389).
- If each character ticks itself, player 1 finishes state code, movement and hit detection before player 2 has run its state code, in scene-tree order. A fighting engine runs each phase across all players [inferred: only the per-player state pass is documented, `M/docs/cns.html:338-351`; the cross-player order is not in these folders and must be taken from the oracle].
- `SuperPause` and `Pause` freeze everyone but the caller [inferred], which already forces a single gate.
- **Fix:** the world owns the accumulator and calls the phases over one ordered list (players by slot, helpers by creation). Characters never tick themselves. A lazily created `__VibugenWorld` must then exist before the first tick and must not depend on where the user placed the characters in the tree; say what happens to it on scene change.
- The tick order in plan L283 also omits who runs which special states: helpers have no -3 or -2, and -1 only with key control; -3 is skipped while in another player's state (`M/docs/cns.html:335-337, 352-356` [read]). IKEMEN GO adds -4 and +1 (F2b). Plan L372 says helpers share the state registry but not these rules.

### F4. Goal 2 and goal 3 pull against each other, and the genre boundary has no interface (sections 1.1, 3, 7.5, 12.5)

- The platformer and beat 'em up columns redefine triggers: `Pos Y` becomes altitude over the current floor (plan L403), `enemynear` becomes "Nearest hostile node in configured Godot group" (plan L405). That is a different meaning for the same character code. The plan should say plainly: the 100% promise is for the fighting profile; other profiles ship a table of every trigger and controller whose meaning changed, in the docs and in the manifest.
- The table in 7.5 covers six concerns. Not covered, and each read by real characters:
  - Screen and camera: `BackEdgeDist`, `ScreenPos`, `CameraPos`, explods positioned relative to the screen (`M/docs/trigger.html:732, 773, 3104` [read]) with a free camera.
  - Round flow: `RoundState` (`trigger.html:3077`), intros, win poses, KO states, when control is first given, in a game with no rounds.
  - Scope of `SuperPause`, `Pause`, `EnvShake`, `BGPalFX` in a game whose other nodes are not vibugen.
  - Who owns life: the `max_health` export (plan L285) or the character's `[Data]`.
  - Ground states and ledges: state 0 is `physics = S` and has no fall check (`M/data/common1.cns:31-57` [read]); a grounded attack that slides off a platform has no MUGEN answer.
- **Suggestion:** one `VibugenEnvironment` interface that the runtime core calls for floor, bounds, screen rectangle, opponents, round state, pause scope and damage sink. The fighting environment is the faithful, oracle-tested one. The others are documented approximations. Until this interface is written, "~15–20%" (plan L398) is a guess.
- **Contradiction to remove:** Tier 2 contains a "Genre Profile Planner (Fighting | BeatEmUp | Platformer | Custom)" (plan L93) and `CompileOptions` carries the profile (plan L131), while 7.5 says "a single compiled character can even switch profiles or have its adapter swapped without recompiling" (plan L409). Choose the second: compiled output is genre-independent, and `--profile` only picks the adapter node written into the `.tscn`.
- `Pos Y` as altitude over the *current* floor jumps when an airborne character crosses a ledge, so any character that stores `Pos Y` or computes an arc from it breaks [inferred]. The other option (height relative to the take-off floor) has its own failure over pits. Neither is "seamlessly" (plan L403) right; the Milestone 1 spike should decide. Helpful fact: landing is engine-side (F1), so the environment can own it.

### F5. `execute_move` by state number bypasses the character's own rules (sections 7.1, 8.2, 12.7)

- A move's preconditions live in State -1, not in the state. Example: `M/chars/kfm/kfm.cmd:392-403` requires the command, `power >= 1000`, and standing with control or a hit-cancel from listed states; the target state's header has no such check (`M/chars/kfm/kfm.cns:3188-3196`) [read].
- So `char.execute_move(&"kamehameha")` (plan L293) implemented as a state change starts supers with no power, ground moves in the air, attacks during hitstun.
- The external AI mode would "suppress character's internal CMD/AI triggers and invoke semantic moves directly" (plan L557): State -1 also holds logic that is not input [inferred], so suppressing it breaks characters.
- **Suggestion:** the single control surface is the command. `press_command(&"TripleKFPalm")` asserts the named command for its buffer window and the character's State -1 decides. The manifest maps each move to its command name and the extracted preconditions, so an agent can ask `can_execute`. Player input, brawler shortcuts, enemy AI and tests all use it. Keep `force_state` as a named escape hatch.

### F6. `common1.cns` "once in shared runtime" (sections 5, 7.2, 7.3)

- Plan: "compiling `common1.cns` once in shared runtime" (plan L306), `common/common1_states.gd` (plan L332).
- **Licence.** Elecbyte's `data/` is sample content under Creative Commons Noncommercial (`M/readme.txt:535-539, 550-560` [read]). A compiled copy inside an MIT runtime that users ship in games carries that restriction [inferred legal reading]. The plan applies clean-room care to FightFX (plan L254) but not to common states. IKEMEN GO's `data/*.zss` are not named in `I/LICENSES.txt:39-87` [read]; their licence is unclear from here.
- **Per character.** `stcommon` is a per-character setting (`M/chars/kfm/kfm.def:20`); characters override common states (`M/chars/bola-v1.1/bola.def:20`, comment says overridden common1 states); `vegettob2` ships its own `prog/common1.cns` [read: file listing]. The registry must look in the character first and fall back to common, and the engine's special handling by state number (F1) must still apply to an overriding state.
- **Suggestion:** write clean-room common states as CNS in this repository, compile them with the compiler itself, validate them against the oracle, and offer `--common <path>`.

### F7. Expression rules in section 6.2 are partly wrong and partly missing (sections 6.2 item 4, 3.1)

- **Bottom is not 0.** Plan: "in MUGEN, invalid redirects evaluate to `0` and log a warning rather than crashing" (plan L248). Source: an invalid redirect returns bottom; bottom anywhere makes the whole expression bottom; only then does a condition treat it as 0 (`M/docs/cns.html:1681-1682, 1691-1699` [read]). The plan's own example, `enemy(1), life = 0`, shows the difference. If the redirected value becomes 0, it reads `0 = 0` and is true: a "dead opponent" trigger fires when there is no opponent. With bottom it is false. If instead the plan means the whole redirected comparison becomes 0, that case is right but `!(helper(5), stateno = 100)` is not: true with 0, false with bottom. Either reading of "evaluate to `0`" is wrong somewhere. Division by zero and `%` also give bottom (`cns.html:1335, 1340`); `IfElse`/`Cond` contain it (`cns.html:1717-1729`). `ExprIR` needs bottom as a value state, with a fast path where analysis proves it cannot occur. Whether IKEMEN GO keeps this rule must be probed by a fixture.
- **Nested redirects.** Plan: "including nested redirects" (plan L248). The MUGEN 1.1 documentation says chained redirection such as root-then-target is not supported (`cns.html:1683` [read]). Decide by the oracle and write it down.
- **Integers are 32-bit** (`cns.html:1290-1292`); int/int division truncates (`1330-1332`); `**` clamps on overflow (`1343-1348`); `:=` into an int variable truncates (`1395-1398`); bitwise operators on floats give bottom (`1368-1386`) [read]. GDScript ints are 64-bit [inferred]. The plan mentions only floats.
- **Evaluation inside `&&` and `||` is not established.** Plan: "preserving exact left-to-right short-circuit evaluation order" (plan L247) and "short-circuit normalization" (plan L116). The documents describe short-circuiting between trigger *lines* (`cns.html:1859-1875`), and to avoid a redirect warning they recommend a separate trigger line or `Cond`, never `&&` (`cns.html:1757-1780`). IKEMEN's ZSS header states that `&&` and `||` short-circuit as a property of ZSS (`I/data/common1.cns.zss:5`) [read]. Whether `0 && (var(1) := 2)` assigns in CNS is therefore open. It decides side effects and the random-number call order. Settle with a fixture before designing the lowering.
- **Float32 as a mode.** "`vibugen` provides float32-compatible comparison helpers (`approx_eq` / `f32`) when strict MUGEN parity mode is enabled" (plan L251). `approx_eq` is not what MUGEN documents: `=` is plain equality, with an int promoted to float when the types differ (`cns.html:1388-1392` [read]). And parity as an opt-in mode contradicts goal 2; make it the default.

### F8. Palette and shader design is too simple for the formats (section 6.1, 12.4)

- "Store each `.act` / SFFv2 palette bank as a tiny **256×1 RGBA PNG LUT** texture." (plan L229) assumes sprites share the selected palette. In SFFv2 a sprite can carry its own palette (`M/docs/sprmake2.html:343-350`), palettes are numbered entries with character palettes at 1,1 to 1,6 (`sprmake2.html:324-327`), and `RemapPal` redraws every sprite that uses a source palette with a destination palette, non-transitively, up to 8 mappings at once (`M/docs/sctrls.html:2607-2626`) [read]. The baker must record a palette id per sprite and which sprites follow the selected palette; `RemapPal` becomes a change of LUT binding per source palette. [SFFv1 has an equivalent shared-palette flag: inferred.]
- `AfterImage` has its own palette parameters (`palinvertall`, `palcontrast`, `palpostbright` and others, `sctrls.html:305-318`) and its own trans list (`sctrls.html:342`) [read]. They are not the `PalFX` maths of plan L232.
- Blend mode is fixed per material in Godot, not a uniform [inferred]. `Add`, `Sub` and alpha-weighted add need separate materials or shader variants, so "in ~40 lines of GLSL" (plan L554) with one shader does not hold.
- Index textures only work with nearest sampling and lossless import. Linear filtering, mipmaps or VRAM compression in the user's project corrupt indices [inferred]. Emit `.import` files with fixed settings and force nearest sampling in the shader.

### F9. "Dead-state elimination" is unsound here (section 3.1)

The plan itself cites "dynamic `ChangeState value = 1000 + var(30)*10`" (plan L277). States are also entered by other players (custom states) and by helpers started at a computed state. No analysis in the core can prove a state unreachable, and the saving is negligible. Drop it. Constant folding must use the arithmetic of F7.

### F10. No speed budget (sections 4.2, 7.2)

"**Fast** (native GDScript evaluation, no VM overhead)" (plan L306) is asserted. GDScript is itself interpreted [inferred]; the plan names web and mobile exports (plan L164) and "× 20 helpers" (plan L304); the oracle allows 56 helpers per player (`I/save/config.ini:110` [read]); a beat 'em up has several characters at once. Add a measured gate at Milestone 1: milliseconds per tick for `kfm` and for the heaviest benchmark character, desktop and web export, at 1, 2 and 6 instances.

### F11. Smaller points

- `vibugen verify` (8.5) will need the project's imports to exist before a headless run can load the atlases [inferred]; say which step creates them.
- In the manifest example, `suggested_enemy_attack_states` (plan L450) repeats the state-forcing of F5.
- Section 7.3 nests helpers and explods under the character node. If the game frees an enemy, its projectiles vanish mid-flight [inferred]. Put them under the world.

---

## 3. Exit gates that can pass while the goal is missed

- **M0** — "IKEMEN GO oracle produces deterministic JSON frame traces for `kfm` and synthetic fixtures" (plan L511).
  - Passes with `kfm`, which never calls `Random` (F2c), so nothing about random numbers is shown.
  - Does not say the traces come from a scripted input file (F2d), nor that they contain helpers and variables (F2e).
  - "synthetic fixtures" need an SFF/SND writer that no milestone builds (U15).
  - Require instead: scripted inputs in, trace out; two runs identical for a fixture that uses `Random`; per-entity records; the IKEMEN configuration recorded with each trace; the fixtures of F7 answered.
- **M1** — "plays a full 1v1 match" with "working movement, normals, specials" (plan L518). Judged by eye; passes with wrong frame data, wrong damage, wrong pushback. Require trace equality for `kfm` against `kfm` over scripted scenarios, the speed numbers of F10, and the platformer spike of D5.
- **M2** — "≥99% controller/trigger coverage matrix passing" (plan L523).
  - 99% is below the goal's 100%, and the missing 1% is unnamed; it could be `HitDef`.
  - A matrix cell means a controller has one passing test, not each parameter in each context (hitpause, custom state, helper, both `localcoord`s).
  - "run accurately in Godot without crashes or softlocks" is not trace equality.
  - Require: zero divergence for every benchmark character over scripted and seeded-random input runs of stated length; a parameter-level matrix; accepted deviations listed by name.
- **M3** — "immediately playable across all three example Godot games" (plan L529). No measurable property. Passes with one easy character, while throws on non-MUGEN victims stall and while the `Pos Y` remap breaks particular moves. Require scripted scenarios per profile (landing at three heights, walking off a ledge mid-attack, throwing a dummy, `SuperPause` with foreign nodes, six instances within the speed budget) on at least three benchmark characters, one with helpers and a custom-state throw.
- **M4** — "passes `vibugen verify` cleanly with zero manual edits" (plan L535). `verify` checks instantiation, 180 ticks, sample moves and absence of script errors (plan L468). It does not check that the enemy can hurt the player or be killed through the game's own health system, which is what was asked. One agent, one game, one character is an anecdote. Require an in-game assertion scenario and a success rate over several games, characters and agents.
- **M5** — no exit gate at all.
- **M6** — "proving zero IR refactors are needed for a second engine" (plan L542) is a hope, not a test, and it is the only evidence for goal 6 in the whole schedule. UE 5.9 cannot be checked here. See F1 for earlier evidence.

---

## 4. Statements about MUGEN and IKEMEN GO settled from the folders

| Plan statement | Result | Source [read] |
|---|---|---|
| `ifelse` evaluates both branches, `cond` only one (plan L249) | Confirmed | `M/docs/cns.html:1730-1742` |
| "MUGEN 1.1's `cond`" (plan L249) | Wrong version: added in 1.0 RC6 | `M/docs/history.html:607, 612` |
| Invalid redirects "evaluate to `0`" (plan L248) | Wrong as stated: they give bottom, which makes the whole expression bottom, and only a condition then reads it as 0 (F7) | `M/docs/cns.html:1681-1682, 1691-1714` |
| Nested redirects (plan L248) | Not supported in MUGEN 1.1 | `M/docs/cns.html:1683` |
| -3, then -2, then -1, then current state (plan L283) | Confirmed for players; exceptions for helpers and custom states missing from the plan | `M/docs/cns.html:335-356` |
| Rest of the tick order (plan L283) | Not in these folders | — |
| 32-bit floats (plan L251) | Confirmed; ints are 32-bit too | `M/docs/cns.html:1290-1295` |
| "Even official Elecbyte `kfm.cns`" has duplicate keys and typo parameters (plan L241-243) | Not supported: a text search of `M/chars/kfm` (`.cns`, `.cmd`, `.def`) finds no `lenght` or `qsgivepower`; the plan's examples are Bola's. In support, the oracle's log warns only about Bola and Axel (it does not list which characters it loaded) | `M/chars/bola-v1.0/PROG/normal.sts:1748` (`qsgivepower`); `M/chars/bola-v1.1/PROG/normal.sts:1856` (`Sn`); `I/smoke.err.txt:7-89` |
| Duplicate parameter: first or last wins (plan L242) | Not settled: the log warns but does not say which value is kept. Duplicate sprites, actions and statedefs: the first is kept | `I/smoke.err.txt:4-6, 12, 83` |
| `localcoord`, `AILevel`, `VictoryQuote` arrive in 1.0 (plan L49) | Confirmed | `M/docs/history.html:765-806` |
| AIR interpolation in 1.1 (plan L50) | Confirmed | `M/docs/history.html:179, 203` |
| `NotHitBy` `time` defaults to 1 (plan L47) | Confirmed | `M/docs/sctrls.html:2032` |
| `PlaySnd` has `freqmul` (plan L47, L558) | Confirmed; Bola uses it with expressions | `M/docs/sctrls.html:2318-2320`; `M/chars/bola-v1.1/PROG/hiper.sts:230` |
| `prog/hiper.sts:252 [Statedef 3020]`, xPAUSE, `MugenVersion = 04,14,2001` (plan L319, L523, L431) | Confirmed | `M/chars/bola-v1.1/PROG/hiper.sts:252, 512`; `bola.def:5` |
| `pal1`–`pal12` (plan L224) | Confirmed in use | `M/chars/bola-v1.1/bola.def:33-44` |
| IKEMEN GO v1.0.0, MIT, `kfm_zaxis`, ZSS (plan L51) | Confirmed | `I/smoke.err.txt:2`; `I/README.md:51`; `I/chars/kfm_zaxis/command.zss:145` |
| "full MUGEN 1.0/1.1 + WinMUGEN compatibility" (plan L51) | Overstated: not bug-for-bug by its own README | `I/README.md:11-13` |
| Lua runs every frame of a match (plan L262) | Confirmed | `I/save/config.ini:23-24`; `I/external/script/debug.lua:229-232` |
| All benchmark characters of plan L260 exist as text | Confirmed in both `chars` folders | directory listing |
| `Random` range | 0 to 999 | `M/docs/trigger.html:2962` |

---

## 5. Claims I could not check, and the ones I doubt

None of these can be checked from the sibling folders. Findings that rest on them are marked [inferred] above.

**Doubted:**
- `rugen-dev/rugen-engine` and `reu/rugen` (plan L58): two repositories under one name, described as one project with a specific crate layout. D1 should not lean on them.
- `juninmd/ultimate-mugen` and its module list (plan L59).
- "Official/mature Rust MCP crates (`rmcp`)" (plan L156).
- "Godot 4.7+ stable, compatible down to Godot 4.4+" (plan L162).
- "UE 5.9 Preview", "**Unreal MCP**, Unreal Assistant" (plan L491); UE6 "Early Access targeted late 2027" (plan L498); "mapping MUGEN trigger chains cleanly onto Verse's failable expressions" (plan L501).
- The example repositories, their licences, star counts and Godot versions (plan L479-480).
- "SDL_mixer (broke `freqmul`)" (plan L49) and that `pitch_scale` reproduces the DOS behaviour (plan L558).
- The estimates: "~75%" / "~25%" (plan L110), "80–85%" (plan L398), "~3,000–5,000-line" (plan L382), "~40 lines of GLSL" (plan L554), "~5ms" (plan L152).

**Not checkable but plausible:** the IKEMEN GO source file names (plan L57); `var(59)` as the usual legacy AI variable (plan L255); Godot's Y-down axis matching MUGEN's (plan L560).
