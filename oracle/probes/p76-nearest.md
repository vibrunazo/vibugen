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
P2 at 60 + 30; facing left, P2 is at 60 and P4 at 70 + 30. Each case is one tick: P1 moves by a pixel, reads something and throws it away, turns, reads P2 (`var(10)` and up), and
turns back. Its height then shows the count, 0 for P2 and -10 for P4, to a trace that writes no variables.

```bash
VG_STCOMMON=common/vibugen-common.cns VG_CHARS=tests/synthetic-fixtures/vgnear bash oracle/run.sh <release> <run folder> oracle/probes/p76.input <out> \
  -p1 vgnear/vgnear.def -p2 vgnear/vgnear.def -p4 vgnear/vgnear.def -tmode2 1 -s chars/vgnear/stage.def
```

on the headless build (`VG_ENGINE`) and on stock. `python oracle/probes/p76-check.py <out>/p76.trace` compares.

## Expected, written before the run

| Case | The clock | Thrown away, before the turn | `var(30)` and up | `var(10)` and up, after it |
|---|---|---|---|---|
| 0 | 11 | nothing | 0 | 57 |
| 1 | 21 | P2Dist x, right of a false && | 0 | 58 |
| 2 | 31 | P2 with arithmetic under it, right of a false && | 0 | 58 |
| 3 | 41 | P2Dist x, right of a true || | 1 | 58 |
| 4 | 51 | P2 with arithmetic under it, right of a true || | 1 | 58 |
| 5 | 61 | P2Name, right of a false && | 0 | 58 |
| 6 | 71 | P2BodyDist x, under a ! | 0 | 58 |
| 7 | 81 | P2Dist x on a line of its own, which a false line before it keeps from being read | 0 | 57 |
| 8 | 91 | EnemyNear, right of a false &&: its list is another | 0 | 57 |
| 9 | 101 | EnemyNear, kept in var(39); then EnemyNear is what is read for its count | 57 | 57 |

A generated form that left the P2 read out would give 57 in cases 1 to 6. Case 7 is the other way round: a false line keeps the lines after it from being read at all, so 58 there would
be a read too many.

Least sure of: whether a simul team starts on the headless build with a command line, and the ids (56, 57, 58).
