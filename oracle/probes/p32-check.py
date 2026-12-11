#!/usr/bin/env python3
"""Probe 32's comparisons (p32-golden.md), written for vibugen.

    p32-check.py <expected folder> <expected name> <got folder> <got name> <regions folder> <ticks> [--exact]
        [--rows <first>-<last>] [--diff <folder>]

For each tick N, compares <got folder>/<got name with N> with <expected folder>/<expected name with N> (in each name,
{N} is the tick and {N1} the tick + 1, the shot asked for to show tick N), both cropped to the fight area if they are
the whole 1280-wide screen, in the regions of <regions folder>/regions-N.png (p32-predict.py): the fill (0), pixels
only opaque draws wrote (1), pixels a blended draw wrote (2). It prints, per tick and region, how many pixels differ
by 0, by 1 and by more in their largest channel, the largest difference, and how many distinct colour pairs
(expected, got) the region holds and how many of those differ (a sprite pixel is a 3x3 block, and the art has few
colours, so many pixels are few values), and fails when a region goes past the
tolerance: 0 for the fill and opaque pixels, 1 for blended ones; with --exact, 0 for every region (Forward+'s bar).
--rows compares those screen rows only, a band (probe 33's, which keeps the fight screen out); an image already that
band's height is taken as the band.
--diff writes a difference image of each tick that
fails, the differing pixels white.
"""
import os, sys
import numpy as np
from PIL import Image

TOLERANCE = {0: 0, 1: 0, 2: 1}
NAMES = {0: 'fill', 1: 'opaque', 2: 'blended'}


def crop(path, rows=None):
    a = np.asarray(Image.open(path).convert('RGB'), np.int16)
    if a.shape[1] == 1280:
        a = a[:, 160:1120]
    if rows and a.shape[0] == 720:
        a = a[rows[0]:rows[1] + 1]
    want = (rows[1] - rows[0] + 1 if rows else 720, 960, 3)
    assert a.shape == want, (path, a.shape, want)
    return a


def main():
    exp_dir, exp_name, got_dir, got_name, reg_dir, ticks = sys.argv[1:7]
    diff_dir = sys.argv[sys.argv.index('--diff') + 1] if '--diff' in sys.argv else None
    tolerance = {0: 0, 1: 0, 2: 0} if '--exact' in sys.argv else TOLERANCE
    rows = [int(x) for x in sys.argv[sys.argv.index('--rows') + 1].split('-')] if '--rows' in sys.argv else None
    failed = 0
    for n in [int(t) for t in ticks.split(',')]:
        names = {'N': n, 'N1': n + 1}
        e = crop(os.path.join(exp_dir, exp_name.format(**names)), rows)
        g = crop(os.path.join(got_dir, got_name.format(**names)), rows)
        reg = np.asarray(Image.open(os.path.join(reg_dir, f'regions-{n}.png')))
        if rows:
            reg = reg[rows[0]:rows[1] + 1]
        d = np.abs(e - g).max(axis=2)
        row, bad = [], False
        for r in (0, 1, 2):
            m = reg == r
            if not m.any():
                continue
            dr = d[m]
            over = int((dr > tolerance[r]).sum())
            bad |= over > 0
            pairs = np.unique(np.concatenate([e[m], g[m]], axis=1), axis=0)
            differing = int((np.abs(pairs[:, :3] - pairs[:, 3:]).max(axis=1) > 0).sum())
            row.append(f'{NAMES[r]} {int(m.sum())}: 0 {int((dr == 0).sum())}, 1 {int((dr == 1).sum())}, '
                       f'more {int((dr > 1).sum())}, largest {int(dr.max())}, pairs {len(pairs)} ({differing} differ)' +
                       (f' FAILS ({over})' if over else ''))
        print(f'tick {n}: ' + '; '.join(row))
        if bad:
            failed += 1
            if diff_dir:
                os.makedirs(diff_dir, exist_ok=True)
                Image.fromarray(((d > 0) * 255).astype(np.uint8)).save(os.path.join(diff_dir, f'diff-{n}.png'))
    print(f'{failed} ticks past the tolerance')
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    main()
