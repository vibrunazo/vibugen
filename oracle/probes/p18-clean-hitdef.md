# Probe 18: the HitDef clean-room fixture

Milestone 0 step 4, the HitDef fixture: `tests/synthetic-fixtures/vghit`, with the shared art of `compiler/fixtures`
and IKEMEN GO's own common states. It is also the first reading of the part of the tick `tick-spec.md` leaves out:
what a hit does, and when each side shows it.

## Set-up

`vghit` against `vghit` on vibugen's stage under the pin, no input. On the first tick P1 has control in round state
2 (A), its state -2 takes it into state 200: animation 200, whose hit box reaches 160 forward, already over P2
standing 140 away, and a HitDef from time 0: damage 50, `animtype` light, `ground.type` high, `pausetime` 8, 10,
`ground.hittime` 10, `ground.slidetime` 6, `ground.velocity` -3, no spark, its own sound 0,0 as the hit sound. It goes
back to state 0 with control at time 30. P2 stands in IKEMEN GO's state 0 and does not guard (it holds nothing).

```bash
VG_CHARS=tests/synthetic-fixtures/vghit bash oracle/run.sh <release> <run folder> oracle/probes/p18.input <out> \
  -p1 vghit/vghit.def -p2 vghit/vghit.def
```

## Expected, written before the run

Read in IKEMEN GO's source: system.go (a tick runs every character's turn, then the collision pass, then each
character's `tick()`; the trace is taken after them, tick-spec section 7); char.go `hitResultCheck`, the hit's
application (around line 13544), `tick()` and `actionRun`; and `data/common1.cns.zss` state 5000. `data/common.const`
gives 0.7 for the attacker's power per damage and 0.6 for the target's.

1. **A is tick 140**, as in probes 16 and 17: P1's state is 200 from tick 140.
2. **The hit lands on tick A.** State 200 runs from -2 in P1's turn on A; its animation's frame is committed in that
   turn; the collision pass after the turns finds the hit box over P2.
3. **On tick A, the trace shows** (the collision, then `tick()`):
   - P1: hitpause 8. The hit sets `pausetime[0]` + 1 = 9 (the +1 for a `mugenversion` 1.0 character, `hpfix`),
     and P1's `tick()` counts it down once.
   - P2: state 5000 and move type H (its `tick()` changes it, before the state runs), hitpause 0 (that change resets
     it), shake time 10 (`pausetime[1]`), life still 1000.
4. **On tick A + 1** the held damage is taken in P2's turn, being in move type H: life 950. Both powers rise in the
   same turns: P1's by 35 (0.7 x 50), P2's by 30 (0.6 x 50).
5. **P1's hitpause** is 8 - k on tick A + k, and 0 from A + 8. P1 does not move.
6. **P2's shake time** counts down in its turns from A + 1: 10 - k on tick A + k, 0 on A + 10.
7. **P2 leaves state 5000** when its shake is over: on A + 11 its state reads the shake time 0 and changes to 5001
   (no y velocity, no fall). So 5000 on ticks A to A + 10, 5001 on A + 11.
8. **P1 is back in state 0 with control on tick A + 38.** Its state's time does not count while it is in hitpause
   (ticks A + 1 to A + 8), so its `time = 30` comes 8 ticks late.
9. **The hit sound** is P1's own sound 0,0: stock plays it from `clean.snd`; the trace does not hear it, and stderr
   has nothing about the file.

## Result (run 2026-12-10, stock IKEMEN GO v1.0.0, pin `72a1d168bc839d11`)

**All nine held** (`p18-check.py`, 7 checks; item 2 is what item 3 shows, and item 9 is stderr's 10 lines, none
about the files).
- A was tick 140, and the hit landed on it: P1 hitpause 8 and one target; P2 in state 5000, move type H, hitpause 0,
  shake time 10, life 1000.
- On 141 P2's life was 950, P1's power 35 and P2's 30.
- P1's hitpause ran 8 to 0 (0 on 148); P2's shake time 10 to 0 (0 on 150); P2 was in 5001 from 151; P1 was back in
  state 0 with control on 178, eight ticks late, as its state's time stood still through the hitpause.

Seen and not predicted: in 5001 P2 is knocked back 3 on 151, then 2.55 and 2.1675 (stand friction on the -3 velocity),
and is in state 0 from 162. `python oracle/probes/p18-check.py <out>/p18.trace` checks a trace against this page.

This is what `tick-spec.md` did not cover: **a hit lands in the collision pass after every character's turn; the
same tick's `tick()` changes the target's state and move type and counts the attacker's hitpause down once; the
damage and the power come in the next turn.** For `tick-spec.md`, when the orchestrator agrees.
