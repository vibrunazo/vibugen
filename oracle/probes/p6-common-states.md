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

## What the files do (read in IKEMEN GO's `data/` at v1.0.0)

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

## Result (run 2026-12-10)

**1 held:** S9 and S1 gave identical traces, apart from the pin line.

**2 did not hold as written:** S1 and S0 also gave identical traces, explod counts included. Two reasons:

- **The scenario was not the one intended.** Walking into P2 and pressing `a` started Bola's throw (P1 in 810/811,
  P2 in 820/821, both standing), so P2 was never hit standing while sliding. P2's explod from tick 478 comes from
  `common1.cns.zss`'s fall-landing state and is in all three runs. P1 did land in state 52 while moving (ticks 529
  to 532, x velocity 2.5), which meets `system.zss`'s dust condition.
- **Dust cannot be counted.** Read after the run: `NumExplod` (and the tracer's `numExplod()`) counts only explods
  whose id is 0 or more (`Explod.matchId`, char.go). `makeDust` leaves the id at its default of -1. So whether dust
  was made at tick 529 is invisible to the trace, and to a character.

Two mistakes of mine besides: expectation 2 said Bola reads `NumExplod` only with an id. It does not:
`intro.sts:189` has `!numexplod`, in intro state 6000. I found that after committing the expectation and before the
runs. And the scenario did not produce the sliding hit it was written for.

**3, the answer for single matches:** in these runs `system.zss` changed nothing the trace sees. From the source,
what it could change for a MUGEN character:

- velocity in six get-hit states, by `xAccel`, which a MUGEN HitDef cannot set: nothing;
- `keepstate` hit pause, z velocity, map entries: IKEMEN GO's, unreadable by MUGEN triggers;
- dust: an explod with id -1, which `NumExplod` does not count. It takes an explod slot and shows on screen;
- **Turns life recovery.** This one matters, read but not run (run since: probe 23, which held). In Turns mode, or with persistent life, the winner
  recovers life between turns, and `Life` reads it. MUGEN's Turns mode recovers life too, so here `system.zss`
  stands in for MUGEN's own behaviour. If the pin dropped it, the oracle would lose that. The plan names Turns
  among the fighting rules parity is measured in.

So `system.zss` should stay in the pin, and the Godot runtime needs its Turns recovery. The dust is the runtime's
choice, since no trigger can count it. The other eight files changed nothing in these runs. Dropping them needs
the same check in the modes they serve, which these runs did not cover.

Not covered: a sliding ground hit (what the probe meant to show; run since: probe 24, which held), Turns mode (run
since: probe 23), the kfm scenarios the plan names. Those were run since, locally, on stock with `system.zss` and with
an empty list, `kfm` against `kfm`, one input each for movement, normals, specials, supers (both), guard (a hit guarded
standing; the crouching guard entered, with no hit reaching it), a knockdown with the lying side pressing buttons, and a throw: no `T`, `E`, `P` or `V` line differed. The
inputs and traces stay local (`AGENTS.md`).
And the 9-file and 1-file lists could differ in a draw from the generator that only shows in other matches.
