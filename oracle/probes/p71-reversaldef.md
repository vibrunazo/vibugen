# Probe 71: ReversalDef

Milestone 1d's step 3, its second part. The reading and the expectations were written before any run; the results are at the end. IKEMEN GO's lines are
char.go's at v1.0.0 unless another file is named.

A ReversalDef is a HitDef that answers another's: it hits an attack, not a body. In what follows R is the character with the ReversalDef and S the one that strikes.

## What IKEMEN GO does, read

1. **It is the character's HitDef** (bytecode.go 8011-8036): the same record, reset, with `reversal.attr` and HitDef's own parameters. It is active in any move type (12411). An empty
   `reversal.attr` is 0: no ReversalDef, which is how one is ended.
2. **Box against box** (977-981, 13536): R's Clsn1 must touch S's Clsn1. S's HitDef must be active, S not of move type I, and the HitDef's own attribute, S, C or A included, must share a
   state and a type with `reversal.attr` (10631-10644). Neither S's NotHitBy nor the ReversalDef's `hitflag` is asked, for that test returns before them.
3. **It beats a HitDef of any priority**, and as long as it could answer, the HitDef cannot hit R (10740-10751). Where it cannot (another attribute, no Clsn1), the HitDef hits R as ever.
4. **Two ReversalDefs** pass each other by unless one also has `attr`: that one can be reversed. With `attr` in both, the first of the two tests makes them even and the second lets
   player 1's win (10741-10749, 14168-14192).
5. **S is stopped, not hit** (13548-13626): no damage, no get-hit state, its own state goes on unless `p2stateno` sends it to one of R's. Its HitDef is spent. MoveReversed counts from 1, MoveHit and MoveContact are
   0. Its HitDef's S, C or A becomes the one it is in (12537-12541), for HitDefAttr. It is held for the second number of `pausetime`.
6. **R has hit** (13541-13547, 13627-13633): MoveHit, MoveContact, HitCount by `numhits`, `getpower`, a target, `p1stateno`. It is held for the first number of `pausetime`. `givepower` gives
   nothing. `p2facing` and the palette effect reach S; `p1facing` does nothing, for the attacker's facing is changed for a result of 1 alone (11019).
7. **S cannot be hit for a while** (984-990, 13568, 11912): the first number of `pausetime` + 1, counted down before each tick's hits, in a pause too: the rest of the contact's tick, then as many ticks as the
   first number says. With `attr` a throw's, the same holds for R (13648), and the ReversalDef is spent.
8. **`pausetime = 0, 0` holds nobody**: the value is at least 1, and the tick of the contact counts it down (12639).
9. **A ReversalDef that has connected is still there**, but does not answer the same S twice (13520), and S's next HitDef hits R (10714). One that runs on every tick forgets whom it met and
   answers again. **A HitDef that has already hit R is not answered** (13521).
10. **With HitOverride on S**: a slot asks for the ReversalDef's own `attr`, so one without is never taken. With it, S goes to the slot's state and is no target; with
    `p1stateno` too the ReversalDef misses, while S's HitDef still cannot hit R (rule 3): nothing happens.
11. **Of `ground.type` None**, S being on the ground: R is not held (13627).
12. **S's lists are not cleared** (10124, 13617): being reversed marks S (`hittmp` -1) until a hit puts it in move type H; not even a new round takes the mark away. While it is there S does not leave the lists
    of those that have hit it. Two things come of it:
    - **a bind outlives its target.** R's next state has no ReversalDef, so R lets go of S as a target on the tick after, S not being in move type H (10088-10110). S is then neither placed by R nor
      released: it stands where it was put while the bind's time runs, GetHitVar(isbound) is 1 even after that, and it goes off at the speed the bind gave it: R's, as a number, not converted to S's units (9967);
    - **`nochainid = 0` misses S**, whose last hit was R's: normally that is forgotten a tick later.
13. While the time of such a bind runs, **R being hit sends S to its own 5050** (12499-12505).

## The fixture

`tests/synthetic-fixtures/vgrev`: `vgreva`, an IKEMEN GO character at localcoord 320, and `vgrevb`, a MUGEN 1.0 one at 640, which share `vgrev.st`. Player 1 is S, player 2 R; both have 100 of
attack and defence, and stand 60 apart, each one's Clsn1 across the other's. The ReversalDef has damage 100, `pausetime = 8, 12`, `numhits = 2`, 30 and 10 of power, and colours S
for 4 ticks. State +1 keeps MoveReversed, NumTarget, MoveHit, MoveContact, HitCount, PrevStateNo, HitDefAttr = S, NA, GetHitVar(isbound) and GetHitVar(fall), in a hit pause too.

- **p71**: `vgreva` strikes `vgrevb`. **p71x**: the other way round.
- **p71k**: two rounds: a reversal, a blow of S's that kills R, and case C in the second round.

## Expected

`p71-check.py` holds it. A case begins every 40 ticks, from 204; S strikes on T + 4 where nothing else is said. "Reversed" is: on that tick each in its state, S of its move type and with no target, R with one, the two
hit pauses, S coloured; no life lost; on the next tick 30 and 0 of power, S's MoveReversed 1, R's MoveHit, MoveContact and HitCount 1, 1, 2.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | R strikes S, which no one has reversed: a blow of no type, on T + 12 one with `nochainid = 0` | a target for one tick; then S is hit on T + 12 |
| B | 244 | a blow of priority 7; `p1stateno`, `p2facing = -1` | reversed on T + 4, R in 570; S turned once it is free |
| C | 284 | A again | the first blow lands, the second never does |
| D | 324 | `reversal.attr = S, SA, HA` | R is hit |
| E | 364 | `reversal.attr = C, NA`, the blow S, NA | R is hit |
| F | 404 | the blow C, NA by one who stands, `reversal.attr = C, NA` | reversed; HitDefAttr = S, NA is 0 on that tick, 1 on the next |
| G | 444 | R has no Clsn1 | R is hit |
| H | 484 | S has no Clsn1 | nothing |
| I | 524 | S has no HitDef | nothing |
| J | 564 | `p2stateno`, `fall = 1` | reversed, S in R's 1100, move type H, PrevStateNo the state it was in, GetHitVar(fall) 1; no life lost |
| K | 604 | one ReversalDef, `pausetime = 0, 0`; S strikes on T + 4 and T + 16 | reversed on T + 4, no one held; R is hit on T + 16 |
| L | 644 | the same, the ReversalDef on every tick | reversed twice, HitCount 2, then 4 |
| M | 684 | an empty ReversalDef on T + 3 | R is hit |
| N | 724 | `pausetime = 4, 12`, R of move type A; its HitDef from T + 5 on, in its own pause | reversed; S is hit on T + 9 |
| O | 764 | the same with `0, 0` | S is hit on T + 5 |
| P | 804 | `attr = S, NT`, `pausetime = 4, 0`; S strikes on every tick from T + 5 until a blow lands | reversed; R is hit on T + 9 |
| Q | 844 | the same without `attr` | R is hit on T + 5 |
| R | 884 | R is hit into 573 by a slot; 573 has a ReversalDef, S's HitDef is still up | nothing more |
| S | 924 | two ReversalDefs, S's with `attr = S, NA` | S is reversed, on T |
| T | 964 | the same, both with it | R is reversed |
| U | 1004 | neither with it | nothing |
| V | 1044 | S has NotHitBy = SCA, AA; `hitflag = A` | reversed |
| W | 1084 | `ground.type = None` | reversed, R not held |
| X | 1124 | S has a slot of HitOverride to 574, the ReversalDef `attr = S, NA` | S in 574, no target, not coloured |
| Y | 1164 | the same with `p1stateno` | nothing |
| Z | 1204 | `p1facing = -1`, `p2facing = 1` | reversed, nobody turned |
| AA | 1244 | `0, 0`; R's 572 binds S for 5 ticks, 45 before it, and goes back at 3 a tick | S put there on T + 5 alone; it stands until T + 9, then goes at R's number; GetHitVar(isbound) 1 to the end |
| AB | 1284 | R's 575 binds S for 20 ticks; S strikes on T + 12 | R is hit, S in its own 5050 on that tick |
| AC | 1324 | S is of move type I | nothing |

**Corrected after a first run and a second**, and committed again before the next. The rules above and the table's right column stayed as they were; the differences came from the fixture:
the ReversalDef turned S round in every case, so that its second blow (K, P, Q, AB) struck the other way: only B turns it now. In N, R was of move type I until its pause ended, for the new
state's own type comes with its first turn, and a HitDef of one in move type I is not active; and with `persistent = 0` it ran once, in the pause, and was forgotten as the state began.
In P and Q S struck without end and was still held when the next case was to begin.
In AA the two bodies meet at about T + 20 in p71: the places are compared up to T + 17.

In p71k: B on 204, then 5000 and the round's end; in the second round C as above.

## Results (2026-12-24)

**Run** on the headless build and on stock with vibugen's common states, and on the headless build with IKEMEN GO's own; `VG_CHARS=tests/synthetic-fixtures/vgrev`,
`VG_STCOMMON=common/vibugen-common.cns`; p71k with `-rounds 2`. The third run of p71 and p71x is the one that counts; p71k's first was already right.

| Run | Checks | Differ, with either common states | Stock against headless, lines that differ |
|---|---|---|---|
| p71 | 978 | 0 | 0 of 4,092 |
| p71x | 978 | 0 | 0 of 4,092 |
| p71k | 107 | 0 | 0 of 5,142 |

All thirteen rules came out as they were read. **Not reached by a case, read only**: `chainid`, which counts for a ReversalDef too; a ReversalDef against one in the air whose `air.type` is None (rule 11's
other half); the spark, which stands at S from R's side; the shake; the juggle points S loses for a fall. The function cases have them.

The traces `traces/p71-tev.trace`, `p71x-tev.trace` and `p71k-tev.trace` are the headless runs' with vibugen's states, whole.
