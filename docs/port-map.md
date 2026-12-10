# The port map

Each function of the Godot runtime (`runtimes/godot/vibugen_runtime`) that is ported from IKEMEN GO, the IKEMEN GO
function it came from, and that function's lines at v1.0.0 (`../engines/ikemen-go-src`, tag `v1.0.0`). The runtime is
ported by hand, function by function (plan 7.4, D10), and each port is checked against IKEMEN GO's own function by
the differential harness (`runtimes/godot/harness`), or by a trace where the harness cannot link the function.

## Go's arithmetic: `core/support.gd`

Not IKEMEN GO's functions, but the Go semantics every ported function relies on: float32 rounding (`f32`), int32
wrapping (`i32`), Go's `int32(f)` conversion on amd64 (`i32_of`), and the bit and hex helpers the harness reads and
writes with. Checked through every operator case below. `go_sin` and `go_cos` are a port of Go's `math.Sin` and
`math.Cos` (`src/math/sin.go`, `trig_reduce.go`, and `math/bits`' `Mul64`, `Add64` and `LeadingZeros64`), under Go's
BSD licence; checked by `harness/run.sh <work> math`: 0 of 10 million float32 results differ from Go's. Its arguments
stay within ±1e4, so the reduction both use for |x| at least 2^29 (`_trig_reduce`) is not checked.

## IKEMEN GO's functions

| File | Runtime function | IKEMEN GO function | Lines at v1.0.0 | Checked by |
|---|---|---|---|---|
| `core/value.gd` | the value types `VT_NONE` to `VT_UNDEFINED` | `ValueType` | bytecode.go 75-83 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV` | `BytecodeValue` | bytecode.go 1086-1089 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.is_undefined` | `BytecodeValue.IsUndefined` | bytecode.go 1095-1097 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.to_f` | `BytecodeValue.ToF` | bytecode.go 1099-1105 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.to_i` | `BytecodeValue.ToI` | bytecode.go 1107-1112 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.to_b` | `BytecodeValue.ToB` | bytecode.go 1121-1126 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.set_f` | `BytecodeValue.SetF` | bytecode.go 1138-1144 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.set_i` | `BytecodeValue.SetI` | bytecode.go 1146-1148 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.set_b` | `BytecodeValue.SetB`; `Btoi` | bytecode.go 1154-1157; common.go 356-361 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.set_undefined` | `BytecodeUndefined` | bytecode.go 1163-1165 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `neg` | `BytecodeExp.neg` | bytecode.go 1346-1355 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `bit_not` | `BytecodeExp.not` | bytecode.go 1359-1366 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `blnot` | `BytecodeExp.blnot` | bytecode.go 1368-1377 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `pow_` | `BytecodeExp.pow`; `Pow` | bytecode.go 1384-1420; common.go 128-130 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `mul` | `BytecodeExp.mul` | bytecode.go 1422-1432 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `div` | `BytecodeExp.div` | bytecode.go 1434-1450 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `mod` | `BytecodeExp.mod` | bytecode.go 1452-1463 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `add` | `BytecodeExp.add` | bytecode.go 1465-1475 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `sub` | `BytecodeExp.sub` | bytecode.go 1477-1487 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `gt`, `ge`, `lt`, `le` | `BytecodeExp.gt`, `.ge`, `.lt`, `.le` | bytecode.go 1489-1535 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `range_check` | `BytecodeExp.rangeCheck` | bytecode.go 1538-1582 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `eq`, `ne` | `BytecodeExp.eq`, `.ne` | bytecode.go 1584-1606 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `bit_and`, `bit_xor`, `bit_or` | `BytecodeExp.and`, `.xor`, `.or` | bytecode.go 1608-1642 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `bland`, `blxor`, `blor` | `BytecodeExp.bland`, `.blxor`, `.blor` | bytecode.go 1644-1675 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `abs_` | `BytecodeExp.abs`; `Abs` | bytecode.go 1677-1686; common.go 121-126 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `exp_`, `ln`, `log_` | `BytecodeExp.exp`, `.ln`, `.log` | bytecode.go 1688-1718 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `cos_`, `sin_`, `tan_`, `acos_`, `asin_`, `atan_` | `BytecodeExp.cos` to `.atan` | bytecode.go 1720-1760 | the harness, `ops`: 0 of 811,638 cases differ. **Equivalent** (sweep), read: the undefined guards. An undefined value holds NaN, which each function turns back into undefined; they would differ only on a float holding NaN, which no route makes |
| `core/value.gd` | `floor_`, `ceil_` | `BytecodeExp.floor`, `.ceil` | bytecode.go 1762-1788 | the harness, `ops`: 0 of 811,638 cases differ. **Equivalent** (sweep), read: the undefined guard and the NaN check after it, as for `cos_` |
| `core/value.gd` | `is_float_op` | the type test each operator inlines, `Min` | common.go 68-75 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/entity.gd` | `hit_pause` | `Char.hitPause` | char.go 9281-9283 | the ops trace (`TestOpsTrace`, ticks 140 to 169) |
| `core/entity.gd` | `set_facing` | `Char.setFacing` | char.go 8263-8270 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **Unchecked** (sweep): no line; facing never flips in ops (p1facing is always 0) |
| `core/entity.gd` | `set_pos_x`, `set_pos_y`, `set_pos_z` | `Char.setPosX`, `.setPosY`, `.setPosZ`, with all false | char.go 7467-7507 | the harness, `char`, through posUpdate. **Unchecked** (sweep): the stops for a helper's enemy-near list |
| `core/entity.gd` | `pos_update` | `Char.posUpdate`; `Char.checkCornerPush` where it gives no push | char.go 9793-9867; 9718-9790 | the harness, `char`: 2,500 cases in physics N, and 500 in S, C and A where the port must stop; the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: binding, a hit off the ground, PosFreeze, a corner push and friction are not ported (physics other than N stops the run) |
| `core/redirect.gd` | `enemy` | `Char.enemy` | char.go 5100-5120 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169). the `n < 0` guard is an equivalent mutant: without it the loop finds no enemy at -1 either |
| `core/redirect.gd` | `is_enemy_of` | `Char.isEnemyOf` | char.go 5178-5198 | the harness, `char`: 3,000 cases, and through enemy |
| `core/world.gd` | `update_run_order` | `CharList.updateRunOrder` | char.go 13322-13374 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169). **Equivalent** (sweep): the priorities plus 1, which keep their order |
| `core/world.gd` | `action` | `CharList.action` | char.go 13376-13392 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: commandUpdate, actionPrepare and actionFinish are not ported (a pause or life 0 stops the run). **unchecked** (sweep): the call to the run order (two idle players are already in id order), the pause and KO stops |
| `core/world.gd` | `char_update` | `CharList.update`, `Char.update` | char.go 13409-; 12314-12474 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only oldPos and minus: what the next tick reads in step 3. **unchecked** (sweep): the old position (posUpdate sets it too) |
| `core/world.gd` | `tick` | `System.action` | system.go 2794- | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only the entities' actions and charUpdate (`docs/tick-spec.md` section 2 lists the rest) |
| `core/state_runner.gd` | `action_run` | `Char.actionRun` | char.go 11922-12192 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: the guard flag and hard-coded keys (control stops the run), states 5110 and 140, landing, the animation, the get-hit values, the screen bounds. **unchecked** (sweep): the guard on `minus` and disabled, the `minus` bookkeeping, states -4, -3, -2 and +1 (ops has none), the change after state -1 (without it the second change makes it, and state 1000 run twice in that tick changes nothing traced), the second change after +1, the current state's result and its stop for a common state, the facing and its p1facing, the state's time, the move-contact time, and the stops; checked: state -1, the current state, the pause and hit-pause guards, posUpdate |
| `core/state_runner.gd` | `change_state` | `Char.changeState`, `Char.changeStateEx` | char.go 6758-6760; 6727-6756 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Without anim and ctrl; the automatic turn stops the run. **unchecked** (sweep): the loop that runs a change from the current state at once (ops changes state only from state -1), the automatic-turn stop |
| `core/state_runner.gd` | `state_change_1` | `Char.stateChange1` | char.go 6561-6676 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Another localcoord, a hit pause or a missing state stops the run. **unchecked** (sweep): the previous state number, the state's time reset, the persistence counters' reset (no block is persistent), the result (only the loop that runs a change at once reads it), the stops; checked: the new state number, the waiting change |
| `core/state_runner.gd` | `state_change_2` | `Char.stateChange2`; `StateBytecode.init` | char.go 6704-6725; bytecode.go 15527-15556 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **unchecked** (sweep): the state type, the move type and juggle (state 1000's equal the seed's), the call to the entry (state 1000 sets its own velocity, and its ctrl is the seed's), clearing the waiting change (state 1000 entered again every tick changes nothing traced), the result; checked: the physics |
| `controllers/state_def.gd` | `clear_hit_count`, `clear_move_hit` | `Char.clearHitCount`, `Char.clearMoveHit` | char.go 4630-4639 | run by the ops trace; nothing they set is traced yet. **unchecked** (sweep): nothing traced reads them |
| `controllers/state_def.gd` | `set_ctrl` | `Char.setCtrl` | char.go 4785-4791 | the ops trace (`TestOpsTrace`, ticks 140 to 169) (E's control). **unchecked** (sweep): ctrl is 0 before and after the change |
| `controllers/state_def.gd` | `change_anim` | `Char.changeAnim`, in part: the number and the first element | char.go 4690-4716 | not checked: the runtime has no animation data, and a step-3 trace does not compare the animation |
| `controllers/state_def.gd` | `reset_hit_def` | `hitDef.reset` and the guard distances, from `stateDef.Run` | bytecode.go 4902-4911 | not ported: no HitDef exists before hits are ported, and nothing a step-3 trace compares reads one |
| `vm/exp.gd` | `push`, `push_i`, `push_f`, `pop`, `top`, `set_top`; `undefined` | `BytecodeStack.Push`, `.PushI`, `.PushF`, `.Pop`, `.Top`, an assignment to `*Top()`; `BytecodeUndefined` | bytecode.go 1186-1239; 1163-1165 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ. **Unchecked** (sweep): `push_f` of a NaN (no checked run pushes one: no literal is NaN, and the velocities and constants read are finite) |
| `vm/exp.gd` | the `OC_dup` and `OC_swap` cases, and `core/value.gd`'s `BV.copy`, which only Dup calls | `BytecodeStack.Dup`, `.Swap` | bytecode.go 1233-1239 | not run: no expression of the fixtures or Bola compiles to either |
| `vm/exp.gd` | `_jump_to_next` | `BytecodeExp.JumpToNext` | bytecode.go 1342-1344 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ |
| `vm/exp.gd` | `eval_i`, `eval_f`, `eval_b` | `BytecodeExp.evalI`, `.evalF`, `.evalB` | bytecode.go 4427-4441 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ |
| `vm/exp.gd` | `run` | `BytecodeExp.run`, for the opcodes `vm/exp.gd` dispatches on; any other opcode stops the run | bytecode.go 1894-2396 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ; probe 28 (`TestNonFiniteProbe`). **Unchecked** (sweep): the 32-bit jumps `OC_jz`, `OC_jnz` and `OC_jmp`, and `OC_jmp8`'s jump to the end (a zero offset): changing them changes no result. The lifter's names do not give a jump's width; 38 checked expressions hold a shape made of jumps (`and_then` 12, `or_else` 2, `cond` 24). `OC_sysvar`: the 4 checked expressions that read one (ops's lines 1700 and 1706, in ops and ops640) multiply it by 0. The stop for an opcode not ported: no checked expression has one, by choice |
| `vm/exp.gd` | `var_get` | `Char.varGet`, `.fvarGet`, `.sysVarGet`, `.sysFvarGet` | char.go 8010-8062 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ. **Unchecked** (sweep): a negative index, and a stored NaN read back (probe 28 stores one, and only the trace's V line reads it) |
| `vm/exp.gd` | `var_set` | `Char.varSet`, `.fvarSet`, `.sysVarSet`, `.sysFvarSet`, `.varAdd`, `.fvarAdd`, `.sysVarAdd`, `.sysFvarAdd` | char.go 8104-8198 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ; probe 28 (`TestNonFiniteProbe`): the NaN `fvarAdd` stores. **Unchecked** (sweep): a negative index, an int add to a variable already set (no checked VarAdd adds to an int), and the value a store gives back for a NaN (only a `:=` reads it, and none stores a float) |
| `vm/exp.gd` | `_run_st` | `BytecodeExp.run_st` | bytecode.go 2398-2439 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ. **Unchecked** (sweep): every store but `var(n) :=` (64 checked expressions store with `:=`, all to a var: none to an fvar or a sysvar, and none adds), and the stop |
| `vm/exp.gd` | `_run_const` | `BytecodeExp.run_const`, two of its constants: `data.life` and `data.fall.defence_mul`; any other stops the run | bytecode.go 2441-2971 | the ops trace, interpreter form (`TestOpsTrace`); the four-way check (`TestExprsFourWay`): 1,030 expressions, 6,221 distinct results, 0 differ. **Unchecked** (sweep): the stop |
| `vm/block.gd` | `run_state` | `StateBytecode.run` | bytecode.go 15558-15571 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`). **Unchecked** (sweep): the old-power flag's store, deleted (`enter` stores the same value first; the plant that flips it is caught), which counters a state uses (none is read: no block is persistent), the empty-stack check, and the result (only the loop that runs a change from the current state at once reads it, and ops has none) |
| `vm/block.gd` | `run_block` | `StateBlock.Run`, without loops and else blocks (CNS has none) and without the check for a block that changed state in a hit pause (only a change in a hit pause, which stops the run, arms it) | bytecode.go 4575-4732 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`). **Unchecked** (sweep): every way a block does not run or stops early: a false trigger (the only one a traced fixture has, state -1's in ops and vgnan, guards a ChangeState into state 1000, which is already running: running it anyway changes nothing a trace compares), persistence, `ignorehitpause` in a hit pause, and the stop after a controller that changed the state |
| `vm/controllers.gd` | `parse_params` | `StateControllerBase.run`, its walk of the packed parameters | bytecode.go 4818-4839 | the ops trace, interpreter form (`TestOpsTrace`) |
| `vm/controllers.gd` | `_redirected` | `getRedirectedChar`: a redirectid stops the run | bytecode.go 4858-4874 | not run: no controller of ops or vgnan has a redirectid |
| `vm/controllers.gd` | `_var_set` | `varSet.Run`; `Char.cnsVarSet`, sctrltype 0 and 1 (a parent's or root's variable stops the run) | bytecode.go 9626-9656; char.go 8064-8102 | the ops trace, interpreter form (`TestOpsTrace`); probe 28 (`TestNonFiniteProbe`): VarAdd. **Unchecked** (sweep): the stop for sctrltype 2 to 5, a varType outside 0 to 3 |
| `vm/controllers.gd` | `_vel_set` | `velSet.Run` | bytecode.go 5858-5878 | the ops trace, interpreter form (`TestOpsTrace`). **Unchecked** (sweep): y and z (ops's one VelSet sets x) |
| `vm/controllers.gd` | `_change_state` | `changeState.Run`, value and continue (anim, ctrl, readplayerid stop the run) | bytecode.go 5196-5222 | the ops trace, interpreter form (`TestOpsTrace`). **Unchecked** (sweep): continue, and whether the change stops the block (nothing follows it), and the stop |
| `vm/controllers.gd` | `enter` | `stateDef.Run` | bytecode.go 4891-4942 | the ops trace, interpreter form (`TestOpsTrace`). **Unchecked** (sweep): as for `state_change_2`'s call to the entry: the old-power flag's store, deleted (`run_state` stores the same value), the persist flags, juggle, velset (state 1000's `velset = 0, 0` is the seed's velocity), anim, ctrl (the seed's), and the stops |

`vm/opcodes.gd` holds IKEMEN GO's opcode values and the parameter ids of the four controllers the interpreter runs. It
is written by `compiler/backend-godot` (`VMTables`) from the cut compiler's own tables, and `TestVMTables` keeps it
equal to them. Each of its 981 names occurs in `bytecode.go` as IKEMEN GO spells it, case included; that was checked
once, by search, when the table was made. `vm/char_vm.gd`, which reads a character's compiled bytes into the
registry, is vibugen's own.

## What no test catches yet

A mutation sweep (`runtimes/godot/harness/sweep.py`) changes one line of the runtime at a time and runs the checks on
each, cheapest first, stopping at the first that catches it: the trace tests (`TestOpsTrace` in its three forms, and
`TestNonFiniteProbe`), the harness's Char cases, the four-way check (`TestExprsFourWay`, without its plants), and the
harness's operator cases. A statement becomes `pass`, a condition `false`, a field's default changes, and a `return`
changes by its function's type: a bool is negated, a number gets 1 added, an object becomes null. Local declarations are
not changed. Every file of `vibugen_runtime` is swept but `vm/opcodes.gd`, which `TestVMTables` checks.

Run on the runtime of the commit "Probe 28: floats that are not finite, on the oracle and in the three forms": 650
mutants, 391 caught (first by the trace tests 294, the Char cases 30, the four-way check 23, the operator cases 44), 259
caught by nothing. 105 of the mutants were `return`s, and 47 of those were caught by nothing. The sweep runs neither the
math check nor `TestFloatLiterals`: `Support.NEG_ZERO` made 1.0, which the sweep misses, fails `TestFloatLiterals`
(planted by hand once). `BV.is_none` and `exp.gd`'s `push_b`, which had no caller, were removed after the run.

The 259 are stops for branches not ported, with their conditions; field defaults the seed overwrites or nothing reads;
equivalent mutants (the run order's keys plus 1 keep their order, Go's NaN plus 1 is NaN, the undefined guards above);
the reduction `go_sin` and `go_cos` use for |x| at least 2^29 (`_trig_reduce` and its 64-bit helpers), which no check
reaches, the math check's arguments staying within ±1e4; and logic no fixture exercises, which the rows above name as
"unchecked". Caught by nothing, by file: `state_runner.gd` 67 of 82, `exp.gd` 41 of 145, `controllers.gd` 40 of 61,
`entity.gd` 30 of 53, `value.gd` 22 of 136, `block.gd` 21 of 30, `support.gd` 13 of 79, `world.gd` 10 of 29,
`state_def.gd` 8 of 8, `char_vm.gd` 3 of 8, `char_data.gd` 2 of 4, `redirect.gd` 1 of 12, `unported.gd` 1 of 3. The most
are in `state_runner.gd`, as step 3's sweep found. The largest new gap is the interpreter's `run_block`: no traced
fixture has a false trigger whose controller would change what a trace compares, a persistent block, or a controller
after a change of state. A row stays unchecked until a fixture reads what it does.
