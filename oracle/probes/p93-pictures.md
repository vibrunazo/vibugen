# Probe 93: AngleSet, AngleAdd, AngleDraw, Trans and EnvColor

The second part of step B (docs/benchmark-count.md). They change only what is drawn: nothing a MUGEN character's trigger or a collision reads comes from them (the triggers that do, and the turning of boxes, `clsnAngle`, are IKEMEN GO's own).

## Read, not run (IKEMEN GO v1.0.0)

- **`AngleSet`** sets the angle, 0 without `value`; **`AngleAdd`** adds to it, with no bound (bytecode.go 10702-10764). It stays until it is set again, in whatever state.
- **`AngleDraw`** has the picture turned on this tick, by its `value` when it has one, which then stays; `scale` multiplies what the tick's other AngleDraws gave, and one number leaves the height (10665-10700).
- **`Trans`** sets the blend and the two alphas, each held to 0 to 255, for this tick; the last one counts (10556-10610). A MUGEN character cannot give `sub` an alpha (compiler.go 6391-6520).
- The turning, the size and the blend are forgotten as each tick begins, in a hit pause too, but for a character from before MUGEN 1.0, who keeps them through it (char.go 11847-11861). In a Pause nobody's tick begins, so all keep them.
- **`EnvColor`** covers the screen with a colour for `time` ticks, 1 without it, white without `value`; the numbers are kept as written. The time goes down as a tick begins, before the characters run, in a Pause too; below 0 it never ends but by another EnvColor (10801-10829; system.go 2832). Behind it is the stage, and every character, unless `under`; what is in front of the characters (layer 1, `ontop`) is drawn over it (3757-3776).

## The fixture and the headless build

`tests/synthetic-fixtures/vgpic`: `vgpica` of MUGEN 1.1 and `vgpicc` from before 1.0, on 320 units, `vgpicb` an IKEMEN GO character on 640. Both players do the same.

The headless build's observer writes three more kinds of line: `D`, a character's turning, size and blend, when a controller has changed them; `Q`, all that is kept of an explod; `N`, EnvColor. It is checked against stock on the lines both write.

| Run | Who |
|---|---|
| `p93` | a against b |
| `p93x` | b against a |
| `p93c` | c against a |

## Expected

`p93-check.py` holds every value. Least sure of: on which tick a hit's pause begins for the one hit, which the check leaves out.

## What came out (run, 2027-01-01)

All 348 checks of this page and probe 94's agree in each of the three runs, and stock agrees on every `T`, `E` and `P` line. Two things were wrong before that:

- **One expectation.** The character from before MUGEN 1.0 was expected to stay turned in the pause of a blow he takes, as in that of his own. He does not: `hitPause()` (char.go 9281) is the pause of the one who hits; the one who is hit shakes, and his tick begins as any other. The check was corrected.
- **The fixture.** Players 1 and 2 stood the wrong way round for a blow that reaches, and probe 94's controllers had all landed in state 510, so player 1 made no explod.
