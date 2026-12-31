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

## Results
