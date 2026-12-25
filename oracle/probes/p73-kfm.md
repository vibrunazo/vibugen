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
| 270 | 200 hits | 200 | 5000 5001 0 |
| 375 | 200 guarded, standing | 200 | 150 151; not 5000 5001 |
| 475 | 210 missed | 210 0 | -; not 5000 5001 150 152 |
| 545 | 210 hits | 210 | 5000 5001 0 |
| 650 | 210 guarded, standing | 210 | 150 151; not 5000 5001 |
| 750 | 230 missed | 230 0 | -; not 5000 5001 150 152 |
| 820 | 230 hits | 230 | 5000 5001 0 |
| 925 | 230 guarded, standing | 230 | 150 151; not 5000 5001 |
| 1025 | 240 missed | 240 0 | -; not 5000 5001 150 152 |
| 1095 | 240 hits | 240 | 5000 5001 0 |
| 1200 | 240 guarded, standing | 240 | 150 151; not 5000 5001 |
| 1300 | 400 missed | 400 11 | -; not 5000 5001 150 152 |
| 1370 | 400 hits | 400 | 5000 5001 0 |
| 1475 | 400 guarded, crouching | 400 | 152 153; not 5000 5001 |
| 1575 | 410 missed | 410 11 | -; not 5000 5001 150 152 |
| 1645 | 410 hits | 410 | 5000 5001 0 |
| 1750 | 410 guarded, crouching | 410 | 152 153; not 5000 5001 |
| 1850 | 430 missed | 430 11 | -; not 5000 5001 150 152 |
| 1920 | 430 hits | 430 | 5000 5001 0 |
| 2025 | 430 guarded, crouching | 430 | 152 153; not 5000 5001 |
| 2125 | 440 missed | 440 11 | -; not 5000 5001 150 152 |
| 2195 | 440 hits | 440 | 5070 5071 5110 5120 |
| 2345 | 440 guarded, crouching | 440 | 152 153; not 5000 5001 |
| 2445 | 200 on a crouching one | 200 | 10 11 |
| 2550 | 240 on a crouching one | 240 | 10 11 5010 5011 11 |
| 2655 | 240 guarded crouching | 240 | 152 153; not 5000 5001 |
| 2760 | 410 guarded standing | 410 | 150 151; not 5000 5001 |
| 2860 | 200 into 210 | 200 210 | 5000 5001 0 |
| 2980 | 400 into 440 | 400 440 | 5070 5071 5110 5120 |

**p73c**, the normals in the air: missed, on one that stands, that jumps, and that guards on the ground and in the air.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 600 missed | 40 50 600 52 0 | -; not 5000 5001 |
| 290 | 600 on one that stands | 40 50 600 52 0 | 5000 5001 0 |
| 420 | 600 on one that jumps | 40 50 600 | 40 50 5020 5030 |
| 610 | 600 guarded standing | 40 50 600 52 0 | 150 151; not 5000 5001 |
| 740 | 600 guarded in the air | 40 50 600 52 0 | 40 50 132 154 155; not 5020 |
| 870 | 610 missed | 40 50 610 52 0 | -; not 5000 5001 |
| 960 | 610 on one that stands | 40 50 610 52 0 | 5000 5001 0 |
| 1090 | 610 on one that jumps | 40 50 610 | 40 50 5020 5030 |
| 1280 | 610 guarded standing | 40 50 610 52 0 | 150 151; not 5000 5001 |
| 1410 | 610 guarded in the air | 40 50 610 52 0 | 40 50 132 154 155; not 5020 |
| 1540 | 630 missed | 40 50 630 52 0 | -; not 5000 5001 |
| 1630 | 630 on one that stands | 40 50 630 52 0 | 5000 5001 0 |
| 1760 | 630 on one that jumps | 40 50 630 | 40 50 5020 5030 |
| 1950 | 630 guarded standing | 40 50 630 52 0 | 150 151; not 5000 5001 |
| 2080 | 630 guarded in the air | 40 50 630 52 0 | 40 50 132 154 155; not 5020 |
| 2210 | 640 missed | 40 50 640 52 0 | -; not 5000 5001 |
| 2300 | 640 on one that stands | 40 50 640 52 0 | 5000 5001 0 |
| 2430 | 640 on one that jumps | 40 50 640 | 40 50 5020 5030 |
| 2620 | 640 guarded standing | 40 50 640 52 0 | 150 151; not 5000 5001 |
| 2750 | 640 guarded in the air | 40 50 640 52 0 | 40 50 132 154 155; not 5020 |
| 2880 | 600 into 610 | 600 610 | 5020 |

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

**p73e**, the specials that hit.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 hits | 1000 | 5000 |
| 450 | 1010 hits | 1010 | 5000 |
| 700 | 1020 hits | 1020 | 1025 1026 |
| 950 | 1050 hits | 1050 1051 | 5000 |
| 1200 | 1060 hits | 1060 1061 | 5000 |
| 1450 | 1070 hits | 1070 1071 | 5000 |
| 1700 | 1100 hits | 1100 | 5000 |
| 1950 | 1110 hits | 1110 | 5000 |
| 2200 | 1120 hits | 1120 | 5000 |
| 2450 | 1200 hits | 1200 | 5000 |
| 2700 | 1210 hits | 1210 | 5000 |
| 2950 | 1220 hits | 1220 | 5000 |
| 3200 | 1400 hits | 1400 | 5000 |
| 3450 | 1410 hits | 1410 | 5000 |
| 3700 | 1420 hits | 1420 | 5000 |
| 3950 | P2 to the right corner | 20 | 20 |
| 4140 | 1020 hits in the corner: P2 off the wall | 1020 | 1025 1026 1027 1028 |

**p73f**, the specials that are guarded, and missed.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 guarded | 1000 | 150 151 |
| 370 | 1010 guarded | 1010 | 150 151 |
| 540 | 1020 guarded | 1020 | 150 151 |
| 710 | 1050 guarded | 1050 1051 | 150 151 |
| 880 | 1060 guarded | 1060 1061 | 150 151 |
| 1050 | 1070 guarded | 1070 1071 | 150 151 |
| 1220 | 1100 guarded | 1100 | 150 151 |
| 1390 | 1110 guarded | 1110 | 150 151 |
| 1560 | 1120 guarded | 1120 | 150 151 |
| 1730 | 1200 guarded | 1200 | 150 151 |
| 1900 | 1210 guarded | 1210 | 150 151 |
| 2070 | 1220 guarded | 1220 | 150 151 |
| 2240 | 1400 guarded | 1400 | 150 151 |
| 2410 | 1410 guarded | 1410 | 150 151 |
| 2580 | 1420 guarded | 1420 | 150 151 |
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
| 1780 | P2's 3000 out of its 200 that hit: P1 in its hit pause | 5000 | 200 3000 |

**p73h**, a super that KOs, the next round, P2's KO of P1 in it, the last round's win.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 3000 KOs P2 | 3000 180 181 | 5150 |
| 900 | the second round: they meet | 0 | 0 |
| 1160 | P2 KOs P1 with 240s | 5150 | 240 180 181 |

**p73k**, the time over with P2 at half its life.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | nobody moves for 120 ticks | 180 181 | 170 |

**p73l**, the time over with both the same.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | nobody moves for 120 ticks | 175 | 175 |

**p73i**, falls: got up from, recovered from near the ground and in the air, the taunt.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | 1000 fells P2: it lies and gets up | 1000 | 5000 5050 5100 5110 5120 0 |
| 460 | the same, P2 presses for its recovery | 1000 | 5050 5200 |
| 720 | 1010, recovered in the air | 1010 | 5050 5210 |
| 980 | P2 fells P1, which taunts afterwards | 5050 5110 5120 0 195 0 | 1000 |
| 1310 | P1 taunts and is hit out of it | 195 5000 | 240 |
| 1440 | the throw thrown, recovered from | 800 810 | 820 821 |

**p73j**, the engine's own draws: buttons pressed lying down, two throws on one tick.

| Frame | Case | P1 | P2 |
|---|---|---|---|
| 200 | P2 lies and presses | 1000 | 5110 5120 |
| 460 | two throws on one tick | 800 | 800 |
| 790 | 440 trips P1, which presses | 5070 5110 5120 | 440 |
