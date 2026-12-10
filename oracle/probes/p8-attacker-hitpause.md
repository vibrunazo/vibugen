# Probe 8: a changed input through the attacker's own hitpause

Probe 3 crossed a SuperPause, a defender's hit shake and the KO slowdown, but not an attacker's own hitpause: the
kamehameha's `pausetime = 0,10` gives its attacker none. The gate names "a hitpause".

## Set-up

The pin, vibugen's stage, `p8-base.input`: P1 walks forward a little, then presses `x` every 15 ticks; P2 walks
into range. In the base run (run before this page was written):
- Tick 345: P1 enters Bola's stand light punch, state 200 (`pausetime = 10+var(20)*2, 5+var(20)*2`).
- Tick 349: the punch hits. P1's own `hitPauseTime` is 9 on tick 349 and counts down to 1 on tick 357.
- P2 shakes 5 down to 1 over ticks 349 to 353.

The SuperPause and the KO slowdown are probe 3's; the Pause is left to a synthetic fixture (step 4). Bola's only
Pause needs its anti-combo counter, `var(26)`, which a scripted match does not reach simply.

## Expected, written before the changed runs

As probe 3 (read: commands step every tick for every character, char.go `commandUpdate`; a hitpause changes only the
buffering): record k is the input of tick k throughout, because no frame here runs without a tick.

| Run | Press | Where it falls | First difference expected |
|---|---|---|---|
| a | P1 `a` on record 353 | inside P1's own hitpause | tick 353, P1's `a` |
| b | P2 `a` on record 351 | inside P2's hit shake | tick 351, P2's `a` |
| c | P1 `a` on record 362 | after P1's hitpause, P1 still in state 200 | tick 362, P1's `a` |

The base run, repeated, is identical to itself.

## Result (run 2026-12-10)

**All three held, and the repeated base run was identical to the first.** Each run first differs from the base run
on the predicted tick, in the `a` bit of the predicted player's `cmds`:
- a: tick 353, P1, `00000` to `00100`;
- b: tick 351, P2, `10000` to `10100` (P2 is still holding forward);
- c: tick 362, P1, `00000` to `00100`.

With probe 3, a changed input lands on its own tick through a SuperPause, a defender's hit shake, an attacker's own
hitpause and the KO slowdown (where a tick uses the record of its own frame). The base trace is committed as
`traces/p8-base.trace`.
