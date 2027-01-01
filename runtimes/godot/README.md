# The Godot runtime

`vibugen_runtime/` is the runtime a compiled character runs on: pure GDScript, emitted into a game at
`res://vibugen_runtime/` (plan 7.3, 7.4). It is ported from IKEMEN GO v1.0.0 by hand, function by function, and each
ported function has its row in [docs/port-map.md](../../docs/port-map.md). This folder is also a Godot project of its
own, where the differential harness runs: there `res://vibugen_runtime/` is the runtime itself.

The backend writes, beside every script and shader it emits and every one of the runtime's it copies, the uid file
Godot 4.8 keeps there (`<file>.uid`), with a uid hashed from its `res://` path, as it does for the textures' `.import`
files: an editor import of a generated project then rewrites and adds nothing (`TestTextureImport`, `TestBakeImport`,
`TestSpriteSetFields`). Godot's own uid for a script is not its path's: the same script at the same path got other
uids in projects with other files. No uid file is committed here.

## Layout

| Path | What |
|---|---|
| `vibugen_runtime/core/support.gd` | Go's float32 rounding, int32 wrapping and conversions, written once for every ported function |
| `vibugen_runtime/core/value.gd` | IKEMEN GO's `BytecodeValue` and its operators: the generated code's fallback where a value may be undefined or its type is known only at run time |
| `vibugen_runtime/core/entity.gd`, `world.gd`, `state_runner.gd` | An entity, the world that owns the tick, and the runner of an entity's states |
| `vibugen_runtime/core/projectile.gd` | A projectile: where it is made, its move, its bounds, its trades with others, its hits left and its times. The world holds them all (`World.projectiles`) |
| `vibugen_runtime/core/char_data.gd` | A compiled character: its generated state registry and constants |
| `vibugen_runtime/core/redirect.gd` | The entities a redirect names: `enemy(n)` so far |
| `vibugen_runtime/core/unported.gd` | Where a run meets a branch of IKEMEN GO's code not ported yet, by name: a construct the character writes (the compiler refuses it) or a branch the game's state reaches (the world halts) |
| `vibugen_runtime/controllers/state_def.gd` | What a Statedef's parameters do when its state is entered |
| `vibugen_runtime/vm/exp.gd`, `block.gd`, `controllers.gd` | IKEMEN GO's bytecode interpreter, ported: an expression's run, a state's blocks, and the controllers it runs so far, on the bytes IKEMEN GO's compiler emitted (plan 4.1's second check, and the benchmark's third arm) |
| `vibugen_runtime/input/input_buffer.gd`, `input_reader.gd` | A character's input buffer: how long each key has been held or not, what a command step's key reads from that, and SOCD resolution |
| `vibugen_runtime/input/command.gd`, `command_key.gd`, `command_list.gd`, `command_set.gd` | A compiled command, its keys and its progress through its steps, and a character's commands with their input update, read from the resource the backend writes (`chars/<name>/data/commands.tres`, `input/command_set.gd`) |
| `vibugen_runtime/rendering/blend.gd` | How a sprite is laid over what is drawn: IKEMEN GO's `alphaToBlend` and `renderWithBlending` for an indexed sprite with no PalFX, as passes, and each pass's material |
| `vibugen_runtime/rendering/palfx.gd` | A sprite's palette effects as the shader takes them: IKEMEN GO's `getFinalPalFx`, with `getSynFx` and `synthesize`, which stack the AllPalFX on a character's PalFX |
| `vibugen_runtime/rendering/palette_palfx.gdshaderinc`, `palette_palfx_mix.gdshader`, `_add`, `_sub` | IKEMEN GO's sprite shader for an indexed sprite (the palette lookup, PalFX, the tint), with each blend a pass needs |
| `vibugen_runtime/rendering/sprite_set.gd` | A character's sprites and the palettes a match draws them with, as the baker writes them (`chars/<name>/data/sprites.tres`, beside the index atlases and the palette bank in `chars/<name>/assets/`, each with the `.import` file vibugen writes) |
| `vibugen_runtime/vm/opcodes.gd` | IKEMEN GO's opcode values and parameter ids, generated from the cut compiler's tables (`compiler/backend-godot`, `VMTables`) |
| `vibugen_runtime/vm/char_vm.gd` | A character's compiled bytes (`chars/<name>/bytecode.json`) read into the same registry the generated states give |
| `vibugen_runtime/vm/coverage.gd` | Not IKEMEN GO's: which controllers the interpreter evaluated and ran, by unit, and which opcodes it evaluated, by source file, for a test's record of what its run reached and for `docs/coverage.md` (`harness/trace_run.gd`'s `coverage`); off unless a harness run asks, and nothing in the runtime reads it |
| `vibugen_runtime/LICENCE-IKEMEN-GO.txt` | The notice the runtime carries into every game built with it |
| `harness/char_adapter.gd` | The Char ports' side of the runner: `posUpdate`, `enemy`, `isEnemyOf`, the run order |
| `harness/cmd_adapter.gd` | The command matcher's side of the runner: a case's commands and input stream, tick by tick, and the matcher's whole state after each tick |
| `harness/trace_run.gd` | Runs a compiled character from a seed in an oracle trace and writes the runtime's own trace (`compiler/backend-godot`, `TestOpsTrace`, `TestNonFiniteProbe`, `TestBlockProbe`, `TestCommandProbe`); `vm` runs the interpreter on the character's compiled bytes; `inputs=<file>` gives the players the replay's keys and their commands |
| `harness/cmd_trace.gd` | A character's commands alone through the runtime's `commandUpdate`, on a probe's replay and its trace's facing, state and control, for a probe whose states the runtime cannot run yet (`TestBlankCommandProbe`, probe 15) |
| `harness/exprs_run.gd` | The Godot arms of the four-way expression check (`compiler/backend-godot`, `TestExprsFourWay`): the interpreter, the plain form, the fallback form and the form a controller's trigger takes (`holds.go`, which gives only whether it holds) on the same expressions and scenarios as IKEMEN GO's own run (`oracle/exprs`); each run's value, stores, draws and lists of the nearest enemies |
| `harness/oracle/` | The oracle, a Go program: IKEMEN GO's functions copied verbatim by line range (with IKEMEN GO's notice beside them), the stubs they reach, the seeded cases, and the bit-for-bit comparison |
| `harness/camera_adapter.gd` | The runner's side for `cam` (the camera, pushes, edges, hits, the KO) and for `own`: a character in another's states, its changes of state and of units, its targets, its get-hit states, and what goes by a version. And for `turns` (attacks at the turn of a tick), `drawn` (explods and the drawing order) and `shots` (projectiles: up to eight of up to four characters, through the update, the trades, the hits, the tick and the drawing) |
| `harness/runner.gd`, `harness/value_adapter.gd` | Run a port on the oracle's cases in headless Godot and write its results in the oracle's format |
| `harness/blend_adapter.gd` | The blending's side of the runner: a draw's transparency through `Blend.alpha_to_blend` and `Blend.passes` |
| `harness/palfx_adapter.gd` | The palette effects' side of the runner: a character's PalFX and the AllPalFX through `PalFX.get_final`, and the character's PalFX after it |
| `harness/run.sh` | All of it: `runtimes/godot/harness/run.sh <work folder> [ops\|char\|cmd\|blend\|palfx\|cam\|own\|turns\|drawn\|shots\|math]` |
| `harness/golden.gd`, `golden.tscn` | Probes 32 and 33's Godot side: one tick of a golden scene (vggold's, Bola's) from the prediction's draw list, each pass a sprite node with `Blend.material_for`, captured by `TestGoldenImage` |
| `harness/turned.gd`, `turned.tscn` | Probe 95's Godot side: a fight of vgangle drawn by a game's own view, the arena's or the platformer level's, on the ten ticks the probe names, captured by `TestTurnedImage` |
| `harness/golden_plants.py` | The golden image's plants: the shader's lookup, entry 0's alpha, a pass's alpha, the darkening, the pass materials, a palette row, an atlas rectangle, a flip, each against `TestGoldenImage` under the Compatibility renderer |
| `harness/mathcheck.gd` | Godot's math functions against Go's, on the 11 million arguments `oracle -math` writes: exits 1 when a float32 result differs on the ten million ordinary ones, and measures the million from 2^29 up |
| `harness/trace_lib.gd` | The trace runner's parts, shared with the bench: an oracle trace read by tick, a world seeded from it, ticks run and written |
| `harness/bench_main.gd`, `bench_main.tscn` | The export bench's main scene: `TraceLib.bench` in an exported build, its arguments from the command line or, on the web, the page's query; driven by `TestExportBench` under `VG_BENCH_EXPORT=1` |
| `harness/bench.gd` | The benchmark of plan 7.2 (`docs/benchmark.md`): traced ticks first, then warm ticks, then timed ticks; driven by `compiler/backend-godot`'s `TestOpsBench` under `VG_BENCH=1` |
| `harness/inline.gd` | The cost of a float32 rounding and an int32 wrap in each form generated code can take, after checking that a store into a `PackedInt32Array` wraps as Go's int32 arithmetic does |
| `harness/unscanned.sh`, `harness/load_all.gd` | Every runtime script loaded in a project the editor has never scanned |
| `harness/sweep.py` | The mutation sweep: one line of the runtime changed at a time, against the blend cases, the trace tests, the Char cases, the command cases, the four-way check and the operator cases, cheapest first (the command cases first for the matcher's files, the golden image last for the drawing's) (its last run is in `docs/port-map.md`); `--jobs n` runs n mutants at once, each in a slot folder of its own |
| `harness/cmd_plants.py` | The command matcher's plants: a bound, an operand, a sibling counter or a table entry changed, each against the command cases; the equivalent ones say why, and fail the run if caught |
| `harness/swaps.py` | The swap check: each operator, range bound, variable family and branch rewired to a sibling, in each form (the interpreter, `lower.go`, `holds.go`, `fallback.go`), and each pass of the blending and its shader, against the blend cases, the trace tests, the own and Char cases, the four-way check and the golden image; `--jobs n` as the sweep's |
| `harness/test_mutations.py` | The sweep's and the swap check's own tests, with no Godot: their verdicts, the excerpt a failing check keeps, the probe partition of `--first`, and each driver with a mutant that survives, one caught, one that times out and one that times out once; `python -B -m unittest test_mutations` from `harness` |

The sweep and the swap check take the same flags beyond `--jobs`, and without them behave as they always have.
`--failfast` stops a mutant's Go test group at its first failing test; a slot's baseline never takes it, so each
baseline runs every check to the end. `--first edge|push|random` runs one probe test before the other checks; a
mutant it catches is labelled with it, so a table made with it says so in its header, and the counts and first
catchers `docs/port-map.md` cites are made without it. A check that times out among other runs is not judged
there: the mutant runs again alone at the end, one job and nothing else running, where a timeout is a catch named
"(timeout, alone)" and a pass or a fail is taken as it is. Each check's seconds and verdict go to
`<work>/sweep-timings.jsonl` or `swaps-timings.jsonl`, and a check that does not pass keeps there the lines of its
output that say what failed.

The flags were checked before they were taken: 114 mutants and swaps (65 sweep lines, the 29 swaps of step 6's stop
C and the 20 of step 5's VarRandom), with 4 jobs, judged the same caught or not by the scripts before them, by these
without flags, with `--failfast` and with `--first edge`; the first catcher the same without flags, the same group
with `--failfast` but for one, and with `--first edge` changed only where the edge probe catches first; a planted hang
judged alone and a planted Go panic caught; and seven mutants three times more with `--failfast` at 4 jobs, the
same each time. The batch's wall times (sweep, then the two swap batches, baselines included): 7494 s before, 8097 s
without flags, 6681 s with `--failfast`, 5247 s with `--first edge`, while the baselines of the same work took 295 to
404 s from one run to the next: only `--first edge` is clearly outside that, and it slowed the VarRandom swaps (1880 s
against 1550). One result is unexplained: entity.gd:323 was caught once by the probe group, at 4 jobs with
`--failfast`, and by the camera's cases in five other runs. A failure that is not the mutant's can mark a survivor
caught, with or without the flags; the timings file's excerpt is how the next one gets named. So a catch whose
excerpt shows no count of differences, script error, panic or timeout is run again alone before `docs/port-map.md`
cites it.

Go (cgo off), Python, and the Godot 4.8 engine as `GODOT_BIN` run them. Godot runs only through the owner's kit,
vendored at `addons/godot_kit` (`git subtree add --squash`; never changed here): its `scratch` runner kills the whole
process tree at its timeout, ends a run at the first script error (`--strict`, exit 3), and takes Godot down when the
process that started it dies (`--follow-parent`); `kit.py leftovers --needle <folder>` lists what is left.
`godot_kit.toml` pins the engine, never imports (the projects here stay unscanned), and turns off the three lint rules
that contradict vibugen's own: `hardcoded-load`, `long-function` and `missing-reference`.

## Rules

- **Names.** The runtime names its own scripts, and generated code names the runtime, through `preload` constants,
  never through a global class name. Godot learns global class names only from the editor's scan of a project, and a
  compiled character must run in a project the editor has not scanned: `harness/unscanned.sh` checks it. The
  runtime's types keep a `class_name` with the `Vibugen` prefix for people who open the project in the editor.
- **Floats in generated code.** GDScript does not read every decimal float literal exactly (run in 4.7.2; 4.8 misreads
  as many of a like sample). It misreads 2 % of the shortest decimals of k/10, k/100 and k/1000 as float32, and 14 %
  of random float32 values, by a bit; it reads
  exactly every integer-valued literal below 10^15 and every exact dyadic decimal, 480,000 of them. So the backend
  writes a float as a literal only where its shortest decimal is its exact value, and otherwise as a static variable
  made from its float32 bits (`Support.f32_from_bits`), named after its shortest decimal (`FLOAT_0_1`). GDScript also
  keeps one constant for 0.0 and -0.0 within a function (run), so negative zero is `Support.NEG_ZERO`, computed, never
  a literal.
- **An int stored as a float.** IKEMEN GO's `ToF` of an int is `float32(int)`. The backend writes `float(i)` where the
  int's range stays within ±2^24, where every int is exact as a float32 (row 107 of probe 12, `5 / (enemy(1), life)`,
  at most 5), and otherwise stores the int into `round_f32` first, which rounds it (rows 207 and 254). Row 254,
  `var(302) - 2130706430`, is 16777217 and stored as 16777216: it fails if a large int is stored as a double (planted
  in `TestOpsTracePlants`, it reads 16777217).
- **Arithmetic.** Every float operation of a ported function rounds to float32 and every int operation that can
  overflow wraps to int32, through `support.gd` or inline, as spike S1 settled (`docs/spike-s1.md`). One exception,
  accepted under the owner's rule that only what a character can reach is matched: the input buffer counts its
  directions' ticks in a 64-bit int, which IKEMEN GO's int32 would wrap only after 2^31 ticks with no change, 414 days
  (`docs/vibugen-vs-ikemen.md`).
- **Licences.** The runtime is a port of IKEMEN GO's code and carries IKEMEN GO's MIT notice. The oracle's copied code carries IKEMEN GO's notice beside it.
  The rest, the harness's own code included, is vibugen's.

## Stubs

What the oracle's copied code reaches outside itself (`harness/oracle/stubs.go`). Each stub, and why it cannot change
a result the harness compares, or which field of a case varies it where it can.

| Stub | Stands for | Why it cannot hide a difference |
|---|---|---|
| `UndefinedFormatter` | `ToAny`'s value for an undefined value | Only for printing; nothing here calls `ToAny` |
| `OpCode`, `OC_range_*` | the range opcodes | `rangeCheck` only compares them by identity; the cases use all four |
| `BytecodeExp` | the compiled expression | The operators are its methods and read nothing from it |
| `sys.cgi[pn]` | the character's versions, read by `pow` | Varied: each `pow` case runs with and without the old bit order |
| `sys.printBytecodeError` | an error message | Prints only; changes no state |
| `Char` (`stubs_char.go`) | the fields the copied Char functions read and write | Every field the cases vary is set from the case; the rest are zero, which is the domain the runtime ports (no binding, no corner push, no hit offset) |
| `addX`, `addY`, `distZ`, `rdDistZ` | a hit off the ground, the z axis | Outside the cases' domain: each panics. No case reaches one (`zmin` and `zmax` are 0, so the copied `zEnabled` is false) |
| `ghv.standfriction`, `ghv.crouchfriction` | a get-hit's friction | Read only in move type H in physics S or C, where the case expects the port to stop without IKEMEN GO's code being run |
| `charGlobal`'s `movement` and versions | a character's stand and crouch friction, `yaccel`, `mugenversion` and `ikemenversion` | Varied: each posUpdate case sets the three constants (usually the common values, often an edge value or a random one), and each near case the versions, before and after MUGEN 1.0 and IKEMEN GO's |
| `sys.charList.idMap`, `SCF_over_ko`, `CSF_destroy` | the id lookup, a KO'd player out of the round, a helper being destroyed | The map is set from the case. The char cases leave the KO flag clear; the ko cases set it. Nothing sets the last: destroying a helper is not ported, and the runtime stops on it |
| `MaxPlayerNo` | the capacity of enemyNear's list | Changes no result |
| `getClsn` | a character's collision boxes | Group 3, the size box from `sizeToBox`, and group 2, the push case's boxes (in the runtime its animation frame's, chosen by `clsn2`; which frame is read only the trace tests check), with no ClsnOverride (not ported: never set); Clsn1, the attack boxes, panics, and no case reaches it |
| `flattenClsnProxies`, `isclsnproxy`, `hitdef.p2clsnrequire`, `ASF_projtypecollision`, `ASF_sizepushonly` | ClsnProxy helpers, a HitDef's box requirement, projectiles' trading, AssertSpecial's size push | The character alone, and none set: Helper's clsnproxy is IKEMEN GO's own, no HitDef runs before 1c, no projectile pushes, and AssertSpecial's sizepushonly is not ported |
| `Animation`'s frames, `sys.projs`, `ProjectileMax`, `ownProjectile`, `doscale` (`stubs_char.go`, `stubs_explod.go`) | what a projectile's functions reach: its elements' ticks and boxes, everybody's projectiles, how many one player may have, a helper that owns its own, `[Size]`'s `proj.doscale` | Set from each `shots` case, but for the limit, which `TestProjectileParams` reaches, and the helper's, which the runtime stops at by name |
| `xPlatformBound` | IKEMEN GO's platforms | Outside the cases' domain: it panics |
| `stOgi`, `stWgi`, `gi` | the state owner's, the working state's and the character's own global information | The character's own, but in the own cases and those Char cases of a thrown character: there the state owner's while minus is 0 (`stubs_state.go`'s `stateOwner`), of another version, as IKEMEN GO's. The edge cases set its versions, its localcoord (`screenWidth`) and `default.legacygamedistancespec` |
| `setCSF`, `hitPause`, `CSF_width`, `CSF_widthedge` | a special flag set, a hit pause, Width's two flags | The flag set in the case's character; the hit pause as the edge case gives it (actionRun's reset skipped) |
| `zDepthBound`, `RectIntersect`, `Rad`, `sizeDepth`, `offset`, `clsnAngle` | z, a rotated Clsn box, an IKEMEN GO offset | z is off (`zEnabled` false: the push cases never reach the z code), and a Clsn angle is IKEMEN GO's own (AngleDraw turns only the picture), so the angle is 0 and these panic; the offset is IKEMEN GO's own controller's, 0 |
| `bodyDistY` | P2BodyDist y for an IKEMEN GO character | Outside the cases' domain: such a case expects the port to stop |
| `size`, `sizeWidth`, `sizeHeight`, `power`, `powerMax` | the [Size] boxes, the widths and heights, power | Varied: each body case sets [Size]'s five values from a list of usual and edge values and the widths and heights as actionRun's reset does (char.go 11999-12008); each power case sets two to four players' power, maximum and side |
| `sys.intro`, `sys.maxPowerMode`, `sys.cfg.Options.Team.PowerShare` | the round's intro counter, the max-power mode, power sharing | The intro varied above or below 0 (below: power after the round ends, which needs round flow, and the case expects the port to stop); power sharing on and the max-power mode off, as IKEMEN GO's defaultConfig.ini and the pin have them (the runtime ports sharing on only) |
| `sys.chars`, `sys.charList` | the players and the run order | Set from the case: random lists of entities |
| `Error` (`stubs_cmd.go`) | the error a malformed command definition gives | A MUGEN character's compile ignores it and keeps the steps already made (compiler.go 8323-8330), and so do the cases, which include malformed definitions |
| `LogMessage`, `sys.appendToConsole`, `sys.cgi[pn].name` | where `ApplyBackwardCompatibility` writes its warnings | Print only; change no state |
| `sys.cfg.Input.SOCDResolution` | the game's SOCD setting | Varied: each command case sets it, 0 to 4 |
| `sys.gameWidth` | the game's width (a float32, as system.go 68 declares it), which physics S's stop and the camera read | Varied: each posUpdate case sets it, 320, 427, 640 or 1280, with the character's localcoord 240 to 1280; each camera case 320, 427 or 426.66666 |
| `sys.supertime`, `sys.pausetime`, their buffers, players and `endcmdbuftime`s | the pauses | Varied: one corner push in five has a super pause, which stops it; the own group's hits and pause cases set all of them |
| `sys.xmin`, `sys.xmax` | the players' x limits | Set by the copied limits in the camera sequences (`xLimits`, system.go 2906-2917); varied by each xScreenBound case, 290 apart or equal |
| `stageStub` (`stubs_camera.go`) | the stage's fields the camera and the bounds read: screenleft and screenright, its local scale, leftbound and rightbound, the whole stage's offset, its camera keys | Every one is set from the case, around the probes' stage, each key changed on about one case in four (localcoord with the screen edges it scales, the offset to 160) |
| `sys.cam` | the camera | A fresh `newCamera()` with the case's stage keys, as System.nextRound gives it (system.go 2500); a sequence case then sets its position, scale, y target, zoom-in delay, snap and the previous tracking |
| `sys.gameHeight`, `sys.heightScale`, `sys.logicSpeed` (for `gameLogicSpeed`), `sys.cfg.Config.ZoomActive` | the game's height, the window's height over it, the logic speed and the zoom switch | Varied: heightScale 1, 2, 3 (the pin's) or 4.5; the logic speed 60, 30, 90 or 1; the zoom switch on or off |
| `gsf`, `GSF_camerafreeze`, `sys.specialFlag` | AssertSpecial's global camera freeze | Varied: one case in fifty freezes the camera |
| `debugPaused` | the debug pause | False: a debug key the replays never press, as the runtime takes it |
| `tickNextFrame`, `tickInterpolation` | the frame's place among the ticks | True: at normal speed every frame is a tick frame. The interpolation is varied: 1, or in three interpolation cases of four less, as in a KO's slow motion |
| `StateBytecode`, `StateBlock`, `MaxLoop`, `roundState` (`stubs_state.go`) | a state, as a change of state reads it: whose it is and its controllers' persistence; the loop's limit; the round | Set from the case. The change waits for the character's next turn (minus is never 0 in these cases): `run` and `stateChange2` panic, and none is reached. The round is always in the fight, as the cases are |
| `selfState`, `sys.updateZScale`, `redLifeEnabled`, `PalFX.step` (`stubs_ko.go`, `stubs_hit.go`) | the KO's forced change to 5030, the z scale, red life, a palette effect's step | The change sets the state, its time and control, which the runtime's own change does too (its checks are the traces'); in the own cases the change is IKEMEN GO's own code; z and red life are off under the pin; the ko cases' characters have no palette effect |
| `sys.fightScreen.round`, `sys.winType` to `sys.effectiveLoss`, `sys.maxDraws`, `sys.curRoundTime` | the round | Varied: each ko case sets them, the countdown about each comparison. Single matches, no life sharing, no AI, as the pin runs; `winTrigger` and `lastHitter` are written and not compared (no ported reader) |
| `sys.envShake` | the screen's shake | IKEMEN GO's own type and functions (`ikemen_shake.go`), cleared before each hit case; two thirds of the own group's hits give one, and all it holds is compared |
| `Char.edgeWidth`, `acttmp`, `pushed` | Width's edge, the turn's pause state, a push on the tick before | Varied: each xScreenBound, track and interpolation case sets them; a track case with a binding expects the port to stop (the build refuses binding) |
| `Animation` (`stubs_blend.go`) | the fields `alphaToBlend` reads: the draw's and the frame's mode, the draw's alphas and the frame's interpolated ones | Every one is set from the case |
| `sys.allPalFX` | the screen's AllPalFX, which `getSynFx` stacks on a character's PalFX | Varied: each palette-effect case sets every field the copied functions read, on or off |
| `sys.brightness` | the screen's brightness, which a SuperPause or a fade lowers | Varied: a third of the blend cases set it, to 0, 0.3, 0.5, 0.7, 1.5 or a random value up to 1.2 |
| `gfx.SetUniformF` | the shader's gray, which `renderWithBlending` sets between SubAdd's two passes | Only SubAdd calls it, and a SubAdd case's result is the runtime's stop |
