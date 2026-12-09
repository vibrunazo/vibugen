Round two, 2026-12-09

Every claim below was read in the file and line given, unless it says "inferred". Claims that rest on a
Godot or Unreal behaviour are marked "inferred (engine)" and were not checked against a running engine.
Plan line numbers are `docs/vibugen-initial-plan.md` as it is now. `S/` is
`../engines/ikemen-go-src/src/`, `I/` is `../engines/ikemen-go/`, `s0/` is `spikes/s0/`.

## 1. The value model of 6.2 item 4 is Elecbyte's, and it is wrong for the target the plan chose

**Plan 6.2 item 4 (line 288), 3.1 (line 125), 12 item 13 (line 648).** Read in source.

The plan states as fact: "bottom anywhere makes the whole expression bottom; a condition reads bottom as
false. So `enemy(1), life = 0` is **false** when there is no second enemy, not true", "The expression IR
carries `Int32`, `Float32` and `Bottom`", and "Ints wrap and floats round to 32 bits on every store, always".
IKEMEN GO v1.0.0 does none of these three things as written.

- A value is a run-time tag plus a `float64`: `BytecodeValue{vtype ValueType; value float64}`
  (`S/bytecode.go:1086-1089`). The tags are `VT_None, VT_Float, VT_Int, VT_Bool, VT_Undefined`
  (`S/bytecode.go:77-83`), so there are five, not three, and `VT_Bool` takes part in arithmetic.
- Undefined is `VT_Undefined` **or** NaN (`IsUndefined`, `S/bytecode.go:1095-1097`); `ToF`, `ToI` and
  `ToI64` return 0 for it and `ToB` returns false (`S/bytecode.go:1099-1128`); `SetF` turns NaN back into
  undefined (`S/bytecode.go:1138-1144`).
- The undefined-spreading code is commented out in `add` (`S/bytecode.go:1465-1471`), in `eq` and `ne`
  (`S/bytecode.go:1584-1604`) and in the rest of the arithmetic, comparison, bitwise and logical operators.
  `rangeCheck` is the one operator that keeps it (`S/bytecode.go:1538-1542`); `abs` and the trig functions
  return early and keep it (`S/bytecode.go:1677`); `max`, `min`, `clamp`, `round` and `atan2` make it.
- Therefore `enemy(1), life = 0` is **true** in IKEMEN GO when there is no second enemy: `eq` reads the
  undefined `life` as 0. The plan's own worked example is the opposite of the target's behaviour.
- "Rounds to 32 bits on every store" is per operation, not per store: each operator converts its operands
  with `ToF() float32` and stores with `SetF(float32)`, so `a + b + c` rounds twice (`S/bytecode.go:1465-1471`).
- "Ints wrap" holds for int32 arithmetic (`SetI(v1.ToI() + v2.ToI())`), but a float converted to int is
  `int32(bv.value)` over a `float64` (`S/bytecode.go:1107-1112`), which for out-of-range values is
  implementation-dependent in Go rather than a wrap.
- The int-or-float choice is `ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float`
  (`S/bytecode.go:1465-1471`, `1584-1594`), so it depends on the numeric order of the two tags at run time.
  An undefined operand sorts highest and never forces the float path; a `VT_None` operand forces the int
  path. A static `Int32`/`Float32`/`Bottom` tree cannot decide this without modelling the tags.

**What to do.** `ir-spec.md` needs a row per operator (reads undefined as 0, keeps it, or makes it) and a
result-type rule per opcode derived from that `Min` test, with `VT_Bool` and `VT_None` in the lattice. The
`enemy(1)` example is corrected and moves to `ikemen-vs-mugen.md`. The plan already says "each operator has
to be read before `ir-spec.md` fixes its rule"; what it must not do is keep the Elecbyte sentence and the
worked example as the specification in the meantime. Round one's record took this row for MUGEN; the target
changed afterwards and the row did not.

## 2. An IR lifted from the bytecode is not yet a sound base: five concrete losses

**Plan 4.1 (lines 166-188), 3.1 (lines 124-129), 7.2 (lines 385-388).** Read in source.

The plan's criteria table says "All 67,584 expressions were lifted" and "every controller carries the file
and line". Both are true of what the driver dumped and false of what the bytecode holds.

a. **`jsf8` is dropped by the lifter, so `AnimElem` changes meaning.** `AnimElem = N` compiles to
   `OC_animelemtime`, then a comparison block, then `OC_jsf8, OpCode(len(be))`, then the block
   (`S/compiler.go:4003-4019`). At run time `jsf8` skips the comparison when the top of the stack is
   undefined (`S/bytecode.go:1899-1908`), and `animElemTime` returns undefined when the element does not
   exist (`S/char.go:5245-5250`). The lifter consumes the opcode and its operand and keeps both branches
   (`s0/driver/s0_lift.go`, `case "jsf8": i++; continue`). With IKEMEN's own operators undefined reads as 0,
   so on an animation with fewer than N elements the tree gives `AnimElem != N`, `AnimElem < N` and
   `AnimElem <= N` as **true** where IKEMEN leaves undefined (false in a trigger); `=`, `>` and `>=` happen
   to agree in a trigger but differ as a value (undefined against bool). The round-two record states this
   loss as "`AnimElem = N` becomes true"; by my reading of `eq` it is `!=`, `<` and `<=` that invert, and `=`
   only changes type. Either way it is a divergence, and it is derived from the steps, not run.
   Separately, `OpCode(len(be))` is a single byte with no `MaxUint8` guard, unlike every other jump in the
   file, so a comparison block longer than 255 bytes truncates the skip length and `be[i] == 0` then jumps to
   the end of the whole expression. vibugen inherits that by construction; the lifter must model it.

b. **A `type = null` controller's trigger is never lifted.** The compiler does not append a
   `NullStateController` to `c.block.ctrls`, but it does append the block, with its trigger, to
   `sbc.block.ctrls` (`S/compiler.go:7092-7104`). `StateBlock.Run` still evaluates `b.trigger` before running
   an empty controller list (`S/bytecode.go:4711-4715`). The dump's walker recurses into a `StateBlock` and
   emits a record only for a non-block controller, reading `bl.trigger` only then
   (`s0/driver/s0_main.go`, `s0Walk`). A block with no controllers therefore produces no record and its
   trigger is never lifted. `:=` and `Random` live in triggers, so both the expression count and the IR's
   side effects are short.

c. **Parameter order is lost.** `s0Decode` returns `map[string][]string` and `s0State.Def` is a map too
   (`s0/driver/s0_main.go:17-34`, `135`). A controller stores its parameters in the order the compiler's
   `stateParam`/`paramValue` calls add them, and `StateControllerBase.run` evaluates them in that order;
   `:=` and `Random` make the order observable. A 64-bit immediate is written as the text `i64`
   (`s0/driver/s0_lift.go`). `persistentIndex` is not dumped, although `StateBlock.Run` uses it both for the
   persistent counter and for the hitpause skip rule (`S/bytecode.go:4575-4610`), and neither is
   `sbc.ctrlsps`.

d. **A failed redirect's body must not be evaluated, and the tree does not say so.** The lifter keeps
   `Body` unconditionally (`s0/driver/s0_lift.go`); the interpreter pushes undefined and jumps over the body
   when the redirect fails (`S/bytecode.go:2020-2026`). Side effects inside the body (`:=`, `Random`) must
   not run. The plan says "An invalid redirect gives bottom (above)" (line 291) and does not say the body is
   skipped. The tree needs an explicit guard node kind, the same way `cond` and `ifelse` are kept apart.

e. **`rdreset` is a run-time no-op, so dropping it is not a semantic loss.** `case OC_rdreset: // NOP`
   (`S/bytecode.go:2027-2028`), and the generated table gives it pops 0, pushes 0, not top
   (`s0/driver/s0_optable.go:37`), so the lifter builds a node and discards it. What is lost is the marker
   that the following operand was compiled inside a trigger redirection (`S/compiler.go:1191-1204`,
   `1709-1712`). Keep it as provenance, not as a node with meaning. This contradicts the round-two record's
   row on `rdreset`; I read the NOP at the line given.

**Readability and the second engine.** The tree is a decompilation: constants are already folded, a constant
divide by zero folds to an undefined constant that `appendValue` emits as a NaN float
(`S/bytecode.go:1267-1294`) and `printBytecodeError` reports at compile time, and trigger lines arrive folded
into one expression. The only source position the spike records is one file and line per controller block
(`s0/driver/s0_main.go`, `s0Ctrl`), so 7.2's "comments mapping back to original `.sts` lines" (line 387) can
only point at the `[State ...]` header. The node vocabulary is IKEMEN's opcode set: 956 opcodes, of which
the corpus uses 197 (`s0/README.md:59`). "Engine-agnostic" therefore means "not Godot-shaped", not
"MUGEN-shaped", and a second runtime inherits every quirk the tree preserves. Goal 6 (line 25) and section 3
should say plainly what a second engine reuses: parsing and assets, the tick specification, a per-controller
schema table, the traces and a port map — not the behaviour.

## 3. The Godot runtime is several times what 7.4 says, and the milestones do not account for it

**Plan 7.4 (line 449) against 4.1 (line 155); Milestones 1 and 2 (lines 586-601).** Read in source.

7.4 still says "the ~3,000–5,000-line MUGEN runtime" while 4.1 says "about 30,000 lines". Measured at
v1.0.0: `char.go` 14,358 lines and `bytecode.go` 15,571, total 29,929, with 2,367 references to `sys.` over
176 distinct names and 2 to `gfx.`. There are 155 `Run(c *Char, …)` methods over 129 controller types;
`c.scmap` holds 159 entries, 91 in the "Mugen state controllers" group (`S/compiler.go:38-129`) and 68 in
the IKEMEN group; the expression interpreter alone is about 2,540 lines (`S/bytecode.go:1894-4427`).

4.1's "about 120 references to the engine's global state and renderer" for the compiler is 126 references to
`sys.` over nine names — `ignoreMostErrors`, `cgi`, `appendToConsole`, `stringPool`, `motif`, `cfg`,
`fightScreen`, `ffx`, `chars` — and **none** to the renderer (0 `gfx.`, and the five "Shader" hits in
`compiler_functions.go` are `ModifyShader` parameter names). That is a stronger argument for the cut than
the plan makes, and it is why S0 builds with no GPU.

What Milestone 1's gate needs and no milestone item names: the command buffer and matcher (`S/input.go`,
3,135 lines); the camera, since `posX` is camera-relative (`S/script.go:10099-10101`) and every character is
clamped to camera-derived limits each tick (`S/system.go:2814-2826`); stage bounds and start positions; the
round state machine (`S/system.go:2805`); the engine constants, because `const(...)` is a run-time map lookup
(`S/bytecode.go:2961-2963`) over `initConstants` defaults (`S/char.go:7897-8001`), `common.const` and the
character's `[Constants]` (`S/char.go:3963-3985`, `4225-4231`); and the transitions hard-coded in the engine
that are neither controller nor trigger — `actionPrepare`'s basic actions (`S/char.go:11738-11800`), the
guard instruction block and the forced `changeState(120, …)` in `actionRun` (`S/char.go:11960-11983`), and
`stateChange2` re-entry (`S/char.go:11993-11996`).

Milestone 2's "Complete the 89 state controllers and 127 triggers at parameter level" (line 598) is the
documented set, not what the compiler can emit: 91 scmap entries in the Mugen group, 159 in all, and 258
distinct `expValue` names. A character that uses an IKEMEN-only controller or trigger inside an in-scope
controller compiles and runs in the oracle. 4.1 (line 187) says the frontend "has to report" them; reporting
is not refusing. Emit an explicit unsupported node that raises at run time, or fail the compile, so the
divergence is loud and local rather than a silent wrong answer.

## 4. The tick of 7.1 is not IKEMEN GO's

**Plan 7.1 (lines 345-348); round-one record 1.4, row "the world owns the tick".** Read in source.

The plan says "Each tick the world runs every phase over all entities in a fixed order. For a player:
`Statedef -3` → `Statedef -2` → `Statedef -1` (CMD) → active `Statedef N`, then physics/velocity,
animation/CLSN advance, HitDef/collision resolution, and helper/explod/projectile updates."

- `CharList.action()` re-sorts `runOrder` **every tick** by `updateRunOrder` (runfirst/runlast, then
  attacking, then players, then helpers, ties by lower id; `S/char.go:13322-13368`), then runs
  `commandUpdate()` for all, `actionPrepare()` for all, then an index-based `actionRun()` per entity — so
  helpers created during the tick run in it — then `actionFinish()` for all (`S/char.go:13376-13400`). The
  state pass is per entity, not per phase.
- `actionRun` runs state **-4** first, then, only when `!pauseBool`, -3 (needs
  `ss.sb.playerNo == c.playerNo && (isPlayerType() || keyctrl[2])`), -2 (needs
  `isPlayerType() || keyctrl[1]`, with no state-owner check), -1 (needs
  `ss.sb.playerNo == c.playerNo && keyctrl[0]`), `stateChange2()`, and the current state; then the guard
  instructions and the hard-coded guard into 120; then state **+1** (`states[-10]`, `minus = -4`); then, if
  +1 changed state, `stateChange2()` and the new state again (`S/char.go:11922-11996`). The plan omits -4 and
  +1, and its -3/-2/-1 conditions are Elecbyte's, not these.
- `isPlayerType()` is `helperIndex == 0 || helperType == 2` (`S/char.go:5573`), so a helper of type player
  runs -3 and -2. `keyctrl` defaults to `[true,true,true,true]` for a root and `[false,false,false,true]` for
  a helper (`S/char.go:3518-3522`).
- `System.action()` splits the rest across two frame kinds: `stepRoundState`, `stage.action`, the x and z
  limits and `charList.action` on `tickFrame()`; `charUpdate()` (position update, `charList.update`,
  projectiles) every tick; `globalCollision` and `globalTick` on `tickNextFrame()` (`S/system.go:2794-2914`,
  `2597-2606`, `2665-2673`, `S/char.go:13409-13429`).

`docs/tick-spec.md` has to be written from these functions, and an ordering fixture belongs in Milestone 0.

## 5. The oracle can be driven on stock IKEMEN GO with a replay file vibugen writes; the route order is wrong

**Plan 6.3 (lines 311-321), 12 item 11 (line 646), Milestone 0 (line 579), 13 still-open (line 672).** Read in
source.

The plan says "No Lua function that sets a player's input, no seed setter and no `-seed` flag" and tries
`assertInput` first, then "recorded replays", then a patch. A replay file gives both inputs and the seed,
and it does not have to be recorded.

- `enterReplay(path)` is a Lua function: it clears `sys.chars`, opens the file and starts the session
  (`S/script.go:2537-2561`). `OpenReplayFile` requires the magic `IKRPLCFG`, `replayFormatVersion` 2 and
  `header.SyncVersion == syncConfigVersion` 1 (`S/netplay.go:1019-1045`, `20-40`). `beginReplaySession`
  applies nothing when both `Strict` and `Host` are empty, so a header with neither changes no configuration
  (`S/netplay.go:1701-1722`).
- `System.synchronize()` is called at the top of `runMatch` (`S/system.go:4018`, `1186-1192`) and calls
  `ReplayFile.Synchronize()`, which seeks to the `IKRPLSYN` marker, reads `int32 seed` and `int32 pmTime`,
  calls `Srand(seed)` and sets `sys.preMatchTime` (`S/netplay.go:1082-1160`). `sys.randseed` otherwise starts
  at `int32(time.Now().UnixNano())` (`S/system.go:187`) and `Srand` is called only from `S/netplay.go:592`
  and `1152`, so the replay's sync marker is the only stock way to fix the seed.
- Each frame `Update()` reads `REPLAY_NUM_INPUTS` (= `MaxSimul * 2` = 8) records of `REPLAY_INPUT_BYTES`
  (= 8: a little-endian `int16` of `InputBits` plus six `int8` axes; `S/netplay.go:100-120`), and only when
  `sys.oldNextAddTime > 0` (`S/netplay.go:1162-1195`). `InputUpdate` takes the replay branch when the
  controller is not AI and indexes through `sys.inputRemap` (`S/input.go:2668`, `2686-2689`).
- `replayRecord` only records when `sys.netConnection != nil` (`S/script.go:5897-5905`), so recording is
  unavailable — and unnecessary, because the format is fully specified in source.

Caveats to record with the route, all read: both players must be human-controlled, because the AI branch
wins (`S/input.go:2668-2685`) and AI draws from the generator — `resetAILevel` (`S/script.go:5925`) and
`setCom` (`S/script.go:6288`) exist for that. Input advances once per `System.update()` call, and
`addFrameTime` can return false and skip both render and update while still advancing `tickCount`
(`S/system.go:2626-2640`), so input-to-tick alignment is not guaranteed by the format. A replay also changes
behaviour: `Char.isHost()` is true for the first human, `MatchRestart` is disabled, debug shortcuts are
restricted, and `preMatchTime` comes from the file.

`assertInput` is the weakest route. It is an IKEMEN-only controller (`S/compiler.go:133`) that ORs bits into
`crun.inputFlag` (`S/bytecode.go:11932-11965`); `InputUpdate` merges the flag (`S/input.go:2748`), and the
flag is cleared in `actionPrepare` (`S/char.go:11837`), which runs after `commandUpdate` — so a flag set in
tick N's `actionRun` is consumed in tick N+1, one tick late. The reset sits inside `if !c.pauseBool`
(`S/char.go:11738`), so during a Pause or SuperPause the flag is not cleared and persists. It fixes no seed.

**The trace.** `[Common] Lua` runs in `uiAction` (`S/system.go:3001-3008`), which returns at once unless
`uiTick()` holds — `tickFrame() || debugPaused() || motif.me.active || motif.ch.active`
(`S/system.go:2622-2624`). So the hook runs once per logic tick **and** while debug-paused or a motif menu is
open. Key records on `roundTime()`, which is `sys.tickCount` (`S/script.go:10410`), and skip records where it
did not change; `getFrameCount()` is `sys.frameCounter` (`S/script.go:3597`) and is the wrong clock. The hook
runs after `s.action()` in the match loop (`S/system.go:4104-4106`).

Enumeration works but is not complete. `player(n)` reaches `sys.chars[idx][0]` only
(`S/script.go:7910-7919`); `playerId`, `playerIndex`, `helper`, `helperIndex`, `root`, `stateOwner` and
`target` move `sys.debugWC`, and every getter reads it. `findEntityByName`, `findEntityByPlayerId` and
`findHelperById` need `debugModeAllowed()` (`S/script.go:2726`, `2799`, `2868`; `S/system.go:4443-4448`).
`playerID` (`S/system.go:1646-1664`), `playerIndex` (`S/system.go:1674-1690`) and `helperTrigger`
(`S/char.go:4899-4919`) all skip destroyed helpers and disabled players, so an entity flagged destroyed in a
tick is invisible to the trace. `lastPlayerId()` is `sys.lastCharId` (`S/script.go:9621`).

What stock Lua cannot give:

- **A hash of all variables** (6.3, line 323). `cnsvar`, `cnsfvar`, `cnssysvar` and `cnssysfvar` are unbounded
  Go maps (`S/char.go:3381-3384`, `8004-8105`); `var`, `fvar`, `sysVar` and `sysFvar` read one index
  (`S/script.go:10923`, `8797`, `10852`, `10848`) and there is no enumeration and no maximum. A fixed scan
  range misses indices above it, and any non-negative index is legal.
- **Global palette effects.** `sys.allPalFX` and `sys.bgPalFX` appear in `script.go` only as a reset
  (`S/script.go:3277-3278`); `palFxVar` reads the selected character's own PalFX (`S/script.go:9968`).
- **Events.** There is no hook for a sound played or a hit landed; `soundVar` reads one channel
  (`S/script.go:10494`).
- **World X exactly.** `posX()` returns `sys.debugWC.pos[0] - sys.cam.Pos[0]` (`S/script.go:10099-10101`)
  with both operands `float32` (`S/char.go:1606`, `S/camera.go:91`), so the subtraction is rounded in float32
  before Lua sees it; `posX() + cameraPosX()` (`S/script.go:8163`) is exact only when that subtraction was.
- **Headless.** No `headless`, `offscreen` or dummy-renderer flag exists in `src`, and `System.update()` calls
  `await`, which ends the frame and swaps buffers. The plan is right that the live oracle needs a window.

**What to do.** Reorder the routes: a replay file vibugen writes, played from an entry script of its own,
with a Lua trace keyed on `roundTime()`; then a pinned observation patch for the variable maps, the
generator's state, events and the projectile and explod lists. Drop `assertInput` as a driver.

## 6. Every exit gate in section 11 can pass with its goal unmet

**Plan 11 (lines 584, 595, 601, 608, 614, 624), 6.3 (lines 307, 325).** Read in the plan; the loopholes are
inferred from it.

- **M0 (line 584).** "Two runs are identical for a fixture that uses `Random`" passes with an uncontrolled
  seed if the fixture's draw never reaches a traced field, and with the `assertInput` route the seed is not
  fixed at all. "A trace comes out" does not require one record per entity. "Every question above has a
  recorded answer" is satisfied by a wrong answer. Fix: the trace carries the seed, `preMatchTime` and the
  generator's draw count; the fixture's `Random` result reaches a traced field; the changed input differs at
  a named tick; each answer cites a source line or a fixture result.
- **M1 (line 595).** "The speed measurements are recorded against the budget" does not require meeting it;
  "the platformer spike has a written result" can be a failure; the trace equality is "run locally", so
  nothing in it is reproducible by anyone else. Because the oracle is given vibugen's own `common1.cns`
  (line 307), equality proves the runtime against vibugen's common states, not against IKEMEN's — and the
  ours-against-stock comparison is in the bullet list (line 590) but not in the gate. The golden-image test
  names no reference: if it is Godot's own render it proves nothing about parity. Fix: state the budget
  before measuring and require it; put the common-state comparison in the gate; name the reference image as
  an IKEMEN GO screenshot; add a coverage line.
- **M2 (line 601).** "No unexplained trace difference" is unfalsifiable. A parity matrix is a document, not
  coverage. The corpus uses 197 of 956 opcodes (`s0/README.md:59`), so a controller or trigger that no
  benchmark character and no fixture exercises can be wrong and the gate still passes. "Closed or accepted"
  has no limit. Fix: every one of the 89 controllers and 127 triggers exercised in a compared trace, with a
  count; zero differences on synthetic fixtures; exceptions counted; long seeded random-input runs; Simul
  and Turns scenarios.
- **M3 (line 608).** With no oracle for the non-fighting profiles (D7), "scripted scenarios pass" is defined
  by the profile's own adapter, so the gate is self-referential. Fix: expected values named per scenario,
  and the fighting traces still equal.
- **M4 (line 614).** No threshold on the success rate, and the in-game check can be satisfied through
  `force_state` or the harness's own damage. Fix: a threshold, the host game's own health observed, not
  through `force_state`.
- **M6 (line 624).** "Without changing an IR type (any change is counted and listed)" permits changes, so
  the gate does not test goal 6's boundary; and 6.3 (line 325) says traces of `kfm` are not stored in the
  repository, so "the same stored traces for the `kfm` scenarios" cannot be what the gate says. Fix: a
  threshold on IR changes, traces the repository actually holds, and the second runtime's size and porting
  time reported.

## 7. Facts the plan marks as read-but-not-run, or still to confirm, that the source settles

**Plan 6.2 items 3 and 4 (lines 282, 285, 290-292), 4.1 (line 186), 6.3 (lines 305, 307), 7.2 (line 388),
12 item 8 (line 643), 13 still-open (line 673).** Read in source.

- **"A `[Statedef]` header is the exception: there `&&` and `||` do short-circuit" (line 290)** is true only
  for the first `[Statedef]` header of the first state file of the compile. `expBoolAnd` switches on
  `c.block != nil` (`S/compiler.go:5692-5695`); `c.block` is assigned at the first `[State ...]`
  (`S/compiler.go:6867`) and is never reset in CNS — the only `c.block = nil` is in the ZSS path
  (`S/compiler.go:7981`). One `CharCompiler` compiles every state file, the command file, `stcommon` and the
  common states (`S/compiler.go:8344-8373`), so every later header compiles `&&` and `||` eagerly. The
  spike's fixture put its case in the first Statedef, which is why `s0/README.md:67-68` states the general
  rule.
- **"`Cond` returns the second option when the condition is undefined" (line 292)** quotes the source
  comment (`S/compiler.go:1750-1752`) but the code returns the third argument: `be3` is the fall-through
  branch and `OC_jz8` tests `Top().ToB()`, which is false for undefined (`S/bytecode.go:1909-1913`,
  `1121-1128`; `S/compiler.go:1750-1766`). `ifelse` behaves the same way through `OC_ifelse`.
- **Repeated parameter (line 282):** the first is kept and the second never reaches the controller's compiler
  function, because `parseSection` logs and `continue`s before the callback runs — under
  `sys.ignoreMostErrors`, which defaults to true (`S/system.go:171`). There is no reference behaviour for a
  strict mode. The Milestone 0 fixture can be dropped.
- **`freqmul` (line 643):** it is a real parameter of `PlaySnd` (`S/bytecode.go:5091`, `5144`), `PlayBgm`,
  `ModifyBgm` and `ModifySnd`, readable through `soundVar` and `bgmVar`, and applied by resampling. The
  audible effect still needs a run; the parameter's existence and its plumbing do not.
- **The driver differs from the engine in a fourth way the plan does not list (line 186):** `sys.ffx` is
  never populated, so `getDataPrefix` can match only the one-letter prefixes `f`, `s` and `m`, and any longer
  FightFX prefix is not stripped (`S/compiler.go:6071-6092`). `sys.motif.Def` and `sys.fightScreen.def` are
  zero, so two of the search directories are empty (`S/compiler.go:8345-8346`, `8368`). The cut keeps the
  `var sys = System{…}` initialiser, so `ignoreMostErrors` was true in the spike (`S/system.go:150-200`;
  `s0/build.sh` does not delete `system.go`) — the plan should pin that flag rather than inherit a default a
  future cut might drop.
- **"IKEMEN GO's source loads a `common1.cns` found beside the character, in the motif folder or in `data/`
  before it falls back to its own ZSS rewrite" (line 307)** is true only if the configuration names it:
  `Compile` iterates `sys.cfg.Common.States` (`S/compiler.go:8366-8373`), and the shipped configuration
  names nine `.zss` files and no `common1.cns` (`I/save/config.ini:9-24`). The `.zss` fallback in
  `stateCompile` applies to a named file that is missing (`S/compiler.go:6755-6775`). Supplying vibugen's
  common states means setting `States` in the pinned configuration, not dropping a file beside the character.
- **The pin is wider than three switches and nine ZSS files (line 305).** `[Common]` also loads `common.air`,
  `common.cmd` (commands added to every character), `common.const` (power gain, input buffering in hitpause)
  and a second effects pack (`I/save/config.ini:9-24`); the motif's `fight.def` names the FightFX files and
  the round timings; a stage is part of it; and the engine's caps are configuration (`HelperMax` sets
  `sys.lastCharId`, `S/char.go:13156`). The pin should be a folder hashed into every trace.
- **The generator is drawn outside triggers (line 321, 12 item 11).** `commandUpdate`'s AI cheat draws
  `RandF32` and `Rand` (`S/char.go:13249-13250`), and the AI input generator draws too
  (`S/input.go:2676-2684`). A trace is reproducible only with both players human-controlled.
- **"A parameter's default is not in the compiled form at all" (line 388)** is not quite right: a block gets
  `persistent: 1`, `persistentIndex: -1`, `ignorehitpause: -2` from `newStateBlock`
  (`S/bytecode.go:4571-4573`) and `stateDef` compiles its own defaults (`S/compiler.go:6564`). The IR cannot
  tell an omitted parameter from a written one.
- **"An unknown or unimplemented controller type is an error unless `--permissive` is given" (line 285)** has
  no reference behaviour to be permissive about: an unknown type ends the compile (`S/compiler.go:6891`).
- **"four small patches" (line 173):** `s0/patch.py` makes three `edit()` calls (bytecode.go, compiler.go,
  image.go); its docstring says three and `s0/README.md:34` says four.
- **"variable slots (`var`/`fvar`/`sysvar`/`sysfvar`)" (line 125)** are unbounded maps, not slots: unset reads
  return 0, only negative indices are rejected, and rollback, cloning and backup all copy the maps
  (`S/bytecode.go:12696-12817`, `S/state_clone.go:417-425`, `S/system.go:4494-4589`). A runtime with 60 `var`
  slots diverges for any character that uses a higher index.
- **"command DFA" (line 125)** would be a second implementation of what decides whether a move comes out:
  IKEMEN matches with its own step matcher and buffer (`S/input.go:2662-2760`) after compile-time fix-ups
  (`S/compiler.go:8334-8338`). Carry its compiled command steps and port the matcher.

## 8. Consequences of settled decisions the document does not draw

**Plan 13 D8 (line 665), 3.1 (line 120), 13 D9 (line 666), 6.3 (line 307).** Inferred from the plan, with the
source facts above.

- **D8 defers the reference interpreter, so the IR has one consumer and no independent check from Milestone 0
  to Milestone 5**, and 3.1 says so. Combined with the lifter losses in finding 2, an IR defect is visible
  only as a trace difference, and only for the 197 opcodes the corpus uses. The cheapest mitigation is not a
  full interpreter: re-encode each lifted tree back to bytecode and compare bytes (a decoder check), and
  evaluate the trees against IKEMEN's own interpreter on adversarial fixtures once a runner exists.
- **D9 makes vibugen's own common states the ones the oracle runs**, so every trace comparison in Milestones 1
  and 2 is against vibugen's own file. The ours-against-stock comparison inside IKEMEN GO is therefore not an
  optional extra: it is the only thing that tests the common states at all, and it belongs in a gate.
- **D1 ties the compiler to a pinned IKEMEN GO whose compiler writes global state** (`sys.cgi[pn]`,
  `sys.stringPool[pn]`, `sys.chars[pn]`, `sys.cfg`, `sys.motif`, `sys.fightScreen`, `sys.ffx` — the nine names
  counted in finding 3). One `CharCompiler` per process, or an explicit reset of those globals between
  compiles, is a design constraint the plan should state; `s0/driver/s0_main.go:214` hard-codes `pn = 0`.

## 9. Smaller items

- 6.2 item 4 (line 288): "A constant divided by zero is folded by the compiler into a NaN constant" is
  right, and it also prints a bytecode error at compile time (`S/bytecode.go:1267-1294`,
  `S/system.go:2024-2032`), so "compiling twice gives the same bytes" (8.1, line 489) holds while compiling is
  not silent.
- 4.1 (line 172) and `s0/README.md:56`: the spike's controller count is over what the dump walked, for the
  reason in finding 2b.
- 3.1 (line 128): "IKEMEN GO's compiler has already folded constants when the IR is built (it leaves
  `const(size.*)` for run time…)" understates it — every named constant outside the compiler's switch becomes
  a run-time lookup through the per-player string pool (`S/compiler.go:2322-2324`, `S/bytecode.go:2961-2963`),
  and an unknown name silently reads as the map's zero value.
- 7.4 (line 455) and 7.3 (line 442): a fallback world created "under the current scene" is a sibling of the
  character, not an ancestor, so "finds its world by walking up" (line 454) cannot find it. Inferred (Godot).

## Note on this review's independence

`docs/vibugen-initial-plan-reviews.md` now has a section 2 that summarises six other round-two reviews, and I
read it as part of reading the record. No other `*-review.md` file was opened. Every finding above was checked
in the file and line given; where my reading differs from that section's summary I have said so (finding 2a on
which `AnimElem` comparisons invert, finding 2e on `rdreset`).
