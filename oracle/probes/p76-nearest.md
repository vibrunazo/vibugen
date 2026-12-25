# Probe 76: a read that is thrown away and still changes something

IKEMEN GO works out both sides of a `||` or `&&` inside one trigger line, though the left one may have decided. The generated code is to leave the right side out then. That is only
right for a read that changes nothing. This probe is for the ones that do.

## Read, not run (IKEMEN GO v1.0.0)

- `CharList.enemyNear` (char.go 14247-14340) keeps two lists for each player, the nearest enemies for P2 and for EnemyNear, in the order they had when first asked for. Both are
  emptied for everyone at the next read after a player moved in x or z, changed side, or its standby, disabled or KO flag changed (`enemyNearChanged`: char.go 4815-4827, 6815, 7473,
  7497, system.go 5991, bytecode.go 14645). A turn is not among them.
- P2's order depends on the reader's facing: an enemy behind counts 30 further (14299-14302). So a P2 read before a turn fixes the order for a read after it.
- EnemyNear's order does not: it compares distances without their sign (14316-14318). Everything else in its distance is a position, or the place a held player is measured at
  (`distX`, 8977-8998), so a turn cannot show whether an EnemyNear read was made. The lists can: the four-way check of the expressions compares them with IKEMEN GO's after every run.
- `Char.p2` also keeps the last P2 found (5136-5146), which `shouldFaceP2` uses when there is none (6541).
- Of the other triggers a MUGEN character can use, only `random` and `:=` write anything. Found by a script that goes through every opcode's case and the functions it calls, and
  read by hand where it named one. IKEMEN GO's own `ClsnOverlap`, `ProjClsnOverlap`, `DrawPal` and `SpriteVar` do too or may; vibugen has none of them.

## Set-up

`tests/synthetic-fixtures/vgnear`, one against two: P1 (56) at 0 or 1, facing right; P2 (57) at -60, behind it; P4 (58) at 70, before it. For P1's P2, facing right, P4 is at 70 and
P2 at 60 + 30; facing left, P2 is at 60 and P4 at 70 + 30. Each case is one tick: P1 moves by a pixel, reads something and throws it away, turns, reads P2Life (`var(10)` and up:
900 is P2's, 1000 P4's), and turns back. Its height then shows the count, 0 for P2 and -10 for P4, to a trace that writes no variables.

```bash
VG_STCOMMON=common/vibugen-common.cns VG_CHARS=tests/synthetic-fixtures/vgnear bash oracle/run.sh <release> <run folder> oracle/probes/p76.input <out> \
  -p1 vgnear/vgnear.def -p2 vgnear/vgnear.def -p4 vgnear/vgnear.def -tmode2 1 -s chars/vgnear/stage.def
```

on the headless build (`VG_ENGINE`) and on stock. `python oracle/probes/p76-check.py <out>/p76.trace` compares.

## Expected, written before the run

| Case | The clock | Thrown away, before the turn | `var(30)` and up | `var(10)` and up, after it |
|---|---|---|---|---|
| 0 | 11 | nothing | 0 | 900 |
| 1 | 21 | P2Dist x, right of a false && | 0 | 1000 |
| 2 | 31 | P2Life with arithmetic on it, right of a false && | 0 | 1000 |
| 3 | 41 | P2Dist x, right of a true \|\| | 1 | 1000 |
| 4 | 51 | P2Life with arithmetic on it, right of a true \|\| | 1 | 1000 |
| 5 | 61 | P2Name, right of a false && | 0 | 1000 |
| 6 | 71 | P2BodyDist x, under a ! | 0 | 1000 |
| 7 | 81 | P2Dist x on a line of its own, which a false line before it keeps from being read | 0 | 900 |
| 8 | 91 | EnemyNear, right of a false &&: its list is another | 0 | 900 |
| 9 | 101 | EnemyNear, kept in var(39); then EnemyNear is what is read for its count | 57 | 57 |

A generated form that left the P2 read out would give 900 in cases 1 to 6. Case 7 is the other way round: a false line keeps the lines after it from being read at all, so 1000 there
would be a read too many.

Least sure of: whether a simul team starts on the headless build with a command line, and the ids (56, 57, 58).

## Result (2026-12-25)

**Run**, stock and the headless build: every case as expected, and the 1,600 lines of the trace both write are the same. Which enemy P2 is after the turn depends on whether P2 was read
before it, though that read decided nothing (cases 1 to 6); a line that a false one keeps from being read leaves no trace (7); EnemyNear makes a list of its own (8) and a turn does not
change it (9).

The fixture was run twice. The first one read `p2, id` and `p2, pos x`, a redirect only IKEMEN GO has; this one reads P2Life in their place, as a MUGEN character would. Both came out
as expected in all ten cases. Not in order: the table and `p76-check.py` were to be changed to this fixture's 900 and 1000 before its run, and were changed after it. P1's heights, which
stock shows, were written before both runs and are the same in both.
