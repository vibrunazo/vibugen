# Probe 91: a partner who dies, more power than one's own maximum, and one search after another

Four things the review of step A (2027-01-01) planted wrong and no check caught. None was an error in the code. The fixture is probe 88's, `vgteam`, with five more controllers, so probe 88's three runs are made again with it.

## Read, not run (IKEMEN GO v1.0.0)

- **`NumEnemy`** and **`partner`** do not ask whether the player lives: `numEnemy` and `isEnemyOf` look at the side, standby and disabled (char.go 5674-5684, 5178-5198), `partner` at the place (5056-5082).
- **The power a match begins with** is held to the side's maximum when it is shared (system.go 4233-4246; char.go 3740), which for b and d is d's 4000, not b's 2500.
- **Two searches in one expression** are two searches: `p2dist x - 10 * (enemy, p2dist x)`.

## The run

`p91`: as `p88`, a and c against b and d, with `-p4.life 1 -p2.power 3500`. At 170 the one with one point of life, d, loses it.

## Expected

`p91-check.py`: b begins with 3500; after 170 d is dead, and a and c still count two enemies, b's partner is still d, and is not alive. The searches are compared with the runtime alone: fvar(16), fvar(17) and var(32) are in the trace.

## What came out (run, 2027-01-01)

All 47 checks agree, and probe 88's three runs, made again with the fixture as it is now, keep all of theirs (4,088, 2,126 and 180). Stock agrees on every `T`, `E` and `P` line. The run ends at 216, earlier than the page's input asks: stock's option that a side of people loses when one of them does is on, so d's death ends the round. The check first asked for a tick after that.
