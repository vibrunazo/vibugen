# Probe 39: the movement mechanics, in IKEMEN GO and in the runtime's three forms

Milestone 1b step 3, reordered (the turn and P2 moved in from step 5). No traced fixture so far gives a player control,
lets the engine's own keys change its state, or moves it under physics S, C or A: the runtime stops by name on each
(`actionRun`'s guard flag and keys, `commandUpdate`'s automatic turn, `posUpdate`'s physics). This probe makes them
happen and records what IKEMEN GO does, in two parts, each one commit:
- **Part 1, the movement mechanics.** The automatic turn and P2 (`CharList.enemyNear` through one candidates
  function, `Char.p2`, `rdDistX`, `shouldFaceP2`, `autoTurn`, and the turn in `changeStateEx`); the guard flag; the
  hard-coded keys (`actionPrepare`); `posUpdate`'s physics S, C and A and the landing into state 52; and PosSet, which
  the landing's state uses.
- **Part 2 ("3b").** The triggers Pos x and y, Vel y, P2Dist x and y, P2BodyDist x and y, the size constants, StateType,
  MoveType, Ctrl, PrevStateNo, Power, Facing, ID, GameTime, P2StateType, P2MoveType, P2StateNo and the enemynear
  redirect; the controllers PosAdd, VelAdd, VelMul, CtrlSet, StateTypeSet, Turn, PowerAdd, PowerSet, Gravity,
  PosFreeze and SelfState; the Statedef's `poweradd` and `facep2`; ChangeState's and SelfState's `ctrl`.

Left out, each named: PlayerPush, Width and SprPriority (and the Statedef's `sprpriority`), whose effects show only
once push, the screen bounds and drawing order are ported (step 6); the Statedef's `juggle`, which only hits read (1c);
Random, until the generator is checked (plan 1b, ruling 3); the input buffers' reset after the round (`inputWait`, step
7); the guard start (state 120), which needs an attack in guard distance (1c).

## Set-up

`tests/synthetic-fixtures/vgphys` is a character of vibugen's with no sprite file and no collision box: the two players
walk through each other, and nothing pushes them. Its constants are vgmove's (walk 2.4 forward and -2.2 back, jump
-8.4, air jump -8.1 at a height of 35 or more, one air jump, yaccel 0.44, stand friction 0.85, crouch friction 0.82;
size ground back 15 and front 16, air back and front 12, height 60). Its movement states are its own, minimal,
numbered as the states the engine's keys and landing go to; they are a fixture's, not a draft of vibugen's common
states (step 4):

| State | Type, physics | Anim | Ctrl | What its rows do |
|---|---|---|---|---|
| 0 | S, S | 0 | 1 | back to anim 0 after a turn (`anim = 5 && animtime = 0`) |
| 20 | S, S | 20 | 1 | VelSet x walk.fwd while `holdfwd`, walk.back while `holdback`; anim 20 after a turn |
| 10 | C, C | 10 (2 ticks) | 0 | a slide: VelSet x = 3 at time 0; to 11 at `animtime = 0` |
| 11 | C, C | 11 | 1 | nothing |
| 12 | S, S | 12 (2 ticks) | 0 | to 0 at `animtime = 0` |
| 40 | S, S | 40 (3 ticks) | 0 | at `animtime = 0`: VelSet (0, jump.y), to 50 |
| 45 | A, A | 41 | 0 | at time 0: VelSet y = -8.1, to 50 |
| 50 | A, A | 41 | 1 | nothing |
| 52 | S, S | 47 (2 ticks) | 0 | at time 0: VelSet y = 0, PosSet y = 0; to 0 at `animtime = 0` |
| 1000 | S, N | 0 | | the set-up: var(0) = 1, to 0 (entered from state -1 at round state 2, once) |
| 2000 | S, N | 0 | | part 2: one controller at each of its times (below) |
| 2001 | S, S | 0 | | part 2: `poweradd = 100`, `facep2 = 1`; to 0 with ctrl 1 at time 10 |

Its other actions: 5 and 6 (the turn, 1 tick). State -3 records, each tick from tick 141, `command = "holdfwd"` in
var(44) and `command = "holdback"` in var(45) (part 1), and part 2's triggers in fvar(20) to fvar(29) and var(30) to
var(43). State -2 counts the ticks from the set-up in var(1); at var(1) = 220 (tick 360) state -1 sends P1 only into
state 2000 with ChangeState's `ctrl = 0`.

`p39.input`: P1 holds right (`R`) on ticks 150 to 229, down (`D`) on 250 to 269, and presses up (`U`) on 290 and on 298.
P2 has no input. The command, from the repository's root (stock: leave out `VG_ENGINE`):

```bash
VG_CHARS=tests/synthetic-fixtures/vgphys VG_ENGINE=spikes/s2/headless/headless.exe \
  bash oracle/run.sh <release> <run folder> oracle/probes/p39.input <out folder> \
  -p1 vgphys/vgphys.def -p2 vgphys/vgphys.def \
  -vgvars "f20,f21,f22,f23,f24,f25,f26,f27,f28,f29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45"
```

## Expected, written before the run

Read in IKEMEN GO's source at v1.0.0, `char.go`: `CharList.commandUpdate` 13236-13319, `autoTurn` 6490-6504,
`updateFBFlip` 6508-6531, `shouldFaceP2` 6534-6559, `p2` 5136-5146, `CharList.enemyNear` 14247-14340, `isEnemyOf`
5178-, `rdDistX` 9089-9101, `distX` 8977-8995, `bodyDistX` 9021-9050, `bodyDistY` 9052-9071, `sizeToBox` 10185-10200,
`getClsn` 10211-, the size boxes' reading 4060-4078, `actionPrepare` 11717-11835, `actionRun` 11922-12192 (the guard
flag 11959-11967, the sizes 12010-12026, the landing 12037-12041), `posUpdate` 9793-9867, `gravity` 9699-9701, the
frictions 9703-9715, `changeStateEx` 6727-6756, `addX` 7509-7511, `setPower` 8796-8806, `powerAdd` 8809-8816;
`bytecode.go`: `posAdd.Run` 5822-, `velMul.Run` 5906-, `turn.Run` 9665-9679, `powerSet.Run` 10162-, `posFreeze.Run`
10271-10287, `stateDef.Run` 4891-4942; `system.go`: `gameTime` 1806-1818, `globalTick` 3180-3191; `input.go`'s
InputBuffer (counts). The model (`p39-model.py`, beside this page) runs this reading tick by tick, in float32 rounded
after each operation, and gives every value below.

**Part 1.**
1. **The set-up (tick 140).** Both players enter state 1000 from state -1 (its Statedef's anim sets the clock), then
   state 0 at once, with control.
2. **Walking (150).** The hard-coded walk key (`Fb > 0` with control in a standing state) changes P1 to state 20 in
   `actionPrepare`; state 20 runs in that tick's turn: VelSet 2.4, the position moves by it, stand friction makes the
   velocity 2.04. World x on tick 150 + k is -70 + 2.4 (k + 1), in float32.
3. **The turn (209).** After tick 208 P1 is at x 71.6, past P2 at 70. In tick 209's `commandUpdate`, before its input,
   P1 (state 20, control) turns: `shouldFaceP2` finds P2, the one enemy, `rdDistX` = 1 x (70 - 71.6) < 0, so
   `autoTurn` changes its anim to 5 (standing) and flips its facing and its x velocity. `updateFBFlip` then makes back
   the right key, so the input update reads R as back: **`holdfwd` reads 0 and `holdback` 1 from tick 209** (they read
   1 and 0 on ticks 150 to 208). P2 turns in the same `commandUpdate`: facing -1, `rdDistX` = -1 x (71.6 - 70) < 0. On
   tick 209: P1 state 20, anim 5, facing -1, x 73.8 (state 20's VelSet back, -2.2, moved along facing -1), x velocity
   -1.87; P2 state 0, anim 5, facing 1. On tick 210 each is back on its own anim (P1 20, P2 0): anim 5's one tick is
   over (`animtime = 0`).
4. **Walking back and the brake (209 to 233).** Still in state 20 (the walk key holds: `Fb > 0` is false, `Bb > 0`
   true), P1 moves on at 2.2 a tick, backing away. On 230, nothing held, the brake changes it to state 0, which has no
   VelSet: stand friction slows it (x velocity -1.5895 on 230, -1.1484 on 232) until it is under 1 in size, where
   `posUpdate` sets it to 0 (tick 233: the threshold is 1 / `originLs`, `originLs` being the local scale times 320 over
   the game's width, 320 for this stage's 4:3: read, not run).
5. **Crouching (250 to 272).** The down key sets x velocity 0 and changes P1 to state 10, whose slide sets 3: crouch
   friction slows it (2.46 on 250, never set to 0: physics C has no threshold). Anim 10's two ticks over, state 11 on
   252. On 270, down released, the key changes P1 to state 12, and on 272 to state 0.
6. **The jump and the air jump (290 to 341).** Up changes P1 to state 40 on 290; on 293 (`animtime = 0`) state 40 sets
   (0, -8.4) and changes to 50, which runs at once: y -8.4, y velocity -7.96 after gravity. On 298 up is pressed again
   (`Ub = 1`), with y -37.6, at or above the air jump's height: the air jump key changes P1 to state 45, which sets y
   velocity -8.1 and changes to 50: y -45.7. On tick 339 y passes the ground (1.04) with the velocity downward: after
   `posUpdate` the engine changes P1 to state 52, which runs at once (`minus` is 0 there): y 0, y velocity 0. On 341,
   state 0.
7. **The guard flag** is set on each tick P1 holds back with control in a standing state (209 to 229); with no enemy
   attacking, `inguarddist` is false and nothing goes to state 120. Nothing in this trace shows the flag: read only.
8. **P2 stands** in state 0 throughout, turning once (209).

| Tick | P | State | Type | Anim | Facing | Ctrl | x | y | vel x | vel y | holdfwd | holdback |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 150 | P1 | 20 | S | 20 | 1 | 1 | -67.5999985 | 0 | 2.0400002 | 0 | 1 | 0 |
| 208 | P1 | 20 | S | 20 | 1 | 1 | 71.6000366 | 0 | 2.0400002 | 0 | 1 | 0 |
| 209 | P1 | 20 | S | 5 | -1 | 1 | 73.8000336 | 0 | -1.87000012 | 0 | 0 | 1 |
| 209 | P2 | 0 | S | 5 | 1 | 1 | 70 | 0 | 0 | 0 | 0 | 0 |
| 210 | P1 | 20 | S | 20 | -1 | 1 | 76.0000305 | 0 | -1.87000012 | 0 | 0 | 1 |
| 210 | P2 | 0 | S | 0 | 1 | 1 | 70 | 0 | 0 | 0 | 0 | 0 |
| 230 | P1 | 0 | S | 0 | -1 | 1 | 119.669975 | 0 | -1.58950019 | 0 | 0 | 0 |
| 232 | P1 | 0 | S | 0 | -1 | 1 | 122.61055 | 0 | -1.1484139 | 0 | 0 | 0 |
| 233 | P1 | 0 | S | 0 | -1 | 1 | 123.758965 | 0 | 0 | 0 | 0 | 0 |
| 250 | P1 | 10 | C | 10 | -1 | 0 | 120.758965 | 0 | 2.46000004 | 0 | 0 | 0 |
| 252 | P1 | 11 | C | 11 | -1 | 1 | 116.281769 | 0 | 1.65410399 | 0 | 0 | 0 |
| 270 | P1 | 12 | S | 12 | -1 | 0 | 107.350479 | 0 | 0 | 0 | 0 | 0 |
| 272 | P1 | 0 | S | 0 | -1 | 1 | 107.350479 | 0 | 0 | 0 | 0 | 0 |
| 290 | P1 | 40 | S | 40 | -1 | 0 | 107.350479 | 0 | 0 | 0 | 0 | 0 |
| 293 | P1 | 50 | A | 41 | -1 | 1 | 107.350479 | -8.39999962 | 0 | -7.95999956 | 0 | 0 |
| 297 | P1 | 50 | A | 41 | -1 | 1 | 107.350479 | -37.5999985 | 0 | -6.19999933 | 0 | 0 |
| 298 | P1 | 50 | A | 41 | -1 | 1 | 107.350479 | -45.6999969 | 0 | -7.66000032 | 0 | 0 |
| 338 | P1 | 50 | A | 41 | -1 | 1 | 107.350479 | -8.89997482 | 0 | 9.93999958 | 0 | 0 |
| 339 | P1 | 52 | S | 47 | -1 | 0 | 107.350479 | 0 | 0 | 0 | 0 | 0 |
| 341 | P1 | 0 | S | 0 | -1 | 1 | 107.350479 | 0 | 0 | 0 | 0 | 0 |

**Part 2** (P1 from tick 360; state 2000's time t is tick 360 + t; each record is read in state -3, so it shows the tick
before's work):
- t 0: PosAdd x 10 moves P1 10 along its facing (`addX`: x -10), VelAdd x 1; physics N, so x moves 1 a tick backward
  along facing -1. t 3: VelMul x 0.5. t 6: CtrlSet 1; t 8: CtrlSet 0 (Ctrl reads 1 on ticks 367 and 368).
- t 9: StateTypeSet A, A: StateType reads A and MoveType A from 370; the size box is the air box from then on, so
  P2BodyDist x changes (-10.6495 to -7.1495).
- t 12: Turn: facing 1 and x velocity -0.5, so P1 keeps moving left; Facing reads 1 from 373; P2Dist x, `rdDistX`,
  changes sign (P2 now behind).
- t 15: PowerAdd 500, t 18: PowerSet 1200 (Power reads 500 from 376, 1200 from 379; both within 0 and the power max,
  3000).
- t 21: Gravity adds yaccel to y velocity (0.44); physics N adds no more, so y moves 0.44 a tick until t 24 sets y
  velocity and y back to 0 (Pos y reads 0.88 on 382).
- t 27 to 29: PosFreeze holds x (82.3504791 on 386 to 389); its flag clears in each tick's `actionPrepare`.
- t 33 (tick 393): SelfState 2001 with ctrl 1. State 2001's Statedef adds 100 power (1300) and, P2 being behind, turns
  P1 to face it (`facep2`: facing -1, the velocity flipped, then stopped by stand friction). PrevStateNo reads 2000
  from 394. On t 10 of 2001 (tick 403) ChangeState 0 with ctrl 1 (PrevStateNo 2001 from 404).
- On every tick from 141: ID 56 (P1), GameTime the tick (`matchTime`, counted in `globalTick` at the end of each tick:
  the stored traces' T lines give 140 after tick 139), the size constants 1, 16 and 60, P2StateType S, P2MoveType I,
  P2StateNo and enemynear's state P2's (0), P2Dist y P1's height above P2.

| Tick | State | Type | Ctrl | Facing | x | y | vel x | Power | S C A | MoveType I | Ctrl rec | PrevStateNo | Power rec | Facing rec | P2Dist x | P2BodyDist x |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 361 | 2000 | S | 0 | -1 | 95.3504791 | 0 | 1 | 0 | 1 0 0 | 1 | 0 | 0 | 0 | -1 | 26.3504791 | -5.64952087 |
| 367 | 2000 | S | 1 | -1 | 91.8504791 | 0 | 0.5 | 0 | 1 0 0 | 1 | 1 | 0 | 0 | -1 | 22.3504791 | -9.64952087 |
| 370 | 2000 | A | 0 | -1 | 90.3504791 | 0 | 0.5 | 0 | 0 0 1 | 0 | 0 | 0 | 0 | -1 | 20.8504791 | -7.14952087 |
| 373 | 2000 | A | 0 | 1 | 88.8504791 | 0 | -0.5 | 0 | 0 0 1 | 0 | 0 | 0 | 0 | 1 | -19.3504791 | -15.3504791 |
| 376 | 2000 | A | 0 | 1 | 87.3504791 | 0 | -0.5 | 500 | 0 0 1 | 0 | 0 | 0 | 500 | 1 | -17.8504791 | -13.8504791 |
| 379 | 2000 | A | 0 | 1 | 85.8504791 | 0 | -0.5 | 1200 | 0 0 1 | 0 | 0 | 0 | 1200 | 1 | -16.3504791 | -12.3504791 |
| 382 | 2000 | A | 0 | 1 | 84.3504791 | 0.879999995 | -0.5 | 1200 | 0 0 1 | 0 | 0 | 0 | 1200 | 1 | -14.8504791 | -10.8504791 |
| 389 | 2000 | A | 0 | 1 | 82.3504791 | 0 | -0.5 | 1200 | 0 0 1 | 0 | 0 | 0 | 1200 | 1 | -12.3504791 | -8.35047913 |
| 393 | 2001 | S | 1 | -1 | 80.3504791 | 0 | 0 | 1300 | 0 0 1 | 0 | 0 | 0 | 1200 | 1 | -10.8504791 | -6.85047913 |
| 394 | 2001 | S | 1 | -1 | 80.3504791 | 0 | 0 | 1300 | 1 0 0 | 1 | 1 | 2000 | 1300 | -1 | 10.3504791 | -21.6495209 |
| 404 | 0 | S | 1 | -1 | 80.3504791 | 0 | 0 | 1300 | 1 0 0 | 1 | 1 | 2001 | 1300 | -1 | 10.3504791 | -21.6495209 |

The rows not shown follow the model; the runtime test compares every tick.

**Both engines** should write the same `T`, `E`, `P` and `V` lines.

**The runtime.** Each form, run from tick 139 of the stored slice with the replay's keys:
- part 1's commit should equal the slice on ticks 140 to 359, every value but part 2's records (var(30) to var(43),
  fvar(20) to fvar(29)), which its comparison leaves out with their rows (and state -1's change into 2000, and states
  2000 and 2001, whose controllers and Statedef parameters part 2 ports);
- part 2's commit should equal it on ticks 140 to 419, every value.

**Read only, not run here:** the guard start (state 120) and `inguarddist`, which need an attack; the turn's tie
breaker on z (z is off: `zmin` equals `zmax`); `enemyNear` among several enemies (the 30 added behind changes only their
order); the automatic turn in state 11 and in 52 at `animtime = 0` (P1 is never behind P2 there); the walk key with
back and forward both held, and `prevNoStandGuard`; the turn in a pause.

## Results

Run on 2026-12-11, after the expectations above were committed (1edf705).

**Two expectations were wrong**, both of part 2, both in what the page read:
- **Pos x is relative to the camera.** `OC_pos_x` gives the position minus the camera's x (`bytecode.go` 2308), and the
  camera follows P1 from tick 226. The camera is step 6's port, so part 2 leaves Pos x out of its comparison until
  then. The model now checks that record against world x minus the trace's camera x; PosSet's x reads the camera
  too (`posSet.Run`, 5797), which is why the first commit ports PosSet's y and z only.
- **P2BodyDist y is P2Dist y** for a character without `ikemenversion` (`p2BodyDistY`, `char.go` 9137-9145: "In Mugen,
  P2BodyDist Y simply does the same as P2Dist Y"). The page read `bodyDistY`, which only an IKEMEN GO character
  reaches. Elecbyte's documentation says the same ("the difference in the heights of the players' Y-axes").

The model (`p39-model.py`) now carries both corrections, each marked "after the run".

**IKEMEN GO.** Every other value as expected:
- **Stock and the headless build** (pins `8f54e35f07849694` headless, `bc1fe49a1fd4a837` stock, before probe 40 changed the fixture; the stored slice is re-cut at `6da9800db152bd17`, its lines the same) write the same 2,100
  `T`, `E`, `P` and `V` lines.
- **The model**: the headless trace's `E` and `W` values (state, type, velocities, animation, element, control,
  facing, position) and its 26 `V` values per player equal the model's on every tick from 140 to 419: 20,108 values
  compared, 0 differ. The turn comes on tick 209 for both players, `holdfwd` and `holdback` swap on it with right still
  held, stand friction stops P1 on 233 (so the game width under the pin is 320, as read), crouch friction never stops
  the slide, the air jump comes on 298 and the landing on 339 with state 52 run at once.

The slice the runtime is compared against is `traces/p39-tev.trace`: every tick's `T`, `E` and `V` lines, which the
replay of the keys needs from tick 0, and from tick 139 on every line.

**The runtime, part 1** (`compiler/backend-godot`, `TestPhysProbe`, the first commit of step 3): run from tick 139 with
the replay's keys, part 2's 42 rows and Statedefs left out, and its variables. The plain, the fallback and the
interpreter form each equal the slice on every value they compare on ticks 140 to 359: E 5,280, V 880 and W 2,634
compared in each, 0 differ.

Planted, each caught by this comparison in every form it reaches (`runtimes/godot/harness/swaps.py`, labels
`phys:`): PosSet y written as z (plain and fallback; the interpreter's own), the turn when P2 is ahead, the turn after
the facing the keys read, the brake while walking, the jump on a release, the air jump from 100 up, crouch to stand
with down held, stand friction where crouch friction is, the stand friction's stop at 2, gravity upward, the landing
while rising: 12 of 12.

The guard flag is ported as read and never set in a way the trace shows: no state here is move type A, so no enemy is
ever in guard distance (`inguarddist`). Hit detection, which would set it, is not ported (1c): an entity in move type
A stops the run where IKEMEN GO detects hits. `TestAttackStop` checks that stop on this trace, with state 40 made
move type A for the test: written down before its run, the run stops on tick 290, P1 acting, in the plain and the
fallback form; it did.

## Step 3's second part: StateTypeSet's move type H

Written before the run that follows it, on 2026-12-13. With step 3's second part ported, the three forms equal the
slice on every value to tick 368, and on 369 the world halts: state 2000's StateTypeSet (its time 9) set move type A,
and an entity in move type A stops the run where IKEMEN GO detects hits, because its hit detection computes guard
distance for any attacker in move type A, with no HitDef active (`TestAttackStop`). The orchestrator's ruling: the
StateTypeSet sets move type H instead, keeping state type A, so that the rest of state 2000 and state 2001 are
compared. `TestAttackStop` stays as it is: it is now the only check of the stop on move type A.

**Expected.** The model (`p39-model.py`) is unchanged but for that move type. Every value is as the page gives it
above, but the move type in P1's `E` lines from tick 369 (state 2000's time 9) to state 2001's entry on 393 (time 33),
which is H where it was A. The records cannot tell A from H: var(33) (MoveType = I) is 0 for both, and P2's var(41)
(P2's view of P1, MoveType = I) is 0 for both. Probe 40 never enters state 2000 (its mode keeps P1 out), so its run is
unchanged; its slice is re-cut for the new pin.

**Read, not run: what in IKEMEN GO tests move type H on those ticks, and why each does nothing here.** P1 is in state
2000, physics N, never hit, with no HitDef and no target; nothing has set a get-hit value.

- `actionRun`, the get-hit values (char.go 12056-12083): damage, red life, dizzy and guard points apply in move type
  H only when a hit has set them; all are 0. Its next block (12088-12154): in move type H, the received damage is
  reset only for a guarded hit, the hit shake counts down only from above 0, and the fall time counts only with the
  fall flag; none is set. Outside H that block resets values a hit sets, all already at their resets, so skipping it
  in H changes nothing.
- `update` (12338-12351): the get-hit offsets x, y and z move the player only when non-zero; all are 0.
- `update` (12366-12400): the first-attack flag needs `ghv.playerno` 0 or more, and `GetHitVar.reset` gives it -2
  (1135); the pause move times are set to 0, which they are (no pause); `hittmp` becomes 1, read only in hit
  detection against an attacker with a HitDef (13513, 13617, 13796), in `attrCheck` (10670, 10680, a hit's) and in
  `exitTarget` (10124); the fall defence and the fall count need state 5070 or 5100.
- `update` (12404-12406): `exitTarget` is called only outside H. With no one targeting P1 it clears a get-hit bind
  that does not exist and an empty list, so not calling it changes nothing.
- `update` (12418, 12425): the super defence multiplier is multiplied by its buffer, 1; the final defence takes the
  custom defence, 1, both multipliers 1.
- Hit detection: P1's `atktmp` is 1 in move type H (12411), so it is an attacker in the loops; guard distance needs
  move type A (13457), and a hit needs an active HitDef, which no state here has.
- `posUpdate`'s friction (9704, 9711) is read in physics S and C only; state 2000 is physics N. `checkCornerPush`
  (9736) needs a getter hit by the pusher; `pushDetection` (14073) needs Clsn2 boxes, which vgphys's animations have
  none of. `hitAdd`, `lifeSet` and `hitFallDamage` (7546, 8749, 9344) need a hit or a life change; `actionFinish`'s
  test (12237) needs life 0; `dropTargets` (10096) needs a target.

The runtime branches on move type H only in stand and crouch friction (`entity.gd`, a reached stop each), which
physics N does not reach. It ports none of the blocks above: `action_run`'s comment lists the get-hit values as not ported, and
`char_update`'s says hit offsets and targets do not arise; each does nothing without a hit, which no build can make
before 1c (the build refuses HitDef).

**Results** (run on 2026-12-13, after the expectation above was committed, in "Probe 39, expected for step 3's second part", 2026-12-13). Stock (pin
`94a08def17cdee04`) and the headless build (pin `3d15eb418373cfe4`) write the same 2,100 `T`, `E`, `P` and `V`
lines. **One expectation was wrong**: the reading above missed a test of move type in `CharList.updateRunOrder`
(char.go 13322-13374), which ranks an attacker 5, an idle player 4 and any other player 3, ties by id. Under move
type A P1 ranked first, as the model's fixed order had it; under H it ranks below idle P2, so from tick 370 to 393 P2
takes its turn first and its records of P1 (P2Dist x, P2BodyDist x and the like) read P1 one tick earlier: 87 lines
differ from the slice before, P1's move type and P2's records and variable hash. The model now orders the turns by
updateRunOrder (marked "after probe 39's second run") and equals the headless trace on all 20,108 values; probe 40's
run is unchanged but for the pin, and the model equals it on all 24,366.

## Step 3's follow-up: the rows the review asked for

Written before the run, on 2026-12-13, after step 3's second part was reviewed. The review found swaps no row could
fail, three plants of its own that passed, and a miscompile no row reached; it asked for one change to vgphys and one
run of both engines, probes 39 and 40.

**The rows, verbatim** (this page is committed before the fixture, which lands with the run: a fixture committed
alone would fail the stored slices' comparison of every variable on every tick):

- state -3, after the ID record: `[State -3, enemynear by a split]` VarSet, `trigger1 = var(0) = 1`, `v = 48`,
  `value = enemynear(ifelse(var(0), 0, 1.0)), id`; and `[State -3, a split, then a stored value]` VarSet,
  `trigger1 = var(0) = 1 && (p2dist x > 0 || var(0))`, `fv = 33`, `value = fvar(32) * 3 + .5`;
- state 2000's VelAdd at time 0 gains `y = vel x`; a PowerSet `value = 300` at time 12, after the Turn; the VelSet at
  24 gives `y = -1`; at time 30 a VelSet `y = 0` and a PosSet `y = 0`;
- state 2001's ChangeState at time 10 goes to 2002 (`ctrl = 1` as before);
- `[Statedef 2002]`: type S, move type I, physics S, anim 0, `facep2 = 1`; `[State 2002, a stored x, a split y]`
  VelSet at time 0, `x = fvar(31) * 2 + .25`, `y = ifelse(p2dist x > 0, 0, 0)`; `[State 2002, standing again]`
  ChangeState at time 5, `value = var(51)`, `ctrl = ifelse(p2dist x > 0, 1, 1) + 0 * (var(51) := 12)`.

The run records var(48) and fvar(33) too (`-vgvars ...,46,48,f33`).

**What each row is for.** var(48): the id of an enemynear redirect whose id splits, which each path must search with
its own id (the miscompile searched with the last path's, 1, which gives no enemy). fvar(33): a trigger that splits
before a controller whose value is stored. VelAdd's y: VelAdd and VelMul write x before y, so y reads Vel x after x
is added. The PowerSet before the PowerAdd: a PowerAdd written as a set would give 500 instead of 800. The y
velocity under PosFreeze: PosFreeze holds y. State 2002's facep2: P2 is already in front (state 2001's facep2 turned
P1), so there is no turn. Its VelSet: x is stored while y's lowering splits. Its ChangeState: value is read first, as
changeState.Run reads the parameters in order, before ctrl assigns var(51); ctrl splits on a P2Dist comparison while
the value is held.

**Expected**, from the model (`p39-model.py`, with these rows; read in IKEMEN GO's source as cited above and in the
model):

- var(48) is the other player's id, 57 for P1 and 56 for P2, on every tick from 141; fvar(33) is 0.5.
- State 2000 (entered on 360): x velocity 1 and y velocity 1 after the VelAdd, so y grows by 1 a tick; the PowerSet
  gives power 300 on 372 and the PowerAdd 800 on 375, the PowerSet 1200 on 378, state 2001's poweradd 1300.
  On 384 the VelSet gives y velocity -1 after the PosSet's 0: y -1, -2 on 385, -3 on 386, held at -3 on 387 to 389
  under PosFreeze; on 390 y velocity 0 and y 0.
- State 2001 on 393, facing P2 (facep2: a turn to -1); on 403 the change into 2002, with no turn (P2 in front):
  facing stays -1; x moves by 0.25 on 403 and the x velocity is 0 after stand friction; on 408 the change to state 0
  with control, and var(51) is 12 after it.
- Probe 40 never enters state 2000: its only changes are the two records.

## Step 3's follow-up, the second rows: a held value across a split whose second arm runs

Written before the run, on 2026-12-13. The first follow-up run caught every plant it was written for but two of the
compiler's (a split that does not restore the slots between its arms; a mixed-tag ifelse that releases both arms on
each path): the rows above hold a value across the P2 null check, whose second arm (no P2) never runs, so a clobbered
slot is never read. Two records in state -3, after the follow-up's, hold one across a split whose second arm runs:

- `[State -3, a held product, then an or]` VarSet, `trigger1 = var(0) = 1`, `v = 56`,
  `value = (var(1) + 7) * 3 + 4 * (var(0) = 0 || var(58) * 5 + 1 > 0)`: var(0) is 1, so the `||` takes its right
  operand, its second arm, which stores while `(var(1) + 7) * 3` is held;
- `[State -3, a mixed ifelse, then a product]` VarSet, `trigger1 = var(0) = 1`, `v = 60`,
  `value = ifelse(var(0) = 0, fvar(40) * 2, (var(1) + 3) * 5) * ((var(1) * 7) + 11)`: the ifelse's arms have
  different tags, it takes the int one, which must stay held while the next product is stored.

The run records them (`-vgvars ...,48,f33,56,60`). **Expected** (the model): var(1), read in state -3, is the count
before this tick's (state -2 runs after it), so var(56) is 3 × count + 25 and var(60) is (count + 3) × 5 × (count × 7 +
11), on every tick from 141 for both players: 25 and 165 on 141, 502 and 910440 on 300, 859 and 2749585 on 419.

**Results of the follow-up** (run on 2026-12-13, after each part above was committed). The first rows: stock (pin
`45429b5018a96c05`) and headless (`1a49c0ec25cdd345`) wrote the same 2,100 lines, and the model equalled the headless
trace on all 21,224 values (probe 40: 2,350 lines, 25,682 values); every expectation held. The runtime could not build
state 2002's ChangeState then: its value, held while the ctrl's split ran, left a scratch slot held, the compiler fault
the scratch-slot fix (committed on 2026-12-13, after this) corrects. The second rows: stock (`ecbf8f411dd38ea2`) and
headless (`f5cf0e0b919d88b0`) write the same 2,100 lines, the model equals the headless trace on all 22,340 values
(probe 40: 26,998), every expectation held. The slices are re-cut at `f5cf0e0b919d88b0`. With the compiler fixes the
three forms equal both probes on every tick but the Pos x row; the plants each row was written for are caught by this
comparison (`swaps.py`, labels `3b:`, `rv:`, `cf:`), and one plant of the review (the size reset before the run of the
state that state +1 changed to) is equivalent: state +1 is the pin's `system.zss`, which changes no state.
