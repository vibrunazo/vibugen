# Probe 45: the camera and the screen's bounds, against IKEMEN GO

Milestone 1b step 6, stop 0: written before any IKEMEN GO run. The runtime has no camera and no screen bound yet: a
player that walks to the screen's edge in IKEMEN GO stops there, and in the runtime walks on. This probe records what
IKEMEN GO does, for the ports that follow (stop A) to be compared with, and settles what the tick spec lists as not
covered: when in the tick the camera moves, what limits the players, and what the camera carries from one tick to the
next.

## What IKEMEN GO does, read

`System.action` (system.go 2794-2915):
1. At the tick's start the camera's tracking is reset (`ResetTracking`: leftest and highest to +MaxFloat32, rightest
   and lowest to -MaxFloat32, their velocities 0), and the players' x limits are set from the camera as it stands:
   `xmin = ScreenPos[0] + Offset[0] + screenleft`, `xmax = ScreenPos[0] + Offset[0] + gameWidth / Scale -
   screenright` (2815-2826), `ScreenPos[0] = Pos[0] - halfWidth / Scale - Offset[0]` (`setScreenPos`, camera.go
   207-217). With this stage (no background offset, scale 1, game width 320, screenleft and screenright 15): `xmin =
   camera x - 145`, `xmax = camera x + 145`, made equal at their middle if they cross, and snapped to the camera's
   maxRight and minLeft within 0.0001.
2. The players' turns (`CharList.action`): each tracked player widens the camera's reach (`Char.track`, char.go
   12257-12310), from its interpolated position and its edge widths (0 unless the Width controller sets them, reset
   each tick: char.go 12005), when its movecamera flags are set (set each tick for a player by actionPrepare, char.go
   11790-11793, unless ScreenBound clears them): leftest, rightest and their velocities (the player's x velocity times
   its facing, 0 when it cannot move), highest and lowest. Each player's x is clamped to `[xmin, xmax]` in its own
   units (`xScreenBound`, char.go 10031-10052, when its screenbound flag is set) and to the stage's leftbound and
   rightbound (-1000 and 1000 here, always set).
3. Collision, then `Camera.action` (camera.go 280-509), the fighting view with no zoom: the target edges are the old
   ones, moved so that the leftest is 50 pixels (tension) right of the left edge and the rightest 50 left of the right
   edge, within minLeft and maxRight (the bound plus or minus half the width: -260 and 260 here); a span wider than the
   screen is narrowed (the zoomout branch), keeping the players 15 pixels (screenleft, screenright) inside the edges;
   y follows the highest player times verticalfollow (0.2) plus floortension (0); the new edges move towards the target
   by 5% three times a tick, at least 1/10 pixel, and at least as fast as the player at that edge moves; the first move
   of the round snaps to the target. Then `Update` (2905), the x lowered to quarters (`Ceil(x * 4 - 0.5) / 4`, 2901-2903),
   and the x limits set again (2906-2915).

So: a player's x is clamped against the camera of the tick before, and the camera follows the players with the
smoothing above. The T line's camx and camy are `sys.cam.Pos` after `Update` (script.go 8163-8170).

### The stage and camera keys the camera and the bounds read

Of this stage (`oracle/config/stage/oracle.def`, and vgbolagold's, the same keys): startx 0, starty 0, boundleft -100,
boundright 100, boundhigh -40, boundlow 0, verticalfollow 0.2, floortension 0, tension 50, screenleft 15,
screenright 15, leftbound -1000, rightbound 1000, localcoord 320, 240, zoffset 200; and the game's width and height.
The keys left at IKEMEN GO's defaults (`newStageCamera`, camera.go 67-81): tensionvel 1, tensionhigh 0, tensionlow 0,
lowestcap false, cuthigh 0, cutlow from zoffset, overdrawlow 0, startzoom, zoomin and zoomout 1 (no zoom),
autocenter false, zoomanchor false, verticalfollowzoomdelta 0, zoomindelay 0, yscrollspeed 1, the z keys (topz, botz,
ztopscale 1, zbotscale 1, depthtoscreen 1). The ports at stop A port each key the no-zoom path reads and vary it in
the differential harness; any key they leave stops by name when a stage gives it a value other than its default (zoom,
tensionhigh and tensionlow with ytension, cuthigh and cutlow, overdraw, the z keys).

### What the camera carries from one tick to the next

| Field | At a seed (a tick with both players on the ground, the camera still) |
|---|---|
| `Pos[0]`, `Pos[1]` | carried: the T line's camx and camy |
| `Scale` | **carried, not shown by the T line**: 1 only until the camera's first move. Corrected after stop 0 (the first version said "1: no zoom"): `action`'s new scale is `Min(halfWidth*2/(newRight-newLeft), zoomin)` with no lower bound, and the edges' width rounds to 320.00003 (or 319.99997) on real ticks: p44a 13 of 198, p45a 33 of 598, p45a640 86 of 598, p46 15 of 1,048, so the scale is 0.9999999 there, carried into the next tick's old edges, the x limits and boundY. Before the first move the edges stay where Init put them, 320 apart, so a seed before it has the scale 1. Since stop A the headless observer writes the scale, the y target, the zoom-in delay, the snap and the four previous trackers each tick (the `K` line), and a seed takes them from it; a trace without K lines seeds only before the camera's first move, and stops after it (`TestCameraSeedMoved`) |
| `ywithoutbound` | derived: the y target, the highest player times 0.2, which is the camera's y with both on the ground |
| `snapToTarget` | false: only the round's first move snaps |
| `zoomindelaytime` | 0: zoomindelay 0 |
| `prevLeftest`, `prevRightest`, `prevHighest`, `prevLowest` | fresh: read only on a tick where no player is tracked (SaveRestoreTracking); in these probes some player always is |
| `ScreenPos`, `Offset`, `xmin`, `xmax` | derived from `Pos` and the stage, as above |
| `boundL`, `boundR`, `XMin`, `XMax`, `minLeft`, `maxRight`, `halfWidth`, `boundH`, `boundLo` | the stage's, set by `Reset` |
| a player's `interPos`, the x `track` reads | derived each tick, not carried: posUpdate sets it to the position at the start of the player's turn (char.go 9803), and `update` to the position after the turn, or, on the tick after a push (`pushed`, set in pushDetection 14002, cleared at 12469), keeps the start (spd 0, 12432-12441). In hitpause (acttmp not above 0) and under posfreeze it is not updated: not reached before 1c. Read; run: see below |
| a player's `edgeWidth` | derived each tick: 0 (char.go 12005) unless a Width controller with an edge set it this tick (7817), kept in hitpause. Bola sets it in states 410 and 1220, not reached by probes 45 and 46 |
| `xmin`, `xmax` as `xScreenBound` reads them in a player's turn | derived from the camera of the tick before, at the tick's start |

The ports may find a field this table misses; the page is then corrected before the runtime is compared.

**The camera replayed** (run after stop 0, written with the second runs' expectations). `p45-cam-check.py` is a
float32 model of `Camera.action` with no zoom, and of the x `track` reads; it takes each tick's camera x from the T
line of the tick before and the players' from the W and E lines. On the ten runs of stop 0 it gives the T line's camera
x on every tick from 402 (3,480 ticks, the camera moving on 725): 0 differ. Planted errors fail: tension 49 on p45a
(82 ticks), the push rule left out on p44a (22 ticks). It cannot tell the two readings of `interPos` after a push apart
on these runs (`--lag` also gives 0): in each push while the camera moves, the player at the moving edge stands still,
so its position at the start of its turn is its position after it. Probe 44g is built to separate them.

## Set-up and runs

`p45a.input` runs vgcommon on both sides on the oracle's stage, at localcoord 320 (`vgcommon.def`) and at 640
(`vgcommon640.def`, on both sides); `p45b.input` runs Bola against vgcmd on vgbolagold's stage (probe 43's set-up).
Each input runs three ways: stock, ours (`VG_STCOMMON=common/vibugen-common.cns`), and the headless build (ours), and
the headless build is compared with stock on the lines both write.

```bash
V=VG_CHARS=tests/synthetic-fixtures/vgcommon
env $V bash oracle/run.sh <release> <run> oracle/probes/p45a.input <out> -p1 vgcommon/vgcommon.def -p2 vgcommon/vgcommon.def
env $V VG_STCOMMON=common/vibugen-common.cns bash oracle/run.sh ... (the same)
env $V VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe bash oracle/run.sh ... (the same)
(and with vgcommon640.def on both sides; and p45b.input with probe 43's characters, stage and VG_CHARS)
```

## Expected, written before the run

Positions are world x (the headless build's W lines; the E lines give x relative to the camera). vgcommon walks
forward at 2.4 and back at 2.2 (its own units, so 1.2 and 1.1 in world units at 640). A key on frame f acts on tick f.

**p45a at 320.**
1. Ticks 0 to 399: the camera at 0, 0 (the start snaps to startx and starty); P1 at -70, P2 at 70.
2. P1 walks back from tick 400: x = -70 - 2.2 (t - 399). The camera holds still while P1 is right of camera x - 110,
   and first moves on tick 418 (x -111.8), to the left, keeping up with P1.
3. From about P1 x -150 (tick 436) the two players span more than the screen less the tension: the camera follows
   their middle, (P1 x + 70) / 2, not P1.
4. **P1 stops at -220** (xmin, with the camera at -75: P1 can go no further while P2 at 70 stays 15 pixels inside the
   right edge), on tick 469 (where it would have been -221.8), and stays there to the end of the walk (569). The camera
   stops at -75.
5. P1 walks forward from tick 600 for 80 ticks, to about -28; the camera moves back right as P1 leaves the left
   tension zone, to about -40 (P2 at 70 then 110 right of it).
6. P2 walks back (right, away from P1) from tick 700: the camera follows P2 at its tension edge (camera x about P2 x
   - 110), reaches its bound, 100, when P2 is at 210, and **P2 stops at 245** (xmax with the camera at 100), about tick
   780, while P1 at -28 is still right of xmin (-45).
7. P2 jumps there on tick 880 (vgcommon's neutral jump, y velocity -8.4, gravity 0.44: about 80 pixels up). The
   camera's y moves up towards 0.2 times P2's height (about -16) with its smoothing, and back to 0 after the landing;
   it never passes boundhigh (-40).
8. The camera's x is always a multiple of 0.25, and within -100 and 100.

**p45a at 640** (vgcommon640 on both sides, world units; the E lines give local units, twice these):
9. P1 walks back at 1.1 a tick: the camera first moves on tick 436, P1 stops at -220 (world) on tick 536 with the camera
   at -75, as at 320 but slower.
10. After P1's forward walk (80 ticks at 1.2: about -124), P2's walk back at 1.1 a tick does not reach 245: P1 at
    about -124 holds the camera at about 21 (P1 must stay right of camera x - 145), so **P2 stops at about 166**. The
    two-player limit, not the bound, stops it.

**p45b, Bola against vgcmd on vgbolagold.**
11. Ticks 0 to 506 as in probe 43's runs (crossing 1, the first turn on tick 506, P1 at 148.153 facing left).
12. BB (right, twice: back while facing left) on frames 560 and 562: Bola's hop back (states 105 and 106) carries it
    right, about 148 pixels if nothing stopped it. **Its x never passes 245**: the camera follows it to its bound, 100,
    and xmax holds it there.

**All runs:** stock and ours write the same T, E and V lines; the headless build equals stock on them.

## Results

Run on 2026-12-14, after the page and the inputs were committed. Pins: stock `19441adf86909e6f`, ours
`a34c9aeed62e8d00`, headless `1641aa7fa9b0f9b7` (p45a, both widths: the pin hashes the fixtures, not the .def picked);
p45b stock `928980cdb61d8c0e`, ours `8fc14eb20879ca0b`, headless `6b9f264db25250d1`.

**All runs: held.** Stock and ours write the same T, E, P and V lines (3,000 each for p45a at both widths, 2,100 for
p45b), and the headless build equals stock on them.

**p45a at 320.**
1. Held: the camera at 0 to tick 417.
2. Held: **the camera first moves on tick 418**, to -1.75, P1 at -111.8.
3. Held: from tick 436 the camera follows the players' middle (-40.75 with P1 at -151.4).
4. **Held, but a tick later than written:** P1 stops at -220 with the camera at -75, but meets the clamp from tick 467
   (on tick 468 it is held at -219.5, xmin from the camera of the tick before, -74.5) and first reaches -220 on tick
   470, not 469. The page's "on tick 469" left out that the clamp reads the previous tick's camera.
5. Held: the camera back to -40 during P1's forward walk; P1 ends at -28.0002.
6. Held: P2 stops at 245 from tick 779, the camera at 100, P1 at -28 inside.
7. Held: the camera's y reaches -16.880 during P2's jump (P2 at -83.88 on tick 900), and returns to 0.
8. Held: the camera's x between -75 and 100, always a multiple of 0.25.

**p45a at 640.**
9. Held in part: the camera first moves on tick 436, and P1 stops at -220 with the camera at -75, but it first reaches
   -220 on tick 543, not 536: from tick 532 the camera's smoothing, following the players' middle, limits P1 more than
   its walk does, which the page's sum of the walk alone did not see.
10. Held: **P2 stops at 165.75** (world; 331.5 in its units) with the camera at 20.75, held by P1 at -124 (the page:
    about 166 and about 21).

**p45b.**
11. Held: ticks 0 to 506 as probe 43 (P1 at 148.153 facing left on tick 506, the camera at 38.25).
12. Held: **Bola's x stops at 245 from tick 585**, during the hop (state 105), and stays there; the camera reaches 100
    on tick 576 (84, 88, 92, 96 and 100 on ticks 572 to 576). The first version of this result said 580, a tick read
    from a sample of the trace, not the first tick at 100.

**Read again after the run, two corrections to "What IKEMEN GO does, read":** `track` runs after all the players'
turns, in `CharList.update` (charUpdate, char.go 13409-13426), not in their turns; and `xScreenBound` runs twice, in
each player's actionRun (char.go 12170, against the limits the previous tick's camera set) and again for every player
at the tick's end (system.go 2918, against the new ones). Neither changes a result above.

## The runtime (step 6, stop A)

The camera, the x limits, xScreenBound, track and the interpolated position are ported (core/camera.gd, world.gd,
entity.gd) and equal IKEMEN GO's own camera.go on the harness's 17,000 cases, every stage key varied (`run.sh <work>
cam`: 0 differ). On this probe:
- `TestCameraProbe`: p45a's three forms from tick 139 of `traces/p45a-tev.trace` (the ours arm's headless slice, cut as
  probe 43's: every T, E and V line and every line from tick 139), with the replay's keys, to tick 999: E 20,640, the
  camera (K: its x and y from the T line, its scale, y target, zoom-in delay, snap and previous trackers from the
  observer's K line) 8,600, W 5,280 compared in each form, 0 differ. The K lines show the scale leaving 1 on 7 ticks
  (to 0.99999982), and on 72 at 640 (to 0.9999994): the runtime carries it.
- `TestCameraProbe640`: the same at 640 (`traces/p45a-640-tev.trace`), 0 differ.
- `TestCameraSeedMoved`: seeded at tick 600, after the camera's first move, from the K line: to tick 999, E 9,576, K
  3,990, W 2,514, 0 differ. With the K lines taken out of a copy of the slice, the same seed stops, naming the
  camera's first move on tick 418.
- The slices are of a second run with the headless build that writes K: its T, E, P and V lines equal stock's (3,000,
  3,000 and 4,350), stock's equal the first run's, and every line the first headless run wrote is in the second.
- The stage is built in Go (compiler/stage: IKEMEN GO's loadStage carried verbatim for the groups the camera reads),
  and the runtime takes its numbers. A stage that zooms stops by name until a probe runs one.
- Planted: the tension one pixel wide is caught by probe 43's world (561 values); the window's height scale at 1, not
  3, by probe 43's world (160 values) and probe 42's (159 to 163): IKEMEN GO's y smoothing reads it, and the pin's 3 is
  run, not only read.

