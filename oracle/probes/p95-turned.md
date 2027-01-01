# Probe 95: a picture turned, sized, blended, and covered by EnvColor, as IKEMEN GO draws it

The fourth part of step B (docs/benchmark-count.md): what probe 93 leaves as values is here seen on IKEMEN GO's own screen.

## Read, not run (IKEMEN GO v1.0.0)

- **AngleDraw** turns the picture about its axis, moved by the element's own offset, which is not turned (`Animation.Draw`, anim.go 916-1006; `renderSpriteQuad`, render.go 534-561). It is sized first and then turned. The angle counts to the left, as the screen's rows are turned over before it (`initRenderSpriteQuad`, render.go 637-663), and to the right for one who faces left (char.go 12922-12925).
- **Trans** replaces the blend the element has; `default` leaves it that.
- **EnvColor** fills the whole window after the stage, what is `under` and the fight screen's first layer; then come the characters and the explods, only with `under = 1`; then, always, the explods that are `ontop` (system.go 3649, 3757-3776).

## The run

`tests/synthetic-fixtures/vgangle`, which has vggold's art and stage. Player 1 stands at -50, player 2 at 50 facing left, drawn over player 1. From 150 on ten cases of 20 ticks; each shot is of the middle tick.

```bash
VG_CHARS=tests/synthetic-fixtures/vgangle VG_STCOMMON=common/vibugen-common.cns VG_SHOT=161,181,201,221,241,261,281,301,321,341 bash oracle/run.sh <release> <run> oracle/probes/p95.input <out> -p1 vgangle/vgangle.def -p2 vgangle/vgangle.def -s chars/vgangle/stage.def
python oracle/probes/p95-check.py <vgangle's -assets folder> <out>/p95.trace <out> gold-{N}.png   # once the shot of tick N + 1 is renamed gold-<N>.png: it shows tick N (probe 31)
```

| Case | What |
|---|---|
| 0 | `value = 30` |
| 1 | `value = 30`, `scale = 2, .5` |
| 2 | `value = 30`, in an element mirrored by H and moved by 20, -30 |
| 3 | `value = -100`, `scale = .75, -1.5` |
| 4 | `trans = addalpha`, 128, 128, of an element without a blend |
| 5 | `trans = none` of an element that is added |
| 6 | `trans = sub` |
| 7 | three explods: in front (`ontop`), among the characters, behind them (`under`) |
| 8 | EnvColor 200, 100, 50: only the explod in front is seen |
| 9 | EnvColor 50, 100, 200 with `under = 1`: all but the explod behind |

## Expected

`p95-check.py` draws each case itself. Of a turned picture at most one pixel in fifty is another colour, along the edges, and ten times as many or more when it is turned the other way or turned before it is sized; of the others none is, by more than 1 in a channel. The window's sides, black otherwise, are EnvColor's colour in cases 8 and 9.

Least sure of: the sides, and the order of the turn and a scale below 0.

## Found (stock IKEMEN GO, 2027-01-01)

All ten cases are drawn as read, no pixel apart, after two things of this page were set right:

1. **Wrong: the element's offset.** The check mirrored it with H. IKEMEN GO negates it already as it reads the element (anim.go 76-82), so it ends where the .air says, mirrored by the facing alone. vibugen's decoded data has it negated as well, which probe 32 covers.
2. **Wrong: what an edge looks like.** One pixel in fifty was not enough (1,634 of 71,534 and 1,654 of 52,423 in cases 0 and 1): along the edges of a turned picture IKEMEN GO mixes the two sides. The check now asks that each pixel lie within what it and its eight neighbours have in its own drawing. Then none is apart, and 27,000 to 63,000 are when the picture is turned the other way or before it is sized.

The sides stay black under an EnvColor: it fills the 4:3 stage only. Turned to the left when facing right and to the right when facing left, sized first, also with a scale below 0: as read.

The fixture was first committed in `vgturn`, over probe 54's of that name, which is back as it was; the run above is that of `vgangle`, the same files under their own name.

`oracle/probes/p95` holds the trace and the ten shots, `gold-<tick>.png`. `TestTurnedImage` runs the same fight on vibugen's runtime, draws it with the arena's and the platformer level's own views, and holds both to the same check.
