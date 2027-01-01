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
