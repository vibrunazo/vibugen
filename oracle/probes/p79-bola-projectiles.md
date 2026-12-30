# Probe 79: Bola's projectiles

Bola's four states that make a projectile, by keys, Bola against Bola, on `vgbolagold`'s stage with vibugen's common states. What IKEMEN GO does with one is probe 78's reading; this is what his code makes of it. Written before any run; the results are at the end.

## His four, read

1. **3000**, forward and x + y, for 2,000 power (hiper.sts 10-157): from the first tick of element 9 of action 3000 to the end of element 23, 47 ticks, one projectile 7000 on each tick, that lives for that tick. It is a beam 1,000 long at his chest. Its trigger asks `NumProjID(7000) < 2`, and the one before is
   still counted while his code runs. `damage = 4, 1`, `pausetime = 0, 10`: 47 hits, 188 life. The other is held shaking all the while.
2. **3010**, forward and a + b, for all the power he has, 200 at least (hiper.sts 163-247): one projectile 7010 on the first tick of element 8, the 36th, at the edge of the screen behind him, reaching 1,000 both ways. `damage` is 0.07 times the power he had, and it has no guardflag.
3. **1600**, down and b in the air, more than 20 up (especial.sts 700-810): after 20 ticks he drops at 20 a tick, and on the tick he stands on the ground one projectile 7016 is made at the edge behind him, with a box along the ground. `affectteam = B`, `damage = 40`, no guardflag, `hitflag = MFD`: not one in the air.
4. **1210**, back and x + y (especial.sts 335-450): one projectile 1210 on the first tick of element 4 of action 195, the 16th, at the edge behind him. It takes the other to his 12110, `damage = 10`, `kill = 0`, `getpower = 0`.
   **Then he makes a helper.** `trigger1 = projhit(1211) = 1 , =1` reads as if it asked for a projectile 1211, which does not exist; but a number in parentheses is not read (probe 78, rule 9), so it asks whether any projectile of his hit a tick ago. That is two ticks after the contact. On the same tick his var(13) goes up by 360.

A WinMUGEN character's projectile is held one tick less than its `pausetime` says; his are all 0, so none is held.

## The runs

`-p1.power 3000 -p2.power 3000` in all three.

- **p79a**: 3000 on one who stands; 3010 with the power that is left; 1600; player 2's 3000 on one in the air; 1210.
- **p79b**: player 2 holds back: 3010 with 3,000 power, 1600; player 2's 3000, guarded; 1210.
- **p79c**: both press on the same tick: 3000, 3010, 1210. The two beams have the same priority and one hit each, so they cancel each other on every tick, and nobody is hit. The other two have no Clsn2, so each hits. Each 1210 takes the other away, so neither comes to the line of the helper.

## Expected

`p79-check.py` holds it: every projectile's ticks and status, every hit, the life lost, the power, var(13), and how many bodies there are.

## Results (2026-12-29)

**Run** on the headless build and on stock: `VG_CHARS=tests/synthetic-fixtures/vgbolagold`, `VG_STCOMMON=common/vibugen-common.cns`, `-p1 bola-v1.1/bola.def -p2 bola-v1.1/bola.def -s chars/vgbolagold/stage.def -p1.power 3000 -p2.power 3000`. Every T, E and P line both write is equal.

**What stock confirms, and what it does not.** A projectile whose one hit lands, or that is cancelled, is over in that same tick, so it never has a `P` line. All 94 `P` lines of p79a and all 47 of p79b are 3000's beam, and p79c has none, for there each tick's two beams cancel each other at once. Of 3010, 1600 and 1210 stock therefore says only what the `E` lines say: the states, the life lost and the power. When and where each was made, and what became of it, stands on the `J` lines, which only the headless build writes. The runtime is compared with those, the status and the hold among them (`TestBolaWorld79a` to `79c`).

**What the probe cannot show:** that nobody is hit by his own projectile (char.go 13695-13699). Three of the four affect only the other side, which keeps them off him by itself. 1600 affects both (`affectteam = B`), but he is in the air (state type A) as it goes off and its hitflag is MFD, so he would not be hit without the rule either: with it taken out of the runtime all three runs stay equal. Probe 78 and the function cases catch that error.

- **All 29 checks of p79a and all 23 of p79b held.** 1210's helper came two ticks after the contact in both, and var(13) with it.
- **p79c: 27 of 29 held.** The two that differed were the check's: when both are hit by a 1210 each gets 6 of power for being hit. It says so now, and all 29 hold.

The traces `traces/p79a-tev.trace`, `p79b-tev.trace` and `p79c-tev.trace` are the headless runs', whole.
