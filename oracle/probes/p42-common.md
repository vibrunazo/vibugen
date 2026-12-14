# Probe 42: vibugen's common states against IKEMEN GO's, on a fixture that writes none of them

Milestone 1b step 4, its third to fifth commits. Probe 41 ran Bola, which writes its own 20, 40, 50, 100, 105, 190
and 191. This probe runs `tests/synthetic-fixtures/vgcommon`, which writes no state the common states write, so every
movement state of `common/vibugen-common.cns` but 51 runs. Its friction thresholds are not IKEMEN GO's defaults
(stand 3, crouch 0.5), so a common state that reads `const(movement.stand.friction.threshold)` or
`const(movement.crouch.friction.threshold)` shows which value it read; `vgcommon640.def`, the same character at
localcoord 640, shows what `const240p(-2)` reads.

## The fixture

`vgcommon.def` (localcoord 320) and `vgcommon640.def` (localcoord 640, 480) name the same files. Constants: vgphys's
(walk 2.4 and -2.2, run 4.6 and -4.5, -3.8, jump -8.4, jump back -2.55 and forward 2.5, running jump forward 4, -8.1,
air jump -8.1 and back -2.55 and forward 2.5, one air jump at a height of 35 or more, yaccel 0.44, stand friction 0.85,
crouch friction 0.82), and the thresholds above. Its own states:

- -1: into its set-up state 1000 at round state 2, once; forward twice (`FF`), standing with control, into 100 with
  `value = (var(3) := 100) + (var(3) := 0)` and `ctrl = (var(5) := 2 + var(6)) - (var(5) := 1 + var(6))`; back twice
  (`BB`) into 105 with `value = (var(7) := 105 + var(6)) + (var(7) := var(6))` (var(6) stays 0). These are the review's
  ChangeState with := in value and in ctrl, constant and computed: 100 with control 1, and 105.
- 1000: anim 0 (the animation clock on the comparison's first tick), var(0) = 1, to 0 with control.

Animations: 0, 5, 6, 10, 11, 12, 20, 21, 40, 41 to 46, 47, 100, 105 and 190, all blank, with no collision box; 5, 6, 10,
12 and 40 last 3 ticks, 47 6 ticks, 190 2 ticks, the others loop.

## The runs

`p42.input`: P1, from frame 150: walks forward and back; crouches; runs and crouches out of the run; jumps neutral,
back, forward with an air jump forward, neutral with an air jump back; runs and jumps from the run, over P2; runs back
past P2; hops back. P2 presses nothing.

    VG_CHARS=tests/synthetic-fixtures/vgcommon [VG_STCOMMON=common/vibugen-common.cns] \
      [VG_ENGINE=spikes/s2/headless/headless.exe] bash oracle/run.sh <release> <run> oracle/probes/p42.input <out> \
      -p1 vgcommon/vgcommon.def -p2 vgcommon/vgcommon.def

Eight runs: the stock arm (no `VG_STCOMMON`) and the ours arm, each in the headless build and in stock IKEMEN GO, at
320; and the two arms in the headless build at 640 (`vgcommon640.def` on both sides).

## Expected, written before the run

Read in IKEMEN GO's source at v1.0.0: `char.go` `actionPrepare` 11717-11870 (the hard-coded keys 11740-11785: the
crouch keeps the x velocity from state 100 only, 11758-11762; the walk unless `ASF_nowalk`, 11769-11774; AssertSpecial's
flags cleared after the keys, 11847-11861), `autoTurn` 6490-6504 (not with `ASF_noautoturn`), its two callers
(`changeStateEx` 6727-6756, on a change of state with control, standing or crouching; `commandUpdate` 13262-13266, in
states 0, 11, 20 and 52 only), `constp` 5418-5420; `bytecode.go` `assertSpecial.Run` 5035-5078, `stateDef.Run`'s
sprpriority 4911-4913, the two thresholds 2687-2690, `const240p` 3035-3036.

1. **The same lines on every tick**, ours against stock: in each of the three pairs (headless at 320, stock IKEMEN GO
   at 320, headless at 640) the two arms write the same lines, and at 320 stock equals the headless build on the `T`,
   `E`, `P` and `V` lines in each arm. Any difference becomes a named exception only through the orchestrator.
2. **The common states entered** at 320, from the `E` lines: 5900, 190 and 191 within the round's first tick, then 0;
   1000 and 0 at the set-up; then P1 through 20, 0, 20, 0, 10, 11, 12, 0, 100, 10, 11, 12, 0, 40, 50, 52, 0, 40, 50, 52,
   0, 40, 50, 45, 50, 52, 0, 40, 50, 45, 50, 52, 0, 100, 40, 50, 52, 0, 100, 0, 105, 106, 0 (a press of forward or back
   before a run or a hop is a tick of 20 first); P2 in 0. The run writes the list with the ticks. 51 is entered by
   nothing: it stays unchecked.
3. **Each row that reads a threshold, a flag or const240p, and the plant that shows it read** (each planted in our file
   alone and run in the ours arm, headless; caught when any line differs from the ours arm's):
   - state 0's stop under the stand threshold: after the walk forward, the walk's velocity (2.04 after friction) is
     under 3, so it stops on state 0's first tick; planted back as `< 2`, it does not, and the position differs.
   - 10's and 11's stop under the crouch threshold: the crouch out of the run keeps the run's velocity, a quarter goes
     at once, crouch friction slows it, and it stops once under 0.5; planted back as `< 0`, it slides on.
   - 52's stop under the stand threshold: the landings of the jump back (-2.55) and of the jump forward with its air
     jump (2.5) stop at once; the running jump's (4) after friction takes it under 3. Planted back as `< 2`: caught.
   - 106's: the hop's landing at -4.5, stopped once friction takes it under 3. Planted back as `< 2`: caught.
   - 50's `vel y > const240p(-2)`: at 320 it is -2, at 640 -4. Planted back as `> -2`: no line differs at 320, and the
     falling animation (41 to 44, 42 to 45, 43 to 46) changes later at 640: caught there.
   - 100's nowalk: running with forward held, the walk key would change to 20 on the run's first tick; removed, caught.
   - 100's noautoturn: on the tick the run back past P2 stops, its ChangeState into 0 does not turn P1, flag held, and
     the turn comes on the next tick, in 0 (`commandUpdate`); removed, the turn comes a tick earlier: caught.
4. **The runtime**, in its three forms (plain, fallback, interpreter), from tick 139 of the ours arm's headless trace at
   320, with the replay's keys, equals that trace on every compared line to the last tick. The build leaves out, with
   Skip and the reason named: state 106's MakeDust (an explod, due 1c with Explod) and state 5900's five controllers
   (round flow, due step 7; 5900 runs only in the round's first tick, before the seed). The ChangeState rows of state
   -1 are checked here: a := that gave a read of its variable would make the run's value 0 and its control 0, and the
   hop's value 0.
5. **At 640**, the runtime's three forms against the 640 ours arm's trace if the runtime runs at that localcoord as it
   stands; if it does not, const240p's read at 640 stays checked by the four-way (vgslots640) and by the plant in 3, and
   the runtime at 640 is named unchecked.

## What is stored

`traces/p42-tev.trace`: the ours arm's headless slice at 320, every tick's `T`, `E` and `V` lines and every line from
tick 139 to the end; and `traces/p42-640-tev.trace` the same at 640, if 5 runs. The stock arm is not stored: its lines
equal the ours arm's, which the run checks.

## Then

The controller-deletion sweep of our file against this probe, over the states it enters; with probe 41's, the
survivors are marked unchecked in the port map.

## Results

Run on 2026-12-13, after the expectations above were committed.

**1. The same lines on every tick: held.** Headless at 320: the two arms write the same 6,793 lines, the observer's
included; headless at 640: the same 6,820. Stock IKEMEN GO at 320 equals the headless build on the 2,220 `T`, `E`, `P`
and `V` lines in each arm. Pins (headless): stock `8e8cf08563dd4709`, ours `4a222c1243aadce0`, the same at 320 and 640
(the .def is chosen on the command line). No exception is named.

**2. The common states entered: held at 320**, as listed, from the `E` lines (5900, 190 and 191 pass within tick 0, and
1000 within the set-up's tick, 140): P1 20 from 150, 0 from 160, 20 from 170, 0 from 180, 10 from 190, 11 from 193, 12
from 206, 0 from 209, 20 from 220, 0 from 221, 100 from 224, 10 from 236, 11 from 239, 12 from 251, 0 from 254, 40 from
270, 50 from 273, 52 from 312, 0 from 318, 40 from 330, 50 from 333, 52 from 372, 0 from 378, 40 from 390, 50 from 393,
45 from 402, 50 from 404, 52 from 447, 0 from 453, 40 from 470, 50 from 473, 45 from 482, 50 from 484, 52 from 527, 0
from 533, 20 from 550, 0 from 551, 100 from 554, 40 from 566, 50 from 569, 52 from 608, 0 from 617, 20 from 630, 0 from
631, 100 from 634, 0 from 656, 20 from 690, 0 from 691, 105 from 694, 106 from 713, 0 from 720. P2 stays in 0. At 640
the running jump is half as far in screen terms and does not pass P2, so the next forward-twice (left) is back twice
there: 105 from 634, 106 from 653, 0 from 660, where 320 runs. The arms are equal on both paths.

**3. Each row and its plant.** Planted in our file alone, the ours arm run again in the headless build. The counts
are the first run's (740 frames); the second run's longer input changes the counts but not the first ticks (see its
results):

| Plant | Result |
|---|---|
| state 0: `< 2` | caught: P1's `E` line on tick 160 (the stop a tick later), 1,450 lines differ |
| state 10: `< 0` | **survives**, against the expectation: state 10 lasts its animation's 3 ticks, and the run's velocity is still over 0.5 when it ends, so only 11's stop acts |
| state 11: `< 0` | caught: tick 245, 1,276 lines differ |
| state 52: `< 2` | caught: tick 372, the jump back's landing, 1,345 lines differ |
| state 106: `< 2` | caught: tick 716, 48 lines differ |
| state 50: `> -2`, at 320 | survives, as expected (-2 either way) |
| state 50: `> -2`, at 640 | caught: tick 283, the falling animation later, 23 lines differ |
| state 100: nowalk removed (`flag = noautoturn` alone) | caught: tick 225, the run a walk (state 20), 2,095 lines differ (first written 1,813, which counted a `diff`'s lines rather than the lines that differ by position) |
| state 100: noautoturn removed | caught: tick 656, the turn on the ChangeState, 4 lines differ |

A first try of the nowalk plant wrote `flag2 = noautoturn` without a `flag`, which IKEMEN GO refuses (exit 1, no trace),
and compared a stale trace; it was rerun as above. **The noautoturn row differs from the expectation by one tick**: the
run stops on tick 656 with P2 behind and the ChangeState into 0 does not turn P1, but the turn comes on tick 658, not
657: on tick 657 `commandUpdate` (char.go 13236, before `actionPrepare` in the tick) still sees the flag, which
`actionPrepare` clears after it.

**4. The runtime: held.** `TestCommonProbe`, the three forms from tick 139 of `traces/p42-tev.trace` with the replay's
keys, ticks 140 to 739: `E` 14,400 and `W` 5,148 values compared in each, 0 differ, no stop. Left out with Skip: 106's
MakeDust and 5900's five controllers. The run needed the trigger `Alive` (state 0's change into the KO state), ported
for it: `!scf(SCF_ko)`, with the KO flag set by actionFinish's KO check, which stops the runtime at life 0.

**5. At 640: the runtime runs.** `TestCommonProbe640`, the same against `traces/p42-640-tev.trace`: `E` 14,400 and `W`
5,208 compared in each form, 0 differ.

**The controller-deletion sweep** of our file against this probe (each controller of a state the run enters removed in
turn, the ours arm run again at 320): 52 controllers in entered states, 41 caught, 11 survive (5900's five among them).
With probe 41's sweep, a controller is checked when either catches it; 8 survive both: state 0's y velocity at time 0
and its change into the KO state, 10's stop under the crouch threshold, 11's return from the crouching turn, 45's
direction reset at time 0, 190's animation, 5900's palette remap and its change to standing. They are marked unchecked
in the port map; 51 is entered by nothing.

**Swaps** (`runtimes/godot/harness/swaps.py`, "s4:"), each caught by this probe's runtime comparison: the walk key
whatever nowalk, the automatic turn whatever noautoturn, AssertSpecial's flags never cleared, const240p at 320
whatever the localcoord (at 640), the thresholds and the air jump velocities read wrong. Not caught: nowalk and
noautoturn swapped, in the generated forms and in the interpreter: state 100 sets the two together, so no run tells them
apart; a fixture row that sets one alone would.

The plants and the sweep are `oracle/probes/stcommon-check.py` (`reference`, then `plants` or `sweep`, for p41, p42
and p42-640), which counts the lines that differ by position against a reference run of the unaltered file and reports
a plant that does not apply, a run that exits non-zero or one that writes no trace as invalid, never caught. Run
through it on the first run's input, every figure above holds. It takes the states it sweeps from the reference
run's `E` lines, with the round start's 5900, 190 and 191 (each left within a tick, before any `E` line shows a
state) and less the character's own states; for probes 41 and 42 that gives the lists the sweeps above were run with.
At the second run's tip the sweep at 640 (`p42-640`), whose first hand list had left out state 100 although P1 is
in it for 24 ticks at 640, judges 52 controllers: 40 caught, 12 survive, the 320 survivors and state 100's stop,
which the 320 sweep catches; the 8 that neither probe catches are unchanged.

## Second run: noautoturn alone, written before the run

The review asked for a row that sets one of state 100's two flags alone: state 100 sets both, so nothing told them
apart, and the swaps that cross them survived. The run commit adds, verbatim, to `vgcommon.cmd`:

    [Command]
    name = "holda"
    command = /a
    time = 1

and to its state -1, after the hop back:

    ; While a is held: noautoturn alone, so that a walk past P2 does not turn until a is let go.
    [State -1, no automatic turn while a is held]
    type = AssertSpecial
    trigger1 = command = "holda"
    flag = noautoturn

and to `p42.input`, with `frames 740` made `frames 860`:

    760-829 p1 Ra  # forward with a held: walking past P2, noautoturn alone (state -1), no turn until after the release

Expected, read in IKEMEN GO's source (the same lines as above):

1. **Ticks 0 to 759 are as in the first run**, line for line (the row's trigger is false until a is held), but the pin,
   which hashes the fixture's files. The first run's facts stay expected: the run back past P2 stops on tick 656 with
   no turn and the turn comes on tick 658; state 10's `< 0` plant survives.
2. **The walk.** P1 stands at world x -58.19 facing right, P2 at 70. From tick 760 P1 walks (state 20), at -58.19 +
   2.4 (k + 1) on tick 760 + k: past P2 on tick 813. With noautoturn set by state -1 on every tick a is held, and
   cleared only in the next tick's `actionPrepare`, after that tick's `commandUpdate`, P1 does not turn while walking.
   On tick 830, the first without the keys, `commandUpdate` still sees the flag set on 829; `actionPrepare` brakes P1
   into state 0 (a change of state in `actionPrepare`, minus 3, which turns no one) and clears the flag; state -1 no
   longer sets it. On tick 831 `commandUpdate` turns P1 (state 0, control, P2 behind): anim 5, facing -1.
3. **Ours against stock**, at 320 and 640: the same lines on every tick, stock equal to the headless build at 320.
4. **The plants**: the row removed, P1 turns while walking, on tick 814 at 320 (the first `commandUpdate` with P2
   behind): caught. Every plant of the first run gives what it gave there.
5. **The runtime**, its three forms against the new ours slices at 320 and 640: 0 differ, to the new last tick, 859.
6. **The swaps that cross nowalk and noautoturn** (generated forms and interpreter): each makes the row set nowalk, so
   P1 turns on tick 814: caught by `TestCommonProbe`.

### Second run: results

Run on 2026-12-13, after the expectation above was committed, with the row, the command and the input line as quoted.

1. **Held.** Ticks 0 to 739 are the first run's lines exactly (it ends there); pins (headless): stock
   `5b89925ea1bb22fc`, ours `c981cd2b944538ea`. The first run's plants give the same first ticks, with more lines
   differing in the longer run; state 10's and state 50's at 320 still survive.
2. **Held, at 320.** P1 walks from tick 760, world x 71.41 on tick 813 (past P2 at 70), and does not turn; tick 830
   brakes it into state 0; tick 831 turns it (anim 5, facing -1). At 640 the walk ends before P2 (see 4).
3. **Held.** Ours equals stock on every line: 7,875 lines at 320, 7,902 at 640 (headless); stock equals headless on
   2,580 `T`, `E`, `P` and `V` lines in each arm at 320.
4. **Held, at 320.** The row removed: P1 turns on tick 814, while walking; 92 lines differ. `stcommon-check.py`
   plants only in the common file, so this one was run by hand: in a scratch checkout of the repository, the `-1` row
   and its comment cut from the end of `vgcommon.cmd`, the ours arm run there in the headless build, its lines compared
   by position with the reference run's. At 640 the row checks nothing: the walk stops short of P2 (P1 at x 55.97 on tick 829, P2
   at 140, in the character's units), so nothing turns on 814 or 831 with or without it. A longer walk is not needed:
   nothing in the flag depends on the localcoord.
5. **Held.** `TestCommonProbe` and `TestCommonProbe640` to tick 859: `E` 17,280 and `W` 6,348 (6,408 at 640) compared
   in each form, 0 differ.
6. **Held.** The swaps that cross nowalk and noautoturn: caught by `TestCommonProbe`, 98 values differ, in the
   generated forms and in the interpreter.
