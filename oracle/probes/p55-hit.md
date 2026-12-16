# Probe 55 (draft): a clean hit between two characters, in the runtime

**Draft for Milestone 1c step 1, not yet the expectation.** It is written at step 0's stop, for review. The
expectation is fixed, and committed, before any of its runs; until then nothing here is predicted or run. The hit
pass it rests on is `docs/tick-spec.md` section 10.

## What step 1 ports

HitDef as IKEMEN GO stores it, for the parameters of the first list below; Clsn1 baked with the animations; hit
detection (`collisionDetection`'s hit loop, `hitDetectionPlayer`, `hittableByChar`, `hitResultCheck` for a hit with
no guard, no HitOverride and no `p2stateno`); the same tick's `Char.tick` (the change into 5000 or 5010, the hitpause
count down, `MoveContact`'s time and the hit count); the hit's damage through the victim's `computeDamage` and
`lifeAdd`; power; the hit sound (a Z event); the triggers that read the hit (`MoveContact`, `MoveHit`, `HitCount`,
`UniqHitCount`, `HitOver`, `HitShakeOver`, `HitPauseTime`, `GetHitVar` for what step 1 sets); `NotHitBy` and
`HitBy`, with the four by-name skips coming off (vibugen's common 170 and 175, Bola's 170 and 182; the skip list
back to 83); command buffering through a hit pause (`input.pauseonhitpause`, a stop by name today, reached on the
first hit); the change of state during a hit pause (a stop by name today). vibugen's common states 5000, 5001, 5010
and 5011 are written (one line each in the step's proposal, confirmed before writing), and compared ours against
stock.

The damage design's asks (`docs/damage-contract-design.md`, "What step 1c is asked") are kept: the boxes from one
place, constants through the entity, damage a method of the victim, each life change through the entity saying
what it is, whose states an entity runs an argument, targets as IKEMEN GO has them. Step 0's reading adds, on the
victim, what the hit check also touches: its get-hit values (`ghv`), its HitOverride slots, its guard flag and
`autoguard`, `noko`, its state-change flags (`stchtmp`, `acttmp`), its hitpause and `unhittabletime`, its juggle
record (`ghv.targetedBy`), its target lists and the target buffer, `inguarddist`, its state type (changed by
`forcestand`, `forcecrouch` and `autoguard`), its z extent, and, for fast recovery, its command buffer.

## The runs (draft)

The fixture is vghit (probe 18's), which gains, as vgover did, a run picked by a button both players press at the
start. vghit has no stored slice and no test, so nothing stored changes.

- **a. A standing hit** (probe 18's, both arms): P1 attacks once, P2 stands. Predicted exactly: the contact tick,
  P2 in 5000 on it (move type H), P1's hitpause from `pausetime[0] + 1` and its count down, P2's shake time and
  5001 on the tick it reads 0, P2's life (-50) and both powers (+35, +30) on the next tick, `MoveContact` and
  `MoveHit` on P1, the hit sound as a Z event on the contact tick, P2 back in 0 at the end of `ground.hittime`.
  Recorded: positions during the slide (the velocity's decay is the common state's).
- **b. A crouching hit**: P2 holds down; the same predictions with 5010 and 5011.
- **c. Two hits on one tick**: both players attack on the same tick with HitDefs of equal priority and type `Hit`:
  both land (a trade), each player in 5000 on the contact tick. A second pair with priorities 4 and 3: only the
  higher lands, the lower's attacker hit.
- **d. NotHitBy and HitBy**: P2 asserts `NotHitBy` for the attack's attribute over the contact tick: no contact,
  `MoveContact` 0; then a `HitBy` that admits another attribute only: no contact either; then neither: contact.
- **e. LifeAdd's minimum damage**: a LifeAdd of -0.5 under a defence of 100 (vgover's 200 cannot show it): life
  falls by 1, not 0.
- Hitpause through what is already ported: each run's ticks inside the attacker's and the victim's hitpause compare
  the state time not counting, the animation not stepping, physics not applied, and commands buffered as
  `input.pauseonhitpause` says.

Each run: stock, ours and headless on the lines both write; the three forms; a coverage line. X lines: vghit's
HitDef has `sparkno = -1`, so no spark; runs a to d leave no X line uncompared. Labels follow where the deciding
values sit: contact ticks, states and life on the E lines are stock; hitpause, shake time, positions and the
generator are headless.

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
