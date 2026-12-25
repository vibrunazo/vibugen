"""Probe 73's check (p73-kfm.md), written for vibugen: whether each case of a run went through the states it should.

    python oracle/probes/p73-check.py <p73<run>.cases> <trace> [--states]

--states adds, for each player, the states that were seen at a tick's end and are not vibugen's common ones' business: numbers only."""
import sys


def runs(seq):
    out = []
    for s in seq:
        if not out or out[-1] != s:
            out.append(s)
    return out


def goes_through(seen, want):
    it = iter(seen)
    return all(any(s == w for s in it) for w in want)


frames, at = {}, None  # by frame: each player's state
for line in open(sys.argv[2], encoding="utf-8"):
    f = line.split()
    if f[0] == "T":
        at = frames.setdefault(int(f[2]), {})
    elif f[0] == "E" and at is not None:
        at[int(f[2])] = int(f[7])
bad = n = 0
for line in open(sys.argv[1], encoding="utf-8"):
    span, one, two, no1, no2, title = [c.strip() for c in line.rstrip("\n").split("|", 5)]
    a, b = map(int, span.split())
    for p, (want, never) in enumerate(((one, no1), (two, no2))):
        want, never = [int(x) for x in want.split()], [int(x) for x in never.split()]
        if not want and not never:
            continue
        n += 1
        seen = runs(frames[f][p] for f in range(a, b + 1) if f in frames and p in frames[f])
        ill = [s for s in never if s in seen]
        if not goes_through(seen, want) or ill:
            bad += 1
            print(f"{a} P{p + 1} {title}: expected {' '.join(map(str, want))}{' and not ' + ' '.join(map(str, never)) if never else ''}; saw {' '.join(map(str, seen))}")
print(f"{n} expectations, {bad} not met")
if "--states" in sys.argv:
    for p in (0, 1):
        print(f"P{p + 1}:", " ".join(map(str, sorted({v[p] for v in frames.values() if p in v}))))
