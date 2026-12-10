# Where vibugen does not do what IKEMEN GO does

vibugen follows IKEMEN GO v1.0.0 (plan, goal 2), and parity is a test on the trace. This page lists, on purpose, the
few places a compiled character does not do what IKEMEN GO does, each with why it cannot be matched or should not be.
Its sibling, `docs/ikemen-vs-mugen.md`, lists where IKEMEN GO differs from Elecbyte's documentation;
`docs/pin-vs-stock.md`, where the oracle's pinned run differs from a stock install.

## A sound plays to its resampled end

- **IKEMEN GO** stops a playing sound at the first frame after its source has been read to its end
  (`SoundChannels.Tick`, sound.go 1340), and its resampler reads the source a 512-sample buffer ahead of what it has
  output. So a sound slowed by `freqmul` can lose up to 513 source samples of its end, less what the speaker pulled
  before that frame: nothing at `freqmul` 1.4 and above, up to 30 ms at 0.5, up to 2.3 s at 0.01. How much is lost
  depends on when the speaker pulls, which in stock is SDL's audio thread on wall-clock time [run: probe 21, on the
  headless build, where the pull is fixed at one tick; read: sound.go, system.go, beep's resample.go].
- **vibugen** plays each sound to its resampled end, with IKEMEN GO's clamp (0.01 to 5) and its ratio.
- **Why not match it:** the amount IKEMEN GO cuts is not determined by the match, only by the audio thread's timing, so
  there is no value to match: two stock runs of the same replay can differ in it. Nothing a character can read depends
  on it (no MUGEN trigger reads whether a sound plays), and the oracle runs with `-nosound` (`docs/pin-vs-stock.md`), so
  no trace shows it.
