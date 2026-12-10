# The oracle

IKEMEN GO v1.0.0 run under vibugen's pin, driven by replays vibugen writes, traced once per tick. A compiled
character's behaviour is compared with these traces (plan 6.3).

| Path | What |
|---|---|
| `config/` | The pin: `config.ini` (only what differs from stock), the entry script, `release.sha256` (every release file by path and hash), and vibugen's stage |
| `driver/replay` | Writes a replay file from an input script |
| `driver/rng` | IKEMEN GO's random number generator, ported, to predict draws |
| `driver/trace.lua` | The tracer, run once per tick from `[Common] Lua1` |
| `run.sh` | Runs one match: `run.sh <release folder> <run folder> <script.input> <out folder> [IKEMEN GO flags]` |
| `probes/` | The probes: each page has its expected answer, written before its run, and its result |
| `probes/traces/` | Stored traces |

`docs/pin-vs-stock.md` lists what the pin changes against a stock install.

## Stock is the reference; the headless build is the instrument

Two engines can run a match. Stock IKEMEN GO is the release's `Ikemen_GO.exe`. The headless build is spike S2's,
cut from IKEMEN GO's own source; `run.sh` uses it when `VG_ENGINE` names it. It is about six times faster and its
trace has more in it: the generator's state, all variables, live ids, palette effects and events. But it is
vibugen's cut of IKEMEN GO, not IKEMEN GO.

**The rule.** A trace may be stored only if, for its scenario, the headless run's stock-visible lines (`T`, `E`, `P`
and `V`) equal a stock run's line for line.

**When stock is rerun:**
- once for every new scenario, before its first headless trace is stored;
- for every stored scenario, whenever the cut (`spikes/s2/`), the pin (`config/`, `run.sh`, the tracer) or the
  release changes.
The pin hash in each trace's header names what it was made with. Stored traces are rerun when it changes.

**Nothing made from `kfm` or from the release's stage is stored.** The trace format is specified in
`docs/tick-spec.md` (Milestone 0 step 3).
