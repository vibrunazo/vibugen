# Probe 32: vggold's golden image

Milestone 1a step 6's golden image, the first of two (Bola's is the second). IKEMEN GO v1.0.0, stock (the headless
build draws nothing), draws vggold's golden state; its screenshots, cropped to the fight area (columns 160 to 1119 of
1280, probe 31), are compared first with a prediction computed from IKEMEN GO's source, then with what vibugen's Godot
runtime draws from the same trace. The comparison against the prediction separates a misreading of IKEMEN GO from a
difference of Godot's.

## The run

vggold with y held by both players (`p32.input`): from tick 140, when the round starts, both are in state 1100. P1
stands at x -8 facing right (sprite 0,0, opaque, palette 1,1); P2 stands at x 8 facing left, drawn over P1 (sprite
priority 1 against 0), in action 1100, whose ten frames of ten ticks each step through the blend modes an AIR frame
can give (none; A; A1; S; AS128D128; AS200D60), the flips with offsets (H; V; HV with A) and the disc with AS64D192,
in palette 1,2. The camera stays at 0, 0. The stage is vggold's own: no element, the fill (64, 96, 128).

```bash
V='VG_CHARS=tests/synthetic-fixtures/vggold'
T=146,151,156,166,176,186,196,206,216,226,236
env $V VG_SHOT=$T bash oracle/run.sh <release> <run> oracle/probes/p32.input <out> -p1 vggold/vggold.def -p2 vggold/vggold.def -s chars/vggold/stage.def
python oracle/probes/p32-predict.py <vggold's -assets folder> <out>/p32.trace 145,150,155,165,175,185,195,205,215,225,235 <prediction folder>
```

The image of tick N is the shot asked for on tick N + 1 (probe 31). Ticks 145, 155, ..., 235 are one in the middle of
each of the ten elements (145 is the first tick whose shot holds nothing of the round's announcement); tick 150 is
the first tick of element 2, a measurement of which element a shot shows at a boundary.

## Expectations, written before the shots (2026-12-11)

From IKEMEN GO's source [read] and probe 31 [run]; the prediction script, `p32-predict.py`, says where each comes from.
A trace of the run without shots (the same command without `VG_SHOT`) gave the positions, actions and elements:

1. The run's `T` and `E` lines equal those of the run without shots (as in probe 31).
2. **Placement**, in the crop's columns (0 to 959) and the screen's rows: P1's body at columns 420 to 491, rows 411
   to 602, on every tick. P2's attack sprite (64x64, axis 12,63), mirrored by its facing, at columns 348 to 539, rows
   411 to 602, on ticks 145 to 195. A flip mirrors a sprite about its axis point, a pixel edge, not a pixel's centre;
   the AIR offset is mirrored with it. So element 7 (H, offset 5,-10) is P2 unmirrored at columns 453 to 644, rows 381
   to 572; element 8 (V, offset -3,4) mirrored both ways at columns 357 to 548 from row 609 down, past the screen's
   foot; element 9 (HV, A) mirrored vertically only, at columns 468 to 659 from row 597 down; element 10, the disc
   (12x12, axis 6,6, offset 20,-30), mirrored at columns 426 to 461, rows 492 to 527.
3. **Draw order**: P2 over P1.
4. **The element at a boundary**: tick 150's shot shows element 2, the element the trace gives for tick 150 (read:
   the animation's update sets the drawn element to the current one before the draw). Least sure of the ten.
5. **Colours**: every pixel as `p32-predict.py` computes it: the palette's colour, each pass blended in as the GL
   blend IKEMEN GO sets for it (renderWithBlending, for an indexed sprite, PalFX neutral), rounded to the nearest
   1/255 after each pass. Palette entry 0 is transparent.

The prediction's regions, by tick: the fill, pixels only opaque draws wrote, pixels a blended draw wrote:

| Tick | Element | Opaque | Blended | Blended pixels by mode, and how many of them have no channel clamped at 0 or 255 |
|---|---|---|---|---|
| 145 | 1, none | 24,768 | 0 | |
| 150 | 2, A | 8,064 | 16,704 | add: 2,880 not clamped |
| 155 | 2, A | 8,064 | 16,704 | add: 2,880 |
| 165 | 3, A1 | 8,064 | 16,704 | add 255/128: 2,934 |
| 175 | 4, S | 8,064 | 16,704 | sub: 2,160 |
| 185 | 5, AS128D128 | 8,064 | 16,704 | add 128/127: all 16,704 |
| 195 | 6, AS200D60 | 8,064 | 16,704 | add 200/60: all 16,704 |
| 205 | 7, H | 24,210 | 0 | |
| 215 | 8, V | 22,176 | 0 | |
| 225 | 9, HV A | 13,680 | 10,656 | add: 1,395 |
| 235 | 10, AS64D192 | 12,816 | 1,008 | add 64/192: all 1,008 |

A clamped channel cannot show an error in a blend's factors; each mode keeps at least 1,008 pixels that can.

## The tolerance, stated before measuring

Per channel, in each region of the crop:

- **The fill and opaque pixels: 0.** IKEMEN GO's against the prediction, and Godot's against IKEMEN GO's. Probe 31
  found IKEMEN GO's opaque pixels exactly the palette's colours and the Godot capture exact.
- **Blended pixels: at most 1.** Each pass ends in the 8-bit framebuffer, and a GPU's blend may round its last bit
  otherwise than to nearest. Measured in Godot alone before this page [run]: flat colours through each blend (mix,
  add, reverse subtract, and mix with colour 0 for the darkening pass), 42 cases a blend over the fill, against the
  formulas rounded to nearest: Forward+ 0 of 168 differ; Compatibility 35 of 168 by 1 in a channel, none by more.
- **Anything more fails.** The report gives, per tick and region, how many pixels differ by 0, by 1 and by more, and
  the largest difference; a difference image only where those flag something.

The Godot side runs under the Compatibility renderer, OpenGL 3 as IKEMEN GO's is, first; Forward+ is measured beside
it and reported, not judged.

**What the tolerance hides.** A difference of 1 in a blended pixel can be an error the tolerance accepts: IKEMEN GO's
`src + dst = 256` adjustment (AS128D128's destination 127, not 128) moves a channel by at most 1, and so would an alpha
off by one in 255. Both are unchecked here.

**What needs what.** The shots need stock IKEMEN GO and a display; the Godot capture needs a GPU renderer (the kit's
`capture`). The committed shots and trace let the comparison run without IKEMEN GO; it still needs the GPU.

## Result, IKEMEN GO against the prediction (run 2026-12-11, stock IKEMEN GO v1.0.0, pin `4d67cd048c48cf16`)

**Every expectation held, every pixel exact.** The committed shots (`p32/gold-N.png`, the fight area of the shot asked
for on N + 1) and the run's trace (`p32/p32.trace`):

1. **Held.** The 900 `T` and `E` lines equal the run's without shots.
2. **Held.** Placement, the flips (about the axis point, offsets mirrored with them) and the V-flipped frames hanging
   past the screen's foot: every pixel where the prediction puts it.
3. **Held.** P2 over P1.
4. **Held.** Tick 150's shot shows element 2.
5. **Held, exactly.** `p32-check.py`, the prediction against the shots, all 11 ticks: the fill (666,432 to 677,376
   pixels a tick), the opaque pixels (8,064 to 24,768) and the blended ones (1,008 to 16,704) differ by 0 in every
   channel. The tolerance of 1 for blended pixels was not used.

The comparison can fail. Errors planted in the prediction, each run against the shots:
- the flip about a pixel's centre: 9 ticks past the tolerance;
- element 1 drawn on tick 150: that tick;
- each pass rounded down, not to nearest: 2 ticks;
- P1 drawn over P2: 10 ticks.

`src + dst = 256` left unadjusted (AS128D128's destination 128, not 127) changes no pixel of tick 185: that
adjustment stays unchecked.

`oracle/probes/p32-check.py <prediction> 'predict-{N}.png' oracle/probes/p32 'gold-{N}.png' <prediction> <ticks>` runs
the comparison from the committed files.

## Result, Godot against IKEMEN GO (run 2026-12-11, Godot 4.7.2, `TestGoldenImage`)

vggold baked by the baker (`EmitAssets`: one 128x66 index atlas, the 2-row palette bank, `.import` files written,
imported by the kit), each tick drawn by `harness/golden.gd` from the prediction's draw list with the runtime's
`rendering/blend.gd` (its passes and materials) and `palette_palfx_*.gdshader`, captured at 1280x720
(`kit.py capture scene --full-res`), the fight area compared with IKEMEN GO's committed shots (`p32-check.py`). (Since
the kit's several shots in one launch, `TestGoldenImage` takes every tick of probes 32 and 33 in one launch for each
renderer, each shot on its own frame, and requires the last shot, captured again alone, to be the same file byte for
byte; the results below are unchanged by it.)

**Compatibility renderer (judged): within the tolerance on all 11 ticks.** The fill and the opaque pixels differ by
0 on every tick. Blended pixels differ by 0 on 9 of the 11 ticks, and by at most 1 on the two of the two-pass modes:

| Tick | Mode | Blended pixels | Differ by 0 | By 1 | By more |
|---|---|---|---|---|---|
| 165 | A1 (add 255/128: a darkening pass, then an add) | 16,704 | 12,231 | 4,473 | 0 |
| 195 | AS200D60 (add 200/60: the same two passes) | 16,704 | 2,610 | 14,094 | 0 |

The other blended ticks (A at 150, 155 and 225, S at 175, AS128D128 at 185, AS64D192 at 235: one pass, or two with a
darkening the GPU rounds as IKEMEN GO's does) are exact.

In distinct values: each sprite pixel is a 3x3 block and the art draws 7 colours of a palette (indices 0 to 6), so a
tick's regions hold few colour pairs (IKEMEN GO's, Godot's): the fill 1, the opaque pixels 3 to 7, the blended ones 2
to 10. The off-by-1 pixels are 3 of tick 165's 10 pairs and 7 of tick 195's 10.

The device: Compatibility ran on OpenGL 3.3 itself (NVIDIA 616.92, GeForce RTX 5060 Ti, the GPU IKEMEN GO ran on),
Forward+ on Vulkan 1.4 on the same GPU. These numbers are one machine's.

**Forward+: exact.** Measured first, and judged now (the orchestrator's ruling): the test holds Forward+ to 0 in every
region (`p32-check.py --exact`, which a blended pixel one level off fails) and Compatibility to the tolerance above;
IKEMEN GO's shot is the reference for both. Every pixel of every tick differs by 0, the two-pass modes included, as
the flat colours measured before this page predicted (Forward+ 0 of 168, Compatibility 35 of 168 by 1).

The comparison can fail (`runtimes/godot/harness/golden_plants.py`, each plant on a copy of the runtime or the
harness, the Compatibility renderer): 9 of 9 plants take ticks past the tolerance:
- the palette lookup one entry on: 11 ticks;
- entry 0 opaque: 7;
- the pass's alpha left out: 4;
- the darkening pass not darkening: 4;
- the add pass drawn with the mix shader: 7;
- the subtract pass drawn with the add shader: 1;
- the palette rows swapped: 11;
- the atlas rectangle one texel right: 11;
- the vertical flip left out: 2.

The swap check's four swaps of the pass-to-shader table each fail the golden image; the blend's other eleven fail the
blend cases first.

**What this does not check.**
- PalFX: with it neutral, no line of the shader's hue, invertall, colour, add or mul, or the tint, can fail the golden
  image. The GLSL math stays unchecked until 1d's golden image with PalFX; `getFinalPalFx` through the harness comes
  next.
- The placement: Godot draws where the prediction puts each sprite, so placement is checked only on IKEMEN GO's side,
  against the prediction.
- SubAdd and IKEMEN GO's partial subtraction (`SS`, an IKEMEN GO syntax) draw nothing here: SubAdd stops by name; the
  partial subtraction is ported and checked by the blend cases only.
- True-colour sprites: not baked.

**Probe 31's run without keys is unchanged** by vggold's new state [run]: its 900 `T` and `E` lines with vggold as it
was before this probe (commit d182ab9's parent) and as it is now are equal.

The palette lookup is checked for entries 0 to 6 only, the ones vggold's art draws: entries 7 to 255 wait for Bola.

Next, after this stop: Bola's golden image (SFF v1, its `.act` palettes), and `getFinalPalFx` through the harness.
