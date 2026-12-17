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
with every gate of the getter open), each run through IKEMEN GO's own `hitDetectionPlayer` (copied verbatim up to the
hit's result, `runtimes/godot/harness/oracle/ikemen_hit.go`) and the runtime's, in collisionDetection's order, up to the
first hit reached; compared: the attacker reached, the generator's state, and each player's guard distance and
`atktmp`. 0 of 15,000 differ (3,084 reach a hit). Each plant below makes one rule of the runtime's wrong; the count is
the cases that then differ:

| Plant | Cases that differ |
|---|---|
| hitflag H read as L | 137 |
| hitflag F at hittmp 3, not 2 | 56 |
| hitflag - at hittmp above 1 | 51 |
| hitflag + without the guard states | 24 |
| hitonce above 0, not at least 0 | 1,644 |
| chainid from 1, not 0 | 36 |
| nochainid without the attacker's id | 75 |
| priority: the lower loses at equal priority too | 601 |
| priority type: Miss not giving way | 173 |
| NotHitBy: both attribute parts needed | 97 |
| HitBy: either attribute part enough | 110 |
| HitBy: the stacked slots alone | 12 |
| affectteam: the team comparison inverted | 5,492 |
| juggle points: less than, not at most | 44 |
| unhittable from 2, not 1 | 89 |
| guard distance: at most, not under | 48 |
| an attacker's HitDef hits a target twice | 102 |
| a MUGEN attacker's SCA from the HitDef, not its state type | 47 |
| the IKEMEN GO juggle rule at hittmp 3 | 5 (thin) |
| the trade's draw reversed | 30 |
| sortedOrder by id alone | 3 (thin: it shows only in a guard distance set before the first hit stops the run) |
| countercheck's atktmp at least 1 | 0: **equivalent**: it differs only for an attacker whose atktmp is 0, which detection skips before |

Inputs by arm (what the cases give each check, counted over the 30,000 players of the 15,000 cases; the oracle prints
them on each run): attacks P1=false 2364, attacks P1=true 12636, attacks P2=false 6127, attacks P2=true 8873, chainid
set=false 22396, chainid set=true 7604, hitby not=false 11407, hitby not=true 11232, hitdeftarget=true 3728, hitflag
+=false 24967, hitflag +=true 5033, hitflag -=false 25075, hitflag -=true 4925, hitflag A=false 7533, hitflag A=true
22467, hitflag D=false 7377, hitflag D=true 22623, hitflag F=false 7379, hitflag F=true 22621, hitflag H=false 7454,
hitflag H=true 22546, hitflag L=false 7594, hitflag L=true 22406, hitonce=-1 6255, hitonce=0 12137, hitonce=1 11608,
ikemen=false 24917, ikemen=true 5083, nochainid set=false 22445, nochainid set=true 7555, prioritytype=0 9941,
prioritytype=1 10057, prioritytype=2 10002, statetype=A 5938, statetype=C 6051, statetype=L 5926, statetype=S 12085,
target=true 4989, throw=false 24555, throw=true 5445, unhittable=0 22497, unhittable=1 3745, unhittable=2 3758.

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
