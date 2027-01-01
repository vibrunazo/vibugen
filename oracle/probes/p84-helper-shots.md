# Probe 84: a helper's projectile, who hits his own side, and five small readers

What is left of the helpers and of Bola's refused units (Milestone 2): a projectile made by a helper; `affectteam` B and F of a `HitDef` and a `Projectile`; the triggers `HitVel`, `PlayerIDExist` and `IsHomeTeam`; `GetHitVar(recovertime)`; `AssertSpecial`'s `nojugglecheck`. The reading and the
expectations were written before any run and corrected after the first; the results, and what was corrected, are at the end. IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

**Who uses them**, counted by name in the local characters' files (comments left out; character folders of one name once): `nojugglecheck` 34, `PlayerIDExist` 15, `IsHomeTeam` 11, `affectteam` B or F 6, `GetHitVar(recovertime)` 2, both Bola's, `HitVel` 1.

## What IKEMEN GO does, read

1. **A helper's projectile is its player's** (2539-2543): its `ownerId` is the root's, unless the helper was made with IKEMEN GO's own `ownprojectile`. So the contact clock, the target, the power, the juggle points, `NumProj` and the state type a hit is asked by (10814) are the player's; the helper has none of them
   (`projTimeTrigger` 6055, `getMultipleProjs` 7666), and its end changes nothing for it.
2. **From the helper** it has its place and facing (`helperPos`, 7612), its units, its attack multiplier (`parentAttackMul`, 2513) and its palette effect (`getPalfx`, 2512). The scale of its boxes is that of whose action the helper plays (7831), the player's.
3. **`affectteam`** is asked before all else, the guard distance too: E the other side, F one's own, B both (13452 for a blow, 13702-13707 for a projectile). A blow never meets who strikes it (13443). A projectile with F or B never meets its own *player* (13695-13699), and does meet a helper of his, whoever fired it.
4. **A player hit by his own helper** is hit as by anybody: his state, his life, a target of the helper's. The power for the hit is his, and so is that for being hit. If it kills him, the win is by his own doing (`WT_Suicide`, 8756), for a helper has its player's number.
5. **A ReversalDef** is an attacker like any other (13452), with its own `affectteam`, E if left out: it reverses no blow of its own side. But `hittableByChar` (10706), which asks of any attacker whether what the other one has out stops it, asks nobody's side: a `ReversalDef` that meets the blow keeps it from landing all the same.
6. **`nojugglecheck`** is asked of the attacker, for a projectile of its *owner* (13511, 13795): the blow lands whatever is left, and nothing is taken from what is left (11658).
7. **`GetHitVar(recovertime)`** is `down_recovertime` (bytecode.go 3086): `liedown.time` for whoever stands idle (12123), one less a tick in state 5110 (12144), half in 5100 on a second fall (12389), and less by chance for a button (12658-12668).
8. **`HitVel`** is `GetHitVar`'s velocity with x in the facing of who is asked (bytecode.go 2255-2260). **`PlayerIDExist`**: whoever is in the match, but one that has ended on this tick or is out (system.go 1642-1672); of nothing, nothing. **`IsHomeTeam`**: whether the side is the home one (bytecode.go 3031), which a menu's script
   sets (script.go 6417) and which is the first if none does.

## The fixture

`tests/synthetic-fixtures/vghshot`: `vghshota` and `vghshotb`, the pair of probe 82 with other states: an IKEMEN GO character at localcoord 320, and a WinMUGEN one at 640. Player 1 makes the helpers. State +1 keeps what the triggers say, in var(10) to var(49) and fvar(10) to fvar(16).

- **p84**: `vghshota` makes them. **p84x**: `vghshotb`. Player 1 holds back in J; player 2 presses a button twice in S: as he bounces and as he lies.
- **p84k**: a blow of player 1's own helper ends the round.

## Expected

`p84-check.py` holds it. T is a case's first tick; helpers have ids from 58 on. A projectile moves on the tick it is fired, and can hit on it. A blow or a projectile takes 30, gives its attacker's player 40 power and the player it hits 25.

| Case | T | What | Expected |
|---|---|---|---|
| A | 204 | a helper with `AttackMulSet` 2 fires, 8 a tick | it hits on T + 10: 60. Target, clock and power are player 1's; the helper's `NumProj` is 0 and its `ProjContactTime` -1 throughout |
| B | 274 | from behind player 2, to the left | on T + 2, pushed to the left: his `HitVel x` is 3, not -3 |
| C | 334 | one from each `postype`, by a helper at -50 that looks to the left, offset 10 | made at -60, 50, -170, 150, -150, 170, and one a tick to the left from there: -61 and so on as the first tick ends |
| D | 374 | the helper ends two ticks after it has fired; `p2stateno` | it hits as in A, and puts player 2 into the state of player 1. `PlayerIDExist` of the helper is 1 on T + 4, for its player's turn is before its end, and 0 on T + 5 |
| E | 464 | player 1 lies as it meets player 2, and stands on T + 14 | no hit before T + 14 |
| F | 524 | `affectteam = B`, three hits: fired by the helper from its own place, past player 1, to player 2 | the helper is hit on T + 2, player 1 never, player 2 on T + 30 (29 for the WinMUGEN one); player 1's one target is then player 2, for the helper has come to itself |
| G | 624 | `affectteam = F`: past player 2 to a helper behind him | player 2 is not hit and not in guard distance; the helper on T + 15 |
| H | 694 | a blow of player 1's with B | player 2 and his helper on one tick, 80 power |
| I | 764 | a helper's blow with F at its own player | he is hit; 65 power for him. Player 2 is in guard distance on T + 2 and T + 3, when the helper is in move type A and has no HitDef yet, which counts as E, and not after |
| J | 824 | the same, and he holds back | he guards: 10, and 30 power |
| K | 894 | a helper's blow with B at both players | both on one tick; 105 power for player 1 |
| L | 954 | player 1's blow with F at a helper with a `ReversalDef` | the blow does not land, and nobody is reversed |
| M | 1014 | a projectile of player 1's and one of his helper's in one place, both of attack type AP | one a tick: T + 7 and T + 8 |
| N | 1074 | fired by a helper's helper | player 1's all the same |
| O | 1134 | a helper's blow with F and `p2stateno`, then `TargetBind` | its player in his own state 820, held |
| P | 1224 | two helpers' projectiles, one of each player's, meet | both go on T + 4; `ProjCancelTime` begins for each player |
| Q | 1284 | 15 points: blows of 10, of 10 with `nojugglecheck`, of 5, of 1, on one who falls | three land, for the second took nothing; the fourth does not |
| R | 1394 | three projectiles of `air.juggle` 10 by a helper; the helper says `nojugglecheck` for the second, its player for the third | the first and the third land |
| S | 1474 | he falls and lies, with a button | `GetHitVar(recovertime)`: 10 as he stands; less for the button in the bounce; then less by one a tick as he lies, and once by more, for the other button. On which ticks he lies is not worked out |
| T | 1604 | M again, neither of type AP | both on T + 7, 80 power |
| U | 1664 | a helper's projectile with `id = 4` hits; then player 1's blows with `nochainid = 4` on T + 14 and `nochainid = 3` on T + 24 | the first does not land: whose blow the last one was is written as the root's id (837), and so it was player 1's own. The second does |
| V | 1724 | a helper ends on T + 4, and one made after it asks for it by its id on every tick | `PlayerIDExist` is 0 for it on T + 4 already, for `DestroySelf` marks the one that ends at once; 1 for its player, whose turn was before, and 0 on T + 5 |
| W | 1764 | two helpers of player 1's, 30 apart and face to face, each with an F blow on one tick | both are hit on T + 3, a target of the other's each; 80 power for player 1, and nothing for the two that are hit. Player 2 is not hit, and player 1 has no target |
| k | | a helper's blow of 2000 on its own player | player 2 wins, unhurt, by the other's own doing (17) |

In every case `IsHomeTeam` is 1 for player 1's side and 0 for player 2's.

**Not here**: a blow with P in its `hitflag`; `ownprojectile`, `teamside` and `inheritjuggle`, IKEMEN GO's own; `size.proj.doscale` of a helper with a size of its own, which no character here has and which only the drawing shows (the harness's `shots` has it); the palette effect a helper's projectile is drawn in, which a trace does not hold.

## Results

Run on 2026-12-31 on the headless build and on stock IKEMEN GO, in all three runs.

**The first run: 62 of 471 checks differ in p84 and in p84x, none of 13 in p84k.** What was wrong, and what is right now:

- **Projectiles, one tick early in all.** I took a projectile to move first on the tick after it is fired. It moves on its own tick, and can hit on it. A, B, C, D, F, G, M, N and P moved by a tick.
- **L.** I expected the blow to land, for the `ReversalDef` is of the same side. It doesn't: point 5's second half was not read. Nobody is reversed.
- **F.** The helper that was hit first has come to itself when player 2 is hit, so player 1 has one target, not two.
- **I.** The two ticks in guard distance before the helper has a HitDef.
- **S.** The buttons began in the bounce, and those count too: he never lay long enough to see it. Two presses now.
- **The fixture:** M's two blows were not of type AP, so they were case T, which is now a case of its own; P's two helpers shared a state with another case.

**After it: 497 checks in p84 and p84x and 13 in p84k, 0 differ;** stock and headless write the same T and E lines (6,065, 6,061 and 3,710).

**Then the fixture lost one case and changed one read** for vibugen's build: C's seventh `postype`, `none`, is IKEMEN GO's own for a Projectile and outside the scope table, and so is the redirect `p2`, which the state +1 used once (`p2, id`; now `p2stateno`). The runs again: 493, 493 and 13 checks, 0 differ, stock and
headless equal on as many lines.

**Cases U and V** were added for two errors planted in the runtime that no case caught, and committed before their run. 566, 566 and 13 checks; one differed in each of the first two: player 1 still found the helper on T + 5 of V. A mistake of the fixture's, older than V: the variable that keeps whom to ask after is counted up by
the characters' command files, so he asked after the next one. With a variable of its own, 0 differ; stock and headless equal on 6,439, 6,435 and 3,710 lines. Case D had asked after nobody and been right by luck.

**Case W** (2026-12-31) was asked for by the review and committed before its run. 598, 598 and 13 checks; two differed in each of the first two, the power: I had written 130, with 25 for each that is hit. A helper that is hit brings none (11432, probe 82's point 3). The rest was as written; stock and headless
equal on 6,719, 6,715 and 3,710 lines.

**The runtime** (`TestHelperShotProbe`), against the headless build's traces, all three runs in the three forms: 0 differ.
