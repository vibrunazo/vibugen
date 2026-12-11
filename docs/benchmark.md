# The benchmark (plan 7.2)

Does the generated GDScript run fast enough, and is a port of IKEMEN GO's bytecode interpreter faster or slower? The
plan answers it with a benchmark against a budget stated before measuring. This page states the budget, how it was
derived and what step 4 of Milestone 1a measures against it, with its caveats, all written before the first timing.
The timings follow, under their own heading.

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
   timings below name the binary they ran on, and whether one meets the budget waits until the shipped kind has run.
   A desktop export is a Godot launch like the web one, and waits for the same ruling.

## Timings

Not run yet.
