# Probe 68: Bola's supers from the hold

Milestone 1d, step 2a, on the project's own character. Written before any run; the results are at the end. The rules are probe
67's (the pauses, `HitAdd`) and those of probes 63 to 65 (the throw, a character in another's states).

## The supers, read in Bola's files

From the hold (state 810, probe 65), with 1000 power each:

- **x+y**: 814 (`normal.sts` 1447). On its first tick a SuperPause of 32 with the sound 20,0, and its HitDef; its box comes with
  its action's fourth element, 9 ticks in. The hit, 20, throws the other into Bola's 822 and leaves Bola in 814 until its time
  is 21; then 816, where Bola, whose action shows nothing, is wherever the other is.
- **816**: x and y, with a direction or none, hit again: x is 5, y is 10. The next hit waits for `target, gethitvar(fall.damage)`,
  which the last one set to 41 (814, or x) or 42 (y), and for Bola's action to be 3 or 10 ticks old. 816 ends when the
  other is no longer in 822.
- **down and x+y in 816**: 817, a SuperPause of 40, then a hit of 60 on its second tick, straight down, into Bola's 827, which the
  other leaves on the ground.
- **a+b**: 815. SuperPause 32, a hit of 50 as 814's; the other is in Bola's 823 for 250 ticks, where it takes 8 eleven times
  (LifeAdd, `kill = 0`) and then 10, which kills. Bola's HitAdd counts them.
- Out of 816 and 815: 819, a fall from above, into state 0.

## The runs

Bola against Bola on vgbolagold's stage as in probes 53 and 65, palettes 1 and 2, the seed 4147, both with 3000 power (`-p1.power
3000 -p2.power 3000`).

- **p68a**: player 1 does 814, x with forward, y with up, 817. Then player 2 walks to player 1, throws it and does 815. Player 1
  starts at life 140 (`-p1.life 140`), which the last LifeAdd of 823 takes to 0.
- **p68b**: player 1 does 815, all of it, on a player 2 of full life. Then player 2 throws it and does 814, with no key after it.

## Expected

Ticks are the trace's. The throw is probe 65's: the hold begins on 372. T is the tick a super's key is pressed and its first tick. A
hit in one's own state costs its attacker one tick less than its hit pause, as the hold's 12 do (probe 65), so 25 ticks after the
hit its time is one more than on the hit.

| | Super's player | The other | Life |
|---|---|---|---|
| a, 392 | 814:392, held 393-424, hits on 433, 816:469 | 822/t:433 | 980 on 434 |
| a, 480 | 816 hits (x, forward) | 822 again | 975 on 481 |
| a, 510 | 816 hits (y, up) | 822 again | 965 on 511 |
| a, 560 | 817:560, held 561-600, hits on 601; 816 and in the same tick 819 on 635; 0 on 670 | 827/t:601, 5035:613 | 905 on 602 |
| a, T | 815:T, held 32 ticks, hits on T + 41 | 823/t on T + 41, still there when it dies | 90, then 8 less on T + 102, 112, ... 202, which leaves 2; 0 on T + 222 |
| b, 392 | 815:392, held 393-424, hits on 433, 819:699, 0:734 | 823/t:433, 5110:684 | 950 on 434; 942 on 494 and 8 less every ten ticks to 862 on 594; 852 on 614 |
| b, T | 814:T, hits on T + 41, 816:T + 77, 819 when the other is down | 822/t:T + 41, 5035:T + 115 | 980 on T + 42 |

- **Power**: 3000, 2000 on the super's first tick; 14 more by 480 (seven tenths of the damage), 17 by 510, 24 by 560; 1024 on 560.
- **PauseTime** (the E line's pause): 32 on T + 1 to 1 on T + 32, 40 on 561 to 1 on 600, for both; 0 on T and T + 33.
- **The sound 20,0** on each super's first tick, by the super's player: 392 and 560 in a.
- **The super's spark**, action 100: once for each super, first seen on its first tick or the next.
- **a's end**: the win type is not predicted (the last hit is a LifeAdd in the attacker's state, whose HitDef is a throw).
- **Not predicted**: x, but that the other is thrown behind Bola or in front; the tick of player 2's own throw, h, which the first run
  gives: its walk begins on 800 (a) and 850 (b), and its key is then set to h + 20.

`p68-check.py` holds the table.

## Results (2026-12-24)

Stock, headless with vibugen's common states, and headless with IKEMEN GO's own. Stock against headless: 0 of 7,392 T, E and P lines
differ. vibugen's common states against IKEMEN GO's: 67 E lines, each in the number of explods alone (the falls' dust), as in
probe 65.

- **The inputs.** Player 2 holds player 1 from 886 in a and from 919 in b, where it has to walk right, not left: 815's end puts Bola
  on the far side. Its keys are on 906 and 939. The frames were cut to what the page reads.
- **As written**: every super's tick, pause and sound; every hit, its tick and its life; the eleven LifeAdds and the KO on T + 222.
- **Wrong, five things**, none of them a rule of the pauses:
  - A super's hits give no power: the HitDef's attribute is a hyper attack's, whose share of the damage is 0 (`super.attack.lifetopowermul`).
  - One thrown into a custom state moves while its hit shakes it; only the common states hold it still. So the ground comes 5 ticks sooner
    after 814 (5050, by way of 5035, on T + 110) and 3 sooner after 817 (610).
  - 819 ends in the air's landing, state 52, 15 ticks, not in 0.
  - 815 ends when the other gets up (5120, move type I) and is no target any more: 690, before its own time.

The traces, in `traces/`, `p68a-tev.trace` and `p68b-tev.trace`, are the headless runs' with vibugen's states, whole.
