# Hit and guard sparks

Each hit opens with a small hot white center, a soft glow and four uneven rays that fade through pale cream.
The first frame is the biggest and brightest. A heavier blow has a wider glow and longer rays.

The light hit thins to a streak that slopes down to the right. The medium hit sweeps right and slightly up.
The hard hit starts with a tall flash and flattens into a wide, level streak. On a super hit the four tips fly
out as thin streaks. The center goes out after five ticks. A guard is a thin upright sliver of cool white that
grows taller while it fades.

| Spark | For | Frames | Ticks |
|---|---|---|---|
| `hit_light` | a light hit | 7 | 12 |
| `hit_medium` | a medium hit | 7 | 10 |
| `hit_hard` | a hard hit | 9 | 13 |
| `hit_super` | a super hit | 9 | 10 |
| `guard` | a blocked hit | 8 | 13 |

## Reading `sparks.json`

- `ticks_per_second` (60) and `pixels_per_unit` (4) hold for all sparks. One unit is a pixel of a 320x240 screen. This
  arena draws a unit as 3 pixels times the camera's zoom, so a frame is drawn there at 3/4 of its size times the zoom.
  Use the linear texture filter for the sparks: at a scale like that, nearest leaves jagged edges.
- `sparks.<name>.frames` lists the pictures in order, each with the `ticks` it stays. A spark plays once.
- `size` is the canvas, the same for every frame of a spark. `axis` is where the hit happened, in pixels from the top
  left corner of the canvas; it is the corner between four pixels, not the middle of one.
- `blend` sets how to draw each spark. The four hits use `add` to add the light of each pixel to the scene in
  proportion to its alpha. Guard uses `mix` for normal alpha blending. All five use straight alpha.
- The pictures are drawn for an attacker who faces right. Mirror them around the axis when the attacker faces left. It
  matters most for `guard`: the sliver bows towards the attacker.

## Rebuilding

The designs are native Affinity files (`hit_light.afdesign` and so on), kept outside this repository. Each has one
layer per frame, `frame_00` and up, made of named vector shapes with live gradients and blurs. The `body` curve
controls the glow while it lasts. Each `ray_*` curve can be moved or deleted independently. Affinity has to be
running with its MCP server on, and Python needs Pillow. With `VIBUGEN_DESIGN_DIR` naming the folder with the designs:

    python tools/affinity/build.py              # export all five, and the display in ../hud, after editing the designs
    python tools/affinity/build.py hit_light    # only one
    python tools/affinity/build.py --clean      # remove the working folder it leaves on the Desktop

A design that is not in that folder is drawn from its script in `tools/affinity`. One that is there is never
overwritten unless `--force` is given, and not even then when it may hold hand edits: `drawn.json` beside the designs
notes what each was when it was last drawn, and a design it does not know as it is stays. The ticks are in the first lines of each script, and `sparks.json` is written
from them: a frame added to a design needs its ticks added there. `--check` looks for faults in the frames without
Affinity.

## Licence

The pictures are dedicated to the public domain under [CC0 1.0](../../../LICENSE-CC0.md). The scripts that draw them
are code, under [MIT No Attribution](../../../LICENSE).
