# Probe 40: the movement mechanics probe 39 does not reach

Milestone 1b step 3. The orchestrator's ruling after step 3's first commit: probe 39 leaves five lines of the runtime's
port unread, and step 4's common states stand on them. Probe 40 runs vgphys (`tests/synthetic-fixtures/vgphys`) again
on a second input, `p40.input`, to read them:

1. the air-jump count's increment: a second press of up in the air is refused (`airjump.num` is 1);
2. the count's reset on the ground: after landing, the air jump works again;
3. the crouch's reset of x velocity, with the player still moving: down pressed while walking;
4. ChangeState's own automatic turn, for a MUGEN character with control, standing, from state code (`changeStateEx`,
   char.go 6732-6738), which commandUpdate's turn does not do first: state 30 is not 0, 11 or 20;
5. the automatic turn in state 52, which for a MUGEN character comes only on its animation's last tick (commandUpdate,
   char.go 13262-13266): P1 lands with control while P2 is behind it.

These are minimal fixture states, not a draft of the common states.

## The fixture's mode 2

vgphys gains a mode, var(46), which state -3 sets to 1 on a press of a. Probe 39's input presses no a, so its run is
the same; that is checked by running probe 39 again on the changed fixture (below). In mode 2:

- state 10's slide (its VelSet x 3 at time 0) is off, so the crouch's reset of x velocity shows;
- state -1 does not move P1 into state 2000 at count 220 (part 2's controllers' state);
State 0 changes to state 30 on a press of y; state 30 (standing, physics S, control) sets var(47) and changes to 0 on
a press of x. Once var(47) is set, state 52 has control, from a CtrlSet at its time 0: CtrlSet is part 2's (its header
says "3b"), so step 3's first part compares only up to the landing that reaches it, the last. Probe 39's input
presses neither y nor x.

## Expected, written before the run

From `p39-model.py --input p40.input --last 470`, which is probe 39's model with the mode, state 30 and ChangeState's
turn added, read in IKEMEN GO's source as cited there. Ticks are the trace's.

- **150**: both players press a; var(46) is 1 from tick 150 (state -3 sets it before the records read it).
- **The crouch, 172**: P1 walks from 160 (state 20, x velocity 2.04 after friction on 171). On 172, down with right
  still held: state 10 with x velocity 0, which stays 0 (no slide); state 11 on 174; up from crouching to state 12
  on 183, when down is let go, then 0 on 185.
- **The air jumps, 200 to 268**: the jump on 200 (state 40; 50 on 203). The air jump on 208 (state 45, run at once
  into 50: y velocity -8.1 at the press, -7.66 after gravity). The press on 216 is refused: P1 stays in 50, y
  velocity -4.14 then -3.70. The landing on 249 (state 52, then 0 on 251). The jump on 260 and the air jump on 268,
  allowed again (y velocity -7.66 on 268).
- **ChangeState's turn, 380**: P1 lands again on 309 and reaches state 0 on 311. y on 315: state 30 on 316. P2 walks
  forward from 312, passes P1 and turns on 359 (animation 5, facing 1), walking on backwards until 375 and stopping
  at x -86.16 on 379. P1 stays facing right in state 30, with P2 behind. x on 380: in that tick's ChangeState P1 turns
  (facing -1) and enters state 0, whose Statedef sets animation 0. Without ChangeState's turn it would turn one tick
  later, on 381, in commandUpdate, with animation 5. The landings on 249 and 309 are without control, as in probe 39.
- **The turn in state 52, 434**: P1 jumps on 390 (facing left, toward P2); P2 walks right under it from 392, passes it
  and turns on 411. P1 lands on 432 in state 52 with control (it has been in state 30), P2 behind. 433: animation 47's time is -1, so
  no turn. 434: its time is 0, and commandUpdate turns P1 (facing 1, animation 5); state 52's own `animtime = 0` then
  reads animation 5, whose time is -1, so P1 stays in state 52 until 435, when it goes to 0. Part 2's.

P1's x stays -41.20 from tick 172 on.

## What is compared

Step 3's first part (`TestPhysProbe40`, in `compiler/backend-godot`) compares ticks 140 to 431 in the three forms,
leaving out part 2's rows and their variables as probe 39's test does: everything above but the turn in state 52.
Part 2 compares to tick 470.

## Before this page was committed

A first run was made before this page was committed, on an earlier draft of the fixture in which every landing in
mode 2 had control (the CtrlSet's trigger was var(46), not var(47)). Stock and the headless build wrote the same
2,350 lines, and the model matched them on every value but one row, P2's state number as P1's state -3 reads it
(vars 42 and 43, part 2's), on the four ticks where P2's keys change its state: the model now gives the number the
waiting change has already set (stateChange1, char.go 6568-6569), marked "after probe 40's run". The draft's control
on every landing would have ended step 3's first comparison on tick 248, so the CtrlSet now waits for state 30. The
expectations above are the model's on the fixture as committed here, and the run is made again on it.

## Results

Run on 2026-12-11 on the fixture as committed with the expectations (5d3da89).

**IKEMEN GO.** Stock (pin `575dc73bb92044c7`) and the headless build (pin `6da9800db152bd17`) write the same 2,350
`T`, `E`, `P` and `V` lines. The model equals the headless trace on every value from tick 140 to 469: 24,366 values
compared, 0 differ. Every expectation above held, the turn in state 52 on 434 and the change to 0 on 435 included.

**Probe 39 on the changed fixture.** The headless build writes every one of probe 39's 4,620 lines as before, and
stock equals it on the 2,100 `T`, `E`, `P` and `V` lines, so the mode leaves probe 39's run as it was; its slice is
re-cut for the new pin, every other line the same.

**The runtime, part 1** (`TestPhysProbe40`): from tick 139 of `traces/p40-tev.trace`, with the replay's keys, part
2's rows and variables left out. The plain, the fallback and the interpreter form each equal the slice on ticks 140
to 431: E 7,008, V 1,752 and W 4,179 compared in each, 0 differ. The statement-deletion sweep over the lines probe 40
was written for (the air-jump count's increment and reset, the crouch's reset of x velocity, ChangeState's turn,
`mugen_character`): 21 mutants, 21 caught.
