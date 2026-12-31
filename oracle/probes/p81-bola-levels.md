# Probe 81: Bola's 3200 (Bola Atomica) and 1200 (Teleport)

Bola against Bola, both with 3,000 power, on `vgbolagold`'s stage with vibugen's common states. Probe 79 has the first of his moves with a helper, 1210. These are the next two, and the electrons that 3200 leaves with him, which state -2 makes. His fourth, 3020, has a helper that hits, and
comes with a helper's blows. Written before any run; the results are at the end.

**Mended after the first run, before the second**: his scale was read from `pokebola.cns` (0.45), which his `.def` does not name; `bola.cns` says 1, so 8000 stands 40 above him, not 18. The check could not read the variables of a `W` line. And in run a player 1 walked up so close that he threw player 2, whose
3200 never came: he now stops 11 ticks earlier. The 8000 of one who is hit was given one tick too few.
The pause was given one tick too early, and with it all that comes after it in 3200; and the push and the ground of 1200 were not thought of.

## His code, read

L is `var(20)`, his level, 0 to 3.

1. **3200**, a + b on the ground (hiper.sts 654-716), for 1000 + 1000 L of power, taken as he enters it, on tick T.
   - T + 1: a helper 8000, in state 8000, 40 above him (his scale is 1), with a palette effect of its own, its action 8000 + L.
   - T + 20: a super pause of 40, which holds everybody, him and his helpers among them. The ticks it holds are T + 21 to T + 60, so his time 21 is on T + 61.
   - T + 70, his time 30: L rises by one, and `var(21)` is the new L.
   - T + 100, his time 60: he goes to state 0.
2. **8000** (hiper.sts 717-775) holds itself there, 40 above him, by `BindToParent`, set again on each tick. It ends at its time 40. The pause holds it too, so its last tick is T + 80. With L at 2 it makes two explods. If he is hit before its time 40 it ends on the tick after: the hit comes when every turn of its tick is over.
3. **The electrons** (ss.sts 1366-1470; ele.sts 23-346). State -2 makes those of his level, one a level, `ID` 10 L + 1 to 10 L + L, whenever they are not there, but in 3200 only from time 30. State -2 runs before his state, so they come on T + 71, in state 7100. They have `keyctrl` 1, and no control. Each holds itself to him, with `BindToParent`, on an
   orbit of its own. **An electron of another level ends on the tick his level changes**: its turn comes after his, so the last tick of the ones before is T + 69.
4. **1200**, x + a with control, at level 1 or more (especial.sts 209-333), for 1,000 power, on tick T. On its first ten ticks, times 0 to 9, each with forward held adds 20 to `var(11)` and each with back takes 20 off; each with up takes 10 off `var(12)`, as long as that leaves him above -200, and each with down adds 10. On T + 11 he is moved by the two, x along his facing, and not
   below the ground. On T + 16 he goes to 50, for his state is of type A, with control; on the ground 50 goes on to 52 in the same tick. Where he comes down within the other's width the two push each other apart, by half each.

## The runs

- **p81a**: player 1's 3200 twice, to level 2. Player 2's, whom player 1 walks up to and hits after the pause. Player 2's again, then his 1200, back and up.
- **p81b**: both press a + b on the same tick, so there are two super pauses on one. Then player 1's 1200, forward and up, past player 2; a second from the air, back and down; and player 2's own, forward, which is to the left.
- **p81c, p81d**: two generated fights (`fight-gen.py`, seeds 81 and 82, never down with a and b), 2,400 frames. Nothing is expected of them but that the runtime does the same.

## Expected

`p81-check.py` holds the four points for a and b: the power, the ticks and the ids of every helper, where 8000 is, where 1200 takes him.

## Results (2026-12-30)

**Run** on the headless build and on stock: `VG_CHARS=tests/synthetic-fixtures/vgbolagold`, `VG_STCOMMON=common/vibugen-common.cns`, `-p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -s chars/vgbolagold/stage.def -p1.power 3000 -p2.power 3000`. Every T, E and P line both write is equal, in all four.

- **First run**: p81b 343 checks, 9 differed, every one an error of the expectation (above, "Mended"); p81a stopped, for player 2 was thrown.
- **Second run**: all 635 checks of p81a and all 343 of p81b held.
- **The runtime** is 0 different from all four, on every tick, in the three forms (`TestBolaWorld81a` to `81d`), every helper with its variables and explods among them: up to 6 bodies and 38 explods at once.

**What they do not reach**: level 3 and its three electrons, for 3200 takes 3,000 power at level 2; the two explods of 8000, which ask for a level of 2 as it begins; 1200 out of a guard state.

The traces `traces/p81a-tev.trace` to `p81d-tev.trace` are the headless runs', whole.
