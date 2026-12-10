# Where every random draw in the probe matches comes from

The Godot runtime has to make every draw from IKEMEN GO's generator at the same point of the tick (plan 6.3), so
each one has to be named before the tick specification is written. This page accounts for every draw in the
probes' Bola against Bola matches: single mode, both players human, no explods with a `random` offset.

## Per tick: 8 draws, all Bola's own

Read with the decoder (`compiler/cns`, `vibugen-cns -text` on `chars/bola-v1.1`), in each Bola's turn:

| State | Controller | Draws per tick |
|---|---|---|
| -3 | `VarSet` `fvar(8) = random`, no trigger (`ss.sts:1945`) | 1 |
| -2 | `VarRandom` `v = 3, range = 100`, no trigger, three times (`ss.sts:274`, `1036`, `1165`) | 3 |
| -2 | `VarRandom` `v = 4, range = 100` when `time = 2` (`ss.sts:281`), between the first two above | 1, only then |

State -3 runs before -2, so each Bola draws three times before its last `var(3)` draw, which is the value traced.
Two Bolas make 2 x 4 = 8 draws, in the order three draws, P1's traced `var(3)`, three draws, P2's traced `var(3)`.

Run, and checked against those numbers:
- Probe 2 fitted 8 draws per tick, with P2's traced draw four after P1's, and one more draw per player on the ticks
  where both states reach time 2.
- Probe 5 put a draw of its own right after P2's traced draw on tick 100. Every later draw moved by one, so the
  three draws before P1's belong to P1's next turn.
- Bola's -2 holds other draws, but they are conditional and do not fire in these matches: `VarRandom` `var(11)` in
  state 816, and `random` in `var(14)`'s flash.

## Before the first traced tick

On tick 1, P1's traced draw is the 15th on the release's stage and the 14th on vibugen's. Before it:
- each Bola's intro state 190 draws once (`191 + floor(random * .002)`): 2;
- tick 0's states, as on every tick: 8;
- the release's stage only: one draw when its music starts. `Music.tryPlay` (music.go 415-417) makes a `RandI(0, 0)`
  call kept "so existing gameplay RNG sequences" do not change. vibugen's stage names no music, so it makes none.

So 2 + 8 + 1 = 11 draws on the release's stage, and 10 on vibugen's, both as run. Tick 0's states draw, then state
5900 clears the variables and state 190 draws the intro, in each character's turn, which is why `var(3)` reads 0 on
tick 0 (probe 10). Bola's state -3 draw sets `fvar(8)`, not `var(8)`.

## Not drawing in these matches

- **IKEMEN GO's nine common ZSS files.** With all nine, with `system.zss` alone and with an empty list, probe 6 gave
  identical `var(3)` and variable hashes on every tick (seed 12345).
- **The AI sites** (char.go 13249-13250, input.go 1893-1904): both players are human.
- **The engine's other sites**, read (char.go, bytecode.go, music.go):
  - `AssertCommand`'s random command;
  - `targetDrop` (keeping one target);
  - `hittableByChar` (which of two simultaneous hits wins);
  - lie-down recovery from button presses (`tick`);
  - `Explod`, `ModifyExplod` and `GameMakeAnim` random offsets;
  - `VarRandom` and the `random` trigger and function.
  None was reached here, except the `VarRandom`s and `random` triggers above. The select screen (random character or
  palette), a random stage, and the motif's dialogue and victory quotes also draw, outside the fight. A command-line
  quick match makes none of those choices.

Since run: probe 25 (`p25-engine-draws.md`) reached the explod offsets (Explod, ModifyExplod, GameMakeAnim), TargetDrop
with `keepone` and the lie-down recovery, and placed each draw by tick with S2's `G` lines: all as read. Probe 26
(`p26-throw-trade.md`) reached the last, two throws on the same tick (`hittableByChar`): one draw, as read.
