# Probe 82: what a helper hits, and what hits one

The third part of the helpers (Milestone 2). Probe 80 has a helper that is made, lives and ends; probe 81 Bola's two moves
whose helpers touch nobody. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are char.go's at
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

This is the table as it was before the first run; the ticks T are those of the fixture as it is now. What the runs changed is under "Results".

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | a blow on T + 2 | player 2 loses 30 and gets 25 on T + 3; player 1 gets 40; the helper has the target, the contact and the pause, player 1 none of them |
| B | 264 | player 1's `AttackMulSet` 1.5; its own 2 between two blows of 40 | 40, then 80 |
| C | 334 | a launcher with `juggle` 10, then 6 by the same helper, 6 by a second, 15 by a third | the first, the third and the fourth hit; not the second, for 5 points are left |
| D | 434 | `TargetLifeAdd`, `TargetPowerAdd`, `TargetState`, `TargetFacing`, `TargetBind`, and its end while he is held | 950, 1055; state 820 of player 1's, 20 in front of it and 20 up, facing its way; as it ends his own 5050 |
| E | 524 | `p1stateno`, `p2stateno`; it ends; in 821 player 2 makes a helper, and by his state -2 another | he stays in player 1's 821 for its 30 ticks; both helpers are player 2's and in his own copy of 1609, 30 before him: in player 1's units, and in his own |
| F | 604 | a blow at the screen's edge, `ground.cornerpush.veloff` | the helper is pushed back, more than 10; player 1 stays |
| G | 694 | player 1 and it on T + 3, 20 and 30 | 950; both have the target; 80 power, and 50 for player 2 |
| H | 754 | the same, his with `p2stateno` 822 | 950, state 822 |
| I | 814 | two helpers, 30, then 50 with 822 | 920, state 822 |
| J | 874 | two helpers, 50 with 822, then 30 | 920, state 822 |
| K | 934 | its blow and player 2's on T + 2, one priority | both hit: 970 and 965; player 2 has 1065, player 1 1040 and not 1065 |
| L | 1004 | player 2's priority is higher | his alone |
| M | 1074 | it is hit at the screen's edge; it ends on T + 40 | 970; 5000, then 0; player 2 gets 40 and is not pushed; he loses the target on the tick after |
| N | 1174 | it is thrown up; player 1 presses b every 6 ticks | 5000, 5030, 5050, 5100, 5101, 5110, 5120, 0 |
| O | 1324 | the same with 50 life and 100 damage | dead from then on; it lies in 5150; the round goes on |
| P | 1454 | one that is held to player 1 is hit | 5000, and still 90 before him on every tick |
| Q | 1514 | player 1 holds back; one helper without `keyctrl`, one with 1 | both guard: 150, 10 less |
| R | 1584 | player 2 throws it into his 821 and holds it | there it makes a helper of player 1's; 905; its own 5050 after 30 ticks |
| S | 1674 | a projectile of three hits and two helpers | the nearer first; player 2 has it as target and a `ProjContactTime`; no power for player 1 |
| T | 1744 | it reverses player 2's blow | no life lost; player 1 gets 30 |
| U | 1804 | player 2 reverses its | the same the other way |
| V | 1864 | its `HitOverride` takes the blow | state 1618, and no target for player 2 |
| W | 1924 | `DestroySelf` by player 1; the older of two with one id ends on T + 6 | he goes on; the younger finds the older for 6 ticks, and then itself |
| X | 1974 | a `Pause` in which player 1 may move; one held to him | it stays while the pause holds it, T + 5 to T + 16, and is at its place again on the next tick |
| k | | a blow of a hyper's kind, 2000 | player 1 wins by a hyper; the other's helper hits him 35 ticks later, and he loses no life, for the round is over (system.go 1801); no helper in the second round |

**Not here**: `affectteam` other than its default, with which a helper hits its own player, and a projectile made by a helper: probe 84. IKEMEN GO's own `inheritjuggle`, `helpertype` and `kovelocity`.

**p82g, a fourth run** (written on 2026-12-31 after the other three had been run, and before its own): two blows on one tick that a guarding player outlives one by one and not together, which the plan names as a gap (1c's "Not checked"). Both press b as the match begins; player 2 holds back. Player 1's blow and his helper's take 10 each through a guard, both on T + 5.

| T | His life | Expected |
|---|---|---|
| 204 | 25 | he guards: 150, 5 left |
| 274 | 15, `guard.kill = 0` in both | he guards: 150, 1 left. Each alone leaves him 5, and the two together are made one less than his life (char.go 11423) |
| 344 | 15 | each blow counts as guarded, for alone it leaves him 5 (10867-10880), and yet he is out: the guard's states ask that the damage of the tick is less than his life (12590), so he goes to **5000**, not 150, with `GetHitVar(guarded)` still 1 and the power of a guard, 10 a blow. He falls, and lies in 5150. Player 1 wins |

In all three both attackers have him as a target, and player 1 gets 20 for each blow.

**Four cases more in p82 and p82x** (2026-12-31, written before their run), for two errors the review planted that no fight caught: a helper that ends stays on the list of whom it hit (`dropPlayerId` in `destroy`, char.go 6791), and a second blow on a helper on one tick is refused. The list has two readers beside the juggle points, which are asked by id:
`HitFallSet` takes no velocity while it is empty (bytecode.go 11207), and `NoChainID` counts only for whoever is **last** on it (char.go 10619).

| Case | T | What | Expected |
|---|---|---|---|
| AC | 2344 | its blow on T + 2 with `fall.yvelocity` -2, a `ground.hittime` of 40; it ends on T + 20 of its own time; on T + 30 his state -2 runs `HitFallSet` with `value = 1, yvel = -3` | the fall is set, its velocity stays -2 |
| AD | 2444 | player 1 has hit him on T + 2; its blow is on T + 14, it ends, and the same `HitFallSet` | -3 from T + 30 on, for player 1 is on the list |
| AE | 2544 | player 1's blow, `id = 77` and a state for him, and its own, on T + 3; it ends; then player 1's with `nochainid = 77` on T + 30, and one without on T + 45 | the hit is remembered as player 1's, for the second one of a tick does not change that (10993-11000), and the list is player 1, it. With it gone player 1 is the last: the blow of T + 30 is refused, the one of T + 45 lands |
| AF | 2624 | player 2 and a helper of his hit player 1's helper on T + 4 | both count: 940, both have it as a target, player 2 gets 80, player 1 nothing |

## Results

**Run** (2026-12-31) on the headless build and on stock with vibugen's common states; `VG_CHARS=tests/synthetic-fixtures/vghblow`, `VG_STCOMMON=common/vibugen-common.cns`.

| Run | Checks | Differ now | Stock against headless, the T and E lines |
|---|---|---|---|
| p82 | 687 | 0 | all 10,106 equal |
| p82x | 684 | 0 | all 10,088 equal |
| p82k | 53 | 0 | all 4,448 equal |
| p82g | 52 | 0 | all 1,977 equal |

The first run did not get past case F in p82 and p82x. The check itself had a line Python refuses, and then stopped on a helper that was gone. What was wrong, and what was changed:

- **Case D, point 5: a helper that ends by `DestroySelf` puts nobody into 5050.** The reading was of `destroy` alone (6782-6795). At the end of the helper's own turn on that tick those it holds are put where it is (12182-12186), and `playerID` no longer finds one that is to be destroyed (system.go 1657), so `updateBinding` drops the hold (9956-9960). When `destroy` looks for whom it holds, there is nobody. He goes on in the state he was put in, where he was, until that state's own end. The step into 5050 is left for a helper that is destroyed outside its own turn. State 820 got an end of its own, `SelfState` 5050 at its time 30.
- **p82k: the win has code 13**, not 2: by a hyper, and with no life lost (fightscreen.go 25-43, `WT_PHyper`). And the check looked for the second blow a tick too early.
- **Case V: `NumTarget` is 1 there and not 0.** It is the helper he reversed in U, which has ended since: `exitTarget` lets one who was reversed on the lists it is in (10124). The one with the `HitOverride` is no target of his, as expected.
- **The fixture, not IKEMEN GO.** In C the third helper stood where he no longer was; it and the second stand further on. In D he fell out of the hit before the helper took him: `ground.hittime` 40. In F and M the camera was still moving after the players had been placed, so nobody was at an edge and every place read from it moved: the cases now begin 40 ticks later, at the stage's edge.
- **Two cases more, Y (2024) and Z (2124)**, written after the first run and before their own: one blow of player 2's meets player 1 on the ground and his helper in the air, each with a push of its own size, 6 and 2, guarded 5 and 1. Expected and seen: he goes back by player 1's, 6 and 5, though the helper is hit by the same blow. Without the helper's exception the last one hit would decide.
- **A third round of cases**, for planted mistakes that the first two did not show, written before its run: AA (2224), two helpers on one tick that each have a state for him: both count, and the state is that of the later in the order, 820. AB (2294): a helper whose own `LifeAdd` kills it: dead, without control, and it stays in its state,
  where a player would go to 5030. In R the thrown helper has `keyctrl` 1 and a `size.height` of its own: in his states it is read in his units (80 for 40, or 20), and `command` there is his list's on the keys of its player; the two characters' `a` differ for that, vghblowb's holds for four ticks. p82k: the helper that hits the winner holds him to the end of the
  round, and he begins the next without ever having been in 5050.
- **What the third round corrected.** AA: the state is that of the first in the order, 822, and not of the later: whoever is already hit and put into a state on this tick skips the whole block that looks for a HitOverride and applies `p2stateno` (char.go 10903), while the blow itself still counts. R and E: the key a counts four ticks
  in all four, for in the states of an IKEMEN character a command is read by the list of whoever is in them; only a WinMUGEN character's states use their owner's list (bytecode.go 2206-2209). AB had no state for player 2, which the headless build passes over and the runtime stops at: the fixture's mistake.
- `P2BodyDist x` is read by everyone since then, for the width a helper was made with: 83 in case R, 10 away from one whose front is 15, reads -14 with its front of 9 (bodyDistX, char.go 9021-9050), expected before its run. **And it found a mistake in the runtime**: on its first tick 83 reads -13, not -14, and 65 in case E 88 where it is 139 from the next tick on. `prepareNextRound` gives a new helper its box in its character's units whatever units it is made in (char.go 3627),
  and the change into its first state, which is its own character's, converts it (6596): made in the states of a character of another localcoord it is for one tick twice or half as wide. The runtime had converted it both times.
- `HitVel` and `PlayerIDExist` were in the fixture and were not in the backend then; it asks by `Vel` and by `PlayerID` instead. Probe 84 has both.

- **p82g came out as expected at its first run**; only the check's last tick, T + 300, lay behind the trace's end, 269. He is in 5000 on T + 5, without life from T + 6 on (the damage of a tick is taken on the next one), and lies in 5150 from T + 87.
- **AC to AF**: as expected in what they were made for. Two details were wrong: in AE player 1's own hit pause holds his time, so the refused blow is on T + 34 and the one that lands on T + 49 (33 and 48 for the WinMUGEN one); in AF player 2 still has the helper he reversed in U beside the one he hits, as in Y.
- **And they found a second mistake in the runtime.** `GetHitVar(fall.yvel)` and `GetHitVar(yaccel)`, read by everyone since these cases, are -4.5 and .35 in a helper that has not been hit, whatever its character's units: `Char.init` resets its values before it is given any (char.go 3537-3542), and nothing does it again. The runtime had given them in the character's
  units, twice as much for the one at 640. It is the first tick's box over again; `HitDef`'s own reset runs before anything reads it, so no other value is left of that kind.

**Not reached by a case, read only**: a helper destroyed while a pause holds it, and 5050 for those it holds; `reversal.attr` against a helper of the reverser's own side.

The traces `traces/p82-tev.trace`, `p82x-tev.trace`, `p82k-tev.trace` and `p82g-tev.trace` are the headless runs', whole: `TestHelperHitProbe` holds the runtime against them, in three forms.
