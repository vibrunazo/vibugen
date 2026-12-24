# Probe 65: Bola throws Bola

Milestone 1c's fifth step on the project's own character. Written before any run; the results are at the end. The rules are
those of probes 63 and 64; here they meet in states nobody wrote for a test.

## The throw, read in Bola's files

- **In**: walking forward with control, the bodies within 5 (`bola.cmd` 1044-1056): state 800. Its HitDef is set on
  the first tick, and its box comes with the third element, 4 ticks in.
- **Held** (`normal.sts` 1220): Bola in 810, the other in Bola's 820, which shows Bola's action 820 (ChangeAnim2) and the next
  of the four at each button it presses. Every button of the thrown one adds to the thrower's var(10)
  (`target, command`).
- **Out**: after 50 ticks, or once var(10) is above 5 (`enemynear(0), var(10)`), the thrown one goes to its own state 0. The
  thrower sees it a tick later and goes to 801, 12 ticks, which sets var(10) back.
- **Hits**: x (811) takes 15 and holds on; y (812) and b (813) take 50 and throw it down, into its own get-hit states.
- **Killed in the hold** (820's `!life`): 821, in the thrower's states still, then its own 5035 after 10 ticks.

## The runs

Bola against Bola on vgbolagold's stage, as probe 53, palettes 1 and 2. **p65a**: five throws. **p65b**: player 2 starts at life 20
(`-p2.life 20`).

## Expected

Walking is 2 a tick from the key's own tick (probe 53a), from a body distance of 80: 5 or less is first read on the 39th
tick. h is the tick of the throw's hit; the pause is 12 for both, so the thrower's state counts from h + 12 and the thrown
one's from h + 1.

| | Thrower | Thrown | Life |
|---|---|---|---|
| a1, 200 | 20:200 800:238 810:242 801:294 0:306 | 820/t:242 0:293 | 1000 |
| a2, 330 | 800:330 810:334 801:365 0:377 | 820/t:334 0:364 | 1000 |
| a3, 410 | 800:410 810:414 811:434 810:437 812:450 810:459 801:474 0:486 | 820/t:414, again 437; 5000:459 | 985 on 438, 935 on 460 |
| a4, 680 | 800, 810 4 ticks later, 813:726 810:735 801:750 0:762 | 820/t, 5000:735 | 885 on 736 |
| a5, 960 | the same by player 2: 800, 810 4 later, 811:1020 810:1023 | 820/t, 0:1074 | player 1: 985 on 1024 |
| b, 200 | 800:238 810:242 811:262 810:265 811:275 810:278 | 820/t:242 821/t:280 5035:290 | 5 on 266, 0 on 279 |

- After the first throw the bodies touch, so a2 and a3 begin on the key's tick. Where the falls of a3 leave the two is not
  predicted: a4's and a5's first ticks are read from the trace.
- **The thrown one faces as the thrower does** from h (`p2facing = 1`), and shows action 820. In a2 it shows 821 from
  349, then 822, 823, 820, 821 at each button; the sixth sends it home.
- **b**: the win type is Throw (5) on 279; a second round starts, both in their own states with full life (player 2's 20).

`p65-check.py` holds the table.

## Results

Stock, headless with vibugen's common states, and headless with IKEMEN GO's own. Stock against headless: 0 of 6,822 T, E and
P lines differ. vibugen's common states against IKEMEN GO's: 60 lines, each in its last field alone, the explods (the
fall's dust).

- **The inputs moved.** In the first run they were pressed before the round gives control (tick 312), and nothing of the
  table could happen. Every key now comes 130 ticks later, and so does every tick above: h of a1 is 372 in the trace. The
  seed is probe 53's, 4147: with the first one player 2 drew Bola's other intro, which needs a helper.
- **As written**: every state and its tick, the lives, the actions of a2, the win type, the second round. The two throws that
  were left to the trace: a4's on 694 (824 in the trace) and a5's on 969 (1099).
- **Wrong, 4 values**:
  - The thrown one shows action 820 from h + 1, not from h: its new state runs first on its own next turn. (The page says
    so of its state's time, and not of its action.)
  - `p2facing = 1` turns the one hit to face its attacker (char.go 11645), not the way its attacker faces. Here it changes
    nothing: the two already face each other. Two of the four.
  - The start life of `-p2.life` is the first round's only (system.go 4323): the second starts at 1000.

The traces, in `traces/`, `p65a-tev.trace` and `p65b-tev.trace`, are the headless runs' with vibugen's states, whole.

**The runtime**: Bola's world runs both (`TestBolaWorld65a`, `TestBolaWorld65b`), in the plain, fallback and interpreter forms:
37,240 and 26,432 E fields, 39,748 and 26,709 W values, 34 sounds, the generator on every tick, 0 differ. Bola's
814 to 817 stay out: they stop on SuperPause and the like (1d).
