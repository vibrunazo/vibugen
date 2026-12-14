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

## Results

Run on 2026-12-13, after the expectations above were committed.

**The same lines on every tick.** In the headless build the two arms write the same 7,202 lines, the observer's
included (`W`, `X`, `J`, `L`, `F`, `G`, `Z`): every expectation held, and no exception is named. Stock IKEMEN GO
equals the headless build on the 2,370 `T`, `E`, `P` and `V` lines in each arm. Pins: stock arm `9fd038ac29419e8d`,
ours arm `c26ce2a1e113eb9b` (headless).

**How each arm's file is known.** The pins differ by our file's hash; the ours arm's run folder holds
`chars/bola-v1.1/common1.cns`, and the stock arm's none. The planted change (state 52's control on its fifth tick)
changes the ours arm on one line, P1's `E` line on tick 582, the tick after its landing's fourth, control 0 for 1:
our file ran.

**The common states entered**, from the `E` lines (P1, then P2, each with the tick it entered): P1 Bola's 191 (tick
0: 5900 and Bola's 190 pass within the round's first tick, tick-spec section 5), the common 0 from 200, Bola's 20
from 420, the common 0 from 440, 10 from 470, 11 from 472, 12 from 486, 0 from 488, Bola's 40 from 520 and 50 from
523, the common 52 from 579, 0 from 594, Bola's 20 from 600, the common 0 from 601, Bola's 100 from 604; the run
reached P2 and Bola threw it (Bola's own 800 from 612, 810 from 616, 801 from 668), the common 0 from 680, Bola's
105 from 684, the common 106 from 716, 0 from 723. P2: Bola's 192 and 6102 in its intro, the common 0 from 91, Bola's
820 (thrown) from 616, the common 0 from 667. So the common 0, 10, 11, 12, 52, 106 and 5900 ran; nothing here enters
20, 40, 45, 50, 51, 100, 105, 190 or 191 of ours.

**The controller-deletion sweep** of our file against this probe (each controller of a state the run enters removed
in turn, the ours arm run again): 25 controllers, 13 caught, 12 survive (first written "14 caught, 11 survive", a
miscount of the same run; `stcommon-check.py p41 sweep` gives 13 and 12). The survivors, each with why it does nothing
here: state 0's y velocity at time 0 (already 0) and its change into the KO state (no KO); 10's slowing (the crouch
starts from standing still) and its stop under threshold 0 (never); 11's return from the crouching turn (no crouching
turn) and its stop (never); 52's and 106's PosSet of y 0 (y is already 0) and their x stops (the jump is straight up;
the hop's x velocity is under the threshold by then); 5900's palette remap (no compared line shows a remap) and its
change to standing (in round 1 the change to the intro comes first). They are marked unchecked in the port map; the
synthetic fixture's run is written to reach the ones it can.

**kfm** (locally, nothing stored): with the same inputs the two arms write the same lines on every tick, 7,039 lines;
kfm writes fewer of these states itself, and its run also enters the common 20, 40, 50, 100 and 105.

The slice stored is `traces/p41-tev.trace`, the ours arm's, as written above.

The plant and the sweep are `oracle/probes/stcommon-check.py p41` (`reference`, then `plants` or `sweep`).
