"""Measure probe 21's sounds in the mix file against p21-freqmul.md and the model written before the run.

    python oracle/probes/p21-measure.py <out>/p21.trace <out>/p21.f32.mix
"""
import importlib.util
import math
import os
import struct
import sys

spec = importlib.util.spec_from_file_location('model', os.path.join(os.path.dirname(__file__), 'p21-model.py'))
model = importlib.util.module_from_spec(spec)
spec.loader.exec_module(model)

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
# (state time, freqmul written, the tone's samples)
plays = [(100, '1', 441), (110, '0.5', 441), (120, '2', 441), (130, '5', 441), (140, '10', 441), (150, 'none', 441),
         (160, '0.001', 441), (200, '1', 11025), (240, '0.5', 11025), (310, 'none', 11025), (350, '2', 11025),
         (370, '0.01', 11025)]
print('A', A, 'samples per tick', per, 'ticks', len(ticks))
fails = 0
for i, (t, written, size) in enumerate(plays):
    want = model.play(model.tone(size), 1 if written == 'none' else float(written))
    start = ticks.index(A + t) * per
    end = ticks.index(A + plays[i + 1][0]) * per if i + 1 < len(plays) else n
    mono = [lr[2 * k] + lr[2 * k + 1] for k in range(start, end)]
    nz = [k for k, v in enumerate(mono) if v != 0]
    played = nz[-1] + 1 if nz else 0
    signs = [math.copysign(1, mono[k]) for k in nz]
    cross = sum(1 for a, b in zip(signs, signs[1:]) if a != b)
    ok = mono[0] == 0 and played == want['played'] and cross == want['crossings']
    fails += not ok
    print(f"{'ok  ' if ok else 'FAIL'} tone {size:>5}, freqmul {written:>5}: plays {played} (model {want['played']}, "
          f"uncut {want['full']}), sign changes {cross} (model {want['crossings']})")
print(fails, 'failed')
sys.exit(1 if fails else 0)
