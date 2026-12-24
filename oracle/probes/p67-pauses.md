# Probe 67: Pause, SuperPause and HitAdd

Milestone 1d's step 2a. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's
lines are char.go's at v1.0.0 unless another file is named.

## What IKEMEN GO does, read

1. **Two timers for the whole match** (system.go 2837-2853), `supertime` and `pausetime`. At the start of a tick the super
   pause's counts down, and the pause's only when no super pause runs; then what was asked for on the tick before starts. So a call on
   tick T holds from T + 1 to T + time, and a pause waits for a super pause that covers it.
2. **Who is held** (11717-11735): a player whose move time is 0, by its super pause's move time while a super pause runs, else by the
   other. A held player runs none of its states but -4 and +1, does not move, and counts nothing down but its unhittable time (11912).
   The move time counts down on its own turns, but not in its hit pause (11826-11833).
3. **A call** (9155-9199) is buffered as `^time`. It is taken when it is longer than what another player buffered on the same
   tick; when the player that asked last asks again, whatever the length; and when it comes from another's state. So
   one that runs is replaced by any later call, a shorter one too; time 0 ends it; a negative time starts nothing,
   but wipes out what the same player asked for earlier on the tick.
4. **What a call does even when it is not taken**: its own move time (0 when longer than the pause; one less when that kind of
   pause already runs), and for a super pause unhittable for time + 1 ticks, and `p2defmul`. It also writes
   `endcmdbuftime` before the test (bytecode.go 10432, 10487), so one that is not taken still changes the other's.
5. **A caller in move type H loses its move time** on the same tick when no pause runs (12374). A hit in a pause gives the one
   that is hit its shake as a move time, if that is more (11317-11321).
6. **Damage is taken in the one hit's own turn** (12055), so in a pause without a shake it waits and adds up, a KO too.
7. **`p2defmul`** (9203-9211, 12415-12424): 1.5 when not written or not above 0; multiplied into every opponent's buffer, and from there into its
   defence at the end of the tick, only if it is in move type H by then. The hit of that very tick comes after. It lasts until it
   has a turn out of move type H (12113).
8. **PauseTime** (6037-6046) is the timer that holds the player: 0 while it moves. When both run it is the larger, each counted only
   if its own move time was 0.
9. **Commands in a pause** (13256-13312, input.go 2435): inputs are read; a command found while a player is held lasts to the first tick
   after the pause only if it is found in the last `endcmdbuftime` ticks of it. One longer than the pause counts as 0. The automatic turn
   waits.
10. **The guard flag is worked out in a pause** (11960), from the buttons and the flags a held player asserted on its last turn (11740-11835
    is not run for it): so it guards while it is held, without a guard state, and its NoStandGuard or Unguardable lasts.
11. **The corner does not push while a super pause runs** (9724), and does in a pause.
12. **The global AssertSpecial flags are cleared on every tick of a pause** but NoKOSlow and TimerFreeze (system.go 2858-2863), and one that is
    held asserts none: so RoundNotOver from a held player does not hold the round.
13. **SuperPause** (bytecode.go 10463-10553): 30 ticks when no time is written; `anim` 100 of the common effects, at `pos` from the
    caller, over the players, not held by the pause, with an id that NumExplod does not count; `poweradd` and the sound at once. A number with no S is a common one.
14. **HitAdd** (7521-7553): added to HitCount and UniqHitCount, with a target or with none; 0 does nothing.

## The fixture

`vgpause`: `vgpausea`, an IKEMEN GO character at localcoord 320 with defence 80, and `vgpauseb`, a MUGEN 1.0 one at 640 with
defence 125, with the same states, each its own copy. In p67 `vgpausea` is P1, in p67s P2, so each rule is seen with either as
the caller. Both are put back to -60 and 60, in state 0 and with their life, before each case. P1 walks forward 1.5 and P2
backward 1, in their own units, so that every tick on which one is held shows; `var(50)` counts the ticks on which each has its
turn. All pauses are called on T + 3 unless the case says so, with `anim = -1` and `p2defmul = 1`.

## The cases, runs p67 and p67s

"P1 4-23" means that P1 is held from T + 4 to T + 23. `p67-check.py` holds each tick of each case: who has its turn, PauseTime, and
where they stand.

| Case | T | What | Expected |
|---|---|---|---|
| a | 204 | SuperPause 20, move time 5 | P1 9-23, P2 4-23; P1's PauseTime 0 on 4-8, then 15 |
| b | 264 | Pause 20, move time 20 | P2 4-23, P1 never |
| c | 324 | Pause with no time and move time 3, on T + 1; Pause 12, move time 13 | nothing; both 4-15 |
| d | 374 | SuperPause 30, 10; from the caller again 8, 3 on T + 8 | the new one replaces it: P2 4-16; P1 moves on 4-10, held 11-16 |
| e | 424 | Pause 10, 8; 20, 4 on T + 6; 0 on T + 9 | P2 4-9, P1 never |
| f | 474 | Pause 20, 10; -5, 2 on T + 6 | the timer goes on, the move time is gone: P1 7-23, P2 4-23 |
| g | 524 | SuperPause 20, then 6, 2, on one tick | the later: P1 6-9, P2 4-9 |
| h | 564 | SuperPause 20, 5, then -1, on one tick | nobody is held |
| i, j | 604, 654 | P1 10, 4 and P2 16, 2 on one tick; and the other way round; P1 runs first | 16 either way, each with its own move time: 8-19 and 6-19 |
| k, l | 704, 754 | the same, P2 runs first | the same |
| m | 804 | P1 10, 4; then P2 20 and -1 on the same tick; P2 8 on T + 10 | no pause on T + 4; P2 11-18; P1, whose 4 was never used, 15-18 |
| n | 854 | P1 20; then P2, thrown, 6, 4 from P1's state 1120, both on T + 4 | 6, for both: 5-10. P2 is in move type H, so its 4 is gone |
| o | 904 | the same with P2 in a state of its own | 20 for both |
| p | 954 | P2 in move type H, Pause 10, 5 | both 4-13 |
| q | 1004 | P1 Pause 12 and SuperPause 8, 3 on one tick | the super pause first, then the whole pause: P1 7-23, P2 4-23. PauseTime 12 on 4-12, for P1 while it moves too |
| r | 1064 | Pause 12, 3 and SuperPause 8 | P1 4-11 and 15-23, P2 4-23. P1's PauseTime 8 to 1, then 0, then 9 |
| s | 1124 | Pause 40, 25; a hit on T + 8, pausetime 4, 10 | P2 4-8, moves for its shake, 19-43, still in 5000; P1's four ticks of hit pause are added to its move time: 33-43 |
| t | 1234 | the same with pausetime 0, 0, and a second hit on T + 14 | P2 4-43; both damages on T + 44; its PrevStateNo is 5000 there |
| u | 1344 | Pause 40, 30; a hit on T + 8 into P1's 1121, whose SuperPause 12, 6 runs on T + 12 | P1 13-24 and 46-55; P2 4-8, 19-24 (its super move time) and 29-55 (what was left of its shake) |
| v | 1464 | hits of 60 on T, T + 12 and T + 23; SuperPause with no p2defmul on T + 5; with 2 and with 1.25 on T + 16 | 60, 60 / 1.5, 60 / 3.75, over the defence |
| w | 1574 | the first hit and the SuperPause on one tick; again on T + 8; p2defmul 0 on T + 12, a hit on T + 17; one on T + 93, after it stood up | 60, 60, 60 / 1.5, 60 |
| x | 1704 | P1 walks into the attack of P2, who is held, with SuperPause 20, 20 | hit on T + 24, when it is no longer unhittable |
| y | 1784 | the same with `unhittable = 0`; the attack has a snap of 60 for 8 ticks | hit on T + 6 (p67s: T + 5, for its attacker walks twice as fast in the world). The bind's time and P2's hit pause wait for the end of the pause: P1 held to T + 31 |
| z | 1874 | as x, and SuperPause 0 on T + 8 | the pause ends and P1 is hit on T + 8 |
| A | 1954 | Pause 30, 20; P1 attacks on T + 6; P2 holds back | P2 guards, in state 150 on T + 6, and moves for 6 ticks |
| B | 2034 | the same, P2 with NoStandGuard to its last turn | hit |
| C | 2114 | P2 attacks and asserts Unguardable; P1's Pause 20, 20; P1 holds back, and cannot be hit before T + 8 | hit on T + 8 |
| D | 2194 | the same without it | guards |
| G | 2274 | SuperPause 20, endcmdbuftime 5; P2 presses a on T + 10 and T + 20 | its command is there on T + 24 alone |
| H | 2324 | with none; a on T + 20 | never |
| I | 2374 | P1 20 with 5, P2 10 with 15; a on T + 10 | 20 ticks, and P2's 15: there on T + 24 |
| J | 2424 | Pause 20 with 25; a on T + 20 | never |
| K | 2474 | Pause 20 with 5; a on T + 20 | there on T + 24 |
| L | 2524 | SuperPause 20, 10; P1 goes to the other side on T + 6 | P2 turns on T + 24 |
| M | 2584 | P1 hits on T, pausetime 8, 12; Pause 6 in its hit pause, on T + 4 | both 5-10, and the hit pause and the shake go on after |
| N | 2664 | the same with 12, 3 | P1's hit pause runs on, its 3 ticks come after it: 12-16. P2 5-16 |
| O | 2754 | P1 holds P2 at 5; the two push each other from T + 7; Pause 12 on T + 9 | each of P1's turns puts P2 at 5 and the push parts them by the overlap, 21 in p67 and 22 in p67s, half each; still and apart in the pause |
| P | 2814 | P2's Pause 1 from state -2 on every turn to T + 20 | both held on every second tick |
| Q | 2864 | P1's SuperPause 1, 1 on every turn to T + 14 | P1 is held on every third tick, P2 on two of three |
| R | 2914 | a hit; HitAdd 3, -1, 0, on T + 3, 5, 7; 4 on T + 70 with no target | HitCount and UniqHitCount 1, 4, 3, 3, 7, each a tick later |
| S | 3014 | SuperPause with a place, a sound and 250 power and nothing else; on its next turn, T + 34, one with `anim = S5`, the sound 20, 0 and -50 | action 100 for its 30 ticks from T + 3, action 5 for 5; both held 30 ticks |
| T | 3094 | P2 cannot be hit for 10 ticks from T + 2; P1's Pause 30, 28 and an attack on T + 20 | P2's time waits: hit on T + 42 |
| E | 3184 | in the corner of the stage: a hit on T + 62 with `ground.cornerpush.veloff = -6`, SuperPause 10, 10 on T + 64 | the push stops on T + 65-74 and goes on after |
| F | 3314 | the same with Pause | it does not stop |

## Run p67t: the round's end, and the next round

Both press b. P1 hits P2; a SuperPause with `p2defmul = 4`; a last hit, KO on T + 13. From then on P1 asserts RoundNotOver on every
turn, for 400 turns, and then calls a SuperPause of 600. Expected:

- the round is held as long as P1 has its turns, and ends within 200 ticks of the pause's start (rule 12);
- in the second round nobody is held, though the 600 ticks were not over;
- P2's defence is its own again: the first hit takes 60 over the defence;
- a last hit in a Pause of 20, 20, on T + 8: P2 has its life until T + 25, the round state is 2 until then, and the KO is on T + 26.

## Run p67u: whose picture a held character has

Added after the other runs, when the port's planted errors showed that no case reads this; written before its own run. Both press a.

Read: a character's boxes in a push or a hit are those of the picture it committed on its last turn (`updateCurFrame`, 12051-12055 and 12481-12488,
getClsn 10211-10291), not of the one its animation has gone on to. `Char.tick` commits the picture and then goes on; a held character
commits nothing (`actionRun`'s commit is under `!pauseBool`) and does not go on either. So in a pause that begins as its animation passes to the
next picture, it keeps the boxes of the one before to the pause's end.

P2 stands 10 from P1, near enough for a push of 21, but the first picture of its action, 10 ticks long, has its Clsn2 out of reach; the second
has it where it always is. P1 calls a Pause of 12, with no move time.

| Case | T | The call | Expected |
|---|---|---|---|
| U | 204 | T + 9, the first picture's last tick | both held 10-21; 10 apart to T + 21, 31 from T + 22 |
| V | 264 | T + 10 | pushed on T + 10, before the pause: 31 apart from there; both held 11-22 |

With the boxes of the picture the animation is at, U would push on T + 10.

## Run p67v: what a held character's last turn leaves it, and the two states that run

Added after the review of the port, which planted two errors that no case saw; written before its own run. Both press c.

Read: the flags of a turn (`specialFlag`, char.go 11787, and Width's two among them) are cleared in `actionPrepare` under `!pauseBool`, so a held
character keeps those of its last turn, and the widths with them: `actionRun` puts back only a width whose flag is not set (12001-12006), held or not. State -4 and
state +1 run outside `!pauseBool` (11927-11930, 11986-11989), on every tick.

**W**, T = 204. P2 stands at 5 and makes itself wider by 20 each way on each of its turns, the edge's width with it (`value`). P1 stands at -100 and calls a Pause of 12 on T + 9, with a
move time of 12; on T + 14 it is at -5, 10 from P2.

- P2 is held 10-21 and P1 never.
- The push parts them on T + 14 by what the two bodies overlap. The held one's, 5 - 35 to 5 + 34, holds the whole of P1's, -20 to 11, so 31: 41 apart, at -20.5 and 20.5, and there they stay,
  for the boxes no longer meet. With the width put back the overlap is 21, and they end 31 apart.
- P2's distance to its back edge less the width it has there, which P1 reads on each turn: 160, less the stage's margin of 15, less 5 and 20 = 120 from T + 2 to T + 14, held or not; then
  145 - 20.5 - 20 = 104.5, read as 104. With the width put back it would be 140 from T + 11.

**N**, T = 264. P1 calls a Pause of 12 with no move time: both held 11-22.

- In W and in N a count in state -4 and one in state +1 go up by one on every tick, on the held ones too.

A held one's PosFreeze is left out: nothing reads that flag while acttmp is not above 0 (12274, 12437; `posUpdate` is not run), and its next turn clears it.
The push's priority and its team are IKEMEN GO's own parameters of PlayerPush, which the scope refuses.

## What no case shows

`pausebg` and `darken` are drawing, and so is the place of the spark: the trace has its number and its ticks, not where it stands. `brightness` is IKEMEN GO's own.
HitAdd's other write, the hits a target has received, is read by IKEMEN GO's own ReceivedHits and by the combo counter on the screen.
The round's timer stands still in a pause (system.go 3318): the match around the characters (plan D12).

## Results (2026-12-24)

**Run.** Each of the three on the headless build and on stock with vibugen's common states, and on the headless build with
IKEMEN GO's own. `VG_CHARS=tests/synthetic-fixtures/vgpause`, `VG_STCOMMON=common/vibugen-common.cns`.

- Stock against headless: 0 of 24,342 T, E and P lines differ. Headless against headless with IKEMEN GO's own states: 0 in p67 and
  p67s; in p67t 44 E lines, in the last two fields alone, the number of explods and the variables that hold it: the ground effect
  of the KO's fall, as in probe 62.
- `p67-check.py`: 17,017 checks in each of p67 and p67s and 597 in p67t, 0 differences.
- **Every rule above is as read.** The round of p67t was held for 400 ticks, went on from the first tick of the pause, and was over 31 ticks
  after the call; nothing of the pause's 570 other ticks was left in the next one.

**What the page had wrong**, all in what surrounds the pauses:

1. O: the push moves the two by the overlap once, half each. In p67 the box of the one held lies inside its holder's at one end, so that the overlap
   (21) is less than the way out (22). The one unit left is not pushed out on the next tick: the push also asks that the two's Clsn2
   touch (14000), and they no longer do.
2. y: in p67s P2, on its way, touches P1 a tick sooner than written.

**Slips of the fixture and of the checker**, corrected after the first runs; no expected value was changed for them:

- `PosSet` counts from the camera, which L leaves at 10: the places are now set less `camerapos x`, and P1's in E and F at 72 from it.
- `SelfState` ends state -2, so the life of the next case was not put back: it is the last of the three now.
- In A and B P2 pressed back a tick before T and had walked a step on T - 1. S's state does not walk; the checker had it walk.
- Run t: the first hit pushed P2 out of the last one's reach. P1's state had no end, and a round's win poses wait for a winner with control
  (system.go 3401), up to 900 ticks: the round was held by that and not by RoundNotOver. It ends now, and P1 asserts the flag for
  400 turns, not 300, so that the round has reached the point the flag holds. And in the second round the variables are 0 again,
  so that run p67's cases began there.

**Run p67u**, the same day, after the page's section was committed: 406 checks, 0 differences, on the headless build with vibugen's common states and with IKEMEN GO's
own; stock against headless 0 of 990 lines. Two slips, neither in an expected value: the second player's state had the number of
another (556, now 560), and the checker divided the places by the character's units twice. The other three runs were made again with the changed fixture: only
the line that names its files' hash differs.

**Case S's sound is 1, 1 since 2026-12-24** (it was 1, 0): the deletion sweep showed that no run reads the number of a SuperPause's sound, for each was 0.
Expected, before the run: the character's own sound 1, 1 on T + 3 (superPause.Run reads the number as the third value, bytecode.go 10522-10529),
and every other line of the traces as it was. Run: so in p67 and p67s, on the headless build and on stock (p67, 10,392 lines, 0 differ); the four
traces differ from the ones before in that line and the files' hash alone.

**Run p67v**, 2026-12-24, after its section was committed: 599 checks, 0 differences, on the headless build with vibugen's common states and with IKEMEN GO's
own; stock against headless 0 of 990 lines. At first 93 differed, from two slips of the page in W's numbers, corrected above; the rule was as read. It had the push part
them by 41, more than P1 is wide (51 apart, at -25.5 and 25.5), and it left the stage's margin of 15 out of the distance to the edge (135 and 114). N and the two states' counts were as written.

The traces `traces/p67-tev.trace`, `p67s-tev.trace`, `p67t-tev.trace`, `p67u-tev.trace` and `p67v-tev.trace` are the headless runs' with vibugen's states, whole.
