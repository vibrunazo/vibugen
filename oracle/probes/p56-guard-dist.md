# Probe 56: guard distance ends with the attack

Milestone 1c step 1, from the orchestrator's review of the first stop (2459657). IKEMEN GO clears every character's
`inguarddist` in `actionFinish`, before hit detection sets it again (char.go 12208-12210, issue 2328 of IKEMEN GO).
The runtime did not port the reset, so a player once in an attack's guard distance stayed there. The camera cases run
one pass of detection and cannot see a flag that sticks. This probe can: written before any run.

## The fixture and the runs

`tests/synthetic-fixtures/vggd`: vgturn's constants and blank actions (no collision boxes, so nothing pushes and
nothing touches), and, for P1 only (`teamside = 1`), on game time 200 a ChangeState to state 200: move type A, a
HitDef (`attr = S, NA`, every other parameter at its default) on its time 0, and on its time 20 a ChangeState to 0
with control. P1 stands at -70 facing right, P2 at 70 facing left: P2 is 140 in front of P1, inside the HitDef's
guard distance (`attack.dist = 160`, 0 behind; char.go 359 and 13466).

- **Run a** (`p56a.input`, ticks 0 to 279): P2 holds back (right) on ticks 230 to 259, ten ticks after the attack.
- **Run b** (`p56b.input`, ticks 0 to 259), the control that the attack does put P2 in guard distance: P2 holds back on
  ticks 210 to 215, inside the attack.

```bash
V='VG_CHARS=tests/synthetic-fixtures/vggd'
env "$V" bash oracle/run.sh <release> <run> oracle/probes/p56a.input <out> -p1 vggd/vggd.def -p2 vggd/vggd.def
env "$V" VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run2> oracle/probes/p56a.input <out2> -p1 vggd/vggd.def -p2 vggd/vggd.def
# run b the same with p56b.input
```

## Expected, written before the run

Read in IKEMEN GO's source (char.go 11744-11775 actionPrepare's keys, 11959-11980 the guard flag and the guard start
in actionRun, 12208-12210 the reset, 12411 atktmp, 13460-13485 the guard distance in hitDetectionPlayer) and in probe
53's walks (a key held from frame f walks from tick f, and state 0 comes back on the tick after the last).

**Predicted exactly:**
1. Both runs: P1 is in state 200 (move type A) on ticks 200 to 219 and in state 0 with control from tick 220. Hit
   detection on ticks 200 to 219 puts P2 in guard distance; from tick 220 P1's atktmp is 0 and nothing does. P1
   never hits (no boxes). *Stock lines (E).*
2. **Run a: P2 walks.** On tick 230 the reset has kept P2 out of guard distance since tick 220, so actionPrepare's walk
   (back held, `!inguarddist`) puts P2 in state 20 on tick 230, to 259, and state 0 on 260. It never enters state 120.
   *Stock lines (E: the state number, P2's).* P2's x grows by `walk.back` (2.2) a tick from tick 230 and stops after
   259. *Headless lines (W).*
3. **Run b: P2 guards.** On tick 210 P2 is in guard distance, holds back with control, and the guard flag is set in
   actionRun: state 120 on tick 210 (the guard start, actionRun's, char.go 11975; actionPrepare's walk is refused
   because P2 is in guard distance). *Stock line (E).* The runtime does not port the guard start: its run stops by
   name on tick 210 ("the guard start (state 120)"), and the ticks before it equal stock.
4. Both runs: stock, ours and headless write the same T and E lines; headless and the runtime the same W and V lines.

**Recorded only:** run b after tick 210 (the guard states with blank actions).

**What the run settles:** that guard distance ends on the tick after the attack does (run a), against the control that
the attack makes it (run b). Without the reset the runtime keeps P2 in guard distance: on tick 230 of run a it reaches
the guard start and stops by name instead of walking, which the runtime's test catches.

## Results

Run on 2026-12-16, after the page, the fixture and the inputs were committed (14ffb9f). Pins: stock
`3b7cc6bb1af60961`, headless `6cb337a7c4766940`.

**Every item held on stock.** Both runs: P1 in state 200, move type A, on ticks 200 to 219, state 0 with control from
220. Run a: P2 in state 20 on ticks 230 to 259, state 0 on 260, never 120. Run b: P2 in state 120 on tick 210 (back to
0 on 216, recorded only). Stock and headless write the same T and E lines on all of run a (560 E lines) and on run b
to tick 209. From tick 210 on, run b's headless E lines differ from stock's only in the animation: headless enters 120
with vibugen's common states, which have no state 120 yet, so its animation stays 0 (stock: 120). This is past the
runtime's stop and is recorded only.

**The runtime, before the fix, failed the probe in a way the page did not predict.** Run a passed and run b did not
stop: the runtime never put P2 in guard distance at all. IKEMEN GO sets the HitDef's guard distances from
`attack.dist` in stateDef.Run for `hitdefpersist = 0` (bytecode.go 4902-4909), on every state entry; the runtime's
`reset_hit_def` was empty, so the guard distance stayed 0. The camera cases set it directly and could not see this. Both
are now ported: the reset of `inguarddist` in actionFinish and the HitDef's reset on entry.

**After the fix** (`TestGuardDistProbe`, three forms): run a 0 differ to tick 279; run b 0 differ to tick 209, and the
runtime halts on tick 210 at the guard start by name. Plants, each caught in all three forms:
- no reset in actionFinish: run a halts on tick 230 at the guard start instead of walking;
- no guard distance from `attack.dist` on entry: run b does not halt on tick 210;
- the front guard distance 20 short (140, P2's distance, not under it): run b does not halt.

Stored slices: `traces/p56a-tev.trace` (every line, ticks 0 to 279) and `traces/p56b-tev.trace` (ticks 0 to 210).

**Since the guard is ported** (step 1c.4, 2026-12-23): run b no longer stops. Its headless trace was made again with vibugen's
common states, which now hold the guard's, and is stored whole, ticks 0 to 259: 0 of 780 T, E and P lines differ between stock and headless. The runtime equals it in the
three forms. A runtime without the reset in actionFinish now fails run a by starting the guard on tick 230.
