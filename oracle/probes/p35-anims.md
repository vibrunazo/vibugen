# Probe 35: the animation clock, in IKEMEN GO and in the runtime's three forms

Milestone 1b step 2. No traced fixture so far reads an animation's clock, and the runtime does not step one: the
trace's animation and element fields have not been compared. This probe makes the clock's paths happen and records
what IKEMEN GO does: a loop back to a loop start, a last element of -1 ticks, elements of 0 ticks in the middle and
at the end, an element of -1 ticks that is not the last, ChangeAnim with `elem`, with `elem` and `elemtime`, with an
`elem` past the last element, with an `elem` on an element of 0 ticks, a ChangeAnim to an action that does not exist,
ChangeState's `anim`, a ChangeAnim into the action already running, and the triggers that read the clock:
`AnimTime`, `AnimElemNo`, `AnimElemTime`, old-style `AnimElem` (on an element that exists and on one that does not:
probe 11's disputed reading), `Anim` and `SelfAnimExist`. It also has persistence in a negative state, whose counters
are the player's (Milestone 1b step 1 left `negative_counters` unchecked).

Which of these a character reaches, counted in the animation files: Bola has 169 actions, 10 with a loop start after
the first element, 69 ending in a -1 element, one with an element of 0 ticks. Of the 93 benchmark characters whose
animation file the count could find, 19 have an element of 0 ticks and one an element of -1 ticks that is not the
last; none has a time below -1, and none an action whose time before its loop start comes out negative (the one case
of `UpdateSprite`'s clock this fixture leaves out).

## Set-up

`tests/synthetic-fixtures/vganim` is a character of vibugen's with no sprite file, built like vgblock: vganim against
vganim on vibugen's stage, with no input. Its actions (all elements blank, sprite -1,-1; times in ticks):

| Action | Elements | Loop start | As read: total, loop, pre-loop time |
|---|---|---|---|
| 0 | 10, 10 | 1 | 20, 20, 0 (the common states' standing animation) |
| 10 | 3, 2, 4, 1 | 3 | 10, 5, 5 |
| 11 | 2, 0, 3, -1 | 1 | -1 (it holds on its last element) |
| 12 | 2, -1, 3 | 1 | 2, 2, 0: the reader restarts its sums at the -1 element |
| 13 | 3, 2, 0 | 1 | 5, 5, 0 |

Once round state 2 begins, each player enters its state 1000 (state -1's ChangeState, as in ops). State 1000's
Statedef sets `anim = ifelse(teamside = 1, 10, 11)`: P1 begins in action 10, P2 in action 11. Then, by the state's
time (0 on the tick of the entry, tick 140):

| Time | Tick | Row | P1 | P2 |
|---|---|---|---|---|
| 14 | 154 | ChangeAnim `value = ifelse(teamside = 1, 12, 13)` | into 12 | into 13 |
| 24 | 164 | ChangeAnim `value = 10, elem = 3` | | |
| 30 | 170 | ChangeAnim `value = 10, elem = 2, elemtime = 1` | | |
| 34 | 174 | ChangeAnim `value = 11, elem = 7`: past the last element | | |
| 38 | 178 | ChangeAnim `value = 999`: no such action | | |
| 41 | 181 | ChangeAnim `value = 11, elem = 2`: an element of 0 ticks | | |
| 46 | 186 | ChangeState `value = 1001, anim = 13` | | |

State 1001's Statedef names no anim, so 13 stays; at its time 10 (tick 196) a ChangeAnim into action 10, and at its
time 20 (tick 206) a ChangeAnim into action 10 again.

What is traced:
- **State -3**, from the tick after the entry (its rows hold once `stateno >= 1000`, and state -3 runs before state
  -1's change): `var(20) = AnimTime`, `var(21) = AnimElemNo(0)`, `var(22..24) = AnimElemTime(1)`, `(2)`, `(4)`,
  `var(25) = AnimElem = 2`, `var(26) = AnimElem = 2, >= 0`, `var(27) = AnimElem = 9`, `var(28) = !(AnimElem = 9)`,
  `var(29) = AnimElemNo(-2)`, `var(30) = AnimElemNo(3)`, `var(31) = AnimElemNo(-100)`, `var(32) = Anim`,
  `var(33) = SelfAnimExist(13)`, `var(34) = SelfAnimExist(999)`. State -3 runs before anything in the tick can change
  the animation, so it reads the clock as the previous tick's step left it.
- **States 1000 and 1001**, every tick after their ChangeAnims: `var(37) = AnimElemNo(0)`, `var(38) = AnimTime`,
  `var(39) = AnimElemTime(1)`: the clock right after a change, before the tick's step.
- **State -2**: `VarAdd var(40)` with `persistent = 3` and `VarAdd var(41)` with `persistent = 0`, each under
  `stateno >= 1000`.
- The `E` lines' animation and element (`anim()` and `animElemNo(0)`, after the tick's step).

The command, from the repository's root, with Go on `PATH` and `<release>` the IKEMEN GO v1.0.0 release folder (stock:
leave out `VG_ENGINE`):

```bash
VG_CHARS=tests/synthetic-fixtures/vganim VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p35.input <out folder> \
  -p1 vganim/vganim.def -p2 vganim/vganim.def -vgvars "20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,37,38,39,40,41"
```

## Expected, written before the run

All read in IKEMEN GO's source at v1.0.0. `anim.go`: the reader's total, loop and pre-loop times (410-435), `Reset`
465, `AnimTime` 485, `AnimElemTime` 489-503, `AnimElemNo` 504-548, `SetAnimElem` 587-619, `animSeek` 620-648, the
clock in `UpdateSprite` (649-672), `Action` 784-830, `AnimationTable.get` 1227-1235. `char.go`: `changeAnimEx`
4648-4688, `changeAnim` 4690-4716, `setAnimElem` 4727-4753, `animElemNo` 5238, `animElemTime` 5245, `selfAnimExist`
5269, `animTime` 5276, `changeStateEx` 6727-6756, `actionRun` 11922-12192 (states -3 and -2), `tick` 12477-12495.
`bytecode.go`: `changeAnim.Run` 5480-5528, `stateDef`'s anim 4928-4934, `StateBlock.Run` 4575-4732;
`compiler_functions.go` 579-612 (ChangeAnim's `elem` and `elemtime` are stored before `value`).

- **When the clock steps.** Each entity's animation steps once a tick in `Char.tick`, from `globalTick`, after every
  state has run (`System.action`: `charList.action`, `charUpdate`, then `globalCollision` and `globalTick`). So a
  trigger reads the clock the previous tick's step left, and the trace's element is the one after this tick's step.
- **A change.** `changeAnim` takes a fresh copy of the action (`AnimationTable.get`): every change, even into the
  action already running, starts the clock at 0. An action that does not exist changes nothing: the number, the
  clock and the element stay. ChangeState's `anim` changes the animation in `changeStateEx`, before `stateChange1`,
  and a Statedef without `anim` keeps it.
- **The step** (`Action`, with the clock part of `UpdateSprite` at its head). For a total time above 0: once the time
  has reached the total, the element goes back to the loop start with its time at 0; `animSeek` moves past elements
  of 0 ticks (and of -1 ticks that are not the last). Then an element of 0 ticks or less is left at once; the element's
  time goes up by 1, and the element is left when it reaches its time; past the last element, the loop start. The
  animation's time is set back by the loop's length once it has reached the total, then goes up by 1. An action whose
  last element is -1 ticks (total -1) never loops: its time and the last element's time go up for ever.
- **What follows for these actions**, from the model below:
  - In the trace (after each tick's step), the entry tick's own step counts one tick of the first element. Action 10
    (P1): element 1 shows on ticks 140 and 141, 2 on 142 and 143, 3 on 144 to 147, 4 on 148; then 3 on 149 to 152
    and 4 on 153, and so on.
  - **On the tick an action loops**, the animation's time equals the total, and `AnimElemTime` of each element is its
    time since that element began on the way through, not 0: P1 reads `AnimElemTime(1) = 10` on tick 150, with
    element 3 showing. That is probe 11's control, which came out 11 ticks true and 9 false: element 2's time stays 0
    or more on the loop tick too.
  - Action 11 (P2): element 1 shows on tick 140, element 3 on 141 to 143, element 4 from 144 for ever; element 2
    (0 ticks) never shows, and `AnimElem = 2` is true on tick 142, read before that tick's step (element 2's time is 0
    there).
  - Action 12 (P1 from tick 154): its total is 2 ticks, so it shows element 1, then element 3, then loops: elements 1
    and 3 alternate each tick (1 on 154, 3 on 155, 1 on 156, ...), and the -1 element never shows.
  - Action 13 (P2 from tick 154): element 1 shows on 154 and 155, 2 on 156 and 157, then 1 on 158 to 160 and 2 on 161
    and 162: the last element (0 ticks) never shows, and the loop back to element 1 comes on the step that leaves
    element 2.
- **ChangeAnim's `elem`** (`Char.setAnimElem`, then `SetAnimElem`): an element below 1 or past the last becomes element
  1 with element time 0; an element time below 0 or not below the element's time becomes 0. The animation's time is set
  to the times of the elements before it, plus the element time. `SetAnimElem` moves past nothing when the total is
  -1 (`UpdateSprite`'s clock runs only for a total above 0): ChangeAnim into action 11 at element 2 leaves the clock on
  the element of 0 ticks, so `AnimElemNo(0)` reads 2 right after it (tick 181), and the next step leaves it for
  element 3.
- **The triggers.** `AnimTime` is the animation's time minus the total. `AnimElemTime(n)` is undefined for n below 1 or
  past the last element, else the time minus the times of the elements before n. `AnimElemNo(t)` is undefined for t
  below minus the animation's time, else the element at t ticks from now (back through the loop for t below 0). An
  undefined value is stored as 0, and `!` keeps it undefined (probe 11). Old-style `AnimElem = n, op m` is
  `AnimElemTime(n) op m` behind the undefined guard: on element 9, which no action has, undefined.
- **State -2's persistence.** A negative state's counters live with the player (`gi().states`, its `StateBytecode`'s
  `ctrlsps`), never reset by a change of state. They count down from the round's first tick whatever the trigger, so
  they are at 0 or less by tick 141: both rows run on tick 141, `persistent = 3` every third tick after (144, 147,
  ...), `persistent = 0` never again. Each player has its own: P2's rows run on the same ticks as P1's.
- **The model** (`p35-model.py`, beside this page) runs this reading over the schedule and gives, for each player and
  tick, the `E` animation and element and every traced variable. Some of its rows (P1 above, P2 below; v20 is
  `AnimTime`, v21 `AnimElemNo(0)`, v22 `AnimElemTime(1)`, v25 `AnimElem = 2`, v26 `AnimElem = 2, >= 0`, v29
  `AnimElemNo(-2)`, v30 `AnimElemNo(3)`, v37 to v39 the clock after the tick's changes):

| Tick | Slot | Anim | Elem | v20 | v21 | v22 | v25 | v26 | v29 | v30 | v37 | v38 | v39 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 140 | P1 | 10 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | -10 | 0 |
| 149 | P1 | 10 | 3 | -1 | 4 | 9 | 0 | 1 | 3 | 3 | 4 | -1 | 9 |
| 150 | P1 | 10 | 3 | 0 | 3 | 10 | 0 | 1 | 3 | 3 | 3 | 0 | 10 |
| 151 | P1 | 10 | 3 | -4 | 3 | 6 | 0 | 1 | 4 | 4 | 3 | -4 | 6 |
| 155 | P1 | 12 | 3 | -1 | 1 | 1 | 0 | 0 | 0 | 3 | 1 | -1 | 1 |
| 156 | P1 | 12 | 1 | 0 | 3 | 2 | 1 | 1 | 1 | 3 | 3 | 0 | 2 |
| 164 | P1 | 10 | 3 | 0 | 3 | 2 | 1 | 1 | 1 | 3 | 3 | -5 | 5 |
| 170 | P1 | 10 | 3 | -4 | 3 | 6 | 0 | 1 | 4 | 4 | 2 | -6 | 4 |
| 174 | P1 | 11 | 1 | -2 | 3 | 8 | 0 | 1 | 3 | 3 | 1 | 1 | 0 |
| 181 | P1 | 11 | 3 | 8 | 4 | 7 | 0 | 1 | 4 | 4 | 2 | 3 | 2 |
| 186 | P1 | 13 | 1 | 8 | 4 | 7 | 0 | 1 | 4 | 4 | 1 | -5 | 0 |
| 190 | P1 | 13 | 1 | -1 | 2 | 4 | 0 | 1 | 1 | 1 | 2 | -1 | 4 |
| 196 | P1 | 10 | 1 | 0 | 1 | 5 | 0 | 1 | 2 | 2 | 1 | -10 | 0 |
| 206 | P1 | 10 | 1 | 0 | 3 | 10 | 0 | 1 | 3 | 3 | 1 | -10 | 0 |
| 141 | P2 | 11 | 3 | 2 | 1 | 1 | 0 | 0 | 0 | 3 | 1 | 2 | 1 |
| 142 | P2 | 11 | 3 | 3 | 3 | 2 | 1 | 1 | 1 | 4 | 3 | 3 | 2 |
| 144 | P2 | 11 | 4 | 5 | 3 | 4 | 0 | 1 | 3 | 4 | 3 | 5 | 4 |
| 154 | P2 | 13 | 1 | 15 | 4 | 14 | 0 | 1 | 4 | 4 | 1 | -5 | 0 |
| 158 | P2 | 13 | 1 | -1 | 2 | 4 | 0 | 1 | 1 | 1 | 2 | -1 | 4 |

  On every tick from 141: `var(27)` and `var(28)` are 0 (undefined both), `var(31)` is 0 (undefined: no animation has
  run 100 ticks), `var(32)` is the animation in use before the tick's changes, `var(33)` is 1 and `var(34)` 0;
  `var(23)` and `var(24)` follow from the times as above (`var(24)` is 0 while the action has only 3 elements:
  undefined). `var(40)` is 1 on tick 141 and goes up by 1 on every third tick after; `var(41)` is 1 from tick 141.
  The rows not shown follow the model; the runtime test compares every tick.
- **Both engines** should write the same `T`, `E`, `P` and `V` lines.
- **The runtime.** Each of the three forms, run from tick 139 of the stored slice, should equal it on every value on
  ticks 140 to 219: the `E` lines' state, velocities, life, power, control, facing, hit pause, and now the animation
  and the element, the `V` lines' 20 variables and the `W` lines. The seed's clock is unknown (the trace does not
  hold it); the first change, on tick 140, sets it before anything steps or reads it.

**Read only, not run here:** an action whose time before its loop start is negative (no character reaches it; the
runtime stops there); the step under `AssertSpecial`'s `animfreeze` and in a hit pause with `animatehitpause`; a
pause's held step; ChangeAnim2, `animplayerno`, `spriteplayerno`, `readplayerid`, `redirectid`, and an anim from
a common file (the `F` prefix), all of which the backend refuses; ChangeAnim to -2 (IKEMEN GO's empty animation) and
to another negative number (action 0).

## Results

Run on 2026-12-11, after the expectations above were committed (48627d5).

**Two expectations were wrong**, both in what the page read, not in the clock:
- **The trace's element field is not `animElemNo(0)`.** The tracer calls stock Lua's `animElemNo(0)`, and IKEMEN GO's
  Lua function asks the character for `animElemNo(-1)`, "because animations step before scripts run" (`script.go`
  8015-8018); `animElemTime` likewise subtracts 1. So the `E` lines' element is the element one tick back from the
  clock after the tick's step, and where that look back crosses a loop it wraps to the loop's last element: P1's
  element field reads 4 on tick 144, where the clock is on element 3. The triggers read the clock as the model has it:
  every `V` value matched on the first run. The model's element is now `animElemNo(-1)`, undefined written as 0, and
  the runtime's trace writes the same (`harness/trace_lib.gd`, `elem`). `docs/tick-spec.md` section 9 says so.
- **A negative state has no persistence.** Both of state -2's rows ran on every tick from 141. IKEMEN GO's compiler
  reads `persistent` only in a state numbered 0 or more (`compiler.go` 6893, `if c.stateNo >= 0`): in a negative
  state every controller keeps persistence 1. vibugen's IR already says so (the frontend is that compiler's cut), so
  the generated forms never wrote a counter there, and step 1's `negative_counters` was code no character reaches; it
  is removed. (A refusal of persistence in a negative state, added in the backend with it, could fire for no CNS
  input, since the frontend stores 1, and was removed as dead too.) Elecbyte's documentation describes `persistent`
  without excepting negative states: `docs/ikemen-vs-mugen.md`. Bola writes `persistent` in no negative state; of the
  fixtures, only vganim's two rows do.

The model (`p35-model.py`) now carries both corrections, each marked "after the run".

**The fixture changed after the first run.** ChangeAnim's `elemtime` is IKEMEN GO's only, outside the scope
(`docs/scope-table.md`), and the program refuses a character that writes it (the tests' compile does not check the
scope, so the first commit's checks passed). The row at time 30 lost `elemtime = 1`: it is ChangeAnim `value = 10,
elem = 2` now. On the first run, with `elemtime`, the trace equalled the model (as corrected above) on all 3,520 values;
the rerun differs from it on ticks 170 to 173 only, as the row's change says, and equals the model too.

**IKEMEN GO** (the rerun, the one stored):
- **Stock and the headless build** (pins `da5e9e8ed6b3c543` headless, `9c1478503994d892` stock) write the same 1,100
  `T`, `E`, `P` and `V` lines.
- **The model's values**: the headless trace's `E` animation and element and its 20 `V` values equal the model's on
  every tick from 140 to 219, both players: 3,520 values compared, 0 differ.
- **What the model read and the run confirmed**: the loop tick (`AnimElemTime(1) = 10` on tick 150, probe 11's control
  explained), action 12's total of 2 ticks with the -1 element never shown, the elements of 0 ticks never shown (and
  `AnimElemNo(0) = 2` right after ChangeAnim into action 11 at element 2, before the step), an `elem` past the last
  element giving element 1, a missing action changing nothing, ChangeState's `anim` kept by a Statedef without one, and
  a change into the running action starting it over.

The slice was then `traces/p35-ticks139-219.trace`, ticks 139 to 219 of the headless run; the additions below replaced
it with the rerun's, ticks 139 to 239.

**The runtime** (`compiler/backend-godot`, `TestAnimProbe`): 64 `E` and `V` values a tick; 10 change on the tick the
players enter their state, and 38 change after it (19 for each player: the animation, the element, the state and 16
variables). The 4 undefined readings (`var(27)`, `var(28)`, `var(31)`, `var(34)`) hold 0 throughout.
- **The plain, the fallback and the interpreter form** each equal the stored slice on every value: E 1,920, V 3,200
  and W 3,486 compared in each, 0 differ.
- Every other trace test now compares the `E` lines' animation and element too, each from a seed whose clock is
  unknown and set by the state entry's change on tick 140: the ops trace, probes 28, 29 and 30 (whose seed moved from
  tick 140 to 139, and whose slice keeps tick 139's `W` lines for it, `tev-slice.py`), 0 differ in each form.

## Three additions after the first runs (expected, written before their run)

The sweep of the new runtime lines (Milestone 1b step 2) left the clock's seek past elements of 0 ticks (`animSeek`)
uncaught: on every path vganim took, `Action`'s own step past such an element gave the same clock. And the swap check
found no fixture asking `SelfAnimExist` with an undefined number. So vganim gains, and the run goes to tick 239
(`p35.input`: 240 frames):
- **Action 14**: 2 ticks, then the loop: an element of 0 ticks (the loop start) and one of 3. As read: total 5, loop 3,
  pre-loop 2.
- In state 1001, at its time 26 (tick 212) ChangeAnim into action 14; at time 36 (tick 222) ChangeAnim into action 14
  with `elem = 2`, its element of 0 ticks; at time 44 (tick 230) ChangeAnim into action 13 with `elem = 3`, its last
  element, of 0 ticks.
- In state -3, `var(35) = SelfAnimExist(1 / 0)`.

Expected, from the same reading and the model (`p35-model.py`, extended; both players alike from tick 186):
- **Action 14 loops onto its element of 0 ticks.** Element 1 shows on tick 212, element 3 from 213 on. On the tick it
  loops (217, then every third tick) the clock is on element 2 after the step, so the triggers read
  `AnimElemNo(0) = 2` on ticks 217, 220, ...; the next step's `UpdateSprite` moves it to element 3 (`animSeek`), so the
  trace's element stays 3.
- **ChangeAnim onto the element of 0 ticks** (tick 222): `SetAnimElem`'s `UpdateSprite` runs `animSeek` (the total is
  above 0), which moves the clock to element 3 at once: `var(37) = AnimElemNo(0)` reads **3** right after the change,
  where action 11's same change (total -1, no seek) read 2 on tick 181. `var(38) = -3`, `var(39) = 2`.
- **ChangeAnim onto action 13's last element** (tick 230): the seek runs past the end, tries again, and stays on the
  last element (`animSeek`'s second pass): `var(37) = 3`, `var(38) = 0` (the time is the total), `var(39) = 5`. The
  tick's step finds the time at the total and goes back to element 1: the trace's element is 1 on tick 230.
- `var(35)` is 0 on every tick from 141: `SelfAnimExist` keeps an undefined number undefined, stored as 0 (action 0
  exists, so a number read as 0 would give 1).
- Everything before tick 212 is as before: the rows added are in state 1001 after tick 186's entry, and `var(35)` is a
  row of its own.

**What the run can break about when the clock steps**, and what it cannot. If the step came before the states in a
tick, state -3 would read the clock after that tick's step, and every `var(20)` would be one tick ahead of the model.
Whether the step is in `globalTick`, after every entity's turn, or at the end of each entity's own turn, vganim cannot
tell: both read the same from state -3, and no row reads another player's clock. That stays read (`char.go`
12477-12495 and `system.go` 3180-3191), not run.

**Result of the additions (2026-12-11).** As expected, every value.
- **Stock and the headless build** (pins `efc7c89986a484da` headless, `5a50a6fc2f691ef7` stock) write the same 1,200
  `T`, `E`, `P` and `V` lines.
- **The model**: the headless trace equals it on ticks 140 to 239, both players, 4,600 values compared, 0 differ. So
  action 14's loop shows its element of 0 ticks to the triggers on the loop ticks (217, 220, ...) and never in the
  trace; ChangeAnim onto it reads `AnimElemNo(0) = 3` at once (tick 222), where action 11's same change read 2;
  ChangeAnim onto action 13's last element stays there until the tick's step (`var(37) = 3`, `var(38) = 0` on tick 230);
  and `SelfAnimExist(1 / 0)` is undefined.
- **The runtime** (`TestAnimProbe`), against `traces/p35-ticks139-239.trace`: 66 `E` and `V` values a tick; 10 change on
  the entry tick and 38 after it; the 5 undefined readings hold 0. The plain, the fallback and the interpreter form
  each equal the slice on every value: E 2,400, V 4,200 and W 4,564 compared in each, 0 differ.
- **The seek now fails a check**: the sweep of the clock's lines, before the additions 99 of 171 mutants caught, is 106
  after them (the seek's call, its loop, its step past an element and its second pass among the newly caught). The
  unknown clock's stop, its two lines swept again once `TestAnimSeedStop` joined the trace tests, is caught too: 108 of
  171. That test seeds a world mid-animation (tick 150) and requires the run to stop on the first read of the clock, in
  each form. Of the 63 that survive, 17 are equivalent by reading (they cannot change behaviour given their callers:
  IKEMEN GO's own double clamps, the seek's repeated last steps, a branch only an undefined trigger reaches) and 46 are
  unchecked (stops nothing reaches, an action with no elements, the halt's checks, the interpreter's stops for
  parameters not ported); `docs/port-map.md` names each. The swap check's two SelfAnimExist swaps now fail too.
