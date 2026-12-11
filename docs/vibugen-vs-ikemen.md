# Where vibugen does not do what IKEMEN GO does

vibugen follows IKEMEN GO v1.0.0 (plan, goal 2), and parity is a test on the trace. This page lists, on purpose, the
few places a compiled character does not do what IKEMEN GO does, each with why it cannot be matched or should not be.
Its sibling, `docs/ikemen-vs-mugen.md`, lists where IKEMEN GO differs from Elecbyte's documentation;
`docs/pin-vs-stock.md`, where the oracle's pinned run differs from a stock install.

## A sound plays to its resampled end

- **IKEMEN GO** stops a playing sound at the first frame after its source has been read to its end
  (`SoundChannels.Tick`, sound.go 1340), and its resampler reads the source a 512-sample buffer ahead of what it has
  output. So any sound, at any `freqmul`, can lose up to 513 source samples of its end: up to 23 ms of a 22050 Hz
  sound at `freqmul` 1, 1026 / `freqmul` output samples in general (2.3 s at 0.01). How much is lost depends on where
  the sound's last buffer falls against the speaker's pulls, which in stock are SDL's audio thread's, on wall-clock
  time [run: probe 21 on the headless build, where the pull is one tick, 12 of 12 as modelled; the bound from the model
  over other lengths, not run; read: sound.go, system.go, beep's resample.go].
- **vibugen** plays each sound to its resampled end, with IKEMEN GO's clamp (0.01 to 5) and its ratio.
- **Why not match it:** the amount IKEMEN GO cuts is not determined by the match, only by the audio thread's timing, so
  there is no value to match: two stock runs of the same replay can differ in it. Nothing a character can read depends
  on it (no MUGEN trigger reads whether a sound plays), and the oracle runs with `-nosound` (`docs/pin-vs-stock.md`), so
  no trace shows it.

## Sine and cosine from 2^29 up

- **IKEMEN GO** computes `sin` and `cos` with Go's `math.Sin` and `math.Cos` and rounds the result to float32 at once
  (`BytecodeExp.cos`, `.sin`, bytecode.go 1720-1732). From |x| = 2^29 (536,870,912) up, Go reduces the argument
  another way (`trigReduce`, an exact reduction) [read: Go's `src/math/sin.go`, `trig_reduce.go`].
- **vibugen** calls Godot's built-in `sin` and `cos` for every argument, rounded to float32 the same way, as it does
  `tan`, `atan`, `exp` and `log` (plan 7.4, "Math functions"). On one million float32 arguments from 2^29 to float32's
  largest, either sign, spread over the exponents, `sin`'s float32 result differs from Go's on 844,982 (20,355 by one
  ulp, 824,627 by more) and `cos`'s on 845,048 (20,242 by one ulp): the two reductions disagree, and the largest
  differences are about 2, the result's sign flipped (`sin` of -8.134322e34: Go -0.99999791, Godot 0.99999851).
  `tan`, `atan`, `exp` and `log` give Go's result on all of them. On the ten million ordinary arguments (8 million
  within ±1e4, 1 million within ±2π, 1 million within ±1e-3) none of the six differs as float32 [run:
  `harness/run.sh <work> math`, Godot 4.7.2 on Windows x86_64; a cosine planted wrong on one argument fails it]. The
  harness's operator cases leave out the 4,432 `sin` and `cos` cases from 2^29 up, of which 1,323 differ.
- **Possible in principle, not seen:** below 2^29 the libraries' float64 results differ in the last bit on about a
  quarter of the arguments (2,590,674 of 10 million for `sin`, 2,827,472 for `cos`). IKEMEN GO keeps only the float32,
  and two float64 results one ulp apart round to different float32 values only where a float32 rounding point falls
  between them. None did in the 10 million. If a trace ever shows one, the function moves to a port of Go's (plan 7.4).
- **Why not match it:** no character reaches 2^29. Every `sin` and `cos` in Bola and in the benchmark characters beside
  the repository takes `time`, `gametime` or a variable times a small factor, or an angle from `atan` [read: a text
  search of their CNS files]: the fastest of those on time grows by under 7 a tick and needs 80 million ticks, 15
  days at 60 a second, to reach 2^29, and those on a variable need it to hold over 1.7 billion. Matching it would mean porting Go's reduction (about 160 lines of 64-bit arithmetic) for arguments no
  fight produces (the owner's rule, plan D10).
