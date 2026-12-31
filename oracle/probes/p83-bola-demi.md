# Probe 83: Bola's 3020 (Demi)

Bola against Bola, both with 3,000 power, on `vgbolagold`'s stage with vibugen's common states. 3020 is the last of his moves with a helper, and the only one whose helper hits. What a helper's hit does in IKEMEN GO is probe 82's; this is his code on it. Written before any run; the results are at
the end.

## His code, read (hiper.sts 419-653)

T is the first tick he is in 3020, a + b with down on the ground, for 2,000 power. His helpers are in 3020 too: each is one step of a chain, and asks by `ishelper` and by its own `size.xscale` which.

1. **He**: a super pause of 32 on T, so his time 1 is on T + 33. On his time 10, T + 42, he makes the first helper, 50 before him and 30 up, a fifth of his size. On his time 30, T + 62, he is out of it, and may do what he likes while the chain goes on.
2. **The chain**: each helper makes the next on its own time 10, a fifth bigger: T + 42, 52, 62, 72, 82, with ids one after the other. The fifth is as large as he is: 0.2 five times over is exactly 1 in 32 bits.
3. **Where**: on its time 0 a helper takes `P2Dist x` times its size squared, at most 50, and on each later tick `P2Dist y` times its size, at most 50. The next one stands that far from it, both rounded down: 1, 9, 23 and 41 for player 2 at 140 are 3, 13, 26 and 30. So the chain comes to him from any distance up to about 230, and from behind him too.
4. **Each is there for 50 ticks**, its action's; nothing can hit it (`NotHitBy`, and no `Clsn2`). The first four have no `Clsn1`.
5. **The fifth** has a `HitDef` on its time 10, T + 92, the tick its action comes to its `Clsn1`. Whom it hits goes to 3021 in his states, with no damage and no power for anyone. On T + 93, in the hit's pause, it goes to 3022, whose `DestroySelf` is on its time 30: the pause of 10 is 9 ticks for a WinMUGEN one, so its last tick is T + 131. If it hits nobody,
   its last tick is T + 131 as well.
6. **3021**: his shake of 10 is over on T + 102. On each tick from T + 103 on he goes up by 0.8, whatever is above him; nothing hits him. On his time 100, T + 203, he has gone up by 80. His life is halved, rounded up, a pause of 20 begins, and he goes to his own 5000, from which he falls.

## The runs

- **p83a**: player 1's from where the round begins, 140 apart: hits. Then player 1 walks away, and player 2's: the fifth comes too short.
- **p83b**: both on one tick. Two super pauses, two chains whose helpers are made in turn, and each is hit by the other's fifth on one tick.
- **p83c**: player 1's from so close that the first helper is behind player 2, and the chain goes back to him. Then player 2's, whom player 1 hits after his first helper has come: the chain goes on, and hits.
- **p83d, p83e**: two generated fights (`fight-gen.py`, seeds 83 and 84), 2,400 frames, with down, a and b pressed six times each (its `<also>`: 330, 1150, 1800 by player 1 and 700, 1500, 2100 by player 2; 560, 1300, 2050 and 280, 1000, 1750). Nothing is expected of them but that the runtime does the same.

## Expected

`p83-check.py` holds the six points for a, b and c: every helper's id, ticks, place, picture and state, the one hit and his life, and his way up.

**Two questions of the review's** (2026-12-31, after the runs, answered from their traces; the first is a check of `p83-check.py` since then):

- *Whose target is he?* The fifth helper's alone. The maker's `NumTarget` stays 0 from the hit to the end of 3021, unless he hits him himself. So what reads `target` or `numtarget` in Bola's own states (his command file once, ss.sts eight times, the holds in normal.sts) finds nobody.
- *When does each go?* The first four after their 50 ticks, on T + 91, 101, 111 and 121, whether the fifth hits or not: three of them are still there as it hits on T + 92. The fifth goes on T + 131. 3021 needs none of them: it goes on for 61 ticks more, to T + 192.

## Results

**p83a 48 checks, p83b 57, p83c 55: 0 differ, after what follows was put right.** Stock IKEMEN GO writes the headless build's `T`, `E` and `P` lines in all five (3,980, 2,690, 4,280, 10,548 and 7,759 lines). **The runtime: 0 differ in all five, in the three forms.** d and e each hold three times 3020; d's of tick 700 hits nobody, its of 1150 hits, and so does e's of 280.

What was expected wrongly:

- **Point 6, his way up.** Nothing holds him on his way: the shake of a hit is the common hit states' own work, and 3021 is no common state. His time 0 is on T + 93, not T + 103; he is 80 up on T + 192, and on T + 193 his life is halved, he goes to his own **5050** (3021's `SelfState` names it, not 5000) and falls, and the pause of 20 lasts to T + 213.
- **Point 3, the distance.** `P2Dist` is a whole number for a WinMUGEN character (rdDistX, char.go 9095-9098), so what a helper keeps is the root of nothing but whole steps.
- **The ids.** The first helper's is not 58: the balls of both intros (state 6102) take the first ones, one or two by the seed.
- **The lines of the file**: 3020 begins at 252 of hiper.sts, 3021 at 406 and 3022 at 484; the heading's 419 to 653 is wrong.
- **p83c's keys.** Walking up to him threw him, which no one had thought of, and the walk ended 94 away. Player 1 walks on ticks 300 to 322, jumps over him, and is in 3020 on 395 with player 2 behind him; player 2's is on 840, and player 1 is hit out of nothing by it on 884 to 896 while his own blow lands.
- **The check itself** took the players for 0 and 1 where the trace numbers them 1 and 2.
