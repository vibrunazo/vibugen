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
  -p1 vganim/vganim.def -p2 vganim/vganim.def -vgvars "20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,37,38,39,40,41"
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
