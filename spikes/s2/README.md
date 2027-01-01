# Spike S2: a headless IKEMEN GO, cut from its source with no C compiler

Plan section 11, Milestone 0: "With the S0 tool, cut IKEMEN GO down to a program that runs the match loop with the
renderer, audio and window stubbed, and check it against stock through the Lua trace on a few scenarios." The
orchestrator added: it must also report what stock Lua cannot (`oracle/probes/open.md`). Two working days.

## Pass criteria (from the orchestrator)

1. It runs the match loop with no window, GPU or audio device.
2. Driven by the same replay file and seed, it gives the same Lua-visible trace as stock on the probe scenarios.
3. It can report what stock Lua cannot:
   - events (a sound played, a hit landed);
   - the ids of live projectiles and explods;
   - all of a character's variables;
   - the global palette effects;
   - the generator's state, without drawing from it.

## How it is built

`build.sh <IKEMEN GO source at v1.0.0> <scratch dir>` builds `headless/headless.exe` (not kept in git) with cgo off.
- **The cutting tool** is spike S0's `shake`, with three additions:
  - `-noopfiles` and `-noop` make a function's body return zero values, where S0 made it panic;
  - `-keepfilefields` keeps the fields of the settings that Lua reads by reflection.
- **These files return zero values:** the window (`system_sdl.go`), input devices (`input_sdl.go`), audio output
  (`audio_sdl.go`), video (`video_ffmpeg.go`), XM music (`sound_xm.go`) and the desktop dialogs (`util_desktop.go`).
  So do five functions: 3D model animation, rollback netplay's three session starts, and opening a music file.
- **What vibugen adds:**
  - `driver/s2_null.go`, a renderer, texture and font renderer that do nothing, generated from `render.go`'s
    interfaces;
  - `driver/s2_main.go`, the start-up without the window (adapted from IKEMEN GO's `realMain` and `System.init`);
  - `patch.py`, which makes `main()` call it;
  - `fake/go-sdl2`, which declares the few SDL type and key names the cut still uses.
- It runs through `oracle/run.sh` with `VG_ENGINE=spikes/s2/headless/headless.exe`, on the same pin, entry script,
  tracer and replay as stock.

## A reproducible binary

The pin includes the engine binary's hash (`oracle/run.sh`), so two people building one commit must get one binary.
`go build` records the folder it ran in and the repository's revision and state, so it is run with `-trimpath` and
`-buildvcs=false`. Checked on 2026-12-10: built in this checkout and in a fresh clone at another path, with
different work folders, both give the binary `62b925ec57ee62ac...` (sha256), the pin `29a5115b52ede4fc` for probe 1. On 2026-12-14, with
the observer's `K` line, both give `ab26b75b9db9a354...`. On 2026-12-15, with the `O` line (oracle/probes/p51-timeover.md), this
checkout gives `a3ad19dfc11bc867...`. On 2027-01-01, with the sounds' other fields, StopSnd and SndPan
(oracle/probes/p89-small.md), `4e79b5c131d832be...`, the same when built a second time. On the same day, with the lines D, N and Q (a picture turned,
sized or blended, EnvColor and an explod whole: oracle/probes/p93-pictures.md), `9fc9ad7c4b2fb478...`, the same when built a second time and in a fresh clone of 55fa094 at another path.
Before the flags, two builds of one commit gave different pins (`5e5504a906064bba` here, `df54f0a84f2643b3` in the
reviewing session's build). The binary still depends on the Go toolchain (go1.27.4 here), on GOOS and GOARCH, and on
the module cache's versions, which `go.sum` fixes.

## Expected, written before the first comparison

**Criterion 2, on probe 1's scenario** (`p1.input`, vibugen's stage): every trace line after the header is identical
to stock's (`oracle/probes/traces/p1.trace`).
- The match logic is IKEMEN GO's own code, uncut.
- The generator, the replay reading and the tick loop do not depend on the window, the GPU or audio.
- What could differ:
  - frame pacing (`sys.await` with a renderer that does no work), which should not change ticks per frame at
    speed 1;
  - anything the engine reads back from the renderer or the sound mixer. I know of nothing such in a match.

## Result, criteria 1 and 2 (run 2026-12-10)

**Both held.** `headless.exe` (17 MB, 106,122 of IKEMEN GO's 109,994 lines) ran every match with no window, GPU or
audio device. Six scenarios gave traces identical to stock's after the header, line for line:
- probe 1;
- probe 4 (a helper, a projectile, a SuperPause, a KO and its slowdown);
- probe 7 (the screen edge);
- probe 8 (an attacker's hitpause);
- probe 9's blocked string and combo.

On the way, three cuts had to be undone:
- the settings fields that only Lua reads by reflection (`-keepfilefields`);
- beep's `Position`, called through an interface (`-ext`);
- five functions whose cut bodies would not compile (now `-noop`).

## Criterion 3, expected before the observer's first run

The observer (`driver/s2_observe.go`, registered as Lua's `vgObserve`) writes, each tick: the generator's state
(`G`), every player's and helper's world position and all four variable maps (`W`), live projectiles (`J`) and
explods (`X`) with their ids, the global palette effects (`F`), and the sounds and hits since the last tick (`Z`,
from two hooks `patch.py` adds).

1. **The stock part of the trace is unchanged.** On probe 1 and probe 4, the `T`, `E`, `P` and `V` lines equal
   stock's: the observer only reads.
2. **The generator's state, read without drawing, is where `draws.md` puts it.** On probe 1 (seed 12345, vibugen's
   stage) the stream has made 10 draws by the end of tick 0, 18 by tick 1, and 28 by tick 2 (two `var(4)` draws).
   So `G` should be 1683198519, 73248040 and 1352033326, the states after those draws in `oracle/driver/rng`'s
   port.

## Result, criterion 3 (run 2026-12-10)

**Both expectations held, and the observer reports all five things stock Lua cannot.**

1. With the observer on, probe 1's and probe 4's `T`, `E`, `P` and `V` lines still equal stock's.
2. `G` on ticks 0, 1 and 2 of probe 1 was 1683198519, 73248040 and 1352033326, exactly the predicted states. The
   generator's state is read from `sys.randseed`, with no draw, and it sits where `draws.md` puts it.

On probe 4 (the Flash, then the kamehameha that KOs P2), the observer saw:
- **events:** 30 sounds, with group, number, the `f` prefix for FightFX and channel. It also saw 48 non-zero
  results of `hitResultCheck`, with attacker, target and projectile id: the Flash's projectile 1210 on tick 337,
  and the kamehameha's 7000 on ticks 460 and 461. These are results of the engine's hit checks, which can run more
  than once for one hit; telling hits apart is the next step if the runtime needs it.
- **live ids:** projectiles 1210 and 7000, and every explod with id, owner and animation. Among them is IKEMEN GO's
  dust (id -1, animation 120), which no trigger and no stock Lua call could count (probe 6).
- **all variables:** each player's and helper's `var`, `fvar`, `sysvar` and `sysfvar` maps, whatever their indices
  (Bola's fall inside the 0 to 59 the stock trace hashes; a character's need not).
- **palette effects:** `allPalFX` and `bgPalFX`. The SuperPause's flash shows as `all enable true add [300 300 300]`.
- **world X:** each entity's `pos` directly, so the open question of rounding while the camera moves no longer
  matters for the trace.

## Nondeterminism found on the way, and fixed in the pin

After the sleep was removed, one re-run of probe 4 differed from stock in the Flash helper's variables. The
generator states were identical. The cause:
- Bola's state 1212 sets `var(2)` from `root, palno`.
- The command-line quick match gives the second copy of a character the next free palette. It finds which copy is
  "second" by walking the command-line flags with Lua's `pairs()`, whose order is not fixed (main.lua,
  `main.f_commandLine`; read).
- So with Bola on both sides, P1 got palette 1 in one run and 2 in another. This is stock IKEMEN GO's behaviour, not
  the headless build's. Stock runs had been identical only because no other probe reads the palette.

`oracle/run.sh` now passes `-p1.color 1 -p2.color 2`. With that, four headless runs of probe 4 were identical in
full, observer lines included, and two stock runs identical to each other and to the headless ones. All six
scenarios were run again on both engines with the final build: identical, line for line. The committed example
traces did not change in body.

## What S2 does not settle

- **Speed, done after the criteria:** `patch.py` now removes the one `time.Sleep` in `System.await`. The engine then
  sets `frameSkip`, which only skips drawing (anim.go, font.go, script.go). Probes 1 and 4 still give stock's lines.
  Probe 4's 700 frames take 2.5 s with `run.sh`'s set-up, against 15.9 s for stock.
- **Other platforms:** `GOOS=linux build.sh` builds a statically linked Linux binary (ELF x86-64), keeping
  `util_linux.go` instead of `util_windows.go`. Built, not run: there is no Linux here.
- **Replay as the only input.** Keyboard and joystick are gone, so it plays only replays: that is what the oracle
  needs.
- **A hit as one event.** See above.
- **Deterministic logs.** stderr still has the engine's own timestamps; the trace has none.

## The observer, extended (Milestone 0 step 4)

For the PalFX and `freqmul` fixtures and probe 19, the observer (`driver/s2_observe.go`) also writes, as new letters
or new fields at the end of a line, so older traces still parse:
- `L`, per player and helper: its own palette effect, definition and effective values;
- at the end of each `J` line: the projectile's state, remaining hitpause and position, for every projectile still in
  the engine's list, active or not;
- at the end of a `Z snd` event: its `freqmul`;
- with `-vgaudio <file>`, the samples IKEMEN GO's own mixer, resampler and normalizer give the speaker, one tick at a
  time (`docs/tick-spec.md` section 9).

Checked against stock after the change (2026-12-10): probes 1, 14 and 19 give `T`, `E`, `P` and `V` lines identical to
stock's on the same repository state (595, 1560 and 742 lines).
