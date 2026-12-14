# Godot launches that failed for no reason the code gives

Each Godot run that failed although nothing in the change explains it: what failed, what was kept, what ran on the
machine before it, and what is known of the cause. A failure stays "unexplained" until a run shows its cause; none is
attributed to another's cause by likeness.

## 1. A lost launch on the held-values commit (Milestone 1b step 4, 2026-12-13): unexplained

One Godot launch was lost in the orchestrator's review run of the held-values work; the details are in that review,
not here. Unexplained.

## 2. A lost four-way baseline (Milestone 1b step 4, 2026-12-13): unexplained

A swap run's baseline of the four-way check (`swaps.py`, the unaltered tree) failed, and its folder was deleted
before anyone looked, against the rule to keep it, so no output survives. Unexplained. Since then `swaps.py`
keeps each failing baseline's output (`baseline-<slot>-<check>.log`).

## 3. TestGoldenImage's capture timed out (Milestone 1b step 5, 2026-12-14): explained, one point open

The full run before step 5's first commit failed in `TestGoldenImage`: the kit's capture of probes 32 and 33's 24
shots was killed at its 28 s limit (`[capture] ERROR: timed out after 28s and was killed`), Forward+ after probe 32's
11 shots. Run alone again, with the test's folder copied as it ran: both renderers timed out, Compatibility after all
24 shots, Forward+ at the same point. The same test at the commit before step 5, in a clean worktree: the same.
Before it: about two hours of swap and sweep runs, three Godot jobs at a time, all finished and reaped.

The cause, run by the orchestrator: the shots' file times show Godot rendering at about 9 frames a second under
Compatibility and 3.4 under Forward+, not a stall. The display had gone to sleep 5 minutes before the full run.
Three runs one after another at that commit: as it is, fails; with `--disable-vsync` added to the kit's two capture
launches that pass `--fixed-fps`, passes (Compatibility 20 s, Forward+ 22 s, the images equal to the goldens); as it
is again, fails. So with the display asleep Godot waits on vertical sync, renders a few frames a second, and the
capture runs out of its time. The fix is the kit's (asked of its session); the golden test is not skipped, weakened
or given more time.

Open: the display was also asleep for most of 2026-12-13's daytime, when this test passed in full runs, and why it
passed then is not known.
