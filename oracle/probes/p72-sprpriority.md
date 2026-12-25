# Probe 72: SprPriority, and which player is drawn in front

Milestone 1d's step 4: `SprPriority`, which `kfm` and most other characters use. The reading and the expectations were written before any run; the results
are at the end. IKEMEN GO's lines are v1.0.0's.

## What IKEMEN GO does, read

1. **SprPriority** (bytecode.go 9594-9614) sets the character's own `sprPriority` to `value`, and to 0 when none is given; the value is a whole number, so -1.9 is
   -1. It sets `layerNo` to `layerno` or 0 as well. In another's state it is still the character's own that is set.
2. A **Statedef**'s `sprpriority` (4911-4913) sets it on entering, before the state's controllers; without one it stays.
3. A **hit** (char.go 11011-11014) sets the striker's to the HitDef's `p1sprpriority` when it has one, and the one hit's to `p2sprpriority`, which is 0 when left out.
   `sprpriority` is an old name of `p1sprpriority`.
4. A round's start sets it to 0.
5. **It is read** by the drawing alone: a character's picture (12977), its afterimages (1527, 1562: 2 lower), an explod that is synchronised with it (2014, IKEMEN GO's own `syncparams`),
   the trigger `SprPriority` (bytecode.go 3501, IKEMEN GO's own) and Lua's `sprPriority()`. So for a MUGEN character nothing of its own logic reads it.
6. **The drawing** (anim.go 1372-1390) goes from the lowest to the highest. Between two that are equal the one added later is drawn first, so behind. They are added in the order the
   characters act in (14224), which is made at the start of a tick (13322-13379): one with move type A, then I, then H, and of two alike the lower id. So at one priority P1 is in front
   of P2, but for P2 attacking when P1 does not, from the tick after its move type is set.

## The fixture

`tests/synthetic-fixtures/vgspr` against itself, on its own stage, a fill colour. P1 stands 8 units to the left of the middle in palette 1, P2 8 to the right in palette
2, so that 8 units of each body are over the other. `var(1)`, the clock, is 1 on the tick state 1100 is entered, 140.

```bash
V='VG_CHARS=tests/synthetic-fixtures/vgspr VG_STCOMMON=<the common states>'
T=148,156,166,176,186,196,206,216,224,228,236,246,256,266,276
env $V VG_SHOT=$T bash oracle/run.sh <release> <run> oracle/probes/p72.input <out> -p1 vgspr/vgspr.def -p2 vgspr/vgspr.def -s chars/vgspr/stage.def -vgvars 1 -vgspr 1
env $V VG_ENGINE=<headless> bash oracle/run.sh <release> <run 2> oracle/probes/p72.input <out 2> (the same)
python oracle/probes/p72-check.py <out>/p72.trace <out>
```

## Expected

From the clock's value on, at the tick's end; the picture of tick N is the shot asked for on N + 1 (probe 31).

| Clock | What is done | P1 | P2 | In front | Picture of tick |
|---|---|---|---|---|---|
| 1 | both enter 1100, whose Statedef says 1 | 1 | 1 | P1 | 147 |
| 11 | P1: value 2 | 2 | 1 | P1 | 155 |
| 21 | P1: no value | 0 | 1 | P2 | 165 |
| 31 | P2: -1 | 0 | -1 | P1 | 175 |
| 41 | P1: -1.9 | -1 | -1 | P1 | 185 |
| 51 | P1: 7, then -3, on one tick | -3 | -1 | P2 | 195 |
| 61 | P1 enters 1200, whose Statedef says nothing | -3 | -1 | P2 | 205 |
| 71 | P1's hit, 5 and -2; P2 into P1's state 1300 | 5 | -2 | P1 | 215 |
| 81 | a hit with neither | 5 | 0 | P1 | 223 |
| 86 | P2, in P1's state: 6 | 5 | 6 | P2 | 227 |
| 91 | a hit, `sprpriority` -4 and 3 | -4 | 3 | P2 | 235 |
| 101 | both enter 1400, whose Statedef says 3 + 1 | 4 | 4 | P1 | 245 |
| 111 | P2's move type A | 4 | 4 | P2, from 112 | 255 |
| 121 | and I again | 4 | 4 | P1, from 122 | 265 |
| 131 | P2: 1 | 4 | 1 | P1 | 275 |

Least sure of: that a hit's two are set at the end of the very tick of the HitDef; and the equal ones, since IKEMEN GO's own comment there says "Place newer sprites first".
