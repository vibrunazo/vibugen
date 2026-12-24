# Probe 70: HitOverride

Milestone 1d's step 3, its first part. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are
char.go's at v1.0.0 unless another file is named.

A character has 8 slots. While one is active, a hit it fits sends the character to a state of its own instead of to a get-hit state.

## What IKEMEN GO does, read

1. **The controller** (bytecode.go 10350-10410) writes the whole slot. `slot` below 0 or above 7 is 0; `time` 0 or below -1 is 1; -1 has no end; no `attr` is 0, which nothing fits;
   no `stateno` is -1.
2. **Its time** goes down in `actionPrepare` (11811-11820), before the tick's states, and neither in the character's own hit pause nor while a pause holds it. So `time = 1`
   lives for the hits of the tick that made it. A new round empties every slot (3554).
3. **Which slot** (10906-10944): the lowest one that is active, shares the attack's type, and holds the attacker's state type **on that tick**. For a HitDef its own S, C or A is not
   looked at (for a projectile it is).
4. **A HitDef with `p1stateno` or `p2stateno` misses** when a slot fits (10932-10935; `missonoverride` is -1). It is not spent and may hit on the next tick.
5. **A guarded hit becomes a hit** (10958-10964), after the guard was decided: the hit's damage with `guard.kill`, the hit's pauses and power.
6. **`forceair`** (10949-10957) first settles the sign: a ground type None with another air type becomes a hit, and a hit whose air type is None becomes one of no type. Then, if the
   result is still 1 or -1, the character's state type is A at once: so one who was guarding stays on the ground, and the rest of the hit is reckoned for one in the air.
7. **The attacker's side is a hit like any other**: MoveHit, HitCount, the hit pause, power. **Left out** (11576-11636): it gets no target, and with that the received
   hits, a snap's bind, both facings, the juggle points (neither spent nor put to 0), the palette effect, the shake and the corner push.
8. **The damage is held, not taken.** `tick` puts the character in move type H, by the get-hit change (12561), and then in the slot's state (12635-12639). On the next tick that
   state's own move type comes first (bytecode.go 15527), and the held damage is taken after the states, in move type H alone, and forgotten either way (12056-12060). **So a state of
   move type I takes no damage and does not die**, and GetHitVar(damage) shows it on the state's first tick only.
9. **The get-hit change comes first**, so PrevStateNo is 5000, 5010, 5020, 5070 (a trip) or 5080 (lying down), and control is lost with it. One hit lying down still goes down by
   `down.gethit.offset`. With no `stateno` the get-hit state stays; there is no target all the same.
10. **The slot's state needs no hit** (12632-12638): a HitDef of type None that meets a slot sends the character there too, with nothing in between: PrevStateNo is the state it was
    in, it keeps its control, no damage is done and the attacker does not stop.
11. **Any slot that is active, whatever its attribute,** lets GetHitVar(damage) be more than the life left (11335-11340).
12. **A snap's offset is written, and moves the character only when it acts in move type H** (11265-11274, 12337-12342). In a state of move type I it stays written: **the next hit into move
    type H moves the character by it**, though that hit has no snap.

## The fixture

`tests/synthetic-fixtures/vgslot`: `vgslota`, an IKEMEN GO character at localcoord 320, and `vgslotb`, a MUGEN 1.0 one at 640, which share `vgslot.st`. Player 1 strikes, player 2 has the
slots; both have 100 of attack and defence. The blow does 100 (guarded 40), stops both for 8, gives 30 and 10 of power, turns the one it hits round and colours it for 4 ticks. Between two cases
player 2 empties its slots and has its life back. State +1 keeps GetHitVar(damage), NumTarget, MoveHit, MoveContact, HitCount, PrevStateNo, GetHitVar(hitcount) and
GetHitVar(hitshaketime), each tick, in a hit pause too.

- **p70**: `vgslota` strikes `vgslotb`. **p70x**: the other way round.
- **p70k**: two rounds, for what a round's end does to the slots, and for a blow that kills.

## Expected

`p70-check.py` holds it for each case: on the tick of the contact, C, the state, its owner, the state type and move type, control, targets and hit pauses; on the ticks after it
the life, the power, the place, the facing and what state +1 kept. A case begins every 40 ticks, from 204; the blow is made on T + 4 where nothing else is said.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | the same blow, no slot | 5000, 900 of life, a target, turned, coloured |
| B | 244 | slot 9, into a state of move type I; slot 1 into another | slot 9 is slot 0: 560 from 5000; no target; GetHitVar(damage) 100 on C + 1, 0 on C + 2; life 1000 |
| C | 284 | into one of move type H | 561; life 900 |
| D | 324 | no `stateno` | 5000, then 5001; life 900; no target, not turned, not coloured |
| E | 364 | life 50, into 560 | GetHitVar(damage) 100; life 50 |
| F | 404 | guarded on T + 10, into 561 | life 900, the hit's pauses and power |
| G | 444 | the same with life 50 and `guard.kill = 0` | GetHitVar(damage) 49, life 1 |
| H | 484 | slots 0 (C, NA), 1 (S, SA), 2 and 5 (S, NA) | slot 2's |
| I | 524 | the HitDef says C, NA, the attacker stands; slots 0 (C, NA) and 1 (S, NA) | slot 1's |
| J | 564 | `p1stateno`, against a slot of 10 made on T | nothing on T + 4 to 9; on T + 10 player 1 in 470, player 2 in 5000 |
| K | 604 | `p2stateno`, the same | nothing on T + 4 to 9; on T + 10 in 1100 of player 1's, PrevStateNo 5000 |
| L | 644 | slot -3 of time 0, made on T + 4 | 560: it is slot 0, for that tick |
| M | 684 | time 1, made on T + 3 | gone: as A |
| N | 724 | player 2's blow on T + 2 stops it for 10 ticks, and its slot of 2 is made on that tick; player 1's own slot has it strike back on T + 6 | 560 on T + 6: the slot stood still. Player 1, in a state of move type A, lost no life |
| O | 764 | player 1's Pause of 10 on T + 2, moving; a slot of 4 made on T; the blow on T + 6 | 560: the slot stood still |
| P | 804 | `forceair` | state type A at once; from 5020; life 900 |
| Q | 844 | `forceair`, guarded | state type S; from 5000; life 900 |
| R | 884 | `forceair`, ground type None, air type High | a hit: as P |
| S | 924 | `forceair`, ground type High, air type None | state type A; from 518, no damage, no power, no hit pause; MoveHit 1 |
| U | 964 | ground type None, into a state that says nothing of control, which it has | from 519, with control; no damage, no power, no hit pause; MoveHit 1 |
| V | 1004 | a trip | from 5070 |
| W | 1044 | lying down | from 5080; 15 lower |
| X | 1084 | crouching | from 5010 |
| Y | 1124 | snap to 90, into 560 | stays at 20 |
| Z | 1164 | no snap, into 561 | **goes to 50, by Y's snap** |
| AA | 1204 | snap to 90, into 561 | goes to 50 |
| AB | 1244 | a slot for S, HP | does not fit: as A |
| AC | 1284 | with control, into the state that says nothing of it | no control |

**Run k**: a blow on life 50 with a slot into 561 that has no end: life 0. In the second round the same blow, with nothing said of slots: as A. Then one on life 50 with a slot for S, HP
only: GetHitVar(damage) 100, life 0.

What this cannot see: the juggle points and the received hits (function cases), the shake and the spark (drawing), a projectile (not ported). A pause that ends while a slot stands still, and
a slot written over by another, are left to the function cases too.

## Results (2026-12-24)

**Run** on the headless build and on stock with vibugen's common states, and on the headless build with IKEMEN GO's own; `VG_CHARS=tests/synthetic-fixtures/vgslot`,
`VG_STCOMMON=common/vibugen-common.cns`; p70k with `-rounds 2`.

| Run | Checks | Differ, with either common states | Stock against headless, lines that differ |
|---|---|---|---|
| p70 | 677 | 1, then 0 | 0 of 3,972 |
| p70x | 677 | 1, then 0 | 0 of 3,972 |
| p70k | 71 | 0 | 0 of 4,929 |

All twelve rules came out as they were read. **The one difference was the page's**: in K it had PrevStateNo as the state the character was in; one hit into a state by `p2stateno` reads
5000 there (char.go 12574-12589), which vibugen's runtime has had since the custom states.

**Two slips of the fixture, corrected before p70k's run counted**: the run was too short for a second round, and the count of that round's ticks stood still in player 1's hit pause,
so that the two characters changed state 8 ticks apart. p70 and p70x never read that count.

The traces `traces/p70-tev.trace`, `p70x-tev.trace` and `p70k-tev.trace` are the headless runs' with vibugen's states, whole.
