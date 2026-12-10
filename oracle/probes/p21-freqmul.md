# Probe 21: freqmul, measured where the speaker would be

Plan section 11: "`freqmul` is an audio test, since a trace cannot hear pitch"; risk 8: whether Godot's `pitch_scale`
matches IKEMEN GO's clamp and resampling. Milestone 0 supplies IKEMEN GO's side, as numbers: for each `freqmul`, how
long the sound is and how many times it crosses zero, out of IKEMEN GO's own mixer and resampler. The Godot side is
measured against these in Milestone 1.

## Set-up

`tests/synthetic-fixtures/vgsnd` against itself on vibugen's stage under the pin, no input, on the headless build
(`spikes/s2`) with `-vgaudio`. Its sound 1,0 is drawn by `compiler/fixtures`: a 450 Hz sine, 441 samples at 22050 a
second, exactly 9 cycles of 49 samples, from sample 0 (which is 0). On the first tick P1 has control in round state 2
(A), it enters state 240 and plays sound 1,0 seven times, ten ticks apart from time 100: `freqmul` 1, 0.5, 2, 5, 10,
none, then 0.001. Each sound has ended before the next begins.

**What is recorded.** Each tick the observer pulls one tick of samples, the output rate over 60 (735 at the pin's
44100), from the chain IKEMEN GO hands its speaker: `NewNormalizer(soundMixer)`. It writes the normalizer's output (what
the speaker would get) to the `-vgaudio` file and the mixer's output, before the normalizer, to `<file>.mix`. Both are
IKEMEN GO's code: the mixer sums each playing sound's chain (`SoundChannel.Play`: the sound, its volume and pan,
`beep.Resample` to the output rate over `freqmul`, a `Ctrl`). The normalizer is an adaptive filter with memory (it
removes a slow average and adapts a gain), so its output rings after a sound ends: the measurements below are made
on the mix, and the speaker's file is kept beside it.

```bash
VG_SOUND=1 VG_ENGINE=spikes/s2/headless/headless.exe VG_CHARS=tests/synthetic-fixtures/vgsnd bash oracle/run.sh <release> \
  <run folder> oracle/probes/p21.input <out> -p1 vgsnd/vgsnd.def -p2 vgsnd/vgsnd.def -vgaudio <out>/p21.f32
python oracle/probes/p21-measure.py <out>/p21.trace <out>/p21.f32.mix
```

## Expected, written before the run

Read in IKEMEN GO's source and its resampler's (bytecode.go `PlaySnd`: `freqmul` is clamped to 0.01 to 5; sound.go
`SoundChannel.Play`: the resampler goes from the sound's rate to the output rate over `freqmul`, made an integer;
the pin's output rate 44100 and `AudioResampleQuality` 1, IKEMEN GO's defaults; beep's `Resample`: it gives an output
sample for each position p while p × ratio, ratio = 22050 / destination rate, is inside the 441 source samples, by
interpolating the 2 nearest source samples at quality 1, linearly).

1. **Each sound starts on the first sample of the pull of the tick its PlaySnd runs** (A + 100, A + 110, …): it is
   added to the mixer in P1's turn, and the observer's pull at the end of that tick is the first to stream it. Its
   first sample is 0, the sine's own.
2. **Its length** (from that first sample to its last non-zero one) is ceil(441 / ratio):

   | `freqmul` written | used | destination rate | ratio | samples | zero crossings | crossings a second |
   |---|---|---|---|---|---|---|
   | 1 | 1 | 44100 | 0.5 | 882 | 17 | 850 |
   | 0.5 | 0.5 | 88200 | 0.25 | 1764 | 17 | 425 |
   | 2 | 2 | 22050 | 1 | 441 | 17 | 1700 |
   | 5 | 5 | 8820 | 2.5 | 177 | 17 | 4236 |
   | 10 | 5, clamped | 8820 | 2.5 | 177 | 17 | 4236 |
   | none | 1, the default | 44100 | 0.5 | 882 | 17 | 850 |
   | 0.001 | 0.01, clamped | 4410000 | 0.005 | 88200 | 17 | 8.5 |

   The tone's frequency in the output is 450 × the `freqmul` used: pitch and length change together, as plan 6.2's
   item 8 read.
3. **Zero crossings** (sign changes between non-zero samples, within the sound): 17, the 18 half-cycles' inner edges,
   whatever the `freqmul`: resampling keeps the waveform and changes only its time.

**Tolerances, and why.** The start is exact (item 1). The length can be one sample more for 0.01 only: 0.005 is not
exact in float64, and p × 0.005 for p = 88200 may fall just under 441, which gives one more sample (for the other
ratios, 0.5, 0.25, 1 and 2.5, it is exact). Zero crossings: 17 ± 1, since the sound's last sample is near 0 (the sine is
at -0.13 of its height there), and an interpolated sample at an edge can land on either side. Crossings a second follow
from the two.

The speaker's file is described, not predicted: the same sounds, filtered by the normalizer, with a tail after each.

## Result (run 2026-12-10, the headless build of this commit, sound on)

**Three of seven held exactly; four failed, and the source says why.**

The first run gave no sound of P1's at all: `oracle/run.sh` starts IKEMEN GO with `-nosound`, for which `main.lua` sets
the master volume to 0 and `Char.playSound` returns before a character's sound reaches the mixer (the observer's
`Z snd` events still showed each PlaySnd, with its clamped `freqmul`: 5 for 10, 0.00999999978 for 0.001, 1 for none,
since its hook comes first). Every oracle run so far had no character sounds. `run.sh` now takes `VG_SOUND` to leave
sound on; with it, this run's `T`, `E`, `P` and `V` lines are identical to the `-nosound` run's, so no game state
depends on it here.

With sound on (`python oracle/probes/p21-measure.py`):

| `freqmul` | used | samples | predicted | zero crossings | crossings a second | |
|---|---|---|---|---|---|---|
| 2 | 2 | 441 | 441 | 17 | 1700 | held |
| 5 | 5 | 177 | 177 | 17 | 4236 | held |
| 10 | 5 | 177 | 177 | 17 | 4236 | held: clamped |
| 1 | 1 | 735 | 882 | 14 | 840 | **failed** |
| 0.5 | 0.5 | 735 | 1764 | 7 | 420 | **failed** |
| none | 1 | 735 | 882 | 14 | 840 | **failed** |
| 0.001 | 0.01 | 735 | 88200 | 0 | 0 | **failed** |

Every sound started on the first sample of its tick's pull, with its 0 first, as item 1 said.

**Why four failed.** Every sound whose resampled length is longer than one pull (735) stops after exactly one pull.
`SoundChannels.Tick`, which the engine runs once a frame (system.go 1018), resets a channel, clearing its stream,
when the *source* streamer's position reaches the sound's length (sound.go 1340). beep's resampler reads its source
512 samples at a time (`resamplerSingleBufferSize`), so a 441-sample sound is read whole on its first pull; on the next
frame `Tick` finds it read and stops it, however much of its resampled output is still to come. What plays is what the
speaker pulled in between. Here the observer pulls one tick after each tick, so one tick's worth, 735 samples. In stock
IKEMEN GO the speaker is SDL's, pulled from its own thread on wall-clock time (`SDLSpeaker.FillAudio`), so how much of
such a sound plays is not fixed by the ticks: it depends on when the speaker pulls.

So, IKEMEN GO's side, as numbers for Milestone 1:
- **The clamp** is 0.01 to 5, applied in PlaySnd (run: 10 played as 5, and the `Z` event shows 0.00999999978 for
  0.001).
- **Resampling** changes pitch and length together: where a sound is not cut, its length is ceil(441 / ratio) and its
  zero crossings stay 17 (run: 2, 5 and the clamped 10). Where cut, the crossings a second still match 450 x `freqmul`
  over what plays (840 and 420 for 1 and 0.5, against 900 and 450, the difference being the span's edges).
- **A sound is cut once its source has been read**, by the channel's per-frame check, not when its resampled output
  ends. For a short sound, or a long sound's last 512 source samples, the cut depends on the speaker's pull timing in
  stock, and is one tick in the headless build. This is the deterministic part Milestone 1's Godot side cannot match
  sample for sample: what it can match is the clamp, the ratio, and that a slowed sound is cut early.

The speaker's file (`-vgaudio`) has the same sounds through IKEMEN GO's normalizer: filtered, with a tail into the next
tick (non-zero over samples 1 to 1469 of a 735-sample sound), and a peak of 0.30 where the mix's is 0.73.

Time: within the half day. Most went to finding why the first run was silent (`-nosound`) and why sounds stopped after
one tick (`SoundChannels.Tick`); the measurement itself is `p21-measure.py`.

## The long tone: written before its run

The short tone's failures leave IKEMEN GO's numbers for 1, 0.5 and no `freqmul` resting on a sound cut after one pull.
So `vgsnd` also plays sound 1,1, the same 450 Hz tone for half a second (11025 samples, 225 cycles), from state time
200 with `freqmul` 1, 0.5, none, 2 and 0.01, each ended before the next begins (the last lasts 50 seconds; the input
runs 3500 frames).

**The model.** `p21-model.py` ports, for quality 1, beep's `Resampler.Stream` (512-sample source buffers, `off`
starting at -512, a two-point window) and IKEMEN GO's frame order around it (`action`, then `uiAction`, where the
observer pulls 735 samples, then `tickSound`, where `SoundChannels.Tick` stops a channel whose source has been read to
its end). It reproduces the short tone's run exactly (735 samples and 14 sign changes for 1 and none, 735 and 7 for
0.5, 735 and 0 for 0.01, 441 and 177 and 17 for 2 and 5). For the long tone it gives:

| `freqmul` | used | ratio | plays | uncut | sign changes |
|---|---|---|---|---|---|
| 1 | 1 | 0.5 | 22050 | 22050 | 449 |
| 0.5 | 0.5 | 0.25 | 43365 | 44100 | 442 |
| none | 1 | 0.5 | 22050 | 22050 | 449 |
| 2 | 2 | 1 | 11025 | 11025 | 449 |
| 0.01 | 0.01 | 0.005 | 2150610 | 2205000 | 438 |

These are the expected answers, exactly: the tolerance is 0, since the model is the resampler's own arithmetic and the
pull is fixed. The 449 sign changes are the 225 cycles' 450 half-cycles' inner edges; fewer where the sound is cut.

**The cut, as a rule.** The resampler holds at most one 512-sample buffer of the source read ahead of what it has
output (plus the two-point window). `SoundChannels.Tick` stops the channel at the first frame after the source has been
read to its end, so a sound loses whatever the speaker has not pulled of its last buffer by then: at most 513 source
samples, less what one pull reads (735 x ratio). In output samples, at most 513 / ratio - 735 where that is positive:
nothing for `freqmul` 1.4 and above (ratio 0.698 and above, one pull reads a whole buffer); up to 1317 samples (30 ms)
at 0.5; up to 101,865 (2.3 s) at 0.01. Where in that range a sound falls depends on where its last buffer starts against
the pulls: 735 at 0.5 and 54,390 at 0.01 for this tone, none at 1 (its last buffer, 273 samples, is read and output
within one pull). In stock the 735 is whatever SDL's speaker thread pulled between the read and the next frame, so the
same bound holds with a different, wall-clock, amount.

## The long tone: result (run 2026-12-10, headless, sound on)

**All held, exactly** (`p21-measure.py`: 12 of 12, against `p21-model.py`). The long tone played 22050 samples with 449
sign changes for 1 and for none; 43365 of 44100 with 442 for 0.5 (cut by 735); 11025 with 449 for 2; and 2,150,610
of 2,205,000 with 438 for 0.01 (cut by 54,390, 271.95 source samples). The short tone's seven gave the first run's
numbers again.

**The rule written before the run is wrong, though every number held.** It subtracts one pull (735 x ratio source
samples) from the 513 the resampler can hold, as if the pull that reads the last buffer always ran on after the read.
It need not: the channel stops after the pull in which the last buffer is first read, and that read can come at any
point of the pull, so up to the whole buffer can be left unplayed whatever the ratio. The model shows it for tones of
other lengths [model, not run]: 1000 samples lose 265 source samples at `freqmul` 2 and at 1; 1500 lose 30 at 2 and
397.5 at 1; 11100 lose 75 at 5, 2 and 1. The long tone came out whole at 1 and 2 only because its 11025 samples end
where a pull does. The rule, corrected: **a sound can lose up to 513 source samples of its end at any `freqmul`** (512
read ahead, and the window's one), which is up to 1026 / `freqmul` output samples: 23 ms of a 22050 Hz sound at 1,
4.7 ms at 5, 2.3 s at 0.01. How much a given sound loses depends on where its last buffer falls against the pulls; in
stock, against SDL's audio thread.

So IKEMEN GO's side, for Milestone 1: the clamp (0.01 to 5); the resampling ratio, 22050 over the integer 44100 /
`freqmul`, with pitch and length changing together; and the cut, within the corrected bound. The compiled character
does not copy the cut (`docs/vibugen-vs-ikemen.md`).
