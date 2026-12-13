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
