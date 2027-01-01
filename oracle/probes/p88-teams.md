# Probe 88: who else is in the match, constants and distances

The first part of step A (docs/benchmark-count.md): the triggers `NumEnemy`, `Name`, `P3Name`, `P4Name`, `TeamMode`, `PowerMax`, `AILevel`, `RootDist`, `ParentDist`, `Const720p`, six constants, and the redirect `partner`. In a fight of one against one almost every one of them has only one answer, which a wrong port could give too. So this is two against two, of four characters with constants of their own, two of them on 640 units and one of the time before MUGEN 1.0.

## Read, not run (IKEMEN GO v1.0.0)

- **`NumEnemy`** counts the players, not their helpers, of the other side who are in the match, the dead too (char.go 5674-5684, 5178-5198).
- **`Name`**, **`P3Name`**, **`P4Name`** compare names in lower case, and are never undefined (bytecode.go 2724-2741). P3 is the first partner; P4 the second of the enemies in P2's order, which the reading also settles.
- **`partner`** is the nth other player of one's side, by player number (char.go 5056-5082). Who is a helper asks for its player's. With none, what follows is undefined.
- **`TeamMode`** is the side's: single, simul or turns (bytecode.go 2350-2356).
- **`PowerMax`** is `data.power`, a helper's its maker's (char.go 3740, 6901). **`Const`** of `data.power` and `data.liedown.time` are whole numbers as written; the velocities and `movement.airjump.height` are in the units of who asks (bytecode.go 2447, 2461, 2633, 2641, 2679). **`Const720p`** is as `const240p`, of 1280.
- **`AILevel`** is the player's level as a whole number, 0 for a person; for a helper of a character of MUGEN 1.0 or later always 0 (char.go 5201-5209, bytecode.go 2160-2165).
- **`RootDist`** and **`ParentDist`** are as `P2Dist` to who the helper's player and maker are; undefined for a player, and for who has lost its maker (bytecode.go 2989-3000).

## The fixture

`tests/synthetic-fixtures/vgteam`. From 150 on each has a helper that moves, turns round after 30 ticks and ends after 60; it makes one of its own, which is held for 15 ticks and outlives it. State +1 keeps what every trigger says, for players and helpers, on every tick.

| Run | Who | Flags |
|---|---|---|
| `p88` | a and c against b and d | `-p1 a -p2 b -p3 c -p4 d -tmode1 1 -tmode2 1` |
| `p88t` | a against b, whose side has d waiting | `-p1 a -p2 b -p4 d -tmode2 2` |
| `p88a` | a against c, both played by the engine | `-p1 a -p2 c -p1.ai 2.9 -p2.ai 5.7`, on the headless build alone |

## Expected

`p88-check.py` holds every value, written before any run. What it says in words:

- two against two: `NumEnemy` 2; the partner is c for a, a for c, d for b and b for d; `partner(1)` nobody; P2 and P4 the nearer and the farther enemy;
- turns: a's own mode is single and the other's turns; no partner for b though d waits, and one enemy for a;
- played by the engine: 2 and 5, for 2.9 and 5.7; a's helpers 0, c's 5;
- the distances from where both stood at the end of the tick before, whole numbers for c's helpers alone.

Least sure of: whether `d`, who waits in turns, counts as b's partner (`sys.chars[3]` may hold him by then), and the levels, which the replay of a run may set again.

## Run (2027-01-01)

The first run, on the headless build, agreed with the page in the fight played by the engine (180 checks) and not in the two others. The check had four things wrong, each found in IKEMEN GO's source after the run, and was corrected:

- **`PowerMax` in a team is the side's.** With `Team.PowerShare`, which the pin leaves on, every player of a side gets the greater of its first and its last player's `data.power` (system.go 4233-4246): 3000 for a and c, 4000 for b and d. `Const(data.power)` stays one's own. This is new to the port: the limit that power is held to is the same value.
- **Undefined equals undefined.** `RootDist x = RootDist x` of a player is true, for both are read as 0. So a distance to nobody cannot be told from a distance of 0 there.
- **Who acts before has moved already.** A helper reads its player and its maker where they are after their step of this tick, not where they stood. One that ends itself on a tick makes that tick's step, and is still found on it.
- **The nearest enemy changes.** d comes nearer to a and c than b, so P2 and P4 change places; the check had held them fixed.

Corrected: 4,088, 2,126 and 180 checks, 0 differ. Stock equal on 1,860 and 1,000 lines. d, who waits, is neither b's partner nor counted, and the levels are as given.

`TestTeamProbe`: 0 differ in the three forms, all three runs. `p88a` is compared from tick 149, for until the case begins the engine presses keys of its own for both, and without the generator, which those keys draw from: the runtime presses nobody's keys.

Two things of the runtime's were wrong in a team, and are corrected: the ids go to the left side's players first and then to the right side's (System.initPlayerID, system.go 2160-2199), not by player number; and the power's limit.
