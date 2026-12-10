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
