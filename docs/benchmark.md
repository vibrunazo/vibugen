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
- **How.** A bench script runs K ticks after the seed and reads the wall clock around them; each arm runs R times,
  each in a fresh Godot process started through the owner's kit (`kit.py scratch --fps 0`), and the page reports the
  minimum and the median. No timing run starts while `kit.py leftovers` finds any headless Godot on the machine, and
  the count is given with the timings. The tests that drive it run only when asked (`VG_BENCH=1`), never in an
  ordinary test run.
- **Per controller** is the tick's time divided by 568. The tick's own overhead (run order, state runner, position
  update, state -1) is charged to the controllers, so it is an upper bound on a controller's cost in this setting.
- **The machine.** AMD Ryzen 9 9900X (12 cores, 24 threads), 62 GB, Windows 11 Pro; Godot 4.7.2 official. Wall-clock
  timings on a desktop that other programs share.

## Caveats

1. **Every trigger is true and trivial.** A real character's controllers mostly do not run on a given tick, and when
   they do, their trigger lines are longer than `1`. This measures the cost of a controller that always runs and does
   one VarSet; it says nothing of the cost of a false trigger.
2. **One kind of controller.** The fixture's controllers are VarSets of expressions. A real character spends its
   ticks in ChangeState, HitDef, PlaySnd and the rest, none of which is ported yet.
3. **Two players, no helpers, one instance.** The budget is for six players and twenty helpers; helpers, several
   instances and a redirect-heavy character are not exercised.
4. **It does not decide D2.** The plan leaves that to step 1b's run with helpers and a real character.
5. **The expressions are the fixture's**, built to cover every operator, not to look like a character's.
6. **32-bit rounding is included**, as the forms do it: the plain form rounds after every float operation inline or
   through `round_f32`, the fallback form and the interpreter through `core/value.gd`. What rounding alone costs per
   operation is `harness/inline.gd`'s measurement (spike S1), not separated in these timings.
7. **Web** needs a web export of the bench project; how it is started under the kit's rule is open.
8. **The binary.** The kit runs Godot's editor build (`Godot_v4.7.2-stable_win64.exe`), not the release export
   template a shipped game runs (`windows_release_x86_64.exe`, installed beside the web templates). GDScript's speed
   can differ between the two: the editor build keeps the debug checks the release template leaves out. The desktop
   timings below name the binary they ran on, and whether one meets the budget waits until the shipped kind has run.
   A desktop export is a Godot launch like the web one, and waits for the same ruling.

## Timings

Not run yet.
