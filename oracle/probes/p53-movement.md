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
