# The tick: IKEMEN GO v1.0.0's order of work, and the trace that observes it

This is the order in which IKEMEN GO v1.0.0 runs a match, for the Godot runtime to reproduce (plan 7.1). It was read
in IKEMEN GO's source and checked by the oracle's probes (`oracle/probes/`). Every statement is marked:

- **[read: file:line]**: read in the source at v1.0.0, not run;
- **[run: probe N]**: shown by a run under the pin (`docs/pin-vs-stock.md`), on stock IKEMEN GO and spike S2's
  headless build;
- **[run, against expectation]**: a run that did not come out as read.

Line numbers are approximate starts of the functions named.

## 1. Frames and ticks

A **frame** is one pass of the fight loop. A **tick** is one step of game logic. At game speed 1 every frame runs
exactly one tick; during the KO slowdown some frames run none. [read: system.go 2626 `addFrameTime`, 2598
`tickFrame`] [run: probe 3]

One frame, in order [read: system.go 4100-4215, the fight loop]:
1. `action()`: the tick, if this frame runs one (section 2).
2. `uiAction()`: the motif, then the `[Common] Lua` lines; the tracer runs here (section 7).
3. `addFrameTime()`: advances the tick counter.
4. Drawing.
5. `update()`: advances the frame counter and, when a replay is playing, reads the next input record (section 6).

## 2. The tick: `System.action()` [read: system.go 2794]

Nothing runs while the match is paused (`matchPaused`: debug pause, pause menu). In order:

1. **Round state** (`stepRoundState`): intro, fight, KO and win timers. It runs before the characters, so a
   character sees the round state change on the tick it changes.
   Before the round ends it is a countdown, `sys.intro`, from start.waittime + ctrl.time + 1 (81 under the pin's
   `fight.def`): above ctrl.time it steps by one, held at ctrl.time + 1 while the intro flag is set; at ctrl.time it
   waits for the fight call, callfight.time ticks after the round call (60 stalled ticks), puts every player back at
   its start on the tick it steps from ctrl.time, and at 0 gives control, and state 0 to a player elsewhere. The intro
   flag it reads is the one asserted on the tick before: the global flags are cleared after it, before the characters
   run (item 3.3) [run: probe 49, the fight on tick 211 where a same-tick reading gives 210; the runtime equal on
   probe 49's three runs from tick 0]. A state that asserts the flag on every tick and leaves at animtime 0 by its own
   ChangeState asserts it on its last tick too, since its controllers run in order (Bola's 191 to tick 200, its E
   lines in state 0 from tick 200) [run: probe 53, the O line a tick later than a flag read to tick 199].
   The timer counts at intro 0 unless timerfreeze was asserted on the tick before. Once the round ends (on time over,
   the tick the timer reaches 0; on a KO, the tick after the last player of a side has its KO flag, which
   `actionFinish` sets at life 0 outside a hit pause), the decision is made on each tick until intro passes
   -over.hittime, from the lives of the tick before; a KO decides the finish and the winning side only while intro is
   at or above -1, so a second KO makes a double KO only when its flag is set by the end of the first of those ticks
   [run: probe 59, runs h1 and h2]. In the same tick intro steps below 0: the wins count at
   -over.hittime; at rs4t - 1 (rs4t = -over.waittime) a fighting player not standing idle with control holds intro at
   rs4t while winwaittime (over.forcewintime, counted from the round's end) lasts; control goes from every player once
   none holds it; winposetime counts down below rs4t, and at 0 a draw is counted and each player goes to 180, 170 or
   175; the round's fade-out starts at -317 under the pin, unless RoundNotOver was asserted on the tick before and the
   win poses were not skipped: then it does not start and intro turns back one tick, so the round holds at -316
   while a character asserts it (system.go 3377, 3486) [run: probe 53's run b, Bola's win pose 182 asserting it
   from tick 520, intro -316 from tick 746 to the run's end; the runtime equal from tick 0]. From the time over the players' commands wait (inputWait):
   their buffers reset each tick, unstepped [run: probe 51's five runs, every O field of every tick against
   `p51-model.py`; the runtime equal on the five runs from tick 0].
2. **The stage** (`stage.action`).
3. **Only on a tick frame:**
   1. The x and z limits for characters (`xmin`, `xmax`, from the camera and the stage's `screenleft` and
      `screenright`).
   2. EnvColor's time counts down (`envcol_time`, system.go 2832), in a pause too, so a time of 1 covers the tick of its controller and no other [run: probe 93].
      Pause timers. `supertime` counts down, or else `pausetime`. Then a SuperPause or Pause buffered during the
      previous tick starts (`supertimebuffer`, `pausetimebuffer`). So a pause starts on the tick after the
      controller that called it [run: probe 3: the kamehameha's SuperPause runs on tick 340, and P2's pause time is
      32 on tick 341]. IKEMEN GO's own comment says MUGEN starts it in the same frame, after all characters have run.
      What a pause holds: section 12.
   3. Global special flags reset, except `nokoslow` and `timerfreeze` during a pause [run: probe 67t, a held character's
      RoundNotOver no longer holds the round].
   4. **Every character's actions: `charList.action()`** (section 3).
   5. Global palette effects step (`allPalFX`, `bgPalFX`), then screen shake and zoom.
4. **Every frame:** `charUpdate`. Destroyed characters are removed, on tick frames only; every character runs
   `update` and `track`; every projectile runs `update` (`projectileUpdate`, system.go 3020). [read: char.go
   12257-12474] For a character that is neither bound nor hit nor KO, `update` only resets per-frame bookkeeping
   (platform and ground angle, hover, the defence multiplier, the interpolated position it is drawn at) and, on a "tick
   next frame", sets its old position to its position and lets it act on the next tick; `track` only widens the
   camera's bounds.
5. **On a tick frame:** the fight screen steps. It runs after the states and before hit detection, so a combo can end
   on the tick a character leaves move type H.
6. **On a "tick next frame":**
   1. `globalCollision`: projectiles against projectiles (`tradeDetection`), then for every character, in run
      order, hits from players, hits from projectiles, and pushing (`collisionDetection`, char.go 14158). Two
      characters push each other only when their size boxes overlap and their Clsn2 boxes overlap too, unless one
      asserts `sizepushonly` [read: char.go 14000, `pushDetection`]. So a character whose animation has no Clsn2 box
      is never pushed: ops's boxes overlap by 4 from tick 167 of probe 12, and its x still moves by exactly its
      velocity [run]. A `PosAdd` sets the position outright: Bola's state 1000 moves it 48 pixels every 4 ticks, past
      a character standing still with no Clsn2 box, and the automatic turn in the next `commandUpdate` turns it
      [run: probe 34, ticks 732 to 785]. That a step that long clears a character with boxes too, since pushing only
      parts boxes that overlap after it [run: probe 44e, a PosAdd of 200 past a player with boxes, no push].
   2. `globalTick`: the stage, every character's `tick` in the run order (char.go 12477: first the animation's step,
      unless held by a pause or in hitpause without `animatehitpause`; then the bind's time, section 4, the get-hit timers), every
      projectile's `tick`, then `matchTime++`. So a trigger reads the clock the previous tick's step left, and the
      trace (section 7) shows it after this tick's step. [run: probe 35; GameTime: probe 39, the T line's game time
      after tick n is what tick n + 1's triggers read]
7. The camera moves, intros are skipped if asked, the camera's screen position is set, and the x limits are
   recomputed from it.
8. **Every character is clamped to the screen edges** (`xScreenBound`). A character's x is held within the screen
   limits, widened by its `Width` edge when one is set, and within the stage's bounds. [read: char.go 10031]
   [run: probe 7: held exactly at -100 - 160 + 15 = -245 on vibugen's stage; probe 48: an edge width of 30 front and
   10 back moves a player at the edge in by the side it faces or turns from, on the tick the Width first runs (the
   bound in the player's own turn, after its states)]
9. **Explods update**, after hit detection, since hit sparks are explods.
10. Game speed for the next frame, including the KO slowdown (section 6).

## 3. Every character's actions: `CharList.action()` [read: char.go 13376]

1. **The run order is sorted** (`updateRunOrder`). By priority, highest first:
   - `AssertSpecial runfirst`: 100;
   - any entity in move type A: 5;
   - idle players (move type I): 4;
   - other players: 3;
   - idle helpers: 2;
   - other helpers: 1;
   - `runlast`: -100.
   Ties go by lower entity id. The `runfirst` and `runlast` flags are then cleared. [read: char.go 13321-13375;
   run: probe 39's second run, where P1 in move type H ranks 3 below idle P2 and takes its turn after it, so P2 reads
   P1's position of the tick before]
2. **Commands are updated** for every character, players first and each player's helpers with it
   (`commandUpdate`). That includes characters held by a pause: a pause changes only the buffering. [read: char.go
   13236] [run: probes 3 and 8, a press lands on its own tick inside a SuperPause, a hit shake and a hitpause; probe
   30, the matcher's state after every tick, read by state -1 in the same tick, equals IKEMEN GO's own matcher's on
   the replay's keys; probe 67, the buffering through a pause, section 12]
   Before the keys are read, a player with control (or any player once the round is over) in state 0, 11 or 20, or
   in state 52 at the end of its animation, turns to face P2 when P2 is behind it (`autoTurn`: animation 5 standing,
   6 crouching, then the facing and x velocity flip); the facing the keys are read with (`updateFBFlip`) comes after
   it, so `holdfwd` and `holdback` swap on the tick of the turn. P2 is the nearest enemy by x distance, a pre-1.0
   character's distance truncated, one behind counted 30 further (`enemyNear` with `p2list`). The turn reads P2's x
   distance the same way (`rdDistX`, truncated to a whole number for a character older than MUGEN 1.0), so such a
   character turns only once P2 is a whole pixel behind [run: probe 53, Bola's P2 turns on tick 392 with P1 3.378
   behind, not on 391 with 0.878; probe 54, a character older than 1.0 does not turn at 0.5 and turns at 1.5, and a
   1.0 one, the control, turns at 0.5]. [read: char.go
   13236-13320, 6490-6559, 9089-9101, 14247-14340; run: probe 39, both players turn on tick 209 with right held, and the keys swap
   on it]
3. **Every character prepares** (`actionPrepare`, char.go 11717):
   - whether it is held by a pause (`pauseBool`): then nothing else here but its unhittable time (section 12);
   - for players with control, the hard-coded keys, the first that applies: start guarding (120); jump (40, standing,
     up held, not in 40); air jump (45, airborne, up just pressed, at or above `airjump.height`, jumps left); crouch
     (10, standing, down held; x velocity 0 unless in state 100); stand (12, crouching, down not held); walk (20,
     standing, forward held or back held, not both). Then the brake: in state 20 with both or neither held, to 0. The
     air-jump count resets whenever the player is not airborne. [read: char.go 11740-11786; run: probe 39, the walk,
     the brake, the crouch, the stand, the jump and the air jump on the ticks the page wrote down; probe 40, a second
     air jump refused, the count reset on the ground, the crouch's stop of x velocity while walking]
   - the offset of the controller Offset and AssertSpecial's flags are emptied, in a hit pause too, unless the state
     owner is a character older than MUGEN 1.0 in a hit pause. [read: char.go 11847-11861; run: probe 61, the offset
     of a 1.0 character and of an older one, set before and in a hit pause]
4. **Every character takes its turn** (`actionRun`, section 4), in run order. The loop is by index, so a helper
   created during this tick, appended to the order, takes its turn in the same tick.
5. **Every character finishes** (`actionFinish`, char.go 12194):
   - its own palette effect steps;
   - the KO check. A character with life 0 plays the KO sound (group 11), loses control, gets the KO flag, and in
     move type other than H goes to state 5030.

## 4. One entity's turn: `Char.actionRun()` [read: char.go 11922]

1. **State -4**, always. Under the pin it holds `system.zss`'s -4:
   - in get-hit states 5030, 5035, 5040, 5050, 5071 and 5200, after their first tick and outside a pause, the x and z
     velocities get `getHitVar(xAccel)` and `(zAccel)`, which a MUGEN HitDef leaves at 0: a velocity of -0 becomes 0 [run: probe 71, in 5050 and not on its first tick; the other states and the pauses: read];
   - IKEMEN GO's `keepstate` hit pause.
   [read: data/system.zss]
2. Unless held by a pause:
   1. **State -3**, if the entity runs its own states and is a player-type entity (or has `keyctrl` 2).
   2. **State -2**, if it is a player-type entity (or has `keyctrl` 1). What it reads of the entity is what the tick
      before left, except the facing: the automatic turn runs at the start of the player's turn, before state -3
      (char.go 13258-13267). [run: probe 48, every edge trigger recomputed from the tick before's W, T and K lines and
      the facing after the automatic turn, 0 of 56,120 differing]
   3. **State -1**, if it runs its own states and has `keyctrl` 0. **A MUGEN character's negative state is the first
      file's section only**: stateCompile stores a negative state again only for a character with ikemenversion
      (`negoverride` off, compiler.go 7110-7113), and the st files compile before the cmd (8344-8358), so a cmd's
      state -1 is dropped when an st file has one; an IKEMEN GO character's sections are merged. [run: probe 55 h2,
      vghit.cmd's state -1 never ran for vghit (MUGEN 1.0) while vghit.cns had one, and ran for vghitik]
   4. **A buffered state change**, from a `ChangeState` in -3, -2 or -1, is applied.
   5. **The current state** runs. A `ChangeState` there runs the new state at once, in the same turn.
      [run: probe 10: 5900 changes to 190, and 190's change to 191 happens on the same tick]
3. **The guard flag** is set when the entity could guard (control or state 52, move type I, or already guarding; the
   back key held or auto-guard; a state type it may guard in, its no-guard flag not asserted). Guard distance is not
   asked for: a player walking back guards an attack that hits on its first tick, straight from state 20. A player with
   control in guard distance then goes to state 120. At the end of the tick `Char.update` sets the flag again for any
   entity in a guard state, back held or not and whatever the no-guard flags (char.go 12332-12334), so the push back of
   one guard always guards the next hit. [read: char.go 11959-11978; run: probe 62, cases b, p to t and w]
4. **State +1**, always. It is stored as state -10, and under the pin holds `system.zss`'s +1: z hit velocity, dust,
   two map entries, Turns life recovery. [read: char.go 11975; data/system.zss] [run: probe 6, the dust shows as
   explods, animation 120, id -1]
5. A state change buffered by +1 is applied, and the new state runs.
6. **A state entered inside a hitpause runs twice a tick until the hitpause ends, and its Statedef waits for the
   end.** stateChange2 does nothing in a hitpause (char.go 6704-6705), so the change stays buffered (stchtmp): the
   state's own run (step 2.5) and the run after +1 (step 5, char.go 11993-11996) both run it on every tick of the
   hitpause; its type, move type, physics and Statedef take effect on the first tick out of it. [run: probe 55 h2 and
   h2ik, every ignorehitpause controller of the state entered inside P1's hitpause counted twice a tick from 201 to
   216, once from 217, for a MUGEN and an IKEMEN GO character alike]
6. Unless in hitpause, widths and heights go back to the constants', unless a `Width` or `Height` controller holds
   them: the box of the state type (standing, crouching and lying down `-ground.back, -height, ground.front, 0`, in
   the air `-air.back, -height, air.front, 0`) times (320 / localcoord) / local scale. [read: char.go 11996-12010,
   7724-7776, 4060-4074; run: probe 39, P2BodyDist x on every tick from 141, standing, crouching and in the air]
   `Width`'s flags are cleared at the start of each tick (actionPrepare's `specialFlag = 0`), so a Width holds while it
   runs on every tick; its size part is the box of the state type when the Width runs, kept to the reset even when a
   ChangeState in the same tick changes the type; the edge part as written. [read: char.go 7786-7819, 11788; run: probe
   48: p48g, the push 52 apart standing, 48 apart once StateTypeSet makes the type A after the Width; p48a, b and d the
   edge part; p48j, 48 apart on each push in a state whose StateTypeSet makes the type A before the Width, and the
   width kept on the tick a ChangeState to state 0 follows the Width (538); not seen: a Width after a change to S, and
   a Width in a state a ChangeState entered on the same tick, no push falling on either]
7. Unless held by a pause and unless in hitpause:
   1. the hard-coded transitions: state 5110 to 5120 when lie-down time is over; state 140 to 0, 11 or 51 when its
      animation ends;
   2. **the position update** (`posUpdate`): position plus velocity, then physics: S applies stand friction and stops
      under 1/`originLs` (1 under the pin's 320 width), C applies crouch friction with no stop, A adds `yaccel`;
   3. an airborne entity in physics A, falling and at or below the ground, goes to state 52 (except in state 105),
      and state 52 runs at once, in the same turn; [read: char.go 9793-9867, 12029-12036; run: probe 39, stand
      friction stops P1 on tick 233, crouch friction never stops the slide, the landing on tick 339]
   4. facing is applied, and the state's time counts up.
8. The animation frame is committed for hit detection (`updateCurFrame`), unless in hitpause (or with
   `animatehitpause`). The animation itself steps later, in `globalTick` (section 2, 6.2), after every entity's turn
   and the collisions. [read: char.go 12051-12054, 12477-12495; corrected after probe 35, Milestone 1b step 2]
9. Damage held in the get-hit values is applied.
10. The entity is held to the screen's edges (section 11, 2). Then, unless held by a pause, **it places the targets that
    are bound to it**, past those edges too: each is given its velocity, a number that keeps its size in other units, x
    along the facing, and its place of this moment plus the offset, along its facing, on each axis that is held; the old
    and the drawn place as far behind as its own. So one held is at its holder's place of the same tick, whichever of the
    two runs first, and in the holder's hit pause too. A bind whose time has run out ends here and not before, so
    `GetHitVar(isbound)` holds until the end of the holder's next turn. [read: char.go 12171-12187, 9909-10016; run:
    probe 66, every case]

**One that is held** (a target's bind: `TargetBind`, or a HitDef's snap with a time): its own position update leaves an axis
that is held where it is; its `PosAdd` and `PosSet` move it at once and `P2Dist` counts them until its own turn ends, where
they are forgotten (9866), so they never reach the place, but for one case: in the pause of its own hit, whose controllers
have `ignorehitpause`, it does not move, and its holder places it with what it added. The shake of a hit it took is no such
pause (9281). `P2Dist` in a MUGEN character's state is measured from the holder's place plus the offset, not from where it
stands. The time counts down in `Char.tick`, after the animation's step, while it is above 0 and the holder is not held by a
pause; below 0 it lasts. If the holder was hit on that tick, the one held goes to its own state 5050 instead, but only with
a time above 0. A bind ends too with its time set to 0, with `TargetDrop`, when the one held leaves move type H, and when the
holder hits it again; binding the holder ends its hold. [read: char.go 9793-9866, 8977-9012, 12497-12522, 8585-8640, 10123-10139,
11044-11046, 9923-9940; bytecode.go 5785-5853; run: probe 66, cases a to u and runs k, t and e]

So a later entity in the run order sees an earlier one's new position and state on the same tick.

## 5. The first tick of a round [run: probe 10]

Each character starts round 1 in common state 5900. In each character's turn on tick 0:
1. its negative states run, and draw (Bola: four draws);
2. state 5900 sets every variable to 0 (`roundsExisted = 0`: `varRangeSet` on `var` and `fvar`);
3. 5900 changes to 190, which runs at once and draws once for the intro (Bola: `191 + floor(random * .002)`).

So the variables read 0 at the end of tick 0, although the states that set them have run. The runtime must clear
them after the negative states of that tick, not before the tick. [read: data/common1.cns.zss, state 5900]

## 6. Input: replay records and ticks [run: probes 1, 3, 8]

- A replay's seed is read when the fight starts (`synchronize` in `runMatch`), with the first record. [run: probe 1]
- Each frame's `update()` reads one record: one per controller, 8 bytes each. It reads it only when the previous
  frame's game speed was above 0 (`oldNextAddTime`). [read: netplay.go 1162]
- **A tick uses the record of the frame it runs in.** With the trace's frame counter (`getFrameCount`), the record
  is the frame counter minus 2 under this pin: tick 0 runs in frame 2 with record 0. [run: probes 1 and 3]
- **At game speed 1, record k is the input of tick k**, through SuperPauses, hit shakes and hitpauses.
  [run: probes 1, 3 and 8; probe 30, every command case on its own tick]
- **The command lists are updated with no key before tick 0.** A command on the release of a key never pressed
  (`~a`) reads 1 on the first update after the round's reset; probe 30's does not on tick 0 [run]. So at least one
  update comes between the reset and tick 0. Two, on frames 0 and 1, is what the frame counter suggests and what the
  runtime replays (`TraceLib._replay_commands`) [read]: one, two or three give probe 30 the same trace.
- **In the KO slowdown, a record read in a frame that runs no tick is lost**: commands update only in a tick (section
  3 step 2), and the next frame's record replaces it. [run: probe 3, run d] A replay writer must place inputs in the
  slowdown on frames that run a tick, using the trace's frame-to-tick map.
- The slowdown starts two ticks after the KO's round-state change, and spreads ticks over 4 frames, then 3, then
  fewer as it fades (`fightScreen.round.slow_speed`, `slow_fadetime`). [run: probe 3; read: system.go 2930]

## 7. Where the trace is taken [read: system.go 2981 `uiAction`]

The tracer runs from `[Common] Lua1` in `uiAction()`. That is after the frame's `action()`, so after the states,
collision, the camera, the screen bounds and the explods, and before `addFrameTime`. So a trace line shows the
state at the end of its tick. `uiAction` runs on tick frames only (and in a debug pause or motif menus, which the
pinned quick match does not open), so there is one `T` line per tick.
[run, as an observation: a projectile's first trace line and its target's get-hit state appear on the same tick in
probe 4]

**A screenshot shows the tick before the one that asked for it.** Lua's `screenshot()` called by the tracer's hook on
tick t (`oracle/run.sh`, `VG_SHOT`) saves an image of tick t - 1: a player walking a unit a tick is where tick t - 1
puts it, 3 pixels short of tick t at scale 3. So the image of tick N is asked for on tick N + 1. [run: probe 31, five
shots] **Shots asked for on consecutive ticks can be lost:** of eight asked for on ticks 142 to 149, five were saved;
three ticks apart, none was lost. [run: probe 31] Under the pin's defaults the screen is 1280x720 and a 320x240 stage
is drawn at scale 3 in the middle 960x720, between black bars (`KeepAspect`). [run: probe 31]

## 8. Random draws [run: probes 2, 5, 10; `oracle/probes/draws.md`]

There is one generator. `Random()` is the minimal standard generator (`seed = 16807 * seed mod (2^31 - 1)`,
Schrage's method), and `Rand(min, max) = min + Random() / (IMax / (max - min + 1) + 1)` [read: common.go 30-50]. The
replay's seed is set with `Srand` when the fight starts [run: probe 1]. Nothing else sets it [read].

The draws, and when they fire:

| Site | When | Status |
|---|---|---|
| `random` trigger (`Rand(0, 999)`), `VarRandom` (`RandI`), the `random` function | when the controller or expression runs, in the entity's turn | run: probes 2, 5, 10 |
| A stage's music starting (`Music.tryPlay`, `RandI(0, 0)`) | once, before the intros, only if the stage names music | run: one more draw on the release's stage |
| `Explod`, `ModifyExplod`, `GameMakeAnim` random offsets (`RandF`) | when the controller runs | run: probe 25; a MUGEN character's `ModifyExplod` draws only after a `postype` |
| Simultaneous hits (`hittableByChar`, `Rand(0, 1)`) | in hit detection, when both hit each other | run: probes 26 and 26b, two throws |
| Keeping one target (`targetDrop`, `keepone`) | when `TargetDrop` runs with an `excludeid`, one target left or more | run: probes 25 and 64 |
| Lie-down recovery from presses (`RandI`) | in the character's `tick`, while lying down | run: probes 25, 58i (run n) and 73 (run j), on each tick a key is first pressed, a direction too |
| `AssertCommand`'s random command | when the controller runs | read: char.go 5393 |
| AI cheat and AI input (`commandUpdate`, `AiInput.Update`) | each tick, for AI-controlled players only | read: char.go 13249, input.go 1893 |
| Select screen, random stage, motif dialogue and victory quotes | outside the fight | read: system.go 5701, 6438; motif.go |

In probes 2, 5 and 10, Bola against Bola, every draw is a Bola draw: four per Bola per tick, plus one when a state
reaches time 2. The engine's own sites were not reached there. Three of those sites decide something for a MUGEN
character: the trade, the target kept and the recovery from lying down. `getRandom()` in Lua draws and returns the new state.
[run: probe 5] Spike S2's observer reads the state without drawing. [run: S2]

**Sound does not draw.** Probes 1, 4 and 21 on the headless build give the same generator states (`G` lines) with
sound on as with the pin's `-nosound`, Bola's 30 sounds in probe 4 included [run]. The pin runs with `-nosound`
(`docs/pin-vs-stock.md`).

## 9. The trace

One file per run, written by `oracle/driver/trace.lua`; the headless build adds the observer's lines.

**Header lines**, starting with `#`: the format, the variable hash's range, the pin hash (`# pin <16 hex>`), the
run's seed (`# seed <int32>`, the one the replay carries, which `run.sh` takes from the replay tool), and, headless
only, the observer's line kinds and how hit repeats show.

**Stock-visible lines**, once per tick, in this order:

| Line | Fields |
|---|---|
| `T` | tick (`roundTime()`, IKEMEN GO's `tickCount`, from 0 at the round's first tick), frame counter, round state, round number, `gameTime`, camera x, camera y |
| `E`, one per player and helper in creation order | tick, slot, id, player number, helper (0 or 1), state owner's id, state, state type, move type, x relative to the camera, y, x velocity, y velocity, animation, element, life, power, control, facing, hitpause, pause time, get-hit shake time, number of targets, commands (`holdfwd`, `holdback`, `a`, `x`, `y` as 0 or 1), `var(3)`, a hash of `var(0..59)` and `fvar(0..39)`, number of explods with an id of 0 or more |
| `P`, one per active projectile of P1 and P2 | tick, owner's id, index, projectile id, x, y, x velocity, y velocity, animation, time. Only while the projectile is active: stock Lua's `numProj` and `projVar` count active projectiles only (char.go `getMultipleProjs`), so from the tick it hits (and once cancelled or being removed) a projectile has no `P` line, though it may still be in the engine [run: probe 19]. A compiled character's trace follows the same rule |
| `V`, with `-vgvars` | tick, slot, then `i=value` (`var`) or `fi=value` (`fvar`) for the indices asked |

**Observer lines** (headless only), after them:

| Line | Fields |
|---|---|
| `G` | the generator's state after the tick, read without drawing |
| `K` | the camera's fields the `T` line does not show, after the tick: its scale, y target (`ywithoutbound`), zoom-in delay left, snap (0 or 1) and the four previous trackers (leftest, rightest, highest, lowest); a seed takes them from it (section 11) |
| `W`, one per player and helper | id, world x, world y, and the `var`, `fvar`, `sysvar` and `sysfvar` maps, sorted by index |
| `L`, one per player and helper | id, its own palette effect: `none`, or enabled, time left, the sine periods (`cycle`) and phases (`sintime`), `add`, `mul`, `sinadd`, `color`, `hue`, `invertall`, then the effective values its last step set (`eadd`, `emul`, `ecolor`, `ehue`, `einvertall`) |
| `J`, one per projectile in the engine's list | player number, projectile id, owner's id, then its state (`active`, `hit`, `cancel`, `removing`), remaining hitpause, x, y: unlike `P`, it shows a projectile after its hit until the engine removes it [run: probe 19] |
| `X`, one per live explod | player number, explod id (0 when none was given; -1 for the engine's own: sparks, dust), owner's id, animation |
| `D`, one per player and helper whose picture a controller has changed | id, whether AngleDraw has it turned, the angle, AngleDraw's scales, Trans's kind and its two alphas |
| `Q`, one per explod | every field of it that is kept: where it is and how it moves, its facing, scale, angle and blend, its postype and space, its times, what removes it, its priority and layer |
| `N` | EnvColor's colour, the ticks left and `under`, while there is one |
| `F` | the global palette effects (`allPalFX`, `bgPalFX`): enabled, time, colour, add, mul |
| `Z` | the events since the last tick: a sound (`snd`: owner id, prefix, group and number, channel, then `freqmul`), or a hit-check result (`hit`: attacker id, target id, `char` or `proj` and the projectile id, result). A hit can repeat on later ticks while contact lasts; the `E` lines show whether it landed |

**Audio** (headless only, with `-vgaudio <file>`): each tick the observer pulls one tick of samples (the output rate
over 60: 735 at 44100) from the chain IKEMEN GO hands its speaker, `NewNormalizer(soundMixer)`, and appends them to the
file as 32-bit float, little-endian, left then right. IKEMEN GO's own mixer and resampler make them.

**The element field is the element one tick back.** The tracer calls stock Lua's `animElemNo(0)`, and IKEMEN GO's Lua
function asks the character for `animElemNo(-1)` (`script.go` 8015-8018, "because animations step before scripts
run"); its `animElemTime` subtracts 1 likewise. The trace is taken after the tick's step (section 7), so `E`'s element
is the element the clock was on one tick before, looked up backwards from where it is: across a loop it wraps to the
loop's last element, and it is 0 where that look back is undefined (before the animation's first tick). [run: probe
35, where the triggers' own `AnimElemNo(0)`, read in state -3, and the element field differ on the ticks a loop
crosses] The runtime's trace writes the same (`harness/trace_lib.gd`).

**Numbers.** Floats have 9 significant digits, enough to give back the 32-bit value. World x is exact in `W`.
In `E`, x relative to the camera plus the camera's x is exact where the camera rests on an integer bound
[run: probe 7], and not shown exact while it moves.

**What to compare.** The Godot runtime's positions are compared with `W`'s world x and y from the headless build.
`E`'s camera-relative x is used only for the check that a headless trace equals stock's (`oracle/README.md`).

## 10. A hit [run: probes 18, 19 and 22]

- **It lands in the collision pass** (`globalCollision`), after every character's turn and the projectiles' update,
  on the first tick the attack's box overlaps the target's: a HitDef active from a state's first tick hits on that
  tick [run: probe 18]; a projectile hits on the tick its update brings its box onto the target [run: probe 19].
  Boxes that only touch overlap: `clsnOverlap` compares with `<=` [read: system.go 2092; run: probe 19, contact at
  exactly that distance].
- **The same tick's `tick()`** (`globalTick`, after the collision) puts the target in move type H and changes it to
  state 5000 (standing), which runs in its next turn, resets its hitpause to 0, and leaves its shake time at
  `pausetime[1]`. So the contact tick's trace already shows the target in 5000 [run: probe 18; probe 19 for a
  projectile].
- **The attacker's hitpause is `pausetime[0]` + 1**, and the same tick's `tick()` counts it down once: 8 on the
  contact tick for `pausetime = 8, …`, then down to 0 [run: probe 18, a `mugenversion` 1.0 character]. The + 1
  (`hpfix`) is for `mugenversion` 1.x and IKEMEN GO characters; a WinMUGEN character's is `pausetime[0]` [run: probe 55,
  run h against run h09]. A projectile's hit does not pause its owner [run: probe 19]; the projectile's own hitpause is
  `pausetime[0]`, 1 less for a WinMUGEN owner [run: probe 78, each kind of owner], counted down in the contact's own tick, and it holds the projectile in place for one tick more.
- **A projectile hits everybody it meets on one tick**, and that costs it one hit, in the next tick; until the next it waits its pause, then `projmisstime` [run: probe 78; more than two bodies: read, and the function cases].
  Of one player's projectiles with an NP, SP or HP `attr`, one a tick hits the same body [run: probe 78].
- **The contact clock** is the player's, one for all its projectiles: `ProjHitTime` and its kin read 0 on the tick after the last contact [run: probe 78].
- **A blow with `P` in its `hitflag` takes a projectile away** whose `Clsn2` its `Clsn1` meets, before the projectile is tested against the one who strikes, who is not hit by it on that tick. It costs all the hits the
  projectile has left; the blow is not spent by it, unless it has `hitonce` [run: probe 92]. Whoever is tested after can still be hit by it on the same tick [read: char.go 13775-13793].
- **Two projectiles whose boxes overlap trade** in the same collision pass, on the first tick their `Clsn2` boxes
  overlap: at equal priority each loses a hit, and one left with none is cancelled, with no hitpause; it has no `P`
  line from that tick and is out of the engine's list by the next [run: probe 22; read: char.go `tradeDetection`,
  `cancelHits`].
- **A projectile leaves at the screen's edge.** One whose x, before its update moves it, is past the screen's edge
  plus its `edgebound` (40 by default) is removed in that update and is out of the list on the same tick: its last
  `P` line is the tick before [run: probe 22, x 204 against 160 + 40; read: char.go `Projectile.update`].
- **Damage and power arrive in the next turn.** The target takes its held damage in its turn, being in move type H;
  both sides' power rises in their turns, by the HitDef's `getpower` and `givepower`, by default the damage times the
  configuration's `Default.Attack.LifeToPowerMul` (0.7) and `Default.GetHit.LifeToPowerMul` (0.6), as an integer
  [run: probe 18, +35 and +30 for 50; probe 19, +28 for the projectile's owner and +24 for the target, for 40].
- **The attacker's state time does not count while it is in hitpause**, so a later `time = n` in its state comes
  late by the hitpause [run: probe 18, 8 ticks].
- **The target's shake time counts down in its turns** from the next tick; on the tick its state reads 0, state 5000
  changes to 5001 (to 5030 with a y velocity or a fall) [run: probes 18 and 19; read: `data/common1.cns.zss` 5000].
- **`GetHitVar(animtype)` is not always the HitDef's `animtype`**: `Char.gethitAnimtype` gives the fall's animation
  type when the hit makes the target fall, the air one when the target is in the air, and otherwise the ground one,
  made hard (2) when that type is back, up or diagup and the hit has no y velocity. So on the ground a back, up or
  diagup hit with no y velocity shows the hard animations, standing and crouching, and the get-hit states' branches
  for 5030 and for 5051 and 5052 are reached only with a y velocity [read: char.go 7879-7891, 11203-11207; run: probe
  57, the ground rule, for back, up and diagup, high and low, standing and crouching, with and without 5051 and 5052;
  the fall and air rules are read only].

**The hit pass in full** (read for step 1c.0, char.go and system.go at v1.0.0). The runtime's port of it is held by the
harness's hit cases, IKEMEN GO's own functions on random hits, and tick for tick by probes 55 (hits on the ground, juggle
points, `hitonce`), 56 (guard distance), 58 (falls, juggles in the air), 62 (guard), 63 to 65 (custom states), 70, 71 and
75; `docs/port-map.md` says of each function what no check catches. A mark below names a run made for that rule alone.

- **Where it sits in the tick.** `System.action`: the round state (`stepRoundState`), the stage, the players' x
  limits from the camera of the tick before, every entity's turn (`CharList.action`), then `globalCollision` and
  `globalTick`, then the camera, then every entity held to the new limits (`xScreenBound`) [read: system.go
  2794-2930]. `globalCollision` trades projectiles first (`tradeDetection`), then `CharList.collisionDetection`:
  **push for every player, then the rebinding of those pushed, then player hit detection, then projectile hit
  detection**, all in one order, `sortedOrder`: a player with a ReversalDef first, then one with a HitDef, then the
  rest, each group by id [read: system.go 2677-2685, char.go 14158-14214]. So a hit sees positions after push and
  before the camera and the screen bound; the round's checks of this tick (the countdown, the time over, the KO's
  decision) ran before the turns, and see the hit only on the next tick. The runtime has the same order up to push
  (`world.gd` `tick`, `global_collision`).
- **One getter against every attacker** (`hitDetectionPlayer`, char.go 13432-13657): the getter's being-hit flag
  (`CSF_gethit`) is cleared, then each attacker in run order, not itself, not in standby, with an active attack
  (`atktmp`) and whose HitDef's `affectteam` admits the getter:
  - an attacker in move type A puts the getter in guard distance (`inguarddist`) when the x distance, times the
    attacker's facing, is under `guard.dist` in front and over minus its back value; y and z count when 0;
  - a helper's juggle points are its own (run: probe 82, case C); `inheritJuggle`, IKEMEN GO's own parameter, would take its parent's or root's;
  - **juggle**: the attack may land when `nojugglecheck` is asserted, or its `juggle` cost is at most the points the
    getter has left against this attacker (`ghv.getJuggle`, from `airjuggle`), or, for an IKEMEN GO character, the
    getter was not already hit this tick, or, for a MUGEN character, the getter is not yet its target;
  - then: `hitonce` not spent, not already a target of this HitDef, the ReversalDef rule, and `hittableByChar`;
    then the z overlap, then **Clsn1 of the attacker against Clsn2 of the getter** (`clsnCheck`, `p2clsncheck`);
    then `hitResultCheck`, which gives 1 (hit), 2 (guard), a negative value for a ReversalDef or a hit of type
    None, or 0 (no hit);
  - on a hit or a guard the attacker's `MoveContact` type and time are set (`mctype`, `mctime` -1); on a hit of a
    type other than None its hitpause is `max(1, pausetime[0] + hpfix)`, on a guard `max(1, guard.pausetime[0] +
    hpfix)` (`hpfix` 1 for MUGEN 1.x and IKEMEN GO characters); `hitonce` above 0 is spent; `unhittabletime[0]`
    is set; the counts of unique hits rise;
  - **on a reversal** (13552-13622) the attacker takes no damage and keeps its state: its HitDef is spent, its contact is a
    reversed one (`MoveReversed`; its `MoveContact` reads 0), it cannot be hit for `pausetime[0]` + 1 ticks, its
    get-hit values take the fall group and the reverser's ids, and it waits `max(1, pausetime[1] + hpfix)`; `hittmp`
    becomes -1, so that it leaves no target list. The reverser gets a hit's `MoveHit`, count, target and `p1stateno`, and
    its ReversalDef is not spent while `hitonce` is 0, but does not take the same attacker twice [run: probe 71].
- **Who wins when two attacks meet** (`hittableByChar`, char.go 10706-10790): an enemy that cannot be hit by the
  attribute (`attrCheck`) wins; one whose HitDef already hit the getter loses; one with no valid attack loses; a
  ReversalDef wins against a HitDef of any priority that has its attribute, Clsn1 against Clsn1, and does not ask its
  hit flags or NotHitBy [run: probe 71]; of two ReversalDefs one must have a HitDef's `attr` too; then **priority**: the lower loses, the higher wins unless the lower's attack
  also connects (`countercheck`); at equal priority the types decide (`Dodge`, `Miss` give way; `Hit` trades), and
  `Rand(0, 1)` decides when the enemy's `unhittabletime[0]` is above 0, the getter's `hitonce` is not 0 and the
  enemy's attack also connects (char.go 10776-10781). `unhittabletime` is IKEMEN GO's parameter (outside the scope):
  for a MUGEN character it is its default, `pausetime[0] + 1` for both sides when the attribute is a throw (`AT`) and
  for the target alone with a ReversalDef, -1 otherwise (char.go 983-998), and a throw's `hitonce` is 1 by default; so
  under the scope the draw is between two throws [run: probes 26 and 26b, both outcomes, on the runtime too].
- **The hit's result on the getter** (`hitResultCheck`, char.go 10792-11716), in order:
  - no hit when a projectile's owner is lying down, when `p2stateno` meets a getter already changing state, when
    `p1stateno` meets an attacker already hit, or when the getter was already hit by a throw this tick;
  - guard: possible when the attack is not `unguardable`, the getter's guard flag (`SCF_guard`) is set and it is not
    already hit unguarded; an `autoguard` getter switches between high and low; the result is a guard when
    `guardflag` matches the getter's state type (H standing, L crouching, A in the air; L-type lying not counted) and
    the getter survives the guard damage, else a guard KO (`guardko`): an ordinary hit, with `guard.kill` for `kill`
    [run: probe 62, its cases and run k, whose KO is of win type Cheese];
  - `kill` (or `guard.kill`) is copied to the getter, and forced when earlier hits of this tick already reach its
    life;
  - **HitOverride**: the getter's first override slot whose time, attribute, SCA, `guardflag` and `guardflag.not`
    match takes the hit; `missonoverride` (or a `p1stateno`/`p2stateno` with it, by default) makes the attack miss.
    The SCA is the attacker's state type, not its HitDef's. The hit does everything else to the getter, guarded or not,
    but it makes it no target, binds it to nobody and turns it nowhere [run: probe 70]. The slot's `guardflag`, `guardflag.not`, `keepstate` and
    `forceguard` are IKEMEN GO's own, out of scope: a controller that has one is refused, and no run holds them;
  - **`p2stateno`**: the getter changes into the attacker's state (`stateChange1`, with the attacker's player number
    unless `p2getp1state` is 0), in move type H. Its code runs first on its own next turn, so on the hit's tick it is in
    the new state with its old action [run: probes 63 to 65]. While it is in another's states its own -3 and -1 do not
    run, and its -2 does. Its place, speeds and sizes go into the owner's units with the change, and back with the next;
  - the getter's get-hit values (`ghv`) are reset but for those that stack, then set from the HitDef: attribute,
    id, the guard velocities, the fall group, hit, slide and control times, the down recovery time (the getter's
    `liedown.time` by default), the animation types, the min, max and snap distances, the rest that triggers read;
  - the getter is flagged as being hit (`CSF_gethit`), takes the HitDef's friction, and **its damage** is computed
    on it (`computeDamage`, the defence before the cap and the KO): life, and red life and dizzy points on a hit,
    red life and guard points on a guard, the latter three off under the pin (below);
  - the fall flag and the velocities (`ground.velocity`, `air.velocity`, `down.velocity`, guard velocities), power
    (`getpower`, `givepower`), the counter-hit flag, score and combo counts, the spark's position (saved for
    `MoveHitVar`), **the hit or guard sound** (`hitsound`, `guardsound`) and the spark; `hitonce` drops the
    attacker's other targets; juggle points are inherited and spent; the two are added to each other's lists; low
    and high animations flip when hit from behind; the target's palette effect and the screen shake start; the
    corner push is set.
- **The same tick's `Char.tick`** (char.go 12477-12673), for each entity in run order: the animation steps unless
  in a pause or a hitpause (or `animatehitpause`); bind time steps; a HitDef that made contact updates its state
  type; the targets this tick's hits added are taken from their buffer; `MoveContact`'s time becomes 1 and the hit
  or guard count rises by `numhits`; **a getter flagged as being hit changes to its get-hit state**: move type H,
  its hitpause cleared, then 150/152/154 when it guarded (by state type) [run: probe 62], 5080 lying on the ground, 5070 tripped,
  5000 standing (forced standing or crouching by `forcestand`/`forcecrouch`; a crouching hit that kills goes to
  5000), 5010 crouching, else 5020, each in the attacker's states when `p2getp1state` holds; a HitOverride's state
  after that, in the getter's own states, so that PrevStateNo reads the get-hit state [run: probe 70]; then, outside a pause, **the hitpause counts down** (a MUGEN character's persistent counters are
  reset when it ends during a ChangeState), and a getter lying down with `down.recover` shortens its recovery time
  by `RandI(1, (time + 1) / 2)` on each tick a key is first pressed [run: probe 58, the changes into 5080 (run
  d), 5070 (run c) and 5020 (runs b and g); the fast recovery, probes 25, 58i (run n) and 73 (run j)].
- **The KO's slow motion.** At the round's KO, `sys.slowtime` takes `slow.time` (60 in the release's `fight.def`)
  [read: system.go 2482]. While it is above 0, the round is over (intro below 0) and the timer is not at 0, each
  frame's speed is multiplied by `slow.speed` (0.25), easing back to 1 over `slow.fadetime` (45), unless
  `GSF_nokoslow` is asserted, and `slowtime` counts down [read: system.go 2925-2948]. A logic tick then takes up to 4
  frames (`addFrameTime(turbo)`, 4124): a replay's inputs, which are by frame, land on later ticks, and the T line's
  frame runs ahead of its tick. The states run once a tick, on its first frame, and the collisions and `Char.tick` on its
  last; but **`CharList.update` (the interpolation, the camera's tracking, the KO sound's echo), the camera and
  `CharList.xScreenBound` run on every frame**. So the camera takes several of its smoothing steps in one tick, and
  what the next tick reads from it (the x limits, ScreenPos, the edge distances) is not what one step a tick gives; and
  the echo, counted in frames, comes 17 and 40 ticks after the KO, not 59 and 119 [run: probe 59, the T, K and Z lines;
  run o, `nokoslow`, 59 and 119]. A character reads the slow motion itself only through IKEMEN GO's own
  `GameVar(slowtime)` [read: bytecode.go 4094].
- **Red life, dizzy and guard points are off under the pin.** Each is on only when the fight screen shows its bar
  (`redLifeEnabled`, `dizzyEnabled`, `guardBreakEnabled`, char.go 8923-8975), which `main.lua` sets from
  `Options.RedLife` (0, pinned), `Options.Dizzy` and `Options.GuardBreak` (0 in IKEMEN GO's defaults, which the pin
  keeps) [read: main.lua 966, script.go 6556-6578, `defaultConfig.ini` 50-53].

## 11. The camera and the screen's bounds

Read in system.go 2794-2918, camera.go 110-509 and char.go 10031-10052, 12257-12310; run where marked, by probes 45
(the camera and the bounds, `oracle/probes/p45-camera.md`), 44 (push and the bounds, `p44-push.md`) and 46 (Bola's
state 1700, `p46-1700.md`), on the oracle's stage and vgbolagold's (both: boundleft -100, boundright 100, tension 50,
verticalfollow 0.2, floortension 0, screenleft and screenright 15, no zoom).

1. **The tick's start:** `ResetTracking` empties the camera's reach (leftest, rightest, highest, lowest and the two
   velocities), and on a tick frame the x limits are set from the camera as it stands: `xmin = camera x - halfWidth /
   scale + screenleft`, `xmax = camera x + halfWidth / scale - screenright` (camera x - 145 and + 145 here), made
   equal at their middle if they cross, snapped to the camera's minLeft and maxRight within 0.0001 [read].
2. **Each player's actionRun** clamps its x to `[xmin, xmax]` (`xScreenBound`, with its Width edge, when its
   screenbound flag is set) and to the stage's leftbound and rightbound: so against the camera of the tick before
   [run: probe 45, P1 held on tick 468 at -219.5, the previous tick's camera -74.5 less 145].
3. **charUpdate:** after every player's turn, `CharList.update` runs each player's `update` and `track`; `track`
   widens the camera's reach to the player's interpolated x (`interPos`) plus its edges, and takes the edge player's
   velocity, when its movecamera flags are set (by actionPrepare each tick, unless ScreenBound clears them) [read; run:
   probe 46, Bola's ScreenBound with movecamera 0 holds the camera still while P1 swings past its tension zone, until
   time 20, or 50 when var(11) is set]. `interPos` is the position after the player's turn, but on the tick after a
   push it is the position as posUpdate begins, after the state's controllers and before the velocity's step
   (posUpdate sets it, char.go 9803; `update` keeps it while `pushed`, 12432-12441) [run: probe 44g, the camera replayed with that reading on 298 ticks, 0 differ; with the
   position after the turn, 21 differ; probe 44h, a PosAdd on each tick after a push: the K line's tracker is the
   position after the PosAdd on all 37 such ticks, never the position at the start of the turn]. The interpolation waits in a pause and in a hitpause (acttmp).
4. **Collision** (push among it: probe 44), then **`Camera.action`**, the fighting view with no zoom: the target edges
   move so that the leftest is `tension` inside the left edge and the rightest inside the right, within minLeft and
   maxRight; a span wider than the screen is narrowed keeping the players `screenleft` and `screenright` inside the
   edges; y aims at the highest player times verticalfollow; the edges move to the target by 5% three times, at least
   1/10 pixel, at least as fast as the edge player; the round's first move snaps. Then `Update`, x lowered to a quarter,
   and the x limits set again [run: probe 45, the camera first moving on tick 418, following the players' middle once
   they span the screen, held at its bound 100; at 640 the two-player limit holding P2 at 165.75; the camera's x a
   multiple of 0.25; probe 46, its x on tick 420 (-5.75) as the three steps give it].
5. **The tick's end** (system.go 2918): every player is clamped again, `CharList.xScreenBound`, against the new limits
   [run: probe 44j, P1 put back first at the previous tick's camera x - 145 by actionRun's clamp, then at the tick's
   end at the new camera's; P2, standing, pulled in by its own clamp as the camera follows P1 off the screen].
6. **A push** moves the players apart by their size boxes' overlap, half each with equal weights and factors, then
   clamps both with `xScreenBound` [run: probe 44: pushed on the ticks both boxes overlap, 1.2 a tick on average for a
   walk of 2.4 into a player standing; the corner holding at -245; PlayerPush 0 letting a walk pass through; a long
   PosAdd past a player with boxes clamped and clearing it, no push; the runtime equal to IKEMEN GO on all ten of
   probe 44's scenarios in the three forms].

The camera's scale is carried and the T line does not show it: `action`'s new scale is 320 over the edges' width,
with no lower bound, and the width rounds to 320.00003 on real ticks, so the scale is 0.9999999 there [run: probes 44,
45 and 46's traces replayed; the runtime equal on them]. Before the camera's first move it is 1. The y smoothing reads
the window's height over the game's (`sys.heightScale`, system.go 686), 3 under the pin [run: a height scale of 1
planted in the runtime changes 160 values of probe 43's world].

The T line's camera x and y are `sys.cam.Pos` after `Update`. What the camera carries across ticks, for a seed, is
listed on probe 45's page.

## 12. A pause [read: char.go 9155-9253, 11717-11920, 12338-12428, 13236-13319; run: probe 67, each rule; probe 68]

1. **Two timers for the whole match**, SuperPause's and Pause's; the second waits while the first runs. A call on tick T holds from
   T + 1 to T + time.
2. **A character is held** unless it has a move time left of the kind that runs. One that is held runs states -4 and +1 alone, does
   not move and is still hit. What the start of a turn clears it keeps, its Width among it, so it pushes with the width of its last turn. Nothing of its own counts down but its unhittable time. Its move time counts down on its
   own turns, not in its hitpause.
3. **A later call replaces the one that runs**, a shorter one too, and time 0 ends it. Of two on one tick by two characters the longer
   holds, whichever comes first; one from another's state always holds. A call that is not taken still gives its caller
   the move time, and still writes `endcmdbuftime`.
4. **A character in move type H has no move time** once no pause runs: one that calls a pause then is held with the rest. A hit
   in a pause gives the one that is hit its shake as a move time.
5. **Damage waits for the turn of the one that is hit**, so in a pause it adds up, and the KO with it.
6. **`p2defmul`** is multiplied into the defence of every opponent that is in move type H at the end of the tick, after the
   hit of that very tick, and lasts until its first turn out of it. Written as 0 or less, or not written, it is
   `super.targetdefencemul`, 1.5.
7. **Commands**: keys are read in a pause. A command found while a character is held is there on the first tick after it only when it
   was found in the last `endcmdbuftime` ticks; more than the pause's time counts as 0. The automatic turn waits.
8. **The guard**: a held character guards when it holds back, with no guard state to pass through, and what it asserted on its last turn
   (NoStandGuard, Unguardable) lasts.
9. **The corner does not push** while a super pause runs, and does in a pause.
10. **SuperPause also** makes its caller unhittable for its time and one tick more (`unhittable = 0` leaves it out), gives power
    and plays its sound at once, and makes an explod, common action 100 unless told, that no pause holds and NumExplod does not count.

## What this page does not yet cover

- Of a projectile: `projstagebound` on a stage wide enough to reach it, `hitonce` and `p1stateno`, an action that does not exist, more than two bodies at once. All four are read and are in the function cases (`docs/port-map.md`, "Projectiles").
- A projectile that a blow with `P` in its `hitflag` has taken away, met by a second body on the same tick: read, and no run has it. The function cases have up to four bodies and do not count this one.
- A hit among more than two characters: which of several attackers' hits lands first, and a character with two targets.
  No run on IKEMEN GO has a third player that hits; of the runtime, the harness's cases hold the lists of several targets.
- The camera with zoom, Follow and Free views, and the y tension (`ytensionenable`, a negative verticalfollow): no
  stage of the oracle's sets them.
- Helpers of type player and `keyctrl` beyond the conditions above.
