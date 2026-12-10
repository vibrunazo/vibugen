"""Measure probe 21's sounds in the mix file against oracle/probes/p21-freqmul.md.

    python oracle/probes/p21-measure.py <out>/p21.trace <out>/p21.f32.mix
"""
import math
import struct
import sys

trace, mix = sys.argv[1], sys.argv[2]
ticks, state = [], {}
for line in open(trace):
    a = line.split()
    if a and a[0] == 'T':
        ticks.append(int(a[1]))
    elif a and a[0] == 'E' and a[5] == '0' and a[4] == '1':
        state.setdefault(int(a[7]), int(a[1]))
data = open(mix, 'rb').read()
n = len(data) // 8
lr = struct.unpack('<%df' % (2 * n), data[:8 * n])
per = n // len(ticks)
A = state[240]
plays = [(100, '1', 1), (110, '0.5', 0.5), (120, '2', 2), (130, '5', 5), (140, '10', 5), (150, 'none', 1),
         (160, '0.001', 0.01)]
want = {1: 882, 0.5: 1764, 2: 441, 5: 177, 0.01: 88200}
print('A', A, 'samples per tick', per, 'ticks', len(ticks))
fails = 0
for i, (t, written, used) in enumerate(plays):
    start = ticks.index(A + t) * per
    end = ticks.index(A + plays[i + 1][0]) * per if i + 1 < len(plays) else n
    mono = [lr[2 * k] + lr[2 * k + 1] for k in range(start, end)]
    nz = [k for k, v in enumerate(mono) if v != 0]
    first, last = (nz[0], nz[-1]) if nz else (None, None)
    length = last + 1 if nz else 0
    signs = [math.copysign(1, mono[k]) for k in nz]
    cross = sum(1 for a, b in zip(signs, signs[1:]) if a != b)
    rate = cross / (length / 44100) if length else 0
    lead_zero = mono[0] == 0
    w = want[used]
    ok = lead_zero and (length == w or (used == 0.01 and length == w + 1)) and abs(cross - 17) <= 1
    fails += not ok
    print(f"{'ok  ' if ok else 'FAIL'} freqmul {written:>5} (used {used}): starts at tick A+{t}, first sample 0 {lead_zero}, "
          f"first non-zero {first}, samples {length} (want {w}), zero crossings {cross}, {rate:.1f} a second")
print(fails, 'failed')
sys.exit(1 if fails else 0)
