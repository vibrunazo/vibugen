"""Probe 72's check (p72-sprpriority.md), written for vibugen: the S lines of the drawing-order overlay, and who is in front in the shots.

    python oracle/probes/p72-check.py <out>/p72.spr [<the shots' folder>]

Who is in front is measured, not predicted: the pixels where the two bodies are over each other, against the colours each body shows alone.
"""
import os, sys

FIRST = 140  # the tick of the clock's 1
# from this value of the clock on: P1's, P2's
VALUES = [(1, 1, 1), (11, 2, 1), (21, 0, 1), (31, 0, -1), (41, -1, -1), (51, -3, -1), (71, 5, -2), (81, 5, 0), (86, 5, 6), (91, -4, 3), (101, 4, 4), (131, 4, 1)]
FRONT = {147: 1, 155: 1, 165: 2, 175: 1, 185: 1, 195: 2, 205: 2, 215: 1, 223: 1, 227: 2, 235: 2, 245: 1, 255: 2, 265: 1, 275: 1}
LEFT, ROWS = 160, (411, 603)  # the fight area's first column; the rows of a standing body

bad = seen = 0
for line in open(sys.argv[1], encoding="utf-8"):
    f = line.split()
    if f[0] != "S":
        continue
    clock = int(f[1]) - FIRST + 1
    if clock < 1:
        continue
    want = [v for v in VALUES if v[0] <= clock][-1][1 + int(f[2])]
    seen += 1
    if int(f[3]) != want:
        bad += 1
        if bad <= 10:
            print(f"tick {f[1]}, clock {clock}, P{int(f[2]) + 1}: {f[3]}, expected {want}")
print(f"{seen} values, {bad} not as expected")
if len(sys.argv) > 2:
    import numpy as np
    from PIL import Image

    for tick, want in FRONT.items():
        path = os.path.join(sys.argv[2], f"p72-shot-{tick + 1}.png")
        a = np.asarray(Image.open(path).convert("RGB"))[ROWS[0]:ROWS[1], LEFT:LEFT + 960].astype(int)
        code = a[..., 0] << 16 | a[..., 1] << 8 | a[..., 2]
        one, two = set(code[:, 420:468].ravel()), set(code[:, 492:540].ravel())
        both = code[:, 468:492].ravel()
        n = [sum(c in one - two for c in both), sum(c in two - one for c in both)]
        got = 1 if n[0] > 0 and n[1] == 0 else 2 if n[1] > 0 and n[0] == 0 else 0
        bad += got != want
        print(f"tick {tick}: {n[0]} pixels of P1's colours alone, {n[1]} of P2's: P{got} in front{'' if got == want else ', EXPECTED P%d' % want}")
sys.exit(bad != 0)
