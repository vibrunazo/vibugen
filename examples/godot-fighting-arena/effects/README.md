# Hit and guard sparks, super starts and dust

Each hit opens with a small hot white center, a soft glow and four uneven rays that fade through pale cream.
The first frame is the biggest and brightest. A heavier blow has a wider glow and longer rays.

The light hit thins to a streak that slopes down to the right. The medium hit sweeps right and slightly up.
The hard hit starts with a tall flash and flattens into a wide, level streak. On a super hit the four tips fly
out as thin streaks. The center goes out after five ticks. A guard is a thin upright sliver of cool white that
grows taller while it fades.

At the start of a super move, thin white streaks slide in from different directions. The wide ends are the
brightest. Only a tiny glint stays for the last five ticks. When a foot lands or slides, a small puff of pale
dust swells, rises a little and drifts back as it fades.

When a fighter hits the ground, dust rolls out to either side. It starts flat, swells at the outer ends and
lifts a little as it fades. The harder the fall, the farther the dust spreads and the higher it rises. On light
and medium falls the dust passes behind the fighter. On a hard fall it passes in front and leaves the center clear.

| Effect | For | Frames | Ticks |
|---|---|---|---|
| `hit_light` | a light hit | 7 | 12 |
| `hit_medium` | a medium hit | 7 | 10 |
| `hit_hard` | a hard hit | 9 | 13 |
| `hit_super` | a super hit | 9 | 10 |
| `guard` | a blocked hit | 8 | 13 |
| `super_start` | the start of a super move | 12 | 30 |
| `dust` | a foot landing or sliding | 9 | 27 |
| `land_light` | a light fall | 8 | 10 |
| `land_medium` | a medium fall | 8 | 10 |
| `land_hard` | a hard fall | 10 | 17 |

## Reading `sparks.json`

- `ticks_per_second` (60) and `pixels_per_unit` (4) hold for all effects. One unit is a pixel of a 320x240 screen. This
  arena draws a unit as 3 pixels times the camera's zoom, so a frame is drawn there at 3/4 of its size times the zoom.
  Use the linear texture filter for the effects. At a scale like that, nearest leaves jagged edges.
- `sparks.<name>.frames` lists the pictures in order, each with the `ticks` it stays. Each effect plays once.
- `size` is the canvas, the same for every frame of an effect. `axis` is the point to place at the hit, the glint
  or the foot, or on the ground where the fighter falls. It is measured in pixels from the top left corner of
  the canvas and sits at the corner between four pixels.
- `blend` sets how to draw each effect. The four hits and `super_start` use `add` to add the light of each pixel to
  the scene in proportion to its alpha. Guard, foot dust and the three falls use `mix` for normal alpha blending.
  All ten use straight alpha.
- The pictures are drawn for a fighter who faces right. Mirror them around the axis when the fighter faces left. It
  matters most for `guard`: the sliver bows towards the attacker.

## Rebuilding

The designs are native Affinity files (`hit_light.afdesign` and so on), kept outside this repository. Each has one
layer per frame, `frame_00` and up, made of named vector shapes with live gradients and blurs. The `body` curve
controls the glow while it lasts. Each `ray_*`, `streak_*` or `lobe_*` curve can be moved or deleted independently.
Affinity has to be running with its MCP server on, and Python needs Pillow. With `VIBUGEN_DESIGN_DIR` naming the
folder with the designs:

    python tools/affinity/build.py              # export all ten, and the display in ../hud, after editing the designs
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
