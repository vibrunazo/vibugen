# Probe 58: the falls, in the runtime (step 1c.2)

Step 1c.2 of Milestone 1c (plan section 11): a hit that knocks the getter off the ground, the fall, the bounce, lying
down and getting up, a trip, a hit on a getter lying down, juggling, and recovering from a fall on the ground and in
the air. It stands on step 1c.1 (probe 55, the clean hit). The KO's fall (`kovelocity`, AssertSpecial's `nokofall`)
stays stopped by name for step 1c.3. Everything here is read, not run, until its results section says otherwise.

## What step 2 ports

- **hitResultCheck's fall arms** (char.go 10792-11716): the getter in the air (air.velocity, air.hittime, air.fall),
  lying down (down.velocity on the ground, down.bounce, down.hittime), the ground arm's y velocity and the fall's
  -0.001 workaround (11165-11174), the down recovery time (11188-11199), and the juggle spend when the getter was or is
  falling (11655-11666). Their stops by name go, each as its arm is ported: a getter in the air, a getter lying down, a
  hit with a fall, a hit with a y velocity, a hit on a falling getter.
- **Char.tick's get-hit change** for lying down (5080), a trip (5070) and the air (5020), and the down hit's offset
  (downHitOffset, read by posUpdate, char.go 9804-9815); the fast recovery from lying down (12655-12671).
- **Char.update's fall mechanics** (12378-12399): hittmp from the fall flag (2 while falling), and on the first tick
  of 5070 and 5100 the fall defence multiplier, the fall count, and from the second fall into 5100 the down recovery
  time halved and, at 10 or less, a NotHitBy of 180 ticks.
- **actionRun**: the fall time counted while falling (12097-12099), the down recovery time counted in 5110 (12144),
  and the change from 5110 to 5120 once it is over (12021-12023); 140's change out at its animation's end stays as it is.
- **Controllers**: HitFallVel, HitFallDamage, HitFallSet (bytecode.go, each with its port-map row); FallEnvShake is an
  EnvShake (refused until 1d): skipped by name in vibugen's common states, as MakeDust is.
- **Triggers**: HitFall, CanRecover (char.go 5333), and the GetHitVar fields the fall states read (fall, fall.yvel,
  fall.xvel, fall.recover, fall.recovertime, fall.damage, fall.kill, yaccel, down.recover, down.recovertime,
  fallcount).

## Readers of each value the fall arms write

The rule (docs/port-map.md): each value a ported function writes, with its IKEMEN GO readers, each ported, stopped by
name, or listed.

| Value | Read by (IKEMEN GO) | Here |
|---|---|---|
| ghv.fallflag | hittmp (Char.update 12378), the juggle spend (11657), gethitAnimtype, actionRun's fall time and its clear, HitFall, GetHitVar(fall), 5000/5001/5010/5011's branch to 5030, prevfallflag (actionFinish) | ported |
| ghv.yvel, xvel, zvel | Char.tick's get-hit change (5080 against 5030 by yvel, downHitOffset), HitVelSet, GetHitVar(yvel, xvel) | ported |
| ghv.yaccel | VelAdd in 5030, 5035, 5040, 5050, 5071, 5200 (GetHitVar(yaccel)) | ported |
| ghv.fall_xvelocity, fall_yvelocity, fall_zvelocity | HitFallVel (5101's bounce), 5100's branch on fall.yvel, GetHitVar | ported |
| ghv.fall_recover, fall_recovertime | CanRecover (with fallTime) | ported |
| ghv.fall_damage, fall_kill | HitFallDamage (5100, 5110) | ported |
| ghv.fall_envshake_* | FallEnvShake (5100, 5110) | stopped: skipped by name (EnvShake, 1d) |
| ghv.down_recover, down_recovertime | Char.tick's fast recovery, actionRun's count in 5110 and the change to 5120, the fall mechanics' halving | ported |
| ghv.airanimtype, fall_animtype | gethitAnimtype, GetHitVar(animtype), the get-hit states' animation | ported |
| ghv.hittime, ctrltime (the air's and the down's) | HitOver, actionRun's count, GetHitVar | ported |
| ghv.fallcount | Char.update's halving, GetHitVar(fallcount) | ported |
| fallDefenseMul | finalDefense (Char.update 12424-12428) | ported |
| fallTime | CanRecover, GetHitVar(falltime is not a field: FallTime is IKEMEN GO's own trigger, refused) | ported |
| downHitOffset | posUpdate (9804-9815) | ported |
| the hitby slot 0 the halving sets | hittableByChar's NotHitBy check | ported |
| the juggle record (targetedBy's points) | the juggle check in hitDetectionPlayer (13510-13516) | ported |

## vibugen's common states 5020 to 5210

New states in `common/vibugen-common.cns`, written to behave as IKEMEN GO's do, from these lines (not a line-by-line
conversion of `common1.cns.zss`). ForceFeedback has no effect in a game and is left out; FallEnvShake, Explod and
GameMakeAnim are skipped by name until they are ported; PalFX in 5201 and 5210 is skipped by name too (a colour flash,
no character logic reads it).

- **5020, air get-hit shaking**: type A, move type H, physics N, velocity 0. The animation by air type (5000 for high,
  5010 for low, plus the animation type, as 5000 does). When the shake is over, to 5030.
- **5030, air get-hit knocked away**: type A, H, N. On time 0 HitVelSet x and y, then each tick the y velocity gains
  GetHitVar(yaccel). The animation 5030 if it is not already a get-hit one and the character has 5030. When the hit
  time is over, or on landing (y velocity down and y at or below movement.air.gethit.groundlevel), to 5050 with a fall,
  else 5040; when the animation ends, to 5035.
- **5035, air get-hit transition**: type A, H, N. The animation 5035 on time 0 when the character has it (and not a
  5051-5059 or 5090 one); y velocity gains yaccel after time 0. To 5050 with a fall or 5040 without when the hit time is
  over, the animation ends, it lands, or on time 0 its animation is not 5035.
- **5040, air get-hit recovering**: type A, H, N. Dead: to 5050. The animation 5040 when the last ended (or on time 0
  from another than 5035). When the hit time is over, control and move type I. yaccel after time 0. On landing at y 0,
  to 52.
- **5050, air get-hit falling**: type A, H, N. The animation 5050 (unless already falling), then, once, the next
  animation of the fall (anim + 10) when the y velocity passes the threshold and the character has it. yaccel after
  time 0. Alive, able to recover (CanRecover) and pressing recovery: on the way down within the ground-recover
  threshold, to 5200; with the y velocity above the air-recover threshold, to 5210. On landing (y at or below 0 for a
  5051-5069 animation, else the ground level), to 5100.
- **5070, tripped shaking**: type A, H, N, velocity 0. The animation 5070. When the shake is over, to 5071.
- **5071, tripped knocked away**: type A, H, N. On time 0 HitVelSet x and y, then yaccel. On landing at the trip's
  ground level, to 5110.
- **5080, downed get-hit shaking**: type L, H, N, velocity 0. On time 0 the animation is chosen in sysvar(2): 5080 with
  no y velocity, 5090 with one (5030 when the character lacks 5090), the lying animation's variant kept. When the shake
  is over: no y velocity, to 5081; else to 5030.
- **5081, downed get-hit knocked back**: type L, H, physics C. On time 0 HitVelSet x and sysvar(0) 1. When the hit
  time is over, x velocity 0 and to 5110.
- **5100, downed hitting the ground**: type L, H, N. On time 0 (a character before MUGEN 1.0 with no fall y velocity
  and an x velocity above 1 is slowed to 1) FallEnvShake, sysvar(1) the y velocity's floor, the animation 5100 (its
  variant kept), y 0, y velocity 0, x velocity times 0.75; with no fall y velocity, to 5110. On time 1 the ground
  effect (an explod and a sound: skipped by name until Explod, the sound played); on time 3 HitFallDamage. PosFreeze.
  When the animation ends, to 5101.
- **5101, downed bouncing**: type L, H, N. On time 0 the animation 5160 (variant kept), HitFallVel, y at
  movement.down.bounce.offset y and x moved by its x; then the bounce's yaccel. On landing at the bounce's ground
  level, to 5110.
- **5110, downed lying**: type L, H, N. On time 0 FallEnvShake, the animation 5170 or 5110 (variant kept),
  HitFallDamage, y 0, sysvar(1) the y velocity's floor when there is a fall y velocity, the ground effect unless
  sysvar(0), y velocity 0; the lying animation once the last ends; dead, to 5150; sysvar(0) 0 on time 0; x velocity
  times 0.85, 0 under movement.down.friction.threshold. (The change to 5120 is the engine's: actionRun.)
- **5120, getting up**: type L, move type I, N. On time 0 the animation 5120 (variant kept), x velocity 0. NotHitBy
  SCA for 1 tick each tick. When the animation ends: HitFallSet 1, NotHitBy of throws for 12 ticks and SCA (value2)
  for 3, and to 0 with control.
- **5150, lying defeated**: type L, H, N. Left out: it belongs to the KO (step 1c.3); entering it stops by name.
- **5200, recovering on the ground, still falling**: type A, H, N. The animation 5050 when 5035 ends; yaccel after time
  0; on landing at movement.air.gethit.groundrecover.groundlevel, SelfState 5201.
- **5201, recovering on the ground**: type A, H, physics A, animation 5200. On time 0 turn to P2 when it is behind (by
  more than 5 in 240p units), the velocity of velocity.air.gethit.groundrecover, y 0, PalFX (skipped), the dust explod
  (skipped). NotHitBy SCA for 1 tick each tick. (Physics A lands it in 52.)
- **5210, recovering in the air**: type A, move type I, N, animation 5210, no control. On time 0 PalFX (skipped),
  PosFreeze, turn to P2 when behind (by more than 20), NotHitBy SCA for 15; PosFreeze through time 3 for a MUGEN 1.0
  character; on time 4 the velocity times velocity.air.gethit.airrecover.mul, plus its add (for a character before
  MUGEN 1.0, a y velocity above 0 halved, then -2 more above -3, -1 more above -2), plus up, down, forward or back by
  the keys held; on time 20 control; from time 4 on, movement.air.gethit.airrecover.yaccel each tick; landing (y
  velocity down, y at or below 0) in 52 with control.

Each state any run reaches is compared against IKEMEN GO's own common state in IKEMEN GO, as probe 57 did: the same
run in stock and in the headless build with vibugen's common states, their T and E lines equal (a state not reached is
listed).

## The fixture and the runs

`vgfall` (new, MUGEN 1.0, written for vibugen): vghit's body and art (`clean.sff`, `clean.snd` as `art.go` writes them),
the actions the fall states use (5030, 5035, 5040, 5050, 5060, 5070, 5080, 5081, 5090, 5100, 5101, 5110, 5120, 5160,
5170, 5200, 5210, each with a set length), a `recovery` command (x, held), [Data] and [Movement] constants given
explicitly (airjuggle 15, liedown.time 60, the gethit, bounce and recover constants), and a run picked by a button
both players press in the intro as vghit's. Each run: stock against headless with vibugen's common states on the T
and E lines, the three forms of the runtime against the headless trace.

- **a. A fall**: P1's hit of `ground.velocity = -3, -6`, `fall = 1`, `fall.recover = 0` on a standing P2. Expected: the
  contact on the attack's first tick; P2 in 5000 (standing, its shake), then 5030 (the y velocity), 5050 (the fall),
  5100 on landing, 5101 (the bounce: fall.yvelocity -4.5), 5110, 5120 once the down recovery time (60) has counted out
  in 5110, then 0 with control. Life 950, fall damage 0. hittmp 2 while falling: the first run to read hittmp in move
  type H (its `-` hit flag in run g).
- **b. A juggle**: three hits of `juggle = 6` on P2, the first launching (as run a), the next two while it falls.
  Expected: the first spends 6 (falling after the hit: 9 left), the second 6 (3 left), the third is refused: 6 above 3,
  and P1 holds P2 as a target (the MUGEN rule, char.go 13510-13516). P1's juggle cost back to 0 after each spending hit.
- **c. A trip**: `ground.type = trip` on a standing P2: 5070, 5071, 5110 on landing at the trip's ground level, 5120,
  0. Char.update's fall mechanics on 5070's first tick: the fall defence multiplier (fall.defence_up 50: 1.5) and the
  fall count 1.
- **d. A down hit**: P2 lying in 5110 (after run a's fall) is hit by `hitflag = MAFD`, `down.velocity = -2, 0`:
  Char.tick's change to 5080, then 5081 (no y velocity), 5110 again, 5120, 0. Its damage read with the fall defence
  multiplier set by the first fall (the first run to read a multiplier other than 1 in a trace, after run i's
  DefenceMulSet).
- **e. Recovery on the ground**: a low fall (`ground.velocity = -2, -3`, `air.hittime = 40`, `fall.recover = 1`,
  `fall.recovertime = 4`); P2 holds x from 205: 5030 holds until it lands (the hit time outlasts the flight), 5050 on
  that tick, whose recovery comes first (falling, within the ground-recover threshold): 5200, 5201, 52, 0.
- **f. Recovery in the air**: a high fall (`ground.velocity = -2, -8`, `air.hittime = 3`: out of 5030 while still
  rising); P2 holds x: 5210 once the y velocity passes the air-recover threshold (-1) after the recover time (4), then
  52 on landing.
- **g. A hit on a falling getter**: during run a's fall (5050), P1 hits again with `fall = 0` and `hitflag = MAF-`:
  the hit lands (the fall flag kept: falling before the hit, the juggle spent), P2 to 5020 then 5030 and the fall
  again; and a `hitflag = MA` HitDef (no F) on the falling P2 misses (hittmp 2).

Which run reads what was left unchecked: hittmp in move type H, run g (its `-` and F hit flags) and a (the value 2);
atktmp from the move type, run b (a move type A with a HitDef against a getter in move type H); the branches only a
y velocity reaches (5030, 5051/5052, an airborne StateTypeSet), runs a, e and f; DefenceMulSet's multiplier already run
i; the fall defence multiplier, run d.

## The cases

hitResultCheck's fall arms and Char.update's fall mechanics against IKEMEN GO's own functions (copied verbatim, as
step 1's): the hit cases' stops `fall`, `yvel`, `air` and `lying` go, each as its arm is ported, their draws kept
with the arm counts reported; a new char-case kind for Char.update's fall mechanics (5070 and 5100 on time 1, fall
counts 0 to 3, down recovery times around 10, the AssertSpecial flags at their defaults).

## Results

**First runs, 2026-12-20, after 86ce604.** Stock and the headless build with vibugen's common states write the same T
and E lines on every run but for the E line's explod count: IKEMEN GO's 5100 and 5201 make an explod (the ground
effect, the dust), which vibugen's skip until Explod (1d); NumExplod is not in the backend, so a character reading it is
refused by name. Held as predicted: run a (5000, 5030, 5050, 5100, 5101, 5110, 5120 after 60 ticks in 5110, 0; life
950), run b (the hits of 200 and 220 land, the third on 240 is refused: P2 stays in 5030), run d (5080 on 283, 5081,
5110, 5120, 0; the down hit's damage 33, the 50 read through the fall defence multiplier of 1.5 the first fall set on
5100's first tick), run f (5050 on 215, out of 5030 on its hit time of 3; 5210 on 226; 52 on 265), run g (no F and
"-" miss on 234 and 236, "+" lands on 238: 5020 on 239; life 900). Run e: the change through 5050 and 5200 to 5201
happens within the tick of landing (250), then 52 on 266. Runs e and f end in 52 and never reach 0: vgfall has no
landing animation (action 47), so 52's animation never ends; the page predicted 0 for e.

**What failed first: the fixture gave five HitDefs a key twice.** The lines every attack state shares hold
`ground.type = high`, `ground.velocity = -3, -6` and `air.velocity = -3, -6`, and five states added their own value
of one of them after it; IKEMEN GO keeps a parameter's first occurrence. So run c's 320 was no trip (P2 went through
5000, 5030, 5040, 52 as an ordinary hit with a y velocity), and runs b (310's air velocity), e and f (340's and 350's
ground velocity) and g (360 to 362's air velocity) ran with the shared velocities instead of their own: run e's low
hop and run f's high one were not what the page describes, though their states came out as predicted. The fixture is
corrected (each HitDef gives each key once, the state's own value) and committed before runs b, c, e, f and g run
again; runs a and d are unchanged.
