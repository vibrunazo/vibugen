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

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vgdraw bash oracle/run.sh <release> \
  <run folder> oracle/probes/p25.input <out> -p1 vgdraw/vgdraw.def -p2 vgdraw/vgdraw.def
VG_CHARS=tests/synthetic-fixtures/vgdraw bash oracle/run.sh <release> <run folder> oracle/probes/p25.input <out stock> \
  -p1 vgdraw/vgdraw.def -p2 vgdraw/vgdraw.def
python oracle/probes/draw-count.py <out>/p25.trace 12345 140:2,150:2,155:1,164:1,170:1,174:1
```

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

`python oracle/probes/draw-count.py <out>/p25.trace 12345 140:2,150:2,155:1,164:1,170:1,174:1` counts the draws on each tick and compares them with this list.

Not reached here: two throws on the same tick (`hittableByChar`, one `Rand(0, 1)` when both throws trade, read),
the AI's draws (both players are human), and `AssertCommand` with no command (IKEMEN GO's own controller).

## Result (run 2026-12-10, headless and stock)

**All ten held** (`draw-count.py`: every tick's count as listed). The page's total was wrong as written: item 10 says
9 in all, but its own list adds to 8, and the run made 8.

- `G` read 12345 through tick 139; 2 draws on 140, none on 145, 2 on 150, 1 on 155, none on 160 and 162, 1 on 164, and
  1 on each of 170 and 174; none on any other tick.
- P1 had one target from 160. P2 was in state 270 from 160, of type L from 161 (on 160 its `E` line still shows type
  S: the state's type is applied when it first runs, in P2's next turn), with life 990, until 200, and in state 0 on 201.
- Stock and the headless build gave the same `T`, `E` and `P` lines (260, 520 and 0 lines).

So, for the runtime: each site draws once per value at the point its controller runs (the Explod and GameMakeAnim in
the owner's turn; TargetDrop with `keepone` and an `excludeid` once, even for one target); a MUGEN character's
ModifyExplod draws only after a `postype`; and a lying character draws once on each tick a button or direction is
first pressed, in its `tick()`, while its lie-down time is above 0.
