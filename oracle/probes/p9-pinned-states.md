# Probe 9: the pinned common states (system.zss alone) against the stock nine, where dizzy and guard break could show

Probe 6 compared the common ZSS lists on one scenario, a throw, which cannot show dizzy or guard break. The pin now
loads `system.zss` alone (`oracle/config/config.ini`). This probe runs two scenarios that could show the other eight
files, under the stock list and under the pinned one.

## Set-up

The pin, vibugen's stage. Each scenario was run once beforehand, as exploration, to check that it does what it is
meant to:

- `p9-block.input`, a long blocked string: P1 follows P2 and punches every 12 ticks; P2 holds back. In the
  exploration P2 guarded 8 punches, in guard-hit states (150, 151) for 88 ticks between ticks 349 and 611.
- `p9-combo.input`, a long combo: P1 follows and punches every 6 ticks; P2 does nothing. In the exploration P2 was
  hit 9 times between ticks 349 and 610, in hit states (5000, 5001) for 198 ticks, life 1000 to 910.

Each runs twice: under the pin, and with `VG_STATES` set to the stock list of nine.

## Expected, written before the runs

**Both scenarios give identical traces under the two lists.** Read:
- `dizzyEnabled()` and `guardBreakEnabled()` (char.go, around 8923) return the fight screen's stun bar and guard
  bar. The command-line quick match sets those from the Dizzy and GuardBreak options (`main.f_commandLine`), which
  are off by stock. So `dizzy.zss`'s and `guardbreak.zss`'s states are never entered, however long the string or
  combo.
- `action.zss` shows life bar messages, `score.zss` keeps IKEMEN GO's score, and `training.zss`, `tag.zss` and
  `demo.zss` act only in their modes. `functions.zss` is called only by these.
- Probe 6 showed none of them draws from the generator in a throw. This assumes none draws in a guard or a combo
  either.

Any difference is something the pin turns off, and goes into `docs/pin-vs-stock.md`.

## Result (run 2026-12-10)

**Held: both scenarios gave identical traces under the two lists**, apart from the pin line. Under the pin, P2
guarded 8 punches in the blocked string and took 9 hits in the combo, as in the exploration runs.

So with probes 6 and 9, the eight files the pin leaves out changed nothing a trace sees in a throw, a blocked string
or a combo. Their behaviour needs IKEMEN GO's own options (Dizzy, GuardBreak) or modes (training, tag, demo), or it
only shows on screen (life bar messages, score). `docs/pin-vs-stock.md` lists them as what the pin turns off.
