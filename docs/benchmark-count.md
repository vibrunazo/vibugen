# What keeps the benchmark characters from playing

Counted on 2026-12-31 by `TestBenchmarkCount` (`compiler/backend-godot/benchmark_count_test.go`, run with `VG_COUNT=1`) over the 51 characters beside the repository: MUGEN 1.1's own and the community's. Names and figures only; nothing of theirs is here.

A *unit* is one controller with its triggers and parameters, or a state's own entry. One refused unit can have several reasons. It stops the run by name when a fight reaches it.

## Where it stands

- **46 of 51 compile.** They have 109,803 units, of which 12,992 are refused, for 58 reasons.
- **4 have nothing refused:** `bola-v1.0`, `bola-v1.1`, `kfm`, `kfm720`.
- **5 do not compile:**

| Character | Why |
|---|---|
| `testp-mary`, `testp-ryuri` | IKEMEN GO's own compiler refuses them too: `air.velocity: Invalid data: n` |
| `testp-shinobu` | its `.sff` is broken: the header is not one |
| `testp-guile`, `testp-xhd` | the scope table refuses them: a `velset` with a third value, always 0. `testp-guile` also has Projectile's `xaccel` three times and StateTypeSet's `value` |

## The reasons

*Basic* counts the characters that have the reason in a state below 200 (the negative ones too) or from 5000 to 5999: standing, walking, being hit. Those stop a fight early.

| Characters | Basic | Units | Reason |
|---|---|---|---|
| 41 | 41 | 239 | ForceFeedback |
| 39 | 3 | 1,189 | AngleDraw |
| 39 | 0 | 377 | AngleSet |
| 39 | 38 | 217 | StopSnd |
| 38 | 5 | 4,702 | ModifyExplod |
| 38 | 4 | 3,579 | the expression form Flags: only operands of ModifyExplod, Trans and BindToTarget, and it goes with them |
| 38 | 38 | 1,501 | NumEnemy |
| 37 | 0 | 253 | AngleAdd |
| 37 | 2 | 961 | Trans |
| 34 | 29 | 78 | GameMakeAnim |
| 34 | 33 | 334 | Name |
| 31 | 31 | 54 | Const `velocity.runjump.back.x` |
| 30 | 29 | 152 | TeamMode |
| 29 | 7 | 673 | RootDist x |
| 23 | 22 | 26 | SndPan |
| 23 | 23 | 99 | Const `data.power` |
| 23 | 23 | 82 | PowerMax |
| 23 | 0 | 353 | RootDist y |
| 22 | 0 | 51 | AttackDist |
| 20 | 11 | 66 | MoveHitReset |
| 17 | 0 | 53 | PlaySnd's `lowpriority` |
| 14 | 0 | 87 | Projectile's `projhitanim` |
| 14 | 0 | 85 | Projectile's `projremanim` |
| 14 | 1 | 38 | EnvColor |
| 14 | 14 | 2,139 | AILevel |
| 12 | 0 | 42 | BindToTarget |
| 12 | 12 | 54 | P4Name |
| 11 | 0 | 53 | Projectile's `projcancelanim` |
| 11 | 11 | 134 | the redirect `partner` |
| 9 | 2 | 33 | ParentDist x |
| 4 | 3 | 17 | PlaySnd's `loop` |
| 3 | 0 | 18 | Helper's `helpertype` other than normal |
| 3 | 0 | 12 | IsHelper with an argument |
| 3 | 1 | 6 | an `index` that is not a constant |
| 3 | 3 | 4 | Const `data.liedown.time` |
| 3 | 0 | 3 | Projectile's `supermovetime` |

Twenty-two more hold back one or two characters each; the test prints them.

## The order proposed

Each step adds to those above it. *Whole* is a character with nothing refused; *basic whole*, one with nothing refused in the basic states. Both are out of the 46 that compile.

| Step | Whole | Basic whole | Units still refused |
|---|---|---|---|
| now | 4 | 4 | 12,992 |
| **A** triggers about the players: NumEnemy, Name, P3Name, P4Name, TeamMode, `partner`, PowerMax, AILevel | 5 | 5 | 9,643 |
| constants and distances: Const, RootDist, ParentDist | 5 | 5 | 8,702 |
| sound: StopSnd, SndPan, PlaySnd's parameters | 5 | 5 | 8,385 |
| ForceFeedback | 5 | 5 | 8,146 |
| GameMakeAnim | 5 | 28 | 8,068 |
| small controllers: AttackDist, MoveHitReset, BindToTarget, TargetVelSet | 5 | 34 | 7,943 |
| **B** AngleDraw, AngleSet, AngleAdd, Trans, EnvColor | 5 | 36 | 6,111 |
| ModifyExplod | 24 | 42 | 416 |
| **C** Projectile's parameters | 37 | 42 | 329 |
| forms of expressions | 42 | 45 | 254 |
| a helper of type player | 45 | 45 | 236 |
| what one character asks: StageVar, GameHeight, VictoryQuote, RemapPal | 46 | 46 | 0 |

**A first**, because its units are in the states every fight goes through, and most are small. No single one of them frees many characters; together they take the basic states from 4 characters to 34. **B next**: ModifyExplod is the largest piece of all and the one that makes characters whole, 5 to 24. **C last**, with the blow that has `P` in its `hitflag`.

## What this count does not say

- **Compiling is not playing.** Bola v1.0 had nothing refused, and the first fights he ever played here found an error in the written code ([probe 85](../oracle/probes/p85-one-of-two.md)). So each of A, B and C should end with fights of the characters it freed against IKEMEN GO, run locally, as `TestKfmMatches` does for `kfm`.
- **The runtime has stops of its own**, which no count of the compiled units sees. Known: 18 characters have a blow with `P` in its `hitflag`, which stops the run when it meets a projectile.
- **A refused unit may never be reached**, and a *basic* state is a guess by number: a character can put anything in any state.
- It counts reasons, not work. ModifyExplod is one line in the table and much more to port than NumEnemy.
