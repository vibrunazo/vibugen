# Probe 7: is a character's world X exact through stock Lua?

Section 13: "is world X exact through Lua?" Lua gives `posX()` as `pos[0] - cam.Pos[0]` (a 32-bit subtraction,
script.go) and `cameraPosX()` as `cam.Pos[0]`. The trace writes both with 9 significant digits. The question is
whether `posX + camx`, rounded to 32 bits, gives back the position the engine holds. A position I can predict
from the stage's numbers alone, away from 0, tests that.

## Set-up

The pin, vibugen's stage (`boundleft = -100`, `screenleft = 15`, `localcoord = 320, 240`, no sprites, so no
background offset), `p7-edge.input`. Both players hold left from tick 315: P1 walks back, P2 walks forward, until P1
is held at the left edge.

## Expected, written before the run

Read in camera.go and system.go:
- The camera's centre stops at `boundleft` (`minLeft = boundleft - halfWidth` is its screen's left edge).
- A character is clamped at `xmin = ScreenPos + Offset + screenleft` (`xScreenBound`, char.go). Here
  `ScreenPos = Pos - halfWidth / Scale`.
- `edgeWidth` is 0 unless a `Width` controller sets an edge, which Bola's walking states do not.

Taking `halfWidth` as 160 stage units (the stage's 320 wide localcoord at scale 1), and no background offset:

1. Once P1 is held at the edge, `camx` is exactly -100 and stays there.
2. P1's `posx` is exactly -145, and `posx + camx` is exactly -245 = -100 - 160 + 15, the edge.
3. Both values are exact in the trace: the 9-digit floats read back as -145 and -100 with nothing after the point.

If 1 and 2 are off by a constant factor, my assumption about `halfWidth`'s units is wrong, not the exactness.

## Result (run 2026-12-10)

**All three held.** P1 walked back at 1.8 a tick and reached the edge on tick 412:

- `camx` is exactly -100 from then on, and below -100 on no tick of the run.
- P1's `posx` is exactly -145 from tick 412, so `posx + camx` is exactly -245, the predicted edge.
- P2, pushing against P1, rests at `posx` -85, so at -185: P1's position plus the two ground widths of 30.

So world X is exact through Lua where the camera rests on an integer bound: there `pos - cam` cannot round. While the
camera moves, `cam.Pos` takes non-integer values, and the 32-bit subtraction behind `posX()` can round. This probe
does not show that it never does. S2, which reads the engine's own state, should trace `pos[0]` directly and settle
it.

The trace is committed as `traces/p7-edge.trace` (Bola, vibugen's stage).
