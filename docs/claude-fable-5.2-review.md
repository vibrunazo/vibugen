Round two, 2026-12-09

Reviewer: Claude Fable 5.2. Reviewed: `docs/vibugen-initial-plan.md` v0.3 and `spikes/s0` (not `spikes/s0/dump`).

Conventions:
- `IS/` = `../engines/ikemen-go-src/src/`, `I/` = `../engines/ikemen-go/`, `M/` = `../engines/mugen-1.1b1/mugen-1.1b1/`.
- **[read]** = read at the file and line given. **[inferred]** = reasoning from what was read, or from general knowledge of Godot or Go that these folders cannot confirm.
- Nothing was built or run. No web. No other review file was read. Findings are in order of importance.

---

## F1. The Godot runtime is several times larger than the plan's only number for it, and Milestone 1's gate needs most of it

Sections 3.1, 7.4, 11 (M1, M2).

The plan sizes the runtime once: 7.4 speaks of "the ~3,000–5,000-line MUGEN runtime". Its own 4.1 says the behaviour is "about 30,000 lines" of Go that "has to be rewritten in GDScript". Both cannot hold. What the source shows has to be carried, for MUGEN-format characters only [read, line spans counted]:

| Piece | Where | Size |
|---|---|---|
| Expression interpreter: one case per trigger opcode, each with its own scaling between the redirected character's and the caller's coordinate space | `IS/bytecode.go:1894-4440` | 2,550 lines, 958 `case OC_` |
| Controller `Run` methods, where every parameter default lives | `IS/bytecode.go:4891-15504` | 10,600 lines, 148 `Run` methods (IKEMEN-only ones included) |
| Hit resolution: `hitResultCheck`, `attrCheck`, player and projectile hit detection, push | `IS/char.go:10599-11717, 13432-14146` | about 1,800 lines |
| The character's tick: `actionPrepare`, `actionRun`, `actionFinish`, `update`, `tick` | `IS/char.go:11717-12877` | 1,160 lines |
| Command input: buffer and step matcher | `IS/input.go:673-1000, 2010-3000` | about 1,300 lines |
| Round flow, camera, system tick | `IS/system.go:2794-2979, 3274-3492`, `IS/camera.go:280-508` | about 630 lines |
| Animation stepping | `IS/anim.go` | part of 2,433 lines |

A port of the in-scope half of this is on the order of 12,000 to 18,000 lines of GDScript [inferred], three to four times 7.4's figure. That changes three things the plan decides from the small figure: script load time and web export size (7.2 measures load time only for generated states), the cost of the deferred `bundled` mode, and the Milestone 1 schedule.

**Milestone 1 is not a slice.** Its gate is trace equality for `kfm` on "movement, normals, specials, supers, guard, knockdown, throw". `kfm.cns`, `kfm.cmd` and `M/data/common1.cns` together use 46 of the 89 controller types [read: counted `type =` lines], and the scenarios need every engine system above: the command matcher, run order, guard, get-hit state entry, targets and `TargetBind`, `SuperPause` and `Pause`, `AfterImage`, `PalFX`, explods, round state, the camera (F7). Milestone 2 then adds the other 43 controllers and breadth. So M1 holds most of the parity risk and has one gate at its end.

Suggested: split M1 into gated steps, each with its own traces, in the order the engine itself layers them: (a) expressions, state runner and command matcher, with a synthetic character and no opponent; (b) movement, physics, camera and screen bounds; (c) hit resolution, guard and get-hit states; (d) targets and throws, pauses, effects. State the runtime's expected size in 7.4 from the table above, and keep a port map (runtime function, IKEMEN function, line span at v1.0.0) from the first file on: it is what makes 12.12's "adopted on purpose" possible, since a newer IKEMEN GO changes behaviour code that was ported by hand, and regenerating traces only tells you that something changed, not where.

## F2. The lifted tree drops semantics the bytecode has: two cases found by reading, both from one rule the tree shape hides

Sections 4.1 (limits of the spike), 6.2 item 4, 7.2. `spikes/s0/driver/s0_lift.go`.

**The rule.** In IKEMEN GO's interpreter a redirect does not open a scope. It changes the current character for the next opcode only: a redirect opcode sets `c` and `continue`s (`IS/bytecode.go:1929-1938`), every other opcode falls through to `c = oc` (`:2393`). `OC_nordrun` also `continue`s, so argument blocks keep the redirect alive (`:2033-2037`); `OC_run` evaluates a whole block in the redirected character (`:2029-2032`) [read]. The lifter models a redirect as a node with a `Body` subtree (`s0_lift.go:16, 241-264`), which reads as "everything inside runs in the other character".

1. **`OC_rdreset` is dropped.** For `abs`, `exp`, `ln`, `cos`, `sin`, `tan`, `acos`, `asin`, `atan`, `floor`, `ceil` (all through `mathFunc`, `IS/compiler.go:1193-1204, 4090-4160`) and for `ifelse`, `log`, `max`, `min`, `randomrange`, `round`, `clamp`, `atan2`, `lerp` (`:1709-1711, 4120, 4187, 4217, 4246, 4272, 4309, 4341, 4393`), the compiler emits `OC_rdreset` as the first opcode of the redirect's block. It is a no-op that uses up the redirect (`IS/bytecode.go:2027-2028`). So `enemy, ifelse(life > 500, 1, 0)` and `enemy, abs(vel x)` read the **caller's** `life` and `vel x`, while `enemy, cond(life > 500, 1, 0)` reads the enemy's (`IS/compiler.go:1770-1773`). The generated table gives `rdreset` no stack effect (`s0_optable.go:37`), the lifter pushes nothing for it, and the tree says the enemy's. No use of this shape exists in the twelve character folders under `M/chars` (regex search, 0 hits), so it is rare [read; what the engine does with it is derived from the code, not run].
2. **`OC_jsf8` is dropped, and this one is common.** `AnimElem = N` compiles to `animelemtime(N)`, then `OC_jsf8` over the comparison (`IS/compiler.go:3998-4018`). The comparison is a plain one: the bare form emits `0` and `OC_eq`, and `AnimElem = N, >= 0` emits the number and `OC_ge` (`IS/compiler.go:1020-1048, 1081-1096`); only the bracket form uses a range opcode, which would keep undefined by itself (`:1052-1077`). `animElemTime` returns undefined when the current animation has no element N (`IS/char.go:5245-5250`), and `jsf8` then skips the comparison so the result stays undefined, which a trigger reads as false (`IS/bytecode.go:1899-1908`). The lifter skips the operand and "the tree keeps both" (`s0_lift.go:152-155`). Because IKEMEN GO's `=` reads undefined as 0 (F3), code generated from that tree makes `AnimElem = 7` **true on every tick** of an animation with fewer than 7 elements, where IKEMEN GO gives false [each step read; the conclusion is derived from them, not run].

Both would be caught by the check 4.1 already names ("no automatic check yet that a tree holds everything its bytecode did"): re-encode the tree and compare bytes. Suggested: make that round-trip check a Milestone 0 exit condition over all eight characters and the nine ZSS files, not a task; give the IR three explicit node kinds (redirect applied to one trigger, evaluate-in-caller, undefined-guard); and write the one-opcode rule into `ir-spec.md`, because it also decides the two cases the plan leaves to a fixture (F12, nested redirects).

## F3. The value model in 6.2 is not IKEMEN GO's; the source settles it, and the plan's own example comes out the other way

Sections 6.2 item 4, 3.1 (IR row), 12.13.

6.2 says "So `enemy(1), life = 0` is **false** when there is no second enemy, not true", then that each operator "has to be read". Read [all read, `IS/bytecode.go`]:

- A value is a tag plus a `float64` (`:1086-1089`). Tags, in order: none, float, int, **bool**, undefined (`:77-82`). Binary operators pick float arithmetic when the lower tag of the two is float, otherwise int (`:1470`).
- Undefined reads as 0 in `ToF`, `ToI`, and false in `ToB` (`:1099-1126`). `+ - * / % **`, the six comparisons, `& ^ |`, `&& ^^ ||`, unary minus and `~` do not test for it (`:1346-1366, 1384-1668`; the tests are commented out).
- So `enemy(1), life = 0` with no second enemy is `eq(undefined, 0)`: lower tag int, `0 == 0`, **true** (`:1584-1590`, and `IS/char.go:5100-5120` for the nil that pushes undefined). This is derived by reading each step, not run; it overturns a row all of round one agreed on, so it deserves the first Milestone 0 fixture. The round-one correction (record 1.3, first row) was right about Elecbyte's documentation and is wrong for the target the user then chose.
- What keeps undefined: `!` (`:1368-1377`), range checks (`:1538-1542`), `abs`, the trig functions, `floor`, `ceil`, `max`, `min`, `clamp`, `round`, `atan2`, `lerp`, `randomrange` (`:1677-1884`). What makes it: an invalid redirect, `/ 0` and `% 0` (`:1439-1442, 1457-1459`), `ln` and `log` of a non-positive number, a NaN float (`:1138-1141`), a missing animation element.
- Storing undefined stores 0: `var(n) := x` takes `ToI()` (`:2402-2405`), and controller parameters go through `evalI`/`evalF`.
- `max`, `min` and `clamp` always return a float, even for two ints (`:1790-1812`). Comparisons return the bool tag, and bool with bool in arithmetic takes the int path.
- Float arithmetic rounds to 32 bits **after every operation**, not on store: `v1.SetF(v1.ToF() + v2.ToF())` (`:1470-1471`). The math functions compute in 64 bits from the stored value and round once (`:1688-1760`).
- Variable indices are not limited to 0..59: `c.cnsvar[i] = v // Create or update the key` (`IS/char.go:8104-8112`).

Consequences the plan does not draw. (1) "Bottom" as a third kind of value that spreads is the wrong IR design here; the IR needs a nullable result on the few producers and keepers listed above, and plain numbers everywhere else, which is cheaper to generate and faster in GDScript. (2) "Generated code rounds to 32 bits on every store" (6.2) is not enough: `a + b + c` must round twice. (3) "Strongly-typed expression tree" (3.1) is not what the bytecode gives: types are run-time tags, so static typing needs an inference pass with a result-type table per opcode, which `spikes/s0/gen` does not produce yet (it reads stack effects; the result type is as readable from the `PushI`/`PushF`/`PushB` calls). (4) The `ikemen-vs-mugen.md` entry for `Cond` should say which branch: an undefined condition takes the **false** branch, the third argument (`IS/compiler.go:1751-1769`); "the second option" in 6.2 reads as the first value.

## F4. Trace equality needs bit-exact 32-bit floats in GDScript, and nothing measures what that costs

Sections 6.2 (floating point), 7.2 (benchmark), 11 (M1), goal 2 ("equals").

Positions and velocities are `float32` and are integrated in `float32` (`IS/char.go:9825-9831`: `c.oldPos[0]+c.vel[0]*c.facing+pushDist`) [read]. GDScript's `float` is 64-bit and has no 32-bit rounding built in; the candidates (a `PackedFloat32Array` round trip, or doing the arithmetic in `Vector2`/`Vector3` components, which are 32-bit only in standard builds) are each a call or an allocation per operation [inferred]. A tolerance instead of equality does not work: a state changes on `Pos Y >= 0` or `Vel Y > 0`, so the first one-ulp drift becomes a one-tick difference and then a different state.

This applies to the hand-written runtime as much as to generated expressions: every physics line ported from `char.go` needs the rounding, and one missed line is a divergence only a long trace finds. IKEMEN GO's own developers keep positions out of their rollback checksum with the comment "These might add float operation errors" (`IS/rollback.go:892-894`) [read], and Go may fuse `x*y + z` into one operation on arm64 but not on amd64 [inferred], so a golden trace must record the oracle's OS and architecture.

Suggested: add to the Milestone 1 benchmark (7.2) the cost of 32-bit rounding per operation, in generated code and in the runtime's integrator, on desktop and web, since it can decide "generated code or a data interpreter" and the speed budget on its own. State in 6.3 that floats are compared as 32-bit patterns. Give the runtime one rounding helper and a lint that fails on a bare float operator in `core/` and `collision/`.

## F5. Driving the oracle: what the source gives, and what it does not

Sections 6.3 ("Driving it is unproven"), 11 (M0), 13 (first open question).

**Scripted inputs and a fixed seed, with no patch: a written replay file.** 6.3 lists "recorded replays" second and treats the seed as unsolved. From the source [read]:
- A player's input comes from one of five places, in this order: AI, replay file, netplay, rollback, local keys (`IS/input.go:2675-2712`). `AssertInput` is OR-ed on top afterwards and can only add presses (`IS/input.go:2745-2760`).
- The replay format is small and writable by a tool: a magic and JSON header (`IS/netplay.go:935-954`), then a sync marker holding **the random seed** and the pre-match time (`:999-1007`), then one record per controller per frame of 2 bytes of button bits and 6 axis bytes (`:26-27, 100-108`).
- Playback applies the seed: `ReplayFile.Synchronize` calls `Srand(seed)` (`:1143-1158`). The generator is the Park-Miller one (`IS/common.go:30-41`). Lua reaches all of it: `enterReplay(path)` (`IS/script.go:2537-2560`) and `synchronize()` (`:7008-7022`).
- The engine runs any Lua file as its entry script: `DoFile(sys.cfg.Config.System)` (`IS/main.go:201`, `I/save/config.ini:142`). So the pinned configuration can name `oracle/driver/main.lua`, which calls `enterReplay`, `synchronize`, `loadStart` and `game()` as the stock quick-match path does (`I/external/script/main.lua:1158-1162`), and avoids the stock script's early exit that record 1.3 found.

So `vibugen` can write replay files from input scripts, seed included, and stock IKEMEN GO plays them. To prove in M0, not settled by reading: that the header's sync settings are accepted (`IS/netplay.go:1701-1722`), and which tick the first record lands on (records are consumed during menus and loading too; the format has a second sync marker for this, `:1128-1141, 1162-1171`).

**One record per tick for every entity: Lua can read it, with three limits.**
- The hook runs once per tick, after that tick's states, collision and camera at normal speed: `uiAction` runs the configured Lua only when `uiTick()` holds (`IS/system.go:2981-2984, 3000-3008`), after `action()` (`:4103-4106`).
- Every entity is reachable: `player(n)`, `helperIndex(n)`, `playerId(id)`, `target`, `stateOwner` set the character the trigger functions read (`IS/script.go:7829-7986`); `projVar(id, idx, name)` and `explodVar(id, idx, name)` read by index (`:10199, 8638`); `var`, `fVar`, `sysVar`, `hitPauseTime`, `moveType`, `stateType`, `ctrl`, `animElemNo`, `getHitVar`, `hitDefVar`, `runOrder`, `soundVar` are all registered (`:8547-10927`).
- Limit 1: `posX` is `pos - camera` computed in `float32` (`IS/script.go:10099-10101`), so world X cannot be recovered exactly. Compare the camera-relative value and `cameraPosX` as two fields.
- Limit 2: events are not observable. No hook for a sound played, a hit landed or a `PalFX` started was found among the 553 registered Lua functions (searched by name); only state can be polled. The event log of 6.3 needs a patch, or has to be derived from state changes (`soundVar` per channel, `hitCount`, `numExplod`).
- Limit 3: the tick and the loop iteration separate whenever game speed is not 1. During KO slowdown (`slow.speed = 0.25`, `I/data/fight.def:3079-3081`; `IS/system.go:2925-2939`) the states run in one iteration and that tick's collision three iterations later (`:2597-2607, 2626-2645`), so Lua samples mid-tick, and a replay record is consumed per iteration, not per tick (`:1000-1006`). `-speedtest` breaks replays the other way (ticks without `update()`, `:4124-4129`). The pinned configuration has to hold speed at 1: `GameSpeed = 0`, `Framerate = 60`, and KO slowdown off. [The loop code is read; what it does to a Lua sample and to a replay record is inferred from it.]

**What cannot be had from stock:** a headless run. The only renderers are OpenGL 3.3 and Vulkan 1.3 (`IS/util_desktop.go:60-72`); the flags are `-nosound`, `-nojoy`, `-windowed` (`IS/main.go:234-241`) [read].

**AI must be off for both players.** An AI player draws from the same generator every tick (`IS/char.go:13247-13251`, `IS/input.go:1893-1904`), so scenarios need both players as humans fed by the replay.

**A route the plan does not list: cut the engine the way S0 cut the compiler.** S0's tool keeps what a `main` reaches and stubs named function bodies. Pointed at a `main` that runs the match loop with the renderers, audio and window stubbed, it would give a headless IKEMEN GO built from IKEMEN GO's own behaviour code: not the "third copy of behaviour" that 3.1 rejects, runnable in CI, with inputs, seed, a per-tick dump of every entity (`IS/state.go:494-545` already prints most of the trace fields per character) and events at the call sites [inferred: not attempted; record 1.10 counts 240 rendering references in the behaviour files]. It would be checked against stock through the Lua trace above on a handful of scenarios. Suggested order for M0: replay plus Lua on stock first (it is the reference users run), the cut build second and in parallel, because stock can never run in CI and can never give events.

## F6. The tick order in 7.1 is Elecbyte's; IKEMEN GO's differs in four places the source settles

Sections 7.1, 5 (`tick-spec.md`).

7.1 says the order across players is "taken from IKEMEN GO's source and from oracle fixtures". It can be written now [all read]:

1. **The order across entities is not fixed.** 7.1: "the world runs every phase over all entities in a fixed order". IKEMEN GO re-sorts every tick: attackers (move type A) first, then idle players, other players, idle helpers, other helpers, ties by id (`IS/char.go:13322-13372`). Helpers created during the tick are appended and run their states in the same tick, without the prepare phase (`:13389-13394`, `:3497`).
2. **Phases, for all entities at once:** round state, stage, pause timers, then `commandUpdate` for everyone, `actionPrepare` for everyone, `actionRun` for everyone, `actionFinish` for everyone (`IS/char.go:13376-13400`); then `update` and projectiles; then hit and push detection for everyone; then camera, screen bounds, explods (`IS/system.go:2806-2921`). It is not "for a player: states, then physics, then collision".
3. **Per character:** state -4 (IKEMEN's, even when paused), -3, -2, -1, the buffered state change, the current state, the guard flag and the hard-coded change to state 120, state +1, then hard-coded transitions (5110 to 5120, 140 to 0/11/51, landing to 52), position update, `time++` (`IS/char.go:11922-12035`).
4. **Helpers.** 7.1 gives Elecbyte's rule ("helpers have no `-3` or `-2`"). IKEMEN GO runs -3 and -2 for a helper created with `helpertype = player` (`IS/char.go:11933-11946`; `isPlayerType` at `:5573-5575` tests `helperType == 2`, which is "player" by `:3331` and `IS/compiler_functions.go:644`). One for `ikemen-vs-mugen.md`; it changes what a player-type helper's variables do.

Also from the same code: an asserted input lands one tick late, since `inputFlag` is cleared in `actionPrepare`, after `commandUpdate` has read it (`IS/char.go:11837`); and auto-turn is tied to state numbers 0, 11, 20 and 52 inside `commandUpdate` (`:13261-13265`).

## F7. Fighting parity needs a camera, a stage, a round system and the common data files in Milestone 1; the plan has them in Milestone 5 or nowhere

Sections 6.3 (pinned configuration), 7.5, 11 (M1, M5), 13 D7.

- `Pos X` is camera-relative: `c.pos[0]*... - sys.cam.Pos[0]/oc.localscl` (`IS/bytecode.go:2307-2308`). Every character is clamped each tick to limits computed from the camera (`IS/system.go:2812-2823, 2906-2918`; `IS/char.go:10031-10050`), and `BackEdgeDist`, `FrontEdgeDist`, `ScreenPos` read the same limits (`IS/char.go:5313-5318, 5451-5456, 6119-6121`). The camera follows both players with tension and vertical follow (`IS/camera.go:280-508`) and its X is quantised to a quarter pixel (`IS/system.go:2901-2905`) [read]. So a trace cannot match without IKEMEN GO's camera and the oracle stage's `[Camera]`, `[PlayerInfo]`, `[Bound]`, `zoffset` and `localcoord` (`I/stages/stage0-720.def:15-112`). 7.5's "Flat 2D stage (`floor_y = 0`), stage left/right walls" is not enough, and `StageIR` is Milestone 5.
- Round flow is engine code the characters see: `RoundState`, control handed over at fight start, win and lose states, KO slowdown (`IS/system.go:3274-3492`), with timings from `I/data/fight.def:2959-3085`. 6.3's "normalised point" is hard to place mid-round: state 5900 runs at round start, resets the variables and enters the intro (`M/data/common1.cns:2038-2065`), and whatever the intro states set is hidden state at any later point. The safe start is round start on both sides, which means the Godot side runs the round system.
- The pinned configuration names `ButtonAssist`, `SOCDResolution`, `RedLife` and the ZSS list. The reference is also `data/common.const` (power gained per hit, the `Default.Enable.Dizzy`/`GuardBreak` switches, `Input.PauseOnHitPause`; `I/data/common.const`, read by `IS/char.go:3967` and `:13290`), `data/common.cmd` (compiled into every character, `IS/compiler.go:8189`), `data/common.air`, the `Fx` packs, `fight.def`, the motif and the stage.

Suggested [inferred]: 6.3 lists every file the oracle loads as part of the pin, with hashes in each trace. M1 gets a line for the camera, stage metadata and round flow of the fighting adapter (metadata only, no backgrounds). 4.1's Milestone 0 task "the configuration's common files" is widened to constants and commands, since the spike's driver passes "an empty constants table".

## F8. Random numbers: fixing the seed is half; the Godot side must make the same draws in the same order

Sections 6.3 ("Random numbers"), 12.11.

`Random` is `Rand(0, 999)` on the engine's one generator (`IS/bytecode.go:2327-2328`). The engine draws from the same generator outside triggers, in gameplay code: which side wins a simultaneous throw (`IS/char.go:10777-10781`), how much a button press shortens lie-down time (`:12668`), which target `keepone` keeps (`:8619-8623`), and there are 12 call sites in `IS/bytecode.go`, the `Random` trigger among them [read; the 12 were counted, not each opened]. The Godot runtime must port the generator (`IS/common.go:30-66`, four functions with different rounding) and make each of these draws at the same point of the tick, or every later `Random` differs. Add the generator state to the trace record: it turns "a difference appeared 400 ticks later" into "an extra draw happened on tick N".

## F9. Where an exit gate can pass with its goal unmet

Section 11. Every row is inferred from the gate's wording; the source facts behind a row are in the finding it names.

| Gate | Passes while | Suggested |
|---|---|---|
| **M0** "Scripted inputs go into IKEMEN GO and a trace comes out" | The trace holds one player. Nothing requires the fields of 6.3 for helpers and projectiles, both players scripted, or proof that a record is one whole tick (F5, limit 3) | Name the two probes of 6.3 in the gate, and require every field of 6.3's trace for a helper and a projectile, or a written list of what needs a patch |
| **M0** "Every question above has a recorded answer" | The three open problems of 6.3 are only "recorded". An answer of "port `system.zss` by hand later" passes | Require that the pinned configuration loads no IKEMEN-only state code, or that its counterpart already runs (F10 shows this is reachable) |
| **M0**, missing | Nothing checks that the cut compiler and the engine compile a character to the same bytes. 4.1's "By construction: the same code as the target" holds only if the inputs are the same, and 4.1 lists three that are not | Add the round-trip check of F2 and, once a cut or patched engine exists, a byte comparison of compiled states for the eight characters |
| **M1** "Trace equality ... run locally" | Equality on a few hand-written scenarios, on Elecbyte's `kfm`, whose traces are not stored. Nobody else can re-run the evidence, and hidden state the trace does not hold (juggle points, `HitBy` slots, bind state, `AssertSpecial` flags, the generator) can be wrong without showing | Add the project's own character and Bola to M1's gate, with stored traces in CI. Report coverage with every trace set: states entered and controllers fired out of the character's totals (every controller has a file and line, so this is cheap on the Godot side) |
| **M1** "The speed measurements are recorded against the budget" | Any measurement passes; the plan never states the budget, and "Generated code stays unless it loses" (7.2) has no definition of losing | State the budget in milliseconds per tick before measuring, and what happens when it is missed |
| **M2** "No unexplained trace difference" | Any difference with a sentence beside it passes. The scenario set per character is not defined, so three short scripts per character pass | Count explained differences per character in the gate's report. Add soak scenarios: seeded random raw inputs for both players over tens of thousands of ticks, which the replay route makes free (F5), and a coverage floor per benchmark character |
| **M2** "The parity matrix is complete at parameter level" | It is a document. A row can say "done" with no trace behind it | Each row names the fixture that exercises it. Seed the rows from IKEMEN GO's own parameter table filtered to scope, since defaults live in its `Run` code, and add rows for what is neither controller nor trigger: command matching, run order, push, auto-turn, guard, get-hit entry, round flow, camera |
| **M2** "each is closed or accepted" (common states) | Everything can be accepted. The comparison only sees the states the chosen inputs reach | Require the comparison to enter every common state and every `HitDef` animation type and ground type |
| **M4** "with the success rate reported" | Any rate passes, beside "zero manual edits" | A threshold |
| **M6** "any change is counted and listed" | Any count passes. And the IR carries little of the behaviour (F11), so an unchanged IR says little about goal 6 | Report the second runtime's size and porting time against the first: that is the measure of what was reused |

Goal 3 promises parity for "1v1 / Simul / Turns". No gate has a team-mode scenario, and Turns life recovery lives in `system.zss` (`I/data/system.zss:49-75`) [read]. Either the gates gain Simul and Turns scenarios or the promise is 1v1 until they do.

## F10. The user's "our own, following IKEMEN" (D9): three consequences, and two of the open problems close

Sections 1.3, 6.3 (open problem), 7.2, 13 D9.

1. **IKEMEN GO's `common1.cns.zss` is a translation of Elecbyte's file.** Record 1.10 leaves open whether the file was translated from Elecbyte's. The text says it was: 51 of the 80 distinct comment lines of `M/data/common1.cns` appear word for word among the 73 distinct comment lines of `I/data/common1.cns.zss` ("Air get-hit (fall recovery on ground; still falling)", "Jump Down (empty state for compatibility)", and so on) [the overlap is read, compared by script; that it means translation is my inference]. So writing ours "to behave as IKEMEN GO's do" by reading either file has the same origin. Whether that matters under Elecbyte's licence is a legal question [inferred]; the plan should say what "own" means in practice: written from the trace comparison and the documentation, by someone who does not copy the text of either file.
2. **Open problem (2), the `mugenVersion(major)` branches, needs no scope exception.** The six branches are in the fall and lie-down states (`I/data/common1.cns.zss:721-946`). `vibugen` knows the character's `mugenversion` at compile time and already resolves common states per character (7.2), so it ships two variants of those states and picks one; the oracle is given the matching file. No trigger outside the 127 is needed [inferred from the plan's own design].
3. **Open problem (1): `system.zss` can be dropped for characters in scope.** 6.3 says it "cannot simply be dropped, because it does the get-hit x acceleration". That code adds `getHitVar(xAccel)` (`I/data/system.zss:10-11`), and `xaccel` is not a MUGEN parameter (no occurrence in `M/docs/sctrls.html`, where `yaccel` has two) and defaults to 0 (`IS/char.go:748`, copied at `:11071`), so for a MUGEN `HitDef` it adds nothing [read, not run]. What dropping the file does change: no ground dust explods (`system.zss:32-38`, `IS/char.go:9314-9338`; they count in `NumExplod`), no z velocity, no Turns life recovery. The other eight add IKEMEN mechanics (dizzy, guard break, score, tag, training) switched by `common.const`, so an empty `States` list is the MUGEN-like pin, to confirm by one run.
4. **Our CNS and their ZSS evaluate `&&` differently.** In CNS controllers both sides run; in ZSS they short-circuit (`IS/compiler.go:5692-5695, 5738-5740`; `I/data/common1.cns.zss:5`). The ours-against-stock comparison of 6.3 will show differences from this alone wherever a `:=` or `Random` sits on the right of `&&`.

## F11. What the IR does and does not carry, for readable GDScript and for a second engine

Sections 3.1, 3.2, 4.1, 7.2, 11 (M6). The cited code is read; each suggestion and each "therefore" is inferred.

- **The IR vocabulary should not be IKEMEN GO's opcode set.** 4.1: "Lifted from IKEMEN GO's bytecode and shaped by it". The 956 opcodes are an internal encoding (families `ex_`, `ex2_`, `ex3_`, `const_`, `st_`) that changes between releases. Suggested: `compiler/cns` maps opcodes to `vibugen`'s own trigger names and node kinds, the map is generated and reviewed like the other tables, and nothing after that package sees an opcode. Then a new IKEMEN GO release changes the map, not both backends.
- **In-scope source arrives as out-of-scope opcodes.** `AnimElem` becomes `animelemtime` (`IS/compiler.go:3998-4018`) and `ProjHit1234 = 1` becomes `projhittime` (`:5236-5306`). The report of uses "outside the 89 and 127" (6.2 item 3) therefore cannot be computed from the lifted form; it has to be taken at the token, which is a fifth patch to the compiler. The boundary is also finer than 89 and 127: IKEMEN GO adds parameters to MUGEN's controllers (`PlaySnd` alone gains `priority`, `loopstart`, `loopend`, `startposition`, `loopcount`, `stopongethit`, `stoponchangestate`, `IS/bytecode.go:5148-5163`; none of the seven is in `M/docs/sctrls.html`) and arguments to its redirects (`helper(id, index)`, `IS/compiler.go:1553-1568`) [read].
- **"command DFA" (3.1, IR row) contradicts the target.** IKEMEN GO matches commands with a step matcher that has its own buffering rules and compatibility quirks (`IS/input.go:2361-2632`; `ApplyBackwardCompatibility` is applied at compile time, `IS/compiler.go:8332-8335`). The IR should carry IKEMEN GO's compiled command steps as they are, and the runtime port the matcher; a DFA built by `vibugen` is a second implementation of the part of the engine that decides whether a move comes out.
- **Readability.** Triggers arrive as one expression, and a controller whose triggers fold to constant false is dropped (`IS/compiler.go:7016-7082`). 7.2's "comments mapping back to original `.sts` lines" is then one line per controller. The compiler knows the line of every trigger and parameter as it parses (`c.i`); one more patch of the kind `patch.py` already makes can keep each line's number and raw text, so the generator can print the author's own trigger lines above the code it emits. That is the cheapest readability gain available.
- **Warnings are strings.** Unknown parameters are found and reported only as text through `LogMessage` (`IS/compiler.go:6032-6053`), as are duplicates (`:5998-6005`), at 21 call sites in the two compiler files. The "structured warning" of 6.2 item 3 needs a patch at those sites. An unknown controller type is a hard error that ends the compile (`:6889-6891`), so `--permissive` has no reference behaviour: IKEMEN GO does not load that character.
- **The copied compiler is global state.** It writes `sys.cgi[pn]` and `sys.stringPool[pn]` (`IS/compiler.go:8151-8156, 8341`). One compile per process, or serialised; tests cannot run compiles in parallel. Worth one line in 4.1.
- **For a second engine,** the IR holds the program, not the meaning: no defaults, no controller semantics, no trigger scaling. D8 accepts that. The plan should then stop describing the frontend, IR and asset pipeline as what makes the design multi-engine (goal 6, section 3 opening); what a second engine reuses is mostly the tick specification, the traces and the port map of F1.

## F12. Things the plan marks "to confirm" that the source already settles

Sections 6.2, 11 (M0 fixtures), 12.13, 13 (second table). All [read]; "not run" still applies, but each fixture can now assert a known answer.

| Plan's open point | Answer in source |
|---|---|
| Which value wins when a controller repeats a parameter | The first, and the second never reaches the bytecode: the parser skips the line before compiling it (`IS/compiler.go:5998-6005`). There is nothing left to differ at run time |
| `&&` and `\|\|` at run time | Both operands are on the stack before `OC_bland`/`OC_blor` runs (`IS/bytecode.go:2111-2119, 1644-1662`); the interpreter cannot skip one. Chosen by `c.block != nil` at compile time (`IS/compiler.go:5692-5695`) |
| What a nested redirect evaluates to | The chain, left to right: `root,target,life` is the life of the root's target. The first redirect survives the argument block of the second because `OC_nordrun` does not reset it (`IS/bytecode.go:2033-2037`; `IS/compiler.go:1543-1595`). If any link is invalid the result is undefined (`IS/bytecode.go:1936-1938`) |
| Arguments inside a redirect | Evaluated in the **caller**: `enemy, var(var(1))` reads the caller's `var(1)`, and in `helper(5), var(2) := life` the `life` is the caller's (`IS/compiler.go:1123-1127, 1300-1304`) |
| That a supplied `common1.cns` is the one that runs | Yes: the named file is looked for beside the character, in the working folder, in the motif folder, then `data/`, and only if none exists is `<name>.zss` tried (`IS/compiler.go:6741-6766, 8358-8362`). A character's own states win over common ones because the first definition is kept (`:7110-7113`) |
| What `freqmul` does | Clamped to 0.01..5 (`IS/bytecode.go:5144-5145`) and applied by resampling, so pitch and length change together (`IS/sound.go:1034-1036`). Godot's `pitch_scale` does the same [inferred] |
| `ifelse` eager, `cond` lazy | Confirmed (`IS/compiler.go:1709-1718, 1754-1773`; `IS/bytecode.go:2145-2153`) |
| `:=` precedence | The right side is parsed at equality level (`c.expEqne`, `IS/compiler.go:1293`): `var(1) := a = b` assigns the comparison, and `&`, `&&` end it |
| IKEMEN GO's float width (6.2, last bullet) | 32-bit per operation (F3) |
| IKEMEN GO's `PalFX` order (6.1) | Invert, then colour (grey mix), then add, then multiply: `(c + add) * mul`, the same as Elecbyte's (`IS/image.go:157-170` for palettes, `IS/shaders/sprite.frag.glsl:109-123` for true colour). A negative add is applied as a saturating subtract before the multiply (`IS/image.go:146-150, 164-165`) |
| That each SFF v2 sprite names its palette (6.1; record: read by reviewers only) | Yes: the v2 sprite header ends with a palette index (`IS/image.go:1146-1150`) |

## F13. Smaller consequences of settled decisions

- **D1, D8: the MIT notice ships in the user's game.** 4.1's cost row says "its MIT notice ships with the tool". The Godot runtime is ported line by line from `char.go` and `bytecode.go`, so the notice belongs in `res://vibugen_runtime/` and every game built with it carries it [inferred: licence reading]. Goal 4 and 7.3 should show the file.
- **D6 [inferred]: stock IKEMEN GO is not the reference; a configuration nobody else runs is.** A user who compares a compiled character with their own IKEMEN GO install will see differences from button assist, dizzy, guard break and dust. `ikemen-vs-mugen.md` has a sibling to write: what the pin turns off.
- **D7: `execute_move` and the input path.** 7.1 has the facade assert commands or raw inputs. IKEMEN GO reads inputs once per tick, before any state runs (`IS/char.go:13376-13383`), and its own `AssertInput` lands a tick late and can only add presses (F5, F6). The facade should inject where IKEMEN GO reads, and its contract should say on which tick a move asserted now can start [code read; the suggestion is inferred].
- **D9 and 7.2: "about 50 states of work".** Elecbyte's file has 51 `Statedef`s and IKEMEN GO's 53 [read: counted]. The work is those plus the ours-against-stock comparison for each get-hit path, which is the larger part [inferred].

## F14. Points from round one

- **Taken wrongly:** record 1.3's first row and 1.4's value model (bottom spreads; `enemy(1), life = 0` is false). Right for MUGEN, wrong for IKEMEN GO (F3). 6.2 half-corrects it and keeps the example.
- **Taken wrongly:** record 1.4's row on the world tick, where it says the phases run over all entities in a fixed order. The order is re-sorted each tick (F6).
- **Not taken, worth another look:** Deepseek's Go fork of the oracle (record 1.6). It was refused because its two premises were open. One is now closed against stock: there is no headless mode and no event stream (F5). The cut build of F5 is that proposal at a lower cost than a fork, because S0 built the tool.
- **Not taken, still right not to take:** the reference interpreter over the IR (D8). With a headless cut of IKEMEN GO itself there is even less reason for it.
