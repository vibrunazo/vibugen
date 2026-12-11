# Probe 34: Bola's commands, against IKEMEN GO

Milestone 1a, step 7, item 1. The runtime's command matcher was checked on vgcmd's commands in a match (probe 30) and on
20,076 random cases. This probe asks the same of Bola's own commands, the project's character: 101 of them, 99 names,
and the configuration's 18. Its expectations come from IKEMEN GO's own matcher (`oracle -cmdprobe -all`), committed
before the run. Stock IKEMEN GO then answers for every name, through a command overlay that asks Lua's `command()`
each tick, and `TestBolaCommandProbe` runs the same keys through the runtime's matcher.

What it does not check: the runtime's command update inside a world, with Bola. Bola stands in state 0 with control,
where the runtime's `commandUpdate` reaches the automatic turn, which is not ported (`autoTurn` changes the animation:
step 1b), and the world halts there. So the runtime side runs the matcher alone, on the keys, the facing and the frames
before tick 0 the prediction uses; the match checks that the prediction holds in a real engine.

## Set-up

Bola (P1) against `vgcmd` (P2), on `vgbolagold`'s stage, as probe 33. P2 is vgcmd, not Bola, because vgcmd stands
still in state 1000 with no boxes at all: no attack of Bola's can hit it, so neither player enters a hit pause, during
which IKEMEN GO lengthens every buffer by a tick (two for a WinMUGEN character like Bola: `commandUpdate`, char.go
13289-13296), and nothing pushes either across the other, so neither turns. The prediction models neither.

`p34-gen.py` writes the replay (`p34.input`) and the names (`p34-names.txt`) from Bola's command file and the release's
`data/common.cmd`: P1 performs each command once, in a window of 40 frames of its own, from frame 400; P2 presses
nothing. A dry run with no key (this probe's own, not stored) found the round's first tick of state 2 at tick 312 and
tick 0 on frame 2, as probe 30 did; frame 400 is tick 398.

```bash
python oracle/probes/p34-gen.py chars/bola-v1.1/PROG/bola.cmd <release>/data/common.cmd 400 oracle/probes
oracle -cmdprobe -all -preframes 2 chars/bola-v1.1/PROG/bola.cmd <release>/data/common.cmd oracle/probes/p34.input \
  > oracle/probes/p34-expected.txt   # the header line then rewritten to name the command
V='VG_CHARS=tests/synthetic-fixtures/vgcmd tests/synthetic-fixtures/vgbolagold'
A='-p1 bola-v1.1/bola.def -p2 vgcmd/vgcmd.def -p1.color 1 -p2.color 1 -s chars/vgbolagold/stage.def'
env "$V" VG_CMDS=oracle/probes/p34-names.txt bash oracle/run.sh <release> <run> oracle/probes/p34.input <out> $A
env "$V" bash oracle/run.sh <release> <run2> oracle/probes/p34.input <out2> $A
python oracle/probes/p34-check.py <out>/p34.trace <out>/p34.cmds <out2>/p34.trace
oracle -cmdprobe -all -preframes 2 -facing <out>/p34.trace chars/bola-v1.1/PROG/bola.cmd <release>/data/common.cmd \
  oracle/probes/p34.input > oracle/probes/p34-expected-facing.txt   # after the run (below)
```

The command overlay (`oracle/driver/cmds.lua`, `VG_CMDS`) enters only that run's copy of the configuration, like the
screenshot hook: a third Lua callback that writes, each tick, which of the names read true for each player through
Lua's `command()`. That is IKEMEN GO's `Char.commandByName`, which asks the same `Char.command` the trigger asks in the
character's own state (char.go), key control and the AI's cheat included (both slots are human).

## Expected, written before the run

**Computed by IKEMEN GO's own matcher** (`p34-expected.txt`): of Bola's 99 names, 47 read 1 at least once. The 52 that
never do are the 50 `ia` commands (32 steps in a time of 1 tick: only IKEMEN GO's AI cheat completes one, and both
slots are human) and the two on the start button, `start` and `holdstart`, which a replay does not press. Of the
configuration's names, `TagShiftBack` and `TagShiftFwd` (d and w) read 1; the release's other 16 commands have no keys
(`command =`), and the 4 of them whose names Bola does not also define never read 1. Every form Bola writes is among
those completed: releases (27 of 77 commands), sequences (30 of 80), `>` (5 of 55), several keys at once (12 of 62),
holds (9 of 11), the four diagonals (22 of 22) and `$` (6 of 6); Bola has no charge. P2 reads 0 on every name and tick.

**Read in IKEMEN GO's source**, what the comparison assumes of the engine around the matcher:
1. As probe 30: the round's reset empties every command list before the round's first tick (system.go 2525), and
   the engine runs two frames before tick 0, with no key.
2. Before tick 312 the round is in its intro; `inputWait` resets the buffers each frame then (char.go 13279-13284). The
   replay presses nothing before frame 400, so the reset changes nothing the prediction holds.
3. P1 is never in a hit pause or a pause (P2 has no box to hit; a super's pause needs power, and P1's starts at 0) and
   never faces left (nothing crosses). The checker counts any tick that breaks this; 0 is expected. *(Wrong, the run
   found: below.)*
4. A player's key control is true throughout (char.go 3518); with it false, `command()` would read 0 whatever the buffer
   held.

**The run, then:** the overlay's P1 bits equal the prediction for all 105 names on every tick; P2's are all 0; the
tracer's own five names agree with the overlay; and the run with the overlay writes the same T, E and V lines as the
run without it.

## Run (2026-12-11), stock IKEMEN GO v1.0.0

**The prediction made before the run failed**, on 17 of P1's names (the QCF and QCB family, HCB_b, kamehameha xy,
holdfwd, holdback) on 27 ticks, all of them in the 340 ticks P1 faced left (785 to 834 and 901 to 1190) or just after.
Bola's state 1000 is a dash by `PosAdd`, 48 pixels every 4 ticks, which carried P1 from x -87 to 105, past P2 at 70,
and IKEMEN GO's automatic turn then turned P1, so back and forward swapped. Item 3 above was read, and wrong. P2 has no
Clsn2 box, so nothing pushes it (tick-spec section 2); that a 48-pixel step would also clear a P2 with boxes is read,
not run. No tick had a hit pause or a pause.

**What was added after the run.** `oracle -cmdprobe` gained `-facing <trace>`: each tick's facing for each player
from a trace's E lines, so the matcher takes the engine's own turns. That facing is the one at the tick's end, while
the command update reads the facing it has at its own point in the tick, after the automatic turn (char.go 13258-13270)
and before the states run. In this run P1's facing changed on ticks 785, 835, 901 and 1191, and the matcher took each
new facing on the tick the E line first shows it. That the two agree on every tick is a result of this run, not a
rule: a turn made later in a tick than the command update (a `Turn` controller in a state) shows on that tick's E line
a tick before the command update reads it, and a later probe that meets one would differ by a tick there. With stock's own
run (`p34/p34.trace`), IKEMEN GO's own matcher (`p34-expected-facing.txt`, made after the run and named so) equals the
overlay on every name, both players, every tick: 520,800 command states, 0 differ. Under the run's facing 43 of
Bola's 99 names read 1 at least once (47 with P1 facing right throughout).

**Also run:**
- The overlay changes nothing it should not: the run with it and the run without it write the same 7,460 T, E and V
  lines; the tracer's five names agree with the overlay on every tick.
- `p34-check.py` passes on the stored run (`p34/p34.trace`, `p34/p34.cmds`), and reports the pre-run prediction's 17
  names, every differing tick in or within 40 ticks after a left-facing one. Planted, one bit of the overlay flipped:
  it fails.
- `TestBolaCommandProbe` runs Bola's commands, as the backend writes them, through the runtime's matcher on the same
  keys: with P1 facing right throughout against `p34-expected.txt`, and with the run's facing against
  `p34-expected-facing.txt`. Each case: 99 names, both players, 2,480 ticks, 0 differ. Planted, each caught: P1's
  facing flipped in the probe (30 names differ), the runtime's `>` check skipped (1 name).

**What this leaves unchecked:** the runtime's command update in a world, with Bola: the automatic turn, the buffers'
reset before the round, and the buffering through a hit pause or a pause, which this run did not reach. Bola's 50 `ia`
commands (the AI's cheat) and its two on the start button never complete here.
