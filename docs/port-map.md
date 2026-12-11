# The port map

Each function of the Godot runtime (`runtimes/godot/vibugen_runtime`) that is ported from IKEMEN GO, the IKEMEN GO
function it came from, and that function's lines at v1.0.0 (`../engines/ikemen-go-src`, tag `v1.0.0`). The runtime is
ported by hand, function by function (plan 7.4, D10), and each port is checked against IKEMEN GO's own function by
the differential harness (`runtimes/godot/harness`), or by a trace where the harness cannot link the function.

## Go's arithmetic: `core/support.gd`

Not IKEMEN GO's functions, but the Go semantics every ported function relies on: float32 rounding (`f32`), int32
wrapping (`i32`), Go's `int32(f)` conversion on amd64 (`i32_of`), and the bit and hex helpers the harness reads and
writes with. Checked through every operator case below. The math functions are Godot's built-ins, not ported (plan
7.4, "Math functions"): `harness/run.sh <work> math` compares `sin`, `cos`, `tan`, `atan`, `exp` and `log` with Go's
on 11 million arguments. On the ten million ordinary ones 0 float32 results differ, and a difference fails the check
(a cosine planted wrong on one argument: exit 1). On the million from 2^29 up it measures and does not fail: `sin`
differs on 844,982 and `cos` on 845,048, the others on none (`docs/vibugen-vs-ikemen.md`).

## IKEMEN GO's functions

| File | Runtime function | IKEMEN GO function | Lines at v1.0.0 | Checked by |
|---|---|---|---|---|
| `core/value.gd` | the value types `VT_NONE` to `VT_UNDEFINED` | `ValueType` | bytecode.go 75-83 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV` | `BytecodeValue` | bytecode.go 1086-1089 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.is_undefined` | `BytecodeValue.IsUndefined` | bytecode.go 1095-1097 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.to_f` | `BytecodeValue.ToF` | bytecode.go 1099-1105 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.to_i` | `BytecodeValue.ToI` | bytecode.go 1107-1112 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.to_b` | `BytecodeValue.ToB` | bytecode.go 1121-1126 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.set_f` | `BytecodeValue.SetF` | bytecode.go 1138-1144 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.set_i` | `BytecodeValue.SetI` | bytecode.go 1146-1148 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.set_b` | `BytecodeValue.SetB`; `Btoi` | bytecode.go 1154-1157; common.go 356-361 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `BV.set_undefined` | `BytecodeUndefined` | bytecode.go 1163-1165 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `neg` | `BytecodeExp.neg` | bytecode.go 1346-1355 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `bit_not` | `BytecodeExp.not` | bytecode.go 1359-1366 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `blnot` | `BytecodeExp.blnot` | bytecode.go 1368-1377 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `pow_` | `BytecodeExp.pow`; `Pow` | bytecode.go 1384-1420; common.go 128-130 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `mul` | `BytecodeExp.mul` | bytecode.go 1422-1432 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `div` | `BytecodeExp.div` | bytecode.go 1434-1450 | the harness, `ops`: 0 of 777,594 cases differ. Not run: the 62 cases on which IKEMEN GO's own `div` panics (a none-typed value divided by a float between -1 and 1 takes the int path and divides by 0; `docs/spike-s1.md`). There the runtime's GDScript prints a division-by-zero script error and carries on, which the kit's `--strict` makes a failed run, so the oracle writes no such case |
| `core/value.gd` | `mod` | `BytecodeExp.mod` | bytecode.go 1452-1463 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `add` | `BytecodeExp.add` | bytecode.go 1465-1475 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `sub` | `BytecodeExp.sub` | bytecode.go 1477-1487 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `gt`, `ge`, `lt`, `le` | `BytecodeExp.gt`, `.ge`, `.lt`, `.le` | bytecode.go 1489-1535 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `range_check` | `BytecodeExp.rangeCheck` | bytecode.go 1538-1582 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `eq`, `ne` | `BytecodeExp.eq`, `.ne` | bytecode.go 1584-1606 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `bit_and`, `bit_xor`, `bit_or` | `BytecodeExp.and`, `.xor`, `.or` | bytecode.go 1608-1642 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `bland`, `blxor`, `blor` | `BytecodeExp.bland`, `.blxor`, `.blor` | bytecode.go 1644-1675 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `abs_` | `BytecodeExp.abs`; `Abs` | bytecode.go 1677-1686; common.go 121-126 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `exp_`, `ln`, `log_` | `BytecodeExp.exp`, `.ln`, `.log` | bytecode.go 1688-1718 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/value.gd` | `cos_`, `sin_`, `tan_`, `acos_`, `asin_`, `atan_` | `BytecodeExp.cos` to `.atan` | bytecode.go 1720-1760 | the harness, `ops`: 0 of 777,594 cases differ; left out, where Godot's built-ins differ (`docs/vibugen-vs-ikemen.md`): the 4,432 `sin` and `cos` cases from 2^29 up and the 29,612 `asin` and `acos` cases outside [-1, 1], where IKEMEN GO's result is undefined and Godot's clamps the argument. **Equivalent** (sweep), read: the undefined guards. An undefined value holds NaN, which each function turns back into undefined; they would differ only on a float holding NaN, which no route makes |
| `core/value.gd` | `floor_`, `ceil_` | `BytecodeExp.floor`, `.ceil` | bytecode.go 1762-1788 | the harness, `ops`: 0 of 777,594 cases differ. **Equivalent** (sweep), read: the undefined guard and the NaN check after it, as for `cos_` |
| `core/value.gd` | `is_float_op` | the type test each operator inlines, `Min` | common.go 68-75 | the harness, `ops`: 0 of 777,594 cases differ |
| `core/entity.gd` | `hit_pause` | `Char.hitPause` | char.go 9281-9283 | the ops trace (`TestOpsTrace`, ticks 140 to 169) |
| `core/entity.gd` | `set_facing` | `Char.setFacing` | char.go 8263-8270 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **Unchecked** (sweep): no line; facing never flips in ops (p1facing is always 0) |
| `core/entity.gd` | `set_pos_x`, `set_pos_y`, `set_pos_z` | `Char.setPosX`, `.setPosY`, `.setPosZ`, with all false | char.go 7467-7507 | the harness, `char`, through posUpdate. **Unchecked** (sweep): the stops for a helper's enemy-near list |
| `core/entity.gd` | `pos_update` | `Char.posUpdate`; `Char.checkCornerPush` where it gives no push | char.go 9793-9867; 9718-9790 | the harness, `char`: 2,500 cases in physics N, and 500 in S, C and A where the port must stop; the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: binding, a hit off the ground, PosFreeze, a corner push and friction are not ported (physics other than N stops the run) |
| `core/redirect.gd` | `enemy` | `Char.enemy` | char.go 5100-5120 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169). the `n < 0` guard is an equivalent mutant: without it the loop finds no enemy at -1 either |
| `core/redirect.gd` | `is_enemy_of` | `Char.isEnemyOf` | char.go 5178-5198 | the harness, `char`: 3,000 cases, and through enemy |
| `core/world.gd` | `update_run_order` | `CharList.updateRunOrder` | char.go 13322-13374 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169). **Equivalent** (sweep): the priorities plus 1, which keep their order |
| `core/world.gd` | `action` | `CharList.action` | char.go 13376-13392 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: commandUpdate, actionPrepare and actionFinish are not ported (a pause or life 0 halts the world). **unchecked** (sweep): the call to the run order (two idle players are already in id order), the pause and KO stops, and with them the acting entity set at each; the halt's check after commandUpdate (no fixture's world stops there in a tick) and the acting entity's reset after a turn |
| `core/world.gd` | `char_update` | `CharList.update`, `Char.update` | char.go 13409-; 12314-12474 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only oldPos and minus: what the next tick reads in step 3. **unchecked** (sweep): the old position (posUpdate sets it too) |
| `core/world.gd` | `tick` | `System.action` | system.go 2794- | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only the entities' actions and charUpdate (`docs/tick-spec.md` section 2 lists the rest), and the halt, vibugen's own (below). **Unchecked** (sweep): the return after the halt's check at the tick's start (no fixture stops between ticks) and the check after charUpdate (which holds no stop yet) |
| `core/state_runner.gd` | `action_run` | `Char.actionRun` | char.go 11922-12192 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: the guard flag and hard-coded keys (control stops the run), states 5110 and 140, landing, the animation, the get-hit values, the screen bounds. **unchecked** (sweep): the guard on `minus` and disabled, the `minus` bookkeeping, states -4, -3, -2 and +1 (ops has none), the second change after +1, the current state's result and its stop for a common state, the facing and its p1facing, the state's time, the move-contact time, and the stops; checked: state -1, the change after it (probe 29, `TestBlockProbe`: its first traced tick starts with state -1's change into state 1000 waiting; without this call the second change makes it, and state 1000 runs twice in that tick and counts twice), the current state, the pause and hit-pause guards, posUpdate |
| `core/state_runner.gd` | `change_state` | `Char.changeState`, `Char.changeStateEx` | char.go 6758-6760; 6727-6756 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Without anim and ctrl; the automatic turn stops the run. probe 29 (`TestBlockProbe`): the loop that runs a change from the current state at once, its stateChange2 and its run of the new state. **unchecked** (sweep): whether the loop runs (probe 29's change, run instead after state -10, which it has none of, gives the same trace), the nesting count, its break and its reset (only a second change in the same tick reads them), the automatic-turn stop |
| `core/state_runner.gd` | `state_change_1` | `Char.stateChange1` | char.go 6561-6676 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Another localcoord, a hit pause or a missing state stops the run. **unchecked** (sweep): the previous state number, the state's time reset (no traced expression reads `time`), the result (only the loop that runs a change at once reads it, and without it the change runs after state -10, the same), the stops; checked: the new state number, the waiting change, the persistence counters' reset (probe 29) |
| `core/state_runner.gd` | `state_change_2` | `Char.stateChange2`; `StateBytecode.init` | char.go 6704-6725; bytecode.go 15527-15556 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **unchecked** (sweep): the state type, the move type and juggle (state 1000's equal the seed's), the call to the entry (state 1000 sets its own velocity, and its ctrl is the seed's), the result; checked: the physics, clearing the waiting change (probe 29: state 1000 entered again runs again and counts again) |
| `core/state_runner.gd` | `persist`, `counters`, `negative_counters`; the generated forms' blocks (`compiler/backend-godot`, `body` and `state`) | `StateBlock.Run`'s persistence and its hit-pause test, and `StateBytecode.run`'s counters, for the generated forms: the counter counted down before the triggers unless it holds MaxInt32 (persistent 0), the block run at 0 or less, the counter set to the persistence after the controller and not when the controller stopped the state; a state's counters are the entity's, a negative state's its player's; in a state whose block ignores the hit pause, each controller's own test of it | bytecode.go 4586-4610, 4728-4730; 15558-15571 | probe 29 (`TestBlockProbe`), Milestone 1b step 1: every row in every form, persistent 0, 2, 3 and 200 and two VarAdds included, E 600, V 600 and W 714 compared in each, 0 differ; swaps, each caught: the counter set to one more, persistent 0's set to 0. **Unchecked**: `ignorehitpause` and the hit-pause tests (vgblock never enters a hit pause; 1c's first hit probe), `negative_counters` (no fixture has a persistent block in a negative state), and a counter past 2^31 runs, which IKEMEN GO's int32 would wrap |
| `controllers/state_def.gd` | `clear_hit_count`, `clear_move_hit` | `Char.clearHitCount`, `Char.clearMoveHit` | char.go 4630-4639 | run by the ops trace; nothing they set is traced yet. **unchecked** (sweep): nothing traced reads them |
| `controllers/state_def.gd` | `set_ctrl` | `Char.setCtrl` | char.go 4785-4791 | the ops trace (`TestOpsTrace`, ticks 140 to 169) (E's control). **unchecked** (sweep): ctrl is 0 before and after the change |
| `controllers/state_def.gd` | `change_anim` | `Char.changeAnim`, in part: the number and the first element | char.go 4690-4716 | not checked: the runtime has no animation data, and a step-3 trace does not compare the animation |
| `controllers/state_def.gd` | `reset_hit_def` | `hitDef.reset` and the guard distances, from `stateDef.Run` | bytecode.go 4902-4911 | not ported: no HitDef exists before hits are ported, and nothing a step-3 trace compares reads one |
| `vm/exp.gd` | `push`, `push_i`, `push_f`, `pop`, `top`, `set_top`; `undefined` | `BytecodeStack.Push`, `.PushI`, `.PushF`, `.Pop`, `.Top`, an assignment to `*Top()`; `BytecodeUndefined` | bytecode.go 1186-1239; 1163-1165 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out). **Unchecked** (sweep): `push_f` of a NaN (no checked run pushes one: no literal is NaN, and the velocities and constants read are finite) |
| `vm/exp.gd` | the `OC_dup` and `OC_swap` cases, and `core/value.gd`'s `BV.copy`, which only Dup calls | `BytecodeStack.Dup`, `.Swap` | bytecode.go 1233-1239 | not run: no expression of the fixtures or Bola compiles to either |
| `vm/exp.gd` | `_jump_to_next` | `BytecodeExp.JumpToNext` | bytecode.go 1342-1344 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out) |
| `vm/exp.gd` | `eval_i`, `eval_f`, `eval_b` | `BytecodeExp.evalI`, `.evalF`, `.evalB` | bytecode.go 4427-4441 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out) |
| `vm/exp.gd` | `run` | `BytecodeExp.run`, for the opcodes `vm/exp.gd` dispatches on; any other opcode stops the run | bytecode.go 1894-2396 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out); probe 28 (`TestNonFiniteProbe`). The 32-bit `OC_jz` and `OC_jmp` and the `OC_sysvar` read are checked by `vgexpr`'s rows in the four-way check: a trigger line and a `cond` branch longer than 254 bytes, the only CNS that gets a 32-bit jump. **Unchecked** (sweep): `OC_jmp8`'s jump to the end (a zero offset), which IKEMEN GO's compiler emits only as a trigger's last opcode (compiler.go 7055), where jumping and going on are the same; a 32-bit `OC_jnz`, which shares `OC_jz`'s line and only ZSS emits (compiler.go 5760); and the stop for an opcode not ported: no checked expression has one, by choice |
| `vm/exp.gd` | `var_get` | `Char.varGet`, `.fvarGet`, `.sysVarGet`, `.sysFvarGet` | char.go 8010-8062 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out). **Unchecked** (sweep): a negative index, and a stored NaN read back (probe 28 stores one, and only the trace's V line reads it) |
| `vm/exp.gd` | `var_set` | `Char.varSet`, `.fvarSet`, `.sysVarSet`, `.sysFvarSet`, `.varAdd`, `.fvarAdd`, `.sysVarAdd`, `.sysFvarAdd` | char.go 8104-8198 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out); probe 28 (`TestNonFiniteProbe`): the NaN `fvarAdd` stores. probe 29 (`TestBlockProbe`): an int add to a variable already set. **Unchecked** (sweep): a negative index, and the value a store gives back for a NaN (only a `:=` reads it, and none stores a NaN) |
| `vm/exp.gd` | `_run_st` | `BytecodeExp.run_st` | bytecode.go 2398-2439 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out). Each family's `:=` store is checked: `vgexpr` stores to an fvar, a sysvar and a sysfvar. **Unchecked** (sweep): the stop, which the four add stores reach too: IKEMEN GO's compiler never emits them (bytecode.go 491), so they are not ported |
| `vm/exp.gd` | `_run_const`, `_velocity` | `BytecodeExp.run_const`, for `data.life`, `data.fall.defence_mul` and the ten velocities a character reaches (step 7: Bola's), each `gi().velocity`'s field times (320 / c.localcoord) / oc.localscl, with 320 / c.localcoord taken as c's local scale, which the runtime computes so for every entity (IKEMEN GO changes localscl alone in stateChange1, for a state owner of another localcoord: a reached stop in `core/state_runner.gd`, while which the two are equal; its port must make these read localcoord); any other stops the run | bytecode.go 2441-2971; 2547-2675 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,084 expressions, 6,543 distinct results, and 2,491 distinct literals run once, 0 differ (76 runs of `asin` or `acos` outside [-1, 1] left out); since step 7, 13 to 15 expressions with each velocity, over scenarios that give each its own random value and some players localcoord 640, 0 differ; planted, each caught: every velocity given walk.fwd's in the set-up, the plain form reading walk.back for walk.fwd, the interpreter's velocities unscaled. **Unchecked** (sweep): the stop |
| `vm/block.gd` | `run_state` | `StateBytecode.run` | bytecode.go 15558-15571 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`). **Unchecked** (sweep): the old-power flag's store, deleted (`enter` stores the same value first; the plant that flips it is caught), a negative state's counters (no fixture has a persistent block in a negative state), the empty-stack check, and the result (only the loop that runs a change at once reads it, to stop after a second change in the same tick, and no fixture has one); checked by probe 29 (`TestBlockProbe`): the state's own counters and their growth |
| `vm/block.gd` | `run_block` | `StateBlock.Run`, without loops and else blocks (CNS has none) and without the check for a block that changed state in a hit pause (only a change in a hit pause, which stops the run, arms it) | bytecode.go 4575-4732 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`). probe 29 (`TestBlockProbe`, interpreter form): a false trigger, persistence 0, 2, 3 and over 128, and the stop after a controller that changed the state. **Unchecked** (sweep): `ignorehitpause` in a hit pause (no fixture has a hit pause), and a nested block's stop (CNS has no nested block) |
| `vm/controllers.gd` | `parse_params` | `StateControllerBase.run`, its walk of the packed parameters | bytecode.go 4818-4839 | the ops trace, interpreter form (`TestOpsTrace`) |
| `vm/controllers.gd` | `_redirected` | `getRedirectedChar`: a redirectid stops the run | bytecode.go 4858-4874 | not run: no controller of the fixtures has a redirectid. Each controller's return when the redirect finds no one is unchecked (sweep) for the same reason |
| `vm/controllers.gd` | `_var_set` | `varSet.Run`; `Char.cnsVarSet`, sctrltype 0 and 1 (a parent's or root's variable stops the run) | bytecode.go 9626-9656; char.go 8064-8102 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`): VarAdd; probe 29 (`TestBlockProbe`): an int and a float VarAdd. **Unchecked** (sweep): the stop for sctrltype 2 to 5, a varType outside 0 to 3 |
| `vm/controllers.gd` | `_vel_set` | `velSet.Run` | bytecode.go 5858-5878 | the ops trace, interpreter form (`TestOpsTrace`). probe 29 (`TestBlockProbe`): y. **Unchecked** (sweep): z (no fixture sets it) |
| `vm/controllers.gd` | `_change_state` | `changeState.Run`, value and continue (anim, ctrl, readplayerid stop the run) | bytecode.go 5196-5222 | the ops trace, interpreter form (`TestOpsTrace`). probe 29 (`TestBlockProbe`): the change stops the block (a controller follows it). **Unchecked** (sweep): continue, and the stop |
| `vm/controllers.gd` | `enter` | `stateDef.Run` | bytecode.go 4891-4942 | the ops trace, interpreter form (`TestOpsTrace`). **Unchecked** (sweep): as for `state_change_2`'s call to the entry: the old-power flag's store, deleted (`run_state` stores the same value), the persist flags, juggle, velset (state 1000's `velset = 0, 0` is the seed's velocity), anim, ctrl (the seed's), and the stops |
| `core/world.gd` | `command_update` | `CharList.commandUpdate`, for the players: the input update, then Step. A pause, the automatic turn, the buffers' reset after the round (inputWait) and buffering through a hitpause stop the run; the AI and helpers' own commands are not ported | char.go 13236-13319 | probe 15 (`TestBlankCommandProbe`): ord's recovery on a+b and the configuration's blank recovery and menu, alone through `command_update`, ticks 0 to 119, 720 values, 0 differ; probe 30 (`TestCommandProbe`): ticks 141 to 1199 of both players, 21,180 `E` fields and 52,950 `V` values in each of the three forms, 0 differ; planted: without `Step`, 189 differ. **Unchecked** (sweep): a disabled player's skip, and the stops (a pause, the automatic turn, the buffers' reset after the round, buffering through a hitpause), which no fixture reaches, with the acting entity set around them |
| `core/entity.gd` | `update_fb_flip` | `Char.updateFBFlip`, by the facing; `input.fbflipenemydistance` at 0 or more stops the run | char.go 6508-6531 | probe 30 (`TestCommandProbe`): ticks 141 to 1199 of both players, 21,180 `E` fields and 52,950 `V` values in each of the three forms, 0 differ: P2 faces left; planted: the swap ignored, 64 differ. **Unchecked** (sweep): the stop for `input.fbflipenemydistance` at 0 or more, which no configuration here sets |
| `core/entity.gd` | `command`; `vm/exp.gd`'s `OC_command` case | `Char.command` and `BytecodeExp.run`'s `OC_command`, in the entity's own state: false with no commands (IKEMEN GO's `c.cmd == nil`); a redirect, and another player's state, stop the run; the AI's cheat is not ported | char.go 5343-5376; bytecode.go 2194-2213 | the four-way check (`TestExprsFourWay`): the expressions with `command`, on scenarios whose characters have no commands, as IKEMEN GO's driver's (`newChar`); probe 30 (`TestCommandProbe`): ticks 141 to 1199 of both players, 21,180 `E` fields and 52,950 `V` values in each of the three forms, 0 differ. **Unchecked** (sweep): the stops for a redirect and for another player's state, and the `keyctrl` test (every entity is a player's) |
| `core/entity.gd` | the time in the state, `state_time`, as `Time` reads it; `vm/exp.gd`'s `OC_time` case | `BytecodeExp.run`'s `OC_time`: `ss.time` | bytecode.go 2359-2360 | the four-way check (`TestExprsFourWay`): 441 expressions, over scenarios whose state time is random on both sides, 0 differ; planted: the set-up's time off by one, caught; read as the state number in either form, caught (swap check) |
| `core/entity.gd` | `is_helper`; `vm/exp.gd`'s `OC_ishelper` case | `Char.isHelper` and `BytecodeExp.run`'s `OC_ishelper`, for an entity that is no helper (false); a helper's id and index is a reached stop until Helper is ported | char.go 5513-5571; bytecode.go 2266-2269 | the four-way check: 27 expressions, 0 differ. **Unchecked** (sweep): the helper's branch, which no entity reaches yet, and the order of the two arguments, which no player's answer depends on |
| `core/entity.gd` | `num_helper`, `num_target`, `num_proj_id`, over `core/world.gd`'s `helpers` and `projectiles` and the entity's `targets`; `vm/exp.gd`'s `OC_numhelper`, `OC_numtarget` and `OC_numprojid` cases | `Char.numHelper`, `.numTarget`, `.numProjID`, and `BytecodeExp.run`'s cases for them: an undefined id gives undefined; each counts a real list, the world's (`sys.chars[i][1:]`, `sys.projs[i]`) or the entity's targets, which stays empty until Helper, HitDef and Projectile are ported, and an entry in one is a reached stop | char.go 5919-5934, 5968-5983, 5950-5966; bytecode.go 2291-2300 | the four-way check: 15, 12 and 2 expressions, and vglogic's three asked of an id that a zero divisor makes undefined, 0 differ; the undefined id read as a count, in the plain form and in the interpreter, each caught (swap check). **Unchecked** (sweep): the three stops (every list is empty), and which count each opcode or method answers (each is 0) |
| `input/command_list.gd` | `add_rows`, `command_of` | none: a character's command data (`chars/<name>/data/commands.tres`, `input/command_set.gd`), which the backend writes, read into commands | | the harness, `cmd`: the cases' commands are given as such rows; probe 30 (`TestCommandProbe`): ticks 141 to 1199 of both players, 21,180 `E` fields and 52,950 `V` values in each of the three forms, 0 differ, from the backend's data |
| `input/input_reader.gd` | `reset`, `socd_resolution`, `_resolve` | `InputReader.Reset`, `.SocdResolution` (its `resolveUD` and `resolveBF`, one function here) | input.go 436-438; 497-631 | the harness, `cmd`: 20,000 cases, 0 differ, each with one SOCD method: 0 in 12,117, and 1 to 4 in about 2,000 each. Planted (`harness/cmd_plants.py`): methods 1 and 3 swapped, 643 cases fail |
| `input/input_buffer.gd` | `reset` | `InputBuffer.Reset` | input.go 687-693 | the harness, `cmd`: 20,000 cases, 0 differ: 1,629 have a tick with no input, which resets the buffer |
| `input/input_buffer.gd` | `update_input_time`, `_advance` | `InputBuffer.updateInputTime`, without L and R (they are B and F by the facing, and only keys the scope refuses read them) | input.go 696-759 | the harness, `cmd`: 20,000 cases, 0 differ: every counter and its previous value are compared after every tick. **Equivalent** (sweep), read: the previous values' defaults, which the first update sets before anything reads them |
| `input/input_buffer.gd` | `state` | `InputBuffer.State`, for U, D, B, F, their diagonals and the ten buttons; L, R, their diagonals and N stop the run | input.go 763-1387 | the harness, `cmd`: 20,000 cases, 0 differ: all 156 keys the scope allows (the 8 directions with or without `/`, `~`, `$` and a charge; the 10 buttons with or without `/`, `~` and a charge), and 515,689 distinct matcher states after a tick; 76 cases that must stop, and do. Planted (`cmd_plants.py`): a sibling counter in `$UB`'s release (52 cases fail) and in `$DB`'s hold (831). **Equivalent** (sweep), read: the value returned after the stop (the run stops after the tick). **Equivalent**, planted: a button release without its `button_prev[i] > 0` term (no case fails: `state` then reads 0 instead of a negative number, and every reader compares it with `> 0` or `== 1`) |
| `input/input_buffer.gd` | `state_charge`, `_recent`, `_charge` | `InputBuffer.StateCharge`, for a released key; a held key's charge (after `/`, IKEMEN GO's only) stops the run | input.go 1390-1776 | the harness, `cmd`: 20,000 cases, 0 differ. The int32 wrap in `_charge`, where IKEMEN GO negates the MinInt32 `ignoreRecent` gives: 402 cases fail without it (`cmd_plants.py`). Planted too: a sibling in `DB`'s charge (183 cases fail) and in `$UF`'s (125). **Equivalent** (sweep), read: the value returned after the stop, and the last `return 0`, which no released key reaches (each returns before it) |
| `input/command.gd` | `clear` | `Command.Clear` | input.go 2420-2432 | the harness, `cmd`: 20,000 cases, 0 differ |
| `input/command.gd` | `step` | `Command.Step`, without its AI arguments (ai, isHelper) and without buffering through a hitpause or a pause (hpbuf, pausebuf, extratime): a known hole in the matcher, not a stop. `step` has no such arguments, and nothing stops a run that would need them until the steps that port their caller, `CharList.commandUpdate` (1c, 1d). `\|` stops the run | input.go 2435-2601 | the harness, `cmd`: 20,000 cases, 0 differ: 14,997 have a command that completes. Planted (`cmd_plants.py`): curtime's `<` as `<=` (6,094 cases fail), a step timer's `>` as `>=` (618), a charge's `<` as `<=` (1,183), `charge_time > 1` as `> 0` (638), a press's `== 1` as `>= 1` (14,098), no curtime reset when step 0 completes (5,487), the previous step kept on a match (8,507), no buffer countdown (14,692). **Equivalent**, planted: `maxi(cur_buf_time, max_buf_time)` as `max_buf_time` (no case fails: curbuftime exceeds maxbuftime only through extratime, not ported, or AssertCommand, IKEMEN GO's only). **Equivalent** (sweep), read: the return for a command with no steps (the rest of Step changes nothing on one), the AND loop's `break` (the keys after it are read for nothing), the return after `\|`'s stop (the run stops after the tick). **Unchecked** (sweep): the `continue` after a completed step outlives steptime. With steptime equal to time, as every MUGEN character has it, a step outlives it only when step 0 completes again after later steps did and a `>` then undoes the newest step; without the `continue`, curtime counts one tick more, the next Step clears it, and no trigger reads curtime [read]; probe 34 (`TestBolaCommandProbe`): Bola's own 99 command names through the matcher on its replay, 2,480 ticks of both players, against IKEMEN GO's own matcher with P1 facing right throughout and with the stock run's own facing (P1 turned for 340 ticks), 0 differ in each; and stock's own `command()` on every name of that run, through the command overlay, equals IKEMEN GO's matcher (`oracle/probes/p34-bola-commands.md`) |
| `input/command.gd` | `greater_check_fail`, `_check_key` | `Command.GreaterCheckFail`, for B and F; a step with L or R stops the run | input.go 1790-1861 | the harness, `cmd`: 20,000 cases, 0 differ; the stop for a step with L or R: 4 cases (`F, >x+L`, where x not pressed fails the step before L is read; `cmd_plants.py` removes the check: 4 fail). Planted: `_check_key`'s release test inverted (1,032 cases fail). **Equivalent** (sweep), read: the value returned after the stop (the run stops after the tick) |
| `input/command_list.gd` | `input_update` | `CommandList.InputUpdate`, its end for a character: B and F from L and R by the facing flag, SOCD, the buffer | input.go 2801-2825 | the harness, `cmd`: 20,000 cases, 0 differ: 1,501 turn in the middle of their stream. The oracle's side is written by hand too (`cmdTick`), from the same lines: read, not run against IKEMEN GO as a whole, until probe 30 |
| `input/command_list.gd` | `add` | `CommandList.Add` | input.go 2923-2940 | the harness, `cmd`: 20,000 cases, 0 differ: 5,167 define a name twice |
| `input/command_list.gd` | `step`, `clear_name` | `CommandList.Step`, `.ClearName` | input.go 2887-2909; 2873-2884 | the harness, `cmd`: 20,000 cases, 0 differ. **Equivalent** (sweep), read: `step`'s clear of a completed command (its own Step cleared it already, as in IKEMEN GO) and its reset of `complete_frame` (only `clear_name` reads it, on commands already cleared). **Unchecked** (sweep): `clear_name`'s guard for a name not in the list (only a completed command's name reaches it) |
| `input/command_list.gd` | `buf_reset` | `CommandList.BufReset` | input.go 2911-2920 | the harness, `cmd`: 20,000 cases, 0 differ: 1,629 have a tick with no input |
| `input/command_list.gd` | `at`, `get_state` | `CommandList.At`, `.GetState`; `Char.command`'s loop over `At` | input.go 2943-2967; char.go 5343-5376 | the harness, `cmd`: 20,000 cases, 0 differ: every name's state after every tick. **Unchecked** (sweep): the guard for an index outside the list (the harness reads only the names the list has) |
| `rendering/blend.gd` | `alpha_to_blend` | `Animation.alphaToBlend` | anim.go 831-871 | the harness, `blend` (`TestBlendCases`): 20,000 cases, 0 differ: the draw's and the frame's mode (default included), alphas from -1 to 300, the frame's interpolated alphas, the brightness (a third of the cases not 1) |
| `rendering/blend.gd` | `passes` | `renderWithBlending`, for an indexed sprite (source factor SrcAlpha) with PalFX neutral | render.go 770-940 | the harness, `blend`: 20,000 cases, 0 differ, each pass's blend and alpha to the bit (a darkening then an add 7,965; a SubAdd stop 4,560; a darkening then a subtract 3,891; drawn over 1,575; a darkening alone 1,294; an add 324; a subtract 316; nothing 75); the swap check, 11 of 11. **Equivalent** (sweep), read: the four fast paths' conditions (with no `invblend`, the general path gives the same passes). **Not ported**: SubAdd (a stop by name), `invblend` and `neg` (PalFX's, with `getFinalPalFx`), a true-colour sprite's source factor One |
| `rendering/blend.gd` | `SHADER_OF`, `material_for` | none: each pass's GL blend as a Godot material | | probe 32's golden image (`TestGoldenImage`): the swap check's 4 table swaps and 6 sweep mutants fail it; `golden_plants.py` 9 of 9. The golden image needs a display and a GPU renderer: on a machine without them those 4 swaps, the 6 mutants and the plants cannot be judged, and the swap check reports the swaps as not judged, not caught (`swaps.py`, read: this machine has a GPU, so that path has not run) |
| `rendering/palfx.gd` | `get_final`, `get_syn_fx`, `synthesize`, `clear` | `PalFX.getFinalPalFx`, `.getSynFx`, `.synthesize`, `.clear` (`clearWithNeg(false)`) | image.go 177-207, 95-123, 351-408, 83-93 | the harness, `palfx` (`TestPalfxCases`): 20,000 cases, 0 differ: the shader's PalFX to the bit (17,774 distinct) and the character's PalFX after the call (which `getSynFx` clears and turns on for a subtracting draw under AllPalFX); every field the functions read varied, AllPalFX on and off, no PalFX, both alphas 0 in a quarter of the cases; the swap check, 11 of 11. **Equivalent** (sweep, 80 mutants, 64 caught), read: the 9 field defaults (every case sets them; a PalFX `get_syn_fx` makes is cleared and set before they are read), 6 lines of `copy` (fields of the copy that neither `synthesize` nor `get_final` reads), and `e_invertall = false` where it is already false. **Not ported**: the PalFX over time (`PalFX.step`: the duration, the sine cycles, the interpolation) and the controllers that set it; the draw does not pass `get_final`'s values to the shader yet (`Blend.material_for` sets PalFX neutral), nor do `Blend.passes` take its `invblend`, `neg` and `add` as `renderWithBlending` does: both come with the draw (1d). A PalFX the runtime makes will read the defaults: checked then |
| `rendering/palette_palfx.gdshaderinc`, `palette_palfx_mix.gdshader`, `_add`, `_sub` | the sprite shader | `sprite.frag.glsl`, for an indexed sprite | sprite.frag.glsl 41-131 | probes 32 and 33's golden images: the palette lookup (189 of the 256 entries: vggold's 0 to 6, and Bola's 189 from 0
to 255; 67 entries no golden image draws), a palette entry's alpha, a pass's alpha and the darkening, under the Compatibility renderer within 1 a channel of IKEMEN GO's shots (exact but in the two-pass modes) and exact under Forward+. **Unchecked: the PalFX math (hue, invertall, colour, add, mul) and the tint**, which no golden image with PalFX neutral can fail, until 1d's golden image with PalFX. **Not ported**: the flat colour, the trapezoid, the mask of -1, true colour (no character's sprite draw reaches the first three; the fourth is not baked) |

`vm/opcodes.gd` holds IKEMEN GO's opcode values and the parameter ids of the four controllers the interpreter runs. It
is written by `compiler/backend-godot` (`VMTables`) from the cut compiler's own tables, and `TestVMTables` keeps it
equal to them. Each of its 981 names occurs in `bytecode.go` as IKEMEN GO spells it, case included; that was checked
once, by search, when the table was made. `vm/char_vm.gd`, which reads a character's compiled bytes into the
registry, is vibugen's own.

What the runtime does at a branch of IKEMEN GO's it has not ported is vibugen's own (the owner's rule, 2026-12-11;
`docs/vibugen-vs-ikemen.md`): `core/unported.gd` (`written`, `reached`, `clear`, and the acting entity the world sets
around each entity's part of a tick) and the halt in `core/world.gd` (`check_halt`, the `halted` signal, and the checks
in `tick`, `action` and `command_update`). `TestUnportedTable` keeps `compiler/backend-godot/unported_table.go` equal
to the runtime's `written` stops, and `TestUnportedDetectors` gives each id a detector in the compiler. The
interpreter's stops (`vm/`) are all `reached`, by decision: it is a benchmark instrument, not a form a game gets, and
the table's generator fails on a `written` one there. `TestHalt` runs the fixture `vghalt` in a release and a debug
export and checks the halt against what was written down before the first run: its tick, its reason with the acting
entity, one signal, nothing moved over ten ticks more, and the rest of the halted tick dropped. A plant of each of no
early return in `tick`, no guard in `check_halt` and a tick that goes on to `char_update` fails it, and a second
player, which acts after the first, shows the check after each turn: its turn in the halted tick does not run. The
sweep over the halt's lines (73 mutants, then the turn loop's 26 again with the second player) leaves **unchecked**,
besides the stops no fixture reaches (listed in the rows above): `Unported.clear` and the world's call to it (no test
runs a second world after a halt in one process), the error each stop pushes (a log line nothing reads, by design),
`halt_tick`'s value before a halt, and `check_halt`'s guard for a world already halted (`tick`'s own early return
stands in front of it).

**A known limit: one halt per process.** `Unported.reason` is a static, the process's, and a new world clears it. So
one world at a time halts by it: two worlds alive at once (rollback's copies, several tests in one process) would
share one reason, and the first to check would take the other's. To revisit when two worlds can exist.

**Two ids reserved for the drawing step.** The baker refuses nothing yet: a true-colour sprite (SFF v2 PNG of 24 or
32 bits) and an indexed sprite with a palette of its own are not baked, and drawing one is to stop by name. No runtime
code draws a sprite yet, so today they are reached, not written (the orchestrator's ruling, 2026-12-11); the ids
`sprite.true_colour` and `sprite.own_palette` are kept for them when the draw is ported. On that day the baker found
neither in Bola, in any committed fixture, or in any of the 101 benchmark characters that reach the backend (counted
locally; an indexed sprite with its own palette, were it common in SFF v2, would have to be drawn, not refused).

**The backend's distance to Bola** is `compiler/backend-godot/testdata/bola-refusals.md`, which `TestBolaRatchet`
keeps: every reason the backend has no form for, in every unit Bola writes (its controllers and its states' entries,
dead branches included), each with how many units hold it, and the build's first reasons beside it for reading. The
census behind it (`censusReasons`) goes through the backend's own gates (`actionRefusal`, `loweredKinds`, `trigRefusal`,
`redirectRefusal`, `checkBlock`, `enter`) and its own lowering, and `TestCensus` holds it to the build on Bola and
every committed fixture: each refused unit's first reason is among the census's, and each written unit has none. The
ratchet fails when a count rises and, until the table is rewritten, when one falls; `VG_UPDATE_GOLDEN=1` will not write
a rise. Known refusals the table does not show because Bola holds none: a `[Statedef]`'s `velset` of an int, which needs
a scratch slot a state's entry does not declare (0 in Bola; `TestStatedefVelsetScratch` reproduces it).

## Sprites and palettes

Nothing of IKEMEN GO's sprite and palette decoding is ported: the baker (`compiler/assets`,
`compiler/backend-godot/assets.go`) reads a character through IKEMEN GO's own readers in the cut, `loadSff` and its
sprite readers, and `Char.loadPalettes` with `readActPalette`, its palette textures patched out (`cut/patch.py`).
What `Char.load` sets up for `loadPalettes` is set up by hand (`compiler/cns/vg_assets.go`, `vgPalettes`: the .def's
palette files and `[Palette Keymap]`, the list copied from the SFF's; char.go 3163-3172, 3863-3901, 4271-4285). That
set-up is read, and run only against answers written before the run (vggold: 2 palettes of 16 colours, 1,1 and 1,2;
Bola: its SFF's 2 and its 12 `.act` files after them): both sides of the round trips below go through it, so they
cannot check it. `TestBakeRoundTrip` compares what the baker writes with the cut's `-assets` decode on 18 committed
characters, whose sprites and palettes are 2 distinct sets (the synthetic fixtures' 4 sprites, SFF v2; Bola's 277,
SFF v1 with 12 `.act` files), and `TestBakeBenchmarkChars` on the local benchmark characters (91 baked, 0 differ).
Branches of `loadPalettes` no committed character reaches, so **unchecked**: an SFF v2 character's `.act` files (over a
palette of the SFF's, or after them), an SFF v1 character whose first palette file is not `pal1` (its remap of
palette 0 is reset at the round's start before anything is drawn, so only its table entries remain), a palette file
named but missing, and the keymap. `rendering/sprite_set.gd` holds what the baker writes and ports nothing.

**The palette map is not baked** [read; to run when `RemapPal` is ported]: `Char.loadPalettes` runs when a character
joins the match (script.go 3108), and `runMatch` then calls `resetRound` (system.go 4048), whose `ResetRemap` for a
character's first round (system.go 2528) undoes any remap the loader made before anything is drawn; for SFF v1 it then
remaps 1,1 to the chosen palette with sprites 0,0's and 9000,0's palettes, which the runtime is to do from the
palette table and the SFF's version. The selected palette of an SFF v2 character reaches the draw through the common
states' state 5900 (`remapPal{source: 1, 1; dest: 1, palNo}`, IKEMEN GO's `data/common1.cns.zss`), which vibugen's own
common states will have to do as well.

**Not baked yet, a stop by name when drawn:** true-colour sprites (SFF v2 PNG of 24 or 32 bits, `Sprite.coldepth` above
8, which IKEMEN GO draws with no palette and, by default, bilinear filtering: `RGBSpriteBilinearFilter`). The sprite set
records them as `KIND_TRUE_COLOUR`; the draw, not written yet, is to stop on one by name. No local benchmark character
has one (99,124 sprites). An indexed sprite with a palette of its own (`Sprite.GetPal`'s first branch) is recorded and
stopped on the same way; in the cut's readers only a true-colour sprite has one.

## What no test catches yet

A mutation sweep (`runtimes/godot/harness/sweep.py`) changes one line of the runtime at a time and runs the checks on
each, cheapest first, stopping at the first that catches it: the trace tests (`TestOpsTrace` in its three forms, and
`TestNonFiniteProbe`), the harness's Char cases, its command cases (first, for the command matcher's files), the
four-way check (`TestExprsFourWay`, without its plants), and the harness's operator cases. A statement becomes `pass`, a condition `false`, a field's default changes, and a `return`
changes by its function's type: a bool is negated, a number gets 1 added, an object becomes null. Local declarations are
not changed. Every file of `vibugen_runtime` is swept but `vm/opcodes.gd`, which `TestVMTables` checks.

Run on the runtime of the commit "Probe 28: floats that are not finite, on the oracle and in the three forms": 650
mutants, 391 caught (first by the trace tests 294, the Char cases 30, the four-way check 23, the operator cases 44), 259
caught by nothing. 105 of the mutants were `return`s, and 47 of those were caught by nothing. The sweep runs neither the
math check nor `TestFloatLiterals`: `Support.NEG_ZERO` made 1.0, which the sweep misses, fails `TestFloatLiterals`
(planted by hand once). `BV.is_none` and `exp.gd`'s `push_b`, which had no caller, were removed after the run.

The 259 are stops for branches not ported, with their conditions; field defaults the seed overwrites or nothing reads;
equivalent mutants (the run order's keys plus 1 keep their order, Go's NaN plus 1 is NaN, the undefined guards above);
the reduction `go_sin` and `go_cos` used for |x| at least 2^29 (`_trig_reduce` and its 64-bit helpers, since removed: the
runtime uses Godot's `sin` and `cos`), which no check reached, the math check's arguments staying within ±1e4; and logic no fixture exercises, which the rows above name as
"unchecked". Caught by nothing, by file: `state_runner.gd` 67 of 82, `exp.gd` 41 of 145, `controllers.gd` 40 of 61,
`entity.gd` 30 of 53, `value.gd` 22 of 136, `block.gd` 21 of 30, `support.gd` 13 of 79, `world.gd` 10 of 29,
`state_def.gd` 8 of 8, `char_vm.gd` 3 of 8, `char_data.gd` 2 of 4, `redirect.gd` 1 of 12, `unported.gd` 1 of 3. The most
are in `state_runner.gd`, as step 3's sweep found. The largest new gap is the interpreter's `run_block`: no traced
fixture has a false trigger whose controller would change what a trace compares, a persistent block, or a controller
after a change of state. A row stays unchecked until a fixture reads what it does.

Run again on the commit "harness: probe 29 among the sweep's and the swap check's trace tests", over the five files
probe 29 reaches (`state_def.gd`, `state_runner.gd`, `block.gd`, `controllers.gd`, `exp.gd`): 318 mutants, 179 caught
(first by the trace tests 166, the four-way check 13), 139 caught by nothing: `state_runner.gd` 62 of 82,
`controllers.gd` 37 of 61, `exp.gd` 20 of 137, `block.gd` 12 of 30, `state_def.gd` 8 of 8. Of the 177 the run above
left in these files, 30 are caught now (by probe 29 and `vgexpr`), 8 went with the code they changed (the lines of
the four add stores, and `push_b`), and none is new. The rows above say which.

Run again over `support.gd` and `value.gd` once the runtime used Godot's `sin` and `cos` (8 at once, `--jobs 8`): 157
mutants, 133 caught, 24 caught by nothing: `support.gd` 3 of 22 (was 13 of 79: ten went with the reduction), `value.gd`
21 of 135 (was 22 of 136: `BV.is_none` went). Two of `support.gd`'s are new and equivalent: `f64_from_bits` and
`f64_bits` with 1 added, which the sine and cosine constants read before; now only `GO_NAN`, a NaN that adding 1 keeps,
and the harness, which compares both sides through it, read them. The third is `NEG_ZERO`, which `TestFloatLiterals`
catches and the sweep does not run.

Every verdict above was judged again on 2026-12-11 under the rule that a check which could not run (the kit did not
start or run Godot, a test skipped, a harness run wrote nothing) is an error, not a catch (`sweep.py`): 584 mutants,
every file of the runtime as it now stands (the seven files swept last, 475, and `entity.gd`, `world.gd`,
`redirect.gd`, `char_vm.gd`, `char_data.gd` and `unported.gd`, 109). None changed and none was left unjudged; four of
the catches are hangs the kit's timeout ends (`value.gd` 103 and 114, `exp.gd` 267, `world.gd` 43).

Run over the command matcher's five files (`vibugen_runtime/input`, 8 at once, the command cases first): 289 mutants,
257 caught, all by the command cases, 32 by nothing: `command.gd` 13 of 79, `input_buffer.gd` 8 of 142,
`command_list.gd` 6 of 25, `command_key.gd` 5 of 11, `input_reader.gd` 0 of 32. Of the 32, 15 are field defaults that
`_init` or the first update overwrites, and a `fill` of what `resize` already filled; the rows above name the other 17. Two
of them, the stop in `greater_check_fail` for a step with L or R and its condition, are caught since by four cases
added for them (planted: 4 of the 76 stop cases differ without either line; `cmd_plants.py` keeps the check's).

Run over the lines the command trigger and `commandUpdate` added (`--only` with line ranges; `world.gd`, `entity.gd`,
`exp.gd`, `char_vm.gd`, `command_list.gd`, `char_data.gd`), with probe 30 among the trace tests: 45 mutants, 23 caught
(first by the trace tests 12, the command cases 7, the four-way check 4), 22 by nothing: the defaults of `input_held`
and `fb_flip`, which every tick sets before it reads them, and the branches no fixture reaches, which the rows above
name.

`runtimes/godot/harness/cmd_plants.py` plants what the sweep cannot: a bound, an operand, a sibling counter, a table
entry of the matcher, each against the command cases, under the sweep's rule (a catch is a check of behaviour that
fails; a harness failure is an error). On the commit that added it: 18 plants, 16 caught, and the 2 it calls
equivalent, with their reasons, not caught (it fails if one is).

A swap check (`runtimes/godot/harness/swaps.py`) asks the sweep's question of the wiring: is each operator joined to
the right function, in each form? Each swap rewires one thing to a sibling: in the interpreter, an entry of `exp.gd`'s
dispatch (a comparison, an arithmetic or bitwise operator, a logical operator, a unary one, `pow`, the range bounds,
`ifelse`'s branches, the jumps' sense, the variable families of the reads and of the `:=` stores) and `controllers.gd`'s
VarSet families; in the plain form, `lower.go`'s operator table, its range bounds, its logical and unary writers,
`ifelse` and `cond`; in the fallback form, `fallback.go`'s; and in both, the variable families of `lower.go` and of
`godot.go`'s VarSet. Each swap must fail a check of behaviour, the trace tests (`TestOpsTrace`, `TestNonFiniteProbe`,
`TestBlockProbe`) or the four-way check; `TestOpsGolden`, which compares text, is not run. On the commit "harness:
probe 29 among the sweep's and the swap check's trace tests": 147 swaps (interpreter 57, plain 38, both generated forms
6, fallback 46), and each fails a check. Before the fixture `vgexpr`, the same check on 147 swaps left one that no check
failed, the sense of the interpreter's 32-bit `OC_jz`: in a CNS state `&&` and `||` compile to `bland` and `blor`, with no
jump, and only a trigger line or a `cond` branch longer than 254 bytes gets a 32-bit jump. `vgexpr` has both. Two jumps
cannot be reached from a CNS file and stay unchecked: a 32-bit `OC_jnz`, which only ZSS emits, and `OC_jmp8` to the end,
which IKEMEN GO's compiler emits only as a trigger's last opcode, where jumping and not jumping are the same. The
Command trigger's negation joined with probe 30, the trace tests now including `TestCommandProbe`: in both generated
forms (`triggers.go`) and in the interpreter (`OC_command`), each fails the trace tests, 161 swaps in all. The early
stops of a folded trigger, `and_then` and `or_else`, joined in step 7 of Milestone 1a, with the fixture `vglogic` and
`TestLogicForms`, which runs its controllers tick by tick in the three forms: in the plain form (`lower.go`'s
`shortCircuit`), which form is read, `and` and `or` for two bools, the parentheses of the right side, the branch the
right side runs on, the constant and the truth the deciding operand takes; in the fallback form, which form is read and
the sense of its test. Each of the 12 fails `TestLogicForms`; 200 swaps in all. The triggers of step 7's item 3:
`Time` read as the state number, in the plain form and in the interpreter, and the velocity constants unscaled in the
plain form and one read under another's name in the interpreter, each fails the four-way check; 204 swaps in all.
`IsHelper`'s arguments and the three counts' wiring join when helpers, targets and projectiles exist: today every
entity is a player with empty lists, and any wiring gives the same answers. An undefined id read as a count, in the
plain form and in the interpreter, each fails the four-way check on vglogic's rows; 206 swaps in all.
