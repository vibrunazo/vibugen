# Probe 60: hit sparks

A step of Milestone 1c of its own, after the KO and before guard. The reading and the expectations were
written before any run; the results are at the end. IKEMEN GO's lines are at v1.0.0.

**What this checks, and how exactly (plan D12).** No trigger reads a spark: its explod has id -1, and `matchId`
(char.go 1849-1851) needs an id of 0 or more. Its offset is read, by `MoveHitVar(sparkx)` and `(sparky)`, and has been
ported and checked since step 1c.1. So the spark is drawing: the tick it appears on, its number, its place and its end
are compared here because they are cheap to compare, not because a character's logic needs them.

## What IKEMEN GO does, read

1. **Which number** (char.go 11541-11562). A hit whose result is 1 or -1 takes `sparkno`; any other (a guarded one) takes
   `guard.sparkno`. **A hit of type None has result -1, so it makes a hit spark too.** A number below 0 makes none.
2. **When**: in hit detection, on the hit's tick. The explods update after hit detection and after the players are held to
   the screen (system.go 2918-2921), so a spark is already on the screen on the hit's tick.
3. **Where** (11466-11515). Across: the getter's edge that faces the attacker, less `sparkxy`'s x, in the attacker's
   facing; so a negative x goes into the getter. Up: `sparkxy`'s y from the **attacker's** height. The explod's place is the
   attacker's (with its draw offset) plus that (1767-1787). Its first update takes the attacker's place once more, and
   then the bind is over (`bindtime` 1, 1700): it follows nobody.
4. **Which action** (1853-1890). With the prefix S, the attacker's own; with none, the common file's. An action that does
   not exist makes the explod invalid, and it goes in its first update.
5. **How it is drawn.** Layer 1, above both players. Its priority is the lowest an integer holds, so **any other explod of
   layer 1 is drawn over it**: nothing here can show that, and the explod step must. In the attacker's palette, not
   touched by its PalFX (`ownpal`), mirrored by its facing.
6. **How long** (removetime -2). Until its action has played once: L ticks for an action of L ticks, the hit's tick
   included. A hit pause does not hold it (`ignorehitpause`), nor SuperPause or Pause (move times -1). An action with an
   element of time -1 never ends, and the spark stays until the round is reset (2366-2368).
7. **A limit**: a player at `ExplodMax` explods gets no spark (7015).

## The run of eight attacks

No keys (`p60.input`). The fixture, `vgspark`, has eight attacks by game time. Each HitDef is active from its
state's first tick with its box already over the other player, so it lands on that tick. P1 stands at x -70 facing
right, P2 at 70 facing left. The get-hit velocity is 0, so nobody is pushed, and no dust explod is made (system.zss makes
it only for a getter that moved).

| Attack | Tick | By | sparkno | guard.sparkno | sparkxy |
|---|---|---|---|---|---|
| a | 200 | P1 | S9001, 18 ticks | S9004, no such action | -10, -40 |
| b | 260 | P1 | 2, common | 40 | -10, -40 |
| c | 320 | P1 | -1 | S9002 | none |
| d | 380 | P1 | not written; `[Data]`'s is 3, common | not written | none |
| e | 440 | P1 | S9002, 8 ticks; `ground.type = none` | S9004 | 0, -20 |
| f | 500 | P1 | S9003, no such action | not written | none |
| g | 560 | both | `S9000 + teamside`: 9001 for P1, 9002 for P2 | not written | -10, -40 |
| h | 620 | P2 alone, moving 3 a tick | S9001 | S9004 | -10, -40 |

## Expected

**The trace** (headless; its `X` lines give the player, the id, the owner and the action's number; the common actions'
lengths are counted in the release's file: 14 ticks for 2, 17 for 3):

| Attack | `X` lines |
|---|---|
| a | player 0, id -1, 9001, on 200 to 217 (18) |
| b | player 0, 2, on 260 to 273 (14) |
| c | none |
| d | player 0, 3, on 380 to 396 (17) |
| e | player 0, 9002, on 440 to 447 (8); P2 stays out of the get-hit states and loses no life |
| f | none |
| g | player 0, 9001, on 560 to 577 (18), and player 1, 9002, on 560 to 567 (8) |
| h | player 1, 9001, on 620 to 637 (18) |

101 `X` lines and no other in the run. Each of the other seven attacks takes 10 life from its getter (g from both), so
P1 ends at 980 and P2 at 940.

**The shots** (stock, asked for one tick later than the tick they show, probe 31):
`VG_SHOT=206,209,215,566,626,629,635`. `p60-predict.py` computes the seven images from the page's own places, with no
trace: the fight area, every pixel. The tolerance is probe 32's: 0 for the fill and opaque pixels, 1 for blended ones.

| Tick | What it shows | Opaque pixels | Blended |
|---|---|---|---|
| 205 | a's first element, over P2, at 64, -40 | 45,972 | 0 |
| 208 | its second element | 30,528 | 0 |
| 214 | its third, added | 26,640 | 16,704 |
| 565 | g: P1's 9001 at 64, -40, and P2's 9002, mirrored, at -64, -40 | 43,092 | 0 |
| 625 | h's first element, mirrored, in P2's palette, at -64, -40; P2 has gone on to 58 | 45,972 | 0 |
| 628 | its second; P2 at 49 | 30,528 | 0 |
| 634 | its third; P2 at 31 | 26,640 | 16,704 |

No shot is taken while a common spark shows: its art is Elecbyte's and must not come into the repository.

**Least sure, of the run above**: that a spark shows on the hit's own tick, that its last tick is L - 1 after the hit, and P2's places in h
(the two ticks its hit pause holds it).

## Run k: the corner push taken from `guard.velocity`

The sparks' step also stores `guardsound`, `guard.velocity` and `airguard.velocity`, which only a guarded hit uses, and a
guarded hit still stops the run by name. One of them has a reader outside guard: for a character that is not IKEMEN GO's,
a `ground.cornerpush.veloff` left out is `guard.velocity`'s x times 1.3 (char.go 919-926). So a written `guard.velocity`
changes how far an ordinary hit in the corner pushes the attacker back.

`p60k.input`: both press s on frames 3 to 8, then walk right until P2 is held at the screen's edge, as in probe 55's run
g2, whose places it repeats (run there: P1 at 217.619995 and P2 at 245 when P1 attacks on tick 420). State 208's HitDef
has `ground.velocity = -3`, `guard.velocity = -6`, `airguard.velocity = -2, -1`, `guardsound = S0,1`, `pausetime = 6, 9`,
no `ground.cornerpush.veloff`, and `sparkno = S9002`.

Expected:

- the contact on 420, P2's life 990 on 421, P1's hitpause over on 426;
- P1's x (the headless build's `W` line) from 427: 209.819992, 204.359985, 200.537979, 197.862579, 195.989807 and
  194.678864 on 432, then no more. That is a push of 7.8 (6 x 1.3), slowed by 0.7 a tick until it is under 1. Taken
  from `ground.velocity` in its place, it would be 3.9, and P1 would stop at 207.741318 on 430;
- P2's x 245 throughout, and the camera at 100;
- `X` lines: player 0, 9002, on 420 to 427 (8), and no other;
- `Z` lines: the hit sound S0,0 on 420, and no S0,1.

The storage check (`TestHitDefStorage`) gains all three parameters.

## Results in IKEMEN GO

**Run**, stock and headless. Everything above came out as written:

- Stock against headless, the T, E, P and V lines: 0 of 2,040 differ, and 0 of 1,440 for run k.
- The 101 `X` lines, each attack's on the ticks predicted, and no other. A spark shows on the hit's own tick, and its last
  tick is L - 1 after it. Attack e, of type None, makes its spark and leaves its getter alone. P1 ends at 980, P2 at 940.
- Run k: P1's six places to the last digit, P2 at 245, P2's life 990 on 421, the `X` lines on 420 to 427, and one sound,
  S0,0.
- The seven shots equal the prediction exactly, the blended pixels too (`p32-check.py --exact`).

**What the page left out: the stage.** The shots need the fixture's own (`-s chars/vgspark/stage.def`), whose fill the
prediction uses. A first run without it, on vibugen's oracle stage, had a black fill; the two differ in nothing else.

**A shot can show the tick before the one it should.** In that first run the shot for tick 628 showed tick 627: 0 pixels
differ from an image computed with P2 at 52. In a second run one shot of the seven was lost, which `run.sh` reports. The
third had all seven right, and so had the last run, whose traces are the stored ones. The cause was not measured. So a shot is evidence only beside a prediction or a trace that
would show it a tick off.

## Run o: an offset, two sparks that never end, and a KO

Written after the runs above and before this one. `vgsparko` is vgspark's art with `draw.offset = 8, -6` and three
attacks by game time: P2's on tick 150 and P1's on 200, each with `sparkno = S9005`, whose last element holds for ever,
and `sparkxy = 54, -40`, which puts both sparks in the middle of the stage; then P1's on 260, with `S9001`, 18 ticks.
P2 starts at 20 life (`-p2.life 20`), so the third attack is the KO.

What it adds, read:

- the draw offset moves a spark as it moves its attacker (1777-1778, 1990-1991);
- an action whose last element is -1 never sets `loopend` (anim.go 824-827), so its spark stays, a KO and the win poses
  included, until the next round's reset (system.go 2512, 2368);
- a KO's slow motion runs several frames a tick, and a spark counts ticks: 9001's still lasts 18;
- **of two sparks the newer is drawn first, so the older covers it.** The explods are queued oldest first
  (system.go 3088-3116), and among sprites of one priority the draw list puts the later one behind (anim.go 1388-1389).

Expected:

- `X` lines: player 1, 9005, from 150, and player 0, 9005, from 200, both to the last tick of round 1; player 0, 9001, on
  260 to 277; none from round 2's first tick on;
- P1 at 990 from 151; P2 at 10 from 201 and at 0 from 261;
- stock and headless alike but for the E line's explod count while the ground's dust shows (state 5100's, about ten
  ticks after P2 lands: probe 58);
- the shot of tick 240 (`VG_SHOT=241`, stock): both players standing at -62 and 62, 6 up; P1's spark at 8, -46 and P2's,
  mirrored, at -8, -46, both in their second element, P2's over P1's. `p60-predict.py` computes it: 56,448 opaque
  pixels, none blended. With the two sparks the other way round 4,608 pixels would differ; with no offset on the
  sparks 26,559; with P2's not mirrored 6,354.

Two runs before the one that counts, both short of round 2. With 600 frames the run ended on tick 513. With 900 it
ended on 813, with P2 in state 5100 since 302: this art has no action for that state, so nothing ends it, and the round
waits. Now `vgsparko` sends a dead P2 on to 5150 after 20 ticks. All they reached was as expected, and the
expectation is unchanged but for the dust, which it had left out.

**Results, run**, stock and headless:

- The 916 `X` lines as expected: P2's 9005 on 150 to 623 and P1's on 200 to 623, round 1's last tick; 9001 on 260 to 277,
  18 ticks, through the slow motion; none in round 2, from its tick 0.
- P1 at 990 from 151, P2 at 10 from 201 and at 0 from 261. Stock against headless, 10 of 2,442 T, E and P lines differ,
  each in the explod count alone, on 303 to 312.
- The shot of 240 equals the prediction exactly, 56,448 opaque pixels: the newer spark is behind the older.

**A fourth form of run o, expected before it is run.** The runtime, given the trace above, equals it to tick 366 and stops by
name on 367: P1 goes to its win pose, state 180, which `vgsparko` does not have. IKEMEN GO goes on with an empty state; the
runtime does not port that. It has nothing to do with a spark, so `vgsparko` gets a state 180 (type S, no control, no
velocity, no action named). Expected: nothing changes. P1 has had no control since before 367, stands at speed 0 in action
0 and keeps it, so every T, E, P and X line of the three stored traces comes out again byte for byte; the header's hash of
the fixture alone differs. Runs p60 and p60k play `vgspark.def`, which this does not touch, and are made again for that hash.

**Results, run**, stock and headless, all six runs: as expected. 0 of the 22,767 stored lines of the three traces change; the
header's hash does. Stock against headless as before: 0 of 2,040, 0 of 1,440, and 10 of 2,442, the ground's dust. The eight
shots equal their predictions exactly.

The traces in `traces/p60-tev.trace`, `p60k-tev.trace` and `p60o-tev.trace` are the headless runs', made again together with
the fixture as it now is; without the V lines.

## What is not checked here

- The guard spark's use: with guard (1c.4). Here only that its number is never taken for a hit's.
- The common actions' look. vibugen draws a placeholder of its own through one seam, which a game replaces.
- Priority against other explods, `ExplodMax` and a spark during SuperPause: read only.
- A projectile's sparks, `sparkangle`, `sparkscale` and ReversalDef's: refused by name.
