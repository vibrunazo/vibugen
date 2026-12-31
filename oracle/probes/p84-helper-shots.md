# Probe 84: a helper's projectile, who hits his own side, and five small readers

What is left of the helpers and of Bola's refused units (Milestone 2): a projectile made by a helper; `affectteam` B and F of a `HitDef` and a `Projectile`; the triggers `HitVel`, `PlayerIDExist` and `IsHomeTeam`; `GetHitVar(recovertime)`; `AssertSpecial`'s `nojugglecheck`. The reading and the
expectations were written before any run; the results are at the end. IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

**Who uses them**, counted by name in the local characters' files (comments left out; character folders of one name once): `nojugglecheck` 34, `PlayerIDExist` 15, `IsHomeTeam` 11, `affectteam` B or F 6, `GetHitVar(recovertime)` 2, both Bola's, `HitVel` 1.

## What IKEMEN GO does, read

1. **A helper's projectile is its player's** (2539-2543): its `ownerId` is the root's, unless the helper was made with IKEMEN GO's own `ownprojectile`. So the contact clock, the target, the power, the juggle points, `NumProj` and the state type a hit is asked by (10814) are the player's; the helper has none of them
   (`projTimeTrigger` 6055, `getMultipleProjs` 7666), and its end changes nothing for it.
2. **From the helper** it has its place and facing (`helperPos`, 7612), its units, its attack multiplier (`parentAttackMul`, 2513) and its palette effect (`getPalfx`, 2512). The scale of its boxes is that of whose action the helper plays (7831), the player's.
3. **`affectteam`** is asked before all else, the guard distance too: E the other side, F one's own, B both (13452 for a blow, 13702-13707 for a projectile). A blow never meets who strikes it (13443). A projectile with F or B never meets its own *player* (13695-13699), and does meet a helper of his, whoever fired it.
4. **A player hit by his own helper** is hit as by anybody: his state, his life, a target of the helper's. The power for the hit is his, and so is that for being hit. If it kills him, the win is by his own doing (`WT_Suicide`, 8756), for a helper has its player's number.
5. **A ReversalDef** is an attacker like any other (13452), with its own `affectteam`, E if left out: it does nothing to a blow of its own side.
6. **`nojugglecheck`** is asked of the attacker, for a projectile of its *owner* (13511, 13795): the blow lands whatever is left, and nothing is taken from what is left (11658).
7. **`GetHitVar(recovertime)`** is `down_recovertime` (bytecode.go 3086): `liedown.time` for whoever stands idle (12123), one less a tick in state 5110 (12144), half in 5100 on a second fall (12389), and less by chance for a button (12658-12668).
8. **`HitVel`** is `GetHitVar`'s velocity with x in the facing of who is asked (bytecode.go 2255-2260). **`PlayerIDExist`**: whoever is in the match, but one that has ended on this tick or is out (system.go 1642-1672); of nothing, nothing. **`IsHomeTeam`**: whether the side is the home one (bytecode.go 3031), which a menu's script
   sets (script.go 6417) and which is the first if none does.

## The fixture

`tests/synthetic-fixtures/vghshot`: `vghshota` and `vghshotb`, the pair of probe 82 with other states: an IKEMEN GO character at localcoord 320, and a WinMUGEN one at 640. Player 1 makes the helpers. State +1 keeps what the triggers say, in var(10) to var(49) and fvar(10) to fvar(16).

- **p84**: `vghshota` makes them. **p84x**: `vghshotb`. Player 1 holds back in J; player 2 presses a button on every fourth tick as he falls and lies in S.
- **p84k**: a blow of player 1's own helper ends the round.

## Expected

`p84-check.py` holds it. T is a case's first tick; helpers have ids from 58 on. A blow or a projectile takes 30, gives its attacker's player 40 power and the player it hits 25.

| Case | T | What | Expected |
|---|---|---|---|
| A | 204 | a helper with `AttackMulSet` 2 fires, 8 a tick | it hits on T + 11: 60. Target, clock and power are player 1's; the helper's `NumProj` is 0 and its `ProjContactTime` -1 throughout |
| B | 274 | from behind player 2, to the left | on T + 3, pushed to the left: his `HitVel x` is 3, not -3 |
| C | 334 | one from each `postype`, by a helper at -50 that looks to the left, offset 10 | -60, 50, -170, 150, -150, 170, 10, each a tick later 1 to the left |
| D | 374 | the helper ends two ticks after it has fired; `p2stateno` | it hits as in A, and puts player 2 into the state of player 1. `PlayerIDExist` of the helper is 1 on T + 4, for its player's turn is before its end, and 0 on T + 5 |
| E | 464 | player 1 lies as it meets player 2, and stands on T + 14 | no hit before T + 14 |
| F | 524 | `affectteam = B`, three hits: fired by the helper from its own place, past player 1, to player 2 | the helper is hit on T + 2, player 1 never, player 2 on T + 31 (30 for the WinMUGEN one) |
| G | 624 | `affectteam = F`: past player 2 to a helper behind him | player 2 is not hit and not in guard distance; the helper on T + 16 |
| H | 694 | a blow of player 1's with B | player 2 and his helper on one tick, 80 power |
| I | 764 | a helper's blow with F at its own player | he is hit; 65 power for him |
| J | 824 | the same, and he holds back | he guards: 10, and 30 power |
| K | 894 | a helper's blow with B at both players | both on one tick; 105 power for player 1 |
| L | 954 | player 1's blow with F at a helper with a `ReversalDef` | it is hit; nobody is reversed |
| M | 1014 | a projectile of player 1's and one of his helper's in one place, both of attack type AP | one a tick: T + 8 and T + 9 |
| N | 1074 | fired by a helper's helper | player 1's all the same |
| O | 1134 | a helper's blow with F and `p2stateno`, then `TargetBind` | its player in his own state 820, held |
| P | 1224 | two helpers' projectiles, one of each player's, meet | both go; `ProjCancelTime` begins for each player |
| Q | 1284 | 15 points: blows of 10, of 10 with `nojugglecheck`, of 5, of 1, on one who falls | three land, for the second took nothing; the fourth does not |
| R | 1394 | three projectiles of `air.juggle` 10 by a helper; the helper says `nojugglecheck` for the second, its player for the third | the first and the third land |
| S | 1474 | he falls and lies, with a button | `GetHitVar(recovertime)`: 10 as he stands, then less by one a tick as he lies, and by more for a button. On which ticks he lies is not worked out |
| k | | a helper's blow of 2000 on its own player | player 2 wins, unhurt, by the other's own doing (17) |

In every case `IsHomeTeam` is 1 for player 1's side and 0 for player 2's.

**Not here**: a blow with P in its `hitflag`; `ownprojectile`, `teamside` and `inheritjuggle`, IKEMEN GO's own; `size.proj.doscale` of a helper with a size of its own, which no character here has and which only the drawing shows; the palette effect a helper's projectile is drawn in, which a trace does not hold.
