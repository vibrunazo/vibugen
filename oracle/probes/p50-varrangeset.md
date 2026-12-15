# Probe 50: VarRangeSet, and the round's triggers

Milestone 1b step 7, stop A. Starting a round runs state 5900, whose VarRangeSet clears a player's variables in round 1
(vibugen's common 5900, and most characters' own). Run on empty variables, that clear shows nothing. So this probe
runs VarRangeSet in each of its branches, and reads the triggers 5900 and the intros read, RoundNo, RoundsExisted
and AuthorName, into variables the headless W line shows.

## What IKEMEN GO does, read

`varRangeSet.Run` (bytecode.go 11233-11258) starts with first 0 and last 59 ("legacy default"), and reads its
parameters in compiled order: first, last, then value, or fvalue when there is no value (compiler_functions.go
4066-4093). Each value or fvalue calls `varRangeSetSub` (char.go 8201-8245) on the int or the float map:
- nothing when first is below 0 or above last;
- for 0 with first 0 and last the last int32, the whole map is replaced by an empty one;
- for 0 otherwise, the map's keys in the range are deleted, in index order, at most MaxLoop (2500);
- for any other value, each index from first to last is set, at most MaxLoop of them.
RoundNo is `sys.roundNo` (bytecode.go 3027-3028), RoundsExisted `Char.roundsExisted` (3029-3030; char.go 6095-6106),
the side's finished rounds. AuthorName compares the .def's author, lowercased at load (char.go 3853), with the text,
lowercased when compiled (compiler.go 1365-1372, 1834).

## The fixture

`tests/synthetic-fixtures/vgvrs`: vgintro's constants, actions and commands (no intro of its own: vibugen's common
191), author "ViBuGen", and a state -2 that runs one step on each of the game times 20, 30, ..., 120. GameTime is the
match time, which the world counts at the end of a tick (the T line's fifth field is 1 on tick 0), so the step of game
time g runs on tick g and shows on that tick's W line.

## Set-up and runs

Stock, ours (`VG_STCOMMON=common/vibugen-common.cns`) and the headless build, `VG_CHARS=tests/synthetic-fixtures/vgvrs`,
vgvrs on both sides, no keys:

```bash
env VG_CHARS=tests/synthetic-fixtures/vgvrs bash oracle/run.sh <release> <run> oracle/probes/p50.input <out> \
  -p1 vgvrs/vgvrs.def -p2 vgvrs/vgvrs.def
```

## Expected, written before the run

Each player's W line, the same for both players (each runs its own state -2). Variables not named are absent from the
maps. Stock runs the release's common 5900, ours vibugen's: both clear the variables in round 1, before tick 20.

1. Ticks 0 to 19: no variable.
2. Tick 20: var(0) to var(9) are 5.
3. Tick 30: var(0), var(1), var(2) and var(6) to var(9) are 5; var(3), var(4), var(5) are absent, not 0.
4. Tick 40: fvar(2), fvar(3), fvar(4) are 1.5; the ints as on tick 30.
5. Tick 50: no fvar; the ints as on tick 30.
6. Tick 60: var(0), var(1), var(2) are 7; var(6) to var(9) are 5.
7. Ticks 70 and 80: as on tick 60 (an empty range, then first below 0).
8. Tick 90: no variable.
9. Tick 100: var(10) to var(2509) are 3, 2,500 of them; var(2510) absent.
10. Tick 110: var(3000) and var(3001) are 4 as well.
11. Tick 120: var(3100) 1, var(3101) 0, var(3102) 1, var(3103) 0, beside tick 110's.
12. Stock, ours and the headless build write the same T, E, P and V lines.

The trace's varhash covers var(0..59) and fvar(0..39) only (the trace header), so items 9 to 11 show only on the W
lines. Where a run differs from an item, the page says so and why before anything is built on it.

## Results

Run on 2026-12-15 after the page, the input and the fixture were committed. Stock, ours and the headless build write
the same T, E, P and V lines (600). Pins: stock `d9a6b5bfc5eab981`, ours `f829e7ca5ced5383`, headless
`fbbe44be5c14f708`. Every item holds, for both players; the page read nothing wrong.

- Ticks 0 to 19 hold no variable; tick 20 var(0..9) 5; tick 30 var(3..5) absent; tick 40 fvar(2..4) 1.5; tick 50 no
  fvar; tick 60 var(0..2) 7; ticks 70 and 80 unchanged; tick 90 no variable.
- Tick 100: 2,500 ints, var(10) to var(2509), each 3; var(2510) absent. Tick 110 adds var(3000) and var(3001), 4.
- Tick 120: var(3100) 1 (RoundNo), var(3101) 0 (RoundsExisted), var(3102) 1 and var(3103) 0 (AuthorName, the .def's
  "ViBuGen" against "VIBUGEN" and "vibugen2").

The slice is stored to tick 121, every line: `traces/p50-tev.trace` (the W lines from tick 100 hold 2,500 variables
each, so the run's later ticks, which change nothing, are not kept).

## Second part: the default last index, a range of one, a partial clear to the last int32, PalNo

Added after stop A's review, before its run: three cases of VarRangeSet that no row reached (the swap check's
survivors: last's default read as 60, a range of one refused, the whole-map clear taken for a first of 1), and PalNo on
an oracle trace for the first time. The fixture gains steps 12 to 15 at the game times 130 to 160, the slice is to be
stored to tick 161, and the set-up and runs are as above.

**PalNo, read.** main.lua (975-989) gives a side with no `.color` or `.pal` flag palette 1, or, when the same character
is already on the other side, the next palette not taken, so one vgvrs gets 1 and the other 2, in `pairs()` order.
`Char.loadPalettes` (char.go 4530-4551) then checks the number against the palettes the character has; vgvrs has no
sprites and no palette, so neither exists and each side falls back to 1. Both players are expected to read 1. (Bola,
run with `-p1.color 1 -p2.color 2`, has both palettes: its P2 reads 2. No compared line reads PalNo there yet.)

### Expected, written before the run

13. Tick 130: var(10) to var(2509), exactly MaxLoop of them, are deleted; var(3000) 4, var(3001) 4, var(3100) 1,
    var(3101) 0, var(3102) 1, var(3103) 0 stay. Nothing else.
14. Tick 140: var(55) to var(59) are 6; var(60) is absent.
15. Tick 150: var(3000) is 9; var(3001) is still 4.
16. Tick 160: var(3104) is 1, for both players.
17. Stock, ours and the headless build write the same T, E, P and V lines.

### Results

Run on 2026-12-15 after the second part, the fixture's steps 12 to 15 and this page were committed. Stock, ours and the
headless build write the same T, E, P and V lines (600). Pins: stock `d27d70fb5e687044`, ours `bfea0845b399af20`,
headless `859c93fad0806e91`. Items 13 to 17 hold, for both players; the page read nothing wrong.

- Tick 130: the 2,500 ints from var(10) to var(2509) are gone; var(3000) 4, var(3001) 4, var(3100) 1, var(3101) 0,
  var(3102) 1, var(3103) 0 stay.
- Tick 140: var(55) to var(59) are 6, var(60) absent. Tick 150: var(3000) 9, var(3001) 4. Tick 160: var(3104) 1 on
  both players.

The slice is stored again, to tick 161, every line: `traces/p50-tev.trace`. Its lines to tick 121 equal the first run's.
