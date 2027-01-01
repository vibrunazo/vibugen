# Probe 92: a blow with P in its hitflag meets a projectile

The first part of step B (docs/benchmark-count.md).

## Read, not run (IKEMEN GO v1.0.0, char.go 13775-13793)

For each projectile that is not one's own, with a hit left and a side its `affectteam` takes, and after its guard distance: when one has an attack out whose `hitflag` has `P`, whose `affectteam` takes the projectile's side, and whose Clsn1 meets the projectile's **Clsn2**, then

- with a `p1stateno` of 0 or more one goes there, and has no control;
- the projectile is cancelled whatever hits it has left, which its owner reads in `ProjCancelTime` (flagProjCancel, 2709-2718); with no `projcancelanim` it is gone on the next tick;
- the HitDef has met something (`hitdefContact`): with `hitonce` it is spent, else it goes on, and may still hit a player (12537-12542);
- no contact is counted for the blow (`MoveContact` stays 0);
- and that projectile does not hit one on this tick, whatever else it meets.

## The fixture

`tests/synthetic-fixtures/vgpblow`. Player 1 strikes at -60, his blow's box from -50 to 0; player 2 at 60 shoots, from 45, 3 a tick, a box of 10 each way. `vgpblowa` is a MUGEN 1.0 character on 320 units, `vgpblowb` MUGEN 1.1's on 640. `p92`: a is player 1; `p92x`: b is.

## Expected (`p92-check.py`)

The shot, made at 5, is 9 from the middle after 12 steps, so the boxes meet about tick 17; with nothing in its way its box reaches the body, whose edge is at -50, after 29, about 34.

| Case | From | What |
|---|---|---|
| A | 150 | cancelled at 16 to 18, gone the tick after, nobody hit, no contact counted |
| B | 230 | no Clsn2 on the shot: it passes, and hits at 33 to 36 |
| C | 310 | `p1stateno = 420`: player 1 is there, his control gone |
| D | 390 | a shot so fast and large that it meets the blow and the body on one tick: cancelled, and no hit |
| E | 470 | no `P`: as B |
| F | 550 | `P` with `affectteam = F`: as B |
| G | 630 | a shot of three hits is cancelled at once; the same blow, which reaches player 2 from 30 on, hits him |
| H | 710 | with `hitonce = 1` it does not: it is spent |
| I | 790 | a helper's blow cancels his own player's shot, both with `affectteam = B` |
| J | 870 | at 3 the state is no attack any more, its picture with the box still there: as B (atktmp, 12411) |

Least sure of: the exact ticks, and H.

## What came out (run, 2027-01-01)

All 48 checks agree in both runs, case J, added later, at its first, and stock agrees on every `T`, `E` and `P` line. The first run had 3 that did not, all from the fixture and none from what was read: state 420 set `ctrl = 0` itself and the control was never given before, so C could show nothing; and the helper of I stood so near that his player was in the blow's way. Both were corrected, and the expectation was left as it was.
