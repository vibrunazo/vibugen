# Probe 54: the automatic turn's distance, truncated before MUGEN 1.0

Milestone 1c step 0. Probe 53 showed that a character older than MUGEN 1.0 turns only once P2 is a whole pixel
behind it: `shouldFaceP2` reads `rdDistX` (char.go 6534-6559), which truncates the distance to a whole number for
such a character (char.go 9093-9098). That rule rested on one value of probe 53's run a (P2's turn on tick 392, not
391). This probe gives it two more and a control. Written before any run.

## The fixture and the runs

`tests/synthetic-fixtures/vgturn`: vgover's constants and blank actions with no collision boxes (two copies never
push), and a state -2 that, for P1 only (`teamside = 1`):
- on game time 200, `PosAdd x = p2dist x + 0.5`: P1, facing right at -70 with P2 at 70 facing left, moves to 70.5;
- on game time 220, `PosAdd x = facing`: P1 moves one pixel right whichever way it faces, to 71.5.

Two `.def`s share the files: `vgturn.def` (`mugenversion = 1.0`) and `vgturn09.def` (`mugenversion = 04,14,2001`,
WinMUGEN's date, as Bola's). Run a is vgturn against vgturn, run b vgturn09 against vgturn09, each with no key
(`p54a.input`, `p54b.input`), from tick 0 to 259.

```bash
V='VG_CHARS=tests/synthetic-fixtures/vgturn'
env "$V" bash oracle/run.sh <release> <run> oracle/probes/p54a.input <out> -p1 vgturn/vgturn.def -p2 vgturn/vgturn.def
env "$V" VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run2> oracle/probes/p54a.input <out2> -p1 vgturn/vgturn.def -p2 vgturn/vgturn.def
# run b the same with vgturn09.def and p54b.input
```

## Expected, written before the run

Read in IKEMEN GO's source and in probe 51's and 52's runs of vgover (the same constants and round flow: control on
tick 140). A controller on game time g runs on tick g. The turn (`autoTurn` from `commandUpdate`, char.go
13258-13266) is at the start of a tick, for a root in state 0 with control, from the positions the tick before
left. Neither player holds a key, so both stand in state 0 from control on.

**Predicted exactly:**
1. Both runs: P1's world x (W line) is -70 to tick 199, 70.5 from tick 200, 71.5 from tick 220; P2's is 70 on every
   tick. No push (no boxes), so neither moves otherwise.
2. **Run a (MUGEN 1.0): both players turn on tick 201**: P1 0.5 behind P2's back and P2 0.5 behind P1's, the
   distance -0.5 kept. From tick 201 P1 faces left and P2 right (E line facing -1 and 1); each changes to anim 5
   (vgturn has an action 5) on that tick. No other turn: on tick 221 P1 is 1.5 in front of P2 as it now faces.
3. **Run b (older than 1.0): no turn on tick 201** (-0.5 truncated to 0, which is not behind); **both turn on tick
   221**, P1 1.5 behind (-1.5 truncated to -1). Until 220 P1 faces right and P2 left.
4. Both runs: stock, ours and headless write the same T, E, P and V lines.

**Recorded only:** the camera, the animations' timing after the turn.

**What the run settles:** two values of the truncation (0.5 does not turn, 1.5 does) on a character older than
1.0, and the control that a 1.0 character turns at 0.5.

## Results

Run on 2026-12-16, after the page, the fixture and the inputs were committed. Stock, ours and headless wrote the
same T, E, P and V lines on both runs (780 each); pins stock `9267ae47706d2f8b`, ours `35031fbdfc922557`, headless
`f07b176418596070`.

**Every item held.** P1 at -70 to tick 199, 70.5 from 200, 71.5 from 220; P2 at 70 throughout. Run a: both players
turn on tick 201 (anim 5, back to 0 on 204), and never again. Run b: no turn on 201; both turn on tick 221 (anim 5,
0 on 224).

**The runtime.** The slices are stored (`traces/p54a-tev.trace`, `p54b-tev.trace`: every line of round 1, ticks 0
to 259). `TestTurnProbe` runs both in the three forms from tick 0: E 6,240, K 2,600, O 3,120, R 260, W 1,040
compared in each, 0 differ. Planted: the turn reading the distance untruncated (`should_face_p2` without
`rd_dist_x`) fails run b by 52 values in each form and leaves run a, the control, at 0.
