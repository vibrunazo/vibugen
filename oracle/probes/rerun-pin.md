# Probes 1 to 10, rerun under the final pin on the headless build

The orchestrator asked for every probe to be rerun under the final pin, with the palettes given, so that "none reads
the palette" is a run and not a reading, and so that every stored trace carries one pin hash. All runs below use
spike S2's headless build (`VG_ENGINE`) and vibugen's stage.

## Expected, written before the reruns

Three probes first ran on the release's stage, so their predictions depended on its extra draw. Their base runs
were rerun first, and new predictions were made from them:

- **Probe 3:** the base timeline under the pin is the one the page gives: kamehameha on 340, SuperPause on P2 over
  341 to 372, hit on 380, KO on 382, and frames 385, 389, 413 and 417 for ticks 383, 384, 390 and 391. So the
  page's expectations stand as written: first differences on ticks 360, 383 and 390, and none for record 412.
- **Probe 2:** seed 12345 run twice, identical (already run). The second seed is 54328, not 54321. Under seed
  54321 P2's intro would be 191 here (draws 5 and 10: 449 and 452), while seed 12345 gives it 192. 54328 is the
  first seed above 54321 whose intro draws match seed 12345's. `p2-predicted-pin.txt` gives, per tick, both
  players' `var(3)` and the generator state (`G`) for seed 54328, from the draws of the seed-12345 run. The run must
  match every column on every tick.
- **Probe 5:** in the seed-12345 run, `G` after tick 100 is 600234344. So `getRandom()` there should return the next
  state, 1407929649. From tick 100 on, every `G` should be one generator step ahead of the plain run's, and ticks
  before 100 unchanged.

The rest, as their pages expect:

- **Probe 1:** P1's `holdfwd` on ticks 10 to 19, its `a` on 40, P2's `holdfwd` on 15 to 24.
- **Probe 4:** both players on every tick, a helper and a projectile.
- **Probe 6:** the stock nine, `system.zss` alone (now the pin) and an empty list give identical stock-visible
  lines. New, with the observer: with `system.zss` (the pin and the stock nine), P1's landing in state 52 while
  moving, around ticks 529 to 532, gives `X` lines for explods of animation 120 and id -1, IKEMEN GO's dust. With
  the empty list there are none. The stock nine and the pin are identical in full.
- **Probe 7:** `camx` -100 and P1's `posx` -145 at the edge; its `W` line gives world x -245.
- **Probe 8:** first differences on ticks 353, 351 and 362.
- **Probe 9:** blocked string and combo identical under the stock nine and the pin.
- **Probe 10:** `var(3)` and `fvar(8)` 0 on tick 0; `fvar(8)` 333 and 983 on tick 1, 266 and 238 on tick 2.

## Result (run 2026-12-10, headless build, final pin)

**Every probe held, with one wording slip in probe 5's.**

- **1:** P1's `holdfwd` on 10 to 19 and `a` on 40, P2's `holdfwd` on 15 to 24.
- **2:** seed 12345 twice, identical in full. Seed 54328 (read as `seed=54328`) matched `p2-predicted-pin.txt` on all
  179 ticks: both `var(3)` columns and the generator state.
- **3:** the base repeated identically; first differences on tick 360 (P2), 383 (P2) and 390 (P1), and none for
  record 412.
- **4:** 614 ticks, P1 and P2 on every one; helper lines (P2's intro helper and the Flash's) and 47 projectile
  lines.
- **5:** `getRandom()` returned 1407929649, as predicted. `G` is one generator step ahead of the plain run's from
  tick 101, not tick 100 as I wrote: the tracer writes tick 100's `G` before its own draw. Ticks before that are
  unchanged.
- **6:** the stock nine, `system.zss` and the empty list give identical stock-visible lines. The stock nine and the
  pin are identical in full. With `system.zss`, the observer shows IKEMEN GO's dust (animation 120, id -1, owner P1)
  on ticks 530 to 559, after P1's landing; with the empty list, none. So `system.zss`'s dust does happen, as read in
  probe 6, and only the explod list shows it.
- **7:** `camx` -100 and `posx` -145 at the edge, and the observer's world x for P1 is -245.
- **8:** the base repeated identically; first differences on ticks 353, 351 and 362.
- **9:** blocked string and combo, identical in full under the stock nine and the pin.
- **10:** `fvar(8)` 0, 0 on tick 0; 333, 983 on tick 1; 266, 238 on tick 2; `var(3)` 0 on tick 0.

**Stored traces.** Stock was rerun under the final pin for the four stored scenarios (probes 1, 4, 7 and 8's
base). Each headless trace's stock-visible lines equal its stock run's, so the headless traces, with their observer
lines, replace the stored ones. All four carry the pin hash `fc47d8cdc277393b`.
