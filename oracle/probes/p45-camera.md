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
| `Scale` | 1: no zoom (a stage that zooms stops) |
| `ywithoutbound` | derived: the y target, the highest player times 0.2, which is the camera's y with both on the ground |
| `snapToTarget` | false: only the round's first move snaps |
| `zoomindelaytime` | 0: zoomindelay 0 |
| `prevLeftest`, `prevRightest`, `prevHighest`, `prevLowest` | fresh: read only on a tick where no player is tracked (SaveRestoreTracking); in these probes some player always is |
| `ScreenPos`, `Offset`, `xmin`, `xmax` | derived from `Pos` and the stage, as above |
| `boundL`, `boundR`, `XMin`, `XMax`, `minLeft`, `maxRight`, `halfWidth`, `boundH`, `boundLo` | the stage's, set by `Reset` |

The ports may find a field this table misses; the page is then corrected before the runtime is compared.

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
