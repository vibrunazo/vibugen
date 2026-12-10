# Where IKEMEN GO differs from Elecbyte's documentation

vibugen follows IKEMEN GO v1.0.0 (plan, goal 2). Each difference found is listed here, with where it was found
and whether it was read or run. MUGEN 1.1b1 itself is not run, so "Elecbyte" below means Elecbyte's documentation.

## NumExplod without an id ignores explods that have no id

- **Elecbyte** (`docs/trigger.html`, NumExplod): "If the ID number is omitted, NumExplod returns the number of
  explods owned by the player."
- **IKEMEN GO:** `numExplod` counts the explods that `Explod.matchId` accepts, and `matchId` requires
  `e.id >= 0` (char.go). An `Explod` controller without an `id` gets id -1 (`Explod.clear`). So `NumExplod`
  without an id counts only the explods made with an id of 0 or more. Read in source, not run.
- **Where it shows:** Bola's intro state 6000 (`chars/bola-v1.1/PROG/intro.sts`, around line 189) makes explods
  with no id. It then changes to state 0 on `!numexplod`, `RoundState != 0` and `!animtime`. By Elecbyte's
  wording it waits until those explods are removed (`removetime = 48`); in IKEMEN GO `!numexplod` is true at once.
  The same applies to IKEMEN GO's own dust (`makeDust`, id -1), which no character can count (probe 6).

## A Pause or SuperPause starts on the next tick

- **MUGEN**, per IKEMEN GO's own comment (system.go, `System.action`, where the pause timers start): the pause starts
  in the same frame the controller is called, after all characters have run. Elecbyte's documentation does not say
  when it starts; this is the IKEMEN GO developers' reading of MUGEN, not run here.
- **IKEMEN GO:** the controller sets a buffer, and the pause starts at the next tick frame, before the characters
  run. Run: in probe 3 the kamehameha's SuperPause runs on tick 340, and P2's pause time is 32 on tick 341
  (`docs/tick-spec.md` section 2).
