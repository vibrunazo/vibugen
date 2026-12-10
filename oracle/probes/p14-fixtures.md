# Probe 14: step 4's trace fixtures on one character of ours

Milestone 0 step 4 (plan section 11), the fixtures a trace can answer, on `tests/synthetic-fixtures/ord`:
- `&&` with an assignment on its right, in a controller and in a Statedef header that is not the first (plan 6.2);
- a nested redirect with different values in three entities;
- a repeated parameter;
- a character whose `stcommon` is supplied beside it (plan 6.3, the lookup order);
- the tick-ordering fixture of 7.1: two helpers of different priority, a state change from -2, and a redirected
  read of a position changed earlier in the same tick;
- `AnimElemTime` around an animation's loop;
- `VelSet` with `z`;
- a blank `[Remap]` entry (MUGEN documents that the button can then not be pressed; IKEMEN GO's compiler leaves it);
- a Pause crossed by a changed input (`open.md`).

## Set-up

`ord` against `ord` on vibugen's stage, both human slots, under the pin. `ord` has no sprites, and its `stcommon` is
`vgstc.cns`, beside it, which holds only state 5900: it sets `var(50) = 7` and goes to state 1000. So from tick 0 a
state's time is the tick. In state 1000 (and 1001 after it) each player stores, every tick, what the fixtures read;
its two helpers store theirs. `p14.input` presses P1's `c` on record 5, `x` on 8 and `y` on 11.

The frontend compiles `ord` (under the pin, `data/system.zss` removed; its `stcommon` is found beside it, as CNS)
with zero differences, and shows the forms the fixtures rely on:
- state 1000's header, the first of the first state file: `ctrl = (and_then 0 (st_var 5 6))`, an early exit;
- state 1001's header: `ctrl = (bland 0 (st_var 7 8))`, both sides;
- in a trigger: `(bland 0 (st_var 1 2))` and `(bland (var 59) (st_var 11 12))`; in a parameter
  `(bland 0 (st_var 2 5))`;
- the repeated `value`: 111, the first (the second is skipped with "Duplicate 'value' parameter").

```bash
VG_CHARS=tests/synthetic-fixtures/ord bash oracle/run.sh <release> <run folder> oracle/probes/p14.input <out folder> \
  -p1 ord/ord.def -p2 ord/ord.def \
  -vgvars 1,2,3,4,5,7,8,9,11,22,30,40,41,42,43,44,45,46,50,51,52,53,54,f1,f2,f3,f10,f11,f20,f21
```

## Expected, written before the run

Read in IKEMEN GO's source and in the compiled forms above. P1 is team side 1, P2 team side 2; "both" means both
players. Ticks are the trace's.

1. **`stcommon` beside the character** (lookup: beside the character, the working folder, the motif's folder,
   `data/`, then the ZSS fallback; compiler.go `stateCompile`). Both: `var(50) = 7` from tick 0, and state 1000 on tick
   0. With IKEMEN GO's own `common1.cns.zss` the players would be in 191 on tick 0 (probe 10) with `var(50) = 0`.
2. **`&&` in a controller** (plan 6.2: both sides in triggers and parameters). Both, from tick 0: `var(1) = 2`,
   `var(11) = 12`, `var(3) = 0`, `var(2) = 5`. Between trigger lines evaluation stops: `var(4) = 0`.
3. **`&&` in a Statedef header.** The first header exits early: `var(5) = 0` throughout. The later one evaluates both
   sides when state 1001 is entered: `var(7) = 0` before tick 20 and 8 from tick 20.
4. **A repeated parameter:** `var(30) = 111`, both.
5. **Nested redirects** (left to right; a helper's `enemy` is its team's enemy). Each player has `var(20)` 10 (P1) or
   20 (P2); its helper 10 has its own plus 1 and its helper 11 plus 2. From tick 1:
   - `fvar(1) = helper(11), enemy, var(20)`: P1 20, P2 10;
   - `fvar(2) = enemy, helper(11), var(20)`: P1 22, P2 12;
   - `fvar(3) = helper(10), parent, var(20)`: P1 10, P2 20.
   On tick 0 a value not yet set reads 0: P1 0, 0, 10 (P2 and the helpers run after it); P2 10, 0, 20 (P1's helpers
   run after P2: they were created on that tick and appended to the run order).
6. **The run order** (tick-spec section 3: move type A 5, idle players 4, idle helpers 2). Helper 10 (move type A,
   x velocity 2) runs before the players; helper 11 (idle, x velocity 1) after them. The players stand still, so the
   camera does not move. From tick 1 until the Pause:
   - P1's `fvar(10)` (`helper(10), pos x`) on tick t equals helper 10's own `fvar(10)` (`pos x`, read before it
     moves) on tick t + 1: the player reads it moved. The same for P2's.
   - P1's `fvar(11)` (`helper(11), pos x`) on tick t equals helper 11's own `fvar(10)` on tick t: not yet moved.
   - Each player counts `var(22)` up by one in its turn (1 after tick 0). Helper 10's `var(22)` (`parent, var(22)`)
     is t on tick t, read before its parent's turn; helper 11's is t + 1. On tick 0 both helpers run last and read 1.
7. **A state change from -2** (tick-spec section 4: buffered, applied before the current state, which runs at once).
   Both: state 1001 on tick 20; `var(8) = 100` on tick 20 (1001's time 0, plus 100); `var(9)`, 1000's time, stops
   at 19.
8. **`AnimElemTime` around the loop** (anim.go `Action`, `AnimElemTime`). Action 1 is 4, then a loop of 3 and 3:
   total time 10, loop time 6, loop start element 2. The animation steps after the states run, and its time goes back
   to the loop's start one step after it reaches the total, so the time a trigger reads on tick t is t up to 10, then
   5, 6, 7, 8, 9, 10 over and over. `AnimElemTime(n)` is that time minus the elements before n. Both, ticks 0 to 30
   (states 1000 and 1001):

   | Tick | 0..3 | 4..6 | 7..9 | 10 | 11, 12 | 13..15 | 16 | 17, 18 | 19..21 | 22 | 23, 24 | 25..27 | 28 | 29, 30 |
   |---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
   | time read | t | t | t | 10 | 5, 6 | 7..9 | 10 | 5, 6 | 7..9 | 10 | 5, 6 | 7..9 | 10 | 5, 6 |
   | element (`AnimElemNo(0)`) | 1 | 2 | 3 | 2 | 2 | 3 | 2 | 2 | 3 | 2 | 2 | 3 | 2 | 2 |

   `var(40..42)` = `AnimElemTime(1..3)` = time, time - 4, time - 7; `var(44)` = `AnimTime` = time - 10. So on the
   first tick of each later pass through element 2 (ticks 10, 16, 22, 28), `AnimElemTime(2)` is 6, not 0, and
   `AnimElem = 2` (`var(45)`) is 1 on tick 4 only. `AnimElem = 1` (`var(46)`) is 1 on tick 0 only. Element 3's
   first ticks (7, 13, 19, 25) read `AnimElemTime(3) = 0`.
9. **`VelSet` with `z`.** Helper 11: `fvar(20)` (`vel z`) 0.5 from tick 0 (physics N has no friction); `fvar(21)`
   (`pos z`) 0 on every tick. The stage sets no z bounds, so z is off (`zmin = zmax = 0`), and each turn ends by
   clamping `pos z` between the edge depths, 0 and 0 (char.go `zDepthBound`).
10. **The blank `[Remap]` entry.** IKEMEN GO's compiler maps a button only when the entry names one, so `c` stays `c`.
    P1: `var(51)` (`command = "vgc"`, on `c`) 1 on tick 5 only, `var(52)` (its count) 1 from tick 5. `vgx` is written
    `x` and compiled as `y`: `var(53)` 0 on tick 8 and 1 on tick 11 only; `var(54)` 1 from tick 11. P2: all four 0.
    By MUGEN's documentation `var(51)` and `var(52)` would stay 0.
11. **The Pause** (P1's state 1001 at time 10, tick 30: `time = 30`, `endcmdbuftime = 10`, `movetime = 0`). It starts
    on the next tick (`docs/ikemen-vs-mugen.md`): no state, helper or animation runs from tick 31 for 30 ticks, and
    the trace's `pausetime` says how long each is held. The changed-input runs are designed from this run's pause
    window, with their answers written below before they run.

## The Pause crossed by a changed input

Written after the base run, before the changed runs. The base run showed the pause on ticks 31 to 60, `pausetime`
30 down to 1 for every entity. `ord` was then given a command `a` of its own (`ord.cmd`): the configuration's `a` is
a blank command, which never completes, so the tracer's `a` column could not show a press. The base run is repeated
with it, and must still give the answers above.

Read in IKEMEN GO's source (system.go 2836-2855; char.go 13286-13312; input.go `Command.Step`):
- The Pause buffers its time on tick 30; on tick 31 the pause timer starts at 30, before the characters act, and it
  counts down at the start of each tick after. So during tick t the timer is 61 - t, the trace's `pausetime`.
- Commands are stepped every tick, paused or not (tick-spec section 3). A command's buffer stops counting down only
  where the pause timer is at most `endcmdbuftime` (here ticks 51 to 60) and the character cannot act; then a
  completed command also gets one tick more. `a` has `buffer.time` 1 and IKEMEN GO's default `buffer.pauseend` on.

| Run | Press | Expected |
|---|---|---|
| a | P2 `a` on record 40: pause timer 21, outside the window | first difference on tick 40, P2's `a`; `a` is 1 on tick 40 only |
| b | P2 `a` on record 55: pause timer 6, inside the window | first difference on tick 55, P2's `a`; `a` is 1 on ticks 55 to 61, the first tick after the pause included |

Neither press changes anything else: the held states do not run, and nothing reads `a`.

## Result (run 2026-12-10, stock IKEMEN GO v1.0.0, pin `1c6351b619a9825b`)

**Every expected answer held**, in the base run, in its repeat with `a` added, and in both changed runs.
`p14-check.py` checks the base trace against items 1 to 11 (`python oracle/probes/p14-check.py <out>/p14.trace`):
27 checks, none failed. In short:
1. `stcommon` beside the character is the one used: `var(50) = 7` and state 1000 from tick 0.
2. `&&` in a controller evaluates both sides (`var(1) = 2`, `var(11) = 12`, `var(2) = 5`); between trigger lines
   it stops (`var(4) = 0`).
3. The first Statedef header exits early (`var(5) = 0`); the later one does not (`var(7) = 8` from tick 20).
4. A repeated parameter keeps its first value (111).
5. Nested redirects chain left to right over three entities (P1 20, 22, 10; P2 10, 12, 20), and read 0 where a
   value is not yet set on tick 0.
6. The run order: a player reads the helper that runs before it already moved, and the one that runs after it not
   yet; helper 10 reads its parent's counter as t, helper 11 as t + 1.
7. The state change from -2 runs 1001 on tick 20 at time 0, and 1000 does not run on that tick.
8. `AnimElemTime` around the loop is the table above: on the first tick of each later pass through the loop's
   first element it reads the loop time (6), so `AnimElem = 2` is true on tick 4 only. Elecbyte's documentation
   says the same of MUGEN: `AnimElemTime` does not trigger on the first tick of a second or later loop of an
   animation with a finite loop time. No difference.
9. `VelSet z`: `vel z` 0.5, `pos z` 0 throughout, z being off on this stage.
10. The blank `[Remap]` entry leaves `c` pressable (`var(51)` 1 on tick 5), and `x = y` remaps (`vgx` on tick 11, not
    8). `docs/ikemen-vs-mugen.md` now records it as run.
11. The pause holds every entity on ticks 31 to 60, `pausetime` 30 down to 1.

The changed runs, against the repeated base run:

| Run | First difference | Lines that differ |
|---|---|---|
| a | tick 40, P2, `cmds` `00000` to `00100` | that one line: `a` is 1 on tick 40 only |
| b | tick 55, P2, `cmds` `00000` to `00100` | ticks 55 to 61, P2's `cmds` only: `a` is 1 through the pause's end and one tick after |

So, with probe 3, **a changed input first differs at the tick named in advance through a Pause too**, and a command
completed inside `endcmdbuftime` stays buffered until the pause ends.

**A blank second definition.** `a` has two definitions here: `ord`'s own, on `a`, and the configuration's, which is
blank (`data/common.cmd`). In runs a and b `a` shows only on the ticks a press makes it, and never in the base run: the
blank definition adds nothing. Probe 15 shows the other half, a name with only a blank definition (`menu`) never
firing. MUGEN has no configuration command file, so there is no difference to record.
