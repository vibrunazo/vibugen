# Working on vibugen

vibugen compiles M.U.G.E.N characters into native Godot 4 scenes, resources and GDScript. A compiled character must
behave in a fighting game exactly as it does in IKEMEN GO v1.0.0. There is no compiler yet; this file is for the
agent that builds it.

## Read first

1. [docs/vibugen-initial-plan.md](docs/vibugen-initial-plan.md): the plan. Sections 1, 3.1, 4.1, 6.2, 6.3, 7.1, 11
   and 13 are the ones Milestone 0 stands on.
2. [spikes/s0/README.md](spikes/s0/README.md): the experiment the frontend starts from, with what it got wrong.
3. [docs/vibugen-initial-plan-reviews.md](docs/vibugen-initial-plan-reviews.md) only when you need to know why the
   plan says something. It is history, not instructions.

## How the work is organised

- **You implement; an orchestrator session reviews.** The orchestrator wrote the plan's current text from two review
  rounds and keeps it. The project owner passes messages between the two sessions.
- **The plan is changed only through the orchestrator.** When what you find contradicts the plan, stop and report
  it with the evidence. Don't work around it and don't edit the plan yourself.
- **The decisions in the first table of the plan's section 13 are the owner's.** Don't reopen them. Say so when one
  has a consequence the plan does not draw.
- **Report at each checkpoint** (the end of each numbered step below, and before claiming a gate): what you ran,
  what came out, what you only read and did not run, and what differs from the plan. Lead with what failed.

## Rules

- **The target is IKEMEN GO v1.0.0, for its MUGEN-compatible part.** Where IKEMEN GO and Elecbyte's documentation
  differ, IKEMEN GO wins, and the difference goes into `docs/ikemen-vs-mugen.md`.
- **Read is not run.** Much of what the plan says IKEMEN GO does was read in its source and never run. Before you
  run a fixture, write down the answer you expect and where it comes from. Report "read" and "run" apart.
- **A check that passes is not proof.** The spike reported every expression as recovered because each reduced to one
  value, while two opcodes were being dropped. Prefer a check that could fail for the reason you care about: a byte
  round trip, a comparison against IKEMEN GO's own output, a fixture built to break the thing.
- **Licences.** vibugen's own code is MIT No Attribution. Code copied or ported from IKEMEN GO keeps IKEMEN GO's
  MIT notice beside it. Never commit Elecbyte's files (`common1.cns`, the FightFX files, `kfm`) or anyone else's
  character, and nothing generated from them either: no dumps, traces or test goldens made from `kfm` or the
  community characters. Committed tests use Bola (`chars/bola-v1.1`), the spike's test character and synthetic
  fixtures. vibugen's common states are new files written to behave as IKEMEN GO does: read IKEMEN GO's
  `common1.cns.zss` to understand a state if you need to, and don't convert it line by line.
- **The repository is public.** No absolute local paths, no names, no e-mail addresses, in files or in commit
  messages. Commit with the identity this repository is already configured with.
- **Git.** Work on a branch per step. Commit small and often. Push and merge only when the owner asks.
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

The cut needs Go, with cgo off and the `arenas` experiment on; `spikes/s0/build.sh` shows the environment.

## Where to start: Milestone 0

The gate is in section 11 of the plan. Work in this order, and stop for review after each step.

1. **The frontend's decoder.** Done and merged; the plan's 4.1 has the result. It was: start `compiler/` as a Go module from `spikes/s0`. Close the five losses the plan's
   4.1 lists (null controllers, the undefined guard, the redirect reset, parameter order, the persistent index),
   then make the decoder re-encode every tree and compare bytes over the eight benchmark characters. Zero
   differences, with null controllers counted, is the first gate item and the cheapest. This step is the lossless
   decode only: keep IKEMEN GO's own opcode names for now. Naming vibugen's node kinds waits for `ir-spec.md` in
   step 3, so the IR is designed once.
2. **The oracle.** Build the pinned folder of 6.3. Write a replay file from an input script and play it on stock
   IKEMEN GO from an entry script of your own, with a Lua tracer. This is the largest unknown in the plan: prove
   first that a written file is accepted and find which tick its first record lands on. Write the observation
   patch only for what Lua cannot read.
3. **The specifications**, from IKEMEN GO's source: `docs/ir-spec.md`, `docs/tick-spec.md`, `docs/scope-table.md`
   and the generated controller schema table.
4. **The fixtures** of section 11, each with its expected answer written before it is run.
5. **Spike S1**, two working days: translate one subsystem of the cut behaviour code to GDScript by machine and
   compare it with a hand port.
6. **Spike S2**, two working days: cut IKEMEN GO down to a headless program that runs the match loop, and check it
   against stock.

Five readings in the plan are disputed between reviewers or still open. The second table of the plan's section 13
lists them. Settle each with its fixture or probe before building on it:

- whether a redirect before `abs`, `ifelse` and similar functions reads the caller (plan 6.2);
- which `AnimElem` comparisons come out differently once the undefined guard is kept (section 13);
- whether stock IKEMEN GO accepts a replay file that was written and not recorded (6.3);
- whether `system.zss` changes anything a MUGEN character can see (6.3);
- where in the tick the Lua hook falls (6.3).
