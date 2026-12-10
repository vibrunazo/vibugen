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
BSD licence; checked by `harness/run.sh <work> math`: 0 of 10 million float32 results differ from Go's.

## IKEMEN GO's functions

| File | Runtime function | IKEMEN GO function | Lines at v1.0.0 | Checked by |
|---|---|---|---|---|
| `core/value.gd` | the value types `VT_NONE` to `VT_UNDEFINED` | `ValueType` | bytecode.go 75-83 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV` | `BytecodeValue` | bytecode.go 1086-1089 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `BV.is_none` | `BytecodeValue.IsNone` | bytecode.go 1091-1093 | the harness, `ops`: 0 of 811,638 cases differ |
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
| `core/value.gd` | `cos_`, `sin_`, `tan_`, `acos_`, `asin_`, `atan_` | `BytecodeExp.cos` to `.atan` | bytecode.go 1720-1760 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `floor_`, `ceil_` | `BytecodeExp.floor`, `.ceil` | bytecode.go 1762-1788 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/value.gd` | `is_float_op` | the type test each operator inlines, `Min` | common.go 68-75 | the harness, `ops`: 0 of 811,638 cases differ |
| `core/entity.gd` | `hit_pause` | `Char.hitPause` | char.go 9281-9283 | the ops trace (`TestOpsTrace`, ticks 140 to 169) |
| `core/entity.gd` | `set_facing` | `Char.setFacing` | char.go 8263-8270 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **Unchecked** (sweep): no line; facing never flips in ops (p1facing is always 0) |
| `core/entity.gd` | `set_pos_x`, `set_pos_y`, `set_pos_z` | `Char.setPosX`, `.setPosY`, `.setPosZ`, with all false | char.go 7467-7507 | the harness, `char`, through posUpdate |
| `core/entity.gd` | `pos_update` | `Char.posUpdate`; `Char.checkCornerPush` where it gives no push | char.go 9793-9867; 9718-9790 | the harness, `char`: 2,500 cases in physics N, and 500 in S, C and A where the port must stop; the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: binding, a hit off the ground, PosFreeze, a corner push and friction are not ported (physics other than N stops the run) |
| `core/redirect.gd` | `enemy` | `Char.enemy` | char.go 5100-5120 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169). the `n < 0` guard is an equivalent mutant: without it the loop finds no enemy at -1 either |
| `core/redirect.gd` | `is_enemy_of` | `Char.isEnemyOf` | char.go 5178-5198 | the harness, `char`: 3,000 cases, and through enemy |
| `core/world.gd` | `update_run_order` | `CharList.updateRunOrder` | char.go 13322-13374 | the harness, `char`: 3,000 cases; the ops trace (`TestOpsTrace`, ticks 140 to 169) |
| `core/world.gd` | `action` | `CharList.action` | char.go 13376-13392 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: commandUpdate, actionPrepare and actionFinish are not ported (a pause or life 0 stops the run). **unchecked** (sweep): the call to the run order (two idle players are already in id order), the pause and KO stops |
| `core/world.gd` | `char_update` | `CharList.update`, `Char.update` | char.go 13409-; 12314-12474 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only oldPos and minus: what the next tick reads in step 3. **unchecked** (sweep): the old position (posUpdate sets it too) |
| `core/world.gd` | `tick` | `System.action` | system.go 2794- | the ops trace (`TestOpsTrace`, ticks 140 to 169). Only the entities' actions and charUpdate (`docs/tick-spec.md` section 2 lists the rest) |
| `core/state_runner.gd` | `action_run` | `Char.actionRun` | char.go 11922-12192 | the ops trace (`TestOpsTrace`, ticks 140 to 169). In part: the guard flag and hard-coded keys (control stops the run), states 5110 and 140, landing, the animation, the get-hit values, the screen bounds. **unchecked** (sweep): the `minus` bookkeeping, states -4, -3, -2 and +1 (ops has none), the second change after +1, the facing and its p1facing, the state's time, the move-contact time, and the stops; checked: state -1, the change after it, the current state, posUpdate |
| `core/state_runner.gd` | `change_state` | `Char.changeState`, `Char.changeStateEx` | char.go 6758-6760; 6727-6756 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Without anim and ctrl; the automatic turn stops the run. **unchecked** (sweep): the loop that runs a change from the current state at once (ops changes state only from state -1), the automatic-turn stop |
| `core/state_runner.gd` | `state_change_1` | `Char.stateChange1` | char.go 6561-6676 | the ops trace (`TestOpsTrace`, ticks 140 to 169). Another localcoord, a hit pause or a missing state stops the run. **unchecked** (sweep): the previous state number, the state's time reset, the stops; checked: the new state number, the waiting change |
| `core/state_runner.gd` | `state_change_2` | `Char.stateChange2`; `StateBytecode.init` | char.go 6704-6725; bytecode.go 15527-15556 | the ops trace (`TestOpsTrace`, ticks 140 to 169). **unchecked** (sweep): the state type, the move type and juggle (state 1000's equal the seed's), the call to the entry (state 1000 sets its own velocity, and its ctrl is the seed's); checked: the physics |
| `controllers/state_def.gd` | `clear_hit_count`, `clear_move_hit` | `Char.clearHitCount`, `Char.clearMoveHit` | char.go 4630-4639 | run by the ops trace; nothing they set is traced yet. **unchecked** (sweep): nothing traced reads them |
| `controllers/state_def.gd` | `set_ctrl` | `Char.setCtrl` | char.go 4785-4791 | the ops trace (`TestOpsTrace`, ticks 140 to 169) (E's control). **unchecked** (sweep): ctrl is 0 before and after the change |
| `controllers/state_def.gd` | `change_anim` | `Char.changeAnim`, in part: the number and the first element | char.go 4690-4716 | not checked: the runtime has no animation data, and a step-3 trace does not compare the animation |
| `controllers/state_def.gd` | `reset_hit_def` | `hitDef.reset` and the guard distances, from `stateDef.Run` | bytecode.go 4902-4911 | not ported: no HitDef exists before hits are ported, and nothing a step-3 trace compares reads one |

## What no test catches yet

A statement-deletion sweep (`runtimes/godot/harness/sweep.py`, run at d79f92d) changed one line of the runtime's step-3
files at a time (a statement to `pass`, a condition to `false`, a field's default) and ran the ops trace comparison and
the harness's Char cases on each: 168 mutants, 61 caught (27 by the trace alone, 22 by the Char cases alone, 12 by
both), 107 caught by nothing. Of those, 13 are stops for branches not ported (with their conditions), 26 are field
defaults the seed overwrites or nothing reads, and the rest is logic ops never exercises; the rows above say which as
"unchecked". A row stays unchecked until a fixture reads what it does. The sweep does not change `return` lines or
local declarations.
