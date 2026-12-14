"""Recomputes probe 48's edge and screen triggers from a headless trace (p48-edge.md, item 0).

vgedge's state -2 writes, on every tick, FrontEdgeDist to fvar(10), BackEdgeDist to fvar(11), FrontEdgeBodyDist to
fvar(12), BackEdgeBodyDist to fvar(13), ScreenPos x to fvar(14), ScreenPos y to fvar(15) and GameWidth to fvar(16).
State -2 runs first in a player's turn, so on tick t it reads what tick t - 1 left. This script takes that from the
trace and recomputes each trigger in float32, as IKEMEN GO v1.0.0 does:
- the player's x and y from the W line of t - 1, in its own units;
- its facing and state type from the E line of t - 1;
- the camera's x and y from the T line of t - 1, with xmin = camx - 160 + 15 and xmax = camx - 160 + 320 - 15
  (system.go 2906-2911, with this stage's screenleft and screenright 15, scale 1, no background offset), and
  ScreenPos = (camx - 160, camy - 200) (camera.go 207-214, GroundLevel read as the stage's zoffset 200);
- the edge width as Width left it at the end of t - 1: (30, 10) if the player was in state 1200 on t - 1 or on t - 2
  (state 1200's last tick runs the Width, then changes to state 0), (25, 0) for state 1600 likewise, else 0
  (char.go 7815-7819, 11999-12006);
- the offset for a character with no ikemenversion: 0.5 / ls in state type A, 1 / ls in L (char.go 5299-5311).

The formulas (char.go 5292-5320, 5431-5464, 6119-6127, 6141-6143), ls = 320 / localcoord:
    FrontEdgeDist      xmax / ls - x facing right, x - xmin / ls facing left
    BackEdgeDist       the other
    FrontEdgeBodyDist  FrontEdgeDist - edge front - offset; BackEdgeBodyDist with edge back
    ScreenPos x, y     x * ls - ScreenPos[0], y * ls - ScreenPos[1]
    GameWidth          localcoord width / scale

    python oracle/probes/p48-check.py <trace> [--lc 320,640] [--plant NAME]

--lc gives P1's and P2's localcoord widths (ids 56 and 57). --plant computes one formula wrong, to show that the
check fails on a trace: front-mirror (FrontEdgeDist not mirrored by facing), body-edge (the body distances ignore
the edge width), offset (no offset in A or L), screen-ls (ScreenPos x without the local scale), screen-y (ScreenPos y
from the y of tick t, not t - 1).

Prints, per trigger, the ticks compared and the distinct values seen; then every mismatch (trigger, tick, player,
trace value, recomputed value), at most 20 of each trigger. Exits 1 on any mismatch, or if nothing was compared.
"""
import argparse
import sys

import numpy as np

f = np.float32
HALF = f(160)
SCREEN_LEFT = f(15)
SCREEN_RIGHT = f(15)
GROUND = f(200)
NAMES = {10: "FrontEdgeDist", 11: "BackEdgeDist", 12: "FrontEdgeBodyDist", 13: "BackEdgeBodyDist", 14: "ScreenPos x",
         15: "ScreenPos y", 16: "GameWidth"}
EDGE = {1200: (f(30), f(10)), 1600: (f(25), f(0))}
PLANTS = ("front-mirror", "body-edge", "offset", "screen-ls", "screen-y")


def parse_map(text):
    """A W line's {k=v,...} as a dict of int keys and float32 values."""
    text = text.strip("{}")
    out = {}
    if text:
        for part in text.split(","):
            k, v = part.split("=")
            out[int(k)] = f(float(v))
    return out


def read(path):
    """Per tick: (camx, camy), {id: (stype, facing, state)}, {id: (x, y, fvars)}."""
    ticks = {}
    order = []
    cur = None
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            p = line.split()
            if not p or p[0] == "#":
                continue
            if p[0] == "T":
                cur = int(p[1])
                ticks[cur] = [(f(float(p[6])), f(float(p[7]))), {}, {}]
                order.append(cur)
            elif cur is None:
                continue
            elif p[0] == "E" and p[5] == "0":  # players, not helpers
                ticks[cur][1][int(p[3])] = (p[8], int(p[19]), int(p[7]))
            elif p[0] == "W":
                i = p.index("fvars")
                ticks[cur][2][int(p[1])] = (f(float(p[3])), f(float(p[5])), parse_map(p[i + 1]))
    return ticks, order


def expected(lc, prev, prev2, plant):
    """The seven triggers on tick t from ticks t - 1 (prev) and t - 2 (prev2), for one player."""
    (camx, camy), e, w = prev
    stype, facing, state = e
    x, y, _ = w
    ls = f(f(320) / f(lc))
    spx = f(camx - HALF)
    spy = f(camy - GROUND)
    xmin = f(spx + SCREEN_LEFT)
    xmax = f(f(spx + f(2) * HALF) - SCREEN_RIGHT)
    right = f(f(xmax / ls) - x)
    left = f(x - f(xmin / ls))
    front, back = (right, left) if facing > 0 else (left, right)
    if plant == "front-mirror":
        front = right
    edge = EDGE.get(state) or EDGE.get(prev2[1] if prev2 else None) or (f(0), f(0))
    if plant == "body-edge":
        edge = (f(0), f(0))
    off = f(0)
    if plant != "offset":
        if stype == "A":
            off = f(f(0.5) / ls)
        elif stype == "L":
            off = f(f(1) / ls)
    sx = f(f(x * (f(1) if plant == "screen-ls" else ls)) - spx)
    sy = f(f(y * ls) - spy)
    return {10: front, 11: back, 12: f(f(front - edge[0]) - off), 13: f(f(back - edge[1]) - off), 14: sx, 15: sy,
            16: f(f(lc) / f(1))}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("trace")
    ap.add_argument("--lc", default="320,320")
    ap.add_argument("--plant", choices=PLANTS)
    a = ap.parse_args()
    lcs = dict(zip((56, 57), (int(v) for v in a.lc.split(","))))
    ticks, order = read(a.trace)
    compared = {k: 0 for k in NAMES}
    values = {k: set() for k in NAMES}
    bad = {k: [] for k in NAMES}
    for n, t in enumerate(order):
        if n == 0 or order[n - 1] != t - 1:
            continue
        prev = ticks[t - 1]
        prev2 = ticks.get(t - 2)
        for pid, lc in lcs.items():
            if pid not in ticks[t][2] or pid not in prev[1] or pid not in prev[2]:
                continue
            fv = ticks[t][2][pid][2]
            if 16 not in fv:  # state -2 has not run yet
                continue
            p = (prev[0], prev[1][pid], prev[2][pid])
            st2 = prev2[1][pid][2] if prev2 and pid in prev2[1] else None
            want = expected(lc, p, (None, st2) if st2 is not None else None, a.plant)
            if a.plant == "screen-y":
                want[15] = f(f(ticks[t][2][pid][1] * f(f(320) / f(lc))) - f(prev[0][1] - GROUND))
            for k in NAMES:
                got = fv.get(k, f(0))
                compared[k] += 1
                values[k].add(float(got))
                if got != want[k]:
                    bad[k].append((t, pid, float(got), float(want[k])))
    total = 0
    for k, name in NAMES.items():
        print(f"{name}: {compared[k]} compared, {len(values[k])} distinct values, {len(bad[k])} differ")
        total += len(bad[k])
    for k, name in NAMES.items():
        for t, pid, got, want in bad[k][:20]:
            print(f"  {name} tick {t} id {pid}: trace {got!r}, recomputed {want!r}")
    if sum(compared.values()) == 0:
        print("nothing compared", file=sys.stderr)
        return 1
    return 1 if total else 0


if __name__ == "__main__":
    sys.exit(main())
