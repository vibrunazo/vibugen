"""Recomputes probe 48's edge and screen triggers from a headless trace (p48-edge.md, item 0).

vgedge's state -2 writes, on every tick, FrontEdgeDist to fvar(10), BackEdgeDist to fvar(11), FrontEdgeBodyDist to
fvar(12), BackEdgeBodyDist to fvar(13), ScreenPos x to fvar(14), ScreenPos y to fvar(15) and GameWidth to fvar(16).
State -2 runs first in a player's turn, so on tick t it reads what tick t - 1 left. This script takes that from the
trace and recomputes each trigger in float32, as IKEMEN GO v1.0.0 does:
- the player's x and y from the W line of t - 1, in its own units;
- its state type from the E line of t - 1, and its facing from the same line, unless it turned automatically at the
  start of tick t (CharList.action, char.go 13258-13267, before its turn): then the facing of tick t's E line, an
  automatic turn being a change of facing whose E line on t shows action 5 (standing) or 6 (crouching), which
  autoTurn changes to (char.go 6490-6503);
- the camera's x and y from the T line of t - 1 and its scale from the K line of t - 1, with
  ScreenPos = (camx - 160 / scale, camy - 200 / scale) (camera.go 207-214, GroundLevel read as the stage's zoffset
  200), xmin = ScreenPos[0] + 15 and xmax = ScreenPos[0] + 320 / scale - 15 (system.go 2906-2911, with this stage's
  screenleft and screenright 15, no background offset). The scale leaves 1 by a few units in the last place when the
  players are wide apart (the camera's zoomout branch with no zoom);
- the edge width as Width left it at the end of t - 1: (30, 10) if the player was in state 1200 on t - 1 or on t - 2
  (state 1200's last tick runs the Width, then changes to state 0), (25, 0) for state 1600 likewise, else 0
  (char.go 7815-7819, 11999-12006);
- the offset for a character with no ikemenversion: 0.5 / ls in state type A, 1 / ls in L (char.go 5299-5311).

The formulas (char.go 5292-5320, 5431-5464, 6119-6127, 6141-6143), ls = 320 / localcoord, then the trigger's
bytecode case (bytecode.go 2180-2183, 2220-2223, 2234-2241, 2337-2340), with no redirect (the original's ls is the
player's own):
    FrontEdgeDist      xmax / ls - x facing right, x - xmin / ls facing left; truncated to an int32
    BackEdgeDist       the other, truncated
    FrontEdgeBodyDist  FrontEdgeDist - edge front - offset (before the truncation), truncated; BackEdgeBodyDist with
                       edge back
    ScreenPos x, y     (x * ls - ScreenPos[0]) / ls, (y * ls - ScreenPos[1]) / ls: in the player's own units
    GameWidth          localcoord width / scale; the localcoord width alone for a mugenversion 1.0 character whose
                       default.legacygamedistancespec is 1, as vgedge's is (the release's data/common.const sets it)

The first version of this script, committed with the expectation, left out the truncation and the division by ls:
p48a failed on it, and it took the camera's scale for 1, the facing of t - 1 across an automatic turn, and GameWidth
over the scale (p48c, p48e, p48f and p48g failed on those). This is the script corrected after those runs (p48-edge.md's Results).

    python oracle/probes/p48-check.py <trace> [--lc 320,640] [--plant NAME]

--lc gives P1's and P2's localcoord widths (ids 56 and 57). --plant computes one formula wrong, to show that the
check fails on a trace: front-mirror (FrontEdgeDist not mirrored by facing), body-edge (the body distances ignore
the edge width), offset (no offset in A or L), screen-ls (ScreenPos x without the local scale), screen-y (ScreenPos y
from the y of tick t, not t - 1), no-trunc (the edge distances not truncated), screen-div (ScreenPos not divided by
ls), a-one (the offset in A 1 / ls, L's size), l-half (the offset in L 0.5 / ls, A's size). The last two were added
with p48i, before its run. On the stored slices of p48a to h, a-one fails p48f (8 values), p48g (59) and p48h (8),
where a player in state type A is a fractional distance from an edge; l-half fails none, because a player lies down (L) only at
whole-number positions at localcoord 320, where the truncation hides the offset's size.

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
PLANTS = ("front-mirror", "body-edge", "offset", "screen-ls", "screen-y", "no-trunc", "screen-div", "a-one", "l-half")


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
    """Per tick: (camx, camy, scale), {id: (stype, facing, state, anim)}, {id: (x, y, fvars)}."""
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
                ticks[cur] = [[f(float(p[6])), f(float(p[7])), f(1)], {}, {}]
                order.append(cur)
            elif cur is None:
                continue
            elif p[0] == "K":
                ticks[cur][0][2] = f(float(p[2]))
            elif p[0] == "E" and p[5] == "0":  # players, not helpers
                ticks[cur][1][int(p[3])] = (p[8], int(p[19]), int(p[7]), int(p[14]))
            elif p[0] == "W":
                i = p.index("fvars")
                ticks[cur][2][int(p[1])] = (f(float(p[3])), f(float(p[5])), parse_map(p[i + 1]))
    return ticks, order


def expected(lc, prev, prev2, facing, plant):
    """The seven triggers on tick t from ticks t - 1 (prev) and t - 2 (prev2), for one player facing as given."""
    (camx, camy, scale), e, w = prev
    stype, _, state, _ = e
    x, y, _ = w
    ls = f(f(320) / f(lc))
    spx = f(camx - f(HALF / scale))
    spy = f(camy - f(GROUND / scale))
    xmin = f(spx + SCREEN_LEFT)
    xmax = f(f(spx + f(f(2) * HALF / scale)) - SCREEN_RIGHT)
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
            off = f(f(1 if plant == "a-one" else 0.5) / ls)
        elif stype == "L":
            off = f(f(0.5 if plant == "l-half" else 1) / ls)
    sx = f(f(x * (f(1) if plant == "screen-ls" else ls)) - spx)
    sy = f(f(y * ls) - spy)
    if plant != "screen-div":
        sx, sy = f(sx / ls), f(sy / ls)
    scl = f(ls / ls)  # c.localscl / oc.localscl, no redirect

    def trunc(v):
        v = f(v * scl)
        return v if plant == "no-trunc" else f(int(v))  # Go's int32(): toward zero

    return {10: trunc(front), 11: trunc(back), 12: trunc(f(f(front - edge[0]) - off)),
            13: trunc(f(f(back - edge[1]) - off)), 14: sx, 15: sy, 16: f(lc)}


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
            e0, e1 = prev[1][pid], ticks[t][1].get(pid, prev[1][pid])
            facing = e1[1] if e1[1] != e0[1] and e1[3] in (5, 6) else e0[1]  # an automatic turn at t's start
            want = expected(lc, p, (None, st2) if st2 is not None else None, facing, a.plant)
            if a.plant == "screen-y":
                ls = f(f(320) / f(lc))
                want[15] = f(f(f(ticks[t][2][pid][1] * ls) - f(prev[0][1] - f(GROUND / prev[0][2]))) / ls)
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
