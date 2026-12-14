# Probe 43: Bola's turns and commands in a world, against IKEMEN GO

Milestone 1b step 5. Probe 34 checked Bola's commands through the runtime's matcher alone, because the runtime's world
could not run Bola. This probe is the input the world will run: Bola (P1) crosses vgcmd (P2) twice by jumping over it,
is turned by `commandUpdate` once in state 52 with no key held and once in state 20 with a direction held across the
tick of the turn, then gives the 14 of probe 34's commands whose states the world can run. P2 presses nothing.

What keeps the others out (step 5's early stop names them for the plan): every attack state has move type A, and the
world halts on the first tick an entity is in move type A (hit detection, 1c); state 1210 also fires a projectile
(1d); state 1700's PosSet x reads the camera's position (bytecode.go 5797), and its ScreenBound and PlayerPush are the
camera's and the bounds' (step 6).

## Set-up

Probe 34's: Bola against vgcmd on vgbolagold's stage (P1 from x -70, P2 at 70, both standing; P2 stays in state 1000
and faces left throughout). `p43-gen.py` writes the inputs and the expected facing from the numbers below:

```bash
python oracle/probes/p43-gen.py oracle/probes/p34.input oracle/probes
oracle -cmdprobe -all -preframes 2 -facing oracle/probes/p43-facing.trace chars/bola-v1.1/PROG/bola.cmd \
  <release>/data/common.cmd oracle/probes/p43.input > oracle/probes/p43-expected.txt
V='VG_CHARS=tests/synthetic-fixtures/vgcmd tests/synthetic-fixtures/vgbolagold'
A='-p1 bola-v1.1/bola.def -p2 vgcmd/vgcmd.def -p1.color 1 -p2.color 1 -s chars/vgbolagold/stage.def'
env "$V" VG_CMDS=oracle/probes/p34-names.txt bash oracle/run.sh <release> <run> oracle/probes/p43.input <out> $A
env "$V" VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe \
  VG_CMDS=oracle/probes/p34-names.txt bash oracle/run.sh <release> <run2> oracle/probes/p43.input <out2> $A
env "$V" VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run3> oracle/probes/p43-push.input <out3> $A
```

`p43-expected.txt` is IKEMEN GO's own matcher (`oracle -cmdprobe`) given the facing this page expects
(`p43-facing.trace`, which is no run): it is the expectation for the command states, made before any run.

## Expected, written before the run

Read in IKEMEN GO's source and in probe 34's stored run (`p34/p34.trace`), with Bola's constants (`bola.cns`: walk
2.0 forward and 1.8 back, jump 2.5 forward and -7 up, gravity 0.25, stand friction 0.9, no friction threshold, so
IKEMEN GO's 2.0; ground widths 30 and 30, air widths 25 and 25, height 50) and vgcmd's (ground widths 16 in front and
15 behind, height 60). Positions are world x, as the headless build's `W` lines give them. A key on frame f acts on
tick f (probe 34: a key on frame 2280 puts P1 in state 40 on tick 2280).

**1. Crossing 1, by a jump forward.**
- Ticks 400 to 431: walking (state 20), x = -70 + 2 (t - 399), so -6 on tick 431, the velocity 1.8 at each tick's
  end (2.0, then the engine's stand friction, char.go 9840-9846: x velocity times 0.9, 0 under 1).
- Tick 432: up and right, from walking with control: `actionPrepare`'s jump key (char.go 11717-11835) puts P1 in
  state 40. Bola's own state 40 (`over.sts` 44-87) keeps it 3 ticks (anim 40, one frame of 3), the walk's velocity
  decaying: x -4.2, -2.58, -1.122 on ticks 432 to 434. Its VelSet at AnimTime 0, with sysvar(1) = 1 since `holdfwd`
  read 1 on its first tick, gives 2.5 and -7, and state 50, from tick 435 (probe 34: state 40 for 3 ticks, then y -7).
- Air: on tick 435 + n, x = -1.122 + 2.5 (n + 1) and y = -7 (n + 1) + 0.125 n (n + 1). y is under -60 for n from 10
  to 45, ticks 445 to 480.
- **No push.** `pushDetection` (char.go 13846-13957) pushes two players only when their size boxes overlap on y
  (overlapY not under 0, 13880-13890) and on x (overlapX not under 0, 13915-13957). The boxes (`sizeToBox`,
  10185-10199): P2's, facing left, x 54 to 85, y -60 to 0; P1's in the air, x - 25 to x + 25, y - 50 to y. They overlap
  on y only while y is -60 or more, and on x only while x is from 29 to 110. P1's x is 23.878 on tick 444, the last
  tick before y goes under -60, and 116.378 on tick 481, the first after: the two never hold on one tick. P2's world
  x stays 70 on every tick of the run.
- Landing (actionRun's landing from physics A, char.go 12032-12036) on tick 491, at x 141.378, into state 52, which
  runs on that tick. It slides 2.5, 2.25 and 2.025 (ticks 492 to 494, x 148.153), and state 52's VelSet stops it on
  tick 495 (2.025 times 0.9 is under 2).
- **The first turn: tick 506, in state 52.** State 52 lasts its animation's 15 ticks; on tick 506 its animtime is 0.
  `commandUpdate` (char.go 13258-13266) turns a root in state 52 with control (from tick 494) only when animTime() is
  0 or the character is IKEMEN GO's: Bola is MUGEN 2001's, so the turn waits for tick 506, P2 being behind. On the same
  tick state 52's ChangeState into 0 acts. Bola has no anim 5 (`bola.air` has no action 5), so autoTurn's
  changeAnim(5) (6490-6504) changes nothing; the E line of tick 506 shows facing -1, state 0, anim 0. No key is held,
  so both buffers' direction timers are counting down, and the flip changes no command.

**2. Crossing 2, back by a jump forward, left held.**
- Tick 512: left, now forward: one tick of walking, x 146.153. Tick 513: up and left: state 40, x 144.353, 142.733,
  141.275 on ticks 513 to 515; state 50 from tick 516, x = 141.275 - 2.5 (n + 1).
- No push: P1's air box overlaps P2's on x only while x is from 29 to 110; x is 116.275 on tick 525, the last before y
  goes under -60, and 23.775 on tick 562, the first after.
- Landing on tick 572 at x -1.225; slide to -8.0 on tick 575; control on tick 575 (state 52's CtrlSet at time 3).
- **The second turn: tick 577, in state 20, left held across it.** On tick 576 `actionPrepare`, with control and left
  held (forward while P1 faces left), walks P1 forward (state 20, x -10.0). On tick 577 `commandUpdate` turns it (state
  20, control, P2 behind): facing 1. updateFBFlip (6508-6531, `input.fbflipenemydistance` unset, so fbFlip is
  facing < 0) then gives false, and InputUpdate (input.go 2801-2817) reads left as back: on tick 577 the back timer
  starts at 1 and the forward timer at -1 (updateInputTime, input.go 696-735: a change of the held state restarts
  the count). So `holdfwd` reads 1 on ticks 512 to 576 and `holdback` from tick 577; `actionPrepare` keeps P1 walking,
  now backwards (walk.back, x -11.8 on tick 577, moving away from P2), until left is let go after frame 582.

**3. The 14 windows, from frame 600:** QCF_z, QCF_c, QCB_c, QCB_z, FF, BB, c, z, holdfwd, holdback, holdup,
holddown, TagShiftBack, TagShiftFwd, each with probe 34's keys, P1 facing right with P2 in front. Each moves P1 a few
pixels at most (BB's hop back about 30, away from P2); P1's box stays left of P2's, so no push.

**4. The command states** equal `p43-expected.txt` on every name, both players, every tick. Read from it: of the
names, QCF_z, QCF_c, QCB_c, QCB_z, FF, BB, c, z, holdfwd, holdback, holdup, holddown, TagShiftBack and TagShiftFwd
read 1, and no other; P2 reads 0 on every name and tick.

**5. States P1 enters:** 191 (the round's start), 0, 20, 40, 50, 52, and from the windows 10, 11, 12, 100, 105 and
106. None has move type A.

**6. Ours against stock.** The ours arm (vibugen's common states, headless) and the stock arm write the same `T`,
`E`, `P` and `V` lines on every tick, stock equal to the headless build.

**7. The oracle-only run with overlapping boxes** (`p43-push.input`, ours arm, headless): P1 walks right from frame
400, x = -70 + 2 (t - 399); its ground box (x - 30 to x + 30) reaches P2's (54 to 85) when x is 24, on tick 446. From
tick 446 the push moves the players apart, so P2's world x is 70 to tick 445 and not 70 on some tick from 446. If it
moves on another tick, the reading of the overlap tests above is wrong, and so are crossings 1 and 2's.

## Results

Run on 2026-12-14, after the page, the inputs, the generator and the prediction were committed.

1. **Crossing 1: held, every number.** World x -6 on tick 431; -4.2, -2.58, -1.122 on ticks 432 to 434 (state 40);
   state 50 from tick 435 (x 1.378, y -7); x 23.878 and y -58.75 on tick 444, y -63.25 on 445; y -63.25 on 480 and
   x 116.378, y -58.75 on 481; landing on tick 491 at x 141.378, the slide to 148.153 on tick 494 and no further. P2's
   world x is 70 on every tick of the run. **The first turn: tick 506**, the E line state 0, facing -1, anim 0.
2. **Crossing 2: held.** x 146.153 on tick 512, 144.353 and 141.275 on ticks 513 and 515; 116.275 on 525, 23.775 on
   562; landing on tick 572 at -1.225; -8.0 on 575; state 20 and x -10.0 on 576. **The second turn: tick 577**,
   facing 1, x -11.8, walking back (anim 21) until tick 582, standing on 583. P1's facing changes on ticks 506 and
   577 and no other.
3. **The windows: held.** No tick of the run has an entity in move type A.
4. **The command states: held.** Equal to `p43-expected.txt` on all 105 names, both players, every tick: `holdfwd`
   reads 1 on ticks 512 to 576 and `holdback` from 577.
5. **States P1 enters:** 0, 10, 12, 20, 40, 50, 52, 100, 105, 106 and 191. **Differs from the expectation**: not
   11. The page read the windows as entering 11 too; in probe 34's stored run these windows enter 10 and 12 only (11
   is the crouch's turn, which no window makes).
6. **Ours against stock: held.** The same 3,600 `T`, `E`, `P` and `V` lines, and the same 2,400 command lines.
7. **The oracle-only run with overlapping boxes: differs from the expectation.** P2's world x stays 70 on every
   tick. Two reasons, both read after the run:
   - Bola's state -1 throws (state 800, move type A) when forward is held and P2's body is within 5 pixels
     (`bola.cmd` 1044-1056): on tick 445, at x 21.8, before the size boxes meet. The throw's slide carries P1's box
     over P2's from tick 447 (x 24.878 to 28.434).
   - And IKEMEN GO pushes only when the two Clsn2 boxes overlap too, unless sizepushonly is asserted (`if
     c.asf(ASF_sizepushonly) || getter.clsnCheck(c, 2, 2, false)`, char.go 14000); `docs/tick-spec.md` records it.
     vgcmd has no boxes, so nothing pushes it, whatever the size boxes do.

   So the page's reading of the push tests was incomplete: the size boxes are only the first two of three tests.
   Crossings 1 and 2 could not have pushed vgcmd in any case. This run checks nothing about push; a run that could
   show one needs a P2 with Clsn2 boxes.

Stored: the ours arm's slice, `traces/p43-tev.trace` (every tick's `T`, `E` and `V` lines and every line from tick
139; pin `7106ff96daa420bd`; stock `2b0973043ed729e9`), and its command states, `p43/p43.cmds`.

## Second run, written before the run

The review asked for motion commands while P1 faces left with P2 in front, which the first run gave only facing right
(probe 34 checked the matcher flipped, not the world). `p43-gen.py` now puts three of the windows between the two
crossings, from frame 510, with probe 34's keys mirrored (left for right): QCF_z, QCB_c and FF. BB is left out there:
facing left it hops back about 148 pixels (the first run's BB window moved P1 148.54), and from x 128 that passes
the screen's edge (the stage's camera bound 100 and screen edge 15), which is step 6's. Crossing 2 then starts from
where the windows leave P1, after a walk back. `p43-expected.txt` is made again from the new expected facing.

Expected (the same sources as above; each window's movement is the first run's, mirrored):

1. Ticks 0 to 506 as in the first run: crossing 1 and the first turn on tick 506, at x 148.153.
2. **The left-facing windows.** QCF_z (frames 510 to 516: down, down-left, left, z): crouching, then one tick of
   walking forward, x 146.153; `QCF_z` reads 1 on tick 516. QCB_c (550 to 556: down, down-right, right, c): one tick of
   walking back, x 147.953; `QCB_c` on tick 556. FF (left on 590 and 592): the run (state 100) for a few ticks toward
   P2, about 20.2 pixels, to about x 127.75; `FF` on tick 592. P2 is never within the 5 pixels of Bola's throw (its
   body is 12.75 or more away).
3. **Crossing 2.** Right (back) on frames 630 to 640: 11 ticks of walking back, about x 147.55; standing from tick 641
   (state 0's VelSet stops the velocity under 2). Left on 645: one tick forward, about 145.55. Up and left on 646:
   state 40, take-off at about 140.675 on tick 648 (inside 135 to 146.5, the window where the air box never meets
   P2's while y is -60 or more). Landing on tick 705 at about -1.825; control on 708; walking forward on 709; **the
   second turn on tick 710**, in state 20, left held across it: `holdfwd` reads 1 on ticks 645 to 709 and `holdback`
   from 710 to 715.
4. The 14 windows from frame 760, facing right, as in the first run.
5. The command states equal the new `p43-expected.txt`; P1's facing changes on ticks 506 and 710 and no other; no
   tick has move type A; P2's world x stays 70 (vgcmd has no Clsn2 box, so nothing can push it, char.go 14000).
6. Ours against stock: the same `T`, `E`, `P` and `V` lines and command states.
7. The skip list holds on this input: `bola-skips.py ... oracle/probes/p43.input check`, the 115 units out at once,
   equals the unaltered run on every line.

The oracle-only run with overlapping boxes (`p43-push.input`) checks nothing about push, as its result above says;
it is not run again. A run that can show a push needs a P2 with Clsn2 boxes, and goes into step 6's proposal.

### Second run: results

Run on 2026-12-14, after the second run's expectation was committed.

1. **Held.** Ticks 0 to 506 as in the first run.
2. **Held.** x 146.153 on tick 516 (`QCF_z` reads 1 there), 147.953 on 556 (`QCB_c`), the run from tick 590 (state
   100 on 592, where `FF` reads 1) to x 127.753 by tick 600.
3. **Held.** 147.553 on tick 640, standing on 641; 145.553 on 645; take-off at 140.675 on tick 648; 115.675 on 658
   and 23.175 on 695, the ticks either side of the high part; landing on 705 at -1.825; -8.6 on 708; walking on 709;
   **the second turn on tick 710**, facing 1, walking back (anim 21) to tick 715, standing on 716.
4. **Held.** P1's facing changes on ticks 506 and 710 and no other; no tick has move type A; P2's world x is 70 on
   every tick. States P1 enters: 0, 10, 12, 20, 40, 50, 52, 100, 105, 106 and 191.
5. **Held.** The command states equal the new `p43-expected.txt` on all 105 names, both players, every tick.
6. **Held as far as the stock arm ran.** Ours and stock write the same 3,783 `T`, `E`, `P` and `V` lines and 2,522
   command lines, ticks 0 to 1260. **Differs from the plan**: the stock arm did not finish. The release's windowed
   build plays in real time, and with the display asleep it ran at about 10 ticks a second, so run.sh's 120 s limit
   stopped it at tick 1261 of 1359 (exit 124). Most likely the throttling of the golden image's capture
   (`docs/godot-failures.md`, 3), not yet shown by a run with the display awake. Then the pin set `VSync = 0`
   (`docs/pin-vs-stock.md`), and the stock arm, run again under that pin (`8dc8464ebdebda55`), ran to its end in 27 s:
   it equals ours on all 4,080 `T`, `E`, `P` and `V` lines and all 2,720 command lines. **Held.** The limit is not raised; the stock arm is to be run again with the display awake.
   The headless arm, which has no window, ran to its end.
7. **Held.** `bola-skips.py ... oracle/probes/p43.input check`: the 115 units out at once, every line of the trace
   and of the command states equals the unaltered run (12,356 and 2,720 lines), which equals the ours arm above.

Stored again: `traces/p43-tev.trace` and `p43/p43.cmds`, from the second run (the pins are the first run's: they
hash the fixtures, not the input).

## The runtime's world on probe 43, written before the run

Milestone 1b step 5, its world part. `TestBolaWorld` runs Bola (P1) and vgcmd (P2) in the runtime's world, in the
three forms (plain, fallback, interpreter), from a seed taken out of `traces/p43-tev.trace`, with the replay's keys,
and compares every tick after it with the trace. Bola is built with `compiler/backend-godot/testdata/bola-skips.txt`
as its skip list (115 units, measured in IKEMEN GO to change no line of probe 34's or this probe's run). Ported for
it first: IKEMEN GO's random generator (`Random`, `Rand`, `RandI`, `RandF32`, common.go 30-60), VarRandom
(bytecode.go 11373-11395), the trigger Random (`Rand(0, 999)`, 2327-2328), and PlaySnd's parameters in IKEMEN GO's
order (playSnd.Run, 5103-5190) with the sound event the headless observer writes as a `Z snd` line (the entity, the
value's prefix, group and number, the channel, freqmul after its clamp to 0.01 to 5); no audio.

**The seed: tick 312, compared from 313 to 1359.** Round state 2 starts on tick 312, and on it the round's start
gives P1 control (its E line's ctrl goes from 0 to 1) and P2 enters state 1000: that is round flow, step 7's. From
tick 313 to the end the round state stays 2, and the runtime takes each tick's from the trace. Ticks 313 to 399 hold
no key, but every one runs Bola's states -2 and -3, whose VarRandoms and Random draw on every tick: the generator is
compared on each of them. When step 7 ports the round's start, this test moves to start at tick 0.

What the seed carries, from tick 312's lines: each player's E fields (state, state and move type, velocity,
animation, life, power, control, facing, hit pause), its W line (world position and every variable of the four
kinds), and the generator from the G line, which the observer writes at the tick's end.

What it derives, from each player's earlier E lines (the runner gains this): the time in the state, as the ticks since
its state number last changed (P1: state 0 since tick 200, so 112 at tick 312's end; P2: 1000 since 312), and the
animation's clock, from the tick its action last changed (P1: action 0 since tick 200). A ChangeState into the state it
is in, or a ChangeAnim into its own action, shows on no E line; Bola's states P1 runs before tick 312 (191, then 0)
make neither. The time matters here: state -2's VarRandom of var(4) acts at `time = 2`, so a wrong time draws the
generator once more and shows on that tick's G line.

The command buffers at the seed: the matcher run on the replay's keys from tick 0 (and the engine's two frames before
it, which hold none), as `trace_lib.gd` replays them, not empty buffers.

What it takes as fresh, each right at tick 312:
- the previous state: P1's next ChangeState (tick 400) sets it before anything reads it (state 40 reads it, from 432);
- persistent counters: the only ones in the states P1 runs are state 50's two (persistent = 0), entered after the seed;
- the air jump count, 0: P1 is on the ground, where actionPrepare resets it every tick;
- the contact (mctype MC_Hit, mctime 0), targets, helpers and projectiles: none exists before or after;
- AssertSpecial's flags: cleared every tick before they are read, and set again by the states that assert them;
- the draw priority and juggle: read by nothing that runs (drawing, hits).

**The four-way's rows**, added to vgslots with the port (quoted here, as the fixture fails without it):

    ; step 5's generator: a draw, two in one expression (their order), and a draw under a branch not taken
    [State 8123, a draw]
    type = VarSet
    trigger1 = 1
    var(45) = random

    [State 8123, two draws in order]
    type = VarSet
    trigger1 = 1
    var(46) = random * 1000 + random

    [State 8123, a draw only when the branch is taken]
    type = VarSet
    trigger1 = 1
    var(47) = ifelse(var(1) > 0, random, 5)

The four-way seeds the generator in each scenario (sys.randseed, edge values and random ones) and compares, with each
result, the seed after it in both arms. Expected: 0 runs differ in each arm.

**Expected of the world, in each form, ticks 313 to 1359:**
1. Every E field the comparison reads (state, the types, the velocities, animation and element, life, power, control,
   facing, hit pause), W's world x and y and every variable, the generator on every tick, and the command states
   (`p43/p43.cmds`, all 105 names, both players): equal to the trace.
2. The sound events equal the trace's 8 `Z snd` lines, ticks 433, 492, 647, 706, 963, 995, 1161 and 1220: state -3's
   PlaySnd of 7,0 on channel 0 (which also sets var(9) to 15) when P1 starts a jump, lands or hops back.
3. No stop. If the run stops or differs on a tick the step cannot fix, it is reported with what stopped it.
4. The skip list's test: every listed unit is still refused by the census, and the list's length only falls.

**Added before any run, as the ports showed them needed.** State -3's PlaySnd (`ss.sts` 1963-1983), one of the
units the world cannot leave out, is refused for two more reasons than PlaySnd: its fifth trigger reads P2Name
(`p2name != "bola"`) and a variable through a redirect (`enemynear(0), var(9)`, the index run in the caller:
CallerArgs, IKEMEN GO's `OC_nordrun`, bytecode.go 2033-2037). That trigger is reached only in move type H, which
never happens here, but the build refuses a unit for what it writes. So both are ported: P2Name as
`OC_const_p2name` (2727-2730: `c.p2()`, then P2's name lowercased, `gi().nameLow` from the .def's [Info] name,
against the text lowercased when compiled; the IR gains the .def's name), and CallerArgs as its body run from the
caller. The four-way gives each player a name (Bola, pokebola, vgcmd or none) and adds two rows:

    ; step 5's P2Name (P2's name, lowercased, against the text), and a variable read through a redirect, its index run
    ; in the caller (CallerArgs)
    [State 8123, P2's name]
    type = VarSet
    trigger1 = 1
    var(48) = (p2name = "bola") + (p2name = "VGCMD") * 2

    [State 8123, a variable read through a redirect]
    type = VarSet
    trigger1 = 1
    var(49) = (enemynear(0), var(1)) + (enemy, fvar(2) > 0) * 1000

Expected: 0 runs differ in each arm, with these rows and with Bola's expressions that read P2Name and CallerArgs.

### The runtime's world: results

Run on 2026-12-14, after the expectation above was committed.

**Held: 0 differ in each form.** `TestBolaWorld`, ticks 313 to 1359, in the plain, fallback and interpreter forms: E
25,128 values, W 45,346, the generator on all 1,047 ticks, the 8 sounds, and 207,306 command bits compared in each, 0
differ, no stop.

Fixed in the build before that, each a fault the first runs found:
- Bola's own comments are in a one-byte code page, not UTF-8, and the generated scripts copied them, so Godot would
  not load them. Bola's states had never been written into a Godot project before. A comment is now written as UTF-8,
  each byte read as Latin-1 where the text is not UTF-8 already (`commentText`).
- A null controller with triggers wrote an `if` with no body. It now writes `pass`, after the triggers, which still run.
- vgcmd's clock: its state 1000, entered on tick 312, sets its action 0, the one it was already in, and no E line shows
  that. The runner now also tries the state's first tick as the action's start. The element check rejected the first
  start and accepted the second.

**Differs from the expectation:**
- The command states compared are Bola's own names, not the configuration's. TagShiftBack and TagShiftFwd (d and w)
  differed on ticks 1240 and 1280: the build reads the stand-in engine's `data/common.cmd`, not the release's, as
  `TestBolaCommandProbe` already notes for the same names. They are left out of the comparison the same way.
- The state time at the seed: the page wrote 112 for P1. It is 113: state 0 is entered on tick 200, and actionRun
  counts the time 1 at that tick's end, so 113 at tick 312's end. The runner computes it that way.
- The ports needed P2Name and CallerArgs too (written above before any run).

**Also run:**
- The four-way, with the generator seeded and compared after every run and each player named: 0 differ in each arm,
  with the two Const240p rows and the CallerArgs row that tells caller from target. Corrected after the review: at the
  step's commit it ran 2,536 expressions on 50,720 runs (2,530 on 50,600, written first, was a run before the last
  three rows of vgslots and vgslots640); with the review's draw shapes and P2Name against names outside ASCII added
  after it, 2,556 expressions on 51,120 runs, 0 differ in each arm.
- The skip list: the ports made 21 of its units compilable, so it shrank to 94. `TestBolaSkipList`: each listed unit
  is still refused, and the count is held at 94.
- Bola's build leaves out 353 units: the 94 listed, 258 refused in states the compared ticks never enter, and our
  state 106's MakeDust. No unit the run reaches is left refused. (The ratchet's 348 refused units are of Bola compiled
  alone, as the measurement compiled it; the world compiles Bola with vibugen's common file beside it, which adds that
  file's 5 refused units: 353.)
- The states of the 258 are named in constants.gd (`LEFT_OUT`), and entering one halts the world by name. Planted
  (`TestBolaWorldLeftOut`): with state 20 named too, the plain form stops on tick 400, P1's first walk, naming state
  20, and every value before it equals the trace (E 2,088, W 3,480).
- The swaps of the world part: 20, of which 14 are caught. The 6 that survive are branches no run reaches, marked
  unchecked in the port map: RandI's reversed bounds, VarRandom's two-value range, its default range, a negative
  index, PlaySnd's default channel, and freqmul's clamp.
