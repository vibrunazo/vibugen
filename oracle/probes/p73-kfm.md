# Probe 73: `kfm` against `kfm`

Milestone 1d's step 4, and its gate: two copies of `kfm` fight through their normals, throws, specials, supers, falls, recoveries, a KO and the next round, and by keys
nobody chose, and the compiled character equals IKEMEN GO tick for tick in its three forms. `kfm720` takes either side too: the same character at another localcoord.

**Nothing of `kfm` is kept.** It is Elecbyte's, so no trace, dump or line of it is in the repository, only these pages, the keys and the script that writes them. The matches run when
asked, on a machine that has the character; this page says when that was last done, and with what result.

## The runs

`p73-gen.py` writes each run's keys and, from the same table, the states each case should go through; `p73-check.py` looks for them in IKEMEN GO's trace. Each run is made three
times: `kk`, `kfm` against itself; `k7`, `kfm` as P1 and `kfm720` as P2; `7k`, the other way round. All with vibugen's common states, seed 12345, from the round's start.

```bash
bash oracle/probes/p73-run.sh <release> spikes/s2/headless/headless.exe <the folder that holds kfm and kfm720> <work folder>
cd compiler && VG_KFM=<that folder> VG_KFM_RUNS=<work folder> go test -vet=off -run TestKfmMatches -v ./backend-godot
```

Then four **generated fights** a pair, `p73s1` to `p73s4`: `fight-gen.py` with seeds 1 to 4, 4,000 frames, keys from frame 200. Each player does one thing after another, by weight: walks to the other 26,
walks back 10, jumps 11, crouches and presses 11, presses 14, gives one of its own commands 20, presses what it likes 4, stands 4.

**What is left out**: state 5900's `RemapPal`, which waits for the palettes (it sets the colours P2 is drawn in; nothing reads it here). Every other controller of both characters is compiled.

## Expected, written before any run

1. **0 values differ** in any run, pair or form, and no run stops by name.
2. **The states of each case**, below: in that order in the state at each tick's end, others may come between; "not" are those that must not come. From the character's own moves and vibugen's common
   states, by reading. A case that does not go as written is an error in its keys or its distance, not a difference: it is put right, and the first run's misses are told in the results.
3. **What is reached**, as the test counts it, out of 356 own controllers of 35 kinds with 32 triggers in each character. Not reached, by reading: state 5080 and 5081 (a hit on one that lies: none of `kfm`'s
   HitDefs has the hitflag for it), 190 if the intro is skipped, and what only a missing partner or a second opponent could cause.

**Least sure of**: the falls that end in 5200 or 5210 (the tick a press is taken on); 600 to 640 on one that stands (the height); two contacts on one tick, whose frames are counted from the animations; the frames of
the second round; and which generated fights reach a KO.

## Result, last run on 2026-12-26, in the full run of the commit that gave `docs/coverage.md` its column for `kfm`

**0 values differ.** 21 runs, each as `kk`, `k7` and `7k`, in the plain form, the fallback and the interpreter: 189 comparisons, 148,721 ticks in each form, 44.4 million values. No run stops by name but **m**, whose last
tick is the match's end, where the runtime stops as expected. On IKEMEN GO all 1,014 expectations of the scripted runs are met.

**Reached**, by all runs together, in each of the two characters:

| | `kfm` | `kfm720` |
|---|---|---|
| own states | 56 of 57 | 56 of 57 |
| own controllers | 343 of 356 | 342 of 355 |
| their kinds | 35 of 35 | 34 of 34 |
| their triggers | 32 of 32 | 32 of 32 |
| vibugen's common states, counted apart | 44 of 48 | 44 of 48 |
| their controllers | 206 of 250 | 202 of 250 |

Since 2026-12-26 a trigger counts only where the interpreter evaluated it, not where a controller that was reached names it; `Null`, which does nothing, counts as run when its
triggers hold; and a common state's controller counts for the character that ran it.

Run by run, `kfm` against itself, both players together. In the scripted runs `k7` and `7k` reach the same as each other, and P1's part is that of `kk` or a little less.

| Run | Own states of 57 | Own controllers of 356 | Kinds of 35 | Triggers of 32 | Common states of 48 |
|---|---|---|---|---|---|
| a | 1 | 12 | 6 | 8 | 12 |
| b | 9 | 47 | 11 | 9 | 21 |
| c | 5 | 23 | 8 | 9 | 19 |
| d | 8 | 50 | 11 | 11 | 17 |
| e | 12 | 74 | 17 | 13 | 15 |
| f | 23 | 167 | 19 | 15 | 19 |
| g | 6 | 41 | 14 | 12 | 22 |
| h | 4 | 31 | 14 | 10 | 13 |
| i | 8 | 58 | 18 | 18 | 17 |
| j | 6 | 35 | 10 | 13 | 16 |
| k | 3 | 12 | 7 | 8 | 1 |
| l | 2 | 10 | 7 | 8 | 1 |
| m | 3 | 16 | 9 | 9 | 10 |
| n | 13 | 102 | 23 | 21 | 13 |
| t | 5 | 40 | 17 | 18 | 8 |
| u | 20 | 97 | 19 | 13 | 18 |
| v | 7 | 36 | 10 | 13 | 21 |
| s1 | 27 | 162 | 22 | 16 | 37 |
| s2 | 33 | 210 | 33 | 31 | 29 |
| s3 | 31 | 163 | 27 | 23 | 31 |
| s4 | 20 | 118 | 19 | 14 | 30 |

**Not reached, and why** (the reasons are read, in `kfm`'s files and vibugen's common states):

- **Entered, but no tick ends in them**, for each goes on at time 0: 180 (to 181), and of the common states 175 (to 170, for one with no pose for a draw), 190 (to 191) and 5900 (to 190). What they do shows in what follows.
- **5081**: no HitDef of theirs hits one that lies.
- **Cannot run**: 1028's three ChangeAnims ask for animations the character does not have; 1300's second HitOverride compares the time with the result of a comparison and is never true.
- **Nobody did it**: the thrown one let go before the throw ends (820), or recovering close to the ground (821); 1026 landing with no wall reached, and 1027 facing the wall it hits; a low counter that meets nothing (1320, two), a
  low counter and one in the air left into the guard (1330, 1350), and a low one on landing from one in the air (1351). Their kinds and triggers all run elsewhere.

**What the first comparison found**, both in the harness and neither in the runtime: its list of the release's common animations was short of eight, so explods of `kfm`'s that name one of them were missing (30 and 60 values in three
of the runs); and it did not expect the stop at a match's end. The list holds all of them now, for every probe.

**Errors planted in the runtime**, 20, one at a time, the plain form; each that these matches catch, and each they miss, was then run against checks of the full run.

| | Errors | These matches catch | Checks of the full run catch |
|---|---|---|---|
| in the code every character uses | 15 | 5 | 14 |
| in what only `kfm` uses of the characters here | 5 | 3 | 4 before this step, 5 with probe 75 |

- **Caught here**: who targets a player, kept after its hit; an input buffer not held in a hit pause; juggle points taken twice; a press that does not shorten lying down; lying down that never ends; BackEdgeBodyDist without the width; a Statedef's
  `hitdefpersist = 1` not read; every `hitdefpersist` read as 1. Of these only `hitdefpersist = 1` not read was caught by nothing else, and by reading, not by a run: no fixture had one. Probe 75 was made for it.
- **Also planted, 2026-12-26**: the press while lying that draws nothing and takes 1, and the one that draws twice: **j** catches both, in all three pairs and all three forms (5,350 and 3,772 values).
- **Caught by nothing**: the juggle points spent when the one hit was falling on the tick before but is not after the hit. By reading only a HitDef with `forcenofall` can show it.

## What the first run on IKEMEN GO put right

The tables below are the corrected ones; those of the first run are in the commit before this page's second one. Every miss came in all three pairs alike, and every one was an error of the keys or of the
reading, not of IKEMEN GO or the runtime (which had not run yet):

- **b**: 400 and 440 missed: the crouch was let go before the case's window ended. **c**: 610 and 640 on one that stands, and guarded: the window was too short.
- **e**: 1020 leaves the two at each other's side, so every later command was the wrong way round: it comes last now, and the corner is the left one. The eight later specials went to a run of their own, **n**:
  P2 was beaten before the last.
- **f**: 1050 then 1055: the press came before 1051 had begun. **g**: P2's 3000 out of its 200 gave 1000, whose motion it holds: it is out of 400 now.
- **h, k**: a winner's 180 goes to 181 on its first tick, so no tick ends in it. The life options act on the first round only, so the second round's KO needed more hits than were given: the KO of a whole match is
  a run of its own, **m**. **l**: a draw by time puts both in 170, not in 175.
- **i**: 1010 throws too low for 5210; 1110 is used. The throw's 800 is left on the tick it is entered.

Added after it: **t** (the throw), **u** (the counters) and **v** (what the coverage of the runs before showed as not reached). Their states were written down before their run, but committed only after it. Nine
of **u**'s 49 expectations were wrong and were set to what IKEMEN GO did: a counter pressed too late, and keys that give another command as well.

The generated fights got their options after the first run too: seed 2 with 3,000 power, seed 3 with 300 life, seed 4 with both. Without them none of the four reached a KO in `kk`.

**p73a**, the movement.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | both walk to each other | 20 0 | 20 0 |
| 240 | P1 walks back | 20 0 | - |
| 280 | P1 crouches and stands | 10 11 12 0 | - |
| 330 | P1 jumps up | 40 50 52 0 | - |
| 390 | P1 jumps up twice | 40 50 45 50 52 0 | - |
| 490 | P1 runs | 100 0 | - |
| 550 | P1 hops back | 105 106 0 | - |
| 610 | P1 jumps back, and P2 up | 40 50 52 0 | 40 50 52 0 |
| 690 | P1 runs and jumps | 100 40 50 52 0 | - |
| 800 | the two meet again | 20 0 | 20 0 |
| 860 | P1 jumps over P2: both turn | 40 50 52 0 | - |
| 940 | from the other side they meet | 20 0 | 20 0 |
| 990 | P2 jumps over P1 while P1 crouches | 10 11 12 0 | 40 50 52 0 |
| 1080 | back at their sides they meet | 20 0 | 20 0 |
| 1130 | P2 hops back, P1 runs after it | 100 0 | 105 106 0 |
| 1210 | P2 runs, P1 walks back | 20 0 | 100 0 |
| 1270 | P2 jumps up twice, P1 forward under it | 20 0 | 40 50 45 50 52 0 |

**p73b**, the standing and the crouching normals: missed, hit, guarded.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 200 missed | 200 0 | -; not 5000 5001 150 152 |
| 300 | 200 hits | 200 | 5000 5001 0 |
| 405 | 200 guarded, standing | 200 | 150 151; not 5000 5001 |
| 505 | 210 missed | 210 0 | -; not 5000 5001 150 152 |
| 605 | 210 hits | 210 | 5000 5001 0 |
| 710 | 210 guarded, standing | 210 | 150 151; not 5000 5001 |
| 810 | 230 missed | 230 0 | -; not 5000 5001 150 152 |
| 910 | 230 hits | 230 | 5000 5001 0 |
| 1015 | 230 guarded, standing | 230 | 150 151; not 5000 5001 |
| 1115 | 240 missed | 240 0 | -; not 5000 5001 150 152 |
| 1215 | 240 hits | 240 | 5000 5001 0 |
| 1320 | 240 guarded, standing | 240 | 150 151; not 5000 5001 |
| 1420 | 400 missed | 400 11 | -; not 5000 5001 150 152 |
| 1520 | 400 hits | 400 | 5000 5001 0 |
| 1625 | 400 guarded, crouching | 400 | 152 153; not 5000 5001 |
| 1725 | 410 missed | 410 11 | -; not 5000 5001 150 152 |
| 1825 | 410 hits | 410 | 5000 5001 0 |
| 1930 | 410 guarded, crouching | 410 | 152 153; not 5000 5001 |
| 2030 | 430 missed | 430 11 | -; not 5000 5001 150 152 |
| 2130 | 430 hits | 430 | 5000 5001 0 |
| 2235 | 430 guarded, crouching | 430 | 152 153; not 5000 5001 |
| 2335 | 440 missed | 440 11 | -; not 5000 5001 150 152 |
| 2435 | 440 hits | 440 | 5070 5071 5110 5120 |
| 2585 | 440 guarded, crouching | 440 | 152 153; not 5000 5001 |
| 2685 | 200 on a crouching one | 200 | 10 11 |
| 2790 | 240 on a crouching one | 240 | 10 11 5010 5011 11 |
| 2895 | 240 guarded crouching | 240 | 152 153; not 5000 5001 |
| 3000 | 410 guarded standing | 410 | 150 151; not 5000 5001 |
| 3100 | 200 into 210 | 200 210 | 5000 5001 0 |
| 3220 | 400 into 440 | 400 440 | 5070 5071 5110 5120 |

**p73c**, the normals in the air: missed, on one that stands, that jumps, and that guards on the ground and in the air.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 600 missed | 40 50 600 52 0 | -; not 5000 5001 |
| 290 | 600 on one that stands | 40 50 600 52 0 | 5000 5001 0 |
| 450 | 600 on one that jumps | 40 50 600 | 40 50 5020 5030 |
| 640 | 600 guarded standing | 40 50 600 52 0 | 150 151; not 5000 5001 |
| 800 | 600 guarded in the air | 40 50 600 52 0 | 40 50 132 154 155; not 5020 |
| 930 | 610 missed | 40 50 610 52 0 | -; not 5000 5001 |
| 1020 | 610 on one that stands | 40 50 610 52 0 | 5000 5001 0 |
| 1180 | 610 on one that jumps | 40 50 610 | 40 50 5020 5030 |
| 1370 | 610 guarded standing | 40 50 610 52 0 | 150 151; not 5000 5001 |
| 1530 | 610 guarded in the air | 40 50 610 52 0 | 40 50 132 154 155; not 5020 |
| 1660 | 630 missed | 40 50 630 52 0 | -; not 5000 5001 |
| 1750 | 630 on one that stands | 40 50 630 52 0 | 5000 5001 0 |
| 1910 | 630 on one that jumps | 40 50 630 | 40 50 5020 5030 |
| 2100 | 630 guarded standing | 40 50 630 52 0 | 150 151; not 5000 5001 |
| 2260 | 630 guarded in the air | 40 50 630 52 0 | 40 50 132 154 155; not 5020 |
| 2390 | 640 missed | 40 50 640 52 0 | -; not 5000 5001 |
| 2480 | 640 on one that stands | 40 50 640 52 0 | 5000 5001 0 |
| 2640 | 640 on one that jumps | 40 50 640 | 40 50 5020 5030 |
| 2830 | 640 guarded standing | 40 50 640 52 0 | 150 151; not 5000 5001 |
| 2990 | 640 guarded in the air | 40 50 640 52 0 | 40 50 132 154 155; not 5020 |
| 3120 | 600 into 610 | 600 610 | 5020 |

**p73d**, two attacks on one tick, a normal cancelled, juggling to the last point, hits in both corners.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | the same normal on one tick: both hit | 200 5000 5001 | 200 5000 5001 |
| 310 | 210 and 200, contact on one tick, priority 4 over 3: 210 wins | 210; not 5000 5001 | 200 5000 5001 |
| 420 | the other way round | 200 5000 5001 | 210; not 5000 5001 |
| 530 | 210 and 230, contact on one tick, both priority 4 | 210 5000 5001 | 230 5000 5001 |
| 640 | 200 cancelled into 1000 | 200 1000 | 5000 |
| 840 | 230 cancelled into 1200 | 230 1200 | 5000 |
| 1010 | 1100, then 600 and 610 at the falling one: the points run out | 1100 | 5000 |
| 1240 | 1000, then 230 and 230 again at the falling one | 1000 | 5050 |
| 1470 | P2 to the right corner | 20 | 20 |
| 1660 | 200 in the right corner | 200 | 5000 5001 0 |
| 1760 | 210 in the right corner | 210 | 5000 5001 0 |
| 1860 | 240 in the right corner | 240 | 5000 5001 0 |
| 1960 | 240 guarded in the right corner | 240 | 150 151 |
| 2060 | 1000 in the right corner | 1000 | 5050 |
| 2280 | P2 hits out of the corner: P1 slides | 5000 5001 | 240 |
| 2380 | P1 to the left corner, P2 after it | 20 | 20 |
| 2710 | P2's 200 in the left corner | 5000 5001 0 | 200 |
| 2810 | P2's 210 in the left corner | 5000 5001 0 | 210 |
| 2910 | P2's 240 in the left corner | 5000 5001 0 | 240 |
| 3010 | P2's 240 guarded in the left corner | 150 151 | 240 |
| 3110 | P2's 1000 in the left corner | 5050 | 1000 |

**p73e**, the first seven specials that hit.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 hits | 1000 | 5000 |
| 450 | 1010 hits | 1010 | 5000 |
| 700 | 1050 hits | 1050 1051 | 5000 |
| 950 | 1060 hits | 1060 1061 | 5000 |
| 1200 | 1070 hits | 1070 1071 | 5000 |
| 1450 | 1100 hits | 1100 | 5000 |
| 1700 | 1110 hits | 1110 | 5000 |

**p73n**, the other eight.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1120 hits | 1120 | 5000 |
| 450 | 1200 hits | 1200 | 5000 |
| 700 | 1210 hits | 1210 | 5000 |
| 950 | 1220 hits | 1220 | 5000 |
| 1200 | 1400 hits | 1400 | 5000 |
| 1450 | 1410 hits | 1410 | 5000 |
| 1700 | 1420 hits | 1420 | 5000 |
| 1950 | 1020 hits | 1020 | 1025 1026 |
| 2200 | P2 to the left corner | 20 | 20 |
| 2390 | 1020 hits in the corner: P2 off the wall | 1020 | 1025 1026 1027 1028 |

**p73f**, the specials that are guarded, and missed.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 guarded | 1000 | 150 151 |
| 370 | 1010 guarded | 1010 | 150 151 |
| 540 | 1050 guarded | 1050 1051 | 150 151 |
| 710 | 1060 guarded | 1060 1061 | 150 151 |
| 880 | 1070 guarded | 1070 1071 | 150 151 |
| 1050 | 1100 guarded | 1100 | 150 151 |
| 1220 | 1110 guarded | 1110 | 150 151 |
| 1390 | 1120 guarded | 1120 | 150 151 |
| 1560 | 1200 guarded | 1200 | 150 151 |
| 1730 | 1210 guarded | 1210 | 150 151 |
| 1900 | 1220 guarded | 1220 | 150 151 |
| 2070 | 1400 guarded | 1400 | 150 151 |
| 2240 | 1410 guarded | 1410 | 150 151 |
| 2410 | 1420 guarded | 1420 | 150 151 |
| 2580 | 1020 guarded | 1020 | 150 151 |
| 2750 | 1050, then 1055 | 1050 1055 1056 | - |
| 3000 | 1070, then 1075 | 1070 1075 1056 | - |

**p73g**, the supers: hit, guarded, begun while the other attacks, is in the air, is in a hit pause.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 3000 hits | 3000 | 5000 5050 |
| 530 | 3050 hits | 3050 3051 | 5000 |
| 860 | P2's 3000 guarded | 150 151 | 3000 |
| 1120 | 3000 while P2 is in 240 | 3000 | 240 |
| 1450 | P2's 3050 while P1 is in the air | 40 50 | 3050 |
| 1780 | P2's 3000 out of its 400 that hit, while P1 still shakes | 5000 | 400 3000 |

**p73h**, a super that KOs, the next round, P2's KO of P1 in it, the last round's win.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 3000 KOs P2 | 3000 181 | 5150 |
| 900 | the second round: they meet | 0 | 0 |
| 1160 | hits in the second round | 5000 5001 0 | 240 0 |

**p73m**, a match of one round: P2 KOs P1 with a normal.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 240 KOs P1, and the match ends | 5150 | 240 181 |

**p73k**, the time over with P2 at half its life.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | nobody moves for 120 ticks | 181 | 170 |

**p73l**, the time over with both the same.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | nobody moves for 120 ticks | 170 | 170 |

**p73i**, falls: got up from, recovered from near the ground and in the air, the taunt.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 fells P2: it lies and gets up | 1000 | 5000 5050 5100 5110 5120 0 |
| 460 | the same, P2 presses for its recovery | 1000 | 5050 5200 |
| 720 | 1110, recovered in the air | 1110 | 5050 5210 |
| 980 | P2 fells P1, which taunts afterwards | 5050 5110 5120 0 195 0 | 1000 |
| 1310 | P1 taunts and is hit out of it | 195 5000 | 240 |
| 1440 | the throw thrown, recovered from | 810 | 820 821 |

**p73j**, the engine's own draws: buttons pressed lying down, two throws on one tick.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | P2 lies and presses | 1000 | 5110 5120 |
| 460 | two throws on one tick | - | - |
| 790 | 440 trips P1, which presses | 5070 5110 5120 | 440 |

Both throws on one tick (516, both in 800) draw nothing, and neither lands [run: the three pairs' generator, still from tick 450 to 600]: the throw's
HitDef is `priority = 1, Miss`, and against that type the other is refused before the draw is reached [read: char.go 10769-10775]. The draw of a trade is
probes 26 and 26b's, whose throws are of the type Hit.

**p73t**, the throw: forward, backward, by the other, recovered from high and low.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | P1 throws forward | 810 | 820 821 5100 5110 5120 0 |
| 530 | P1 throws backward: they change sides | 810 | 820 821 5100 5110 5120 0 |
| 860 | P2 throws P1 | 820 821 5100 5110 5120 0 | 810 |
| 1190 | P2 recovers as soon as it can | 810 | 820 821 |

**p73u**, the counters: standing, crouching, in the air, missed, one out of another, one left into the guard, by either player.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 200, countered 0 ticks later | 1300 | 200 |
| 310 | 200, countered 3 ticks later | 5000 | 200 |
| 420 | 210, countered 1 ticks later | 1300 | 210 |
| 530 | 210, countered 5 ticks later | 1300 | 210 |
| 640 | 230, countered 2 ticks later | 1300 | 230 |
| 750 | 240, countered 6 ticks later | 1310 | 240 |
| 860 | a counter left into the guard | 1300 1310 130 | 210 |
| 980 | a second counter out of the first | 1300 1310 1300 | 210 |
| 1150 | 400, countered low 0 ticks later | 1100 | 400 |
| 1270 | 400, countered low 3 ticks later | 5010 | 400 |
| 1390 | 410, countered low 2 ticks later | 1320 | 410 |
| 1510 | 430, countered low 3 ticks later | 1330 | 430 |
| 1630 | 600, countered in the air 1 ticks later | 1340 | 600 |
| 1760 | 600, countered in the air 2 ticks later | 1350 | 600 |
| 1890 | 600, countered in the air 4 ticks later | 5020 | 600 |
| 2020 | 610, countered in the air 2 ticks later | 1340 | 610 |
| 2150 | 610, countered in the air 4 ticks later | 1340 | 610 |
| 2280 | 630, countered in the air 2 ticks later | 1350 | 630 |
| 2410 | 640, countered in the air 4 ticks later | 1340 | 640 |
| 2540 | 640, countered in the air 6 ticks later | 5020 | 640 |
| 2670 | P1's 200, countered by P2 | 200 | 1300 |
| 2780 | P1's 210, countered by P2 | 210 | 1300 |
| 2890 | P1's 400, countered low by P2 | 400 | 1320 |
| 3010 | P1's 610, countered in the air by P2 | 610 | 1340 |
| 3140 | a counter in the air, and another on landing | 1340 1351 1300 | - |

**p73v**, what the runs above left.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1060, then 1055 | 1060 1061 1055 1056 | - |
| 450 | P2 is hit in its hop back | 240 | 105 5020 |
| 620 | P2 is hit out of 1000 | 240 0 | 1000 5000 |
