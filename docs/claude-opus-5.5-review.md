Round two, 2026-12-09

Reviewer: Claude Opus 5.5. Shorthand: `plan:N` is a line of docs/vibugen-initial-plan.md as it is now; `S/` is ../engines/ikemen-go-src/src/ (tag v1.0.0); `I/` is ../engines/ikemen-go/; `M/` is ../engines/mugen-1.1b1/mugen-1.1b1/; `s0/` is spikes/s0/. **[read]** means checked in that source; **[inferred]** means reasoning, or a claim about Godot that these folders cannot settle. Nothing was built or run.

---

## 1. The value model in 6.2 is still Elecbyte's, and IKEMEN GO's differs in ways that change results

**Where:** 6.2 item 4 (plan:288, 294), 7.2 (plan:386), the IR row of 3.1 (plan:125). **Status:** read, except where marked.

- **Undefined does not spread through comparisons or logic either, so the plan's own example comes out the other way.** `enemy(1), life = 0` compiles to the redirect around the bare value `life` (S/compiler.go:1535-1540), followed by `=` outside it (S/compiler.go:5595-5656). With no second enemy the redirect pushes undefined (S/bytecode.go:1978-1984). Then `eq` takes the int path, because the promotion is `Min(vtype)` and `VT_Undefined` is the highest tag (S/bytecode.go:77-83, 1584-1594). `ToI` reads undefined as 0 (S/bytecode.go:1107-1112). So under IKEMEN GO the trigger is **true** when there is no second enemy. plan:288 says it is false. Under goal 2 it is true, and it belongs in `ikemen-vs-mugen.md`. A Milestone 0 fixture should confirm it, since this was read and not run.
- **Here is what each operator does with undefined, read from source, so that `ir-spec.md` can fix the rules now.**
  - Read as 0, with no spreading, in `+ - * /` arithmetic, comparisons, `& | ^`, `&& || ^^` and the unary minus and `~` operators (S/bytecode.go:1346-1366, 1422-1535, 1584-1675).
  - Kept as undefined by a range check (1537-1542), by `!` (1368-1376; the comment there says MUGEN gives true), and by `abs`, the trig functions, `floor`, `ceil` and `sign` (1677-1788, 1853-1864).
  - Made undefined by `max`, `min`, `random`, `round`, `clamp`, `atan2` and `lerp` (1790-1892).
  - Produced by an invalid redirect, by division or `%` by 0 (1434-1463), by `ln` or `log` of a value at or below 0 (1695-1718), by any float result that is NaN (`SetF`, 1138-1144), and by `AnimElemTime` of an element that does not exist (S/char.go:5245-5250).
  - A condition reads it as false (`ToB`, 1121-1126).

  The good news: the bottom tracking the IR plans for is needed at only a few sites. Most code can be plain arithmetic with undefined read as 0.
- **Floats round to 32 bits after every operation, not on every store.** Each operator converts its operands with `ToF() float32` and stores its result with `SetF(float32)` (S/bytecode.go:1099-1105, 1138-1144, 1465-1475). plan:288 and plan:294 say "on every store", and so does row 1.4 of the record. That rule gives different answers for `a*b+c` and for every accumulation. Record row 1.4 was taken wrongly here: the rule is per operator.
- **Types are tags carried at run time, not static types.** A value is `{vtype, float64}` (S/bytecode.go:1086-1089). `IfElse` and `Cond` return whichever branch they pick, with that branch's tag (2145-2153), and the next operator picks the int or float path from the tags (1470). So `ifelse(c, 1, 2.0) / 2` does integer division on one branch and float division on the other. The "Strongly-typed expression tree" of plan:125 has to carry a dynamic type wherever the two branches' types differ. The spike's tables record stack effects only, with no result types (s0/gen/main.go:18-28, 113).
- **The same rounding applies to the runtime, not only to generated expressions** (inferred for GDScript). Positions and velocities are `float32` (S/char.go:3375-3378), and the engine code does float32 chains such as `offset * (320 / c.localcoord) / c.localscl * c.facing` (S/char.go:9811). GDScript's `float` is 64-bit. Trace equality on `pos` therefore needs float32 emulation in every arithmetic step of the hand-written runtime, not just in the emitted states. That costs speed, and the Milestone 1 benchmark (plan:593) should measure it.
- **Pin the oracle binary's architecture** (inferred). The Go specification allows fused multiply-add. A patched oracle rebuilt for another CPU target (route 3 of 6.3) can produce different float32 results from the release build.

## 2. The IR lifted from IKEMEN GO's bytecode loses semantics today, and its node set belongs to IKEMEN GO

**Where:** 4.1 (plan:171-187), the codegen row of 3.1 (plan:128), 7.2 (plan:384-388), 11 M0 (plan:583). **Status:** read.

- **Null controllers are missing from the dump, and so are their triggers, which is where the `:=` side effects are.**
  - The compiler keeps the block with its trigger but leaves a `NullStateController` out of the block's controllers (S/compiler.go:7099-7102).
  - `s0Walk` writes one record per entry in `ctrls`, so a block with none writes nothing, and its trigger is never lifted (s0/driver/s0_main.go:173-195).
  - Bola's `[State -1, PUFT z]` is `type = null` with `triggerall = (var(30):=2)` (chars/bola-v1.1/PROG/bola.cmd:950-955). It runs on every tick that the earlier triggeralls pass, and it is not in the dump.
  - The eight benchmark characters' own files hold 90 Null controllers: Bola 30, cvsgouki 21, cvsguile 15, Candy Vegetto 13, Axel 9, kfm 1, apelao 1. Elecbyte's `common1.cns` holds 7 more.

  So spike criteria 2 and 3 are not yet met as plan:171-172 states them ("every controller", "All 67,584 expressions were lifted").
- **The lifter drops `jsf8`, so every `AnimElem` trigger changes meaning.**
  - The compiler guards the comparison with `jsf8`: if `AnimElemTime(N)` is undefined, the comparison is skipped and undefined stays (S/compiler.go:3999-4019; S/bytecode.go:1899-1908).
  - A plain `AnimElem = N` takes the same path, with an implied `= 0` (S/compiler.go:1036-1047, 1081-1094).
  - The lifter skips the opcode and "the tree keeps both" (s0/driver/s0_lift.go:152-155).
  - When element N does not exist (S/char.go:5245-5250), IKEMEN GO gives false. Read with IKEMEN GO's own `eq` (finding 1), the lifted tree gives `0 = 0`, which is true. kfm's `AnimElem = 2, >= 0` (M/chars/kfm/kfm.cns:3200) gives `0 >= 0`, also true.
  - This covers 103 `AnimElem` triggers in kfm.cns, 17 in Bola, 387 in cvsguile, 528 in cvsgouki and 310 in Axel.
  - Under the plan's current rule, where bottom spreads, the tree happens to come out right. The bug shows up as soon as `ir-spec.md` adopts IKEMEN GO's operators, so the two have to be fixed together.
  - Plan:185's check, "every expression reducing to exactly one value", cannot catch this. A bytecode → tree → bytecode round trip would.
- **The order of parameter evaluation is lost.**
  - A controller's parameters are stored, and evaluated by `Run`, in the order the compiler adds them, which is fixed per controller and is not the source order (S/bytecode.go:4809-4839). `PosSet`, for example, is `redirectid, x, y, z` (S/compiler_functions.go:1217-1237).
  - The dump keeps parameters in a Go map (s0/driver/s0_main.go:24, 135).
  - With `:=` and `Random` inside parameters, order is observable. The IR needs an ordered list.
- **The controller index is semantic, and it is not in the dump.**
  - Each controller's `persistentIndex` is assigned before controllers whose triggers are always false are dropped (S/compiler.go:6996-6997 against 7079-7091).
  - `persistent` counters and a MUGEN-compatibility rule both key on that index. The rule skips the controller that caused a `ChangeState` during hitpause (S/bytecode.go:4576-4583, 4604-4611).
  - The IR has to carry IKEMEN GO's index, not the controller's position in the list.
- **What the compiler outputs depends on IKEMEN GO's configuration.**
  - The common command file is appended to the character's `.cmd` (S/compiler.go:8189-8202).
  - Commands get version quirks at compile time (8332-8335).
  - Every `Common.States` file is compiled into the character's own state map. Negative states from different files are merged into one (6842-6845, 7110-7113, 8367-8375).

  The driver loads none of these (plan:186). Once `compiler/` does, the IR will hold IKEMEN-only states mixed into the character's -2/-3. The frontend has to keep their origin separate, or the open problem of 6.3 ends up inside the IR.
- **Readability:** only the `[State]` header line is recorded (s0/patch.py:36-40). Trigger lines arrive folded, through the 7017-7069 chain, and commands are dumped as `%+v` text (s0_main.go:243). The patch could also record `c.i` for each trigger line at compile time (S/compiler.go:6952), which would cost little.
- **Which node set the IR uses (Q1 of the brief) — inferred.** The lifted node set is IKEMEN GO's 956 opcode names, its packed parameter blobs and its parameter ids, all regenerated from each IKEMEN GO version (plan:177-179). That is a sound parser. It is not a sound IR to keep across engines and versions:
  - The Milestone 6 gate, "built without changing an IR type" (plan:624), would fail on any adoption of a new IKEMEN GO version (plan:647).
  - A second backend would inherit opcode-level quirks with no schema.

  The recommendation: the lifter emits vibugen-named node kinds, through a generated mapping table, and keeps the IKEMEN GO opcode as a provenance field.
- **Per-controller schema.** Parameter defaults, evaluation order, conditional evaluation (for example, the redirect id is read first: S/bytecode.go:4858-4874) and packed-flag decoding all live in IKEMEN GO's `Run` methods (plan:388). Generating that schema into a shared table, the way `gen` already generates parameter names, would let the Godot runtime and the M6 runtime read it from one place instead of each re-reading 10,700 lines of Go (finding 3).
- **The interpreter for the D2 benchmark.** The "data interpreter in GDScript" for the Milestone 1 benchmark (plan:374, 593) should be a port of IKEMEN GO's own `run` over its own bytecode (S/bytecode.go:1894-2400). It is faithful by construction, `jsf8` included, and it gives the lifted trees something to be checked against. D2 is not reopened by this; it only says what the benchmark's other arm should be.
- **Gate the round trip.** The round-trip check is listed for Milestone 0 (plan:583) but is not in its gate (plan:584). It should be in the gate: zero differences over the eight characters.

## 3. The Godot runtime is several times what 7.4 and the milestones assume

**Where:** 3.1 (plan:118-129), 4.1 (plan:155), 7.4 (plan:449, 456), Milestones 1-2 (plan:586-601). **Status:** read for the counts; inferred for the size of the GDScript.

- **The estimate in 7.4 is out of date.** plan:449 still speaks of "the ~3,000–5,000-line MUGEN runtime". 4.1 itself counts 30,000 lines of behaviour (plan:155). The behaviour code that has to be carried over:
  - **Controllers:** 129 controller types and 148 `Run` methods, about 10,700 lines (S/bytecode.go:4876-15571).
  - **Expression interpreter and trigger opcodes:** about 2,500 lines (1894-4430).
  - **The character:** 361 methods on `Char` (S/char.go). Hit detection alone is about 800 lines (13432-14216).
- **4.1's 30,000 lines leave out code that fighting parity needs, and so does 3.1's runtime row (plan:129).**
  - The command buffer and matcher, with AI cheating and buffering during pauses (S/char.go:13236-13320; S/input.go, 3,135 lines).
  - The camera. Screen bounds come from the camera position (S/system.go:2815-2829, 2906-2918; camera.go, 607 lines; `xScreenBound` at S/char.go:12170).
  - Stage bounds and start positions: `zmin`/`zmax` come from the stage (S/system.go:2828-2829); stage.go is 2,118 lines.
  - The round state machine, driven by the fight screen's round timings (S/system.go:3274-3314).
  - Animation stepping (anim.go, 2,433 lines, AIR reading included) and the sound channels (sound.go, 1,382 lines). These are file sizes; the runtime part was not separated out.
  - The engine constants loaded into every character from `common.const`, such as `Default.Attack.LifeToPowerMul` and `Input.PauseOnHitPause` (I/data/common.const; S/char.go:3966-3970; used at S/char.go:13290).
- **Behaviour that is no controller and no trigger.** `actionRun` hard-codes:
  - guard into state 120;
  - the state 140 loop;
  - 5110 to 5120;
  - landing into 52;
  - when get-hit damage is applied;
  - juggle reset;
  - an automatic turn inside `ChangeState` (S/char.go:11960-12061, 6727-6735).

  The parity matrix "seeded from the 89 and 127" (plan:601) has no row for any of these.
- **Numbers that bound the porting work:**
  - 617 `localscl` conversions (312 in bytecode.go, 305 in char.go), one in nearly every trigger and controller.
  - 110 lines that mention `mugenver` or `ikemenver` (58 in bytecode.go, 52 in char.go). Of those, 30 test the MUGEN version itself (13 and 17). That 30 is the size of the dialect table of 2.1. The rest are `ikemenver` tests, where a MUGEN character always takes the same branch.
  - The random draws the engine makes itself (finding 4).
- **Milestone 1 is most of the runtime, not a slice.**
  - kfm's own states use 35 controller types. Elecbyte's common1.cns, which vibugen's own common states replace, uses 30, of which 11 are not in kfm's list (counted from `M/chars/kfm/kfm.cns` and `M/data/common1.cns`). That is 46 controller types, more than half of the 89.
  - The Milestone 1 scenarios include supers, guard, knockdown and throw (plan:595), which bring in all of hit resolution, the get-hit and lie-down states, SuperPause, Pause, Explod, AfterImage, PalFX, TargetBind/State, ReversalDef and HitOverride.
  - On top of that comes the camera, the stage and the round machinery above.
  - The oracle runs on a stage, but the stage reader is Milestone 5 (plan:616-619). Milestone 1 silently needs the stage's `[Camera]`, `[PlayerInfo]` and `[Bound]` values, and the camera port.

  Suggestions:
  - Pin one simple stage in `oracle/config/`.
  - Split Milestone 1 at the hit system.
  - Give the runtime a size estimate (inferred: 15,000 to 25,000 lines of GDScript).
- **Two places the work grows that the plan does not draw (inferred):**
  - With D8, each new IKEMEN GO version means hand-diffing about 30,000 lines of Go into every runtime, while 12 item 12 (plan:647) only regenerates traces.
  - Hand-porting twice (Godot, then Milestone 6) is the largest cost in the plan. D8 decides *where* behaviour lives (one copy per engine), not *how* each copy is produced. A spike on mechanical translation of the cut Go behaviour into GDScript deserves a look before Milestone 1: the type-checked cutting tool already exists (s0/shake), and the 2,200 global references map onto the world node.

## 4. How the oracle can be driven, settled from source

**Where:** 6.3 (plan:311-323), 12 items 11 and 13 (plan:646-648), Milestone 0 (plan:579). **Status:** read, except where marked.

- **Scripted inputs and a fixed seed are both possible on stock IKEMEN GO, through a replay file vibugen writes itself.**
  - The format is small and fully in source. It starts with the magic `IKRPLCFG`, a version, and a JSON header of synced config settings. Then come a sync marker `IKRPLSYN` with an `int32` seed and a pre-match time, followed by 8 bytes per controller per frame (2 of buttons, 6 of axes) for `MaxSimul*2` controllers (S/netplay.go:20-33, 100-118, 935-1017).
  - `Synchronize` calls `Srand(seed)` (S/netplay.go:1143-1158). That is one of only two seed setters; the other is netplay at 592. Input then comes from the file (S/input.go:2686-2688).
  - Entry is the Lua `enterReplay(path)` and `synchronize()` (S/script.go:2537-2546, 7008; I/external/script/main.lua:3114).
  - The shipped flow replays menu navigation. A vibugen-owned system script (`System =` at I/save/config.ini:142) could start the match directly. That part is unproven.
  - `ButtonAssist` applies to local input only (S/input.go:471-474). SOCD resolution applies to replay and asserted input too (S/input.go:2809), so `SOCDResolution = 0` still matters.

  This route should be first in Milestone 0's order, not second.
- **What the replay route cannot do as it stands:**
  - A record is read per frame whenever `oldNextAddTime > 0`, not per logic tick (S/netplay.go:1162-1186). During KO slowdown (S/system.go:2928-2940), frames without a tick still use up records.
  - Whether the frames before tick 0 (loading) use up a fixed number of records is not visible in this code. Netplay determinism suggests they do (inferred).

  The Milestone 0 probes should add a KO-slowdown case and a pre-match alignment case.
- **The `assertInput` route (6.3, route 1) is weaker than the plan assumes.**
  - The flag is set during `actionRun` at tick N. It is read by `commandUpdate` at tick N+1, before `actionPrepare` clears it (S/bytecode.go:11941-11966; S/char.go:13376-13399, 11837; S/input.go:2746-2763). That is one tick of latency, OR-ed with any live input.
  - States do not run under Pause or SuperPause (`pauseBool`, S/char.go:11717-11729, 11931). So nothing can be asserted during a freeze, which is exactly when MUGEN buffers inputs (S/char.go:13299-13307).
  - It gives no seed control at all.
- **Fixing the seed within one process.** `randseed` is part of `SystemStateVars` (S/system.go:37-38). It is restored by `loadState` (S/state.go:95), which Lua can call (`saveState`/`loadState`, S/script.go:6140-6145, 5018-5023). Reruns from one saved state are identical in the RNG.
- **The RNG state at tick 0 is probably not the file's seed** (inferred; the code between `Srand` and the first tick was not traced).
  - Music selection, random palettes and random stages draw from the same generator (S/music.go:222, 347, 417; S/script.go:3505; S/system.go:5701-5702, 6438). One of those draws is kept on purpose so that "existing gameplay RNG sequences" stay the same (comment at S/music.go:415-417).
  - Lua cannot read the state without advancing it. But `getRandom()` returns the new state itself (S/script.go:4017-4022; S/common.go:30-37).
  - So calling it once at the normalised point both reveals the state the Godot side should start from and fixes it (inferred design).
  - The same trick, applied at the end of every tick on both sides, would put an RNG checkpoint in every trace record. That costs one mirrored draw per tick.
- **The per-tick hook.** `[Common] Lua` (I/save/config.ini:23-24) runs in `uiAction` when `uiTick()` is true, after `action()` in the same loop pass. That is once per logic tick, and also while debug-paused (S/system.go:3000-3008, 2622-2624, 4103-4106). The tracer should key on `gameTime`.
- **A trace of every entity is possible.** The "debug-selected character" is a cursor that `player(n)`, `helperIndex(n)`, `playerId`, `target`, `parent`, `root` and `stateOwner` move (S/script.go:7826-7960). `posX` is `pos - cam.Pos` (10099-10102) and `cameraPosX` exists (8163), so world X can be recovered. The subtraction happens in float64 over float32 values (inferred, exact in practice). `explodVar`, `projVar`, `soundVar`, `getHitVar` and `hitDefAttr` exist. Lua's `io` library is loaded (S/system.go:479-481). That settles the first half of 12 item 13.
- **What cannot be had from stock IKEMEN GO:**
  - The RNG state without a draw.
  - Palette-effect state: there is no palfx getter among the registered Lua names.
  - The order of events within a tick.
  - A headless run: no flag among those listed at S/main.go:235-241.
  - AI-controlled slots: AI input draws from the shared RNG every tick (S/input.go:1893-1904), and so does the AI command cheat (S/char.go:13248-13250). Every scripted scenario has to drive both slots as human controllers, from the replay.

## 5. The tick, as IKEMEN GO runs it, is not "every phase over all entities"

**Where:** 7.1 (plan:345-347), `tick-spec.md`. **Status:** read. This settles the items the plan leaves to fixtures.

- **The order of one logic tick** (S/system.go:2794-2921):
  1. round state (`stepRoundState`);
  2. stage action;
  3. pause timers and global flags;
  4. `charList.action`;
  5. `allPalFX`/`bgPalFX`/`EnvShake` step;
  6. `charUpdate`, which updates characters and projectiles;
  7. fight screen step, placed "before hit detection" for combos;
  8. `globalCollision`: projectile trades, then characters;
  9. `globalTick`;
  10. camera;
  11. `xScreenBound` for all;
  12. explods;
  13. texts.
- **Inside `charList.action`** (S/char.go:13376-13400):
  - The run order is re-sorted every tick (13322-13374): `runfirst`/`runlast`, then MoveType A, then idle players, then other players, then idle helpers, then the rest, then by id.
  - `commandUpdate` for everyone.
  - `actionPrepare` for everyone.
  - `actionRun` per entity: its states **and its `posUpdate`, landing and screen bound** (S/char.go:11922-12192), so a later entity sees an earlier one's new position in the same tick.
  - `actionFinish` for everyone.

  plan:346 has physics run after the state passes for a player, and its tick-spec runs each phase over all entities. If physics is read as a world-wide phase after every entity's states, cross-player reads such as `p2dist` come out wrong.
- **Re-entry after `ChangeState`.** A `ChangeState` in the current state runs the new state immediately, nested up to `MaxLoop` (S/char.go:6746-6755). One in -1/-2/-3 is buffered and applied before the current state runs (`stateChange2`, 11954).
- **Exceptions the plan lists only in part:**
  - -1 is also skipped while running another player's states (11948).
  - IKEMEN-only states -4 and +1 run around the CNS states, even under pause (11926-11930, 11984-11996). `system.zss` supplies them (finding 6).

## 6. The pinned configuration is wider than 6.3 says, and parts of it are IKEMEN-only

**Where:** 6.3 (plan:305-309), 7.2 common states (plan:390), D9 (plan:666). **Status:** read.

- `[Common]` loads more than nine ZSS files: `Air = data/common.air`, `Cmd = data/common.cmd` (151 lines of commands added to every character), `Const = data/common.const` (309 lines of engine multipliers and flags), and `Fx = data/gofx/gofx.def`, a second effects pack with prefix `GO` (I/save/config.ini:9-24; I/data/gofx/gofx.def).
  - The added commands change command indices, and so which command the AI cheat picks (S/char.go:13250).
  - The constants set power gain and input buffering during hitpause.
- **The motif's `fight.def` decides two things.**
  - It names the FightFX files the oracle uses (I/data/fight.def:51-53). So giving the oracle vibugen's FightFX pack (plan:309) means a pinned motif, not just `config.ini`.
  - It sets the round timings that `stepRoundState` follows (S/system.go:3276-3313).
- The pinned configuration should be a folder holding `config.ini`, `common.*`, the motif's `fight.def`, a stage and the system Lua script, all recorded with each trace.
- **A way to resolve part of the IKEMEN-only open problem within D9 (inferred).**
  - IKEMEN GO's common states branch on `mugenVersion(major)` (I/data/common1.cns.zss:721-946). That trigger reads the version of the entity that is running, not of the state's owner (S/bytecode.go:3464-3467).
  - So vibugen can keep one compiled variant of its common states per dialect and choose the variant by the running entity's `mugenversion`. That needs no trigger outside the 127, which removes item (2) of plan:309.
  - The choice is usually known at compile time. It has to be made at run time when another player is sent into this character's copy of a common state number.
  - The engine's own version checks key on the state owner instead (`stWgi`, S/char.go:3679-3685). So the rule table in `ir-spec.md` should say, for each rule, which entity's version it reads.

## 7. Exit gates that can pass while their goal is not met

**Where:** 11 (plan:584-624). **Status:** inferred from the gate text, with source where noted.

- **Milestone 0 (plan:584).**
  - "Two runs are identical for a fixture that uses `Random`" passes with `loadState` reruns in one process (finding 4), and so does not show that the seed is known or that Godot can start from it.
  - Add to the gate:
    - the seed or RNG state recorded with each trace;
    - inputs delivered during hitpause, SuperPause and KO slowdown;
    - one record per entity, helpers and projectiles included;
    - the lifter round trip at zero differences, including Null controllers (finding 2).
- **Milestone 1 (plan:595).**
  - "The speed measurements are recorded against the budget" passes when the budget is missed. It should say: the budget is met, or D2's benchmark result is put to the user.
  - The golden-image test names no reference image. Without IKEMEN GO screenshots or Elecbyte's shader formula (`M/data/indexed.frag`) as the reference, it compares Godot with itself.
  - Trace equality on kfm cannot see the RNG: kfm and common1.cns never call `Random`, and the engine draws (lie-down fast recovery, S/char.go:12668; throw ties, 10780; TargetDrop, 8622; Explod `random`, S/bytecode.go:6256, 6739) need scenarios built for them.
  - No CI trace is required, even though CI is the only check that runs without the author's machine.
- **Milestone 2 (plan:601).**
  - "No unexplained trace difference" over scenarios of unstated breadth, together with common-state differences that are each "closed or accepted", can absorb anything.
  - Add coverage: every controller of the 89 executed with a non-default value of each parameter, and every trigger of the 127 evaluated, in at least one compared trace. The runtime can log this.
  - Add a list of the engine behaviours of finding 3, each with a fixture.
- **Milestone 3 (plan:608).** It has no reference: the profiles are adaptations (D7) and the interpreter is deferred (D8), so "scenarios pass" means assertions the implementers wrote. The gate should name the expected values per scenario, and it should require the fighting traces to still be equal after the environment interface goes in, as a regression check.
- **Milestone 4 (plan:614).**
  - "with the success rate reported" lets the gate pass at 1 out of 9 runs.
  - The agent may run `verify` until it passes. Its in-game check covers only dealing damage, taking damage and dying (plan:490); the rest is script errors, instantiation, playback and signals. It does not check that the character uses the game's own health, AI and collision layers.
  - The agent and model are unnamed, and the "small games" are vibugen's own.
- **Milestone 6 (plan:624).** "built without changing an IR type (any change is counted and listed)" passes whatever happens, because the parenthesis turns the condition into a report. kfm traces are kept only locally (plan:325, 549), so "the same stored traces" are not in the repository.
- **Goal 1's "human-readable" output and 7.2's readability have no gate at all.** The lifted IR is the riskiest place for readability (finding 2). A reviewed sample of generated states would do, with a source line per trigger group.

## 8. Consequences of settled decisions that the document does not draw

**Status:** inferred from the decisions and the source cited.

- **D1 with 12 item 12.** The IR's node and parameter tables are regenerated from each IKEMEN GO version (plan:177-179). Adopting a newer IKEMEN GO therefore changes IR types, unless the IR has its own node set (finding 2). The Milestone 6 gate assumes it does not change.
- **D6.** Dialect is decided per state owner at run time (S/char.go:3679-3685), not per character. plan:57 says "carried into the character IR". The runtime must look the version up through the owner, as the `state_N(e, owner)` signature (plan:385) allows.
- **D8.** No second consumer reads the IR before Milestone 6. So the losses in finding 2 surface only as unexplained Godot trace differences, two layers away from their cause. The bytecode interpreter port and the round-trip check are cheap stand-ins for that second consumer.
- **D9.** Written "to behave as IKEMEN GO's do" means the `common1.cns.zss` rewrite plus whichever of the nine ZSS files stay, because the stock release has no `common1.cns` (I/data). Finding 6 gives a way to need no IKEMEN-only trigger. The second comparison of 6.3 should run with the same pinned `Common` set, so that the only difference between its two runs is the common-state file.

## 9. Items the document marks as read but not run, or still to confirm, that source settles

**Status:** read. Each still deserves its Milestone 0 fixture, but `ir-spec.md` can be written now.

- **Float width** (plan:294, "once IKEMEN GO's own float width is confirmed"): float32 arithmetic and int32 wrap, rounded per operator (finding 1).
- **Short-circuit** (plan:290). The plan is right inside controllers and wrong about `[Statedef]` headers.
  - `&&`/`||` short-circuit only while `c.block == nil` (S/compiler.go:5692-5730, 5736-5775).
  - `c.block` is set at the first `[State]` (6867) and is not reset while CNS is compiled. It is nil only in a new compiler and at the start of a ZSS file (7981).
  - So only headers compiled before any controller short-circuit, which in practice means the first `[Statedef]` the compiler reads. Every later header evaluates both sides.
  - The spike's test character puts its header case in its first Statedef (s0/fixture/chars/t/t.cns:1-6). That is why the spike saw a short-circuit there.
  - Trigger lines are joined with early exit (7017-7069), as the plan says.
- **Nested redirects** (plan:291):
  - Each redirect switches the current character for the rest of its block (S/bytecode.go:1929-2026). So `root,target,life` is root's target's life.
  - Inside a redirect, the argument of an inner one-argument redirect is evaluated in the **original** character, through `nordrun` (S/compiler.go:1510-1511; S/bytecode.go:2033-2037). In `root,enemy(var(5)),life`, `var(5)` is the caller's.
  - The right side of a `:=` inside a redirect is evaluated in the caller as well (S/compiler.go:1301-1302).
- **`Cond` with an undefined condition** (plan:292): `jz` jumps when `ToB()` is false, and undefined reads as false, so `Cond` returns the **third** argument, the false branch, as `IfElse` does (S/compiler.go:1750-1773; S/bytecode.go:1909-1920, 2145-2153). "the second option" in plan:292 reads as the true branch. It should say the false branch.
- **Palettes per sprite** (plan:269, "confirmed against the format when the decoder is written"): each SFF v2 sprite header carries its own palette index (S/image.go:1146-1150).
- **Index 0** (plan:268): IKEMEN GO's sprite shader has no index test. Transparency comes from the palette entry's alpha, unless `mask == -1` forces it opaque (S/shaders/sprite.frag.glsl:93-105). Readers give entry 0 an alpha of 0 for ACT palettes (S/image.go:650-653; the file order is reversed), for SFF v1 palettes (1100-1104, 1775-1778) and for SFF v2.0.0.0 palettes. SFF versions 1.0.1.0 and 2.0.1.0 keep the alpha stored in the file (2184-2190). So the baker has to bake alpha per palette entry and must not test index 0.
- **PalFX order** (plan:272, "IKEMEN GO's order is confirmed from its source"): hue, then `invertall`, then `color` (a grey mix), then `+ add`, then `* mul` (S/shaders/sprite.frag.glsl:109-123). That is `(rgb + add) * mul`, as in Elecbyte's shader. The add is scaled by the texel's alpha for RGBA sprites (93-97).
- **Repeated parameter** (plan:282): the first is kept, and a duplicate is logged, whenever `ignoreMostErrors` is set (S/compiler.go:5998-6009). It is set by default (S/system.go:171).
- **`freqmul`** (plan:581, 643): applied, clamped to [0.01, 5] (S/bytecode.go:5144-5145).
- **`common1.cns` lookup** (plan:307): `stcommon` is searched beside the `.def`, in the working folder, in the motif folder, then in `data/` (S/compiler.go:8361-8365). `common1.cns.zss` is tried only when none of those holds the file (6754-6768).
