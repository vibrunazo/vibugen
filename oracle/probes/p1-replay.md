# Probe 1: is a replay file that vibugen wrote accepted, and on which tick does its first record land?

Plan 6.3 and section 13: "Is a replay file that `vibugen` wrote accepted by stock IKEMEN GO, and on which tick does
its first record land?" One reviewer held that a replay presupposes a recording.

## Set-up

- Stock IKEMEN GO v1.0.0 (the Windows release), run by `oracle/run.sh` from a copy of its folder with the pinned
  configuration `oracle/config/config.ini`: the stock defaults plus the entry script and a per-tick tracer, nothing else.
- Bola (`chars/bola-v1.1`) against Bola, both human slots (`setCom(n, 0)`), on the release's stage `stages/kfm.def`.
- `oracle/driver` writes the replay from `p1.input`: no header settings, seed 12345, prematch time 0, 180 frames.
  - P1 holds right (forward for P1) on records 10 to 19, and presses `a` on record 40.
  - P2 holds left (forward for P2) on records 15 to 24.
- The tracer runs from `[Common] Lua1`, once per logic tick. It writes `roundTime()` (IKEMEN GO's `sys.tickCount`),
  `roundState()`, and for each player its state and whether `holdfwd`, `holdback` and `a` are active. Bola's
  `.cmd` defines `holdfwd` as `/$F`, `holdback` as `/$B` and `a` as `a`, each with `time = 1`.

## Expected, written before the first run

All read in IKEMEN GO's source at v1.0.0, not run.

1. **The file is accepted.** `readReplayHeader` checks only the magic, the format version (2) and, in
   `OpenReplayFile`, the sync version (1). `beginReplaySession` returns at once when the header has no strict and no
   host settings, so no fingerprint or setting is compared. stderr shows `Replay file opened`,
   `Replay sync header loaded: strict=0 host=0 fingerprint=""` and `Replay sync config: no header settings to apply`
   (netplay.go 1019-1044, 1701-1720).
2. **The seed is read when the fight starts.** `fight()` calls `synchronize()` before its loop (system.go ~4018),
   which reads the sync marker, calls `Srand(seed)`, and reads the first record (netplay.go 1143-1160). stderr shows
   `Replay synchronized: seed=12345 pmTime=0`. The entry script does not call `synchronize()` itself.
3. **Record k is the input of the tick whose `tickCount` is k.** The first record is read inside `Synchronize`, before
   the loop's first `action()`. After that, `update()` reads one record at the end of each frame in which
   `oldNextAddTime > 0`, for the next frame's `action()`. At game speed 1 every frame is one tick, and `tickCount`
   starts at 0 (`resetFrameTime`). The tracer runs in `uiAction()`, after `action()` and before `addFrameTime()`
   increments `tickCount`, so it prints the number of the tick that just ran (system.go 4100-4210, 2626-2650).
   - P1's `holdfwd` is true on the trace lines with `roundTime` 10 to 19, and its `a` on line 40.
   - P2's `holdfwd` is true on lines 15 to 24.
   This assumes the fight loop's first frame is the tick with `tickCount` 0. It also assumes commands are updated
   on every tick from round start, during the intro too. Neither was checked.
4. **The match ends when the records run out.** At end of file `Update` sets `sys.esc` and closes the file, and the
   fight loop breaks before reusing the last record (system.go ~4211). The trace has about 180 tick lines, and
   the program exits by itself (`main.f_commandLine` ends with `os.exit()`).

## Result (run 2026-12-10, Windows, the IKEMEN GO v1.0.0 release)

**Expectations 1 to 4 held.** In this probe, a replay file that vibugen wrote drives stock IKEMEN GO; it did not
need a recording. One thing was not as read: where the replay is opened (below).

1. Accepted. stderr: `Replay file opened`, `Replay sync header loaded: strict=0 host=0 fingerprint=""`,
   `Replay sync config: no header settings to apply`.
2. `Replay sync read: offset=67 seed=12345 pmTime=0`, then `Replay synchronized: seed=12345 pmTime=0`.
   Offset 67 is the end of the header and the sync marker as `oracle/driver` writes them.
3. Record k is the input of tick k: the trace shows P1's `holdfwd` on `roundTime` 10 to 19 and its `a` on 40, and
   P2's `holdfwd` on 15 to 24, exactly as scripted. Commands update during the intro: the first 29 ticks are round
   state 0 and the next 150 round state 1, and every input landed there.
4. `Closing replay file` after the last record, 180 trace lines (ticks 0 to 179), exit code 0.

**Where the replay is opened matters.** The first version of the entry script opened it inside a wrapper around
`game()`, after `main.lua` had set up the quick match with `loadStart`. The engine read the seed, then panicked in
`FightScreen.reset` (`fs.teamOrder[i][0]` on an empty slice, fightscreen.go:5603, from `resetRound` in `runMatch`).
That happened twice in two runs. The same quick match without a replay ran normally (1,395 ticks over two rounds).
Opening the replay before `main.lua` runs at all, so the match is set up in replay mode as the stock replay menu
does, removes the panic. The cause was not looked for further.

**Also seen:**
- IKEMEN GO rewrites the config file it is given with `-config`, writing out every setting. `run.sh` hands it a copy.
- `gameTime()` was 1 on tick 0 with the replay (prematch time 0), and 3 without it.

The trace is not committed: the stage was the release's `stages/kfm.def`.
