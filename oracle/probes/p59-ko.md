# Probe 59: the KO, in the runtime (step 1c.3)

Step 1c.3 of Milestone 1c (plan section 11): life reaching 0, the KO's fall, lying defeated (5150), the round's end by
KO, and the round after it. It stands on 1c.1 (probe 55, the clean hit), 1c.2 (probe 58, the falls) and 1b's round end
by time over (probe 51). **Everything here is read, not run**, until a results section says otherwise. IKEMEN GO's lines
are at v1.0.0.

**What is tick for tick and what is not (plan D12).** The KO up to the loser's state is the character's logic: life,
the KO flag, the fall, 5150, who P2 is afterwards, and every value a trigger reads (Alive, RoundState, Win, Lose, WinKO,
LoseKO, WinPerfect, DrawGame, MatchOver, RoundNo, RoundsExisted), each on its tick. The fade-out, the next round's
start and the match's end are the shell: built to work, compared as an order of events.

## What IKEMEN GO does, read

In the order of a KO by a hit that lands on tick T.

1. **T, hit detection** (`hitResultCheck`). The damage is computed with the kill flag (`hd.kill`, or `hd.guard_kill` for
   a guard that would not survive). A hit earlier in the same tick that already kills sets the flag to 1 (char.go
   10897-10899). Without kill, `computeDamage` leaves 1 life (8687-8692). Then "Hit behavior on KO" (11382-11425), when
   the damage reaches the life and kill holds, or the getter is already dead:
   - the fall flag is set and the animation type is taken again, now the fall's (11385-11388);
   - the KO velocity (11390-11421), for an entity with `kovelocity` (a player: 3517). In the air: x gains 2.5 away from
     0, and a y at or below 0 gains -2 and is held at -3 or higher up. On the ground: x is first multiplied by 0.66 when
     y is 0, then the same, with -6 for the y limit. Lying: none.
2. **T, `Char.tick`**: the change to a get-hit state, a crouching getter to 5000 and not 5010 (12616-12619). Ported.
3. **T + 1, `actionRun`**: the damage leaves the life (12056-12061, `lifeAdd` with kill). `lifeSet` at 0 (8738-8790)
   writes the other side's win type, once, while the entity is alive: Suicide, Teammate, Cheese (a guard KO), Hyper,
   Special, Throw or Normal.
4. **T + 1, `actionFinish`** (12220-12243), outside a hit pause: the KO sound (group 11), the echo's timer, the KO flag,
   control off. An entity not in move type H is sent to 5030 with the fall flag and state time 1, so 5030's HitVelSet
   (time 0) does not run.
5. **T + 2, `stepRoundState`**: `roundEndDecision` (system.go 3495-3626) finds a side with nobody alive: finish 1
   (KO) or 2 (double KO), the winning side, a perfect or clutch win type. Intro goes to -1: RoundState 3.
   - The finish is decided again only while intro is at or above -1, so on T + 2 and T + 3. **A second KO counts as a
     double KO only when its flag is set by the end of T + 2.** The comment on `outroState` ("a possible double KO")
     suggests all of over.hittime; the code does not.
6. **The loser**: 5110's `!alive` branch to 5150. `actionFinish` sets the over flag on 5150's first tick (12249-12251;
   it does not ask for a KO), and `Char.update` takes the entity off every target list (12404-12406).
7. **RoundState 4** waits at intro -45 until each player has its over flag or stands idle with control (system.go
   3383-3409): so the loser's fall sets the tick. 44 ticks later the winner goes to 180; a dead player gets no pose.
8. **The next round** (`runNextRound`, 4349-4418; `resetRound`, 2452-2560), once intro is below -345: the round's number
   and the rounds existed count up, life is full, then the reset. `prepareNextRound` (char.go 3619-3661) clears every
   system variable, the system flags (KO, over, control), the multipliers and the targets; variables below
   `IntPersistIndex` and `FloatPersistIndex` go to 0; power, the generator's state and GameTime stay.

The KO's slow motion changes how many frames make a tick, not what a tick does (tick-spec section 10; probe 3).

## Values written, and their readers

The rule (docs/port-map.md): each value a ported function writes, with its IKEMEN GO readers.

| Value | Read by (IKEMEN GO) | Here |
|---|---|---|
| SCF_ko | `alive()`: Alive; `lifeSet` (8739, 8748); the KO branch of a hit (11383); 5120 (12021); the screen bound and push flags (11791-11794); `roundEndDecision` (3529); control at the round's start (3300); the poses (3469) | the readers are ported and see it set for the first time |
| SCF_ko | the KO echo (12446) | to port |
| SCF_ko | `redLifeSet` (8872); stats, victory screen, fight screen | not ported: red life is off under the pin; no trigger reads the rest |
| SCF_over_ko | P2's list (14287); round state 4's wait (3396) | to port, both. Setting it clears the enemy lists (4816) |
| SCF_over_ko | the fight screen's combo (fightscreen.go 548, 5473), stats | not ported |
| life 0 | Life, P2Life; `computeDamage` and `lifeAdd` at life 0; checkPerfect, checkClutch | ported, the arm at life 0 unchecked until now |
| ghv.fallflag, animtype (the KO's) | probe 58's readers | ported |
| ghv.xvel, yvel (the KO's) | HitVelSet, GetHitVar(xvel, yvel), `Char.tick`'s down hit | ported |
| ghv.xveladd, yveladd | GetHitVar(xveladd, yveladd), in scope | the values to port; the triggers are ported and have read 0 until now |
| ghv.kill | the KO branch; GetHitVar(kill), IKEMEN GO's own | ported; the trigger is refused by the scope check |
| ghv.guardko | `lifeSet`'s win type (Cheese) | to port |
| win type | WinPerfect (6373); WinClutch (refused); the win icons | WinPerfect ported; the icons not |
| win trigger (3614-3632) | WinSpecial, WinHyper only (6381), both refused | not ported |
| finish type, winning side, effective loss | Win, Lose, WinKO, LoseKO, DrawGame, RoundState; wins and draws; the next round | ported |
| koEchoTimer | the echo (12445-12460) | to port, as sound events |
| roundNo, roundsExisted | RoundNo, RoundsExisted; the palette reset (2527) | the triggers are ported; the count is new |
| lastHitter, receivedDmg, consecutive wins | the score, IKEMEN GO's own | not kept |
| slowtime | the frame's speed (2925-2940); GameVar(slowtime), refused | shell |

**P2 after the KO is character logic.** From the tick after 5150's first, the winner has no P2: P2Life, P2StateNo and P2Dist
are undefined, and a value stored from them is 0. EnemyNear still finds the loser (14291). The automatic turn falls back on
the last P2 found (6540-6542).

## What step 3 ports, and the stops it takes out

| Stop, in `runtimes/godot/vibugen_runtime/core` | Goes with |
|---|---|
| hit_result.gd, "a KO, life would reach 0" | the KO branch of a hit |
| entity.gd, "lifeSet: life 0" | the win type at life 0 |
| world.gd, "actionFinish: the KO check" | the KO check, the over flag, the forced 5030, the sound and its echo |
| world.gd, "the round's end by KO" | `roundEndDecision`'s KO half, the double KO |
| world.gd, `candidates` and the wait for round state 4 | the over flag read in both |
| world.gd, "resetRound for a round after the first", "the round's fade-out", "the win poses skipped" | shell: the fade-out, the next round, the match's end |

- **Backend**: `fall.kill` (its refusal goes) and AssertSpecial's `nokosnd`. The `velocity.*.gethit.ko.*` constants must
  reach the character's data: the compiler reads them (`compiler/cns/char.go`), and its constants list does not have
  them.
- **vibugen's common states**: 5150, new, written to behave as IKEMEN GO's: type L, move type H, physics N, no control,
  sprite priority -3; on its first tick the lying-defeated animation 5140 (its variant kept) if the character has it,
  else 5110 unless already lying; once, when the match is over, that animation plus 10; x velocity times 0.85, and 0
  under the friction threshold, once; not hittable, a tick at a time.

**Decided by the orchestrator, as proposed here** (counts: files of the local community characters, Bola and the MUGEN
release's characters that assert the flag, every file type searched):
- `noko`, 0 files: stays refused by name. IKEMEN GO's readers of it: the KO check, the guard KO, 5000 against 5010.
- `nokoslow`, 2 files: ported as a flag on the world, which only the slow motion's speed reads. Refusing it would refuse
  a character for something that changes the frame rate alone.
- `nokosnd`, 24 files: ported.

## The fixture

`vgko` (new, MUGEN 1.0, written for vibugen) is vgfall's body, commands and constants, with these differences:
- `KO.echo = 1` (no sound 11,0 is needed: the headless trace writes a sound's event before looking it up);
  `IntPersistIndex = 40`, the run's number at var(50); `FloatPersistIndex = 30`. On game time 100 var(7), var(51),
  fvar(5) and fvar(35) are written once, two below the indexes and two not.
- **Action 5170 ends (8 ticks).** vgfall's never does, and 5110 goes to 5150 only when its animation ends (or after a
  down hit): a dead vgfall would lie in 5110 until over.forcewintime (900).
- Actions 5140, 5150, 170, 175 and 180, and a state 180. Clsn as vgfall's.
- A state -2 that writes on every tick, for each player: Alive, Win, Lose, WinKO, LoseKO, WinPerfect, DrawGame,
  MatchOver, RoundState, RoundNo, RoundsExisted, P2Life, P2StateNo, P2Dist x, `enemynear,stateno` and
  GetHitVar(xveladd, yveladd), inside the E line's variable hash, so that stock's run checks them.
- LifeSet on game time 150 gives P2 the life each run names. P1 attacks on 200 unless the run says otherwise.

## The runs

The run is a number, 0 to 12 in the table's order (n is run a's), by the buttons a (1), b (2), c (4) and s (8) both press
in the intro (`p59<run>.input`). Each: stock against the headless build with vibugen's common states on the T, E, P and
V lines; then the runtime's three forms against the headless trace. No input is given after the KO, since a record that
falls in a frame with no tick is lost (probe 3): state -2 drives everything by game time.

| Run | What | What it is for |
|---|---|---|
| a | P2 at 50, a hit of exactly 50, `ground.velocity = -4, 0`, no fall | the plain KO; a second round |
| b | the same, `kill = 0` | life stops at 1 |
| c | P2 in the air at y -60, `air.velocity = -2, -.5` | the air KO velocity, its y limit |
| d | probe 58's run d, P2 set to 33 on 279 | a KO lying down |
| e | P2 crouching | 5000, not 5010 |
| f | P2 sets its own life to 0 on 200; P1 is put behind it on 270 | a KO outside move type H; the turn to a P2 that is gone |
| g | both attack on 200, both at 50 | a double KO |
| h1, h2 | run a with no hit pause for P1, whose life goes to 0 on 202 (h1) or 203 (h2) | the double KO's last tick |
| k1, k2 | run a, then a second hit on 225 with `air.velocity = -3, -6`; `kill = 0` in k2, which asserts `nokosnd` | a hit on the dead |
| l1, l2 | probe 58's run a, P2 at 100, `fall.damage = 75`; `fall.kill = 0` in l2 | a KO by the fall's damage |
| n | run a with `-rounds 1` | the match's end; 5150's animation when it is over |

## Expected, written before any run

The ticks come from a small model of the fall's motion, which gives probe 58's run a its known landing (250). From
there, probe 58's counts: 5101 six ticks after 5100, 5110 twenty-one after that, 5150 eight after that.

| Run | Life 0 | RoundState 3 | 5100 | 5110 | 5150 | RoundState 4 | 180 | Fade-out |
|---|---|---|---|---|---|---|---|---|
| a, e, n | 201 | 202 | 250 | 277 | 285 | 286 | 330 | 557 |
| c | 201 | 202 | 244 | 271 | 279 | 280 | 324 | 551 |
| d | 284 | 285 | - | 305 | 305 | 330 | 374 | 601 |
| f | 200 | 201 | 213 | 240 | 248 | 249 | 293 | 520 |
| g | 201 | 202 | 250 | 277 | 285 | 286 | none | 557 |
| h1, h2 | 201 | 202 | 250 | 277 | 285 | 286 | none | 557 |
| k1 | 201 | 202 | 291 | 318 | 326 | 327 | 371 | 598 |
| k2 | 201 | 202 | 282 | 309 | 317 | 318 | 362 | 589 |
| l1 | 253 | 254 | 250 | 277 | 285 | 299 | 343 | 570 |

- **a.** P2 in 5000 on 200, 5030 on 211 with velocity -5.14, -6 (-4 times 0.66, then -2.5; y 0 - 2, held at -6);
  GetHitVar(xveladd) about -1.14 and yveladd -6. Alive 0
  and control off from 201. Finish 1, winning side 0, win type 11 (Normal, perfect). Wins 1 0 on 211. Sound 11,0 on 201,
  its echoes on 260 (volume 50) and 320 (volume 25). P1's P2Life, P2StateNo and P2Dist x are defined through 285
  and 0 from 286; its `enemynear,stateno` is 5150 from 286. P2 is in animation 5140.
- **a, the second round** (events in order): RoundNo 2 and RoundsExisted 1, both lives 1000, both alive, both at their
  starts in 5900 then 0; variables below 40 at 0 before state -2 writes them (var(7) 0), var(50) and var(51) kept,
  fvar(5) 0 and fvar(35) kept; P1's power kept; P1 has a P2
  again. GameTime does not restart; the tick does.
- **b.** Life 1 on 201, Alive 1, 5000 then 5001 then 0. RoundState stays 2.
- **c.** 5020 on 200, 5030 on 211 with velocity -4.5, -3 (y -2.5, held at -3).
- **d.** Damage 33 (50 over the fall's 1.5, held to the life left). No KO velocity. 5080 on 283, 5081 on 294, and 5110
  goes on to 5150 within tick 305 (`sysvar(0)` is 1 after 5081). RoundState 4 does not wait here: P2 is over by 330.
- **e.** 5000 on 200. The rest as a.
- **f.** Forced to 5030 at the end of 200, no HitVelSet: P2 rises by nothing and falls from y 0 by 0.35 a tick. 5030
  goes on to 5050 within tick 201 (its hit time is -1). Win type 17 (Suicide, perfect). P1, put past P2 on 270, turns on
  271: P2 is gone from its list since 249, so the turn reads the last one found.
- **g.** Finish 2, winning side -1, DrawGame 1 for both from 202, win types 19 and 19: each side at life 0 counts as a
  clutch. No wins; draws 1 on 330.
- **h1.** P1's flag is set at the end of 202: the finish is 1 on 202 and 2 from 203, and P1's Win is 1 on 202 alone.
  **h2.** Set at the end of 203: the finish stays 1, P1 keeps its Win though dead, and gets no pose.
- **k1.** Damage 0 at life 0 still takes the KO branch: 5020 on 225, 5030 on 236 with -5.5, -8.
- **k2.** The damage is -1, so life goes to 1 on 226 with Alive still 0, no KO velocity, and the round's result stands.
  No sound 11 at all.
- **l1.** Life 50 on 201; the fall's damage 75 over 1.5 is 50, on 5100's time 3. The KO falls in move type H, so no
  forced 5030: 5101 on 256 as always. **l2.** Life 1 on 253; 5120 on 337, 0 on 347.
- **n.** Wins 1 0 on 211, MatchOver 1 for both from then; P2's animation goes 5140 then 5150 within tick 285. The match
  ends instead of a second round.

**The least sure**: run f's ticks (whether 5030's time 1 behaves as read), P1's pose in g and h, and k2's life.

## The cases

Against IKEMEN GO's own functions, copied verbatim into the harness as steps 1 and 2 did:
- the hit cases' KO stop goes: lives near the damage, life 0, both kill flags, each state type, x and y velocities of
  each sign and 0;
- `lifeSet` at life 0: every arm of the win type, alive and dead, in and out of the no-damage time;
- `actionFinish`'s KO check: life, move type, a hit pause, a pending change of state, `nokosnd`;
- `roundEndDecision`: lives and KO flags of both sides, intro from 1 to -12, the timer at 0 together with a KO.

Plants, each to be caught: the 0.66 left out; the y limit's sign; the getter's velocity sign read as the attacker's; the
over flag not clearing the enemy lists; the double KO window one tick longer; the win type written for a dead entity.

## What no run here covers

- A guard KO in a trace: a guarding P2 needs 1c.4. The cases cover its win type.
- A KO during P1's own hit pause (the check waits for its end): the cases only.
- The echo cut short by a `nokosnd` asserted after the KO.
- Teammate wins, helpers at life 0, Turns: not in the build.

## Decided before the runs

1. **The slow motion for whoever draws**: the world keeps `slowtime` and gives the speed as a value the game's loop may
   use; `tick()` stays one tick.
2. **A second round's trace** restarts its tick at 0, so a comparison keyed by tick must be keyed by round and tick.
3. The winner losing its P2 after the loser's 5150 is character logic, tick for tick.
4. The falls' other gaps were probe 58i's (p58i-falls.md), which is run.

## Three more runs, expected before they are run

Written after the runs above were read against IKEMEN GO and the runtime was ported, for what they leave unread:
`nokoslow`, the echo cut short, a KO held back by the player's own hit pause, and the win poses skipped with a round
after them. The run's number is 13 (o), 14 (p) and 15 (q). All three are run a with one thing changed, and what is not
named here is run a's. The echo is counted in frames, and the headless trace writes a sound made after the action phase
on the next tick's line: run a's echoes are on 218 and 241.

| Run | What | Expected |
|---|---|---|
| o | `nokoslow` on every tick; P1's z on 345, in the win poses | One frame a tick throughout. The echoes 59 and 119 ticks after the KO, so on the lines of 261 and 321. P1 in 180 on 330. The press puts intro at -317 on 345; the round is over once it is below -345, so tick 374 is the round's last, and the second round starts after it: RoundNo 2, RoundsExisted 1, wins 1 0 |
| p | `nokosnd` on game times 230 to 232 only | Sound 11,0 on 201 and its first echo on 218; no second echo |
| q | P1's life to 0 on game time 202, inside its own hit pause (ticks 200 to 208) | P1's life 0 from 202, Alive 1 until its pause ends, KO'd on 209 (5030, control off). From runs f, h1 and h2, a tick count apart: 5050 on 210, 5100 on 222, 5101 on 228, 5110 on 249, 5150 on 257. The finish stays 1 and P1's Win stays 1, dead or not; no pose. P2's P2Life, P2StateNo and P2Dist are 0 from 258. P1's sound 11,0 on 209, its echoes on 225 and 261, from run a's frames |

The least sure: whether `nokoslow` leaves anything else as run a has it (the camera takes one step a tick instead of
several, and nothing vgko stores reads it).

**A fourth, run r (number 16, button x), expected before it is run**: what a round leaves behind. Run a, with P2's
DefenceMulSet of 2 once on game time 100 and sysvar(1) = 9 and sysfvar(1) = 1.5 on both, read back each tick into var(24)
and fvar(6); in the second round P1 hits on game times 890 and 902 with run a's hit. The first round is run a's: a MUGEN
character's DefenceMulSet waits for move type H, so the first hit still does 50. After it the second round starts on
game time 588 (its tick is the game time less 588). There var(24) and fvar(6) are 0 again, and both hits do 50: life
950 on 303 and 900 on 315. Were the defence kept, the second hit, on a P2 in move type H, would do 100.

**A fifth, run s (number 17, buttons x and a), expected before it is run**: a second KO, which ends the match, and three more
things a round leaves behind. The first round is run a's, and more happens in it that must not show there: a VarRangeSet
of var(30) to var(32) to 5 on game time 110 by both, and P2's NotHitBy of every attack for 1000 ticks on 300, while it
lies (its `value2`: 5150's own NotHitBy takes the first slot every tick). Each tick var(25) keeps NumTarget. In the second round P2 is set to 50 on game time 880 and P1 hits with run a's
hit on 890, tick 302, so everything run a does from 200 on comes 102 ticks later:

| Life 0 | RoundState 3 | wins 2 0 | 5100 | 5110 | 5150 | RoundState 4 | 180 | Fade-out | The trace's last tick |
|---|---|---|---|---|---|---|---|---|---|
| 303 | 304 | 313 | 352 | 379 | 387 | 388 | 432 | 659 | 689 |

- In the first round var(25) is 1 for P1 from 201 to 285 and 0 from 286: the lying defeated leave every target list, so
  no target is left for the reset to drop. In the second it is 1 from 303 to 387.
- var(7) and var(30) to var(32) are 0 from the second round's first tick: the reset clears from 0, wherever the
  character's own VarRangeSet last began.
- The hit lands though P2's NotHitBy had 410 ticks to go: the reset clears it.
- The slow motion runs again, with run a's frames a tick, and P1 goes to its win pose again: both are once a round.
- MatchOver is 1 for both from 313, so P2's animation goes 5140 then 5150 within tick 387, as in run n. Run n's trace
  ends on 587, so this one on 689, the runtime one tick before it.

**A sixth, run t (run a's number 0, no change to the fixture), expected before it is run**: the winner's keys after a KO.
*Its first form was run and showed nothing.* It held forward on ticks 262 to 267 and up from 270, expecting a walk and
then the jump refused until round state 4; P1 stood still throughout. The countdown reaches -45 on tick 246 and is held
there while P2 falls, and inputWait (char.go 9297-9312) begins at -45, not at round state 4. The keys therefore work
only from P1's control coming back, 238, to 245. So, again before its run, forward on 239 and 240 and up from 242 to 340
(records 318 to 320 and 322 to 426: in the slow motion a tick reads the record of its first frame):

- 239 and 240: P1 walks (state 20): the keys work after a KO. 241: state 0 again.
- 242 to 245: up is read and P1 does not jump: the hard-coded jump is refused while the countdown is between 0 and -45
  (char.go 11747).
- 246 to 330: no jump either, for the other reason: the refusal is over, but the commands wait and their buffers are
  reset.
- 330: P1 in 180. Up is read again from 331, and does nothing: no control.

**A seventh, run u (number 18, buttons b and x), expected before it is run**: for two lines the KO's sweep showed no check
reads: the snap's y offset (char.go 12344-12347; the runs so far snapped in x alone) and the end of a tick keeping the
position it left (`oldPos = pos`, 12464), which only shows in the slow motion's frames while a player that was moving
stands in a hit's pause. Run a's hit in a state of its own, 310: `velset = 3, 0`, `snap = 100, -12`. Read, not run:

- 200: P1 at -67 (its velocity 3, before the friction of .85 leaves 2.55); the hit lands from there. P2 still at 70, 0,
  in 5000.
- 201: P2 at 33, -12: the snap is 100 before P1's -67, and 12 above P1's 0. Life 0, as in run a. It stays there to 210.
- 201 to the end of P1's pause, 8 ticks: P1 at -67, in every frame of the slow motion too, so the camera's leftmost
  player is -67. After it 2.55, 2.1675, 1.842, 1.566, 1.331 and 1.131 more, then nothing: under 1 the velocity is 0.
  P1 ends at about -56.41.
- 211: P2 in 5030 at 38.14, -18, with run a's velocity, -5.14 and -6. The height is run a's less 12 on each tick until it
  lands: 25.35 on 249 there is 13.35 here, then 21 and 29 on 250 and 251, so 5100 on 252, two ticks after run a's.
- The rest is run a's two ticks later: 5110 on 279, 5150 on 287, RoundState 4 on 288, 180 on 332. RoundState 3 (202), the
  finish and the sounds stay on run a's ticks.
- **The least sure**: whether P1 moves on the last tick of its pause or on the one after, and P2's x once the camera
  moves (the trace's x is relative to it).

**An eighth, run v (number 19, buttons a, b and x), expected before it is run**: for the bounds of what the next round clears.
A planted error that clears one variable more (`IntPersistIndex` and `FloatPersistIndex` counted as cleared themselves) was
failed by no check: the runs so far write var(7), var(51), fvar(5) and fvar(35), none of them beside an index. Run v is run a
with four more, on game time 100: var(39) = 81, var(40) = 82, fvar(29) = 3.5 and fvar(30) = 4.5, under
`IntPersistIndex = 40` and `FloatPersistIndex = 30`. Read, not run:

- The first round is run a's, tick for tick, and ends with tick 586; only the four variables differ, from 100 on.
- From the second round's first tick, for both players: var(39) and fvar(29) are 0, var(40) is 82 and fvar(30) 4.5. The
  reset clears from 0 to the index less one (`resetRound`: system.go 2517-2518).
- var(50), 19, and var(51), 78, are kept, var(7) is 0, fvar(5) 0 and fvar(35) 2.5, as in run a.

**A ninth, run w (number 20, buttons c and x), expected before it is run**: the five things the review's plants showed no run
reads (docs/port-map.md). The ticks and positions below were computed by the runtime, before IKEMEN GO ran it, so they
are what the port reads out of the source, not a second reading of it. Nobody attacks on 200. P2 throws run d's falling
hit at P1 on 160 and dies by itself on 200, as in run f, so the round is over from 201 and P1 falls in the slow motion,
alive.

| What | When | Expected | With the error |
|---|---|---|---|
| The fall counted once a tick | P1 in 5100 on 210, a tick of 4 frames | one fall: the down recovery time stays 60 (`liedown.time`). 5101 on 216, 5110 on 237, 5120 on 297, 0 on 307, RoundState 4 on 308 | counted on each frame it is four falls, the time halved three times: up by 244 |
| Held to the screen on every frame | P1, flung left at 12 a tick from 202, is at the screen's edge from 205. From 206 P2 flies right at 8 a tick with ScreenBound off and the camera after it, so the camera moves away from P1 and takes it along | P1 at -214.75 on 206, -211.75 on 207, -204 on 208, then 8 a tick to -172 on 212, and -164.25 from 214; the camera at -71.5 on 206, -66.75, -59, then 8 a tick to -27 on 212, and -19.25 from 214 | the camera is elsewhere from 207: it follows P1 where it was |
| `nokoslow` for three ticks | asserted on game times 225 to 227 | 3 frames a tick to 226, 1 a tick on 227 to 229, 2 on 230: the slow motion comes back, further on | 1 a tick to the end |
| 5150's NotHitBy | P2 in 5150 from 248. P1, put beside it on 312, throws run d's second hit, which takes the lying (`hitflag = MAFD`), on 313 | nothing: P2 stays in 5150, P1 has no target | P2 hit on 313 |
| The buffers emptied by the next round | a held from tick 604 through the round's end, 608, to tick 5 of the second round | a new press: var(52), which counts the presses of a, is 1 from 604 and 2 from the second round's first tick (the runtime's 609) | one long press: var(52) stays 1 |

- P1 goes to its win pose, 180, on 352. The second round starts 22 ticks later than run a's (586 is run a's last tick, 608
  this one's), as RoundState 4 does.
- The sounds: 11,0 on 200, its echoes on 217 and 242.
- **The least sure**: P2, dead and falling, off the screen (ScreenBound was only run on the living), and the camera's
  steps while it follows both.

## Results

**Run in IKEMEN GO.** All twenty-two runs, stock against the headless build with vibugen's common states (5150 now
written): 0 lines differ on T, E, P and V. In the tables above, every tick of every row came out as written but the ones
below. The second round of run a is as expected, item by item; run o's too, on the tick it was expected. Runs r and s
came out as written, but on ticks one later in the second round; run t, in its second form, and run u as written. Run v as
written, its variables on every tick; its first round differs from run a's in one thing the page did not name, the run
number's own variables: var(3), var(4), var(8) and var(50).

**Run w** (2026-12-22): stock against the headless build, 0 of 3,290 lines differ on T, E, P and V. Every tick, frame
count, camera place and variable of its table came out as written; nothing was predicted wrong. The runtime's three forms
against the headless trace, all of the first round and 48 ticks of the second: 0 differ. The five errors, planted one at
a time, fail it in each form, first where the table says:

| Planted | First difference | Values that differ, a form |
|---|---|---|
| the fall counted on every frame | 244, P1 in 5120 | 5,302 |
| `nokoslow` never cleared | 229, the camera's y | 52 |
| 5150 without its NotHitBy | 313, P2 in 5080 | 2,150 |
| held to the screen on a tick's last frame only | 207, the camera's leftmost | 2,011 |
| the buffers kept into the next round | the second round's first tick, var(52) | 49 |

Its first form, with P2 standing still, did not show the fourth error: held at the edge while the camera came *towards* it,
P1 is put right by the clamp of the tick's start. The camera has to leave P1 behind, which takes a player off the screen.
A key alone shows the fifth, and only as a press begun before the round's change: an empty buffer reads it as new.

What was predicted wrong, in the runs before it:

| Where | Predicted | Run | Why |
|---|---|---|---|
| k2 | life 1 on 226, no KO velocity, then 282, 309, 317, 318, 362 | life stays 0; everything as k1 (5100 on 291, 5150 on 326) but the sound | The damage held since the first hit already reaches life 0, so the second hit's kill is forced to 1 (step 1 of the reading, which I did not apply): the KO's velocity is given again |
| a and the rest | the echoes on 260 and 320 | 218 and 241: 17 and 40 ticks after the KO | `koEchoTimer` counts frames, since `Char.update` runs on each, and the slow motion gives a tick up to 4 |
| a | GetHitVar(xveladd) -1.14 | +1.14 for P2, -1.14 for run g's P1 | the velocity is relative to the getter's facing |
| h1, h2 | nothing said | P1, KO'd by itself, is in 5050 one tick after 5030, as run f's P2 | - |
| o | the echoes on the lines of 261 and 321 | 260 and 320 | a sound made on a tick's first frame is on that tick's line; only one made on a later frame of it is on the next |
| q | P1's second echo on 261 | 260 | the same |
| r, s | the second round from game time 588, so run r's lives on 303 and 315, and run s 102 ticks after run a | from 587: run r's 950 on 304 and 900 on 316; run s 103 ticks after run a, its last tick 690 | the first round ends one tick sooner than I counted. Run r's was first recorded here as written, which it was not |
| t, first form | the winner's keys work until round state 4 | only until the countdown reaches -45, tick 246 | it is held at -45 while the loser falls, and inputWait begins there |
| s | P1's var(25) is 1 from 201 (304) | from 209 (312) | state -2 does not run in P1's own hit pause; P1 has its target all the while |
| `velocity.*.gethit.ko.*` | missing from the compiler's constants | they were there | misread |

**The KO's slow motion is not only a matter of drawing.** The page's reading ("changes how many frames make a tick, not
what a tick does") is wrong: IKEMEN GO moves the camera, interpolates and holds every player to the screen's bounds on
every frame. The camera therefore takes several smoothing steps in a tick, and the next tick's x limits, ScreenPos and
edge distances follow it (docs/tick-spec.md section 10). So `World.tick()` is still one tick a call, but it runs IKEMEN
GO's frames; `World.frame()` runs one, for whoever draws the slow motion.

**Run in the runtime** (`TestKOProbe`): the twenty-two runs in the three forms against the headless traces, from tick 0,
on the T line with the frames each tick took, E, G, K, O, R, W and the sounds: 0 differ. Runs a, o, r, s and v go on into the
second round. The matches of runs n and s end, and the runtime ends them in place of the trace's last tick (587, and 690:
IKEMEN GO holds one tick more; the shell, plan D12). Probes 51 and 52 now compare through their slices' last ticks, the fade-out's start and the
skipped poses, where the runtime used to stop: 0 differ.

**The cases** (`run.sh <work> cam`): 58,000, 0 differ. The hit cases no longer stop at a KO, and draw life 0, a getter
KO'd before, held damage and the KO's velocities; 8,000 new `ko` cases run `lifeSet`, `actionFinish` and
`roundEndDecision`, copied word for word (every win type but the refused ones, each finish, two to four players). The
interpolation's cases now draw how far into the tick the frame is. `TestVerbatim` checks the two files of the hit's copies
too, which its list had left out since step 1c.1: the code was IKEMEN GO's, five cited ranges were off by a line.

**Plants through the cases**: 25 errors in the ported KO, one at a time. 24 were caught, by 38 to 3,669 cases; one, the y
velocity added when the hit throws down, by none, as no case threw down. The cases now draw such hits on the ground and
in the air (velocities off their defaults), and 118 catch it. Run r was written for the same reason: `prepare_round`'s
reset of the system float variables, and of DefenceMulSet's multiplier, is caught by it alone. Run s was written for what
the sweep then left: the reset of the HitBy slots, of the slow motion's count and of where a VarRangeSet begins, each
caught by it alone. Its NotHitBy was first in the slot
5150's own takes every tick, and showed nothing; it is in the second. Run t was written for two swaps nothing caught, the
jump allowed after the round and the commands not waiting: each is caught by it alone. It showed an error of the harness's, too: a replay's records were
given to the runtime by the tick's number, which a KO's slow motion leaves behind (no run had pressed a key after one).
They are now taken by the trace's frames.

**The sweep** over the KO's 289 new statements: 95 are failed by no check, 52 of them equivalent, 25 the match shell's or a
stop's bookkeeping, 15 a later step's or refused, 3 unchecked (docs/port-map.md lists them). Run u was written for four of
its lines: it catches the snap's three. The fourth, the old position kept at a tick's end, it does not: a player in a hit's
pause is not interpolated at all, and any other has it set by posUpdate first, so the line changes nothing. Ten older lines
the port map did not account for were judged again against the KO's checks: nine are caught, and the tenth is the stop at a
state the owner does not have (`state_change_1`), unchecked since step 1a.
Five of the sweep's catches are a time limit reached with no other check running, and each is a true endless loop, by the
code: the clock's step left out, or `tick` never told that a new tick began (two lines), and the slow motion's speed, the
clock's speed or `turbo` begun as the integer 0 (three lines), which GDScript then keeps an integer, so that the slow
motion's 0.25 becomes 0 and the clock stands still. Those three runs' traces end within two ticks of
the KO.

**The planted errors** (`swaps.py --only "ko: "`): 32, of which 29 fail a check of a run. The other three:
- *control kept* after the KO: no run shows it, since each KO'd player is without control already or goes to 5030, which
  takes it. The function cases do: 729 of the 8,000 `ko` cases differ with it planted (the swap check does not run them).
- *one variable more cleared* at the next round: a gap. Run v was written for it, and it, and one variable fewer, now fail
  it in all three forms, 108 values each.
- *the slow motion a tick longer*: equivalent under the pin. On that tick the fade is complete, 45 of 45, and the speed is
  .25 + .75 = 1. It would show only with a `slow.fadetime` of 0.

The round's sixty (`--only "s7b: "`), planted again now that a KO ends a round: 56 fail a check of a run. *Clutch above the
threshold* fails 195 of the `ko` cases. *The over flag never cleared by actionFinish* is equivalent (docs/port-map.md).
*A draw sent to 170* and, in the harness, *the palettes asked for as none* are the match shell's and no check fails them.
None of the 92 rests on a time limit.

**A check that ended without saying why.** On one run in some thousands Godot, or the kit, ended before its first tick
with no error printed. `runTrace` looked only for the kit's timeout and its script error, so the test failed on an empty
trace, which a sweep or a swap would count as a catch. An exit that is not the script's own is now a harness failure with
its code and its log, which sweep.py and swaps.py try again and never count. Since then five have been named, all with code
0xc06d007f (docs/godot-failures.md, 5); whether the ones before were the same is not known.
