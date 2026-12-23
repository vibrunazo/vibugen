# The on-screen display

Life and power bars, the timer's digits, the round markers and the round words, as separate pictures the game puts
together. `hud.json` says where each goes. Nothing in the arena draws them yet.

| Pictures | What |
|---|---|
| `life_frame`, `life_lost`, `life_fill` | the life bar: its frame, the life the last blows took, the life that is left |
| `power_frame`, `power_fill` | the power bar |
| `round_open`, `round_won` | a round marker, before and after the round is won |
| `digit_0` to `digit_9` | the timer, all on the same canvas |
| `word_round_1`, `word_round_2`, `word_final_round`, `word_fight`, `word_ko` | one picture for each |

The fighters' names are not pictures: they differ from fighter to fighter, so the game has to write them, in
`ProtestRiot-Regular.ttf`.

## Reading `hud.json`

- Places (`at`, the top left corner), `size`, `step` and `span` are in units: pixels of a 320x240 screen. The pictures
  have `pixels_per_unit` (6) pixels for each. This arena's window has 3, so they are drawn there at half their size.
  Use the linear texture filter, and straight alpha.
- Everything is player 1's. Player 2's side is its mirror: flip the picture, and put it at `320 - x - width`. The timer
  and the words are not mirrored.
- **Bars.** Draw the frame, then the fills. A bar gets shorter by cropping its fill, not by squeezing it. `span` is
  where the fill begins and ends across the screen, inside the clear margin of its picture, and `empties_from` is the
  end that goes first: life goes from the outer end and what is left stays by the timer; power fills from the outer
  end inwards. With life at 0.6, `life_fill` is cropped to the last 0.6 of its span.
- **Lost life.** Draw `life_lost` only from where the life was before the blows to where it is now. Drawn beneath
  the whole life, it shows as a brown line along its edge.
- **Timer.** `at` is the tens' place; the ones are `step` to the right of it.
- **Round markers.** `at` is the first, next to the timer. The second is `step` from it, so 9 units further out.
- **Words.** `at` centers each on the screen. Show one at a time.
- **Names.** `at` is where player 1's name starts: its left end, on the baseline. Player 2's ends at `320 - x`, on the same
  baseline, and is not flipped. `font_size` is the font's em in units, so 23 pixels in this arena's window. `outline` is
  how far the dark edge reaches out on each side. A name longer than `width` would run under the round markers: make the
  font smaller until it fits.

`screen` in `tools/affinity/hud.py` puts a whole screen together by these rules.

## Rebuilding

The design is one native Affinity file, `hud.afdesign`, kept outside this repository with the sparks' designs. Each
top-level layer is one picture and has its name. Inside are named vector shapes with live gradients and shadows, and
live text. The digits lie on top of each other, and so do the words: turn on the one to edit. `_scene` is a
background to judge the rest against and is not exported. A layer can be moved: `hud.json` is written from where things
are. The layer `name` becomes no picture, but its text sets where the names go and how big they are, so move or scale it
like the rest; its colors and its outline come from `tools/affinity/hud.js`. Affinity has to be running with its MCP
server on, Permanent Marker and Protest Riot installed, and `VIBUGEN_DESIGN_DIR` has to name the folder with the designs:

    python tools/affinity/build.py hud          # export the pictures and hud.json, after editing the design
    python tools/affinity/build.py hud --check  # look for faults in the pictures, without Affinity
    python tools/affinity/build.py --clean      # remove the working folder it leaves on the Desktop

Export leaves `hud_screen.png` in the working folder, a whole screen to look at. The two `step` values and `outline` are in the first
lines of `tools/affinity/hud.js`, which draws the design when the folder has none.

## Licence

The pictures are dedicated to the public domain under [CC0 1.0](../../../LICENSE-CC0.md). The scripts that draw them
are code, under [MIT No Attribution](../../../LICENSE). The words and digits are set in Permanent Marker by Font Diner,
under the Apache License 2.0, which allows it in a commercial game. The font itself is not in this repository.

`ProtestRiot-Regular.ttf` is not public domain. It is by the Protest Project Authors, under the
[SIL Open Font License 1.1](ProtestRiot-OFL.txt): a game may ship it, sold or not, with that file beside it. The font may
not be sold by itself.
