# The oracle

IKEMEN GO v1.0.0 run under vibugen's pin, driven by replays vibugen writes, traced once per tick. A compiled
character's behaviour is compared with these traces (plan 6.3).

| Path | What |
|---|---|
| `config/` | The pin: `config.ini` (only what differs from stock), the entry script, `release.sha256` (the release files a match can read, by path and hash), and vibugen's stage |
| `driver/replay` | Writes a replay file from an input script |
| `driver/rng` | IKEMEN GO's random number generator, ported, to predict draws |
| `driver/trace.lua` | The tracer, run once per tick from `[Common] Lua1` |
| `run.sh` | Runs one match: `run.sh <release folder> <run folder> <script.input> <out folder> [IKEMEN GO flags]` |
| `probes/` | The probes: each page has its expected answer, written before its run, and its result |
| `probes/traces/` | Stored traces |

`docs/pin-vs-stock.md` lists what the pin changes against a stock install.

## What the fingerprint covers

The pin hash covers what can change a match: the engine, `config/` (the release list included), the tracer, and the
characters copied in. The release list names every release file a quick match from the command line can read: the
executable and its libraries, `data/` (IKEMEN GO's ZSS and common files, the fight screen and its fonts, the effect
packs), `external/` (`main.lua` sets the match up) and `font/`. `run.sh` refuses a release folder whose listed files
differ, and copies the rest as they are.

It leaves out what the oracle's match never reads, so these are free to change without touching a pin: the roster
(`data/select.def`), the screenpack's own files (`data/ikemen1/system.def`, `system.sff`, `logo.def`, `credits.def`;
the fight screen's fonts beside them stay listed), the release's stages (the oracle runs on its own,
`config/stage/oracle.def`, which loads no release file), the videos, `README.md`, and `chars/`. `main.lua` runs the
command-line match and exits before it loads the screenpack or the roster (`main.f_commandLine`, then `os.exit()`, above
`loadMotif()` and the roster's parse; read). Run on probe 12, headless and stock: a roster with twelve more characters,
five more stages and entries for the match's own characters (`ai=8, rounds=1, time=10`), and a copy whose roster,
screenpack files and videos were text that is neither, each gave a trace equal line for line to the release's. Even
with `-loadmotif`, which does load them, the roster changed nothing: the command-line match builds its own entries
(stock; the headless build cannot run `-loadmotif`).

## Stock is the reference; the headless build is the instrument

Two engines can run a match. Stock IKEMEN GO is the release's `Ikemen_GO.exe`. The headless build is spike S2's,
cut from IKEMEN GO's own source; `run.sh` uses it when `VG_ENGINE` names it. It is about six times faster and its
trace has more in it: the generator's state, all variables, live ids, palette effects and events. But it is
vibugen's cut of IKEMEN GO, not IKEMEN GO.

**The rule.** A trace may be stored only if, for its scenario, the headless run's stock-visible lines (`T`, `E`, `P`
and `V`) equal a stock run's line for line.

**When stock is rerun:**
- once for every new scenario, before its first headless trace is stored;
- after a change to the cut (`spikes/s2/`), the headless build, the pin (`config/`, `run.sh`, the tracer) or the
  release: the headless build is checked against stock on the lines both write, on the probes of the step under way
  and on the three byte-compared slices (p12, p15, p30). An older slice is rerun only when the change could alter a
  line it stores, and the step's report names which were rerun. The reviewer reruns the step's probes on its own.

The pin hash in each trace's header names what it was made with.

No check parses a pin line. Three checks compare a stored slice byte for byte with a fresh headless run, header
included, so their pin line moves with every change to the cut or the pin: probe 12's (`TestOpsStoredTrace`) and
probes 15 and 30 (`tests/full-run.sh`); those slices are regenerated with their pin line the only change. Every other
slice keeps the pin line of the build it was stored with, and the trace tests read its `T`, `E`, `P`, `V` and `O`
lines, not its header.

**Nothing made from `kfm` or from the release's stage is stored.** The trace format is specified in
`docs/tick-spec.md` (Milestone 0 step 3).
