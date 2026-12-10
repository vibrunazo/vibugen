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

## Result, criterion 3

Not run yet.
