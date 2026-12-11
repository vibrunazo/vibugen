# Script load time (plan 7.4)

Plan 7.4 has a character load only the controllers it uses: each controller type a script of its own in
`controllers/`, the compiler writing the list of types a character's states call, the character loading exactly those
when it enters the scene. Of the 89 controller types, Bola uses 58, `kfm` 44, and the plan's third character 32. The plan infers how
Godot loads scripts and leaves the saving to be measured in Milestone 1a. This page writes the expectation before the
first timing, then the measurement.

## What is measured, and with what

The 89 controller scripts are not ported yet: a controller's code is generated into the states today. So the
controllers are **stand-ins**: 89 copies of the runtime's own ported scripts (`input/command.gd`, `input_buffer.gd`,
`command_list.gd`, `core/state_runner.gd`, `entity.gd`, `rendering/palfx.gd`, `blend.gd`, `vm/controllers.gd`, in
turn), each at a path of its own in `controllers/`, with `class_name` taken out. That is ported GDScript of the kind the
controllers will be, about 150 lines a script and 13,000 in all, the plan's lower estimate for a port of 12,000 to
28,000 lines. What the stand-ins cannot say is how long the real controllers will be: so the result is a cost per
script and per line, from which any real set's time follows.

Each run is a fresh Godot process, so nothing is cached between runs. It loads the runtime's core first (its scripts
and what they preload), timed apart, then loads one set of stand-ins, each with `load()`, timed in all:
- all 89;
- 58 (Bola's count), 44 and 32, each the first scripts of the 89 in turn, so each set is a mix of the templates;
- none;
- and, added after the expectation was sent and before the first timing, 32 copies of the smallest template
  (`command_list.gd`, 114 lines) and 32 of a large one (`vm/exp.gd`, 360 lines): the sets above grow in scripts and
  lines together, and a fit could not tell a script's cost from a line's without these.

Two ways of loading: from source text, as the harness runs (headless, through the kit), and in an exported desktop
release build (the kit's export, the preset's script export mode left at Godot's default). Five runs a set and way,
interleaved, the median reported, with the spread. A fit of time against scripts and lines gives the cost per script
and per line.

**Read, not measured: a web export.** Its load is the one a player waits for, and it is not timed here: the export
bench times a web build in a browser through a page the test writes (`TestExportBench`), and this measurement does
not have that driver.

Also measured, as an anchor: the whole runtime as it is (23 scripts, 3,446 lines) and the ops fixture's generated
states (4 scripts, 3,650 lines), loaded cold.

## The expectation, written on 2026-12-11 before any timing

Read and estimated, not measured:

1. **Linear.** A set's time is a fixed cost a script plus a cost a line: GDScript tokenises, parses, analyses and
   compiles each script on its first load, in time growing with its length. A fit of the five sets explains the
   medians to within their spread.
2. **The cost a line, from source:** between 1 and 10 µs (estimated: a compiler front end on a desktop CPU handles
   some hundreds of thousands of lines a second at best, and GDScript's analyser resolves types and preloads as it
   goes). So all 89 stand-ins, about 13,000 lines, between 13 and 130 ms.
3. **In the release export:** less than from source, by at most a half: the default export stores scripts as binary
   tokens (Godot 4.3 on; read, to confirm in the build), which skips the tokeniser but not the parser, analyser or
   compiler.
4. **The saving** of loading Bola's 58 rather than all 89: about a third of the controllers' time, 31/89 of it with
   scripts of equal size, so between 4 and 45 ms from source. Small beside a game's start, and paid once when the
   character enters the scene: 7.4's reason is less the saving than that nothing loads in the middle of a match,
   which loading the list up front gives either way.
5. **The anchor:** the runtime and ops's states, about 6,800 lines, between 7 and 70 ms cold from source.

If the cost a line comes out far below 1 µs, the saving is too small to justify the per-character list, and the
simpler course is to load every controller: that would be the owner's decision, put to the orchestrator.

## Result (run 2026-12-11, Godot 4.7.2, one machine; `TestLoadTime`)

**First, the export timed nothing.** The first run's release export read no script: the list files are `.txt`, which
are not resources, and the export leaves out what its include filter does not name, so the build read empty lists and
reported 0 µs. The preset now includes them, and a run that loads fewer scripts than its lists name fails the test.
That run's source timings stand as a first sample. The table is the third run's; the second gave the export figures
in brackets below.

| Way | Set | Scripts | Lines | Median (ms) | Least, most (ms) |
|---|---|---|---|---|---|
| source | the runtime (first phase, all 40 runs) | 23 | 3446 | 179.92 | 118.47, 318.12 |
| source | controllers 89 | 89 | 13357 | 1139.47 | 991.00, 1514.23 |
| source | controllers 58 | 58 | 8811 | 496.15 | 403.69, 941.31 |
| source | controllers 44 | 44 | 6649 | 411.06 | 302.63, 513.78 |
| source | controllers 32 | 32 | 4804 | 352.90 | 220.22, 411.24 |
| source | controllers 0 | 0 | 0 | 0.01 | 0.00, 0.01 |
| source | 32 small (input/command_list.gd) | 32 | 3648 | 381.69 | 339.29, 508.91 |
| source | 32 large (vm/exp.gd) | 32 | 11520 | 830.11 | 533.83, 858.36 |
| source | ops's states | 4 | 3650 | 63.88 | 49.39, 91.75 |
| release export | the runtime (first phase, all 40 runs) | 23 | 3446 | 51.74 | 47.49, 133.13 |
| release export | controllers 89 | 89 | 13357 | 278.52 | 259.11, 324.11 |
| release export | controllers 58 | 58 | 8811 | 208.84 | 168.02, 349.29 |
| release export | controllers 44 | 44 | 6649 | 157.74 | 126.38, 210.66 |
| release export | controllers 32 | 32 | 4804 | 107.17 | 92.84, 117.68 |
| release export | controllers 0 | 0 | 0 | 0.00 | 0.00, 0.00 |
| release export | 32 small (input/command_list.gd) | 32 | 3648 | 109.81 | 107.55, 131.55 |
| release export | 32 large (vm/exp.gd) | 32 | 11520 | 213.09 | 211.07, 225.83 |
| release export | ops's states | 4 | 3650 | 21.71 | 20.05, 41.72 |

The exported package holds the scripts as binary tokens (`.gdc`), the default the preset left alone [run: read in the
package].

- **The release export** (what a shipped desktop game does): all 89 stand-ins, 13,357 lines, in 279 ms [336]; Bola's
  58 in 209 [217]; so loading Bola's 58 rather than all 89 saves **70 ms [119]**. A fit through zero, the empty set
  taking none: **1.07 ms a script and 15 µs a line**, each set's median within 18% of it. The runtime as it is (23
  scripts, 3,446 lines) loads in 52 ms [63], the ops fixture's generated states (4 scripts, 3,650 lines) in 22 ms
  [33].
- **From source** (the kit's scratch, headless): all 89 in 616, 789 and 1,139 ms, the three runs' medians, which
  differ by more than the spread within a run: the source loads are not stable here, and why is not established (the
  test writes the project afresh, so its files are read cold every run; not looked into further). The third run's fit:
  1.46 ms a script and 66 µs a line, within 35%. The export takes a quarter to a half of the source's time.

**The expectation, against this:**
1. Linear: held for the export, within 18%; not shown from source, whose runs disagree.
2. **Wrong.** From source a line costs tens of µs (36 to 66 by run and fit), not 1 to 10, and each script about 1.4 ms more;
   all 89 stand-ins take 0.6 to 1.1 s, not 13 to 130 ms.
3. **Wrong in degree.** The export takes a quarter to a half of the source's time, not at least half of it.
4. **Wrong.** The saving of Bola's 58 against all 89 is 70 to 119 ms in the export (212 to 643 from source), not 4 to
   45 ms: the cost a script, about 1 ms, makes every script left out save more than its lines.
5. **Wrong.** The runtime and the ops fixture's states take 170 to 245 ms cold from source and 74 to 95 in the export,
   not 7 to 70.
6. Not met: a line costs far more than 1 µs, so the per-character list saves about a tenth of a second in an export.
   No decision follows from it: plan 7.4 stands.

**What it says for later steps** [read]. At about 1 ms a script, how code is split into files costs as much as its
length: 89 controller scripts are about 90 ms of fixed cost in an export before their lines, and the generated states,
which plan 7.2 splits by Statedef, would pay it once a file. The size of those groups is to be set from these costs.
The real controllers' length is unknown until they are ported; at the plan's 12,000 to 28,000 lines for the whole
port, the same fit gives some hundreds of milliseconds for a character's scripts in an export.

**Read, not measured:** a web export (above), and a lower-end machine.

