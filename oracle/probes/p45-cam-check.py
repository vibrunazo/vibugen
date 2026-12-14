"""Replays IKEMEN GO's camera from a trace, for probes 44, 45 and 46 (p45-camera.md).

A float32 model of Camera.action in the fighting view with no zoom and no y tension (camera.go 280-509), on the
stage the probes use (boundleft -100, boundright 100, tension 50, screenleft and screenright 15, width 320). Each
tick it takes the camera x of the tick before from the T line and the players' x and velocities from the W and E
lines, and compares the x it makes with the T line's.

The x a player is tracked at (Char.track's interPos) is the position after its turn, which the W line shows unless
the player was pushed on this tick: then the position before the push, its turn's move clamped to the limits.
With --lag, on the tick after a push it is instead the position at the start of the turn, the W line of the tick
before (posUpdate, char.go 9803, then update with spd 0 while `pushed`, 12432-12441).

Bola's state 1700 clears movecamera in x until time 20, or 50 when the state lasts 60 ticks (var(11) set).

    python oracle/probes/p45-cam-check.py <trace> [--scale 1,1] [--push] [--lag] [--from 402]

--scale gives each player's local-to-world factor (0.5 for a 640 character); --push says the fixture pushes
(vgpush), and a push is then a tick where the players are within 34 and a player's x is not its turn's move (its
step taken from E's velocity before vgpush's stand friction).
Prints the ticks compared, the ticks the camera moved, and those where the model differs.
"""
import argparse
import math
import sys

import numpy as np

f = np.float32
HALF = f(160)
TENSION = f(50)
MIN_LEFT = f(-100) - HALF
MAX_RIGHT = f(100) + HALF
SCREEN_LEFT = f(15)
SCREEN_RIGHT = f(15)
STAND_FRICTION = 0.85  # vgpush's, for --push


def camera_x(x, leftest, rightest, leftvel, rightvel):
    """Camera.action's x, then Update's lowering to a quarter, from the camera x of the tick before."""
    x = f(x)
    old_l, old_r = f(x - HALF), f(x + HALF)
    t_l, t_r = old_l, old_r
    leftest, rightest = f(leftest), f(rightest)
    if leftest < f(t_l + TENSION):
        diff = f(t_l - max(f(leftest - TENSION), MIN_LEFT))
        t_l = max(f(leftest - TENSION), MIN_LEFT)
        t_r = max(f(old_r - diff), min(f(rightest + TENSION), MAX_RIGHT))
    elif rightest > f(t_r - TENSION):
        diff = f(t_r - min(f(rightest + TENSION), MAX_RIGHT))
        t_r = min(f(rightest + TENSION), MAX_RIGHT)
        t_l = min(f(old_l - diff), max(f(leftest - TENSION), MIN_LEFT))
    if f(HALF * 2) / f(t_r - t_l) < f(1):
        r_l = max(f(t_l + TENSION - leftest), f(0))
        r_r = max(f(rightest - f(t_r - TENSION)), f(0))
        diff = f(2) * f(f(f(t_r - t_l) / f(2)) - HALF)
        if r_l > r_r:
            d2 = f(r_l - r_r)
            t_r = f(t_r - min(d2, diff))
            diff = f(diff - min(d2, diff))
        elif r_r > r_l:
            d2 = f(r_r - r_l)
            t_l = f(t_l + min(d2, diff))
            diff = f(diff - min(d2, diff))
        t_l = f(t_l + diff / f(2))
        t_r = f(t_r - diff / f(2))
        if f(leftest - t_l) < SCREEN_LEFT:
            d = min(f(SCREEN_LEFT - f(leftest - t_l)), f(t_l - MIN_LEFT))
            if f(t_r - rightest) < SCREEN_RIGHT:
                d = f(d - min(f(SCREEN_RIGHT - f(t_r - rightest)), f(MAX_RIGHT - t_r)))
            t_l, t_r = f(t_l - d), f(t_r - d)
        elif f(t_r - rightest) < SCREEN_RIGHT:
            d = min(f(SCREEN_RIGHT - f(t_r - rightest)), f(MAX_RIGHT - t_r))
            t_l, t_r = f(t_l + d), f(t_r + d)
    n_l, n_r = old_l, old_r
    step = f(320) / f(3200)
    for _ in range(3):
        n_l = f(n_l + f(f(t_l - n_l) * f(0.05)))
        n_r = f(n_r + f(f(t_r - n_r) * f(0.05)))
        d_l, d_r = f(t_l - n_l), f(t_r - n_r)
        n_l = t_l if abs(d_l) <= step else f(n_l + step) if d_l > 0 else f(n_l - step)
        if 0 < f(n_l - old_l) < rightvel:
            n_l = min(f(old_l + f(rightvel)), t_l)
        elif leftvel < f(n_l - old_l) < 0:
            n_l = max(f(old_l + f(leftvel)), t_l)
        n_r = t_r if abs(d_r) <= step else f(n_r + step) if d_r > 0 else f(n_r - step)
        if 0 < f(n_r - old_r) < rightvel:
            n_r = min(f(old_r + f(rightvel)), t_r)
        elif leftvel < f(n_r - old_r) < 0:
            n_r = max(f(old_r + f(leftvel)), t_r)
    mid = f(f(n_l + n_r) / f(2))
    return f(math.ceil(float(mid) * 4 - 0.5) / 4)


def load(path):
    cams, ents, pos = {}, {}, {}
    tick = None
    for line in open(path, encoding='utf-8'):
        p = line.split()
        if not p or p[0].startswith('#'):
            continue
        if p[0] == 'T':
            tick = int(p[1])
            cams[tick] = float(p[6])
        elif p[0] == 'E':
            ents[(int(p[1]), int(p[2]))] = p
        elif p[0] == 'W' and tick is not None:
            pos[(tick, p[1])] = float(p[3])  # W <id> x <x> y <y> ...
    return cams, ents, pos


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('trace')
    ap.add_argument('--scale', default='1,1')
    ap.add_argument('--push', action='store_true')
    ap.add_argument('--lag', action='store_true')
    ap.add_argument('--from', dest='start', type=int, default=402)
    a = ap.parse_args()
    scale = [float(v) for v in a.scale.split(',')]
    cams, ents, pos = load(a.trace)
    ids = sorted({k[1] for k in pos})[:2]

    def x(t, s):
        return pos[(t, ids[s])] * scale[s]

    def vel(t, s):  # E: x velocity is field 12, facing 19
        return float(ents[(t, s)][12]) * float(ents[(t, s)][19]) * scale[s]

    def turn(t, s):  # the turn's move, clamped to the limits the camera of the tick before set
        # E's velocity is after the stand friction (vgpush's 0.85), which the turn applies after its move; the walk
        # sets the speed again each tick, so the step is the velocity before it.
        step = vel(t, s) / STAND_FRICTION
        return max(min(x(t - 1, s) + step, cams[t - 1] + 145), cams[t - 1] - 145)

    def pushed(t, s):
        return a.push and abs(x(t, 0) - x(t, 1)) < 34 and abs(x(t, s) - turn(t, s)) > 1e-3

    def in_1700_untracked(t):
        if ents[(t, 0)][7] != '1700':
            return False
        t0 = t
        while ents[(t0 - 1, 0)][7] == '1700':
            t0 -= 1
        t1 = t
        while ents.get((t1 + 1, 0), [''] * 8)[7] == '1700':
            t1 += 1
        return t - t0 < (50 if t1 - t0 + 1 == 60 else 20)

    ticks = moved = 0
    differs = []
    for t in sorted(cams):
        if t < a.start or (t, 0) not in ents:
            continue
        players = []
        for s in (0, 1):
            if s == 0 and in_1700_untracked(t):
                continue
            if a.lag and pushed(t - 1, s):
                px = x(t - 1, s)
            elif pushed(t, s):
                px = turn(t, s)
            else:
                px = x(t, s)
            players.append((px, vel(t, s)))
        left, right = min(players), max(players)
        got = camera_x(cams[t - 1], left[0], right[0], left[1], right[1])
        ticks += 1
        moved += cams[t] != cams[t - 1]
        if abs(float(got) - cams[t]) > 1e-6:
            differs.append((t, float(got), cams[t]))
    print(f'ticks {ticks}, the camera moved on {moved}, the model differs on {len(differs)}')
    for d in differs[:5]:
        print('  tick %d: model %s, trace %s' % d)
    return 1 if differs else 0


if __name__ == '__main__':
    sys.exit(main())
