# Probe 66: the binds and the target controllers

Milestone 1d's first step: `TargetBind`, `TargetState`, `TargetLifeAdd`, `TargetFacing`, `TargetPowerAdd`, a HitDef's `snap` with
a time, and `GetHitVar(isbound)`. The reading and the expectations were written before any run; the results are at the end.
IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

## What IKEMEN GO does, read

1. **A bind is kept by the one held** (9923-9940, 8381-8393): whose it is, a time, a place in its own units, a facing. A
   `TargetBind` with no time is one of 1; with time 0 it ends the bind (9909). If the two hold each other the later one ends
   the earlier one's (9936-9939).
2. **It is applied at the end of the holder's own turn** (12171-12187), after its clamp to the screen: the one held is
   put at the holder's place of that moment plus the offset along the holder's facing, and given the holder's velocity
   as a number, whatever the units (9942-9978). The holder moves after that, so the one held stays a tick behind. (Wrong: the
   holder has moved by then, 12029. See the results.)
3. **While the time is not 0 the one held does not move by its velocity** (9793-9866), on each axis that is held: a snap
   may hold x alone. Its own `PosAdd` and `PosSet` move it at once, and are also added to the bind's offset until
   the end of the tick (bytecode.go 5785-5853): if the holder runs later in the tick, the one held is placed with it. (Wrong:
   the one held forgets it at the end of its own turn, 9865.)
   `PosSet`'s x is added as it is, a place and not an offset.
4. **The time** (12497-12522) runs down at the end of each tick, the holder's hit pause included. At 0 the bind is still there
   for `isbound` until the holder's next turn ends (9942-9948). A time below 0 lasts.
5. **What ends it**: time 0, a `TargetDrop`, the one held leaving move type H (exitTarget, 12404), the holder hitting it
   again (11044), and the holder being hit while the time is above 0 (12501): then the one held goes to its own state
   5050. With a time below 0 the holder's being hit ends nothing.
6. **`P2Dist` of a MUGEN character that is held** (8978-9012) is measured from where the bind puts it, with what
   its own PosAdd or PosSet added, and not from where it stands. Whose version counts is the state's owner's.
7. **The turns** (13322-13365): by move type at the tick's start, attacking, idle, then hit; the lower id first. So a holder in
   move type H with the higher id runs after the one it holds.
8. **`TargetState`** (8516-8531) sends the target to a state of whoever's state runs it, or from state -2 and -4 to one of its
   own character. The number changes at once; the bind's offset changes units with the target (6610-6611).
9. **`TargetLifeAdd`** (8429-8459): the value over the target's defence, rounded, at least 1 of damage, no more than its
   life; `kill = 0` leaves 1; `absolute` leaves out the defence. It writes `GetHitVar(kill)`. **`TargetFacing`**: the holder's facing, or
   against it below 0; 0 does nothing. **`TargetPowerAdd`** adds as it is.
10. **A hit with `snap = x, y, z, time`** (11277-11297) binds for `time` ticks after the hit's own. An axis on which the getter already
    stands at the snap's place is not held. If the attacker is hit on that same tick, rule 5's 5050 comes
    first, and the get-hit state 5000 of the getter's own hit does not (12571-12590).

`rebindIfPushed` (14146) puts the one held back when its holder was pushed and it was not. With two characters a push marks
both (14002), so it never does anything here: it takes a third body.

## The fixture

`vgbind`: `vgbinda`, an IKEMEN GO character at localcoord 320 with defence 80, and `vgbindb`, a MUGEN 1.0 one at 640 with
defence 125, with the same states, each its own copy. In p66 `vgbinda` is P1, in p66s P2, so each rule is seen with either as
the holder. Both are put back to -60 and 60 before each case. Unless a case says so, P1 throws on its tick T: a HitDef of
S, NT with no pause sends P1 to a state of move type A that moves 1.5 of its own units a tick, and P2 to P1's state 1100, of
move type H and physics N. `n` is the holder's state time; it runs on T + 1 + n. The offset is 30.25, -20.5 of the world.

## The cases, runs p66 and p66s

X(n) is the holder's place when its time n runs: -60 and 1.5, or .75, for each n.

| Case | T | What | Expected |
|---|---|---|---|
| a | 204 | time left out, on n = 2 | held on 2 alone, `isbound` 1 on 2; then its own velocity, the holder's |
| b | 294 | anew on 2 to 9, the offset 30.25 + n; the holder at -8 from 4, turned on 6 | X(n) + 30.25 + n, from 6 minus it; y -28.5 from 4 |
| c | 384 | time -1; turned on 5; TargetState on 8; TargetDrop on 12 | X(n) + 30.25, then minus, to 11; state 1101 from 8; let go on 12 |
| d | 474 | time 4 | held on 2 to 5 |
| e | 564 | time -1, then a TargetBind with time 0 on 6 | held on 2 to 5 |
| f | 654 | an ordinary hit: P2 in its own 5001, in its own units | the same places; its friction works on the velocity it is given |
| g | 744 | time -1 in its own units; TargetState on 5; SelfState on 9; turned on 7; dropped on 14 | the place never jumps as the units change |
| h | 834 | snap 40, -15 for 5 ticks, the attacker 3 ticks in its hit pause | held at -20, -15 from T + 1 to T + 5 |
| i | 924 | snap 40, 0 for 6 against P2 at y = 0, by an attacker that moves; P2 rises | x held from T + 1 to T + 6, y free: 2 up each tick |
| j | 1014 | time -1, and a second HitDef on 5 | the bind ends on the hit; held again on 7 to 10, after the pause |
| k | 1104 | the same, and a TargetBind with ignorehitpause at 20.25, -10.5 | held there through the six ticks of the pause |
| l | 1194 | time 20; P2 attacks from its state on 4 and hits P1 | P2 to its own 5050 on that tick |
| m | 1374 | the same with time -1 | P2 stays in 1105 and held, through P1's 5000 and 5001, until its state ends |
| n | 1464 | P2's own PosAdd 7, -3 on 4 and PosSet 10, -30 on 6 | there for that tick; P2Dist as rule 6 |
| o | 1554 | P2 holds P1 in move type H and runs second; the same PosAdd on 8 and PosSet on 10 | offsets 37.25, -23.5 and 40.25, -50.5; `isbound` a tick later than in n |
| p | 1644 | a trade; on T + 5 each binds the other from state -2 | P2's bind stays: P1 at P2's place and -30.25, -20.5 |
| q | 1734 | a trade, P1's hit with a snap for 8 ticks | P2 to its own 5050 on T, from state 5000; not held |
| r | 1914 | a trade, P2 sent to P1's 1108, whose TargetState runs on 4; P2's own state -2 has one on T + 10 | P1 to its own 1109, then to P2's 1110 |
| s | 2004 | TargetFacing 1, -1, 0; TargetPowerAdd 123, -23; TargetLifeAdd -78, 30, -78 absolute, -5000 without kill, 0, 500; each with an id no target has | `p66-check.py` has the lives |
| t | 2094 | the holder at 140, the offset 40 | P2 clamped to the screen's edge, which follows it |
| u | 2184 | offset 5, 0: no PlayerPush to 5, then a push | the holder pushed back by half the overlap a tick, 10.5 or 11; P2 put back at 5 from it |

`p66-check.py` has every place, on every tick it can be said, `isbound` in state -2 and in the state, `P2Dist` in both, and the velocities of a and f.

## Run k, a KO by TargetLifeAdd in the hold, and the round after it

P2 bound with -1 on n = 2, 1 life on 5 by `kill = 0`, 0 on 8. P2's state never ends: it stays held, at P1's place, to the
round's last tick, P1's win pose included. The win is a throw's, perfect: type 16. In the second round P2 stands at 60, and `isbound` is 0 from its first tick; then
d's throw, as d.

## Run t, the time runs out in the hold

`-time 2`. P2 is held from the fight's tick 93 for 88 ticks; the time runs out on 120. It stays held until its state ends,
and only then the poses come, 180 and 170: type 15. The second round as k's.

## Run e, two rules no run above reads (added after them, written before its run)

Planted errors in the runtime showed it: with the holder's clamp to the screen after the bind instead of before it, and with an offset's
third number written into the second, every run above still passed. Both press c; the same throw on the fight's ticks 30, 120, 210 and 300.

| Case | What | Expected |
|---|---|---|
| v | P2 in a hit pause of 8, n = 0 to 7, with a `PosAdd` 7, -3 with `ignorehitpause` on each tick it is held; bound anew on n = 2 to 12 at 30.25, -20.5 | On 2 the plain offset and its own 7, -3. On 3 to 8 that twice, 44.25, -26.5: what it added is written, not summed (bytecode.go 5836), and stays until its own move clears it (9865), which the pause keeps from running; on 8 the holder still places it before that move. From 9 on once again |
| w | P1's PosSet 200 from the camera on n = 1 to 9; P2 bound on 2 to 9 at -40, -20.5, 4 | P1 stopped at the edge, 145 from the camera of the tick before, and P2 at 40 behind that place: 12171 comes after the clamp. Placed before it, P2 would be stopped at the edge itself. The third number is z, which changes nothing here |
| x | P2, bound with -1 on 2, hits P1 on n = 4 with a pause of 8 of its own, n = 5 to 12, and has the `PosAdd` of v on each of its ticks | On 5 the plain offset and its own step, 7 to its left and 3 up: 23.25, -23.5. On 6 to 12 P1 places it with 7, -3 along P1's facing, and it takes its own step again: 30.25, -26.5. On 13 it is placed so once more and takes none: 37.25, -23.5. From 14 on the plain offset |
| y | With no push: P2 bound on n = 2 to 4 at 30.25, -20.5; on 5 to 7 with no `pos`; on 8 to 10 with `pos = 20` | At 30.25, -20.5; then at P1's own place; then 20 from it, at its height: the Run starts from 0, 0, 0 each time (bytecode.go 9736), and a number left out stays 0 |

**Least sure**: on which tick the pause ends for P2.

**v was wrong** (its first run, before x was written). P2 stood at 23.25, -23.5 on every tick from 2 to 12. Two mistakes:
a `PosAdd` goes along the character's own facing, and P2 faces left; and a hit that shakes a character does not put it in `hitPause()`,
which is `hitPauseTime` alone, the pause of its own hit (9281). So its own move runs and clears what it added. x was added for the
rule itself, which v does not reach. w was as written on every tick.

**Run**, with x: 179 checks, 0 differences; stock, headless and headless with IKEMEN GO's own states agree on all 1,260 T, E and P lines.

y was added after that, for the deletion sweep: the line that sets the offset back to 0 could go, and no run saw it.
**Run**, with y: 215 checks, 0 differences, and the three agree on all 1,530 lines. The checker's first count, 9, was its own slip:
it took y's tick from P2's count of the fight's ticks, which stands still in the pause of x.

**Least sure, in the runs before it**: how the push of u and the clamp of t fall within the tick; that P2 is up again in time in l and q; run t's order
at the round's end.

The commands: `VG_CHARS=tests/synthetic-fixtures/vgbind`, `VG_STCOMMON=common/vibugen-common.cns`, p66t with `-time 2`.
Each run on stock and on the headless build; p66 and p66s also with IKEMEN GO's own common states.

## Results (2026-12-24)

**Run.** Each of the four on the headless build and on stock with vibugen's common states, and on the headless build with
IKEMEN GO's own.

- Stock against headless: 0 of 22,266 T, E and P lines differ. Headless against headless with IKEMEN GO's own states: 40 E lines
  differ in each of p66 and p66s, in the last field alone, `NumExplod`: the ground effect of a landing, as in probe 62.
- As written: every state, owner, life, power, facing and `isbound`; the bind's length for each time; the hit pause; 5050 in l and q
  with the states before it; the later bind of two; the units; `P2Dist` of n; the win types; the second rounds.

**What the page had wrong**, each then read in the source. The first run differed in 479 and 514 of its checks for the first of
them:

1. The holder moves before it places the one it holds: `posUpdate` is called inside `actionRun` (12029), before
   the block of rule 2. So the one held is at the holder's place of the same tick, not of the tick before. X(n) in the
   table is the place after the holder's move.
2. What the one held adds with its own `PosAdd` and `PosSet` never reaches the place. It is read by `P2Dist` for the rest of
   its own turn, whose end clears it (9865), and the holder places it before (n) or after (o). So in o every place has the plain
   offset, and `P2Dist` in state -2 is the same for both characters. It would reach the place from a `PosAdd` with
   `ignorehitpause` in the held one's own hit pause, in which 9865 does not run (run: case x of run e), or from IKEMEN GO's `redirectid`.
3. The screen's edge is 15 from its border (the stage's `screenleft`, probe 62's run c), and in t the first clamp brings P2 to 9.5
   from the holder: they push each other, twice in that tick, 8.75 and 4.375, and the holder stands at 126.875 from then on.

Two slips of the fixture, corrected after that first run: the get-up animation had no end, so that P2 was still on the ground in m;
and `var(1)`, which chooses the run, goes back to 0 in the second round. Run k has 1,700 frames, for the round waits 900
ticks for P2, which never leaves its state. `p66-check.py` holds the corrected places. They were written from the rules, and
only the camera's place is read from the trace.

The first runs also kept `GetHitVar(kill)`, in `var(25)`: 0 after a `TargetLifeAdd` with `kill = 0` and 1 after one without, as
written. The trigger is IKEMEN GO's own, outside vibugen's scope, so the fixture no longer reads it. All twelve runs were
made again without it: nothing else in a T, E or P line changed, and the counts above are the same.

In case i P2 is held on x alone. `P2Dist y` is then no number for a MUGEN character's state (9005-9007 add the bind's
y, which is NaN), and IKEMEN GO reads it as undefined: 0 in the variable.

The traces `traces/p66-tev.trace`, `p66s-tev.trace`, `p66k-tev.trace` `p66t-tev.trace` and `p66e-tev.trace` are the headless runs' with vibugen's states,
whole.
