# What keeps the benchmark characters from playing

Counted on 2027-01-01, after step B, by `TestBenchmarkCount` (`compiler/backend-godot/benchmark_count_test.go`, run with `VG_COUNT=1`) over the 51 characters beside the repository: MUGEN 1.1's own and the community's. Names and figures only; nothing of theirs is here.

A *unit* is one controller with its triggers and parameters, or a state's own entry. One refused unit can have several reasons. It stops the run by name when a fight reaches it.

## Where it stands

- **47 of 51 compile.** They have 110,359 units, of which 424 are refused, for 22 reasons. After step A it was 7,917, for 30; before it (2026-12-31) 46 compiled, with 12,992 of 109,803 units refused, for 58.
- **24 have nothing refused:** `apelao`, `bola-v1.0`, `bola-v1.1`, `kfm`, `kfm720`, `DivineBlair`, `DivineEliza`, `DivineHiryu`, `DivineJill`, `DivineJuli`, `DivineKFG`, `DivineKFM`, `DivineLilith`, `DivineMai`, `DivineMorrigan`, `DivinePoison`, `DivinePsy`, `DivineRobert`, `DivineRock`, `DivineSkullo`, `DivineTia`, `DivineYuka`, `Gambit` and `Haggar`. After step A it was the first five.
- **4 do not compile:**

| Character | Why |
|---|---|
| `testp-mary`, `testp-ryuri` | IKEMEN GO's own compiler refuses them too: `air.velocity: Invalid data: n` |
| `testp-shinobu` | its `.sff` is broken: the header is not one |
| `testp-guile` | the scope table refuses it: Projectile's `xaccel` three times and StateTypeSet's `value` |

## The reasons

*Basic* counts the characters that have the reason in a state below 200 (the negative ones too) or from 5000 to 5999: standing, walking, being hit. Those stop a fight early.

| Characters | Basic | Units | Reason |
|---|---|---|---|
| 15 | 0 | 94 | Projectile's `projhitanim` |
| 14 | 0 | 85 | Projectile's `projremanim` |
| 11 | 0 | 53 | Projectile's `projcancelanim` |
| 3 | 0 | 18 | Helper's `helpertype` other than normal |
| 3 | 0 | 12 | IsHelper with an argument |
| 3 | 0 | 9 | Projectile's `accel` |
| 3 | 2 | 53 | Var with an index that is not a constant |
| 3 | 1 | 6 | VarSet's `index` that is not a constant |
| 3 | 0 | 3 | Projectile's `supermovetime` |
| 2 | 1 | 4 | the expression form Discard: a value worked out and dropped |

Twelve more hold back one character each; the test prints them.

## The order proposed

Each step adds to those above it. *Whole* is a character with nothing refused; *basic whole*, one with nothing refused in the basic states. Both are out of the 47 that compile.

| Step | Whole | Basic whole | Units still refused |
|---|---|---|---|
| **A** | 5 | 35 | 7,917 |
| now, with **B**: AngleDraw, AngleSet, AngleAdd, Trans, EnvColor, ModifyExplod | 24 | 43 | 424 |
| **C** Projectile's parameters | 38 | 43 | 330 |
| forms of expressions | 43 | 46 | 254 |
| a helper of type player | 46 | 46 | 236 |
| what one character asks: StageVar, GameHeight, VictoryQuote, RemapPal | 47 | 47 | 0 |

**A was first**, because its units are in the states every fight goes through, and most are small: the triggers about the players, constants and distances, sound, ForceFeedback, GameMakeAnim and four small controllers. They took the basic states from 4 characters to 35. **B second**: ModifyExplod was the largest piece of all and the one that made characters whole, 5 to 24. It took the blow with `P` in its `hitflag` too, for its fights would have stopped on it. **C last**.

## What this count does not say

- **Compiling is not playing.** Bola v1.0 had nothing refused, and the first fights he ever played here found an error in the written code ([probe 85](../oracle/probes/p85-one-of-two.md)). So each of A, B and C should end with fights of the characters it freed against IKEMEN GO, run locally, as `TestKfmMatches` does for `kfm`.
- **The runtime has stops of its own**, which no count of the compiled units sees. The one known, a blow with `P` in its `hitflag` that meets a projectile (18 characters have one), came with B. What the fights still meet is in [probe 90](../oracle/probes/p90-fights.md).
- **A refused unit may never be reached**, and a *basic* state is a guess by number: a character can put anything in any state.
- It counts reasons, not work. ModifyExplod is one line in the table and much more to port than NumEnemy.
