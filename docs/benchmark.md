# The benchmark (plan 7.2)

Does the generated GDScript run fast enough, and is a port of IKEMEN GO's bytecode interpreter faster or slower? The
plan answers it with a benchmark against a budget stated before measuring. This page states the budget, how it was
derived and what step 4 of Milestone 1a measures against it, with its caveats, all written before the first timing.
The timings follow, under their own heading.

**No world on this page before "The tick of a world of 26" has a command list** (found on 2026-12-24, after all of its timings up to that day): the benchmark's worlds are
built without inputs, so their players have no commands and `World.command_update` passes them by. Every tick timed here is therefore
too short by the command matching, the baselines among them. What is a difference between two of them stands: the cost per controller, of a
held character, of an explod and an afterimage, and the comparison of the forms, the builds and the Godot versions.

## The budget, set on 2026-12-10 before any timing

From plan 7.2: the world tick for 6 players and 20 helpers takes at most **4 ms on desktop** and **8 ms in a web
export**, on the development machine. Half of it is for controllers: 2 ms on desktop, 4 ms on web.

The derivation, per controller: Bola's IR gives 232 controllers a tick for a player and 21 for a helper [read: the
plan's count; not recounted here]. Six players and twenty helpers run 6 × 232 + 20 × 21 = 1,392 + 420 = **1,812
controllers a tick**. So a controller has 2 ms / 1,812 = **1.10 µs on desktop** and 4 ms / 1,812 = **2.21 µs on web**.

Generated code stays unless it misses the budget and the interpreter meets it (plan 7.2).

## What step 4 measures

- **The states.** The operator fixture's state 1000 (`tests/synthetic-fixtures/ops`), the same states the ops trace
  compares: 316 controllers, of which the 32 of the 16 rows whose trigger is not ported are left out (as in
  `TestOpsTrace`), so **284 controllers a tick for a player**. Each is a VarSet (or the fixture's one VelSet) of one
  expression; together they use every operator the runtime has ported.
- **State 1000's triggers are all true.** Every one of the 316 controllers has `trigger1 = 1`. So every controller runs
  on every tick, and every trigger is the cheapest one there is.
- **The world.** Two players, ops against ops, seeded from probe 12's tick 139 as the trace comparison is; no helpers,
  one instance. Each tick is `World.tick`: the run order, then for each player its negative state -1, the current
  state, and the position update. **568 controllers a tick.**
- **The three arms**, as in the four-way check: the plain form, the fallback form, and the interpreter running IKEMEN
  GO's compiled bytes of the same states.
- **A second state, reported apart: probe 29's `vgblock`, state 1000.** Thirteen controllers: a false trigger, four
  persistent blocks, two VarAdds and a ChangeState into the state itself every tenth run, which stops the block and
  runs the state again at once. The backend refuses persistence other than 1 and VarAdd, so the plain and fallback
  forms run 6 of the 13 and the interpreter all 13. A tick, for a player, by probe 29's model
  (`oracle/probes/p29-model.py`, its rules with a count added) over the timed ticks: the state runs 1.11 times; the
  interpreter visits 14.33 controllers and runs 9.81, the plain and fallback forms visit 6.56 and run 4.81. Two
  players, as for ops.
- **The baseline.** The same world and loop with state 1000 empty (every controller of it left out, in each form, for
  ops and for vgblock): the tick's own cost, which the per-controller figures subtract.
- **How.** A bench script runs the traced ticks 140 to 169 (each run's are compared with probe 12's or probe 29's
  trace, so the forms are known to do the checked work), then 300 warm ticks, which are discarded, then K timed ticks
  with the wall clock read around them. K is set for each state and form so that its timed ticks last about 2 s and
  about 6 s: the two must give the same time a tick within 15%, or the timing is void (set-up on the clock, work that
  is not steady, or a run too short to stand above the machine's noise). A first run with K = 2,000 and 6,000 for
  every state showed the last: ops's figures agreed, but vgblock's and the baselines', whose ticks take 12 to 20 µs,
  so that 2,000 of them last 30 ms, were 21 to 31% apart, though their minima agreed; that run is void for them. The
  K below come from that run's medians, on the editor build:

  | State | Plain | Fallback | Interpreter |
  |---|---|---|---|
  | ops | 4,000 and 12,000 | 600 and 1,800 | 120 and 360 |
  | vgblock | 100,000 and 300,000 | 20,000 and 60,000 | 3,000 and 9,000 |
  | ops, baseline | 120,000 and 360,000 | 70,000 and 210,000 | 24,000 and 72,000 |
  | vgblock, baseline | 120,000 and 360,000 | 70,000 and 210,000 | 24,000 and 72,000 | Every form of a state must end in the same state
  after the timed ticks (the plain and fallback forms of vgblock with each other). R = 5 rounds, each running every
  state and form once for each K, in turn, so drift on the machine falls on all of them; each run is a fresh Godot
  process started through the owner's kit (`kit.py scratch --fps 0`). The page gives the minimum, median and maximum
  over the five. No timing run starts while `kit.py leftovers` finds any headless Godot on the machine, other
  sessions' included: it waits for them, and says how long. Nothing else of this session runs meanwhile. The test
  that drives it runs only when asked (`VG_BENCH=1`), never in an ordinary test run.
- **Per controller** is the median tick's time less the baseline's median, divided by the controllers a tick: 568 run
  for ops; for vgblock, divided both by those run and by those visited. State -1's one controller a player, visited
  with a false trigger, stays in both the state's and the baseline's ticks.
- **The machine.** AMD Ryzen 9 9900X (12 cores, 24 threads), 62 GB, Windows 11 Pro; Godot 4.7.2 official. Wall-clock
  timings on a desktop that other programs share.

## Caveats

1. **In ops every trigger is true and trivial.** A real character's controllers mostly do not run on a given tick, and
   when they do, their trigger lines are longer than `1`. Ops measures the cost of a controller that always runs and
   does one VarSet. Vgblock adds false triggers, persistence and a ChangeState, but on thirteen controllers.
2. **One kind of controller.** The fixture's controllers are VarSets of expressions. A real character spends its
   ticks in ChangeState, HitDef, PlaySnd and the rest, none of which is ported yet.
3. **Two players, no helpers, one instance.** The budget is for six players and twenty helpers; helpers, several
   instances and a redirect-heavy character are not exercised.
4. **It does not decide D2.** The plan leaves that to step 1b's run with helpers and a real character.
5. **The expressions are the fixture's**, built to cover every operator, not to look like a character's.
6. **32-bit rounding is included**, as the forms do it: the plain form rounds after every float operation inline or
   through `round_f32`, the fallback form and the interpreter through `core/value.gd`. What rounding alone costs per
   operation is `harness/inline.gd`'s measurement (spike S1), not separated in these timings.
7. **Web** needs a web export of the bench project. It is made through the kit's export command when the kit has one,
   from a copy of the project made for the bench (an export scans the project), and opened in the built-in browser
   pane, whose browser and version the page will name.
8. **The binary.** The kit runs Godot's editor build (`Godot_v4.7.2-stable_win64.exe`), not the release export
   template a shipped game runs (`windows_release_x86_64.exe`, installed beside the web templates). GDScript's speed
   can differ between the two: the editor build keeps the debug checks the release template leaves out. The desktop
   timings below name the binary they ran on, and only the exported builds' are held against the budget.
   A desktop export is a Godot launch like the web one, and waits for the same ruling.
9. **No commands** (added on 2026-12-24): the worlds have no command list, as the note at the top says.

## Timings

### How the exported builds are timed (written before their timing)

A project made for the bench holds every state and form at once (`chars/<state>_<form>`, its main scene
`harness/bench_main.tscn`, which runs `TraceLib.bench` as `bench.gd` does), exported through the kit
(`kit.py export`) as a desktop release, a desktop debug and a web build (`TestExportBench`, under
`VG_BENCH_EXPORT=1`). A release build checks no GDScript at run time and reports no script error, so the work it
does is checked by hashes: the editor build runs each state, form and count once and gives the hashes of the traced
ticks (equal to the probes' traces in the editor build's own runs above), of the state after the warm ticks, and of
the end state. The debug export runs each once under `--strict` and must exit 0 with those hashes. The release export
(`kit.py run-export`) is then timed as the editor build was: five rounds, the same counts of timed ticks (so that the
hashes can be compared; its runs are shorter where it is faster), interleaved, every run with the editor build's
hashes, each started only once `kit.py leftovers` finds no headless Godot and, with `--exe`, no bench game on the
machine. The web build is timed in the built-in browser pane, from a driver page that runs each run in a fresh frame
of the export and collects its line; its hashes must be the editor build's too.

### The editor build, 2026-12-11

`Godot_v4.7.2-stable_win64.exe`, the editor build the kit runs, not the release template a game ships with, so
nothing here says whether the budget is met (caveat 8). Five rounds, each running every state and form once for
each count of timed ticks, in turn; 300 warm ticks discarded before each timing; 120 runs, each a fresh Godot through
`kit.py scratch --fps 0`. `kit.py leftovers` found no headless Godot on the machine before any of them. Every run's
traced ticks equalled its probe's trace, the forms that run the same controllers reached the same state after the
warm ticks, and each form reached the same end state in every round.

| State | Form | Timed ticks | ms a tick: min, median, max | Less the baseline's median, ms |
|---|---|---|---|---|
| ops | plain | 4000 | 0.4675, 0.6144, 0.6375 | 0.6011 |
| ops | plain | 12000 | 0.5762, 0.5895, 0.6512 | 0.5751 |
| ops | fallback | 600 | 2.6199, 3.4554, 3.9886 | 3.4229 |
| ops | fallback | 1800 | 2.9204, 3.1599, 3.4823 | 3.1331 |
| ops | interpreter | 120 | 17.5740, 18.8356, 22.2619 | 18.7627 |
| ops | interpreter | 360 | 14.9509, 17.4260, 22.1219 | 17.3587 |
| vgblock | plain | 100000 | 0.0193, 0.0197, 0.0223 | 0.0052 (void: the two counts 15% apart) |
| vgblock | plain | 300000 | 0.0146, 0.0172, 0.0193 | 0.0023 (void: the two counts 15% apart) |
| vgblock | fallback | 20000 | 0.1019, 0.1123, 0.1317 | 0.0859 |
| vgblock | fallback | 60000 | 0.0882, 0.1087, 0.1232 | 0.0814 |
| vgblock | interpreter | 3000 | 0.6790, 0.7631, 0.8731 | 0.6852 |
| vgblock | interpreter | 9000 | 0.5902, 0.7251, 0.7872 | 0.6571 |
| ops, baseline | plain | 120000 | 0.0119, 0.0132, 0.0178 | – |
| ops, baseline | plain | 360000 | 0.0118, 0.0145, 0.0149 | – |
| ops, baseline | fallback | 70000 | 0.0257, 0.0325, 0.0359 | – (void: the two counts 22% apart) |
| ops, baseline | fallback | 210000 | 0.0241, 0.0267, 0.0311 | – (void: the two counts 22% apart) |
| ops, baseline | interpreter | 24000 | 0.0624, 0.0729, 0.0799 | – |
| ops, baseline | interpreter | 72000 | 0.0640, 0.0673, 0.0793 | – |
| vgblock, baseline | plain | 120000 | 0.0118, 0.0146, 0.0158 | – |
| vgblock, baseline | plain | 360000 | 0.0121, 0.0148, 0.0161 | – |
| vgblock, baseline | fallback | 70000 | 0.0239, 0.0264, 0.0350 | – |
| vgblock, baseline | fallback | 210000 | 0.0271, 0.0273, 0.0319 | – |
| vgblock, baseline | interpreter | 24000 | 0.0583, 0.0780, 0.0939 | – |
| vgblock, baseline | interpreter | 72000 | 0.0572, 0.0680, 0.0750 | – |

Two cells are void by the 15% rule, though each lies within the others' spread. Even runs of 2 to 6 s vary by 20 to
30% between rounds on this shared machine (min against max above), so a figure here is good to about a fifth; the
forms differ by far more than that.

**Per controller**, the median less the baseline's median:

| State | Plain | Fallback | Interpreter |
|---|---|---|---|
| ops, a controller run (568 a tick) | 1.06 and 1.01 µs | 6.03 and 5.52 µs | 33.0 and 30.6 µs |
| vgblock, a controller run (plain and fallback 9.63 a tick, the interpreter 19.63) | void | 8.9 and 8.5 µs | 34.9 and 33.5 µs |
| vgblock, a controller visited (13.11 a tick, 28.66) | void | 6.6 and 6.2 µs | 23.9 and 22.9 µs |

Each pair is the short count's and the long count's. Ops's fallback figures subtract the void fallback baseline, about 1% of them. On ops the fallback form costs about five times the plain form,
and the interpreter about thirty times. The plain form's vgblock figure is void: its controllers cost so little that
the tick's own 15 µs (with no command matching) is most of what is timed.

### The exported builds, 2026-12-11

The desktop release and debug exports (`windows_release_x86_64.exe`, `windows_debug_x86_64.exe`, Godot 4.7.2's own
templates) and the web export (`web_nothreads_release.zip`) were made through `kit.py export` from the project made for
the bench (`TestExportBench`). The debug export ran each state, form and count once under `--strict`: every run exit
0, with the editor build's three hashes. The release export was timed in five rounds as the editor build was (120
runs through `kit.py run-export`, every one with the editor build's hashes, `kit.py leftovers` empty of Godot and of
bench games before each). The web export was timed in the built-in browser pane, the Claude app's Chromium
(`Chrome/156.0.8078.129`, app 18.57950.2): the pane was hidden in the app, but the page reported
`document.visibilityState` visible and `document.hidden` false, so the browser's background throttling did not apply,
and the page did not have focus. Its driver page ran the same 120 runs, each in a fresh frame of the export, one after
another; every one printed the editor build's hashes. Milliseconds a tick, minimum, **median** and maximum over the
five rounds:

| State | Form | Timed ticks | Editor build | Release export | Web | Release ÷ editor |
|---|---|---|---|---|---|---|
| ops | plain | 4,000 | 0.4675, **0.6144**, 0.6375 | 0.4261, **0.5352**, 0.5710 | 0.5663, **0.6287**, 1.4210 (void) | 0.87 |
| ops | plain | 12,000 | 0.5762, **0.5895**, 0.6512 | 0.4271, **0.4774**, 0.5562 | 0.6125, **0.7983**, 1.1932 (void) | 0.81 |
| ops | fallback | 600 | 2.6199, **3.4554**, 3.9886 | 2.3373, **2.8474**, 2.9543 (void) | 2.3197, **2.6502**, 3.7490 (void) | 0.82 |
| ops | fallback | 1,800 | 2.9204, **3.1599**, 3.4823 | 1.9579, **2.1796**, 3.0868 (void) | 2.7193, **3.4121**, 4.5592 (void) | 0.69 |
| ops | interpreter | 120 | 17.5740, **18.8356**, 22.2619 | 14.6835, **19.9166**, 20.8669 | 23.7658, **24.8200**, 36.6208 | 1.06 |
| ops | interpreter | 360 | 14.9509, **17.4260**, 22.1219 | 15.1764, **18.4645**, 20.6055 | 24.9556, **28.9008**, 34.9928 | 1.06 |
| vgblock | plain | 100,000 | 0.0193, **0.0197**, 0.0223 (void) | 0.0144, **0.0165**, 0.0184 | 0.0205, **0.0244**, 0.0477 (void) | 0.84 |
| vgblock | plain | 300,000 | 0.0146, **0.0172**, 0.0193 (void) | 0.0144, **0.0162**, 0.0164 | 0.0206, **0.0289**, 0.0407 (void) | 0.94 |
| vgblock | fallback | 20,000 | 0.1019, **0.1123**, 0.1317 | 0.0824, **0.0875**, 0.0966 | 0.0970, **0.1547**, 0.2257 (void) | 0.78 |
| vgblock | fallback | 60,000 | 0.0882, **0.1087**, 0.1232 | 0.0819, **0.0894**, 0.0914 | 0.0865, **0.1061**, 0.1477 (void) | 0.82 |
| vgblock | interpreter | 3,000 | 0.6790, **0.7631**, 0.8731 | 0.6054, **0.7661**, 0.8179 | 1.0068, **1.1472**, 1.4528 | 1.00 |
| vgblock | interpreter | 9,000 | 0.5902, **0.7251**, 0.7872 | 0.6753, **0.7032**, 0.7913 | 0.8403, **1.1147**, 1.5901 | 0.97 |
| ops, baseline | plain | 120,000 | 0.0119, **0.0132**, 0.0178 | 0.0102, **0.0129**, 0.0145 | 0.0181, **0.0188**, 0.0251 | 0.98 |
| ops, baseline | plain | 360,000 | 0.0118, **0.0145**, 0.0149 | 0.0115, **0.0131**, 0.0147 | 0.0149, **0.0179**, 0.0204 | 0.90 |
| ops, baseline | fallback | 70,000 | 0.0257, **0.0325**, 0.0359 (void) | 0.0192, **0.0269**, 0.0278 | 0.0267, **0.0415**, 0.0535 (void) | 0.83 |
| ops, baseline | fallback | 210,000 | 0.0241, **0.0267**, 0.0311 (void) | 0.0222, **0.0259**, 0.0285 | 0.0215, **0.0339**, 0.0537 (void) | 0.97 |
| ops, baseline | interpreter | 24,000 | 0.0624, **0.0729**, 0.0799 | 0.0544, **0.0663**, 0.0735 | 0.0855, **0.1524**, 0.1633 (void) | 0.91 |
| ops, baseline | interpreter | 72,000 | 0.0640, **0.0673**, 0.0793 | 0.0599, **0.0673**, 0.0815 | 0.0759, **0.1181**, 0.1799 (void) | 1.00 |
| vgblock, baseline | plain | 120,000 | 0.0118, **0.0146**, 0.0158 | 0.0106, **0.0134**, 0.0140 | 0.0139, **0.0159**, 0.0404 | 0.92 |
| vgblock, baseline | plain | 360,000 | 0.0121, **0.0148**, 0.0161 | 0.0138, **0.0141**, 0.0143 | 0.0133, **0.0174**, 0.0228 | 0.95 |
| vgblock, baseline | fallback | 70,000 | 0.0239, **0.0264**, 0.0350 | 0.0197, **0.0251**, 0.0277 | 0.0284, **0.0322**, 0.0449 | 0.95 |
| vgblock, baseline | fallback | 210,000 | 0.0271, **0.0273**, 0.0319 | 0.0228, **0.0255**, 0.0279 | 0.0219, **0.0308**, 0.0479 | 0.93 |
| vgblock, baseline | interpreter | 24,000 | 0.0583, **0.0780**, 0.0939 | 0.0573, **0.0699**, 0.0790 | 0.0992, **0.1122**, 0.1492 | 0.90 |
| vgblock, baseline | interpreter | 72,000 | 0.0572, **0.0680**, 0.0750 | 0.0647, **0.0674**, 0.0728 | 0.0750, **0.1163**, 0.1379 | 0.99 |

Void cells are by the 15% rule, each verdict taken at full precision. The web build is noisier than the desktop: 12
of its 24 cells are void, and a tick's time in one cell ranged up to 2.5 times its minimum.

**Per controller**, the median less the baseline's median (short count, long count):

| State | Build | Plain | Fallback | Interpreter |
|---|---|---|---|---|
| ops, a controller run (568 a tick) | editor | 1.06 and 1.01 µs | 6.03 and 5.52 µs | 33.0 and 30.6 µs |
| | release | 0.92 and 0.82 µs | 4.97 and 3.79 µs (void) | 35.0 and 32.4 µs |
| | web | 1.07 and 1.37 µs (void) | 4.59 and 5.95 µs (void) | 43.4 and 50.7 µs |
| vgblock, a controller run (9.63 a tick; the interpreter 19.63) | editor | void | 8.9 and 8.5 µs | 34.9 and 33.5 µs |
| | release | 0.32 and 0.22 µs | 6.5 and 6.6 µs | 35.5 and 32.4 µs |
| | web | void | void | 52.7 and 50.9 µs |

**Against the budget** (1.10 µs a controller on desktop, 2.21 µs on web), on this fixture and its caveats only: the
plain form is under it on the desktop release (0.82 and 0.92 µs for ops) and, though its cells are void, on the web
(1.07 and 1.37 µs). The interpreter is about thirty times over it on the desktop and about twenty times over on the
web. The fallback form is three to five times over on the desktop. By plan 7.2's rule, generated code stays unless it
misses the budget and the interpreter meets it; here the plain form meets it and the interpreter misses it by far. D2
is still step 1b's to decide, with helpers and a real character.

**Between the builds**, the release template runs the generated forms in 0.7 to 0.95 of the editor build's time, the
cost of the GDScript checks the editor build keeps; the interpreter takes the same time in both. The web build's
medians are 1.0 to 1.6 times the release's.

**A release build reports no script error.** It checks no GDScript at run time: in the debug export, an argument read
out of bounds stopped with a script error, while the release export went on past it and exited 120 later. So the
release timings are trusted through the debug export's run under `--strict` and the hashes. What a shipped build does at
a branch not ported is in `docs/vibugen-vs-ikemen.md`.

**The halt's checks (2026-12-11).** The world checks for a branch not ported after each entity's turn
(`World.check_halt`), on the path every tick takes. One cell was run before and after it came in, on the editor
build: ops in the plain form, the short count (4000 ticks a run), seven runs of each, interleaved, the runtime and
harness of commit 9aa9c7c against the halt's. Before, 450.3 to 456.0 µs a tick, median 454.6; after, 450.7 to 459.1,
median 456.9: 0.5 % apart, the ranges overlapping, within this cell's spread in the table above.

### Godot 4.8 beside 4.7.2, 2026-12-21

The runtime now targets Godot 4.8 (4.8.stable.official.6b1d9928d). Before this day the benchmark did not run at all, in
either version: the round timer, ported in step 1b, ran out in the middle of a timing, and the traced ticks were
compared on the default stage, not the probes'. `TraceLib.bench` now stops the timer after the traced ticks and takes
the stage. The editor builds, the runtime unchanged between them, timed as above (five rounds, 120 runs each), each
with nothing else started on the machine:

| State | Form | Timed ticks | 4.7.2, ms a tick: min, median | 4.8, ms a tick: min, median |
|---|---|---|---|---|
| ops | plain | 4000 | 0.6538, 0.8023 | 0.6433, 0.6647 |
| ops | plain | 12000 | 0.6603, 0.7222 | 0.5612, 0.6182 |
| ops | fallback | 600 | 3.0157, 3.8229 | 2.5662, 2.8224 |
| ops | fallback | 1800 | 3.0738, 4.1123 | 2.4540, 2.6848 |
| ops | interpreter | 120 | 19.1103, 21.8230 | 16.5361, 19.6778 |
| ops | interpreter | 360 | 18.7631, 24.2274 | 16.0669, 18.0442 |
| vgblock | plain | 100000 | 0.1674, 0.1887 | 0.1628, 0.1853 |
| vgblock | plain | 300000 | 0.1691, 0.2003 | 0.1641, 0.1744 |
| vgblock | fallback | 20000 | 0.2397, 0.2881 | 0.2193, 0.2348 |
| vgblock | fallback | 60000 | 0.2940, 0.3180 | 0.2276, 0.2577 |
| vgblock | interpreter | 3000 | 0.8625, 1.0879 | 0.7851, 0.8743 |
| vgblock | interpreter | 9000 | 1.0197, 1.0989 | 0.7991, 0.8694 |
| ops, baseline | plain | 120000 | 0.1131, 0.1238 | 0.1120, 0.1184 |
| ops, baseline | plain | 360000 | 0.1157, 0.1311 | 0.1107, 0.1166 |
| ops, baseline | fallback | 70000 | 0.1270, 0.1397 | 0.1239, 0.1431 |
| ops, baseline | fallback | 210000 | 0.1351, 0.1521 | 0.1210, 0.1276 |
| ops, baseline | interpreter | 24000 | 0.1708, 0.1855 | 0.1616, 0.1839 |
| ops, baseline | interpreter | 72000 | 0.1817, 0.2040 | 0.1649, 0.1750 |
| vgblock, baseline | plain | 120000 | 0.1127, 0.1183 | 0.1074, 0.1356 |
| vgblock, baseline | plain | 360000 | 0.1167, 0.1339 | 0.1100, 0.1231 |
| vgblock, baseline | fallback | 70000 | 0.1285, 0.1404 | 0.1232, 0.1290 (void: the two counts 15% apart) |
| vgblock, baseline | fallback | 210000 | 0.1331, 0.1358 | 0.1250, 0.1518 (void: the two counts 15% apart) |
| vgblock, baseline | interpreter | 24000 | 0.1704, 0.1983 | 0.1796, 0.1814 |
| vgblock, baseline | interpreter | 72000 | 0.1816, 0.2222 | 0.1732, 0.2023 |

Every traced tick equalled its probe's trace in both versions, and every form reached one end state. 4.8's minimum is
the lower one in 23 of the 24 rows and its median in 21. Each version was timed once, one after the other and not
interleaved, so this shows that 4.8 is not slower here, not by how much it is faster. An earlier 4.8 run is left out:
Go builds ran on the machine during it, and three cells were void. The exported builds were not timed again.

**The tick around the controllers costs more than in 1a**: the plain baseline, two players with no controller and no commands, is about
0.11 ms at its fastest here and was 0.012 ms on 2026-12-11, before the camera, the push, the round and the hits were
ported. The budget's half for that part is 2 ms, for six players and twenty helpers.

### The tick before and after the binds, 2026-12-24

The binds (step 1d.1) put a test of a held character on the path of every tick. Timed with a script of the moment, not kept,
on the editor build of 4.8 in the plain form: the runtime and harness of commit e7148c9 against those of c2761e3, two
worlds of two players with no controller at all and no commands, 30,000 ticks a run after 300 discarded, nine rounds interleaved, nothing else
started on the machine:

| World | Before, µs a tick: min, median, max | After |
|---|---|---|
| ops against ops, its baseline | 110.4, 111.1, 111.8 | 110.6, 111.2, 111.7 |
| `vgbinda` against `vgbindb`, every controller left out | 117.7, 118.4, 119.1 | 117.6, 118.3, 119.0 |
| the same, one held by the other for good, 45 apart | – | 127.1, 127.7, 128.6 |

Nobody held, the two agree within 0.1 µs, inside the spread of a cell. One held costs about 9 µs a tick, for whoever is held at that moment.

### The tick before and after the effects, 2026-12-24

Step 1d.2 put afterimages, explods and their pauses on the path of every tick. Timed the same way (the editor build of 4.8, the
plain form, ops against ops with no controller at all and no commands, 20,000 ticks a run after 300 discarded), all arms alternating in one run of
seven rounds. The rule was fixed before the run: it counts when every arm's slowest round is at most 4 % above its fastest and the
load of the whole processor has a median of at most 10 % and never passes 20 %. It gave 3.4 % at worst, 6 % and 17 %.

| World | µs a tick: min, median, max | Against the free one's median |
|---|---|---|
| the binds' commit, c2761e3 | 118.4, 119.1, 120.1 | |
| before the effects, 61cd8f9 | 118.2, 118.8, 119.4 | |
| after them, 757c872, nothing shown | 118.2, 118.3, 120.3 | |
| after, 10 explods for each player that never end | 162.8, 163.9, 168.4 | + 45.6: 2.3 for an explod |
| after, an afterimage on each player that never ends | 141.8, 142.6, 144.1 | + 24.3: 12.2 for a character |

**With nothing shown the effects cost nothing** that this can see. The figures are this day's and not to be set beside the section
above: there the same commit, c2761e3, gave a median of 111.2 on this world, here 119.1.

The order in which things are drawn is worked out once a frame, not a tick (`DrawOrder.of`), and was timed apart, as what it
adds to a tick that calls it each time:

| World | Things drawn | µs a tick with it: min, median, max | What it adds, by the medians |
|---|---|---|---|
| nothing shown | 2 | 123.2, 124.1, 125.1 | 5.8 |
| the afterimages | 12 | 162.3, 163.5, 164.8 | 20.9 |
| the explods | 22 | 221.6, 223.4, 227.0 | 59.5 |

**Against the budget**, a sum and not a measurement, and **too low: it holds no command matching**, whose cost was not known on that day. The part of the tick outside the controllers has 2 ms for 6 players and 20
helpers. At half of 118.3 µs each, 26 of them take 1.54 ms; an afterimage on each of the 6 players adds 0.07 and 100 explods 0.23:
1.84 ms of the 2 without the commands, so it does not show that the budget is met. It takes the cost to grow in a straight line and a helper to cost
what a player does. The tests of every pair of characters grow faster than that. No world of 26 has been timed, nor this tick in
the release build.

### The tick of a world of 26, 2026-12-24

**Written and committed before any timing.** What the budget is about, for the first time in one world and with commands: 6 players and 20
helpers. No Helper controller exists yet, so a helper is a **stand-in**: a character in the world with its player's number and side, which is
no player and has no commands of its own, standing in state 0 above the fight, where every check is made of it and no box meets its own. (One
that is hit or attacks stops the run by name: a helper's juggle points.)

The plain form, the editor build of 4.8, on Bola (101 commands) and, in one arm, `vgcmd` (26). In all arms but the last every controller is
left out and the players stand without control, so that what is timed is the tick around the controllers. The keys, where there are any, are
two generated fights' a pair of players, each player its own (`oracle/probes/fight-gen.py`, seeds 1 to 13, 3,000 ticks): walks, jumps, guards,
buttons and Bola's own commands. From the round's start, 300 ticks and then 300 more are discarded.

| Arm | World | Expected, µs a tick |
|---|---|---|
| 1a | two players, no commands | 118, the figure above |
| 1b | the same with commands, no key pressed | below 1c |
| 1c | the same, a fight's keys | 240 |
| 2 | six players | 730 |
| 3 | six players and 20 stand-ins | 1,700 |
| **4** | the same, an afterimage on each player and 100 explods, none of which end | **2,000** |
| **4d** | the same, the six of them different characters: Bola under six names, each with one command's name changed, so that each player steps six lists, as IKEMEN GO does | **3,800** |
| 5 | 26 players: the pushing of 338 pairs, 18 in arm 3 | 4,500 |
| 6 | Bola and `vgcmd`: what one more list of 26 commands for each costs | 270 |
| **7** | arm 4 with Bola's controllers running, the ones the backend writes (107 are left out): a fight of six, in which nobody is beaten | **3,200** |

**Where the expectation comes from.** Reading, and rough: 30 µs a tick, 40 a character, 5 a pair tested for pushing, 0.2 a pair in hit
detection, the effects as timed above, 1.06 µs a controller for about 1,060 visited a tick in arm 7 (the budget counts 1,812), and **a guess of
60 µs for a list of commands, which nothing on this page had timed**. The untimed runs that checked what each arm holds felt slower than that
guess allows; it stands as it was sent for review.

**The rule.** All arms alternate in one run of seven rounds, each in a fresh Godot. The run counts when every arm's slowest round is at most
4 % above its fastest and the load of the whole processor has a median of at most 10 % and never passes 20 %. The medians decide, not
rounded: arm 4 against the 2 ms of the tick outside the controllers, arm 7 against the whole 4 ms, and arm 4d beside arm 4, since six
different characters are what a game has. One that is over in the editor build is timed in the release export before anything is concluded,
for the budget is held against that. One that is over there too goes to the project's owner. Nothing is made faster in this step.

#### Result, 2026-12-25: arm 7 misses its limit in the release export

Medians of seven rounds, µs a tick. The release export is the build that decides; it was timed twice and the two runs agree within 1 %. The second is shown.

| Arm | World | Expected (editor) | Editor | **Release export** | Its rounds | Limit |
|---|---|---|---|---|---|---|
| 1a | two players, no commands | 118 | 123.2 | 90.6 | 90.1 to 91.4 | |
| 1b | two, no key pressed | below 1c | 531.1 | 431.0 | 426.6 to 432.5 | |
| 1c | two, a fight's keys | 240 | 576.5 | 463.1 | 461.2 to 467.3 | |
| 2 | six | 730 | 1,672.3 | 1,352.4 | 1,343.5 to 1,366.8 | |
| 3 | six and 20 stand-ins | 1,700 | 2,247.3 | 1,780.1 | 1,767.4 to 1,789.6 | |
| **4** | the same, with effects | 2,000 | 2,511.9 | **1,954.2** | 1,944.6 to 1,966.0 | 2,000: **met, by 2 %** |
| **4d** | the same, **six different characters** | 3,800 | 9,722.6 | **7,488.9** | 7,402.9 to 7,588.7 | beside arm 4: **3.8 times it** |
| 5 | 26 players | 4,500 | 8,073.2 | 6,373.7 | 6,289.5 to 6,541.3 | |
| 6 | Bola and `vgcmd` | 270 | 675.0 | 541.6 | 537.4 to 543.9 | |
| **7** | arm 4 with Bola's controllers running | 3,200 | 5,611.5 | **4,134.6** | 4,106.6 to 4,135.5 | 4,000: **missed, by 3.4 %**, in every round |

**Whether the runs count.** By the letter none does, and the rule is not loosened for it. Release, second run (shown): the load's median 6 %, at most 15 %, every arm at most 2.5 % apart but arm 5, which was 4.004 %.
Release, first run: every arm at most 2.3 % apart, the load's median 6 %, but one of its 139 samples was 23 %. In both, every round of arm 7 is over its limit and every round of arm 4 under. The editor build's run does not
count at all (arms up to 58.6 % apart, the load up to 41 %) and is there for the order of size.

**What it is made of**, in the release export, by subtraction:

- **Bola's command list costs about 186 µs a tick** (its 101 commands and the 13 of the configuration's own file) for each player that steps it, three times the 60 guessed, and 170 with no key pressed (1b). Six of them are 1,110 of arm 4's 1,954 µs.
- **Six different characters step 36 lists**, for every player keeps each other character's list too, as IKEMEN GO does, to have it when it is put in that one's states. The 30 more are the 5,535 µs between 4 and 4d.
- **Bola's controllers cost about 2.0 µs each**, not 1.06: 2,180 µs for about 1,060 visited by the six players and the stand-ins' own few. 107 of Bola's are left out because they are not compiled yet; the budget
  counts 1,812 a tick.
- **Six different characters fighting** were not timed. 4d and the controllers of arm 7 add up to about **9,700 µs**, of the 16,667 a frame has.

**With every controller in: sums, not measurements.** At 2.06 µs for each of the 1,812 controllers a tick the budget counts (232 for a player, 21 for a helper):

| World | Outside the controllers | Controllers | Sum |
|---|---|---|---|
| six Bolas and 20 helpers | 1,954 (arm 4) | 3,733 | **about 5.7 ms** |
| six different characters and 20 helpers | 7,489 (arm 4d) | 3,733 | **about 11.2 ms** |
| two different characters, no helpers | 91 (arm 1a) and four lists, 745 | 956 | **about 1.8 ms** |

**An error in the set-up**, found before anything was concluded: the stand-ins were given a player's `keyctrl`, so each ran Bola's state -1 on every tick, which a helper does not unless its controller asks for it
(char.go 3522, 11948). It made arm 7 11,074 µs in the editor build and 7,940 in the release export. Those two runs are void, and every arm was timed again.

The release export's end states equal the editor build's in every arm, and the debug export ran arms 1c, 4d and 7 with no script error (that was before the set-up was corrected). The timing's scripts are not in the repository.

## The speed step: the command matcher (2026-12-25)

**Written before the timing**, down to the results. The world, the arms and the rule are those of the world of 26 above; no limit is changed. The runtime's three shortcuts (`docs/port-map.md`): A, an idle command leaves at once; B, each key is read once a tick;
C, a command at rest is stepped only on a tick its first step matches.

**Versions**, alternating in one session, each its own release export: `old`, the runtime before the step (59777fc); `ab` (52c8abd); `abc` (8c142a4); `bc`, the last without A's way out, which C may have made needless; `c`, C alone. A sixth, `abcT`, in arm 7 only, is
not in the repository: the runtime of `abc`, with Bola's triggers written another way by a prototype of the generator (below). Arms 1c, 4, 4d and 7, seven rounds. All versions must reach the same end state in each arm, or the run stops.

**The rule for this run**, stricter than above: no round starts before 60 s in which all other programs together used less than one core, with no editor or packaged game among them. What they use during each round is measured (the machine's busy
time less that of the round's own processes); a round with more than one core of it is thrown away and run again. If the machine is not quiet within 45 minutes, the differences between the versions count and the figures against the limits do not.

**Expected**, release, µs a tick, from the proposal of the step, worked out from the first timing's 186 µs a list and before any of it was built:

| | old | ab | abc | Limit |
|---|---|---|---|---|
| one of Bola's lists | 186 | 70 | 22 | |
| arm 4 | 1,954 | 1,260 | 970 | 2,000 |
| arm 4d | 7,489 | 3,310 | 1,590 | none of its own |
| arm 7 | 4,135 | 3,440 | 3,150 | 4,000 |

C stays only if it saves at least half of what is expected of it: 145 of arm 4's 290, 860 of 4d's 1,720. Then the least code is kept: A or B stays only if leaving it out costs more than the rounds differ among themselves, in arm 4, 4d or 7.
`bc` is expected to equal `abc`, and `c` to cost about 5 µs a list more than `bc`: 28 first steps asked of the buffer and not of the table.

**What was seen before this was written:** each version's arms were run once on a busy machine, to compare their end states, which are equal. Those times were seen. They are not results, and the expectations above are older than they are.

**A controller's cost.** Bola's controllers cost about 2.0 µs each where 1.06 was expected. Counted in the generated code, not timed: 112 of Bola's 1,002 controllers are written with a `Value` object for each operand, and 90 of the 112 are in
the states -1, -2 and -3, which run on every tick: 90 of the 181 there. The generator writes a trigger that way when it would split into more than four paths, and an `&&` between trigger lines splits when one side is a number, as `movecontact` is,
though a trigger is only ever asked whether it is zero. The timing calls the three states alone, in both ways of writing, and the calls that their triggers make.

### Results (2026-12-25)

A quiet run by the rule above: the machine was calm 6 minutes after the start, 5 rounds were thrown away and run again (the others had used 1.3 to 2.3 cores), and in the 147 kept they used 0.31 cores in the median and 0.95 at most.
Every version reached the same end state in every arm. Medians of seven rounds, release export, µs a tick:

| Arm | `old` | `ab` | `abc` | **`bc`, what is kept** | `c` | Limit |
|---|---|---|---|---|---|---|
| 1c, two and a fight's keys | 472.8 | 301.8 | 199.2 | **196.7** | 208.6 | |
| 4, six and 20 stand-ins, effects | 2,038.1 | 1,531.2 | 1,204.8 | **1,196.5** | 1,229.0 | 2,000: **met, by 40 %** |
| 4d, the same, six different | 7,884.9 | 4,423.9 | 2,339.9 | **2,298.6** | 2,893.5 | none of its own |
| 7, arm 4 with Bola's controllers running | 4,372.9 | 3,845.8 | 3,501.3 | **3,496.4** | 3,543.0 | 4,000: **met, by 13 %** |
| each list more (4d less 4, over 30) | 194.9 | 96.4 | 37.8 | **36.7** | 55.5 | |

**What does not count by the page's 4 % rule:** 4d's `ab` (10.0 % between its slowest and fastest round), `bc` (5.3 %) and `abc` (4.6 %). Every other arm is at most 3.9 % apart. 4d has no limit, and what is concluded from it below is
larger than the spread.

**Less was reached than expected** in the sums: arm 4 970 expected, 1,197 reached; 4d 1,590 and 2,299; arm 7 3,150 and 3,496. A list costs 37 µs, not 22. The code before the step is also slower here than in the first timing (arm 4 2,038 µs, not 1,954, which
is over its limit; arm 7 4,373, not 4,135). Whether that is the machine or what kfm's step added was not separated.

**What stays.** C saves 326 µs in arm 4 and 2,084 in 4d (`ab` less `abc`), where 145 and 860 were asked. Without B (`c`) 4d costs 595 µs more and arm 4 33, both more than the rounds differ: B stays. Without A (`bc`) no arm costs more: A is out of the code.
What is in the repository now is `bc`, byte for byte the runtime that was timed.

### Where a controller's time goes

In the same quiet machine, medians of seven, release export: one Bola with no key pressed, the states that run on every tick called alone.

| | Controllers | written with `Value` objects | As generated today | With the prototype |
|---|---|---|---|---|
| state -1 | 52 | 38 | 251.2 µs | 59.8 µs |
| state -2 | 115 | 47 | 53.3 | 17.9 |
| state -3 | 14 | 5 | 26.4 | 20.8 |
| together | 181 | 90 | **330.9** | **98.5** |
| arm 7 | | | 3,501 | **2,270** |

What a trigger calls, µs each: a `Value` made 0.37, `||` of two of them 0.22, **a command read by name 0.96**, `p2` 0.45, `enemynear` 0.33, `movecontact` 0.08, the test of a changed state's hit pause 0.08, a variable 0.03, the state's number 0.02.

- **The `Value` objects are the larger part.** State -1's 38 controllers written with them come to about 6 µs each, a plain one to about 1.1.
- **Reading commands is nearly all that is left of state -1:** 56 reads a tick over the three states with no key pressed (counted; 55 with the prototype), at 0.96 µs. The name is looked up each time, for the player that owns the state and again for the one that runs it.
- **The prototype** writes a trigger as what it is asked, whether it holds: one expression where it can, else one local, `holds`, set by a few lines. 8 of Bola's 1,002 controllers are still written with objects, not 112, and all of Bola's
  states are 10,503 lines of code, not 15,687. It is not in the repository. Run on it in a copy: arm 7 ends in the same state; 100 of the 101 backend tests pass, every comparison with IKEMEN GO among them, and the one that fails counts how
  many controllers are written which way. kfm's matches were not run on it.
- **What the prototype leaves out:** the right side of a `||` or `&&` once the left has decided, which IKEMEN GO works out and throws away. It keeps it where it assigns with `:=` or draws a random number. A trigger there that the runtime
  does not know would no longer stop the run.

**With every controller in: sums, not measurements.** Arm 7 less arm 4, over the 1,060 or so controllers visited, is 2.17 µs a controller today and 1.00 with the prototype. For the 1,812 a tick that the budget counts:

| World | Outside the controllers | As generated today | With the prototype | Limit |
|---|---|---|---|---|
| six Bolas and 20 helpers | 1,197 (arm 4) | **about 5.1 ms** | **about 3.0 ms** | 4 |
| six different characters and 20 helpers | 2,299 (arm 4d) | about 6.2 | about 4.1 | none of its own |

The controllers not compiled yet, 107 of Bola's, are taken to cost what the others do.

## The controllers' triggers, written as what they are asked (2026-12-25)

A controller's trigger is only asked whether it holds. The plain form keeps the value's kind on every path instead, and past four paths it gives up. From now on a trigger is one
condition, or a local (`holds_1`) set by a few lines. Written before the generator is changed:

**What may be left out.** IKEMEN GO works out both sides of a `||` or `&&` inside one trigger line. GDScript stops at the side that decides, so a read that changes something must not
stand where it can be skipped: P2 in every form, EnemyNear, `random` and `:=` (`oracle/probes/p76-nearest.md` has where each is in the source). A search such as `p2 = e.p2()` is a
statement anyway: it goes before the line's condition and is always made. Only where a line needs an `if` of its own may its right side stand inside it, and only when every read in it
is one that changes nothing.

**Expected**, before and after in one session under the last timing's rule for a machine others use:

| | Before | After |
|---|---|---|
| Arm 4, arm 4d (no controller of a character's own runs) | 1,197 and 2,299 µs a tick | the same, within what the rounds differ |
| Arm 7 (limit 4,000) | 3,496 | about 2,300 |
| A controller in arm 7 | 2.17 µs | about 1.00 |
| States -1, -2 and -3, one idle Bola | 331 µs | about 100 |
| Bola's controllers written with `Value` objects | 112 of 1,002 | 8 or fewer |

The figures are the prototype's. The reads it left out cost something (27 of Bola's lines read P2 or EnemyNear right of a `||` or `&&`); a search with the same constant id twice in one
trigger is made once, which saves about as much. Least sure of: the conditions written over several lines and one level deep; if that costs measurable time it stays, unless arm 7 misses
its limit.

### Results (2026-12-25)

`before` is 64f9832, `after` is 7f9c394, and the prototype's export of the last timing ran beside them in arm 7 and in the states alone. The arms were timed on a quiet machine by the rule above: calm 25 minutes after the start, 17 rounds thrown
away and run again (the others had used 1.03 to 1.86 cores), and in the 63 kept they used 0.42 cores in the median and 0.98 at most. All versions reached the same end state in every arm. Medians of seven rounds, release export, µs a tick:

| Arm | Before | **After** | Prototype | Limit |
|---|---|---|---|---|
| 1c, two and a fight's keys | 198.7 | **197.5** | | |
| 4, six and 20 stand-ins, effects | 1,207.1 | **1,199.3** | | 2,000: **met, by 40 %** |
| 4d, the same, six different | 2,311.9 | **2,295.8** | | none of its own |
| 7, arm 4 with Bola's controllers running | 3,590.8 | **2,241.2** | 2,267.2 | 4,000: **met, by 44 %** |
| a controller (7 less 4, over 1,060) | 2.25 | **0.98** | 1.01 | 1.10 |

No arm is more than 3.9 % between its slowest and its fastest round, so each counts by the page's 4 % rule.

One Bola with no key pressed, the states that run on every tick called alone:

| | Controllers | Before | **After** | Prototype |
|---|---|---|---|---|
| state -1 | 52 | 251.4 µs | **59.1** | 60.3 |
| state -2 | 115 | 53.7 | **15.5** | 17.7 |
| state -3 | 14 | 26.5 | **20.4** | 20.7 |
| together | 181 | **331.6** | **95.0** | 98.7 |

These were timed twice. The first time the 45 minutes had passed, two rounds with 1.8 cores of other work were kept, and `after`'s state -1 was 13 % apart: it does not count. The second time every round kept the rule (5 thrown away, 0.80 cores at most).
The prototype's states -1 and -2 are 5.2 % and 4.8 % apart and do not count; they are only beside the others here.

**Against what was expected:**

- Arm 7 2,241 µs, about 2,300 expected; a controller 0.98 µs, 1.00 expected; the three states 95 µs, 100 expected; arms 4 and 4d the same within what the rounds differ. **Two of Bola's 1,002 controllers** are written with `Value` objects, 8 or fewer expected: both
  for a parameter, none for a trigger.
- **The flat and broken lines cost nothing that shows**: arm 7 is 26 µs less than the prototype's, which is within what the rounds differ. It is a sum, not the lines alone: the prototype nests its lines and leaves out reads that are always made now, but it
  makes a search with the same constant id again, and its runtime is `abc`, not `bc`.
- All of Bola's states are 8,235 lines of code; 15,687 before, 10,503 with the prototype.

**With every controller in: sums, not measurements**, for the 1,812 a tick that the budget counts, at 0.98 µs:

| World | Outside the controllers | Before | **After** | Limit |
|---|---|---|---|---|
| six Bolas and 20 helpers | 1,199 (arm 4) | about 5.3 ms | **about 3.0 ms** | 4 |
| six different characters and 20 helpers | 2,296 (arm 4d) | about 6.4 | **about 4.1** | none of its own |

**The next thing to try, not done: a cheaper command read.** It was to be done only if a controller still cost more than 1.10 µs. A read by name costs 0.96 µs, `p2` 0.45. With no key pressed, the 55 reads or so a tick (the prototype's count, not taken again) would come to 53 of the three states' 95 µs:
the name is looked up each time, for the player that owns the state and again for the one that runs it.

## The world of 26 in a browser (2026-12-26)

**Written before any run.** The budget's other half: 8 ms a tick in a web export (plan 7.2), half of it for the controllers. Until now only the operator fixture was timed in a browser, on 2026-12-11, and 12 of its 24 cells were void.

**What is timed.** Arms 4, 4d and 7 of the world of 26, with the same characters, keys and ticks as on the desktop: 300 ticks through the round's start, 300 more discarded, 3,000 timed. The code is that of 7bb7b91. A web export without threads,
release, is made from the project the desktop export is made from. It runs in the app's own browser pane, and the results name its version. Each round is a fresh frame of the export, one after another from a driver page.
Seven rounds of each arm, the arms in turn. The scene also prints its time for each 1,000 ticks, to show whether the browser is still compiling.

**Limits.** Arm 7 against 8 ms. Arm 4, the tick outside the controllers, against 4 ms. Arm 4d has no limit of its own and is shown beside arm 4.

| Arm | Desktop, 2026-12-25 | Expected in the browser, µs a tick | Limit |
|---|---|---|---|
| 4, six and 20 stand-ins, effects | 1,199 | 1,700 | 4,000 |
| 4d, the same, six different characters | 2,296 | 3,200 | |
| 7, arm 4 with Bola's controllers running | 2,241 | 3,100 | 8,000 |
| a controller (7 less 4, over 1,060) | 0.98 | 1.3 | 2.21 |
| the sum with all 1,812 controllers in | 3,000 | 4,100 | 8,000 |

**Where that comes from:** in the timing of 2026-12-11 the browser took 1.0 to 1.7 times the desktop's release export for the plain form, 1.4 here. It is a ratio of noisy cells of another scene, so it could be wrong by a third either way. That still leaves
every line under its limit.

**What each round must also give.** The end state's hash must be the desktop export's for that arm. The browser's `sin` and `cos` come from another C library than the desktop's, so this is also the first comparison of a fight off that library. Expected: equal.
If one differs, that is a finding of its own, and the time of that arm is not used until it is explained.

**The rule.**

1. A round counts when all other programs together used at most one core of the processor during it, and the page was visible from its start to its end. One that does not is thrown away and run again, 14 times in all at most.
2. An arm's figure counts when its slowest round is at most 15 % above its fastest, the limit this page used for the browser before. The median is the figure.
3. The desktop's release export runs the three arms three times just before and three times just after. Its medians must be within 5 % of those of 2026-12-25, or the machine is not the one the limits were read on, and the run is void.

**If the rule voids the run**, for one arm or for all, it is run once more, whole, with the machine idle. If an arm is void again, its figure is not used, and its rounds decide only this: when all 14 of the two runs that count by 1 are on one side of the limit, that side is
the result, and the range is given in place of a figure. When they are on both sides, the arm is undecided and goes to the project's owner as that, with the range.

**Over a limit**, or a sum over 8 ms, goes to the project's owner. Nothing is made faster in this step.

**Not run yet, as of 2026-12-26.** No round that counts has been made: the machine was busy, and then the browser pane was not on screen. Two things were seen before the timing, and are told here for that reason:

- **A trial of the page**, one round of each arm on the busy machine: all three ran to their end, with the desktop export's hashes. It gave 2,541, 4,817 and 4,502 µs a tick for arms 4, 4d and 7, and the desktop then took 1,517, 2,879 and
  2,524. It counts for nothing: other programs used over five cores.
- **A page can say it is visible while it draws nothing**: with the pane off screen, `visibilityState` still said "visible" and no frame came for 3 seconds. The trial's page asked only that. The rule's first line is therefore checked more strictly from now on,
  before any round that counts: the pane is on screen by the app's own word before the first round and after the last, and the page draws frames right before and right after each round.

**Changed on 2026-12-29, before any round that counts:** the export does not run in the app's browser pane. A script starts a browser of its own, Chrome 159.0.8154.113 as installed, headless (`--headless=new`), with a fresh profile, and opens the
same driver page from 127.0.0.1. It is nearer to what a player has, and needs nobody's screen. The arms, the limits, what is expected and the rule stay. What follows from it:

- **Other programs** are now all but that browser and the script. The app counts among them; before, it was the browser and did not.
- **Visible** is what the page can tell: it says so all through the round, and draws more than 10 frames in the half second right before it and right after it. Checked with no arm run: 86 frames in half a second, WebGL on the machine's own graphics card.
- **Quiet first:** the script waits for a minute in which the others use at most one core and no Godot, Unreal or other game known to be heavy is open, runs the desktop's three rounds, the browser's seven and the desktop's three, and ends only the
  browser it started.

### The result (2026-12-29)

**Every line is under its limit: six Bolas and 20 helpers with every controller running take about 4.0 ms a tick in a browser, half of the 8 ms.** Run once, whole, on 2026-12-29 from 19:52 to 20:13, with the web export of 7bb7b91's code; the run stands by the rule.

| Arm | Expected, µs a tick | Median of seven rounds | Slowest above fastest | Limit |
|---|---|---|---|---|
| 4, six and 20 stand-ins, effects | 1,700 | **1,741.5** | 2.0 % | 4,000: **met, by 56 %** |
| 4d, the same, six different characters | 3,200 | **3,118.1** | 5.3 % | |
| 7, arm 4 with Bola's controllers running | 3,100 | **3,047.1** | 1.4 % | 8,000: **met, by 62 %** |
| a controller (7 less 4, over 1,060) | 1.3 | **1.23** | | 2.21: **met** |
| the sum with all 1,812 controllers in, worked out from the lines above | 4,100 | **about 3,970** | | 8,000: **met, by 50 %** |

With six different characters in place of six Bolas the same sum is about 5.4 ms; it has no limit of its own.

- **The end states are the desktop's**, in all 21 rounds: b20c6fa4 for arms 4 and 4d, 0d20e51f for arm 7. So the fight came out the same on the browser's own `sin` and `cos`.
- **Thrown away: one round of 22**, arm 4's third, at 20:03: the other programs used 1.39 cores, with another project's Godot open among them. It was run again. In the 21 that count they used 0.82 at most, and the page was visible and drawing.
- **The desktop, just before and just after:** 1,167.7 and 1,164.4 µs for arm 4, 2,206.4 and 2,192.5 for 4d, 2,152.0 and 2,134.8 for 7. That is 2.6 to 4.7 % faster than on 2026-12-25, near the end of the 5 % allowed; before and after differ by 0.8 % at most.
- **The browser takes 1.4 to 1.5 times the desktop's time** (1.49, 1.42 and 1.42), where 1.4 was expected.
- **It does not slow down or warm up:** the three thousands of ticks of a round differ by about 6 % in arm 7 and 4 % in the others, the same way in every round.

**What it does not say:** it is one browser on one machine, with no drawing of the fight in the time, as on the desktop; and no phone.

## The projectile step: a fight without one is no slower (2026-12-30)

The world has a list of projectiles since this step, and each tick asks it. What that costs a fight that has none: the world of 26 in the release export, desktop, three versions in turn, twenty rounds of each arm.

- `old`: d96b41d, before the step. Arm 7 leaves out the 105 controllers of Bola it could not compile.
- `same`: the runtime and backend with projectiles, and the same 105 left out, so it is the same fight. **It ends in `old`'s end state**, b20c6fa4 for arm 4 and 0d20e51f for arm 7.
- `new`: with what is ported now, 89 left out. Sixteen more of Bola's controllers run, so arm 7 is another fight (ce568da5) and its time says only what it costs.

Other programs were busy in bursts, so no quiet minute came. A round counts if the others used at most one core during it: 60 of the 120 did. Medians, µs a tick:

| Arm | `old` | `same` | `new` |
|---|---|---|---|
| 4 | 1,172 (10 rounds) | 1,178 (7) | 1,174 (14) |
| 7 | 2,158 (10) | 2,163 (12) | 2,158 (7) |

The least of any round, quiet or not, differs less: 1,166, 1,170 and 1,169 for arm 4; 2,145, 2,148 and 2,150 for arm 7. So at most 0.5 %, and less than two rounds of one version differ. The browser was not timed again.

`new` was timed a few changes before the step's last commit. One round of each arm at b7ec4b0's runtime ends in the same states, b20c6fa4 and ce568da5, at 1,163 and 2,159 µs.
