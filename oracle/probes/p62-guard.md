# Probe 62: the guard

Milestone 1c's fourth step. The reading and the expectations were written before any run; the results are at the end.
IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

## What IKEMEN GO does, read

1. **Guard distance** (13455-13486). In hit detection, an attacker in move type A puts each opponent within its HitDef's
   `guard.dist` in guard distance for the next tick. Strictly within: at the distance itself it is not. Before any HitDef
   the distance is the character's `attack.dist`, 160 by default. `guard.dist` with one value sets the back distance to 0.
2. **May it guard** (11961-11969), once a tick, a hit pause included: control or state 52 in move type I, or any guard
   state; back held; and not the no-guard flag of its own state type. **This does not ask for guard distance**, so a
   player walking back guards an attack that hits on its first tick, straight from state 20.
3. **The guard's start** (11741, 11974): with control, in guard distance, out of the guard states and not lying: 120.
4. **In a guard state the answer is always yes** at the end of the tick (12332-12334), back held or not, flag or not. So a
   second hit that comes in the push back is guarded with back let go.
5. **Is the hit guarded** (10846): the answer above, no `unguardable` on the attacker, and the HitDef's guard flag for the
   getter's state type.
6. **A guarded hit** (11084-11107, 11357-11379, 11556-11572, 11705-11713): `guard.pausetime`, `.hittime`, `.slidetime`,
   `.ctrltime`, `guard.velocity`; in the air `airguard.ctrltime` and `airguard.velocity`. The second value of `damage`,
   `getpower` and `givepower`. `guard.sparkno`, `guardsound`, `guard.cornerpush.veloff`. For a MUGEN character
   `guard.hittime` is `ground.slidetime` when absent (881), where Elecbyte's documentation says `ground.hittime`.
7. **The state** (12590-12601): 150 standing, 152 crouching, 154 in the air, unless the guard's damage kills: then the
   get-hit states of an ordinary hit, and win type Cheese (8759).
8. **The guard's end** (12024-12028): the engine leaves 140 itself when its animation is over, to 0, 11 or 51.

## The fixture

`vgguard`, P1 at -70 facing right and P2 at 70 facing left, put back there before each case. P1 attacks by game time; P2
guards by the keys of the input, through the engine's own guard. The attack's box is 200 across, from 10 to 160 above the
ground. Unless a case says so, its HitDef comes on the state's time 8 (6 against a guard in the air), with
`guardflag = MA`, damage 40 and 12, `pausetime` 6 and 8, `guard.pausetime` 5 and 9, `guard.hittime` 14, `guard.slidetime` 6,
`guard.ctrltime` 10, `airguard.ctrltime` 7, `guard.velocity` -5, `airguard.velocity` -1, -4. Every number
differs from the default it would have, so a value read from the wrong parameter shows. The animations 120 to 142 last 5
ticks.

## The cases, runs p62, p62o and p62w

The attack starts on tick T. P2's states are written `state:first tick after T`; "..." is where the page expects nothing
exact. The same table, with what differs in the other two runs, is in `p62-check.py`, which compares a trace with it.

| Case | T | What | P2's states | Life lost |
|---|---|---|---|---|
| a | 204 | a standing guard, raised first | 120:2 130:6 150:8 151:18 130:32 140:46 0:51 | 12 |
| b | 280 | a walk back straight into a hit; no guard parameter but the common spark | 20:-5 150:0 151:9 130:17 140:31 0:36 | 12 |
| c | 356 | a crouching guard against a low attack | 10:-12 11:-10 120:1 131:5 152:8 153:18 131:32 140:46 11:51 12:56 0:58 | 12 |
| d | 432 | a crouching guard against a high attack: hit | 10:-12 11:-10 120:1 131:5 5010:8 5011:17 120:30 140:31 0:36 | 40 |
| e | 508 | a standing guard against a low attack: hit | 20:-5 120:1 130:5 5000:8 5001:17 120:30 140:31 0:36 | 40 |
| f | 584 | down held in the shake of a standing guard, let go in the push back | 20:-5 120:1 130:5 150:8 153:18 130:32 140:46 0:51 | 12 |
| g | 660 | down let go in the shake of a crouching guard | 10:-12 11:-10 120:1 131:5 152:8 151:18 130:32 140:46 0:51 | 12 |
| h | 746 | a guard in the air, back held to the ground | 40:-10 50:-7 120:1 132:5 154:6 155:16 130:46 140:55 0:60 | 12 |
| i | 844 | the same, back let go before the ground | 40:-10 50:-7 120:1 132:5 154:6 155:16 52:46 0:51 | 12 |
| j | 942 | a guard in the air against an attack of guardflag HL: hit | 40:-10 50:-7 120:1 132:5 5020:6 ... | 40 |
| k | 1046 | a guard in the air that nothing hits, held to the ground | 40:-10 50:-7 120:1 132:5 130:31 140:46 0:51 | 0 |
| l | 1130 | the same, let go in the air | 40:-10 50:-7 120:1 132:5 140:9 51:14 ... | 0 |
| m | 1204 | guard.dist = 140, the distance itself: no guard, a walk back | 20:3 0:15 | 0 |
| n | 1268 | guard.dist = 141: a guard | 120:3 130:7 140:15 0:20 | 0 |
| o | 1332 | no hit: down held and let go in 120, 130, 131 and 140 | 120:3 130:7 131:12 130:18 140:25 10:27 11:29 12:35 0:37 | 0 |
| p | 1406 | nostandguard while back is pressed in guard distance: it walks, and is hit | 20:3 5000:8 5001:17 120:30 140:31 0:36 | 40 |
| q | 1482 | nocrouchguard: hit | 10:-12 11:-10 5010:8 5011:17 120:30 140:31 0:36 | 40 |
| r | 1568 | noairguard: hit | 40:-10 50:-7 5020:6 ... | 40 |
| s | 1662 | nostandguard on the tick before the hit alone: guarded | 20:-5 150:0 151:10 130:24 140:31 0:36 | 12 |
| t | 1738 | nostandguard on the tick of the hit alone: hit | 20:-5 5000:0 5001:9 120:22 130:26 140:31 0:36 | 40 |
| u | 1814 | unguardable against a guard already held: hit | 20:-5 120:1 130:5 5000:8 5001:17 120:30 140:31 0:36 | 40 |
| v | 1890 | unguardable on the tick before the hit alone: guarded | 20:-5 120:1 130:5 150:8 151:18 140:32 0:37 | 12 |
| w | 1966 | a second hit in the push back, with back let go and nostandguard: guarded | 20:-5 120:1 130:5 150:8 151:18 150:27 151:37 140:51 0:56 | 24 |
| x | 2060 | a second hit nothing guards, in the push back | 20:-5 120:1 130:5 150:8 151:18 5000:27 5001:36 0:49 | 52 |
| y | 2154 | a second HitDef that reads MoveGuarded | 120:2 130:6 150:8 151:18 150:27 151:37 140:51 20:52 0:61 | 24 |
| z | 2252 | a jump out of the push back once control is back | 20:-5 120:1 130:5 150:8 151:18 40:26 50:29 ... | 12 |
| aa | 2356 | guard.kill = 0 at 5 life | 20:-5 120:1 130:5 150:8 151:18 140:32 0:37 | 4, of 5 |

- **p62**, `vgguard` (1.0) against itself: the table.
- **p62o**, `vgguard09` (04,14,2001) against itself: P1's pause is a tick shorter, so its attack ends, and a second hit
  comes, one tick sooner. Everything else as p62.
- **p62w**, `vgguard` against `vgguard640` as P2: the same knock away against half the fall in the world's units, so h and i
  come down 44 ticks after 155 starts and not 30, when back is let go: both land in 52.
- **At the end of each**: P2 at 1 life (aa: `guard.kill = 0` leaves 1 of 5), P1 at 1000; P1's power 430 and P2's 308, from 16
  guarded hits (10 and 8) and 9 others (30 and 20).

**The flags.** p, q and r: each flag refuses a guard its state type would allow. s and v: a flag on the tick before alone
does nothing. t and u: on the tick of the hit it does. w: `nostandguard` does not refuse a guard in a guard state.

**What the triggers give**, recorded in variables on every tick, with the ticks in `p62-check.py`:

| Variable | Trigger | Expected |
|---|---|---|
| 10 | `InGuardDist` | P2: 1 from T + 1 while P1 attacks; in m 0 throughout |
| 11 | `GetHitVar(guarded)` | 1 from the tick after a guarded hit until the next hit that is not |
| 12 | `GetHitVar(hitcount)` | 1 from d's hit to the end: a guarded hit does not touch it, and x's second hit starts at 1 again, since a guard is not being in a combo (10841) |
| 13 | `MoveGuarded` | P1: 1 on the first tick after its hit pause, then one more each tick to 32, the attack's last; 0 after an ordinary hit. In the pause state -2 does not run, and records nothing |
| 14 | `MoveContact` times 1000, and `MoveHit` | the first as 13 for either contact; the second 0 after a guard |
| 15 | hit, slide and control time | 14, 6 and 10; in b 8, 8 and 8; in h and i the control time 7; the hit time counts down |
| 16 | `Const(size.attack.dist)` | 160 for each, the 640 one too: the file's value is its own |

**y.** The second HitDef reads `MoveGuarded` on the state's time 22, 14 there. Its spark is at -10 + 42 from the usual
place, and its velocity -6.

## Run c, the corner

Both press s in the intro, then walk right until P2 is held at 245 and P1 has pushed as far as it goes. Three guarded
attacks on 420, 500 and 580, the last against P2 in the air. The guard does not move P2, so P1 is pushed back:
`guard.cornerpush.veloff = -7`; none given, `guard.velocity`'s -5 times 1.3; `airguard.cornerpush.veloff = -4`. P1's places
from 434, 514 and 592 are in `p62-check.py`. P2's states: `20:150 120:421 130:425 150:428 151:438 130:452` and on.

## Run k, a KO through the guard

Both press a in the intro. P2 has 12 life; the guarded hit takes 12. It does not go to 150 but to 5000, on 208, and 5030 on
217. P1 wins with win type Cheese: 3, or 14 with the perfect bonus, since P1 was not hit. A second round
follows, in which P2 can guard again.

*Added after the first runs, before this one*: they held no key in that second round, so nothing guarded in it. Now P2 holds
back on its ticks 148 to 183 (frames 827 to 862 of the input). P1 attacks there on 67, before the fight starts, when P2 has no
control and cannot guard, and on 153. Expected of P2: `5000:75 5001:84 0:97 20:148 120:154 150:159 151:169 20:180 0:184`, 12
life lost to the second, GetHitVar(guarded) 0 to 159 and 1 from 160.

## Run l, a guard on landing, and noairguard gone a while

*Written after the swap check, before this run*: two rules no case above reads. Leaving out "or state 52" from the guard
flag (11961), or the reset of `noairguard`, changed nothing in the other five runs. Run l is run p62's fixture and attacks
with other keys for P2, who stands idle through the other cases and is hit by them.

A landing puts P2 in 52 after the flag of its tick is set (12034 against 11961), with no control for three ticks. Back is
pressed on the tick after the landing, so only "or state 52" lets it guard. A jump pressed on N is in 50 on N + 3 and in 52
on N + 42 (run p62, case z).

| Case | Keys | P2's states, by tick | Without the rule |
|---|---|---|---|
| b, T = 280, the hit on 280 | up on 237, back 280 to 282 | 0:234 40:237 50:240 52:279 150:280 151:289 140:297 0:302 | 5000 on 280 |
| f, T = 584, the hit on 592 | up on 548, back 591 to 594 | 0:538 40:548 50:551 52:590 150:592 151:602 140:616 0:621 | 5000 on 592 |
| s, T = 1662, the hit on 1662; `noairguard` was last asserted on 1588, in r | up on 1651, back 1661 to 1664 | 0:1596 40:1651 50:1654 154:1662 155:1672 52:1700 0:1706 | 5020 on 1662 |

P2 loses 12 in each. In s it is at -59.76 when hit and falls back from there at -4, .44 more each tick: 28 ticks.

## The shots, stock, run p62

| Tick | What it shows | Opaque pixels |
|---|---|---|
| 216 | a, in the shake: P2 in 150, held on its first element; the spark `S9001` at 64, -40 | 43,344 |
| 2184 | y, the second shake: the spark at 106, -40 | 47,232 |

Each asked for one tick later (probe 31), computed by `p62-predict.py` from the places above.

## Which run checks what

Stock and headless with IKEMEN GO's own common states, then headless with vibugen's (`common/vibugen-common.cns`): the T, E
and P lines of each must be equal. Then the runtime's three forms against the headless trace.

Probe 56's run b (`p56-guard-dist.md`) is made again too, headless with vibugen's states, which had no state 120 when its
trace was stored. Expected: its T and E lines equal stock's on all of its 260 ticks, P2 in 120 on 210 and in 0 again on 216.

**Least sure**: the ticks h, i and k land on; run c's places, which come from a model of the friction; the
second round of run k.

The commands: `VG_CHARS=tests/synthetic-fixtures/vgguard`, `-s chars/vgguard/stage.def`; `VG_STCOMMON=common/vibugen-common.cns`
for vibugen's states; `VG_SHOT=217,2185` on p62's stock run.

## Results (2026-12-23)

**Run.** The first five runs, each on stock, on the headless build, and on the headless build with vibugen's common states.

- Stock against headless: 0 T, E and P lines differ, of 7,314 in p62, p62o and p62w, 2,040 in p62c and 2,442 in p62k.
- Headless against headless with vibugen's states: 0 differ in four runs. In p62k 20 E lines differ, on 257 to 266 and
  283 to 292, in their last field alone, `NumExplod`: the ground effect of the landing in 5100, an explod vibugen's
  states leave out until Explod is ported (their comment says so). It is not the guard's, and the page should not have
  asked for it; the backend refuses `NumExplod` until then, so no character reads the difference.
- As written: every life, both powers, every value and tick of the trigger table, the four flags' cases, run c's
  places, the tick each hit or guarded hit comes on, and in run k 5000 on 208, 5030 on 217 and win type 3 from 209.
- Probe 56's run b: 0 of 780 T, E and P lines differ, 120 on 210 and 0 on 216.

**What the page had wrong**: P2's states between the hits, in 25 of the 27 cases, one tick in run c and one in run k.
Three rules, each then read in the source:

1. 120, 10, 12 and 52 last the whole length of their animation, not one tick less: `AnimTime` is the time less the
   total (anim.go 485), 0 only after the last tick. So 130 comes a tick later, and in h, i and j the hit finds P2
   still in 120.
2. The push back takes P2 out of the 160 of guard distance. When control returns it walks back (the walk reads
   `inguarddist`, 11770) or stands, and does not guard on. A standing guard slides to 160.8 from P1 in a, a crouching
   one, whose friction is greater, to 159.3 in c: c alone guards on, in 131. b goes through 130 into 140 on one tick.
3. With control, down pressed or let go in a guard state goes through the engine's own 10 or 12 first (actionPrepare,
   11758-11767). In o the guard's start puts P2 back in 120 on the same tick, from the beginning of its animation; in
   d and q back is let go on that tick too, and P2 stands up through 12. So 130 and 131 never change into each other
   by their own controllers here.

`p62-check.py` now holds the states as IKEMEN GO has them. They were filled from the headless trace after the rules
were read, so for that trace its 0 differences say nothing; for the other fourteen they do. The first version is in
the commit before the runs.

**Run l**, written after the other five and before its own run: 0 differences in all three traces, and 0 of 5,166 T, E and
P lines differ between them. The runtime without "or state 52" has P2 in 5000 on 280, and without the reset of
`noairguard` in 5020 on 1662, as the table says.

**Run k's second round**: the guard on 159, the life and `GetHitVar(guarded)` as written. Wrong: 130 on 183, 140 on
184 and 0 on 189, not a walk from 180; the attack there is h's, whose `guard.dist` is 320, so P2 is still inside it.

**The shots.** 216 equals its prediction exactly, 43,344 opaque pixels. 2184 did not, for two mistakes of the page,
each then corrected by a rule read in the source, and equals the corrected one exactly, 47,232 opaque pixels:

- `sparkxy`'s x is taken from the getter's edge toward the attacker (probe 60), so 42 more is 42 nearer the attacker:
  22, not 106.
- while `hitshaketime` is above 0, the getter is drawn a unit away from its facing on each odd tick of its state
  (char.go 13010-13013). 2184 is such a tick, 216 is not. Only the picture moves. The arena did not do it for any hit;
  it does now.

The traces `traces/p62-tev.trace`, `p62o-tev.trace`, `p62w-tev.trace`, `p62c-tev.trace`, `p62k-tev.trace` and
`p62l-tev.trace` are the headless runs' with vibugen's states, whole.

**The runtime** (`TestGuardProbe`), in the three forms: 0 differ in the six runs, the sparks' places on the two
shots' ticks among them. The comparison leaves out the dust `system.zss` makes while a hit character slides on the
ground (1,485 X lines in p62), since the backend drops that file (docs/tick-spec.md, state +1).

## What is not checked here

- 130 to 131 and back by their own ChangeState with `nocrouch`, `nostand` or `nohardcodedkeys`, IKEMEN GO's own flags. Without
  control: run g.
- A second attacker on the same tick (10847), and a guarded HitDef of type None: the function cases alone.
- Guard points, red life and `autoguard`: off or refused. MUGEN was not run.

## Run g, three rules no run above reads

*Added on 2026-12-23, written before its own run.* The review of the guard planted two errors nothing caught, and the
third was only read. Both press b in the intro; P2's keys are `p62g.input`'s. T is the tick P1 attacks on.

1. **The slide ends with the hit** (the common states 151 and 153: `time = GetHitVar(slidetime) || HitOver`). Here
   `guard.hittime` is 6 and `guard.slidetime` 20, so only `HitOver` can end it. The attack is a's with `guard.dist = 320`, so that
   P2 guards on. Standing, the friction of .85 stops a velocity below 1 by itself (9835), which the default hit time hid.
2. **The walk back in guard distance asks for the flag of the tick before the last** (11770, 11846): `prevNoStandGuard` is
   saved from the flag after the walk's own test, so a `nostandguard` first asserted on a tick lets the walk start two ticks
   later, and one last asserted on a tick still lets it start two ticks later.
3. **130 and 131 change into each other by their own controllers** only without control: with it the engine's own 10 and 12
   come first (rule 3 of the results above). Every way into 130 and 131 gives control or keeps it, so it takes a `CtrlSet`
   on a guarding character. A player's key alone does not reach it.

| Case | T | What | P2's states |
|---|---|---|---|
| ga | 210 | standing, the slide longer than the hit | 0:-14 20:-5 120:1 130:6 150:8 151:18 130:24 140:46 0:51 |
| gb | 300 | the same, crouching | 0:-14 10:-12 11:-9 120:1 131:6 152:8 153:18 131:24 140:46 11:51 12:56 0:59 |
| gc | 390 | `nostandguard` from T + 4 to T + 8, back from T + 5 to T + 12 | 0:-14 20:6 120:9 140:13 0:18 |
| gd | 450 | `nostandguard` from T + 1 to T + 3, back from T + 5 to T + 12 | 0:-14 120:5 140:13 0:18 |
| ge | 510 | no hit: control taken on T + 9, down from T + 12 to T + 17, back from T + 3 to T + 24 | 0:-14 120:3 130:8 131:12 130:18 140:25 0:30 |

- **ga**: P2's velocity is -5 times .85 to the sixth, -1.88575, after T + 23, and 0 on T + 24, where P2 is where it was. **gb**:
  -5 times .82 to the sixth, -1.52003, then the same.
- **gc**: P2 is at 76.6 on T + 8, three steps of 2.2 from 70. With the flag of the last tick it would walk on T + 5.
- **gd**: the walk starts and the guard takes it over on the same tick, so only the place shows it: 72.2 on T + 5, 74.07 on
  T + 6, 78.159 from T + 9. With the flag of the last tick P2 would stay at 70.
- **ge**: control is 0 from T + 9 to T + 24 and 1 again from T + 25.
- P2 loses 12 in ga and 12 in gb.

**Run (2026-12-23)**, on stock, on the headless build with vibugen's common states and with IKEMEN GO's own: 0 of 1,710 T, E
and P lines differ between them. As written but for one state: in gd P2 is in 130 on T + 10, where 120's five ticks end;
the page had left it out. The places, the velocities, the control and the lives are as written. Run p62, made again on the
changed fixture, gives its stored trace.

**The runtime** (`TestGuardProbe`), in the three forms: 0 differ in run g. Planted: the walk with the flag of the tick itself,
112 values differ; `|| HitOver` left out of 151, 1,579; of 153, 136.
