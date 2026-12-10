# Probe 6: what IKEMEN GO's common ZSS files change for a MUGEN character

Plan 6.3: "Which of IKEMEN GO's nine ZSS state files stay is decided by a run." Section 13: "Does `system.zss`
change anything a MUGEN character can see, or can the pin leave it out?" One reading is that it adds nothing for a
MUGEN character except the dust; the other is that legacy characters can see its effects.

## Set-up

The pin (vibugen's stage, Bola against Bola, both human slots), `p6.input`: P1 walks up to P2, attacks five times,
then jumps forward. Three runs differ only in `[Common] States` (`VG_STATES` in `run.sh`):

- **S9:** the stock list of nine files, as pinned;
- **S1:** `data/system.zss` alone;
- **S0:** an empty list.

`common1.cns.zss` comes in through Bola's `stcommon`, not through this list, and is loaded in all three. The tracer
now also writes each entity's `numExplod()`. That is what MUGEN's `NumExplod` trigger counts, so a character can see it.

## What the files do (read in `oracle/config/data/`)

`system.zss` has a `[StateDef -4]` and a `[StateDef +1]`:
- In get-hit states 5030, 5035, 5040, 5050, 5071 and 5200 it adds `getHitVar(xAccel)` to the x velocity.
  `xAccel` is 0 unless a HitDef sets it (char.go:748), and only IKEMEN GO's HitDef has that parameter.
- With `getHitVar(keepstate)` it applies hit pause. `keepstate` is IKEMEN GO's.
- It sets a z hit velocity, and keeps two map entries. MUGEN triggers can read neither.
- When a character is hit standing or crouching, or is in state 52, on the ground and has moved since the last
  tick, it makes dust. `makeDust` (char.go:9314) spawns an explod owned by the character (fightfx animation 120)
  every third time.
- Turns life recovery, only in Turns mode or with persistent life.

The other eight:
- `action.zss` shows life bar messages.
- `score.zss` keeps IKEMEN GO's score.
- `training.zss`, `tag.zss` and `demo.zss` act in their own modes.
- `dizzy.zss` and `guardbreak.zss` hold states entered only with the Dizzy and GuardBreak options, both off by stock.
- `functions.zss` is a library the others call.

## Expected, written before the runs

1. **S9 and S1 give identical traces.** Nothing the other eight files do reaches a traced field in this match.
   This assumes none of them draws from the generator, which I have not checked. If one does, every `var(3)`
   from its first draw on moves.
2. **S1 and S0 differ only in explod counts.** The first difference is a rise in the `numExplod` of a character
   that is hit standing and sliding back, or landing in state 52 while moving. Position, velocity, state, life,
   control and the variable hash stay identical until then. They also stay identical afterwards, unless the
   character itself reads `NumExplod`. Bola's states read `NumExplod` only with an id, so they should not see dust.
3. If 2 holds, `system.zss` changes for a MUGEN character only what its dust spawns: an explod slot and the
   `NumExplod` count. The decision is then whether the Godot runtime makes dust; the plan keeps that as a choice.

## Result

Not run yet.
