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
| `core/entity.gd` | `hit_pause` | `Char.hitPause` | char.go 9281-9283 | not yet: the trace comparison of step 3 |
