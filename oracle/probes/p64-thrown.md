# Probe 64: what probe 63 left out of a character in another's states

Milestone 1c's fifth step. Errors planted in the runtime that neither probe 63, the function cases nor the expression
check saw gave the list. The reading and the expectations were written before any run; the results are at the end.
IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

## What IKEMEN GO does, read

1. **The negative states** (11927-11953): in another's state a character runs its own -2 and skips its own -3 and -1. The
   test is made before each, so the tick that brings it home (SelfState) has skipped them too.
2. **Command** (bytecode.go 2194-2213): for a MUGEN reader, probe 63's rule 7. "recovery" is always the asked character's own
   command. An IKEMEN GO reader (by rule 6 of probe 63, the state owner's version in a numbered state) asks for the
   asked character's own too.
3. **`P2Dist y`** is cut to a whole number as `P2Dist x` is, for a version before 1.0.
4. **`LifeAdd`** (bytecode.go 10082-10106, 8698-8736): the value is divided by the defence, but a MUGEN character's positive one is not.
   **`DefenceMulSet`** (bytecode.go 11059-11097): the value is the multiplier; for a MUGEN character 1 over it, held back
   while it is not in move type H. Whose version: by the state the controller is in.
5. **`TargetDrop`** (8585-8640): with `excludeID`, the targets whose last hit has another id go; then, with `keepone` (1 when
   not given), one of the rest is picked by a draw, made for a single one too. Without `excludeID`, all go.
6. **A target that has left move type H** is let go at the start of the next tick, before anyone's states (10088-10110,
   called at 11915).
7. **`target(id)`**: only a target whose last hit has that id.
8. **`:=`** inside an expression stores when it is reached: what was read before it keeps the old value.
9. **A Statedef's own parameters** (`poweradd`) belong to the state owner's code: its names, its version.
10. **A KO in another's state**: a character in move type H stays where it is (12220-12243); any other goes to its own
    5030, on its second tick. The win type (8738-8790) is the hit's in move type H (Throw); outside it, one is written
    only when the state's owner is the character itself (Suicide) or on its side, so here it stays Normal. A win with
    full life is its perfect kind.
11. **The next round** puts everyone in its own states.

## The fixture

`vgowna` is an IKEMEN GO character at localcoord 320, `vgownb` one older than MUGEN 1.0 at 640. They share `vgown.st`, each
with its own copy, and probe 63's sizes, actions and places. Their names stand in a different order in their code, so a name
read from the wrong character's list is another name.

| | vgowna | vgownb |
|---|---|---|
| "lp" | the key a, fifth | the key b, tenth |
| "recovery" | the key x, sixth | the key c, ninth |

The key z throws (state 310), s hits (330), z and s together make the throw that kills (340). The thrown one presses a from
T + 5, b from T + 10, c from T + 15 and x from T + 20, 4 ticks each.

- **p64**: vgowna is player 1; it throws at 204 and hits at 404; vgownb throws at 304 and hits at 504.
- **p64s**: the players swapped. The same table is expected.
- **p64k**: vgowna kills with the throw at 204, and vgownb lies in the thrower's 5150 (1060). In the second round vgownb,
  30 ticks into the fight, throws vgowna into a state of move type I that takes all its life (1070).

## Expected

The states, as in probe 63 (`/t`: the other character's), T being the key's tick:

| Case | Attacker | Attacked |
|---|---|---|
| a, 204: vgowna throws | 310:0 1010:2 0:47 | 1020/t:2 0:33 |
| b, 304: vgownb throws | 310:0 1010:2 0:46 | 1020/t:2 0:33 |
| c, 404: vgowna hits | 330:0 0:44 | 5000:2 5001:9 0:22 |
| d, 504: vgownb hits | 330:0 0:43 | 5000:2 5001:9 0:22 |
| k, 204: vgowna kills | 340:0 1010:2 0:47 | 1060/t:2 5150/t:23, to the round's end |
| k, round 2 | 350:0 1010:2 | 1070/t:2 5030:8 ... |

**The thrown character**, its own state -2 first and the thrower's state second:

| | vgownb thrown (a) | vgowna thrown (b) |
|---|---|---|
| "lp" is true while | a, b | a, b |
| "recovery" is true while | c, c | x, x |
| `P2Dist y`, raised by 10.25 | 10, 10.25 | 10.25, 10 |
| `poweradd` by P2's name | 30 | 70 |
| life: the hit's 10 (T + 3) | 990 | 990 |
| `LifeAdd -100` at a defence set to 2 (T + 15) | 940 | 790 |
| `LifeAdd 30` (T + 17) | 955 | 820 |
| `LifeAdd 24` from -2 (T + 21) | 979 | 868 |
| `LifeAdd -40` at a defence set to 4 from -2 (T + 27) | 819 | 858 |
| ticks its -3 and its -1 miss | 31 | 31 |

**The thrower**, of its target: `target(77), StateNo` 1020 and `target(55), StateNo` 0; "lp" on b for both; "recovery" on c
for vgowna, on x for vgownb; `P2Dist y` by the target's own version, 10 and 10.25.
`NumTarget` is 1 until the third TargetDrop, seen by its -2 a tick later: 0 from T + 32 (a) and T + 31 (b).
The random generator moves once between T + 8 and T + 45: at the second TargetDrop, T + 29 (a) and T + 28 (b).

**After the ordinary hits**, `NumTarget` in the attacker's -2 is 1 to T + 22 and 0 from T + 23, whoever goes first.

**`(playerID(ID), var(9)) * 100 + (var(9) := GameTime % 7)`**: 405 on tick 215, 600 on tick 315.

**k**: life 0 on T + 3, the win type Throw (5) on that tick, its perfect kind (16) by the round's end. The second round's first tick
has both characters in their own states with 1000 life. There: life 0 and 5030, its own, on T + 8, no win type written
(0), 11 by the round's end; wins 1 and 1, and a third round.

The whole table is `p64-check.py`.

## Not in this probe

`TargetDrop` with more than one target (the function cases have it), `HitOverride`, `TargetBind`, `TargetState`, a helper.

## Added after the first results, before the run that shows it

The first form left two planted errors unseen. A target is let go at the end of the tick as well, by the target itself
(`exitTarget`, 12404-12406), which hid the release of rule 6 in case c. And the generated code stores a product at once, so
rule 8's line read the right value either way.

- **e, 604: vgowna throws with `pausetime = 0, 0` into a state of move type I** (360, 1090). The end of the tick is before the
  hit, so only rule 6's release acts first: on T + 3 `NumTarget` is 0 already, and the target's
  `GetHitVar(chainid)`, 55 from case c on T + 2, is -1 (10101-10103). States: 360:0 0:40, and 1090/t:2 0:18. The hit
  takes no life. vgownb has missed 47 of its -3 and -1 by tick 649.
- `GetHitVar(chainid)` is 77 in a and b at T + 11, 55 in c at T + 23.
- **`(playerID(ID), var(12)) < (var(12) := GameTime % 7)`**: 1 on tick 215, 0 on tick 315.

p64 and p64s have 650 frames for it. Nothing else of the tables changes.

## Results (2026-12-23)

**Run**: the three runs on stock and on the headless build with vibugen's common states, and on the headless build with
IKEMEN GO's own.

- **Stock against headless**: 0 of 7,104 T, E and P lines differ.
- **vibugen's common states against IKEMEN GO's**: 20 lines of p64k differ, in the last field alone, the number of explods:
  the dust of the fall in IKEMEN GO's 5100, which vibugen's does not make. Nothing else.
- **As written**: 194 of the 196 values in p64 and in p64s, and all 20 of p64k.

**What the page had wrong**: case c. vgownb is back in state 0 on T + 21, not T + 22, and let go a tick sooner with it. A MUGEN
character's hit lasts a tick more than its `ground.hittime`, an IKEMEN GO character's does not (11180-11182); the table
had taken probe 63's 22, where both are MUGEN characters. `p64-check.py` holds the correction.

**The fixture changed after the first runs**, both times for p64k alone:

- The actions 5100 and 5170 held for ever, so the second round's fall never reached 5150. They end now, and the run has 1400
  frames in place of 1100. The first runs had shown all of p64k but the second round's end.
- It had no state 180. IKEMEN GO goes there all the same; the runtime stops by name. With the state added, no line of the
  three traces changed.

The traces `traces/p64-tev.trace`, `p64s-tev.trace` and `p64k-tev.trace` are the headless runs' with vibugen's states, whole.

**The second form** (case e, the compared `:=`): the same arms.

- Stock against headless: 0 of 7,584 T, E and P lines differ. vibugen's common states against IKEMEN GO's: p64k's 20, as before.
- **As written**: 209 of 214 values in p64 and in p64s, and p64k's 20.
- **What was wrong is rule 6 for case e.** On T + 3 the target is still in the list, `NumTarget` 1, and its
  `GetHitVar(chainid)` is 77. A change of state made in hit detection is pending until the character's own turn
  (`stchtmp`, 6674), and a target with one is kept (10096). It then leaves by itself at the end of that tick. So **the release at the start of a
  tick finds nothing to do** in what the runtime has: it needs a target hit by a ReversalDef (13618), or a disabled
  one. The function cases compare it; nothing shows where it is called from.
- `GetHitVar(chainid)` is 0 outside a get-hit state (12116), not the last hit's.

**The runtime**: `TestCustomStateProbe`, the three runs in the three forms: 18,200, 18,200 and 34,384 E fields, 28,597, 28,597
and 41,630 W values, 0 differ.

## `target(0)` (added after the runs above; written before its own run)

`Char.targetTrigger` (char.go 5031-5054) takes any target for an id below 0 only; 0 is an id like another. The thrower's state
1010 reads `target(0), StateNo` into var(35) while it has its target, whose hit's id is 77. **Expected**: set, and 0, where
`target(77), StateNo` is 1020, in the cases a and b. Nothing else changes but the hash of the variables.

**Run (2026-12-23), the three arms again: as written.** 216 checks in p64 and in p64s, 20 in p64k, 0 differ. Stock against
headless: 0 of 7,584 T, E and P lines differ. vibugen's common states against IKEMEN GO's: p64k's 20, as before. Against
the traces of before only var(35) is new, on the `W` lines. The stored traces are these runs'.

**The runtime** had it right: 0 differ in the three forms. The planted error (`id <= 0` for `id < 0`) is caught.
