# Probe 33: Bola's golden image

Milestone 1a step 6's second golden image, after vggold's (probe 32, `p32-golden.md`, whose scripts this probe uses).
Bola is an SFF v1 character: PCX sprites, one palette shared by most of them, and its 12 `.act` palette files, which
IKEMEN GO lays over the SFF's (`Char.loadPalettes`). Its frames use palette entries far above vggold's 0 to 6.
IKEMEN GO v1.0.0, stock, draws Bola against Bola; its shots are compared first with p32-predict.py's prediction, then
with what vibugen's Godot runtime draws from the same trace.

## The run

Bola against Bola, nothing pressed (`p33.input`, 600 frames), P1 in palette 1 (`pal/bola1.act`), P2 in palette 2
(`pal/preto.act`), on its own stage (`tests/synthetic-fixtures/vgbolagold/stage.def`: no element, no shadow, no
reflection, the fill 40, 72, 56). Bola's intro runs from tick 0 to 199 (P1 in action 190; P2's helper flies across
until tick 90), the round starts on tick 312, and both then stand in action 0.

```bash
V='VG_CHARS=tests/synthetic-fixtures/vgbolagold'
T=156,166,176,186,196,321,328,335,342,349,356,363,370
env $V VG_SHOT=$T bash oracle/run.sh <release> <run> oracle/probes/p33.input <out> -p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -p1.color 1 -p2.color 2 -s chars/vgbolagold/stage.def
python oracle/probes/p32-predict.py <Bola's -assets folder> <out>/p33.trace 155,165,175,185,195,320,327,334,341,348,355,362,369 <prediction folder>
python oracle/probes/p32-check.py <prediction folder> 'predict-{N}.png' <out> 'p33-shot-{N1}.png' <prediction folder> <ticks> --rows 280-639
```

Ticks 155 to 195 show P1's intro (action 190, elements 18 to 22) beside P2 standing; ticks 320 to 369 show both
standing, one tick in each of P1's elements 1 to 8. No explod and no helper is on any of them.

**The band.** Bola does not turn the fight screen off (vggold asserts `nobardisplay`; Bola's files are not changed
here), so its shots hold the release's bars and texts. What is compared and committed is the band of screen rows 280
to 639 across the fight area (960x360), which the prediction says holds Bola's art and the fill only: the claim is
proved by pixels, every pixel of the band equal to the prediction's.

## Expectations, written before the shots (2026-12-11)

A trace of the run without shots gave the positions, actions and elements:

1. The run's `T` and `E` lines equal those of the run without shots.
2. **Placement**, in the crop's columns and the screen's rows (each sprite 100x100, drawn 300x300):

| Tick | P1 | P2 (mirrored by its facing) |
|---|---|---|
| 155 | 190,4 at columns 135 to 434, rows 303 to 602 | 0,1 at columns 540 to 839, rows 303 to 602 |
| 165 | 190,3 at 135 to 434 | 0,2 at 540 to 839 |
| 175 | 190,2 at 120 to 419 | 0,4 |
| 185 | 190,1 at 120 to 419 | 0,3 |
| 195 | 190,0 at 120 to 419 | 0,1 |
| 320 | 0,2 at 120 to 419 | 0,0 |
| 327 | 0,1 | 0,1 |
| 334 | 0,0 | 0,2 |
| 341 | 0,1 | 0,3 |
| 348 | 0,2 | 0,4 |
| 355 | 0,3 | 0,3 |
| 362 | 0,4 | 0,2 |
| 369 | 0,3 | 0,1 |

3. **Palettes** [read]: at the round's start IKEMEN GO remaps palette 1,1 to 1,palno and, for SFF v1, the palettes
   of sprites 0,0 and 9000,0 with it (system.go 2528, char.go 9377-9467). The sprites drawn here have sprite 0,0's
   palette, so P1 draws the bank's row 2 (`bola1.act`) and P2 row 3 (`preto.act`). Their pixels use 189 distinct
   palette entries, from 0 to 255, 188 of them above 6.
4. **Colours**: every pixel of the band as the prediction computes it. Every draw is opaque: no AIR frame here blends.
5. **The band** holds nothing of the fight screen: no pixel of it differs from the prediction.

## The tolerance, stated before measuring

0 in every channel of every pixel of the band, IKEMEN GO's against the prediction, and Godot's against IKEMEN GO's
under both renderers: the band has no blended pixel, and probe 32 found opaque pixels exact everywhere.

## Result, IKEMEN GO against the prediction (run 2026-12-11, stock IKEMEN GO v1.0.0)

**First, the prediction was wrong on the fill, by a fault of its script.** p32-predict.py carried vggold's fill (64,
96, 128) as a constant, and Bola's stage fills with (40, 72, 56): every fill pixel of the band was 72 off on every
tick, while every sprite pixel was exact. The fill is now the script's `--fill`, the stage's `bgclearcolor`; probe
32's prediction, run again, is still exact.

**Then every expectation held, every pixel exact.** The committed band (`p33/gold-N.png`, screen rows 280 to 639 of
the fight area, from the shot asked for on N + 1) and the run's trace (`p33/p33.trace`):

1. **Held.** The 1,890 `T` and `E` lines equal the run's without shots.
2. **Held.** The placements: every sprite pixel where the table puts it, P2 mirrored by its facing.
3. **Held.** P1 in `bola1.act`, P2 in `preto.act`: the SFF v1 remap at the round's start.
4. **Held, exactly.** `p32-check.py --exact --rows 280-639`, all 13 ticks: the fill (263,151 to 284,409 pixels a
   tick) and the opaque pixels (61,191 to 82,449, 191 to 202 colour pairs a tick) differ by 0.
5. **Held.** The band holds nothing of the fight screen: every pixel of it is the prediction's.

The comparison can fail. Planted in the prediction, each against the shots, failing all 13 ticks:
- the round's remap left out, so sprites draw the SFF's own palette;
- the players' palettes swapped.

## Result, Godot against IKEMEN GO (run 2026-12-11, Godot 4.7.2, `TestGoldenImage`)

Bola baked by the baker (one 2048x1270 index atlas; the 14-row palette bank: its SFF's 2 palettes and its 12 `.act`
files), each tick drawn by `harness/golden.gd` from the prediction's draw list (the bank's row 2 for P1, 3 for P2),
captured at 1280x720, the band compared with IKEMEN GO's committed shots:

- **Compatibility and Forward+: exact.** All 13 ticks, every pixel of the band, in both renderers: the fill and the
  opaque pixels (191 to 202 colour pairs a tick) differ by 0. With no blended pixel, Compatibility's one level of
  probe 32 does not arise.
- The palette lookup is now checked on 189 of the 256 entries, 188 of them above vggold's 6, and an SFF v1
  character's palettes through the baker: the `.act` files laid over the SFF's, and the round's remap of sprite
  0,0's palette, which the prediction (the draw list) takes, not the runtime: `RemapPal` is not ported yet.

The Godot comparison can fail on Bola too (`golden_plants.py`, Compatibility; ticks past the tolerance, vggold's of 11
then Bola's of 13):
- the palette lookup one entry on: 11, 13;
- entry 0 opaque: 7, 13;
- the palette rows swapped: 11, 13;
- the atlas rectangle one texel right: 11, 13;
- the pass's alpha left out, the darkening off, add drawn as mix, subtract drawn as add, the vertical flip left out:
  vggold's ticks only (4, 4, 7, 1, 2), since no frame of Bola's here blends or flips vertically.
