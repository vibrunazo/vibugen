# Probe 48: the screen's edges, the screen position, GameWidth and Width

Milestone 1b step 6, stop C. Written before any IKEMEN GO run. The census refuses these units in many benchmark
characters (units / characters):

| Unit | Refused in |
|---|---|
| Width | 3,092 / 56 |
| FrontEdgeDist | 533 / 46 |
| BackEdgeBodyDist | 457 / 52 |
| FrontEdgeBodyDist | 313 / 48 |
| ScreenPos y | 158 / 29 |
| ScreenPos x | 130 / 24 |
| BackEdgeDist | 124 / 37 |
| GameWidth | 20 / 1 |

This probe records what IKEMEN GO gives for each trigger, at both screen edges, facing both ways, at localcoords 320 and
640. It also records what Width's two parts do to the push, the screen bound and the triggers. The port is checked
against it.

## What IKEMEN GO does, read

### The triggers

Each one is a float, in the player's own units (`ls` is its local scale, 320 / localcoord):
- **FrontEdgeDist** (char.go 5451-5456): `xmax / ls - x` facing right, `x - xmin / ls` facing left.
- **BackEdgeDist** (5313-5318): the other one of the two.
- **FrontEdgeBodyDist** (5438-5449): FrontEdgeDist minus the edge width's front, minus an offset.
- **BackEdgeBodyDist** (5299-5311): BackEdgeDist minus the edge width's back, minus the same offset.
- **The offset** applies only to a character with no `ikemenversion`, as vgedge is. It is 0.5 / ls in state type A,
  1 / ls in state type L, and 0 otherwise.
- **ScreenPos x** (6119-6121): `x * ls - ScreenPos[0]`. **ScreenPos y** (6123-6125): `y * ls - ScreenPos[1]`. Both are
  in screen units, not the player's: the camera's scale is commented out.
- **GameWidth** (5462-5464): `screenWidth / Scale`. The screen width is the character's own localcoord width
  (`stOgi().localcoord[0]`, 6141-6143), so 320 for vgedge and 640 for vgedge640, at scale 1.

### The quantities they read

- **`xmin` and `xmax`** are set at the tick's start from the camera as it stands. With this stage they are the
  camera's x minus 145 and plus 145 (system.go 2815-2826; `p45-camera.md`). They are set again after the camera's
  update at the tick's end (2906-2918).
- **`ScreenPos`** is the camera's (camera.go 207-214):
  - `ScreenPos[0]` is the camera's x minus 160.
  - `ScreenPos[1]` is the camera's y minus `(GroundLevel - (gameHeight - 240)) / Scale`. `GroundLevel` is the stage's
    zoffset (200) minus two corrections, read as 0 at scale 1 with a 4:3 game. So `ScreenPos[1]` is the camera's y
    minus 200.
- **When state -2 runs.** It runs first in a player's turn, before its state's controllers and before `posUpdate`. So
  the position it reads is the one the W line gave at the end of the tick before, and `ScreenPos` is the camera the
  T line gave at the end of the tick before. On a tick after a push, it is the position after the push, as W gives it.

### Width (`width.Run`, bytecode.go 9548-9585)

- **The scale.** A redirect would scale the values by `(320 / c.localcoord) / (320 / crun.localcoord)`. vgedge writes
  none, so the scale is 1, and the values are in the player's own units.
- **`player = f, b`** calls `setWidth(f, b)` (char.go 7786-7795): the size box's width becomes the [Size] ground or air
  front and back plus f and b, and CSF_width is set.
- **`edge = f, b`** calls `setWidthEdge(f, b)` (7815-7819): the edge width becomes f and b, and CSF_widthedge is set.
- **`value = f, b`** does both. A second value left out is 0.
- **The flags** are cleared at every tick's start (`actionPrepare`, `specialFlag = 0`, char.go 11788). At the end of
  `actionRun` (11999-12006), a width whose flag is not set goes back to the size's, and the edge width to 0.
  - So a Width written on every tick holds.
  - State -2 on the first tick of a Width state still reads the old edge width, set or reset at the end of the tick
    before.
  - On the first tick after the Width state, state -2 still reads the Width's edge width. It is reset at the end of
    that tick.
- **Where the edge width acts:**
  - **The screen bound** (`xScreenBound`, 10031-10052). Facing right, x is clamped to
    `[xmin / ls + back, xmax / ls - front]`; facing left, to `[xmin / ls + front, xmax / ls - back]`. The bound runs in
    the player's turn, after its states (12170), and again at the tick's end (2918). So a player at the edge moves in
    on the tick its Width first runs.
  - **The camera's tracking** (`track`, 12257-12275). It widens the player's left and right by the edge width, mirrored
    by facing.
- **Where the player width acts:** the push's size boxes (probe 44, `sizeToBox`).

## The fixture

vgedge (`tests/synthetic-fixtures/vgedge`) is vgpush's sizes, collision boxes and constants:
- size front 16 and back 15;
- every standing Clsn2 box from 10 behind to 20 in front;
- the forward walk's two frames 18 and 5 in front;
- walk forward 2.4, back 2.2.

Its states:
- **State -2** writes, on every tick, FrontEdgeDist to fvar(10), BackEdgeDist to fvar(11), FrontEdgeBodyDist to
  fvar(12), BackEdgeBodyDist to fvar(13), ScreenPos x to fvar(14), ScreenPos y to fvar(15) and GameWidth to fvar(16).
- **State -1** sends each button, standing with control, to one state:
  - **x → 1100:** a Turn, then standing on the same tick.
  - **y → 1200:** `Width edge = 30, 10` for 60 ticks.
  - **z → 1300:** `Width player = 20, 10` for 150 ticks.
  - **b → 1400:** a jump straight up (velset 0, -6; landing is the common states').
  - **c → 1500:** state type L, physics N, for 30 ticks.
  - **s → 1600:** `Width value = 25`, one value, for 60 ticks.
  - **w → 1700:** a high jump (velset 0, -10), whose size box clears a standing player's top for about 30 ticks.
  - **d → 1800:** `Width player = 20, 10` on every tick for 120 ticks; on its tick 60 a StateTypeSet makes the state
    type A after the Width has run (physics N: it stays on the ground); on its tick 119 the Width runs, then the
    ChangeState to state 0 makes it S.
  - **m → 1710:** 1700's jump with action 1710, whose Clsn2 box reaches from 60 above the axis to 70 below it.
  - **d with down held → 1810** (added for p48j): on every tick for 120 ticks a StateTypeSet makes the state type A on
    even times and S on odd ones (physics N), then `Width player = 20, 10` runs. On its time 119 the Width runs in S,
    then a ChangeState enters 1811 (state type A), whose own `Width player = 20, 10` runs in the same tick; 1811 lasts
    20 ticks, and its last tick's Width runs before the ChangeState to state 0.
  - **a held:** asserts noautoturn, so a player that turned to face its edge stays turned.

vgedge640 is the same files at localcoord 640: every size, box, speed and Width value is in its units, half the world's.

## Set-up and runs

Five runs, each stock, ours (`VG_STCOMMON=common/vibugen-common.cns`) and the headless build:

| Run | Input | P1 | P2 |
|---|---|---|---|
| p48a | `p48a.input` | vgedge | vgedge |
| p48b | `p48b.input` | vgedge | vgedge |
| p48c | `p48c.input` | vgedge | vgedge |
| p48d | `p48d.input` (p48a's) | vgedge | vgedge640 |
| p48e | `p48e.input` (p48c's) | vgedge640 | vgedge |
| p48f | `p48f.input` | vgedge | vgedge |
| p48g | `p48g.input` | vgedge | vgedge |
| p48h | `p48h.input` | vgedge | vgedge |
| p48i | `p48i.input` | vgedge640 | vgedge |
| p48j | `p48j.input` | vgedge | vgedge |

```bash
V=VG_CHARS=tests/synthetic-fixtures/vgedge
env $V bash oracle/run.sh <release> <run> oracle/probes/p48a.input <out> -p1 vgedge/vgedge.def -p2 vgedge/vgedge.def
(ours and headless as in probe 44; p48d with -p2 vgedge/vgedge640.def, p48e and p48i with -p1 vgedge/vgedge640.def)
```

## Expected, written before the run

Positions are world x (the W lines) unless a unit is named. P1 starts at -70 facing right, P2 at 70 facing left, and
the camera at 0, 0, so `xmin` is -145 and `xmax` is 145.

**0. Every run, every tick: each trigger equals its formula.** Recompute each trigger from the tick before's W line
(x, y, facing as E gives it, state type as E gives it) and T line (camx, camy), in the player's own units. Each fvar
must equal it, exactly in float32, with these as given:
- `xmin` and `xmax` from the camera, by the T line's camx ± 145;
- the edge width as Width last left it (above);
- the offset from the state type at state -2's time (the tick before's last state type).

`oracle/probes/p48-check.py` does this after the run, and is committed with this page. A trigger that does not match
is reported by name, tick and value. This is the claim
that settles the formulas above. The items below are the points read by hand.

1. **Before the walks (any tick before 400), at 320.**
   - P1: FrontEdgeDist 215, BackEdgeDist 75; the two body distances the same (edge width 0, state type S); ScreenPos x
     90, ScreenPos y 200; GameWidth 320.
   - P2: FrontEdgeDist 215, BackEdgeDist 75, ScreenPos x 230, ScreenPos y 200, GameWidth 320.
2. **p48a, the back edges.** Both walk back from 400, symmetrically, so the camera stays at 0. Each stops at its edge
   about 34 ticks later (75 at 2.2 a tick), P1 at -145 and P2 at 145. There:
   - P1 (facing right): BackEdgeDist 0, FrontEdgeDist 290, ScreenPos x 15.
   - P2 (facing left): BackEdgeDist 0, FrontEdgeDist 290, ScreenPos x 305.
3. **p48a, the front edges.** On 520 both turn and stay turned (a held from 515). From 525 each walks forward into its
   edge and stays at it:
   - P1 (facing left): FrontEdgeDist 0, BackEdgeDist 290.
   - P2 (facing right): FrontEdgeDist 0, BackEdgeDist 290.

   So each trigger is read at both edges, facing both ways.
4. **p48a, the edge width while facing the edge.** On 660 both enter state 1200 (`edge = 30, 10`), through 719.
   - **The screen bound moves each player in by the front's 30 on 660:** P1 to -115, P2 to 115. With both players
     moved alike, the camera stays at 0.
   - **From 661** (state -2 reads the edge width set on 660): FrontEdgeDist 30, FrontEdgeBodyDist 0, BackEdgeDist 260,
     BackEdgeBodyDist 250.
   - **On 660:** FrontEdgeBodyDist equals FrontEdgeDist (0, the edge width not yet set when state -2 runs).
   - **On 720** (state 0): state -2 still reads 30 and 10.
   - **From 721:** the body distances equal the distances again, and the players stand at ±115.
5. **p48b, the edge width at the back edges.** Both walk back from 400 and reach the edges about 434. On 460 both enter
   1200, through 519.
   - **On 460** the bound moves each in by the back's 10: P1 to -135, P2 to 135.
   - **From 461:** BackEdgeDist 10, BackEdgeBodyDist 0, FrontEdgeDist 280, FrontEdgeBodyDist 250.
6. **p48b, the offsets.**
   - **P1's jump from 540** (state type A at state -2's time from 541 to its landing): each body distance is its
     distance minus 0.5.
   - **ScreenPos y** follows the jump: the W y of the tick before plus 200 minus the T camy of the tick before. The
     camera's y moves by at most a fifth of the height (verticalfollow 0.2).
   - **P1 in state 1500 from 600** (state type L at state -2's time from 601 through 629): each body distance is its
     distance minus 1.
   - **P2's jump from 650** at the right edge, facing left: the same 0.5 on its back edge.
7. **p48c, the player width and the push.** P1 enters 1300 on 400 (`player = 20, 10` to 549), so its size box reaches
   36 in front. P2 walks into it from 410:
   - **When the size boxes overlap.** With P2's front 16, they overlap below a gap of 52.
   - **When they push.** The push needs the Clsn2 boxes to overlap too. P1's standing box reaches 20 in front, and P2's
     walk frames reach 18 and 5, so the boxes overlap at a gap of 38 or less on the first frame's ticks, 25 or less on
     the second's.
   - **So the gap is a sawtooth:** each push splits the size boxes' overlap and leaves the pair 52 apart. P2 walks in
     to 38 or less before the next push. This is unlike p44b, where the pair stays 32 apart.
   - **The pair's midpoint** moves left at 1.2 a tick on average while P2 walks. P1 moves back by half of each push.
   - **After 520** P2 stands. From 550 P1's width is back to 16, and the gap (over 32) gives no push.
   - **The body distances** equal the distances throughout: the player width is not the edge width.
8. **p48c, Width's value with one value.** P1 enters 1600 on 560 (`value = 25`, through 619):
   - **Size and edge.** Its size box reaches 41 in front (16 + 25) and 15 behind (15 + 0). Its edge width is 25 front
     and 0 back.
   - **The push.** P2 walks in again from 570 to 600. The size boxes overlap below 57 (41 + 16). Once the Clsn2 boxes
     meet, a push leaves the pair 57 apart.
   - **The triggers, from 561:** FrontEdgeBodyDist is FrontEdgeDist minus 25, and BackEdgeBodyDist equals BackEdgeDist
     (the second value left out is 0).
9. **p48d and p48e, localcoord 640.** Each value in the 640 player's own units, its ls 0.5.
   - **Before the walks, P2 in p48d:** at local x 140 (world 70), FrontEdgeDist 430 and BackEdgeDist 150 (`xmax / ls`
     is 290); ScreenPos x 230, ScreenPos y 200 (screen units, as at 320); GameWidth 640.
   - **The edges in p48d.** P2 walks back at 1.1 world a tick, so the walks are no longer symmetric. While P1 is held at
     its edge, the camera moves left as far as P2 lets it (as in `p45-camera.md`). Both end the walk at an edge, at the
     camera's x ± 145, and the camera's x comes from the run. At its edge P2's BackEdgeDist (facing left) and, after the
     turn, its FrontEdgeDist are 0.
   - **The edge width in p48d.** In state 1200, P2's `edge = 30, 10` is 15 and 5 in world units. It moves in by 30
     local units (15 world) on 660, and its FrontEdgeBodyDist is 0 from 661.
   - **p48e:** P1's player width 20 local is 10 world, so its size box reaches 18 world in front (8 + 10). With P2's 16
     the size boxes overlap below 34 world. The pushes are as in item 7, at world sizes half of P1's. Its value 25 in
     1600 is 12.5 world.
10. **p48f, the push's y overlap** (added after the review of stop B: no trace yet makes the y overlap reject a pair).
    P2 walks left from 400 holding a (no automatic turn), 2.4 a tick, so its x is about 70 - 2.4 (t - 400). P1 jumps
    high on 436. Read from the size boxes:
    - **Under.** P1's air box (12 each side, height 60) and P2's (front 16 to its left, back 15 to its right) overlap
      on x from about tick 447, when P2 is under 28 right of P1. They stop overlapping about tick 470, once P2's back
      has passed 12 left of P1.
    - **Above.** P1's box is above P2's top (its y below -60) from about 8 ticks after the jump to about 37 after:
      about 444 to 473, which covers 447 to 470 with a few ticks to spare at each end.
    - **So nothing pushes:** P2's x falls by its walk alone on every tick to 520, and P1's x stays -70. Without the y
      overlap's rejection, the pair would be pushed apart on the ticks under.
10b. **p48h, the y overlap alone** (added after p48f's run, before p48h's: in p48f, P1's Clsn2 box is as tall as its
    size box, so the Clsn2 check alone would also have kept the pair apart, and a push without the y overlap's
    rejection would not show). p48f's input with state 1710 for P1's jump. The size boxes are as in item 10: P1's above
    P2's top from about 442 to 474. P1's Clsn2 box reaches 70 below its y, so over P2 it reaches P2's box (60 tall):
    at P1's highest, y about -118.7, its bottom is about -48.7. On x, P1's box spans -80 to -50 and P2's walk box (front
    18, back 10) meets it while P2 is from -90 to -32, about ticks 442 to 466. So on those ticks the size boxes overlap
    on x, the Clsn2 boxes overlap, and only the size boxes' y gap stops the push. **Nothing pushes:** P2's x falls by
    2.4 on every tick to 520 and P1's x stays -70, as in p48f.
11. **p48g, Width and a state type changed the same tick.** P1 enters 1800 on 400; P2 walks into it from 410.
    - **To 459** the state type is S: the size box reaches 36 in front (16 + 20), and pushes leave the pair 52 apart,
      as in item 7.
    - **On 460** the Width runs while the state type is still S (36), then StateTypeSet makes it A. **From 461** the
      Width runs in A: air front 12 + 20, 32 in front, and pushes leave the pair 48 apart (32 + 16). The body
      distances lose 0.5 (state type A) from 461.
    - **On 519** the Width runs in A (32), then the ChangeState makes the state type S. The flag is set, so the end of
      `actionRun` keeps 32 for that tick's push. **On 520** no Width runs, and the end of `actionRun` resets the width
      to the standing 16 before the push. From then P2, still walking to 560, closes to 32 apart, as in p44b.
    - So this run covers a Width written before a state type change in the same tick, by StateTypeSet and by
      ChangeState. A Width written after the change in the same tick is not covered.
12. **All runs:** stock, ours and the headless build write the same T, E, P and V lines, and the headless build equals
    stock on them.

### Added after the review of stop C, before their runs

p48i and p48j, and the states 1810 and 1811 with their entry in state -1, were added after p48a to h had run (Results
below). Their entry fires only on d with down held, which no earlier input presses, so p48a to h are run again on the
new fixture and must equal their stored slices on every T, E, P and V line. Item 12 covers p48i and p48j. Item 0 is
run on both with `--lc 640,320` for p48i, and its two new plants, `a-one` and `l-half`, with them.

13. **p48i, the offsets' sizes.** Item 6 read "minus 0.5" in A and "minus 1" in L at localcoord 320, and its run
    cannot tell an offset of 0.5 from 1 there: at a whole-number distance both truncate to one less. For a
    localcoord 640 player the offsets are 0.5 / ls = 1 and 1 / ls = 2 in its own units, whole numbers, which
    truncation cannot hide: int(D - 1) and int(D - 2) differ for any distance D above 2. So P1 is vgedge640.
    - Both walk back from 400 to 499. P2 reaches its edge about 434 (2.2 a tick from 70), P1 about 469 (1.1 world a
      tick from -70).
    - **On 520** both enter 1200 (`edge = 30, 10`, in P1's own units: 15 and 5 world), to 579. The bound moves P1 in
      by 5 world and P2 by 10; from 521 P1's BackEdgeDist is 10 and its BackEdgeBodyDist 0, in its own units.
    - **From 581** P1's body distances equal its distances (edge width 0): BackEdgeBodyDist 10.
    - **P1's jump from 600**, state type A at state -2's time from 601 to its landing: BackEdgeBodyDist 9, and
      FrontEdgeBodyDist one less than FrontEdgeDist.
    - **P1 in state 1500 from 660**, state type L at state -2's time from 661 through 689: BackEdgeBodyDist 8, and
      FrontEdgeBodyDist two less than FrontEdgeDist.
    - The hand values hold while the camera stays at 0 after 520; item 0 holds whatever it does.
    - **Failing direction, on this run's trace:** `--plant offset` fails on every A and L tick of P1, `--plant a-one`
      on P1's A ticks (8 for 9), and `--plant l-half` on P1's L ticks (9 for 8), each on both body distances. P2, at
      320, is at whole-number distances in its jump, where `a-one` gives the same values.
14. **p48j, Width's player part after a state type change in the same tick.** P1 enters 1810 on 400 (its time is the
    tick minus 400); P2 walks into it from 410, as in p48g. In IKEMEN GO `setWidth` (char.go 7786-7794) takes the
    base box of the state type it finds when the Width runs, so here the type just set: 12 + 20 = 32 in front on even
    times (A), 16 + 20 = 36 on odd ones (S). P2's front is 16.
    - **From the first contact** (about 450), after its first push, a push falls on odd times only, and leaves the pair 52 apart (36 + 16).
      On the even time after it, P2's walk of 2.4 brings them to 49.6, more than the 48 that A's width needs, so no
      push falls; on the next odd time they are 47.2 apart and are pushed back to 52. A Width that took the base box
      of the type the tick started with would give 48 on odd times instead.
    - **On 519** (time 119) the Width runs in S (36), then the ChangeState enters 1811, type A, whose Width runs in the
      same tick (32): the last one stands, and the push leaves the pair 48 apart. A ChangeState whose new state did not
      run its controllers on the same tick would leave 36 and 52.
    - **On 520 to 538** (1811) each tick's push leaves them 48 apart. **On 539** the Width runs (32), then the
      ChangeState to 0 makes the type S; the flag keeps 32 for that push: 48 (p48g's tick 519, which no push showed).
      **From 540** the width is the standing 16 and the pair closes to 32 apart, as in p44b.
    - The body distances lose 0.5 (truncated) on ticks whose state -2 reads type A: the ticks after an even time of
      1810, and 521 to 540.
    - Together with p48g (a Width before a StateTypeSet and before a ChangeState), this covers both orders.

Where a run differs from an item, the page says so and why before anything is built on it. The ticks given "about" are
read from the walk speeds and are not claims. Items 0 and 12, and every value given here, are.

## Results

Run on 2026-12-14 after the page, the inputs and the fixture were committed: p48a to p48g first (with 88acaca's
fixture), then p48h after its own expectation was added (adbe4e5), and then all eight again on that fixture, so that
every stored slice carries one pin. The second runs of p48a to p48g equal the first on every T, E, P and V line. Pins:
stock `00aa8ddf185700ad`, ours `cd165e3cc7e6e4a6`, headless `4e606bcc864d1489`.

### What the page read wrong

- **The four edge distances are integers.** Their bytecode cases (bytecode.go 2180-2183, 2220-2223) push
  `int32(dist * (c.localscl / oc.localscl))`, truncated toward zero. The page called each trigger a float, and the check
  script committed with it (item 0) recomputed floats: p48a failed on it on the first tick of the walk (217 against
  217.2).
- **ScreenPos x and y are in the reading character's units**, not the screen's: their cases (2337-2340) divide by oc's
  local scale. Item 9's "ScreenPos x 230, ScreenPos y 200 (screen units, as at 320)" is wrong for the 640 player: 460
  and 400.
- **GameWidth is the screen's width for vgedge at any camera scale.** The release's `data/common.const` sets
  `Default.LegacyGameDistanceSpec = 1`, and the case (2234-2241) then gives a mugenversion 1.0 character
  `screenWidth()`, not `gameWidth()`. The page gave `screenWidth / Scale`; it equals the value read only at scale 1.
- **The camera's scale leaves 1** by a few units in the last place when the players are wide apart (the zoomout
  branch, with no zoom): 0.99999988 on p48c's tick 521. `xmin`, `xmax` and `ScreenPos` are made from it. The page took
  it for 1.
- **The facing state -2 reads** is the one after the automatic turn, which runs at the start of the player's turn
  (CharList.action, char.go 13258-13267), before state -2. The page said the facing of the tick before.

The check script was corrected after the runs for all five (each correction is named in its docstring), and with it
every trigger of every run is recomputed exactly: p48a 7,990 values, p48b 7,190, p48c 6,990, p48d 7,990 (P2 at 640),
p48e 6,990 (P1 at 640), p48f 5,990, p48g 6,990, p48h 5,990; 0 differ. Its failing direction: each formula planted
wrong fails on the stored traces (`--plant`, values differing): FrontEdgeDist not mirrored, 1,598 in p48a; the body
distances without the edge width, 240 in p48a; no offset in A or L, 170 in p48b; ScreenPos x without the local scale,
799 in p48d; ScreenPos y from the tick's own y, 58 in p48b; the edge distances not truncated, 272 in p48a; ScreenPos
not divided by the local scale, 1,598 in p48d.

### The items

0. **Held, with the corrected script** (above).
1. **Held.** On tick 400 (state -2 reads tick 399): P1 FrontEdgeDist 215, BackEdgeDist 75, the body distances the
   same, ScreenPos x 90, y 200, GameWidth 320; P2 215, 75, ScreenPos x 230.
2. **Held.** Both at their edges from tick 434, the camera at 0: P1 (facing right) BackEdgeDist 0, FrontEdgeDist 290,
   ScreenPos x 15; P2 0, 290, 305.
3. **Held.** Both turn on 520 and stay turned; from 521 FrontEdgeDist 0 and BackEdgeDist 290 for each.
4. **Held.** On 660 the bound moves P1 to -115 and P2 to 115, the camera at 0; state -2 on 660 still reads
   FrontEdgeBodyDist 0. From 661: FrontEdgeDist 30, FrontEdgeBodyDist 0, BackEdgeDist 260, BackEdgeBodyDist 250.
   On 720 state -2 reads 30 and 10 still; from 721 the body distances equal the distances.
5. **Held.** On 460 the bound moves P1 to -135 and P2 to 135; from 461 BackEdgeDist 10, BackEdgeBodyDist 0,
   FrontEdgeDist 280, FrontEdgeBodyDist 250.
6. **Held.** In P1's jump (state type A) each body distance is its distance minus 0.5, truncated: 279 and 9 for 280 and
   10. In state 1500 (L), on 601 to 629: 279 and 9. (Corrected after the review of stop C: this was written "minus 1,
   held", but at these whole-number distances an offset of 0.5 gives the same 279 and 9, so the run shows that L has
   an offset and not its size; `--plant l-half` passes p48a to h. In A, `--plant a-one` fails p48f, g and h, where a
   player in A is a fractional distance from an edge, so A's size is seen. Item 13, p48i, is the row for both.) ScreenPos y follows the jump (194.46 on 541, 164.96 on
   555), and the camera's y is a fifth of the height (-8.64 for -43.2). P2's jump from 650 the same.
7. **Held.** The first push on tick 452, at a gap of 36.8 on a first-frame tick, leaves the pair 52 apart; then a
   push every 6 to 8 ticks, each leaving 52 (P1 -77.6, -84.8, -94.4 ...). After 520 P2 stands 52 from P1; the width's
   end at 549 gives no push.
8. **Held.** From 561 FrontEdgeBodyDist is FrontEdgeDist less 25 (254, 229) and BackEdgeBodyDist equals BackEdgeDist;
   the pushes from 578 leave the pair 57 apart.
9. **Partly wrong (above): ScreenPos for the 640 player is in its own units.** Otherwise held: P2 in p48d at local
   140, FrontEdgeDist 430, BackEdgeDist 150, GameWidth 640; at the end of the walks the camera is at -24.75, P1 at
   -169.75 and P2 at local 240.5 (world 120.25), the camera's x ± 145; P2's edge width moves it in by 30 local on 660,
   FrontEdgeBodyDist 0 from 661. p48e: the pushes leave the pair 34 world apart, from tick 458; FrontEdgeBodyDist is
   FrontEdgeDist less 25 local in state 1600.
10. **Held, but it does not test the y overlap** (as the page added before p48h): P2's x falls by 2.4 on every tick
    401 to 520 and P1's stays -70; P1's size box is above P2's top from 442 to 474. P1's Clsn2 box is as tall as its
    size box, so the Clsn2 check alone would also have kept the pair apart.
10b. **Held.** p48h: the same, P2's x falling by 2.4 on every tick to 520 and P1's at -70, with P1's Clsn2 box reaching
    P2's on the ticks under. Only the y overlap's rejection keeps them apart here.
11. **Held where it can be seen.** To 459 the pushes leave the pair 52 apart (452, 458); from 466 48 apart; the body
    distances lose 0.5 from 461 (BackEdgeBodyDist 59 for 60). On 519 no push falls, so the width that tick's push
    would read (32, the air's, with the state type S again) is not seen; on 520 and after, the pair closes to 32
    (pushes from 522).
12. **Held.** Stock, ours and headless write the same T, E, P and V lines in all eight runs.

The runtime follows them (`TestEdgeProbe`): each run in the three forms from tick 139 to its last, 0 values differ (E,
K and W lines, the W lines' fvar(10) to fvar(16) included; p48a E 15,840, K 6,600, W 13,200).

### p48i and p48j

Run on 2026-12-14 after their expectation was committed, with p48a to h again on the new fixture: all ten runs, stock,
ours and headless. Pins: headless `3041bb20b3a5481a` (the fixture's change moves every pin).

- **Item 12, held for all ten.** Stock, ours and headless write the same T, E, P and V lines in each, and the slices of
  p48a to h cut from the new headless runs equal the stored ones on every line but the header, so they stay as they
  are. The new slices are p48i (2,340 T, E, P and V lines, to tick 779) and p48j (2,100, to 699).
- **Item 0, held.** `p48-check.py` recomputes every trigger of p48i (`--lc 640,320`, 1,558 values of each trigger) and p48j
  exactly: 0 differ. Its plants on p48i: `offset` 114 values, all P1's (its 28 ticks in A and 29 in L, both body
  distances); `a-one` 112, P1's 56 in A and **P2's 56 in its jump**; `l-half` 58, P1's L ticks only; `body-edge` 240;
  `no-trunc` 1,114. On p48j: `offset` 105, `a-one` 53, `no-trunc` 2,192; `l-half` and `body-edge` 0 (no L, no edge
  width).
13. **The offsets' sizes: held. Two hand values wrong.**
    - P1's body distances are its distances less 1 in A and less 2 in L, in its own units, on every such tick: in the
      jump 564 and 14 for 565 and 15 (601 to its landing), lying 563 and 13 (661 to 689). So the offset is 0.5 / ls in
      A and 1 / ls in L, and each wrong size fails, as written.
    - **Wrong:** "BackEdgeBodyDist 10, 9 and 8". The camera had moved before 520, not after: P2 reached its edge
      first and the camera followed it to x 24.75 by 468 (P1 then at the left limit, -120.25 world), and it drifted
      back to 22.25 by 600 while 1200 ended. So P1's BackEdgeDist was 10 on 521, 11 on 581 and 15 from 601, and the
      body distances 0, 11, 14 and 13. The page's condition (the camera at 0) did not hold; the offsets are the same.
    - **Wrong:** "P2, at 320, is at whole-number distances in its jump, where `a-one` gives the same values". P2's
      distances there are 7.5 and 282.5 (P2 at 159.75, the camera at 22.25), so `a-one` fails P2 too, 56
      values, and `offset` does not.
14. **Width after a state type change: held where a push falls. The push pattern was read wrong.**
    - **Wrong:** "a push falls on odd times only, and leaves the pair 52 apart". A push needs the Clsn2 boxes to
      overlap (step 6's second result), which the page forgot: it falls with P2's walk animation, on 452 and then every
      8 ticks (458, 466, ... 514), and every one of them is on an even time, state type A. Each leaves the pair 48
      apart, 32 + 16: the base box of the type set before the Width in that tick. The reading the page tested against
      (the type the tick started with, S) gives 52. Between pushes the pair closes to 31.2, inside both widths.
    - **Not seen:** a Width after a change to S (no push falls on an odd time), and tick 519, where 1811's Width runs
      after the ChangeState (no push: 36 apart, the next push on 522 is 48 by either reading).
    - **Held, 538:** 1811's last tick (entered on 519, so its time 19 is 538, one tick earlier than the page's 539):
      the Width runs in A, the ChangeState makes the type S, and the push leaves 48, the kept 32 and not the standing
      16. This is p48g's case on 519, which no push showed there. From 546 the pair is 32 apart.
- **The runtime follows both** (`TestEdgeProbe`, three forms, 0 differ). Planted by hand in the runtime, each caught
  by its new run only: L's offset 0.5 / ls (p48i, 58 values in each form); Width taking the base box of the state type
  the tick started with (p48j, 984 values; p48g passes it, since its Width runs before the change).
