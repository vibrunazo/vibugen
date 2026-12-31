# Probe 80: Helper

Milestone 2's second feature, its first part: a helper is made, lives, is held to somebody and goes. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named. What a helper hits, and
what hits it, is probe 82's.

Probes 4 and 16 showed that a helper runs in the tick it is made and is gone in the tick it ends itself.

## What IKEMEN GO does, read

1. **It is made in its maker's turn** (bytecode.go 5612-5745; 6856-6911). It takes the first slot nobody is in, else one more, up to `HelperMax` (56) for each player; with none left nothing happens and no id is used up. Its id is the next one of the match. It takes its maker's sizes, his `lifeMax` as life, his side; then the controller's
   parameters are read, in an order that is fixed and not the author's.
2. **Then it is put in its place** (6914-6948), with no speed, action 0, control and its first state, whose entry runs in its own turn. That turn comes in the same tick: it is last in the order (13385). Between, its maker reads it as it is: `helper(7), stateno` is the new state, `helper(7), ctrl` is 1.
3. **Where** (6951-7008): `p1` at its maker's axis, x forward as he faces, faces as he does; `p2` at that of the maker's P2, x forward as *that* one faces, and faces as that one does; `front` and `back` at the screen's edge by the way the maker faces, x forward as he faces, faces as he does; `left` and `right`, at those edges, face right, with x to the
   right, whoever makes it. (`none` is IKEMEN GO's own and outside the scope.) A `facing` below 0 turns any of them round. This differs from a projectile's.
4. **Which states it runs** (11922-11957): its own, and -1, -2 and -3 only when `keyctrl` names 1, 2 or 3; +1 always. With `keyctrl` 1 it has a command list of its own from the end of its first tick on (12524), and the engine's own keys work for it: it walks, crouches and jumps. Without, it reads its root's.
5. **Who runs when** (13322-13374), settled at the tick's start: whoever is in move type A, then the players, idle before hurt, then helpers, idle before hurt; within each the lower id.
6. **It ends** (6825-6850, 13409-13419) in the update after the turns, and is skipped from the tick's rest on by `NumHelper` and `helper`. The controller stops its state as a change of state does.
7. **Its parent is who made it**, by id: gone, the redirect finds nobody, for good. **Its root is the player.** `NumHelper` and `helper(id)` ask over all helpers of the player, whoever made them; an id of 0 or less asks for any. `helper` takes them in the order they were made. It may find the one who asks.
8. **Its variables are its own.** `ParentVarSet` and `ParentVarAdd` write its parent's; a player has none, and nothing happens (8064).
9. **Life is its own, power is the root's** (5486-5510). At 0 life it is dead and loses control, and goes on in its state (12226).
10. **Held** (9923-10020, 11429-11520): `BindToParent` and `BindToRoot` hold it `time` ticks (1 if not said, below 0 without end), at `pos` from the axis, x forward as the holder faces; `facing` above 0 as he faces, below 0 the other way, left out its own. It is put there in the update after all turns, and again after the pushes if he was pushed and it was not
    (14146). An axis left out is held at 0. It does not move by its own speed, and what `PosAdd` adds is gone by then: the turn that added it empties it (9870). When the holder is gone it stays where it is.
11. **A pause** holds it like a player: `pausemovetime` and `supermovetime` say for how many ticks it is not. One made during a pause runs its first tick in any case, for it has no command list yet (11725), and that tick counts.
12. **Its palette effect is its parent's object**, unless `ownpal = 1`; `PalFX` in one shows in both. The one who owns it steps it.
13. **Explods are of the one who makes them**: `NumExplod` and `RemoveExplod` see its own alone. They stay when it goes, those bound to it where it was.
14. **A new round begins without helpers**, and the ids go on from the players' (system.go 2203-2213), so the first helper of each round has the same id.

## The fixture

`tests/synthetic-fixtures/vghelp`: `vghelpa`, an IKEMEN GO character at localcoord 320, and `vghelpb`, a WinMUGEN one, as Bola is, at 640, which share `vghelp.st`. Player 1 makes the helpers, player 2 stands 120 away. State +1 keeps, for everyone who runs it, what the triggers of helpers say, in var(10) to var(39).

- **p80**: `vghelpa` makes them. **p80x**: `vghelpb`. Player 1 presses a on tick 660 and holds forward from 664 to 674, in case J.
- **p80k**: two rounds: helpers are there as a blow ends the first, and case A again in the second.

## Expected

`p80-check.py` holds it. A case begins every 50 ticks, from 204; T is its first tick. The first helper's id is 58, and each one made is one more.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | `pos = 30, -10`, walks at 1.5, ends itself at time 20 | there from T to T + 19, at -30 + 1.5 (n + 1), -10; in the tick it is made its maker counts 1 and reads control and its state; he counts it to T + 20 |
| B | 254 | the six postypes, `facing` 1 and -1, by one who faces right, then left | point 3; the edges are those the camera had on the tick before |
| C | 304 | sizes of its own | `const(size.*)` gives them; its own helper has them too; a coordinate left out is the character's |
| D | 354 | a helper's helpers; their parent goes on T + 5 | parent is found through T + 5, then nobody; root always; `helper(8)` is the older of the two |
| E | 404 | ends itself in its first tick, three times | none of the three is ever seen; the next id is two higher |
| F | 454 | held in four ways to player 1, who walks from T + 2, turns on T + 8, steps 5 on T + 12 | 1, 10, 14 and 6 ticks at their places from him, on the same tick as he moves; the step of its own does nothing |
| G | 504 | a helper's helper held to the root for 12 ticks; one without end to a parent that goes on T + 9 | at the root's place to T + 12; at the parent's to T + 8, then it stands |
| H | 554 | held to player 1, whom player 2 walks into | 20 in front of him on every tick, pushed or not; the one in player 2's way is not pushed |
| I | 604 | variables of the parent | 11, 15, 19 and 1.5, 1.75; a player's own `ParentVarSet` does nothing; its helper writes to it and not to the root |
| J | 654 | `keyctrl` 0, 1, 2, 3 and all three | counts of -2, -3 and -1 by that; a on T + 6 is read by all five; the two with 1 walk (state 20) from T + 10 to T + 20 and are then in 0 |
| K | 704 | `Pause` of 12 from T + 4 | held T + 4 to T + 15; with `pausemovetime` 5 from T + 9; made on T + 6, one tick; with 3, three |
| L | 754 | `SuperPause`, the same | the same |
| M | 804 | four a tick for 16 ticks | 56 from T + 13 on, and no more |
| N | 854 | `PalFX` by player 1, by a helper, by one with `ownpal` | the helper's effect is player 1's on every tick; that of the third is its own |
| O | 904 | explods with one id by both | each counts and removes its own; the helper's last 25 ticks, though it goes on T + 10 |
| P | 954 | move types I, A, H, I | point 5, seen in how many turns of the others each has seen |
| Q | 1004 | power up 150, by its helper down 40; life down 300, then 0 | player 1's 1150, 1110; its own life 700, then 0; not alive from T + 6, in its state, with no control |
| R | 1054 | `AttackMulSet` 1.5, a blow of 40 | player 2's life 940 |
| k | | the round ends with two helpers there | none in the next round, no explod of theirs; the next one's id is 58 |

## Results (2026-12-30)

**Run** on the headless build and on stock with vibugen's common states; `VG_CHARS=tests/synthetic-fixtures/vghelp`, `VG_STCOMMON=common/vibugen-common.cns`.

| Run | Checks | As written before it | Differ now | Stock against headless, the T and E lines |
|---|---|---|---|---|
| p80 | 1905 | 1892 | 0 | all 5,265 equal |
| p80x | 1905 | 1892 | 0 | all 5,265 equal |
| p80k | 788 | the first round's; the second's helper was looked for by a wrong id | 0 | all 7,578 equal |

The first count of p80 was 1778: the check itself took its own names `H7`, `H8` and `P2` for variables 7, 8 and 2. Mended, 13 of 1905 were wrong, and p80k's id. The tables above are as they were before the run; what they had wrong:

- **Point 4, case J: a helper without `keyctrl` 1 reads no command at all**, not its root's (5343: `command` is false for it). So only the two with 1 saw a, and nobody counted `holdfwd`: those two walk in the tick it is there.
- **Point 12, case N: `PalFX` in a helper without a palette of its own does nothing** (bytecode.go 6025). It shows its parent's effect, on every tick, and cannot change it.
- **Case O: an explod of `removetime = 25` is there for 25 ticks**, not 26.
- **Point 14, p80k: ids go on from round to round.** `pruneCharId` is called where a match begins, not a round (script.go 3089), so the second round's helper is 60, after the first's 58 and 59.

**Not reached by a case, read only**: a holder of another facing scale, `size.*` that changes what a push or a hit measures, a helper made by a state of another's, `helper(id)` that finds the one who asks and no other, a superpause's darkness on a helper, `removeexplods` (IKEMEN GO's own).

The traces `traces/p80-tev.trace`, `p80x-tev.trace` and `p80k-tev.trace` are the headless runs', whole: `TestHelperProbe` holds the runtime against them, in three forms.
