# Probe 49: the round's start

Milestone 1b step 7, stop A, before the port. It settles, before anything is built on them:
- the order in which the round's countdown reads the intro flag, which decides on which tick the fight starts: the
  flag a character asserted on the tick before (the source's order), or one asserted on the same tick;
- the countdown's hold at the end of the intros, its stall for the fight call, the position reset when the stall
  begins, and control (with state 0 for a player still elsewhere) when it ends.

## What IKEMEN GO does, read

`oracle/probes/p49-model.py` gives the source lines; in short:
- `resetRound` sets `sys.intro` to start.waittime + ctrl.time + 1 = 30 + 50 + 1 = 81 (system.go 2486), with the
  release's `data/fight.def` [Round] values, which `oracle/config/release.sha256` pins (line 10).
- `stepRoundState` runs first in each tick's `action()` (system.go 2806), before the global AssertSpecial flags are
  cleared (2858-2859). So the intro flag it reads is the one the characters asserted on the tick before.
- Above ctrl.time the countdown steps by one a tick, and is held at ctrl.time + 1 (51) while the flag is set. At 50 it
  waits for the fight call: with round.time 0, `FightScreenRound.act` lets it step only when the fight call's timer
  has counted to callfight.time (60), so 60 ticks pass at 50. On the tick it steps from 50, every player fighting is
  put back at its start (`Char.posReset`, char.go 7450-7465: the stage's start x and y, its facing, velocity 0). At 0,
  each player gets control, and state 0 if it is in another state (system.go 3297-3314).
- Round state: 0 above 51, 1 above 0, 2 at 0 (system.go 1822-1837).

## The model on the stored slices (run before this probe)

`p49-model.py` on every slice in `traces/`: 36 slices hold the round's start, and the model gives the stored round
state on every tick of each, up to the first tick of round state 3: the fight starts on tick 140 in the 30 slices
whose characters run the release's common 191 or vibugen's (which assert nothing), and on 312 in the six where Bola is
P1 (p4, p7, p8, p41, p43, p46). With the flag read on the same tick (`--no-persist`) the six give 311, one tick early.
Left out: p1, whose replay presses a key in the intro (tick 40), so IKEMEN GO skips the intros with its shutter
(`runIntroSkip`), which the port halts on by name; and four slices cut from tick 139, which hold no tick of the intro.

The six Bola slices do not settle the order on their own. Bola's 191 asserts the flag on every tick it runs, its
last on the tick it changes to state 0 (the AssertSpecial comes before the ChangeState), and 312 needs both that and the
one-tick persistence. A flag whose last assert is not the tick the player leaves its state tells the two readings
apart: so this probe.

## The fixture

`tests/synthetic-fixtures/vgintro`: vgcommon's constants and actions; its state -1 changes no state (no set-up state),
so that what the round does to a player shows. Each `.def` adds its own state 191, or none:
- **vgintro0:** no 191 of its own: vibugen's common 191, standing at once (on tick 0), asserting nothing.
- **vgintroa:** its 191 asserts `intro` on its ticks 0 to 99, moves 1 forward on its ticks 0 to 39, and changes to
  state 0 on its tick 130, with no control.
- **vgintroa640:** vgintroa at localcoord 640.
- **vgintrob:** its 191 asserts `intro` on its ticks 0 to 149 and never leaves by itself.

Every player enters 191 on tick 0 (5900, 190 and 191 on the same tick: `tick-spec.md` section 5), so a state's tick
and the round's tick are the same.

## Set-up and runs

Each stock, ours (`VG_STCOMMON=common/vibugen-common.cns`) and the headless build, `VG_CHARS=tests/synthetic-fixtures/vgintro`,
no keys pressed:

| Run | Input | P1 | P2 |
|---|---|---|---|
| p49a | `p49a.input` | vgintroa | vgintro0 |
| p49b | `p49b.input` | vgintroa | vgintrob |
| p49c | `p49c.input` (p49a's) | vgintroa640 | vgintro0 |

```bash
env VG_CHARS=tests/synthetic-fixtures/vgintro bash oracle/run.sh <release> <run> oracle/probes/p49a.input <out> \
  -p1 vgintro/vgintroa.def -p2 vgintro/vgintro0.def
```

## Expected, written before the run

Positions are world x (the W lines) unless a unit is named; control is the E line's control field.

1. **p49a, the order (the claim this probe is for).** P1 asserts the flag on ticks 0 to 99. Round state 0 to 28,
   1 from 29 (the countdown at 51), held there through tick 100 (tick 100 reads tick 99's flag); 50 on 101; at 50 from
   101 to 161 (the fight call's 60 ticks, 102 to 161); 49 on 162; 0 on 211. **Round state 2 from tick 211.** With
   the flag read on the same tick it would be 210. `p49-model.py` gives 211, and 210 with `--no-persist`.
2. **p49a, the position reset.** P1 moves from -70 to -30 on ticks 0 to 39 and stays there (state 0 from tick 130).
   On tick 162 it is at -70 again, its velocity 0, facing right. P2 is at 70 throughout.
3. **p49a, control.** Both players have control 0 until tick 210 and 1 from tick 211. P2 is in state 0 from tick 0, P1
   from 130, so the round changes no state.
4. **p49b, the later intro holds.** P2 asserts on ticks 0 to 149, P1 on 0 to 99: the countdown is held through 150,
   is 50 on 151, steps from 50 on 212 (the position reset: P1 back to -70) and reaches 0 on 261. **Round state 2 from
   261** (260 with `--no-persist`). P2, still in 191, is put in state 0 with control on 261; P1 gets control on 261.
5. **p49c, localcoord 640.** As p49a, ticks unchanged. P1's x in its own units: -140 at the start, -100 after its 40
   forward moves of 1 (20 world), and -140 on tick 162 (`startx * stage.localscl / c.localscl`, -70 * 1 / 0.5).
6. **All runs:** stock, ours and headless write the same T, E, P and V lines, and `p49-model.py` gives the stored
   round state on every tick: `--flag-ticks 0-99` for p49a and p49c, `--flag-ticks 0-149` for p49b; with
   `--no-persist` it fails each, on one tick.

Where a run differs from an item, the page says so and why before anything is built on it.

## Results

Run on 2026-12-15 after the page, the inputs, the fixture and the model were committed, each run in the three arms.
Stock, ours and the headless build write the same T, E, P and V lines in each run (p49a 990, p49b 1,140, p49c 990).
Pins: stock `b77817879a23fa1e`, ours `4d7b211f14dd19c2`, headless `7043cbef097c1bb1`. Every item holds; the page read
nothing wrong.

1. **The order.** p49a: round state 0 on ticks 0 to 28, 1 from 29, **2 from tick 211**. The intro flag the countdown
   reads is the one asserted on the tick before. `p49-model.py --flag-ticks 0-99` gives every tick (0 differ); with
   `--no-persist` it gives 210 (1 differs).
2. **The position reset.** P1 is at -69 on tick 0 (its first forward move is on tick 0), -30 from tick 39, still -30 on
   tick 161, and -70 on tick 162, facing right. P2 is at 70 throughout.
3. **Control.** Both players have control 0 to tick 210 and 1 from 211. P2 is in state 0 from tick 0, P1 from 130.
4. **p49b.** Round state 1 through 260, **2 from 261**; P1 back at -70 on tick 212; P2, in 191 until then, is in state
   0 with control on 261, P1 has control on 261. The model with `--flag-ticks 0-149` gives every tick, and 260 with
   `--no-persist`.
5. **p49c.** The ticks are p49a's. P1's x in its own units (the W line): -139 on tick 0, -100 from tick 39, -140 on
   tick 162.
6. As above: the three arms agree, and the model fails each run with `--no-persist`, on one tick.

The slices are stored whole, every line from tick 0: `traces/p49a-tev.trace`, `p49b-tev.trace`, `p49c-tev.trace`.

## Left out of the runtime's runs from tick 0

- **State 5900's RemapPal** (vibugen's common 5900, `source = 1,1`, `dest = 1,palno`), skipped by name in every run
  from the round's start (`commonSkip`, `bolaWorldSkip`); a character's own RemapPal stays refused by name. Under the
  pin it changes no palette:
  - For two different characters, each player is chosen with palette 1 (main.lua 975-989: palette 1 unless the same
    character is already on the other side, which takes its next palette). So the remap is 1,1 to 1,1 [read].
  - In a mirror match (vgvrs on both sides, probe 50) P2 asks for palette 2. A character with no such palette falls
    back to its first (char.go 4530-4549), and a remap to a palette that does not exist is refused with a warning
    (`Char.remapPal`, char.go 9377 on) [read].
  - Census: no character's own files among the 99 hold a RemapPal; the only one the benchmark characters reach is their
    common 5900's, the same controller in Elecbyte's `common1.cns` and IKEMEN GO's `common1.cns.zss` [read: counted].
  - It changes only what is drawn, which no trace line shows. It is ported with the palette drawing, against a golden
    image (the orchestrator's decision, step 7).
