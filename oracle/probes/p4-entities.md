# Probe 4: the trace covers both players, a helper and a projectile

The gate (plan section 11): "A replay file that `vibugen` wrote drives both players in stock IKEMEN GO, and the trace
has one record per tick for both players, a helper and a projectile."

This is a demonstration of the tracer, not a test of a reading: it was run without an expected answer written
first.

## Set-up

As probe 3 (`-p1.power 3000 -p2.life 1`), with `p4-entities.input`. P1 holds back and presses `x+y` on record 322:
Bola's Flash (state 1210), which places a helper on P2. Then P1 holds forward and presses `x+y` on record 420: the
kamehameha (state 3000), whose projectile KOs P2.

## Result (run 2026-12-10)

- 614 ticks traced from 700 records: the KO slowdown reads several records per tick (probe 3).
- P1 and P2: one `E` line on every tick.
- The helper (Bola's state 1212, owner P1): one `E` line on every tick from 339 to 461, after which it is gone. The
  KO is on tick 462.
- The projectile (projid 7000): one `P` line on every tick from 460 to 506.
- P1 entered state 1210 on tick 322 and state 3000 on tick 420, the ticks of their records.

What the lines hold is what stock Lua gives:
- position relative to the camera, and the camera's position;
- velocity, state, state and move type, animation and element;
- life, power, control and facing;
- the entity's hitpause, pause and get-hit shake times, and its number of targets;
- five commands, `var(3)`, and a hash of `var(0..59)` and `fvar(0..39)`.

Not in them: the generator's state, all of a character's variables (they are unbounded maps), the state owner's
state number, and events (sounds, explods, hits). Those wait for the observation patch.
