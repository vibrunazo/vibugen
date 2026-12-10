"""Probe 21's model of IKEMEN GO's sound playback, written before the long-tone run (p21-freqmul.md).

It ports, for quality 1, beep's Resampler.Stream (resample.go: 512-sample source buffers, `off` starting at -512, a
two-point window, the stream ending once the wanted source position reaches the data's end) and IKEMEN GO's frame
order around it: the sound is added in the characters' actions, the speaker's input is pulled (the observer, 735
samples, after the trace) and then SoundChannels.Tick stops the channel if its source has been read to its end
(system.go: action, uiAction, tickSound). It gives, for a tone and a freqmul, how many samples play and how many times
they change sign.

    python oracle/probes/p21-model.py

The resampler is ported from beep (github.com/gopxl/beep, v2, resample.go), which IKEMEN GO v1.0.0 uses, under beep's
MIT licence: see LICENCE-beep.txt beside this file.
"""
import math
import struct

PULL = 735          # 44100 / 60: one tick's pull
BUF = 512           # beep's resamplerSingleBufferSize


def f32(x):
    return struct.unpack('f', struct.pack('f', x))[0]


def tone(n, period=49, amp=12000):
    # the SND writer's samples (int16), as the WAV decoder gives them: int16 / 32768
    return [int(amp * math.sin(2 * math.pi * i / period)) / 32768 for i in range(n)]


def play(src, freqmul):
    f = min(max(f32(freqmul), f32(0.01)), f32(5))                 # PlaySnd's clamp, in float32
    dst = int(f32(f32(44100) / f))                                # beep.SampleRate(float32(rate) / freqmul)
    ratio = 22050 / dst
    off, pos, end, read = -BUF, 0.0, math.inf, 0
    buf1, buf2 = [0.0] * BUF, [0.0] * BUF
    out, ended = [], False
    while True:
        # one tick's pull
        for _ in range(PULL):
            want = pos * ratio
            ws, we = int(want), int(want) + 2
            while we > off + BUF:
                chunk = src[read:read + BUF]
                sn = len(chunk)
                read += sn
                if sn < BUF:
                    end = off + BUF + sn
                buf1, buf2 = buf2, chunk + [0.0] * (BUF - sn)
                off += BUF
            if int(want) >= end:
                ended = True
                break
            we = min(we, end)
            pts = []
            for x in range(max(ws, 0), we):
                pts.append((x, buf1[x - (off - BUF)] if x < off else buf2[x - off]))
            y = 0.0
            for j, (xj, yj) in enumerate(pts):
                l = 1.0
                for m, (xm, _) in enumerate(pts):
                    if j != m:
                        l *= (want - xm) / (xj - xm)
                y += yj * l
            out.append(y)
            pos += 1
        if ended:
            break
        # SoundChannels.Tick, after the pull: the channel stops once its source has been read to its end
        if read >= len(src):
            break
    last = max(i for i, v in enumerate(out) if v != 0) if any(out) else -1
    signs = [math.copysign(1, v) for v in out if v != 0]
    cross = sum(1 for a, b in zip(signs, signs[1:]) if a != b)
    full = math.ceil(len(src) / ratio)
    return dict(used=f, dst=dst, ratio=ratio, played=last + 1, full=full, crossings=cross)


if __name__ == '__main__':
    for name, n in (('short tone, 1,0: 441 samples, 9 cycles', 441), ('long tone, 1,1: 11025 samples, 225 cycles', 11025)):
        print(name)
        for fm in ((1, 0.5, 2, 5, 10, 1, 0.001) if n == 441 else (1, 0.5, 1, 2, 0.01)):
            r = play(tone(n), fm)
            print(f"  freqmul {fm:>6}: used {r['used']:.8g}, rate {r['dst']}, ratio {r['ratio']:.6g}: plays {r['played']} of "
                  f"{r['full']} samples, {r['crossings']} sign changes")
