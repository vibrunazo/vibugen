# Probe 81: Bola's 3200 (Bola Atomica) and 1200 (Teleport)

Bola against Bola, both with 3,000 power, on `vgbolagold`'s stage with vibugen's common states. Probe 79 has the first of his moves with a helper, 1210. These are the next two, and the electrons that 3200 leaves with him, which state -2 makes. His fourth, 3020, has a helper that hits, and
comes with a helper's blows. Written before any run; the results are at the end.

## His code, read

L is `var(20)`, his level, 0 to 3.

1. **3200**, a + b on the ground (hiper.sts 654-716), for 1000 + 1000 L of power, taken as he enters it, on tick T.
   - T + 1: a helper 8000, in state 8000, at his own place (`floor(const(size.yscale))` is 0: his scale is 0.45), with a palette effect of its own, its action 8000 + L.
   - T + 20: a super pause of 40, which holds everybody, him and his helpers among them. So his time 21 is on T + 60.
   - T + 69, his time 30: L rises by one, and `var(21)` is the new L.
   - T + 99, his time 60: he goes to state 0.
2. **8000** (hiper.sts 717-775) holds itself 18 above him (40 times 0.45) by `BindToParent`, set again on each tick: it is at his place on T + 1 and 18 above from T + 2. It ends at its time 40. The pause holds it from T + 20 to T + 59, so its last tick is T + 80. With L at 2 it makes two explods. If he is hit before its time 40 it ends then.
3. **The electrons** (ss.sts 1366-1470; ele.sts 23-346). State -2 makes those of his level, one a level, `ID` 10 L + 1 to 10 L + L, whenever they are not there, but in 3200 only from time 30. State -2 runs before his state, so they come on T + 70, in state 7100. They have `keyctrl` 1, and no control. Each holds itself to him, with `BindToParent`, on an
   orbit of its own. **An electron of another level ends on the tick his level changes**: its turn comes after his, so the last tick of the ones before is T + 68.
4. **1200**, x + a with control, at level 1 or more (especial.sts 209-333), for 1,000 power, on tick T. On its first ten ticks, times 0 to 9, each with forward held adds 20 to `var(11)` and each with back takes 20 off; each with up takes 10 off `var(12)`, as long as that leaves him above -200, and each with down adds 10. On T + 11 he is moved by the two, x along his facing, and not
   below the ground. On T + 16 he goes to 50, for his state is of type A, with control.

## The runs

- **p81a**: player 1's 3200 twice, to level 2. Player 2's, whom player 1 walks up to and hits after the pause. Player 2's again, then his 1200, back and up.
- **p81b**: both press a + b on the same tick, so there are two super pauses on one. Then player 1's 1200, forward and up, past player 2; a second from the air, back and down; and player 2's own, forward, which is to the left.
- **p81c, p81d**: two generated fights (`fight-gen.py`, seeds 81 and 82, never down with a and b), 2,400 frames. Nothing is expected of them but that the runtime does the same.

## Expected

`p81-check.py` holds the four points for a and b: the power, the ticks and the ids of every helper, where 8000 is, where 1200 takes him.
