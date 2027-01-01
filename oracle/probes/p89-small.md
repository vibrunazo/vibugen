# Probe 89: GameMakeAnim, the sounds' other controllers, and four small ones

The second part of step A (docs/benchmark-count.md): `GameMakeAnim`, `ForceFeedback`, `StopSnd`, `SndPan`, `PlaySnd`'s `lowpriority`, `loop`, `pan`, `abspan` and `volumescale`, `AttackDist`, `MoveHitReset`, `BindToTarget`, `TargetVelSet`, and a Statedef's `velset` with a third value of 0.

## Read, not run (IKEMEN GO v1.0.0)

- **`GameMakeAnim`** makes an explod of id 0, which `NumExplod` counts and `RemoveExplod` takes, in front of the characters or, with `under`, behind them on their layer, with the lowest priority there is and its own palette (bytecode.go 7214-7275). A number with no letter is one of the common actions, not the character's (compiler_functions.go 1184). `random` draws once for each axis given, for 0 too. Its place is always from the character, `draw.offset` taken off, unlike a MUGEN 1.1 character's `Explod`.
- **`PlaySnd`** (5103-5190): `lowpriority` leaves a channel that sounds alone; `loop` repeats without end; `volumescale` is the volume itself, given after `volume` whatever order they are written in. A MUGEN character's loop without `volumescale` has the full volume. **`StopSnd`** ends the character's own sounds on a channel, of everyone for -1 (11302-11325); **`SndPan`** moves them (11336-11366).
- **`AttackDist`** writes the HitDef's own guard distance, 0 for less; one value leaves the back one (10977-11006). A HitDef keeps what was there.
- **`MoveHitReset`** forgets the contact, so `MoveHit` and its like are 0, and not the count (11585-11597, char.go 4636).
- **`BindToTarget`** puts the character at the first target, x along the target's facing, from its feet, its head or its middle, and holds the target there for the time, 1 if none is given; without y the height stays (9774-9811, char.go 8395-8427).
- **`TargetVelSet`** sets the targets' velocity in their units, not along any facing (9908-9950, char.go 8531-8549).
- **`ForceFeedback`** shakes a gamepad and nothing else (11761-11830).

## The fixture and the headless build

`vgsmalla` (MUGEN 1.1, 320 units) and `vgsmallb` (an IKEMEN GO character, 640 units) in `tests/synthetic-fixtures/vgsmall`. `p89`: a is player 1, who acts; `p89x`: b is.

What a `PlaySnd` asks beyond its number, its channel and its speed was in no trace, and `StopSnd` and `SndPan` were not there at all. The headless build's observer is to write them: five more fields at the end of `Z snd`, and `Z stop` and `Z pan`. It is checked against stock on the lines both write.

## Expected

`p89-check.py` holds every value, written before any run:

| Case | From | What |
|---|---|---|
| A | 150 | the number of explods of id 0 and of all on each tick: an action of each kind that exists makes one, F211 and S9999 none; 2 draws and 1 |
| B | 200 | the sounds' lines, word for word |
| C | 240 | on which ticks player 2, 80 away, is in guard distance |
| D | 300 | the contact forgotten at 14, the two counts kept, both again after a second hit |
| E | 360 | where player 1 is put, the target in his own state, so in one's units; the target goes along with a step while it is held and not after |
| F | 450 | the target's velocity, and player 1's place, with the target in a state of its own, on other units |
| G | 520 | a third value of 0 changes nothing |

Least sure of: the tick a contact is first read on, which the check leaves out.

## Run (2027-01-01)

Both ways about as the page says, on the first run: 207 checks each, 0 differ. Stock equal on 1,620 lines each, with the new observer in the headless build.
