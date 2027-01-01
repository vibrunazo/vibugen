#!/usr/bin/env python3
"""Probe 95's expectation (p95-turned.md), written for vibugen before any shot: what IKEMEN GO draws of vgturn's ten cases, worked out from
what is read in its source, and its comparison with shots of stock.

    p95-check.py <assets folder (vibugen -assets)> <trace> <folder of shots, p95-shot-<tick + 1>.png> [<folder for the predictions>]

A picture's axis is at 640 + 3 * (x + facing * H * scale x * the element's offset) across and as much down from row 600; round that point it is
sized first and then turned, to the left when it faces right and to the right when it faces left. A pixel of the screen shows the pixel of the
picture its middle falls into. Where that middle is all but on an edge between two of them either may show, so what is counted is how many
pixels are another colour, against the same drawn otherwise: turned the other way, or turned before it is sized.
"""
import importlib.util
import os
import sys

import numpy as np
from PIL import Image

spec = importlib.util.spec_from_file_location('predict', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'p32-predict.py'))
P = importlib.util.module_from_spec(spec)
spec.loader.exec_module(P)
NONE, ADD, SUB = 0, 1, 2
FILL = (64, 96, 128)
PLAIN = (NONE, 255, 0)
START, TICKS = 150, 20
# by case: the action, AngleDraw's angle and scale, and how it is blended
CASES = [(1200, 30, (1, 1), PLAIN), (1200, 30, (2, .5), PLAIN), (1201, 30, (1, 1), PLAIN), (1200, -100, (.75, -1.5), PLAIN), (1200, 0, (1, 1), (ADD, 128, 128)),
         (1202, 0, (1, 1), PLAIN), (1200, 0, (1, 1), (SUB, 255, 255)), (1200, 0, (1, 1), PLAIN), (1200, 0, (1, 1), PLAIN), (1200, 0, (1, 1), PLAIN)]
# player 1's explods from case 7 on: where, whether in front (ontop), and whether under all that stands on the stage
EXPLODS = [(-30, True, False), (0, False, False), (30, False, True)]


def sprite(assets, group, number, palno):
    anims, sprites, bin_, pals, table, pt = P.load(assets)
    s = sprites[(group, number)]
    w, h = s['size']
    pix = np.frombuffer(bin_, np.uint8, w * h, s['bin_offset']).reshape(h, w)
    row = P.remap_for(palno, sprites, pals, table, pt)[s['palidx']]
    pal = np.array([[c & 255, c >> 8 & 255, c >> 16 & 255, c >> 24 & 255] for c in pals[row]] + [[0, 0, 0, 0]] * 256, float)[:256]
    return pal[pix], s['axis']


def put(img, rgba, axis, at, size, angle, blend, turned_first=False):
    """The picture, its axis at a place of the screen, size times 3 pixels to one of its own, turned to the left by angle degrees"""
    y, x = np.mgrid[0:720, 0:1280]
    dx, dy = x + .5 - at[0], y + .5 - at[1]
    a = np.radians(angle)
    if turned_first:
        dx, dy = dx / size[0], dy / size[1]
    u, v = dx * np.cos(a) - dy * np.sin(a), dx * np.sin(a) + dy * np.cos(a)
    if not turned_first:
        u, v = u / size[0], v / size[1]
    c, r = np.floor(u / 3 + axis[0]).astype(int), np.floor(v / 3 + axis[1]).astype(int)
    there = (c >= 0) & (c < rgba.shape[1]) & (r >= 0) & (r < rgba.shape[0])
    there[:, :160] = there[:, 1120:] = False
    for p in P.passes(*blend):
        img[there], _ = P.blend(img[there], rgba[r[there], c[there], :3], rgba[r[there], c[there], 3], p)
    return there


def predict(assets, tick, es, way=1, turned_first=False):
    k = (tick - START) // TICKS
    action, angle, scale, blend = CASES[k]
    img = np.zeros((720, 1280, 3))
    img[:, 160:1120] = FILL
    cover = {8: (200, 100, 50), 9: (50, 100, 200)}.get(k)
    touched = np.zeros((720, 1280), bool)

    def explod(x):
        put(img, *sprite(assets, 1000, 0, 1), (640 + 3 * x, 600 - 300), (1, 1), 0, PLAIN)
    if k >= 7 and not cover:
        explod(EXPLODS[2][0])
    if cover:
        img[:, 160:1120] = cover
    if k != 8:
        for player, x, facing in es:
            sx, sy, off = facing * scale[0], scale[1], (0, 0)
            if action == 1201:
                sx, off = -sx, (20, -30)
            touched |= put(img, *sprite(assets, 200, 0, player), (640 + 3 * (x + sx * off[0]), 600 + 3 * sy * off[1]), (sx, sy), way * angle * facing, blend, turned_first)
        if k >= 7:
            explod(EXPLODS[1][0])
    if k >= 7:
        explod(EXPLODS[0][0])
    return img, touched


def main():
    assets, trace, shots = sys.argv[1:4]
    bad = 0
    for k in range(len(CASES)):
        tick = START + TICKS * k + TICKS // 2
        es = [(int(e[4]), float(e[10]), int(e[19])) for e in P.trace_tick(trace, tick)[1]]
        shot = np.array(Image.open(os.path.join(shots, f'p95-shot-{tick + 1}.png')).convert('RGB')).astype(int)
        counts = []
        for way, turned_first in ((1, False), (-1, False), (1, True)) if CASES[k][1] else ((1, False),):
            img, touched = predict(assets, tick, es, way, turned_first)
            counts.append(int((np.abs(shot - img).max(axis=2) > 1)[:, 160:1120].sum()))
            if len(counts) == 1 and len(sys.argv) > 4:
                os.makedirs(sys.argv[4], exist_ok=True)
                Image.fromarray(img.astype(np.uint8)).save(os.path.join(sys.argv[4], f'predict-{tick}.png'))
        area = int(touched.sum())
        allowed = area // 50 if CASES[k][1] else 0
        ok = counts[0] <= allowed and all(c > 10 * max(1, counts[0]) for c in counts[1:] if c != counts[0])
        bad += not ok
        print(f"case {k}, tick {tick}: {counts[0]} pixels differ of {area} (at most {allowed})" + (f"; the other way {counts[1]}, turned first {counts[2]}" if counts[1:] else '') + ('' if ok else ' WRONG'),
              f'the sides {shot[300, 40].tolist()}' if k >= 7 else '')
    print(f'{len(CASES)} cases, {bad} wrong')


main()
