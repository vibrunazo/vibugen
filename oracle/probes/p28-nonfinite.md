# Probe 28: floats that are not finite, in IKEMEN GO and in the runtime's three forms

Milestone 1a step 4. The plain form follows finite values only (`compiler/backend-godot/lower.go`: "a float that becomes
infinite or NaN is not followed here"), and the trace runner stops where a non-finite float is stored. This probe
shows what IKEMEN GO does where one appears, and what each form does: the interpreter, the fallback form and the
plain form.

## Set-up

`tests/synthetic-fixtures/vgnan` is a character of vibugen's with no sprite file, built like probe 12's `ops`: vgnan
against vgnan on vibugen's stage, with no input. Once round state 2 begins, each enters its state 1000 and, every
tick:
- moves forward at 3 (P1) or 1 (P2), as ops does;
- stores `fvar(20) = 1000.0`, so that `exp(fvar(20))` overflows at run time. The decoder shows nothing folded;
- stores each row `i` as `fvar(i) = e` and `var(i) = !e`, as probe 12 does.

| Row | Controller | Expression |
|---|---|---|
| 10 | VarSet | `exp(fvar(20))` |
| 11 | VarSet | `exp(fvar(20)) - exp(fvar(20))` |
| 12 | VarSet | `(exp(fvar(20)) - exp(fvar(20))) + 1` |
| 13 | VarSet, then VarAdd | `fvar(13) = exp(fvar(20))`, then VarAdd `fv = 13`, `value = -exp(fvar(20))` |
| 14 | VarSet | `fvar(13) + 1.0` |

The decoder shows VarAdd compiled as `varSet` with `sctrltype = 1`.

The command, from the repository's root, with Go on `PATH` and `<release>` the IKEMEN GO v1.0.0 release folder (stock:
leave out `VG_ENGINE`):

```bash
VG_CHARS=tests/synthetic-fixtures/vgnan VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p28.input <out folder> \
  -p1 vgnan/vgnan.def -p2 vgnan/vgnan.def -vgvars "10,f10,11,f11,12,f12,f13,14,f14"
```

## Expected, written before the run

All read in IKEMEN GO's source at v1.0.0: `bytecode.go` (`SetF` 1138-1144, `ToF` 1099-1105, `BytecodeFloat`
1167-1172, `add` and `sub` 1465-1487, `exp` 1688-1693, `run_st`, `varSet.Run` 9626-9656) and `char.go` (`cnsVarSet`
8064-8102, `fvarSet`, `fvarAdd` 8158-8170, `fvarGet` 8025-8036), and `script.go` 8797-8800 for what stock's Lua reads.

**IKEMEN GO.**
- **Row 10.** `exp` computes `math.Exp(1000)`, which is +Inf, and `SetF` keeps it: only NaN becomes undefined. VarSet
  reads it with `evalF` and stores +Inf. `!` of +Inf is false. So `fvar(10)` is +Inf and `var(10)` is 0.
- **Row 11.** `inf - inf` is NaN, and `SetF(NaN)` gives undefined. VarSet's `evalF` reads undefined as 0, so
  `fvar(11)` is 0. `!` keeps undefined, and `evalI` reads it as 0, so `var(11)` is 0.
- **Row 12.** Undefined (type 4) plus the int 1 (type 2) takes the int path: `ToI` of undefined is 0, so the sum is
  the int 1. `fvar(12)` is 1 and `var(12)` is 0.
- **Row 13.** VarSet stores +Inf. VarAdd's value is `-Inf`, and `fvarAdd` adds it to the stored +Inf with no check:
  the map holds NaN. This is the one place a NaN reaches a variable: every other store goes through `BytecodeFloat`
  or `SetF`, which turn NaN into undefined, and then through `ToF`, which reads undefined as 0.
- **Row 14.** `fvarGet` reads the stored NaN through `BytecodeFloat`, which gives undefined. Undefined plus the float
  1.0 takes the float path: `0 + 1.0` is 1.0. `fvar(14)` is 1 and `var(14)` is 0.
- **What each trace shows.**
  - Stock's `V` line reads `fvar()` through Lua, which gives `fvarGet(i).ToF()`. So it shows 0 for `fvar(13)`, not
    NaN.
  - The headless build's `W` line formats the map's raw float32, so it shows `NaN` for `fvar(13)` and `+Inf` for
    `fvar(10)`. This is a value stock's Lua cannot show.
  - The two engines should agree on every line both write.

**The runtime, each form.**
- **With the trace runner's check for non-finite stores on**, every form should stop at tick 140, on `fvars[10]` of
  the first player: row 10 stores +Inf, which IKEMEN GO stores too. The check is a guard against what the plain form
  does not follow, not a comparison.
- **With the check off**, the probe compares each form against the headless trace. NaN is compared as NaN, since the
  oracle's text does not keep a NaN's bits.
- **The interpreter** runs IKEMEN GO's bytes, VarAdd included. It should equal the oracle on every value.
- **The fallback form** uses value.gd's operators, whose `set_f` turns NaN into undefined, as `SetF` does. Rows 10 to 12
  should equal the oracle. The backend refuses VarAdd, so that controller is left out of the build. `fvar(13)` then
  stays +Inf, and row 14 gives +Inf, where the oracle has NaN and 1.
- **The plain form** writes `inf - inf` as a float subtraction, NaN, and stores it.
  - `fvar(11)` holds NaN where the oracle has 0.
  - `fvar(12)` holds NaN + 1, NaN, where the oracle has 1.
  - `var(11)` and `var(12)` should still agree: `NaN != 0.0` is true, so `!` gives 0.
  - Row 10 should agree: +Inf is followed like any float.
  - Rows 13 and 14 differ as in the fallback form.
- **The runtime's own V line** (`trace_run.gd`) writes `fvar()` as the map holds it. Lua gives 0 for a stored NaN, so
  for `fvar(13)` the runner's V line should differ from stock's until it reads through `ToF` as Lua does.

**Read only, not run here:**
- A NaN in `sysfvar` through a SysVarAdd (`sysFvarAdd`, the same code as `fvarAdd`).
- A non-finite velocity or position: no row stores one.

## Results

Run on 2026-12-10. The slice the runtime is compared against is `traces/p28-ticks139-169.trace`, ticks 139 to 169 of
the headless run (pin `d5d01d3085789cd1`). Both players enter state 1000 at tick 140, as in probe 12.

**IKEMEN GO.** As expected, on both engines.
- **Stock and the headless build** (stock pin `426e77636a294608`) write the same 850 `T`, `E`, `P` and `V` lines.
- **The V lines**, both players, every tick in state 1000: `f10=+Inf`, `10=0`; `f11=0`, `11=0`; `f12=1`, `12=0`;
  `f13=0`; `f14=1`, `14=0`.
- **The headless W line** holds `13=NaN` and `10=+Inf` in `fvars`. Stock's Lua shows that NaN as 0: the one value of
  the probe only the headless build can show.

**The runtime** (`compiler/backend-godot`, `TestNonFiniteProbe`): E 600, V 540 and W 720 values compared in each form.
- **With the check on**, all three forms stop at tick 140 on `fvars[10]` of entity 56, as expected.
- **With the check off:**
  - **The interpreter** equals the oracle on every value.
  - **The fallback form** differs on `fvar(13)` and `fvar(14)` only, on both lines, as expected: VarAdd is left out.
  - **The plain form** differs on `fvar(11)` (W line), `fvar(12)` (both lines), and rows 13 and 14.

**One expectation was wrong.** I expected plain's `fvar(11)` to differ on the V line too. The runner's V line was
changed before the run to read `fvar()` through `ToF`, as stock's Lua does. That turns plain's NaN into 0, and the
oracle has 0, so `fvar(11)` differs on the W line only. With the old V line planted back for one run:
- plain differs on `V f11` as first expected;
- the interpreter differs on `V f13` (runtime NaN, stock 0). That is the runner's gap this page predicted, and it is
  closed now.

**What this settles for the plain form.**
- **+Inf** is followed like any float.
- **NaN is not.** IKEMEN GO turns it into undefined at every `SetF`, which then reads as 0 or takes the int path. The
  plain form keeps it as a float NaN.
- **The non-finite check still stops all three forms** wherever IKEMEN GO itself stores +Inf (row 10). It guards the
  plain form, and it does not tell a wrong store from a right one.

**Found by the four-way expression check, not by this probe** (`TestExprsFourWay`, which runs vgnan's rows as
expressions on twenty scenarios, one of them with every float at 1000):
- On `!(exp(fvar(20)) - exp(fvar(20)))` with `fvar(20)` at 1000, IKEMEN GO's value is undefined (`!` keeps it). The
  plain form's is the bool false: `not (NaN != 0.0)`.
- A VarSet stores 0 either way, which is why the trace above agrees on `var(11)`.
- A second `!` would tell them apart: false for IKEMEN GO, true for the plain form. That is read, not run.

Rerun on 2026-12-10 under the release list that no longer names the roster, the screenpack's own files, the stages and
the videos (`oracle/README.md`): every line of the stored slice but its pin is the same; pins `9fd438e390cc2f6f` (headless) and
`073abcf853a18729` (stock), whose `T`, `E`, `P` and `V` lines are the same as the headless run's.
