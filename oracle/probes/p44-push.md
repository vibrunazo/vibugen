# Probe 44: player push, against IKEMEN GO

Milestone 1b step 6, stop 0: written before any IKEMEN GO run. The runtime has no player push (docs/port-map.md):
probes 42 and 43 never push, because vgcommon and vgcmd have no Clsn2 boxes (probe 43's push run showed it). This
probe gives the players boxes and records what IKEMEN GO's push does, for the port at stop B.

## What IKEMEN GO does, read

`CharList.pushDetection` (char.go 13846-14140), run for each player as the getter, in sortedOrder, before hit
detection (14193-14199), against every player c in run order. A pair is pushed apart when all of these hold:
1. both have the playerpush flag (set each tick for a player in round states 1 to 3, char.go 11794-11796, cleared by
   PlayerPush value 0), and neither is in standby or disabled;
2. they are of different sides (pushAffectTeam 1 for both, its default);
3. their size boxes (`sizeToBox`, char.go 10185-10199: width front and back from [Size] ground.front and ground.back
   on the ground, air.front and air.back in the air, height) overlap on y (overlapY not under 0) and on x (overlapX
   not under 0, a zero-width case aside), mirrored by facing;
4. the overlap is not 0 on both x and z (z is off here);
5. **their Clsn2 boxes overlap** (`clsnCheck(c, 2, 2, false)`), unless one asserts sizepushonly (char.go 14000).

Then each moves away from the other along x by the size boxes' overlap times its factor: with equal push priority (0,
reset each tick) and the default size weights (100) and push factors (1), half the overlap each, in world units
divided by each one's own local scale (14002-14095). The direction comes from their positions (`distX`); a tie is
broken by priority, move type, height and facing (14050-14080). Each is then clamped by `xScreenBound` (14097-14099).
The pair is met again with the roles swapped, by which time the overlap is 0 and nothing moves.

vgpush (`tests/synthetic-fixtures/vgpush`) is vgcommon with boxes: [Size] ground.front 16 and ground.back 15, height
60; every action's Clsn2 box from 10 behind to 20 in front of the axis, except the forward walk's (action 20), whose
two frames of 4 ticks each have boxes to 18 in front and to 5 in front. State 1100 stands with PlayerPush 0 for 90
ticks (command x); state 1200 moves 200 forward in one PosAdd on its first tick (command y). vgpush640 is the same at
localcoord 640: its sizes, boxes and speeds are in its own units, half the world's.

## Set-up and runs

vgpush on both sides on the oracle's stage, except `p44f.input` (vgpush against vgpush640). Each input runs stock,
ours (`VG_STCOMMON=common/vibugen-common.cns`) and the headless build (ours); the headless build is compared with
stock on the lines both write.

```bash
V=VG_CHARS=tests/synthetic-fixtures/vgpush
env $V bash oracle/run.sh <release> <run> oracle/probes/p44a.input <out> -p1 vgpush/vgpush.def -p2 vgpush/vgpush.def
(ours and headless as in probe 45; p44f with -p2 vgpush/vgpush640.def)
```

## Expected, written before the run

World x (W lines). P1 starts at -70 facing right, P2 at 70 facing left. Facing each other, P1's size box reaches 16
right of its x and P2's 16 left of its x: their size boxes overlap when P2 x - P1 x is under 32. P2's standing Clsn2
box reaches 20 to its left (50 from 70: the box is mirrored by facing); P1's forward walk's boxes reach 18 and 5 to
its right.

1. **p44a, P1 walks into P2.** P1 walks from tick 400 at 2.4 a tick. The size boxes first overlap on tick 445 (P1 at
   40.4). On a tick of the walk's first frame (front 18) the Clsn2 boxes overlap too and the pair is pushed apart, half
   the overlap each: P2 moves right, P1 back. On a tick of the second frame (front 5) they do not overlap until P1 is
   at 45 or more, so P1 can walk deeper and the next first-frame tick pushes more. From then on P2's x rises, in steps
   that follow the walk's frames, by about 1.2 a tick on average, and the pair stays about 32 apart. Nothing pushes on
   a tick where the size boxes do not overlap.
2. **p44b, P2 walks into P1**, the mirror: P1's x falls by about 1.2 a tick on average once they meet (P2 at -38.4 from
   tick 445). P2 is the one that runs second in run order, so this is the push with P2 as the mover.
3. **p44c, PlayerPush 0.** P1 enters state 1100 on tick 400 (command x) and asserts PlayerPush 0 to tick 489. P2 walks
   into it from tick 410: **nothing pushes either**, and P2 walks through P1 (and turns once P1 is behind it, by the
   automatic turn).
4. **p44d, the corner.** P1 walks back from tick 400 and stops at -220 (the screen, as probe 45's p45a: the camera at
   -75 while P2 stands at 70). P2 walks into it from tick 600: as P2 leaves 70 the camera can move left to its bound,
   -100, which lets P1 be pushed further, to -245 (xmin with the camera at -100). Once P1 is at -245 it cannot move:
   the push moves it out and `xScreenBound` puts it back, so **P1 stays at -245 and P2 stops about 32 from it**.
5. **p44e, the long PosAdd.** P1 walks 34 ticks to 11.6 (58.4 short of P2), and on tick 440 steps 200 forward in one
   PosAdd: to 211.6, but clamped that tick by `xScreenBound` to camera x + 145 (145 with the camera at 0). Either
   way it is beyond P2's boxes (more than 32 past 70): **P2 is not pushed** (its x stays 70). This settles the tick
   spec's claim, read, not run, that a long PosAdd step past a character with boxes clears it: push parts only boxes
   that overlap after the step.
6. **p44f, localcoords 320 and 640.** P2 is vgpush640: its size front 16 and Clsn2 front 20 are 8 and 10 in world
   units. The size boxes overlap when P2 x - P1 x is under 24 (16 + 8): from P1 at 46.4 (tick 448). The push moves each
   by half the world overlap, P2's x in its own units by twice that.

**All runs:** stock and ours write the same T, E and V lines; the headless build equals stock on them. The ticks above
are read, not run; where a run differs, the page says so and why before anything is built on it.

## Results

Run on 2026-12-14, after the page, the inputs and the fixture were committed. Pins: stock `f9097480124d9f75`, ours
`ef0b18ace8f984ca`, headless `d76a77958c44ac01` (every scenario: the pin hashes the fixture, not the input).

**All runs: held.** Stock and ours write the same T, E, P and V lines (1,800 each, 2,700 for p44d), and the headless
build equals stock on them.

1. **p44a: held.** The size boxes overlap from tick 445, but the first push comes on tick 447: ticks 444 to 447 are the
   walk's second frame (front 5), whose box reaches P2's (its left at 50) only once P1 is at 45 (45.2 on tick 447).
   That push splits an overlap of 7.2: P1 back 3.6, P2 forward 3.6. After it, P1 is pushed on the first frame's ticks
   and walks in on the second's until its box meets P2's, and P2's x rises by 1.2 a tick on average (70 to 158.8 by
   tick 519), the pair 32 apart after each push.
2. **p44b: held**, the mirror: P1 first pushed on tick 447 (to -73.6), then at 1.2 a tick.
3. **p44c: held.** P1 (state 1100 from tick 400 to 489) never moves; P2 walks through it (past it on tick 468) and
   turns on tick 469.
4. **p44d: held.** P1 held at -220 to tick 620 or so; as P2 nears, the camera reaches -100 and the push carries P1 to
   -245, where it stays; P2 stops 32 from it, at -213 (from tick 830; on the ticks between, P2's walk frames make the
   gap 25.6 to 28.8 before each push).
5. **p44e: held.** On tick 440 P1's PosAdd of 200 is clamped to 145 (xmin and xmax from the camera at 0), and P2's x
   stays 70 on every tick. The tick spec's claim that a long PosAdd past a character with boxes clears it is run: no
   push.
6. **p44f: held.** The size boxes overlap below a gap of 24 (world), the first push on tick 448 (P1 46.8 after it), and
   P2's x moves in its own units by twice the world amount (141.6 local for 70.8 world).

## Expected, p44g, written before its run

Added after stop 0 (the review's item c, `p45-camera.md`'s seed table). `p44g.input`: P2 walks forward (left) from
frame 400, into P1 at -70; from frame 450 P1 walks back (left, 2.2 a tick) while P2 keeps walking (2.4 a tick), to
frame 599. So P1, the left-most player, is pushed on most ticks while it walks, and the camera follows it left once it
leaves the tension zone (x below the camera's -110).

Read: `track` reads a player's `interPos`; on the tick after it was pushed that is its position at the start of its
turn, before its walk's step; on other ticks its position after its turn (char.go 9803, 12432-12441, 12469).
1. The first push about tick 445 (P2's front reaching P1's box at a gap of 32: 108 pixels at 2.4 a tick from 400),
   P1 pushed left on the ticks the boxes overlap.
2. The camera moves left while P1 walks back pushed, down to -100 at most, P1 held at the camera's x - 145 when it
   reaches it.
3. **`p45-cam-check.py --push --lag` replays the camera of p44g with 0 ticks differing, and without `--lag` differs
   on at least one tick:** P1 is the edge player while pushed and moving, and the two readings differ by its step.
4. Stock, ours and headless as for p44a to f.

## Results, p44g

Run on 2026-12-14 after its expectation was committed; pins as for p44a to f. **Stock, ours and headless: held**, the
same 2,100 T, E, P and V lines.

1. **The first push on tick 447, not about 445:** as in p44a, P2's box reaches P1's only on the walk's short frame
   (P1 to -73.6). From tick 450 P1 walks back, pushed on the ticks the boxes overlap.
2. Held: the camera moves left from tick 465 (P1 at -112.8), reaches -100 on tick 509, and P1 is held at the camera's
   x - 145 from tick 523, at -245 in the end; P2 stops near it (-219.41 on tick 599, on a walk frame).
3. **Held, after a fix to the check:** `p45-cam-check.py --push --lag` replays the camera on all 298 ticks from 402 (it
   moves on 45), 0 differing, and without `--lag` 21 ticks differ (the first on 465: -2.25 against -0.5). So on the
   tick after a push, `track` reads the player's position at the start of its turn, as read. The first replay failed
   with both readings (7 and 10 ticks): the script took E's x velocity for the turn's step, but E's is after the stand
   friction (P1 -1.87 for a step of 2.2, P2 2.04 for 2.4), so it misplaced the pushes and the positions before them.
   The script now divides by vgpush's 0.85, and with that the ten runs of stop 0 still give 0 in both readings.

**Which IKEMEN GO lines give the reading** (the review's item 5): a push sets `pushed` on both players
(`pushDetection`, char.go 14002). On the next tick, the player's turn calls `posUpdate`, which first sets `oldPos` and
`interPos` to the position as it stands (char.go 9803): after the state's own controllers (a PosSet or PosAdd), before
its velocity's step. Then `Char.update` interpolates `interPos = pos - (pos - oldPos) * (1 - spd)` with `spd` 0 while
`pushed` (char.go 12431-12441), which leaves `interPos` at that position; then it clears `pushed` (12469), and `track`
reads `interPos` (12272). The page's "the position at the start of its turn" is that position: in probe 44g, where P1
only walks, the two are the same; a state with a PosSet or PosAdd on a tick after a push would tell them apart, and no
probe has one yet.

## Expected, p44h to p44j and the reruns, written before their runs

Added at stop B (the review of stop A). vgpush gains three states and three commands (z, b, c): 1300 moves back 2 by a
PosAdd on every tick for 150 ticks; 1400 jumps straight up (velset 0, -8) with two ScreenBounds each tick, both
movecamera values on and then one value; 1500 moves back at 4 a tick for 120 ticks with a ScreenBound whose value is
left out for 60 ticks, then one whose movecamera is left out. The fixture changed, so p44a to p44g are run again with
the headless build that writes the K line (`ab26b75b9db9a354`), and their slices are stored for the runtime's tests.
p44a to p44g's states and inputs are unchanged: **their T, E, P and V lines equal the first runs'** (the pins differ).

1. **p44h, a PosAdd on the tick after a push.** P2 walks from frame 400 as in p44g; P1 enters state 1300 on tick 450.
   P2 walks at 2.4 and P1 goes back at 2, so P2 catches it and pushes it on the ticks the Clsn2 boxes overlap (the
   walk's frames), and the pair moves left; the camera follows once P1 leaves the tension zone, down to -100, and
   P1 is held at the camera's x - 145.
   Read (char.go 9803, 12431-12441, 12469, 12272): on a tick after a push, `track` reads P1's position as posUpdate
   begins, which is after state 1300's PosAdd; on any other tick its interpolated position, which with no velocity is
   that same position. Track runs before that tick's push. So **on every tick of state 1300 before P1 reaches the
   screen's edge, the K line's previous left tracker plus P1's back edge width equals P1's x at the end of the tick
   before (its W line) minus 2**, and on the ticks after a push it is not that x itself, which "the position at the
   start of its turn" would give.
2. **p44i, one movecamera value.** P1 jumps on tick 400 and lands about 37 ticks later (8 * 2 / 0.44). The second
   ScreenBound turns movecamera y off on every tick of the jump (bytecode.go 10248-10250), so **the camera's y stays 0
   on every tick** (T and K lines). Read only: if y were kept from the first ScreenBound, the camera would follow the
   jump up (verticalfollow 0.2, boundhigh -40) and its y would go below 0 for some ticks.
3. **p44j, value, then movecamera, left out.** P1 moves back from tick 400 at 4 a tick (x -70 - 4n after n ticks).
   - Ticks 400 to 459, value left out (compiler_functions.go 3287-3289: value 0): the screen bound is off, so P1 is
     never clamped and leaves the screen: x -310 on tick 459. The camera follows P1 (movecamera 1, 1) as far as P2,
     standing at 70, lets it: -75, as in p45a.
   - From tick 460, movecamera left out (3297-3299: both 0): the screen bound is on again, so actionRun's
     `xScreenBound` puts P1 back at once, at the previous tick's camera x - 145 (-220 with the camera at -75), and
     P1 is no longer tracked: the camera moves right to bring P2 inside its tension zone (camera x 70 - 110 = -40 at
     most), and P1, still pushed left by its velocity, is held at the camera's x - 145 each tick.
   - Tick 520, state 0: P1 stops by friction where it is held.
4. Stock, ours and headless write the same T, E, P and V lines in all ten; the headless build equals stock on them.
   The ticks above are read, not run.

## Results, p44h to p44j and the reruns

Run on 2026-12-14 after their expectation was committed (c84abc2); the headless build `ab26b75b9db9a354`.

**All ten: stock, ours and headless write the same T, E, P and V lines** (1,800 each; 2,700 for p44d; 2,100 for p44g
and p44h). **p44a to p44g equal their first runs' lines exactly.** Their slices from tick 139 (the ours arm's headless
run) are stored in `traces/` for `TestPushProbe`.

1. **p44h: held.** P2 catches P1 and pushes it from tick 451; the camera reaches -100 and P1 ends held at -245. On all
   76 ticks of state 1300 checked (the 73 where P1 is held at the camera's edge left out), the K line's previous
   left tracker equals P1's W x of the tick before minus 2; 37 of them follow a push, and on none is it that x
   itself. So on a tick after a push, `track` reads the position as posUpdate begins, after the state's PosAdd, and
   not the position at the start of the turn.
2. **p44i: held.** P1 is in the air from tick 400 to 436 (as high as -76.76) and the camera's y is 0 on every tick.
3. **p44j: the screen bound and the clamp held; the camera's reach did not.** Read from the W lines (the E line's x is
   the position relative to the camera, as the trigger Pos x gives it; a first reading took it for the world x).
   - Value left out: P1 is never clamped and leaves the screen, at -310 on tick 459, as read.
   - **The camera goes to -96.25, not -75:** it follows P1 off the screen, and P2, which the page took to hold it,
     is moved instead: P2's own screen clamp pulls it from 70 to 48.75 (the camera's x + 145) by tick 459. The page
     left out that P2 is screen-bound too.
   - Movecamera left out, from tick 460: P1 is put back at once at the previous tick's camera x - 145 (-241.25), and
     at the tick's end at the new camera's (-236). The camera then moves right to bring P2 inside its tension zone,
     to -61.25 (48.75 - 110: P2 where the clamp left it, not at 70), and P1 is held at the camera's x - 145 on every
     tick from 461 to 519.
   - Tick 520, state 0: P1 stops at -206.25, and the camera, tracking it again, moves back left to -78.75.
   - **The line of the expectation that was wrong** is item 3's first bullet, "The camera follows P1 (movecamera 1, 1)
     as far as P2, standing at 70, lets it: -75, as in p45a", and with it the -220 and the "-40 at most" of the second,
     which follow from it. Nothing was run again: the corrected reading above is of the one run, and the runtime's
     test (`TestPushProbe`) compares against that run's stored slice.
