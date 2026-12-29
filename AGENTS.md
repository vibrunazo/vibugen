# Working on vibugen

vibugen compiles M.U.G.E.N characters into native Godot 4 scenes, resources and GDScript. A compiled character must
behave in a fighting game exactly as it does in IKEMEN GO v1.0.0. Milestone 0 is done, and Milestone 1a has its
first result: a test character's generated GDScript matches IKEMEN GO tick for tick. This file is for the agent that
builds the rest.

## Read first

1. [docs/vibugen-initial-plan.md](docs/vibugen-initial-plan.md): the plan. Sections 3.1, 4.1, 6.2, 6.3, 7.1 to 7.4,
   11 and 13 are the ones Milestone 1 stands on.
2. The specifications Milestone 0 wrote: [docs/ir-spec.md](docs/ir-spec.md), [docs/tick-spec.md](docs/tick-spec.md),
   [docs/scope-table.md](docs/scope-table.md), [docs/controller-schema.md](docs/controller-schema.md) and
   [docs/version-rules.md](docs/version-rules.md). The last three are generated: change the generator, not the page.
3. [docs/spike-s1.md](docs/spike-s1.md) and [spikes/s1](spikes/s1/README.md): how GDScript is checked against
   IKEMEN GO's own functions, and the rules at the boundary between Go and Godot.
4. [oracle/README.md](oracle/README.md) and [spikes/s2/README.md](spikes/s2/README.md): how a trace is made.
5. [docs/vibugen-initial-plan-reviews.md](docs/vibugen-initial-plan-reviews.md) only when you need to know why the
   plan says something. It is history, not instructions.

## How the work is organised

- **You implement; an orchestrator session reviews.** The orchestrator keeps the plan. The project owner passes
  messages between the two sessions.
- **The plan is changed only through the orchestrator.** When what you find contradicts the plan, stop and report
  it with the evidence. Don't work around it and don't edit the plan yourself.
- **The decisions in the first table of the plan's section 13 are the owner's.** Don't reopen them. Say so when one
  has a consequence the plan does not draw.
- **Report at each checkpoint**: what you ran, what came out, what you only read and did not run, and what differs
  from the plan. Lead with what failed.
- **One stop per feature** (the owner, 2026-12-18): a checkpoint is the end of a feature (a clean hit, the falls,
  the KO and the next round, guard, custom states), not of each part of one. Between stops, commit when the whole
  full run passes and carry on; stop early only for a decision, a contradiction with the plan, or something silent
  you found. The orchestrator reviews by reading and by planted errors of its own, and reruns the whole full run
  only when a commit's report does not quote the run's last line or something it reads disagrees with the report.

## Rules

- **The target is IKEMEN GO v1.0.0, for its MUGEN-compatible part.** Where IKEMEN GO and Elecbyte's documentation
  differ, IKEMEN GO wins, and the difference goes into `docs/ikemen-vs-mugen.md`. Where vibugen differs from
  IKEMEN GO on purpose, it goes into `docs/vibugen-vs-ikemen.md`.
- **Tick for tick is for the character, not for the match around it** (plan D12, the owner, 2026-12-16). A character's
  own logic, and every value its triggers read, must equal IKEMEN GO tick for tick. The match shell (round intro,
  timer, fade-out, next round, match end, win count, the KO's slow motion, win-pose timing, the camera) is built to
  work, gives those triggers their values in IKEMEN GO's order, and is checked by the order of its events. Don't
  spend a probe on a shell timing; say so when a shell value turns out to feed a character's logic.
- **Read is not run.** Before you run a fixture, write down the answer you expect and where it comes from. Report
  "read" and "run" apart, and mark them apart in the specifications.
- **A check that passes is not proof.** Prefer a check that could fail for the reason you care about: a byte round
  trip, a comparison against IKEMEN GO's own output, a fixture built to break the thing, an error planted to see
  the check catch it. A byte round trip cannot see a wrong name with the right bits; a trace cannot see code the
  fixture never runs.
- **A check that skips is not a pass.** A test that needs Godot, the oracle or a folder beside the repository skips
  when it is missing, and `go test` still prints `ok`. Each report's final run turns skips into failures and says
  so.
- **Say what no test catches.** At the end of each feature, before its stop, run the statement-deletion sweep
  (`runtimes/godot/harness/sweep.py`) over that feature's new runtime code, once, and mark every row of `docs/port-map.md` whose lines survive it "unchecked",
  until a fixture reads what they do. Report counts as distinct values that change, not as lines compared.
- **A value written needs its readers.** When a ported function writes a value, list in its `docs/port-map.md` row
  every IKEMEN GO function that reads it: each reader is ported, stops the run by name, or is listed as not ported.
  A sweep or a plant shows the write is right; neither shows that anything reads it. Revisit a comment that says
  "not before X is ported" when X is ported.
- **Stock IKEMEN GO is the reference; the headless build is the instrument.** After any change to the headless
  build, check it against stock on the trace lines both write.
- **The runtime is ported by hand, function by function** (plan 7.4, D10). Every ported function is checked against
  IKEMEN GO's own function with the differential harness, uses the shared support file for 32-bit rounding,
  wrapping and conversions, and gets its row in `docs/port-map.md`: the IKEMEN GO function it came from and its
  lines at v1.0.0.
- **Port only what a character can reach** (the owner's change to D10, 2026-12-10). Where a Godot built-in
  differs from IKEMEN GO's, write a replacement only when a real character can reach the difference: a benchmark
  character does, or an ordinary one plausibly would. Otherwise use the built-in and record the difference in
  `docs/vibugen-vs-ikemen.md`: what differs, for which inputs, how it was measured, why no character reaches it.
  Propose each case to the orchestrator with the evidence; a doubtful one is the owner's.
- **Every Godot launch goes through the owner's kit**, vendored at `runtimes/godot/addons/godot_kit` by
  `git subtree add --squash` (never without `--squash`: the kit's own history must not enter this repository).
  Its runner kills the whole process tree, ends a run at the first script error, and takes Godot down when its
  caller dies. No launch of Godot by any other route, and no timing run while `kit.py leftovers` finds a
  process. Never change the kit here: ask the orchestrator, who passes it to the kit's own session.
- **A check that proves a check.** A sweep or a swap check counts only what fails a check of behaviour; a
  comparison of generated text does not count. Every operator, bound or table entry a form dispatches on joins
  the swap check when it is ported.
- **Generated GDScript is for people to read** (plan 6.2, 7.2): plain operators and full names wherever the result
  provably equals IKEMEN GO's, a helper only where it cannot, the author's own lines in comments above each
  controller. A generated file names the runtime code it calls through `preload` constants; global class names are kept to
  the types in signatures and the Inspector. Scripts and the trace tests run in a project the
  editor has not scanned, and a run that makes `.godot` there fails. Only the asset tests import, through the kit, into
  a temporary project of their own: textures need it. An import must rewrite nothing the backend wrote.
- **Licences.** vibugen's own code is MIT No Attribution. Code copied or ported from someone else's keeps that
  project's notice beside it: IKEMEN GO's MIT notice, Go's BSD notice, beep's MIT notice. The Godot runtime is
  ported from IKEMEN GO's source, so `LICENCE-IKEMEN-GO.txt` ships inside it. Never commit Elecbyte's files
  (`common1.cns`, the FightFX files, `kfm`) or anyone else's character, and nothing generated from them either: no
  dumps, traces or test goldens made from `kfm`, the community characters or the release's stage. Committed tests
  use Bola (`chars/bola-v1.1`) and the synthetic fixtures. vibugen's common states are new files written to behave
  as IKEMEN GO does: read IKEMEN GO's `common1.cns.zss` to understand a state if you need to, and don't convert it
  line by line.
- **The repository is public.** No absolute local paths, no names, no e-mail addresses, in files or in commit
  messages. Commit with the identity this repository is already configured with.
- **Git.** Work on `master`, with no step branches: this is a solo project with one coding session at a time. Commit
  small and often, and only when the tests pass. Never push: the orchestrator pushes `master` up to the commit it
  has reviewed, after each stop, which the owner has approved as a standing rule. Never rewrite a commit; fix
  forward.
- **Cost.** Run cheap numeric checks first and read large files only where a check points. Search IKEMEN GO's two
  15,000-line files; don't read them whole. No sub-agents unless the owner asks.
- **Replace, don't layer.** No compatibility shims or forwarding scripts for code that has no users yet.

## What is on disk beside this repository

These folders sit next to the repository and are not part of it. Read them; never change them.

| Folder | What |
|---|---|
| `../engines/ikemen-go-src` | IKEMEN GO's source at tag `v1.0.0`. The reference for all behaviour |
| `../engines/ikemen-go` | The IKEMEN GO v1.0.0 Windows release: the oracle that gets run |
| `../engines/mugen-1.1b1/mugen-1.1b1` | Elecbyte's MUGEN 1.1: its documentation in `docs`, and the benchmark characters in `chars`. Local use only |
| `../community-chars` | Community benchmark characters. Local use only |

The cut needs Go, with cgo off and the `arenas` experiment on; `spikes/s0/build.sh` shows the environment. The
Godot work needs Godot 4.8, named to the scripts and tests as `GODOT_BIN=`, and Python 3.11 or newer for the kit.

## Where to start: Milestone 1a

Milestone 0's result is in section 11 of the plan, and so is Milestone 1's gate. Step 1a is expressions, the state
runner and the command matcher on a synthetic character. Work in this order, and stop for review after each step.
Before a step that is more than a day's work, send the orchestrator a short proposal first.

1. **The scope decision as data.** Done: 17 keys by name and 7 by family (plan D11, 6.2 item 3).
2. **Finish the frontend.** Done: flag names, trigger flags, the constants in the IR, one `vibugen` program, the
   scope check for `[Defaults]` and `[Remap]` (plan 4.1).
3. **The runtime's first thread, checked against the oracle.** Done: the `ops` fixture's generated states equal
   IKEMEN GO on ticks 140 to 169. The plan's section 11 says exactly what that covers and what it does not.
4. **The other arm of the benchmark.** Done. Port IKEMEN GO's bytecode interpreter to GDScript, run the same
   states three ways (plain, fallback, interpreter), and compare each with the others and with IKEMEN GO's own
   interpreter (the lifter's second check, plan 4.1). The speed budget is in plan 7.2 and was set before any
   timing. The non-finite probe (plan 6.2) is owed before the timings are reported.
5. **The command matcher.** Done: ported from IKEMEN GO's, against the command probes' inputs.
6. **The asset pipeline and the shader.** Done: index atlases, the palette bank, the emitted `.import` files,
   `palette_palfx.gdshader`, and the golden-image test against an IKEMEN GO screenshot.
7. **The project's own character.** Done: it is Bola v1.1 (the owner's decision); nothing was made. Bola's
   refusals are held by a ratchet (`compiler/backend-godot/testdata/bola-refusals.md`).

**Milestones 1a, 1b and 1c are done** (1b's gate and what it leaves out, and what 1c leaves unchecked, are in plan
section 11). **1d is under way**: the binds, the pauses, `HitAdd`, the effects Bola's supers need,
`HitOverride`, `ReversalDef`, `kfm` against `kfm`, the speed step, the platformer spike and the exit gate's checks are done;
the gate's result, in plan section 11, says which of its lines is still open. **Milestone 2 begins with Bola's missing moves**:
projectiles, then helpers.
Send the orchestrator a proposal before starting each.

What is still only read, not run, is listed at the end of `docs/tick-spec.md` and in the plan's section 13. Settle
each with a fixture before building on it. `vibugen`'s own common states are needed before any comparison
that enters a common state (plan 7.2).
