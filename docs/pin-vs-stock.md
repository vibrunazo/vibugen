# What the oracle's pin changes against a stock IKEMEN GO install

The oracle (plan 6.3) is stock IKEMEN GO v1.0.0, the Windows release, run by `oracle/run.sh`. This page lists
everything the pinned run sets or supplies that a stock install does not. A user who compares a compiled character
with their own IKEMEN GO will see these differences.

## Settings (`oracle/config/config.ini`)

IKEMEN GO layers the file it is given with `-config` over its built-in defaults (`src/resources/defaultConfig.ini`),
so the pinned file holds only what the pin sets.

| Section | Setting | Stock | Pinned | Why |
|---|---|---|---|---|
| `[Input]` | `ButtonAssist` | 1 | 0 | Stock delays every button one frame; MUGEN does not |
| `[Input]` | `SOCDResolution` | 4 | 0 | Stock cancels opposing directions; 0 lets both through, as MUGEN does |
| `[Options]` | `RedLife` | 1 | 0 | Red (recoverable) life is IKEMEN GO's, not MUGEN's |
| `[Options]` | `GameSpeed` | 0 | 0 | Normal speed; pinned so a changed default cannot move it |
| `[Video]` | `VSync` | 1 | 0 | With V-Sync on and the display asleep, the windowed release renders about 10 frames a second, and a long run outlives run.sh's 120 s limit (probe 43's stock arm stopped at tick 1261 of 1359). Off, it runs at the replay's speed (probe 34's stock arm in 46 s, the display asleep). Run on 2026-12-14 before the change: probe 34's stock run with it off equals the stored one on all 7,460 trace lines and 4,960 command lines, and probes 32 and 33's 24 shots equal the stored goldens pixel for pixel in their crops. The pin hash changes with the file: the stock runs stored before carry the old pin, but for the three slices the full run makes again and compares byte for byte, probes 12, 15 and 30's, re-stored under the new pin with every other line the same |
| `[Config]` | `AfterImageMax`, `ExplodMax`, `HelperMax`, `ProjectileMax` | 512, 512, 56, 256 | the same | The engine's caps, which the Godot runtime must share |
| `[Config]` | `System` | `external/script/main.lua` | `vibugen/entry.lua` | Opens the replay, then runs IKEMEN GO's own `main.lua` unchanged |
| `[Common]` | `Lua1` | (none) | `vgTrace()` | The tracer; the stock `Lua = loop()` stays |
| `[Common]` | `States` | nine ZSS files | `data/system.zss` | See below |

**What vibugen ships.** The Godot runtime ships stock's `SOCDResolution`, 4: opposing directions held together cancel
(`vibugen_runtime/input/input_reader.gd`, `InputReader.method`; the owner's decision, 2026-12-11), and a game may set
another value before its first tick. The harness's trace runs set the pin's 0, as the oracle's runs have it
(`harness/trace_lib.gd`, `cmd_trace.gd`); `TestSOCDDefault` checks the shipped 4 and where it differs from 0.

**The common states.** Stock loads nine of IKEMEN GO's ZSS files into every character. The pin loads only
`system.zss`: its Turns life recovery is MUGEN's behaviour, which a character's `Life` reads (read, probe 6). The
other eight, which the pin turns off, are:
- `dizzy.zss` and `guardbreak.zss`, whose states the engine enters only with the Dizzy and GuardBreak options on
  (both off by stock);
- `action.zss` (life bar messages) and `score.zss` (IKEMEN GO's score), which only show on screen;
- `training.zss`, `tag.zss` and `demo.zss`, which act only in their modes;
- `functions.zss`, called only by the others.
Run: a throw (probe 6), a long blocked string and a long combo (probe 9) gave identical traces under the stock nine
and under `system.zss` alone. A user who turns Dizzy or GuardBreak on in their own install will see differences.

The pin does not set those two options: it relies on the v1.0.0 binary's default of 0 for both
(`src/resources/defaultConfig.ini`, lines 51 and 53), and a run reads no save file of the release's. The engine reads
them in `main.lua` (line 966), which turns the fight screen's guard and stun bars on or off from them, and
`Char.guardBreakEnabled` and `Char.dizzyEnabled` return those bars (char.go 8923-8957): with them off, guard and dizzy
points never change. `common.const`'s `Default.Enable.Dizzy` and `Default.Enable.GuardBreak`, both 1, are read only by
the -2 states of `dizzy.zss` and `guardbreak.zss`, which the pin does not load. [read]

Run: probes 1 and 3, repeated with the first three settings pinned, gave the same traces line for line, except the
header. Their inputs press no opposing directions, and the replay's buttons reached the tick they were on before
`ButtonAssist` was pinned too. So `ButtonAssist` and `SOCDResolution` made no difference there, and how they
treat replay input in general was not probed.

## Command line (`oracle/run.sh`)

| Flag | Why |
|---|---|
| `-windowed`, `-nojoy` | No full screen, no joystick: only the replay drives the players |
| `-nosound` | See below |
| `-p1`, `-p2`, `-p1.color 1`, `-p2.color 2`, `-s` | The match: the characters, their palettes (below), vibugen's stage |

**`-nosound`.** IKEMEN GO's `main.lua` sets the master volume to 0 for it, and `Char.playSound` returns before a
character's sound reaches the mixer (char.go 6409), so in a pinned run no character's sound plays. The oracle says
which PlaySnd ran and with what parameters (the headless observer's `Z snd` events, whose hook comes before that
return), and nothing about what was heard. It changes nothing else a trace shows: with sound on (`VG_SOUND=1`) probes 1,
4 and 21 on the headless build gave the same `T`, `E`, `P`, `V`, `G` and `Z` lines, the generator's stream included, as
with `-nosound` [run]. The pin keeps `-nosound`; the `freqmul` audio test (probe 21) is the one run made with sound on.

## Files

Every file the pinned run loads is one of three kinds. Only the first is in this repository:

1. **vibugen's own**, in this repository:
   - the settings and the entry script (`oracle/config/`);
   - the tracer (`oracle/driver/trace.lua`);
   - the stage (`oracle/config/stage/oracle.def`, sprite-less, run as `stages/vibugen-oracle.def`);
   - the character, Bola (`chars/bola-v1.1`).
2. **From IKEMEN GO's MIT repository at v1.0.0**, byte for byte what the release ships, and loaded from the release:
   - `common.air`, `common.cmd`, `common.const`;
   - the ZSS files of `[Common] States`;
   - `common1.cns.zss`, which IKEMEN GO compiles when a character names `stcommon = common1.cns` and no such file
     exists (compiler.go, `stateCompile`; read, not run). Bola names it, so in the oracle Bola runs on IKEMEN GO's
     ZSS rewrite of the common states.
   They are referred to by path and SHA-256 in `oracle/config/release.sha256` (marked `repo`), not committed.
   `common1.cns.zss`'s text appears to come from Elecbyte's non-commercial `common1.cns` (plan 7.2), and this
   repository is public. Copying the others would buy nothing, since the oracle cannot run without the release.
3. **Present only in the release**, never copied into this repository. They are referred to by path and SHA-256 in
   `oracle/config/release.sha256` (marked `release`):
   - the executable and its libraries;
   - the fight screen (`data/fight.def` with its sprites, sounds and fonts, some of them in `data/ikemen1/fonts/`,
     and `system.base.def`);
   - the effect packs (`data/fightfx.*`, `data/common.snd`, `data/gofx/`);
   - the fonts the release adds.
   The roster (`select.def`), the screenpack's own files (`data/ikemen1/system.def`, `system.sff`, `logo.def`,
   `credits.def`), the stages and the videos are not listed: the oracle's match never reads them, so they are free to
   change (`oracle/README.md`, "What the fingerprint covers").
   They are not in IKEMEN GO's MIT repository and may carry another licence.

`run.sh` refuses a release folder that differs from the manifest in any file the manifest lists.

A hash over all of it (the manifest, `oracle/config/`, the tracer and Bola's files) is written into the header of
every trace as `# pin <hash>`, and the run's seed beside it as `# seed <n>` (from the replay tool, through `run.sh`'s
`-vgseed`). The seed line changed the tracer, and so the pin: probe 1 on stock gave `4334a7440728deed` before it and
`3f6945ad66a08a9d` after, with the same `T`, `E`, `P` and `V` lines.

## What the pin does not yet replace

- **Common states:** IKEMEN GO's `system.zss` and `common1.cns.zss`. The plan's own common states (7.2) do not exist
  yet.
- **FightFX and sounds:** the release's. The plan's own pack needs the SFF and SND writer.
- **The motif and fight screen:** the release's `data/ikemen1/` and `data/fight.def`.

## Seen on the way

- **Palettes are given on the command line.** `run.sh` passes `-p1.color 1 -p2.color 2`. Without them, the same
  character on both sides gets palette 1 or 2 in no fixed order: main.lua assigns them while walking the flags with
  `pairs()`. Bola's Flash helper reads `root, palno`, so a stock run's variables changed from one run to the next
  (spike S2, run). Probes 1 to 10 ran before this pin; their results do not read the palette.

- **The stage changes the draws, so traces compare only on one stage.** When a stage names music, IKEMEN GO makes
  one draw from the gameplay generator as the music starts: `Music.tryPlay` keeps a `RandI(0, 0)` call "so existing
  gameplay RNG sequences" stay as they were (music.go 415-417; read). The release's `stages/kfm.def` names music,
  and vibugen's stage names none. Run: there is one more draw before the intros on the release's stage, and the
  same seed gave P2 another intro (192 instead of 191; `oracle/probes/draws.md`). The Godot runtime has to make the
  same draw when a stage has music.
- IKEMEN GO rewrites the config file it is given, writing out every setting, so `run.sh` always gives it a copy.
