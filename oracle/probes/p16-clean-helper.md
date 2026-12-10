# Probe 16: the Helper clean-room fixture, and stock IKEMEN GO loading the writer's files

Milestone 0 step 4 (plan section 11): "an SFF and SND writer … and 5 clean-room fixtures covering basic movement,
HitDef, Projectile, Helper, and PalFX". This is the Helper one, and the first character with sprites and sounds of
ours: `tests/synthetic-fixtures/vghelper`. Its `clean.sff` and `clean.snd` are drawn in code by `compiler/fixtures`
(SFF v2.00 with RLE8 sprites, SND v4.00 with 16-bit PCM WAVs); its common states are IKEMEN GO's own.

## Set-up

`vghelper` against `vghelper` on vibugen's stage, both human slots, no input, under the pin. P1 has palette 1 (the
SFF's palette 1,1) and P2 palette 2 (1,2): for an SFF v2 character IKEMEN GO takes palette n from the SFF's 1,n
(char.go `loadPalettes`). On the first tick P1 has control in round state 2, its state -2 takes it into state 1000,
which creates helper 7 thirty pixels in front of it (state 1500). The helper moves forward 2 a tick, stores its own
time in `var(1)`, and destroys itself at time 30. P1 stores `numhelper(7)` in `var(10)` every tick and goes back to
state 0 with control at time 60.

The frontend compiles `vghelper` with zero differences, and its `-assets` reads the files back through IKEMEN GO's
readers in the cut: four sprites, two palettes, the release's common animations merged with its own, one sound at
22050 a second, mono, 16-bit.

```bash
VG_CHARS=tests/synthetic-fixtures/vghelper bash oracle/run.sh <release> <run folder> oracle/probes/p16.input <out> \
  -p1 vghelper/vghelper.def -p2 vghelper/vghelper.def -vgvars 1,10
```

## Expected, written before the run

Read in IKEMEN GO's source. A is the tick P1's state is first 1000: the first tick it has control in round state 2,
which the intro's length decides; the trace gives it.

1. **Stock loads the writer's files.** The match runs to its last frame, both players have `E` lines, and stderr has
   no line about `clean.sff` or `clean.snd` (no "Unrecognized SFF", no "can't be read", no "corrupted").
2. **The helper's first turn is tick A.** It is created in P1's turn and appended to the run order, so it runs on the
   same tick (tick-spec section 3): from A there is an `E` line for it, state 1500, player 1, owner P1.
3. **Its position.** It starts at P1's x plus 30 (P1 faces right) and moves 2 in each turn, its first included: its
   `posx` is P1's plus 32 + 2k on tick A + k, for k = 0 to 29. P1 does not move, so the camera does not either.
4. **Its time.** `var(1)` is k on tick A + k.
5. **DestroySelf.** At time 30, tick A + 30, it marks itself destroyed in its turn, and the update after the turns
   removes it (char.go `CharList.update`): no `E` line for it from tick A + 30.
6. **numhelper(7).** P1 runs before the helper (an idle player before an idle helper), so `var(10)` is 1 from tick A
   to A + 30, counted before the helper's turn on A + 30, and 0 from A + 31. On tick A the Helper controller comes
   before the count, so it is already 1.
7. **P1** is in state 0 with control again on tick A + 60.
8. **P2** stays in IKEMEN GO's state 0 and has no helper.

What a failure to load looks like, so that (1) can fail: two copies of `vghelper`, not committed, each with one file
broken, against the real one as P2:
- `clean.sff` cut to its first 600 bytes: the reader fails on the missing sprite data, and the engine logs that it
  could not load the character; the match does not start with it.
- `clean.snd` with its first WAV's `RIFF` mark overwritten: `LoadSnd` logs that sound 0,0 can't be read and goes on,
  so the match runs.

## Result

To be written after the run.
