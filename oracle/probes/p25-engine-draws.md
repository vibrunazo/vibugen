# Probe 25: the engine's own random draws

Open since probe 5 (`draws.md`): IKEMEN GO draws from its generator outside a character's `random` and `VarRandom`,
and no probe match reached those sites. The Godot runtime must make each draw at the same point, so each is placed here
by the headless build's `G` lines (the generator's state after each tick).

## Set-up

`tests/synthetic-fixtures/vgdraw` against itself on vibugen's stage under the pin, seed 12345, on the headless build
(for `G`) and on stock (for `T`, `E` and `P`). Neither the fixture nor IKEMEN GO's `common1.cns.zss` and `system.zss`
draws by itself, so every draw is the engine's. On its first tick with control in round state 2 (A), P1 enters state
260 and, at its state times: 0, an Explod (`random = 40, 20`); 5, a ModifyExplod of it with `random = 10, 10` and no
`postype`; 10, the same with `postype = p1` first; 15, a GameMakeAnim with `random = 30`; 20, a HitDef (id 7, no
hitpause) whose `p2stateno` puts P2 in state 270, lying (type L) for 40 ticks; 22, a TargetDrop with `excludeid = 7`
and `keepone = 0`; 24, the same with `keepone = 1`. P2 presses `a` on ticks 170 and 174.

## Expected, written before the run

Read in IKEMEN GO's source (bytecode.go `explod`, `modifyExplod`, `gameMakeAnim`; char.go `targetDrop`, `tick`), and
the fixture decoded (`vibugen-cns -text`: the ModifyExplod's `postype` comes before its `random`):

1. **A is tick 140.** No draw before it: the `G` lines read 12345 until then.
2. **Tick 140, 2 draws**: the Explod's random offset, one `RandF` for each value given.
3. **Tick 145, none**: a ModifyExplod of a MUGEN character (`mugenversion` 1.0) changes its offsets only after a
   `postype` (`paramLock`), so the random offset is not drawn.
4. **Tick 150, 2 draws**: the same ModifyExplod after `postype`.
5. **Tick 155, 1 draw**: GameMakeAnim's one random value.
6. **Tick 160**: the hit, no draw.
7. **Tick 162, none**: TargetDrop without `keepone` keeps the targets of hit id 7 without choosing.
8. **Tick 164, 1 draw**: with `keepone`, it picks the one target to keep, `Rand(0, 0)`, a draw even with one target.
9. **Ticks 170 and 174, 1 draw each**: P2 is lying (state type L) with its lie-down time set by the hit (60, the
   constant, as it was standing when hit), and a button pressed on that tick shortens it by `RandI(1, (time + 1) / 2)`.
10. **No other draw**: 9 in all. Stock's `T`, `E` and `P` lines are the same as the headless build's.

`python oracle/probes/p25-check.py <out>/p25.trace` counts the draws on each tick and compares them with this list.

Not reached here: two throws on the same tick (`hittableByChar`, one `Rand(0, 1)` when both throws trade, read),
the AI's draws (both players are human), and `AssertCommand` with no command (IKEMEN GO's own controller).

## Result

To be written after the run.
