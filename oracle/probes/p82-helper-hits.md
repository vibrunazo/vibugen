# Probe 82: what a helper hits, and what hits one

The third part of the helpers (Milestone 2). Probe 80 has a helper that is made, lives and ends; probe 81 Bola's two moves whose helpers touch nobody. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are char.go's at
v1.0.0 unless another file is named.

## What IKEMEN GO does, read

A helper goes through the same functions as a player (`hitDetectionPlayer` 13432, `hitResultCheck` 10792, `tick` 12543). What is its own:

1. **The hit is the helper's, not its player's.** The targets, `MoveContact`, the hit pause and the juggle points go by the attacker's id (11583-11605). Its player has none of them. It hits with its own attack multiplier, which begins at 1 (3630), and its character's `attack`.
2. **The power of a hit goes to its player**, for it has none of its own (`powerAdd` on the root); it is there on the next tick (12148).
3. **A helper that is hit gets no power** (11432, 11437), **and pushes nobody back in a corner** (11693, 11705, 9736). Who hits it gets his power as ever.
4. **Its life is its own.** At 0 it is dead: it falls and lies in 5150 like a player, with no extra speed of a KO (`kovelocity`, off for a helper), and the round goes on.
5. **States.** `p2stateno` and `TargetState` take the states of its *player number* (`hd.statePN`), so the target goes on in them when the helper has ended. A target it held as it ends goes to its own 5050 (6782-6795).
6. **Two blows on one tick.** The getter is asked against everybody in the run order. A second blow is refused when the first has put the getter into the states of *another* player (10821). A helper and its player share a number, so between those two, or two helpers, it is not refused: the damage of both counts, and the state is that of the first with a
   `p2stateno`, or of the one after a plain blow.
7. **It ends**: whoever has it as a target loses it (`exitTarget`).
8. **A helper made by one who is in another's states** is of his own character: its state is his own copy (6942). Its place is in the units he has there; made by a state -2, in his own (bytecode.go 5733).
9. **Guarding** asks for control, a buffer with back held and a standing, crouching or flying state (11960), not for `keyctrl`. A helper without `keyctrl` has its player's buffer (12533), so it guards while he holds back.
10. **Lying down**, its player's buttons get it up sooner (12658), for the same reason.
11. **`helper(id)`** may give the one who asks. **`DestroySelf`** by a player does nothing (6825).

## The fixture

`tests/synthetic-fixtures/vghblow`: `vghblowa`, an IKEMEN GO character at localcoord 320, and `vghblowb`, a WinMUGEN one, as Bola is, at 640, which share `vghblow.st`. Player 1 makes the helpers; player 2 is hit by them or hits them. State +1 keeps, for everyone who runs it, what the triggers of hits say, in var(10) to var(53).

- **p82**: `vghblowa` makes them. **p82x**: `vghblowb`. Player 1 presses b in case N and holds back in Q; both press a in E and R.
- **p82k**: a helper's blow ends the first round, and a helper of the one who is out hits the winner after it.

## Expected

`p82-check.py` holds it. T is a case's first tick; helpers have ids from 58 on in the order they are made. A blow takes 30, gives its attacker 40 power and the one it hits 25, and holds the attacker for 8 ticks (7, if he is the WinMUGEN one) and the one hit for 10.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | a blow on T + 2 | player 2 loses 30 and gets 25 on T + 3; player 1 gets 40; the helper has the target, the contact and the pause, player 1 none of them |
| B | 264 | player 1's `AttackMulSet` 1.5; its own 2 between two blows of 40 | 40, then 80 |
| C | 334 | a launcher with `juggle` 10, then 6 by the same helper, 6 by a second, 15 by a third | the first, the third and the fourth hit; not the second, for 5 points are left |
| D | 434 | `TargetLifeAdd`, `TargetPowerAdd`, `TargetState`, `TargetFacing`, `TargetBind`, and its end while he is held | 950, 1055; state 820 of player 1's, 20 in front of it and 20 up, facing its way; as it ends his own 5050 |
| E | 524 | `p1stateno`, `p2stateno`; it ends; in 821 player 2 makes a helper, and by his state -2 another | he stays in player 1's 821 for its 30 ticks; both helpers are player 2's and in his own copy of 1609, 30 before him: in player 1's units, and in his own |
| F | 604 | a blow at the screen's edge, `ground.cornerpush.veloff` | the helper is pushed back, more than 10; player 1 stays |
| G | 664 | player 1 and it on T + 3, 20 and 30 | 950; both have the target; 80 power, and 50 for player 2 |
| H | 724 | the same, his with `p2stateno` 822 | 950, state 822 |
| I | 784 | two helpers, 30, then 50 with 822 | 920, state 822 |
| J | 844 | two helpers, 50 with 822, then 30 | 920, state 822 |
| K | 904 | its blow and player 2's on T + 2, one priority | both hit: 970 and 965; player 2 has 1065, player 1 1040 and not 1065 |
| L | 974 | player 2's priority is higher | his alone |
| M | 1044 | it is hit at the screen's edge; it ends on T + 40 | 970; 5000, then 0; player 2 gets 40 and is not pushed; he loses the target on the tick after |
| N | 1114 | it is thrown up; player 1 presses b every 6 ticks | 5000, 5030, 5050, 5100, 5101, 5110, 5120, 0 |
| O | 1264 | the same with 50 life and 100 damage | dead from then on; it lies in 5150; the round goes on |
| P | 1394 | one that is held to player 1 is hit | 5000, and still 90 before him on every tick |
| Q | 1454 | player 1 holds back; one helper without `keyctrl`, one with 1 | both guard: 150, 10 less |
| R | 1524 | player 2 throws it into his 821 and holds it | there it makes a helper of player 1's; 905; its own 5050 after 30 ticks |
| S | 1614 | a projectile of three hits and two helpers | the nearer first; player 2 has it as target and a `ProjContactTime`; no power for player 1 |
| T | 1684 | it reverses player 2's blow | no life lost; player 1 gets 30 |
| U | 1744 | player 2 reverses its | the same the other way |
| V | 1804 | its `HitOverride` takes the blow | state 1618, and no target for player 2 |
| W | 1864 | `DestroySelf` by player 1; the older of two with one id ends on T + 6 | he goes on; the younger finds the older for 6 ticks, and then itself |
| X | 1914 | a `Pause` in which player 1 may move; one held to him | it stays while the pause holds it, T + 5 to T + 16, and is at its place again on the next tick |
| k | | a blow of a hyper's kind, 2000 | player 1 wins by a hyper; the other's helper hits him 35 ticks later, and he loses no life, for the round is over (system.go 1801); no helper in the second round |

**Not here**: `affectteam` other than its default, with which a helper hits its own player: the build refuses it. IKEMEN GO's own `inheritjuggle`, `helpertype` and `kovelocity`. A projectile made by a helper.

## Results
