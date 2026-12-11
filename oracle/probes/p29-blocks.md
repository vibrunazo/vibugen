# Probe 29: how a state's blocks run, in IKEMEN GO and in the runtime's three forms

Milestone 1a step 4. Every trigger of the fixtures traced so far is true on every traced tick, and no block of theirs is
persistent or follows a change of state. So the interpreter's `run_block` (`runtimes/godot/vibugen_runtime/vm/block.gd`)
was checked only on the path where every controller runs. This probe makes the other paths happen and records what
IKEMEN GO does: a trigger that is false on some ticks and guards a value the trace shows; persistent 0, 2, 3 and 200;
persistence under a trigger that is false every other tick; an int and a float VarAdd; a ChangeState into the state
that is running, with a controller after it; and VelSet's y.

## Set-up

`tests/synthetic-fixtures/vgblock` is a character of vibugen's with no sprite file, built like vgnan: vgblock against
vgblock on vibugen's stage, with no input. Once round state 2 begins, each enters its state 1000 (state -1's
ChangeState, as in ops) and runs these controllers in order, every tick:

| Row | Controller | Trigger | What it does |
|---|---|---|---|
| count | VarSet | 1 | `var(10) = var(10) + 1`: counts the state's runs |
| speed | VelSet | 1 | x is 3 for P1 (team side 1), 1 for P2, as in ops |
| VelSet y | VelSet | 1 | `y = ifelse(var(10) % 2 = 1, -0.5, 0.5)`: up on an odd count, down on an even one |
| a false trigger | VarSet | `var(10) % 3 = 0` | `var(20) = var(20) + 1` |
| persistent 0 | VarSet | 1 | `var(21) = var(21) + 1` |
| persistent 2 | VarSet | 1 | `var(22) = var(22) + 1` |
| persistent 3 | VarSet | 1 | `var(23) = var(23) + 1` |
| persistent 2 under a trigger | VarSet | `var(10) % 2 = 0` | `var(24) = var(24) + 1` |
| persistent 200 | VarSet | 1 | `var(29) = var(29) + 1` |
| an int VarAdd | VarAdd | 1 | `var(25)` plus 2 |
| a float VarAdd | VarAdd | 1 | `fvar(26)` plus 0.25 |
| into this state | ChangeState | `var(10) % 10 = 4` | `value = 1000`, the state that is running |
| after the ChangeState | VarSet | 1 | `var(27) = var(27) + 1` |

The Statedef sets `velset = 0, 0` and `ctrl = 0`. The generated forms refuse the rows with persistence other than 1 and
the VarAdds; the probe's runtime test leaves those rows out of the plain and fallback forms, and their variables out
of those forms' comparison. The interpreter runs every row.

The command, from the repository's root, with Go on `PATH` and `<release>` the IKEMEN GO v1.0.0 release folder (stock:
leave out `VG_ENGINE`):

```bash
VG_CHARS=tests/synthetic-fixtures/vgblock VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p29.input <out folder> \
  -p1 vgblock/vgblock.def -p2 vgblock/vgblock.def -vgvars "10,20,21,22,23,24,25,f26,27,29"
```

## Expected, written before the run

All read in IKEMEN GO's source at v1.0.0: `bytecode.go` (`StateBlock.Run` 4575-4732, `changeState.Run` 5196-5222),
`char.go` (`changeStateEx` 6727-6756, `stateChange1` 6561-6676, `stateChange2` 6704-6725, `actionRun` 11922-12192) and
`compiler.go` 6893-6902 for `persistent`.

- **Persistence.** The compiler stores `persistent` above 128 as 1, and 0 or less as MaxInt32. `StateBlock.Run` counts
  the block's counter down first (unless it is MaxInt32), skips the block while the counter is above 0, then tests the
  trigger, runs the controllers, and sets the counter to `persistent` only after they ran. A new state's counters are
  all 0 (`stateChange1`). So persistent 0 runs once a state entry; 2 every other run; 3 every third; 200 every run; and
  the counter of a block whose trigger is false keeps counting down, so persistent 2 under the alternating trigger runs
  on the first run its trigger holds once the counter is at 0 or less.
- **The ChangeState into state 1000.** `changeState.Run` returns true (stop: the player changes its own state).
  `StateBlock.Run` returns at once: the rest of the state does not run, and the stopped block's counter is not set.
  `changeStateEx` was called from the current state (minus 0, nest 0), so its loop runs `stateChange2` (the Statedef:
  `velset = 0, 0`) and the state again, at once, in the same tick, with new counters. On that run `var(10)` is one more,
  so the ChangeState's trigger is false and every row after it runs. `var(27)` therefore goes up by 1 on every tick,
  the change's included, and every row before the ChangeState runs twice on those ticks.
- **VarAdd** adds to the variable; an int VarAdd's value is the int 2, a float VarAdd's 0.25 (no NaN here).
- **What changes when.** A model of the reading above (`p29-model.py`, beside this page) gives, for each player, the
  values after each tick. The ChangeState fires on ticks 143, 152 and 161, when `var(10)` reaches 4, 14 and 24, and
  `var(10)` then ends the tick at 5, 15 and 25.

| Tick | v10 | v20 | v21 | v22 | v23 | v24 | v29 | v25 | f26 | v27 | vel y | pos y |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 140 | 1 | 0 | 1 | 1 | 1 | 0 | 1 | 2 | 0.25 | 1 | -0.5 | -0.5 |
| 141 | 2 | 0 | 1 | 1 | 1 | 1 | 2 | 4 | 0.5 | 2 | 0.5 | 0 |
| 142 | 3 | 1 | 1 | 2 | 1 | 1 | 3 | 6 | 0.75 | 3 | -0.5 | -0.5 |
| 143 | 5 | 1 | 2 | 3 | 3 | 2 | 5 | 10 | 1.25 | 4 | -0.5 | -1 |
| 144 | 6 | 2 | 2 | 3 | 3 | 3 | 6 | 12 | 1.5 | 5 | 0.5 | -0.5 |
| 152 | 15 | 5 | 3 | 8 | 7 | 7 | 15 | 30 | 3.75 | 13 | -0.5 | -1.5 |
| 161 | 25 | 8 | 4 | 13 | 11 | 12 | 25 | 50 | 6.25 | 22 | -0.5 | -2 |
| 169 | 33 | 11 | 4 | 17 | 13 | 16 | 33 | 66 | 8.25 | 30 | -0.5 | -2 |

  The rows not shown follow the model; the runtime test compares every tick.
- **Both engines** should write the same `T`, `E`, `P` and `V` lines.
- **The runtime.** The interpreter should equal the oracle on every value. The plain and fallback forms should equal it
  on every value they do not leave out: `var(10)`, `var(20)`, `var(27)`, the velocities, the positions, the state.

**Read only, not run here:** `ignorehitpause` in a hit pause; a persistent block nested in another (CNS has none); a
ChangeState of another player's state.

## Results

Run on 2026-12-10, after the expectations above were committed. The slice the runtime is compared against is
`traces/p29-ticks139-169.trace`, ticks 139 to 169 of the headless run (pin `e82347bd77f90255`). Both players enter
state 1000 at tick 140, as in probes 12 and 28.

**IKEMEN GO.** As expected, on both engines.
- **Stock and the headless build** (stock pin `ed3dec77857f6bd4`) write the same 850 `T`, `E`, `P` and `V` lines.
- **The model's values**: the oracle's V lines, y velocity and y position equal `p29-model.py`'s on every tick, for both
  players: 720 values compared, 0 differ. The ChangeState fires on ticks 143, 152 and 161, `var(27)` goes up by 1 a
  tick, and persistence counts as read.

**The runtime** (`compiler/backend-godot`, `TestBlockProbe`): 44 distinct values a tick; 26 change on the tick the
character enters its state, and 26 change after it.
- **The interpreter** equals the oracle on every value: E 600, V 600 and W 714 compared, 0 differ.
- **The plain and the fallback form** equal it on every value they do not leave out: 30 of the 44, 12 of which change
  after the entry (E 600, V 180 and W 296 compared in each, 0 differ).

No expectation was wrong.

Rerun on 2026-12-10 under the release list that no longer names the roster, the screenpack's own files, the stages and
the videos (`oracle/README.md`): every line of the stored slice but its pin is the same; pins `10d08c9850181005` (headless) and
`81fd05303fdbc61f` (stock), whose `T`, `E`, `P` and `V` lines are the same as the headless run's.

## Milestone 1b, step 1: the generated forms run every row (expected, written before the run)

Persistence other than 1, `ignorehitpause` and `VarAdd` are ported into the plain and fallback forms
(`compiler/backend-godot`), as the interpreter has them: the block's counter counts down before its trigger is
tested, unless it holds MaxInt32 (persistent 0), the block runs once it is at 0 or less, and the counter takes the
persistence after the controller ran and not when the controller stopped the state (a ChangeState); a state's
counters are the entity's, emptied by a change of state, and a negative state's are its player's. So
`TestBlockProbe` leaves no row out of any form.

- **Expected:** the plain and the fallback form each equal the stored slice (`traces/p29-ticks139-169.trace`) on every
  value, as the interpreter does: all 44 distinct values a tick, E 600, V 600 and W 714 compared, 0 differ. No new
  oracle run: the slice is the one stored on 2026-12-10, and vgblock is unchanged.
- **Still read only, not run:** `ignorehitpause` in a hit pause (vgblock never enters one: no hit), which the plain
  form writes as each controller's own test of the hit pause in a state whose block ignores it; 1c's first hit probe
  is to exercise it. A counter that keeps counting down for 2^31 runs, which would wrap in IKEMEN GO's int32 and is
  not written so here: no character runs a block that often.

**Result (2026-12-11).** As expected: the plain and the fallback form each run every row and equal the stored slice on
every value, E 600, V 600 and W 714 compared in each, 0 differ, as the interpreter does. Planted (swap check), each
caught by this test: the counter set to one more than the persistence, persistent 0's counter set to 0, and each
VarAdd's sum written as a difference.
