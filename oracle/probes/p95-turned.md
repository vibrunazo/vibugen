# Probe 95: a picture turned, sized, blended, and covered by EnvColor, as IKEMEN GO draws it

The fourth part of step B (docs/benchmark-count.md): what probe 93 leaves as values is here seen on IKEMEN GO's own screen.

## Read, not run (IKEMEN GO v1.0.0)

- **AngleDraw** turns the picture about its axis, moved by the element's own offset, which is not turned (`Animation.Draw`, anim.go 916-1006; `renderSpriteQuad`, render.go 534-561). It is sized first and then turned. The angle counts to the left, as the screen's rows are turned over before it (`initRenderSpriteQuad`, render.go 637-663), and to the right for one who faces left (char.go 12922-12925).
- **Trans** replaces the blend the element has; `default` leaves it that.
- **EnvColor** fills the whole window after the stage, what is `under` and the fight screen's first layer; then come the characters and the explods, only with `under = 1`; then, always, the explods that are `ontop` (system.go 3649, 3757-3776).

## The run

`tests/synthetic-fixtures/vgturn`, which has vggold's art and stage. Player 1 stands at -50, player 2 at 50 facing left, drawn over player 1. From 150 on ten cases of 20 ticks; each shot is of the middle tick.

```bash
VG_CHARS=tests/synthetic-fixtures/vgturn VG_STCOMMON=common/vibugen-common.cns VG_SHOT=161,181,201,221,241,261,281,301,321,341 bash oracle/run.sh <release> <run> oracle/probes/p95.input <out> -p1 vgturn/vgturn.def -p2 vgturn/vgturn.def -s chars/vgturn/stage.def
python oracle/probes/p95-check.py <vgturn's -assets folder> <out>/p95.trace <out>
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
