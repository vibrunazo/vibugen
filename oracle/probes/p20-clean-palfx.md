# Probe 20: the PalFX clean-room fixture

Milestone 0 step 4, the PalFX fixture: `tests/synthetic-fixtures/vgpal`, with the shared art of `compiler/fixtures`
and IKEMEN GO's own common states. Stock Lua cannot read a character's own palette effect, so it runs on the headless
build (`spikes/s2`), whose observer writes it as an `L` line each tick (`docs/tick-spec.md` section 9).

**What this covers is the values**, tick by tick: what the effect is set to and the effective add, multiply, colour
and inversion its step computes. Not the colours on the screen: those stay with Milestone 1a's golden-image test,
whose reference is an IKEMEN GO screenshot.

## Set-up

`vgpal` against `vgpal` on vibugen's stage under the pin, no input, on the headless build. On the first tick P1 has
control in round state 2 (A), its state -2 takes it into state 230, whose PalFX at time 0 sets `time = 20`,
`add = 30, 0, -20`, `mul = 256, 200, 256`, `sinadd = 40, 20, 0, 8` (a sine of period 8), `color = 128` and
`invertall = 1`. It goes back to state 0 at time 40. P2 sets no effect.

```bash
VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vgpal bash oracle/run.sh <release> \
  <run folder> oracle/probes/p20.input <out> -p1 vgpal/vgpal.def -p2 vgpal/vgpal.def
```

## Expected, written before the run

Read in IKEMEN GO's source: bytecode.go `palFX.Run` and `runSub` (the effect is cleared, then set: `color` is stored
over 256, `sinadd`'s fourth value is the period, in `cycle[0]`); image.go `PalFX.step`, which a character runs as it
finishes its turn (char.go `actionFinish`): `refresh` sets the effective values from the definition (enabled while
`time` is not 0; `eadd` = `add` plus `sinadd` times sin(2π `sintime` / period), each truncated to an integer;
`emul` = `mul`; `ecolor` = `color`; `einvertall` = `invertall`), then `tickTimers` moves `sintime` on, modulo the
period, and counts `time` down. The `L` line is written after the tick, so it shows `time` and `sintime` after the
count and the effective values of that tick's `refresh`.

1. **A is tick 140**, as in probes 16 to 19.
2. **P1's `L` line on tick A + k, k = 0 to 19:** enabled; `time` 19 - k; `cycle` [8 0 0 0]; `sintime` [(k + 1) mod 8, 0,
   0, 0]; `add` [30 0 -20]; `mul` [256 200 256]; `sinadd` [40 20 0]; `color` 0.5; `invertall` true; `emul`
   [256 200 256]; `ecolor` 0.5; `ehue` 0; `einvertall` true; and `eadd`, by k mod 8:

   | k mod 8 | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
   |---|---|---|---|---|---|---|---|---|
   | `eadd` | 30 0 -20 | 58 14 -20 | 70 20 -20 | 58 14 -20 | 30 0 -20 | 2 -14 -20 | -10 -20 -20 | 2 -14 -20 |

   (sin(π) is not quite 0 in float64, 1.2e-16, and its product truncates to 0.)
3. **The effect ends on tick A + 20:** `time` was 0 after A + 19's count, so A + 20's `refresh` finds it not enabled
   and changes nothing else, and its timers stop: from A + 20, enabled false, `time` 0, `sintime` [4 0 0 0], and
   `eadd` as on A + 19 (58 14 -20), the other effective values unchanged.
4. **P2's `L` line** is not enabled throughout.
5. **The stock-visible lines** (`T`, `E`, `P`) are those of a stock run of the same input: the effect changes nothing a
   trace of stock shows.

## Result (run 2026-12-10, the headless build of 87ab814, stock and headless)

**All five held** (`p20-check.py`: 4 checks; item 5 by comparing the run with a stock run of the same input).
- A was tick 140. P1's `L` line on ticks 140 to 159 was exactly item 2's: `time` 19 down to 0, `sintime` stepping
  through the period, `eadd` 30 0 -20, 58 14 -20, 70 20 -20, … around the sine, every other value fixed.
- From tick 160 the effect was not enabled, with `sintime` 4 and `eadd` 58 14 -20 left from tick 159.
- P2's effect was never enabled.
- The `T`, `E`, `P` and `V` lines of the headless run and of a stock run of the same input are identical (hash
  0e30fe81c795 both).

`python oracle/probes/p20-check.py <out>/p20.trace` checks a headless trace against this page.
