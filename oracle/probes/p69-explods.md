# Probe 69: Explod, RemoveExplod, NumExplod, MakeDust and a fall's shake

Milestone 1d's step 2b: the part of the effects that a character's own logic can read. The reading and the expectations were written before any run; the
results are at the end. IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

What a character can read of an explod is that it exists (NumExplod), and what making one takes from the random generator. Where it stands, how it
moves and how it looks nothing reads: that is checked against IKEMEN GO's own functions, not here.

## What IKEMEN GO does, read

1. **Every Explod has an id of 0 or more** (bytecode.go 6199, 6242): 0 when none is given, 0 for one below 0. -1 is what the engine's own have: a
   hit's spark, a SuperPause's, MakeDust's (1693, 9331-9341).
2. **NumExplod** counts the explods the character itself made (`ownerId`) with that id; an id below 0, as with none given, counts all of them with an id of 0 or more (1849, 5687-5697).
   So the engine's own are never counted, and an Explod with no id is. `docs/ikemen-vs-mugen.md` says the opposite of the last; to be corrected
   when this has run.
3. **RemoveExplod** takes the same ones away at once (7175-7200), for the triggers of the very tick; an id below 0 is as none.
4. **An action that does not exist makes no explod** (7087-7098), but only after every parameter is read, so `random` has drawn. A prefix chooses the common
   actions, S or none the character's own: the one's that makes it, in another's state too (`animPN`, 1697; 7284-7295).
5. **The end of a tick** (`Explod.update`, 1941-2156, after the hits are checked), in this order: gone when `removetime` is 0 or more and it has lived that long, or
   below -1 when its action has ended once; gone when `removeongethit` is set and its owner is hit on that tick, unless the owner is then in a guard state;
   else a tick older, unless it is held. So one of `removetime` n is seen by the tick's own triggers, and lives past n ticks: with 0, past none.
6. **Held** (1911-1939): while a super pause runs, when `supermovetime` is 0 or more and it is at least that old, or below -2; while a pause runs, by `pausemovetime`
   the same; and with `ignorehitpause = 0` in its owner's hit pause. `supermove = 1` is a `supermovetime` of -1. The default is 0: held from the start. One that is held
   gets no older, but rule 5's two tests come first and still take it.
7. **`random`** (bytecode.go 6253-6263) draws once for each axis given, of a size of 0 too, after the value itself is read and after `pos`.
8. **512 of a player's explods at most** (`ExplodMax`; 7011-7017). One more makes none, and reads no parameter: nothing is drawn.
9. **MakeDust** (9314-9341, bytecode.go 10916-10967) makes common action 120 when `makeDustSpacing`, one more on every tick the character acts (12158), has
   reached `spacing` (3), and starts the count again. **A `pos2` never shows**: its turn comes after the count was put back to 0 for `pos`, and a spacing is at least 1.
10. **The dust of a slide** (`data/system.zss`, state +1; probe 24) uses the same count, with 3, after the character's own states: in move type H standing or crouching, or in state 52, at y 0, when it is one of its own units
    or more from where it was at the last state +1, and no pause runs. MUGEN makes that dust in its engine.
11. **FallEnvShake** (bytecode.go 11107-11134) starts the shake the last hit left for the fall and puts GetHitVar(fall.envshake.time) to 0; the
    other three stay. The amplitude is in the units of the one hit (11129), once a `p2stateno` has put it in the first's state.
12. A round's end lets explods be; the next round has none (`clearPlayerAssets`, 2347-2374).

## The fixture

`tests/synthetic-fixtures/vgexplod`: `vgexploda`, an IKEMEN GO character at localcoord 320, and `vgexplodb`, a MUGEN 1.0 one at 640, which share
`vgexplod.st`. States -4 and +1, which run on every tick, read NumExplod with no id, with 0, -1, 3 and 9, of the enemy with 1, and of an id
that is no number, before the tick's states and after them. Action 30 never ends, 31 ends after 6 ticks; 77 is the first's alone, 78 the second's.

## Expected

`p69-check.py` holds every explod of the run: its owner, id, action, first tick and last, and compares the X lines, NumExplod and the generator's draws on every tick, and in V, W and X the palette effects.

| Case | T | What it does | Expected |
|---|---|---|---|
| A | 204 | ids: none, 3, -5; RemoveExplod of 3, of 9, of -5, of none; one made, removed and made again on one tick | 0, 3, 0; 9 takes none; -5 takes all; the last made stays |
| B | 244 | `removetime` 0, 1, 5, -1, -2, -3 with the action of 6 ticks; none with either action | past 0, 1, 5 ticks, for ever, 6, 6; for ever, 6 |
| C | 284 | actions 9999, F9999, F3, S77; `random` with two axes, one, two and no action, a random size and place, a size of 0 | the first two make none; draws 2, 1, 2, 5, 2 |
| E | 324 | the second, with three, is hit on T + 6 | the one with `removeongethit` lives past T + 5, the others stay |
| G | 364 | the same, but it guards | all stay |
| D | 414 | thrown on T + 2 into a state of the first's, with a shake of 8: action 77, 78; `removeongethit` in the shake and after | 77 makes none; 78 and the one in the shake on T + 3, the one after three ticks on T + 6; neither is taken: the flag lasts for the tick of the hit. One dust on T + 3 |
| P | 474 | a super pause of 10 on T + 3; seven of 12 ticks made on T: nothing said, `supermovetime` 5, -1, -2, -3, `supermove`, `pausemovetime` -1 | held 10, 9, 0, 0, 10, 0, 10 |
| Q | 514 | a pause of 10; five: nothing said, `pausemovetime` 5, -1, -3, `supermovetime` -1 | held 10, 9, 0, 10, 10 |
| R | 554 | a super pause of 12 on T + 3 whose caller moves; made on T + 3 before the call and after it with `supermovetime` 4, and on T + 5 four: nothing said, 4, `removetime` 0, the action of 6 ticks | held 12, 9, 11, 7, past none, 11 |
| S | 594 | a pause of 12, the same but the last two | held 12, 9, 11, 7 |
| H | 634 | a hit of the first's on T + 5 stops it for 8: nothing said, `ignorehitpause` 0, 1 | held 0, 8, 0 |
| L | 674 | 16 a tick, the first of each 16 with `random`; all removed on T + 34, and one made | 512 past T + 31, no more; one draw a tick to T + 31, none on T + 32 and T + 33, one on T + 34 |
| M | 724 | MakeDust on each tick to T + 7; with `pos2` on T + 12; with no parameter on T + 20, 21, 24 and 26 | T, T + 3, T + 6; one on T + 12; T + 20, T + 24. Each lasts 27 ticks and no RemoveExplod takes it |
| N | 764 | the second slides from T + 3 in move type H, 4 of its units a tick, then 1.5 from T + 28, 0.75 from T + 34; MakeDust with 2 on T + 11 to 18, with 5 on T + 19 to 27 | the slide's on T + 3, 6, 9; MakeDust's on 11, 13, 15, 17; the slide's on 20, 23, 26, 29, 32, and none after |
| K | 814 | a hit that leaves a fall's shake of 15 ticks, 70, -6, 45; FallEnvShake on T + 9 | GetHitVar gives 15, 70, -6, 45, from T + 9 on 0, 70, -6, 45. One dust on T + 3 |
| V | 874 | a hit on T + 6 with a palette effect of 6 ticks (64, -32, 8; 200, 128, 256), a hit on T + 26 without one | P2's: 6 left and not yet on at the end of T + 6, on from T + 7 with 5, on with 0 on T + 12, off from T + 13; the second hit changes nothing of it |
| W | 924 | PalFX of 14 ticks on each, AllPalFX and BGPalFX of 14, on T; P1's SuperPause 10, 4 on T + 3 | each has 13 at the end of T and one less a tick, but P1's stays 6 on T + 8 to 13 and P2's 10 on T + 4 to 13, while they are held; the two over the screen go on: 0 on T + 13, off on T + 14 |
| X | 964 | PalFX on P1, AllPalFX and BGPalFX, 14 each, on T; P2's Pause 8 on T + 3; P1's MakeDust on T, then on each tick with a spacing of 9 | P1's stays 10 on T + 4 to 11; the two over the screen go on. The pause does not count for the dust, and holds the one there is: T to 35, T + 17, T + 26 |
| Y | 1004 | MakeDust on T, then on each tick with a spacing of 9; a hit of P1's on T + 5 stops it for 8 | the hit pause counts: T, T + 14, T + 23, T + 32 |

V to Y were added on 2026-12-24, after the review of the step broke four things that no check saw. What they rest on, read:

13. A hit puts its HitDef's palette effect on the one hit when its time is above 0 (11673-11676), and a HitDef starts from the defaults, with a time of 0. The next step puts it on
    (image.go 262-266), and a step does that first and then takes one from the time (346-349): so it is on for as many ticks as its time, on the last with 0 left.
14. A character's effect is stepped at the end of its actions, unless a pause holds it (12198-12202); its hit pause does not stop it.
15. AllPalFX, BGPalFX and the screen's shake are stepped on every tick, in a pause too (system.go 2869-2872). No trace has the shake: the arena's test looks at it.
16. The count for the dust rises after the states of a character that no pause holds (12018, 12158), before the tick's hits are checked: in its hit pause too, whose test (12088) ends before it.

Run `p69r` (both press a): two that never end, and a blow that ends the round. They live to round 1's last tick, and round 2 has none from its first.

## What no case shows

Where an explod stands and moves, its scale, facing, order and palette: drawing. The screen's shake in a pause (15), which no line of a trace has. `removeongethit` of one whose owner is hit in a pause. A hit on one in a guard state that does not guard it.

## Results (2026-12-24)

**Run** on the headless build and on stock with vibugen's common states, and on the headless build with IKEMEN GO's own. `VG_CHARS=tests/synthetic-fixtures/vgexplod`,
`VG_STCOMMON=common/vibugen-common.cns`. Run p69: 19,818 checks, 0 differences, with either common states. Run p69r: 1,613 checks, 0 differences, the same. Stock against headless: 0 of
2,592 and 4,842 lines.

**Run again with V to Y**, the same three ways: p69 25,593 checks, p69r 1,613, 0 differences; stock against headless 0 of 3,132 and 4,842 lines. No line of the two stored traces changed but the pin.

**What was read wrong**, and is corrected above:

- One that is hit goes on with its states, and their time, while it shakes. So D's explods are made on T + 3 and T + 6; the page had them wait for the shake's end.
- **A character put into the state of one with another localcoord has its place in new units, and rule 10 takes that for a slide**: one dust, in D, N and K, without a move. It is drawing alone.
- **The dust's count goes up in a hit pause** (run, case Y: dust on T + 14, not T + 17). The page had said it waits, and so did vibugen's runtime, wrongly, until this case; the review had
  read it the same way. The count stands after the end of the hit pause's test, not in it.
- K's amplitude: -6, not -12, for the state change comes before the shake is written.
- The states after a hit with no shake: 5001 and 151, not 5000 and 150.

And three slips of the fixture and of the checker, corrected before the runs above: state -2 changed the state before its RemoveExplod, which so never ran; run r was too short for a second
round; the X line counts players from 0. `air.velocity` had been written `air_velocity`, which IKEMEN GO passes over.

**Found by the run with IKEMEN GO's own common states** (p69r, 20 differences): the landing of a fall (5100, 5110) makes an Explod of common action 60 to 62 with no id, so NumExplod counts it for
its 10 ticks; for a character older than MUGEN 1.0 it is a GameMakeAnim, whose id is 0 as well (bytecode.go 7227); 5201 does the like. vibugen's common states had left it out until Explod.
Now they make it, and the checker expects it. The 54 stored traces with such a landing were run again: beside the explods, their number and, in p67t and p69r, the variables that keep NumExplod,
no line changed. All 57 runs with a fall give the same X lines with IKEMEN GO's own common states as with vibugen's, and no other line differs but the palette's in 5201 and 5210 (their flash, PalFX).

The traces `traces/p69-tev.trace` and `p69r-tev.trace` are the headless runs' with vibugen's states, whole.
