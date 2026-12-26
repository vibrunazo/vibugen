# Probe 53: Bola against Bola, movement only, against IKEMEN GO

Milestone 1b step 8 (8.2). Two copies of Bola, the project's own character, on vgbolagold's stage, with movement
inputs only, from the round's start. Run a is long: a crossover by a jump with pushes, both players walking back on the
same ticks, each player walking into its screen edge until the camera reaches its bound on each side, a run, a hop back
by each, two jumps, a crouch. Run b ends by time over, with P2 started at half life, so that Bola's own win and lose
poses run. Written before any IKEMEN GO run.

## What keeps contact by walking out: Bola's throw

Bola's state -1 sends it into its throw, state 800 (move type A, where the world halts until hits are ported), on
`[State -1, Throw!]` (`bola.cmd` 1044-1056):

```
triggerall = !var(55) || var(2) = 800
triggerall = command != "holddown" || var(2) = 800
triggerall = command != "holdup" || var(2) = 800
triggerall = command = "holdfwd" || var(2) = 800
triggerall = statetype = S
triggerall = p2statetype = S || p2statetype = C
triggerall = p2movetype != H
triggerall = p2bodydist x = [-5,5]
triggerall = p2dist y = 0
triggerall = pos y = 0
trigger1 = ctrl
```

So a Bola walking or running into a standing or crouching player throws as soon as the bodies are 5 pixels apart,
before their size boxes meet: probe 43's push run saw it at x 21.8 (`p43-turns.md`, result 7). Its run, state 100,
keeps control and needs `holdfwd` too. Walk-in contact is left out of this probe for that reason; it is a hit, step
1c's. Contact here is made with forward not held:

- (a) a forward jump that passes over P2 and lands past it, with no key held from the jump's second tick until both
  have turned: pushes in the air and on landing;
- (b) both players in the air (the two jumps on tick 1380, far apart: no contact is expected there);
- (c) a player walking backwards, or hopping back, into its screen edge.

Ground push between two Bolas is then only the landing overlap. That is enough here: push itself has probes 44 and
45. The other triggers of Bola's state -1 and of `over.sts` that read the opponent: none but the throw's
(`p2bodydist`, `p2dist`, `p2statetype`, `p2movetype`) and state 5150's `p2stateno = 180`, which no state here enters.
The running jump is left out too: Bola's state 40 gives a jump from state 100 the run-jump speed, and its state 50
then runs an `AfterImage` (on anim 48), an effect ported in 1d.

`p53-gen.py` writes the inputs, and before it writes them it runs a model of both players' x over every tick of each
input and fails if a player holds forward on the ground with control while the bodies are within 15 pixels (its
docstring says what the model holds; it leaves out push, which only moves the pair apart, so its distance is a lower
bound). The least body distance it finds on such a tick is 46, on tick 347. Planted: P1 holding left (forward) in the
first stretch of walking back fails it on tick 440 and writes nothing.

## The edges

On vgbolagold the camera's bound is -100 to 100 and the stage's own bound -1000 to 1000. A player stops at the screen's
edge, its x clamped to the camera's x plus or minus 145 (half the 320 screen, less `screenleft` and `screenright` 15;
Bola's edge widths are 0, `xScreenBound`, char.go 10031-10051), so the edge is at -245 or 245 when the camera is at
its bound, and the stage's own bounds cannot bind on this stage. That edge, the screen's with the camera at its bound, is
"the edge" here. Probes 47 and 48 hold the stage's own bounds.

## The seed

Bola's state 190 goes to `191 + floor(random * .002)`: 192 (a helper, ported later) when the draw is 500 or more. Under
seed 12345 the draw that falls to P2 at the round's start is the 10th or 11th of the stream (783 and 333; read from
probe 46's generator lines: Bola draws 4 times a tick in its states -3 and -2 and once more in state 190, and one draw of
the first 139 ticks is not placed). The runs use seed **4147**, whose draws 3 to 14 are all under 500
(`oracle/driver/rng`'s generator, IKEMEN GO's): both players enter 191 whatever the order of the first ticks' draws.
The seed changes nothing else the page predicts; Bola's other draws (its tick and flash variables, states -2 and -3)
are recorded in the W and G lines.

## Set-up

Bola against Bola on vgbolagold's stage (P1 from x -70 facing right, P2 at 70 facing left), palettes 1 and 2. Run b
adds `-time 2` (a round of 120 ticks) and `-p2.life 500`, IKEMEN GO's start life for P2 (main.go 281; applied at the
round's start, `SetupCharRoundStart`, system.go 4325-4326: `life = Clamp(ocd().life, 0, lifeMax)`).

```bash
python oracle/probes/p53-gen.py oracle/probes
for r in a b; do
  oracle -cmdprobe -all -preframes 2 -facing oracle/probes/p53$r-facing.trace chars/bola-v1.1/PROG/bola.cmd \
    <release>/data/common.cmd oracle/probes/p53$r.input > oracle/probes/p53$r-expected.txt
done
V='VG_CHARS=tests/synthetic-fixtures/vgbolagold'
A='-p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -p1.color 1 -p2.color 2 -s chars/vgbolagold/stage.def'
B="$A -time 2 -p2.life 500"
env "$V" VG_CMDS=oracle/probes/p34-names.txt bash oracle/run.sh <release> <run> oracle/probes/p53a.input <out> $A
env "$V" VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe \
  VG_CMDS=oracle/probes/p34-names.txt bash oracle/run.sh <release> <run2> oracle/probes/p53a.input <out2> $A
# and the same two for run b, with $B and p53b.input
```

`p53a-expected.txt` and `p53b-expected.txt` are IKEMEN GO's own matcher given the facing this page expects
(`p53a-facing.trace`, `p53b-facing.trace`, which are no runs): the expectation for the command states, made before any
run.

## Expected, written before the runs

Read in IKEMEN GO's source, in probes 43 and 46's stored runs, and with Bola's constants (`bola.cns`: walk 2.0 forward
and -1.8 back, run 4.1, hop back -4.0 and -3.8, jump 2.5 forward, -2.55 back, -7 up, gravity 0.25, stand friction 0.9;
ground widths 30 and 30, air widths 25 and 25, height 50). Positions are world x, as the W lines give them. A key on
frame f acts on tick f. **Predicted exactly**: the states each player is in on each tick, the turns, the round state
and the O line, the command states. **Recorded only**: positions after the first push, the camera, velocities,
animations, Bola's variables and draws, which of Bola's win poses it picks.

**1. The round's start, both runs.** Both players in state 191 from tick 0 (anim 190, asserting the intro flag), state
0 on tick 200, control on tick 312, as Bola's P1 in probe 46. The O line equals `p51-model.py p53a` (and `p53b`) on
every field of every tick: the intro flag of ticks 0 to 199 holds the countdown, intro reaches 0 on tick 311.

**2. Run a, the crossover.**
- P1 walks (state 20) on ticks 330 to 347, x = -70 + 2 (t - 329): -34 on tick 347.
- Tick 348, up and right: state 40 on ticks 348 to 350, the walk's speed decaying (x -32.2, -30.58, -29.122), then
  the forward jump's speeds, 2.5 and -7, and state 50 from tick 351: on tick 351 + n, x = -29.122 + 2.5 (n + 1) and
  y = -7 (n + 1) + 0.125 n (n + 1) (probe 43's crossing 1, from x -6).
- **No push before tick 399.** The size boxes overlap on y only while P1's y is above -50 (its air box is y - 50 to
  y, P2's -50 to 0), that is for n up to 7 and from 48; on x only while the centres are under 55 apart (25 + 30).
  On n = 7 (tick 358) the centres are 79.122 apart; from n = 8 to 47 P1 is above. So P2's x is 70 on every tick to
  398, and P1's follows the formula to 398.
- **P1 passes P2 on tick 390** (n = 39: x 70.878; 68.378 on tick 389).
- **P2 turns on tick 391**: `commandUpdate` (char.go 13258-13266) turns a root in state 0 with control at the start of
  the tick, from the positions the tick before left (`autoTurn`, 6490-6504; Bola has no anim 5, so the anim stays 0).
  P2 stays in state 0.
- From tick 399 (n = 48, centres 23.378 apart, P1 past) the boxes overlap and the pushes move the two apart, P1 to the
  right: recorded.
- **P1 lands on tick 407** (n = 56: state 52) and **turns on tick 422**, state 52's last tick (animtime 0): a MUGEN
  character's turn in state 52 waits for it (13263-13264), and state 52's ChangeState into 0 acts on the same tick.
  The E line of tick 422: state 0, facing -1. No key is held from tick 349 to 439, so the throw cannot fire.

**3. Run a, both walking back on the same ticks**, ticks 440 to 579: P1 (now facing left) holds right and P2 (facing
right) holds left, the same ticks, opposite keys, each back for itself. Both in state 20 from tick 440 to 579, state
0 on tick 580. They start close (the landing's push leaves them a few pixels apart or overlapping) and end at the two
screen edges: recorded. Forward is not held, so the throw cannot fire.

**4. Run a, the left edge and the camera's left bound**, ticks 600 to 729: both hold left. P2 walks back into the
screen's left edge and on with the camera; P1 follows, walking forward. Both in state 20 from 600 to 729, 0 on 730.
The model has the camera at -100 and P2 at -245 by tick 729, P1 at -21.5: recorded. The throw cannot fire: the model's
bodies stay over 150 apart.

**5. Run a, back again** (ticks 750 to 889, both state 20, 0 on 890), **the right edge and the camera's right bound**
(ticks 910 to 1039: both hold right, P1 walking back into the right edge, P2 following; both state 20, 0 on 1040; the
model has the camera at 100 and P1 at 245 by tick 1039), and **back again** (ticks 1060 to 1199, both state 20, 0 on
1200).

**6. Run a, P1's run.** Left on tick 1220 (one tick of walking forward, state 20), nothing on 1221 (state 0), left from
1222: `FF` reads 1 on tick 1222 and state -1's Run Fwd puts P1 in state 100 from tick 1222 to 1251; on tick 1252
`holdfwd` is 0 and state 100's ChangeState puts it in state 0. The model's bodies stay over 100 apart.

**7. Run a, the hops back.** P2: left on tick 1280 (back: state 20), nothing on 1281 (state 0), left on 1282: `BB`,
state 105 from 1282. Its VelSet at time 0 gives -4.0 and -3.8, so on tick 1282 + n its y is -3.8 (n + 1) + 0.125 n
(n + 1): -1.55 on n = 30, 2.4 on n = 31 (tick 1313). The engine's landing from physics A skips state 105 (char.go
12032-12036: `c.ss.no != 105`), so state 105's own ChangeState (vel y over 0, pos y at least 0) moves P2 to state 106
on tick 1314, and 106's ChangeState at time 7 to state 0 on tick 1321. P1, mirrored, 40 ticks later: state 20 on 1320,
0 on 1321, 105 from 1322, 106 on 1354, 0 on 1361. Each hop carries its player towards its screen edge, where it is
clamped in the air: recorded.

**8. Run a, the jumps.** Tick 1380: P1 up (neutral), P2 up and left (back, facing right). Each in state 40 on ticks
1380 to 1382, 50 from 1383, 52 from 1439 (n = 56), 0 from 1454.

**9. Run a, the crouch.** Both hold down on ticks 1460 to 1499: state 10 on tick 1460, 11 from 1461 (anim 10 has two
frames of one tick; state 10's ChangeState at animtime 0), 12 on tick 1500 (down let go), 0 from 1501 (anim 12 has
two frames of one tick).

**10. Run a, what is not entered.** No tick has an entity in move type A or a helper. States P1 enters: 191, 0, 20,
40, 50, 52, 100, 105, 106, 10, 11, 12; P2 the same but 100.

**11. Run a, the facings.** P1 faces right to tick 421 and left from 422; P2 faces left to tick 390 and right from
391; no other change (`p53a-facing.trace`).

**12. Run b.**
- P2's life is 500 on every tick from 0 (P1's 1000). Both walk back (P1 left, P2 right) on ticks 330 to 389, state 20,
  state 0 from 390; nothing after.
- **The time over on tick 430**, as `p51-model.py p53b` gives it: finish 3 (time over), P1 the winner, its win type
  Time and Perfect (15: its life at its maximum), P2's Time (4); the wins count on tick 439; the poses on tick 519;
  the fade-out on tick 746, where the runtime's run stops by name.
- On tick 519 P1 enters its win pose, Bola's own state 180 (`win.sts`), and P2 its lose pose, Bola's own 170
  (`normal.sts`). Which of 181 or 182 state 180 picks is a draw: recorded. `Win`, `WinTime` and `WinPerfect` read 1 for
  P1 and `Lose` and `LoseTime` for P2 from the time over, as probe 51 read them.
- If state 180, 181, 182 or 170 reaches a controller the runtime has not ported, the runtime stops on it by name. That
  list is reported before anything is ported (the orchestrator's ruling 8.2 (iv), and 3 for run b).

**13. The command states** equal `p53a-expected.txt` and `p53b-expected.txt` on every name, both players, every tick.
Read from them: in run a, `holdfwd`, `holdback`, `holdup`, `holddown`, `FF` (P1, tick 1222) and `BB` (P2 on 1282, P1
on 1322) read 1, and no other name; in run b only `holdback`.

**14. Ours against stock.** The ours arm (vibugen's common states, headless) and the stock arm write the same `T`,
`E`, `P` and `V` lines on every tick of both runs.

## Run b's start life in the runtime

`-p<n>.life` is an input to the run, as the round time is. It is ported as a World setting, each player's start life,
-1 for none (`ocd().life`), applied in the round's first setup as IKEMEN GO's line: `Clamp(life, 0, lifeMax)`. The test
gives the run's flag to the harness, which seeds it. The observer is not changed: life is on the E line from tick 0.
Its row goes into `docs/port-map.md`. A swap and a plant that ignores it must fail run b.

## Checks planned (8.3 to 8.5)

- The skip list `testdata/bola-skips.txt` is remeasured for Bola against Bola; it only shrinks, each removal named.
- The coverage line (states entered, controllers and triggers exercised out of the 89 and the 127) is written by the
  trace test from the runs; a plant that drops a state from a run changes it.
- Plants: a turn a tick late, the run's speed, a command name dropped, the start life ignored.

## Results

Run on 2026-12-16, after the page, the generator, the inputs, the expected facing and command states and the model's
rows were committed. Stock, ours and headless wrote the same `T`, `E`, `P` and `V` lines on both runs (4,620 for run
a, 2,400 for run b); pins stock `6c1cdc7412bfdcaf`, ours `b80c5cc06984cd86`, headless `dda684955cbdb1b5`.

**Missed** (each kept as predicted above; the reason read after the run):
- **Item 1: the intro flag lasts to tick 200, not 199.** State 191 runs on tick 200 before its ChangeState at
  animtime 0, so it asserts the flag once more. The O line is a tick later than `p51-model.py p53a` and `p53b` from
  tick 201 (control still on 312). With `flag=range(0, 201)` the model gives run a 0 differing fields on its 1,540
  ticks, and run b 0 to tick 746.
- **Item 2: P2 turns on tick 392, not 391.** Bola is a MUGEN character older than 1.0, and `rdDistX` (char.go
  9093-9098), which `shouldFaceP2` reads, truncates the distance to a whole number: P1 0.878 behind on tick 391 is 0;
  3.378 on tick 392 is 3. The expected facing (`p53a-facing.trace`) has P2 turned a tick early; no key is held on
  that tick, so the command states do not show it.
- **Item 9: the crouch.** 11 from tick 1462 and 0 from 1502, not 1461 and 1501: a two-tick animation's animtime
  reaches 0 two ticks after it is entered, not one.
- **Item 12: run b.** With the flag's tick, the time over is on 431 and the poses on 520. P1's state 180 sent it to
  182 on the same tick (a draw of 100 or more). **State 182 asserts `RoundNotOver` on every tick** (`win.sts`, its
  AssertSpecial with `trigger1 = 1`), so the round never fades out: intro stops at -316 from tick 746 to the run's end
  (system.go 3486).

**Held:** every other state of both players on every tick of run a (the crossover's 20, 40, 50 and 52, the walks,
the run from 1222 to 1251, the hops' 105, 106 and 0, the jumps, the crouch's 10 and 12); every position to tick 398
(P1 70.878 on tick 390, P2 at 70 to 398) and the first push on tick 399 (P1 109.189, P2 54.189); the landing on 407 and
P1's turn on 422; both players in 191 under seed 4147; P2's life 500 from tick 0 in run b; no move type A in either
run. **The command states** equal `p53a-expected.txt` and `p53b-expected.txt` on every name, tick and player, stock and
headless (323,400 and 168,000 values).

**Recorded:** the camera reaches -100 on tick 703 and 100 on 1016; P2 is at -245 (the left edge) from tick 710 and P1
at 245 (the right edge) from 1022.

**The runtime.** The slices are stored: every line of round 1 from tick 0, `traces/p53a-tev.trace` (to 1539) and
`traces/p53b-tev.trace` (to 799), with their command states `p53/p53a.cmds` and `p53/p53b.cmds`. `TestBolaWorld53a`
runs run a in the three forms from tick 0: C 323,400, E 36,960, G 1,540, K 15,400, O 18,480, R 1,540, W 42,511, Z 10
compared, 0 differ, with nothing new ported. Run b reaches three units the build refuses, reported before any port
(ruling 8.2 (iv)): `NotHitBy` in Bola's 170 (`normal.sts` 38) and 182 (`win.sts` 62), and 182's
`AssertSpecial RoundNotOver` (`win.sts` 91).

## After the ruling on run b (2026-12-16)

The orchestrator's rulings on the four items (8.2 (iv)), each done before run b was compared:

- **NotHitBy** in Bola's own 170 (`normal.sts` 38) and 182 (`win.sts` 62) is skipped by name in probe builds until
  hits (1c), as vibugen's common 170 and 175 are: the skip list's one allowed growth, its two entries marked "by name"
  with "remove with hits" (83 to 85 units).
- **RoundNotOver is ported** (system.go 3377 and 3486): asserted on the tick before, it keeps the round's fade-out
  from starting unless the win poses were skipped, and turns the countdown back one tick at the fade-out's start. The
  win poses skipped while it holds stays a stop by name. Bola's refusals fall from 303 to 301: state 181's and 182's
  AssertSpecials (`win.sts` 46 and 91), whose reason leaves the ratchet.
- **The start life** (`-p2.life 500`) is a World setting the harness seeds from the run's flag (`life=-1,500`).
- **The BGPalFX of Bola's state -2** (`ss.sts` 1556), which the list holds: it fires from tick 431 (P1's `win`, the
  time over, counts var(15) up; the effect runs while it is 1 to 5), and changes the F lines only, which the runtime
  does not compare until the PalFX family (1d). `bola-skips.py check` with every listed unit out at once: run b
  differs on 369 lines, all F; every other line and the command states are equal; with the F-only entry kept in, it
  is equal on every line (and run a, and probe 43, are equal on every line either way). The same var(15) fires state
  -2's `PlaySnd` (`[state -2, mata snd]`, f5,4, freqmul 0.7) on tick 431, which the runtime compares on the Z lines.
  **Run b's F lines are not compared.** The list's entry says so ("F only"), and its claim is now "no line the
  runtime compares".

**What the runtime's tests do not compare**, of what the slices hold: the test compares the C, E, G, K, O, R, W and
Z lines. It leaves out the F lines (the palette effects of the background and of all: in run b, the BGPalFX above,
369 lines from tick 431), the L lines (each player's own palette effect, 3,080 in run a and 1,600 in run b, all
disabled), and in run a 108 X lines (explods, animation 120: from tick 408, the landing dust the release's
`system.zss` makes in state 52, an explod with id -1 that the plan carries from Milestone 0 to 1c; and from 1316 and
1356, two ticks into each hop's state 106, its MakeDust, which the build skips by name). The dust and explods come
with `Explod` (1c, the plan's carry-over, and 1d), the palette effects with the PalFX family (1d); each brings its
lines into the comparison when it is ported.

**Corrected after the runs, not a prediction.** `p51-model.py` gains rows `p53a-after` and `p53b-after`: the intro
flag to tick 200 (item 1's miss) and, in run b, RoundNotOver from tick 520 (Bola's 182), read on the tick after.
They give 0 differing O fields on run a's 1,540 ticks and run b's 800. The rows `p53a` and `p53b` stay as the
prediction made before the runs, and the four misses above stay as missed.

**Run b reaches no fade-out**: Bola's 182 holds the round from tick 746 to the input's end, 799, where its slice
ends. So run b does not cover the stop at the fade-out; probe 51 does.

**In the runtime**, `TestBolaWorld53b`, from tick 0 to 799 in the three forms: C 168,000, E 19,200, G 800, K 8,000,
O 9,600, R 800, W 21,363, Z 17 compared, 0 differ (the F lines not compared). P1 is in 182 and P2 in 170 from tick
520; intro holds at -316 from 746.

**The coverage line** (8.4), written by the test from the interpreter form's run (`vm/coverage.gd`: each of the
character's own controllers whose trigger it evaluated, and each it ran) and compared with the stored one
(now `compiler/backend-godot/testdata/coverage/`, with every other probe's, and counted from 2026-12-26 on as
`docs/coverage.md` says: a trigger only where the interpreter evaluated it, and the common states by themselves; the
counts here are the first way's). Run a: P1 in 0, 10, 11, 12,
20, 40, 50, 52, 100, 105, 106, 191, P2 the same but 100; 12 of the 89 controllers run (AssertSpecial, ChangeAnim,
ChangeState, CtrlSet, PlaySnd, PosSet, VarAdd, VarRandom, VarRangeSet, VarSet, VelMul, VelSet); 47 of the 132
triggers named in controllers reached (every trigger named in the trigger of a controller whose trigger the
interpreter evaluated, and in the parameters of one it ran, a short-circuited one included: named, not each
evaluated). Run b: P1 in 0, 20, 182, 191 (180 lies within tick 520), P2 in 0, 20, 170, 191; 9 controllers, 44
triggers. Planted: run a's build with state 100 left out stops on tick 1222, and its coverage line (no 100, no VelMul)
fails against the stored one.

## Later: the F and L lines compared (1d.2b, 2026-12-24)

`TestBolaWorld53a` and `53b` compare them now. Run b's 369 lines with Bola's BGPalFX, from tick 431, are the runtime's own: 0 differ.
