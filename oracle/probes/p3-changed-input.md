# Probe 3: a changed input first differs at the tick named in advance, through a SuperPause, a hit and a KO slowdown

The gate (plan section 11): "A changed input first differs at the tick named in advance, through a hitpause, a
SuperPause and a KO slowdown." Plan 6.3: "what happens during KO slowdown, when the engine consumes records per
frame and not per tick".

## Set-up

As probe 1, with `-p1.power 3000 -p2.life 1` and the full tracer (`oracle/driver/trace.lua`: a `T` line per tick
with the frame counter, an `E` line per player and helper, a `P` line per projectile).

**The base run** (`p3-base.input`, run before this page was written). P1 holds forward on records 335 to 355 and
presses `x+y` on record 340: Bola's kamehameha (state 3000). With nothing pressed before it, the fight (round state
2) starts at tick 312. In the base run's trace:

- Tick 340: P1 enters state 3000. Its SuperPause (`time = 32`) holds P2 on ticks 341 to 372 (P2's `pauseTime()` 32
  down to 1).
- Tick 380: the projectile (projid 7000) appears and P2 is hit (state 5000). On tick 381 P2's life is 0, and on tick
  382 the round state is 3 (KO).
- The trace's frame counter is the tick plus 2 up to tick 383. From tick 384 the KO slowdown spreads each tick over
  several frames (4, then 3, then fewer): tick 390 runs in frame 413, and tick 391 in frame 417.

The SuperPause and the hit happen before the slowdown, so the runs below cross all three.

## Expected, written before the changed runs

Read in IKEMEN GO's source, not run:
- Each frame, `update()` advances the frame counter and reads the next record (netplay.go `Update`).
- Commands are updated only inside a tick (`charList.action()` under `tickFrame()`, system.go; `commandUpdate`,
  char.go 13236).
- A character held by a SuperPause still has its commands stepped every tick; the pause changes only the buffering.

Probe 1 showed tick 0 at frame 2 using record 0. So **the record a frame uses is its frame counter minus 2**,
whether or not the frame runs a tick. Each changed run is the base run plus one press:

| Run | Press | Where it falls | First difference expected |
|---|---|---|---|
| a | P2 `a` on record 360 | P2 held by the SuperPause | tick 360, P2's `a` |
| b | P2 `a` on record 383 | after the hit (380) and the KO (382), before the slowdown | tick 383, P2's `a` |
| c | P1 `a` on record 411 | in the slowdown: tick 390 runs in frame 413 | tick 390, P1's `a` |
| d | P1 `a` on record 412 | in the slowdown: frame 414 runs no tick | none: the record is read and replaced before any tick sees it |

The base run, repeated, is identical to itself.

## Result (run 2026-12-10)

**All four held, and the repeated base run was identical to the first.** The first trace line that differs from the
base run:

| Run | First difference | Field |
|---|---|---|
| a | tick 360, P2 | `cmds` `00000` to `00100` (`a`) |
| b | tick 383, P2 | `cmds` `00000` to `00100` |
| c | tick 390, P1 | `cmds` `00000` to `00100` |
| d | none | the whole trace is identical to the base run |

So, for this pinned set-up:
- **Through a SuperPause and a hit, record k is the input of tick k**, as in probe 1. A character held by a
  SuperPause still sees its commands on the tick they arrive.
- **In the KO slowdown, the engine reads a record every frame.** A tick uses the record of the frame it runs in:
  its frame counter minus 2.
- **A record read in a frame that runs no tick is lost.** To press something during the slowdown, a replay writer
  must put it on a frame that runs a tick. That needs the frame-to-tick map, which the trace's `T` lines give.

What this probe does not cover: a hitpause of the attacker. The kamehameha's `pausetime = 0,10` gives P1 no
hitpause, so only the defender's shake was crossed. A Pause (as opposed to a SuperPause) is not covered either.
