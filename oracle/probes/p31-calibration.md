# Probe 31: calibrating the golden image

Step 6's golden-image test compares the Godot runtime's drawing of a character with an IKEMEN GO screenshot of the
same tick. Before any comparison, this probe measures how IKEMEN GO's screenshot maps the stage onto the screen and
which tick it shows, proves what else is drawn besides the players, and checks that the Godot capture gives back
exactly what was drawn. Everything below the "Expected" heading was written before the first run.

## Set-up

`vggold` (`tests/synthetic-fixtures/vggold`) on both sides: the clean-room art of `compiler/fixtures` (SFF v2.00,
RLE8), the standing body (sprite 0,0: 24x64, axis 12,63) in palette 1,1 for P1 and 1,2 for P2. Once the round starts
P1 walks forward one unit a tick and P2 stands; neither has control. Its state -2 asserts `nobardisplay` every tick,
and `invisible` while the player holds x. Its own stage, `stage.def` in its folder (selected with `-s`), is the
pinned stage's with `bgclearcolor = 64, 96, 128` and nothing to draw.

Run A presses nothing (`p31a.input`); run B is run A with x held by both players throughout (`p31b.input`). Both
take screenshots on ticks 0, 30, 100, 139, 140, 141, 150, 151, 152 and 180 through the per-run hook `VG_SHOT`
(`oracle/driver/shot.lua`, added to that run's copy of the configuration; `oracle/run.sh`). Run A is made again
without `VG_SHOT`.

```bash
V='VG_CHARS=tests/synthetic-fixtures/vggold'
T=0,30,100,139,140,141,150,151,152,180
env $V bash oracle/run.sh <release> <run> oracle/probes/p31a.input <out A0> -p1 vggold/vggold.def -p2 vggold/vggold.def -s chars/vggold/stage.def
env $V VG_SHOT=$T bash oracle/run.sh <release> <run> oracle/probes/p31a.input <out A> -p1 vggold/vggold.def -p2 vggold/vggold.def -s chars/vggold/stage.def
env $V VG_SHOT=$T bash oracle/run.sh <release> <run> oracle/probes/p31b.input <out B> -p1 vggold/vggold.def -p2 vggold/vggold.def -s chars/vggold/stage.def
python oracle/probes/p31-check.py trace-equal <out A0>/p31a.trace <out A>/p31a.trace
python oracle/probes/p31-check.py ikemen <out A> <out B> $T
oracle/probes/p31-godot.sh <work>
```

The Godot side (`p31-godot.sh`): a project of its own with the Compatibility renderer at 1280x720 and no stretch,
drawing `harness/calibrate.tscn`, vggold's fill colour and a 4x2 pattern of known colours from a texture made in
code, with nearest sampling at scale 3 and an integer position, captured with `kit.py capture scene --full-res`.

## Expected, written before the run

Read in IKEMEN GO's source, unless marked otherwise:
1. **The hook changes nothing traced.** It calls only `screenshot()`, which sets a flag the renderer reads
   (script.go 6147-6156). Run A's `T`, `E` and `V` lines equal run A0's, line by line.
2. **The screenshot is 1280x720**, every pixel's alpha 255: IKEMEN GO's defaults, `GameWidth = 1280`, `GameHeight =
   720`, `WindowWidth = 0` (the pin sets no video key; `src/resources/defaultConfig.ini`), and the capture sets
   alpha to 255 (image.go 2270-2280). Doubt: a desktop that scales windows could change the size.
3. **The fill covers the whole screen.** Each frame fills `s.scrrect` with the stage's `bgclearcolor`
   (system.go 3649-3667), so every pixel nothing else draws is (64, 96, 128), from edge to edge: no pillarbox,
   although the stage is 4:3. Doubt: `KeepAspect = 1` might draw bars beside a 4:3 fight area instead.
4. **What else is drawn.** `nobardisplay` hides the life and power bars and the timer. The round's announcements and
   the fade at the start are not bars: run B's shots on ticks 0 to 139 may hold pixels besides the fill. From the
   first tick on which the announcements are gone, run B's shots hold the fill alone, every pixel. Which tick that
   is is measured; the golden image may use only ticks from it on, so that a committed shot holds nothing but
   vggold's art and its stage's fill.
5. **The scale is 3**: the stage's 240 rows drawn into 720. Each sprite pixel is a 3x3 cell of one colour; the body
   is 72x192.
6. **Where a player is drawn.** With x the E line's x relative to the camera and the ground (zoffset 200) at row
   600, the body's box is from 640 + 3x - 36 to 640 + 3x + 36 across, and from 411 to 603 down (axis row 63 on rows
   600 to 602), whichever way it faces.
7. **Which tick a shot shows.** `screenshot()` takes "the next frame" (script.go 6148): the hook calls it on tick t,
   so the shot shows tick t + 1. P1 walks 3 pixels a tick across the screen, so its left edge tells which tick.
8. **Colours are the palettes' own.** No palette effect, no blending, an exact lookup (the `0.9966` factor on a
   256-wide palette texture with nearest filtering lands every index on its own entry, computed): P1's pixels are
   colours of palette 1,1 only, P2's of 1,2 only; index 0 shows the fill.
9. **Run A differs from run B only inside the two players' boxes.**

The Godot side:
10. The capture is 1280x720, and every pixel equals what was drawn: the pattern's 72 pixels in 3x3 cells of their
    exact colours, the other pixels the fill. 0 differ.

## Tolerance, predicted for the golden image that follows

If 2, 3, 5, 6 and 8 hold: 0 per channel for indexed, unblended pixels of a sprite at an integer screen position, and
at most 1 per channel for blended pixels (each API's rounding into an 8-bit framebuffer); anything more is a failure.
The comparison will report the count of pixels by size of difference, not only pass or fail.

## Not covered here

Blending, palette effects, true-colour sprites, Bola (SFF v1 with .act palettes), a scaled or rotated sprite: the
golden image's own steps.

## Result (run 2026-12-11, stock IKEMEN GO v1.0.0, pin `3969eb41232a069d` without the hook)

**Three expectations were wrong, and one of them found a bug in the fixtures' art.** In order:

1. **Held.** Run A's 900 `T` and `E` lines equal run A0's (no `V` lines in these runs).
2. **Held.** Every shot is 1280x720, every pixel's alpha 255.
3. **Wrong.** The fill does not reach the edges: the fight area is 960x720 in the middle, columns 160 to 1119, filled
   with the stage's colour, and columns 0 to 159 and 1120 to 1279 are black (0, 0, 0) in every shot from tick 145
   on. `KeepAspect = 1` draws the 4:3 fight area between black bars. The bars are the engine's clear, not anything
   of the release's.
4. **Measured.** Run B's shots, the players invisible:
   - tick 0, all black (the fade);
   - tick 30, the fill dimmed to (62, 93, 124) (the fade still on);
   - tick 100, white text (the round's announcement);
   - ticks 139 to 144, orange text ("Fight!"; 57,169, 34,939 and 20,250 other pixels on 142, 143 and 144);
   - from tick 145 (149, 150, 151, 152 and 180 also taken), the fill and the two black bars only, every pixel.

   `nobardisplay` left no bar, timer or name on any shot. So a golden shot asked for on tick 145 or later holds only
   what vggold draws, its stage's fill and the bars. Asked on consecutive ticks, IKEMEN GO lost three of eight shots
   (142 to 149); shots three ticks apart lost none, and `oracle/run.sh` now fails a run that loses one, since files
   pair with ticks only in order.
5. **Held.** Scale 3: the body is 72x192, and every 3x3 cell holds one colour.
6. **Held.** P2's box is 814 to 886 across and 411 to 603 down, 640 + 3 x 70 - 36; P1's matches its x the same way.
7. **Wrong.** A shot asked for on tick t shows tick t - 1, not t + 1. P1's left edge is where tick t - 1 puts it on the
   shots of ticks 141, 150, 151, 152 and 180; tick t would put it 3 pixels further, and t + 1 6. The golden image of
   tick N is the shot asked for on tick N + 1.
8. **Wrong, then held.** First, both players came out in palette 1,2's colours, whatever `-p1.color` and `-p2.color`
   said (also run swapped, and with both 1). IKEMEN GO's own decode of `clean.sff` gave both palettes 1,2's colours:
   `compiler/fixtures/art.go` built each palette from a slice of its range variable, which under `go 1.20` is one
   variable for every iteration, so every fixture's `clean.sff` has held palette 1,2 twice since its art was made.
   Fixed: each palette is now its own row of `artColors`; every fixture's `clean.sff` is rewritten. `TestArtPalettes`
   checks each palette against the table itself, and fails on the old loop (`TestCommittedArt` and cns's
   `TestFixtureWriter` compare `Art` with itself and could not see it). No stored trace uses these fixtures, and a
   trace does not see colours. Run again: P1's pixels are palette 1,1's colours exactly, P2's palette 1,2's, and no
   other colour.
9. **Held.** From tick 145 on, run A differs from run B only inside the two players' boxes.
10. **Held.** The Godot capture is 1280x720: 0 of the pattern's 72 pixels differ, 0 of the other 921,528. The kit's
    capture hides UI nodes by default (`--hide-ui`), so a capture scene draws with Node2D nodes or passes
    `--show-ui`.

**What the golden image takes from this.** The comparison covers the fight area, columns 160 to 1119, at scale 3. A
player's sprite is drawn with its axis at 640 + 3x across (x relative to the camera, from the trace) and 600 + 3y down.
The golden image of tick N is the shot asked for on tick N + 1, for N from 144 on, with shots at least three ticks
apart. The tolerance predicted above stands unchanged: IKEMEN GO's pixels are exact palette colours in 3x3 cells,
and the Godot capture returns exact colours.
