# The platformer spike

A compiled MUGEN character in a level made of plain Godot bodies: he walks off a ledge, lands at two heights, and later
hits and throws a plain Godot body. The spike picks the model of `Pos Y`, the way the level is asked about, and the
Godot versions, before Milestone 2 builds on them (plan, section 11). It is not the platformer example: that is
Milestone 3.

## Play it

1. `bash spikes/platformer/build.sh` from the repository's root (needs Go on PATH). It builds the arena
   (`examples/godot-fighting-arena`), which compiles Bola, and copies him, the runtime, the sparks and the sounds from there. None of
   that is committed: build again after the runtime or the compiler changes.
2. Open `spikes/platformer/project.godot` in Godot 4.8 and press F5.

| Key | |
|---|---|
| arrows | walk, crouch, jump; he turns to the side he walks to |
| Z X C, A S D | kicks a b c, punches x y z |
| Shift, held | he does not turn: for walking backwards, and for the many moves that begin with "back" |
| 3 | physics at 60, 30 or 120 a second; the game's speed must not change |
| F1, F5 | the numbers and the yellow lines (what each measures his height from); start again |

**On an Android phone:** `level/touch/` has a stick, a jump, the six attacks (LK MK HK are a b c, LP MP HP are x y z; a finger between
two presses both), *Lock facing* in place of Shift, and a pause, which Android's back button and leaving the app open too. It answers the
level with the same held keys as the keyboard does. On a PC it shows with `-- --touch`, and `check/touch.gd`, which `check.sh` runs, plays it with fingers. The
preset *Android* (arm64) builds the app: `kit.py export Android build/android/Bola.apk`, after `build.sh` and `kit.py import`, with a key in
`GODOT_ANDROID_KEYSTORE_RELEASE_PATH`, `_USER` and `_PASSWORD`.

Two platforms move: one over the start, from side to side, and a lift in the pit. To the right of the start: a ledge 60 high with a second Bola on it to hit, one 120 high, a pit with a platform one jumps through, a
low ceiling. To the left: a slope up to a plateau. The level is `level/level.tscn`: move its bodies or add to them.

**Known to be wrong or missing:**

- All of Bola's moves play. A move the runtime could not do yet would stop the game with a message, and it would start again two seconds later.
- His moves with a helper ("Helpers"): down held and Z+X (Demi, 3020: five balls go to the nearest one, who rises and loses half his life; "Demi"), back held and A+S with the facing locked (Flash, 1210), Z+X with no direction (Bola Atomica, 3200), up to three times, and with it Z+A (his teleport, 1200), a direction held right after. Each
  level makes his attacks stronger by half, as his own files say, and the quake (3010) by that twice: 210 at none, 1,312 at three, which kills from full life.
- The three with a projectile work ("Projectiles"): down held and X in the air, more than 20 up (1600); forward held and Z+X (3010); forward held and A+S (3000). They reach one who is three screens away, or behind a wall.
- He has full power whenever he has control ("Full power"), and nothing shows how much he has in the middle of a move.
- One whose head is above a ceiling that goes through his body goes on up through it ("A place taken from another's"). Only one put where another is gets there.
- One who follows another down a pit is taken back to the last ground he had, and the screen goes down with him and comes back ("A place taken from another's").
- There is no way to drop through a platform.
- The second Bola only stands there. One who is beaten, or falls into the pit, goes, and another of his kind comes in three seconds later; Bola himself is put back where he began.
- In a pause the level stops what an enemy does in its `_physics_process`, and nothing else: not its `_process`, its timers or its animation player.
- An enemy goes by `queue_free`. One that calls `free` on itself as it is told of a hit (`hurt`) gives a script error; the level goes on.
- One who is knocked down is drawn up to 25 below the floor before he lands, as in every fight: over a coloured box it shows more.
- Walking against a wall, he goes on walking on the spot. He leaves a ledge at 1.8 a tick, not at his walk's 2: his walking state
  slows him at the end of each tick, and the fall begins from that.
- No shadows. A throw's spark is a magenta square, as in the arena.

The rest of this page is the expectation, written before anything here had run. Results are added under each part and marked **run**.
What comes from IKEMEN GO's source is marked **read**.

## The model

**World y stays the position.** Each character has one more number, `ground_y`: the height of the ground he measures
himself from, in his own units, 0 in a fight. `Pos Y` is `pos.y - ground_y`. IKEMEN GO does the same for platforms made
of projectiles, with `platformPosY` (bytecode.go 2310, 5803; char.go 12033; **read**).

**The floor stops nobody.** It only sets `ground_y`. A character lands by his own triggers, and many land only when they
are 10 units or more below the ground. Walls and ceilings do stop him.

**Eight places read or set a character's own height**, and each takes `ground_y` off:

| Place | What it is | The case that must fail without the reference |
|---|---|---|
| `Pos Y` (the generated text, and the interpreter) | the trigger | a state whose own trigger waits for `Pos Y >= 0` |
| `PosSet y` | `pos_set_y` | the landing states' `PosSet y = 0` |
| `state_runner.gd`, the air jump | allowed at `airjump.height` or more above the ground | an air jump asked for below that height |
| `state_runner.gd`, the landing | physics A, falling, at or past the ground | a plain jump |
| `state_runner.gd`, hit while lying | states 5080 and not 5070 or 5020 | a hit on one who lies on the ground |
| `state_runner.gd`, the down hit's offset | `movement.down.gethit.offset` | the same, with a y velocity |
| `hit_result.gd`, a hit on one who lies | the down velocity, not the air one | the same |
| `entity.gd`, the slide's dust | dust on the ground only | a hit that slides |

(The page said eight before the check ran. The ninth is under the check's result.)

The check is a *shifted fight*: the synthetic fights that reach these places run in the harness twice, with the ground at 0
and with everything 64 lower and `ground_y` 64. **Expected:** the two traces are equal in every value on every tick, but for
world y, which is 64 more (and what is made of it: the camera's y and the explods' y). To within 0.001, since a 32-bit number
keeps fewer places further from 0. Each place gets a planted
error, "the reference dropped here", and each must fail that check.

**Run, 2026-12-25** (`TestGroundShift`: six probes' fights, in the generated form and the interpreter): as expected, after two things it
found. A character that enters a state of a character with other units has its place converted to them, and the reference was
not: a ninth place, `change_scale`, which IKEMEN GO leaves out for its own `platformPosY` (harmless there: it is worked out again every
tick). And the generated form stored `pos.y - ground_y` in a variable as a 64-bit number; it is rounded now. The nine
planted errors are each caught by this check.

**The reference is rounded to 1/256 of a unit** where it enters. Bola's jump (up 7, gravity 0.25) comes back to exactly 0
after 57 moves, so his landing depends on the last bit of a 32-bit number. Worked out in Python, not run in Godot: for the
five jumps of the 36 here that end like that, from 686 heights in thirds, 269 of 3,430 land on another tick than on a
floor at 0; at whole numbers and at 1/256, none does. The level's heights are thirds on purpose.

## The rules for the reference

One ray goes straight down at the character's axis, at his new x, after each move. Three things can come of it:

- **Standing.** His state type is not `A` and his `Pos Y` was exactly 0 before the move and is after it. He follows the
  floor if it is within a step (8 units) up or down: his y and the reference become that height, so `Pos Y` is exactly 0,
  on a slope and on a moving platform too. If there is none within a step, he has walked off.
- **Above it.** The rule under test gives the reference (below).
- **Passed.** His feet were above a surface and are now below it. It becomes the reference, the highest one if he passed
  several in one tick.

**When a passed surface is let go.** It stays the reference while both hold: his feet are below it, and it is still there
at his x, a slope's height followed. So:

| Situation | What happens |
|---|---|
| He lands: his state sets `PosSet y = 0` | his feet are at it again, and it is simply the floor he stands on |
| A move puts itself below the ground on purpose. 20 of 51 characters have a `PosSet y` above 0, 20 in most of them, up to 5,000 | it reads the number it set, and the surface stays while he is over it |
| A state falls and never lands | it stays, `Pos Y` grows as in a fight, and the level's bottom takes him out |
| Two surfaces in one tick | the higher one; if he lands, he is put back up on it |
| He reaches its edge while still below it | it is let go: the reference is the next surface below his feet, `Pos Y` is negative again, and he falls on |

While he is below a surface he has passed, walls are tested only above it. Without that, the next block of the same floor
would stop him like a wall.

**Over a pit** there is no surface. The level gives a bottom line, and that is the reference: `Pos Y` stays negative until
he reaches it, and there the level takes him out and puts him back. **Fails if** any tick over the pit has `Pos Y >= 0`, or
he enters state 52 there.

**Walking off.** Whoever stands with no floor within a step falls, whatever they were doing: the owner's decision (2026-12-25), after seeing an attack and a slide
after a hit both stop at the edge and fall off it. They go to state 50, their own jump's falling part, with control and keeping
their speed, at the place in their turn where a landing is handled. One who attacks without control goes on attacking, in the air (the owner's decision after playing,
2026-12-26): the state stays, its type and physics become A, and only when the state ends or stops attacking do they go to 50. One who is hit goes into 5050 if it makes them fall or they lie, else into 5040.

### The two rules, and what decides

- **Held** (dropped since, and out of the code: its results below are from 3164202): the last surface he stood on, until he passes another, or falls below it where it no longer is.
- **Floor below:** the nearest surface at or below his feet, on every tick. IKEMEN GO's platforms do this (char.go 12407,
  13744-13770; **read**).

Every flight is compared with its *flat twin*: the same character in the fight's runtime, which matches IKEMEN GO, set at
the same height above a flat floor with the same speed. **A rule is out if it fails any of these**, whatever its counts:

1. `Pos Y >= 0` is never true in the air unless his feet have passed a surface that is still at his x.
2. He lands on the twin's tick, in the twin's state, for states that land at 0 and for ones that land lower (5050).
3. On every tick he stands, `Pos Y` is exactly 0.

**Then the count decides.** On every falling tick, `Pos Y` is compared with -60, -40, -30, -20, -10, 10 and 25, for the
rule and for the twin on the floor he lands on. The rule with fewer wrong answers over all the scenes wins. Rising ticks are
counted against the floor he left, where *held* is right by its definition; they are reported and only break a tie. If both
rules fail a hard case, I report it and choose neither.

**The control:** the plain rule, height above the floor and 0 whenever Godot says `is_on_floor()`, with `move_and_slide`.
**Expected to fail** hard case 2: one who falls in state 5050 waits for `Pos Y >= 25` and never gets there.

**The flights** (`check/flights.py`, `flights.json`, `flights.gd`): 38 of them, from 13 places in the level: off each ledge, back to the same floor, onto a ledge
and onto the platform from below, over the platform and past its edge, down and up the slope. Each as a jump (state 50, lands at 0) and as a fall after
a hit (state 5050, lands 25 below), and that fall again with the recovery keys pressed just before the ground, which works only within 20 of it. One starts
25 below the platform's top just as he leaves its edge. The twin starts in the same state with the same speed, on a flat floor in the
fight's own surroundings, at the height above it that the flight has above the floor it ends on.

`flights.py` holds a model of the level and of both rules, written from this page and not from the runtime. **Expected from it**: both rules
pass the three hard cases; while falling, *floor below* gives 148 wrong answers in all and *held* 549; *floor below* is wrong only where he passes over
one surface and lands on another, and on the slope; *held* is right there once (`past_platform.jump`) and wrong wherever he lands on another
height than he left. The control breaks hard case 2 in the hit's falls. The ground of every tick is compared with the model's as well.

**Run** (`check/flights.sh <folder>`). No tick of either rule is off the model.

| | floor below | held | `move_and_slide` |
|---|---|---|---|
| Case 1, `Pos Y >= 0` in the air | 0 broken | 0 | 150 ticks |
| Case 2, the twin's states: 32 flights to a flat floor | **0 broken** | **3 broken** | 30 broken |
| Case 2, the 6 flights to the slope | 2 broken | 2 | 5 broken |
| Case 3, exactly 0 where he stands | 0 broken | 0 | 8 ticks |
| Wrong answers while falling | **149** | **506** | |
| Wrong answers while rising, against the floor he left | 285 | 15 | |
| The ground changes in the air | 192 times, 177 of them over the slope | 20, 11 | |

- **What *held* breaks**: he presses the recovery just above a ledge or the platform, 60 above the floor he left. *Held* says he is 70 to 80 up, and
  he recovers into the air (5210) and not onto the ground (5200).
- **What both break**: two flights up the slope. The twin's floor is flat, at the height of the slope where he lands. A tick earlier the slope under him is
  1 lower, so he is not down yet, and the twin is. No rule that asks for the ground at his own x can match it, so on a slope the twin is no judge.
- **By this page's own words** a rule is out if it breaks any hard case, and both do. On flat floors only *held* does. **The review chose *floor below***
  (2026-12-26), and `flights.py` holds the level to it: only up the slope may a flight end otherwise than its twin.
- **The control** fails as expected and in one way more: knocked down, he comes to rest on the floor in state 5050 and stays in it for ever, his speed
  growing. It also stops 0.02 above or below every floor (Godot's safe margin), and he stands on a ledge by the corner of his box, his axis over the edge.

**Corrected after the first runs**, all in the check and none in the level: the player ticked the world twice; a flight began with its new state only
announced, so that he still counted as standing; a twin that starts below its floor, which no fight has, is now told the floor he left until he falls; the
recovery key came a tick early; `past_platform` landed too near an edge; and the model kept *held*'s first height unrounded. The model's counts
were 148 and 549 before the last three, and are 150 and 507 now. The one answer between them and the traces is a height of exactly -20, which the
model's own rounding misses.

### Numbers expected for Bola

From his own constants: 7 up, gravity 0.25, walking 2 a tick. Moves are counted from the tick he leaves.

| Flight | Lands on move | `Pos Y` there | Speed after it |
|---|---|---|---|
| walks off a drop of 60 1/3 | 23 | 2.918 | 5.75 |
| walks off a drop of 120 2/3 | 32 | 3.332 | 8 |
| jumps and comes back to the same floor | 57 | exactly 0 | 7.25 |
| jumps up onto a platform 60 1/3 higher | 47 | 1.582 | 4.75 |
| jumps from that platform down to the floor | 65 | 4.668 | 9.25 |

His highest point is 101.5 above where he started, so he cannot reach a ledge 120 2/3 higher.

### The scenes

`check/run.gd` plays them with scripted keys, `check/check.py` holds what each must show, worked out apart from the runtime. The level
(`level/level.tscn`) has a floor at 0, ledges 60 1/3 and 120 2/3 high, a pit, a slope of 2 in 5 up to a plateau, a platform one jumps through,
66 2/3 high, a ceiling and walls. A second Bola only where a scene names the other one.

| Scene | Expected |
|---|---|
| `walk_off`, `walk_down` | the first two flights above, from the upper ledge to the floor and from it to the lower ledge |
| `jump`, `jump_ledge` | 57 moves and exactly 0, on the floor and on the ledge in thirds |
| `jump_up`, `through` | onto the lower ledge on move 47; up through the platform and onto it on move 46, 3.417 past it |
| `wall` | he walks on the spot, his axis 10 from the wall |
| `corner` | falling beside the lower ledge's corner, his feet still over its top as he comes within 10 of it: he goes on to 95.5, 4.5 from it, no further, is not pushed out again, and lands |
| `attack_fall` | the slide kick at the upper ledge: he goes on kicking in the air, state 440 with type A and without control, until the kick's tick 33, where its own StateTypeSet ends the attack; then state 50 with control, and down on the far floor (the owner, 2026-12-26; before, he fell in state 50 from the edge on) |
| `attack_land` | the same over an edge 30 high: he lands in 52 out of the kick, never in 50 |
| `attack_after` | the same, and after he has landed a crouching attack lifts him by 20: the level leaves him there |
| `attack_ends`, `attack_next`, `attack_hit` | an attack whose animation ends in the air: into 50 then; the kick changed in the air into another attack of the ground: that one goes on, falls, and ends in 50; hit in the kick: 5050, and he lies as after any fall |
| `air_left`, `air_none` | an air attack whose state has `facep2 = 1`: he strikes to the side that is held, away from the other one; with nothing held he keeps his side, though the other one is behind him |
| `hit_fall` | the other one, hit at the lower ledge's edge: goes into 5040 and lands standing |
| `lying_fall` | lying in 5110, sliding: goes into 5050 and lands once he is 25 below the floor |
| `land_fall` | landing at the edge at 4 along, he slides over it before he has control: from state 52 into 50, and 54 down onto the platform beside the ledge in 22 moves, 3.75 past it (first written as the floor: the platform was forgotten) |
| `passed_edge` | knocked down through the lower ledge's top and out over its edge while still less than 25 below it: he measures from the ledge until the edge, then from the floor at 0, and lands once he is 25 below that |
| `passed_again` | 11.25 below the floor in state 5050, thrown up again past the platform beside him: he is over the floor again, so it is the platform he falls to, and he lands 25 below it |
| `just_under` | rises to 0.4 under the platform's top and falls: he was never over it, and it is the floor he lands on |
| `two_tops` | in one tick past the platform's top, which he was under, and a lower one, which he was over: he lands on the lower one |
| `next_block` | knocked down onto two blocks side by side, 20 high: he sinks into the first, goes on under its top into the second, and lands on it once he is 25 below |
| `mover_under` | one 0.2 over the lift as it rises by 0.43 lands on it on that tick |
| `above_later` | the lift takes him over the other one: P2 until he is more than 50 up, though neither moves along |
| `dead`, `far`, `above` | who is P2: nobody from the tick after the other one's life is 0; only one within 320; nobody 60 further up |
| `comes_again` | the dead one is there lying for 60 ticks and then no more; nobody is P2; on the 181st tick after he went another stands where he began, with control, as number 3, and is P2 |
| `leap_thin` | the same into a wall 4 thick: stopped at 30, 10 before it |
| `leap_gap` | the same from a block 30 high over a gap of 40 to another as high: he ends standing on it, at 75, and was in no state but 0 (2026-12-29) |
| `leap` | put 100 further on at once, with no speed, he is stopped by the ledge's side at 90 |
| `pit` | `Pos Y` below 0 on every tick, no landing, then back at the start |
| `slope`, `slope_down` | never in the air, on the slope's own height at every x, `Pos Y` exactly 0 |
| `ceiling` | from a floor at -20 his feet stop at -50, and he lands 16 moves later |

In all of them `Pos Y` is exactly 0 on every tick he stands, and below 0 on every tick he falls.

**Run**: `check/check.sh <folder>`, all as expected, and byte for byte the same with physics at 30, 60 and 120 a
second. The two rules' traces differ in `jump_up`, `through`, `mover_jump`, `attack_fall`, `attack_next`, `attack_hit` and `land_fall` alone: where he rises past a surface, and where he falls off a ledge over another floor. Two corrections after the first run, neither
of what he does: a trace's line is written at the tick's end, when state 52 has already put him on the floor, so the check works out what
the landing read from the tick before; and `jump_up` held up until it jumped again, onto the next ledge.

**What the scenes for the review's six errors found (run).** On the level as it was, 25 of 28 were as expected. Three things were wrong in the level, and
are changed: a slide kick that was to stop at a ledge slipped off it once the kick was no attack any more (the setting that stopped him is gone since); a dead enemy stayed P2 as long as nobody moved along, and one taken up by a lift too (the lists of who is near are dropped every
tick now); and an enemy whose life is 0 still counted on the tick before the world marks him dead. Three things were wrong in the checks: one who lies
bounces, so `Pos Y` 0 is asked only of one who stands or crouches; one who was put into state 5110 kept his control; and `next_block` was built with one block
of its two, because Godot connects a function to a signal only once whatever is bound to it, and with the join before the place where he sinks. The engine
had printed an error for that and the run still passed: an engine error in a scene's log fails the scene now.

**Planted errors** (`check/plants.py <work folder> --jobs 2`, about four minutes, **run**): 28 changes to `level_environment.gd`, one at a time, each held against the scenes, the
flights and the keyboard; eight are the review's. All 28 were caught. Before the scenes for a slide out of a
landing, `next_block` and `mover_under` were there it was 24. With the ledge's setting gone there are 27: two that were about it are replaced by two in which one who attacks, or has no control, stays over nothing: 27 of 27 caught. With attacks that go on over a ledge, and the side that is held, there are 35: 35 of 35 caught.

**The review of stop 1** (2026-12-26) planted twelve errors of its own and ten were caught by nothing. Now (**run**): three new scenes (`passed_again`, `just_under`,
`two_tops`) and a stricter `corner` catch four; two were lines that could do nothing, and they are gone, every trace the same bytes without them (the ground looked up
right after a ledge, which the end of the same turn does; the speed taken from one who is put back, which his state 0 does); one is about a throw and is the throw's
(below); two are the next check's. With them and three more there are 48 planted errors, some in `level.gd`, and 48 of 48 are caught.

**With the plain bodies and with who comes and goes** the errors planted are also in the stand-in, the bodies, the arena's drawing and sounds, and the runtime's `World.join` and `World.leave`: one for each thing one is given
or that is cleared. **Run**: 142 of 142 are caught, those the review of stop 2 asked for among them. Nine were not at first: a new or a sharper scene for each of six, a script error beside good results
counts for two, and one line that did nothing is gone. The sweep's own deletions of the new lines in the runtime and in the arena's drawing and sounds (84), held against `come_and_go.sh`: 13 passed it. Three have a check now, one is
the arena's own (its smoke test catches it), one is a default that `start_match` writes over, and eight are lines of `reset_round` that only moved: the fights' tests are for those, and
`docs/port-map.md` names the one they do not check, the first animation of a character with no action 0.

**Another size** (`check/scale.py <work folder>`, **run**): Bola's scale is 1, so nothing told whether the level turns its units into a character's. In a copy he is declared at 640 by 480 and the
level made half as big for him, so in his own units nothing changes: 44 of 44 scenes have the same bytes. It takes the engine's own defaults that go by the scale
out of the comparison. One place was wrong and is right now: whoever falls out of the level was found by his own number for the height, not the level's.

(These runs, and the 216,000 ticks further down, pressed one button at a time. So they said nothing about any move that asks for two: "Full power".)

**Random keys** (`check/random.sh <folder> 15000`, eight runs, 120,000 ticks, **run**) found what no scene had: beside a ledge's corner he
fell into the ledge, and stayed inside for thousands of ticks. The lowest ray for walls was a step above the feet in the air too, and went over the
corner. In the air it is at the feet now, and nothing breaks: nobody inside a wall above his floor, nobody standing off the ground, no fall in
state 50 past the ground, no move of more than 60 in a tick. Run again after the changes above, another 120,000 ticks: nothing breaks. The only stops are state 1600's.
Once attacks went on over a ledge, those runs were counted: 5 at the most in one of them. Two more runs (`edges`) put him beside an edge with an attack pressed, again and again:
31 attacks over a ledge, 18 of them the slide kick, and nothing breaks in the ten runs, 150,000 ticks.

**The keyboard** (`check/keys.gd`, **run**): real key events through Godot's input; the arrows, a punch, Shift, 3, F1 and F5 each do what
the table above says.

## Three ways to ask the level

`check/queries.gd` asks the same things by a ray at his axis (`intersect_ray`), by moving his box (`cast_motion`), and by a body's own move
(`body_test_motion`, which `move_and_slide` is made of). His box is 20 wide and 50 high. **Expected**, before any was asked:

| Question | Ray | Box moved | Body's move |
|---|---|---|---|
| A floor's height, 60 1/3 | to the 32-bit float | off: Godot halves the way eight times and stops, so by up to 1/256 of the move | off by that and the safe margin |
| A slope of 2 in 5 under his axis | the slope there | 4 too high: the corner of the box rests on it | the same |
| His axis just past a ledge | nothing under him | the ledge, for 10 more | the same |
| A shelf 4 thick, between two of the rays for walls | **goes through it** | stops | stops |
| A platform from below | the caller must leave its layer out | the same | passes, by its one-way flag |
| Starting inside a wall | the ray ignores that shape | ignores it | pushes him out |

So floors by the ray, for a height must be exact; for walls the ray's weakness is the shelf, and the box finds it. The cost of each is measured, and of the
rays one of his turns asks for.

**Run**, all as expected: the box and the body stop 0.16 short of a floor 20 below (a move of 40), rest 4.06 too high on the slope, stand on a ledge the axis has left, and find the
shelf the rays go through. From inside a wall the body is pushed on, 14.8 of the 20 it asked for.

One question was added after these, and it decides the walls. He has dropped beside a ledge, his axis 5 from it, and moves back towards it. **The ray stops him; the moved box
goes 20, right into the ledge**, for Godot leaves out every shape the box already overlaps. The body's move pushes him 4.9 away instead. So:

**The configuration that works**: rays for floors and for walls, from the axis. **Its limit**: a shelf thinner than the space between two rays, 10 of his units, can pass between them. The space is a
number of the level's (`RAY_SPACE`), to be set below its thinnest tile.

## A platform that moves

Two in the level, moved by the world's tick: one from side to side over the floor, one up and down in the pit. **Expected**: one who stands on it has `Pos Y` exactly 0
on every tick and goes with it, x and y; the same bytes at 30, 60 and 120. In a hit pause he goes with it and his state's time stands still; in a super pause
it stops. Rising, it takes up one who falls onto it: he lands, and does not go through it. When Godot moves it once a frame, the bytes at 30 differ, by up to one
tick of its way.

**Run** (`mover_side`, `mover_lift`, `mover_jump`, `mover_hit`, `mover_super` of `check/run.gd`): all as expected, and the same bytes at the three rates. Moved by Godot's frames, the bytes at
60 are the same and at 30 half of the ticks or more differ, by up to 0.42 and 0.43, one tick of the way; no state did. The world settles its pauses after it asks for the round's step, so
the level works out for itself whether this tick is held. Bola's supers cannot run yet, each for something that is not ported, so the super pause is asked for as their controller does.

## No enemy near: P2 not there, or a stand-in far away

With nobody in reach `P2` is no one, and in IKEMEN GO every trigger that asks about it is false, a "not equal" too. **Expected**: Bola loses moves, for 12 of
his triggers ask that `P2StateType != L`, 5 that `P2MoveType != H` and 8 that P2 is further than 100 or 220. With one who stands idle and far away they hold. The same random
keys are played both ways, and each move he then does in one and not in the other is listed.

**Run** (`check/absent.gd`), and **the expectation was wrong**: 189 plays, each button and pair from standing, crouching, running and the air and after five motions, 30 states entered, and not
one comes out otherwise. (Played one by one, not by random keys: a difference there would have hidden every later one.) Nearly all of those triggers stand in the code by which Bola plays
himself (`var(55)`); on the keyboard only his throw asks for P2. So for a hero a person plays either will do, and the level keeps "no one", which is IKEMEN GO's own answer. For an enemy that plays
itself the question is open, and belongs to the second stop.

## A jump of the reference in the air

Between two readings of `Pos Y` the reference can change, and a number kept from the first is then wrong. Counted by a text
search over 51 characters, comparisons left out because they keep a truth value and not a height:

- **Keep the number in a variable:** 5 (both Bolas, `dio`, `vegettob2`, `DivineAthena`).
- **Set a speed from it**, which lasts: 2 (`dio`, `DivineMorrigan`, `-pos y/5.0`).
- **Subtract someone else's `Pos Y` from their own:** 13. Another kind of break: each reads his own ground, so between two
  heights it is no longer a distance in the world. `P2Dist Y` still is.

Both rules have such jumps; *held* has fewer. Every tick where the reference changes in the air is counted for both.

## Movement outside a character's own turn

`pos_update` is the end of his own move. After it he is moved by the player push, the binds, a hit's offsets and a moving
platform, and a frozen character's `pos_update` does not run at all.

- **Walls are where `x_screen_bound` is.** IKEMEN GO calls it at the end of each turn, a held or frozen one's too, after each push, and at the
  end of each frame for everyone. The same calls ask the level about walls and find the floor again.
- **The sweep starts at the last place the level accepted**, which the platformer's side keeps itself. `old_pos` cannot serve: `PosSet`
  and the binds overwrite it. So `PosAdd` and `PosSet` do not carry him through a thin wall either. **Fails if** a
  `PosAdd` of 100 crosses a wall 4 units thick.
- **Pushed off a ledge:** the floor is gone after the push, and he walks off in his next turn. Until then `Pos Y` is still 0.
- **A held body** is put in place after the holder's own bound, so it can be inside a wall within the tick, and the frame's last
  bound brings it back to the wall. Who should move it is a question of the second stop.
- **A wall is met by rays from his axis outward**, on the side he moves to, up to a half width. He is never pushed out
  of anything: one who has just walked off still overlaps the ledge behind him.
- **A ceiling** stops his head (`size.height`) and takes his upward speed.

## Hit pause and super pause on a moving platform

- **Hit pause:** he is frozen and the platform is not. It carries him, x and y, and the reference with him. IKEMEN GO's
  platforms carry one in a hit pause too, since hit detection runs then (char.go 12408, 13744; **read**). **Fails if**
  `Pos Y` is not exactly 0, or his state changes because of it.
- **Super pause and pause:** the level's platforms move by the world's tick, and the world is paused, so they stop. A game that
  moves its platforms itself carries the frozen as in a hit pause.

## Who leaves and who comes

The runtime's world was given its players before the match and had no way to take one out or put one in, and IKEMEN GO has none either: its
`Char.destroy` returns at once for a player that is no helper (char.go 6772; **read**). A probe did both by hand (at efdee49; **run**): one who left stayed in `NumTarget`, his effects went with him, he was freed,
and one who came late had id 0, no life and no animation. So the runtime has two calls of its own now, for any game: **`World.join(entity, side)`** and **`World.leave(entity)`**.
A fight calls neither. They follow what `Char.destroy` does for a helper.

**Expected**, written before either existed (`check/come_and_go.gd`):

| Scene | Expected |
|---|---|
| `joins` | with two there (numbers 0 and 1, ids 56 and 57): number 3, id 58, side 2, life 1000 of 1000, power 0 and palette 3, whatever he brought with him; in state 5900 with action 0, his variables and targets empty. `EnemyNear` finds him at once, though nobody has moved, and he walks by his keys |
| `numbers` | on side 2 the numbers 3 and 5, on side 1 number 2, for the side is the number's parity to the win types, `Win`, `Lose` and `HitAdd`. After 5 and 1 have left, the next is 7, with the next id: neither is used twice. A side there is not is refused, and one who is in a world already. One who has left may come again, as a new one |
| `no_number` | `add_player`, by which a match gets its first players, refuses by name a number that is not of the side; side 0 is no side and takes any |
| `leaves` | `NumTarget` is 0 and P2 the next one, at once; his number is out of every list; he is freed, and one still held on to is not; leaving twice is refused |
| `last_hit` | he kicks the hero and leaves on the same tick: the hero goes through his own hit states and stands again |
| `falling` | flung by Bola's five blows, the hero is in his state 821 as he leaves: he goes on in it, then into his own fall, and gets up. The character's data lives as long as somebody is in its states |
| `held`, `last_throw` | in Bola's hold (820) as he leaves: **the hero stays in it for ever**. The state lets go only while `PlayerID(GetHitVar(ChainID)), StateNo` has an answer, and with him gone it has none. It would be the same in IKEMEN GO for a helper who throws. So the level's rule below asks for this too |
| `bound` | held by a bind as well: into his own 5050 as he leaves, as `Char.destroy` does it (6787-6792) |
| `helper_hit` | the last helper of his Demi has hit the hero, and he leaves on that tick: his helpers, four by then, go with him, and nobody has the hero as a target. The hero goes on in his state 3021, up to 80, loses half his life on the 101st tick, and gets up by his own states |
| `helper_holds` | held by a bind to that helper as well: into his own 5050, as `bound`. A helper's targets are let go one by one only then; at a round's start IKEMEN GO forgets them first (`clearPlayerAssets`) |
| `helper_victim` | the other way round: the hero's Demi has hit the other one, and that one leaves on the tick of the hit. The helper has no target any more, goes to 3022 all the same and ends when it would have. Then a third one, who leaves 60 ticks after the hit, 48 up, with no helper there any more. Both are freed, and the hero is as he was |
| `effects`, `bound_effect` | his effects go with him, the hero's stay. The hero's own effect that follows the one who leaves stays where it was and ends by its own time (char.go 1987-1998: with nobody of that id its place is not set; **read**) |
| `inside` | asked for in the middle of a frame, both say no, loudly, and change nothing. Between two frames both do it. One who has left is refused when he comes again, for he has an id: he would bring the variables a round keeps, his last P2 and more. A game makes a new entity |
| `keys` | one with other commands than theirs: the others' lists of their keys by his commands come with him and go with him |
| `power` | each of two enemies holds his own, 100 and 300: `World.power_share` is off in the level. IKEMEN GO has the same setting, `Team.PowerShare` (char.go 5486-5495; **read**), on by default and in every fight here. On, the side's first player holds it for all, and without him it stops by name |
| `enemy` | `Enemy(0)` in the level is the living one, as `EnemyNear`'s answer is; in a fight it is the first in player order, dead or not |
| `again` | two hundred join and leave: not one object more, and the last id is 257 |
| `over` | the level's own rule, below: what keeps one who is dead, each alone |
| `forgets` | gone from the level: his place, his palette in the drawing, and his sounds' players once they have ended. When the level begins again, with one there who had come in, it has the places of those who are there and no other, and its palettes are made anew |

**The level's own rule**: one who is dead is taken out once he has lain for a second, his effects and projectiles have ended, nobody is bound to him and nobody is in his states. **A game that takes one out earlier
cuts his effects off**, and may leave somebody in his states. Another comes in at the same place three seconds later. Whoever falls out at the level's bottom goes at once. A plain body that the game itself frees goes
on the next tick, held or not. **Expected** (`check/bodies.gd`):

| Scene | Expected |
|---|---|
| `kill` | two kicks take a box with 15 left: 0, never below; it falls, lies, is freed a second or so later, and P2 is nobody. Three seconds on, another box stands where the first began, with 200, and is P2 as number 3 |
| `freed` | the game frees a box in Bola's hold: he lets go (801) and stands within 20 ticks, and no error |
| `pit` | a box kicked into the pit is gone from the world and freed |

**Run**: 18 of 18 and 3 of 3. What did not go as written, and what it was:

- `kill`: the dead box lay in 5110 for ever. The stand-in's character had no action 5170, which the common state shows as one hits the ground after a bounce; with it he goes on to 5150. A living one gets up without it, so no scene before had shown it.
- `last_hit`: the damage is taken on the tick after the hit, so he leaves before it: the hero takes it all the same (1000, then 990). Nothing else of a hit waits between two ticks: a throw has the hero in the leaver's state by then.
- `again` first counted an object more for each: the level's own record of his place, which the scene had not dropped (`LevelEnvironment.forget`). **What a game's surroundings keep of an entity is the game's to drop**; the world keeps nothing.
- The arena's drawing and sounds, which the level uses, kept a palette's rows and up to 32 sound players for every number there had been. They drop them now, a cry heard to its end (`forgets`). And a character with no sounds at all was an error in them when he died.
- The rows `over` and `forgets` were written before their run and committed after it.
- **Random keys** (`check/random.sh <folder> 12000`, eighteen runs, 216,000 ticks, **run**; one button at a time, so no move that asks for two was ever played: "Full power"): in four of the runs the enemies have little life and he is put beside one of them again and again. 45 went and
  44 came in all, and every tick is held against this: as many are there and to come as at the beginning, no id is used twice, each stand-in has a body, and nothing is kept of one who is gone. It found one
  mistake that no scene had: when the level began again after a stop by name, it kept the places of those who had come in. Nobody could take one over, since who comes in is given his own. The end of `forgets` is that
  now, and with the correction nothing breaks. The 29 stops by name are all `Projectile` (that was before the projectiles).

## Plain bodies

`level/bodies/walker.gd` is an enemy as a game has it: a `CharacterBody2D` with its own gravity, health and walk, and nothing of vibugen in it. The node
`Victim` below it (`victim.gd`) lets a character hit and hold it. The level makes a **stand-in** for each (`stand_in.gd`): a whole character in the world, compiled
from `stand_in/` with vibugen's common states, with the body's size, its boxes and its life. While the body is free it moves itself, and before each tick the stand-in is put
where it is. From a hit or a hold until the stand-in has control again, the world moves it by the level's rules for a character, and the body is put where the stand-in is.
Four walk in the level itself: two balls 40 across, a box 22 by 65 on the upper ledge and a square of 28 on its corner.

**Expected**, written before any of it ran (`check/bodies.gd`, `check/bodies.sh`; units are the characters'):

| Scene | Expected |
|---|---|
| `kick_box`, `kick_ball`, `kick_turned` | Bola's light kick (230) reaches from 7 to 37 high and hits all three: 10 off the health, once, with the body's own signal. The body goes back **11.92** and then walks by itself again: 3, 2.55, 2.17, 1.84 and 1.57 (the stand-in's friction, .85), .80 (state 5001 slows by .6 from the slide's fifth tick), then less than 1, which counts as 0. It is taken for 20 to 25 ticks: 5 of the pause and 15 of the hit |
| `punch_box`, `punch_ball` | the light punch (200) reaches from 46 to 77 high: it hits the box, and goes **over the ball**, which is 40 high |
| `kick_wall` | 5 from the side of the lower ledge, it stops with its own side at the wall, its middle at 89 |
| `kick_ledge` | off the lower ledge, through the state of one hit in the air (5040), down to the floor; let go once, after it has landed |
| `kick_slope` | back along the slope by the same 11.92, on it on every tick. A box on a slope stands on its corner, its middle 4.4 over it; from the hit on its middle is on the slope, as a character's is |
| `kick_air` | falling as it is hit: the hit in the air, -3 along and -2 up, lands, stands, walks again |
| `walks_in` | a walking box meets him from behind: it goes at half its speed, 1/6 a tick, and he is pushed the other half |
| `throw_box`, `throw_ball` | holding forward up to it is Bola's throw (800, with no button): the body is in his state 820 and he in 810, his 30, its half width and up to 5 between them. With no blow it is let go after 12 ticks of the pause and 50 of the state, unhurt, where it was |
| `throw_blows` | five blows of 15 (811), and the fifth throws it (821, then 5035 and on): 75 off the health, on its back, up again, at least 50 away |
| `kick_air_edge` | the same, 2 before a ledge's edge: it lands (52), slides over the edge and is let go there with the speed of its slide. (Corrected after the run: it does not fall. Its middle is over the edge and its corner is not, so it makes one step of 2.17 by itself and stands, as Godot has it) |
| `throw_corner` | its middle over nothing, a corner on the ledge: the hold holds it there; let go, it falls as a character does (50), and its own physics finds the corner again. It ends where it was |
| `throw_bound` | the hold, and a bind of 100 ticks to him, 50 ahead and 20 up, given by hand (Bola has no `TargetBind`): it hangs there until the hold ends, and the bind with it, for one who is no longer hit is not bound; then it falls and stands |
| `own_loss` | it loses 50 by its own game, then 10 by the kick: 140 |
| `throw_slope` | **no throw**: Bola asks for `P2Dist Y = 0`, and two on a slope are never at one height. He pushes it up the slope |
| `p2` | of two, the nearer on the ledge 60 up is not his P2; the one on his own floor is |
| `waits_super`, `waits_pause`, `waits_one` | a pause of 30 ticks, and one of a single tick, called in Bola's turn as a controller of his would: the body that moves itself stands still on the same ticks as the level's platforms, and goes on with what it had. In the first it is falling, 2/9 a tick faster on each: the fall is the same with the 30 ticks taken out. In the second it walks, 1/3 a tick; another, whose game had its physics off, has them off after it too |
| `waits_fast` | the same at 120 of Godot's frames a second, two a tick: it stands still in every frame of the pause but the last, for Godot has it go on from the frame after the level's. So it is a frame early there, and at 60 exact |
| `waits_held` | `throw_box` with a pause of 10 in the hold: held 10 ticks longer, and in no tick does its own `_physics_process` run too. No scene lets it while the world moves the body |
| `goes_on` | in Bola's hit pause another one walks on, 1/3 on every tick |
| `life_back` | hit for 10 and given 5 back by a state while it is taken: 195, and one `hurt`, of 10 |
| `life_over` | its own game has given it 300, more than it began with: the kick leaves 290 |
| `throw_flag` | a body 10 wider on its right than on its left, and Bola behind it: it does not turn to him while it is free, faces him from the hold on, and its boxes are where its shape is on every tick |
| `air_slope` | hit in the air over the slope: while it is in the air the body is exactly where its stand-in is, also when its upper corner is already under the slope's height |
| `push_wall` | Bola stands 15 into one that is 5 from a wall, and each goes half of it: it stops at the wall, at 89, on every tick |
| `begins_again` | the level begins again with one to come, and again with one there: one body, one stand-in, nobody to come, and nobody comes in the next 400 ticks |
| `bound_edge` (`check/run.gd`) | the same beside a ledge, as high as its top: he stays there while he is bound, and falls when it is over |
| `bound_hit` (`check/run.gd`) | Bola hit in his own states and bound to the other one, 20 up: when the hit is over, and the bind with it, he falls. He does not stand there |
| `attack_held` (`check/run.gd`) | Bola seized in the air, in an attack that went over a ledge, into a thrower's state of the ground (820): it holds him where he is for its 50 ticks, and he falls once it lets go |

**The review of stop 2** (2026-12-26) asked for `waits_super` to `begins_again`. **Run**: 34 of 34. Before the change both pauses, `life_over` (which the review had not seen: the kick took 100, for a stand-in's life cannot go over what it began with)
and the end of `inside` were wrong, and the others were as they are, unchecked. Corrected after the run: `life_back` gave the 5 before the damage was taken, where they were lost at the full 200, and `throw_flag` expected one wide box where the outline
has one for each of the body's shapes. In every scene Bola now also finds, in his turn, a body that moves itself of the type of its state: without `state_change_2` in `StandIn.before` one that begins to fall counts as standing for a tick, and can be thrown.
**What the first version of the pauses had wrong**, though its scenes passed (7e2cbdf): they called the pause between two ticks, and a controller calls it in one. Called so, the body stood still one tick more
than the pause, from the tick of the call on. A planted error nothing caught led to it, a line that did the same as another. The scenes call it in Bola's turn now, and `waits_one` and `waits_held` are new.

**Run.** 16 of 16 (`check/bodies.sh`) and `attack_held`, after these corrections. The kick's path is the hand-worked one on every tick: 3, 5.55, 7.72, 9.56, 11.13, 11.92.

- **A side's power belongs to its first player** (`Entity.power_owner`; IKEMEN GO's char.go 5486, **read**), so with Bola alone and the enemies numbered from 3, the first hit stopped the run by name. They are
  numbered 1, 3, 5 now. If number 1 leaves, the next hit stops again: this belongs to "Who leaves and who comes".
- **Mine in the level, fixed**: a box let go on a slope had its corner 4.4 inside it, and Godot pushed it 3 aside. The body stays on its corner now, taken or not (`rise`).
- **Mine in the expectations**: the one held is not in the pause, which holds the attacker alone, so the hold is 51 ticks and not 62. Bola runs out of his walk before the hold begins and
  pushes the body by up to 1.7. The lower ledge's right end is the upper one's wall, so `kick_ledge` and `throw_corner` moved to the upper ledge. And `throw_corner` is let go into 50, not 0, as the
  table says and the check did not.

**Boxes for a shape that is none** (`check/outline.gd`). A character is hit in upright boxes, so a round or turned body gets rows of them, each as wide as the shape is at its widest there: nothing of
the body is missed, and its corners reach out. Expected, from formulas, over all of Bola's 51 attack boxes and every whole distance:

| | rows | area | farthest out | hit from where it should not be |
|---|---|---|---|---|
| ball, 40 across | 1 or 2 | +27 % | 8.3 | 66 places, 3.4 % |
| | 4 | +19 % | 6.5 | 54, 2.8 % |
| | 8 | +11 % | 4.0 | 30, 1.6 % |
| square on its corner | 1 or 2 | +100 % | 14 | 204, 11.4 % |
| | 4 | +50 % | 7 | 144, 8.0 % |
| | 8 | +25 % | 3.5 | 54, 3.0 % |

Godot has no round polygon, and the ball is one of 24 corners here, 1 % smaller than a circle: its numbers may be up to that much off.

**Run**: the square is exactly the table. The ball is +29, +20 and +12 %, and 70, 58 and 34 places: up to 1.5 points over it, by its corners. No place was missed. The bodies here have four rows.

**The crowd's cost** (`check/crowd_bodies.gd`). Bola costs about 300 us a tick (21 of them 6.3 ms, below). A stand-in has the common file's states and one empty negative state, against his hundreds
of controllers. Expected: under 150 us each, so a tick with twenty is under 3.5 ms.

**Run** (2026-12-26, one desktop PC, the editor's build, at 51ee121 and at 090ff60 in turn, three rounds of each, a round kept only when the rest of the machine was idle just before and just after it), medians at 090ff60:

| Boxes | 0 | 1 | 5 | 10 | 20 |
|---|---|---|---|---|---|
| a tick of the level, us | 317 | 400 | 655 | 975 | 1,739 |
| the same, each box with Bola's commands to match its keys against | | | | 1,375 | 2,530 |

A box costs about **65 to 70 us**, of it 6 to put it in place and take it back; Godot's own move of it is another 14. Joining and leaving cost nothing: 51ee121, without them, gives 317, 401, 655, 964 and 1,710.
**None of it is a command list.** A stand-in has no keys, so it gets no list (`Entity.add_others_commands`), and Bola gets an empty one for it. One that played would cost 40 us more, for Bola's 101 commands.
With another program using a quarter of the processor, a box cost 100 to 110 us on both versions, and Bola alone no more than before.

**An enemy that plays itself** (`check/plays_itself.gd`): Bola by his own computer player with nobody there, with one 30,000 away, and with one 200 away. Nearly every choice it makes asks for P2's distance.
Expected: with nobody there the ones that ask `P2BodyDist X > n` or `P2MoveType != H` fail, so he stands; with one far away he walks or runs to him.

**Run, and both were wrong.** With nobody there he hops backward again and again (105 and 106 on 1,755 of 1,800 ticks) and is 423 away by the end. With one 30,000 away he throws his ball on the first tick (1210; the
ball is a helper's, which is not ported, so the run stops by name there). With one 200 away he fights: 11 states in 557 ticks, until he throws too. **So neither answer makes a computer player wait**: a game
has to hold it still itself until somebody is near. Nothing is built for it here: it is for Milestone 3's `EnemyAIAdapter`.

**What Bola's throw needs of the one thrown** (**read** from his states 800 to 827; the contract is Milestone 3's, and this settles nothing of it):

| He asks or does | In | A plain body gives it |
|---|---|---|
| `P2BodyDist X`, `P2Dist Y = 0`, `P2StateType` S or C, `P2MoveType != H` | the start of 800 | by its stand-in's place, width and state |
| puts it into his own states (`P2StateNo` 820), facing him | 800, 811 to 817 | the stand-in runs them; the body must stop moving itself |
| `ChangeAnim2` to 820 to 827: his pictures of the one held | 820, 822, 823, 827 | nothing: they are pictures of a Bola. The body shows its own; the times and boxes are his |
| `Target, StateNo`, `Anim`, `AnimElemNo`, `Pos`, `Command`, `GetHitVar(...)` | 810 to 817 | the stand-in; it has no commands, so it never struggles |
| `LifeAdd`, `DefenceMulSet`, damage | 811, 823 | the body's health |
| `PosSet`, `PosAdd`, velocities, `ScreenBound` | 819, 822, 823, 827 | the body is put where they put the stand-in |
| `SelfState` 0, 5035, 5110 | the end of each | the stand-in's own common states; at 0 with control the body moves itself again |

## Projectiles

Three of Bola's moves make a projectile: 1600, the stamp (down and b in the air, more than 20 up), 3010, the quake (forward and a+b, 200 power or more) and 3000, the beam (forward and x+y, 2,000 power).

**The model.** The orchestrator's decisions of 2026-12-28:

- **A projectile measures its height from the ground under the one who fires it**, `Entity.ground_y` at the moment it is made, and keeps that ground for as long as it lives, whatever the one who fired it stands on later. It counts where a
  height is given from the screen or the stage (`postype` left, right, front, back and None) and in `projheightbound`. From P1 or P2 the place is theirs, and the ground is in it already. With the ground at 0 a fight keeps its bytes.
- **The screen's edges are the camera's.** `_look_at_hero` moves the world's camera, and `World.frame` takes the edges from it as each tick begins, so `postype = back` is 160 units behind the camera's middle, whatever the shape of the window: a wider window shows more of the
  level and changes nothing in it.
- **Its reach stays the character's.** The stamp's box is 1,000 units to each side and 20 high, the quake's 1,000 to each side and up and down, the beam's 3,000 along and 44 high. In a fight that is "everywhere"; here it is three screens and more.
- **Walls, floors and ceilings do not stop it.** It meets characters, bodies with a stand-in, and other projectiles.

**Expected**, written before any of it ran here (`check/moves.gd`, `check/moves.sh`). Each scene is played by fingers on the touch controls. The damages are those of probe 79 in IKEMEN GO: the beam 4 a tick for 47 ticks (188), the quake
70 with 1,000 power (.07 of it), the stamp 40 and 7 more as the one who fell lands (10, less the half that a fall adds to the defence).

| Scene | Expected |
|---|---|
| `beam_box`, `beam_bola` | on the floor, 80 and 100 away: 47 hits of 4, one on each tick; the box has 12 of its 200 left, the second Bola 812 of 1,000. The beam is drawn on each of the 47 ticks, 3 times as long as its picture and as high, 30 units before where he stood as the tick began, behind him and before the other |
| `beam_wall` | the other stands on the lower ledge, 60 up, and he below it before its wall: the beam is 26 to 70 high, so it reaches the other's feet, through the wall: 188 |
| `beam_over` | he stands on the lower ledge and turns to a box on the floor: the beam goes over it (86 to 130 high; the box is 65), nothing is hit |
| `quake_box`, `quake_bola` | 70, once |
| `quake_far` | nobody there, 650 along: the projectile stays its 35 ticks |
| `stamp_box`, `stamp_bola` | 40, then 7 at the landing; once |
| `stamp_three` | two bodies and the second Bola at 100, 55 and 50 from him, on both sides: all three lose 40 on the same tick, once |
| `stamp_far` | nobody there, 650 along: it stays its 5 ticks |
| `stamp_left` | he looks to the left: the projectile is made at the screen's right edge |
| `stamp_ledge` | he stamps on the lower ledge, 60.33 up. The box is from 50 to 70 high: the second Bola on the ledge is hit, a box 65 high on the floor below is hit too, at its top, and a ball 40 high is not |
| `stamp_under` | he stamps on the floor: a ball there is hit, the second Bola on the ledge is not |

In every scene the projectile made at an edge is made 160 from the camera's middle and at the height of his ground, he loses nothing by it, and the level does not stop by name. **Each scene in a window of 1280x720, 2400x1080 and 960x720 gives the same bytes**: the state, place and life
of everyone and each projectile's place, on every tick.

**Expected of random keys** (`check/random.sh <folder> 12000`), before their run with the projectiles: no rule broken, and every stop by name is `Helper`. (They were not run so. They ran with two buttons and with and without full power: "Full power".)

**Run** (2026-12-29): 14 of 14 scenes in all three windows, after these corrections of mine, none of the level's or the runtime's:

- The page said that the beam is made 30 before his axis. It is 30 before where he **was** as the tick began, and he goes back by up to 3.5 in the same tick and up the slope behind him: 30.5 to 33.5. IKEMEN GO's trace has the same (probe 79a, ticks 370 to 398).
- The check forgot that a picture that looks left has a negative width.
- The three windows were one: without a display Godot does not change a window's size. The check gives the picture the size each window would show (1280x720, 1600x720, 1280x960) and looks whether it has it.

The height is held in a second way: `TestGroundShift` (`compiler/backend-godot`) plays probe 78's two fights on a ground at 0 and on one 64 lower, and everything but the heights is the same.

**Planted**, in the level's own checks (`check/plants.py`): the ground read as 0 in the projectile and in its place, a projectile that hits one and no other, one that is not drawn, and a camera that goes by the window's width. (The level also worked out the screen's edges itself once, which did nothing: `World.frame` takes them as each tick begins. A mistake planted there went by, so the line is gone. That they are taken from where
the camera is on that very tick, no scene shows: it stands still by the time any of his moves asks.)

## Full power

**The model** (the orchestrator's decision, 2026-12-29). The level is for trying the moves, so Bola has full power from the start (`Level.full_power`, on unless a check turns it off): at the start of each tick on which he has control the level sets
his power to his own most, `data.power` (3,000). Without control nothing is added, so he cannot go from one super straight into the next with power a fight would not give him. The level's only: the runtime, the backend and the arena know nothing of it.

**What it changes** (**read** in Bola's files). Within reach at once: the beam (2,000), the quake, which spends all there is and takes .07 of it, the two supers out of his hold (814 with x+y and 815 with a+b, 1,000 each), 817 out of 816 (down and x+y,
1,000), and the recovery (1500: y+b held with less than 999 life, 12 life for 100 power). Within reach too, and they stop the level by name: a+b on the ground with no direction (3200, bola.cmd 715; the last of the a+b moves, it asks for no direction) and
down with a+b (3020). 1210 asks for no power and stopped it before.

**What the screen says at such a stop**: first a line for a player, "This move is not ready yet. Starting again." (Bola Atomica, Flash and Demi were named by it until they came: "Helpers", "Demi"), below it, small, the technical line as before.

**Expected**, written before any of it ran (`check/moves.gd`, by touch as the scenes with a projectile, and in the same three windows). The damages are those IKEMEN GO gave in probes 68 (the hold's supers), 74 (the recovery) and 79 (.07 of the power):

| Scene | Expected |
|---|---|
| `full_quake` | on the second Bola: 210 (.07 of 3,000), where a quake with 1,000 took 70. His power is 0 on every tick of 3010 and 3,000 on the tick after he has control again |
| `full_box` | on a plain box with 200 life: one quake defeats it |
| `full_beam` | 47 hits of 4. His power is 1,000 on every tick of 3000, and 3,000 on the tick after he has control again |
| `hold_xy` | he walks into a box, holds it (800, 810) and x+y are pressed: 814, 816, 819. The box loses 20, then 27 as it lands. 2,000 power from 814's first tick until he has control |
| `hold_ab` | the same with a+b: 815, 819. The box loses 50, eleven times 8, then 10: 148 of its 200 |
| `hold_down` | (played on the plateau since its first run, see below) x+y, then down and x+y in 816: 817. The box loses 20, 60 and, landing, 40. 1,000 power from 817's first tick until he has control |
| `heal` | at 500 life, y+b by one finger between the two: 1500, once 12 life for 100 power, then control, and 3,000 again |
| `stop_ab`, `stop_down`, `stop_back` | a+b; down and a+b; *Lock facing*, back and x+y: the level stops by name at 3200, 3020 and 1210, for `Helper`, with the line above. Two seconds later it begins again, with full power |

**The end of the hold's supers has never been played in the level.** 819 puts him 200 behind the middle of the screen and 110 up (normal.sts 2037 and 2043), which in a fight is always empty stage. Here I expect: `PosSet` and `PosAdd` go through the same way as
every other move, so a wall between the two places stops him; the 110 are measured from his ground; he falls from there onto whatever is below him, the slope in the three scenes above, and has control within 60 ticks. No scene holds yet what happens where there is a wall
or the pit behind him: random keys look for that.

**Random keys.** `random.gd` holds one button at a time, so it can never have played a move that asks for two: none of these, nor the quake or the beam (**read**). It will press a second one with the first now and then. Eighteen runs as the app is, with full power, and
the same eighteen without it. Expected of both: no rule broken; every stop by name for `Helper`, in state 1210, 3020 or 3200 and no other; with full power more of them. Two of the rules must know of the new moves first: 816 puts him where the other one is and 819 behind
the screen's middle, each further at once than the 60 a tick that is allowed anyone else; and the second Bola, who has 1,000 life, is healed as the plain bodies are, since one quake takes 210.

**First runs** (2026-12-29, one window, the machine busy). Nine of the ten scenes gave what is written above at once, the place where 819 puts him too. Then:

- `hold_down` found **a limit of the level**. In 816 he puts himself where the one he threw is (`x = target, pos x`, `y = target, pos y`; normal.sts 1597). The box flew over the lower ledge's edge at 85 up, as high on every tick as in IKEMEN GO's fight,
  and he stayed at the ledge's side: a wall stops whoever is put somewhere too. And `Pos Y` is measured from each one's own ground, so with the box over the ledge and him over the floor he was 60 too low. 817 then hits nothing: the box loses 20 and
  27, and he has paid 1,000. On the plateau, where the ground is one height, it loses 20, 60 and 40. The scene is played there now, and the first place is a scene of its own, `hold_ledge`, which held what happened then. Since "A place taken from another's" 817 hits there too.
- 816 does not show between 817 and 819: they come in the same tick, as probe 68's page says.
- Random keys, pressing two buttons at last, played 1700 (x+y with no direction; it asks for no power and was always within reach). He slides up to 200 to one side and back on each tick, and **on the slope he ended inside it**: one who stands follows a floor 8 higher
  or lower in a tick, a slide of 40 up this slope rises 15, and under the slope lies the floor's own top, 8 or less from where he was.
- In a super's pause the plain bodies stand still, as they should, and `random.gd`'s rule did not know it: it had never met a pause. (This page first said that they were left switched off for up to 200 ticks after one. That was a guess, and wrong.) From reading, and in no
  run: with two ticks in a frame (physics at 30), a body hit in the one after a pause's last would be switched on for that frame while the world holds it. It is not any more.
- **Thrown out of the level by his own super.** From the floor at 90 he threw the box with x+y onto the plateau (seed 14). 816 put him where the box was along, 19 over his own ground, which is inside the plateau: a ray down from inside a shape does not see it, so his
  ground was the level's bottom, at 300, and a few ticks later he was out of the level and stood where he had begun.
- A plain body has 200 life and one quake takes 210, so a body may die: the rule is for the two Bolas only.

**The orchestrator's answers** (2026-12-29): `hold_ledge` stays as it is for now, and a place taken from another's place becomes a small step of its own, before the helpers. A slide goes over a gap as it did before: he stays as high as he was, and only where he
ends counts (`leap_gap`).

**Random keys on the mended level** (eighteen runs of 12,000 with full power, eighteen without, **run**): every stop is one of the three, 38 of them with full power and 13 without. One rule broke, five times in five runs: at the end of the stamp he was in state 0 for a tick,
standing on nothing. He had stamped onto something that moves. 1600 counts as in the air to its end, and the level took along only who stands, so the platform over the start slid away under him, he hung there until the move was over and then fell.

**Expected**, before its run: whoever rests on something that moves, at its height and with no speed up or down, goes along with it, whatever his state's type. `stamp_mover`: he stands on the platform over the start, which moves, jumps and stamps on it. From the landing until he has
control again he stays at the same place on it, and he ends standing on it. Every other scene keeps its bytes. Random keys, the same thirty-six runs: no rule broken.

**Run:** `stamp_mover` failed before the change and is as expected after it, and every older scene kept its bytes. **Random keys were not as expected:** with full power no rule broke, without it the same one broke in two of the eighteen runs. The stamp comes through the surface on one
tick and is put on it on the next, and between the two the surface has moved: the lift by 0.43, and the platform's edge from under him. The level looks for the ground again only under one whose state is of the ground.

**Expected**, before its run, of one rule for both: whoever is at his ground's height with no speed up or down rests on it, whatever his state's type, and the level looks for his ground as it does for one who stands. `stamp_lift`: he jumps and stamps on the lift, and from the landing on he is on it,
at its height on every tick. `stamp_edge`: at -128.95 the platform's left edge passes under him between those two ticks; he goes on with the move in the air, falls, lands (52) on the floor at 0 before the move is over, and is never in state 0 above it. Every older scene keeps its bytes. Random keys, thirty-six
runs: no rule broken.

**Run:** both scenes failed before the change. The first try of the rule broke fourteen older scenes: one who has just walked off a ledge has no speed yet and is still at the old ground's height, so he rested on it. The ground below is now set as he walks off. With that all 32 scenes of `check/moves.gd` are as
expected in the three windows, the 44 scenes of `check/run.gd` and the 42 traces of the scenes with a projectile keep their bytes, and **random keys broke no rule**: eighteen runs of 12,000 ticks with full power, 40 stops by name (20 in 3200, 16 in 3020, 4 in 1210), and eighteen without it, 14 stops
(12, 1 and 1).

The projectile stays at the height where the stamp made it while the lift moves on, as one in IKEMEN GO stays where it was made.

**Planted** (`check/plants.py`, 157 mistakes now, **run**): each is caught. 148 of them ran on the level as it was before full power, 147 caught; the 117 in the level's own files ran again on the mended level, 115 caught. Each of the three that went by stood at a line that did nothing any more, and the line went, not the
question: the screen's edges, worked out a second time (above); and "is it free" before a pause's end lets a body go, which `go_on` asks again, later and better. The mistake planted there instead is caught by `waits_held`.
The script judges nothing now when a check writes nothing at all: while the machine shut down it had called nine mistakes caught by checks that never ran. (Tried with checks made silent: it stops and says "not judged". The nine ran again: each is caught by scenes that name it.)

**Two limits of Double Team**, held as they are today. It swings him about 100 to each side of where he stands, up to 200 from one tick to the next.

- `double_edge`: x+y with no direction at 480, 20 before the pit. The second tick of 1700 takes him to 500.9, past the edge: he falls (50, with control), leaves the level at its bottom and stands where he began, at 480. A dodge that costs nothing can so drop him into the pit.
- `double_wall`: at 85, where the lower ledge's side stops his axis at 90. A swing towards the wall is cut short and the next one back is not (`x = pos x + ...`), so he ends at -4.76, 90 from where he began. With no wall he ends about 10 from there. (The first
  run had him at 100, which is in the ledge: my mistake about where its side is.)

**Expected of the mended level**, written before its run: one who stands follows the ground along the whole of a long slide, in steps of 8. `double_slope`: 60 from the start x+y with no direction; in 1700 and after it he is never inside the slope or a wall, and he has control again.
A move of 8 or less asks the level what it asked before, so every other scene keeps its bytes. And whoever is put inside something solid, with nothing below, measures from its top. `hold_plateau`: seed 14's throw by touch, from 95 to the left: 814, 816 and 819, the box loses
20 and 27, he comes back 200 behind the screen's middle and 110 over the plateau's height, and has control within 60 ticks, not at the start. In 816 he may be inside something for one tick, and shows nothing then. Random keys as above: no rule broken, and only the three stops.

## A place taken from another's

**The rule** (the orchestrator's decision, 2026-12-30). A `PosSet` whose x reads another one's `pos x` and whose y reads another one's `pos y` puts him where that one is. In a fight all ground is one height and nothing is between the two; in a level both can differ. So:

1. His y is a height from the *other's* ground: the other's ground plus the value. That holds however the offset is written.
2. He is first where the other one is, on its ground, and under the surface it has just passed if it is. From there he goes to the place the two values give as in any move: along, then up or down, and only that move meets walls and ceilings.
3. With nobody found, everything is as it was.

The runtime says when it is so (`VibugenEnvironment.placed_by`, called with the one whose `pos y` the value reads first); the fight's surroundings do nothing. Who is himself the one found (`playerid` with his own id) is not placed by anybody.

**Who writes it** (**read**, a search of every character on disk): 141 `PosSet`s set y from another's `pos y`, in 32 folders, three of them copies of Bola: 88 bare, 53 with an offset. Every y is the other's height plus an offset, some with `ceil` around the height or the
offset first; none reads his own place, none reads two others, and x never reads another one than y does. Bola has two: 817 and 816 (`target`), and 1212, the helper of 1210 (`enemy(0)`, by its head).

**Left as it was**: y from another and x not (DivineLilith 3250, DivineMorrigan 3500: `y = root, pos y`). There his own ground is the one under him, and the height would have to be the other's: a branch that nothing else needs. So y still counts from his own ground there. x from another and
y not (62 in 35 folders): as it was too, a move along that walls stop.

**A y that reads two others**: nobody has one. The first that is read counts.

**Expected by touch** (`check/moves.gd`, three windows as the others), written before any of it is written in code or ran. 819's height is where it puts him on its first tick, 110 over the ground he took from the other one and 1 more:

| Scene | Expected |
|---|---|
| `hold_ledge` | 817 hits now: the box loses 20, 60 and, landing, 40. 814, 816, 817, 819. In 816 and 817 he is where the box was a tick ago, to the byte. 819 begins at -171.33 (111 over the lower ledge, not over the floor), flies 34 ticks forward, passes over the ledge's corner and lands on the ledge between 120 and 135 |
| `hold_xy` | the same throw without 817: 20 and 27 as before, but he is at the box's place in 816, 819 begins at -171.33 (before: -111), and he too lands on the lower ledge between 120 and 135 |
| `hold_plateau` | 20 and 27 as before. In 816 he is at the box's place and never inside anything; 819 begins at -177.67 as before |
| `hold_down` | the same bytes as before: both stand on the plateau |
| `hold_wall` | **on the other side of a wall.** From the plateau (he at -380, the box at -310) he throws the box to the right, over both ledges. When it is past 345, down and y in 816: a blow of 10 (`floor(5*2)`) that sends it straight down onto the floor behind the high ledge, at about 366. It loses 20, 10 and, landing, 28 (42 over 1.5). 814, 816, 819. The way back to the screen's middle less 197 meets the high ledge's right side: 819 begins at 343.33 and -111, he lands on the floor there, has control within 60 ticks, and walks |
| `hold_over` | **over the pit**, the level without its lift. The same throw, and no key. Past 500 the box is more than 320 over the level's bottom, so Bola's 822 lets it go (`pos y < - 320`), and he goes to 819 from there. It should be so: he comes back behind the screen's middle, over ground, and has control within 60 ticks, not at the start |
| `hold_pit` | the same without the lift, and down with x+y as the box is at 486: 817 begins with the box over the pit, and its blow sends it down at 15 a tick. It should be so: he comes back behind the screen's middle and has control there, not in the pit and not at the start |

**What I expect of the last two from reading the code**, which is not what should be:

- `hold_over`: his ground is the box's, and that is the level's bottom, 300. 819's `y = -110` from there is 190, under the floor. He goes from 501, -122 to about 260, and down: the high ledge's top (-120.67) is crossed on the way, so it is his ground, and 819's own `pos y > 0` puts him on it on the next
  tick. He ends on the high ledge with control, not in the pit; but on that one tick he is at 189, without 819's jump. The level does this today too, for x has always followed.
- `hold_pit`: the box is down after about 30 ticks and out of the level, he is a tick behind it, at about 283, and his 817 goes on for 5 more. Then 819 from 300: 190, and 197 back from the middle is 319. The floor's body ends at 133, so nothing is between: he is under the floor, falls, is out of the level, and stands where he
  began. **That is the start, by following.** If it comes out so, it goes to the orchestrator before anything is mended.

**Every other scene keeps its bytes**: all of `check/moves.gd` but `hold_xy`, `hold_ledge` and `hold_plateau`, and all of `check/run.gd`, `check/bodies.gd`, `check/come_and_go.gd` and the flights. No other state of Bola's that the level can reach takes a place from another.

**Expected of the level asked directly** (`check/places.gd`): he is given the two values and the one they come from, and then moves; places in units, he is 50 high and stops with his axis 10 from a wall.

| Case | The other one | Offset | He ends | His ground |
|---|---|---|---|---|
| higher ground, a wall between them | on the lower ledge, 150, -60.33 | none | 150, -60.33 | -60.33 |
| a wall in the offset's way | on the floor at 60, he on the ledge | 60 along | 90, 0 | 0 |
| a ceiling in the offset's way | under the ceiling at 715, -20 (its underside is at -100) | 60 up | 715, -50 | -20 |
| the ceiling in his head already | in the air at 715, -70 | none | 715, -70 | -20 |
| and further up | the same | 30 up | 715, -70: no higher than the other one is | -20 |
| and past it | the same | 100 up | 715, -70 | -20 |
| off the ledge by the offset | on the lower ledge, 110, -60.33 | -40 along, 10 up | 70, -70.33 | 0 |
| over a gap | in the air over the pit, 540, -40, no lift | none | 540, -40 | 300 |
| landing on a platform | at 420, 2 under the platform's top it has passed (-66.67) | none | 420, -64.67 | -66.67 |
| landing on a ledge | at 150, 2 under the lower ledge's top | none | 150, -58.33 | -60.33 |
| in other units | the first case, the other one in units of half the size | none | 150, -60.33 | -60.33 |

From reading, the two with an offset up from inside the ceiling fail today: a ray that begins inside a shape does not see it, so he goes through. `_below`'s search for the top of what he is put into (`hold_plateau`, seed 14) should find nothing to do any more, since nobody is put into anything: if no scene and no
random run comes to it, it goes, and with it the question what it would do inside a ceiling.

**Expected of the three forms** (`TestPlacedBy`, the fixture `vgplace`): surroundings that write down who is named, and give him that one's ground. He is at 7, -3 on a ground at 0; the first enemy at 40, -100.5 on one at -64, so its `pos y` is -36.5; the second at 90, -20 on one at 32, so its is -52. They are 60 high and 16 wide to the front. (The characters on disk write the offset with `size.head.pos` and
`size.mid.pos`, which the backend cannot write yet; they come with the helpers.)

| x | y | Named | He is at |
|---|---|---|---|
| `target, pos x` | `target, pos y` | the first | 40, -100.5 |
| `enemy(0), pos x + 5` | `enemy(0), pos y - enemy(0), const(size.height) + 10` | the first | 45, -150.5 |
| `target, const(size.ground.front) + target, pos x` | `target, const(size.ground.front) + target, pos y` | the first | 56, -84.5 |
| `ceil(playerid(var(0)), pos x)` | `ceil(playerid(var(0)), pos y) - 20` | the first | 40, -120 |
| `enemynear, pos x` | `enemynear, pos y` | the first | 40, -100.5 |
| none | `enemy(0), pos y` | nobody | 7, -36.5 |
| `enemy(0), pos x` | none | nobody | 40, -3 |
| `target(99), pos x` | `target(99), pos y` | nobody | 0, 0 |
| `playerid(var(1)), pos x`, himself | `playerid(var(1)), pos y` | nobody | 7, -3 |
| `enemy(1), pos x` | `(enemy(1), pos y) + (enemy(0), pos y)` | the second | 90, -56.5 |
| `enemy(0), pos x` | `(enemy(1), pos y) + (enemy(0), pos y)` | the second | 40, -56.5 |
| `enemy(0), pos x` | `cond(var(2), (enemy(0), pos y), 5)`, var(2) 0 | nobody | 40, 5 |
| the same | the same, var(2) 1 | the first | 40, -100.5 |
| `target(99), pos x` | `enemy(0), pos y` | nobody | 0, -36.5 |
| `pos x` | `enemy(0), pos y` | nobody | 7, -36.5 |
| `enemy(0), pos x` | `pos y + (enemy(0), pos y)`, his own read first | the first | 40, -103.5 |
| `enemy(1), pos x`; then in the same state `enemy(0), pos x` | `enemy(1), pos y`; then `cond(var(2), (enemy(0), pos y), 5)`, var(2) 0 | the second, once | 40, 37 |

In a fight's surroundings the same seventeen give the place from his own ground, 0, in every one: that is what IKEMEN GO's `posSet.Run` does.

**The first run** (2026-12-30, **run**), before the pit is mended. The three forms: all seventeen, as written. By touch: `hold_ledge`, `hold_xy` and `hold_plateau` as written, `hold_down` the same bytes, and every scene that was there before keeps its bytes. What did not come out as written:

- `hold_wall`: he stops at the high ledge's right side, 343.33 and -111, but lands on the one-way platform behind it (-66.67), not on the floor: the page had forgotten the platform. The scene asks for that now. He has control there and walks.
- `hold_over` and `hold_pit` are what the reading said, not what they should be: one tick at 189, under the floor, and then the high ledge; and the start. The level as it was before this step does the same in both.
- The two cases with an offset up from inside the ceiling went through it, as the reading said: he ended at -100 and at -170. He looks up from his feet now, and never goes higher than he was: the twelve cases are as written, and no scene's bytes changed.
- `_below`'s search for the top of what he is in stays. No scene comes to it any more, but one of 36 random runs does (seed 14, 90, 2.5): an attack that goes on in the air over a ledge comes under the floor in the tick its state is of the ground again. That is the twelfth case.
- Random keys: 36 runs of 12,000 ticks, no rule broken. State 816 is no exception to "nobody stands in a wall" any more.

**Over nothing** (the orchestrator's decision, 2026-12-30, after the first run). One who follows another over a place with nothing below it goes with it, so his blows land there. The level keeps the last place where he had ground under him, one he followed to or, if there was none, one of his own, and that ground. When the following ends he goes
on from there: his heights count from that ground at once, and his way to where his state puts him begins at that place.

- **The following ends** on the first tick in which he runs and is not put where the other one is, or in which his own state puts him somewhere after that. The first is what 816 does (it changes state before its own `PosSet`), the second what 817 does if the other one is still in the pit as it ends: its `PosSet`, the change to 816 and
  the change to 819 come in one tick. His own `PosSet` first and the following one after it is following.
- **A tick in which he is held ends nothing**: a pause, or the pause of a hit, in which a `PosSet` without `ignorehitpause` does not run. Bola's have it, so only the direct cases show that.
- **Only one who followed on two ticks in a row or more is taken back.** One who goes to another's place once has chosen it: he acts from there and falls.
- **If his state puts him nowhere**, he is at that last place, at the height he had there.
- **His height is the pit's as long as he is there.** The first form of this gave him the old ground at once, and the run of `hold_pit` showed why that is wrong: on the tick after the box had gone he was 286 *under* that ground by his own `Pos y`, so a line of Bola's state -2 (`ss.sts` 1919, `pos y > 0`) put him at 0, still over the pit, and he fell
  in. So he keeps the other's ground, and only a `PosSet` y of his own, one that reads nobody, counts from the last ground: the runtime says so before it sets it (`places_itself`, which does nothing in a fight). That call is also what tells a place of his own from none. `placed_by` returns the ground that the y is over.
- A `PosSet` of his own that gives an x and no y is no place of his own here: he is taken back and that x is lost. No character that follows does it in the tick after (**read**, a search).

**Expected** (written before this is in the tree, and before any run of it):

| | Expected |
|---|---|
| `hold_over` | 816 as before. 819 begins at -111 or a little less, from the ground of the floor (0), never under it; that is under the top of the high ledge (-120.67), which he passes on his way, so 819's own `pos y > 0` puts him on the ledge on the next tick. He ends there with control. The camera's dip is gone with the tick at 189 |
| `hold_pit` | he follows down to about 286, the box loses 20 and 60 and is gone. 819 begins at x 319 at -111 or a little less, and he stands on the high ledge on the next tick, with control. Not in the pit, not at the start |
| the other scenes | the same bytes as in the first run |

And by the level asked directly. He follows, tick after tick, to 490, -40 (over the floor), 540, 100 and 540, 200 (over the pit); then comes one tick with a speed of 3 along:

| Then | He is at, after that tick | His ground |
|---|---|---|
| nothing | 490, -40 | 0 |
| his own place, 450, -30, in the last of those ticks after the following | 450, -30 in that tick, then 453, -30 | 0 |
| the same before the following | 540, 200 in that tick, then 490, -40 | 0 |
| his own place in the next tick | 453, -30 | 0 |
| five ticks in a pause, then he follows on to 540, 220, then nothing | 540, 200 in all five, 540, 220, then 490, -40 | 0 |
| the same in the pause of a hit | the same | 0 |
| (he followed only over the pit, from 480, 0) nothing | 480, 0 | 0 |
| (he went there once) nothing | 543, 200 | 300 |

In each of these ticks over the pit his `Pos y` says the pit: -100 at 540, 200.

**The ceiling, seen from the feet** (the first mend of it; what the flights said of it is below), must change no plain jump: 420, -50 to -60, with the platform's top at -66.67 between his feet and his head, and 90, -30 to -40, beside the low ledge whose top is as high as his middle. Both: he rises by 10, his speed stays, his ground is 0. The two bodies that move are of the layer one passes from below, so none of them is a
ceiling to one whom they come through.

**The third scene is not one by touch**: in this level the box has always left the pit before 817 ends (it falls 15 a tick and more, 817 lasts 11 ticks and 25 of the hit's pause), so the case of one tick is asked directly.

**The second run** (**run**): all seven scenes of the hold, the 22 places, and every other scene's bytes. In `hold_pit` he comes back at 292, not at 319: he is at 486 again for the 8 ticks that 817 still lasts, and the screen's middle has begun to follow him. Random keys: 36 runs of 12,000 ticks, no rule broken.

**The flights did not hold** (`check/flights.sh`, **run**): three broken in hard case 2, not two. `down_slope.fall`, tick 58: 5110, the twin 5101. The level before this step has two. A body that bounces is up to 25 under its ground, and on the slope a ray up from its feet begins in the floor's body and meets the slope's underside: a ceiling that is
none. No scene had a bounce there. So the ray begins at the head again, as it did before this step, and beside it the level asks whether the head is in something solid already: then he goes no higher. What that gives up: one whose head is *above* a ceiling that goes through his body goes on through it, as before. Expected now: the flights' lines as before
this step, to the letter, the 22 places, and every scene's bytes as in the second run.

**One more case for a fight's answer.** In all seventeen his own ground is 0, so a planted error that lets a fight answer 0 and not his ground is seen by none. So 1001 once more, in a fight's surroundings, with his ground at 16. Expected: 40, -20.5 (the other's `Pos y` is -36.5, over his own 16); with the error it would be 40, -36.5.

**Three planted errors that nothing caught** (**run**), each in the mend over the pit, so three cases more, expected before their run:

| He follows to | Then | He is at | His ground | The error it is for |
|---|---|---|---|---|
| 490, -40, then over the pit | his own place, 90, -30, in the last of those ticks | 343.33, -30 in that tick: the high ledge's side is at 333.33 and he is 10 wide; then 346.33 | 0 | that place not looked at until a tick later: he would be at 90 for that tick |
| over the pit from the first tick, after a walk of his own from 480 to 486 | nothing | 486, 0 | 0 | only a place he followed to is kept: 480 |
| 150, -80.33, over the low ledge, then over the pit | nothing | 150, -80.33 | -60.33 | the place is kept and its ground is not: 0 |

**Run**: the three cases are as expected, and the first two errors are caught. The third is not: put back, he has his ground looked for anew from where he is, so nothing there reads the kept one. Only a height his own state gives reads it, for that is
measured from it. One case more, expected before its run: he follows from over the low ledge, 150, -80.33, to the pit, and in the last of those ticks his state puts him at 150, 30 high: he is at 150, -90.33 in that tick and at 153, -90.33 in the next, his ground
-60.33. With the error he would be at -30, in the ledge.

**The third run, on what is in the level now** (**run**): the flights as before this step, to the letter; 26 of 26 places; 35 scenes by touch, 18 of coming and going and 34 with plain bodies as expected, every trace with the second run's bytes; the one more case for a fight. Random keys: 36 runs of 12,000 ticks,
no rule broken; they stop by name only in 1210, 3020 and 3200, which make helpers. **Planted** (`check/plants.py`, 177 mistakes now): 174 were caught, and the three above once their cases were there. A mistake is held against the quick checks first and is caught by the first one that fails: 32 minutes, six at a
time. All 177 have not run at once with the last four cases.

**Limits.** A state that takes only its y from another's place, with an x of its own, is not one that follows: its y is a height over its own ground, as in a fight. Bola's mask (1212) follows once helpers are there.

## Helpers

**The model** (the orchestrator's decisions, 2026-12-29 and 30). A helper of type normal goes through walls, floors and ceilings: it is a part of a move, an effect or a thing that is held to somebody. It has no ground of its own either: it takes the ground of whoever it is made by, held to or placed by
(`VibugenHelper.place`, `Entity.bind_to_player`, `placed_by`). `Enemy`, `EnemyNear` and `P2` give the nearest first, measured along the level from the one who asks, a helper from where its player stands; a fight keeps the players' order.

**Whose mask it is.** Flash hits everybody within 1,000 units of the screen's edge behind him, along and up, on one tick: in the level that is everybody around, through its floors, and not only who is seen. Bola makes one mask (1212), which puts itself on `enemy(0)`'s head on every tick. In a fight there is one enemy. Here it is the nearest when it is made, and from then on it stays that one's: a helper that has taken its place from somebody asks for
him first, however far he is, and dead too. When he leaves the level the helper ends with him, for there is nobody left to put it on.

**What is played** (`check/moves.gd`, by touch, three windows as the others). T is the first tick of a move's state.

- **Every tick of every scene with a helper**: an electron (7100) is at his place plus its own variables 21, along his facing, and 22; the 8000 is 40 above him; the mask is 5 before and 60 above the one who wears it (its size's head, and 10 down). **Run** in IKEMEN GO's own traces: 5,809 of 5,809 electrons
  (p81a to c) and 212 of 212 masks (p79a and b) are there. One who is pushed after the mask's turn has it a tick later where he is, for the push is the tick's last move.
- `flash_bola`: at -60, 0, the second Bola at 40, 0; the facing locked, back and x + y. 1210; he loses 10 on T + 15; the mask is there from T + 17 for 360 ticks, `var(13)`'s, and gone after. He has control again within 60 ticks.
- `flash_three`: at 0, 0, a ball at 45, Bola at 80, a box at -60, who came in the order Bola, box, ball: all three lose 10 on the same tick. The mask is on the ball, the nearest and the last who came, and stays on him while the hero jumps over him and somebody else is the nearest to the hero.
- `flash_high`: from 380 he hits Bola on the upper ledge, 60 along and 121 up, and a box 340 along on the floor: nobody is in his reach (320 along, 50 up), so he has no P2 and the mask is made at the level's 0, 0, where the box is near. It is on Bola's head: a helper counts from where its player stands, and with nobody in reach takes the nearest all the same.
- `flash_again`: the level begins again while the mask is on: no helper, and the level knows of none.
- `flash_box`: the box alone: the mask is at its head, 10 under its top.
- `flash_dies`: the second Bola has 11 of life, so the flash leaves him 1, and a kick kills him. The mask is on him as he falls and lies, and ends as he leaves the level.
- `flash_pit`: the box stands 40 behind him. With the mask on, he is put over the pit, so the box is nearer to the mask than he is: it goes with him all the same, and ends as he leaves.
- `atomica`: a + b three times. It costs 1,000 more each time (hiper.sts 659: 1,000 + 1,000 for each level he has), and the level gives him his 3,000 back as he has control, so he has 2,000, 1,000 and 0 left. The third time, from level 2 to 3, is in no trace of IKEMEN GO's: what is expected of it is only **read**. After each T + 71 there are one, two and three electrons and none of the level before; the 8000 is there from T + 1 to T + 80; he has control from T + 100, as in probe 81.
- `atomica_ledge`: once, on the lower ledge; then he walks off it to the left, and jumps: the electron is where it must be on every tick, over the ledge's ground, the floor's, and between them.
- `teleport_flat`: 3200 first, for 1200 asks for level 1. Then x + a, and forward from the next tick on, so nine ticks of it: from -120 to 60. `teleport_up`: with *Jump* held too, which is up on the touch controls, for their stick has none: to 60, 90 up, from where he falls. `teleport_wall`: from 0, forward: 90, at the lower ledge's wall.
- `teleport_ledge`: from 30, up and forward, is 180 along and 90 up, which would be over the lower ledge (60 high, from 100 on). **From reading the code**: he stops at its wall, at 90, and falls to the floor there, for the level asks for a wall at the height he leaves from. As Double Team's swing: held as it is today, and
  said here.
- `teleport_off`: from the lower ledge at 150, to the left and down: `y` adds nothing on the ground, so 180 along from 144, for he has walked 6 to turn round: to -36 with the ledge's height. **From reading**: he is over the edge, not in an attack, so he goes to 50 at once, on T + 11 and not T + 16, and falls to the floor.
- `teleport_pit`: from 380 to 560, over the pit: he falls into it and stands again where he began, his electron with him.
- `stop_down`: Demi with the second Bola 50 before him: it plays until its helper's blow meets him, and the level stops by name there. `stop_ab` and `stop_back` are gone: those moves play. (`stop_down` went too, with "Demi".)

**Every other scene keeps its bytes**: all of `check/moves.gd`'s others, `check/run.gd`, `check/bodies.gd`, `check/come_and_go.gd` and the flights.

**Expected of the level asked directly** (`check/places.gd`): *two solids over each other*, his head in the lower one and 100 to go up: he stays where he is. Before the mend he rises to the upper one's underside.

**Expected of random keys** (`check/random.sh <folder> 12000`): no rule broken, and every stop by name is "hit detection: a hit by a helper", as Demi's (3020) meets somebody; none in 1210 or 3200.

**Expected of the time** (`check/crowd_time.gd`, on the desktop): two Bolas with three electrons each and all their controllers take less than 4 ms a tick. If more, that is told, and nothing is made faster here.

**The planted errors**: one for each new rule of the level (a wall stops no helper, whose ground it has, whom it finds, in which order, that it ends with whom it stands by, what a new world forgets) and for the ceiling's mend. They run once with
the 177 older ones.

**The walking helper is a limit.** A helper that walks by its own speed goes over a ledge and stays at the height it was made at, and goes through walls.
Of 61 character folders with helpers on disk, 2 have one that begins in a standing state with a speed of its own (**read**, a search).

**What the runs gave.** The first of the touch scenes: 43 of 48 as expected. The other five, all mended before the second:

- `flash_three`: the hero pushes the ball at a tick's end, after the mask's turn, so the mask is there a tick later. That is said above now.
- `teleport_up`, `teleport_ledge`: the touch controls' stick has no up, *Jump* is it. The scenes hold it now.
- `teleport_off`: he walks 6 to turn round, so he goes from 144 to -36, not from 150 to -30.
- `stop_down`: the check had no place for that helper, and **the level told a player "This move", not "Demi"**: he had left the state by the time his helper hit. It asks his helpers' states too now.

Then 48 of 48 in three windows, 28 of 28 places, and every other scene, the flights, the bodies and the comings with the bytes they had. **On the screen** (seven pictures): the star over him, the electrons' trails, the white of Flash, the mask on Bola's
head and there still while others come, the teleport's afterimage.

**Planted**: 192 mistakes now, each caught. Two were not at first: the mask on a plain body's head was held against the number the plant changes (it is the body's own top now), and `World.leave` cleared a list of who hit whom twice, once in what it shares with a helper's end since: the older line is gone.

**Random keys**, 36 runs of 12,000 ticks, half with little power: no rule broken in the last, 279 enemies gone, 10 stops by name, all "a hit by a helper" in 3020. Before it three rules had to know the new moves: 1200 puts him up to 200 along, and a quake with three electrons takes 1,312. And they found **a mistake
of the level's from before**: with his feet exactly 1 under a platform's underside the look for a floor began on that edge, where Godot's ray answers with no normal, and it was taken for a floor: he was lifted by 1, for a tick. A surface that does not look up is none now (`check/places.gd`, "just under a ceiling").

**The time** (`check/crowd_time.gd` with `electrons`, the editor's build on the desktop, three runs, another project's tests beside them): two Bolas at level 3 with three electrons each take 2.3 to 2.5 ms a tick, 0.13 of it the level's answers.

### Demi

3020, down and a + b on the ground, for 2,000 power. What it is in a fight is probe 83's (`oracle/probes/p83-bola-demi.md`): he makes a helper 50 before him and 30 up on T + 42, which makes the next, a fifth bigger, ten ticks later, and so on to the fifth. Each goes a part of the way to P2. The fifth hits on T + 92, everybody its box meets. They are
in Bola's 3021 from then on: up by 0.8 a tick for 100 ticks, with nothing able to hit them. On T + 193 they lose half their life and go to their own 5050.

**What the level does with it.** Nothing new is asked of it. The chain goes through walls, floors and ceilings, as every helper of type normal does. It goes to the nearest one in his reach (320 along, 50 up or down), and with nobody there to the nearest of all, as every helper ("Whose mask it is"). Whoever is hit rises as in any state:
walls and ceilings stop him, platforms one jumps through do not, and he comes down on what is under him then.

**Expected** (`check/moves.gd`, by touch, three windows), written before any run of it. In every one: the five helpers, each on its 50 ticks and at its place, on his ground; the power 1,000 left; and those it hits, on each of the 100 ticks.

| Scene | Expected |
|---|---|
| `demi_bola` | the second Bola 50 before him: the first helper is on him, and so are the others. He loses 500, rises to 80 and comes down where he was |
| `demi_far` | 200 before him: the chain comes to 171 from where he stands, and its last box, 41 to each side, reaches him |
| `demi_box` | to the left, a plain box of 200 life, 90 away: it loses 100, rises and comes down as a character does |
| `demi_three` | a ball 45, Bola 80 before him, a box 60 behind: the chain goes to the ball, and both before him are hit on one tick, the ball for 100, Bola for 500. The box is not |
| `demi_ledge` | from the floor, Bola 80 before him and 60 up, on the lower ledge, out of his own reach: the chain goes to him all the same, up as well. He rises from the ledge and comes down on it (*) |
| `demi_ceiling` | under the low ceiling, from the far floor at -20: he rises to -50, where his head is at the ceiling, and stays there until T + 192. He comes down on the far floor |
| `demi_platform` | under the platform one jumps through, whose top is 66 2/3 up: he rises through it to 80, and comes down **on it** |
| `demi_floors` | from the floor, Bola 63 before him under the platform one jumps through, a box on it, 22 farther: the chain goes to Bola, and the last box, whose top is 71 up, reaches 4 through the platform. Both are hit on one tick, Bola for 500, the box for 100. Both come down on the platform, and push each other apart there (**) |
| `demi_pit` | hit on the floor, and 20 ticks later put over the pit, as if he had been hit in the air there: he rises there like any other, loses his half, falls into the pit from 80 up and is out of the level |
| `demi_alone` | nobody: five helpers at one place, and nothing else |
| `stop` | the level told of something not ported: it stops by name, says so, and begins again after two seconds. No move does that now, so the check has it reached |

Every other scene keeps its bytes. **Expected of random keys**: no rule broken and no stop at all.

(**) Written first with the box 47 farther, and it was not hit: the fifth's outline is four boxes, and only the middle one, 31 wide, is that high; at the sides it ends at 51.

(*) Written first as a chain that stays where it began, for want of a P2: the rule of a helper's nearest was forgotten. The first run showed it; the other eight scenes were as written.

**Three things the review asked about** (2026-12-31, `demi_floors`, `demi_pit` and `helper_victim` written before their run):

- *A blow through a floor.* The chain goes through floors, and so does its last box: whoever it meets is hit, on whatever floor (`demi_ledge`, `demi_floors`), as with Flash. No rule is made of it.
- *A plain body* has none of Bola's states and pictures. It is put into **his** 3021 with **his** data, as with every other state of his, and `ChangeAnim2` gives it his 3023, whose times and boxes it has while the body shows its own picture ("Plain bodies"). Every scene checks 3021 and 3023 on each of the 100 ticks now, the box and the ball included; a stop by name fails its scene.
- *One who leaves in 3021*, or falls into the pit after it: `helper_victim` and `demi_pit`.

**Results** (2026-12-31): 58 of 58 scenes in three windows, 21 of 21 comings and goings (`helper_hit`, `helper_holds` and `helper_victim` among them), 34 of 34 with plain bodies, 28 of 28 places; every scene from before has the bytes it had. **Random keys**, 36 runs of 12,000 ticks, half with little power: no stop, 283 enemies gone, and one rule broken, by the check's own gap: Bola's 815, the
strong end of his hold, puts him in the middle of the screen on its last tick (`PosSet x = 0`), as 816 and 819 do, and the list of such states had not had it. No run had come that far without a stop before. With it that run holds too. **Planted**: all 192 of `check/plants.py` at once, each caught. **The time**: two Bolas at level 3 with three electrons each take 2.2 ms a tick.

## Turning by key

The level sets the facing before the command list reads that tick's keys, in the states where a fight would turn him by
itself (0, 11, 20, and the last tick of 52), so forward is the way the key points.

**What speaks against it:** back is then never held while he is free to move, because he turns. 67 of Bola's 101 commands
have a back direction in them, walking backward is gone, and so is guarding, which is holding back. So one key keeps
him from turning: with it held, back is back. In the air and during a move he does not turn by himself, and back works there anyway. But a state that begins
with `facep2 = 1` turns him, and four of Bola's attacks in the air do: they turned him to the other one whatever was held (the owner, playing). Now the level answers that question
too (`faces_away`): the side that is held, his own with nothing held or with Shift.

## One player and no round

The world has only one side, which is a KO in a fight. The level's side leaves the round out: the fight state from the first tick, no
timer, no win, no intro; state 0 with control. **Fails if** he enters a win, lose or intro state, or loses control on his own.

## The three rates and the versions

- The world ticks 60 times a second: two ticks in a frame at 30, one in every second frame at 120, counted in whole numbers.
- Input is scripted by world tick. On still ground, the trace (state, position, speed, reference) must be **the same bytes** at 30,
  60 and 120.
- A moving platform moved by the world's tick: the same bytes too. One that Godot moves, once for two of our ticks at 30, is
  expected to differ; how much is measured.
- 4.8 is the target. The same scripts are run on 4.7.2 and what differs is reported. (The owner has decided since, 2026-12-25: 4.8 and newer only. 4.7.2 is not run again.) From memory, to be checked: a plain ray
  ignores the one-way flag of a platform.

**Run**: with physics at 30, 60 and 120 every scene gives the same bytes. On 4.7.2 (official build) every scene and every flight, in all four modes, gives 4.8's bytes, and the three ways to ask the level
give the same answers. From memory and now checked: a plain ray does ignore the one-way flag, so what one passes from below is on a layer of its own.

## What it costs

**Run** on a quiet machine (2026-12-26, one desktop PC, at bcea0f5), medians.

- **A fight**, exported, seven rounds of each in turn, before the seam (a7fa65b) and after it: a tick of the whole fight 2,134 and 2,161 us, 1.3 % more, of the 4,000 the plan allows.
  The other three measures rise by 1.2 to 1.5 %. Every fight ends in the same state in both.
- **A fight again**, before the plain bodies, joining and leaving (7ffff73) and after them (ece61cb), exported, five rounds of each in turn: 2,244 and 2,241 us. The other three measures differ by at most 0.3 %. Every fight ends in the
  same state in both.
- **21 Bolas walking in the level** (`check/crowd_time.gd`, the editor's build, three runs within 0.5 % of each other): a tick takes 6.3 ms, and 6.4 ms with the fight's
  surroundings in the level's place. The level's own calls take about 0.80 ms of it, 38 us a Bola, against 0.36 ms and 17 us for the fight's; the calls that ask who is near are
  counted twice where a turn asks them. 231 rays a tick. That the whole tick is no longer in the level fits its short lists of enemies, which nothing here measured apart.
- **The same again** at 51ee121 and at 090ff60 in turn, as the boxes above: 6.62 and 6.61 ms in the level, 6.78 and 6.75 with the fight's surroundings. All 21 have odd numbers since f18213c, for all are enemies; the 6.3 ms
  above ran with 1 to 20 in a row. Which of the changes in between made the 5 % was not looked for.
- **One question to the level** (`check/queries.gd -- cost`): a ray 1.1 us, a box 1.3, a body 1.8.

A phone was not timed.

## Whom a blow hits that is not for the other side alone

The hero is one side and every enemy the other, whatever character they are. So `affectteam` means in the level what it means in a fight of one against several:

| | E, the default | B | F |
|---|---|---|---|
| from the hero or a helper of his | the enemies and their helpers | those, and the hero and his helpers | the hero and his helpers |
| from an enemy or a helper of his | the hero and his helpers | those, and every enemy and every enemy's helper | the enemies and their helpers |

Nobody is hit by what he strikes himself, and a player by no projectile of his own or of his helpers', as in IKEMEN GO.

This is not only on paper: Bola's 1600 fires a projectile with B, 1,000 wide to each side. So an enemy Bola who lands from it throws up the other enemies on that height with the hero, also those nobody sees.

**Expected** (`both_sides`, written before its run): the hero, the second Bola and a third one stand on the floor. The hero's 1600 takes 40 from both of them and nothing from him. The second one's takes 40 from the hero and from the third, and nothing from himself. The same projectile with F
from the hero takes nothing from anybody; from the second one, 40 from the third alone.

**Run** (2026-12-31): as written, 23 of 23 scenes of coming and going. Two mistakes planted, B read as E and F as its opposite, both caught by `both_sides`.

**Random keys** (`check/random.sh <folder> 12000`, eighteen runs as the app is and eighteen poor, 432,000 ticks, **run** 2026-12-31): no rule broken, and not one stop by name.

**The time** (`check/crowd_time.gd` with `electrons`, this tree and b654caa in turn, ten runs of each, **run** 2026-12-31): 2.37 ms a tick at best against 2.25, 2.89 against 2.65 in the middle, 3.5 against 3.2 at worst. The machine was not steady, so only the difference counts: 5 to 9 % more. What it goes to was not measured. Under the 4 ms in every run.
