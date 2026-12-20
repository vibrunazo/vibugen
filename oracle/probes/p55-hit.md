# Probe 55: a clean hit between two characters, in the runtime

Milestone 1c step 1. Written before any of its runs (the runs below are traced in IKEMEN GO only after the common
states 5000 to 5011 are written and this page is reviewed). The hit pass it rests on is `docs/tick-spec.md` section
10. Two checks of step 1 need no engine run and are done already, each against IKEMEN GO's own code: the HitDef a
character's text becomes (`TestHitDefStorage`, the expression driver's HitDef mode: 665 fields of five HitDefs in each
form, 0 differ) and hit detection up to the hit's result (the camera cases' hit kind against IKEMEN GO's own
`hitDetectionPlayer`, `hittableByChar`, `attrCheck` and the HitBy checks: 15,000 cases, 0 differ).

## What step 1 ports

HitDef as IKEMEN GO stores it, for the parameters of the first list below; Clsn1 baked with the animations; hit
detection (`collisionDetection`'s hit loop, `hitDetectionPlayer`, `hittableByChar`, `attrCheck`); `HitBy` and
`NotHitBy`; then, after this page's review, `hitResultCheck` for a hit with no guard, no HitOverride and no
`p2stateno`; the same tick's `Char.tick` (the change into 5000 or 5010, the hitpause count down, `MoveContact`'s time
and the hit count); the hit's damage through the victim's `computeDamage` and `lifeAdd`; power; the hit sound (a Z
event); the triggers that read the hit (`MoveContact`, `MoveHit`, `HitCount`, `UniqHitCount`, `HitOver`,
`HitShakeOver`, `HitPauseTime`, `GetHitVar` for what step 1 sets); command buffering through a hit pause
(`input.pauseonhitpause`); the change of state during a hit pause. vibugen's common states 5000, 5001, 5010 and 5011,
compared ours against stock inside IKEMEN GO before the runtime is compared.

The damage design's asks (`docs/damage-contract-design.md`, "What step 1c is asked", and what step 0 added there) are
kept: the victim is one whole entity, its fields read through it.

## The traced runs

The fixture is vghit (probe 18's), which gains a run picked by a button both players press on frames 3 to 8, as
vgover did: none for run a (probe 18's run, unchanged), `b`, `c`, `x`, `y`, `z` and `a` for runs b to g, up held for run
h. vghit has no stored slice and no test, so nothing stored changes. Its states for the runs: 210 (the attack of runs
c and d, its box across the stage, priority 4), 211 and 212 (priority 4 and 3), 213 (run g's parameters), 220 (run
f's, the box on the second element only, from its fifth tick), 230 and 231 (run h); its state -2 drives each run by
game time, as each run below says. `vghit09.def` is vghit as a character older than MUGEN 1.0, for run h. Inputs:
`p55a.input` to `p55h.input` and `p55h09.input` (run h with vghit09), all committed with the fixture before any run. Each run: stock, ours and headless on the lines
both write; the three forms; a coverage line. Labels: the contact tick, states, life and power are on the E lines
(stock); hitpause, shake time, positions, velocities and the generator are headless.

- **a. A standing hit** (probe 18's): P1 attacks once, P2 stands. Predicted exactly: the contact tick (the attack's
  first tick, its Clsn1 already over P2), P2 in 5000 on it (move type H), P1's hitpause `pausetime[0] + 1` (9 for 8)
  counted down from the same tick, P2's shake time (`pausetime[1]`, 10) and 5001 on the tick it reads 0, P2's life
  (-50) and both powers (+35, +30) on the next tick, `MoveContact` and `MoveHit` on P1, the hit sound (S0,0) as a Z
  event on the contact tick, P2 back in state 0 with control when `ground.hittime` is over. Recorded: P2's slide
  (`ground.velocity` -3, slowed by 0.6 a tick from `ground.slidetime`).
- **b. A crouching hit**: P2 holds down; the same with 5010 and 5011, and state 11 at the end.

  **The values on the contact tick, runs a and b** (read: char.go 10792-11716, 12477-12671; `vghit`'s HitDef: damage
  50, animtype light, ground.type high, slidetime 6, hittime 10, velocity -3, pausetime 8, 10; P1 at -70 facing right,
  MUGEN 1.0). Run a's contact tick is 140, run b's 200 (P2 crouching in state 11 from about tick 153).
  - P2's GetHitVars set by the hit: hitshaketime 10, hittime 11 (10, plus 1 for a character that is not IKEMEN GO's,
    char.go 11180), slidetime 6, ctrltime 10, xvel 3 (-3 times the attacker's facing, negated), yvel 0, groundtype 1
    (high), animtype 0 (light), damage 50 (held until P2's next turn), hitcount 1, guarded 0, fall 0, playerid P1's
    id. The cases of the hit kind compare every one of these against IKEMEN GO's own; in the traces, the shake time is
    on the E line (*stock*: 10 on the contact tick, counting down from the next), the others show through what they
    drive:
  - P2 in 5000 (run a) or 5010 (run b), move type H, hitpause 0, on the contact tick (*stock, E*); P1's hitpause 8 on
    it (9, `pausetime[0] + 1` for a MUGEN 1.0 character, counted down once by the same tick's `tick()`; *stock, E*);
    P1's targets 1 (*stock, E*);
  - P2's life 950 and the powers +35 (P1) and +30 (P2) on the next tick (*stock, E*);
  - 5001 or 5011 on the tick the shake time reads 0 (contact + 11), its x velocity 3 away from P1 on that tick
    (HitVelSet from xvel; *stock, E* velx, and *headless* W x), slowed by 0.6 a tick from the slide time;
  - the hit time: one less each tick once the shake is 0, from contact + 10; HitOver on contact + 22, and P2 back in
    state 0 (run a) or 11 (run b) with control on that tick (*stock, E*);
  - P2's animation stays 5000 or 5020 through both states: vghit's get-hit actions never run out, so 5001's and
    5011's change of animation at AnimTime 0 never comes (*stock, E*).
- **c. Two hits on one tick**: both players attack on the same tick, equal priority, type `Hit`: both land, each in
  5000 on the contact tick. Then priorities 4 and 3 (P1 the higher): only P1's lands. Which getter the tick processes
  first: `sortedOrder` puts both (each with a HitDef) by id, P1 first; the result does not depend on it, because a
  getter's detection changes nothing the other's reads (the hit's targets go to a buffer taken in `Char.tick`;
  `atktmp` changes only for two throws), so each player's `hittableByChar` sees the same inputs either way.
- **d. NotHitBy and HitBy**: P2 asserts `NotHitBy` for the attack's attribute over the contact tick: no contact,
  `MoveContact` 0; then a `HitBy` that admits another attribute only: no contact either; then neither: contact.
- **e. LifeAdd's minimum damage**: a LifeAdd of -0.5 under a defence of 100 (vgover's 200 cannot show it): life
  falls by 1, not 0.
- **f. The attacker facing left, its box on its second element**: P1 starts on the right; its attack's Clsn1 is only
  on the animation's second element, so the contact tick is the second element's first tick (which frame `getClsn`
  reads while the states run).
- **g. The HitDef's other parameters at the screen edge**: P2 against the screen's edge, hit by a HitDef with
  `p2facing = 1`, `p1facing = -1`, `forcestand = 1` (P2 crouching), `ground.cornerpush.veloff = -7.5`, `numhits = 2`,
  `id = 9`, `pausetime = 6, 9`: P2's facing, standing state and the attacker's push back from the corner, the hit count
  and `GetHitVar(id)` in the trace, joining the storage check and the cases end to end.
- **h. The hit pause**: a key pressed inside P1's hitpause and read after it (the command buffer through the pause),
  and a ChangeState inside the hitpause under `ignorehitpause`, for a character older than 1.0 and a 1.0 one (the
  persistent counters' reset differs).

## The hit cases and their plants

The camera cases' hit kind: 15,000 cases of two players whose boxes mostly meet (3,000 of them aimed at two attacks
with every gate of the getter open), each run through IKEMEN GO's own `hitDetectionPlayer` and `hitResultCheck`, copied
verbatim (`runtimes/godot/harness/oracle/ikemen_hit.go`, `ikemen_hitresult.go`), and the runtime's, in
collisionDetection's order, for every getter, the hit's result included. Compared, on each player: guard distance,
`atktmp`, MoveContact's type and time, the hitpause, the targets, the HitDef's targets and this tick's buffer of them,
the juggle points, both powers (MoveHitVar's and GetHitVar's), the unique hit count, received hits, the counter-hit
flag, the unhittable time, the HitDef's contact flag, the p1facing to apply, the sprite priority, the get-hit flag, a
change of state pending, the hit sound, the HitDef's hitonce and attr, and GetHitVar's shake time, hit time, slide
time, control time, x and y velocity, ground and air type, animation type, damage, hit count, hit id, player id and
number, team side, attribute, guarded, fall, kill, hit power, hit damage, facing, priority, type, the juggle record,
x offset, and the corner push; and the generator's state. The return value is read as MoveContact's type and time.
The cases draw the ground type, animation type (gethitAnimtype's arm for back and above with no y velocity), damage,
hit time, slide time, pausetime, ground velocity, the attacker's facing and both p1facing, p2facing and p1getp2facing,
forcestand and forcecrouch, numhits, the hit sound, the HitDef's id, both powers, both sprite priorities, guardflag,
unhittabletime, the corner push, mindist (none, a value, or exactly at P2), kill, the getter's life, defence (50 to
150), the attacker's attack (30 to 130), the version (older than 1.0, 1.0, IKEMEN GO), a guard flag that meets no
guardflag, a change of state pending, and the get-hit values a hit before left. At most one parameter outside the
ported domain is set in a case; when the run reaches it, both sides must name the same stop. 0 of 15,000 differ; 2,083
land a hit. Every stop is reached, each with its count: guard 69, ground.type None 52, a fall 59, a y velocity 62, a
KO 65, a hit spark 74, a score 61, snaptime 79, p1stateno 71, a bind 72, a getter in the air 125, lying down 78 (one
run; the draws move them a little). Each case compares every field the hit's result writes on both characters: the
GetHitVars, the attacker's MoveHitVar (power, spark offset, frame, player), the targets, the counts and the sound. The
HitDef fields the first draws left at their defaults, equal to what the reset leaves, are drawn off them too, each
one time in three on its own: the fall group, yaccel, zaccel, zvel, the frictions, down.recover and down.recovertime,
air.animtype, fall.animtype, air.type, guard damage, red life, dizzy points, guard power, sparkxy, maxdist, minDist's y
and z, p2getp1state, and forcenofall with a fall flag a hit before left on its getter (the oracle names a fall only
after a contact). Then 0 of 50,000 differ, 2,066 of 15,000 land a hit. One plant per field, each caught: every copy
into the GetHitVars deleted, 439 to 2,070; down.recovertime's `< 0` as `<= 0` 255; maxdist's x, y and z and minDist's
y and z off 434, 375, 367, 303, 295; air.type's swap off 142; forcenofall off 454 (the others counted on the draw before
the fall flag joined it). Survive: ghvset without `not changing_state`, the thrown return removed (a third player),
computeDamage's `life > 0 or` a MUGEN character (a held damage below 0 at life 0).

A diagnostic run (`VG_HITDIAG=1`: the draws without that rule, the oracle naming every stop IKEMEN GO's code met): of
15,000, 14,071 equal; 929 stop on both sides; none stops on one side and goes on to a hit on the other. 926 met several
stops and the runtime's is among them (a guard's spark, a KO's fall flag, a lying getter's down velocity, a fall's
y velocity of -0.001 are the second ones), and 3 are a guard against a HitDef of ground.type None, which IKEMEN GO makes
hitResult -2 and records with no MoveContact, so the oracle's checks for both stops missed it; the runtime stops at
the guard, which both sides test first (char.go 10862-10882 before 10884-10895).

Each plant below makes one rule of the runtime's wrong; the count is the cases that then differ. Detection:

| Plant | Cases that differ |
|---|---|
| hitflag H read as L | 123 |
| hitflag F at hittmp 3, not 2 | 54 |
| hitflag - at hittmp above 1 | 44 |
| hitflag + without the guard states | 22 |
| hitonce above 0, not at least 0 | 1,611 |
| chainid from 1, not 0 | 41 |
| nochainid without the attacker's id | 67 |
| priority: the lower loses at equal priority too | 618 |
| priority type: Miss not giving way | 203 |
| NotHitBy: both attribute parts needed | 117 |
| HitBy: either attribute part enough | 124 |
| HitBy: the stacked slots alone | 14 |
| affectteam: the team comparison inverted | 5,439 |
| juggle points: less than, not at most | 37 |
| unhittable from 2, not 1 | 95 |
| guard distance: at most, not under | 32 |
| an attacker's HitDef hits a target twice | 76 |
| a MUGEN attacker's SCA from the HitDef, not its state type | 63 |
| the IKEMEN GO juggle rule at hittmp 3 | 6 (thin) |
| the trade's draw reversed | 20 |
| sortedOrder by id alone | 1 (thin) |
| countercheck's atktmp at least 1 | 0: **equivalent** (detection skips an attacker whose atktmp is 0 before) |

The hit's result:

| Plant | Cases that differ |
|---|---|
| hit time + 1 for a MUGEN character dropped | 904 |
| the x velocity's sign | 2,039 |
| the shake time from pausetime[0] | 1,896 |
| hpfix dropped | 1,309 |
| the hit count not added in a combo | 51 |
| p1getp2facing not negated | 451 |
| p2facing's sign | 540 |
| invertXvel's test inverted | 2,039 |
| the damage not divided by the defence | 842 |
| no minimum damage of 1 | 60 |
| kill = 0 leaves 2, not 1 | 23 |
| the attack constant dropped | 803 |
| getpower from givepower | 1,843 |
| the counter hit for any move type but I | 77 |
| received hits by 1, not numhits | 783 |
| no target added | 1,773 |
| the juggle record from 0 | 1,346 |
| unhittabletime[0] at 0 not applied | 17 |
| hitonce not spent | 1,008 |
| p2sprpriority not applied | 1,054 |
| gethitAnimtype's hard rule from above back | 314 |
| the corner push by the getter's facing | 1,647 |
| the changing state's acttmp test | 71 |
| the held damage not forcing kill | 31 |
| unhittabletime[1] at 0 not applied | 0: **equivalent** (a getter that can be hit has an unhittable time of 0) |
| mindist's edge with at most | 0: **equivalent** (at the edge the snap is the position: the offset is 0 either way) |
| targetDrop for hitonce 0 too | 0: **equivalent with two players** (the only other target is the getter, kept) |
| canguard without its gethit arm | 0: **unchecked**: a getter already hit in the same pass needs a third player |
| "already hit by a throw" dropped | 0: **unchecked**, the same |
| ghvset always | 0: **unchecked**, the same |

Inputs by arm (what the cases give each check, counted over the 30,000 players of the 15,000 cases, and "out" over the
cases; the oracle prints them on each run): animtype=0 5022, animtype=1 4941, animtype=2 4950, animtype=3 5045,
animtype=4 5047, animtype=5 4995, attack=100 12094, attack=130 6042, attack=30 5968, attack=80 5896, attacks P1=false
2418, attacks P1=true 12582, attacks P2=false 5936, attacks P2=true 9064, chainid set=false 22497, chainid set=true
7503, damage=0 6024, damage=1 6076, damage=10 6040, damage=120 5962, damage=50 5898, defence=100 15029, defence=150
7443, defence=50 7528, forcecrouch=0 20110, forcecrouch=1 9890, forcestand=0 20000, forcestand=1 10000, groundtype=1
19948, groundtype=2 10052, hitby not=false 11213, hitby not=true 11224, hitdeftarget=true 3704, hitflag +=false 24947,
hitflag +=true 5053, hitflag -=false 24907, hitflag -=true 5093, hitflag A=false 7475, hitflag A=true 22525, hitflag
D=false 7490, hitflag D=true 22510, hitflag F=false 7408, hitflag F=true 22592, hitflag H=false 7587, hitflag H=true
22413, hitflag L=false 7379, hitflag L=true 22621, hitonce=-1 6062, hitonce=0 12297, hitonce=1 11641, hittime=-1 7678,
hittime=0 7407, hittime=10 7591, hittime=14 7324, id=0 20038, id=9 9962, ikemen=false 24961, ikemen=true 5039,
kill=false 7491, life=1000 19928, life=60 10072, mindist=at P2 1532, mindist=set 6103, nochainid set=false 22467,
nochainid set=true 7533, numhits=1 19929, numhits=2 10071, out= 5440, out=air 4372, out=bind 177, out=fall 174,
out=guard 175, out=ko 198, out=lying 3400, out=none 185, out=p1stateno 174, out=score 202, out=snaptime 160, out=spark
168, out=yvel 175, p1facing=-1 6074, p1facing=0 17932, p1facing=1 5994, p1getp2facing=-1 5898, p1getp2facing=0 18112,
p1getp2facing=1 5990, p2facing=-1 7640, p2facing=0 15126, p2facing=1 7234, prioritytype=0 9847, prioritytype=1 9965,
prioritytype=2 10188, statetype=A 6098, statetype=C 5983, statetype=L 5947, statetype=S 11972, target=true 4995,
throw=false 24606, throw=true 5394, unhittable1=-1 15039, unhittable1=0 7519, unhittable1=5 7442, unhittable=0 22543,
unhittable=1 3747, unhittable=2 3710.

## Results of runs a and b

Run on 2026-12-17, after the fixture, every input and the page were committed (a11f5ab). Pins: stock
`771e599afd011a42`, headless `f9001f7cb935f4f9`. Stock IKEMEN GO and the headless build with vibugen's common states
write the same T and E lines on both runs (run a to tick 259, run b to 299).

**Every prediction held but one wording**, on the stock E lines: run a's contact on tick 140, run b's on 200; P2 in 5000
(5010), move type H, hitpause 0, shake time 10 on the contact tick, counting down to 0 on contact + 10; P1's hitpause 8
on the contact tick, 0 on contact + 8, and one target; P2's life 950 and the powers +35 (P1) and +30 (P2) on contact +
1; 5001 (5011) on contact + 11; P2 in state 0 (11) with control on contact + 22 (ticks 162 and 222); P2's animation
5000 (5020) throughout. The wording: on 5001's first tick the E line's x velocity is -2.55 (5011's -2.46), the 3
HitVelSet gives already slowed once by the stand (crouch) friction in the same tick's physics; -3 times 0.85 and 0.82.
Seen and not predicted: P1's target count goes to 0 on tick 162 (222), when P2 leaves move type H.

**The runtime** (`TestHitProbe`, the slices `traces/p55a-tev.trace` and `p55b-tev.trace`): both runs, all three forms, 0
differ on every compared line to the last tick. Two branches the first attempt reached by name and that are now
ported: buffering commands through a hitpause (char.go 13286-13312, input.go 2435-2600) and the get-hit friction
(char.go 9703-9715). Plants (`TestHitProbe` must fail): caught, each in all three forms, the tick's change into 5000,
the hitpause's count down, the contact tick's animation step (acttmp), the HitDef targets taken from the buffer, the
damage taken, the hit time's and the shake time's count down, both powers, the get-hit friction, prevfallflag. Survive,
and stay unchecked until the run named: MoveContact's time (run h), updateStateType (a second hit: run c), buffering
through a hitpause (run h), DefenceMulSet's hold back (vghit's value is 1), hittmp in move type H and its reset, and
atktmp from the move type (read by no compared line in a and b).

## Results of runs c to h

Run on 2026-12-18, the page, the fixture and every input committed before (a11f5ab). Pins as runs a and b. Stock and
the headless build with vibugen's common states write the same T and E lines on every run (c 1,200, d 1,260, e 720, f
900, g 1,440, h and h09 900 each).

**What failed first.** Three predictions did not hold, and one run could not show what it was built for:

- **Run e**: no hit and no change at all; P2's life stays 1000. IKEMEN GO reads LifeAdd's value as an integer
  (`exp[0].evalI`, bytecode.go 10096), so -0.5 is 0. The prediction read `Char.lifeAdd` (its minimum of 1) and not
  the controller that feeds it. Run e no longer checks what it was built for; it stays as a run where nothing hits. LifeAdd's minimum damage stays unchecked by a trace (a value that reaches it needs a defence above 100 and a value of -1: a run for it is owed, or the row stays unchecked); the hit cases cover
  computeDamage's minimum of 1 (60 cases).
- **Run d**: NotHitBy (time 30 from game time 190) keeps P1's attack of 200 from landing through tick 219, as predicted
  for the contact tick; then, the HitDef still active, it lands on tick 220, when the NotHitBy runs out. The same with
  HitBy: the attack of 260 lands on 280. The attack of 330 lands on its first tick (340: P2 is reached once 210's box
  comes out). The page predicted no contact for the first two attacks and did not see the HitDef outlasting the
  NotHitBy and HitBy.
- **Run g**: the attacker's push back from the corner does not show: P1 stays at x 59.75. P2, at x 119.75 when hit,
  is not at the screen's edge. P2's facing, standing state (5000 from crouching, its animation 5010 kept), the hit
  count, the hit time and the hitpause of 6 + 1 show as predicted; P1 turns to face away (p1facing -1) on tick 407,
  after its hitpause.
- **Run h and h09**: both take the same path. IKEMEN GO's persistent counters on a change of state during a hit pause
  follow `ikemenver`, not `mugenversion` (char.go 6649-6670, 12645-12654), so a MUGEN 1.0 character and an older one
  behave alike: the page's "the persistent counters' reset differs" was wrong. The runs differ only by hpfix: the
  hitpause is 16 on the contact tick for vghit, 15 for vghit09. P1 enters 231 on the tick after contact, inside its
  hitpause; var(10) goes up once, on the first tick after the hitpause (217; 216 for vghit09), and the key a pressed on
  214 and 215 is read on that tick (232). The run cannot tell carried counters from cleared ones: 230's counter carried
  into 231's persistent-4 VarAdd is 1, which runs it on the same tick a cleared one would, and the hitpause's end
  clears them all for a MUGEN character anyway.

**Held**: run c's two hits on tick 200, each player in 5000 on the contact tick with no hitpause (an attacker being hit
gets none, char.go 13624-13626; but run c cannot show that arm: each player is also a getter, and Char.tick zeroes a getter's hitpause anyway, so that arm is left to the hit cases, 277), life 950 and power 65 each on 201 (35 taken, 30 given), then only P1's priority-4 hit on 300.
Which getter a tick processes first: sortedOrder puts both by id, P1 (id 56) first; the result is the same for both,
as predicted. Run f's contact on the second element's first tick (224), P1 facing left at x 110, P2 pushed to the
left.

**The runtime** (`TestHitProbe`, the slices `traces/p55c-tev.trace` to `p55g-tev.trace`): runs c to g, all three
forms, 0 differ to the last tick. Runs h and h09 stop by name on tick 201: "stateChange1: a change of state during a
hit pause" (not ported; proposed to the orchestrator before porting, with a run that can tell its parts apart). Their
traces are not stored yet. The plants of runs a and b against runs a to g: the same caught (run e catches none, run b
fewer); still surviving: MoveContact's time and buffering through a hitpause (run h), updateStateType (no run hits
twice with one HitDef in one state: run c's second hit is a new state's HitDef; unchecked until the multi-hit work, Milestone 2's hit resolution family, where a HitDef hits again in one state), DefenceMulSet's hold back,
hittmp in move type H and its reset (step 1c.2), atktmp from the move type.

## Runs g2 and i: the corner push and the snap, expected before any run

Run g could not show the corner push: the E line's x is relative to the camera, and P1's PosSet beside P2 drew the
camera right, so P2 was no longer at the screen's edge. And until now the runtime wrote the corner push's velocity
(MoveHitVar's `cornerpush_veloff`) and the snap's offsets (GetHitVar's `xoff`, `yoff`, `zoff`) without porting what
reads them (checkCornerPush in posUpdate, char.go 9717-9790 and 9845-9850; Char.update's offsets, 12338-12350): a hit
on a cornered getter or within minDist would have gone on wrong instead of stopping. Both are ported now, with
exitTarget (10123-10139) and numTarget (5968-5983), and the runtime's trace comparison gains the E line's shake time
and target count, which it did not compare before (so P1's targets going to 0 when P2 leaves move type H, seen in runs
a to g, was checked in IKEMEN GO only).

- **g2. A hit on a cornered getter** (`p55g2.input`, button s; state 214: a plain hit, `pausetime = 6, 9`,
  `ground.cornerpush.veloff = -7.5`). Both walk right from tick 150 to 400 until P2 is held at the screen's right edge,
  the camera at the stage's bound (100: the screen's edge at 245, so P2's E x is 145); P1 attacks on game time 420.
  Expected (read: checkCornerPush and posUpdate; P1 is a MUGEN 1.0 character, so pushMul is 0.7 and the getter's shake
  time does not hold it back): the contact on 420; P1's hitpause 6 on it (6 + 1, counted down once), 0 on 426; P1 does
  not move in its hitpause (posUpdate runs only out of it); from 427, the first tick actionRun finds no hitpause, P1's
  x moves back by 7.5, 5.25, 3.675, 2.5725, 1.80075 and 1.260525 (float32) on six ticks, 22.0587 in all, and then not
  at all (0.88 is under 1 / originLs = 1, so the velocity is 0); P2's E x stays 145 throughout (its slide in 5001
  pushes it into the edge, so it stays cornered); the camera does not move.
- **i. The snap** (`p55i.input`, both holding back in the intro; state 215: a plain hit with `mindist = 150`). P1
  attacks on game time 200 with the players at -70 and 70, 140 apart. Expected (read: hitResultCheck's minDist,
  char.go 11216-11285, and Char.update's offsets): the contact on 200, P2's xoff 10 written by the hit; P2's E x 70 on
  200 and 80 on 201, moved by Char.update on the tick after the contact (it runs before collision), the offset then 0;
  nothing else of P2 moves until 5001 (210). P2 also runs DefenceMulSet with value 2 on game time 190: for a MUGEN character its
  multiplier is 1 / 2 and held back (onhit) while P2 is not in move type H (bytecode.go 11065-11095, char.go
  12423-12428), so the hit's damage is read with finalDefense 1: P2's life 950 on 201 (without the hold back, 900).

## Run h2: a change of state inside a hitpause, expected before any run

Run h cannot tell IKEMEN GO's handling of a MUGEN character's persistent counters on a change of state inside a
hitpause from clearing them (see its results). Read: char.go 6630-6672 (stateChange1: the old state's counters copied
by index into the new state's, the correction of the new state's top-level controllers, hitStateChangeIdx set to the
index of the controller that changed state), 6677-6700 (the correction: a carried counter above 1 under a
persistent-0 controller locks it; a locked counter under a persistent controller is reset to its persistent),
bytecode.go 4575-4610 and 4728 (StateBlock.Run: in a hitpause, the block whose index is hitStateChangeIdx is skipped
for a MUGEN character; a block without ignorehitpause returns before its counter is counted down), char.go 12641-12654
(the hitpause's end clears every counter of a MUGEN character and drops the index). An IKEMEN GO character's counters
are cleared on every change and the index is never set. Only the new state's ignorehitpause controllers can see any of
this, for the rest of that hitpause.

`p55h2.input` (both hold down in the intro), vghit (MUGEN 1.0) on both sides, and the same input with vghitik
(ikemenversion 1.0) on both sides (run h2ik). State 240 (a hit, `pausetime = 16, 16`; index 1 a persistent-3 VarAdd of
var(20), index 2 a persistent-5 VarAdd of var(21), both ignorehitpause; index 3 the ChangeState to 241 on
`movecontact = 1`, ignorehitpause; index 4 a persistent-0 VarAdd of var(32), ignorehitpause) from game time 200; 241's
ignorehitpause VarAdds: index 0 var(22) every tick, index 1 var(23), index 2 var(24) persistent 0, index 3 var(25),
index 4 var(33) persistent 2, index 5 var(26) persistent 0. From game time 300, state
242 (the same hit); vghit.cmd's state -1, its controller of index 0 (ignorehitpause), changes to 243 on
`stateno = 242 && movecontact = 1`; 243's ignorehitpause VarAdds: index 0 var(27), index 1 var(28), index 2 var(30).
vghit.cns has a state -1 of its own (two controllers that never run), compiled before vghit.cmd (compiler.go
8344-8358), so in the merged state -1 vghit.cmd's controller comes third while keeping the index 0: IKEMEN GO numbers
each [Statedef] section's controllers from 0 (compiler.go 6850, 6996) and appends a negative state's sections
(6843-6845).

Expected, vghit (read, the tick traced by hand through the code above): the contact on 200, P1's hitpause 16 on it, 0
on 216. On 200, 240's own controllers run (var(20), var(21) and var(32) 1; index 4's counter then MaxInt32); index 3 counts
down to -1, its trigger false. On
201, in the hitpause: 240's index 0 (no ignorehitpause) leaves its counter at 1, index 1 counts 3 to 2 and index 2 5 to
4 (both skip), index 3 changes to 241: the counters carried are 1, 2, 4, -2, MaxInt32; 241's index 2 (persistent 0) under 4 is
locked, and its index 4 (persistent 2) under MaxInt32 is reset to 2; hitStateChangeIdx is 3. 241 runs on the same tick:

- var(22) 1 on 201, one more each tick after;
- var(23) 0 on 201 (2 counted to 1), 1 on 202, one more each tick after (the carried counter holds it back one tick);
- var(24) 0 through the hitpause (locked), 1 on 217 after the hitpause's end clears the counters, and never more;
- var(25) 0 through the hitpause (index 3 skipped), 1 on 217, one more each tick after;
- var(33) 0 on 201 (2 counted to 1), 1 on 202, one more every second tick through the hitpause (8 on 216); the clear
  makes it run on 217 (9), then every second tick (219, 221, ...);
- var(26) 1 on 201 (nothing carried at index 5), 2 on 217 (the clear makes it run again), and never more.

The second part: the contact on 300, hitpause 16 to 0 on 316; on 301 state -1's index 0 changes to 243 inside the
hitpause (hitStateChangeIdx 0, 242's counters carried: 1 and -1); 243 runs on the same tick: var(28) 1 on 301, one more
each tick; var(27) 0 through the hitpause (index 0 skipped), 1 on 317, one more each tick; var(30), at the changing
controller's place in the merged list but not its index, 1 on 301 and one more each tick.

Expected, vghitik (the IKEMEN GO character): every counter cleared on the change, no index, no clear at the end:
var(22), var(23) and var(25) 1 on 201 and one more each tick; var(24) and var(26) 1 on 201 and never more; var(33)
1 on 201 and one more every second tick (203, 205, ...); var(27) and
var(28) 1 on 301 and one more each tick; var(30) the same. The rest of the two runs differs as IKEMEN GO characters do
(the get-hit time's +1 is a MUGEN character's), and is compared as recorded, not predicted.

Plants, each to fail `TestHitProbe` on the run named once the port is in (option C: a to d as accepted):
- (a) the copy left out, the new state's counters cleared: var(23) from 201 (h2);
- (a) a MUGEN character's persistence-1 ignorehitpause controller written without its counter test: var(23) from 201
  (h2);
- (b) the lock left out: var(24) 1 on 201 (h2);
- (c) the skip left out: var(25) from 201, var(27) from 301 (h2);
- (c) the index taken from the controller's place in the merged state -1 instead of IKEMEN GO's: var(30) skipped and
  var(27) not (h2);
- (c) the current index not set before state -1's changing controller (the last block's left in it): the wrong
  controller of 243 skipped (h2);
- (b) the correction's reset left out (the carried MaxInt32 kept under a persistent controller): var(33) 0 through
  the hitpause (h2);
- (d) the clear at the hitpause's end left out: var(24) 0 and var(26) 1 after 217 (h2);
- the MUGEN path taken for an IKEMEN GO character: var(23), var(24), var(25), var(27) as vghit's (h2ik).
Listed, not reachable by h2: dropping the index at the hitpause's end (the next stateChange1 sets or drops it before any skip can read it, see (1) in the
report of 2026-12-18).

## Run e2: LifeAdd's minimum damage, expected before any run

Run e could not reach `Char.lifeAdd`'s minimum (char.go 8705-8708): its -0.5 was the integer 0. A value of -1 reaches
it only through a final defence above 1, and IKEMEN GO rounds half away from zero (`math.Round`), so -0.5 would give
-1 with or without the minimum: the damage must lie between -0.5 and 0. DefenceMulSet's `onhit` is refused by the
scope check, so run e2 (`p55e2.input`, both holding forward in the intro) uses a MUGEN character's own hold back: P2's
DefenceMulSet of 0.4 on game time 190 (multiplier 1 / 0.4 = 2.5, float32, in force once P2 is in move type H);
probe 18's attack (state 200) on 200; P2's LifeAdd of -1 on 205, in its get-hit shake. Expected (read: bytecode.go
10082-10107, 11059-11097; char.go 8698-8730, 12423-12428): the contact on 200 with the multiplier still held back (P2
in move type I at char_update), so the hit's damage is 50 and P2's life 950 on 201; from 201 P2's final defence is
2.5; on 205 the LifeAdd adds -1 / 2.5 = -0.4, raised to -1 by the minimum: life 949 on 205 (950 without the minimum).

## Results of runs g2, i, e2, h2 and h2ik

Run on 2026-12-18 after the expectation was committed (58901c7). Stock and the headless build with vibugen's common
states write the same T and E lines on every run (g2 1,440, i 780, e2 720, h2 and h2ik 1,080 each). Pins as runs a and
b.

**What failed first: two of h2's predictions, both read wrong.**

- **A state entered inside a hitpause runs twice a tick until the hitpause ends.** stateChange2 does nothing in a
  hitpause (char.go 6704-6705), so stchtmp stays set, and actionRun runs the current state a second time when it is
  set (11993-11996), on every tick of the hitpause, for both characters. So each ignorehitpause controller of 241 runs
  twice a tick from 201 to 216 (var(22) 2, 4, ... 32 on 216, then one a tick: 33 on 217), and every carried counter
  shows half a tick sooner than predicted: var(23) 1 on 201 (the carried 2 counted down by the first run, 1 to 0 by
  the second); var(33) 1 on 201 and one more each tick in the hitpause (the persistent 2 runs every second run), 17
  on 217, then every second tick. What held as predicted, given the second run: var(24) 0 through the hitpause and 1
  from 217 (the lock, then the clear); var(25) 0 through the hitpause, from 217 (the skipped index); var(26) 1 on 201
  and 2 on 217 (the clear runs it again). h2ik as predicted but with the same second run: var(22), var(23) and
  var(25) 2 on 201 and two more each tick of the hitpause; var(24) and var(26) 1, never more; var(33) one a tick in
  the hitpause, then every second tick.
- **A MUGEN character keeps only the first file's section of a negative state.** stateCompile stores a negative state
  again only when `negoverride` is off (compiler.go 7110-7113), and it is on for a character with no ikemenversion;
  the st files compile before the cmd. So vghit's state -1 is vghit.cns's two controllers that never run, vghit.cmd's
  ChangeState is dropped, and h2's second part never happens: P1 stays in 242 through its hitpause, var(27), var(28)
  and var(30) never set. For vghitik (an IKEMEN GO character, sections merged) the change from state -1 happens on 301
  and var(27), var(28) and var(30) count from 301, two a tick in the hitpause. A duplicated index in a merged negative
  state is therefore only an IKEMEN GO character's, which never sets hitStateChangeIdx: it cannot reach the skip.
  The change from state -1 for a MUGEN character, and its index, are still unrun: a corrected fixture (the
  ChangeState in vghit.cns's own state -1) is proposed to the orchestrator.

**Held as predicted.** g2: the contact on 420; P1's hitpause 6 to 0 on 426; P1 still in it; from 427 P1's x moves
back 7.5, 5.25, 3.675, 2.5725, 1.80075 and 1.260525 (117.62 to 95.5612 on 432), then not at all; P2 at 145 throughout,
the camera at 100. i: P2's x 70 on 200, 80 on 201; life 950 on 201 (DefenceMulSet's multiplier held back). e2: life
950 on 201, 949 on 205 (LifeAdd's minimum).

**The runtime** (`TestHitProbe`, slices `traces/p55g2-tev.trace`, `p55i-tev.trace`, `p55e2-tev.trace`, and now
comparing the E line's shake time and target count on every run): runs a to g, g2, i and e2, all three forms, 0
differ. The first run of i differed on one value: the camera's tracked right edge on 201, because the runtime applied
the hit's offsets after the position's interpolation, which IKEMEN GO does last in Char.update (char.go 12430-12441);
fixed. The new fields add, as values that change: shake 11 and targets 2 on a, b, f and e2, 33 and 6 on c and d, 10
and 2 on g, g2 and i, none on e. Plants, each in all three forms: exitTarget not called 98 lines (every run with a hit),
the hit's x offset not applied 118 (i), the corner push not added 106 and not decayed 104 (g2), DefenceMulSet's hold
back 59 (i, e2), the shake time not counted 835, the E line's shake or target count written as 0, 10 and 22. h2 and
h2ik wait for option C's port (they stop by name on tick 201).

## Run h2's second part, corrected: expected before its run

The fixture's state -1 is now one section in vghit.cns: two controllers that never run, then (index 2) the
ChangeState to 243 on `stateno = 242 && movecontact = 1`, ignorehitpause; vghit.cmd has no state -1. 243: index 0
var(27), index 1 var(28), index 2 var(30), each an ignorehitpause VarAdd. The first part is unchanged, and so is its
recorded result. Expected (read, with the second run a tick that a state entered inside a hitpause gets, char.go
6704-6705 and 11993-11996): the contact on 300, P1's hitpause 16 to 0 on 316; on 301 state -1's index 2 changes to 243
inside the hitpause (minus -1, so the change waits for actionRun's runs of the current state; 242's counters carried,
hitStateChangeIdx 2); 243 runs twice on 301 (as the current state, then again because stchtmp stays set) and on every
tick of the hitpause.

- vghit: var(27) and var(28) 2 on 301, two more each tick to 32 on 316, then one a tick (33 on 317); var(30), at the
  changing controller's index, 0 through the hitpause and 1 on 317, one more each tick.
- vghitik: var(27), var(28) and var(30) alike, 2 on 301, 32 on 316, 33 on 317.

## Results of h2's corrected second part, and option C in the runtime

Run on 2026-12-18 after 0bdbc6e. Stock and headless write the same T and E lines on h2 and h2ik (1,080 each). Every
prediction of the corrected second part held: vghit's var(27) and var(28) 2 on 301, 32 on 316, 33 on 317; var(30) 0
through the hitpause, 1 on 317, 2 on 318; vghitik's three alike from 301. The first part as recorded before.

**The runtime** (option C, accepted 2026-12-18): stateChange1 carries a MUGEN character's counters by index into the
state it enters in a hit pause, corrects them over the new state's controllers and keeps the changing controller's
index; StateBlock.Run's current index and skip in the interpreter; the hit pause's end clears; the plain form writes,
for a MUGEN character only, the skip test on each ignorehitpause controller, a counter test on each ignorehitpause
controller of persistence 1 in a state of 0 or more, and the current index before each ignorehitpause ChangeState or
SelfState; the registry gives a MUGEN character's states their controller count and each persistence not 1. An IKEMEN
GO character's generated code is unchanged. `TestHitProbe` adds h2 (vghit) and h2ik (vghitik; `p55h2ik.input` is
`p55h2.input`): all three forms, 0 differ to the last tick, the second run a tick in the hitpause included. Plants,
each in the forms its code is in: the copy left out 318 lines, the lock 158, the reset 159, the skip 218, the current
index 627, the counter test on persistence 1 159, the clear 409, the MUGEN path for an IKEMEN GO character 160 to 319.

## Run h2's third part: a carried 0 against a carried 1, expected before its run

Option C rests on a claim: a counter carried as 0 and one carried as 1 behave alike, so the plain form may leave out
the counter of a persistence-1 controller that does not ignore the hitpause (IKEMEN GO leaves 1 there after it runs,
bytecode.go 4728-4729; the plain form has no counter, so 0). Only the correction's lock tells them apart (a counter
above 1), and no run read it. State 240 gains, after its ChangeState, index 5 a VarAdd of var(35) with no
ignorehitpause and index 6 one of var(36) with ignorehitpause, both persistence 1; state 241's index 5 (var(26),
persistent 0) now has index 5's counter beneath it (1 in the interpreter, 0 in the plain form), and a new index 6, a
persistent-0 ignorehitpause VarAdd of var(34), has index 6's (1 in every form). 241's return to standing moves to index
7. Expected (read: the same lines as h2's first part):

- vghit: var(35) and var(36) 1 on 200, never more (on 201 the change at index 3 comes before them); var(26) as before,
  1 on 201 and 2 on 217; var(34) 1 on 201 (a carried 1 is not above 1: no lock; the second run of the tick finds
  MaxInt32), 2 on 217 (the clear), never more.
- vghitik: var(35) and var(36) as vghit's; var(34) 1 on 201, never more.

A plant of the lock's test as `>= 1` locks var(34) in every form and var(26) in the interpreter: both 0 through the
hitpause.

## Results of h2's third part, and runs h and h09 in the runtime

Run on 2026-12-20 after dfa94cf. Stock and headless write the same T and E lines on h, h09, h2 and h2ik. h2's third
part held as predicted: var(35) and var(36) 1 on 200; var(34) 1 on 201 and 2 on 217 for vghit, 1 and never more for
vghitik; var(26) as before. Runs h and h09 as recorded in their results above (their traces taken again on the current
fixture: the same path).

**The runtime**: `TestHitProbe` adds h, h09 (vghit09 on both sides), h2's third part: fourteen runs, all three forms, 0
differ. Plants: MoveContact's time 195 lines (h, h09, h2, h2ik); buffering through a hitpause, the buffer time held
(g2, h: 219 to 480); the lock at a carried 1 (`> 1` as `>= 1`) 318 lines, **in the interpreter only**. The plain form
no longer sets a persistence-1 controller's counter back to 1 after it runs (the orchestrator's review: the line did
nothing), so where IKEMEN GO and the interpreter carry 1 it carries 0 or less; the third part's "1 in every form" above
holds for the interpreter alone. Under IKEMEN GO's rule (a counter above 1) 1 and what the plain form carries behave
alike, which the third part shows in all three forms; only a rule that read a 1 would tell them apart.

## Each parameter of step 1 and what checks it

| Parameter | Checked by | |
|---|---|---|
| attr, NotHitBy, HitBy | the hit cases (plants below) and run d | |
| hitflag | the hit cases (H, F, -, + plants) | |
| hitonce | the hit cases | |
| chainid, nochainid | the hit cases | |
| priority and its type | the hit cases and run c | |
| affectteam | the hit cases (its default only is written; another is refused by name) | |
| juggle (the state's cost, airjuggle) | the hit cases | |
| guard.dist (guard distance) | the hit cases (its x) | |
| damage, getpower, givepower, pausetime, ground.hittime, hitsound, animtype, ground.type | runs a and b | |
| ground.slidetime against ground.hittime, ground.velocity, yaccel | runs a and b (recorded slide, exact states) | |
| numhits, id, p1facing, p2facing, forcestand, ground.cornerpush.veloff | run g | |
| p1getp2facing, p1sprpriority, p2sprpriority | **unchecked**: p1getp2facing waits for a run that sets it (step 1's run g sets p1facing instead); the sprite priorities change only the drawing order, which no compared line reads | |
| mindist, maxdist, snap, sparkxy | **unchecked in step 1**: the distances move the victim only through the hit's result as step 5's custom states use it; the spark's place is read by `MoveHitVar`, IKEMEN GO's own trigger | |
| kill | step 3 (it acts with KO) | |

## HitDef's parameters in Milestone 1c

Of HitDef's 126 compiled parameters: `redirectid` (refused by name, IKEMEN GO's), 41 that are IKEMEN GO's own and
which the scope check refuses (`docs/scope-table.md`'s row: `teamside`, `keepstate`, the sound channels,
`missonoverride`, `forcecrouch`, `fall.zvelocity`, the spark angles and scales, `guard.dist.width`, `.height` and
`.depth`, `xaccel`, `zaccel`, five palette and four screen-shake extras, `dizzypoints`, `guardpoints`, `redlife`,
`score`, `p2clsncheck`, `p2clsnrequire`, `down.recover`, `down.recovertime`, `attack.depth`, `unhittabletime`,
`stand.friction`, `crouch.friction`, `ignorereversaldef`), and `sprpriority`, which IKEMEN GO reads as
`p1sprpriority` and the owner accepted (D11). The MUGEN parameters, by when they are ported:

- **Step 1**: `attr`, `hitflag`, `guardflag` (read by the hit check; no guard until step 4), `affectteam` (its
  default; another value is refused by name until Simul, Milestone 2), `ground.type`, `animtype`, `damage` (its hit
  value), `getpower` and `givepower` (their hit values), `numhits`, `pausetime`, `ground.hittime`,
  `ground.slidetime`, `ground.velocity`, `ground.cornerpush.veloff`, `yaccel`, `hitsound`, `id`, `chainid`,
  `nochainid`, `hitonce`, `kill` (stored; it acts with KO, step 3), `priority`, `p1facing`, `p1getp2facing`,
  `p2facing`, `p1sprpriority`, `p2sprpriority` (drawing order: stored, no compared line reads it), `forcestand`,
  `mindist`, `maxdist`, `snap`, `sparkxy` (the spark's place, which `MoveHitVar` keeps; the spark itself waits).
- **Step 2**: `air.type`, `air.animtype`, `fall`, `air.fall`, `fall.animtype`, `fall.xvelocity`, `fall.yvelocity`,
  `fall.recover`, `fall.recovertime`, `fall.damage`, `air.velocity`, `air.hittime`, `air.juggle`, `down.velocity`,
  `down.hittime`, `down.bounce`, `air.cornerpush.veloff`, `down.cornerpush.veloff`, `forcenofall`.
- **Step 3**: `fall.kill` (and `kill` acting).
- **Step 4**: `guard.kill`, `damage`'s guard value, `getpower` and `givepower`'s guard values, `guard.pausetime`,
  `guard.hittime`, `guard.slidetime`, `guard.ctrltime`, `airguard.ctrltime`, `guard.velocity`, `airguard.velocity`,
  `guard.dist`, `guard.cornerpush.veloff`, `airguard.cornerpush.veloff`, `guardsound`.
- **Step 5**: `p1stateno`, `p2stateno`, `p2getp1state`.
- **Refused by name until 1d**: `sparkno` and `guard.sparkno` other than -1 (the spark is an explod: skipped by name,
  listed "remove with Explod (1d)"), `palfx.time`, `.color`, `.add`, `.mul`, `.sinadd`, `.invertall`,
  `envshake.time`, `.ampl`, `.freq`, `.phase`, `fall.envshake.time`, `.ampl`, `.freq`, `.phase`.
- **Never reachable under the pin**: none of MUGEN's. The three IKEMEN GO parameters whose effect the pin turns off
  (`redlife`, `dizzypoints`, `guardpoints`: tick-spec section 10) are refused by the scope check in any case.

The ratchet moves only as these lists say: each step lowers it by what its list ports, named.

## Where the rest falls

- **Two HitDefs on one tick**: step 1, run c (priority and the trade). Two throws at equal priority draw
  `Rand(0, 1)` (`hittableByChar`): throws, 1d.
- **Juggle points**: step 2, with air hits (the first hit on a falling or airborne victim).
- **HitOverride and ReversalDef**: Milestone 2, with the hit resolution family; refused by name until then. Bola's
  one HitOverride is in its item helper's state 9010, which only a helper reaches.
- **Hitpause in what is ported**: step 1 ports the hitpause count down in `Char.tick`, the change of state during a
  hit pause (the persistent counters' reset for a character older than 1.0), and command buffering through it;
  the state runner's and the interpreter's `ignorehitpause` are ported already.
- **The KO's slow motion**: step 3. It changes which frame's keys a tick reads, not what a tick does (tick-spec
  section 10); the harness or the World takes the frames from the T line's frame field, decided in step 3's
  proposal.
- **Red life, dizzy and guard points**: off under the pin; not ported.
- **Hit and guard sounds**: compared as Z events, the hit sound from step 1, the guard sound from step 4. Sparks
  are not compared until Explod (1d).
