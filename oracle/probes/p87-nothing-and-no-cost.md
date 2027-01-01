# Probe 87: PlayerIDExist of nothing, and a blow that costs nothing

The review planted eleven errors in what probe 84 checks (2026-12-31). Two places were caught by nothing it ran: what `PlayerIDExist` says of a value that is not there, and that `nojugglecheck` still sets the blow's cost back to 0.

**Read.** `PlayerIDExist` of an undefined value is undefined (system.go 1666-1669, bytecode.go 2315-2316), and `!` keeps undefined, which a variable takes as 0 and a trigger as false. With a 0 in its place `!` would give 1. The points for a blow on one who falls are taken only without `nojugglecheck`, but the character's cost is 0 after it either way (char.go 11655-11670). So a second blow from the same state costs nothing, whatever the first was.

## The fixture

`vghshotc` in `tests/synthetic-fixtures/vghshot`, against itself. Written for this.

## Expected

`p87-check.py` holds it. Written before any run.

| At 150 | Value |
|---|---|
| `!playeridexist(999999)`; of `id`; of `enemy, id` | 1; 0; 0 |
| `!playeridexist(enemy(5), id)`: there is no such enemy | 0 |
| `ifelse(playeridexist(enemy(5), id), 1, 2)` | 2 |
| a VarSet under the trigger `!playeridexist(enemy(5), id)` | not run |

From 200 player 1 strikes player 2, who has 15 points:

| State, `juggle` | Blow | Expected |
|---|---|---|
| 600, 0 | 30, throws up | lands, 970 left |
| 601, 10 | 31, with `nojugglecheck` | lands and takes no point, 939 |
| 601 | 32, without it, six ticks of the state later | lands and takes none, for the cost is 0 by now, 907 |
| 602, 11 | 33 | lands, 874: 15 were left. If the second blow of 601 had cost its 10, this one would not |
| 603, 5 | 34 | does not land: 4 are left |

## Run (2027-01-01)

IKEMEN GO is as expected: 14 checks, 0 differ; stock equal on 960 lines. `TestHelperShotProbe`'s `p87`: 0 differ in the three forms. The review's three errors, planted again, are caught: `PlayerIDExist` of nothing read as 0 in the written code and in the interpreter, and the cost kept under `nojugglecheck`.
