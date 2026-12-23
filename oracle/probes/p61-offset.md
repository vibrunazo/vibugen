# Probe 61: the controller Offset

The first item of Milestone 1c's guard step. Bola's states 220 and 250 stop the arena by name on `Offset`. The reading
and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are at v1.0.0.

## What IKEMEN GO does, read

1. **The controller** (bytecode.go 11632-11649): `x` and `y`, each evaluated and stored alone, times the character's
   `localscl`. So a controller with only `x` keeps the `y` another one set on the same tick. `redirectid` is IKEMEN GO's
   own.
2. **Where it goes** (char.go 10141-10147): `offsetX` is `draw.offset`'s x times the facing, plus the offset over
   `localscl`; `offsetY` the same without the facing. So **the offset is the screen's, not the character's**: `x = -40`
   is to the left whichever way the character faces. Bola's own line multiplies by `facing` for that reason.
3. **How long** (11849-11855): `actionPrepare` empties it at the start of each tick, in a hit pause too, **unless the
   state owner is a character older than MUGEN 1.0 in a hit pause**. Bola is one (`mugenversion = 04,14,2001`). Nothing
   else empties it, a new round included (its first tick does).
4. **Who reads `offsetX` and `offsetY`**:
   - the collision of two boxes, `clsnCheck` (10509-10516): a hit, for the attacker and the getter, and **player push**,
     which asks for the two Clsn2 boxes to meet (14000);
   - a projectile's boxes against a character's (10379): the Projectile step;
   - an explod's place: made at a player (1773) and bound to one (1990), a spark among them;
   - the character's picture (12887) and the debug boxes (12681);
   - the ground of its shadow and reflection (13064, 13115);
   - the trigger `Offset` (bytecode.go 3556), IKEMEN GO's own.

## The fixture

`vgoffset`, P1 at -70 facing right, P2 at 70 facing left, no key. A body's box is 12 to each side and 64 high. Three
attacks: the short one reaches 100 forward, to 30, 28 short of P2's box; the long one 160, to 90; the high one 100, at
130 to 140 over the ground, 66 over P2's head. No hit moves anybody (velocity 0). P1 has a case every sixty ticks. A
HitDef is active from its state's first tick for thirty ticks.

| Case | Tick | What | Lands, a 1.0 character | An older one |
|---|---|---|---|---|
| a | 200 | short, no offset | no | no |
| b | 260 | short, `x = 40` | on 260 | on 260 |
| c | 320 | long, `x = -120` | no | no |
| d | 380 | short; P2 sets `x = -40` | on 380 | on 380 |
| e | 440 | short; P2 sets `x = -80` | on 440 | on 440 |
| f | 500 | high; one controller `x = 40`, a second `y = 80` | on 500 | on 500 |
| g | 560 | short; `x = 40` on the state's time 0 alone, HitDef from time 3 | no | no |
| h | 620 | long, hit pause 40; `x = 40` on time 0. P2's short attack on 640, for 6 ticks | P1's on 620; P2's no | P1's on 620, **P2's on 640** |
| i | 680 | as h, `x = 40` once, on 690, in the hit pause | P1's on 680; P2's no | P1's on 680, **P2's on 700** |
| j | 740 | as h, `x = 40` on every tick of the hit pause | P1's on 740, P2's on 760 | the same |
| k | 800 | as h, hit pause 10, so over by 820 | P1's on 800; P2's no | the same |
| l | 860 | P1 moves to 60, 10 from P2; `x = -60` for ten ticks | see below | the same |

**Run p61**, `vgoffset` (1.0) against itself: each hit takes 10. P2 ends at 920 (eight hits: b, d, e, f, h, i, j, k), P1
at 990 (j).

**Run p61o**, `vgoffset09` (04,14,2001) against itself: P2 at 920, P1 at 970 (h, i, j).

**Run p61w**, `vgoffset` against `vgoffset640` as P2, whose boxes and offsets are half the world's: its box is 6 to each
side and 32 high, its short attack reaches 50.
- d misses: `x = -40` is 20 on the screen, so its box is at 44 to 56 and P1's ends at 30. An offset stored without its
  `localscl` would be 40 on the screen, and land.
- e lands: `x = -80` is 40, 24 to 36. Read without dividing by `localscl` it would be 20, and miss.
- f misses: 60 to 50 over the ground is over a box 32 high.
- P2's attacks reach 20, short of P1's box even with its offset (-42 to -18): none lands.
- P2 ends at 940 (b, e, h, i, j, k), P1 at 1000.

**l, the push.** P1 stands at 60 from tick 860, inside P2's size box, which would push them apart at once. While its
offset holds its Clsn2 box at -12 to 12, they do not meet, and both stay: 60 and 70 on 860 to 869. On 870 the offset is
gone, and the push parts them by their size boxes' fronts, 16 and 16, so 32 apart (16 and 8, so 24, in p61w).

**The shots**, stock, each asked for one tick later (probe 31), computed by `p61-predict.py` from the places below, with
no trace. Tolerance 0: every pixel is the fill or opaque.

| Run | Tick | What it shows | Opaque pixels |
|---|---|---|---|
| p61 | 265 | b: P1 drawn at -30; its spark, `S9001`, at 104, -40, 40 past the place it has with no offset (64) | 47,232 |
| p61 | 625 | h, in the hit pause: P1 drawn at -70 | 30,528 |
| p61o | 625 | h, in the hit pause: P1 drawn at -30, its offset still there | 30,528 |

**Least sure**: the ticks of l, and whether the push takes one tick.

The commands: `VG_CHARS=tests/synthetic-fixtures/vgoffset`, `-s chars/vgoffset/stage.def`; the headless arms with
`VG_STCOMMON=common/vibugen-common.cns`, the stock ones with `VG_SHOT=266,626` (p61) and `VG_SHOT=626` (p61o).

## Results, run

Stock and headless, all six runs:

- Every case landed or missed as the table says, on its tick: P2 hit on 260, 380, 440, 500, 620, 680, 740 and 800 in
  p61 and p61o, on 260, 440, 620, 680, 740 and 800 in p61w; P1 on 760 in p61, on 640, 700 and 760 in p61o, never in
  p61w. The lives at the end: 920 and 990, 920 and 970, 940 and 1000.
- l: 60 and 70 to 869; on 870 P1 is at 49 and P2 at 81, 32 apart, in one tick. In p61w 53 and 77 of the world's, 24
  apart (P2's own number is 154).
- Stock against headless: 0 of 2,880 T, E and P lines differ in each run.
- The headless build's X lines: P1's 9001 on 260 to 277 in each run, 18 ticks.
- The three shots equal their predictions exactly (`p32-check.py --exact`), 47,232, 30,528 and 30,528 opaque pixels. The
  shot of p61o against p61's prediction, the picture without the offset, differs in 31,590 pixels.

The traces in `traces/p61-tev.trace`, `p61o-tev.trace` and `p61w-tev.trace` are the headless runs', whole.

**The runtime** (`TestOffsetProbe`) equals them in its three forms, and b's spark stands where the shot has it. It draws no
picture there: the arena's smoke test checks that the picture moves.

## What is not checked here

- The rounding of the offset over `localscl` before the sum: every scale here and in the function cases is a power of
  two, where the quotient is exact. Read only.
- A projectile's boxes, the shadow, the reflection and the trigger `Offset`: not ported.
- MUGEN itself. Elecbyte's documentation speaks of the drawing alone (`docs/ikemen-vs-mugen.md`).
