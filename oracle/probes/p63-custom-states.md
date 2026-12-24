# Probe 63: custom states and throws

Milestone 1c's fifth step. The reading and the expectations were written before any run; the results are at the end.
IKEMEN GO's lines are char.go's at v1.0.0 unless another file is named.

## What IKEMEN GO does, read

1. **The change of state is made inside the hit** (10968-10983), for a hit that is not guarded. The thrown character enters
   `p2stateno` with move type H and no control. The state is the attacker's, or its own when `p2getp1state` is 0. "The
   attacker's" means the character whose state the HitDef came from (841), not the one who hit.
   The attacker enters `p1stateno` the same way (11652), always in that character's states.
2. **`p2getp1state` alone** (bytecode.go 7664-7668): `p2stateno` sets it, a value of its own replaces that, and it is 0 with
   neither. An ordinary hit reads it too (12571-12573): with 1, the get-hit states are the attacker's.
3. **An ordinary hit on a thrown character** sends it to its own get-hit states (12569-12573).
4. **In another's state** a character skips its own states -3 and -1, and runs -4 and -2 (11927-11953).
5. **Units** (6574-6614): position, velocity and sizes are converted to the new owner's localcoord at the change.
6. **Whose version decides** (3679-3685): in a numbered state the state owner's; in a negative state, and outside the
   states (hit detection, the end of the tick), the character's own.
7. **What a trigger reads:**
   - `GameWidth` and `Const240p`: the state owner's localcoord, from a negative state too (5419, 6142).
   - `Const`: always the character's own, in the state owner's units.
   - `P2Dist`, `P2BodyDist`: cut to a whole number for a version before 1.0, by rule 6.
   - `**`: by the version of the code that runs (bytecode.go 2064).
   - `Command` (bytecode.go 2194-2213): every character matches its keys against every player's commands. The name is looked
     up in the commands of the reader's state owner, which gives its **place in the list**. The answer is the command at
     that place in the list of the state owner of the character asked. The two lists differ when one asks a target that is
     in its own state, and then the answer is another command's.
   - `AnimExist` (5252-5267): in the table of the current action's owner. `SelfAnimExist`: in its own.
8. **`ChangeAnim2`** (4718, 4648-4688): the action from the state owner's table, the character's own sprites. An action the
   table lacks changes nothing. The collision boxes take the size and the localcoord of the action's owner (7827-7849).
   `ChangeAnim` and a Statedef's `anim` take the character's own table.
9. **`TargetDrop`** (8585-8615): lets go of each target whose last hit's `id` is not `excludeID`.

## The fixture

Two characters that throw each other, `vgcusa` and `vgcusb`, with the same states (`vgcus.st`), each its own copy.

| | vgcusa | vgcusb |
|---|---|---|
| localcoord | 320 | 640 |
| version | 04,14,2001 | 1.0 |
| `[Size]` xscale, yscale | 1.25, 0.8 | 0.75, 1.25 |
| "swap" | the key a, fifth in the list | the key b, sixth |
| "pick" | the key c, sixth | the key c, fifth |
| actions of its own | 700, 1022 | 701, 1023 |
| action 1020 | 3, 5, then held | 6, 2, then held |

They stand at -60.125 and 60.125, put back there 14 ticks before each case, and attack by game time. Whoever is attacked
presses a from T + 5, b from T + 10 and c from T + 15, 4 ticks each, in the cases a and f, and holds back in g.

- **p63**: vgcusa is player 1. **p63s**: the players swapped. The same table is expected of both.

## The cases

T is the tick the attack starts on: for vgcusa's attacks, then for vgcusb's. Each HitDef comes on the state's time 2, takes 10
(a throw) or 20, and pauses 4 and 6. The states are written `state:first tick after T`, `/t` for a state of the other
character's.

| Case | T | What | Attacker | Attacked |
|---|---|---|---|---|
| a | 204, 304 | the throw: `p1stateno`, `p2stateno`; ChangeAnim2, ChangeAnim, ChangeState, SelfState | 310:0 1010:2 0:46 (B: 47) | 1020/t:2 1024/t:25 0:33 |
| c | 404, 924 | `p2stateno` with `p2getp1state = 0` | 320:0 0:43 (B: 44) | 1030:2 0:23 |
| d | 484, 1004 | `p2getp1state = 1` alone | 330:0 0:43 (B: 44) | 5000/t:2 5001/t:9 0/t:22 0:60 |
| e | 584, 1104 | the thrower hits again, reach 25 past the middle | 340:0 1040:2 0:49 (B: 47) | A attacks: 1050/t:2 5000:16 5001:23 0:36; B attacks: 1050/t:2 0:63 |
| f | 684, 1204 | `p1stateno` alone | 350:0 1010:2 0:46 (B: 47) | 5000:2 5001:9 0:22 |
| g | 764, 1284 | guarded, with both states named | 360:0 0:43 (B: 44) | 20:-5 120:1 150:2 ... |
| n | 844, 1364 | the thrown character hits back from the thrower's state | 370:0 1070:2 1082:9 0:25 | 1080/t:2 1081/t:9 0:29 (A thrown: 28) |

- **B's 47 for A's 46**: an attacker older than 1.0 pauses a tick less (probe 62).
- **d**: control comes back in the attacker's state 0, and nothing takes it out of there. Its own state -2 does, at T + 60.
- **e**: only the size of the action's owner decides. A's action 1020 is 50 to each side in the world by A's size and 15 by
  B's, so A's second attack lands. B's is 15 by B's size and 50 by A's, so B's second attack misses.
- **n**: the attack comes from the thrower's state, so both states it names are the thrower's: 1081 for the one who hits,
  1082 for the thrower, in its own states.

**What is read**, in the case a at T + 6 (the thrower's action, before any movement). The first number is the character's own
state -2, the second the thrower's state:

| Trigger | B thrown by A | A thrown by B |
|---|---|---|
| `Command = "swap"`, the key a held | 1, 1 | 0, 0 |
| `P2Dist x` | 120.25, 120 | 240, 240.5 |
| `GameWidth` | 320, 320 | 640, 640 |
| `Const240p(100)` | 100, 100 | 200, 200 |
| `2 ** 6` | 64, 32 | 32, 64 |
| `P2BodyDist x` | 93.25, 93 | 186, 186.5 |
| `AnimExist` | A's table | B's table |
| `Const(velocity.walk.fwd.x)` | 2.5 (its own 5, halved) | 5 (its own 2.5, doubled) |

- At T + 11, the key b held: 0 for B, 1 for A.
- `AnimExist` goes back to its own table on ChangeAnim (T + 13) and on the Statedef's `anim` (T + 25), and to the thrower's
  on 1022 (T + 17) for B alone and on 1023 (T + 21) for A alone.
- `playerID(GetHitVar(chainid)), StateNo`, the hit's `id` being the attacker's id: 1010.
- The thrower reads the same of its target: `target, Command`, `target, P2Dist x` (by the target's own version: 120.25; 240),
  `target, GameWidth` and `target, Const240p` (the target's state owner's).
- **f**: the attacker is in its own state and the target in its own, so "swap" of the attacker's list is another command of the
  target's: 1 while c is held, 0 for a and b.
- `NumTarget`: 1 after the first TargetDrop, 0 after the second.
- **The place**: thrown at (60.125, 0), B is at (92.125, -28) at T + 24; A at (76.125, -14), half as far in the world.
- **Life at the end**: A 915, B 895.

The whole table is `p63-check.py`, which compares a trace of the headless build with it.

## Not in this probe

- A throw against a throw: probe 26 ran it on IKEMEN GO; it is compared with the runtime in this step.
- A KO in a state of the other's, and a HitDef from a state -2 while thrown.
- `HitOverride`, `TargetBind`, `TargetState`, a helper.

## Results (2026-12-23)

**Run.** Both runs on stock and on the headless build with vibugen's common states, and on the headless build with IKEMEN
GO's own.

- Stock against headless, and vibugen's common states against IKEMEN GO's: 0 of 4,350 T, E and P lines differ, in each run.
- **As written**: 172 of the 176 values in each run: every state and its tick, every state owner, every trigger.

**What the page or its checker had wrong**, each then read in the source:

1. **The throw of n takes no life.** A hit's damage waits for the character's next tick and is taken only in move type H
   (12056-12058). The state n throws into is an attack, so the 10 are dropped: A ends at 925 and B at 905.
2. **A `W` line gives the place in the character's own units of that tick**, the thrower's while it is thrown. The checker
   compared it as the world's. The place itself was right.

`p63-check.py` holds both corrections; the first version is in the commit before the runs.

The traces `traces/p63-tev.trace` and `p63s-tev.trace` are the headless runs' with vibugen's states, whole;
`p26-tev.trace` and `p26b-tev.trace` are probe 26's two runs, made again the same way.

## State -4 (added after the runs above; written before its own run)

IKEMEN GO runs a character's state -4 on every turn, in another's states too (char.go 11927-11930), just before -3 and -2, and
`Const240p` reads the state's owner (5418-5420, 3669-3671). Vibugen's compiler had taken -4 for a state that runs in the
character's own states alone, and wrote its own width in. So each of the two has a state -4 that reads `Const240p(100)` into
var(50), as its -2 reads it into var(13).

**Expected**, in both runs again: var(50) equals var(13) on every `W` line of both characters, one that has neither included;
so, thrown, 100 for B and 200 for A. Of the other lines nothing changes but the hash of the variables. The engine has a -4 of its own
(`system.zss`, which the runs keep): it adds `GetHitVar(xaccel)`, 0 here, in the states 5030 to 5200 and holds a `keepstate`,
which neither has, so no line can show whether it runs beside the character's.

**Run (2026-12-23), the three arms again, both ways round: as written.** 178 checks each, 0 differ. Stock against headless
and vibugen's common states against IKEMEN GO's: 0 of 4,350 T, E and P lines differ in each. Against the traces of before,
only the hash of the variables changes, on 2,898 lines, and var(50) is new. The stored traces are these runs'.

**The runtime** had it wrong in the plain and the fallback form: 306 values in each run (var(50) and the hash while thrown).
The interpreter was right. With the compiler's fix, 0 differ in the three forms.

## A key pressed in the pause (added after the runs above; written before its own run)

A review of the runtime planted the other's command list stepped without the hit pause's longer buffer, and nothing saw it.

**Read.** In a character's hit pause its commands' time does not run down (input.go 2449), and one completed then lasts a tick
more after it, two for a character older than MUGEN 1.0 (char.go 13290-13311, input.go 2599), in the lists of every player's
commands alike. Which pause: `Char.hitPause` is `hitPauseTime > 0` (9281-9283), the pause of the one who **hits**. One that is
hit has `hitshaketime` in its place, so it gets no longer buffer. The case that has both, a pause of its own and
another's state, is n: the thrown character hits back.

**Added**: in n the thrown character presses the thrower's "swap" for two ticks inside its own pause: vgcusb the key a from
T + 11 to T + 12, vgcusa the key b from T + 10 to T + 11. By the stored traces the pause holds vgcusb's states to T + 13
and vgcusa's to T + 12.

**Expected**, `Command = "swap"` in the state 1081 (var(20)) and in its own -2 (var(10)): for vgcusb 1 on T + 14 and 0 on
T + 15; for vgcusa, the older one, 1 on T + 13 and T + 14 and 0 on T + 15. Without the longer buffer all are 0. Nothing else
of the tables changes.

**Run (2026-12-23), the three arms again, both ways round: as written.** 192 checks each, 0 differ. Stock against headless
and vibugen's common states against IKEMEN GO's: 0 of 4,350 T, E and P lines differ in each. Against the traces of before,
9 lines differ, all from the two keys: the fields of the keys held and of the variables' hash, and var(10) and var(20). The
stored traces are these runs'.

**The runtime** had it right: 0 differ in the three forms. The planted error (`list.step(false, 0)`) gives 6 differing values.
