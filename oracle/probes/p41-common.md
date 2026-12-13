# Probe 41: vibugen's own common states against IKEMEN GO's, with Bola

Milestone 1b step 4. vibugen ships its own common states (`common/vibugen-common.cns`), written for vibugen from the
behaviour of IKEMEN GO v1.0.0's common states as its ZSS rewrite describes them (`data/common1.cns.zss`, read to
understand each state; Elecbyte's `common1.cns` is never opened). This probe runs the same match twice in IKEMEN GO:
once with IKEMEN GO's own common states (the stock arm), once with vibugen's file beside Bola under the name its
`stcommon` gives, `common1.cns`, which IKEMEN GO loads first (the ours arm, `oracle/run.sh`'s `VG_STCOMMON`).
Plan 6.3: this comparison is what carries goal 2 for the movement backbone of every character.

Bola writes its own states 20, 40, 50, 100, 105, 190 and 191, so this probe enters the common states 0, 10, 11, 12,
52, 106 and 5900 only; 20, 40, 45, 50, 51, 100, 105, 190 and 191 are the synthetic fixture's to enter (step 4's
third commit). A state a run never enters proves nothing about it.

## The runs

`p41.input`: from frame 420, P1 walks forward (420-439), crouches (470-485), jumps (520), runs (forward twice, 600
and 604-630) and hops back (back twice, 680 and 684-686); P2 presses nothing.

    VG_ENGINE=spikes/s2/headless/headless.exe bash oracle/run.sh ../engines/ikemen-go <run> oracle/probes/p41.input <out>
    VG_STCOMMON=common/vibugen-common.cns VG_ENGINE=spikes/s2/headless/headless.exe bash oracle/run.sh ...

and the same two with stock IKEMEN GO (no `VG_ENGINE`), whose `T`, `E`, `P` and `V` lines must equal the headless
build's in each arm.

## Expected, written before the run

- **The same lines on every tick.** The two arms' `T`, `E`, `P` and `V` lines are equal on every tick of the run,
  and so are the headless observer's `W` lines (positions and every variable). Any difference becomes a named
  exception in `docs/vibugen-vs-ikemen.md` only through the orchestrator, with its reason and its ticks.
- **The common states entered**, as read in Bola's states and IKEMEN GO's: both players start in 5900, which changes
  to Bola's own 190 and 191 (its intro) and then to the common 0; P1 then enters the common 0 after its walk, 10 and
  11 on its crouch, 12 when down is let go and then 0, the common 52 on its jump's landing and then 0, the common 0
  after its run, and the common 106 on its hop's landing and then 0. P2 stays in the common 0 after its intro. The run
  writes the list it entered, with the ticks, from the trace's `E` lines (state and state owner).
- **How each arm's file is known.** `run.sh` puts the SHA-256 of `VG_STCOMMON`'s file into the pin, so the ours arm's
  trace header carries a pin of its own; the run's folder holds `chars/bola-v1.1/common1.cns` in the ours arm and none
  in the stock arm. And a planted change in our file (state 52's control on its fifth tick instead of its fourth) must
  change the ours arm's `E` line on the tick after a landing: if it does not, our file did not run.

## What is stored

The ours arm's headless slice, `traces/p41-tev.trace`: every tick's `T`, `E` and `V` lines, which the replay of the
keys reads from the round's first tick, and every line from tick 400 to the end. That is the trace the runtime is
compared against (step 4's fifth commit). The stock arm is not stored: its lines equal the ours arm's, which the run
checks; any named exception would be listed here with its ticks.

## Also run, not stored

The same inputs on kfm, stock against ours, locally: counts only.

## Then (step 4's second commit)

The controller-deletion sweep of our file against this probe: each controller of a state the run enters removed in
turn, the ours arm run again, and caught or not; the survivors are marked unchecked in the port map.
